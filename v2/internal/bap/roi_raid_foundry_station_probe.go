package bap

import (
	"context"
	"fmt"
	"reflect"
	"slices"
	"strconv"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func (activity *activityInstance) retireROIRaidFoundryStationQuery(probe *roiRaidFoundryStationProbe) {
	source := activity.sockets[0]
	id := probe.Binding.PublicationID
	bindings := []roiRaidPlayerProbeBinding{probe.Binding}
	if probe.Guard.Effect != nil {
		bindings = probe.Guard.Effect.Bindings
	}
	players := make(map[StorySensorKey]bool, len(bindings))
	for _, binding := range bindings {
		reference := binding.Reference
		players[StorySensorKey{reference.Registry, int(reference.Family), int(reference.Index)}] = true
	}
	coldUnwritten := map[StorySensorKey]missionSensorState{}
	if !activity.storyApplied[id] {
		for key, state := range probe.ColdPlayerState {
			coldUnwritten[key] = state
		}
		if plan := activity.storyPending[id]; plan != nil {
			for _, batch := range plan.batches {
				if batch.receipt == nil || !batch.receipt.written.Load() {
					continue
				}
				for key := range batch.after {
					delete(coldUnwritten, key)
				}
			}
		}
	}
	activity.retireMissionPublication(id, func(candidate StorySensorKey) bool { return players[candidate] || roiRaidFoundryStationKey(candidate) })
	if len(coldUnwritten) != 0 && source != nil {
		source.mu.Lock()
		if source.selectedCore == probe.Binding.sourceCore && source.resourceJoinGeneration == probe.Binding.SourceJoin {
			for key, state := range coldUnwritten {
				if reflect.DeepEqual(source.selectedCore.MissionAuthority[key], state) {
					delete(source.selectedCore.MissionAuthority, key)
				}
			}
		}
		source.mu.Unlock()
	}
}

// Restore only this query's exact retained states. An unwritten prefix has
// already recovered its prior authority during retirement. A later gameplay
// replacement must survive, while the remaining query-owned fields are cleaned.
func (activity *activityInstance) roiRaidFoundryStationRestore(source *Session, probe *roiRaidFoundryStationProbe) ([]storySensorCommand, bool) {
	if source == nil {
		return nil, false
	}
	unlock := probe.Guard.lockSource(source)
	defer unlock()
	core := source.selectedCore
	guard := probe.Guard
	guard.SourceOnly, guard.Before, guard.After = true, [6]missionSensorState{}, [6]missionSensorState{}
	if guard.validateStoryPublicationGroupLocked(source, core) != nil {
		return nil, false
	}
	var commands []storySensorCommand
	for index, definition := range guard.Definitions {
		key, err := definition.sensorKey()
		if err != nil {
			return nil, false
		}
		current := core.MissionAuthority[key]
		guard.Before[index], guard.After[index] = current, current
		if reflect.DeepEqual(current, probe.Guard.After[index]) {
			guard.After[index] = probe.Guard.Before[index]
			commands = append(commands, primarySensorCommand(key.Key, definition.Name, key.Variant, guard.After[index]))
		} else if !reflect.DeepEqual(current, probe.Guard.Before[index]) {
			probe.Reason = "source-lost"
		}
	}
	for index := range commands {
		commands[index].PublicationGuard = guard
	}
	return commands, true
}

func (activity *activityInstance) finishROIRaidFoundryStationUse(ctx context.Context, probe *roiRaidFoundryStationProbe, now time.Time) error {
	if actual := time.Now(); actual.After(now) {
		now = actual
	}
	if probe.Reason == "" {
		if now.UnixMilli() >= probe.Use.Deadline {
			probe.Reason = "timeout"
		}
		state := activity.game.Snapshot().State
		if !activity.roiRaidFoundryStationTarget(activity.sockets[0], probe.Use, state) {
			probe.Reason = "target-lost"
		}
		if probe.Use.HeldStage != "" && (roiRaidFoundryHeldStage(state) != probe.Use.HeldStage ||
			!activity.roiRaidFoundryStationPlayersCurrent(activity.sockets[0], probe, state, true) ||
			!activity.roiRaidFoundryStationOriginalPublished(activity.sockets[0], probe)) {
			probe.Reason = "source-lost"
		}
	}
	use := probe.Use
	data := map[string]any{"use": use.ID, "epoch": use.Epoch, "player": use.Player, "playerLife": use.Life,
		"admission": use.Admission, "participant": use.Participant, "nativeSource": use.NativeSource,
		"sourceAdmission": use.SourceAdmission, "sourceJoin": use.SourceJoin, "source": "f-st/" + use.ID,
		"generation": probe.Challenge, "sequence": probe.Challenge, "atUnixMilli": now.UnixMilli()}
	if probe.Binding.SourceJoin != 0 {
		data["querySourceAdmission"] = fmt.Sprintf("%x", probe.Binding.SourceAdmission)
		data["querySourceJoin"] = fmt.Sprintf("%016x", probe.Binding.SourceJoin)
	}
	if use.HeldStage != "" {
		data["source"], data["stage"], data["serial"] = "f-sh/"+use.ID, use.HeldStage, use.Serial
		typeName := "roi.foundry.siva.observed"
		if probe.Reason == "" {
			data["nativeAttachment"], data["effectID"], data["station"] = true, fmt.Sprintf("%08x", roiRaidFoundryHeldChargeEffect), probe.Station
			data["sequence"], data["sequences"], data["sampledAtUnixMilli"] = probe.Sequence[probe.Station], probe.Sequence, probe.SampledAt
		} else {
			typeName = "roi.foundry.siva.cancelled"
			data["nativeCancelled"], data["reason"] = true, probe.Reason
		}
		return activity.game.Dispatch(ctx, game.Event{ID: "roi/foundry/siva-result/" + use.ID, Type: typeName, Data: data})
	}
	typeName := "roi.foundry.station.attributed"
	if probe.Reason != "" {
		typeName = "roi.foundry.station.use-expired"
		data["nativeCancelled"], data["reason"] = true, probe.Reason
	} else {
		data["nativeStation"], data["station"] = true, probe.Station
		// The exact singleton query removes the authored expiry attachment.
		// Only its fresh positive proves eligibility; zero remains ambiguous.
		data["nativeNotExpired"] = true
	}
	return activity.game.Dispatch(ctx, game.Event{ID: roiRaidFoundryStationResultID(use.ID), Type: typeName, Data: data})
}

func (activity *activityInstance) roiRaidFoundryStationPostDelivery(ctx context.Context) error {
	return activity.roiRaidFoundryStationPostDeliveryAt(ctx, time.Now())
}

func (activity *activityInstance) roiRaidFoundryStationPostDeliveryAt(ctx context.Context, now time.Time) error {
	if activity.game == nil || activity.projectingCommands {
		return nil
	}
	state := activity.game.Snapshot().State
	pending := roiRaidFoundryQueryPending(state)
	sampler := activity.roiRaidFoundryStationSampler(len(pending) != 0)
	if sampler == nil {
		return nil
	}
	if probe := sampler.Current; probe != nil {
		if sampler.Source != activity {
			publisher := sampler.Source
			if publisher == nil {
				return nil
			}
			oldSource := publisher.sockets[0]
			current := false
			if oldSource != nil {
				unlock := probe.Guard.lockSource(oldSource)
				guard := probe.Guard
				guard.SourceOnly, guard.Before, guard.After = true, [6]missionSensorState{}, [6]missionSensorState{}
				current = guard.validateStoryPublicationGroupLocked(oldSource, oldSource.selectedCore) == nil
				unlock()
			}
			if current {
				return nil
			}
			publisher.retireROIRaidFoundryStationQuery(probe)
			publisher.retireMissionPublication(probe.RestoreID, roiRaidFoundryStationKey)
			probe.Reason = "source-lost"
			if err := activity.finishROIRaidFoundryStationUse(ctx, probe, now); err != nil {
				return err
			}
			return activity.releaseROIRaidFoundryStationProbe(ctx, sampler, probe, now)
		}
		source := activity.sockets[0]
		if probe.Use.HeldStage != "" {
			// The whole writer can invoke PostDelivery before the outer query
			// call returns. Its committed receipt already fixes the input floors.
			activity.armROIRaidFoundryStationProbe(source, probe)
		}
		usePending := slices.Contains(pending, probe.Use)
		if now.UnixMilli() >= probe.Use.Deadline {
			probe.Reason = "timeout"
		}
		if !activity.roiRaidFoundryStationTarget(source, probe.Use, state) {
			probe.Reason = "target-lost"
		}
		if !probe.Settled && (!usePending || state["sceneEpoch"] != probe.Use.Epoch) {
			probe.Reason = "source-lost"
		}
		if probe.Use.HeldStage != "" && probe.Reason == "" {
			if slices.ContainsFunc(pending, func(use roiRaidFoundryStationUse) bool {
				return use.HeldStage == "" && now.UnixMilli() < use.Deadline
			}) {
				probe.Reason = "station-use-priority"
			} else if !activity.roiRaidFoundryStationPlayersCurrent(source, probe, state, probe.Restoring) {
				probe.Reason = "source-lost"
			}
		}
		if probe.Restoring && probe.Reason == "" && source != nil {
			// A later committed result can contradict a prepared candidate while
			// the restoration write is waiting/retrying. It cannot keep credit
			// from a superseded positive. Restoration still runs to completion.
			source.mu.Lock()
			if source.selectedCore == probe.Binding.sourceCore {
				for station := range 3 {
					record := source.selectedCore.Senses[StorySensorKey{roiRaidFoundryRegistry, 27, 89 + station}]
					if record.Sequence > probe.Sequence[station] {
						probe.Reason = "source-lost"
					}
				}
			}
			source.mu.Unlock()
		}
		if !probe.Restoring && activity.storyApplied[probe.Binding.PublicationID] && !activity.roiRaidFoundryStationLeaseCurrent(source, probe) {
			probe.Reason = "source-lost"
		}
		if probe.Restoring || probe.Reason != "" {
			if probe.Reason != "" && !probe.Settled {
				if err := activity.finishROIRaidFoundryStationUse(ctx, probe, now); err != nil {
					return err
				}
				probe.Settled = true
			}
			if now.Before(probe.NextAt) {
				return nil
			}
			if len(probe.RestoreCommands) != 0 {
				sourceCurrent := false
				if source != nil {
					unlock := probe.Guard.lockSource(source)
					sourceCurrent = validateStoryPublicationGuardWithGroupLocked(probe.RestoreCommands[0].PublicationGuard, source, source.selectedCore) == nil
					unlock()
				}
				if !sourceCurrent {
					activity.retireMissionPublication(probe.RestoreID, roiRaidFoundryStationKey)
					probe.RestoreCommands = nil
					probe.Reason = "source-lost"
					probe.RestoreRevision++
					probe.RestoreID = fmt.Sprintf("%s/restore/%d", probe.Binding.PublicationID, probe.RestoreRevision)
				}
			}
			if probe.RestoreCommands == nil {
				activity.retireROIRaidFoundryStationQuery(probe)
				probe.Restoring = true
				commands, current := activity.roiRaidFoundryStationRestore(source, probe)
				if !current || len(commands) == 0 {
					if !current {
						probe.Reason = "source-lost"
					}
					if err := activity.finishROIRaidFoundryStationUse(ctx, probe, now); err != nil {
						return err
					}
					return activity.releaseROIRaidFoundryStationProbe(ctx, sampler, probe, now)
				}
				probe.RestoreCommands = commands
			}
			probe.NextAt = now.Add(100 * time.Millisecond)
			if err := activity.projectStoryCommands(ctx, probe.RestoreID, probe.RestoreCommands); err != nil {
				return err
			}
			if activity.storyApplied[probe.RestoreID] {
				if !probe.Settled {
					if err := activity.finishROIRaidFoundryStationUse(ctx, probe, now); err != nil {
						return err
					}
				}
				return activity.releaseROIRaidFoundryStationProbe(ctx, sampler, probe, now)
			}
			return nil
		}
		if !activity.storyApplied[probe.Binding.PublicationID] {
			if err := activity.projectStoryCommands(ctx, probe.Binding.PublicationID, nil); err != nil {
				return err
			}
		}
		activity.armROIRaidFoundryStationProbe(source, probe)
		return nil
	}
	if len(pending) == 0 || len(activity.storyPending) != 0 || len(activity.game.Snapshot().Pending) != 0 || sampler.Challenge == 0x7fffffff {
		return nil
	}
	use, source := pending[0], activity.sockets[0]
	if now.UnixMilli() >= use.Deadline || !activity.roiRaidFoundryStationTarget(source, use, state) {
		probe := &roiRaidFoundryStationProbe{Use: use, Challenge: sampler.Challenge + 1, Reason: "timeout"}
		if now.UnixMilli() < use.Deadline {
			probe.Reason = "target-lost"
		}
		return activity.finishROIRaidFoundryStationUse(ctx, probe, now)
	}
	definitions, err := roiRaidFoundryStationDefinitions()
	if err != nil {
		return err
	}
	id := fmt.Sprintf("roi/foundry/station-query/%s/%d", use.ID, sampler.Challenge+1)
	probe, players, err := activity.prepareROIRaidFoundryStationProbe(source, use, state, definitions, sampler.Challenge+1, id)
	if err != nil || probe == nil {
		return err
	}
	unlock := probe.Guard.lockSource(source)
	core := source.selectedCore
	if core == nil {
		unlock()
		return nil
	}
	if err := probe.Guard.validateStoryPublicationGroupLocked(source, core); err != nil {
		unlock()
		return nil
	}
	for station := range 3 {
		filter, filterOK := core.MissionAuthority[StorySensorKey{roiRaidFoundryRegistry, 33, 92 + station}].(ObjectFilterState)
		monitor, monitorOK := core.MissionAuthority[StorySensorKey{roiRaidFoundryRegistry, 27, 89 + station}].(roiRaidObjectMonitorState)
		if !filterOK || !monitorOK || !reflect.DeepEqual(filter, roiRaidFoundryEaterFilter(false)) ||
			monitor != (roiRaidObjectMonitorState{Filter: SensorReference{roiRaidFoundryRegistry, 33, int16(92 + station)}, Identifier: int32(use.Epoch)}) {
			unlock()
			return nil
		}
		probe.OriginalFilters[station], probe.OriginalMonitor[station] = filter, monitor
		probe.Guard.Before[station*2], probe.Guard.Before[station*2+1] = filter, monitor
		probe.Guard.After[station*2] = probe.Filter
		probe.Guard.After[station*2+1] = roiRaidObjectMonitorState{Filter: monitor.Filter, Identifier: probe.Challenge}
	}
	for _, player := range players {
		key, err := player.sensorKey(roiRaidCatalog)
		if err != nil {
			unlock()
			return err
		}
		if _, retained := core.MissionAuthority[key]; !retained {
			if probe.ColdPlayerState == nil {
				probe.ColdPlayerState = make(map[StorySensorKey]missionSensorState)
			}
			probe.ColdPlayerState[key] = player.State
		}
	}
	unlock()
	sampler.Current, sampler.Source, sampler.Challenge = probe, activity, probe.Challenge
	if err := activity.projectStoryCommands(ctx, id, roiRaidFoundryStationCommands(probe, players)); err != nil {
		return err
	}
	activity.armROIRaidFoundryStationProbe(source, probe)
	return nil
}

func (activity *activityInstance) releaseROIRaidFoundryStationProbe(ctx context.Context, sampler *roiRaidFoundryStationSampler, probe *roiRaidFoundryStationProbe, now time.Time) error {
	if sampler.Current != probe {
		return nil // A nested whole-write callback already released this lease.
	}
	sampler.Current, sampler.Source = nil, nil
	if probe.Use.HeldStage != "" && len(roiRaidFoundryStationPending(activity.game.Snapshot().State)) != 0 {
		return activity.roiRaidFoundryStationPostDeliveryAt(ctx, now)
	}
	return nil
}

func (activity *activityInstance) prepareROIRaidFoundryStationProbe(source *Session, use roiRaidFoundryStationUse, state map[string]any, definitions [6]SensorInitialDefinition, challenge int32, id string) (*roiRaidFoundryStationProbe, []storySensorCommand, error) {
	character, _ := strconv.ParseUint(use.Player, 16, 64)
	probe := &roiRaidFoundryStationProbe{Use: use, Challenge: challenge, Station: -1, RestoreID: id + "/restore"}
	probe.Guard.Definitions = definitions
	var players []storySensorCommand
	if use.HeldStage == "" {
		binding, player, qualified, err := activity.prepareROIRaidPlayerProbe(source, character, state, id)
		if err != nil || !qualified {
			return nil, nil, err
		}
		probe.Binding = binding
		probe.Filter = ObjectFilterState{Predicates: []ObjectFilterPredicate{
			PlayerSensorReferenceFilterPredicate{Player: binding.Reference},
			PlayerEffectFilterPredicate{Operation: ObjectFilterExclude, Identifier: roiRaidFoundryExpiryFlag},
		}}
		if player != nil {
			players = append(players, *player)
		}
	} else {
		effect, commands, qualified, err := activity.prepareROIRaidEffectProbe(source, character, roiRaidFoundryHeldChargeEffect, state, id)
		if err != nil || !qualified {
			return nil, nil, err
		}
		for _, binding := range effect.Bindings {
			if binding.Character == character {
				probe.Binding = binding
				break
			}
		}
		probe.Filter, probe.Guard.Effect, players = effect.Filter, &effect, commands
	}
	probe.Guard.Binding = probe.Binding
	source.mu.Lock()
	if core := source.selectedCore; core != nil {
		probe.Guard.Group = core.MissionGroup
	}
	source.mu.Unlock()
	return probe, players, nil
}

func (activity *activityInstance) roiRaidFoundryStationPlayersCurrent(source *Session, probe *roiRaidFoundryStationProbe, state map[string]any, restored bool) bool {
	effect := probe.Guard.Effect
	if effect == nil {
		return probe.Use.HeldStage == "" && activity.publishedROIRaidPlayerProbe(source, probe.Binding, state)
	}
	if source == nil || !activity.roiRaidAksisEffectRosterComplete(effect.Roster) {
		return false
	}
	source.mu.Lock()
	err := effect.publicationGuard().validateStoryPublication(source, source.selectedCore)
	source.mu.Unlock()
	if err != nil {
		return false
	}
	players, _ := state["players"].(map[string]any)
	for _, binding := range effect.Bindings {
		player, life, current := activity.roiRaidPlayerForCharacter(source, binding.Character, state)
		person, _ := players["id:"+player].(map[string]any)
		if !current || player != binding.Player || life != binding.Life || person["admission"] != binding.TargetAdmission {
			return false
		}
		if restored || activity.storyApplied[probe.Binding.PublicationID] {
			// A whole query already published these F12s. During restoration
			// its plan may have retired, so recheck the actual retained F12.
			binding.NeedsWrite = false
			if !probe.Armed || !activity.publishedROIRaidPlayerProbe(source, binding, state) {
				return false
			}
		}
	}
	return true
}

func (activity *activityInstance) roiRaidFoundryStationOriginalPublished(source *Session, probe *roiRaidFoundryStationProbe) bool {
	if source == nil || probe.Station < 0 || probe.Station >= 3 || probe.SampledAt < probe.Use.At || probe.SampledAt >= probe.Use.Deadline ||
		!activity.storyApplied[probe.RestoreID] {
		return false
	}
	unlock := probe.Guard.lockSource(source)
	defer unlock()
	core := source.selectedCore
	guard := probe.Guard
	guard.SourceOnly = true
	if guard.validateStoryPublicationGroupLocked(source, core) != nil {
		return false
	}
	for station := range 3 {
		filter := activity.publishedStrikeCaptureAuthority(source, core, StorySensorKey{roiRaidFoundryRegistry, 33, 92 + station})
		monitor := activity.publishedStrikeCaptureAuthority(source, core, StorySensorKey{roiRaidFoundryRegistry, 27, 89 + station})
		if !reflect.DeepEqual(filter, probe.OriginalFilters[station]) || monitor != probe.OriginalMonitor[station] {
			return false
		}
	}
	return true
}

func (activity *activityInstance) armROIRaidFoundryStationProbe(source *Session, probe *roiRaidFoundryStationProbe) {
	if probe.Armed || !activity.storyApplied[probe.Binding.PublicationID] || source == nil {
		return
	}
	source.mu.Lock()
	if source.selectedCore == probe.Binding.sourceCore && source.resourceJoinGeneration == probe.Binding.SourceJoin {
		for station := range 3 {
			probe.Floor[station] = source.selectedCore.Senses[StorySensorKey{roiRaidFoundryRegistry, 27, 89 + station}].Sequence
		}
		probe.Armed = true
	}
	source.mu.Unlock()
}

func (activity *activityInstance) roiRaidFoundryStationInput(ctx context.Context, source *Session, update StorySenseUpdate, state map[string]any, phase roiRaidPhaseContract) error {
	return activity.roiRaidFoundryStationInputAt(ctx, source, update, state, phase, time.Now())
}

func (activity *activityInstance) roiRaidFoundryStationInputAt(_ context.Context, source *Session, update StorySenseUpdate, state map[string]any, phase roiRaidPhaseContract, now time.Time) error {
	sampler := activity.roiRaidFoundryStationSampler(false)
	if sampler == nil || sampler.Source != activity || sampler.Current == nil || source != activity.sockets[0] || phase.Name != "foundry" {
		return nil
	}
	probe := sampler.Current
	if probe.Reason != "" || !probe.Armed || !activity.storyApplied[probe.Binding.PublicationID] ||
		now.UnixMilli() >= probe.Use.Deadline || !slices.Contains(roiRaidFoundryQueryPending(state), probe.Use) ||
		!activity.roiRaidFoundryStationTarget(source, probe.Use, state) || !activity.roiRaidFoundryStationLeaseCurrent(source, probe) ||
		!activity.roiRaidFoundryStationPlayersCurrent(source, probe, state, false) {
		return nil
	}
	if probe.Restoring {
		// The resolved query may still be the last whole-published authority
		// while its restore is retrying. A fresh nonmatching result revokes
		// that candidate; no positive may create a new one during cleanup.
		for _, record := range update.Records {
			if record.Sensor != (StorySensorKey{roiRaidFoundryRegistry, 27, 89 + probe.Station}) || probe.Station < 0 ||
				record.Sequence <= probe.Sequence[probe.Station] {
				continue
			}
			count, countOK := record.NativeFields[0]
			echo, echoOK := record.NativeFields[1]
			if !countOK || !echoOK || count != 0x80000000 || echo != uint64(uint32(probe.Challenge)^0x80000000) {
				continue
			}
			source.mu.Lock()
			core := source.selectedCore
			current := core == probe.Binding.sourceCore && record.LoadEpoch == core.Load.Epoch && reflect.DeepEqual(core.Senses[record.Sensor], record)
			source.mu.Unlock()
			if current {
				probe.Reason = "not-matching"
			}
		}
		return nil
	}
	for _, record := range update.Records {
		station := record.Sensor.Index - 89
		if record.Sensor.Key != roiRaidFoundryRegistry || record.Sensor.Variant != 27 || station < 0 || station >= 3 ||
			record.Sequence <= probe.Floor[station] || record.Sequence <= probe.Sequence[station] {
			continue
		}
		count, countOK := record.NativeFields[0]
		echo, echoOK := record.NativeFields[1]
		if !countOK || !echoOK || count < 0x80000000 || count > 0x80000001 || echo != uint64(uint32(probe.Challenge)^0x80000000) {
			continue
		}
		source.mu.Lock()
		core := source.selectedCore
		current := core == probe.Binding.sourceCore && record.LoadEpoch == core.Load.Epoch && reflect.DeepEqual(core.Senses[record.Sensor], record)
		source.mu.Unlock()
		if !current {
			continue
		}
		probe.Received |= 1 << station
		probe.Sequence[station], probe.Inside[station] = record.Sequence, count == 0x80000001
	}
	// Resolve after the complete packet: a later committed zero in this C06
	// supersedes its earlier positive, and partial/overlapping replies choose no one.
	source.mu.Lock()
	if source.selectedCore != probe.Binding.sourceCore {
		source.mu.Unlock()
		return nil
	}
	for station := range 3 {
		if probe.Received&(1<<station) == 0 {
			continue
		}
		record := source.selectedCore.Senses[StorySensorKey{roiRaidFoundryRegistry, 27, 89 + station}]
		count, countOK := record.NativeFields[0]
		echo, echoOK := record.NativeFields[1]
		expectedCount := uint64(0x80000000)
		if probe.Inside[station] {
			expectedCount++
		}
		if record.Sequence != probe.Sequence[station] || record.LoadEpoch != probe.Binding.SourceEpoch ||
			!countOK || !echoOK || echo != uint64(uint32(probe.Challenge)^0x80000000) ||
			count != expectedCount {
			probe.Received &^= 1 << station
		}
	}
	source.mu.Unlock()
	if probe.Received == 7 {
		probe.SampledAt = now.UnixMilli()
		for station, inside := range probe.Inside {
			if inside {
				if probe.Station >= 0 {
					probe.Reason = "ambiguous"
				}
				probe.Station = station
			}
		}
		if probe.Station < 0 {
			probe.Reason = "not-matching"
		}
		probe.Restoring = true
	}
	return nil
}

func (activity *activityInstance) roiRaidFoundryStationDeadline(state map[string]any) *missionDeadline {
	sampler := activity.roiRaidFoundryStationSampler(false)
	if sampler == nil || sampler.Current == nil || sampler.Source != activity {
		return nil
	}
	probe := sampler.Current
	at := probe.Use.Deadline
	if probe.Restoring && !probe.NextAt.IsZero() {
		at = probe.NextAt.UnixMilli()
	}
	return &missionDeadline{At: at, RequiredStreams: []int{0}, Event: game.Event{
		ID: fmt.Sprintf("roi/foundry/station-clock/%s/%d", probe.Use.ID, at), Type: "roi.elapsed",
		Data: map[string]any{"epoch": state["sceneEpoch"], "source": "foundry-station-probe-clock", "generation": state["sceneEpoch"], "sequence": at}}}
}
