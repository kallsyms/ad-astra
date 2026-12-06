package debugapi

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

// AccountAccess supplies only the extra checks needed by account-facing
// operations. Server.Store remains scoped and independently enforces writes.
// ItemOwner distinguishes an unused grant identity from another owner's item;
// it never exposes that foreign item to the response or mutation handler.
type AccountAccess struct {
	AccountID  string
	ItemOwner  func(context.Context, string) (string, error)
	WriteError func(http.ResponseWriter, int, string)
}

type requestError struct {
	status  int
	message string
}

func (e *requestError) Error() string     { return e.message }
func forbidden(message string) error      { return &requestError{http.StatusForbidden, message} }
func invalidRequest(message string) error { return &requestError{http.StatusBadRequest, message} }

func IsSandboxOperation(operation string) bool {
	switch operation {
	case "characters", "items", "quests", "quests/progress", "quests/vendor_actions", "bounties", "bounties/progress", "item_received", "quest_progression", "last_destination", "events", ReloadScriptsOperation:
		return true
	}
	return false
}

type equipItemRequest struct {
	CharacterID   string `json:"character_id"`
	RuntimeKeyHex string `json:"runtime_key_hex"`
	Bucket        string `json:"bucket"`
}
type moveItemRequest struct {
	RuntimeKeyHex string `json:"runtime_key_hex"`
	Container     string `json:"container"`
}
type bountyRemovalRequest struct {
	Action        string `json:"action"`
	CharacterID   string `json:"character_id"`
	RuntimeKeyHex string `json:"runtime_key_hex"`
}

var errTrailingJSON = errors.New("trailing JSON")

func decodeRequestJSON(reader io.Reader, value any, strict bool) error {
	decoder := json.NewDecoder(reader)
	if strict {
		decoder.DisallowUnknownFields()
	}
	if err := decoder.Decode(value); err != nil {
		return err
	}
	if decoder.Decode(new(any)) != io.EOF {
		return errTrailingJSON
	}
	return nil
}

// Validate the same typed value the handler consumes. encoding/json's normal
// case-insensitive matching and duplicate-field merging happen exactly once;
// ignored fields do not acquire authority merely because of their spelling.
func (s *Server) decodeRequest(r *http.Request, value any, strict bool) error {
	if err := decodeRequestJSON(r.Body, value, strict); err != nil {
		if errors.Is(err, errTrailingJSON) {
			return invalidRequest("Trailing JSON")
		}
		return invalidRequest("Invalid JSON")
	}
	return s.validateRequest(r.Context(), value)
}

func (s *Server) validateOwnedRuntimeKey(ctx context.Context, rawKey string, requireExisting bool) error {
	if rawKey == "" {
		return nil
	}
	key, err := normalizeRuntimeKeyHex(rawKey)
	if err != nil {
		return invalidRequest(err.Error())
	}
	owner, err := s.AccountAccess.ItemOwner(ctx, key)
	if err == nil {
		if owner != s.AccountAccess.AccountID {
			return forbidden("runtime item not owned")
		}
		return nil
	}
	if errors.Is(err, sql.ErrNoRows) {
		if requireExisting {
			return invalidRequest("new items must use a server-allocated runtime_key_hex")
		}
		return nil
	}
	return &requestError{http.StatusInternalServerError, "Account unavailable"}
}

func (s *Server) validateIdentities(ctx context.Context, owner, character, session string, keys ...string) error {
	if owner != "" && owner != s.AccountAccess.AccountID {
		return forbidden("account not owned")
	}
	if character != "" {
		if _, err := s.Store.Character(ctx, character); err != nil {
			return forbidden("character not owned")
		}
	}
	if session != "" {
		return forbidden("sandbox dispatch targets the authenticated account automatically")
	}
	for _, key := range keys {
		if err := s.validateOwnedRuntimeKey(ctx, key, false); err != nil {
			return err
		}
	}
	return nil
}

func (s *Server) validateQuery(r *http.Request) error {
	q := r.URL.Query()
	if err := s.validateIdentities(r.Context(), q.Get("account_id"), q.Get("character_id"), q.Get("session_id"), q.Get("runtime_key_hex")); err != nil {
		return err
	}
	return s.validateIdentities(r.Context(), q.Get("owner_account_id"), "", "")
}

func (s *Server) validateRequest(ctx context.Context, value any) error {
	switch request := value.(type) {
	case *lastDestinationRequest:
		return s.validateIdentities(ctx, "", request.CharacterID, "")
	case *questProgressionRequest:
		return s.validateIdentities(ctx, "", request.CharacterID, request.SessionID)
	case *itemReceivedRequest:
		if err := s.validateIdentities(ctx, request.OwnerAccountID, request.CharacterID, request.SessionID); err != nil {
			return err
		}
		return s.validateOwnedRuntimeKey(ctx, request.RuntimeKeyHex, !request.DryRun)
	case *questDebugRequest:
		if err := s.validateIdentities(ctx, request.OwnerAccountID, request.CharacterID, request.SessionID); err != nil {
			return err
		}
		action := normalizeQuestDebugAction(request.Action)
		if err := s.validateOwnedRuntimeKey(ctx, request.RuntimeKeyHex, !request.DryRun && action == "add"); err != nil {
			return err
		}
		return s.validateOwnedRuntimeKey(ctx, request.NewRuntimeKeyHex, !request.DryRun && action == "next_step")
	case *db.QuestProgressMutation:
		return s.validateIdentities(ctx, "", request.CharacterID, "", request.RuntimeKeyHex)
	case *bountyRemovalRequest:
		return s.validateIdentities(ctx, "", request.CharacterID, "", request.RuntimeKeyHex)
	case *eventRequest:
		if err := s.validateIdentities(ctx, "", "", request.SessionID); err != nil {
			return err
		}
		return s.validateEvent(ctx, request)
	default:
		return invalidRequest("Unknown sandbox request")
	}
}

func (s *Server) validateEvent(ctx context.Context, event *eventRequest) error {
	event.Type = strings.TrimSpace(event.Type)
	var payload any
	switch event.Type {
	case "grant_item":
		payload = new(db.GrantItemInput)
	case "equip_item":
		payload = new(equipItemRequest)
	case "move_item":
		payload = new(moveItemRequest)
	default:
		return invalidRequest("Raw packet/event injection is not an account API")
	}
	if len(event.Payload) == 0 {
		event.Payload = json.RawMessage(`{}`)
	}
	if err := decodeRequestJSON(bytes.NewReader(event.Payload), payload, false); err != nil {
		return invalidRequest("Invalid JSON")
	}
	var err error
	switch request := payload.(type) {
	case *db.GrantItemInput:
		err = s.validateIdentities(ctx, request.OwnerAccountID, request.CharacterID, "")
		if err == nil && request.SelectedRef != nil {
			err = s.validateIdentities(ctx, "", request.SelectedRef.CharacterID, "")
		}
		if err == nil {
			err = s.validateOwnedRuntimeKey(ctx, request.RuntimeKeyHex, true)
		}
		if err == nil && request.SelectedRef != nil {
			err = s.validateOwnedRuntimeKey(ctx, request.SelectedRef.RuntimeKeyHex, true)
		}
		if err == nil {
			definition, e := debugGrantDefinition(request.PublicHash, request.RawBAPKind, debugUint16Param{})
			if e != nil {
				return invalidRequest(e.Error())
			}
			if request.Bucket == "" {
				request.Bucket = investment.BucketName(definition.BucketHash)
			}
			if request.Bucket == "" || investment.BucketHash(request.Bucket) != definition.BucketHash {
				return invalidRequest("item definition does not belong to the requested bucket")
			}
			request.PublicHash, request.RawBAPKind = int64(definition.Hash), int(definition.RawKind)
		}
	case *equipItemRequest:
		err = s.validateIdentities(ctx, "", request.CharacterID, "", request.RuntimeKeyHex)
	case *moveItemRequest:
		err = s.validateIdentities(ctx, "", "", "", request.RuntimeKeyHex)
	}
	if err != nil {
		return err
	}
	// Persist and dispatch only this same typed representation. In particular,
	// duplicate/case-variant nested objects cannot be merged differently later.
	event.Payload, err = json.Marshal(payload)
	return err
}
