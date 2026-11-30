package debugapi

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strings"

	"github.com/kallsyms/ad-astra/v2/internal/bap"
)

type eventRequest struct {
	Type      string          `json:"type"`
	SessionID string          `json:"session_id"`
	Payload   json.RawMessage `json:"payload"`
}

func (s *Server) handleEvent(w http.ResponseWriter, r *http.Request) {
	var req eventRequest
	if err := s.decodeJSON(r, &req, false); err != nil {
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
		result["error"] = err.Error()
		if persisted, _ := result["persisted"].(bool); persisted {
			status = "persisted_dispatch_failed"
		}
	}
	// The audit row tracks delivery; the result separately records whether the
	// mutation committed. Preserve the existing delivery-status schema.
	result["status"] = status
	deliveryStatus := status
	if status == "persisted_dispatch_failed" {
		deliveryStatus = "failed"
	}
	resultJSON, _ := json.Marshal(result)
	if markErr := s.Store.MarkDebugEvent(r.Context(), eventID, deliveryStatus, string(resultJSON)); markErr != nil {
		slog.Warn("failed to update debug event", "event_id", eventID, "err", markErr)
	}
	if err != nil && status == "failed" {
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
		result["persisted"] = true
	case "equip_item":
		item, err := s.applyEquipItem(ctx, req.Payload)
		if err != nil {
			return result, err
		}
		result["item"] = item
		result["persisted"] = true
	case "move_item":
		item, err := s.applyMoveItem(ctx, req.Payload)
		if err != nil {
			return result, err
		}
		result["item"] = item
		result["persisted"] = true
	}
	if s.Dispatcher == nil {
		result["sessions"] = 0
		result["sent"] = false
		return result, nil
	}
	dispatchResult, err := s.Dispatcher.DispatchDebugEvent(ctx, bap.DebugEvent{
		ID:        eventID,
		Type:      req.Type,
		SessionID: req.SessionID,
		Payload:   req.Payload,
	})
	if err != nil {
		result["sent"] = false
		return result, err
	}
	result["sent"] = true
	for key, value := range dispatchResult {
		result[key] = value
	}
	return result, nil
}

func (s *Server) dispatchAndRecordDebugEvent(ctx context.Context, eventType, sessionID string, payload any) (map[string]any, error) {
	result := map[string]any{"requested": true, "sent": false, "type": eventType}
	raw, err := json.Marshal(payload)
	if err != nil {
		result["error"] = err.Error()
		return result, err
	}
	eventID, err := s.Store.InsertDebugEvent(ctx, eventType, sessionID, string(raw))
	if err != nil {
		result["error"] = err.Error()
		return result, err
	}
	result["event_id"] = eventID
	status := "sent"
	if s.Dispatcher == nil {
		result["sessions"] = 0
	} else {
		dispatchResult, err := s.Dispatcher.DispatchDebugEvent(ctx, bap.DebugEvent{
			ID:        eventID,
			Type:      eventType,
			SessionID: sessionID,
			Payload:   raw,
		})
		if err != nil {
			status = "failed"
			result["error"] = err.Error()
		} else {
			result["sent"] = true
			for key, value := range dispatchResult {
				result[key] = value
			}
		}
	}
	resultJSON, _ := json.Marshal(result)
	if markErr := s.Store.MarkDebugEvent(ctx, eventID, status, string(resultJSON)); markErr != nil {
		slog.Warn("failed to update debug event", "event_id", eventID, "err", markErr)
	}
	if errText, ok := result["error"].(string); ok && errText != "" {
		return result, fmt.Errorf("%s", errText)
	}
	return result, nil
}
