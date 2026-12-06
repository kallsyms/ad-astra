package debugapi

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strings"

	"github.com/kallsyms/ad-astra/v2/internal/bap"
	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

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
	NextItemOrder                debugUint32Param    `json:"selected_reference_count"`
	SelectedSlot                 *int                `json:"selected_slot"`
	SessionID                    string              `json:"session_id"`
	DryRun                       bool                `json:"dry_run"`
	DispatchConstructedInventory bool                `json:"dispatch_constructed_inventory"`
}

func (s *Server) handleItems(w http.ResponseWriter, r *http.Request) {
	items, err := s.Store.ListItems(r.Context())
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, err)
		return
	}
	s.writeJSON(w, http.StatusOK, items)
}

func (s *Server) handleItemReceived(w http.ResponseWriter, r *http.Request) {
	var req itemReceivedRequest
	if err := s.decodeJSON(r, &req, false); err != nil {
		s.writeError(w, http.StatusBadRequest, err)
		return
	}
	itemInput, parentKeyHex, err := s.prepareItemReceivedInput(r.Context(), req)
	if err != nil {
		s.writeError(w, http.StatusBadRequest, err)
		return
	}
	marker := bap.NormalizeItemReceivedMarker(req.Marker)
	sequence := uint32(0)
	if req.Sequence.Set {
		sequence = req.Sequence.Value
	}
	dispatchSequenceValue := debugDispatchSequenceValue(req.Sequence.Set, sequence)
	if req.SelectedSlot != nil {
		bucketHash := investment.BucketHash(itemInput.Bucket)
		if itemInput.Container == "postmaster" {
			bucketHash = investment.BucketLostItems
		}
		if _, valid := investment.OrbisCharacterReferenceSlot(bucketHash, *req.SelectedSlot); !valid || itemInput.Container == "vault" {
			s.writeError(w, http.StatusBadRequest, fmt.Errorf("selected_slot does not belong to this item on this character"))
			return
		}
	}
	if req.NextItemOrder.Set && req.NextItemOrder.Value > 0x7fffffff {
		s.writeError(w, http.StatusBadRequest, fmt.Errorf("selected_reference_count exceeds the native signed counter limit"))
		return
	}
	selectedReferenceInput := itemReceivedSelectedReferenceInput(itemInput, marker, req)
	if req.SelectedSlot != nil {
		itemInput.SelectedRef = &selectedReferenceInput
	}
	bundleInput := itemReceivedBundleInput(parentKeyHex, itemInput, marker, sequence, req)
	packetPlan, err := itemReceivedPacketPlan(bundleInput)
	if err != nil {
		s.writeError(w, http.StatusBadRequest, err)
		return
	}

	if !req.DryRun && !req.Sequence.Set {
		markResourcePacketPlanLiveAllocated(packetPlan, sequence)
	}
	result := map[string]any{
		"status":           "dry_run",
		"dry_run":          req.DryRun,
		"marker":           marker,
		"sequence":         debugItemReceivedResponseSequenceValue(req.DryRun, req.Sequence.Set, sequence),
		"packet_plan":      packetPlan,
		"state_mutations":  []any{itemReceivedStateMutation(itemInput)},
		"known_incomplete": itemReceivedKnownIncomplete(),
		"dispatch": map[string]any{
			"requested": req.DispatchConstructedInventory,
			"sent":      false,
			"sequence":  dispatchSequenceValue,
		},
	}
	if req.DryRun {
		slog.Info("debug item_received dry-run",
			"character_id", itemInput.CharacterID,
			"runtime_key", itemInput.RuntimeKeyHex,
			"raw_bap_kind", fmt.Sprintf("0x%04x", itemInput.RawBAPKind),
			"packet_id", "0x7b")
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
			"character_id":             itemInput.CharacterID,
			"parent_key_hex":           parentKeyHex,
			"runtime_key_hex":          itemInput.RuntimeKeyHex,
			"raw_bap_kind":             itemInput.RawBAPKind,
			"marker":                   marker,
			"sequence":                 dispatchSequence,
			"selected_reference_mode":  bundleInput.SelectedReferenceMode,
			"selected_reference_count": bundleInput.NextItemOrder,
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
		"packet_id", "0x7b")
	s.writeJSON(w, http.StatusAccepted, result)
}

func (s *Server) prepareItemReceivedInput(ctx context.Context, req itemReceivedRequest) (db.GrantItemInput, string, error) {
	account, character, err := s.debugCharacterAccount(ctx, req.CharacterID)
	if err != nil {
		return db.GrantItemInput{}, "", err
	}

	definition, err := debugGrantDefinition(req.PublicHash, int(req.RawBAPKind.Value), req.CompactItemKind)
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
		ownerAccountID = account.ID
	}
	if ownerAccountID != character.AccountID {
		return db.GrantItemInput{}, "", fmt.Errorf("owner_account_id does not own character")
	}
	bucket := strings.TrimSpace(req.Bucket)
	if bucket == "" {
		bucket = investment.BucketName(definition.BucketHash)
	}
	if investment.BucketHash(bucket) != definition.BucketHash || bucket == "" {
		return db.GrantItemInput{}, "", fmt.Errorf("item definition does not belong to bucket %q", bucket)
	}
	container := strings.TrimSpace(req.Container)
	if container == "" {
		container = "backpack"
	}
	if req.StackCount < 0 || req.Quantity < 0 {
		return db.GrantItemInput{}, "", fmt.Errorf("stack_count must be >= 0")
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
		name = definition.Name
	}
	return db.GrantItemInput{
		RuntimeKeyIsPreview: strings.TrimSpace(req.RuntimeKeyHex) == "",
		OwnerAccountID:      ownerAccountID,
		CharacterID:         character.ID,
		RuntimeKeyHex:       runtimeKeyHex,
		PublicHash:          int64(definition.Hash),
		RawBAPKind:          int(definition.RawKind),
		Name:                name,
		Bucket:              bucket,
		Container:           container,
		PowerLevel:          req.PowerLevel,
		StackCount:          stackCount,
		Locked:              req.Locked,
		Plugs:               req.Plugs,
	}, account.ParentKeyHex, nil
}

// Public hashes and persisted rule IDs must identify the same supported item.
// compact_item_kind comes from the PS4 wire and has its own index order.
func debugGrantDefinition(hash int64, ruleKind int, compact debugUint16Param) (investment.APIItemDefinition, error) {
	if hash < 0 || hash > 0xffffffff || ruleKind < 0 || ruleKind > 0xffff {
		return investment.APIItemDefinition{}, fmt.Errorf("item identity outside its encoded range")
	}
	if compact.Set {
		def, ok := investment.OrbisItemDefinition(compact.Value)
		if !ok || hash != 0 && hash != int64(def.Hash) {
			return investment.APIItemDefinition{}, fmt.Errorf("compact item kind does not match an installed definition")
		}
		hash = int64(def.Hash)
	}
	_, def, ok := investment.ResolveAPIItem(uint32(hash), uint16(ruleKind))
	if !ok || ruleKind != 0 && uint16(ruleKind) != def.RawKind {
		return investment.APIItemDefinition{}, fmt.Errorf("unknown or conflicting item definition")
	}
	if _, installed := investment.OrbisItemIndex(def.Hash); !installed {
		return investment.APIItemDefinition{}, fmt.Errorf("item definition %d is absent from the installed catalog", def.Hash)
	}
	return def, nil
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
	if req.NextItemOrder.Set {
		input.NextItemOrder = req.NextItemOrder.Value
	}
	return input
}

func itemReceivedSelectedReferenceInput(item db.GrantItemInput, marker string, req itemReceivedRequest) db.SelectedItemReferenceInput {
	selectedSlot := -1
	if req.SelectedSlot != nil {
		selectedSlot = *req.SelectedSlot
	}
	nextItemOrder := 0
	if req.NextItemOrder.Set {
		nextItemOrder = int(req.NextItemOrder.Value)
	}
	meta0 := 1
	return db.SelectedItemReferenceInput{
		CharacterID:   item.CharacterID,
		RuntimeKeyHex: item.RuntimeKeyHex,
		RawBAPKind:    item.RawBAPKind,
		Slot:          selectedSlot,
		NextItemOrder: nextItemOrder,
		Meta0:         &meta0,
		Source:        marker,
	}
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
		"selected_count":  ref.NextItemOrder,
		"source":          ref.Source,
	}
	if ref.Meta0 != nil {
		mutation["meta0"] = *ref.Meta0
	}
	if ref.ItemOrder != nil {
		mutation["meta1"] = *ref.ItemOrder
	}
	if ref.Meta2 != nil {
		mutation["meta2"] = *ref.Meta2
	}
	return mutation
}

func itemReceivedKnownIncomplete() []string {
	return []string{
		"out-of-band inventory publication is not proof of a vendor UI notification",
	}
}

func (s *Server) applyGrantItem(ctx context.Context, payload json.RawMessage) (db.Item, error) {
	var input db.GrantItemInput
	if err := json.Unmarshal(payload, &input); err != nil {
		return db.Item{}, err
	}
	if input.RuntimeKeyHex != "" {
		normalized, err := normalizeRuntimeKeyHex(input.RuntimeKeyHex)
		if err != nil {
			return db.Item{}, err
		}
		input.RuntimeKeyHex = normalized
	}
	if input.SelectedRef != nil && input.SelectedRef.RuntimeKeyHex != "" {
		normalized, err := normalizeRuntimeKeyHex(input.SelectedRef.RuntimeKeyHex)
		if err != nil {
			return db.Item{}, err
		}
		input.SelectedRef.RuntimeKeyHex = normalized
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
	return s.Store.GrantItem(ctx, input)
}

func (s *Server) applyEquipItem(ctx context.Context, payload json.RawMessage) (db.Item, error) {
	var input equipItemRequest
	if err := json.Unmarshal(payload, &input); err != nil {
		return db.Item{}, err
	}
	runtimeKeyHex, err := normalizeRuntimeKeyHex(input.RuntimeKeyHex)
	if err != nil {
		return db.Item{}, err
	}
	if runtimeKeyHex == "" {
		return db.Item{}, fmt.Errorf("payload.runtime_key_hex is required")
	}
	item, err := s.Store.ItemByRuntimeKey(ctx, runtimeKeyHex)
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
	if input.Bucket != item.Bucket {
		return db.Item{}, fmt.Errorf("equipment bucket differs from item bucket")
	}
	err = s.Store.APIMutate(ctx, db.APIMutation{Action: "EquipItem", CharacterID: input.CharacterID, ItemKey: runtimeKeyHex})
	if err != nil {
		return db.Item{}, err
	}
	return s.Store.ItemByRuntimeKey(ctx, runtimeKeyHex)
}

func (s *Server) applyMoveItem(ctx context.Context, payload json.RawMessage) (db.Item, error) {
	var input moveItemRequest
	if err := json.Unmarshal(payload, &input); err != nil {
		return db.Item{}, err
	}
	runtimeKeyHex, err := normalizeRuntimeKeyHex(input.RuntimeKeyHex)
	if err != nil {
		return db.Item{}, err
	}
	if runtimeKeyHex == "" {
		return db.Item{}, fmt.Errorf("payload.runtime_key_hex is required")
	}
	if input.Container == "" {
		return db.Item{}, fmt.Errorf("payload.container is required")
	}
	if input.Container != "vault" && input.Container != "backpack" {
		return db.Item{}, fmt.Errorf("move destination must be vault or backpack")
	}
	item, err := s.Store.ItemByRuntimeKey(ctx, runtimeKeyHex)
	if err != nil {
		return db.Item{}, err
	}
	_, character, err := s.Store.SelectedAccount(ctx)
	if err != nil {
		return db.Item{}, err
	}
	err = s.Store.APIMutate(ctx, db.APIMutation{Action: "TransferItem", CharacterID: character.ID, ItemKey: item.RuntimeKeyHex, Amount: item.StackCount, ToVault: input.Container == "vault"})
	if err != nil {
		return db.Item{}, err
	}
	return s.Store.ItemByRuntimeKey(ctx, runtimeKeyHex)
}
