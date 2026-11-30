package httpapi

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/GhandyP/43-negotiation-preparation/internal/agent"
	"github.com/GhandyP/43-negotiation-preparation/internal/domain"
)

const (
	sessionCookieName = "negotiation_session"
	maxRequestBody    = 1 << 20
)

type apiServer struct {
	service NegotiationService
}

type apiError struct {
	Error  string                   `json:"error"`
	Issues []domain.ValidationIssue `json:"issues,omitempty"`
}

func NewHandler() http.Handler {
	return NewHandlerWithService(nil)
}

// NewHandlerWithService builds the server handler with an injectable negotiator.
func NewHandlerWithService(service NegotiationService) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", health)
	api := &apiServer{service: service}
	mux.HandleFunc("GET /{$}", api.workspace)
	mux.HandleFunc("GET /assets/", api.workspaceAsset)
	mux.HandleFunc("/api/negotiations", api.negotiations)
	mux.HandleFunc("/api/negotiations/messages", api.messages)
	mux.HandleFunc("/api/", api.notFound)
	return mux
}

func (a *apiServer) negotiations(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		a.readBrief(w, r)
	case http.MethodPost:
		a.create(w, r)
	default:
		w.Header().Set("Allow", "GET, POST")
		a.writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", nil)
	}
}

func (a *apiServer) create(w http.ResponseWriter, r *http.Request) {
	if !sameOriginLoopback(r) {
		a.writeError(w, http.StatusForbidden, "invalid_origin", nil)
		return
	}
	if r.Context().Err() != nil {
		return
	}

	var input domain.NegotiationInput
	if status, code := decodeJSONBody(w, r, &input); status != 0 {
		a.writeError(w, status, code, nil)
		return
	}
	if issues := errorIssues(input.Validate()); len(issues) != 0 {
		a.writeError(w, http.StatusUnprocessableEntity, "invalid_input", issues)
		return
	}
	if a.service == nil {
		a.writeError(w, http.StatusServiceUnavailable, "service_unavailable", nil)
		return
	}

	sessionID, err := newSessionID()
	if err != nil {
		a.writeError(w, http.StatusInternalServerError, "internal_error", nil)
		return
	}
	brief, err := a.service.Draft(r.Context(), sessionID, input)
	if err != nil {
		a.writeServiceError(w, err)
		return
	}
	if r.Context().Err() != nil {
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    sessionID,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
	})
	a.writeJSON(w, http.StatusCreated, brief)
}

func (a *apiServer) notFound(w http.ResponseWriter, _ *http.Request) {
	a.writeError(w, http.StatusNotFound, "not_found", nil)
}

func (a *apiServer) writeServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, context.Canceled):
		return
	case errors.Is(err, context.DeadlineExceeded):
		a.writeError(w, http.StatusGatewayTimeout, "request_timeout", nil)
	case errors.Is(err, agent.ErrSessionNotFound), errors.Is(err, agent.ErrInvalidSessionID):
		a.writeError(w, http.StatusNotFound, "session_not_found", nil)
	case errors.Is(err, agent.ErrInvalidInput):
		a.writeError(w, http.StatusUnprocessableEntity, "invalid_input", nil)
	case errors.Is(err, agent.ErrGeneratorUnavailable):
		a.writeError(w, http.StatusServiceUnavailable, "service_unavailable", nil)
	default:
		a.writeError(w, http.StatusBadGateway, "generation_failed", nil)
	}
}

func (a *apiServer) writeError(w http.ResponseWriter, status int, code string, issues []domain.ValidationIssue) {
	a.writeJSON(w, status, apiError{Error: code, Issues: issues})
}

func (a *apiServer) writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func decodeJSONBody(w http.ResponseWriter, r *http.Request, destination any) (int, string) {
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || !strings.EqualFold(mediaType, "application/json") {
		return http.StatusUnsupportedMediaType, "unsupported_media_type"
	}

	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxRequestBody))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(destination); err != nil {
		return jsonDecodeError(err)
	}
	var trailing any
	if err := decoder.Decode(&trailing); !errors.Is(err, io.EOF) {
		return jsonDecodeError(err)
	}
	return 0, ""
}

func jsonDecodeError(err error) (int, string) {
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		return http.StatusRequestEntityTooLarge, "request_too_large"
	}
	return http.StatusBadRequest, "invalid_json"
}

func errorIssues(issues []domain.ValidationIssue) []domain.ValidationIssue {
	var result []domain.ValidationIssue
	for _, issue := range issues {
		if issue.Severity == domain.SeverityError {
			result = append(result, issue)
		}
	}
	return result
}

func requestSessionID(r *http.Request) (string, bool) {
	cookie, err := r.Cookie(sessionCookieName)
	if err != nil || strings.TrimSpace(cookie.Value) == "" {
		return "", false
	}
	return cookie.Value, true
}

func newSessionID() (string, error) {
	randomBytes := make([]byte, 32)
	if _, err := rand.Read(randomBytes); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(randomBytes), nil
}

func sameOriginLoopback(r *http.Request) bool {
	rawOrigin := r.Header.Get("Origin")
	if rawOrigin == "" {
		return false
	}
	origin, err := url.Parse(rawOrigin)
	if err != nil || !strings.EqualFold(origin.Scheme, "http") || origin.Host == "" || origin.User != nil || origin.Path != "" || origin.RawQuery != "" || origin.Fragment != "" {
		return false
	}
	originHost, originPort, ok := loopbackAuthority(origin.Host)
	if !ok {
		return false
	}
	requestHost, requestPort, ok := loopbackAuthority(r.Host)
	if !ok || originPort != requestPort {
		return false
	}
	return originHost == requestHost
}

func loopbackAuthority(authority string) (string, string, bool) {
	parsed, err := url.Parse("http://" + authority)
	if err != nil || parsed.Host == "" || parsed.User != nil || parsed.Path != "" || parsed.RawQuery != "" || parsed.Fragment != "" {
		return "", "", false
	}
	host := strings.ToLower(parsed.Hostname())
	if host == "" {
		return "", "", false
	}
	if host != "localhost" {
		ip := net.ParseIP(host)
		if ip == nil || !ip.IsLoopback() {
			return "", "", false
		}
		host = ip.String()
	}
	port := parsed.Port()
	if port == "" {
		port = "80"
	} else {
		portNumber, err := strconv.Atoi(port)
		if err != nil || portNumber < 1 || portNumber > 65535 {
			return "", "", false
		}
		port = strconv.Itoa(portNumber)
	}
	return host, port, true
}

func health(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("{\"status\":\"ok\"}\n"))
}
