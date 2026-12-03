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

var roiRaidAksisPillarVolumes = [...]int16{211, 220, 229, 238}

const roiRaidAksisPillarResponseTimeout = time.Second

// One native simulator serializes the queries. This frozen receipt-time policy
// allows a six-person cycle; it is not a measured native protection duration.
func roiRaidAksisPillarFreshness(players int) time.Duration {
	return min(1750*time.Millisecond, max(500*time.Millisecond, time.Duration(players+1)*250*time.Millisecond))
}

type roiRaidAksisPillarCandidate struct {
	Pillar    int
	Life      float64
	Admission string
}

type roiRaidAksisPillarProbe struct {
	Binding         roiRaidPlayerProbeBinding
	Guard           roiRaidAksisPillarGuard
	Challenge       int32
	Epoch           float64
	Cycle           float64
	Deadline        int64
	Pillar          int
	CreatedAt       time.Time
	Freshness       time.Duration
	Filter          ObjectFilterState
	ColdPlayerState missionSensorState
	Armed           bool
	SenseFloor      uint32
}

type roiRaidAksisPillarSampler struct {
	Challenge  int32
	Cursor     string
	NextAt     time.Time
	Current    *roiRaidAksisPillarProbe
	Source     *activityInstance
	Candidates map[string]roiRaidAksisPillarCandidate
}

// Authority is retained per simulator. A handoff shares challenge allocation,
// but must not restore the former simulator's baseline onto its successor.
type roiRaidAksisPillarLease struct {
	Active          bool
	Binding         roiRaidPlayerProbeBinding
	RestoreID       string
	OriginalFilter  ObjectFilterState
	OriginalMonitor PlayerMonitorState
	LastFilter      ObjectFilterState
}

type roiRaidAksisPillarGuard struct {
	Binding     roiRaidPlayerProbeBinding
	Group       *missionGroup
	Definitions [2]SensorInitialDefinition
	SourceOnly  bool
}

func (guard roiRaidAksisPillarGuard) storyPublicationGroup() *missionGroup { return guard.Group }

func (guard roiRaidAksisPillarGuard) validateStoryPublication(source *Session, core *selectedAccountCore) error {
	if guard.Group != nil {
		guard.Group.mu.Lock()
		defer guard.Group.mu.Unlock()
	}
	return guard.validateStoryPublicationGroupLocked(source, core)
}

func (guard roiRaidAksisPillarGuard) validateStoryPublicationGroupLocked(source *Session, core *selectedAccountCore) error {
	if guard.SourceOnly {
		binding := guard.Binding
		if source == nil || core == nil || core != binding.sourceCore || source.closed.Load() ||
			!source.selectedCoreOwned || source.selectedCore != core || source.serviceToken != binding.SourceToken ||
			source.resourceJoinGeneration != binding.SourceJoin || core.combatAdmissionIdentity != binding.SourceAdmission ||
			core.Load.Epoch != binding.SourceEpoch || source.restorationWire().sensorEpoch != binding.SourceEpoch ||
			core.Selection != roiRaidNormalSelection || core.Catalog != roiRaidCatalog ||
			core.Role != SelectedAccountPrimaryStream || source.towerBubble.current == nil ||
			source.towerBubble.current.Index != 9<<3 || len(source.towerBubble.pendingScene) != 0 {
			return errStoryPublicationScope
		}
	} else if err := guard.Binding.publicationGuard().validateStoryPublication(source, core); err != nil {
		return err
	}
	if core.MissionGroup != guard.Group {
		return errStoryPublicationScope
	}
	var ownership missionGroupSensorOwnership
	if group := guard.Group; group != nil && len(group.participants) >= 2 {
		ownership.shared = true
		room := group.rooms[core.MissionRoomKey]
		if room != nil {
			ownership.roomFound, ownership.isHost = true, room.host == source
			if room.sensorOwnership != nil {
				ownership.hasOwners, ownership.owners = true, *room.sensorOwnership
			}
		}
	}
	for _, definition := range guard.Definitions {
		if !source.ownsMissionGroupSensorFeedbackSnapshot(core, ownership, 9<<3, definition) {
			return errStoryPublicationScope
		}
	}
	// This lease is read-only. A later gameplay holder must never inherit the
	// personal query's player/volume target set through a shared filter.
	for _, state := range core.MissionAuthority {
		if holder, ok := state.(HolderSensorState); ok && holder.Filter == (SensorReference{roiRaidAksisRegistry, 33, 163}) {
			return fmt.Errorf("aksis pillar query filter has an active gameplay holder")
		}
	}
	return nil
}

func roiRaidAksisPillarContext(state map[string]any, now time.Time) (float64, float64, int64, bool) {
	aksis, _ := state["aksis"].(map[string]any)
	epoch, epochOK := state["sceneEpoch"].(float64)
	cycle, cycleOK := aksis["cycle"].(float64)
	deadline, deadlineOK := aksis["densityDeadline"].(float64)
	valid := state["started"] == true && state["interrupted"] != true && state["completed"] != true && state["phaseCleared"] != true &&
		state["phase"] == "guard-boss" && aksis["stage"] == "density" &&
		epochOK && epoch > 0 && epoch <= 0x7fffffff && epoch == float64(int32(epoch)) &&
		cycleOK && cycle >= 0 && cycle <= 4 && cycle == float64(int(cycle)) &&
		deadlineOK && deadline > float64(now.UnixMilli()) && deadline <= 1<<53-1 && deadline == float64(int64(deadline))
	return epoch, cycle, int64(deadline), valid
}

func roiRaidAksisPillarDefinitions() ([2]SensorInitialDefinition, error) {
	var definitions [2]SensorInitialDefinition
	scene, err := destinationPackageScene(roiRaidCatalog, 9<<3)
	if err != nil {
		return definitions, err
	}
	for index, key := range []StorySensorKey{{roiRaidAksisRegistry, 33, 163}, {roiRaidAksisRegistry, 28, 196}} {
		matches := 0
		for _, definition := range scene.Sensors {
			candidate, err := definition.sensorKey()
			if err == nil && candidate == key {
				definitions[index], matches = definition, matches+1
			}
		}
		if matches != 1 {
			return definitions, fmt.Errorf("aksis pillar query lacks a unique native controller")
		}
	}
	return definitions, nil
}

func (activity *activityInstance) roiRaidAksisPillarSampler(create bool) *roiRaidAksisPillarSampler {
	participants := activity.missionParticipants()
	var sampler *roiRaidAksisPillarSampler
	for _, member := range participants {
		if existing := getActivityExtension[roiRaidAksisPillarSampler](&member.extensions); existing != nil {
			sampler = existing
			break
		}
	}
	if sampler == nil && create {
		sampler = &roiRaidAksisPillarSampler{Candidates: make(map[string]roiRaidAksisPillarCandidate)}
	}
	if sampler != nil {
		for _, member := range participants {
			setActivityExtension(&member.extensions, sampler)
		}
	}
	return sampler
}

func (activity *activityInstance) roiRaidAksisPillarSimulator(source *Session, definitions [2]SensorInitialDefinition) bool {
	if source == nil {
		return false
	}
	source.mu.Lock()
	core := source.selectedCore
	source.mu.Unlock()
	ownership := source.missionGroupSensorOwnershipSnapshot(core)
	source.mu.Lock()
	defer source.mu.Unlock()
	if core == nil || source.selectedCore != core || source.closed.Load() {
		return false
	}
	for _, definition := range definitions {
		if !source.ownsMissionGroupSensorFeedbackSnapshot(core, ownership, 9<<3, definition) {
			return false
		}
	}
	return true
}

func (activity *activityInstance) retireROIRaidAksisPillarProbe(sampler *roiRaidAksisPillarSampler) {
	if sampler.Current == nil || sampler.Source == nil {
		return
	}
	probe, publisher := sampler.Current, sampler.Source
	id := probe.Binding.PublicationID
	player := probe.Binding.Reference
	key := StorySensorKey{player.Registry, int(player.Family), int(player.Index)}
	coldUnwritten := probe.ColdPlayerState != nil && !publisher.storyApplied[id]
	if plan := publisher.storyPending[id]; plan != nil {
		for _, batch := range plan.batches {
			if _, affected := batch.after[key]; affected && batch.receipt != nil && batch.receipt.written.Load() {
				coldUnwritten = false
			}
		}
	}
	publisher.retireMissionPublication(id, func(candidate StorySensorKey) bool {
		return candidate == key || roiRaidAksisPillarQueryKey(candidate)
	})
	if coldUnwritten {
		source := publisher.sockets[0]
		if source != nil {
			source.mu.Lock()
			if source.selectedCore == probe.Binding.sourceCore && source.resourceJoinGeneration == probe.Binding.SourceJoin &&
				reflect.DeepEqual(source.selectedCore.MissionAuthority[key], probe.ColdPlayerState) {
				delete(source.selectedCore.MissionAuthority, key)
			}
			source.mu.Unlock()
		}
	}
	sampler.Current = nil
}

func roiRaidAksisPillarQueryKey(key StorySensorKey) bool {
	return key == (StorySensorKey{roiRaidAksisRegistry, 33, 163}) || key == (StorySensorKey{roiRaidAksisRegistry, 28, 196})
}

func (activity *activityInstance) releaseROIRaidAksisPillarLease(ctx context.Context, sampler *roiRaidAksisPillarSampler, definitions [2]SensorInitialDefinition) error {
	lease := getActivityExtension[roiRaidAksisPillarLease](&activity.extensions)
	if lease == nil || !lease.Active {
		return nil
	}
	source := activity.sockets[0]
	if !roiRaidAksisPillarSourceCurrent(source, lease.Binding) {
		if lease.RestoreID != "" {
			activity.retireMissionPublication(lease.RestoreID, roiRaidAksisPillarQueryKey)
		}
		lease.Active, lease.RestoreID = false, ""
		return nil
	}
	if lease.RestoreID != "" {
		id := lease.RestoreID
		if !activity.storyApplied[id] {
			if err := activity.projectStoryCommands(ctx, id, nil); err != nil {
				return err
			}
		}
		if activity.storyApplied[id] {
			lease.Active, lease.RestoreID = false, ""
		}
		return nil
	}
	source.mu.Lock()
	core := source.selectedCore
	filter, known := activity.publishedStrikeCaptureAuthority(source, core,
		StorySensorKey{roiRaidAksisRegistry, 33, 163}).(ObjectFilterState)
	if !known || !reflect.DeepEqual(filter, lease.LastFilter) {
		source.mu.Unlock()
		lease.Active, lease.RestoreID = false, ""
		return nil // A newer gameplay publication has already replaced this lease.
	}
	binding := roiRaidPlayerProbeBinding{sourceCore: core, SourceAdmission: core.combatAdmissionIdentity,
		SourceJoin: source.resourceJoinGeneration, SourceToken: source.serviceToken,
		SourceEpoch: core.Load.Epoch, SourceIndex: 9 << 3}
	guard := roiRaidAksisPillarGuard{Binding: binding, Group: core.MissionGroup, Definitions: definitions, SourceOnly: true}
	source.mu.Unlock()
	if lease.RestoreID == "" {
		lease.RestoreID = fmt.Sprintf("roi/aksis/pillar-retire/%d/%d", sampler.Challenge, binding.SourceJoin)
	}
	commands := []storySensorCommand{
		primarySensorCommand(roiRaidAksisRegistry, "cannon_captain[0].of_cannon_arc", 33, lease.OriginalFilter),
		primarySensorCommand(roiRaidAksisRegistry, "pm_charge", 28, lease.OriginalMonitor),
	}
	for index := range commands {
		commands[index].PublicationGuard = guard
	}
	id := lease.RestoreID
	if err := activity.projectStoryCommands(ctx, id, commands); err != nil {
		return err
	}
	if activity.storyApplied[id] {
		lease.Active, lease.RestoreID = false, ""
	}
	return nil
}

func roiRaidAksisPillarProbeCommands(probe *roiRaidAksisPillarProbe, player *storySensorCommand) []storySensorCommand {
	var commands []storySensorCommand
	if player != nil {
		commands = append(commands, *player)
	}
	commands = append(commands,
		primarySensorCommand(roiRaidAksisRegistry, "cannon_captain[0].of_cannon_arc", 33, probe.Filter),
		primarySensorCommand(roiRaidAksisRegistry, "pm_charge", 28,
			PlayerMonitorState{Filter: SensorReference{roiRaidAksisRegistry, 33, 163}, Unknown08: probe.Challenge}))
	for index := range commands {
		commands[index].PublicationGuard = probe.Guard
	}
	return commands
}

func roiRaidAksisPillarSourceCurrent(source *Session, binding roiRaidPlayerProbeBinding) bool {
	if source == nil {
		return false
	}
	source.mu.Lock()
	defer source.mu.Unlock()
	core := source.selectedCore
	return core != nil && core == binding.sourceCore && !source.closed.Load() && source.selectedCoreOwned &&
		source.resourceJoinGeneration == binding.SourceJoin && source.serviceToken == binding.SourceToken &&
		core.combatAdmissionIdentity == binding.SourceAdmission && core.Load.Epoch == binding.SourceEpoch
}

func (activity *activityInstance) armROIRaidAksisPillarProbe(source *Session, probe *roiRaidAksisPillarProbe) {
	if probe.Armed || !activity.storyApplied[probe.Binding.PublicationID] {
		return
	}
	source.mu.Lock()
	if source.selectedCore == probe.Binding.sourceCore && source.resourceJoinGeneration == probe.Binding.SourceJoin {
		probe.SenseFloor = source.selectedCore.Senses[StorySensorKey{roiRaidAksisRegistry, 28, 196}].Sequence
		probe.Armed = true
	}
	source.mu.Unlock()
}

func (activity *activityInstance) publishROIRaidAksisPillarProbe(ctx context.Context, source *Session, probe *roiRaidAksisPillarProbe, commands []storySensorCommand) error {
	if err := activity.projectStoryCommands(ctx, probe.Binding.PublicationID, commands); err != nil {
		return err
	}
	// The first admissible sense must be newer than anything committed before
	// the whole query write completed, including an early partial-write reply.
	activity.armROIRaidAksisPillarProbe(source, probe)
	return nil
}

// Only the actual common global/map simulator may publish or consume a query.
// The shared sampler preserves challenge allocation across owner handoffs.
func (activity *activityInstance) roiRaidAksisPillarPostDelivery(ctx context.Context) error {
	if activity.game == nil || activity.projectingCommands {
		return nil
	}
	state, now := activity.game.Snapshot().State, time.Now()
	epoch, cycle, deadline, eligible := roiRaidAksisPillarContext(state, now)
	if !eligible && activity.roiRaidAksisPillarSampler(false) == nil {
		return nil
	}
	definitions, err := roiRaidAksisPillarDefinitions()
	if err != nil {
		return err
	}
	source := activity.sockets[0]
	_, phase, _ := roiRaidPhase("guard-boss")
	simulator := source != nil && activity.roiRaidReporterCurrent(source,
		SelectedAccountRequest{ServiceToken: source.currentServiceToken()}, phase) && activity.roiRaidAksisPillarSimulator(source, definitions)
	current := eligible && simulator
	sampler := activity.roiRaidAksisPillarSampler(current)
	if sampler == nil {
		return nil
	}
	if !current {
		if sampler.Source == activity {
			activity.retireROIRaidAksisPillarProbe(sampler)
		}
		if !eligible && simulator {
			return activity.releaseROIRaidAksisPillarLease(ctx, sampler, definitions)
		}
		return nil
	}
	if sampler.Current != nil {
		probe := sampler.Current
		_, life, alive := activity.roiRaidPlayerForCharacter(source, probe.Binding.Character, state)
		if sampler.Source != activity || probe.Epoch != epoch || probe.Cycle != cycle || probe.Deadline != deadline ||
			!alive || life != probe.Binding.Life || !roiRaidAksisPillarSourceCurrent(source, probe.Binding) ||
			now.Sub(probe.CreatedAt) > roiRaidAksisPillarResponseTimeout {
			activity.retireROIRaidAksisPillarProbe(sampler)
		} else if !activity.storyApplied[probe.Binding.PublicationID] {
			return activity.publishROIRaidAksisPillarProbe(ctx, source, probe, nil)
		} else {
			activity.armROIRaidAksisPillarProbe(source, probe)
			return nil
		}
	}
	if now.Before(sampler.NextAt) || len(activity.game.Snapshot().Pending) != 0 || sampler.Challenge == 0x7fffffff {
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
	for _, candidate := range candidates {
		character, err := strconv.ParseUint(candidate, 16, 64)
		if err != nil {
			return nil
		}
		if _, _, living := activity.roiRaidPlayerForCharacter(source, character, state); !living {
			sampler.NextAt = now.Add(100 * time.Millisecond)
			return nil // The frozen complete roster has not reached native readiness.
		}
	}
	selected := candidates[0]
	for _, candidate := range candidates {
		if candidate > sampler.Cursor {
			selected = candidate
			break
		}
	}
	character, err := strconv.ParseUint(selected, 16, 64)
	if err != nil || character == 0 {
		return nil
	}
	challenge := sampler.Challenge + 1
	id := fmt.Sprintf("roi/aksis/pillar-query/%v/%v/%d", epoch, cycle, challenge)
	binding, player, qualified, err := activity.prepareROIRaidPlayerProbe(source, character, state, id)
	if err != nil || !qualified {
		sampler.NextAt = now.Add(100 * time.Millisecond)
		return err
	}
	candidate := sampler.Candidates[selected]
	if candidate.Life != binding.Life || candidate.Admission != binding.TargetAdmission {
		candidate = roiRaidAksisPillarCandidate{Life: binding.Life, Admission: binding.TargetAdmission}
	}
	aksis, _ := state["aksis"].(map[string]any)
	used, _ := aksis["usedPillars"].([]any)
	available := false
	for range 4 {
		if !slices.Contains(used, any(float64(candidate.Pillar))) {
			available = true
			break
		}
		candidate.Pillar = (candidate.Pillar + 1) % 4
	}
	if !available {
		return nil
	}
	lease := getActivityExtension[roiRaidAksisPillarLease](&activity.extensions)
	if lease == nil {
		lease = &roiRaidAksisPillarLease{}
		setActivityExtension(&activity.extensions, lease)
	}
	if lease.Active && !roiRaidAksisPillarSourceCurrent(source, lease.Binding) {
		if err := activity.releaseROIRaidAksisPillarLease(ctx, sampler, definitions); err != nil {
			return err
		}
	}
	// A former query's cleanup must finish on this same source before reuse.
	if lease.RestoreID != "" {
		return activity.releaseROIRaidAksisPillarLease(ctx, sampler, definitions)
	}
	source.mu.Lock()
	group := binding.sourceCore.MissionGroup
	if !lease.Active {
		lease.Binding = binding
		lease.OriginalFilter, _ = activity.publishedStrikeCaptureAuthority(source, source.selectedCore,
			StorySensorKey{roiRaidAksisRegistry, 33, 163}).(ObjectFilterState)
		monitor, known := activity.publishedStrikeCaptureAuthority(source, source.selectedCore,
			StorySensorKey{roiRaidAksisRegistry, 28, 196}).(PlayerMonitorState)
		if !known {
			// An absent read-only monitor is retired onto the now-empty query
			// filter. This is an explicit inactive query, not a claimed baseline.
			monitor = PlayerMonitorState{Filter: SensorReference{roiRaidAksisRegistry, 33, 163}}
		}
		lease.OriginalMonitor, lease.Active = monitor, true
	}
	source.mu.Unlock()
	guard := roiRaidAksisPillarGuard{Binding: binding, Group: group, Definitions: definitions}
	probe := &roiRaidAksisPillarProbe{Binding: binding, Guard: guard, Challenge: challenge, Epoch: epoch,
		Cycle: cycle, Deadline: deadline, Pillar: candidate.Pillar, CreatedAt: now,
		Freshness: roiRaidAksisPillarFreshness(len(candidates)), Filter: ObjectFilterState{Predicates: []ObjectFilterPredicate{
			PlayerSensorReferenceFilterPredicate{Player: binding.Reference},
			VolumeFilterPredicate{Operation: ObjectFilterExclude, Inside: false,
				Volume: SensorReference{roiRaidAksisRegistry, 58, roiRaidAksisPillarVolumes[candidate.Pillar]}},
		}}}
	if player != nil && binding.NeedsWrite {
		source.mu.Lock()
		_, retained := source.selectedCore.MissionAuthority[StorySensorKey{
			binding.Reference.Registry, int(binding.Reference.Family), int(binding.Reference.Index)}].(missionPlayerState)
		source.mu.Unlock()
		if !retained {
			probe.ColdPlayerState = player.State
		}
	}
	sampler.Current, sampler.Source, sampler.Challenge, sampler.Cursor = probe, activity, challenge, selected
	sampler.Candidates[selected] = candidate
	lease.LastFilter = probe.Filter
	return activity.publishROIRaidAksisPillarProbe(ctx, source, probe, roiRaidAksisPillarProbeCommands(probe, player))
}

func (activity *activityInstance) roiRaidAksisPillarInput(ctx context.Context, session *Session, update StorySenseUpdate, state map[string]any) error {
	sampler := activity.roiRaidAksisPillarSampler(false)
	if sampler == nil || sampler.Current == nil || sampler.Source != activity {
		return nil
	}
	probe, now := sampler.Current, time.Now()
	epoch, cycle, deadline, eligible := roiRaidAksisPillarContext(state, now)
	if !eligible || epoch != probe.Epoch || cycle != probe.Cycle || deadline != probe.Deadline ||
		now.Sub(probe.CreatedAt) > roiRaidAksisPillarResponseTimeout ||
		!probe.Armed || !activity.storyApplied[probe.Binding.PublicationID] || !activity.roiRaidAksisPillarSimulator(session, probe.Guard.Definitions) ||
		!activity.publishedROIRaidPlayerProbe(session, probe.Binding, state) {
		return nil
	}
	key := StorySensorKey{roiRaidAksisRegistry, 28, 196}
	for _, record := range update.Records {
		if record.Sensor != key || record.Sequence == 0 || record.Sequence <= probe.SenseFloor {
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
		monitor, published := activity.publishedStrikeCaptureAuthority(session, core, key).(PlayerMonitorState)
		filter, filterPublished := activity.publishedStrikeCaptureAuthority(session, core,
			StorySensorKey{roiRaidAksisRegistry, 33, 163}).(ObjectFilterState)
		current := published && filterPublished && reflect.DeepEqual(filter, probe.Filter) &&
			reflect.DeepEqual(core.Senses[key], record) && record.LoadEpoch == core.Load.Epoch &&
			monitor.Filter == (SensorReference{roiRaidAksisRegistry, 33, 163}) && monitor.Unknown08 == probe.Challenge
		session.mu.Unlock()
		if !current {
			continue
		}
		inside := sense.MatchedCount == 1
		data := map[string]any{"epoch": epoch, "cycle": cycle, "challenge": probe.Challenge, "sequence": record.Sequence,
			"source": "native-aksis-pillar", "generation": probe.Challenge, "player": probe.Binding.Player,
			"playerLife": probe.Binding.Life, "admission": probe.Binding.TargetAdmission,
			"sourceAdmission": fmt.Sprintf("%x", probe.Binding.SourceAdmission), "sourceJoin": fmt.Sprintf("%016x", probe.Binding.SourceJoin),
			"atUnixMilli": now.UnixMilli(), "expiresAtUnixMilli": min(deadline, now.Add(probe.Freshness).UnixMilli()),
			"pillar": probe.Pillar, "inside": inside, "nativeOccupancy": true}
		players, _ := state["players"].(map[string]any)
		person, _ := players["id:"+probe.Binding.Player].(map[string]any)
		data["participant"] = person["participant"]
		id := fmt.Sprintf("roi/aksis/pillar-sample/%v/%v/%d", epoch, cycle, probe.Challenge)
		if err := activity.game.Dispatch(ctx, game.Event{ID: id, Type: "roi.aksis.pillar", Data: data}); err != nil {
			return err
		}
		candidate := sampler.Candidates[probe.Binding.Player]
		if !inside {
			candidate.Pillar = (probe.Pillar + 1) % 4
		}
		sampler.Candidates[probe.Binding.Player], sampler.Current, sampler.NextAt = candidate, nil, now
		return nil
	}
	return nil
}

func (activity *activityInstance) roiRaidAksisPillarDeadline(state map[string]any) *missionDeadline {
	epoch, _, hardDeadline, valid := roiRaidAksisPillarContext(state, time.Now())
	sampler := activity.roiRaidAksisPillarSampler(false)
	if !valid || sampler == nil {
		return nil
	}
	at := sampler.NextAt.UnixMilli()
	if sampler.Current != nil {
		at = sampler.Current.CreatedAt.Add(roiRaidAksisPillarResponseTimeout).UnixMilli()
	}
	if at <= 0 || at >= hardDeadline {
		return nil
	}
	return &missionDeadline{At: at, RequiredStreams: []int{0}, Event: game.Event{
		ID: fmt.Sprintf("roi/aksis/pillar-clock/%v/%d", epoch, at), Type: "roi.elapsed",
		Data: map[string]any{"epoch": epoch, "source": "aksis-pillar-probe-clock", "generation": epoch, "sequence": at},
	}}
}
