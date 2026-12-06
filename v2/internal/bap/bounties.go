package bap

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func (s *Session) handleItemUse(ctx context.Context, plain Plaintext) error {
	r, ok := ParseUseItemRequest(plain.Payload)
	if !ok {
		return fmt.Errorf("malformed item-use request")
	}
	if s.role != "main" || s.server == nil || s.server.Store == nil || !r.HasKey || r.ItemKey == 0 || r.Count != 1 {
		return s.sendItemUseRejection(ctx, plain.Context)
	}
	// Native Square dismantling uses this same0192 schema. The exact typed
	// item definition distinguishes it from bounty/package consumption.
	definition, known := s.inventoryActionDefinition(r.RawKind)
	if !known {
		return s.sendItemUseRejection(ctx, plain.Context)
	}
	r.RawKind = definition.RawKind
	if definition.ItemType == 3 {
		return s.handleWeaponDismantle(ctx, plain, r)
	}
	s.questSyncMu.Lock()
	defer s.questSyncMu.Unlock()
	cid, err := s.selectedCharacterID(ctx)
	if err != nil {
		return err
	}
	a, _, err := s.server.Store.SelectedAccount(ctx)
	if err != nil {
		return err
	}
	claim, applied, err := s.server.Store.ClaimBounty(ctx, a.ID, cid, fmt.Sprintf("%016x", r.ItemKey), r.RawKind)
	if err != nil {
		slog.Info("bounty claim rejected", "key", fmt.Sprintf("%016x", r.ItemKey), "reason", err)
		return s.sendItemUseRejection(ctx, plain.Context)
	}
	slog.Info("bounty redeemed", "receipt", claim, "applied", applied)
	current, _, err := s.reconcileCurrentQuestState(ctx, a.ID, cid)
	if err != nil {
		return err
	}
	mutations := current
	if claim.QuestChanges != nil {
		mutations, err = mergeQuestMutationResults(*claim.QuestChanges, current)
		if err != nil {
			return err
		}
	}
	resourceSequence, sequenceErr := s.nextResourceSeq(ctx)
	if sequenceErr != nil {
		return sequenceErr
	}
	retiredKeys := append([]string{claim.RuntimeKeyHex}, mutations.RetiredKeys...)
	body, err := BuildQuestInventoryUpdateForBuild(ctx, s.server.Store, cid, resourceSequence, retiredKeys, mutations.NativeValuesUpdated, s.activityBuild())
	if err != nil {
		return err
	}
	for _, reward := range claim.Definition.Rewards {
		if reward.Hash != investment.RewardExperience || reward.Amount <= 0 {
			continue
		}
		// XP also changes the native gameplay/card rank cache. Reuse the
		// guarded current-state publisher on retained claim retries as well.
		list, err := ParseResourceListPayload(body)
		if err != nil {
			return err
		}
		if err := s.appendMissionProgressionWorld(ctx, cid, &list); err != nil {
			return err
		}
		body, err = list.MarshalPayload()
		if err != nil {
			return err
		}
		break
	}
	award := outboundEncryptedMessage(MsgResourceList, s.nextAppSeq(ctx), body)
	return s.enqueueBatchAndWait(ctx, []outboundMessage{award, outboundEncryptedMessage(MsgGeneratedResponse, plain.Context, NewGeneratedStatus(GeneratedTokenUseItem, 0).Marshal())})
}
func (s *Session) sendItemUseRejection(ctx context.Context, contextID uint32) error {
	return s.enqueue(ctx, outboundEncryptedMessage(MsgGeneratedResponse, contextID, buildGeneratedFailure(GeneratedTokenUseItem)))
}

// 80801714.root.8: seven-bit length followed by 127 sparse 8080176b
// progression entries. root.11: 2048 optional two-bit history states.
func buildBountyProgressionDelta(progress []db.RewardProgression, claims []db.BountyClaim) []byte {
	bySlot := map[int][3]int32{}
	for _, p := range progress {
		bySlot[p.Slot] = p.Values
	}
	history := map[int]bool{}
	for _, c := range claims {
		history[c.Definition.HistoryIndex] = true
	}
	var w SchemaBitWriter
	for field := 0; field < 18; field++ {
		switch {
		case field == 8 && len(bySlot) > 0:
			w.WriteBit(true)
			w.WriteUint(uint64(progress[0].EntryCount), 7)
			for slot := 0; slot < progress[0].EntryCount; slot++ {
				v, ok := bySlot[slot]
				for _, x := range v {
					w.WriteBit(ok)
					if ok {
						w.WriteUint(uint64(uint32(x)+0x80000000), 32)
					}
				}
				w.WriteBit(false)
			}
		case field == 11 && len(history) > 0:
			w.WriteBit(true)
			for slot := 0; slot < 2048; slot++ {
				w.WriteBit(history[slot])
				if history[slot] {
					w.WriteUint(3, 2)
				}
			}
		default:
			w.WriteBit(false)
		}
	}
	return w.Bytes()
}

// Recognize the native sparse progression forms: fields 0..2 absent,
// optional selected references (field 3) and 808019ff (field 4), then
// optional activity status (field 6), fields 5/7 absent and field 8 present.
// Preserve the native initialization order: do not introduce field 8 during
// the earlier inventory snapshot, which only installs item membership.
func selectedProgressionPresent(body []byte) bool {
	r := newBubbleReader(body)
	for _, f := range selectedSchemas[0x80801714].Fields[:8] {
		if !r.bit() {
			if r.err != nil {
				return false
			}
			continue
		}
		if f.Nested != 0 {
			if _, err := scanSelectedSchema(r, f.Nested, -1, 0); err != nil {
				return false
			}
		} else {
			r.u(f.Width)
		}
	}
	present := r.bit()
	return r.err == nil && present
}

// Patrol shares actor ownership and terminal-event decoding with missions.
// Its bounty policy additionally requires the native3044 kill category.
func classifyPatrolBountyIncident(in StoryIncident) (string, string) {
	kind, serial, _ := classifyMissionCombat(in)
	if kind == "kill" && !incidentHasEvent(in, 3044) {
		return "", ""
	}
	return kind, serial
}
func (s *Session) handlePatrolBountyIncident(ctx context.Context, a *activityInstance, req SelectedAccountRequest) error {
	if req.Kind != SAIncident || s.restorationSocket < 2 {
		return nil
	}
	in, err := DecodeStoryIncident(req.Body)
	if err != nil {
		return nil
	}
	event, serial := classifyPatrolBountyIncident(in)
	if event == "" {
		return nil
	}
	ownerAccount, ownerCharacter, ownerKnown := a.ownerIdentity()
	if !ownerKnown {
		return fmt.Errorf("invalid activity owner")
	}
	character, err := s.server.Store.Character(ctx, ownerCharacter)
	if err != nil {
		return err
	}
	// The reporting character key is present at bit 35 in all 348 kill and
	// four death reports in the reference. Do not credit another character.
	reportKey := fmt.Sprintf("%016x", readMSBUintBits(in.Payload, 35, 64))
	if character.AccountID != ownerAccount || reportKey != character.RuntimeKeyHex {
		return nil
	}
	states, err := s.server.Store.ListQuestProgress(ctx, ownerCharacter)
	if err != nil {
		return err
	}
	for _, state := range states {
		if state.Definition.RawKind != investment.BountyKindInvincible || state.ObjectivesComplete {
			continue
		}
		mode, value := "increment", int32(1)
		if event == "death" {
			mode, value = "set", 0
		}
		p, applied, e := s.server.Store.ApplyQuestProgress(ctx, db.QuestProgressMutation{CharacterID: ownerCharacter, RuntimeKeyHex: state.RuntimeKeyHex, EventID: "patrol:" + a.id + ":" + event + ":" + serial, Mode: mode, Objectives: []db.QuestObjectiveChange{{Hash: 1730759188, Value: value}}})
		if e != nil {
			return e
		}
		slog.Info("bounty combat incident", "event", event, "serial", serial, "applied", applied, "progress", p.Values[0])
		// Even a duplicate can retry a previously failed delivery.
		data, _ := json.Marshal(map[string]string{"character_id": ownerCharacter})
		for _, main := range s.server.Registry.sessionsForRole("main") {
			if main.registryAccountID() != s.registryAccountID() {
				continue
			}
			if e = main.pushPersistedQuestProgress(ctx, data); e != nil {
				slog.Warn("bounty progress delivery failed", "session_id", main.id, "err", e)
			}
		}
	}
	return nil
}

// Only authoritative bounty/quest claims set outboundMessage.bountyClaimKey.
// Capture rows, including old deletions, are filtered before this operation.
func appendBountyClaimTombstone(payload []byte, key uint64) ([]byte, error) {
	list, err := ParseResourceListPayload(payload)
	if err != nil {
		return nil, err
	}
	for i := range list.Parents {
		p := &list.Parents[i]
		if p.Type == ResourceParentInvestment {
			p.Children = append([]ResourceChild{{Token: runtimeItemChildToken, Key: key}}, p.Children...)
			return list.MarshalPayload()
		}
	}
	return nil, fmt.Errorf("bounty claim missing account parent")
}
