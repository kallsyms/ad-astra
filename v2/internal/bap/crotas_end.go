package bap

import (
	"context"
	"fmt"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

const crotasEndCommonRegistry uint32 = 0x24c67333
const crotasEndScenarioRegistry uint32 = 0xf8b8a075

type crotasEndPhaseDefinition struct {
	ID, Name, Objective string
	MapBubble           int32
	SpawnGroupName      uint32 `json:"SpawnPointName"`
}

// Authored order in scenario8108e004's 8080073f phase array. The array
// indices belong to the lifetime controller, not the Director checkpoints.
var crotasEndPhases = [...]crotasEndPhaseDefinition{
	{"hellmouth-descent", "raid1_hellmouth_descent_phase", "raid1_hellmouth_descent_obj", 2, 0},
	{"abyss", "raid1_abyss_maze_phase", "raid1_abyss_maze_obj", 0, 0},
	{"bridge", "raid1_lens_bridge_phase", "raid1_lens_bridge_obj", 4, 0},
	{"hall", "raid1_lens_hall_phase", "raid1_lens_hall_obj", 4, authoredNameHash("hall_spawn1")},
	{"council", "raid1_lens_council_phase", "raid1_lens_council_obj", 4, authoredNameHash("lens_council_spawn1")},
	{"finale", "raid1_lens_finale_phase", "raid1_lens_finale_obj", 4, authoredNameHash("lens_finale_spawn")},
}

func crotasEndPhaseCheckpoint(index int, registry uint32) checkpointScenePolicy {
	phase := crotasEndPhases[index]
	return checkpointScenePolicy{Index: phase.MapBubble << 3, Registry: registry,
		EntryPhaseIndex: int32(index), SpawnGroupName: phase.SpawnGroupName}
}

func crotasEndPhaseLifetime(index int) ActivityLifetimeState {
	phase := crotasEndPhases[index]
	life := initialActivityLifetimeState(ActivityLifetimePlaying)
	life.PhaseIndex, life.PhaseHash, life.MapBubble = int32(index), authoredNameHash(phase.Name), phase.MapBubble
	crotasEndPhaseCheckpoint(index, 0).applySpawnOverride(&life)
	return life
}

// PS3 registered scenario8108e004 and Director80a60d9f entries15/16.
// The scenario uses three of the Moon destination's fifteen map slots.
func crotasEndDefinition(hard bool) activityDefinition {
	d := activityDefinition{
		Kind: "crotas-end", Catalog: "crotas-end", Destination: "moon",
		WorldCatalog: "crotas-end-world", MissionLevel: 30,
		Adapter:                    crotasEndActivityAdapter(hard),
		PrimaryHostsPrivateGlobals: true,
		Checkpoints: &missionCheckpointPolicy{
			Lifetime:       func(index int32) ActivityLifetimeState { return crotasEndPhaseLifetime(int(index)) },
			DirectorScenes: []string{"hellmouth-descent", "abyss", "bridge", "hall", "council", "finale"},
			Roster:         checkpointAdmittedRoster, RetryType: "raid.checkpoint.retry",
			// Reconstructed solo delay; not recovered retail party-wipe policy.
			Countdown: 4 * time.Second,
			Generate:  crotasEndCheckpointScene, Reset: (*selectedAccountCore).resetCrotasEndScene,
			Scenes: map[string]checkpointEncounter{
				"hellmouth-descent": {Scene: crotasEndPhaseCheckpoint(0, crotasEndScenarioRegistry), Phases: []string{"hellmouth-descent"}},
				"abyss":             {Scene: crotasEndPhaseCheckpoint(1, crotasEndAbyssRegistry), Phases: []string{"abyss"}},
				"bridge":            {Scene: crotasEndPhaseCheckpoint(2, crotasEndBridgeRegistry), Phases: []string{"bridge"}},
				"hall":              {Scene: crotasEndPhaseCheckpoint(3, crotasEndHallRegistry), Phases: []string{"hall"}},
				"council":           {Scene: crotasEndPhaseCheckpoint(4, crotasEndCouncilRegistry), Phases: []string{"council"}},
				"finale":            {Scene: crotasEndPhaseCheckpoint(5, crotasEndFinaleRegistry), Phases: []string{"finale"}},
			},
		},
		Availability:  &activityAvailability{Flag: 0x00e9, From: time.Unix(1418115600, 0)},
		StoryProtocol: true, PrimaryHostsPrivateAreas: true, Completes: true,
		Global: ActivityGlobalDefinition{
			// Director80a60d9f names the activity moon_raid_1; the packaged
			// scenario8108e004 is separately named moon_hive_raid1.
			ActivityIndex: 15, ActivityIdentifier: "moon_raid_1", BubbleCount: 15,
			DisabledBubbles:  []int{1, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14},
			InitialInsertion: 16, InitialSpawnHash: EmptyDefinitionHash,
			PrimaryChecksum: 0xcb0397d2, WorldChecksum: 0x8a286828,
		},
	}
	if hard {
		d.Kind = "crotas-end-hard"
		d.Availability = &activityAvailability{Flag: 0x00eb, From: time.Unix(1420534800, 0)}
		d.MissionLevel = 33
		d.Global.ActivityIndex = 16
	}
	return d
}

func (a *activityInstance) isCrotasEnd() bool {
	return a.kind == "crotas-end" || a.kind == "crotas-end-hard"
}

func crotasEndOpeningLifetime() ActivityLifetimeState {
	return crotasEndPhaseLifetime(0)
}

// The entrance has no authored enemy squads. Its plate object and player
// volumes are separate controllers: spawning the plate alone cannot report
// occupancy. These bindings come from scenario8108e004's descent phase.
func crotasEndEntranceAnnotations() []namedSensorInitialState {
	return []namedSensorInitialState{
		{Registry: "f8b8a075", Name: "raid1_hellmouth_descent_phase.invis_device_controller_sigil", Family: 4,
			State: SensorInitialState{Object: &ObjectInitialState{Enabled: true}}},
		{Registry: "f8b8a075", Name: "raid1_hellmouth_descent_phase.pt_raid1_hellmouth_descent", Family: 29,
			State: SensorInitialState{Trigger: &TriggerInitialState{Enabled: true}}},
		{Registry: "f8b8a075", Name: "raid1_hellmouth_descent_phase.pt_bridge_complete", Family: 29,
			State: SensorInitialState{Trigger: &TriggerInitialState{Enabled: true}}},
	}
}

func crotasEndAbyssAnnotations() []namedSensorInitialState {
	annotations := []namedSensorInitialState{
		{Registry: "f72adf7f", Name: "o_darkness_snare_protection", Family: 4,
			State: SensorInitialState{Object: &ObjectInitialState{Enabled: true}}},
		{Registry: "f72adf7f", Name: "ai_avoidance_volume", Family: 4,
			State: SensorInitialState{Object: &ObjectInitialState{Enabled: true}}},
		{Registry: "f72adf7f", Name: "obj_grid", Family: 3,
			State: SensorInitialState{AIObjective: zeroAIObjectiveInitialState()}},
		{Registry: "f72adf7f", Name: "obj_finale", Family: 3,
			State: SensorInitialState{AIObjective: zeroAIObjectiveInitialState()}},
		{Registry: "f72adf7f", Name: "obj_knights", Family: 3,
			State: SensorInitialState{AIObjective: zeroAIObjectiveInitialState()}},
		{Registry: "f72adf7f", Name: "finale_sigil.o_sigil_controller", Family: 4,
			State: SensorInitialState{Object: &ObjectInitialState{Enabled: true}}},
		{Registry: "f8b8a075", Name: "raid1_abyss_maze_phase.pt_phase_complete", Family: 29,
			State: SensorInitialState{Trigger: &TriggerInitialState{Enabled: true}}},
	}
	for _, name := range []string{"pt_grid_level_1", "pt_grid_level_2", "pt_grid_level_3", "finale_sigil.pt_sigil"} {
		annotations = append(annotations, namedSensorInitialState{Registry: "f72adf7f", Name: name, Family: 29,
			State: SensorInitialState{Trigger: &TriggerInitialState{Enabled: true}}})
	}
	for index := range crotasEndAbyssThrallGroups {
		annotations = append(annotations, namedSensorInitialState{Registry: "f72adf7f", Name: fmt.Sprintf("sq_thrall[%d]", index), Family: 1,
			State: SensorInitialState{Squad: &SquadInitialState{
				AIObjective: StorySensorKey{crotasEndAbyssRegistry, 3, 23},
				Unknown68:   resourcePointer(int32(3)), ObjectiveAttachment: resourcePointer(int32(2)),
			}}})
	}
	return annotations
}

func crotasEndAbyssFilters() []storySensorCommand {
	// Reconstructed landing policy: the authored invulnerability effect is
	// limited to the native Hellmouth landing volume. Leaving it removes the
	// player from the holder's target set on refresh. This does not make the
	// maze or its enemies harmless.
	return []storySensorCommand{
		{Registry: 0xf72adf7f, Name: "of_darkness_snare", Family: 33,
			State: ObjectFilterState{Predicates: []ObjectFilterPredicate{PlayerFilterPredicate{Operation: ObjectFilterInclude}}}},
		{Registry: 0xf72adf7f, Name: "ho_darkness_snare", Family: 24,
			State: HolderSensorState{Filter: SensorReference{0xf72adf7f, 33, 93}}},
		{Registry: 0xf72adf7f, Name: "of_cleared", Family: 33, State: ObjectFilterState{Predicates: []ObjectFilterPredicate{
			PlayerFilterPredicate{Operation: ObjectFilterInclude},
			VolumeFilterPredicate{Operation: ObjectFilterExclude, Inside: false, Volume: SensorReference{0x446cbbee, 58, 7}},
		}}},
		{Registry: 0xf72adf7f, Name: "ho_invulnerable", Family: 24,
			State: HolderSensorState{Filter: SensorReference{0xf72adf7f, 33, 94}}},
	}
}

func (a *activityInstance) projectCrotasEnd(ctx context.Context, command game.Command) error {
	var commands []storySensorCommand
	switch command.Type {
	case "results.prepare", "results.present":
		life := crotasEndPhaseLifetime(5)
		life.Phase = ActivityLifetimeCountdown
		if command.Type == "results.present" {
			life.Phase = ActivityLifetimeResults
		}
		commands = []storySensorCommand{{Role: 1, Registry: crotasEndCommonRegistry, Name: "lifetime", Family: 16, State: life}}
	case "activity.player-ready":
		commands = []storySensorCommand{{Role: 1, Registry: crotasEndCommonRegistry, Name: "lifetime", Family: 16, State: a.crotasEndCurrentLifetime()}}
	case "activity.opening-objective":
		// The game runtime publishes the opening objective after player startup.
	case "encounter.activate":
		if commands, ok := crotasEndChestCommands(command.Objective); ok {
			return a.projectStoryCommands(ctx, command.Type+"/"+command.Objective+"/"+command.ID, commands)
		}
		if commands, ok, err := a.crotasEndFinaleCommands(command.Objective); ok {
			for i := range commands {
				if commands[i].SampleObjectTimer {
					if command.DeadlineUnixMilli <= 0 {
						return fmt.Errorf("timed encounter command lacks its durable deadline")
					}
					commands[i].ObjectTimerDeadlineUnixMilli = command.DeadlineUnixMilli
				}
			}
			if err != nil {
				return err
			}
			return a.projectStoryCommands(ctx, command.Type+"/"+command.Objective+"/"+command.ID, commands)
		}
		if devices, ok, err := a.crotasEndCouncilDevices(command.Objective); ok {
			if err != nil {
				return err
			}
			return a.projectStoryCommands(ctx, command.Type+"/"+command.Objective+"/"+command.ID, devices)
		}
		if commands, ok := crotasEndCouncilPopulation(command.Objective); ok {
			return a.projectStoryCommands(ctx, command.Type+"/"+command.Objective+"/"+command.ID, commands)
		}
		if command.Objective == "bridge-travel" {
			// Phase authority alone leaves the player in the disconnected
			// Abyss tunnel. Travel has its own receipt and is not a wipe retry.
			return a.projectMissionLoad(ctx, command.ID, WorldLoadReference{Unknown00: 2, Index: 32, Hash: EmptyDefinitionHash})
		}
		if device, ok := crotasEndHallDevices[command.Objective]; ok {
			commands, err := a.raidDevice(device)
			if err != nil {
				return err
			}
			return a.projectStoryCommands(ctx, command.Type+"/"+command.Objective+"/"+command.ID, commands)
		}
		if commands, ok := crotasEndHallPopulation(command.Objective); ok {
			return a.projectStoryCommands(ctx, command.Type+"/"+command.Objective+"/"+command.ID, commands)
		}
		if devices, ok, err := a.crotasEndBridgeDevice(command.Objective); ok {
			if err != nil {
				return err
			}
			return a.projectStoryCommands(ctx, command.Type+"/"+command.Objective+"/"+command.ID, devices)
		}
		if commands, ok, err := crotasEndBridgeTotemWipe(command.Objective); ok {
			if err != nil {
				return err
			}
			return a.projectStoryCommands(ctx, command.Type+"/"+command.Objective+"/"+command.ID, commands)
		}
		if commands, ok := crotasEndBridgePopulation(command.Objective); ok {
			return a.projectStoryCommands(ctx, command.Type+"/"+command.Objective+"/"+command.ID, commands)
		}
		if command.Objective == "bridge-opening" {
			return a.projectStoryCommands(ctx, command.Type+"/"+command.Objective+"/"+command.ID, crotasEndBridgeOpening())
		}
		if command.Objective == "bridge-gatekeeper" {
			return a.projectStoryCommands(ctx, command.Type+"/"+command.Objective+"/"+command.ID, crotasEndBridgeGatekeeper())
		}
		if command.Objective == "bridge-gatekeeper-cleared" {
			return a.projectStoryCommands(ctx, command.Type+"/"+command.Objective+"/"+command.ID, crotasEndBridgeGatekeeperCleared())
		}
		if commands, ok := crotasEndAbyssEncounter(command.Objective); ok {
			return a.projectStoryCommands(ctx, command.Type+"/"+command.Objective+"/"+command.ID, commands)
		}
		if command.Objective != "hellmouth-bridge" {
			return fmt.Errorf("unknown Crota encounter %q", command.Objective)
		}
		for _, part := range []string{"a", "b", "c", "d", "e", "f", "g", "end"} {
			name := "raid1_hellmouth_descent_phase.hellmouth_bridge.o_bridge_segment_" + part
			if part == "end" {
				name = "raid1_hellmouth_descent_phase.hellmouth_bridge.o_bridge_end"
			}
			commands = append(commands, storySensorCommand{Role: 1, Registry: crotasEndScenarioRegistry,
				Name: name, Family: 4, State: ObjectInitialState{Enabled: true, Arguments: []ObjectInitialArgument{
					{Fields: &ObjectArgumentFields{Channel0Target: 1, Channel2Revision: 1, Channel2Target: 1}},
				}},
			})
		}
		// The authored descent kill volume is active until the route opens.
		// Native00c14df4 mode0 removes its volume entity; mode1 creates it.
		commands = append(commands, storySensorCommand{Role: 1, Registry: crotasEndScenarioRegistry,
			Name: "raid1_hellmouth_descent_phase.t_kill_volume", Family: 30,
			State: TriggerGroupState{Source: SensorReference{crotasEndScenarioRegistry, 58, 70}, Unknown08: 0},
		})
	case "objective.activate", "objective.complete":
		if command.Type == "objective.complete" && (command.Objective == "abyss-chest" || command.Objective == "hall-chest") {
			return a.awardCrotaEncounter(ctx, command)
		}
		index := -1
		for i, phase := range crotasEndPhases {
			if phase.ID == command.Objective {
				index = i
				break
			}
		}
		if index < 0 {
			return fmt.Errorf("unknown Crota objective %q", command.Objective)
		}
		phase := crotasEndPhases[index]
		var objectivePhase int8
		if command.Type == "objective.activate" {
			objectivePhase = 3
		}
		commands = []storySensorCommand{{Role: 1, Registry: crotasEndScenarioRegistry,
			Name: phase.Name + "." + phase.Objective + "._player_objective", Family: 32,
			State: PlayerObjectiveState{Phase: objectivePhase, Waypoints: objectiveWaypoints()},
		}}
		if command.Type == "objective.activate" && index > 0 {
			commands = append(commands, storySensorCommand{Role: 1, Registry: crotasEndCommonRegistry,
				Name: "lifetime", Family: 16, State: crotasEndPhaseLifetime(index)})
		}

	default:
		return fmt.Errorf("unsupported Crota command %q", command.Type)
	}
	if err := a.awardCrotaEncounter(ctx, command); err != nil {
		return err
	}
	return a.projectStoryCommands(ctx, command.Type+"/"+command.Objective+"/"+command.ID, commands)
}

// Admission has already checked the activity lease. Trigger progression also
// requires this primary stream's character, loaded entrance, and enabled
// authored controller; another stream or stale scene cannot start the bridge.
func (a *activityInstance) crotasEndInput(ctx context.Context, s *Session, req SelectedAccountRequest) error {
	if s == nil || s.closed.Load() || a.sockets[0] != s {
		return nil
	}
	if req.Kind == SAClientAuthoritativeDataUpdate {
		return a.crotasEndAbyssReady(ctx, s)
	}
	if req.Kind == SAKind06 {
		if s.restorationSocket != 1 || a.game == nil {
			return nil
		}
		update, err := DecodeStorySense(req.Body)
		if err != nil {
			return nil
		}
		phase := a.game.Snapshot().State["phase"]
		if phase == "hall" || phase == "council" || phase == "finale" {
			s.mu.Lock()
			wire, core := s.restorationWire(), s.selectedCore
			valid := core != nil && core.Role == SelectedAccountPrimaryStream && core.ClientSceneInitialized &&
				wire.current != nil && wire.current.Index == 32 && wire.pendingScene == nil
			s.mu.Unlock()
			if !valid {
				return nil
			}
			if phase == "finale" {
				return a.crotasEndFinaleSense(ctx, update)
			}
			if phase == "council" {
				return a.crotasEndCouncilSense(ctx, update)
			}
			return a.crotasEndHallSense(ctx, update)
		}
		if a.game.Snapshot().State["phase"] == "bridge" {
			return a.crotasEndBridgeSense(ctx, s, update)
		}
		return a.crotasEndAbyssSense(ctx, s, update)
	}
	if req.Kind != SAIncident || s.restorationSocket != 1 || a.game == nil {
		return nil
	}
	in, err := DecodeStoryIncident(req.Body)
	if err != nil {
		return nil
	}
	if handled, err := a.crotasEndBossCombat(ctx, s, in); handled || err != nil {
		return err
	}
	trigger, err := DecodeTriggerIncident(in)
	if err != nil || !trigger.ownedBy(trigger.Header.Subject.Key) {
		return nil
	}
	player := trigger.Header.Subject.Key
	sensor := StorySensorKey{trigger.Sensor.Registry, int(trigger.Sensor.Family), int(trigger.Sensor.Index)}
	event := game.Event{ID: "entrance-plate", Type: "raid.entrance.activated"}
	bubble := int32(16)
	switch {
	case sensor.Key == crotasEndCouncilRegistry && sensor.Index >= 58 && sensor.Index <= 60:
		bubble = 32
		data := map[string]any{"epoch": a.game.Snapshot().State["sceneEpoch"], "atUnixMilli": time.Now().UnixMilli()}
		kind := "start"
		if sensor.Index > 58 {
			kind = "hall"
			data["side"] = sensor.Index - 59
		}
		event = game.Event{ID: fmt.Sprintf("council/%s/%d", kind, sensor.Index), Type: "raid.council." + kind, Data: data}
	case sensor.Key == crotasEndHallRegistry && sensor.Index >= 28 && sensor.Index <= 30:
		bubble = 32
		kind := [...]string{"start", "exit", "chest"}[sensor.Index-28]
		event = game.Event{ID: "hall/" + kind, Type: "raid.hall." + kind,
			Data: map[string]any{"epoch": a.game.Snapshot().State["sceneEpoch"], "atUnixMilli": time.Now().UnixMilli()}}
	case sensor.Key == crotasEndScenarioRegistry && sensor.Index == 40:
	case sensor.Key == crotasEndScenarioRegistry && sensor.Index == 42:
		if a.game.Snapshot().State["entranceActivated"] != true {
			return nil
		}
		event = game.Event{ID: "entrance-descent", Type: "raid.entrance.descended"}
	case sensor.Key == crotasEndAbyssRegistry && sensor.Index >= 83 && sensor.Index <= 85:
		bubble = 0
		region := "middle"
		if sensor.Index == 85 {
			region = "upper"
		}
		event = game.Event{ID: "abyss-grid/" + region, Type: "raid.abyss.region", Data: map[string]any{"region": region}}
	case sensor.Key == crotasEndAbyssRegistry && sensor.Index == 90:
		bubble = 0
		if a.game.Snapshot().State["abyssStarted"] != true {
			return nil
		}
		event = game.Event{ID: "abyss-plate", Type: "raid.abyss.plate", Data: map[string]any{"atUnixMilli": time.Now().UnixMilli()}}
	case sensor.Key == crotasEndScenarioRegistry && sensor.Index == 44:
		bubble = 0
		finale, _ := a.game.Snapshot().State["abyssFinale"].(map[string]any)
		if finale["stage"] != float64(7) {
			return nil
		}
		event = game.Event{ID: "abyss-exit", Type: "raid.abyss.exited"}
	default:
		return nil
	}
	s.mu.Lock()
	core := s.selectedCore
	valid := false
	if core != nil && core.Role == SelectedAccountPrimaryStream && core.Join.Identity.CharacterKey == player {
		wire := s.restorationWire()
		state, enabled := core.MissionAuthority[sensor].(TriggerInitialState)
		valid = enabled && state.Enabled && wire.current != nil && wire.current.Index == bubble && wire.pendingScene == nil
	}
	s.mu.Unlock()
	if !valid {
		return nil
	}
	if sensor.Key == crotasEndHallRegistry || sensor.Key == crotasEndCouncilRegistry {
		// A contact rejected while interrupted or before its prerequisites
		// must not consume every later contact with this trigger. Deduplicate
		// the native producer's incident, while script state keeps accepted
		// transitions idempotent. Observer scope permits serial restart when
		// the primary stream is replaced within the same encounter attempt.
		event.ID = a.crotasEndObservationID(fmt.Sprintf("%s/%016x/%d", event.ID, player, trigger.Header.Serial))
	} else {
		event.ID = a.crotasEndAttemptID(event.ID)
	}
	if err := a.game.Dispatch(ctx, event); err != nil {
		return err
	}
	return a.drain(ctx)
}

// Native controller sequences restart after a scene reconstruction. Durable
// event deduplication must distinguish the same observation in another attempt.
func (a *activityInstance) crotasEndAttemptID(id string) string {
	epoch, _ := a.game.Snapshot().State["sceneEpoch"].(float64)
	return fmt.Sprintf("raid/%.0f/%s", epoch, id)
}

// AF/AH native feedback restarts at sequence1 after a BAP-only reconnect.
// This is a new observer lifetime, not a new encounter or earned checkpoint.
func (a *activityInstance) restartCrotasEndObservations(ctx context.Context, transportID string) error {
	if !a.isCrotasEnd() || a.game == nil {
		return nil
	}
	if err := a.game.Dispatch(ctx, game.Event{ID: "raid/observation/restart/" + transportID,
		Type: "raid.observation.restarted", Data: map[string]any{"atUnixMilli": time.Now().UnixMilli()}}); err != nil {
		return err
	}
	a.cancelMissionDeadline()
	return nil
}

func (a *activityInstance) crotasEndObservationID(id string) string {
	generation, _ := a.game.Snapshot().State["observationEpoch"].(float64)
	return a.crotasEndAttemptID(fmt.Sprintf("observation/%.0f/%s", generation, id))
}

func (a *activityInstance) crotasEndCurrentLifetime() ActivityLifetimeState {
	if a.checkpointAdmission != nil && *a.checkpointAdmission >= 0 {
		return crotasEndPhaseLifetime(int(*a.checkpointAdmission))
	}
	return crotasEndOpeningLifetime()
}
