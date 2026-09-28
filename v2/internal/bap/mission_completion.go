package bap

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/game"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

// Fixed story-item decisions preserve observed Titan rewards. Strike loot uses
// a separately documented reconstruction policy, not recovered retail RNG.
// Names, hashes and buckets come from the catalog; XP uses the shared policy.
type missionCompletionPolicy struct {
	items       []uint16
	history     int
	activity    uint16
	statusValue uint32 // Selected-character activity field 3, as captured.
}

func completionPolicy(kind string) (missionCompletionPolicy, bool) {
	switch kind {
	case "guardian-intro":
		return missionCompletionPolicy{[]uint16{0x8dbd}, 40, 161, 1}, true
	case "restoration":
		// June16 main5341: Scoutmail and Calcutta-LR1; history42.
		return missionCompletionPolicy{[]uint16{0x80cf, 0x87e7}, 42, 163, 2}, true
	case "dark-within":
		return missionCompletionPolicy{[]uint16{0x87ee, 0x80e5}, 43, 165, 3}, true
	case "devils-lair":
		// July27 main1064 selects native activity299/value8. The static
		// activity completion mapping owns the history slot. Ordinary random
		// gear is selected per character only when creating a new receipt.
		flag, ok := investment.ActivityCompletionFlag(devilsLairHash)
		if !ok {
			return missionCompletionPolicy{}, false
		}
		return missionCompletionPolicy{nil, flag.SourceSlot, 299, 8}, true
	case "warmind":
		// June16 main60772: Gatewatch Type3 and Marshal-A1; history44.
		return missionCompletionPolicy{[]uint16{0x80e2, 0x87ea}, 44, 167, 4}, true
	default:
		return missionCompletionPolicy{}, false
	}
}

func (a *activityInstance) completeMission(ctx context.Context) error {
	return a.completeMissionWithProject(ctx, a.project)
}

// The drain caller supplies a projection bound to its pre-drain snapshot.
// No projection may reacquire the game mutex while Drain holds it.
func (a *activityInstance) completeMissionWithProject(ctx context.Context, project func(context.Context, game.Command) error) error {
	primary := a.sockets[0]
	policy, ok := completionPolicy(a.kind)
	if !ok || primary == nil || primary.server == nil || primary.server.Store == nil || primary.server.Registry == nil {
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
		itemKinds := policy.items
		if a.kind == "devils-lair" {
			character, e := store.Character(ctx, owner[1])
			if e != nil {
				return e
			}
			itemKinds, err = investment.DevilsLairRewards(a.id, owner[1], character.Class, character.Level)
			if err != nil {
				return err
			}
		}
		var rewardItems []investment.APIItemDefinition
		for _, kind := range itemKinds {
			d, ok := investment.APIItemByRawKind(kind)
			if !ok {
				return fmt.Errorf("mission reward definition unavailable: %04x", kind)
			}
			rewardItems = append(rewardItems, d)
		}
		var slots []int
		count := 0
		if len(rewardItems) != 0 {
			slots, count, err = missionRewardReferenceSlotsInRange(baseList, refs, len(rewardItems), 163, 165)
			if err != nil {
				return err
			}
		}
		award := db.ActivityAward{InstanceID: a.id, EventID: "mission-complete", AccountID: owner[0], CharacterID: owner[1], CompletedAtUnixMilli: time.Now().UnixMilli(), DeferItemsUntilReturn: len(rewardItems) != 0}
		// Persist only this mission's completion, never unrelated captured flags.
		award.CompletedHistory = []int{policy.history}
		if a.kind == "guardian-intro" {
			award.ActivityHash = 0
			// May28 main3369 completes the playable activity at slot40.
			// Slot41 belongs to the separate follow-on cinematic (main3686).
			award.CompletedHistory = []int{40}
			award.CompleteGuardianIntro = true
			// Native main3482 equips the first ship at the same boundary that
			// releases it from results; preserve any pre-existing equipped ship.
			award.EquipEmptyBucketsOnDelivery = true
			// May28 main3264 ->3363: both progressions gain500.
			award.Progressions = []db.ActivityProgressionAward{{Slot: 3, Amount: 500}, {Slot: 5, Amount: 500}}
		}
		for i, reward := range rewardItems {
			hash := sha256.Sum256([]byte(fmt.Sprintf("%s/reward/%d", a.id, i)))
			key := fmt.Sprintf("%016x", binary.BigEndian.Uint64(hash[:8])&0x0fffffffffffffff|0x6000000000000000)
			meta0, meta1 := 1, count+i
			award.Items = append(award.Items, db.GrantItemInput{OwnerAccountID: owner[0], CharacterID: owner[1], RuntimeKeyHex: key, RawBAPKind: int(reward.RawKind), PublicHash: int64(reward.Hash), Name: reward.Name, Bucket: investment.BucketName(reward.BucketHash), Container: "inventory", StackCount: 1,
				SelectedRef: &db.SelectedItemReferenceInput{CharacterID: owner[1], RuntimeKeyHex: key, RawBAPKind: int(reward.RawKind), Slot: slots[i], SelectedCount: count + len(rewardItems), Meta0: &meta0, Meta1: &meta1, Source: a.kind + "-mission-reward"}})
		}
		receipt, applied, err = store.ApplyActivityAward(ctx, award)
		if err != nil {
			return err
		}
	}
	// Quest credit requires the durable mission receipt. Run it even after item
	// delivery so an interrupted completion can recover without restaging loot.
	if err = a.advanceMissionQuests(ctx, main); err != nil {
		if !errors.Is(err, db.ErrMissionQuestBaseline) {
			return fmt.Errorf("mission quest progression: %w", err)
		}
		// An unknown quest baseline cannot invalidate the completed
		// mission. Leave quest counters/claims untouched and allow results.
		// An explicit retry can reconcile after trusted baseline initialization.
		slog.Warn("mission quest progression deferred; objective baseline required", "instance_id", a.id, "error", err)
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
	parentKey, characterKey, err := ownedInvestmentKeys(ctx, store, owner[1])
	if err != nil {
		return err
	}
	var rewards []missionRewardItem
	admission := ResourceParent{Type: ResourceParentInvestment, Key: parentKey, Sequence: list.Parents[0].Sequence}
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
	if len(memberships) != 0 {
		admissionBody, err := BuildSelectedReferenceDeltaBody(uint32(nextOrder), memberships)
		if err != nil {
			return err
		}
		admission.Children = append(admission.Children, ResourceChild{Token: selectedCharacterSummaryChildToken, Key: characterKey, Body: admissionBody})
	} // XP-only completion must not reset selected membership count to zero.
	progress, err := store.ListRewardProgressions(ctx, owner[1])
	if err != nil {
		return err
	}
	admission.Children = append(admission.Children, ResourceChild{Token: selectedCharacterSummaryChildToken, Key: characterKey, Body: buildBountyProgressionDelta(progress, nil)})
	// Publish the committed history immediately, including the intro's cleared
	// first-run flag. Waiting for a later login leaves Director eligibility stale.
	history, err := selectedHistoryDeltaFromInventory(inventory, nil)
	if err != nil {
		return err
	}
	admission.Children = append(admission.Children, ResourceChild{Token: selectedCharacterSummaryChildToken, Key: characterKey, Body: history})
	completion := ResourceList{Parents: []ResourceParent{admission}}
	if err = main.appendMissionProgressionWorld(ctx, owner[1], &completion); err != nil {
		return err
	}
	inventory, err = completion.MarshalPayload()
	if err != nil {
		return err
	}
	rewardRecord, rewardBits, err := buildMissionRewardRecord(rewards)
	if err != nil {
		return err
	}
	primary.mu.Lock()
	if core := primary.selectedCore; core != nil {
		key := StorySensorKey{0x4786c0e0, 15, 0}
		board, ok := core.MissionAuthority[key].(ActivityScoreboard)
		if !ok {
			board = ActivityScoreboard{Players: resourcePointer([]ActivityScoreboardPlayer{{CharacterKey: resourcePointer(core.Join.Identity.CharacterKey)}})}
		}
		if board.Players != nil && len(*board.Players) > 0 {
			(*board.Players)[0].Rewards = &rewards
		}
		if core.MissionAuthority == nil {
			core.MissionAuthority = map[StorySensorKey]missionSensorState{}
		}
		core.MissionAuthority[key] = board
	}
	token := primary.serviceToken
	primary.mu.Unlock()
	statusBody := buildMissionCompletedStatusFor(token, policy.activity, policy.statusValue)
	status := ResourceList{Parents: []ResourceParent{{Type: ResourceParentInvestment, Key: parentKey, Sequence: main.nextResourceSeq(ctx), Children: []ResourceChild{{Token: selectedCharacterSummaryChildToken, Key: characterKey, Body: statusBody}}}}}
	statusPayload, err := status.MarshalPayload()
	if err != nil {
		return err
	}
	if err = main.enqueueBatchAndWait(ctx, []outboundMessage{outboundEncryptedMessage(MsgResourceList, main.nextAppSeq(ctx), inventory), outboundEncryptedMessage(MsgResourceList, main.nextAppSeq(ctx), statusPayload)}); err != nil {
		return err
	}
	// Each adapter can supply its native results preparation. Guardian uses
	// the ship cinematic's retirement instead of an immediate controller change.
	resultsName := strings.ReplaceAll(a.kind, "-", "_")
	if _, err := storyEffectCommands("results.prepare/" + resultsName); err == nil || a.kind == "devils-lair" {
		if err = project(ctx, game.Command{ID: "results-preparation", Type: "results.prepare", Objective: resultsName}); err != nil {
			return err
		}
	}
	if err = a.sendMissionRecord(ctx, StorySensorKey{0x4786c0e0, 15, 0}, rewardRecord, rewardBits); err != nil {
		return err
	}
	if a.kind == "guardian-intro" {
		return nil
	} // Results follow the ship cinematic's live retirement.
	deadline := time.UnixMilli(receipt.CompletedAtUnixMilli).Add(30 * time.Second)
	remaining := max(int32(0), int32((time.Until(deadline)+100*time.Millisecond-1)/(100*time.Millisecond)))
	if err = a.sendMissionCountdown(ctx, remaining); err != nil {
		return err
	}
	a.scheduleMissionResults(ctx, primary, time.Until(deadline), func(delay time.Duration, callback func()) {
		time.AfterFunc(delay, callback)
	}, a.drain)
	slog.Info("mission completion rewards", "instance_id", a.id, "applied", applied, "items", len(receipt.Items), "policy", a.kind)
	return nil
}

// Caller holds the activity lock. after must queue callbacks, never run them
// inline. Injection keeps failure/retry tests independent of the 30-second wait.
// This is same-session recovery only: no retired instance or replacement stream
// inherits this timer. Successful dispatch is durable under the stable event ID.
func (a *activityInstance) scheduleMissionResults(ctx context.Context, primary *Session, delay time.Duration, after func(time.Duration, func()), drain func(context.Context) error) {
	stopped := func() bool {
		return ctx.Err() != nil || a.retired || primary == nil || primary.closed.Load() || a.sockets[0] != primary
	}
	if a.resultsScheduled || stopped() {
		return
	}
	a.resultsScheduled = true
	retryDelay := time.Second
	var attempt func()
	attempt = func() {
		a.mu.Lock()
		defer a.mu.Unlock()
		if stopped() {
			a.resultsScheduled = false
			return
		}
		err := a.game.Dispatch(ctx, game.Event{ID: "results-countdown", Type: "mission.countdown.elapsed"})
		if err == nil {
			err = drain(ctx)
		}
		if err == nil {
			return // Completed latch prevents subsequent completion retries.
		}
		if stopped() {
			a.resultsScheduled = false
			return
		}
		slog.Warn("mission results countdown delivery; retry scheduled", "instance_id", a.id, "error", err, "retry_after", retryDelay)
		after(retryDelay, attempt)
		retryDelay = min(2*retryDelay, 30*time.Second)
	}
	after(max(time.Duration(0), delay), attempt)
}

func buildMissionCompletedStatusFor(token [8]byte, activity uint16, state uint32) []byte {
	var w SchemaBitWriter
	for field := 0; field < 18; field++ {
		w.WriteBit(field == 6)
		if field != 6 {
			continue
		}
		w.WriteUint(uint64(activity+0x8000), 16)
		w.WriteUint(0x7fff, 16)
		w.WriteUint(0x7fffffff, 32)
		w.WriteUint(uint64(state+0x80000000), 32)
		w.WriteUint(binary.BigEndian.Uint64(token[:]), 64)
		w.WriteBit(true)
	}
	return w.Bytes()
}

func (a *activityInstance) sendMissionCountdown(ctx context.Context, remaining int32) error {
	if a.startedAt.IsZero() {
		return fmt.Errorf("mission launch clock unavailable")
	}
	// The countdown sample uses the same current instance clock as its outgoing S05.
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
	primary.mu.Lock()
	if core := primary.selectedCore; core != nil {
		if core.MissionAuthority == nil {
			core.MissionAuthority = map[StorySensorKey]missionSensorState{}
		}
		core.MissionAuthority[StorySensorKey{0x4786c0e0, 17, 2}] = missionTimerState{missionCountdownState(remaining, int32(ticks))}
	}
	primary.mu.Unlock()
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
