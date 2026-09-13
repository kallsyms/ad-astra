package debugapi

import "net/http"

// Inspection only. Redemption is exercised through the native 0192 request.
func (s *Server) handleBounties(w http.ResponseWriter, r *http.Request) {
	_, c, err := s.questDebugCharacter(r.Context(), r.URL.Query().Get("character_id"))
	if err != nil {
		s.writeError(w, http.StatusBadRequest, err)
		return
	}
	claims, err := s.Store.ListBountyClaims(r.Context(), c.ID)
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, err)
		return
	}
	progress, err := s.Store.ListRewardProgressions(r.Context(), c.ID)
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, err)
		return
	}
	s.writeJSON(w, http.StatusOK, map[string]any{"character_id": c.ID, "claims": claims, "reward_progressions": progress})
}
