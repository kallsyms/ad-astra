package bap

import (
	"fmt"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

const (
	prometheanCodeMission uint32 = 0xd60c346f
	prometheanCodeBunker  uint32 = 0x8c776dc2
	prometheanCodeMine    uint32 = 0x5e50029c
	prometheanCodeVault   uint32 = 0xd6312be4
	prometheanCodeAudio   uint32 = 0x0e629db4
)

var prometheanCodeSelection = DirectorSelection{ActivityHash: 0xfcc4b6bb, ActivityType: directorActivityTypeStory}

func prometheanCodeDefinition() activityDefinition {
	spec := prometheanCodeSpec()
	adapter := spec.adapter()
	adapter.Startup = &destinationStartupDefinition{
		ObjectiveRegistry: prometheanCodeMission, ObjectiveName: "goto_mind_a_phase.goto_mind_a._player_objective",
		Playable:         WorldLoadReference{Unknown00: 1, Index: 88, Hash: EmptyDefinitionHash},
		InitialPhaseHash: authoredNameHash("goto_mind_a_phase"), PlayablePhaseIndex: 0, PlayablePhaseHash: authoredNameHash("goto_mind_a_phase"),
	}
	return activityDefinition{
		Kind: "promethean-code", Catalog: "promethean-code", WorldCatalog: "patrol_world", Destination: "cosmodrome",
		MissionLevel: 32, Mission: adapter, StoryProtocol: true, Completes: true,
		PrimaryHostsPrivateAreas: true, PrimaryHostsPrivateGlobals: true,
		Global: ActivityGlobalDefinition{
			ActivityIndex: 274, ActivityIdentifier: "mission_turing", BubbleCount: 22,
			PrimaryChecksum: 0x5a09e677, WorldChecksum: 0xe354f1ea,
			// Retail starts in Forgotten Shore. Default insertion, phase ordinals,
			// objective arrays and timers are explicit reconstruction.
			InitialInsertion: 88, InitialSpawnHash: EmptyDefinitionHash,
			InitialVariables: append(missionObjectiveVariables(), ActivityVariable{
				Key: 0x0dfed454, Value: &ActivityVariableValue{Schema: activityVariableReal, Real: -4},
			}),
		},
		RespawnRestriction: prometheanCodeRespawnRestriction(),
		Checkpoints: spec.checkpointPolicy(prometheanCodeSelection, map[string]checkpointEncounter{
			"bunker": {Scene: checkpointScenePolicy{Index: 40, Registry: storyCommonRegistry, EntryPhaseIndex: 0}, Phases: []string{"bunker"}},
			"mine":   {Scene: checkpointScenePolicy{Index: 128, Registry: storyCommonRegistry, EntryPhaseIndex: 1}, Phases: []string{"entry", "hall", "depths", "codes"}},
		}, 4*time.Second, prometheanCodeLifetime),
	}
}

// Retail yxZb5YGSDJ8 has a fully visible plain shieldbar in Bunker RAS-2
// at190/220/290/330s. The Mine encounter shows a restriction skull through
// its final combat at400/530/640–665s, then a plain fading shieldbar during
// the earned final terminal at670s. Geographic subtitles alone are not used.
func prometheanCodeRespawnRestriction() *missionRespawnRestrictionPolicy {
	return &missionRespawnRestrictionPolicy{Evaluate: func(view missionRespawnRestrictionContext) (int32, bool) {
		state := view.State
		if state["completed"] == true || view.SceneIndex != 128 || state["bunkerCleared"] != true {
			return -1, false
		}
		switch state["phase"] {
		case "entry", "hall", "depths":
			return 128, true
		default:
			return -1, false
		}
	}}
}

func prometheanCodeSpec() authoredStrikeSpec {
	spec := authoredStrikeSpec{Catalog: "promethean-code", Definition: game.PrometheanCodeDefinition,
		ResultsPhaseIndex: 5, Initialize: prometheanCodeInitial, Effects: prometheanCodeEffects}
	for mapID := int32(0); mapID < 22; mapID++ {
		id := fmt.Sprintf("route-%d", mapID)
		if mapID == 5 {
			id = "bunker"
		} else if mapID == 16 {
			id = "mine"
		}
		scene := authoredStrikeScene{ID: id, Index: mapID * 8, Bindings: []authoredStrikeBinding{
			{ID: "player", Registry: storyCommonRegistry, Name: "players[0]", Family: 12},
		}}
		for _, encounter := range prometheanCodeEncounters {
			if encounter.MapBubble != mapID {
				continue
			}
			for _, group := range encounter.Groups {
				scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: group.Name,
					Registry: encounter.Registry, Name: group.Name, Family: 1})
			}
		}
		if mapID == 16 {
			scene.Bindings = append(scene.Bindings,
				authoredStrikeBinding{ID: "monitor", Registry: prometheanCodeMission, Name: "open_door_mind_a_phase.monitor_ghost_link", Family: 63},
				authoredStrikeBinding{ID: "codes", Registry: prometheanCodeMission, Name: "open_door_mind_a_phase.get_codes_ghost_link", Family: 63})
		}
		if mapID == 17 {
			for _, encounter := range prometheanCodeInboundEncounters {
				for _, group := range encounter.Groups {
					scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: group.Name,
						Registry: prometheanCodeVault, Name: group.Name, Family: 1})
				}
			}
			for _, name := range []string{"thrall_squad02_trigger", "thrall_squad03_trigger"} {
				scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: name, Registry: prometheanCodeVault, Name: name, Family: 29})
			}
		}
		if mapID == 5 {
			scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: "end_music_trigger", Registry: prometheanCodeBunker, Name: "end_music_trigger", Family: 29})
		}
		spec.Scenes = append(spec.Scenes, scene)
	}
	return spec
}

func prometheanCodeLifetime(phase int32) ActivityLifetimeState {
	life := initialActivityLifetimeState(ActivityLifetimePlaying)
	life.PhaseIndex = phase
	names := []string{"goto_mind_a_phase", "chase_echo_mind_a_phase", "chase_echo_checkpoint_mind_a_phase", "clear_taken_mind_a_phase", "open_door_mind_a_phase", "open_door_mind_a_phase"}
	if phase >= 0 && int(phase) < len(names) {
		life.PhaseHash = authoredNameHash(names[phase])
	}
	life.MapBubble = 16
	return life
}

func prometheanCodeInitial(scene packageSceneDefinition) ([]namedSensorInitialState, []storySensorCommand, error) {
	life := prometheanCodeLifetime(0)
	life.MapBubble = scene.MapBubble
	annotations, commands, err := authoredStrikeBaseline(scene, authoredStrikeInitialPolicy{
		Registries: []uint32{storyCommonRegistry, prometheanCodeMission, prometheanCodeBunker, prometheanCodeMine, prometheanCodeVault},
		Lifetime:   life,
	})
	if err != nil {
		return nil, nil, err
	}
	for _, controller := range scene.Sensors {
		if controller.Key != fmt.Sprintf("%08x", prometheanCodeMission) && controller.Key != fmt.Sprintf("%08x", prometheanCodeBunker) && controller.Key != fmt.Sprintf("%08x", prometheanCodeMine) {
			continue
		}
		var state missionSensorState
		switch controller.Variant {
		case 2:
			state = ActorSensorState{}
		case 4:
			state = ObjectInitialState{}
		case 22:
			state = DeviceControllerState{}
		case 63:
			state = GhostLinkState{}
		}
		if state != nil {
			key, err := controller.sensorKey()
			if err != nil {
				return nil, nil, err
			}
			commands = append(commands, storySensorCommand{Role: 1, Registry: key.Key, Name: controller.Name, Family: controller.Variant, State: state})
		}
	}
	presentation, err := ttkCampaignPresentationInitial("promethean-code", scene)
	if err != nil {
		return nil, nil, err
	}
	commands = append(commands, presentation...)
	music, err := stoppedMusicInitialCommands(scene, prometheanCodeAudio, "turing_music")
	if err != nil {
		return nil, nil, err
	}
	commands = append(commands, music...)
	return annotations, commands, nil
}

func prometheanCodeEffects(command game.Command, state map[string]any) ([]storySensorCommand, error) {
	if commands, handled, err := ttkCampaignPresentation("promethean-code", command, state); handled {
		return commands, err
	}
	switch command.Type {
	case "objective.activate":
		return prometheanCodeObjective(command.Objective, state)
	case "encounter.activate":
		if command.Objective == "music" {
			return prometheanCodeMusic(state)
		}
		return prometheanCodePopulation(command.Objective, state)
	default:
		return nil, fmt.Errorf("unsupported Promethean Code projection %s/%s", command.Type, command.Objective)
	}
}

func prometheanCodeSceneIndex(state map[string]any) (int32, error) {
	if state["scene"] == "bunker" {
		return 40, nil
	}
	if state["scene"] == "mine" {
		return 128, nil
	}
	for mapID := int32(0); mapID < 22; mapID++ {
		if state["scene"] == fmt.Sprintf("route-%d", mapID) && mapID != 5 && mapID != 16 {
			return mapID * 8, nil
		}
	}
	if state["scene"] == "" {
		return 88, nil // Initial activity.ready precedes ordinary scene admission.
	}
	return 0, fmt.Errorf("promethean objective lacks a declared admitted scene")
}

func prometheanCodeObjective(id string, state map[string]any) ([]storySensorCommand, error) {
	phase, name := int32(0), "goto_mind_a_phase.goto_mind_a._player_objective"
	switch id {
	case "approach", "bunker", "enter-mine":
	case "entry":
		phase, name = 1, "chase_echo_mind_a_phase.goto_checkpoint._player_objective"
	case "hall":
		phase, name = 2, "chase_echo_checkpoint_mind_a_phase.goto_door_charge._player_objective"
	case "depths":
		phase, name = 3, "clear_taken_mind_a_phase.clear_taken._player_objective"
	case "codes":
		phase, name = 4, "open_door_mind_a_phase.goto_door._player_objective"
	default:
		return nil, fmt.Errorf("unknown Promethean Code objective %q", id)
	}
	index, err := prometheanCodeSceneIndex(state)
	if err != nil {
		return nil, err
	}
	scene, err := destinationPackageScene("promethean-code", index)
	if err != nil {
		return nil, err
	}
	life := prometheanCodeLifetime(phase)
	life.MapBubble = index / 8
	commands := []storySensorCommand{{Role: 1, Registry: storyCommonRegistry, Name: "lifetime", Family: 16, State: life}}
	for _, controller := range scene.Sensors {
		if controller.Key != fmt.Sprintf("%08x", prometheanCodeMission) || controller.Variant != 32 {
			continue
		}
		objective := initialPlayerObjectiveState()
		if controller.Name == name {
			objective.Phase = 3
		}
		commands = append(commands, storySensorCommand{Role: 1, Registry: prometheanCodeMission, Name: controller.Name, Family: 32, State: objective})
	}
	return commands, nil
}
