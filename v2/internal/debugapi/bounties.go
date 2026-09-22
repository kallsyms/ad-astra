package debugapi

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/kallsyms/ad-astra/v2/internal/bap"
	"github.com/kallsyms/ad-astra/v2/internal/db"
)

// Sandbox removal does not redeem a bounty. Claims still use native 0192.
func (s *Server) handleBounties(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		s.removeBounty(w, r)
		return
	}
	_, c, err := s.debugCharacterAccount(r.Context(), r.URL.Query().Get("character_id"))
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
	items, err := s.Store.ItemsForCharacter(r.Context(), c.ID)
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, err)
		return
	}
	bounties := []db.Item{}
	for _, item := range items {
		if item.Bucket == "bounty" {
			bounties = append(bounties, item)
		}
	}
	s.writeJSON(w, http.StatusOK, map[string]any{"character_id": c.ID, "bounties": bounties, "claims": claims, "reward_progressions": progress})
}

func (s *Server) removeBounty(w http.ResponseWriter, r *http.Request) {
	var request struct {
		Action        string `json:"action"`
		CharacterID   string `json:"character_id"`
		RuntimeKeyHex string `json:"runtime_key_hex"`
	}
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&request); err != nil {
		s.writeError(w, http.StatusBadRequest, err)
		return
	}
	if request.Action != "delete" && request.Action != "remove" {
		s.writeError(w, http.StatusBadRequest, fmt.Errorf("action must be delete or remove"))
		return
	}
	_, character, err := s.debugCharacterAccount(r.Context(), request.CharacterID)
	if err != nil {
		s.writeError(w, http.StatusBadRequest, err)
		return
	}
	item, err := s.Store.ItemByRuntimeKey(r.Context(), request.RuntimeKeyHex)
	if err != nil || item.CharacterID != character.ID || item.OwnerAccountID != character.AccountID || item.Bucket != "bounty" {
		s.writeError(w, http.StatusBadRequest, fmt.Errorf("owned bounty on the requested character required"))
		return
	}
	removed, err := s.Store.DeleteItemByRuntimeKey(r.Context(), item.RuntimeKeyHex)
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, err)
		return
	}
	result := map[string]any{"persisted": true, "removed": removed, "delivery": map[string]any{"sessions": 0}}
	if s.Dispatcher != nil {
		payload, _ := json.Marshal(map[string]any{"character_id": character.ID})
		delivery, err := s.Dispatcher.DispatchDebugEvent(r.Context(), bap.DebugEvent{Type: "api_inventory_sync", Payload: payload})
		if err != nil {
			result["delivery_error"] = err.Error()
		} else {
			result["delivery"] = delivery
		}
	}
	s.writeJSON(w, http.StatusOK, result)
}
