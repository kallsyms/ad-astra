package bap

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/kallsyms/ad-astra/v2/internal/db"
)

func (s *Session) handleWeaponDismantle(ctx context.Context, plain Plaintext, request UseRewardPackageRequest) error {
	reject := func(reason string) error {
		slog.Info("weapon dismantle rejected", "reason", reason)
		return s.sendBountyRejection(ctx, plain.Context)
	}
	if request.PackageKey>>60 != 6 {
		return reject("invalid runtime weapon key")
	}
	account, character, err := s.accountProjectionState(ctx)
	if err != nil || character.ID == "" {
		return reject("no owned selected character")
	}
	s.questSyncMu.Lock()
	defer s.questSyncMu.Unlock()
	receipt, applied, err := s.server.Store.DismantleWeapon(ctx, db.ItemDismantleRequest{
		AccountID: account.ID, CharacterID: character.ID, RequestID: fmt.Sprintf("%s/%d", s.id, plain.Context),
		ItemKey: fmt.Sprintf("%016x", request.PackageKey), RawKind: request.RawKind, Count: request.Count,
	})
	if err != nil {
		return reject(err.Error())
	}
	slog.Info("weapon dismantled", "item_key", fmt.Sprintf("%016x", request.PackageKey), "policy", receipt.PolicyVersion, "applied", applied)
	sequence, err := s.nextResourceSeq(ctx)
	if err != nil {
		return err
	}
	changes := receipt.Inventory
	payload, err := BuildQuestInventoryUpdate(ctx, s.server.Store, character.ID, sequence, changes.RetiredKeys, changes.NativeValuesUpdated)
	if err != nil {
		return err
	}
	// Publish the exact retired identity and all current material/core state in
	// one batch. Delivery retries rebuild current inventory from the receipt.
	return s.enqueueBatchAndWait(ctx, []outboundMessage{
		outboundEncryptedMessage(MsgResourceList, s.nextAppSeq(ctx), payload),
		outboundEncryptedMessage(MsgGeneratedResponse, plain.Context, NewGeneratedStatus(GeneratedTokenUseRewardPackage, 0).Marshal()),
	})
}
