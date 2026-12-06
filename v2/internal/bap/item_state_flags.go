package bap

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

// Native 007e12fc actions11/12 set/clear reference+0x18 bit1, while actions8/9
// set/clear bit0. Actual 0196 Lock/Track requests preserve the other low bits.
const inventoryReferenceTracked int32 = investment.ItemStateTracked

func trackedReferenceFlags(flags int32, tracked bool) int32 {
	flags &^= inventoryReferenceTracked
	if tracked {
		flags |= inventoryReferenceTracked
	}
	return flags
}

func (s *Session) handleItemStateFlags(ctx context.Context, plain Plaintext) error {
	reject := func(reason string) error {
		slog.Info("item state flags rejected", "reason", reason)
		return s.sendEncrypted(ctx, MsgGeneratedResponse, plain.Context, buildGeneratedFailure(GeneratedTokenItemStateFlags))
	}
	request, ok := ParseItemStateFlagsRequest(plain.Payload)
	if !ok || !request.HasKey || request.ItemKey>>60 != 6 || request.Flags < 0 || request.Flags > 255 {
		return reject("invalid item state flags request")
	}
	if s.role != "main" || s.server == nil || s.server.Store == nil {
		return reject("main inventory unavailable")
	}
	account, character, err := s.accountProjectionState(ctx)
	if err != nil || character.ID == "" {
		return reject("no owned selected character")
	}
	store, err := s.server.Store.WithAccount(ctx, account.ID)
	if err != nil {
		return err
	}
	item, err := store.ItemByRuntimeKey(ctx, fmt.Sprintf("%016x", request.ItemKey))
	definition, known := s.inventoryActionDefinition(request.RawKind)
	if err != nil || !known || item.RawBAPKind != int(definition.RawKind) || (item.PublicHash != 0 && uint32(item.PublicHash) != definition.Hash) {
		return reject("item identity mismatch")
	}
	if item.CharacterID != character.ID && item.Container != "vault" {
		return reject("item is not on selected character or in owned vault")
	}
	var flags int32
	if item.Container != "vault" {
		reference, err := store.SelectedItemReference(ctx, character.ID, item.RuntimeKeyHex)
		if err != nil || reference.RawBAPKind != item.RawBAPKind {
			return reject("owned membership unavailable")
		}
		if reference.Meta2 != nil {
			flags = int32(*reference.Meta2)
		}
	}
	flags = inventoryReferenceFlags(flags, item.Locked)
	tracked, err := store.ItemTrackedStates(ctx, character.ID)
	if err != nil {
		return err
	}
	if state, present := tracked[item.RuntimeKeyHex]; present {
		flags = trackedReferenceFlags(flags, state)
	}
	const knownFlags = inventoryReferenceLocked | inventoryReferenceTracked
	if (request.Flags^flags)&0xfc != 0 {
		return reject("unrelated item flags changed")
	}
	mutation := db.APIMutation{CharacterID: character.ID, ItemKey: item.RuntimeKeyHex, ExpectedRawBAPKind: definition.RawKind, ItemHash: definition.Hash}
	switch (request.Flags ^ flags) & knownFlags {
	case 0:
		// Repeated set requests publish current authoritative state, without
		// toggling it or interpreting an unchanged legacy flag as a mutation.
	case inventoryReferenceLocked:
		mutation.Action = "SetLockState"
		mutation.State = request.Flags&inventoryReferenceLocked != 0
	case inventoryReferenceTracked:
		if item.CharacterID != character.ID || item.Bucket != "quest" {
			return reject("tracking target is not an owned quest")
		}
		mutation.Action = "SetQuestTrackedState"
		mutation.State = request.Flags&inventoryReferenceTracked != 0
	default:
		return reject("multiple item flags changed")
	}
	if mutation.Action != "" {
		if err := store.APIMutate(ctx, mutation); err != nil {
			return reject(err.Error())
		}
	}
	body, _ := json.Marshal(map[string]string{"character_id": character.ID})
	if err := s.pushAPIInventory(ctx, DebugEvent{Type: "api_inventory_sync", Payload: body}); err != nil {
		return err
	}
	return s.sendEncrypted(ctx, MsgGeneratedResponse, plain.Context, NewGeneratedStatus(GeneratedTokenItemStateFlags, s.nextGeneratedSequence()).Marshal())
}
