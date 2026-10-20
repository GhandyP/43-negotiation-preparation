package httpapi

import (
	"net/http"
	"strings"

	"github.com/GhandyP/43-negotiation-preparation/internal/domain"
)

type messageRequest struct {
	Message string `json:"message"`
}

func (a *apiServer) messages(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		a.writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", nil)
		return
	}
	if !sameOriginLoopback(r) {
		a.writeError(w, http.StatusForbidden, "invalid_origin", nil)
		return
	}
	if r.Context().Err() != nil {
		return
	}
	sessionID, ok := requestSessionID(r)
	if !ok {
		a.writeError(w, http.StatusNotFound, "session_not_found", nil)
		return
	}

	var payload messageRequest
	if status, code := decodeJSONBody(w, r, &payload); status != 0 {
		a.writeError(w, status, code, nil)
		return
	}
	if strings.TrimSpace(payload.Message) == "" {
		a.writeError(w, http.StatusUnprocessableEntity, "invalid_input", []domain.ValidationIssue{{
			Field: "message", Code: "required", Severity: domain.SeverityError,
		}})
		return
	}
	if a.service == nil {
		a.writeError(w, http.StatusServiceUnavailable, "service_unavailable", nil)
		return
	}

	brief, err := a.service.Refine(r.Context(), sessionID, payload.Message)
	if err != nil {
		a.writeServiceError(w, err)
		return
	}
	if r.Context().Err() != nil {
		return
	}
	a.writeJSON(w, http.StatusOK, brief)
}
