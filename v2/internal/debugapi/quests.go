package debugapi

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"strings"

	"github.com/kallsyms/ad-astra/v2/internal/bap"
	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

type questProgressionRequest struct {
	CharacterID        string           `json:"character_id"`
	Quest              string           `json:"quest"`
	Marker             string           `json:"marker"`
	Step               string           `json:"step"`
	Sequence           debugUint32Param `json:"sequence"`
	SkipCompanionState bool             `json:"skip_companion_state"`
	SessionID          string           `json:"session_id"`
	DryRun             bool             `json:"dry_run"`
}

type questDebugRequest struct {
	Action           string           `json:"action"`
	CharacterID      string           `json:"character_id"`
	OwnerAccountID   string           `json:"owner_account_id"`
	RuntimeKeyHex    string           `json:"runtime_key_hex"`
	NewRuntimeKeyHex string           `json:"new_runtime_key_hex"`
	Quest            string           `json:"quest"`
	PublicHash       debugUint32Param `json:"public_hash"`
	RawBAPKind       debugUint16Param `json:"raw_bap_kind"`
	CompactItemKind  debugUint16Param `json:"compact_item_kind"`
	WireID           debugUint16Param `json:"wire_id"`
	TailSelector     debugUint16Param `json:"tail_selector"`
	Name             string           `json:"name"`
	NextItemOrder    debugUint32Param `json:"selected_reference_count"`
	SelectedSlot     *int             `json:"selected_slot"`
	Meta0            *int             `json:"meta0"`
	ItemOrder        *int             `json:"meta1"`
	Meta2            *int             `json:"meta2"`
	Sequence         debugUint32Param `json:"sequence"`
	SessionID        string           `json:"session_id"`
	DryRun           bool             `json:"dry_run"`
	Dispatch         *bool            `json:"dispatch"`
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
	CharacterID       string                    `json:"character_id"`
	RuntimeKeyHex     string                    `json:"runtime_key_hex"`
	PublicHash        int64                     `json:"public_hash"`
	PublicHashHex     string                    `json:"public_hash_hex,omitempty"`
	RawBAPKind        int                       `json:"raw_bap_kind"`
	RawBAPKindHex     string                    `json:"raw_bap_kind_hex"`
	Name              string                    `json:"name"`
	Bucket            string                    `json:"bucket,omitempty"`
	Container         string                    `json:"container,omitempty"`
	SelectedSlot      *int                      `json:"selected_slot,omitempty"`
	NextItemOrder     *int                      `json:"selected_reference_count,omitempty"`
	SelectedReference *db.SelectedItemReference `json:"selected_reference,omitempty"`
	Definition        *questDebugDefinition     `json:"definition,omitempty"`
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
			"packet_update_path": "server-to-client BAP 0x7b p4 under the character owner account resource key",
		})
		return
	}

	var req questDebugRequest
	if err := s.decodeJSON(r, &req, false); err != nil {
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
		markResourcePacketPlanLiveAllocated(packetPlan, prepared.Sequence)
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
	if prepared.Action == "next_step" {
		result["chain_complete"] = prepared.ItemInput == nil
	}
	if req.DryRun {
		slog.Info("debug quests dry-run",
			"action", prepared.Action,
			"character_id", prepared.Character.ID,
			"old_runtime_key", prepared.BundleInput.OldRuntimeKeyHex,
			"runtime_key", prepared.BundleInput.RuntimeKeyHex,
			"raw_bap_kind", fmt.Sprintf("0x%04x", prepared.BundleInput.RawBAPKind),
			"packet_id", "0x7b")
		s.writeJSON(w, http.StatusOK, result)
		return
	}

	item, err := s.Store.ReplaceDebugItem(r.Context(), prepared.Character.ID, prepared.OldRuntimeKeyHex, prepared.ItemInput)
	if err != nil {
		s.writeError(w, http.StatusBadRequest, err)
		return
	}
	if prepared.ItemInput != nil {
		result["item"] = item
	}
	if prepared.OldRuntimeKeyHex != "" {
		result["old_runtime_removed"] = true
	}

	if prepared.Dispatch {
		dispatchSequence := uint32(0)
		if req.Sequence.Set {
			dispatchSequence = prepared.Sequence
		}
		eventPayload := questUpdateEventPayload(prepared.BundleInput, dispatchSequence)
		eventPayload["character_id"] = prepared.Character.ID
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
		"packet_id", "0x7b")
	s.writeJSON(w, http.StatusAccepted, result)
}

func (s *Server) prepareQuestDebugMutation(ctx context.Context, req questDebugRequest, action string) (preparedQuestDebugMutation, error) {
	if req.TailSelector.Set {
		return preparedQuestDebugMutation{}, fmt.Errorf("tail_selector overrides are retired; item state comes from the owned item and content definition")
	}
	account, character, err := s.debugCharacterAccount(ctx, req.CharacterID)
	if err != nil {
		return preparedQuestDebugMutation{}, err
	}
	if req.OwnerAccountID != "" && req.OwnerAccountID != account.ID {
		return preparedQuestDebugMutation{}, fmt.Errorf("owner_account_id must match the character owner")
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
		if _, valid := investment.OrbisCharacterReferenceSlot(investment.BucketHash("quest"), slot); !valid {
			return preparedQuestDebugMutation{}, fmt.Errorf("selected_slot does not belong to the quest bucket")
		}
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
		nextItemOrder := questDebugNextItemOrder(req)
		meta, meta32, err := questDebugSelectedMeta(req, action, existing)
		if err != nil {
			return preparedQuestDebugMutation{}, err
		}
		itemInput := questDebugGrantItemInput(account, character, req, runtimeKeyHex, rawKind, publicHash, def, hasDef)
		itemInput.RuntimeKeyIsPreview = strings.TrimSpace(req.RuntimeKeyHex) == ""
		selectedRef := db.SelectedItemReferenceInput{
			CharacterID:   character.ID,
			RuntimeKeyHex: runtimeKeyHex,
			RawBAPKind:    int(rawKind),
			Slot:          slot,
			NextItemOrder: nextItemOrder,
			Meta0:         meta[0],
			ItemOrder:     meta[1],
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
			NextItemOrder:            uint32(nextItemOrder),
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
		step, chainHash, ok := investment.QuestChainStepByKind(uint16(existing.RawBAPKind))
		if !ok {
			return preparedQuestDebugMutation{}, fmt.Errorf("quest step 0x%04x has no declared successor definition", existing.RawBAPKind)
		}
		if step.SuccessorHash == 0 {
			// Sandbox advancement removes the final step, without claiming rewards
			// or inferring a grant from the next numerical item kind.
			prepared.Existing = existing
			prepared.OldRuntimeKeyHex = existing.RuntimeKeyHex
			prepared.BundleInput = bap.QuestUpdateBundleInput{
				ParentKeyHex: account.ParentKeyHex, Sequence: sequence,
				OldRuntimeKeyHex: existing.RuntimeKeyHex,
			}
			prepared.StateMutations = []any{map[string]any{
				"action": "delete_item", "runtime_key_hex": existing.RuntimeKeyHex,
				"reason": "end of declared quest chain",
			}}
			break
		}
		next, ok := investment.APIItemByHash(step.SuccessorHash)
		if !ok || next.QuestlineHash != chainHash {
			return preparedQuestDebugMutation{}, fmt.Errorf("quest successor %d is unavailable or belongs to another chain", step.SuccessorHash)
		}
		rawKind, publicHash := next.RawKind, next.Hash
		def, hasDef := bap.KnownQuestKindByRawKind(rawKind)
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
		nextItemOrder := questDebugNextItemOrder(req)
		meta, meta32, err := questDebugSelectedMeta(req, action, existing)
		if err != nil {
			return preparedQuestDebugMutation{}, err
		}
		itemInput := questDebugGrantItemInput(account, character, req, runtimeKeyHex, rawKind, publicHash, def, hasDef)
		itemInput.RuntimeKeyIsPreview = strings.TrimSpace(req.NewRuntimeKeyHex) == ""
		selectedRef := db.SelectedItemReferenceInput{
			CharacterID:   character.ID,
			RuntimeKeyHex: runtimeKeyHex,
			RawBAPKind:    int(rawKind),
			Slot:          slot,
			NextItemOrder: nextItemOrder,
			Meta0:         meta[0],
			ItemOrder:     meta[1],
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
			NextItemOrder:            uint32(nextItemOrder),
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
	_, character, err := s.debugCharacterAccount(ctx, characterID)
	if err != nil {
		return db.Character{}, nil, err
	}
	records, err := s.listQuestDebugRecords(ctx, character.ID)
	return character, records, err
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
		count := ref.NextItemOrder
		refCopy := *ref
		record.SelectedSlot = &slot
		record.NextItemOrder = &count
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
	item, err := debugGrantDefinition(int64(publicHash), int(rawKind), debugUint16Param{})
	if err != nil || item.BucketHash != investment.BucketHash("quest") {
		return 0, 0, bap.QuestKindDefinition{}, false, fmt.Errorf("requested quest has no matching installed quest definition")
	}
	return rawKind, item.Hash, def, hasDef, nil
}

func questDebugRequestedKind(req questDebugRequest) (uint16, bool, error) {
	var rawKind uint16
	rawSet := false
	set := func(name string, value uint16) error {
		if name != "raw_bap_kind" {
			definition, ok := investment.OrbisItemDefinition(value)
			if !ok {
				return fmt.Errorf("unknown native %s %04x", name, value)
			}
			value = definition.RawKind
		}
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

func questDebugNextItemOrder(req questDebugRequest) int {
	if req.NextItemOrder.Set {
		return int(req.NextItemOrder.Value)
	}
	return 0 // Allocate with the inventory mutation, not its dry-run preview.
}

func questDebugSelectedMeta(req questDebugRequest, action string, existing *questDebugRecord) ([3]*int, [3]*int32, error) {
	meta := [3]*int{req.Meta0, req.ItemOrder, req.Meta2}
	if meta[0] == nil && action == "add" && existing == nil {
		value := 1
		meta[0] = &value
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
		needle := bap.NormalizeQuestKindName(name)
		for _, record := range records {
			if strings.Contains(bap.NormalizeQuestKindName(record.Name), needle) {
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

func questUpdateEventPayload(input bap.QuestUpdateBundleInput, sequence uint32) map[string]any {
	payload := map[string]any{
		"parent_key_hex":              input.ParentKeyHex,
		"sequence":                    sequence,
		"old_runtime_key_hex":         input.OldRuntimeKeyHex,
		"runtime_key_hex":             input.RuntimeKeyHex,
		"raw_bap_kind":                input.RawBAPKind,
		"tail_selector":               input.TailSelector,
		"selected_reference_count":    input.NextItemOrder,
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

func questUpdateKnownIncomplete() []string {
	return []string{
		"constructed quest runtime rows set key, compact kind, and known tail selector; objective/counter rows are not generated by this endpoint",
		"delete sends a runtime-row tombstone and removes persisted state; an explicit selected-slot clear body is still unproven",
		"public_hash lookup is limited to quest kinds observed in the active 0x80a5f241 table from the June 16 captures; pass wire_id/raw_bap_kind for new discoveries",
	}
}

func (s *Server) handleQuestProgression(w http.ResponseWriter, r *http.Request) {
	var req questProgressionRequest
	if err := s.decodeJSON(r, &req, false); err != nil {
		s.writeError(w, http.StatusBadRequest, err)
		return
	}
	character, marker, sequence, patch, err := s.prepareQuestProgression(r.Context(), req)
	if err != nil {
		s.writeError(w, http.StatusBadRequest, err)
		return
	}
	includeCompanionState := !req.SkipCompanionState
	packetPlan, err := questProgressionPacketPlan(r.Context(), s.Store, character.ID, marker, sequence, includeCompanionState)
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
			"requested": !req.DryRun,
			"sent":      false,
			"sequence":  dispatchSequenceValue,
			"companion_state": map[string]any{
				"included": includeCompanionState,
				"warning":  "world state is projected from the same persisted character",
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
	}

	dispatch, err := s.dispatchAndRecordDebugEvent(r.Context(), "quest_progression_bundle", req.SessionID, eventPayload)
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
		"packet_id", "0x7b")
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
	patch := map[string]any{"quest_progression_debug": map[string]any{
		"quest": quest, "marker": marker, "p4_sequence": fmt.Sprintf("0x%x", sequence),
		"action": "refresh_persisted_state",
	}}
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
