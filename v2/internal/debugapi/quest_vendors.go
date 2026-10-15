package debugapi

import (
	"fmt"
	"net/http"
	"strconv"
)

// The native 0388 request remains the gameplay mutation. This read-only view
// exposes the exact same persisted eligibility decision for inspection.
func (s *Server) handleQuestVendorActions(w http.ResponseWriter, r *http.Request) {
	account, character, err := s.debugCharacterAccount(r.Context(), r.URL.Query().Get("character_id"))
	if err != nil {
		s.writeError(w, http.StatusBadRequest, err)
		return
	}
	vendor, err := strconv.Atoi(r.URL.Query().Get("vendor"))
	if err != nil || vendor < 0 || vendor > 127 {
		s.writeError(w, http.StatusBadRequest, fmt.Errorf("vendor must be a native index from 0 through 127"))
		return
	}
	actions, err := s.Store.ListQuestVendorActions(r.Context(), account.ID, character.ID, vendor)
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, err)
		return
	}
	s.writeJSON(w, http.StatusOK, map[string]any{"character_id": character.ID, "vendor": vendor, "actions": actions})
}
