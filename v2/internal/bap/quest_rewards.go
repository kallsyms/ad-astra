package bap

import (
	"context"
	"encoding/binary"
	"log/slog"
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
		return s.sendEncrypted(ctx, MsgGeneratedResponse, plain.Context, NewGeneratedStatus(GeneratedTokenQuestProgression, 1).Marshal())
	}
	r, ok := ParseQuestVendorRequest(plain.Payload)
	if !ok || s.role != "main" || s.server == nil || s.server.Store == nil {
		return reject()
	}
	account, character, e := s.server.selectedAccount(ctx)
	if e != nil {
		return e
	}
	claim, applied, e := s.server.Store.CompleteVendorQuestReward(ctx, account.ID, character.ID, r.Vendor, r.Event, r.Action, r.Sale)
	if e != nil {
		slog.Info("quest vendor reward rejected", "vendor", r.Vendor, "event", r.Event, "sale", r.Sale, "error", e)
		return reject()
	}
	resourceSequence, sequenceErr := s.nextResourceSeq(ctx)
	if sequenceErr != nil {
		return sequenceErr
	}
	payload, e := ProjectCharacterInventory(ctx, s.server.Store, character.ID, resourceSequence)
	if e != nil {
		return e
	}
	message := outboundEncryptedMessage(MsgResourceList, s.nextAppSeq(ctx), payload)
	if applied {
		message.bountyClaimKey, e = parseHexUint64(claim.RuntimeKeyHex)
		if e != nil {
			return e
		}
	}
	slog.Info("quest vendor reward", "character", character.ID, "step", claim.StepHash, "applied", applied, "items", len(claim.GrantedItems))
	return s.enqueueBatch(ctx, []outboundMessage{message, outboundEncryptedMessage(MsgGeneratedResponse, plain.Context, NewGeneratedStatus(GeneratedTokenQuestProgression, 0).Marshal())})
}
