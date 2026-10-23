package bap

import (
	"context"
	"fmt"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

const (
	lastRitesMission uint32 = 0x6828d1a7
	lastRitesAbyss   uint32 = 0x23064a8e
	lastRitesDescent uint32 = 0x8962f2a4
	lastRitesBridge  uint32 = 0xb6cb0732
	lastRitesFuneral uint32 = 0x04c4619a
	lastRitesLens    uint32 = 0x7cfedd66
	lastRitesAudio   uint32 = 0x2879c98c
)

var lastRitesSelection = DirectorSelection{ActivityHash: 0x953d15fb, ActivityType: directorActivityTypeStory}

// Exact scenario8108e00b+3c /8080073f ordinals. The final hash and the
// serialized phase flags remain unnamed. These are not Director checkpoints.
var lastRitesPhases = [...]uint32{0xbb6bc843, 0x5f998f6f, 0x446007de, 0x81bdd35d, 0x66edf198, 0x22ada4cd}

func lastRitesLifetime(phase int32) ActivityLifetimeState {
	life := initialActivityLifetimeState(ActivityLifetimePlaying)
	life.PhaseIndex = phase
	if phase >= 0 && int(phase) < len(lastRitesPhases) {
		life.PhaseHash = lastRitesPhases[phase]
	}
	life.MapBubble = 0
	if phase > 0 {
		life.MapBubble = 4
	}
	return life
}

func lastRitesDefinition() activityDefinition {
	spec := lastRitesSpec()
	adapter := spec.adapter()
	adapter.Input = lastRitesInput(adapter.Input)
	project := adapter.Project
	adapter.Project = func(ctx context.Context, activity *activityInstance, command game.Command, state map[string]any) error {
		if err := project(ctx, activity, command, state); err != nil {
			return err
		}
		if command.Type == "encounter.activate" && command.Objective == "restore" &&
			state["scene"] == "abyss" && state["phase"] == "abyss" && state["abyssExited"] == true &&
			state["interrupted"] != true && state["completed"] != true {
			// The exit incident does not itself cross this disconnected slice.
			// Reuse the whole-write travel transaction used by Crota's End;
			// actual Lens admission remains a separate native observation.
			return activity.projectMissionLoad(ctx, command.ID,
				WorldLoadReference{Unknown00: 2, Index: 32, Hash: EmptyDefinitionHash})
		}
		return nil
	}
	adapter.Startup = &destinationStartupDefinition{
		ObjectiveRegistry: lastRitesMission, ObjectiveName: "goto_lens_objective._player_objective",
		Playable:         WorldLoadReference{Unknown00: 1, Index: 0, Hash: EmptyDefinitionHash},
		InitialPhaseHash: lastRitesPhases[0], PlayablePhaseIndex: 0, PlayablePhaseHash: lastRitesPhases[0],
	}
	return activityDefinition{
		Kind: "last-rites", Catalog: "last-rites", WorldCatalog: "crotas-end-world", Destination: "moon",
		MissionLevel: 33, Mission: adapter, StoryProtocol: true, Completes: true,
		PrimaryHostsPrivateAreas: true, PrimaryHostsPrivateGlobals: true,
		Global: ActivityGlobalDefinition{
			ActivityIndex: 265, ActivityIdentifier: "mission_souvenir", BubbleCount: 15,
			DisabledBubbles: []int{1, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14},
			PrimaryChecksum: 0xc79daac1, WorldChecksum: 0x8a286828,
			// Normal footage begins at the end of The Stills. Default map0
			// insertion and objective arrays are explicit reconstruction.
			InitialInsertion: 0, InitialSpawnHash: EmptyDefinitionHash,
			InitialVariables: append(missionObjectiveVariables(), ActivityVariable{
				Key: 0x0dfed454, Value: &ActivityVariableValue{Schema: activityVariableReal, Real: -4},
			}),
		},
		RespawnRestriction: lastRitesRespawnRestriction(),
		Checkpoints: spec.checkpointPolicy(lastRitesSelection, map[string]checkpointEncounter{
			"abyss": {Scene: checkpointScenePolicy{Index: 0, Registry: storyCommonRegistry, EntryPhaseIndex: 0}, Phases: []string{"abyss"}},
			"lens": {Scene: checkpointScenePolicy{Index: 32, Registry: storyCommonRegistry, EntryPhaseIndex: 1},
				Phases: []string{"key", "deposit", "bridge", "hallway", "funeral", "survive", "extract"}},
		}, 4*time.Second, lastRitesLifetime),
	}
}

// Retail t0xarbgTlNw at943–947s explicitly enters Oversoul Throne / Darkness
// Zone before the Tomb Husk. Ordinary Abyss death at894s has a short respawn;
// the Lens death at977–984s instead reaches Last Checkpoint. The bridge and
// funeral travel remain within this interval through Eris' owned extraction.
func lastRitesRespawnRestriction() *missionRespawnRestrictionPolicy {
	return &missionRespawnRestrictionPolicy{Evaluate: func(view missionRespawnRestrictionContext) (int32, bool) {
		state := view.State
		if state["completed"] == true || view.SceneIndex != 32 || state["lensEntered"] != true {
			return -1, false
		}
		switch state["phase"] {
		case "key", "deposit", "bridge", "hallway", "funeral", "survive", "extract":
			return 32, true
		default:
			return -1, false
		}
	}}
}

func lastRitesSpec() authoredStrikeSpec {
	spec := authoredStrikeSpec{Catalog: "last-rites", Definition: game.LastRitesDefinition,
		ResultsPhaseIndex: 5, Initialize: lastRitesInitial, Effects: lastRitesEffects, Schedule: lastRitesSchedule}
	for _, row := range []struct {
		id    string
		index int32
	}{{"abyss", 0}, {"descent", 16}, {"lens", 32}} {
		scene := authoredStrikeScene{ID: row.id, Index: row.index, Bindings: []authoredStrikeBinding{
			{ID: "player", Registry: storyCommonRegistry, Name: "players[0]", Family: 12},
		}}
		if row.id == "abyss" {
			scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: "abyss-exit", Registry: lastRitesMission,
				Name: "abyss_phase.exit_trigger", Family: 29})
		} else if row.id == "lens" {
			scene.Bindings = append(scene.Bindings, []authoredStrikeBinding{
				{ID: "husk", Registry: lastRitesMission, Name: "lens_bridge_phase.carry_hive.carry_object", Family: 4},
				{ID: "deposit", Registry: lastRitesMission, Name: "lens_bridge_phase.carry_hive.interact_object", Family: 4},
				{ID: "door-approach", Registry: lastRitesMission, Name: "lens_bridge_phase.door_trigger", Family: 29},
				{ID: "bridge-end", Registry: lastRitesMission, Name: "lens_bridge_phase.end_trigger", Family: 29},
				{ID: "hallway-end", Registry: lastRitesMission, Name: "lens_hallway_phase.end_trigger", Family: 29},
				// The sarcophagus interaction and Ghost objective share the
				// authored placement GUID. The observed Square reports the generic
				// interaction acknowledgement on this object, not F63 progress.
				{ID: "coffin-extract", Registry: lastRitesMission, Name: "lens_funeral_phase.sarcophagus_object", Family: 4},
				{ID: "coffin", Registry: lastRitesMission, Name: "lens_funeral_phase.crota_ghost_link", Family: 63},
			}...)
			for _, stage := range lastRitesStages {
				encounter := lastRitesEncounters[stage]
				for _, group := range encounter.Groups {
					scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: stage + ":" + group.Name,
						Registry: encounter.Registry, Name: group.Name, Family: 1})
				}
			}
		}
		spec.Scenes = append(spec.Scenes, scene)
	}
	spec.Carries = []authoredStrikeCarryBinding{{ID: "husk", Scene: "lens", Registry: lastRitesMission,
		Object: "lens_bridge_phase.carry_hive.carry_object", HolderFilter: "lens_bridge_phase.carry_hive.carry_holder_filter",
		Interaction: "lens_bridge_phase.carry_hive.interact_object", Active: func(state map[string]any) bool {
			return state["huskDelivered"] != true && (state["phase"] == "key" || state["phase"] == "deposit")
		},
	}}
	return spec
}

func lastRitesInitial(scene packageSceneDefinition) ([]namedSensorInitialState, []storySensorCommand, error) {
	life := lastRitesLifetime(0)
	life.MapBubble = scene.MapBubble
	annotations, commands, err := authoredStrikeBaseline(scene, authoredStrikeInitialPolicy{
		Registries: []uint32{storyCommonRegistry, lastRitesMission, lastRitesAbyss, lastRitesDescent, lastRitesBridge, lastRitesFuneral, lastRitesLens},
		Lifetime:   life,
	})
	if err != nil {
		return nil, nil, err
	}
	// Scene commands apply first-wins. The Husk carry setup must precede the
	// generic per-family defaults for the same Lens objects below.
	if scene.MapBubble == 4 {
		commands = append(commands, lastRitesHusk(false, false)...)
	}
	for _, controller := range scene.Sensors {
		key, err := controller.sensorKey()
		if err != nil {
			return nil, nil, err
		}
		var state missionSensorState
		switch controller.Variant {
		case 2:
			state = ActorSensorState{}
		case 4:
			state = ObjectInitialState{}
			if key == (StorySensorKey{lastRitesMission, 4, 34}) {
				state = initialIntrinsicInteraction(false)
			}
		case 22:
			state = DeviceControllerState{Channels: [3]DeviceControllerChannel{{Revision: 1}, {}, {}}}
		case 24:
			state = HolderSensorState{Filter: nullSensorReference()}
		case 28:
			state = PlayerMonitorState{Filter: nullSensorReference()}
		case 33:
			state = ObjectFilterState{}
		case 63:
			state = GhostLinkState{}
		}
		if state != nil {
			commands = append(commands, primarySensorCommand(key.Key, controller.Name, controller.Variant, state))
		}
	}
	presentation, err := ttkCampaignPresentationInitial("last-rites", scene)
	if err != nil {
		return nil, nil, err
	}
	commands = append(commands, presentation...)
	music, err := stoppedMusicInitialCommands(scene, lastRitesAudio, "souvenir_music")
	if err != nil {
		return nil, nil, err
	}
	commands = append(commands, music...)
	return annotations, commands, nil
}

func lastRitesHusk(active, delivered bool) []storySensorCommand {
	pickup := primarySensorCommand(lastRitesMission, "lens_bridge_phase.carry_hive.carry_object", 4,
		ObjectInitialState{Enabled: active && !delivered, Arguments: []ObjectInitialArgument{{ReportBoundEntity: true}}})
	pickup.Restart = delivered
	deposit := initialFilteredInteraction(StorySensorKey{lastRitesMission, 33, 40})
	deposit.Enabled = false
	deposit.Arguments[0].Filter.Field2 = 1
	return []storySensorCommand{
		pickup, primarySensorCommand(lastRitesMission, "lens_bridge_phase.carry_hive.interact_object", 4, deposit),
		primarySensorCommand(lastRitesMission, "lens_bridge_phase.carry_hive.carry_holder_filter", 33, ObjectFilterState{}),
		primarySensorCommand(lastRitesMission, "lens_bridge_phase.carry_hive.o_receptacle_start", 4, ObjectInitialState{Enabled: active || delivered}),
		primarySensorCommand(lastRitesMission, "lens_bridge_phase.carry_hive.o_receptacle_end", 4, ObjectInitialState{Enabled: active || delivered}),
	}
}

func lastRitesEffects(command game.Command, state map[string]any) ([]storySensorCommand, error) {
	if commands, handled, err := lastRitesMusic(command, state); handled {
		return commands, err
	}
	if commands, handled, err := ttkCampaignPresentation("last-rites", command, state); handled {
		// Repeating marker0 preserves age. Only the earned early checkpoint
		// replay publishes a separate native stop stage before starting again.
		if retryEpoch, ok := state["cloakRetryEpoch"].(float64); err == nil && ok &&
			command.Objective == "presentation/cloaking" && state["phase"] == "key" && retryEpoch == state["sceneEpoch"] {
			commands = append([]storySensorCommand{stopSequenceCommand(lastRitesAudio, "mnm_svr_010_050_sequence")}, commands...)
		}
		return commands, err
	}
	switch command.Type {
	case "objective.activate":
		return lastRitesObjective(command.Objective, state)
	case "encounter.activate":
		if command.Objective != "restore" && command.Objective != "finished" {
			return nil, fmt.Errorf("unknown Last Rites encounter %q", command.Objective)
		}
		return lastRitesRestore(state, command.Objective == "finished")
	default:
		return nil, fmt.Errorf("unsupported Last Rites effect %s/%s", command.Type, command.Objective)
	}
}

func lastRitesSceneIndex(state map[string]any) (int32, error) {
	switch state["scene"] {
	case "", "abyss":
		return 0, nil
	case "descent":
		return 16, nil
	case "lens":
		return 32, nil
	default:
		return 0, fmt.Errorf("last rites objective lacks a declared scene")
	}
}

func lastRitesObjective(id string, state map[string]any) ([]storySensorCommand, error) {
	var phase int32
	name := "goto_lens_objective._player_objective"
	switch id {
	case "abyss":
	case "husk":
		phase, name = 1, "lens_get_key_objective._player_objective"
	case "deposit", "bridge":
		phase, name = 1, "lens_summon_bridge_objective._player_objective"
	case "hallway":
		phase, name = 2, "lens_goto_funeral_objective._player_objective"
	case "coffin":
		phase, name = 3, "coffin_ghost_link_objective._player_objective"
	case "survive", "extract":
		phase, name = 4, "lens_bomb_phase.survive_taken_objective._player_objective"
	default:
		return nil, fmt.Errorf("unknown Last Rites objective %q", id)
	}
	index, err := lastRitesSceneIndex(state)
	if err != nil {
		return nil, err
	}
	scene, err := destinationPackageScene("last-rites", index)
	if err != nil {
		return nil, err
	}
	life := lastRitesLifetime(phase)
	life.MapBubble = scene.MapBubble
	commands := []storySensorCommand{primarySensorCommand(storyCommonRegistry, "lifetime", 16, life)}
	for _, controller := range scene.Sensors {
		if controller.Key != "6828d1a7" || controller.Variant != 32 {
			continue
		}
		objective := initialPlayerObjectiveState()
		if controller.Name == name {
			objective.Phase = 3
		}
		commands = append(commands, primarySensorCommand(lastRitesMission, controller.Name, 32, objective))
	}
	return commands, nil
}
