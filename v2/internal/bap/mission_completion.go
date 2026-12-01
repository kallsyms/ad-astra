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

	"github.com/kallsyms/ad-astra/internal/bapwire"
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
	selection, definition, found := activityCatalogEntryByKind(kind)
	if !found {
		return missionCompletionPolicy{}, false
	}
	return activityCompletionPolicy(selection, definition)
}

func activityCompletionPolicy(selection DirectorSelection, definition activityDefinition) (missionCompletionPolicy, bool) {
	if definition.Completes && definition.Build == bapwire.ClientBuildOrbis56578 {
		index, installed := investment.OrbisActivityIndex(selection.ActivityHash)
		if !installed || index != definition.Global.ActivityIndex {
			return missionCompletionPolicy{}, false
		}
		// A native completion has its own durable activity/quest receipt. No
		// legacy history slot is invented for a new-only public identity.
		return missionCompletionPolicy{items: append([]uint16(nil), definition.RewardItems...), history: -1,
			activity: uint16(index), statusValue: uint32(definition.MissionLevel)}, true
	}
	flag, ok := investment.ActivityCompletionFlag(selection.ActivityHash)
	if !definition.Completes || !ok {
		return missionCompletionPolicy{}, false
	}
	return missionCompletionPolicy{items: append([]uint16(nil), definition.RewardItems...), history: flag.SourceSlot, activity: uint16(definition.Global.ActivityIndex), statusValue: uint32(definition.MissionLevel)}, true
}

func (a *activityInstance) completionPolicy() (missionCompletionPolicy, bool) {
	if a.policy != nil {
		return activityCompletionPolicy(a.selection, *a.policy)
	}
	return completionPolicy(a.kind)
}

func (a *activityInstance) completeMission(ctx context.Context) error {
	return a.completeMissionWithProject(ctx, a.project)
}

// The drain caller supplies a projection bound to its pre-drain snapshot.
// No projection may reacquire the game mutex while Drain holds it.
func (a *activityInstance) completeMissionWithProject(ctx context.Context, project func(context.Context, game.Command) error) error {
	return a.completeMissionForCommand(ctx, project, game.Command{})
}

func (a *activityInstance) completeMissionForCommand(ctx context.Context, project func(context.Context, game.Command) error, command game.Command) error {
	return a.completeMissionForSnapshot(ctx, project, command, a.game.Snapshot().State)
}

// Drain passes its saved snapshot because the runtime mutex is held during delivery.
// Note: callers invoke this under a.mu (including from game.Instance.Drain while
// the runtime mutex is held); Session.mu (primary.mu) is kept strictly scoped to
// in-memory scoreboard updates and released before inventory serialization or I/O.
func (a *activityInstance) completeMissionForSnapshot(ctx context.Context, project func(context.Context, game.Command) error, command game.Command, state map[string]any) error {
	primary := a.sockets[0]
	policy, ok := a.completionPolicy()
	if !ok || primary == nil || primary.server == nil || primary.server.Store == nil || primary.server.Registry == nil {
		return fmt.Errorf("mission reward services unavailable")
	}
	main := a.investmentSession()
	if main == nil {
		return fmt.Errorf("mission investment stream unavailable")
	}
	if err := a.validateMissionInvestment(ctx, main); err != nil {
		return err
	}
	completionReceipt, err := main.captureActivityCompletion(primary, a)
	if err != nil {
		return err
	}
	// A new admitted client may own an initial zero scoreboard while this
	// durable completion is still pending. Reassert its earned statistics
	// through the normal owned publisher before any award or Results retry.
	if state["stats"] != nil || state["participantStats"] != nil || len(a.missionParticipants()) > 1 {
		if err := a.projectParticipantMissionStats(ctx, state); err != nil {
			return err
		}
	}
	ownerAccount, ownerCharacter, ownerKnown := a.ownerIdentity()
	if !ownerKnown {
		return fmt.Errorf("invalid mission owner")
	}
	store := primary.server.Store
	receipt, found, err := store.ActivityAwardReceipt(ctx, a.id, "mission-complete", ownerCharacter)
	if err != nil {
		return err
	}
	applied := false
	if !found {
		refs, err := store.ListSelectedItemReferences(ctx, ownerCharacter)
		if err != nil {
			return err
		}
		itemKinds := policy.items
		if adapter := a.activityAdapter(); adapter != nil && adapter.CompletionRewards != nil {
			character, e := store.Character(ctx, ownerCharacter)
			if e != nil {
				return e
			}
			itemKinds, err = adapter.CompletionRewards(a.id, ownerCharacter, character.Class, character.Level)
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
		if len(rewardItems) != 0 {
			slots, err = missionRewardReferenceSlotsInRange(refs, len(rewardItems), 163, 165)
			if err != nil {
				return err
			}
		}
		award := db.ActivityAward{InstanceID: a.id, EventID: "mission-complete", AccountID: ownerAccount, CharacterID: ownerCharacter, CompletedAtUnixMilli: time.Now().UnixMilli(), DeferItemsUntilReturn: len(rewardItems) != 0}
		award.CompletionCommandID = command.ID
		if command.IssuedAtUnixMilli > 0 {
			award.CompletedAtUnixMilli = command.IssuedAtUnixMilli
		}
		if a.policy != nil {
			award.ActivityHash = a.selection.ActivityHash
		}
		// Persist only this mission's completion, never unrelated captured flags.
		if policy.history >= 0 {
			award.CompletedHistory = []int{policy.history}
		}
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
			key := missionRewardRuntimeKey(a.id, a.owner, i)
			meta0 := 1
			award.Items = append(award.Items, db.GrantItemInput{OwnerAccountID: ownerAccount, CharacterID: ownerCharacter, RuntimeKeyHex: key, RawBAPKind: int(reward.RawKind), PublicHash: int64(reward.Hash), Name: reward.Name, Bucket: investment.BucketName(reward.BucketHash), Container: "inventory", StackCount: 1,
				SelectedRef: &db.SelectedItemReferenceInput{CharacterID: ownerCharacter, RuntimeKeyHex: key, RawBAPKind: int(reward.RawKind), Slot: slots[i], Meta0: &meta0, Source: a.kind + "-mission-reward"}})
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

	// Publish current committed weekly rewards even when an earlier
	// results retry has already delivered its ordinary deferred item references.
	if err = main.pushWeeklyCompletionAwards(ctx, ownerCharacter, receipt); err != nil {
		return err
	}
	if found && receipt.DeferItemsUntilReturn {
		pending, err := store.PendingActivityAwards(ctx, ownerCharacter)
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
	if err := a.publishTerminalGameplayClock(ctx); err != nil {
		return err
	}
	// Build both presentations from the exact same projected inventory state.
	resourceSequence, sequenceErr := main.nextResourceSeq(ctx)
	if sequenceErr != nil {
		return sequenceErr
	}
	native := main.activityBuild() == bapwire.ClientBuildOrbis56578
	var inventory []byte
	if native {
		inventory, err = BuildQuestInventoryUpdateForBuild(ctx, store, ownerCharacter, resourceSequence, nil, false, main.activityBuild())
	} else {
		inventory, err = ProjectCharacterInventory(ctx, store, ownerCharacter, resourceSequence)
	}
	if err != nil {
		return err
	}
	list, err := ParseResourceListPayload(inventory)
	if err != nil {
		return err
	}
	if len(list.Parents) == 0 {
		return fmt.Errorf("projected inventory missing investment parent")
	}
	parentKey, characterKey, err := ownedInvestmentKeys(ctx, store, ownerCharacter)
	if err != nil {
		return err
	}
	var rewards []missionRewardItem
	admission := ResourceParent{Type: ResourceParentInvestment, Key: parentKey, Sequence: list.Parents[0].Sequence}
	itemToken, profileToken := uint32(runtimeItemChildToken), uint32(selectedCharacterSummaryChildToken)
	var nativeRewardStates map[uint64]RuntimeItemState
	if native {
		itemToken, profileToken = orbisItemChecksum, orbisProfileChecksum
		admission.Children = append(admission.Children, list.Parents[0].Children...)
		items, err := store.ItemsForCharacter(ctx, ownerCharacter)
		if err != nil {
			return err
		}
		nativeRewardStates, err = loadRuntimeItemStates(ctx, store, ownerCharacter, items)
		if err != nil {
			return err
		}
	}
	var memberships []SelectedReferenceEntry
	for _, item := range receipt.Items {
		key, err := parseHexUint64(item.RuntimeKeyHex)
		if err != nil {
			return err
		}
		var state []byte
		for _, parent := range list.Parents {
			for _, child := range parent.Children {
				if child.Token == itemToken && child.Key == key {
					state = child.Body
				}
			}
		}
		if state == nil {
			return fmt.Errorf("granted reward missing from projection")
		}
		var rewardState RuntimeItemState
		if native {
			var exists bool
			rewardState, exists = nativeRewardStates[key]
			if !exists {
				return fmt.Errorf("granted native reward has no owned runtime state")
			}
		} else {
			rewardState, err = DecodeRuntimeItemState(state)
			if err != nil {
				return err
			}
		}
		rewards = append(rewards, missionRewardItem{State: rewardState, Quantity: uint32(item.StackCount), Kind: uint16(item.RawBAPKind)})
		if native {
			continue // Full native membership and owned rows are already present.
		}
		admission.Children = append(admission.Children, ResourceChild{Token: itemToken, Key: key, Body: state})
		ref := item.SelectedRef
		if ref == nil {
			return fmt.Errorf("committed reward membership missing")
		}
		kind := uint16(item.RawBAPKind)
		entry := SelectedReferenceEntry{Slot: ref.Slot, Key: &key, Kind: &kind}
		for i, v := range []*int{ref.Meta0, ref.ItemOrder, ref.Meta2} {
			if v != nil {
				n := int32(*v)
				entry.Meta[i] = &n
			}
		}
		memberships = append(memberships, entry)
	}
	if len(memberships) != 0 {
		// A receipt retains each reward's assigned order, but its old header
		// must not rewind later grants when completion publication is retried.
		nextOrder, err := store.NextItemOrder(ctx, ownerCharacter)
		if err != nil {
			return err
		}
		admissionBody, err := BuildSelectedReferenceDeltaBody(uint32(nextOrder), memberships)
		if err != nil {
			return err
		}
		admission.Children = append(admission.Children, ResourceChild{Token: selectedCharacterSummaryChildToken, Key: characterKey, Body: admissionBody})
	} // XP-only completion does not change inventory membership or order.
	if !native {
		progress, err := store.ListRewardProgressions(ctx, ownerCharacter)
		if err != nil {
			return err
		}
		admission.Children = append(admission.Children, ResourceChild{Token: profileToken, Key: characterKey, Body: buildBountyProgressionDelta(progress, nil)})
		// Publish committed legacy history immediately, including the intro's
		// cleared first-run flag. Native projection already joined its history.
		history, err := selectedHistoryDeltaFromInventory(inventory, nil)
		if err != nil {
			return err
		}
		admission.Children = append(admission.Children, ResourceChild{Token: profileToken, Key: characterKey, Body: history})
	}
	completion := ResourceList{Parents: []ResourceParent{admission}}
	if err = main.appendMissionProgressionWorld(ctx, ownerCharacter, &completion); err != nil {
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
	if primary.selectedCore == nil {
		primary.mu.Unlock()
		return fmt.Errorf("mission completion admission unavailable")
	}
	core := primary.selectedCore
	scoreboardKey := core.scoreboardSensorKey()
	board, ok := core.MissionAuthority[scoreboardKey].(ActivityScoreboard)
	if !ok {
		board = ActivityScoreboard{Players: resourcePointer([]ActivityScoreboardPlayer{{CharacterKey: resourcePointer(core.Join.Identity.CharacterKey)}})}
	}
	if board.Players != nil && len(*board.Players) > 0 {
		(*board.Players)[0].Rewards = &rewards
	}
	if board.Players != nil && len(*board.Players) > 1 {
		// The native vector count replaces its current roster. A solo reward
		// delta would shrink a shared Results board back to one character.
		record, err := board.marshal(false)
		if err != nil {
			primary.mu.Unlock()
			return err
		}
		rewardRecord, rewardBits = record.Data, record.Bits
	}
	if core.MissionAuthority == nil {
		core.MissionAuthority = map[StorySensorKey]missionSensorState{}
	}
	core.MissionAuthority[scoreboardKey] = board
	token := primary.serviceToken
	primary.mu.Unlock()
	statusBody := buildMissionCompletedStatusFor(token, policy.activity, policy.statusValue)
	resourceSequence, sequenceErr = main.nextResourceSeq(ctx)
	if sequenceErr != nil {
		return sequenceErr
	}
	status := ResourceList{Parents: []ResourceParent{{Type: ResourceParentInvestment, Key: parentKey, Sequence: resourceSequence, Children: []ResourceChild{{Token: profileToken, Key: characterKey, Body: statusBody}}}}}
	statusPayload, err := status.MarshalPayload()
	if err != nil {
		return err
	}
	completionMessages := []outboundMessage{outboundEncryptedMessage(MsgResourceList, main.nextAppSeq(ctx), inventory), outboundEncryptedMessage(MsgResourceList, main.nextAppSeq(ctx), statusPayload)}
	for i := range completionMessages {
		completionMessages[i].activityCompletion = completionReceipt
	}
	if err = main.enqueueBatchAndWait(ctx, completionMessages); err != nil {
		return err
	}
	// Each adapter can supply its native results preparation. Guardian uses
	// the ship cinematic's retirement instead of an immediate controller change.
	resultsName := strings.ReplaceAll(a.kind, "-", "_")
	adapter := a.activityAdapter()
	if _, err := storyEffectCommands("results.prepare/" + resultsName); err == nil || adapter != nil && adapter.PrepareResults {
		if err = project(ctx, game.Command{ID: "results-preparation", Type: "results.prepare", Objective: resultsName}); err != nil {
			return err
		}
	}
	if err = a.sendMissionRecord(ctx, scoreboardKey, rewardRecord, rewardBits); err != nil {
		return err
	}
	if a.kind == "guardian-intro" {
		return nil
	} // Results follow the ship cinematic's live retirement.
	deadline := time.UnixMilli(receipt.CompletedAtUnixMilli).Add(30 * time.Second)
	a.resultsDeadline = deadline
	remaining := max(int32(0), int32((time.Until(deadline)+100*time.Millisecond-1)/(100*time.Millisecond)))
	if err = a.sendMissionCountdown(ctx, remaining); err != nil {
		return err
	}
	a.scheduleMissionResultsTimer(ctx, primary, time.Until(deadline))
	slog.Info("mission completion rewards", "instance_id", a.instanceID(), "applied", applied, "items", len(receipt.Items), "policy", a.kind)
	return nil
}

// Item runtime keys are globally unique, whereas each completion receipt is
// character-scoped. Include that recipient so a common fireteam instance never
// assigns the same item key to two characters. Existing receipts keep old keys.
func missionRewardRuntimeKey(instanceID, owner string, index int) string {
	hash := sha256.Sum256([]byte(fmt.Sprintf("%s/%s/reward/%d", instanceID, owner, index)))
	return fmt.Sprintf("%016x", binary.BigEndian.Uint64(hash[:8])&0x0fffffffffffffff|0x6000000000000000)
}

func (a *activityInstance) cancelMissionResultsTimer() {
	a.resultsGeneration++
	if a.resultsTimer != nil {
		a.resultsTimer.Stop()
		a.resultsTimer = nil
	}
	a.resultsScheduled = false
	a.resultsOwner = nil
}

func (a *activityInstance) scheduleMissionResultsTimer(ctx context.Context, primary *Session, delay time.Duration) {
	after := func(d time.Duration, callback func()) {
		if a.resultsTimer != nil {
			a.resultsTimer.Stop()
		}
		a.resultsTimer = time.AfterFunc(d, callback)
	}
	a.scheduleMissionResults(ctx, primary, delay, after, a.drain)
}

// Caller holds the activity lock. after must queue callbacks, never run them
// inline. Injection keeps failure/retry tests independent of the 30-second wait.
// The deadline comes from the durable award receipt and belongs to this activity.
// Replacement owners re-arm it without extending the countdown; retired launches
// never transfer it. Successful dispatch uses a stable durable event ID.
func (a *activityInstance) scheduleMissionResults(ctx context.Context, primary *Session, delay time.Duration, after func(time.Duration, func()), drain func(context.Context) error) {
	// The countdown belongs to the primary stream checked below, not to the
	// connection whose request happened to schedule it.
	ctx = context.WithoutCancel(ctx)
	stopped := func() bool {
		return ctx.Err() != nil || a.isRetired() || primary == nil || primary.closed.Load() || a.sockets[0] != primary
	}
	if a.resultsDelivered || (a.resultsScheduled && a.resultsOwner == primary) || stopped() {
		return
	}
	if a.resultsTimer != nil {
		a.resultsTimer.Stop()
		a.resultsTimer = nil
	}
	a.resultsScheduled = true
	a.resultsOwner = primary
	a.resultsGeneration++
	generation := a.resultsGeneration
	retryDelay := time.Second
	var attempt func()
	attempt = func() {
		a.mu.Lock()
		defer a.mu.Unlock()
		if generation != a.resultsGeneration {
			return
		}
		a.resultsTimer = nil
		if stopped() {
			a.resultsScheduled = false
			return
		}
		err := a.game.Dispatch(ctx, game.Event{ID: "results-countdown", Type: "mission.countdown.elapsed"})
		if err == nil {
			err = drain(ctx)
		}
		if err == nil {
			a.resultsDelivered = true
			return // Completed latch prevents subsequent completion retries.
		}
		if stopped() {
			a.resultsScheduled = false
			return
		}
		slog.Warn("mission results countdown delivery; retry scheduled", "instance_id", a.instanceID(), "error", err, "retry_after", retryDelay)
		after(retryDelay, attempt)
		retryDelay = min(2*retryDelay, 30*time.Second)
	}
	after(max(time.Duration(0), delay), attempt)
}

// Called after a successful drain under the activity lock. The normal admitted
// input path reaches this after replacement, even when completion was already
// drained and cannot emit another scheduling command.
func (a *activityInstance) resumeMissionResults(ctx context.Context) {
	if a.resultsDeadline.IsZero() || a.resultsDelivered {
		return
	}
	primary := a.sockets[0]
	a.scheduleMissionResultsTimer(ctx, primary, time.Until(a.resultsDeadline))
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
	if primary.selectedCore == nil {
		primary.mu.Unlock()
		return fmt.Errorf("mission countdown admission unavailable")
	}
	core := primary.selectedCore
	timerKey := core.activityTimerSensorKey()
	if core.MissionAuthority == nil {
		core.MissionAuthority = map[StorySensorKey]missionSensorState{}
	}
	core.MissionAuthority[timerKey] = missionTimerState{missionCountdownState(remaining, int32(ticks))}
	primary.mu.Unlock()
	return a.sendMissionRecord(ctx, timerKey, record, n)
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
	return marshalOrderedSensorRecords([]orderedInitialSensorRecord{{Key: key, initialSensorRecord: initialSensorRecord{Data: record, Bits: n}}}, false)
}

// Pending rewards reserve their dedicated slots until the player continues
// past the results page. Order allocation belongs to the DB transaction.
func missionRewardReferenceSlotsInRange(refs []db.SelectedItemReference, n, start, end int) ([]int, error) {
	used := map[int]bool{}
	for _, ref := range refs {
		used[ref.Slot] = true
	}
	var slots []int
	for slot := start; slot < end && len(slots) < n; slot++ {
		if !used[slot] {
			slots = append(slots, slot)
		}
	}
	if n < 1 || len(slots) != n {
		return nil, fmt.Errorf("mission reward references full")
	}
	return slots, nil
}
