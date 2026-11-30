package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestWorkspaceServesRootAndEmbeddedAssets(t *testing.T) {
	handler := NewHandler()

	page := httptest.NewRecorder()
	handler.ServeHTTP(page, httptest.NewRequest(http.MethodGet, "/", nil))
	if page.Code != http.StatusOK {
		t.Fatalf("GET / status = %d, want %d; body = %q", page.Code, http.StatusOK, page.Body.String())
	}
	if got := page.Header().Get("Content-Type"); got != "text/html; charset=utf-8" {
		t.Fatalf("GET / Content-Type = %q, want text/html; charset=utf-8", got)
	}
	if got := page.Header().Get("Cache-Control"); got != "no-store" {
		t.Fatalf("GET / Cache-Control = %q, want no-store", got)
	}
	if got := page.Header().Get("X-Content-Type-Options"); got != "nosniff" {
		t.Fatalf("GET / X-Content-Type-Options = %q, want nosniff", got)
	}
	policy := page.Header().Get("Content-Security-Policy")
	for _, directive := range []string{"default-src 'none'", "script-src 'self'", "connect-src 'self'"} {
		if !strings.Contains(policy, directive) {
			t.Errorf("GET / Content-Security-Policy %q is missing %q", policy, directive)
		}
	}
	for _, marker := range []string{`<html lang="es">`, `Negotiation Preparation`, `id="negotiation-form"`, `id="brief-panel"`, `id="interface-locale"`} {
		if !strings.Contains(page.Body.String(), marker) {
			t.Errorf("GET / body is missing %q", marker)
		}
	}

	for _, test := range []struct {
		path      string
		mediaType string
	}{
		{path: "/assets/app.css", mediaType: "text/css"},
		{path: "/assets/app.js", mediaType: "javascript"},
	} {
		t.Run(test.path, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, test.path, nil))
			if recorder.Code != http.StatusOK {
				t.Fatalf("GET %s status = %d, want %d; body = %q", test.path, recorder.Code, http.StatusOK, recorder.Body.String())
			}
			if got := recorder.Header().Get("Content-Type"); !strings.Contains(got, test.mediaType) {
				t.Errorf("GET %s Content-Type = %q, want it to contain %q", test.path, got, test.mediaType)
			}
			if recorder.Body.Len() == 0 {
				t.Errorf("GET %s returned an empty asset", test.path)
			}
			if got := recorder.Header().Get("Cache-Control"); got != "no-store" {
				t.Errorf("GET %s Cache-Control = %q, want no-store", test.path, got)
			}
		})
	}
}

func TestWorkspaceScriptRendersDynamicTextWithoutHTMLSinks(t *testing.T) {
	handler := NewHandler()
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/assets/app.js", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("GET /assets/app.js status = %d, want %d", recorder.Code, http.StatusOK)
	}
	script := recorder.Body.String()
	for _, marker := range []string{"heading.textContent = title;", "paragraph.textContent = detail;"} {
		if !strings.Contains(script, marker) {
			t.Errorf("app.js is missing safe text rendering %q", marker)
		}
	}
	for _, sink := range []string{"innerHTML", "outerHTML", "insertAdjacentHTML", "document.write"} {
		if strings.Contains(script, sink) {
			t.Errorf("app.js contains unsafe HTML sink %q", sink)
		}
	}
}

func TestWorkspaceFactRemovalRestoresKeyboardFocus(t *testing.T) {
	handler := NewHandler()
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/assets/app.js", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("GET /assets/app.js status = %d, want %d", recorder.Code, http.StatusOK)
	}

	script := recorder.Body.String()
	start := strings.Index(script, `factsList.addEventListener("click",`)
	if start < 0 {
		t.Fatal("fact removal click handler not found")
	}
	end := strings.Index(script[start:], "\n  });")
	if end < 0 {
		t.Fatal("fact removal click handler end not found")
	}
	handlerScript := script[start : start+end]
	remove := strings.Index(handlerScript, ".remove();")
	if remove < 0 {
		t.Fatal("fact row removal not found")
	}
	if !strings.Contains(handlerScript[remove+len(".remove();"):], ".focus();") {
		t.Fatal("fact removal does not restore keyboard focus")
	}
}

func TestWorkspaceRoutesDoNotCaptureUnknownPathsOrAPIRoutes(t *testing.T) {
	handler := NewHandler()
	for _, path := range []string{"/not-a-page", "/api/not-a-route"} {
		t.Run(path, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, path, nil))
			if recorder.Code != http.StatusNotFound {
				t.Fatalf("GET %s status = %d, want %d; body = %q", path, recorder.Code, http.StatusNotFound, recorder.Body.String())
			}
		})
	}
}
