package bap

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// This preservation demo uses the two observed starter rewards. It does not
// claim to reproduce retail RNG. The XP policy matches this mission capture. The generic
// receipt transaction persists the decision before either transport sees it.
func (a *activityInstance) completeMission(ctx context.Context) error {
	primary := a.sockets[0]
	if a.kind != "dark-within" || primary == nil || primary.server == nil || primary.server.Store == nil || primary.server.Registry == nil {
		return fmt.Errorf("mission reward services unavailable")
	}
	var main *Session
	for _, s := range primary.server.Registry.sessionsForRole("main") {
		if s.missionInstance() == a && !s.closed.Load() {
			if main != nil {
				return fmt.Errorf("ambiguous mission investment stream")
			}
			main = s
		}
	}
	if main == nil {
		return fmt.Errorf("mission investment stream unavailable")
	}
	owner := strings.SplitN(a.owner, "/", 2)
	if len(owner) != 2 {
		return fmt.Errorf("invalid mission owner")
	}
	store := primary.server.Store
	receipt, found, err := store.ActivityAwardReceipt(ctx, a.id, "mission-complete", owner[1])
	if err != nil {
		return err
	}
	if found && receipt.DeferItemsUntilReturn {
		pending, err := store.PendingActivityAwards(ctx, owner[1])
		if err != nil {
			return err
		}
		stillPending := false
		for _, award := range pending {
			stillPending = stillPending || award.InstanceID == a.id && award.EventID == receipt.EventID
		}
		if !stillPending {
			return nil
		} // A late completion retry cannot restage delivered items.
	}
	applied := false
	if !found {
		refs, err := store.ListSelectedItemReferences(ctx, owner[1])
		if err != nil {
			return err
		}
		baseline, err := ProjectCharacterInventory(ctx, store, owner[1], 0)
		if err != nil {
			return err
		}
		baseList, err := ParseResourceListPayload(baseline)
		if err != nil {
			return err
		}
		slots, count, err := missionRewardReferenceSlotsInRange(baseList, refs, 2, 163, 165)
		if err != nil {
			return err
		}
		award := db.ActivityAward{InstanceID: a.id, EventID: "mission-complete", AccountID: owner[0], CharacterID: owner[1], CompletedAtUnixMilli: time.Now().UnixMilli(), DeferItemsUntilReturn: true}
		// June 16 completion frame 51408 sets native history entry 43.
		award.CompletedHistory = []int{43}
		award.Progressions = []db.ActivityProgressionAward{{Slot: 3, Amount: 3500}, {Slot: 5, Amount: 3500}}
		for i, reward := range []struct {
			kind         int
			hash         uint32
			name, bucket string
		}{
			{0x87ee, 0x592fb552, "Duke Mk. 21", "primary"},
			{0x80e5, 0xddeb93f1, "Gatewatch Type 2", "chest"},
		} {
			hash := sha256.Sum256([]byte(fmt.Sprintf("%s/reward/%d", a.id, i)))
			key := fmt.Sprintf("%016x", binary.BigEndian.Uint64(hash[:8])&0x0fffffffffffffff|0x6000000000000000)
			meta0, meta1 := 1, count+i
			award.Items = append(award.Items, db.GrantItemInput{OwnerAccountID: owner[0], CharacterID: owner[1], RuntimeKeyHex: key, RawBAPKind: reward.kind, PublicHash: int64(reward.hash), Name: reward.name, Bucket: reward.bucket, Container: "inventory", StackCount: 1,
				SelectedRef: &db.SelectedItemReferenceInput{CharacterID: owner[1], RuntimeKeyHex: key, RawBAPKind: reward.kind, Slot: slots[i], SelectedCount: count + 2, Meta0: &meta0, Meta1: &meta1, Source: "dark-within-demo-reward"}})
		}
		receipt, applied, err = store.ApplyActivityAward(ctx, award)
		if err != nil {
			return err
		}
	}
	if applied {
		primary.server.Metrics.WorldEvent(a.kind, "completed")
	}
	a.gameplayCompletedAt = time.UnixMilli(receipt.CompletedAtUnixMilli)
	if !a.gameplayStartedAt.IsZero() {
		record, n, e := buildMissionClockRecord(int32(max(time.Duration(0), a.gameplayCompletedAt.Sub(a.gameplayStartedAt)) / (100 * time.Millisecond)))
		if e != nil {
			return e
		}
		if e = a.sendMissionRecord(ctx, StorySensorKey{0x4786c0e0, 15, 0}, record, n); e != nil {
			return e
		}
	}
	// Build both presentations from the exact same projected inventory state.
	inventory, err := ProjectCharacterInventory(ctx, store, owner[1], main.nextResourceSeq(ctx))
	if err != nil {
		return err
	}
	list, err := ParseResourceListPayload(inventory)
	if err != nil {
		return err
	}
	var rewards []missionRewardItem
	admission := ResourceParent{Type: ResourceParentInvestment, Key: defaultAccountParentKey, Sequence: list.Parents[0].Sequence}
	var memberships []SelectedReferenceEntry
	nextOrder := 0
	for _, item := range receipt.Items {
		key, err := parseHexUint64(item.RuntimeKeyHex)
		if err != nil {
			return err
		}
		var state []byte
		for _, parent := range list.Parents {
			for _, child := range parent.Children {
				if child.Token == runtimeItemChildToken && child.Key == key {
					state = child.Body
				}
			}
		}
		if state == nil {
			return fmt.Errorf("granted reward missing from projection")
		}
		rewards = append(rewards, missionRewardItem{State: state, Quantity: uint32(item.StackCount), Kind: uint16(item.RawBAPKind)})
		admission.Children = append(admission.Children, ResourceChild{Token: runtimeItemChildToken, Key: key, Body: state})
		ref := item.SelectedRef
		if ref == nil {
			return fmt.Errorf("committed reward membership missing")
		}
		kind := uint16(item.RawBAPKind)
		entry := SelectedReferenceEntry{Slot: ref.Slot, Key: &key, Kind: &kind}
		for i, v := range []*int{ref.Meta0, ref.Meta1, ref.Meta2} {
			if v != nil {
				n := int32(*v)
				entry.Meta[i] = &n
			}
		}
		memberships = append(memberships, entry)
		nextOrder = max(nextOrder, ref.SelectedCount)

	}
	admissionBody, err := BuildSelectedReferenceDeltaBody(uint32(nextOrder), memberships)
	if err != nil {
		return err
	}
	admission.Children = append(admission.Children, ResourceChild{Token: selectedCharacterSummaryChildToken, Key: selectedCharacterResourceKey, Body: admissionBody})
	progress, err := store.ListRewardProgressions(ctx, owner[1])
	if err != nil {
		return err
	}
	admission.Children = append(admission.Children, ResourceChild{Token: selectedCharacterSummaryChildToken, Key: selectedCharacterResourceKey, Body: buildBountyProgressionDelta(progress, nil)})
	inventory, err = (ResourceList{Parents: []ResourceParent{admission}}).MarshalPayload()
	if err != nil {
		return err
	}
	rewardRecord, rewardBits, err := buildMissionRewardRecord(rewards)
	if err != nil {
		return err
	}
	primary.mu.Lock()
	token := primary.serviceToken
	primary.mu.Unlock()
	status := ResourceList{Parents: []ResourceParent{{Type: ResourceParentInvestment, Key: defaultAccountParentKey, Sequence: main.nextResourceSeq(ctx), Children: []ResourceChild{{Token: selectedCharacterSummaryChildToken, Key: selectedCharacterResourceKey, Body: buildMissionCompletedStatus(token)}}}}}
	statusPayload, err := status.MarshalPayload()
	if err != nil {
		return err
	}
	if err = main.enqueueBatchAndWait(ctx, []outboundMessage{outboundEncryptedMessage(MsgResourceList, main.nextAppSeq(ctx), inventory), outboundEncryptedMessage(MsgResourceList, main.nextAppSeq(ctx), statusPayload)}); err != nil {
		return err
	}
	if err = a.project(ctx, game.Command{ID: "results-preparation", Type: "results.prepare", Objective: "dark_within"}); err != nil {
		return err
	}
	if err = a.sendMissionRecord(ctx, StorySensorKey{0x4786c0e0, 15, 0}, rewardRecord, rewardBits); err != nil {
		return err
	}
	deadline := time.UnixMilli(receipt.CompletedAtUnixMilli).Add(30 * time.Second)
	remaining := max(int32(0), int32((time.Until(deadline)+100*time.Millisecond-1)/(100*time.Millisecond)))
	if err = a.sendMissionCountdown(ctx, remaining); err != nil {
		return err
	}
	if !a.resultsScheduled {
		a.resultsScheduled = true
		time.AfterFunc(max(time.Duration(0), time.Until(deadline)), func() {
			a.mu.Lock()
			defer a.mu.Unlock()
			if a.retired || primary.closed.Load() || ctx.Err() != nil {
				return
			}
			err := a.game.Dispatch(ctx, game.Event{ID: "results-countdown", Type: "mission.countdown.elapsed"})
			if err == nil {
				err = a.drain(ctx)
			}
			if err != nil {
				slog.Warn("mission results countdown delivery", "instance_id", a.id, "error", err)
			}
		})
	}
	slog.Info("mission completion rewards", "instance_id", a.id, "applied", applied, "items", len(receipt.Items), "policy", "observed-starter-pair")
	return nil
}

func buildMissionCompletedStatus(token [8]byte) []byte {
	var w SchemaBitWriter
	for field := 0; field < 18; field++ {
		w.WriteBit(field == 6)
		if field != 6 {
			continue
		}
		w.WriteUint(0x80a5, 16) // The Dark Within activity node165.
		w.WriteUint(0x7fff, 16)
		w.WriteUint(0x7fffffff, 32)
		w.WriteUint(0x80000003, 32)
		w.WriteUint(binary.BigEndian.Uint64(token[:]), 64)
		w.WriteBit(true)
	}
	return w.Bytes()
}

func (a *activityInstance) sendMissionCountdown(ctx context.Context, remaining int32) error {
	if a.startedAt.IsZero() {
		return fmt.Errorf("mission launch clock unavailable")
	}
	// Capture-backed encounter activations may advance this stream's clock.
	// The timer sample must share the outgoing S05 clock, not elapsed wall time
	// measured from launch before those jumps (which displays immediate zero).
	primary := a.sockets[0]
	if primary == nil || primary.closed.Load() {
		return fmt.Errorf("mission primary unavailable")
	}
	primary.mu.Lock()
	stream := primary.restorationWire()
	stream.advanceSensorClock(time.Now())
	ticks := int64(stream.sensorSequence) + 1
	primary.mu.Unlock()
	if ticks < 0 || ticks > 0x7fffffff {
		return fmt.Errorf("mission clock outside wire range")
	}
	record, n, err := buildMissionTimerRecord(remaining, int32(ticks))
	if err != nil {
		return err
	}
	return a.sendMissionRecord(ctx, StorySensorKey{0x4786c0e0, 17, 2}, record, n)
}

func (a *activityInstance) sendMissionRecord(ctx context.Context, key StorySensorKey, record []byte, n int) error {
	if n < 0 || n > len(record)*8 {
		return fmt.Errorf("invalid mission record length")
	}
	primary := a.sockets[0]
	if primary == nil || primary.closed.Load() {
		return fmt.Errorf("mission primary unavailable")
	}
	body, err := buildMissionRecordBody(key, record, n)
	if err != nil {
		return err
	}
	primary.mu.Lock()
	response := primary.restorationWire().sensorResponse(primary.serviceToken, body)
	primary.mu.Unlock()
	return primary.sendSelectedAccountResponsesAndWait(ctx, []SelectedAccountResponse{response})
}

func buildMissionRecordBody(key StorySensorKey, record []byte, n int) ([]byte, error) {
	if n < 0 || n > len(record)*8 {
		return nil, fmt.Errorf("invalid mission record length")
	}
	var w SchemaBitWriter
	w.WriteUint(0, 8)
	w.WriteBit(false)
	w.WriteUint(0, 32)
	w.WriteBit(false)
	w.WriteBit(true)
	w.WriteUint(uint64(key.Key), 32)
	w.WriteUint(uint64(key.Variant+1), 7)
	w.WriteUint(uint64(key.Index+32768), 16)
	w.WriteUint(uint64(n), 32)
	for bit := 0; bit < n; bit++ {
		w.WriteBit(readMSBUintBits(record, bit, 1) != 0)
	}
	w.WriteBit(false)
	return w.Bytes(), nil
}

// Both inputs are derived from stored membership. Pending rewards reserve their
// dedicated slots until the player continues past the results page.
func missionRewardReferenceSlotsInRange(list ResourceList, refs []db.SelectedItemReference, n, start, end int) ([]int, int, error) {
	used := map[int]bool{}
	next := 0
	for _, p := range list.Parents {
		if p.Type != ResourceParentInvestment {
			continue
		}
		for _, c := range p.Children {
			if c.Token != selectedCharacterSummaryChildToken {
				continue
			}
			entries, err := selectedReferencePrefix(c.Body)
			if err != nil {
				return nil, 0, err
			}
			for _, e := range entries {
				used[e.Slot] = true
				if e.Meta[1] != nil {
					next = max(next, int(*e.Meta[1])+1)
				}
			}
		}
	}
	for _, r := range refs {
		used[r.Slot] = true
		next = max(next, r.SelectedCount)
		if r.Meta1 != nil {
			next = max(next, *r.Meta1+1)
		}
	}
	var slots []int
	for slot := start; slot < end && len(slots) < n; slot++ {
		if !used[slot] {
			slots = append(slots, slot)
		}
	}
	if n < 1 || len(slots) != n {
		return nil, 0, fmt.Errorf("mission reward references full")
	}
	return slots, next, nil
}
