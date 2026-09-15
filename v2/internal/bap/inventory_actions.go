package bap

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"log/slog"

	"github.com/kallsyms/ad-astra/v2/internal/db"
)

// Definition action selectors observed in the June 9 vault round trip. These
// are not item kinds, and deposit/withdraw must not be inferred by toggling the
// current location: retrying a deposit is never a withdrawal.
type InventoryAction uint16

const (
	InventoryDepositWeapon  InventoryAction = 0x9a82
	InventoryDepositArmor   InventoryAction = 0x9a89
	InventoryWithdrawArmor  InventoryAction = 0x9a96
	InventoryWithdrawWeapon InventoryAction = 0x9a98
)

func (s *Session) handleInventoryAction(ctx context.Context, plain Plaintext, token uint16) error {
	failure := func(reason string) error {
		slog.Info("inventory action rejected", "token", fmt.Sprintf("%04x", token), "reason", reason)
		return s.sendEncrypted(ctx, MsgGeneratedResponse, plain.Context, NewGeneratedStatus(token, 1).Marshal())
	}
	if s.role != "main" || s.server == nil || s.server.Store == nil {
		return failure("main inventory unavailable")
	}
	account, c, err := s.accountProjectionState(ctx)
	if err != nil || c.ID == "" {
		return failure("no selected character")
	}
	store, err := s.server.Store.WithAccount(ctx, account.ID)
	if err != nil {
		return err
	}
	mutation := db.APIMutation{CharacterID: c.ID}
	if token == GeneratedTokenEquipItem {
		req, ok := ParseEquipItemRequest(plain.Payload)
		if !ok {
			return failure("invalid equip request")
		}
		mutation.Action = "EquipItem"
		mutation.ItemKey = fmt.Sprintf("%016x", req.ItemKey)
	} else {
		req, ok := ParseVaultTransferRequest(plain.Payload)
		if !ok || req.ItemKey == 0 || req.Tail[6] != 0 {
			return failure("unsupported container action")
		}
		switch InventoryAction(req.Operation) {
		case InventoryDepositWeapon, InventoryDepositArmor:
			mutation.ToVault = true
		case InventoryWithdrawWeapon, InventoryWithdrawArmor:
			mutation.ToVault = false
		default:
			return failure("unmapped container action selector")
		}
		item, e := store.ItemByRuntimeKey(ctx, fmt.Sprintf("%016x", req.ItemKey))
		if e != nil {
			return failure("item not owned")
		}
		if int(binary.BigEndian.Uint16(req.Tail[:2])) != item.RawBAPKind {
			return failure("item kind mismatch")
		}
		mutation.Action = "TransferItem"
		mutation.ItemKey = item.RuntimeKeyHex
		mutation.Amount = int(int32(binary.BigEndian.Uint32(req.Tail[2:6]) ^ 0x80000000))
	}
	if err = store.APIMutate(ctx, mutation); err != nil {
		return failure(err.Error())
	}
	body, _ := json.Marshal(map[string]string{"character_id": c.ID})
	if err = s.pushAPIInventory(ctx, DebugEvent{Type: "api_inventory_sync", Payload: body}); err != nil {
		return err
	}
	return s.sendEncrypted(ctx, MsgGeneratedResponse, plain.Context, NewGeneratedStatus(token, s.nextGeneratedSequence()).Marshal())
}
