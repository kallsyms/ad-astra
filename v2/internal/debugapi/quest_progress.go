package debugapi

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/kallsyms/ad-astra/v2/internal/bap"
	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func (s *Server) handleQuestProgress(w http.ResponseWriter, r *http.Request, bountyOnly bool) {
	if r.Method == http.MethodGet {
		_, character, err := s.debugCharacterAccount(r.Context(), r.URL.Query().Get("character_id"))
		if err != nil {
			s.writeError(w, http.StatusBadRequest, err)
			return
		}
		states, err := s.Store.ListQuestProgress(r.Context(), character.ID)
		if err != nil {
			s.writeError(w, http.StatusInternalServerError, err)
			return
		}
		items, err := s.Store.ItemsForCharacter(r.Context(), character.ID)
		if err != nil {
			s.writeError(w, http.StatusInternalServerError, err)
			return
		}
		definitions := []map[string]any{}
		bountyKeys := map[string]bool{}
		for _, item := range items {
			if item.Bucket == "bounty" {
				bountyKeys[item.RuntimeKeyHex] = true
			}
			if bountyOnly && item.Bucket != "bounty" {
				continue
			}
			if item.Bucket != "quest" && item.Bucket != "bounty" {
				continue
			}
			if def, ok := investment.QuestByRawKind(uint16(item.RawBAPKind)); ok {
				definitions = append(definitions, map[string]any{"runtime_key_hex": item.RuntimeKeyHex, "definition": def})
			}
		}
		if bountyOnly {
			filtered := []db.QuestProgress{}
			for _, state := range states {
				if bountyKeys[state.RuntimeKeyHex] {
					filtered = append(filtered, state)
				}
			}
			states = filtered
		}
		s.writeJSON(w, http.StatusOK, map[string]any{"character_id": character.ID, "quests": states, "definitions": definitions})
		return
	}
	var request db.QuestProgressMutation
	if err := s.decodeRequest(r, &request, true); err != nil {
		s.writeError(w, http.StatusBadRequest, err)
		return
	}
	_, character, err := s.debugCharacterAccount(r.Context(), request.CharacterID)
	if err != nil {
		s.writeError(w, http.StatusBadRequest, err)
		return
	}
	request.CharacterID = character.ID
	if request.RuntimeKeyHex != "" {
		runtimeKeyHex, err := normalizeRuntimeKeyHex(request.RuntimeKeyHex)
		if err != nil {
			s.writeError(w, http.StatusBadRequest, err)
			return
		}
		request.RuntimeKeyHex = runtimeKeyHex
	}
	if bountyOnly {
		item, err := s.Store.ItemByRuntimeKey(r.Context(), request.RuntimeKeyHex)
		if err != nil || item.CharacterID != character.ID || item.OwnerAccountID != character.AccountID || item.Bucket != "bounty" {
			s.writeError(w, http.StatusBadRequest, fmt.Errorf("owned bounty on the requested character required"))
			return
		}
	}
	state, applied, err := s.Store.ApplyQuestProgress(r.Context(), request)
	if err != nil {
		s.writeError(w, http.StatusBadRequest, err)
		return
	}
	result := map[string]any{"persisted": true, "applied": applied, "quest": state, "delivery": map[string]any{"sessions": 0}}
	if s.Dispatcher != nil {
		payload, _ := json.Marshal(map[string]any{"character_id": character.ID})
		delivery, err := s.Dispatcher.DispatchDebugEvent(r.Context(), bap.DebugEvent{Type: "quest_progress_sync", Payload: payload})
		if err != nil {
			// Don't imply the DB write rolled back. A same-event retry resends
			// current state without another award; login also restores it.
			result["delivery_error"] = err.Error()
		} else {
			result["delivery"] = delivery
		}
	}
	s.writeJSON(w, http.StatusOK, result)
}
