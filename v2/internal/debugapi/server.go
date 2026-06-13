package debugapi

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strings"

	"github.com/kallsyms/d1-server/v2/internal/bap"
	"github.com/kallsyms/d1-server/v2/internal/db"
)

type Dispatcher interface {
	Sessions() []bap.SessionInfo
	DispatchDebugEvent(context.Context, bap.DebugEvent) (map[string]any, error)
}

type Server struct {
	Store      *db.Store
	Dispatcher Dispatcher
}

type eventRequest struct {
	Type      string          `json:"type"`
	SessionID string          `json:"session_id"`
	Payload   json.RawMessage `json:"payload"`
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimSuffix(r.URL.Path, "/")
	switch {
	case r.Method == http.MethodGet && path == "/debug/health":
		s.writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	case r.Method == http.MethodGet && path == "/debug/sessions":
		s.handleSessions(w, r)
	case r.Method == http.MethodGet && path == "/debug/accounts":
		s.handleAccounts(w, r)
	case r.Method == http.MethodGet && path == "/debug/characters":
		s.handleCharacters(w, r)
	case r.Method == http.MethodGet && path == "/debug/items":
		s.handleItems(w, r)
	case r.Method == http.MethodPost && path == "/debug/events":
		s.handleEvent(w, r)
	default:
		http.NotFound(w, r)
	}
}

func (s *Server) handleSessions(w http.ResponseWriter, r *http.Request) {
	if s.Dispatcher == nil {
		s.writeJSON(w, http.StatusOK, []bap.SessionInfo{})
		return
	}
	s.writeJSON(w, http.StatusOK, s.Dispatcher.Sessions())
}

func (s *Server) handleAccounts(w http.ResponseWriter, r *http.Request) {
	accounts, err := s.Store.ListAccounts(r.Context())
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, err)
		return
	}
	s.writeJSON(w, http.StatusOK, accounts)
}

func (s *Server) handleCharacters(w http.ResponseWriter, r *http.Request) {
	characters, err := s.Store.ListCharacters(r.Context())
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, err)
		return
	}
	s.writeJSON(w, http.StatusOK, characters)
}

func (s *Server) handleItems(w http.ResponseWriter, r *http.Request) {
	items, err := s.Store.ListItems(r.Context())
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, err)
		return
	}
	s.writeJSON(w, http.StatusOK, items)
}

func (s *Server) handleEvent(w http.ResponseWriter, r *http.Request) {
	var req eventRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		s.writeError(w, http.StatusBadRequest, err)
		return
	}
	req.Type = strings.TrimSpace(req.Type)
	if req.Type == "" {
		s.writeError(w, http.StatusBadRequest, fmt.Errorf("event type is required"))
		return
	}
	if len(req.Payload) == 0 {
		req.Payload = json.RawMessage(`{}`)
	}
	eventID, err := s.Store.InsertDebugEvent(r.Context(), req.Type, req.SessionID, string(req.Payload))
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, err)
		return
	}
	result, err := s.applyEvent(r.Context(), eventID, req)
	status := "sent"
	if err != nil {
		status = "failed"
		result = map[string]any{"error": err.Error()}
	}
	resultJSON, _ := json.Marshal(result)
	if markErr := s.Store.MarkDebugEvent(r.Context(), eventID, status, string(resultJSON)); markErr != nil {
		slog.Warn("failed to update debug event", "event_id", eventID, "err", markErr)
	}
	if err != nil {
		s.writeError(w, http.StatusBadRequest, err)
		return
	}
	s.writeJSON(w, http.StatusAccepted, map[string]any{"id": eventID, "status": status, "result": result})
}

func (s *Server) applyEvent(ctx context.Context, eventID int64, req eventRequest) (map[string]any, error) {
	result := map[string]any{"event_id": eventID, "type": req.Type}
	switch req.Type {
	case "grant_item":
		item, err := s.applyGrantItem(ctx, req.Payload)
		if err != nil {
			return result, err
		}
		result["item"] = item
	case "equip_item":
		item, err := s.applyEquipItem(ctx, req.Payload)
		if err != nil {
			return result, err
		}
		result["item"] = item
	case "move_item":
		item, err := s.applyMoveItem(ctx, req.Payload)
		if err != nil {
			return result, err
		}
		result["item"] = item
	}
	if s.Dispatcher == nil {
		result["sessions"] = 0
		return result, nil
	}
	dispatchResult, err := s.Dispatcher.DispatchDebugEvent(ctx, bap.DebugEvent{
		ID:        eventID,
		Type:      req.Type,
		SessionID: req.SessionID,
		Payload:   req.Payload,
	})
	if err != nil {
		return result, err
	}
	for key, value := range dispatchResult {
		result[key] = value
	}
	return result, nil
}

func (s *Server) applyGrantItem(ctx context.Context, payload json.RawMessage) (db.Item, error) {
	var input db.GrantItemInput
	if err := json.Unmarshal(payload, &input); err != nil {
		return db.Item{}, err
	}
	account, character, err := s.Store.SelectedAccount(ctx)
	if err != nil {
		return db.Item{}, err
	}
	if input.OwnerAccountID == "" {
		input.OwnerAccountID = account.ID
	}
	if input.CharacterID == "" {
		input.CharacterID = character.ID
	}
	if input.Container == "" {
		input.Container = "backpack"
	}
	if input.Bucket == "" {
		input.Bucket = "primary"
	}
	if input.RuntimeKeyHex == "" {
		return db.Item{}, fmt.Errorf("payload.runtime_key_hex is required")
	}
	return s.Store.GrantItem(ctx, input)
}

func (s *Server) applyEquipItem(ctx context.Context, payload json.RawMessage) (db.Item, error) {
	var input struct {
		CharacterID   string `json:"character_id"`
		RuntimeKeyHex string `json:"runtime_key_hex"`
		Bucket        string `json:"bucket"`
	}
	if err := json.Unmarshal(payload, &input); err != nil {
		return db.Item{}, err
	}
	if input.RuntimeKeyHex == "" {
		return db.Item{}, fmt.Errorf("payload.runtime_key_hex is required")
	}
	item, err := s.Store.ItemByRuntimeKey(ctx, input.RuntimeKeyHex)
	if err != nil {
		return db.Item{}, err
	}
	if input.CharacterID == "" {
		_, character, err := s.Store.SelectedAccount(ctx)
		if err != nil {
			return db.Item{}, err
		}
		input.CharacterID = character.ID
	}
	if input.Bucket == "" {
		input.Bucket = item.Bucket
	}
	if err := s.Store.EquipItem(ctx, input.CharacterID, input.RuntimeKeyHex, input.Bucket); err != nil {
		return db.Item{}, err
	}
	return s.Store.ItemByRuntimeKey(ctx, input.RuntimeKeyHex)
}

func (s *Server) applyMoveItem(ctx context.Context, payload json.RawMessage) (db.Item, error) {
	var input struct {
		RuntimeKeyHex string `json:"runtime_key_hex"`
		Container     string `json:"container"`
	}
	if err := json.Unmarshal(payload, &input); err != nil {
		return db.Item{}, err
	}
	if input.RuntimeKeyHex == "" {
		return db.Item{}, fmt.Errorf("payload.runtime_key_hex is required")
	}
	if input.Container == "" {
		return db.Item{}, fmt.Errorf("payload.container is required")
	}
	if err := s.Store.MoveItem(ctx, input.RuntimeKeyHex, input.Container); err != nil {
		return db.Item{}, err
	}
	return s.Store.ItemByRuntimeKey(ctx, input.RuntimeKeyHex)
}

func (s *Server) writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func (s *Server) writeError(w http.ResponseWriter, status int, err error) {
	s.writeJSON(w, status, map[string]any{"error": err.Error()})
}
