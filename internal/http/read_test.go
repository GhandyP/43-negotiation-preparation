package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/GhandyP/43-negotiation-preparation/internal/agent"
	"github.com/GhandyP/43-negotiation-preparation/internal/domain"
)

type recordedGeneration struct {
	sessionID string
	prompt    string
}

type httpTestGenerator struct {
	mu            sync.Mutex
	calls         []recordedGeneration
	responseFor   func(sessionID, prompt string) string
	err           error
	waitForCancel bool
	started       chan string
}

func (g *httpTestGenerator) Generate(ctx context.Context, sessionID, prompt string) (string, error) {
	g.mu.Lock()
	g.calls = append(g.calls, recordedGeneration{sessionID: sessionID, prompt: prompt})
	g.mu.Unlock()
	if g.started != nil {
		g.started <- sessionID
	}
	if g.waitForCancel {
		<-ctx.Done()
		return "", ctx.Err()
	}
	if g.err != nil {
		return "", g.err
	}
	if g.responseFor != nil {
		return g.responseFor(sessionID, prompt), nil
	}
	return briefResponseForHTTP("Renew the agreement"), nil
}

func (g *httpTestGenerator) recordedCalls() []recordedGeneration {
	g.mu.Lock()
	defer g.mu.Unlock()
	return append([]recordedGeneration(nil), g.calls...)
}

func TestNegotiationAPICreatesAndReadsIsolatedSessions(t *testing.T) {
	generator := &httpTestGenerator{responseFor: func(_, prompt string) string {
		switch {
		case strings.Contains(prompt, "case-A-marker"):
			return briefResponseForHTTP("brief-A-marker")
		case strings.Contains(prompt, "case-B-marker"):
			return briefResponseForHTTP("brief-B-marker")
		default:
			return briefResponseForHTTP("unexpected prompt")
		}
	}}
	handler := NewHandlerWithService(agent.NewService(generator))
	cookieA := createHTTPTestSession(t, handler, "case-A-marker", domain.LocaleEnglish)
	cookieB := createHTTPTestSession(t, handler, "case-B-marker", domain.LocaleSpanish)
	if cookieA.Value == cookieB.Value {
		t.Fatal("distinct negotiations received the same session ID")
	}

	for _, test := range []struct {
		cookie *http.Cookie
		want   string
	}{{cookie: cookieA, want: "brief-A-marker"}, {cookie: cookieB, want: "brief-B-marker"}} {
		request := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:8080/api/negotiations", nil)
		request.AddCookie(test.cookie)
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, request)
		if recorder.Code != http.StatusOK {
			t.Fatalf("read status = %d, want %d; body = %q", recorder.Code, http.StatusOK, recorder.Body.String())
		}
		var brief domain.Brief
		if err := json.Unmarshal(recorder.Body.Bytes(), &brief); err != nil || len(brief.Positions) != 1 || brief.Positions[0].Statement != test.want {
			t.Errorf("read brief = %#v, error = %v; want %q", brief, err, test.want)
		}
		if got := recorder.Header().Get("Cache-Control"); got != "no-store" {
			t.Errorf("Cache-Control = %q, want no-store", got)
		}
	}

	calls := generator.recordedCalls()
	if len(calls) != 2 || calls[0].sessionID != cookieA.Value || calls[1].sessionID != cookieB.Value {
		t.Fatalf("generation sessions = %#v; want A and B cookie IDs", calls)
	}
	if !strings.Contains(calls[0].prompt, "case-A-marker") || strings.Contains(calls[0].prompt, "case-B-marker") {
		t.Errorf("A prompt contains the wrong session context: %q", calls[0].prompt)
	}
	if !strings.Contains(calls[1].prompt, "case-B-marker") || strings.Contains(calls[1].prompt, "case-A-marker") {
		t.Errorf("B prompt contains the wrong session context: %q", calls[1].prompt)
	}
	if !strings.Contains(calls[0].prompt, "Write all user-facing text in English.") || !strings.Contains(calls[1].prompt, "Write all user-facing text in Spanish (español).") {
		t.Errorf("response language was not preserved in prompts: %#v", calls)
	}
}

func TestNegotiationAPIReadRequiresAnExistingSession(t *testing.T) {
	handler := NewHandlerWithService(agent.NewService(&httpTestGenerator{}))
	for _, test := range []struct {
		name   string
		cookie *http.Cookie
	}{
		{name: "missing cookie"},
		{name: "unknown session", cookie: &http.Cookie{Name: sessionCookieName, Value: "unknown-session"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:8080/api/negotiations", nil)
			if test.cookie != nil {
				request.AddCookie(test.cookie)
			}
			recorder := httptest.NewRecorder()
			handler.ServeHTTP(recorder, request)
			if recorder.Code != http.StatusNotFound || recorder.Body.String() != "{\"error\":\"session_not_found\"}\n" {
				t.Fatalf("read response = %d %q", recorder.Code, recorder.Body.String())
			}
		})
	}
}

func TestNegotiationAPICancellationDoesNotCommitSession(t *testing.T) {
	generator := &httpTestGenerator{waitForCancel: true, started: make(chan string, 1)}
	service := agent.NewService(generator)
	handler := NewHandlerWithService(service)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	request := apiRequest(http.MethodPost, "/api/negotiations", inputJSONForHTTP("cancel-marker", domain.LocaleEnglish)).WithContext(ctx)
	recorder := httptest.NewRecorder()
	done := make(chan struct{})
	go func() {
		handler.ServeHTTP(recorder, request)
		close(done)
	}()

	var sessionID string
	select {
	case sessionID = <-generator.started:
	case <-time.After(time.Second):
		t.Fatal("generator did not receive the request")
	}
	cancel()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("handler did not stop after cancellation")
	}
	if recorder.Body.Len() != 0 || len(recorder.Result().Cookies()) != 0 {
		t.Fatalf("canceled request wrote a response or cookie: body=%q cookies=%#v", recorder.Body.String(), recorder.Result().Cookies())
	}
	if _, err := service.GetBrief(sessionID); !errors.Is(err, agent.ErrSessionNotFound) {
		t.Fatalf("canceled session lookup error = %v, want ErrSessionNotFound", err)
	}
}

func createHTTPTestSession(t *testing.T, handler http.Handler, objective string, locale domain.Locale) *http.Cookie {
	t.Helper()
	request := apiRequest(http.MethodPost, "/api/negotiations", inputJSONForHTTP(objective, locale))
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusCreated {
		t.Fatalf("create status = %d, want %d; body = %q", recorder.Code, http.StatusCreated, recorder.Body.String())
	}
	for _, cookie := range recorder.Result().Cookies() {
		if cookie.Name == sessionCookieName {
			return cookie
		}
	}
	t.Fatal("create response did not set session cookie")
	return nil
}

func briefResponseForHTTP(position string) string {
	encoded, err := json.Marshal(briefForHTTP(position))
	if err != nil {
		panic(err)
	}
	return string(encoded)
}

var _ agent.Generator = (*httpTestGenerator)(nil)
