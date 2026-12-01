package bap

import (
	"context"
	"encoding/binary"
	"fmt"
	"log/slog"

	"github.com/kallsyms/ad-astra/v2/internal/db"
)

// 00473088 builds 0388 from signed i8/i16/i16/i32 arguments. The
// 007fadec dialog path uses sale=-1; item action 10 at 007e1760 supplies
// the native sale index. Wire integers have their sign-bit bias applied.
type QuestVendorRequest struct{ Vendor, Event, Action, Sale int }

func ParseQuestVendorRequest(p []byte) (QuestVendorRequest, bool) {
	if len(p) != 12 || binary.BigEndian.Uint16(p[:2]) != GeneratedTokenQuestProgression || p[11] != 0 {
		return QuestVendorRequest{}, false
	}
	r := QuestVendorRequest{int(p[2]) - 128, int(binary.BigEndian.Uint16(p[3:5])) - 32768, int(binary.BigEndian.Uint16(p[5:7])) - 32768, int(int64(binary.BigEndian.Uint32(p[7:11])) - 2147483648)}
	return r, r.Vendor >= 0 && r.Event >= 0 && r.Action >= 0 && r.Sale >= -1
}
func (s *Session) handleQuestVendorReward(ctx context.Context, plain Plaintext) error {
	reject := func() error {
		return s.sendEncrypted(ctx, MsgGeneratedResponse, plain.Context, buildGeneratedFailure(GeneratedTokenQuestProgression))
	}
	r, ok := ParseQuestVendorRequest(plain.Payload)
	if !ok || s.role != "main" || s.server == nil || s.server.Store == nil {
		return reject()
	}
	s.questSyncMu.Lock()
	defer s.questSyncMu.Unlock()
	account, character, e := s.accountProjectionState(ctx)
	if e != nil {
		return e
	}
	reconciled, repaired, e := s.reconcileCurrentQuestState(ctx, account.ID, character.ID)
	if e != nil {
		return e
	}
	result, applied, e := s.server.Store.ApplyQuestVendorActionRequest(ctx, db.QuestVendorActionRequest{
		AccountID: account.ID, CharacterID: character.ID,
		Vendor: r.Vendor, Event: r.Event, Action: r.Action, Sale: r.Sale,
		RequestID: fmt.Sprintf("%s/%d", s.id, plain.Context),
	})
	completion := NewGeneratedStatus(GeneratedTokenQuestProgression, 0).Marshal()
	if e != nil {
		slog.Info("quest vendor action rejected", "vendor", r.Vendor, "event", r.Event, "action", r.Action, "sale", r.Sale, "error", e)
		if !repaired {
			return reject()
		}
		// A rejected NPC action does not roll back a separately earned automatic
		// transition. Publish that current state while retaining the rejection.
		result = reconciled
		completion = buildGeneratedFailure(GeneratedTokenQuestProgression)
	} else {
		current, _, err := s.reconcileCurrentQuestState(ctx, account.ID, character.ID)
		if err != nil {
			return err
		}
		result, e = mergeQuestMutationResults(result, reconciled)
		if e != nil {
			return e
		}
		result, e = mergeQuestMutationResults(result, current)
		if e != nil {
			return e
		}
	}
	resourceSequence, sequenceErr := s.nextResourceSeq(ctx)
	if sequenceErr != nil {
		return sequenceErr
	}
	payload, e := BuildQuestInventoryUpdateForBuild(ctx, s.server.Store, character.ID, resourceSequence, result.RetiredKeys, result.NativeValuesUpdated, s.activityBuild())
	if e != nil {
		return e
	}
	message := outboundEncryptedMessage(MsgResourceList, s.nextAppSeq(ctx), payload)
	slog.Info("quest vendor action", "character", character.ID, "outcome", result.Outcome, "applied", applied, "repaired", repaired, "items", len(result.GrantedKeys))
	return s.enqueueBatchAndWait(ctx, []outboundMessage{message, outboundEncryptedMessage(MsgGeneratedResponse, plain.Context, completion)})
}
