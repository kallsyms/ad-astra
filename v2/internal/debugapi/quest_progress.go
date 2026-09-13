package debugapi

import (
	"encoding/json"
	"net/http"

	"github.com/kallsyms/d1-server/v2/internal/bap"
	"github.com/kallsyms/d1-server/v2/internal/db"
	"github.com/kallsyms/d1-server/v2/internal/investment"
)

func (s *Server) handleQuestProgress(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		_, character, err := s.questDebugCharacter(r.Context(), r.URL.Query().Get("character_id"))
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
		for _, item := range items {
			if item.Bucket != "quest" && item.Bucket != "bounty" {
				continue
			}
			if def, ok := investment.QuestByRawKind(uint16(item.RawBAPKind)); ok {
				definitions = append(definitions, map[string]any{"runtime_key_hex": item.RuntimeKeyHex, "definition": def})
			}
		}
		s.writeJSON(w, http.StatusOK, map[string]any{"character_id": character.ID, "quests": states, "definitions": definitions})
		return
	}
	var request db.QuestProgressMutation
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&request); err != nil {
		s.writeError(w, http.StatusBadRequest, err)
		return
	}
	_, character, err := s.questDebugCharacter(r.Context(), request.CharacterID)
	if err != nil {
		s.writeError(w, http.StatusBadRequest, err)
		return
	}
	request.CharacterID = character.ID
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
