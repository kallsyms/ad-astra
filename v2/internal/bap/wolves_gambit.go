package bap

import (
	"context"
	"fmt"
	"math"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

const (
	wolvesMission uint32 = 0x38ad3280
	wolvesRuins   uint32 = 0xdf991594
	wolvesVault   uint32 = 0xf300fb1f
)

var wolvesGambitSelection = DirectorSelection{ActivityHash: 0xd5230014, ActivityType: directorActivityTypeStory}

// Literal8080073f rows at scenario80fe00cd+0xa40, stride8. Native flag
// bytes do not determine controller activation polarity.
var wolvesGambitPhases = [...]uint32{0x27fe80af, 0xcc2c9ff5, 0xe52d3f17, 0x08a0d105, 0xe3e7baf9}

func wolvesGambitLifetime(index int32) ActivityLifetimeState {
	life := initialActivityLifetimeState(ActivityLifetimePlaying)
	life.PhaseIndex = index
	if index >= 0 && int(index) < len(wolvesGambitPhases) {
		life.PhaseHash = wolvesGambitPhases[index]
	}
	life.MapBubble = 3
	return life
}

func wolvesGambitDefinition() activityDefinition {
	spec := wolvesGambitSpec()
	adapter := spec.adapter()
	adapter.Input = wolvesGambitPreloadInput(adapter.Input)
	adapter.Startup = &destinationStartupDefinition{
		ObjectiveRegistry: wolvesMission, ObjectiveName: "phase_baby_ruins.trough_trigger_volume_objective._player_objective",
		Playable:         WorldLoadReference{Unknown00: 1, Index: 24, Hash: 0x2ea8fb98},
		InitialPhaseHash: wolvesGambitPhases[0], PlayablePhaseIndex: 0, PlayablePhaseHash: wolvesGambitPhases[0],
	}
	d := activityDefinition{
		RespawnRestriction: &missionRespawnRestrictionPolicy{Evaluate: wolvesGambitRespawnRestriction},
		Kind:               "wolves-gambit", Catalog: "wolves-gambit", WorldCatalog: "venus_world", Destination: "venus",
		MissionLevel: 22, StoryProtocol: true, Completes: true, Mission: adapter,
		PrimaryHostsPrivateGlobals: true, PrimaryHostsPrivateAreas: true,
		Global: ActivityGlobalDefinition{
			ActivityIndex: 220, ActivityIdentifier: "quest_safari", BubbleCount: 29, DisabledBubbles: []int{14, 19},
			PrimaryChecksum: 0xc13ae922, WorldChecksum: 0xe24950ec,
			// Resident Headlands24/default is reconstructed from the retained
			// Venus source player binding. This is not historical220 admission.
			InitialInsertion: 24, InitialSpawnHash: 0x2ea8fb98, InitialVariables: missionObjectiveVariables(),
		},
	}
	d.Checkpoints = spec.checkpointPolicy(wolvesGambitSelection, map[string]checkpointEncounter{
		"ruins": {Scene: checkpointScenePolicy{Index: 16, Registry: storyCommonRegistry, EntryPhaseIndex: 1}, Phases: []string{"ruins-approach", "vault-approach"}},
		"vault": {Scene: checkpointScenePolicy{Index: 128, Registry: storyCommonRegistry, EntryPhaseIndex: 2}, Phases: []string{"vault-approach", "opening-approach", "opening", "oracle-approach", "oracles", "finale"}},
	}, 4*time.Second, wolvesGambitLifetime)
	return d
}

func wolvesGambitSpec() authoredStrikeSpec {
	spec := authoredStrikeSpec{Catalog: "wolves-gambit", Definition: game.WolvesGambitDefinition,
		ResultsPhaseIndex: 4, Initialize: wolvesGambitInitialize, Effects: wolvesGambitEffects,
		InitializeCore: initializeWolvesGambitColdCohorts,
		Schedule:       func(ctx context.Context, activity *activityInstance) { activity.scheduleWolvesGambitWindow(ctx) }}
	// One canonical table supplies admission, population and lifetime maps.
	for _, mapBubble := range []int32{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 20, 21, 22, 23, 24, 25, 26, 27, 28} {
		id := fmt.Sprintf("route-%d", mapBubble)
		switch mapBubble {
		case 3:
			id = "headlands"
		case 2:
			id = "ruins"
		case 16:
			id = "vault"
		}
		scene := authoredStrikeScene{ID: id, Index: mapBubble * 8,
			Bindings: []authoredStrikeBinding{{ID: "player", Registry: storyCommonRegistry, Name: "players[0]", Family: 12}}}
		for _, trigger := range wolvesGambitTriggers {
			if trigger.Current == scene.Index {
				scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: trigger.ID, Registry: wolvesMission, Name: trigger.Name, Family: 29})
			}
		}
		if mapBubble == 16 {
			seen := map[string]bool{}
			for _, encounter := range wolvesGambitEncounters {
				for _, group := range encounter.Groups {
					if !seen[group.Name] {
						seen[group.Name] = true
						scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: group.Name, Registry: wolvesVault, Name: group.Name, Family: 1})
					}
				}
			}
			for _, actor := range wolvesGambitActors {
				scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: actor.ID, Registry: wolvesVault, Name: actor.Name,
					Family: 2, CombatantHash: actor.Combatant})
			}
			for _, oracle := range wolvesGambitOracles {
				scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: oracle.ID, Registry: wolvesVault, Name: oracle.Name, Family: 4})
			}
		}
		spec.Scenes = append(spec.Scenes, scene)
	}
	spec.ActorCohorts = []authoredStrikeActorCohort{{ID: "captains", Scene: "vault", Actors: []string{"captain-left", "captain-right"}, RecoverCancelledCheckpoint: true}}
	return spec
}

func wolvesGambitCurrent(state map[string]any) int32 {
	for _, scene := range wolvesGambitSpec().Scenes {
		if scene.ID == state["scene"] {
			return scene.Index
		}
	}
	return -1
}

type wolvesGambitTriggerDefinition struct {
	ID, Name, Phase string
	Current         int32
}

var wolvesGambitTriggers = []wolvesGambitTriggerDefinition{
	{"ruins-arrival", "phase_baby_ruins.trough_trigger_volume_objective._player_trigger", "ruins-approach", 16},
	{"vault-arrival", "phase_raid_bridge.vault_trigger_volume_objective._player_trigger", "vault-approach", 128},
	{"oracle-arrival", "phase_raid_bridge.trough_trigger_volume_objective._player_trigger", "opening-approach", 128},
}

func wolvesGambitTrigger(trigger wolvesGambitTriggerDefinition, active bool) storySensorCommand {
	return storySensorCommand{Role: 1, Registry: wolvesMission, Name: trigger.Name, Family: 29, State: TriggerInitialState{Enabled: active}}
}

func wolvesGambitOracle(name string, active, restart bool) storySensorCommand {
	// A requested80800478 bound value excludes removed/missing entities. The
	// same generation must also report !HasLiveEntity; disappearance alone
	// never establishes destruction. Empty named-object tokens are not used.
	return storySensorCommand{Role: 1, Registry: wolvesVault, Name: name, Family: 4, Restart: restart,
		State: ObjectInitialState{Enabled: active, Arguments: []ObjectInitialArgument{{ReportBoundEntity: true}}}}
}

func wolvesGambitInitialize(scene packageSceneDefinition) ([]namedSensorInitialState, []storySensorCommand, error) {
	life := wolvesGambitLifetime(0)
	life.MapBubble = scene.MapBubble
	annotations, commands, err := authoredStrikeBaseline(scene, authoredStrikeInitialPolicy{
		Registries: []uint32{storyCommonRegistry, wolvesMission, wolvesRuins, wolvesVault}, Lifetime: life,
	})
	if err != nil {
		return nil, nil, err
	}
	if scene.MapBubble == 2 {
		commands = append(commands, wolvesGambitDoorConstructors()...)
	}
	if scene.MapBubble == 16 {
		for _, oracle := range wolvesGambitOracles {
			commands = append(commands, wolvesGambitOracle(oracle.Name, false, false))
		}
		// Intro uses its exact F1 candidate, not a simultaneously bound F2.
		for _, name := range []string{"sq_intro_cap__cell_1", "sq_cap_left__cell_1", "sq_cap_right__cell_1", "sq_spear_cap__cell_1"} {
			commands = append(commands, storySensorCommand{Role: 1, Registry: wolvesVault, Name: name, Family: 2, State: ActorSensorState{Enabled: false}})
		}
	}
	return annotations, commands, nil
}

var wolvesGambitRuinsDoors = []string{"door_a_object", "door_b_object", "nutblock_door_a_object", "nutblock_door_b_object"}

func wolvesGambitObjective(state map[string]any) ([]storySensorCommand, error) {
	phase, _ := state["phase"].(string)
	index, active := int32(1), "phase_baby_ruins.trough_trigger_volume_objective._player_objective"
	switch phase {
	case "vault-approach":
		index, active = 2, "phase_raid_bridge.vault_trigger_volume_objective._player_objective"
	case "opening-approach":
		index, active = 2, "phase_raid_bridge.trough_trigger_volume_objective._player_objective"
	case "opening":
		index, active = 2, "phase_raid_bridge.trough_trigger_volume_objective._player_objective"
	case "oracle-approach":
		index, active = 2, "phase_raid_bridge.trough_trigger_volume_objective._player_objective"
	case "oracles":
		// The controller's legacy name describes a captain, but its installed
		// 80fe7bad text row requests "Destroy the Oracles" and count mode1.
		index, active = 2, "phase_raid_bridge.kill_captain_generic_objective._player_objective"
	case "finale":
		index, active = 3, "phase_raid_bridge_boss.kill_all_generic_objective._player_objective"
	case "mission_complete", "postgame":
		index, active = 4, ""
	}
	current := wolvesGambitCurrent(state)
	if current == 24 && phase == "ruins-approach" {
		index = 0
	}
	life := wolvesGambitLifetime(index)
	if current >= 0 {
		life.MapBubble = current / 8
	}
	commands := []storySensorCommand{{Role: 1, Registry: storyCommonRegistry, Name: "lifetime", Family: 16, State: life}}
	for _, name := range []string{"phase_baby_ruins.trough_trigger_volume_objective._player_objective",
		"phase_raid_bridge.trough_trigger_volume_objective._player_objective", "phase_raid_bridge.kill_captain_generic_objective._player_objective",
		"phase_raid_bridge.vault_trigger_volume_objective._player_objective", "phase_raid_bridge_boss.kill_all_generic_objective._player_objective"} {
		value := initialPlayerObjectiveState()
		if name == active {
			value.Phase = 3
			if phase == "oracles" {
				dead, _ := state["oracleDead"].(map[string]any)
				var count int32
				for _, oracle := range wolvesGambitOracles {
					if dead[oracle.ID] == true {
						count++
					}
				}
				value.Completed = resourcePointer(count)
				value.Required = resourcePointer(int32(len(wolvesGambitOracles)))
			}
		}
		commands = append(commands, storySensorCommand{Role: 1, Registry: wolvesMission, Name: name, Family: 32, State: value})
	}
	return commands, nil
}

func wolvesGambitEffects(command game.Command, state map[string]any) ([]storySensorCommand, error) {
	if commands, handled, err := venusMarsPresentationCommands(0x38ad3280, command); handled {
		return commands, err
	}
	switch command.Type {
	case "objective.activate":
		return wolvesGambitObjective(state)
	case "encounter.activate":
		if command.Objective == "spear-restore" {
			if state["phase"] != "finale" || state["spearCleared"] == true || state["completed"] == true || wolvesGambitCurrent(state) != 128 {
				return nil, fmt.Errorf("unearned Wolves' Gambit Spear recovery")
			}
			batch, err := wolvesGambitFixedActor(wolvesGambitActors[2], true)
			for i := range batch {
				batch[i].Restart = true
			}
			return batch, err
		}
		switch command.Objective {
		case "music/intro", "music/intro-stop", "music/vault", "music/finale", "music/vault-stop":
			return wolvesGambitMusicCommands(command.Objective, state)
		}
		return wolvesGambitPopulationEffect(state, command.Objective)
	default:
		return nil, fmt.Errorf("unsupported Wolves' Gambit projection %s", command.Type)
	}
}

func (activity *activityInstance) scheduleWolvesGambitWindow(ctx context.Context) {
	if activity.game == nil {
		return
	}
	state := activity.game.Snapshot().State
	at, ok := state["oracleWindowDeadline"].(float64)
	if !ok || at <= 0 || at > 9007199254740991 || math.IsNaN(at) || math.IsInf(at, 0) || math.Trunc(at) != at ||
		state["phase"] != "oracles" || state["interrupted"] == true || state["completed"] == true {
		activity.scheduleMissionDeadline(ctx, nil, activity.scheduleWolvesGambitWindow)
		return
	}
	activity.scheduleMissionDeadline(ctx, &missionDeadline{At: int64(at), RequiredStreams: []int{0}, Event: game.Event{
		ID:   fmt.Sprintf("wolves/oracles/%v/%v/%v/%d", state["sceneEpoch"], state["observationEpoch"], state["oracleWindowRevision"], int64(at)),
		Type: "strike.oracle.window.elapsed", Data: map[string]any{"scene": state["scene"], "epoch": state["sceneEpoch"],
			"observationEpoch": state["observationEpoch"], "deadline": at, "revision": state["oracleWindowRevision"]},
	}}, activity.scheduleWolvesGambitWindow)
}

// The complete cue1 mask preserves both source volumes and the native playlist.
// Its finale choice is inferred policy, not an ordinal wave-bit interpretation.
func wolvesGambitMusicCommands(id string, state map[string]any) ([]storySensorCommand, error) {
	name := "music_cue1"
	switch id {
	case "music/intro-stop":
		return []storySensorCommand{stopSequenceCommand(wolvesMission, "music_intro")}, nil
	case "music/vault-stop":
		return []storySensorCommand{stopSequenceCommand(wolvesMission, name)}, nil
	}
	scene, _ := state["scene"].(string)
	if scene == "" && state["needsRestore"] == true {
		scene, _ = state["sceneToRestore"].(string)
	}
	if state["completed"] == true || state["interrupted"] == true {
		return nil, fmt.Errorf("unearned Wolves' Gambit music")
	}
	var arguments []uint32
	switch id {
	case "music/intro":
		if scene != "headlands" || state["musicIntroActive"] != true || state["musicMode"] != "intro" {
			return nil, fmt.Errorf("unearned Wolves' Gambit intro")
		}
		name = "music_intro"
	case "music/vault", "music/finale":
		mode := "vault"
		arguments = []uint32{3}
		if id == "music/finale" {
			mode, arguments = "finale", []uint32{7}
		}
		if scene != "vault" || state["ruinsReached"] != true || state["musicMode"] != mode ||
			mode == "finale" && state["oraclesCleared"] != true {
			return nil, fmt.Errorf("unearned Wolves' Gambit vault music")
		}
	default:
		return nil, fmt.Errorf("unknown Wolves' Gambit music %q", id)
	}
	return []storySensorCommand{primarySequenceCommand(wolvesMission, name, 0, arguments...)}, nil
}
