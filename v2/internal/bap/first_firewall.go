package bap

import (
	"fmt"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

const (
	firstFirewallMission uint32 = 0x869be095
	firstFirewallCore    uint32 = 0xc2348fd9
	firstFirewallBunker  uint32 = 0xbc9a36c7
	firstFirewallAudio   uint32 = 0x1a6154a3
)

var firstFirewallSelection = DirectorSelection{ActivityHash: 0x3bf1dac0, ActivityType: 0x6b5d0665}

var firstFirewallObjectives = [...]string{
	"phase_radium_main.sp_objective_goto._player_objective",
	"phase_radium_intro.sp_objective_goto_terminal._player_objective",
	"phase_radium_boss.sp_objective_kill._player_objective",
}

func firstFirewallLifetime(phase int32) ActivityLifetimeState {
	life := initialActivityLifetimeState(ActivityLifetimePlaying)
	life.PhaseIndex, life.MapBubble = phase, 17
	// Exact8080073f rows in scenario80cb8281, in source order.
	hashes := [...]uint32{0xaccaaf6b, 0xf541aaa2, 0x6cd33e5f}
	if phase >= 0 && int(phase) < len(hashes) {
		life.PhaseHash = hashes[phase]
	}
	if phase == 0 {
		life.MapBubble = 18
	}
	return life
}

func firstFirewallDefinition() activityDefinition {
	spec := firstFirewallSpec()
	adapter := spec.adapter()
	adapter.Startup = &destinationStartupDefinition{
		ObjectiveRegistry: firstFirewallMission, ObjectiveName: firstFirewallObjectives[0],
		Playable:         WorldLoadReference{Unknown00: 1, Index: 88, Hash: EmptyDefinitionHash},
		InitialPhaseHash: 0xaccaaf6b, PlayablePhaseIndex: 0, PlayablePhaseHash: 0xaccaaf6b,
	}
	return activityDefinition{
		Kind: "first-firewall", Catalog: "first-firewall", WorldCatalog: "patrol_world", Destination: "cosmodrome",
		Availability: &activityAvailability{Flag: 3407, From: time.Unix(1465290000, 0)},
		MissionLevel: 41, Adapter: adapter, StoryProtocol: true, Completes: true, RewardItems: []uint16{},
		PrimaryHostsPrivateAreas: true, PrimaryHostsPrivateGlobals: true,
		Global: ActivityGlobalDefinition{
			ActivityIndex: 260, ActivityIdentifier: "quest_radium", BubbleCount: 22,
			PrimaryChecksum: 0xc2c49547, WorldChecksum: 0xe354f1ea,
			// Forgotten Shore's ordinary insertion leads to the authored bunker
			// approach. Entry choice is reconstructed, not a decoded server script.
			InitialInsertion: 88, InitialSpawnHash: EmptyDefinitionHash,
			GameplayClockInitiallyPaused: true, InitialVariables: missionObjectiveVariables(),
		},
		RespawnRestriction: firstFirewallRespawnRestriction(),
		Checkpoints: spec.checkpointPolicy(firstFirewallSelection, map[string]checkpointEncounter{
			"vault": {Scene: checkpointScenePolicy{Index: 136, Registry: storyCommonRegistry, EntryPhaseIndex: 1},
				Phases: []string{"console", "waves", "boss"}},
		}, 4*time.Second, firstFirewallLifetime),
	}
}

// Qbeezy's original October2015 quest recording8UfpghccoRE at112–115s
// explicitly enters Seraphim Vault / Darkness Zone before the terminal. The
// four ordered formations and Kandorak are one enclosing vault encounter.
func firstFirewallRespawnRestriction() *missionRespawnRestrictionPolicy {
	return &missionRespawnRestrictionPolicy{Evaluate: func(view missionRespawnRestrictionContext) (int32, bool) {
		state := view.State
		if state["completed"] == true || view.SceneIndex != 136 {
			return -1, false
		}
		switch state["phase"] {
		case "console", "waves", "boss":
			return 136, true
		default:
			return -1, false
		}
	}}
}

func firstFirewallSpec() authoredStrikeSpec {
	spec := authoredStrikeSpec{Catalog: "first-firewall", Definition: game.FirstFirewallDefinition,
		ResultsPhaseIndex: 3, Initialize: firstFirewallInitialize, Effects: firstFirewallEffects}
	for _, wave := range game.FirstFirewallWaveCohorts() {
		for _, cohort := range wave {
			spec.ActorCohorts = append(spec.ActorCohorts, authoredStrikeActorCohort{
				ID: cohort.ID, Scene: "vault", Actors: cohort.Actors, RequireDisabledPeers: true, RecoverCancelledCheckpoint: true,
			})
		}
	}
	for bubble := int32(0); bubble < 22; bubble++ {
		id := fmt.Sprintf("route-%d", bubble)
		if bubble == 18 {
			id = "bunker"
		} else if bubble == 17 {
			id = "vault"
		}
		scene := authoredStrikeScene{ID: id, Index: bubble * 8, Bindings: []authoredStrikeBinding{
			{ID: "player", Registry: storyCommonRegistry, Name: "players[0]", Family: 12},
		}}
		if bubble == 18 {
			scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: "bunker", Registry: firstFirewallMission,
				Name: "phase_radium_main.sp_objective_goto._player_trigger", Family: 29})
		}
		if bubble == 17 {
			scene.Bindings = append(scene.Bindings,
				authoredStrikeBinding{ID: "console", Registry: firstFirewallMission,
					Name: "phase_radium_intro.sp_objective_goto_terminal._player_trigger", Family: 29},
				authoredStrikeBinding{ID: "kandorak", Registry: firstFirewallCore, Name: "sq_minions_e0__ai", Family: 2,
					CombatantHash: 0x17d9beff})
			for _, wave := range firstFirewallWaves {
				for _, group := range wave.Groups {
					scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: group.Name, Registry: firstFirewallCore,
						Name: group.Name + "__ai", Family: 2, CombatantHash: firstFirewallKnightCombatant(group.Name)})
				}
			}
		}
		spec.Scenes = append(spec.Scenes, scene)
	}
	return spec
}

func firstFirewallInitialize(scene packageSceneDefinition) ([]namedSensorInitialState, []storySensorCommand, error) {
	life := firstFirewallLifetime(0)
	life.MapBubble = scene.MapBubble
	annotations, commands, err := authoredStrikeBaseline(scene, authoredStrikeInitialPolicy{
		Registries: []uint32{storyCommonRegistry, firstFirewallMission, firstFirewallCore, firstFirewallBunker, firstFirewallAudio},
		Lifetime:   life, EnableTriggers: true,
	})
	if err != nil {
		return nil, nil, err
	}
	// Puzzle Knights and Kandorak use their authored placed actor authority.
	// Cold construction enables none; the encounter selects one formation and
	// keeps dynamic squad demand zero, avoiding a duplicate member allocation.
	for _, sensor := range scene.Sensors {
		if sensor.Key == fmt.Sprintf("%08x", firstFirewallCore) && sensor.Variant == 2 {
			commands = append(commands, storySensorCommand{Role: 1, Registry: firstFirewallCore,
				Name: sensor.Name, Family: 2, State: ActorSensorState{}})
		}
	}
	if scene.MapBubble == 18 || scene.MapBubble == 17 {
		registry, name := firstFirewallBunker, "o_door"
		if scene.MapBubble == 17 {
			registry, name = firstFirewallCore, "o_door_core"
		}
		state, err := (ObjectInitialState{Enabled: true}).withDeviceChannelTargets([]DeviceChannelTarget{
			{Channel: objectDeviceMotionChannel, Target: 1},
		})
		if err != nil {
			return nil, nil, err
		}
		commands = append(commands, storySensorCommand{Role: 1, Registry: registry, Name: name, Family: 4, State: state})
	}
	if scene.MapBubble == 17 {
		for _, name := range []string{"o_core_lights", "o_rasputin_controls"} {
			commands = append(commands, storySensorCommand{Role: 1, Registry: firstFirewallCore,
				Name: name, Family: 4, State: ObjectInitialState{Enabled: true}})
		}
	}
	return annotations, commands, nil
}

func firstFirewallEffects(command game.Command, state map[string]any) ([]storySensorCommand, error) {
	if command.Type == "encounter.activate" {
		switch command.Objective {
		case "music/rasputin":
			// All five source choices remain available to their authored local
			// volume/bubble predicates. These are not formation or wave numbers.
			// Choices8/16 intentionally reach null bank leaves in the core.
			return []storySensorCommand{primarySequenceCommand(firstFirewallAudio, "seq_music_rasputin", 0, 1|2|4|8|16)}, nil
		case "music/stop":
			// The secondary event owns its20-second Stop_E_O and State reset.
			return []storySensorCommand{stopSequenceCommand(firstFirewallAudio, "seq_music_rasputin")}, nil
		case "presentation/lights-restored":
			return []storySensorCommand{primarySequenceCommand(firstFirewallAudio, "seq_light_event_sound", 0)}, nil
		case "presentation/outro":
			// Both events in the installed common outro bank are empty. Retain
			// the authored dispatch without claiming an audible ending stinger.
			return []storySensorCommand{primarySequenceCommand(firstFirewallAudio, "seq_music_outro", 0)}, nil
		}
		return firstFirewallPopulation(command.Objective, state)
	}
	if command.Type != "objective.activate" {
		return nil, fmt.Errorf("unsupported Firewall command %s", command.Type)
	}
	phase := int32(-1)
	for index, id := range []string{"approach", "console", "defend"} {
		if command.Objective == id {
			phase = int32(index)
		}
	}
	if phase < 0 {
		return nil, fmt.Errorf("unknown Firewall objective %q", command.Objective)
	}
	commands := []storySensorCommand{{Role: 1, Registry: storyCommonRegistry, Name: "lifetime", Family: 16,
		State: firstFirewallLifetime(phase)}}
	for index, name := range firstFirewallObjectives {
		objective := initialPlayerObjectiveState()
		if int32(index) == phase {
			objective.Phase = 3
		}
		commands = append(commands, storySensorCommand{Role: 1, Registry: firstFirewallMission, Name: name, Family: 32, State: objective})
	}
	return commands, nil
}
