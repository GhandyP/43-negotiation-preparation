package httpapi

import (
	"net/http"
)

func (a *apiServer) readBrief(w http.ResponseWriter, r *http.Request) {
	sessionID, ok := requestSessionID(r)
	if !ok {
		a.writeError(w, http.StatusNotFound, "session_not_found", nil)
		return
	}
	if a.service == nil {
		a.writeError(w, http.StatusServiceUnavailable, "service_unavailable", nil)
		return
	}
	brief, err := a.service.GetBrief(sessionID)
	if err != nil {
		a.writeServiceError(w, err)
		return
	}
	a.writeJSON(w, http.StatusOK, brief)
}
