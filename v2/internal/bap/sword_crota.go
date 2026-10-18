package bap

import (
	"fmt"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

const (
	swordCrotaMission uint32 = 0xbd2ad5ae
	swordCrotaHelper  uint32 = 0x861cc3e2
	swordCrotaRoom    uint32 = 0x502ef696
	swordCrotaHenge   uint32 = 0xbb01bfea
	swordCrotaBanuk   uint32 = 0xeb3f498b
)

var swordCrotaSelection = DirectorSelection{ActivityHash: 0xdd37b121, ActivityType: directorActivityTypeStory}

// Exact scenario80d4c039+3c /8080073f rows. Encounter supply is separate.
var swordCrotaPhases = [...]uint32{0x507018a9, 0x8cdc2cbd, 0x2b7aea25, 0xb7f1acd9, 0xb60aad39, 0x5dd54bb0}

func swordCrotaLifetime(index int32) ActivityLifetimeState {
	life := initialActivityLifetimeState(ActivityLifetimePlaying)
	life.PhaseIndex = index
	if index >= 0 && int(index) < len(swordCrotaPhases) {
		life.PhaseHash = swordCrotaPhases[index]
	}
	life.MapBubble = 2
	if index >= 2 {
		life.MapBubble = 12
	}
	return life
}

func swordCrotaDefinition() activityDefinition {
	spec := swordCrotaSpec()
	adapter := spec.adapter()
	adapter.Startup = &destinationStartupDefinition{
		ObjectiveRegistry: swordCrotaMission,
		ObjectiveName:     "phase_m4_hellmouth_goto.pf_objective_hellmouth_goto._player_objective",
		Playable:          WorldLoadReference{Unknown00: 1, Index: 8, Hash: EmptyDefinitionHash},
		InitialPhaseHash:  swordCrotaPhases[0], PlayablePhaseIndex: 0, PlayablePhaseHash: swordCrotaPhases[0],
	}
	return activityDefinition{
		RespawnRestriction: earthMoonRespawnRestriction("sword-crota"),
		Checkpoints: spec.checkpointPolicy(swordCrotaSelection, map[string]checkpointEncounter{
			"gatehouse": {Scene: checkpointScenePolicy{Index: 96, Registry: storyCommonRegistry, EntryPhaseIndex: 2}, Phases: []string{"clear-gatehouse", "claim-sword", "princes"}},
		}, 4*time.Second, swordCrotaLifetime),
		Kind: "sword-crota", Catalog: "sword-crota", WorldCatalog: "moon_world", Destination: "moon",
		MissionLevel: 8, Mission: adapter, StoryProtocol: true, Completes: true,
		PrimaryHostsPrivateAreas: true, PrimaryHostsPrivateGlobals: true, RewardItems: []uint16{},
		Global: ActivityGlobalDefinition{
			ActivityIndex: 175, ActivityIdentifier: "act_moon_m4_uppercitadel",
			BubbleCount: 15, DisabledBubbles: []int{0, 4}, InitialVariables: missionObjectiveVariables(),
			// Ordinary Archer entry/default spawn is explicit reconstruction,
			// independent of another story's captured insertion or phase rows.
			InitialInsertion: 8, InitialSpawnHash: EmptyDefinitionHash,
			PrimaryChecksum: 0xaa6d440e, WorldChecksum: 0x4776b394,
		},
	}
}

func swordCrotaSpec() authoredStrikeSpec {
	spec := authoredStrikeSpec{Catalog: "sword-crota", Definition: game.SwordCrotaDefinition,
		ResultsPhaseIndex: 5, Initialize: swordCrotaInitial, Effects: swordCrotaEffects}
	for _, index := range []int32{1, 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14} {
		id := fmt.Sprintf("route-%d", index)
		if index == 2 {
			id = "hellmouth"
		} else if index == 12 {
			id = "gatehouse"
		}
		scene := authoredStrikeScene{ID: id, Index: index * 8, Bindings: []authoredStrikeBinding{
			{ID: "player", Registry: storyCommonRegistry, Name: "players[0]", Family: 12},
		}}
		if index == 2 {
			scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: "banuk", Role: 2, Catalog: "moon_world",
				Registry: swordCrotaHenge, Name: swordCrotaBanukSquad, Family: 1, QuestCombatantHash: swordCrotaBanuk})
		} else if index == 12 {
			scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: "sword", Registry: swordCrotaRoom,
				Name: "pf_sword_relic.o_sword", Family: 4})
			for _, actor := range swordCrotaFixedActors {
				scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: actor.ID, Registry: swordCrotaRoom,
					Name: actor.Name, Family: 2, CombatantHash: actor.Combatant})
			}
			for _, name := range []string{"sq_chainroom_wave0_melee3", "sq_chainroom_wave0_support2"} {
				scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: name, Registry: swordCrotaRoom, Name: name, Family: 1})
			}
		}
		spec.Scenes = append(spec.Scenes, scene)
	}
	spec.Carries = []authoredStrikeCarryBinding{{ID: "sword", Scene: "gatehouse", Registry: swordCrotaRoom,
		Object: "pf_sword_relic.o_sword", RecoveryOnly: true,
		Active: func(state map[string]any) bool { return state["introCleared"] == true && state["completed"] != true },
	}}
	return spec
}

func swordCrotaRelic(enabled bool) storySensorCommand {
	return storySensorCommand{Role: 1, Registry: swordCrotaRoom, Name: "pf_sword_relic.o_sword", Family: 4,
		State: ObjectInitialState{Enabled: enabled, Arguments: []ObjectInitialArgument{{ReportBoundEntity: true}}}}
}

var swordCrotaGateNames = []string{"o_door_dummy", "o_gate_lock01", "o_gate_lock02", "o_gate_lock03"}

func swordCrotaInitial(scene packageSceneDefinition) ([]namedSensorInitialState, []storySensorCommand, error) {
	life := swordCrotaLifetime(0)
	life.MapBubble = scene.MapBubble
	annotations, commands, err := authoredStrikeBaseline(scene, authoredStrikeInitialPolicy{
		Registries: []uint32{storyCommonRegistry, swordCrotaMission, swordCrotaHelper, swordCrotaRoom, 0x861cc3e2},
		Lifetime:   life, EnableTriggers: true,
	})
	if err != nil {
		return nil, nil, err
	}
	if scene.MapBubble == 12 && scene.StateIndex == 0 {
		commands = append(commands, swordCrotaRelic(false))
		for _, actor := range swordCrotaFixedActors {
			commands = append(commands, storySensorCommand{Role: 1, Registry: swordCrotaRoom, Name: actor.Name,
				Family: 2, State: ActorSensorState{Enabled: false}})
		}
		for _, name := range swordCrotaGateNames {
			commands = append(commands, storySensorCommand{Role: 1, Registry: swordCrotaRoom, Name: name,
				Family: 4, State: ObjectInitialState{Enabled: true}})
		}
	}
	return annotations, commands, nil
}

func swordCrotaEarnedGates(state map[string]any) []storySensorCommand {
	if state["scene"] != "gatehouse" || state["introCleared"] != true {
		return nil
	}
	// Only the door's component0 is DeviceGroup808028ef/808025e3.
	// Passage target1 and withdrawing its Basic lock props are reconstructed
	// earned policy; neither claims the props are physical collider bounds.
	commands := []storySensorCommand{{Role: 1, Registry: swordCrotaRoom, Name: "o_door_dummy", Family: 4,
		DeviceTargets: []DeviceChannelTarget{{Channel: objectDeviceMotionChannel, Target: 1}}}}
	for _, name := range swordCrotaGateNames[1:] {
		commands = append(commands, storySensorCommand{Role: 1, Registry: swordCrotaRoom, Name: name,
			Family: 4, State: ObjectInitialState{Enabled: false}})
	}
	return commands
}

type swordCrotaObjective struct {
	ID, Name string
	Phase    int32
}

var swordCrotaObjectives = []swordCrotaObjective{
	{"hellmouth", "phase_m4_hellmouth_goto.pf_objective_hellmouth_goto._player_objective", 0},
	{"banuk", "phase_m4_hellmouth.pf_objective_hellmouth_henge_kill._player_objective", 1},
	{"gatehouse", "phase_m4_uppercitadel_goto.pf_objective_uppercitadel_goto._player_objective", 2},
	{"clear", "phase_m4_uppercitadel.pf_objective_uppercitadel_clear._player_objective", 3},
	{"sword", "phase_m4_uppercitadel.pf_objective_uppercitadel_relic._player_objective", 3},
	{"princes", "phase_m4_uppercitadel_darkness.pf_objective_uppercitadel_kill._player_objective", 4},
}

func swordCrotaObjectiveCommands(id string, snapshot map[string]any) ([]storySensorCommand, error) {
	var selected *swordCrotaObjective
	for i := range swordCrotaObjectives {
		if swordCrotaObjectives[i].ID == id {
			selected = &swordCrotaObjectives[i]
		}
	}
	if selected == nil {
		return nil, fmt.Errorf("unknown Sword of Crota objective %s", id)
	}
	commands := []storySensorCommand{{Role: 1, Registry: storyCommonRegistry, Name: "lifetime", Family: 16,
		State: swordCrotaLifetime(selected.Phase)}}
	for _, objective := range swordCrotaObjectives {
		state := initialPlayerObjectiveState()
		if objective.ID == id {
			state.Phase = 3
			point := ObjectiveWaypoint{Kind: 8, Source: nullSensorReference(), MapBubble: 2,
				Target: SensorReference{swordCrotaHenge, 1, 53}}
			if selected.Phase >= 2 {
				// Exact authored relic position is presentation, not a landing.
				point = ObjectiveWaypoint{Kind: 1, Source: nullSensorReference(), MapBubble: 12,
					Position: [3]float32{-1.4000001, -76, -27}, Target: nullSensorReference()}
			}
			state.Waypoints = objectiveWaypoints(point)
			if id == "princes" {
				cleared, _ := snapshot["clearedActors"].(map[string]any)
				var count int32
				for _, name := range []string{"prince-1", "prince-2", "prince-3"} {
					if cleared[name] == true {
						count++
					}
				}
				state.Completed, state.Required = &count, resourcePointer(int32(3))
			}
		}
		commands = append(commands, storySensorCommand{Role: 1, Registry: swordCrotaMission,
			Name: objective.Name, Family: 32, State: state})
	}
	return commands, nil
}

func swordCrotaEffects(command game.Command, snapshot map[string]any) ([]storySensorCommand, error) {
	if commands, handled := earthMoonPresentationCommands("sword-crota", command); handled {
		return commands, nil
	}
	if command.Type == "objective.activate" {
		return swordCrotaObjectiveCommands(command.Objective, snapshot)
	}
	if command.Type != "encounter.activate" {
		return nil, fmt.Errorf("unsupported Sword of Crota command %s", command.Type)
	}
	var commands []storySensorCommand
	switch command.Objective {
	case "banuk", "banuk-cleared":
		return swordCrotaBanukCommands(command.Objective == "banuk-cleared")
	case "intro":
		for _, id := range []string{"overlook-knight", "wizard"} {
			batch, err := swordCrotaFixedCommands(id, snapshot, false)
			if err != nil {
				return nil, err
			}
			commands = append(commands, batch...)
		}
		batch, err := swordCrotaSupportCommands("intro", snapshot, false)
		if err != nil {
			return nil, err
		}
		commands = append(commands, batch...)
		commands = append(commands, swordCrotaRelic(false))
	case "sword", "princes":
		commands = append(commands, swordCrotaEarnedGates(snapshot)...)
		commands = append(commands, swordCrotaRelic(true))
		if command.Objective == "princes" {
			for _, id := range []string{"prince-1", "prince-2", "prince-3"} {
				batch, err := swordCrotaFixedCommands(id, snapshot, false)
				if err != nil {
					return nil, err
				}
				commands = append(commands, batch...)
			}
			batch, err := swordCrotaSupportCommands("princes", snapshot, false)
			if err != nil {
				return nil, err
			}
			commands = append(commands, batch...)
		}
	case "cleanup":
		commands = append(commands, swordCrotaRelic(false))
		for _, actor := range swordCrotaFixedActors {
			batch, err := swordCrotaFixedCommands(actor.ID, snapshot, true)
			if err != nil {
				return nil, err
			}
			commands = append(commands, batch...)
		}
		for _, stage := range []string{"intro", "princes"} {
			batch, err := swordCrotaSupportCommands(stage, snapshot, true)
			if err != nil {
				return nil, err
			}
			commands = append(commands, batch...)
		}
		commands = append(commands, swordCrotaEarnedGates(snapshot)...)
	default:
		return nil, fmt.Errorf("unknown Sword of Crota encounter %s", command.Objective)
	}
	return commands, nil
}
