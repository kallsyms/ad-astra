package debugapi

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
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

type cutscenePlayRequest struct {
	Cutscene  string `json:"cutscene"`
	SessionID string `json:"session_id"`
	DryRun    bool   `json:"dry_run"`
}

type itemReceivedRequest struct {
	CharacterID                  string              `json:"character_id"`
	OwnerAccountID               string              `json:"owner_account_id"`
	RuntimeKeyHex                string              `json:"runtime_key_hex"`
	PublicHash                   int64               `json:"public_hash"`
	RawBAPKind                   debugUint16Param    `json:"raw_bap_kind"`
	CompactItemKind              debugUint16Param    `json:"compact_item_kind"`
	Name                         string              `json:"name"`
	Bucket                       string              `json:"bucket"`
	Container                    string              `json:"container"`
	PowerLevel                   int                 `json:"power_level"`
	Quantity                     int                 `json:"quantity"`
	StackCount                   int                 `json:"stack_count"`
	Locked                       bool                `json:"locked"`
	Plugs                        []db.GrantPlugInput `json:"plugs"`
	Marker                       string              `json:"marker"`
	Sequence                     debugUint32Param    `json:"sequence"`
	SelectedReferenceMode        string              `json:"selected_reference_mode"`
	SelectedReferenceCount       debugUint32Param    `json:"selected_reference_count"`
	SelectedSlot                 *int                `json:"selected_slot"`
	DispatchGeneratedCompletion  bool                `json:"dispatch_generated_completion"`
	GeneratedContext             debugUint32Param    `json:"generated_context"`
	SessionID                    string              `json:"session_id"`
	DryRun                       bool                `json:"dry_run"`
	DispatchConstructedInventory bool                `json:"dispatch_constructed_inventory"`
}

type lastDestinationRequest struct {
	CharacterID     string `json:"character_id"`
	Destination     string `json:"destination"`
	OrbitBackground string `json:"orbit_background"`
	DryRun          bool   `json:"dry_run"`
}

type questProgressionRequest struct {
	CharacterID                 string           `json:"character_id"`
	Quest                       string           `json:"quest"`
	Marker                      string           `json:"marker"`
	Step                        string           `json:"step"`
	Sequence                    debugUint32Param `json:"sequence"`
	SkipCompanionState          bool             `json:"skip_companion_state"`
	DispatchGeneratedCompletion bool             `json:"dispatch_generated_completion"`
	GeneratedContext            debugUint32Param `json:"generated_context"`
	SessionID                   string           `json:"session_id"`
	DryRun                      bool             `json:"dry_run"`
}

type questDebugRequest struct {
	Action                 string           `json:"action"`
	CharacterID            string           `json:"character_id"`
	OwnerAccountID         string           `json:"owner_account_id"`
	RuntimeKeyHex          string           `json:"runtime_key_hex"`
	NewRuntimeKeyHex       string           `json:"new_runtime_key_hex"`
	Quest                  string           `json:"quest"`
	PublicHash             debugUint32Param `json:"public_hash"`
	RawBAPKind             debugUint16Param `json:"raw_bap_kind"`
	CompactItemKind        debugUint16Param `json:"compact_item_kind"`
	WireID                 debugUint16Param `json:"wire_id"`
	TailSelector           debugUint16Param `json:"tail_selector"`
	Name                   string           `json:"name"`
	SelectedReferenceCount debugUint32Param `json:"selected_reference_count"`
	SelectedSlot           *int             `json:"selected_slot"`
	Meta0                  *int             `json:"meta0"`
	Meta1                  *int             `json:"meta1"`
	Meta2                  *int             `json:"meta2"`
	Sequence               debugUint32Param `json:"sequence"`
	SessionID              string           `json:"session_id"`
	DryRun                 bool             `json:"dry_run"`
	Dispatch               *bool            `json:"dispatch"`
}

type rahoolDecryptRequest struct {
	CharacterID            string           `json:"character_id"`
	EngramRuntimeKeyHex    string           `json:"engram_runtime_key_hex"`
	DecryptedRuntimeKeyHex string           `json:"decrypted_runtime_key_hex"`
	DecryptedRawBAPKind    debugUint16Param `json:"decrypted_raw_bap_kind"`
	RawBAPKind             debugUint16Param `json:"raw_bap_kind"`
	PublicHash             int64            `json:"public_hash"`
	Name                   string           `json:"name"`
	Bucket                 string           `json:"bucket"`
	Container              string           `json:"container"`
	StackCount             int              `json:"stack_count"`
	Marker                 string           `json:"marker"`
	Sequence               debugUint32Param `json:"sequence"`
	SessionID              string           `json:"session_id"`
	DryRun                 bool             `json:"dry_run"`
}

type debugUint16Param struct {
	Value uint16
	Set   bool
}

type debugUint32Param struct {
	Value uint32
	Set   bool
}

func (p *debugUint16Param) UnmarshalJSON(raw []byte) error {
	parsed, set, err := parseDebugUintParam(raw, 16)
	if err != nil || !set {
		return err
	}
	p.Value = uint16(parsed)
	p.Set = true
	return nil
}

func (p *debugUint32Param) UnmarshalJSON(raw []byte) error {
	parsed, set, err := parseDebugUintParam(raw, 32)
	if err != nil || !set {
		return err
	}
	p.Value = uint32(parsed)
	p.Set = true
	return nil
}

func parseDebugUintParam(raw []byte, bitSize int) (uint64, bool, error) {
	text := strings.TrimSpace(string(raw))
	if text == "" || text == "null" {
		return 0, false, nil
	}
	var parsed uint64
	var err error
	if strings.HasPrefix(text, `"`) {
		var value string
		if err := json.Unmarshal(raw, &value); err != nil {
			return 0, false, err
		}
		if strings.TrimSpace(value) == "" {
			return 0, false, nil
		}
		parsed, err = parseFlexibleUint(value, bitSize)
	} else {
		parsed, err = strconv.ParseUint(text, 10, bitSize)
	}
	if err != nil {
		return 0, false, err
	}
	return parsed, true, nil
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
	case (r.Method == http.MethodGet || r.Method == http.MethodPost) && path == "/debug/quests":
		s.handleQuests(w, r)
	case r.Method == http.MethodPost && path == "/debug/events":
		s.handleEvent(w, r)
	case r.Method == http.MethodPost && path == "/debug/cutscene_play":
		s.handleCutscenePlay(w, r)
	case r.Method == http.MethodPost && path == "/debug/item_received":
		s.handleItemReceived(w, r)
	case r.Method == http.MethodPost && path == "/debug/last_destination":
		s.handleLastDestination(w, r)
	case r.Method == http.MethodPost && path == "/debug/quest_progression":
		s.handleQuestProgression(w, r)
	case r.Method == http.MethodPost && path == "/debug/rahool_decrypt":
		s.handleRahoolDecrypt(w, r)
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

type questDebugDefinition struct {
	RawBAPKind      int    `json:"raw_bap_kind"`
	RawBAPKindHex   string `json:"raw_bap_kind_hex"`
	PublicHash      uint32 `json:"public_hash"`
	PublicHashHex   string `json:"public_hash_hex"`
	Name            string `json:"name"`
	TailSelector    uint16 `json:"tail_selector"`
	TailSelectorHex string `json:"tail_selector_hex"`
	SelectedSlot    int    `json:"selected_slot"`
}

type questDebugRecord struct {
	CharacterID            string                    `json:"character_id"`
	RuntimeKeyHex          string                    `json:"runtime_key_hex"`
	PublicHash             int64                     `json:"public_hash"`
	PublicHashHex          string                    `json:"public_hash_hex,omitempty"`
	RawBAPKind             int                       `json:"raw_bap_kind"`
	RawBAPKindHex          string                    `json:"raw_bap_kind_hex"`
	Name                   string                    `json:"name"`
	Bucket                 string                    `json:"bucket,omitempty"`
	Container              string                    `json:"container,omitempty"`
	SelectedSlot           *int                      `json:"selected_slot,omitempty"`
	SelectedReferenceCount *int                      `json:"selected_reference_count,omitempty"`
	SelectedReference      *db.SelectedItemReference `json:"selected_reference,omitempty"`
	Definition             *questDebugDefinition     `json:"definition,omitempty"`
}

type preparedQuestDebugMutation struct {
	Action           string
	Character        db.Character
	ParentKeyHex     string
	Sequence         uint32
	Dispatch         bool
	ItemInput        *db.GrantItemInput
	SelectedRefInput *db.SelectedItemReferenceInput
	OldRuntimeKeyHex string
	Existing         *questDebugRecord
	BundleInput      bap.QuestUpdateBundleInput
	StateMutations   []any
}

func (s *Server) handleQuests(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		character, records, err := s.questDebugRecordsForRequest(r.Context(), r.URL.Query().Get("character_id"))
		if err != nil {
			s.writeError(w, http.StatusBadRequest, err)
			return
		}
		s.writeJSON(w, http.StatusOK, map[string]any{
			"character_id":       character.ID,
			"quests":             records,
			"known_quest_kinds":  questDebugKnownDefinitions(),
			"packet_update_path": "server-to-client BAP 0x7b p4 resource-list under 0x4000000007bad13f",
		})
		return
	}

	var req questDebugRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		s.writeError(w, http.StatusBadRequest, err)
		return
	}
	action := normalizeQuestDebugAction(req.Action)
	if action == "" {
		s.writeError(w, http.StatusBadRequest, fmt.Errorf("unsupported quest action %q", req.Action))
		return
	}
	if action == "list" {
		character, records, err := s.questDebugRecordsForRequest(r.Context(), req.CharacterID)
		if err != nil {
			s.writeError(w, http.StatusBadRequest, err)
			return
		}
		s.writeJSON(w, http.StatusOK, map[string]any{
			"status":       "ok",
			"character_id": character.ID,
			"quests":       records,
		})
		return
	}

	prepared, err := s.prepareQuestDebugMutation(r.Context(), req, action)
	if err != nil {
		s.writeError(w, http.StatusBadRequest, err)
		return
	}
	packetPlan, err := questUpdatePacketPlan(prepared.BundleInput)
	if err != nil {
		s.writeError(w, http.StatusBadRequest, err)
		return
	}
	if !req.DryRun && !req.Sequence.Set {
		markQuestUpdatePacketPlanLiveAllocated(packetPlan, prepared.Sequence)
	}
	dispatchSequenceValue := debugQuestResponseSequenceValue(req.DryRun, req.Sequence.Set, prepared.Sequence)
	result := map[string]any{
		"status":           "dry_run",
		"dry_run":          req.DryRun,
		"action":           prepared.Action,
		"character_id":     prepared.Character.ID,
		"sequence":         dispatchSequenceValue,
		"packet_plan":      packetPlan,
		"state_mutations":  prepared.StateMutations,
		"known_incomplete": questUpdateKnownIncomplete(),
		"dispatch": map[string]any{
			"requested": !req.DryRun && prepared.Dispatch,
			"sent":      false,
			"sequence":  dispatchSequenceValue,
		},
	}
	if prepared.Existing != nil {
		result["existing_quest"] = prepared.Existing
	}
	if req.DryRun {
		slog.Info("debug quests dry-run",
			"action", prepared.Action,
			"character_id", prepared.Character.ID,
			"old_runtime_key", prepared.BundleInput.OldRuntimeKeyHex,
			"runtime_key", prepared.BundleInput.RuntimeKeyHex,
			"raw_bap_kind", fmt.Sprintf("0x%04x", prepared.BundleInput.RawBAPKind),
			"packet_id", "0x7b",
			"payload_len", packetPlan["payload_len"],
			"payload_sha256", packetPlan["payload_sha256"])
		s.writeJSON(w, http.StatusOK, result)
		return
	}

	if prepared.ItemInput != nil {
		item, err := s.Store.GrantItem(r.Context(), *prepared.ItemInput)
		if err != nil {
			s.writeError(w, http.StatusInternalServerError, err)
			return
		}
		result["item"] = item
		if selectedReference, err := s.Store.SelectedItemReference(r.Context(), prepared.ItemInput.CharacterID, prepared.ItemInput.RuntimeKeyHex); err == nil {
			result["selected_reference"] = selectedReference
		}
	}
	if prepared.OldRuntimeKeyHex != "" {
		removed, err := s.Store.DeleteItemByRuntimeKey(r.Context(), prepared.OldRuntimeKeyHex)
		if err != nil {
			s.writeError(w, http.StatusInternalServerError, err)
			return
		}
		result["old_runtime_removed"] = removed
	}

	if prepared.Dispatch {
		dispatchSequence := uint32(0)
		if req.Sequence.Set {
			dispatchSequence = prepared.Sequence
		}
		eventPayload := questUpdateEventPayload(prepared.BundleInput, dispatchSequence)
		dispatch, err := s.dispatchAndRecordDebugEvent(r.Context(), "quest_update_bundle", req.SessionID, eventPayload)
		dispatch["sequence"] = dispatchSequenceValue
		result["dispatch"] = dispatch
		if err != nil {
			result["status"] = "persisted_dispatch_failed"
			result["error"] = err.Error()
			s.writeJSON(w, http.StatusAccepted, result)
			return
		}
		result["status"] = "persisted_dispatched"
	} else {
		result["status"] = "persisted"
	}
	slog.Info("debug quests persisted",
		"action", prepared.Action,
		"character_id", prepared.Character.ID,
		"old_runtime_key", prepared.BundleInput.OldRuntimeKeyHex,
		"runtime_key", prepared.BundleInput.RuntimeKeyHex,
		"raw_bap_kind", fmt.Sprintf("0x%04x", prepared.BundleInput.RawBAPKind),
		"dispatch", prepared.Dispatch,
		"packet_id", "0x7b",
		"payload_len", packetPlan["payload_len"],
		"payload_sha256", packetPlan["payload_sha256"])
	s.writeJSON(w, http.StatusAccepted, result)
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

func (s *Server) handleCutscenePlay(w http.ResponseWriter, r *http.Request) {
	var req cutscenePlayRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		s.writeError(w, http.StatusBadRequest, err)
		return
	}
	cutscene := strings.TrimSpace(req.Cutscene)
	if cutscene == "" {
		cutscene = "moon_fly_in"
	}
	result := unsupportedCutscenePlan(cutscene)
	result["dry_run"] = req.DryRun
	result["session_id"] = strings.TrimSpace(req.SessionID)
	result["packets"] = []any{}
	result["state_mutations"] = []any{}
	slog.Info("debug cutscene_play unsupported",
		"cutscene", cutscene,
		"dry_run", req.DryRun,
		"reason", result["reason"])
	s.writeJSON(w, http.StatusUnprocessableEntity, result)
}

func unsupportedCutscenePlan(cutscene string) map[string]any {
	return map[string]any{
		"status":    "unsupported",
		"supported": false,
		"cutscene":  cutscene,
		"reason": "standalone cutscene-time packet injection was live-tested and did not start a fly-in or arbitrary cutscene; " +
			"current evidence points to Director/activity launch state, not a dedicated server play-cutscene packet",
		"evidence": []string{
			"notes/quests-cutscenes-inventory-npc-deliverables.md: packet-only Moon cutscene negative on Tower baseline",
			"progress_logs/2026-06-18-cutscene-launch-correlation.md: cutscene-packet-only-towerbase-20260618",
			"captures/ps3/traffic/20260616-161919 LOG 17:18:54 launch / 17:19:25 cutscene",
			"captures/ps3/traffic/20260616-172247 LOG 17:24:37 launch / 17:25:10 cutscene",
		},
		"required_state": []string{
			"Moon Director subtype-4 request selection tuple",
			"matching 0x2a/0x2b launch response cluster",
			"0x10/0x11 activity handoff",
			"activity selected-account setup/state stream for the Moon activity",
		},
	}
}

func (s *Server) handleItemReceived(w http.ResponseWriter, r *http.Request) {
	var req itemReceivedRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		s.writeError(w, http.StatusBadRequest, err)
		return
	}
	itemInput, parentKeyHex, err := s.prepareItemReceivedInput(r.Context(), req)
	if err != nil {
		s.writeError(w, http.StatusBadRequest, err)
		return
	}
	marker := strings.TrimSpace(req.Marker)
	if marker == "" {
		marker = bap.ItemReceivedSterling954B
	}
	marker = bap.NormalizeItemReceivedMarker(marker)
	sequence := uint32(0x18b)
	if req.Sequence.Set {
		sequence = req.Sequence.Value
	}
	dispatchSequenceValue := debugDispatchSequenceValue(req.Sequence.Set, sequence)
	selectedReferenceInput := itemReceivedSelectedReferenceInput(itemInput, marker, req)
	itemInput.SelectedRef = &selectedReferenceInput
	bundleInput := itemReceivedBundleInput(parentKeyHex, itemInput, marker, sequence, req)
	packetPlan, err := itemReceivedPacketPlan(bundleInput)
	if err != nil {
		s.writeError(w, http.StatusBadRequest, err)
		return
	}
	if req.DispatchGeneratedCompletion {
		packetPlan["generated_completion"] = map[string]any{
			"transport":                 "bap",
			"packet_id":                 "0x0b",
			"context":                   debugDispatchContextValue(req.GeneratedContext.Set, req.GeneratedContext.Value),
			"token":                     "0x0192",
			"payload_hex":               "00c801921800000000",
			"captured_request_required": true,
			"experimental_out_of_band":  true,
		}
	}
	if !req.DryRun && !req.Sequence.Set {
		markItemReceivedPacketPlanLiveAllocated(packetPlan, sequence)
	}
	result := map[string]any{
		"status":           "dry_run",
		"dry_run":          req.DryRun,
		"marker":           marker,
		"sequence":         debugItemReceivedResponseSequenceValue(req.DryRun, req.Sequence.Set, sequence),
		"packet_plan":      packetPlan,
		"state_mutations":  []any{itemReceivedStateMutation(itemInput), itemReceivedSelectedReferenceStateMutation(selectedReferenceInput)},
		"known_incomplete": itemReceivedKnownIncomplete(),
		"dispatch": map[string]any{
			"requested": req.DispatchConstructedInventory,
			"sent":      false,
			"sequence":  dispatchSequenceValue,
			"generated_completion": map[string]any{
				"requested": req.DispatchGeneratedCompletion,
				"context":   debugDispatchContextValue(req.GeneratedContext.Set, req.GeneratedContext.Value),
				"token":     "0x0192",
				"payload":   "00c801921800000000",
			},
		},
	}
	if req.DryRun {
		slog.Info("debug item_received dry-run",
			"character_id", itemInput.CharacterID,
			"runtime_key", itemInput.RuntimeKeyHex,
			"raw_bap_kind", fmt.Sprintf("0x%04x", itemInput.RawBAPKind),
			"packet_id", "0x7b",
			"child_tokens", "0xeb4b8439,0x0eb6ac38",
			"payload_len", packetPlan["payload_len"],
			"payload_sha256", packetPlan["payload_sha256"])
		s.writeJSON(w, http.StatusOK, result)
		return
	}
	item, err := s.Store.GrantItem(r.Context(), itemInput)
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, err)
		return
	}
	result["status"] = "persisted"
	result["item"] = item
	if selectedReference, err := s.Store.SelectedItemReference(r.Context(), itemInput.CharacterID, itemInput.RuntimeKeyHex); err == nil {
		result["selected_reference"] = selectedReference
	}
	if req.DispatchConstructedInventory {
		dispatchSequence := uint32(0)
		if req.Sequence.Set {
			dispatchSequence = sequence
		}
		payload := map[string]any{
			"parent_key_hex":           parentKeyHex,
			"runtime_key_hex":          itemInput.RuntimeKeyHex,
			"raw_bap_kind":             itemInput.RawBAPKind,
			"marker":                   marker,
			"sequence":                 dispatchSequence,
			"selected_reference_mode":  bundleInput.SelectedReferenceMode,
			"selected_reference_count": bundleInput.SelectedReferenceCount,
			"generated_completion":     req.DispatchGeneratedCompletion,
		}
		if req.GeneratedContext.Set {
			payload["generated_context"] = req.GeneratedContext.Value
		}
		if bundleInput.SelectedReferenceSlot != nil {
			payload["selected_slot"] = *bundleInput.SelectedReferenceSlot
		}
		dispatch, err := s.dispatchAndRecordDebugEvent(r.Context(), "item_received_bundle", req.SessionID, payload)
		dispatch["sequence"] = dispatchSequenceValue
		result["dispatch"] = dispatch
		if err != nil {
			result["status"] = "persisted_dispatch_failed"
			result["error"] = err.Error()
			s.writeJSON(w, http.StatusAccepted, result)
			return
		}
	}
	slog.Info("debug item_received persisted",
		"character_id", itemInput.CharacterID,
		"runtime_key", itemInput.RuntimeKeyHex,
		"raw_bap_kind", fmt.Sprintf("0x%04x", itemInput.RawBAPKind),
		"bucket", itemInput.Bucket,
		"container", itemInput.Container,
		"dispatch_constructed_inventory", req.DispatchConstructedInventory,
		"packet_id", "0x7b",
		"child_tokens", "0xeb4b8439,0x0eb6ac38",
		"payload_len", packetPlan["payload_len"],
		"payload_sha256", packetPlan["payload_sha256"])
	s.writeJSON(w, http.StatusAccepted, result)
}

func (s *Server) prepareItemReceivedInput(ctx context.Context, req itemReceivedRequest) (db.GrantItemInput, string, error) {
	selectedAccount, selectedCharacter, err := s.Store.SelectedAccount(ctx)
	if err != nil {
		return db.GrantItemInput{}, "", err
	}
	character := selectedCharacter
	if strings.TrimSpace(req.CharacterID) != "" {
		character, err = s.Store.Character(ctx, strings.TrimSpace(req.CharacterID))
		if err != nil {
			return db.GrantItemInput{}, "", err
		}
	}
	rawKind, err := req.itemKind()
	if err != nil {
		return db.GrantItemInput{}, "", err
	}
	runtimeKeyHex, err := normalizeRuntimeKeyHex(req.RuntimeKeyHex)
	if err != nil {
		return db.GrantItemInput{}, "", err
	}
	if runtimeKeyHex == "" {
		runtimeKeyHex, err = s.Store.NextItemRuntimeKey(ctx)
		if err != nil {
			return db.GrantItemInput{}, "", err
		}
	}
	ownerAccountID := strings.TrimSpace(req.OwnerAccountID)
	if ownerAccountID == "" {
		ownerAccountID = character.AccountID
	}
	if ownerAccountID == "" {
		ownerAccountID = selectedAccount.ID
	}
	bucket := strings.TrimSpace(req.Bucket)
	if bucket == "" {
		bucket = "primary"
	}
	container := strings.TrimSpace(req.Container)
	if container == "" {
		container = "backpack"
	}
	stackCount := req.StackCount
	if stackCount == 0 {
		stackCount = req.Quantity
	}
	if stackCount == 0 {
		stackCount = 1
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		name = fmt.Sprintf("debug-item-0x%04x", rawKind)
	}
	parentKeyHex := selectedAccount.ParentKeyHex
	if character.AccountID != "" && character.AccountID != selectedAccount.ID {
		if account, err := s.Store.Account(ctx, character.AccountID); err == nil && account.ParentKeyHex != "" {
			parentKeyHex = account.ParentKeyHex
		}
	}
	return db.GrantItemInput{
		OwnerAccountID: ownerAccountID,
		CharacterID:    character.ID,
		RuntimeKeyHex:  runtimeKeyHex,
		PublicHash:     req.PublicHash,
		RawBAPKind:     int(rawKind),
		Name:           name,
		Bucket:         bucket,
		Container:      container,
		PowerLevel:     req.PowerLevel,
		StackCount:     stackCount,
		Locked:         req.Locked,
		Plugs:          req.Plugs,
	}, parentKeyHex, nil
}

func (r itemReceivedRequest) itemKind() (uint16, error) {
	if r.CompactItemKind.Set && r.RawBAPKind.Set && r.CompactItemKind.Value != r.RawBAPKind.Value {
		return 0, fmt.Errorf("compact_item_kind 0x%04x does not match raw_bap_kind 0x%04x", r.CompactItemKind.Value, r.RawBAPKind.Value)
	}
	if r.CompactItemKind.Set {
		return r.CompactItemKind.Value, nil
	}
	if r.RawBAPKind.Set {
		return r.RawBAPKind.Value, nil
	}
	return 0, fmt.Errorf("compact_item_kind or raw_bap_kind is required")
}

func itemReceivedBundleInput(parentKeyHex string, item db.GrantItemInput, marker string, sequence uint32, req itemReceivedRequest) bap.ItemReceivedBundleInput {
	input := bap.ItemReceivedBundleInput{
		ParentKeyHex:          parentKeyHex,
		Sequence:              sequence,
		RuntimeKeyHex:         item.RuntimeKeyHex,
		RawBAPKind:            uint16(item.RawBAPKind),
		Marker:                marker,
		SelectedReferenceMode: req.SelectedReferenceMode,
		SelectedReferenceSlot: req.SelectedSlot,
	}
	if req.SelectedReferenceCount.Set {
		input.SelectedReferenceCount = req.SelectedReferenceCount.Value
	}
	return input
}

func itemReceivedSelectedReferenceInput(item db.GrantItemInput, marker string, req itemReceivedRequest) db.SelectedItemReferenceInput {
	selectedSlot := 59
	if req.SelectedSlot != nil {
		selectedSlot = *req.SelectedSlot
	}
	selectedCount := 112
	if req.SelectedReferenceCount.Set {
		selectedCount = int(req.SelectedReferenceCount.Value)
	}
	meta0 := 1
	meta1 := 109
	return db.SelectedItemReferenceInput{
		CharacterID:   item.CharacterID,
		RuntimeKeyHex: item.RuntimeKeyHex,
		RawBAPKind:    item.RawBAPKind,
		Slot:          selectedSlot,
		SelectedCount: selectedCount,
		Meta0:         &meta0,
		Meta1:         &meta1,
		Source:        marker,
	}
}

func itemReceivedPacketPlan(input bap.ItemReceivedBundleInput) (map[string]any, error) {
	payload, list, err := bap.BuildItemReceivedBundle(input)
	if err != nil {
		return nil, err
	}
	sum := sha256.Sum256(payload)
	selectedMode := bap.NormalizeItemReceivedSelectedReferenceMode(input.SelectedReferenceMode)
	selectedSlot := 59
	if input.SelectedReferenceSlot != nil {
		selectedSlot = *input.SelectedReferenceSlot
	}
	selectedCount := input.SelectedReferenceCount
	if selectedCount == 0 {
		selectedCount = 112
	}
	selectedBodyLen := 0
	runtimeBodyLen := 0
	for _, parent := range list.Parents {
		for _, child := range parent.Children {
			switch child.Token {
			case bap.BAP7BTokenSelectedActivity:
				selectedBodyLen = len(child.Body)
			case bap.BAP7BTokenRuntimeItem:
				runtimeBodyLen = len(child.Body)
			}
		}
	}
	return map[string]any{
		"transport":                 "bap",
		"packet_id":                 "0x7b",
		"context":                   2,
		"sequence":                  fmt.Sprintf("0x%x", input.Sequence),
		"constructed":               true,
		"uses_runtime_capture_file": false,
		"embedded_fixture":          true,
		"marker":                    input.Marker,
		"source":                    "captures/ps3/traffic/20260616-161919 frame_order=85773",
		"selected_reference_mode":   selectedMode,
		"payload_len":               len(payload),
		"payload_sha256":            hex.EncodeToString(sum[:]),
		"parent_count":              list.ParentCount(),
		"child_count":               list.ChildCount(),
		"parents": []any{map[string]any{
			"type":         4,
			"key":          input.ParentKeyHex,
			"sequence":     fmt.Sprintf("0x%x", input.Sequence),
			"flags":        0,
			"child_count":  2,
			"child_tokens": []string{"0xeb4b8439", "0x0eb6ac38"},
			"children": []any{map[string]any{
				"token":             "0xeb4b8439",
				"key":               "0x200000000ef35ec8",
				"body_len":          selectedBodyLen,
				"selected_slot":     selectedSlot,
				"selected_count":    selectedCount,
				"selected_metadata": "1,109,-",
				"raw_bap_kind":      fmt.Sprintf("0x%04x", input.RawBAPKind),
				"runtime_key_hex":   input.RuntimeKeyHex,
			}, map[string]any{
				"token":        "0x0eb6ac38",
				"key":          input.RuntimeKeyHex,
				"body_len":     runtimeBodyLen,
				"raw_bap_kind": fmt.Sprintf("0x%04x", input.RawBAPKind),
			}},
		}},
	}, nil
}

func itemReceivedStateMutation(item db.GrantItemInput) map[string]any {
	return map[string]any{
		"action":           "grant_item",
		"owner_account_id": item.OwnerAccountID,
		"character_id":     item.CharacterID,
		"runtime_key_hex":  item.RuntimeKeyHex,
		"public_hash":      item.PublicHash,
		"raw_bap_kind":     fmt.Sprintf("0x%04x", item.RawBAPKind),
		"name":             item.Name,
		"bucket":           item.Bucket,
		"container":        item.Container,
		"power_level":      item.PowerLevel,
		"stack_count":      item.StackCount,
		"locked":           item.Locked,
	}
}

func itemReceivedSelectedReferenceStateMutation(ref db.SelectedItemReferenceInput) map[string]any {
	mutation := map[string]any{
		"action":          "upsert_selected_item_reference",
		"character_id":    ref.CharacterID,
		"runtime_key_hex": ref.RuntimeKeyHex,
		"raw_bap_kind":    fmt.Sprintf("0x%04x", ref.RawBAPKind),
		"slot":            ref.Slot,
		"selected_count":  ref.SelectedCount,
		"source":          ref.Source,
	}
	if ref.Meta0 != nil {
		mutation["meta0"] = *ref.Meta0
	}
	if ref.Meta1 != nil {
		mutation["meta1"] = *ref.Meta1
	}
	if ref.Meta2 != nil {
		mutation["meta2"] = *ref.Meta2
	}
	return mutation
}

func itemReceivedKnownIncomplete() []string {
	return []string{
		"typed_sparse selected-reference construction is available for comparison but is not live-accepted yet",
		"captured generated-completion cadence is available as an opt-in experiment, but the real retail sequence is tied to an in-flight client 0x0192 request context",
		"acquisition/history counters are not modeled independently in the DB because no separate counter row has been proven yet",
		"notification-only behavior without inventory admission has not been separated from the accepted resource bundle",
	}
}

func markItemReceivedPacketPlanLiveAllocated(packetPlan map[string]any, templateSequence uint32) {
	templatePayloadSHA, _ := packetPlan["payload_sha256"].(string)
	packetPlan["sequence"] = "live_next_resource_sequence"
	packetPlan["payload_sha256"] = "depends_on_live_resource_sequence"
	packetPlan["template_sequence"] = fmt.Sprintf("0x%x", templateSequence)
	packetPlan["template_payload_sha256"] = templatePayloadSHA
	if parents, ok := packetPlan["parents"].([]any); ok && len(parents) > 0 {
		if parent, ok := parents[0].(map[string]any); ok {
			parent["sequence"] = "live_next_resource_sequence"
			parent["template_sequence"] = fmt.Sprintf("0x%x", templateSequence)
		}
	}
}

func debugItemReceivedResponseSequenceValue(dryRun bool, explicit bool, sequence uint32) any {
	if dryRun || explicit {
		return sequence
	}
	return "live_next_resource_sequence"
}

func (s *Server) prepareQuestDebugMutation(ctx context.Context, req questDebugRequest, action string) (preparedQuestDebugMutation, error) {
	account, character, err := s.questDebugCharacter(ctx, req.CharacterID)
	if err != nil {
		return preparedQuestDebugMutation{}, err
	}
	refs, err := s.Store.ListSelectedItemReferences(ctx, character.ID)
	if err != nil {
		return preparedQuestDebugMutation{}, err
	}
	records, err := s.listQuestDebugRecords(ctx, character.ID)
	if err != nil {
		return preparedQuestDebugMutation{}, err
	}
	sequence := uint32(0x107)
	if req.Sequence.Set {
		sequence = req.Sequence.Value
	}
	prepared := preparedQuestDebugMutation{
		Action:       action,
		Character:    character,
		ParentKeyHex: account.ParentKeyHex,
		Sequence:     sequence,
		Dispatch:     questDebugDispatchRequested(req.Dispatch),
	}

	switch action {
	case "add":
		rawKind, publicHash, def, hasDef, err := questDebugResolveKind(req)
		if err != nil {
			return preparedQuestDebugMutation{}, err
		}
		slot := questDebugSelectedSlot(req, def, hasDef, records)
		existing := questDebugRecordBySlot(records, slot)
		runtimeKeyHex, err := normalizeRuntimeKeyHex(req.RuntimeKeyHex)
		if err != nil {
			return preparedQuestDebugMutation{}, err
		}
		if runtimeKeyHex == "" {
			runtimeKeyHex, err = s.Store.NextItemRuntimeKey(ctx)
			if err != nil {
				return preparedQuestDebugMutation{}, err
			}
		}
		selectedCount := questDebugSelectedCount(req, refs)
		meta, meta32, err := questDebugSelectedMeta(req, action, selectedCount, existing)
		if err != nil {
			return preparedQuestDebugMutation{}, err
		}
		itemInput := questDebugGrantItemInput(account, character, req, runtimeKeyHex, rawKind, publicHash, def, hasDef)
		selectedRef := db.SelectedItemReferenceInput{
			CharacterID:   character.ID,
			RuntimeKeyHex: runtimeKeyHex,
			RawBAPKind:    int(rawKind),
			Slot:          slot,
			SelectedCount: selectedCount,
			Meta0:         meta[0],
			Meta1:         meta[1],
			Meta2:         meta[2],
			Source:        "debug_quest_update:add",
		}
		itemInput.SelectedRef = &selectedRef
		prepared.ItemInput = &itemInput
		prepared.SelectedRefInput = &selectedRef
		prepared.Existing = existing
		if existing != nil && existing.RuntimeKeyHex != runtimeKeyHex {
			prepared.OldRuntimeKeyHex = existing.RuntimeKeyHex
		}
		tailSelector := questDebugTailSelector(req, def, hasDef)
		prepared.BundleInput = bap.QuestUpdateBundleInput{
			ParentKeyHex:             account.ParentKeyHex,
			Sequence:                 sequence,
			OldRuntimeKeyHex:         prepared.OldRuntimeKeyHex,
			RuntimeKeyHex:            runtimeKeyHex,
			RawBAPKind:               rawKind,
			TailSelector:             tailSelector,
			SelectedReferenceCount:   uint32(selectedCount),
			SelectedSlot:             slot,
			SelectedMeta:             meta32,
			IncludeSelectedReference: true,
		}
		if prepared.OldRuntimeKeyHex != "" {
			prepared.StateMutations = append(prepared.StateMutations, map[string]any{
				"action":          "delete_item",
				"runtime_key_hex": prepared.OldRuntimeKeyHex,
				"reason":          "selected quest slot replacement",
			})
		}
		prepared.StateMutations = append(prepared.StateMutations, itemReceivedStateMutation(itemInput), itemReceivedSelectedReferenceStateMutation(selectedRef))
	case "next_step":
		existing, err := questDebugFindRecord(records, req)
		if err != nil {
			return preparedQuestDebugMutation{}, err
		}
		if existing.RawBAPKind <= 0 || existing.RawBAPKind >= 0xffff {
			return preparedQuestDebugMutation{}, fmt.Errorf("cannot advance raw BAP kind 0x%04x", existing.RawBAPKind)
		}
		rawKind := uint16(existing.RawBAPKind + 1)
		def, hasDef := bap.KnownQuestKindByRawKind(rawKind)
		publicHash := uint32(0)
		if hasDef {
			publicHash = def.PublicHash
		}
		runtimeKeyHex, err := normalizeRuntimeKeyHex(req.NewRuntimeKeyHex)
		if err != nil {
			return preparedQuestDebugMutation{}, fmt.Errorf("new_runtime_key_hex: %w", err)
		}
		if runtimeKeyHex == "" {
			runtimeKeyHex, err = s.Store.NextItemRuntimeKey(ctx)
			if err != nil {
				return preparedQuestDebugMutation{}, err
			}
		}
		slot := questDebugExistingSlot(existing, req, def, hasDef)
		selectedCount := questDebugSelectedCount(req, refs)
		meta, meta32, err := questDebugSelectedMeta(req, action, selectedCount, existing)
		if err != nil {
			return preparedQuestDebugMutation{}, err
		}
		itemInput := questDebugGrantItemInput(account, character, req, runtimeKeyHex, rawKind, publicHash, def, hasDef)
		selectedRef := db.SelectedItemReferenceInput{
			CharacterID:   character.ID,
			RuntimeKeyHex: runtimeKeyHex,
			RawBAPKind:    int(rawKind),
			Slot:          slot,
			SelectedCount: selectedCount,
			Meta0:         meta[0],
			Meta1:         meta[1],
			Meta2:         meta[2],
			Source:        "debug_quest_update:next_step",
		}
		itemInput.SelectedRef = &selectedRef
		prepared.ItemInput = &itemInput
		prepared.SelectedRefInput = &selectedRef
		prepared.Existing = existing
		if existing.RuntimeKeyHex != runtimeKeyHex {
			prepared.OldRuntimeKeyHex = existing.RuntimeKeyHex
		}
		tailSelector := questDebugTailSelector(req, def, hasDef)
		prepared.BundleInput = bap.QuestUpdateBundleInput{
			ParentKeyHex:             account.ParentKeyHex,
			Sequence:                 sequence,
			OldRuntimeKeyHex:         prepared.OldRuntimeKeyHex,
			RuntimeKeyHex:            runtimeKeyHex,
			RawBAPKind:               rawKind,
			TailSelector:             tailSelector,
			SelectedReferenceCount:   uint32(selectedCount),
			SelectedSlot:             slot,
			SelectedMeta:             meta32,
			IncludeSelectedReference: true,
		}
		if prepared.OldRuntimeKeyHex != "" {
			prepared.StateMutations = append(prepared.StateMutations, map[string]any{
				"action":          "delete_item",
				"runtime_key_hex": prepared.OldRuntimeKeyHex,
				"reason":          "quest next_step tombstone",
			})
		}
		prepared.StateMutations = append(prepared.StateMutations, itemReceivedStateMutation(itemInput), itemReceivedSelectedReferenceStateMutation(selectedRef))
	case "delete":
		existing, err := questDebugFindRecord(records, req)
		if err != nil {
			return preparedQuestDebugMutation{}, err
		}
		prepared.Existing = existing
		prepared.OldRuntimeKeyHex = existing.RuntimeKeyHex
		prepared.BundleInput = bap.QuestUpdateBundleInput{
			ParentKeyHex:     account.ParentKeyHex,
			Sequence:         sequence,
			OldRuntimeKeyHex: existing.RuntimeKeyHex,
		}
		prepared.StateMutations = append(prepared.StateMutations, map[string]any{
			"action":          "delete_item",
			"runtime_key_hex": existing.RuntimeKeyHex,
		})
	default:
		return preparedQuestDebugMutation{}, fmt.Errorf("unsupported quest action %q", action)
	}
	return prepared, nil
}

func (s *Server) questDebugRecordsForRequest(ctx context.Context, characterID string) (db.Character, []questDebugRecord, error) {
	_, character, err := s.questDebugCharacter(ctx, characterID)
	if err != nil {
		return db.Character{}, nil, err
	}
	records, err := s.listQuestDebugRecords(ctx, character.ID)
	return character, records, err
}

func (s *Server) questDebugCharacter(ctx context.Context, characterID string) (db.Account, db.Character, error) {
	selectedAccount, selectedCharacter, err := s.Store.SelectedAccount(ctx)
	if err != nil {
		return db.Account{}, db.Character{}, err
	}
	character := selectedCharacter
	if strings.TrimSpace(characterID) != "" {
		character, err = s.Store.Character(ctx, strings.TrimSpace(characterID))
		if err != nil {
			return db.Account{}, db.Character{}, err
		}
	}
	account := selectedAccount
	if character.AccountID != "" && character.AccountID != selectedAccount.ID {
		if loaded, err := s.Store.Account(ctx, character.AccountID); err == nil {
			account = loaded
		}
	}
	return account, character, nil
}

func (s *Server) listQuestDebugRecords(ctx context.Context, characterID string) ([]questDebugRecord, error) {
	items, err := s.Store.ItemsForCharacter(ctx, characterID)
	if err != nil {
		return nil, err
	}
	refs, err := s.Store.ListSelectedItemReferences(ctx, characterID)
	if err != nil {
		return nil, err
	}
	itemsByRuntime := map[string]db.Item{}
	for _, item := range items {
		itemsByRuntime[item.RuntimeKeyHex] = item
	}
	seen := map[string]bool{}
	records := []questDebugRecord{}
	for _, ref := range refs {
		if !questDebugIsQuestReference(ref) {
			continue
		}
		item, ok := itemsByRuntime[ref.RuntimeKeyHex]
		var itemPtr *db.Item
		if ok {
			itemCopy := item
			itemPtr = &itemCopy
		}
		refCopy := ref
		records = append(records, questDebugRecordFromItemAndRef(characterID, itemPtr, &refCopy))
		seen[ref.RuntimeKeyHex] = true
	}
	for _, item := range items {
		if seen[item.RuntimeKeyHex] || !questDebugIsQuestItem(item) {
			continue
		}
		itemCopy := item
		records = append(records, questDebugRecordFromItemAndRef(characterID, &itemCopy, nil))
	}
	return records, nil
}

func questDebugIsQuestReference(ref db.SelectedItemReference) bool {
	if ref.Slot >= 278 && ref.Slot <= 284 {
		return true
	}
	_, ok := bap.KnownQuestKindByRawKind(uint16(ref.RawBAPKind))
	return ok
}

func questDebugIsQuestItem(item db.Item) bool {
	if item.Bucket == "quest" {
		return true
	}
	_, ok := bap.KnownQuestKindByRawKind(uint16(item.RawBAPKind))
	return ok
}

func questDebugRecordFromItemAndRef(characterID string, item *db.Item, ref *db.SelectedItemReference) questDebugRecord {
	record := questDebugRecord{CharacterID: characterID}
	rawKind := 0
	if item != nil {
		record.RuntimeKeyHex = item.RuntimeKeyHex
		record.PublicHash = item.PublicHash
		record.Name = item.Name
		record.Bucket = item.Bucket
		record.Container = item.Container
		rawKind = item.RawBAPKind
	}
	if ref != nil {
		if record.RuntimeKeyHex == "" {
			record.RuntimeKeyHex = ref.RuntimeKeyHex
		}
		rawKind = ref.RawBAPKind
		slot := ref.Slot
		count := ref.SelectedCount
		refCopy := *ref
		record.SelectedSlot = &slot
		record.SelectedReferenceCount = &count
		record.SelectedReference = &refCopy
	}
	record.RawBAPKind = rawKind
	record.RawBAPKindHex = fmt.Sprintf("0x%04x", rawKind)
	if record.PublicHash != 0 {
		record.PublicHashHex = fmt.Sprintf("0x%08x", uint32(record.PublicHash))
	}
	if def, ok := bap.KnownQuestKindByRawKind(uint16(rawKind)); ok {
		definition := questDebugDefinitionFromBAP(def)
		record.Definition = &definition
		if record.PublicHash == 0 {
			record.PublicHash = int64(def.PublicHash)
			record.PublicHashHex = fmt.Sprintf("0x%08x", def.PublicHash)
		}
		if record.Name == "" {
			record.Name = def.Name
		}
	}
	return record
}

func questDebugResolveKind(req questDebugRequest) (uint16, uint32, bap.QuestKindDefinition, bool, error) {
	rawKind, rawSet, err := questDebugRequestedKind(req)
	if err != nil {
		return 0, 0, bap.QuestKindDefinition{}, false, err
	}
	def := bap.QuestKindDefinition{}
	hasDef := false
	if req.PublicHash.Set {
		if resolved, ok := bap.KnownQuestKindByPublicHash(req.PublicHash.Value); ok {
			if rawSet && rawKind != resolved.RawBAPKind {
				return 0, 0, bap.QuestKindDefinition{}, false, fmt.Errorf("public_hash 0x%08x resolves to wire_id 0x%04x, not 0x%04x", req.PublicHash.Value, resolved.RawBAPKind, rawKind)
			}
			rawKind = resolved.RawBAPKind
			rawSet = true
			def = resolved
			hasDef = true
		} else if !rawSet {
			return 0, 0, bap.QuestKindDefinition{}, false, fmt.Errorf("public_hash 0x%08x is not in the known active quest kind table; pass wire_id/raw_bap_kind explicitly", req.PublicHash.Value)
		}
	}
	for _, name := range []string{req.Quest, req.Name} {
		if resolved, ok := bap.KnownQuestKindByName(name); ok {
			if rawSet && rawKind != resolved.RawBAPKind {
				return 0, 0, bap.QuestKindDefinition{}, false, fmt.Errorf("quest/name %q resolves to wire_id 0x%04x, not 0x%04x", name, resolved.RawBAPKind, rawKind)
			}
			rawKind = resolved.RawBAPKind
			rawSet = true
			def = resolved
			hasDef = true
			break
		}
	}
	if !rawSet {
		return 0, 0, bap.QuestKindDefinition{}, false, fmt.Errorf("wire_id, compact_item_kind, raw_bap_kind, public_hash, or known quest/name is required")
	}
	if !hasDef {
		if resolved, ok := bap.KnownQuestKindByRawKind(rawKind); ok {
			def = resolved
			hasDef = true
		}
	}
	publicHash := uint32(0)
	if req.PublicHash.Set {
		publicHash = req.PublicHash.Value
	} else if hasDef {
		publicHash = def.PublicHash
	}
	return rawKind, publicHash, def, hasDef, nil
}

func questDebugRequestedKind(req questDebugRequest) (uint16, bool, error) {
	var rawKind uint16
	rawSet := false
	set := func(name string, value uint16) error {
		if rawSet && rawKind != value {
			return fmt.Errorf("%s 0x%04x does not match requested wire/raw kind 0x%04x", name, value, rawKind)
		}
		rawKind = value
		rawSet = true
		return nil
	}
	if req.WireID.Set {
		if err := set("wire_id", req.WireID.Value); err != nil {
			return 0, false, err
		}
	}
	if req.CompactItemKind.Set {
		if err := set("compact_item_kind", req.CompactItemKind.Value); err != nil {
			return 0, false, err
		}
	}
	if req.RawBAPKind.Set {
		if err := set("raw_bap_kind", req.RawBAPKind.Value); err != nil {
			return 0, false, err
		}
	}
	return rawKind, rawSet, nil
}

func questDebugGrantItemInput(account db.Account, character db.Character, req questDebugRequest, runtimeKeyHex string, rawKind uint16, publicHash uint32, def bap.QuestKindDefinition, hasDef bool) db.GrantItemInput {
	ownerAccountID := strings.TrimSpace(req.OwnerAccountID)
	if ownerAccountID == "" {
		ownerAccountID = character.AccountID
	}
	if ownerAccountID == "" {
		ownerAccountID = account.ID
	}
	name := strings.TrimSpace(req.Name)
	if name == "" && hasDef {
		name = def.Name
	}
	if name == "" {
		name = strings.TrimSpace(req.Quest)
	}
	if name == "" {
		name = fmt.Sprintf("debug-quest-0x%04x", rawKind)
	}
	return db.GrantItemInput{
		OwnerAccountID: ownerAccountID,
		CharacterID:    character.ID,
		RuntimeKeyHex:  runtimeKeyHex,
		PublicHash:     int64(publicHash),
		RawBAPKind:     int(rawKind),
		Name:           name,
		Bucket:         "quest",
		Container:      "inventory",
		StackCount:     1,
	}
}

func questDebugSelectedSlot(req questDebugRequest, def bap.QuestKindDefinition, hasDef bool, records []questDebugRecord) int {
	if req.SelectedSlot != nil {
		return *req.SelectedSlot
	}
	if hasDef && def.SelectedSlot >= 0 {
		return def.SelectedSlot
	}
	used := map[int]bool{}
	for _, record := range records {
		if record.SelectedSlot != nil {
			used[*record.SelectedSlot] = true
		}
	}
	for slot := 278; slot <= 284; slot++ {
		if !used[slot] {
			return slot
		}
	}
	return 278
}

func questDebugTailSelector(req questDebugRequest, def bap.QuestKindDefinition, hasDef bool) uint16 {
	if req.TailSelector.Set {
		return req.TailSelector.Value
	}
	if hasDef {
		return def.TailSelector
	}
	return 0
}

func questDebugExistingSlot(existing *questDebugRecord, req questDebugRequest, def bap.QuestKindDefinition, hasDef bool) int {
	if req.SelectedSlot != nil {
		return *req.SelectedSlot
	}
	if existing != nil && existing.SelectedSlot != nil {
		return *existing.SelectedSlot
	}
	if hasDef && def.SelectedSlot >= 0 {
		return def.SelectedSlot
	}
	return 278
}

func questDebugSelectedCount(req questDebugRequest, refs []db.SelectedItemReference) int {
	if req.SelectedReferenceCount.Set {
		return int(req.SelectedReferenceCount.Value)
	}
	maxCount := 0
	for _, ref := range refs {
		if ref.SelectedCount > maxCount {
			maxCount = ref.SelectedCount
		}
	}
	if maxCount == 0 {
		return 1
	}
	return maxCount + 1
}

func questDebugSelectedMeta(req questDebugRequest, action string, selectedCount int, existing *questDebugRecord) ([3]*int, [3]*int32, error) {
	meta := [3]*int{req.Meta0, req.Meta1, req.Meta2}
	if meta[0] == nil && action == "add" && existing == nil {
		value := 1
		meta[0] = &value
	}
	if meta[1] == nil {
		value := selectedCount - 1
		if value < 0 {
			value = 0
		}
		meta[1] = &value
	}
	if meta[2] == nil && action == "next_step" && existing != nil && existing.SelectedReference != nil && existing.SelectedReference.Meta2 != nil {
		value := *existing.SelectedReference.Meta2
		meta[2] = &value
	}
	meta32 := [3]*int32{}
	for i, value := range meta {
		if value == nil {
			continue
		}
		if *value < -0x80000000 || *value > 0x7fffffff {
			return [3]*int{}, [3]*int32{}, fmt.Errorf("meta%d value %d overflows i32", i, *value)
		}
		converted := int32(*value)
		meta32[i] = &converted
	}
	return meta, meta32, nil
}

func questDebugRecordBySlot(records []questDebugRecord, slot int) *questDebugRecord {
	for _, record := range records {
		if record.SelectedSlot != nil && *record.SelectedSlot == slot {
			copyRecord := record
			return &copyRecord
		}
	}
	return nil
}

func questDebugFindRecord(records []questDebugRecord, req questDebugRequest) (*questDebugRecord, error) {
	runtimeKeyHex, err := normalizeRuntimeKeyHex(req.RuntimeKeyHex)
	if err != nil {
		return nil, err
	}
	if runtimeKeyHex != "" {
		for _, record := range records {
			if record.RuntimeKeyHex == runtimeKeyHex {
				copyRecord := record
				return &copyRecord, nil
			}
		}
		return nil, fmt.Errorf("quest runtime_key_hex %s not found", runtimeKeyHex)
	}
	if req.SelectedSlot != nil {
		if record := questDebugRecordBySlot(records, *req.SelectedSlot); record != nil {
			return record, nil
		}
		return nil, fmt.Errorf("quest selected_slot %d not found", *req.SelectedSlot)
	}
	if rawKind, rawSet, err := questDebugRequestedKind(req); err != nil {
		return nil, err
	} else if rawSet {
		for _, record := range records {
			if record.RawBAPKind == int(rawKind) {
				copyRecord := record
				return &copyRecord, nil
			}
		}
		return nil, fmt.Errorf("quest wire/raw kind 0x%04x not found", rawKind)
	}
	if req.PublicHash.Set {
		for _, record := range records {
			if uint32(record.PublicHash) == req.PublicHash.Value {
				copyRecord := record
				return &copyRecord, nil
			}
		}
		if def, ok := bap.KnownQuestKindByPublicHash(req.PublicHash.Value); ok {
			for _, record := range records {
				if record.RawBAPKind == int(def.RawBAPKind) {
					copyRecord := record
					return &copyRecord, nil
				}
			}
		}
		return nil, fmt.Errorf("quest public_hash 0x%08x not found", req.PublicHash.Value)
	}
	for _, name := range []string{req.Quest, req.Name} {
		if strings.TrimSpace(name) == "" {
			continue
		}
		if def, ok := bap.KnownQuestKindByName(name); ok {
			for _, record := range records {
				if record.RawBAPKind == int(def.RawBAPKind) {
					copyRecord := record
					return &copyRecord, nil
				}
			}
		}
		needle := normalizeQuestDebugName(name)
		for _, record := range records {
			if strings.Contains(normalizeQuestDebugName(record.Name), needle) {
				copyRecord := record
				return &copyRecord, nil
			}
		}
		return nil, fmt.Errorf("quest/name %q not found", name)
	}
	if len(records) == 1 {
		copyRecord := records[0]
		return &copyRecord, nil
	}
	if len(records) == 0 {
		return nil, fmt.Errorf("character has no persisted debug quests; add one first or specify a runtime row from known state")
	}
	return nil, fmt.Errorf("multiple quests exist; specify runtime_key_hex, selected_slot, wire_id/raw_bap_kind, public_hash, or quest/name")
}

func normalizeQuestDebugAction(action string) string {
	text := strings.ToLower(strings.TrimSpace(action))
	text = strings.ReplaceAll(text, " ", "_")
	text = strings.ReplaceAll(text, "-", "_")
	switch text {
	case "", "list", "ls":
		return "list"
	case "add", "create", "grant", "insert":
		return "add"
	case "delete", "del", "remove", "rm":
		return "delete"
	case "next", "next_step", "advance", "advance_step":
		return "next_step"
	default:
		return ""
	}
}

func normalizeQuestDebugName(name string) string {
	text := strings.ToLower(strings.TrimSpace(name))
	text = strings.ReplaceAll(text, "_", " ")
	text = strings.ReplaceAll(text, "-", " ")
	return strings.Join(strings.Fields(text), " ")
}

func questDebugDispatchRequested(dispatch *bool) bool {
	if dispatch == nil {
		return true
	}
	return *dispatch
}

func questDebugKnownDefinitions() []questDebugDefinition {
	defs := bap.KnownQuestKinds()
	out := make([]questDebugDefinition, 0, len(defs))
	for _, def := range defs {
		out = append(out, questDebugDefinitionFromBAP(def))
	}
	return out
}

func questDebugDefinitionFromBAP(def bap.QuestKindDefinition) questDebugDefinition {
	return questDebugDefinition{
		RawBAPKind:      int(def.RawBAPKind),
		RawBAPKindHex:   fmt.Sprintf("0x%04x", def.RawBAPKind),
		PublicHash:      def.PublicHash,
		PublicHashHex:   fmt.Sprintf("0x%08x", def.PublicHash),
		Name:            def.Name,
		TailSelector:    def.TailSelector,
		TailSelectorHex: fmt.Sprintf("0x%04x", def.TailSelector),
		SelectedSlot:    def.SelectedSlot,
	}
}

func questUpdatePacketPlan(input bap.QuestUpdateBundleInput) (map[string]any, error) {
	payload, list, err := bap.BuildQuestUpdateBundle(input)
	if err != nil {
		return nil, err
	}
	sum := sha256.Sum256(payload)
	parent := map[string]any{}
	children := []any{}
	childTokens := []string{}
	if len(list.Parents) > 0 {
		p := list.Parents[0]
		parent["type"] = p.Type
		parent["key"] = fmt.Sprintf("0x%016x", p.Key)
		parent["sequence"] = fmt.Sprintf("0x%x", p.Sequence)
		parent["flags"] = p.Flags
		parent["child_count"] = len(p.Children)
		for _, child := range p.Children {
			token := fmt.Sprintf("0x%08x", child.Token)
			childTokens = append(childTokens, token)
			childPlan := map[string]any{
				"token":    token,
				"key":      fmt.Sprintf("0x%016x", child.Key),
				"body_len": len(child.Body),
			}
			switch child.Token {
			case bap.BAP7BTokenRuntimeItem:
				if len(child.Body) == 0 {
					childPlan["meaning"] = "tombstone quest runtime row"
				} else {
					childPlan["raw_bap_kind"] = fmt.Sprintf("0x%04x", input.RawBAPKind)
					if input.TailSelector != 0 {
						childPlan["tail_selector"] = fmt.Sprintf("0x%04x", input.TailSelector)
					} else if def, ok := bap.KnownQuestKindByRawKind(input.RawBAPKind); ok {
						childPlan["tail_selector"] = fmt.Sprintf("0x%04x", def.TailSelector)
					}
				}
			case bap.BAP7BTokenSelectedActivity:
				childPlan["selected_slot"] = input.SelectedSlot
				childPlan["selected_count"] = input.SelectedReferenceCount
				childPlan["selected_metadata"] = formatQuestSelectedMeta(input.SelectedMeta)
				childPlan["raw_bap_kind"] = fmt.Sprintf("0x%04x", input.RawBAPKind)
				childPlan["runtime_key_hex"] = input.RuntimeKeyHex
			}
			children = append(children, childPlan)
		}
		parent["child_tokens"] = childTokens
		parent["children"] = children
	}
	captureBacked := questUpdatePacketPlanIsCaptured98B9To98BA(input, list, len(payload))
	source := "constructed from active quest compact-kind/public-hash table"
	if captureBacked {
		source = "embedded June 16 0x98b9 -> 0x98ba quest-step update template"
	}
	return map[string]any{
		"transport":                 "bap",
		"packet_id":                 "0x7b",
		"context":                   2,
		"sequence":                  fmt.Sprintf("0x%x", input.Sequence),
		"constructed":               !captureBacked,
		"uses_runtime_capture_file": false,
		"embedded_fixture":          captureBacked,
		"source":                    source,
		"payload_len":               len(payload),
		"payload_sha256":            hex.EncodeToString(sum[:]),
		"parent_count":              list.ParentCount(),
		"child_count":               list.ChildCount(),
		"parents":                   []any{parent},
	}, nil
}

func questUpdatePacketPlanIsCaptured98B9To98BA(input bap.QuestUpdateBundleInput, list bap.ResourceList, payloadLen int) bool {
	if input.RawBAPKind != 0x98ba || input.SelectedSlot != 278 || input.SelectedReferenceCount != 101 || payloadLen != 4596 {
		return false
	}
	if len(list.Parents) != 1 || len(list.Parents[0].Children) != 3 {
		return false
	}
	children := list.Parents[0].Children
	return children[0].Token == bap.BAP7BTokenRuntimeItem &&
		len(children[0].Body) == 0 &&
		children[1].Token == bap.BAP7BTokenRuntimeItem &&
		len(children[1].Body) == 155 &&
		children[2].Token == bap.BAP7BTokenSelectedActivity &&
		len(children[2].Body) == 4368
}

func markQuestUpdatePacketPlanLiveAllocated(packetPlan map[string]any, templateSequence uint32) {
	templatePayloadSHA, _ := packetPlan["payload_sha256"].(string)
	packetPlan["sequence"] = "live_next_resource_sequence"
	packetPlan["payload_sha256"] = "depends_on_live_resource_sequence"
	packetPlan["template_sequence"] = fmt.Sprintf("0x%x", templateSequence)
	packetPlan["template_payload_sha256"] = templatePayloadSHA
	if parents, ok := packetPlan["parents"].([]any); ok && len(parents) > 0 {
		if parent, ok := parents[0].(map[string]any); ok {
			parent["sequence"] = "live_next_resource_sequence"
			parent["template_sequence"] = fmt.Sprintf("0x%x", templateSequence)
		}
	}
}

func questUpdateEventPayload(input bap.QuestUpdateBundleInput, sequence uint32) map[string]any {
	payload := map[string]any{
		"parent_key_hex":              input.ParentKeyHex,
		"sequence":                    sequence,
		"old_runtime_key_hex":         input.OldRuntimeKeyHex,
		"runtime_key_hex":             input.RuntimeKeyHex,
		"raw_bap_kind":                input.RawBAPKind,
		"tail_selector":               input.TailSelector,
		"selected_reference_count":    input.SelectedReferenceCount,
		"selected_slot":               input.SelectedSlot,
		"include_selected_reference":  input.IncludeSelectedReference,
		"constructed_from_debug_http": true,
	}
	if input.SelectedMeta[0] != nil {
		payload["meta0"] = *input.SelectedMeta[0]
	}
	if input.SelectedMeta[1] != nil {
		payload["meta1"] = *input.SelectedMeta[1]
	}
	if input.SelectedMeta[2] != nil {
		payload["meta2"] = *input.SelectedMeta[2]
	}
	return payload
}

func formatQuestSelectedMeta(meta [3]*int32) string {
	parts := make([]string, len(meta))
	for i, value := range meta {
		if value == nil {
			parts[i] = "-"
		} else {
			parts[i] = fmt.Sprintf("%d", *value)
		}
	}
	return strings.Join(parts, ",")
}

func questUpdateKnownIncomplete() []string {
	return []string{
		"constructed quest runtime rows set key, compact kind, and known tail selector; objective/counter rows are not generated by this endpoint",
		"delete sends a runtime-row tombstone and removes persisted state; an explicit selected-slot clear body is still unproven",
		"public_hash lookup is limited to quest kinds observed in the active 0x80a5f241 table from the June 16 captures; pass wire_id/raw_bap_kind for new discoveries",
	}
}

func (s *Server) dispatchAndRecordDebugEvent(ctx context.Context, eventType, sessionID string, payload any) (map[string]any, error) {
	raw, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	eventID, err := s.Store.InsertDebugEvent(ctx, eventType, sessionID, string(raw))
	if err != nil {
		return nil, err
	}
	result := map[string]any{
		"requested": true,
		"sent":      false,
		"event_id":  eventID,
		"type":      eventType,
	}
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

func normalizeRuntimeKeyHex(value string) (string, error) {
	text := strings.TrimSpace(strings.ToLower(value))
	if text == "" {
		return "", nil
	}
	text = strings.TrimPrefix(text, "0x")
	parsed, err := strconv.ParseUint(text, 16, 64)
	if err != nil {
		return "", fmt.Errorf("runtime_key_hex: %w", err)
	}
	return fmt.Sprintf("%016x", parsed), nil
}

func parseFlexibleUint(value string, bitSize int) (uint64, error) {
	text := strings.TrimSpace(strings.ToLower(value))
	if text == "" {
		return 0, fmt.Errorf("empty integer")
	}
	if strings.HasPrefix(text, "0x") {
		return strconv.ParseUint(text, 0, bitSize)
	}
	base := 10
	if strings.ContainsAny(text, "abcdef") {
		base = 16
	}
	return strconv.ParseUint(text, base, bitSize)
}

func debugDispatchSequenceValue(explicit bool, sequence uint32) any {
	if explicit {
		return sequence
	}
	return "live_next_resource_sequence"
}

func debugDispatchContextValue(explicit bool, context uint32) any {
	if explicit {
		return context
	}
	return "live_next_app_context"
}

func (s *Server) handleLastDestination(w http.ResponseWriter, r *http.Request) {
	var req lastDestinationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		s.writeError(w, http.StatusBadRequest, err)
		return
	}
	character, destination, patch, err := s.prepareLastDestination(r.Context(), req)
	if err != nil {
		s.writeError(w, http.StatusBadRequest, err)
		return
	}
	liveProven := lastDestinationLiveVerified(destination)
	result := map[string]any{
		"status":                       "dry_run",
		"dry_run":                      req.DryRun,
		"character_id":                 character.ID,
		"destination":                  destination,
		"live_orbit_background_proven": liveProven,
		"state_mutations": []any{map[string]any{
			"action":       "update_character_progression",
			"character_id": character.ID,
			"patch":        patch,
		}},
		"packets":        []any{},
		"evidence":       lastDestinationEvidence(),
		"projection":     lastDestinationProjection(destination),
		"required_state": lastDestinationRequiredState(),
		"reason":         lastDestinationReason(destination),
	}
	if req.DryRun {
		slog.Info("debug last_destination dry-run",
			"character_id", character.ID,
			"destination", destination)
		s.writeJSON(w, http.StatusOK, result)
		return
	}
	updated, err := s.Store.UpdateCharacterProgression(r.Context(), character.ID, patch)
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, err)
		return
	}
	if liveProven {
		result["status"] = "persisted_projected_live_verified"
	} else {
		result["status"] = "persisted_unverified_live_effect"
	}
	result["character"] = updated
	slog.Info("debug last_destination persisted",
		"character_id", character.ID,
		"destination", destination)
	s.writeJSON(w, http.StatusAccepted, result)
}

func (s *Server) prepareLastDestination(ctx context.Context, req lastDestinationRequest) (db.Character, string, map[string]any, error) {
	var character db.Character
	var err error
	if strings.TrimSpace(req.CharacterID) == "" {
		_, character, err = s.Store.SelectedAccount(ctx)
	} else {
		character, err = s.Store.Character(ctx, strings.TrimSpace(req.CharacterID))
	}
	if err != nil {
		return db.Character{}, "", nil, err
	}
	destination := normalizeDestinationName(req.Destination)
	if destination == "" {
		destination = normalizeDestinationName(req.OrbitBackground)
	}
	if destination == "" {
		return db.Character{}, "", nil, fmt.Errorf("destination or orbit_background is required")
	}
	patch := map[string]any{
		"last_destination":           destination,
		"orbit_background":           destination,
		"last_destination_debug_set": true,
	}
	return character, destination, patch, nil
}

func normalizeDestinationName(value string) string {
	text := strings.ToLower(strings.TrimSpace(value))
	text = strings.ReplaceAll(text, " ", "_")
	text = strings.ReplaceAll(text, "-", "_")
	switch text {
	case "", "none", "null":
		return ""
	case "luna", "the_moon":
		return "moon"
	case "earth", "old_russia", "cosmodrome":
		return "earth"
	case "tower":
		return "tower"
	default:
		return text
	}
}

func lastDestinationEvidence() []string {
	return []string{
		"captures/ps3/traffic/20260616-172247/decrypted/decrypted_bap.jsonl frame_order=153: Moon-unlocked selected-character inventory fixture",
		"notes/v2-debug-api-tower-items-spawns-deliverables.md: full Moon selected-inventory replacement is the positive control; Moon items-only and summary-only probes were negative",
		".d1/runlogs/v2-debug-live-20260620-lastdestination-moonprojection/: live v2 relog projected the Moon fixture and showed the Moon orbit backdrop",
	}
}

func lastDestinationRequiredState() []string {
	return []string{
		"coherent init-time selected-character inventory 0x7b snapshot",
		"0xeb4b8439 selected-character body consistent with target destination/backdrop",
		"matching destination/progression runtime item rows and selected references",
		"live relog verification that the projected selected-inventory snapshot changes orbit background",
	}
}

func lastDestinationLiveVerified(destination string) bool {
	return destination == "moon"
}

func lastDestinationProjection(destination string) map[string]any {
	if destination != "moon" {
		return map[string]any{
			"applies_on": "next character inventory projection",
			"status":     "unverified_destination",
		}
	}
	return map[string]any{
		"applies_on":    "next character inventory projection",
		"fixture":       bap.ResourceFixtureMoonUnlockedInventory,
		"source":        "captures/ps3/traffic/20260616-172247/decrypted/decrypted_bap.jsonl",
		"frame_order":   153,
		"payload_len":   28184,
		"live_verified": true,
		"run_dir":       ".d1/runlogs/v2-debug-live-20260620-lastdestination-moonprojection/",
	}
}

func lastDestinationReason(destination string) string {
	if destination == "moon" {
		return "the persisted Moon destination is consumed during the next selected-character inventory projection; " +
			"v2 sends the coherent Moon-unlocked selected-inventory 0x7b snapshot, which is live-verified to repaint orbit"
	}
	return "only Moon has a live-verified selected-inventory projection; this destination is persisted for future projection work"
}

func (s *Server) handleQuestProgression(w http.ResponseWriter, r *http.Request) {
	var req questProgressionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		s.writeError(w, http.StatusBadRequest, err)
		return
	}
	character, marker, sequence, patch, err := s.prepareQuestProgression(r.Context(), req)
	if err != nil {
		s.writeError(w, http.StatusBadRequest, err)
		return
	}
	includeCompanionState := !req.SkipCompanionState
	packetPlan, err := questProgressionPacketPlan(marker, sequence, includeCompanionState)
	if err != nil {
		s.writeError(w, http.StatusBadRequest, err)
		return
	}
	if !req.DryRun && !req.Sequence.Set {
		templatePayloadSHA, _ := packetPlan["payload_sha256"].(string)
		packetPlan["sequence"] = "live_next_resource_sequence"
		packetPlan["payload_sha256"] = "depends_on_live_resource_sequence"
		packetPlan["template_sequence"] = fmt.Sprintf("0x%x", sequence)
		packetPlan["template_payload_sha256"] = templatePayloadSHA
		if debugState, ok := patch["quest_progression_debug"].(map[string]any); ok {
			debugState["p4_sequence"] = "live_next_resource_sequence"
		}
	}
	if req.DispatchGeneratedCompletion {
		completion := bap.NewGeneratedStatus(bap.GeneratedTokenQuestProgression, sequence<<4).Marshal()
		completionSum := sha256.Sum256(completion)
		packetPlan["generated_completion"] = map[string]any{
			"packet_id":      "0x0b",
			"token":          "0x0388",
			"sequence_ref":   fmt.Sprintf("0x%x", sequence<<4),
			"context":        debugDispatchContextValue(req.GeneratedContext.Set, req.GeneratedContext.Value),
			"payload_hex":    hex.EncodeToString(completion),
			"payload_len":    len(completion),
			"payload_sha256": hex.EncodeToString(completionSum[:]),
			"experimental":   true,
		}
	}
	dispatchSequenceValue := debugDispatchSequenceValue(req.Sequence.Set, sequence)
	result := map[string]any{
		"status":       "dry_run",
		"dry_run":      req.DryRun,
		"character_id": character.ID,
		"marker":       marker,
		"sequence":     debugQuestResponseSequenceValue(req.DryRun, req.Sequence.Set, sequence),
		"packet_plan":  packetPlan,
		"state_mutations": []any{map[string]any{
			"action":       "update_character_progression",
			"character_id": character.ID,
			"patch":        patch,
		}},
		"dispatch": map[string]any{
			"requested":                    !req.DryRun,
			"sent":                         false,
			"sequence":                     dispatchSequenceValue,
			"generated_completion":         req.DispatchGeneratedCompletion,
			"generated_context":            debugDispatchContextValue(req.GeneratedContext.Set, req.GeneratedContext.Value),
			"generated_completion_warning": "experimental out-of-band completion; live endpoint acceptance is not proven",
			"companion_state": map[string]any{
				"included": includeCompanionState,
				"warning":  "set skip_companion_state=true to reproduce the live-proven p4-only orbit push path",
			},
		},
	}
	if req.DryRun {
		slog.Info("debug quest_progression dry-run",
			"character_id", character.ID,
			"marker", marker,
			"sequence", sequence)
		s.writeJSON(w, http.StatusOK, result)
		return
	}
	updated, err := s.Store.UpdateCharacterProgression(r.Context(), character.ID, patch)
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, err)
		return
	}
	dispatchSequence := uint32(0)
	if req.Sequence.Set {
		dispatchSequence = sequence
	}
	eventPayload := map[string]any{
		"marker":               marker,
		"sequence":             dispatchSequence,
		"skip_companion_state": req.SkipCompanionState,
		"generated_completion": req.DispatchGeneratedCompletion,
	}
	if req.GeneratedContext.Set {
		eventPayload["generated_context"] = req.GeneratedContext.Value
	}
	dispatch, err := s.dispatchAndRecordDebugEvent(r.Context(), "quest_progression_bundle", req.SessionID, eventPayload)
	dispatch["generated_completion"] = req.DispatchGeneratedCompletion
	dispatch["generated_context"] = debugDispatchContextValue(req.GeneratedContext.Set, req.GeneratedContext.Value)
	dispatch["sequence"] = dispatchSequenceValue
	dispatch["companion_state"] = map[string]any{"included": includeCompanionState}
	result["dispatch"] = dispatch
	if err != nil {
		result["status"] = "persisted_dispatch_failed"
		result["error"] = err.Error()
		result["character"] = updated
		s.writeJSON(w, http.StatusAccepted, result)
		return
	}
	result["status"] = "persisted_dispatched"
	result["character"] = updated
	slog.Info("debug quest_progression persisted",
		"character_id", character.ID,
		"marker", marker,
		"sequence", sequence,
		"packet_id", "0x7b",
		"payload_len", packetPlan["payload_len"],
		"payload_sha256", packetPlan["payload_sha256"])
	s.writeJSON(w, http.StatusAccepted, result)
}

func (s *Server) prepareQuestProgression(ctx context.Context, req questProgressionRequest) (db.Character, string, uint32, map[string]any, error) {
	var character db.Character
	var err error
	if strings.TrimSpace(req.CharacterID) == "" {
		_, character, err = s.Store.SelectedAccount(ctx)
	} else {
		character, err = s.Store.Character(ctx, strings.TrimSpace(req.CharacterID))
	}
	if err != nil {
		return db.Character{}, "", 0, nil, err
	}
	marker := normalizeQuestProgressionMarker(req.Marker)
	if marker == "" {
		marker = normalizeQuestProgressionMarker(req.Step)
	}
	if marker == "" {
		marker = "initial_975b_to_98b4"
	}
	if marker != "initial_975b_to_98b4" {
		return db.Character{}, "", 0, nil, fmt.Errorf("unsupported quest progression marker %q", marker)
	}
	sequence := uint32(0x107)
	if req.Sequence.Set {
		sequence = req.Sequence.Value
	}
	quest := strings.TrimSpace(req.Quest)
	if quest == "" {
		quest = "A Titan Rises"
	}
	patch := map[string]any{
		"quest_progression_debug": map[string]any{
			"quest":              quest,
			"marker":             marker,
			"from_kind":          "0x975b",
			"to_kind":            "0x98b4",
			"to_runtime_key":     "0x60000019d5b1808f",
			"selected_slot":      278,
			"selected_metadata":  "-,59,-",
			"objective_row_key":  "0x60000019d42416a9",
			"objective_tuple":    "4210/1000/1000",
			"ui_before":          "A Titan Rises / Retrieve Your Ship",
			"ui_after":           "Nothing Left but the Fall / Talk to Zavala",
			"source_capture":     "captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl",
			"source_frame_order": 1280,
			"p4_sequence":        fmt.Sprintf("0x%x", sequence),
		},
	}
	return character, marker, sequence, patch, nil
}

func normalizeQuestProgressionMarker(value string) string {
	text := strings.ToLower(strings.TrimSpace(value))
	text = strings.ReplaceAll(text, " ", "_")
	text = strings.ReplaceAll(text, "-", "_")
	switch text {
	case "", "default", "a_titan_rises", "a_titan_rises_to_nothing_left", "975b_to_98b4", "initial_975b_to_98b4":
		return "initial_975b_to_98b4"
	default:
		return text
	}
}

func debugQuestResponseSequenceValue(dryRun bool, explicit bool, sequence uint32) any {
	if dryRun || explicit {
		return sequence
	}
	return "live_next_resource_sequence"
}

func questProgressionPacketPlan(marker string, sequence uint32, includeCompanionState bool) (map[string]any, error) {
	payload, list, err := bap.BuildQuestProgressionBundle(marker, sequence)
	if err != nil {
		return nil, err
	}
	sum := sha256.Sum256(payload)
	plan := map[string]any{
		"supported_for_dispatch":    true,
		"transport":                 "bap",
		"packet_id":                 "0x7b",
		"context":                   2,
		"sequence":                  fmt.Sprintf("0x%x", sequence),
		"uses_runtime_capture_file": false,
		"embedded_fixture":          true,
		"marker":                    marker,
		"source":                    "captures/ps3/traffic/20260616-161919 frame_order=1280",
		"live_verified_rewrite":     "parent p4 sequence 0x0f -> 0x107",
		"payload_len":               len(payload),
		"payload_sha256":            hex.EncodeToString(sum[:]),
		"parent_count":              list.ParentCount(),
		"child_count":               list.ChildCount(),
		"companion_state_included":  includeCompanionState,
		"companion_packets":         []any{},
		"required_children": []any{
			map[string]any{"token": "0x0eb6ac38", "key": "0x60000019d4579597", "body_len": 0, "meaning": "tombstone old active quest row"},
			map[string]any{"token": "0x0eb6ac38", "key": "0x60000019d45798ec", "body_len": 0, "meaning": "tombstone old 0x975b quest row"},
			map[string]any{"token": "0x0eb6ac38", "key": "0x60000019d42416a9", "body_len": 15, "meaning": "objective/counter row update"},
			map[string]any{"token": "0x0eb6ac38", "key": "0x60000019d5b18090", "body_len": 155, "raw_bap_kind": "0x8dbe"},
			map[string]any{"token": "0x0eb6ac38", "key": "0x60000019d5b1808f", "body_len": 155, "raw_bap_kind": "0x98b4", "tail_selector": "0x1b33"},
			map[string]any{"token": "0xeb4b8439", "key": "0x200000000ef35ec8", "body_len": 4844, "selected_slot": 278, "raw_bap_kind": "0x98b4", "metadata": "-,59,-"},
		},
		"known_missing": []string{
			"typed eb4b8439 body builder; the fixture embeds the full captured body for now",
			"live endpoint verification with screenshot taken immediately after POST",
			"Black Garden active runtime kind/body/selected-reference tuple",
		},
	}
	if includeCompanionState {
		p0Payload, p0List, err := bap.BuildQuestProgressionCharacterStateBundle(marker, 0x3)
		if err != nil {
			return nil, err
		}
		p0Sum := sha256.Sum256(p0Payload)
		plan["companion_packets"] = []any{
			map[string]any{
				"packet_id":      "0x7b",
				"context_order":  "before_p4",
				"parent_type":    "p0",
				"sequence":       "0x3",
				"source":         "captures/ps3/traffic/20260616-161919 frame_order=1279",
				"payload_len":    len(p0Payload),
				"payload_sha256": hex.EncodeToString(p0Sum[:]),
				"parent_count":   p0List.ParentCount(),
				"child_count":    p0List.ChildCount(),
				"children": []any{
					map[string]any{"token": "0x30d274d2", "key": "0x200000000ef35ec8", "body_len": 46},
				},
			},
		}
	}
	return plan, nil
}

type preparedRahoolDecrypt struct {
	Character           db.Character
	EngramRuntimeKeyHex string
	DecodedItem         db.GrantItemInput
	Marker              string
	Sequence            uint32
	ProgressionPatch    map[string]any
}

func (s *Server) handleRahoolDecrypt(w http.ResponseWriter, r *http.Request) {
	var req rahoolDecryptRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		s.writeError(w, http.StatusBadRequest, err)
		return
	}
	prepared, err := s.prepareRahoolDecrypt(r.Context(), req)
	if err != nil {
		s.writeError(w, http.StatusBadRequest, err)
		return
	}
	packetPlan, err := rahoolDecryptPacketPlan(prepared.Marker, prepared.Sequence)
	if err != nil {
		s.writeError(w, http.StatusBadRequest, err)
		return
	}
	dispatchSequenceValue := debugDispatchSequenceValue(req.Sequence.Set, prepared.Sequence)
	result := map[string]any{
		"status":       "dry_run",
		"dry_run":      req.DryRun,
		"character_id": prepared.Character.ID,
		"marker":       prepared.Marker,
		"sequence":     prepared.Sequence,
		"packet_plan":  packetPlan,
		"state_mutations": []any{
			map[string]any{
				"action":          "delete_item",
				"runtime_key_hex": prepared.EngramRuntimeKeyHex,
				"meaning":         "consume encrypted engram row",
			},
			itemReceivedStateMutation(prepared.DecodedItem),
			map[string]any{
				"action":       "update_character_progression",
				"character_id": prepared.Character.ID,
				"patch":        prepared.ProgressionPatch,
			},
		},
		"dispatch": map[string]any{
			"requested": !req.DryRun,
			"sent":      false,
			"sequence":  dispatchSequenceValue,
		},
	}
	if req.DryRun {
		slog.Info("debug rahool_decrypt dry-run",
			"character_id", prepared.Character.ID,
			"engram_runtime_key", prepared.EngramRuntimeKeyHex,
			"decoded_runtime_key", prepared.DecodedItem.RuntimeKeyHex,
			"raw_bap_kind", fmt.Sprintf("0x%04x", prepared.DecodedItem.RawBAPKind),
			"sequence", prepared.Sequence)
		s.writeJSON(w, http.StatusOK, result)
		return
	}
	removed, err := s.Store.DeleteItemByRuntimeKey(r.Context(), prepared.EngramRuntimeKeyHex)
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, err)
		return
	}
	item, err := s.Store.GrantItem(r.Context(), prepared.DecodedItem)
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, err)
		return
	}
	updated, err := s.Store.UpdateCharacterProgression(r.Context(), prepared.Character.ID, prepared.ProgressionPatch)
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, err)
		return
	}
	result["engram_removed"] = removed
	result["decoded_item"] = item
	result["character"] = updated
	dispatchSequence := uint32(0)
	if req.Sequence.Set {
		dispatchSequence = prepared.Sequence
	}
	dispatch, err := s.dispatchAndRecordDebugEvent(r.Context(), "rahool_decryption_bundle", req.SessionID, map[string]any{
		"marker":   prepared.Marker,
		"sequence": dispatchSequence,
	})
	dispatch["sequence"] = dispatchSequenceValue
	result["dispatch"] = dispatch
	if err != nil {
		result["status"] = "persisted_dispatch_failed"
		result["error"] = err.Error()
		s.writeJSON(w, http.StatusAccepted, result)
		return
	}
	result["status"] = "persisted_dispatched"
	slog.Info("debug rahool_decrypt persisted",
		"character_id", prepared.Character.ID,
		"engram_runtime_key", prepared.EngramRuntimeKeyHex,
		"decoded_runtime_key", prepared.DecodedItem.RuntimeKeyHex,
		"raw_bap_kind", fmt.Sprintf("0x%04x", prepared.DecodedItem.RawBAPKind),
		"sequence", prepared.Sequence,
		"packet_id", "0x7b",
		"payload_len", packetPlan["payload_len"],
		"payload_sha256", packetPlan["payload_sha256"])
	s.writeJSON(w, http.StatusAccepted, result)
}

func (s *Server) prepareRahoolDecrypt(ctx context.Context, req rahoolDecryptRequest) (preparedRahoolDecrypt, error) {
	selectedAccount, selectedCharacter, err := s.Store.SelectedAccount(ctx)
	if err != nil {
		return preparedRahoolDecrypt{}, err
	}
	character := selectedCharacter
	if strings.TrimSpace(req.CharacterID) != "" {
		character, err = s.Store.Character(ctx, strings.TrimSpace(req.CharacterID))
		if err != nil {
			return preparedRahoolDecrypt{}, err
		}
	}
	engramKey, err := normalizeRuntimeKeyHex(req.EngramRuntimeKeyHex)
	if err != nil {
		return preparedRahoolDecrypt{}, err
	}
	if engramKey == "" {
		engramKey = "60000019d5b19ad0"
	}
	decodedKey, err := normalizeRuntimeKeyHex(req.DecryptedRuntimeKeyHex)
	if err != nil {
		return preparedRahoolDecrypt{}, err
	}
	if decodedKey == "" {
		decodedKey = "60000019d5b179f9"
	}
	rawKind, err := rahoolDecodedRawKind(req)
	if err != nil {
		return preparedRahoolDecrypt{}, err
	}
	ownerAccountID := character.AccountID
	if ownerAccountID == "" {
		ownerAccountID = selectedAccount.ID
	}
	bucket := strings.TrimSpace(req.Bucket)
	if bucket == "" {
		bucket = "decoded"
	}
	container := strings.TrimSpace(req.Container)
	if container == "" {
		container = "backpack"
	}
	stackCount := req.StackCount
	if stackCount == 0 {
		stackCount = 1
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		name = fmt.Sprintf("Rahool decrypted item 0x%04x", rawKind)
	}
	marker := bap.RahoolDecryptionEngramTo8149
	if strings.TrimSpace(req.Marker) != "" {
		marker = strings.TrimSpace(req.Marker)
	}
	sequence := uint32(0x15f)
	if req.Sequence.Set {
		sequence = req.Sequence.Value
	}
	decoded := db.GrantItemInput{
		OwnerAccountID: ownerAccountID,
		CharacterID:    character.ID,
		RuntimeKeyHex:  decodedKey,
		PublicHash:     req.PublicHash,
		RawBAPKind:     int(rawKind),
		Name:           name,
		Bucket:         bucket,
		Container:      container,
		StackCount:     stackCount,
	}
	patch := map[string]any{
		"rahool_decryption_debug": map[string]any{
			"marker":                      bap.NormalizeRahoolDecryptionMarker(marker),
			"generated_token":             "0x0385",
			"source_capture":              "captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl",
			"source_request_frame_order":  78638,
			"source_response_frame_order": 78639,
			"engram_runtime_key":          "0x" + engramKey,
			"decoded_runtime_key":         "0x" + decodedKey,
			"decoded_raw_bap_kind":        fmt.Sprintf("0x%04x", rawKind),
			"p4_sequence":                 fmt.Sprintf("0x%x", sequence),
			"selected_ref_metadata":       "-,91,-",
		},
	}
	return preparedRahoolDecrypt{
		Character:           character,
		EngramRuntimeKeyHex: engramKey,
		DecodedItem:         decoded,
		Marker:              bap.NormalizeRahoolDecryptionMarker(marker),
		Sequence:            sequence,
		ProgressionPatch:    patch,
	}, nil
}

func rahoolDecodedRawKind(req rahoolDecryptRequest) (uint16, error) {
	if req.RawBAPKind.Set && req.DecryptedRawBAPKind.Set && req.RawBAPKind.Value != req.DecryptedRawBAPKind.Value {
		return 0, fmt.Errorf("raw_bap_kind 0x%04x does not match decrypted_raw_bap_kind 0x%04x", req.RawBAPKind.Value, req.DecryptedRawBAPKind.Value)
	}
	if req.DecryptedRawBAPKind.Set {
		return req.DecryptedRawBAPKind.Value, nil
	}
	if req.RawBAPKind.Set {
		return req.RawBAPKind.Value, nil
	}
	return 0x8149, nil
}

func rahoolDecryptPacketPlan(marker string, sequence uint32) (map[string]any, error) {
	payload, list, err := bap.BuildRahoolDecryptionBundle(marker, sequence)
	if err != nil {
		return nil, err
	}
	sum := sha256.Sum256(payload)
	return map[string]any{
		"supported_for_dispatch":    true,
		"transport":                 "bap",
		"packet_id":                 "0x7b",
		"context":                   2,
		"sequence":                  fmt.Sprintf("0x%x", sequence),
		"uses_runtime_capture_file": false,
		"embedded_fixture":          true,
		"marker":                    bap.NormalizeRahoolDecryptionMarker(marker),
		"source":                    "captures/ps3/traffic/20260616-161919 frame_order=78639",
		"captured_context":          690,
		"captured_generated_token":  "0x0385",
		"payload_len":               len(payload),
		"payload_sha256":            hex.EncodeToString(sum[:]),
		"parent_count":              list.ParentCount(),
		"child_count":               list.ChildCount(),
		"required_children": []any{
			map[string]any{"token": "0x0eb6ac38", "key": "0x60000019d5b19ad0", "body_len": 0, "meaning": "tombstone encrypted engram runtime row"},
			map[string]any{"token": "0x0eb6ac38", "key": "0x60000019d5b179f9", "body_len": 155, "raw_bap_kind": "0x8149", "meaning": "created decrypted item row"},
			map[string]any{"token": "0xb5df2907", "key": "0x4000000007bad13f", "body_len": 24, "meaning": "account/container delta"},
			map[string]any{"token": "0xeb4b8439", "key": "0x200000000ef35ec8", "body_len": 4389, "raw_bap_kind": "0x8149", "metadata": "-,91,-"},
		},
		"known_missing": []string{
			"typed eb4b8439 body builder; the fixture embeds the full captured body for now",
			"typed b5df2907 container delta builder",
			"in-flow generated 0x0385 handler integration; this debug endpoint pushes the resource mutation out of band",
			"live endpoint verification inside Rahool UI",
		},
	}, nil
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
