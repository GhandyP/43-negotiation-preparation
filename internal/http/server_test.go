package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/GhandyP/43-negotiation-preparation/internal/domain"
)

type fakeNegotiationService struct {
	brief       domain.Brief
	draft       func(context.Context, string, domain.NegotiationInput) (domain.Brief, error)
	draftCalls  int
	refineCalls int
	sessionID   string
	input       domain.NegotiationInput
}

func (s *fakeNegotiationService) Draft(ctx context.Context, sessionID string, input domain.NegotiationInput) (domain.Brief, error) {
	s.draftCalls++
	s.sessionID = sessionID
	s.input = input
	if s.draft != nil {
		return s.draft(ctx, sessionID, input)
	}
	return s.brief, nil
}

func (s *fakeNegotiationService) GetBrief(string) (domain.Brief, error) {
	return domain.Brief{}, errors.New("not implemented in create test service")
}

func (s *fakeNegotiationService) Refine(context.Context, string, string) (domain.Brief, error) {
	s.refineCalls++
	return domain.Brief{}, errors.New("not implemented in create test service")
}

func TestNegotiationMutationRequiresSameOrigin(t *testing.T) {
	for _, test := range []struct {
		name   string
		origin string
	}{
		{name: "missing origin"},
		{name: "cross-origin", origin: "http://attacker.example"},
		{name: "different port", origin: "http://127.0.0.1:8080"},
	} {
		t.Run(test.name, func(t *testing.T) {
			service := &fakeNegotiationService{}
			request := httptest.NewRequest(http.MethodPost, "http://127.0.0.1/api/negotiations", strings.NewReader(`{}`))
			if test.origin != "" {
				request.Header.Set("Origin", test.origin)
			}
			recorder := httptest.NewRecorder()
			NewHandlerWithService(service).ServeHTTP(recorder, request)

			if recorder.Code != http.StatusForbidden {
				t.Fatalf("status = %d, want %d; body = %q", recorder.Code, http.StatusForbidden, recorder.Body.String())
			}
			if got, want := recorder.Body.String(), "{\"error\":\"invalid_origin\"}\n"; got != want {
				t.Errorf("body = %q, want %q", got, want)
			}
			if service.draftCalls != 0 || len(recorder.Result().Cookies()) != 0 {
				t.Errorf("invalid origin reached service or set cookie: calls=%d cookies=%#v", service.draftCalls, recorder.Result().Cookies())
			}
		})
	}
}

func TestHealthEndpointWorksWithoutGoogleAPIKey(t *testing.T) {
	t.Setenv("GOOGLE_API_KEY", "")

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	NewHandler().ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body = %q", recorder.Code, http.StatusOK, recorder.Body.String())
	}
	if got, want := recorder.Header().Get("Content-Type"), "application/json"; got != want {
		t.Errorf("Content-Type = %q, want %q", got, want)
	}
	if got, want := recorder.Body.String(), "{\"status\":\"ok\"}\n"; got != want {
		t.Errorf("body = %q, want %q", got, want)
	}
}

func TestHealthEndpointRejectsNonGETMethods(t *testing.T) {
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/healthz", nil)
	NewHandler().ServeHTTP(recorder, request)

	if recorder.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusMethodNotAllowed)
	}
	if got, want := recorder.Header().Get("Allow"), http.MethodGet; got != want {
		t.Errorf("Allow = %q, want %q", got, want)
	}
	if got, want := recorder.Body.String(), "method not allowed\n"; got != want {
		t.Errorf("body = %q, want %q", got, want)
	}
}

func TestNegotiationAPICreatesBriefAndOpaqueSession(t *testing.T) {
	service := &fakeNegotiationService{brief: briefForHTTP("Renew the agreement")}
	recorder := httptest.NewRecorder()
	NewHandlerWithService(service).ServeHTTP(recorder, apiRequest(http.MethodPost, "/api/negotiations", inputJSONForHTTP("renewal-marker", domain.LocaleEnglish)))

	if recorder.Code != http.StatusCreated {
		t.Fatalf("create status = %d, want %d; body = %q", recorder.Code, http.StatusCreated, recorder.Body.String())
	}
	var brief domain.Brief
	if err := json.Unmarshal(recorder.Body.Bytes(), &brief); err != nil || len(brief.Positions) != 1 || brief.Positions[0].Statement != "Renew the agreement" {
		t.Fatalf("create response = %#v, error = %v", brief, err)
	}
	var cookie *http.Cookie
	for _, candidate := range recorder.Result().Cookies() {
		if candidate.Name == sessionCookieName {
			cookie = candidate
		}
	}
	if cookie == nil || len(cookie.Value) != 43 || !cookie.HttpOnly || cookie.Secure || cookie.Domain != "" || cookie.Path != "/" || cookie.SameSite != http.SameSiteStrictMode {
		t.Fatalf("session cookie has unexpected attributes: %#v", cookie)
	}
	if strings.Contains(recorder.Body.String(), cookie.Value) {
		t.Fatal("session ID was exposed in the response body")
	}
	if got := recorder.Header().Get("Cache-Control"); got != "no-store" {
		t.Errorf("Cache-Control = %q, want no-store", got)
	}
	if got := recorder.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", got)
	}
	if service.draftCalls != 1 || service.sessionID != cookie.Value || service.input.Objective != "renewal-marker" {
		t.Errorf("service draft calls/session/input = %d/%q/%q", service.draftCalls, service.sessionID, service.input.Objective)
	}
}

func TestNegotiationAPIRejectsInvalidRequestsWithoutGeneration(t *testing.T) {
	service := &fakeNegotiationService{brief: briefForHTTP("unused")}
	handler := NewHandlerWithService(service)
	oversized := `{"objective":"` + strings.Repeat("x", 1<<20) + `"}`
	cases := []struct {
		name        string
		body        string
		contentType string
		status      int
		response    string
	}{
		{name: "unsupported content type", body: `{}`, contentType: "text/plain", status: http.StatusUnsupportedMediaType, response: "{\"error\":\"unsupported_media_type\"}\n"},
		{name: "malformed JSON", body: `{`, contentType: "application/json", status: http.StatusBadRequest, response: "{\"error\":\"invalid_json\"}\n"},
		{name: "trailing JSON", body: inputJSONForHTTP("valid-marker", domain.LocaleEnglish) + `{}`, contentType: "application/json", status: http.StatusBadRequest, response: "{\"error\":\"invalid_json\"}\n"},
		{name: "unknown field", body: `{"objective":"valid-marker","unknown":true}`, contentType: "application/json", status: http.StatusBadRequest, response: "{\"error\":\"invalid_json\"}\n"},
		{name: "invalid input", body: `{"objective":"","facts":[],"constraints":[],"language":{"interface":"es","response":"en"}}`, contentType: "application/json", status: http.StatusUnprocessableEntity, response: "{\"error\":\"invalid_input\",\"issues\":[{\"field\":\"objective\",\"code\":\"required\",\"severity\":\"error\"}]}\n"},
		{name: "body too large", body: oversized, contentType: "application/json", status: http.StatusRequestEntityTooLarge, response: "{\"error\":\"request_too_large\"}\n"},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			request := apiRequest(http.MethodPost, "/api/negotiations", test.body)
			request.Header.Set("Content-Type", test.contentType)
			recorder := httptest.NewRecorder()
			handler.ServeHTTP(recorder, request)
			if recorder.Code != test.status {
				t.Fatalf("status = %d, want %d; body = %q", recorder.Code, test.status, recorder.Body.String())
			}
			if got := recorder.Body.String(); got != test.response {
				t.Errorf("body = %q, want %q", got, test.response)
			}
			if cookies := recorder.Result().Cookies(); len(cookies) != 0 {
				t.Errorf("cookies = %#v, want none", cookies)
			}
		})
	}
	if service.draftCalls != 0 {
		t.Fatalf("invalid requests reached the service %d times", service.draftCalls)
	}
}

func apiRequest(method, path, body string) *http.Request {
	request := httptest.NewRequest(method, "http://127.0.0.1:8080"+path, strings.NewReader(body))
	if method != http.MethodGet {
		request.Header.Set("Origin", "http://127.0.0.1:8080")
	}
	if body != "" {
		request.Header.Set("Content-Type", "application/json")
	}
	return request
}

func inputJSONForHTTP(objective string, response domain.Locale) string {
	input := domain.NegotiationInput{
		Objective:   objective,
		Facts:       []domain.Fact{{Statement: objective + " fact", Source: "signed agreement"}},
		Constraints: []domain.Constraint{},
		Language:    domain.LanguagePreference{Interface: domain.LocaleSpanish, Response: response},
	}
	encoded, err := json.Marshal(input)
	if err != nil {
		panic(err)
	}
	return string(encoded)
}

func briefForHTTP(position string) domain.Brief {
	return domain.Brief{
		Positions:        []domain.Position{{Statement: position, Rationale: "The objective is renewal"}},
		Priorities:       []domain.Priority{},
		Scenarios:        []domain.Scenario{},
		Questions:        []domain.Question{},
		ConcessionMatrix: []domain.Concession{},
		Evidence:         []domain.Evidence{},
		Assumptions:      []string{},
	}
}
