package bap

import (
	"context"
	"encoding/binary"
	"fmt"
	"log/slog"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

// VendorPurchaseRequest follows the native 007e1304 -> 00472f50 -> 00c4f3e8
// path: sign-biased vendor i8, sale i16, then an optional u64 timestamp. The
// timestamp is not a unique purchase ID. Multiple sales can occur in one second.
type VendorPurchaseRequest struct {
	Vendor, Sale int
	HasTimestamp bool
	Timestamp    uint64
}

func ParseVendorPurchaseRequest(p []byte) (VendorPurchaseRequest, bool) {
	if len(p) < 6 || binary.BigEndian.Uint16(p[:2]) != GeneratedTokenVendorPurchase {
		return VendorPurchaseRequest{}, false
	}
	r := VendorPurchaseRequest{Vendor: int(p[2]) - 128, Sale: int(binary.BigEndian.Uint16(p[3:5])) - 32768}
	bits := newBubbleReader(p[5:])
	r.HasTimestamp = bits.bit()
	if r.HasTimestamp {
		r.Timestamp = bits.u(64)
	}
	return r, r.Vendor >= 0 && r.Sale >= 0 && bits.padding()
}

func (s *Session) handleVendorPurchase(ctx context.Context, plain Plaintext) error {
	reject := func() error {
		return s.sendEncrypted(ctx, MsgGeneratedResponse, plain.Context, buildGeneratedFailure(GeneratedTokenVendorPurchase))
	}
	request, ok := ParseVendorPurchaseRequest(plain.Payload)
	if !ok || s.role != "main" || s.server == nil || s.server.Store == nil {
		return reject()
	}
	if _, supported := investment.QuestVendorPurchasePolicyBySale(request.Vendor, request.Sale); supported {
		return s.handleQuestVendorPurchase(ctx, plain, request)
	}
	account, character, err := s.server.selectedAccount(ctx)
	if err != nil {
		return err
	}
	store, err := s.server.Store.WithAccount(ctx, account.ID)
	if err != nil {
		return err
	}
	receipt, applied, err := store.PurchaseEngram(ctx, fmt.Sprintf("%s/%d", s.id, plain.Context), db.VendorPurchase{CharacterID: character.ID, Vendor: request.Vendor, Sale: request.Sale, HasTimestamp: request.HasTimestamp, Timestamp: request.Timestamp})
	if err != nil {
		slog.Info("vendor purchase rejected", "vendor", request.Vendor, "sale", request.Sale, "error", err)
		return reject()
	}
	sequence, err := s.nextResourceSeq(ctx)
	if err != nil {
		return err
	}
	// Always project current state, including on retry after a later transfer or
	// dismantle. The tombstone retires the consumed engram's original identity.
	payload, _, err := BuildInventoryMutationResourcesForBuild(ctx, store, InventoryMutation{CharacterID: character.ID, OldRuntimeKeyHex: receipt.ConsumedKey, Sequence: sequence}, s.activityBuild())
	if err != nil {
		return err
	}
	slog.Info("vendor purchase", "character", character.ID, "vendor", request.Vendor, "sale", request.Sale, "consumed", receipt.ConsumedKey, "granted", receipt.GrantedKey, "applied", applied)
	return s.enqueueBatch(ctx, []outboundMessage{
		outboundEncryptedMessage(MsgResourceList, s.nextAppSeq(ctx), payload),
		outboundEncryptedMessage(MsgGeneratedResponse, plain.Context, NewGeneratedStatus(GeneratedTokenVendorPurchase, 0).Marshal()),
	})
}

func (s *Session) handleQuestVendorPurchase(ctx context.Context, plain Plaintext, request VendorPurchaseRequest) error {
	s.questSyncMu.Lock()
	defer s.questSyncMu.Unlock()
	account, character, err := s.accountProjectionState(ctx)
	if err != nil {
		return err
	}
	changes, applied, err := s.server.Store.ApplyQuestVendorPurchase(ctx, db.QuestVendorPurchaseRequest{
		AccountID: account.ID, CharacterID: character.ID,
		RequestID: fmt.Sprintf("%s/%d", s.id, plain.Context), Vendor: request.Vendor, Sale: request.Sale,
		HasTimestamp: request.HasTimestamp, Timestamp: request.Timestamp,
	})
	if err != nil {
		slog.Info("quest vendor purchase rejected", "vendor", request.Vendor, "sale", request.Sale, "error", err)
		return s.sendEncrypted(ctx, MsgGeneratedResponse, plain.Context, buildGeneratedFailure(GeneratedTokenVendorPurchase))
	}
	current, _, err := s.reconcileCurrentQuestState(ctx, account.ID, character.ID)
	if err != nil {
		return err
	}
	changes, err = mergeQuestMutationResults(changes, current)
	if err != nil {
		return err
	}
	changes, _, err = s.currentQuestPublication(ctx, character.ID, changes)
	if err != nil {
		return err
	}
	sequence, err := s.nextResourceSeq(ctx)
	if err != nil {
		return err
	}
	payload, err := BuildQuestInventoryUpdateForBuild(ctx, s.server.Store, character.ID, sequence, changes.RetiredKeys, changes.NativeValuesUpdated, s.activityBuild())
	if err != nil {
		return err
	}
	slog.Info("quest vendor purchase", "character", character.ID, "vendor", request.Vendor, "sale", request.Sale, "applied", applied)
	return s.enqueueBatchAndWait(ctx, []outboundMessage{
		outboundEncryptedMessage(MsgResourceList, s.nextAppSeq(ctx), payload),
		outboundEncryptedMessage(MsgGeneratedResponse, plain.Context, NewGeneratedStatus(GeneratedTokenVendorPurchase, 0).Marshal()),
	})
}
