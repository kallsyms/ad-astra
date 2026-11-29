package bap

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"log/slog"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

// Definition action selectors observed in native Primary weapon and Chest Armor
// round trips, General Vault Store/Take requests, and Special weapon Store. These describe bucket
// contexts, not generic weapon/armor operations or item kinds. Unobserved selectors
// are not inferred. Deposit/withdraw must not be inferred by toggling location:
// retrying a deposit is never a withdrawal.
type InventoryAction uint16

const (
	InventoryDepositPrimaryWeapon InventoryAction = 0x9a82
	InventoryDepositSpecialWeapon InventoryAction = 0x9a83
	InventoryDepositGeneral       InventoryAction = 0x9a85
	InventoryDepositChestArmor    InventoryAction = 0x9a89
	InventoryWithdrawChestArmor   InventoryAction = 0x9a96
	InventoryWithdrawGeneral      InventoryAction = 0x9a97
	// Observed for both Primary and Special weapons; no other subtype claim.
	InventoryWithdrawWeapon InventoryAction = 0x9a98
)

func (s *Session) handleInventoryAction(ctx context.Context, plain Plaintext, token uint16) error {
	failure := func(reason string) error {
		slog.Info("inventory action rejected", "token", fmt.Sprintf("%04x", token), "reason", reason)
		return s.sendEncrypted(ctx, MsgGeneratedResponse, plain.Context, buildGeneratedFailure(token))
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
		case InventoryDepositPrimaryWeapon, InventoryDepositSpecialWeapon, InventoryDepositChestArmor, InventoryDepositGeneral:
			mutation.ToVault = true
		case InventoryWithdrawWeapon, InventoryWithdrawChestArmor, InventoryWithdrawGeneral:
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
		switch InventoryAction(req.Operation) {
		case InventoryDepositPrimaryWeapon:
			if item.Bucket != "primary" {
				return failure("item is not a Primary weapon")
			}
		case InventoryDepositSpecialWeapon:
			if item.Bucket != "special" {
				return failure("item is not a Special weapon")
			}
		case InventoryDepositChestArmor:
			if item.Bucket != "chest" {
				return failure("item is not Chest armor")
			}
		case InventoryDepositGeneral, InventoryWithdrawGeneral:
			if investment.VaultBucketHash(item.Bucket) != investment.GeneralVaultBucketHash {
				return failure("item is not in the General Vault category")
			}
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
