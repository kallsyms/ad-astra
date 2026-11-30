package bap

import (
	"fmt"
	"strings"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

const (
	theDreadnaughtMission uint32 = 0x368a1501
	theDreadnaughtLanding uint32 = 0x9405a5b0
	theDreadnaughtCores   uint32 = 0x9e7d3c02
	theDreadnaughtHull    uint32 = 0x0c6ea3a4
	theDreadnaughtBeacon  uint32 = 0xa89c3fe7
)

var theDreadnaughtSelection = DirectorSelection{ActivityHash: 0xbe2a2b4d, ActivityType: directorActivityTypeStory}
var theDreadnaughtCoreNames = []string{"breech", "passage", "wall"}

func theDreadnaughtDefinition() activityDefinition {
	spec := theDreadnaughtSpec()
	adapter := spec.adapter()
	adapter.Project = theDreadnaughtCoreRecoveryProjector(adapter.Project)
	adapter.Input = theDreadnaughtTraversalInput(adapter.Input)
	adapter.Input = theDreadnaughtCoreTerminalInput(adapter.Input)
	adapter.Startup = &destinationStartupDefinition{
		CinematicRegistry: theDreadnaughtMission,
		CinematicName:     "phase_touchdown_cinematic_landing.pf_cinematic_bookend._cinematic",
		ObjectiveRegistry: theDreadnaughtMission,
		ObjectiveName:     "phase_touchdown_infiltrate_shroud.goto_core._player_objective",
		Playable:          WorldLoadReference{Unknown00: 1, Index: 128, Hash: EmptyDefinitionHash},
		InitialPhaseHash:  0xbf4b63f0, PlayablePhaseIndex: 1, PlayablePhaseHash: 0x86ffe153,
	}
	adapter.Cinematics = []missionCinematicDefinition{{
		Name: "dustoff", Registry: theDreadnaughtMission,
		SensorName:   "phase_touchdown_secure_breech.lz_dustoff_cinematic",
		Scene:        WorldLoadReference{Unknown00: 1, Index: 8, Hash: EmptyDefinitionHash},
		RetiredEvent: "the-dreadnaught.dustoff.retired", PhaseIndex: 4, PhaseHash: 0xf98d1016,
	}}
	return activityDefinition{
		Kind: "the-dreadnaught", Catalog: "the-dreadnaught", Destination: "dreadnaught",
		MissionLevel: 28, Adapter: adapter, StoryProtocol: true, Completes: true,
		PrimaryHostsPrivateAreas: true, PrimaryHostsPrivateGlobals: true,
		Global: ActivityGlobalDefinition{
			ActivityIndex: 272, ActivityIdentifier: "mission_touchdown", BubbleCount: 20, DisabledBubbles: []int{7},
			// Authored map16 states1/0 identify movie/playable resources. The
			// initial129/default insertion and phase ordinals are reconstruction.
			InitialLoad: InitialActivityLoadCinematic, InitialInsertion: 129, InitialSpawnHash: EmptyDefinitionHash,
			PrimaryChecksum: 0x8b4e0ac7, WorldChecksum: 0x3608a83b,
			// The installed base real2 is followed by the declared real-4
			// overlay. Neither list declares objective arrays or a timer.
			InitialVariables: append(missionObjectiveVariables(),
				ActivityVariable{Key: 0x91d94faa, Value: &ActivityVariableValue{Schema: activityVariableReal, Real: 2}},
				ActivityVariable{Key: 0x0dfed454, Value: &ActivityVariableValue{Schema: activityVariableReal, Real: -4}}),
		},
		RespawnRestriction: theDreadnaughtRespawnRestriction(),
		Checkpoints: spec.checkpointPolicy(theDreadnaughtSelection, map[string]checkpointEncounter{
			"cores": {Scene: checkpointScenePolicy{Index: 72, Registry: storyCommonRegistry, EntryPhaseIndex: 2}, Phases: []string{"cores"}},
			"hull":  {Scene: checkpointScenePolicy{Index: 8, Registry: storyCommonRegistry, EntryPhaseIndex: 4}, Phases: []string{"tank"}},
		}, 4*time.Second, theDreadnaughtLifetime),
	}
}

// Retail TKlBlBl3S4Y shows ordinary Hall/core travel, then Darkness Zone at
// the earned landing beacon's Goliath encounter; the770s death wipes and the
// 785s retry identifies restricted Hull Breach. Post-tank930s is ordinary again.
func theDreadnaughtRespawnRestriction() *missionRespawnRestrictionPolicy {
	return &missionRespawnRestrictionPolicy{Evaluate: func(view missionRespawnRestrictionContext) (int32, bool) {
		state := view.State
		if state["completed"] != true && view.SceneIndex == 8 && state["phase"] == "tank" &&
			state["beaconPlaced"] == true && state["tankDead"] != true && theDreadnaughtAllCoresDead(state) {
			return 8, true
		}
		return -1, false
	}}
}

func theDreadnaughtSpec() authoredStrikeSpec {
	spec := authoredStrikeSpec{Catalog: "the-dreadnaught", Definition: game.TheDreadnaughtDefinition,
		ResultsPhaseIndex: 5, Initialize: theDreadnaughtInitial, Effects: theDreadnaughtEffects}
	for _, route := range []struct {
		id    string
		index int32
	}{{"landing", 128}, {"cores", 72}, {"hull", 8}} {
		scene := authoredStrikeScene{ID: route.id, Index: route.index, Bindings: []authoredStrikeBinding{
			{ID: "player", Registry: storyCommonRegistry, Name: "players[0]", Family: 12},
		}}
		scene.Bindings = append(scene.Bindings, theDreadnaughtAVBindings(route.id)...)
		for _, encounter := range theDreadnaughtWaves {
			if encounter.MapBubble*8 != route.index {
				continue
			}
			for _, group := range encounter.Groups {
				scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: "optional:" + group.Name,
					Registry: encounter.Registry, Name: group.Name, Family: 1})
			}
		}
		if traversal, found := theDreadnaughtTraversalForScene(route.id); found {
			scene.Bindings = append(scene.Bindings, traversal.bindings()...)
		}
		if route.id == "cores" {
			for _, name := range theDreadnaughtCoreNames {
				scene.Bindings = append(scene.Bindings,
					authoredStrikeBinding{ID: name, Registry: theDreadnaughtMission,
						Name: "phase_touchdown_disable_core." + name + "_shell", Family: 4, ObjectSourceIdentity: true},
					authoredStrikeBinding{ID: "scan:" + name, Registry: theDreadnaughtMission,
						Name: "phase_touchdown_disable_core." + name + "_node_ghost_link", Family: 63})
			}
		} else if route.id == "hull" {
			scene.Bindings = append(scene.Bindings,
				authoredStrikeBinding{ID: "beacon", Registry: theDreadnaughtMission,
					Name: "phase_touchdown_goto_breech.deploy_link_placement._object", Family: 4,
					InteractionToken: theDreadnaughtBeacon},
				authoredStrikeBinding{ID: "goliath", Registry: theDreadnaughtHull, Name: "goliath_squad__pilot",
					Family: 2, CombatantHash: 0x8e0b7325, RequireDeathWitness: true, TrackActorAvailability: true})
		}
		spec.Scenes = append(spec.Scenes, scene)
	}
	// Other admitted residents release this mission's music without inventing
	// travel prerequisites or borrowing another scene's interaction bindings.
	for mapID := int32(0); mapID < 20; mapID++ {
		if mapID == 1 || mapID == 7 || mapID == 9 || mapID == 16 {
			continue
		}
		spec.Scenes = append(spec.Scenes, authoredStrikeScene{ID: fmt.Sprintf("route-%d", mapID), Index: mapID * 8,
			Bindings: []authoredStrikeBinding{{ID: "player", Registry: storyCommonRegistry, Name: "players[0]", Family: 12}}})
	}
	return spec
}

func theDreadnaughtLifetime(phase int32) ActivityLifetimeState {
	life := initialActivityLifetimeState(ActivityLifetimePlaying)
	life.PhaseIndex = phase
	phases := []struct {
		hash  uint32
		mapID int32
	}{{0xbf4b63f0, 16}, {0x86ffe153, 16}, {0xa608669b, 9}, {0x2fc9662c, 1}, {0xf98d1016, 1}, {0xf98d1016, 1}}
	if phase >= 0 && int(phase) < len(phases) {
		life.PhaseHash, life.MapBubble = phases[phase].hash, phases[phase].mapID
	}
	return life
}

func theDreadnaughtInitial(scene packageSceneDefinition) ([]namedSensorInitialState, []storySensorCommand, error) {
	life := theDreadnaughtLifetime(0)
	// A cold scene owns its local lifetime; serving phase projection follows
	// only after admission, including when entering cores or the hull directly.
	life.MapBubble = scene.MapBubble
	annotations, commands, err := authoredStrikeBaseline(scene, authoredStrikeInitialPolicy{
		Registries: []uint32{storyCommonRegistry, theDreadnaughtMission, theDreadnaughtLanding, theDreadnaughtCores, theDreadnaughtHull},
		Lifetime:   life, EnableTriggers: true})
	if err != nil {
		return nil, nil, err
	}
	commands = append(commands, theDreadnaughtTraversalInitial(scene)...)
	if scene.MapBubble == 9 {
		for _, name := range theDreadnaughtCoreNames {
			commands = append(commands,
				storySensorCommand{Role: 1, Registry: theDreadnaughtMission,
					Name: "phase_touchdown_disable_core." + name + "_shell", Family: 4, State: ObjectInitialState{}},
				storySensorCommand{Role: 1, Registry: theDreadnaughtMission,
					Name: "phase_touchdown_disable_core." + name + "_node_ghost_link", Family: 63, State: GhostLinkState{}})
		}
	} else if scene.MapBubble == 1 {
		commands = append(commands, storySensorCommand{Role: 1, Registry: theDreadnaughtHull,
			Name: "goliath_squad__pilot", Family: 2, State: ActorSensorState{}})
		for _, command := range theDreadnaughtBeaconCommands(false) {
			// Cold constructors accept explicit State. Serving PlayerTokens
			// updates are projected only after fresh earned scene admission.
			if command.PlayerTokens == nil {
				commands = append(commands, command)
			}
		}
	}
	presentation, err := ttkCampaignPresentationInitial("the-dreadnaught", scene)
	if err != nil {
		return nil, nil, err
	}
	commands = append(commands, presentation...)
	for _, effect := range []struct {
		registry uint32
		name     string
	}{{theDreadnaughtCores, "core_destroyed_sequence"}, {theDreadnaughtHull, "cabal_alarm_sequence"}} {
		if _, err := scene.sensorNamed(fmt.Sprintf("%08x", effect.registry), effect.name, 5); err != nil {
			continue
		}
		stopped, err := stoppedSequenceInitialCommands(scene, effect.registry, effect.name)
		if err != nil {
			return nil, nil, err
		}
		commands = append(commands, stopped...)
	}
	if scene.StateIndex == 0 {
		music, err := stoppedMusicInitialCommands(scene, theDreadnaughtDialogue, "music")
		if err != nil {
			return nil, nil, err
		}
		commands = append(commands, music...)
	}
	return annotations, commands, nil
}

func theDreadnaughtEffects(command game.Command, state map[string]any) ([]storySensorCommand, error) {
	if command.Type == "encounter.activate" {
		if commands, handled, err := theDreadnaughtMusicEffect(command.Objective); handled {
			return commands, err
		}
		if commands, handled, err := theDreadnaughtSoundEffect(command.Objective, state); handled {
			return commands, err
		}
	}
	if commands, handled, err := ttkCampaignPresentation("the-dreadnaught", command, state); handled {
		return commands, err
	}
	switch command.Type {
	case "objective.activate":
		return theDreadnaughtObjective(command.Objective)
	case "encounter.activate":
		return theDreadnaughtPopulation(command.Objective, state)
	default:
		return nil, fmt.Errorf("unsupported Dreadnaught projection %s/%s", command.Type, command.Objective)
	}
}

func theDreadnaughtObjective(id string) ([]storySensorCommand, error) {
	objectives := []struct {
		id, name string
		phase    int32
	}{
		{"infiltrate", "phase_touchdown_infiltrate_shroud.goto_core._player_objective", 1},
		{"cores", "phase_touchdown_disable_core.disable_shroud._player_objective", 2},
		{"beacon", "phase_touchdown_goto_breech.deploy_link._player_objective", 3},
		{"tank", "phase_touchdown_secure_breech.eliminate_cabal._player_objective", 4},
	}
	var commands []storySensorCommand
	found := false
	for _, row := range objectives {
		objective := initialPlayerObjectiveState()
		if row.id == id {
			found = true
			objective.Phase = 3
			commands = append(commands, storySensorCommand{Role: 1, Registry: storyCommonRegistry,
				Name: "lifetime", Family: 16, State: theDreadnaughtLifetime(row.phase)})
		}
		commands = append(commands, storySensorCommand{Role: 1, Registry: theDreadnaughtMission,
			Name: row.name, Family: 32, State: objective})
	}
	if !found {
		return nil, fmt.Errorf("unknown Dreadnaught objective %q", id)
	}
	return commands, nil
}

func theDreadnaughtCoreFlag(state map[string]any, field, name string) bool {
	values, ok := state[field].(map[string]any)
	return ok && values[name] == true
}

func theDreadnaughtAllCoresDead(state map[string]any) bool {
	for _, name := range theDreadnaughtCoreNames {
		if !theDreadnaughtCoreFlag(state, "coreDead", name) {
			return false
		}
	}
	return true
}

func theDreadnaughtScanRevision(state map[string]any) (int32, error) {
	value, ok := state["scanRevision"].(float64)
	if !ok || value < 1 || value > 2147483647 || value != float64(int32(value)) {
		return 0, fmt.Errorf("invalid Dreadnaught scan revision %v", state["scanRevision"])
	}
	return int32(value), nil
}

func theDreadnaughtBeaconCommands(enabled bool) []storySensorCommand {
	object := initialFilteredInteraction(StorySensorKey{theDreadnaughtMission, 33, 82})
	object.Enabled = enabled
	tokens := []uint32{}
	if enabled {
		tokens = append(tokens, theDreadnaughtBeacon)
	}
	return []storySensorCommand{
		{Role: 1, Registry: theDreadnaughtMission, Name: "phase_touchdown_goto_breech.deploy_link_placement._object_filter", Family: 33,
			State: interactionTokenFilter(theDreadnaughtBeacon)},
		{Role: 1, Registry: theDreadnaughtMission, Name: "phase_touchdown_goto_breech.deploy_link_placement._object", Family: 4, State: object},
		{Role: 1, Registry: storyCommonRegistry, Name: "players[0]", Family: 12, PlayerTokens: &tokens},
	}
}

func theDreadnaughtTank() ([]storySensorCommand, error) {
	scene, err := destinationPackageScene("the-dreadnaught", 8)
	if err != nil {
		return nil, err
	}
	members, err := missionSquadMembers("the-dreadnaught", scene, theDreadnaughtHull, "goliath_squad")
	if err != nil {
		return nil, err
	}
	// Selector2/attachment0 is an authored assault route. Choosing this route
	// for the fixed pilot and enabling one vehicle is reconstruction.
	return missionSquadCommands(scene, missionSquadDefinition{
		Registry: theDreadnaughtHull, Name: "goliath_squad", Objective: "assault_objective",
		Selector: 2, Attachment: 0, Members: members,
		FixedActors: []missionFixedActorDefinition{{Name: "goliath_squad__pilot", SquadIndex: 7,
			MemberNameHash: 0x6dcfb1b9, State: ActorSensorState{Enabled: true}}},
	}, []int16{0}, true)
}

func theDreadnaughtCoreCommands(state map[string]any) ([]storySensorCommand, error) {
	revision, err := theDreadnaughtScanRevision(state)
	if err != nil {
		return nil, err
	}
	var commands []storySensorCommand
	for _, name := range theDreadnaughtCoreNames {
		dead := theDreadnaughtCoreFlag(state, "coreDead", name)
		scanned := theDreadnaughtCoreFlag(state, "coreScanned", name)
		object := ObjectInitialState{Enabled: !dead}
		if !dead {
			// A requested bound-entity getter distinguishes native death from
			// absence. The empty descriptor token forbids terminal-report aliasing.
			object.Arguments = []ObjectInitialArgument{{ReportBoundEntity: true}}
		}
		commands = append(commands,
			storySensorCommand{Role: 1, Registry: theDreadnaughtMission,
				Name: "phase_touchdown_disable_core." + name + "_shell", Family: 4, State: object},
			storySensorCommand{Role: 1, Registry: theDreadnaughtMission,
				Name: "phase_touchdown_disable_core." + name + "_node_ghost_link", Family: 63,
				State: GhostLinkState{RestartRevision: revision, Enabled: !dead && !scanned}})
		if scanned && !dead {
			// Endpoint1 is the scan-derived shell-opening candidate. Native
			// motion/damage must qualify polarity; no death is synthesized.
			commands = append(commands, storySensorCommand{Role: 1, Registry: theDreadnaughtMission,
				Name: "phase_touchdown_disable_core." + name + "_shell_device", Family: 22,
				DeviceTargets: []DeviceChannelTarget{{Channel: deviceControllerMotionChannel, Target: 1}}})
		}
	}
	return commands, nil
}

func theDreadnaughtPopulation(id string, state map[string]any) ([]storySensorCommand, error) {
	if id == "goliath-recover" {
		if state["tankDead"] == true || state["completed"] == true {
			return nil, fmt.Errorf("dreadnaught Goliath recovery follows earned death")
		}
		commands, err := theDreadnaughtPopulation("tank", state)
		if err != nil {
			return nil, err
		}
		for _, command := range commands {
			if command.Family == 2 && command.Name == "goliath_squad__pilot" {
				command.Restart, command.ResumeAllocation = true, false
				return []storySensorCommand{command}, nil
			}
		}
		return nil, fmt.Errorf("dreadnaught source Goliath actor is absent")
	}
	if strings.HasPrefix(id, "wave/") {
		return theDreadnaughtWave(strings.TrimPrefix(id, "wave/"), state, false)
	}
	if id == "population-restore" || id == "population-retry" {
		return theDreadnaughtRestorePopulation(state, id == "population-retry")
	}
	if id == "tank-restore" {
		commands, err := theDreadnaughtPopulation("tank", state)
		return theDreadnaughtRetainPopulation(commands), err
	}
	if id == "traversal" {
		return theDreadnaughtTraversalCommands(state)
	}
	if id == "cores" || id == "core-state" {
		finalWithdrawal := id == "core-state" && state["phase"] == "beacon" && theDreadnaughtAllCoresDead(state)
		if state["scene"] != "cores" || state["phase"] != "cores" && !finalWithdrawal {
			return nil, fmt.Errorf("dreadnaught cores outside earned resident phase")
		}
		commands, err := theDreadnaughtCoreCommands(state)
		if err != nil {
			return nil, err
		}
		if id == "core-state" {
			return commands, nil
		}
		// Legacy snapshots had already requested the three Taken cohorts on
		// scene entry. Fresh runs earn them at the first physical core death.
		if _, modern := state["populationWaves"].(map[string]any); !modern {
			adds, err := theDreadnaughtOptionalPopulation(id, state)
			return append(commands, theDreadnaughtRetainPopulation(adds)...), err
		}
		return commands, nil
	}
	if id == "beacon" || id == "tank" {
		if state["scene"] != "hull" || !theDreadnaughtAllCoresDead(state) {
			return nil, fmt.Errorf("dreadnaught hull effects precede earned three-core destruction")
		}
		if id == "beacon" {
			enabled := state["phase"] == "beacon" && state["beaconPlaced"] != true
			return theDreadnaughtBeaconCommands(enabled), nil
		}
		if state["phase"] != "tank" || state["beaconPlaced"] != true {
			return nil, fmt.Errorf("dreadnaught tank precedes physical beacon")
		}
		return theDreadnaughtTank()
	}
	if id == "infiltrate" && state["scene"] == "landing" && state["phase"] == "infiltrate" {
		return theDreadnaughtOptionalPopulation(id, state)
	}
	return nil, fmt.Errorf("unknown or unadmitted Dreadnaught encounter %q", id)
}
