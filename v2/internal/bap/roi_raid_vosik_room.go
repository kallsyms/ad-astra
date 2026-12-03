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

const roiRaidVosikRoomFreshness = 1200 * time.Millisecond

type roiRaidVosikRoomProbe struct {
	Binding         roiRaidPlayerProbeBinding
	Challenge       int32
	Epoch           float64
	Round           float64
	Deadline        int64
	CreatedAt       time.Time
	Received        uint8
	Inside          [4]bool
	Sequences       [4]uint32
	ColdPlayerState missionSensorState
	Source          *Session
	ClockNotified   bool
}

type roiRaidVosikRoomSampler struct {
	Challenge int32
	Cursor    string
	NextAt    time.Time
	Current   *roiRaidVosikRoomProbe
}

func roiRaidVosikRoomContext(state map[string]any, now time.Time) (float64, float64, int64, bool) {
	value, _ := state["vosik"].(map[string]any)
	epoch, epochOK := state["sceneEpoch"].(float64)
	round, roundOK := value["round"].(float64)
	deadline, deadlineOK := value["densityDeadline"].(float64)
	valid := state["started"] == true && state["interrupted"] != true && state["completed"] != true && state["phaseCleared"] != true &&
		state["phase"] == "nest-boss" && value["stage"] == "density" &&
		epochOK && epoch > 0 && epoch <= 0x7fffffff && epoch == float64(int32(epoch)) &&
		roundOK && round >= 0 && round <= 0x7fffffff && round == float64(int32(round)) &&
		deadlineOK && deadline > float64(now.UnixMilli()) && deadline <= 1<<53-1 && deadline == float64(int64(deadline))
	return epoch, round, int64(deadline), valid
}

// F33147 is global; the four F28 controllers are map24. A split owner is
// deliberately unsupported here. Only their actual common simulator may
// interpret the one-player filter. Receiving its old bytes is not ownership.
func roiRaidVosikRoomSimulator(source *Session) bool {
	if source == nil {
		return false
	}
	source.mu.Lock()
	core := source.selectedCore
	source.mu.Unlock()
	ownership := source.missionGroupSensorOwnershipSnapshot(core)
	scene, err := destinationPackageScene(roiRaidCatalog, 24<<3)
	if err != nil {
		return false
	}
	source.mu.Lock()
	defer source.mu.Unlock()
	if core == nil || source.selectedCore != core || source.closed.Load() {
		return false
	}
	for _, key := range []StorySensorKey{{roiRaidVosikRegistry, 33, 147},
		{roiRaidVosikRegistry, 28, 149}, {roiRaidVosikRegistry, 28, 150},
		{roiRaidVosikRegistry, 28, 151}, {roiRaidVosikRegistry, 28, 152}} {
		found := false
		for _, definition := range scene.Sensors {
			candidate, err := definition.sensorKey()
			if err == nil && candidate == key {
				found = source.ownsMissionGroupSensorFeedbackSnapshot(core, ownership, 24<<3, definition)
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}

func roiRaidVosikRoomProbeCommands(probe *roiRaidVosikRoomProbe, player *storySensorCommand) []storySensorCommand {
	var commands []storySensorCommand
	if player != nil {
		commands = append(commands, *player)
	}
	filter := ObjectFilterState{Predicates: []ObjectFilterPredicate{
		PlayerSensorReferenceFilterPredicate{Player: probe.Binding.Reference},
	}}
	commands = append(commands, primarySensorCommand(roiRaidVosikRegistry, "of_all_players", 33, filter))
	for room := range 4 {
		commands = append(commands, primarySensorCommand(roiRaidVosikRegistry,
			fmt.Sprintf("promise_safe_house[%d].pm_safe_house", room), 28,
			PlayerMonitorState{Filter: SensorReference{roiRaidVosikRegistry, 33, 147}, Unknown08: probe.Challenge}))
	}
	for index := range commands {
		commands[index].PublicationGuard = probe.Binding.publicationGuard()
	}
	return commands
}

func (activity *activityInstance) retireROIRaidVosikRoomProbe(sampler *roiRaidVosikRoomSampler) {
	if sampler.Current == nil {
		return
	}
	id := sampler.Current.Binding.PublicationID
	player := sampler.Current.Binding.Reference
	key := StorySensorKey{player.Registry, int(player.Family), int(player.Index)}
	coldUnwritten := sampler.Current.ColdPlayerState != nil && !activity.storyApplied[id]
	if plan := activity.storyPending[id]; plan != nil {
		for _, batch := range plan.batches {
			if _, affected := batch.after[key]; affected && batch.receipt != nil && batch.receipt.written.Load() {
				coldUnwritten = false
			}
		}
	}
	activity.retireMissionPublication(id, func(key StorySensorKey) bool {
		return key == (StorySensorKey{player.Registry, int(player.Family), int(player.Index)}) ||
			key == (StorySensorKey{roiRaidVosikRegistry, 33, 147}) ||
			key.Key == roiRaidVosikRegistry && key.Variant == 28 && key.Index >= 149 && key.Index <= 152
	})
	// A generated baseline is not a prior F12 write. Generic retirement restores
	// matching baselines; preserve the original absence for this cold optional
	// query when no prefix containing its F12 ever completed.
	if coldUnwritten {
		probe, source := sampler.Current, sampler.Current.Source
		source.mu.Lock()
		if source.selectedCore == probe.Binding.sourceCore && source.resourceJoinGeneration == probe.Binding.SourceJoin &&
			reflect.DeepEqual(source.selectedCore.MissionAuthority[key], probe.ColdPlayerState) {
			delete(source.selectedCore.MissionAuthority, key)
		}
		source.mu.Unlock()
	}
	sampler.Current = nil
}

// These are optional protocol queries, separate from the durable raid effects.
// A failed write retries the immutable plan before choosing another target.
// Neither successful publication nor a timeout grants safe-room protection.
func (activity *activityInstance) roiRaidVosikRoomPostDelivery(ctx context.Context) error {
	return activity.roiRaidVosikRoomPostDeliveryAt(ctx, time.Now())
}

func (activity *activityInstance) roiRaidVosikRoomPostDeliveryAt(ctx context.Context, now time.Time) error {
	if activity.projectingCommands || activity.game == nil {
		return nil
	}
	snapshot := activity.game.Snapshot()
	state := snapshot.State
	epoch, round, deadline, eligible := roiRaidVosikRoomContext(state, now)
	sampler := getActivityExtension[roiRaidVosikRoomSampler](&activity.extensions)
	if sampler == nil {
		if !eligible {
			return nil
		}
		sampler = &roiRaidVosikRoomSampler{}
		setActivityExtension(&activity.extensions, sampler)
	}
	source := activity.sockets[0]
	_, phase, _ := roiRaidPhase("nest-boss")
	if !eligible || source == nil || !activity.roiRaidReporterCurrent(source,
		SelectedAccountRequest{ServiceToken: source.currentServiceToken()}, phase) || !roiRaidVosikRoomSimulator(source) {
		activity.retireROIRaidVosikRoomProbe(sampler)
		return nil
	}
	if sampler.Current != nil {
		probe := sampler.Current
		_, life, current := activity.roiRaidPlayerForCharacter(source, probe.Binding.Character, state)
		if probe.Epoch != epoch || probe.Round != round || probe.Deadline != deadline || !current || life != probe.Binding.Life ||
			now.Sub(probe.CreatedAt) > roiRaidVosikRoomFreshness {
			activity.retireROIRaidVosikRoomProbe(sampler)
		} else {
			if !activity.storyApplied[probe.Binding.PublicationID] {
				if err := activity.projectStoryCommands(ctx, probe.Binding.PublicationID, nil); err != nil {
					return err
				}
			}
			return activity.notifyROIRaidVosikRoomQuery(ctx, probe, state)
		}
	}
	if len(snapshot.Pending) != 0 || now.Before(sampler.NextAt) || sampler.Challenge == 0x7fffffff {
		return nil
	}
	players, _ := state["players"].(map[string]any)
	var candidates []string
	for key, raw := range players {
		person, _ := raw.(map[string]any)
		if len(key) == 19 && key[:3] == "id:" && person["alive"] == true && person["connected"] == true {
			candidates = append(candidates, key[3:])
		}
	}
	slices.Sort(candidates)
	if len(candidates) == 0 || len(candidates) > 6 {
		return nil
	}
	start := 0
	for index, candidate := range candidates {
		if candidate > sampler.Cursor {
			start = index
			break
		}
	}
	challenge := sampler.Challenge + 1
	id := fmt.Sprintf("roi/vosik/room-query/%v/%v/%d", epoch, round, challenge)
	var binding roiRaidPlayerProbeBinding
	var player *storySensorCommand
	selected := ""
	for offset := range candidates {
		candidate := candidates[(start+offset)%len(candidates)]
		character, err := strconv.ParseUint(candidate, 16, 64)
		if err != nil || character == 0 {
			continue
		}
		current, command, qualified, err := activity.prepareROIRaidPlayerProbe(source, character, state, id)
		if err != nil {
			return err
		}
		if qualified {
			binding, player, selected = current, command, candidate
			break
		}
	}
	if selected == "" {
		return nil
	}
	id += fmt.Sprintf("/%x/%x", binding.SourceAdmission, binding.SourceJoin)
	binding.PublicationID = id
	probe := &roiRaidVosikRoomProbe{Binding: binding, Challenge: challenge, Epoch: epoch,
		Round: round, Deadline: deadline, CreatedAt: now, Source: source}
	if player != nil {
		source.mu.Lock()
		_, retained := source.selectedCore.MissionAuthority[StorySensorKey{binding.Reference.Registry, 12, int(binding.Reference.Index)}]
		source.mu.Unlock()
		if !retained {
			probe.ColdPlayerState = player.State
		}
	}
	sampler.Current, sampler.Challenge, sampler.Cursor = probe, challenge, selected
	if err := activity.projectStoryCommands(ctx, id, roiRaidVosikRoomProbeCommands(probe, player)); err != nil {
		return err
	}
	return activity.notifyROIRaidVosikRoomQuery(ctx, probe, state)
}

func (activity *activityInstance) notifyROIRaidVosikRoomQuery(ctx context.Context, probe *roiRaidVosikRoomProbe, state map[string]any) error {
	if probe.ClockNotified || !activity.publishedROIRaidPlayerProbe(probe.Source, probe.Binding, state) {
		return nil
	}
	if err := activity.game.Dispatch(ctx, game.Event{ID: probe.Binding.PublicationID + "/published", Type: "roi.vosik.room.query.published", Data: map[string]any{
		"epoch": probe.Epoch, "round": probe.Round, "challenge": probe.Challenge,
		"atUnixMilli": probe.CreatedAt.UnixMilli(), "deadline": min(probe.Deadline, probe.CreatedAt.Add(roiRaidVosikRoomFreshness).UnixMilli()),
	}}); err != nil {
		return err
	}
	probe.ClockNotified = true
	activity.scheduleROIRaidDeadline(ctx)
	return nil
}

func (activity *activityInstance) roiRaidVosikRoomInput(ctx context.Context, session *Session, update StorySenseUpdate, state map[string]any) error {
	return activity.roiRaidVosikRoomInputAt(ctx, session, update, state, time.Now())
}

func (activity *activityInstance) roiRaidVosikRoomInputAt(ctx context.Context, session *Session, update StorySenseUpdate, state map[string]any, now time.Time) error {
	sampler := getActivityExtension[roiRaidVosikRoomSampler](&activity.extensions)
	if sampler == nil || sampler.Current == nil || !roiRaidVosikRoomSimulator(session) {
		return nil
	}
	probe := sampler.Current
	epoch, round, deadline, eligible := roiRaidVosikRoomContext(state, now)
	if !eligible || epoch != probe.Epoch || round != probe.Round || deadline != probe.Deadline ||
		now.Sub(probe.CreatedAt) > roiRaidVosikRoomFreshness || !activity.publishedROIRaidPlayerProbe(session, probe.Binding, state) {
		return nil
	}
	wantedFilter := ObjectFilterState{Predicates: []ObjectFilterPredicate{
		PlayerSensorReferenceFilterPredicate{Player: probe.Binding.Reference},
	}}
	for _, record := range update.Records {
		room := record.Sensor.Index - 149
		if record.Sensor.Key != roiRaidVosikRegistry || record.Sensor.Variant != 28 || room < 0 || room >= 4 || record.Sequence == 0 {
			continue
		}
		sense, valid := playerMonitorSense(record)
		if !valid || sense.Unknown08 != probe.Challenge || sense.MatchedCount < 0 || sense.MatchedCount > 1 ||
			sense.AnyMatched != (sense.MatchedCount == 1) || sense.MatchedCount == 1 && !sense.AllMatched {
			continue
		}
		session.mu.Lock()
		core := session.selectedCore
		if core == nil {
			session.mu.Unlock()
			return nil
		}
		authority, published := activity.publishedStrikeCaptureAuthority(session, core, record.Sensor).(PlayerMonitorState)
		filter, filterPublished := activity.publishedStrikeCaptureAuthority(session, core,
			StorySensorKey{roiRaidVosikRegistry, 33, 147}).(ObjectFilterState)
		current := published && filterPublished && reflect.DeepEqual(filter, wantedFilter) &&
			reflect.DeepEqual(core.Senses[record.Sensor], record) && record.LoadEpoch == core.Load.Epoch &&
			authority.Filter == (SensorReference{roiRaidVosikRegistry, 33, 147}) && authority.Unknown08 == probe.Challenge
		session.mu.Unlock()
		if !current || record.Sequence <= probe.Sequences[room] {
			continue
		}
		probe.Received |= 1 << room
		probe.Inside[room], probe.Sequences[room] = sense.MatchedCount == 1, record.Sequence
		if sense.MatchedCount == 0 {
			// A known outside result revokes prior safety immediately. Waiting
			// for the other room getters must not preserve contradicted proof.
			if err := activity.game.Dispatch(ctx, game.Event{
				ID: fmt.Sprintf("%s/outside/%d/%d", probe.Binding.PublicationID, room, record.Sequence), Type: "roi.vosik.room.excluded",
				Data: map[string]any{"epoch": epoch, "round": round, "challenge": probe.Challenge, "sequence": record.Sequence,
					"player": probe.Binding.Player, "playerLife": probe.Binding.Life, "admission": probe.Binding.TargetAdmission,
					"sourceAdmission": fmt.Sprintf("%x", probe.Binding.SourceAdmission), "sourceJoin": fmt.Sprintf("%016x", probe.Binding.SourceJoin),
					"room": room, "atUnixMilli": now.UnixMilli()},
			}); err != nil {
				return err
			}
		}
	}
	if probe.Received != 15 {
		return nil
	}
	inside, sequence := -1, uint32(0)
	for room, positive := range probe.Inside {
		if positive {
			if inside >= 0 {
				inside = -1 // Overlapping positives do not select an arbitrary room.
				break
			}
			inside = room
		}
		sequence = max(sequence, probe.Sequences[room])
	}
	id := probe.Binding.PublicationID + "/sample"
	data := map[string]any{"epoch": epoch, "round": round, "challenge": probe.Challenge,
		"sequence": sequence, "player": probe.Binding.Player, "playerLife": probe.Binding.Life,
		"admission": probe.Binding.TargetAdmission, "sourceAdmission": fmt.Sprintf("%x", probe.Binding.SourceAdmission),
		"sourceJoin": fmt.Sprintf("%016x", probe.Binding.SourceJoin), "source": "native-vosik-room",
		"atUnixMilli": now.UnixMilli(), "expiresAtUnixMilli": min(deadline, probe.CreatedAt.Add(roiRaidVosikRoomFreshness).UnixMilli()), "room": inside}
	if err := activity.game.Dispatch(ctx, game.Event{ID: id, Type: "roi.vosik.room.sampled", Data: data}); err != nil {
		return err
	}
	sampler.Current, sampler.NextAt = nil, now.Add(100*time.Millisecond)
	return nil
}
