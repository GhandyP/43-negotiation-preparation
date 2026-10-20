package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/GhandyP/43-negotiation-preparation/internal/agent"
	"github.com/GhandyP/43-negotiation-preparation/internal/domain"
)

func TestNegotiationAPIRefinesBriefInExistingSession(t *testing.T) {
	generator := &httpTestGenerator{responseFor: func(_, prompt string) string {
		switch {
		case strings.Contains(prompt, "follow-up-A-marker"):
			return briefResponseForHTTP("brief-A-after-followup")
		case strings.Contains(prompt, "case-A-marker"):
			return briefResponseForHTTP("brief-A-marker")
		case strings.Contains(prompt, "case-B-marker"):
			return briefResponseForHTTP("brief-B-marker")
		default:
			return briefResponseForHTTP("unexpected prompt")
		}
	}}
	handler := NewHandlerWithService(agent.NewService(generator))
	cookieA := createHTTPTestSession(t, handler, "case-A-marker", domain.LocaleSpanish)
	cookieB := createHTTPTestSession(t, handler, "case-B-marker", domain.LocaleEnglish)
	request := apiRequest(http.MethodPost, "/api/negotiations/messages", `{"message":"follow-up-A-marker"}`)
	request.AddCookie(cookieA)
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("refine status = %d, want %d; body = %q", recorder.Code, http.StatusOK, recorder.Body.String())
	}
	var refined domain.Brief
	if err := json.Unmarshal(recorder.Body.Bytes(), &refined); err != nil || len(refined.Positions) != 1 || refined.Positions[0].Statement != "brief-A-after-followup" {
		t.Fatalf("refined brief = %#v, error = %v", refined, err)
	}
	if got := recorder.Header().Get("Cache-Control"); got != "no-store" {
		t.Errorf("Cache-Control = %q, want no-store", got)
	}
	if cookies := recorder.Result().Cookies(); len(cookies) != 0 {
		t.Errorf("refinement set cookies: %#v", cookies)
	}

	calls := generator.recordedCalls()
	if len(calls) != 3 || calls[0].sessionID != cookieA.Value || calls[1].sessionID != cookieB.Value || calls[2].sessionID != cookieA.Value {
		t.Fatalf("generation sessions = %#v; want A, B, A", calls)
	}
	if !strings.Contains(calls[2].prompt, "case-A-marker") || !strings.Contains(calls[2].prompt, "follow-up-A-marker") || strings.Contains(calls[2].prompt, "case-B-marker") {
		t.Errorf("refinement prompt has incorrect session context: %q", calls[2].prompt)
	}
	if !strings.Contains(calls[2].prompt, "Write all user-facing text in Spanish (español).") {
		t.Errorf("refinement prompt lost locale: %q", calls[2].prompt)
	}

	readB := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:8080/api/negotiations", nil)
	readB.AddCookie(cookieB)
	readRecorder := httptest.NewRecorder()
	handler.ServeHTTP(readRecorder, readB)
	var briefB domain.Brief
	if err := json.Unmarshal(readRecorder.Body.Bytes(), &briefB); err != nil || len(briefB.Positions) != 1 || briefB.Positions[0].Statement != "brief-B-marker" {
		t.Errorf("session B brief changed after refining A: %#v, error = %v", briefB, err)
	}
}

func TestNegotiationAPIRejectsBlankMessageWithoutChangingBrief(t *testing.T) {
	generator := &httpTestGenerator{}
	handler := NewHandlerWithService(agent.NewService(generator))
	cookie := createHTTPTestSession(t, handler, "blank-message-marker", domain.LocaleEnglish)
	before := readHTTPTestBrief(t, handler, cookie)

	request := apiRequest(http.MethodPost, "/api/negotiations/messages", `{"message":"   "}`)
	request.AddCookie(cookie)
	rejected := httptest.NewRecorder()
	handler.ServeHTTP(rejected, request)
	want := "{\"error\":\"invalid_input\",\"issues\":[{\"field\":\"message\",\"code\":\"required\",\"severity\":\"error\"}]}\n"
	if rejected.Code != http.StatusUnprocessableEntity || rejected.Body.String() != want {
		t.Fatalf("blank message response = %d %q, want %d %q", rejected.Code, rejected.Body.String(), http.StatusUnprocessableEntity, want)
	}
	if cookies := rejected.Result().Cookies(); len(cookies) != 0 {
		t.Errorf("rejected message set cookies: %#v", cookies)
	}
	if got := readHTTPTestBrief(t, handler, cookie); got != before {
		t.Errorf("brief changed after rejected message: before=%q after=%q", before, got)
	}
	if calls := generator.recordedCalls(); len(calls) != 1 {
		t.Fatalf("generation calls = %d, want only the initial draft", len(calls))
	}
}

func TestNegotiationAPIRejectsMalformedMessagesWithoutRefining(t *testing.T) {
	generator := &httpTestGenerator{}
	handler := NewHandlerWithService(agent.NewService(generator))
	cookie := createHTTPTestSession(t, handler, "invalid-message-marker", domain.LocaleEnglish)
	before := readHTTPTestBrief(t, handler, cookie)
	oversized := `{"message":"` + strings.Repeat("x", 1<<20) + `"}`
	cases := []struct {
		name        string
		body        string
		contentType string
		status      int
		response    string
	}{
		{name: "unknown field", body: `{"message":"follow up","extra":true}`, contentType: "application/json", status: http.StatusBadRequest, response: "{\"error\":\"invalid_json\"}\n"},
		{name: "trailing JSON", body: `{"message":"follow up"}{}`, contentType: "application/json", status: http.StatusBadRequest, response: "{\"error\":\"invalid_json\"}\n"},
		{name: "oversized body", body: oversized, contentType: "application/json", status: http.StatusRequestEntityTooLarge, response: "{\"error\":\"request_too_large\"}\n"},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			request := apiRequest(http.MethodPost, "/api/negotiations/messages", test.body)
			request.Header.Set("Content-Type", test.contentType)
			request.AddCookie(cookie)
			recorder := httptest.NewRecorder()
			handler.ServeHTTP(recorder, request)
			if recorder.Code != test.status || recorder.Body.String() != test.response {
				t.Fatalf("response = %d %q, want %d %q", recorder.Code, recorder.Body.String(), test.status, test.response)
			}
			if cookies := recorder.Result().Cookies(); len(cookies) != 0 {
				t.Errorf("rejected message set cookies: %#v", cookies)
			}
			if got := readHTTPTestBrief(t, handler, cookie); got != before {
				t.Errorf("brief changed after rejected message: before=%q after=%q", before, got)
			}
		})
	}
	if calls := generator.recordedCalls(); len(calls) != 1 {
		t.Fatalf("generation calls = %d, want only the initial draft", len(calls))
	}
}

func TestNegotiationAPIRequiresSessionAndPostMethodForMessages(t *testing.T) {
	handler := NewHandlerWithService(agent.NewService(&httpTestGenerator{}))
	requests := []struct {
		name     string
		request  *http.Request
		status   int
		allow    string
		response string
	}{
		{name: "refine without session", request: apiRequest(http.MethodPost, "/api/negotiations/messages", `{"message":"follow up"}`), status: http.StatusNotFound, response: "{\"error\":\"session_not_found\"}\n"},
		{name: "wrong method", request: httptest.NewRequest(http.MethodGet, "http://127.0.0.1:8080/api/negotiations/messages", nil), status: http.StatusMethodNotAllowed, allow: http.MethodPost, response: "{\"error\":\"method_not_allowed\"}\n"},
	}
	for _, test := range requests {
		t.Run(test.name, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			handler.ServeHTTP(recorder, test.request)
			if recorder.Code != test.status || recorder.Body.String() != test.response {
				t.Fatalf("response = %d %q, want %d %q", recorder.Code, recorder.Body.String(), test.status, test.response)
			}
			if test.allow != "" && recorder.Header().Get("Allow") != test.allow {
				t.Errorf("Allow = %q, want %q", recorder.Header().Get("Allow"), test.allow)
			}
		})
	}
}

func TestNegotiationMessageMutationRequiresSameOrigin(t *testing.T) {
	service := &fakeNegotiationService{}
	request := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:8080/api/negotiations/messages", strings.NewReader(`{"message":"follow up"}`))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Origin", "http://attacker.example")
	recorder := httptest.NewRecorder()
	NewHandlerWithService(service).ServeHTTP(recorder, request)
	if recorder.Code != http.StatusForbidden || recorder.Body.String() != "{\"error\":\"invalid_origin\"}\n" {
		t.Fatalf("cross-origin refinement response = %d %q", recorder.Code, recorder.Body.String())
	}
	if service.draftCalls != 0 || service.refineCalls != 0 || len(recorder.Result().Cookies()) != 0 {
		t.Errorf("cross-origin refinement reached service or set cookies: draft=%d refine=%d cookies=%#v", service.draftCalls, service.refineCalls, recorder.Result().Cookies())
	}
}

func TestNegotiationAPIProviderFailureIsGenericAndDoesNotChangeBrief(t *testing.T) {
	generator := &httpTestGenerator{}
	service := agent.NewService(generator)
	handler := NewHandlerWithService(service)
	cookie := createHTTPTestSession(t, handler, "provider-failure-marker", domain.LocaleEnglish)
	before := readHTTPTestBrief(t, handler, cookie)
	generator.err = errors.New("secret provider detail")

	request := apiRequest(http.MethodPost, "/api/negotiations/messages", `{"message":"refine after provider failure"}`)
	request.AddCookie(cookie)
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusBadGateway || recorder.Body.String() != "{\"error\":\"generation_failed\"}\n" {
		t.Fatalf("provider failure response = %d %q", recorder.Code, recorder.Body.String())
	}
	if strings.Contains(recorder.Body.String(), "secret provider detail") {
		t.Fatal("provider detail was exposed in the HTTP response")
	}
	if cookies := recorder.Result().Cookies(); len(cookies) != 0 {
		t.Errorf("failed refinement set cookies: %#v", cookies)
	}
	if got := readHTTPTestBrief(t, handler, cookie); got != before {
		t.Errorf("brief changed after provider failure: before=%q after=%q", before, got)
	}
	if calls := generator.recordedCalls(); len(calls) != 2 {
		t.Fatalf("generation calls = %d, want draft and failed refinement", len(calls))
	}
}

func TestNegotiationAPIRefinementCancellationPreservesBrief(t *testing.T) {
	generator := &httpTestGenerator{}
	service := agent.NewService(generator)
	handler := NewHandlerWithService(service)
	cookie := createHTTPTestSession(t, handler, "refine-cancel-marker", domain.LocaleEnglish)
	before := readHTTPTestBrief(t, handler, cookie)
	generator.waitForCancel = true
	generator.started = make(chan string, 1)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	request := apiRequest(http.MethodPost, "/api/negotiations/messages", `{"message":"cancel this refinement"}`).WithContext(ctx)
	request.AddCookie(cookie)
	recorder := httptest.NewRecorder()
	done := make(chan struct{})
	go func() {
		handler.ServeHTTP(recorder, request)
		close(done)
	}()
	select {
	case <-generator.started:
	case <-time.After(time.Second):
		t.Fatal("generator did not receive the refinement")
	}
	cancel()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("refinement handler did not stop after cancellation")
	}
	if recorder.Body.Len() != 0 || len(recorder.Result().Cookies()) != 0 {
		t.Fatalf("canceled refinement wrote a response or cookie: body=%q cookies=%#v", recorder.Body.String(), recorder.Result().Cookies())
	}
	if got := readHTTPTestBrief(t, handler, cookie); got != before {
		t.Errorf("brief changed after canceled refinement: before=%q after=%q", before, got)
	}
}

func readHTTPTestBrief(t *testing.T, handler http.Handler, cookie *http.Cookie) string {
	t.Helper()
	request := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:8080/api/negotiations", nil)
	request.AddCookie(cookie)
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("read status = %d, want %d; body = %q", recorder.Code, http.StatusOK, recorder.Body.String())
	}
	return recorder.Body.String()
}
