package bap

import (
	"fmt"
	"strings"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

const (
	worldsGraveMission      uint32 = 0x952f313e
	worldsGraveHelper       uint32 = 0xe2388efa
	worldsGraveCircle       uint32 = 0x651ac41f
	worldsGraveHall         uint32 = 0x61b7ee6b
	worldsGraveRoom         uint32 = 0x7da1d578
	worldsGraveKeyToken     uint32 = 0x9737bf52
	worldsGraveConsoleToken uint32 = 0x9d0ad7e7
)

var worldsGraveSelection = DirectorSelection{ActivityHash: 0xdd37b126, ActivityType: directorActivityTypeStory}

// Exact scenario80d4c023+3c phase rows, independent of encounter quantities.
var worldsGravePhases = [...]string{
	"phase_wisdom", "phase_lowercitadel", "phase_strength", "phase_strength_b", "phase_strength_complete",
}

func worldsGraveLifetime(index int32) ActivityLifetimeState {
	life := initialActivityLifetimeState(ActivityLifetimePlaying)
	life.PhaseIndex = index
	if index >= 0 && int(index) < len(worldsGravePhases) {
		life.PhaseHash = authoredNameHash(worldsGravePhases[index])
	}
	life.MapBubble = 1
	if index == 1 {
		life.MapBubble = 5
	} else if index >= 2 {
		life.MapBubble = 11
	}
	return life
}

func worldsGraveDefinition() activityDefinition {
	spec := worldsGraveSpec()
	adapter := spec.adapter()
	// Original primary1585 activates the music and three mode-2 spatial
	// controllers together at Playing. Their native prerequisites own audible
	// eligibility; travel reports must not replace this captured activation age.
	// Landing3 follows at tick355, 25 ticks after this batch's tick330.
	adapter.StartupPresentation = &missionStartupPresentationPolicy{AfterPlayingTicks: 25,
		InitialCommands: []storySensorCommand{
			primarySequenceCommand(worldsGraveHelper, "seq_music_intro", 0),
			primarySequenceCommand(worldsGraveHelper, "seq_d_o1_s03", 0),
			primarySequenceCommand(worldsGraveHelper, "seq_d_o1_s031", 0),
			primarySequenceCommand(worldsGraveHelper, "seq_d_o1_s05", 0),
		},
		Commands: []storySensorCommand{primarySequenceCommand(worldsGraveHelper, "seq_d_o1_s01", 0)}}
	adapter.Startup = &destinationStartupDefinition{
		ObjectiveRegistry: worldsGraveMission, ObjectiveName: "phase_wisdom.pf_objective_goto._player_objective",
		Playable:         WorldLoadReference{Unknown00: 1, Index: 8, Hash: EmptyDefinitionHash},
		InitialPhaseHash: 0x55d13ca4, PlayablePhaseIndex: 0, PlayablePhaseHash: 0x55d13ca4,
	}
	return activityDefinition{
		RespawnRestriction: earthMoonRespawnRestriction("worlds-grave"),
		Checkpoints: spec.checkpointPolicy(worldsGraveSelection, map[string]checkpointEncounter{
			"circle": {Scene: checkpointScenePolicy{Index: 40, Registry: storyCommonRegistry, EntryPhaseIndex: 1}, Phases: []string{"kranox", "reach-grave"}},
			"grave":  {Scene: checkpointScenePolicy{Index: 88, Registry: storyCommonRegistry, EntryPhaseIndex: 2}, Phases: []string{"console", "defend"}},
		}, 4*time.Second, worldsGraveLifetime),
		Kind: "worlds-grave", Catalog: "worlds-grave", WorldCatalog: "moon_world", Destination: "moon",
		MissionLevel: 8, Adapter: adapter, StoryProtocol: true, Completes: true,
		PrimaryHostsPrivateAreas: true, PrimaryHostsPrivateGlobals: true, RewardItems: []uint16{},
		Global: ActivityGlobalDefinition{
			ActivityIndex: 173, ActivityIdentifier: "act_moon_m3_lowercitadel",
			BubbleCount: 15, DisabledBubbles: []int{0, 4}, InitialVariables: missionObjectiveVariables(),
			// Archer's Line and its default authored spawn are reconstructed
			// entry policy, not fields decoded from the phase/base initializer.
			InitialInsertion: 8, InitialSpawnHash: EmptyDefinitionHash,
			PrimaryChecksum: 0x5ebccaa0, WorldChecksum: 0x4776b394,
		},
	}
}

func worldsGraveSpec() authoredStrikeSpec {
	spec := authoredStrikeSpec{Catalog: "worlds-grave", Definition: game.WorldsGraveDefinition,
		ResultsPhaseIndex: 4, Initialize: worldsGraveInitial, Effects: worldsGraveEffects}
	for _, index := range []int32{1, 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14} {
		id := fmt.Sprintf("route-%d", index)
		switch index {
		case 5:
			id = "circle"
		case 11:
			id = "grave"
		case 13:
			id = "wisdom"
		}
		scene := authoredStrikeScene{ID: id, Index: index * 8, Bindings: []authoredStrikeBinding{
			{ID: "player", Registry: storyCommonRegistry, Name: "players[0]", Family: 12},
		}}
		for _, actor := range worldsGraveFixedActors {
			if actor.Map == index {
				scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: actor.ID, Registry: actor.Registry,
					Name: actor.Name, Family: 2, CombatantHash: actor.Combatant})
			}
		}
		if index == 13 {
			scene.Bindings = append(scene.Bindings,
				authoredStrikeBinding{ID: "wisdom-landing", Registry: worldsGraveHall, Name: "pt_spawn_landing", Family: 29},
				authoredStrikeBinding{ID: "wisdom-bridge", Registry: worldsGraveHall, Name: "pt_spawn_thrall", Family: 29})
			for _, id := range []string{"hall-landing", "hall-bridge"} {
				for _, group := range worldsGraveEncounters[id].Groups {
					scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: group.Name, Registry: worldsGraveHall, Name: group.Name, Family: 1})
				}
			}
		}
		if index == 5 {
			scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: "knight-near", Registry: worldsGraveMission, Name: "phase_lowercitadel.pf_obj_ultra_trigger._player_trigger", Family: 29})
			// The private Circle controller reports its source-qualified cb6
			// callback on the primary socket (native frame 1937). Kranox's
			// destruction remains a separate mission prerequisite.
			scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: "key", Registry: worldsGraveMission,
				Name: "phase_lowercitadel.pf_objective_loot._loot", Family: 35,
				ReportRole: 1, PickupToken: worldsGraveKeyToken})
		} else if index == 11 {
			scene.Bindings = append(scene.Bindings,
				authoredStrikeBinding{ID: "entry-thrall", Registry: worldsGraveRoom, Name: "pt_intro_thrall", Family: 29},
				authoredStrikeBinding{ID: "grave-objective", Registry: worldsGraveRoom, Name: "pt_obj", Family: 29},
				authoredStrikeBinding{ID: "strength-music", Registry: worldsGraveMission, Name: "phase_strength.pt_music_str_start", Family: 29},
				authoredStrikeBinding{ID: "defense-music", Registry: worldsGraveRoom, Name: "pt_bubble", Family: 29})
			scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: "console", Registry: worldsGraveMission,
				Name: "phase_strength_b.pf_obj_strength_interact_place._object", Family: 4,
				InteractionToken: worldsGraveConsoleToken})
			for _, name := range []string{"sq_m3_thrall_intro", "sq_m3_rear", "sq_m3_push_a_c", "sq_m3_push_b_a", "sq_m3_push_b_c"} {
				scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: name, Registry: worldsGraveRoom, Name: name, Family: 1})
			}
		}
		spec.Scenes = append(spec.Scenes, scene)
	}
	return spec
}

func worldsGraveLoot(enabled bool) storySensorCommand {
	return storySensorCommand{Role: 1, Registry: worldsGraveMission,
		Name: "phase_lowercitadel.pf_objective_loot._loot", Family: 35,
		State: LootSensorState{Enabled: enabled, Source: nullSensorReference()}}
}

func worldsGraveConsole(enabled bool) []storySensorCommand {
	object := initialFilteredInteraction(StorySensorKey{worldsGraveMission, 33, 30})
	object.Enabled = enabled
	return []storySensorCommand{
		{Role: 1, Registry: worldsGraveMission, Name: "phase_strength_b.pf_obj_strength_interact_place._object_filter",
			Family: 33, State: interactionTokenFilter(worldsGraveConsoleToken)},
		{Role: 1, Registry: worldsGraveMission, Name: "phase_strength_b.pf_obj_strength_interact_place._object",
			Family: 4, State: object},
	}
}

func worldsGraveInitial(scene packageSceneDefinition) ([]namedSensorInitialState, []storySensorCommand, error) {
	life := worldsGraveLifetime(0)
	life.MapBubble = scene.MapBubble
	registries := []uint32{storyCommonRegistry, worldsGraveMission, worldsGraveHelper, worldsGraveRoom, 0xe2388efa}
	if scene.Public == nil || !*scene.Public {
		registries = append(registries, worldsGraveCircle, worldsGraveHall)
	}
	annotations, commands, err := authoredStrikeBaseline(scene, authoredStrikeInitialPolicy{
		Registries: registries, Lifetime: life, EnableTriggers: true,
	})
	if err != nil {
		return nil, nil, err
	}
	// Allocate the source producer before any Circle fixed actor authority.
	// Its byte0/sentinel path emits a native report, not an inventory item.
	commands = append(commands, worldsGraveLoot(scene.MapBubble == 5))
	if scene.MapBubble == 11 && scene.StateIndex == 0 {
		commands = append(commands, worldsGraveConsole(false)...)
		for _, name := range worldsGraveGateNames {
			commands = append(commands, storySensorCommand{Role: 1, Registry: worldsGraveRoom,
				Name: name, Family: 4, State: ObjectInitialState{Enabled: true}})
		}
	}
	return annotations, commands, nil
}

var worldsGraveGateNames = []string{"o_m3_doors", "o_gate_rush", "o_gate_intro", "o_gate_selection", "o_gate_selection_b", "o_m3_console_cage"}

func worldsGraveEarnedGates(state map[string]any) []storySensorCommand {
	if state["scene"] != "grave" || state["keyEarned"] != true {
		return nil
	}
	// Doors and intro use the source DeviceGroup component. Passage target1
	// is explicit reconstruction and must be checked in native play.
	// Restore it after every cold scene admission; unrelated selection/rush
	// devices and the Basic console cage retain their constructor state. A
	// Family4 binding alone does not establish a component motion interface.
	var commands []storySensorCommand
	for _, name := range []string{"o_m3_doors", "o_gate_intro"} {
		commands = append(commands, storySensorCommand{Role: 1, Registry: worldsGraveRoom, Name: name, Family: 4,
			DeviceTargets: []DeviceChannelTarget{{Channel: objectDeviceMotionChannel, Target: 1}}})
	}
	return commands
}

type worldsGraveObjective struct {
	ID, Name string
	Phase    int32
	Map      int32
	Position [3]float32
}

var worldsGraveObjectives = []worldsGraveObjective{
	// Circle presentation uses the center of authored arena firing area54.
	// Console presentation uses its exact placed object; none is a landing.
	{"wisdom", "phase_wisdom.pf_objective_goto._player_objective", 0, 5, [3]float32{-0.3557, -75.3401, -57.5}},
	{"kranox", "phase_lowercitadel.pf_obj_ultra_trigger._player_objective", 1, 5, [3]float32{-0.3557, -75.3401, -57.5}},
	{"key", "phase_lowercitadel.pf_objective_loot._player_objective", 1, 5, [3]float32{-0.3557, -75.3401, -57.5}},
	{"grave", "phase_strength.pf_objective_goto._player_objective", 2, 11, [3]float32{282.70691, -9.376131, -61.493664}},
	{"console", "phase_strength_b.pf_obj_strength_interact._player_objective", 3, 11, [3]float32{282.70691, -9.376131, -61.493664}},
	{"defend", "phase_strength_b.pf_obj_strength_defend._player_objective", 3, 11, [3]float32{282.70691, -9.376131, -61.493664}},
}

func worldsGraveObjectiveCommands(id string) ([]storySensorCommand, error) {
	var selected *worldsGraveObjective
	for i := range worldsGraveObjectives {
		if worldsGraveObjectives[i].ID == id {
			selected = &worldsGraveObjectives[i]
		}
	}
	if selected == nil {
		return nil, fmt.Errorf("unknown World's Grave objective %s", id)
	}
	tokens := []uint32{}
	if id == "console" {
		tokens = append(tokens, worldsGraveConsoleToken)
	}
	commands := []storySensorCommand{
		{Role: 1, Registry: storyCommonRegistry, Name: "lifetime", Family: 16, State: worldsGraveLifetime(selected.Phase)},
		{Role: 1, Registry: storyCommonRegistry, Name: "players[0]", Family: 12, PlayerTokens: &tokens},
	}
	for _, objective := range worldsGraveObjectives {
		state := initialPlayerObjectiveState()
		if objective.ID == id {
			state.Phase = 3
			state.Waypoints = objectiveWaypoints(ObjectiveWaypoint{Kind: 1, Source: nullSensorReference(),
				MapBubble: selected.Map, Position: selected.Position, Target: nullSensorReference()})
		}
		commands = append(commands, storySensorCommand{Role: 1, Registry: worldsGraveMission, Name: objective.Name, Family: 32, State: state})
	}
	return commands, nil
}

func worldsGraveEffects(command game.Command, state map[string]any) ([]storySensorCommand, error) {
	if commands, handled := earthMoonPresentationCommands("worlds-grave", command); handled {
		return commands, nil
	}
	if command.Type == "objective.activate" {
		return worldsGraveObjectiveCommands(command.Objective)
	}
	if command.Type != "encounter.activate" {
		return nil, fmt.Errorf("unsupported World's Grave command %s", command.Type)
	}
	if strings.HasPrefix(command.Objective, "recover-actor/") {
		return worldsGraveRecoverActorCommands(strings.TrimPrefix(command.Objective, "recover-actor/"), state)
	}
	restoring := strings.HasPrefix(command.Objective, "restore-")
	id := strings.TrimPrefix(command.Objective, "restore-")
	if id == "entry" {
		id = "grave-entry"
	} else if id == "rear" {
		id = "defense-rear"
	}
	var commands []storySensorCommand
	if encounter, ok := worldsGraveEncounters[id]; ok {
		cleared, _ := state["clearedGroups"].(map[string]any)
		for _, group := range encounter.Groups {
			one := encounter
			one.Groups = []missionEncounterGroup{group}
			batch, err := missionEncounterCommands("worlds-grave", one, cleared[group.Name] == true)
			if err != nil {
				return nil, err
			}
			commands = append(commands, batch...)
		}
	}
	switch id {
	case "music/15", "music/31":
		mask := uint32(15)
		if id == "music/31" {
			mask = 31
		}
		return []storySensorCommand{primarySequenceCommand(worldsGraveHelper, "seq_strength_music", 0, mask)}, nil
	case "music/stop":
		// Own secondarye3a56cdd selects ending2f056c5d, native Stop20s
		// and the music-active State reset. No independent ending timer.
		return []storySensorCommand{stopSequenceCommand(worldsGraveHelper, "seq_strength_music")}, nil
	case "defense-1", "defense-2", "defense-3":
		if id == "defense-1" && !restoring {
			// Original S05@8485 re-arms this already enabled bubble trigger;
			// C12@8487 then precedes the same-age music mask31 update@8496.
			commands = append(commands, primarySensorCommand(worldsGraveRoom, "pt_bubble", 29, TriggerInitialState{Enabled: true}))
		}
		for _, squad := range []string{"sq_m3_thrall_a", "sq_m3_push_b_b"} {
			active := squad == "sq_m3_thrall_a" && id == "defense-1" || squad == "sq_m3_push_b_b" && id == "defense-3"
			batch, err := worldsGraveFixedCommands(11, squad, state, !active)
			if err != nil {
				return nil, err
			}
			commands = append(commands, batch...)
		}
		commands = append(commands, worldsGraveConsole(false)...)
		commands = append(commands, worldsGraveEarnedGates(state)...)
	case "kranox":
		commands = append(commands, worldsGraveLoot(true))
		for _, squad := range []string{"sq_arena", "sq_arena_minions"} {
			batch, err := worldsGraveFixedCommands(5, squad, state, false)
			if err != nil {
				return nil, err
			}
			commands = append(commands, batch...)
		}
	case "key-earned":
		commands = append(commands, worldsGraveLoot(false))
	case "grave-console", "console":
		commands = append(commands, worldsGraveEarnedGates(state)...)
		for _, squad := range []string{"sq_m3_guard_front", "sq_m3_guard_rear"} {
			batch, err := worldsGraveFixedCommands(11, squad, state, false)
			if err != nil {
				return nil, err
			}
			commands = append(commands, batch...)
		}
		commands = append(commands, worldsGraveConsole(true)...)
	case "cleanup", "checkpoint-reset":
		commands = append(commands, worldsGraveLoot(false))
		commands = append(commands, worldsGraveConsole(false)...)
		tokens := []uint32{}
		commands = append(commands, storySensorCommand{Role: 1, Registry: storyCommonRegistry, Name: "players[0]", Family: 12, PlayerTokens: &tokens})
		for _, encounterID := range []string{"grave-entry", "defense-rear", "defense-2", "defense-3"} {
			batch, err := missionEncounterCommands("worlds-grave", worldsGraveEncounters[encounterID], true)
			if err != nil {
				return nil, err
			}
			if id == "cleanup" {
				for i := range batch {
					batch[i].Restart = false
				}
			}
			commands = append(commands, batch...)
		}
		for _, squad := range []string{"sq_m3_thrall_a", "sq_m3_push_b_b"} {
			batch, err := worldsGraveFixedCommands(11, squad, state, true)
			if err != nil {
				return nil, err
			}
			commands = append(commands, batch...)
		}
	default:
		if _, ok := worldsGraveEncounters[id]; !ok {
			return nil, fmt.Errorf("unknown World's Grave encounter %s", command.Objective)
		}
	}
	if restoring {
		worldsGraveResumeCommands(commands)
	}
	return commands, nil
}

// Restore an already earned allocation through the shared published-baseline
// policy. Zero demand can own fixed actors; cleared/disabled authority opts out.
func worldsGraveResumeCommands(commands []storySensorCommand) {
	for i := range commands {
		command := &commands[i]
		switch state := command.State.(type) {
		case ActorSensorState:
			command.Restart = false
			command.ResumeAllocation = state.Enabled
		case SquadSensorState:
			command.Restart = false
			live := false
			if state.DesiredMemberCounts != nil {
				for _, count := range *state.DesiredMemberCounts {
					if count > 0 {
						live = true
					}
				}
			}
			for _, actor := range commands {
				if enabled, ok := actor.State.(ActorSensorState); ok && enabled.Enabled && actor.Registry == command.Registry && strings.HasPrefix(actor.Name, command.Name+"__") {
					live = true
				}
			}
			command.ResumeAllocation = live
		}
	}
}
