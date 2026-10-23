package bap

import (
	"context"
	"fmt"
	"log/slog"
	"math"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

const (
	shadowCallMission     uint32 = 0x683d842a
	shadowCallSpire       uint32 = 0x45b25feb
	shadowCallPhase       uint32 = 0xb0057f53
	shadowCallGantrySpawn uint32 = 0x4fbe0667
	shadowCallObjective          = "helium_ball_main_phase.helium_main_ball_objective._player_objective"
)

var shadowCallSelection = DirectorSelection{ActivityHash: 0xdd6fb356, ActivityType: 2881466965}

func shadowCallLifetime(_ int32) ActivityLifetimeState {
	life := initialActivityLifetimeState(ActivityLifetimePlaying)
	life.PhaseIndex, life.PhaseHash, life.MapBubble = 0, shadowCallPhase, 1
	life.SpawnOverrideSlice, life.SpawnPointName = 8, shadowCallGantrySpawn
	return life
}

func shadowCallDefinition() activityDefinition {
	spec := shadowCallSpec()
	adapter := spec.adapter()
	adapter.Startup = &destinationStartupDefinition{
		ObjectiveRegistry: shadowCallMission, ObjectiveName: shadowCallObjective,
		Playable:         WorldLoadReference{Unknown00: 1, Index: 8, Hash: shadowCallGantrySpawn},
		InitialPhaseHash: shadowCallPhase, PlayablePhaseIndex: 0, PlayablePhaseHash: shadowCallPhase,
	}
	return activityDefinition{
		Kind: "shadow-call", Catalog: "shadow-call", WorldCatalog: "patrol_world", Destination: "cosmodrome",
		MissionLevel: 41, Mission: adapter, StoryProtocol: true, Completes: true, RewardItems: []uint16{},
		PrimaryHostsPrivateAreas: true, PrimaryHostsPrivateGlobals: true,
		Global: ActivityGlobalDefinition{ActivityIndex: 240, ActivityIdentifier: "quest_helium", BubbleCount: 22,
			PrimaryChecksum: 0xf3747356, WorldChecksum: 0xe354f1ea, InitialInsertion: 8, InitialSpawnHash: shadowCallGantrySpawn,
			GameplayClockInitiallyPaused: true, InitialVariables: missionObjectiveVariables()},
		RespawnRestriction: shadowCallRespawnRestriction(),
		Checkpoints: spec.checkpointPolicy(shadowCallSelection, map[string]checkpointEncounter{
			"spire": {Scene: checkpointScenePolicy{Index: 8, Registry: storyCommonRegistry, EntryPhaseIndex: 0, SpawnPointName: shadowCallGantrySpawn},
				Phases: []string{"ascent", "wizards", "failed"}},
		}, 4*time.Second, shadowCallLifetime),
	}
}

// The original October2015 quest recording shows Devil's Spire becoming a
// Darkness Zone as the timed ascent starts (l-tl-z7CO3A at575s). The chest and
// Wizards remain one timed attempt; expiry is its separate checkpoint failure.
func shadowCallRespawnRestriction() *missionRespawnRestrictionPolicy {
	return &missionRespawnRestrictionPolicy{Evaluate: func(view missionRespawnRestrictionContext) (int32, bool) {
		state := view.State
		deadline, validDeadline := state["deadline"].(float64)
		if state["completed"] == true || view.SceneIndex != 8 || !validDeadline ||
			deadline <= 0 || deadline > 9007199254740991 || math.IsNaN(deadline) || math.Trunc(deadline) != deadline {
			return -1, false
		}
		switch state["phase"] {
		case "ascent", "wizards":
			return 8, true
		default:
			return -1, false
		}
	}}
}

func shadowCallSpec() authoredStrikeSpec {
	scene := authoredStrikeScene{ID: "spire", Index: 8, Bindings: []authoredStrikeBinding{
		{ID: "player", Registry: storyCommonRegistry, Name: "players[0]", Family: 12},
		{ID: "floor00", Registry: shadowCallSpire, Name: "pt_floor00_start", Family: 29},
		{ID: "chest", Registry: shadowCallSpire, Name: "chest_object", Family: 4, Collectible: &authoredStrikeCollectible{
			Target: 0xb2033053, Position: [3]float32{-143.3568878, -512.9852905, 512.2797241}}},
	}}
	for _, group := range shadowCallGroups {
		binding := authoredStrikeBinding{ID: group.Name, Registry: shadowCallSpire, Name: group.Name, Family: 1}
		if group.Name == "sq_hive_major_wizard_boss" {
			binding.ID = "wizards"
			// Base AI interface80cc1ee1+4, inherited by80801333's empty name
			// override. Three instances use this same installed candidate category.
			binding.QuestCombatantHash = 0xf1f5294a
		}
		scene.Bindings = append(scene.Bindings, binding)
	}
	scenes := []authoredStrikeScene{scene}
	// The music owner is global. Positively admitted departures release it;
	// missing/foreign scene reports cannot manufacture a gameplay boundary.
	for bubble := int32(0); bubble < 22; bubble++ {
		if bubble == 1 {
			continue
		}
		scenes = append(scenes, authoredStrikeScene{ID: fmt.Sprintf("route-%d", bubble), Index: bubble * 8,
			Bindings: []authoredStrikeBinding{{ID: "player", Registry: storyCommonRegistry, Name: "players[0]", Family: 12}}})
	}
	return authoredStrikeSpec{Catalog: "shadow-call", Definition: game.ShadowCallDefinition, Scenes: scenes,
		ResultsPhaseIndex: 1, Initialize: shadowCallInitialize, Effects: shadowCallEffects,
		Schedule: func(ctx context.Context, a *activityInstance) { a.scheduleShadowCall(ctx) },
	}
}

func shadowCallInitialize(scene packageSceneDefinition) ([]namedSensorInitialState, []storySensorCommand, error) {
	life := shadowCallLifetime(0)
	life.MapBubble = scene.MapBubble
	if scene.MapBubble != 1 {
		life.SpawnOverrideSlice = -1
		life.SpawnPointName = EmptyDefinitionHash
	}
	annotations, commands, err := authoredStrikeBaseline(scene, authoredStrikeInitialPolicy{
		Registries: []uint32{storyCommonRegistry, shadowCallMission, shadowCallSpire, 0xbe7daf71}, Lifetime: life, EnableTriggers: true,
	})
	if err != nil {
		return nil, nil, err
	}
	music, err := stoppedMusicInitialCommands(scene, shadowCallMission, "music")
	if err != nil {
		return nil, nil, err
	}
	commands = append(commands, music...)
	if scene.MapBubble == 1 {
		commands = append(commands,
			storySensorCommand{Role: 1, Registry: shadowCallSpire, Name: "sq_hive_major_wizard_boss__cell_1", Family: 2, State: ActorSensorState{}},
			storySensorCommand{Role: 1, Registry: shadowCallSpire, Name: "chest_object", Family: 4, State: ObjectInitialState{Enabled: true}},
			storySensorCommand{Role: 1, Registry: shadowCallSpire, Name: "o_spawn0", Family: 4, State: ObjectInitialState{Enabled: true}})
		// Installed gantry device; the ascent begins at this bridge, bypassing the
		// campaign lift and Ghost scan which belong to Cayde's Stash.
		gantry, e := (ObjectInitialState{Enabled: true}).withDeviceChannelTargets([]DeviceChannelTarget{{Channel: objectDeviceMotionChannel, Target: 1}})
		if e != nil {
			return nil, nil, e
		}
		commands = append(commands, storySensorCommand{Role: 1, Registry: shadowCallMission, Name: "helium_ball_main_phase.o_gantry_arm", Family: 4, State: gantry})
	}
	return annotations, commands, nil
}

func shadowCallEffects(command game.Command, state map[string]any) ([]storySensorCommand, error) {
	if command.Type == "encounter.activate" {
		mask, music := uint32(0), true
		switch command.Objective {
		case "music/0":
		case "music/1":
			mask = 1
		case "music/2":
			mask = 2
		case "music/4":
			mask = 4
		default:
			music = false
		}
		if music {
			selection, err := primaryMusicCommand(shadowCallMission, "music", mask)
			if err != nil {
				return nil, err
			}
			return []storySensorCommand{selection}, nil
		}
	}
	if state["scene"] != "spire" {
		return nil, nil
	}
	if command.Type == "encounter.activate" {
		return shadowCallPopulation(state, command.Objective == "finished")
	}
	if command.Type != "objective.activate" {
		return nil, fmt.Errorf("unknown Shadow Call projection %s", command.Type)
	}
	objective := initialPlayerObjectiveState()
	deadline := int64(0)
	if command.Objective == "race" {
		at, ok := state["deadline"].(float64)
		if !ok || at <= 0 || at > 9007199254740991 || math.Trunc(at) != at {
			return nil, fmt.Errorf("missing Shadow Call deadline")
		}
		deadline = int64(at)
		ticks := int32(game.ShadowCallDuration / sensorClockTick)
		objective.Phase = 3
		objective.ShowTimer = resourcePointer(true)
		objective.Timer = &ActivityTimerState{Running: true, MaxElapsedTicks: ticks, RemainingTicks: ticks, Rate: 1}
	}
	return []storySensorCommand{
		{Role: 1, Registry: storyCommonRegistry, Name: "lifetime", Family: 16, State: shadowCallLifetime(0)},
		{Role: 1, Registry: shadowCallMission, Name: shadowCallObjective, Family: 32, State: objective, ObjectiveTimerDeadlineUnixMilli: deadline},
	}, nil
}

func (a *activityInstance) scheduleShadowCall(ctx context.Context) {
	if a.game == nil {
		return
	}
	state := a.game.Snapshot().State
	if state["completed"] == true || state["scene"] != "spire" {
		a.scheduleMissionDeadline(ctx, nil, a.scheduleShadowCall)
		return
	}
	if state["phase"] == "failed" {
		a.scheduleMissionDeadline(ctx, nil, a.scheduleShadowCall)
		identity := fmt.Sprintf("shadow-timeout/%v", state["deadline"])
		if err := a.armMissionCheckpoint(ctx, a.sockets[0], identity); err != nil {
			slog.Warn("Shadow Call timeout recovery", "instance_id", a.id, "error", err)
		}
		if a.checkpoint.state == nil || a.checkpoint.state.deathID != identity {
			// A temporarily unavailable admission/publication must not leave an
			// expired race permanently stranded. Retry its same durable failure.
			a.scheduleMissionDeadline(ctx, &missionDeadline{At: time.Now().Add(time.Second).UnixMilli(), RequiredStreams: []int{0}, Event: game.Event{
				ID: identity + "/recovery", Type: "strike.shadow.elapsed", Data: map[string]any{"deadline": state["deadline"]},
			}}, a.scheduleShadowCall)
		}
		return
	}
	if state["phase"] == "waiting" {
		if a.checkpoint.pending != nil || a.checkpoint.state != nil && a.checkpoint.state.step < 7 {
			// Retry is persisted after the fresh player admission, while the
			// client's reset may still be finishing. A wakeup with no script
			// handler lets the scheduler recheck that owned lifecycle without
			// spending part of the new four minutes behind a loading screen.
			a.scheduleMissionDeadline(ctx, &missionDeadline{At: time.Now().Add(time.Second).UnixMilli(), RequiredStreams: []int{0}, Event: game.Event{
				ID: fmt.Sprintf("shadow-wait/%v/%v", state["sceneEpoch"], state["observationEpoch"]), Type: "strike.shadow.wait",
			}}, a.scheduleShadowCall)
			return
		}
		a.scheduleMissionDeadline(ctx, &missionDeadline{At: time.Now().UnixMilli(), RequiredStreams: []int{0}, Event: game.Event{
			ID: fmt.Sprintf("shadow-start/%v/%v", state["sceneEpoch"], state["observationEpoch"]), Type: "strike.shadow.start",
		}}, a.scheduleShadowCall)
		return
	}
	deadline, ok := state["deadline"].(float64)
	if !ok || deadline <= 0 || deadline > 9007199254740991 || math.IsNaN(deadline) || math.Trunc(deadline) != deadline {
		a.scheduleMissionDeadline(ctx, nil, a.scheduleShadowCall)
		return
	}
	a.scheduleMissionDeadline(ctx, &missionDeadline{At: int64(deadline), RequiredStreams: []int{0}, Event: game.Event{
		ID: fmt.Sprintf("shadow-deadline/%d", int64(deadline)), Type: "strike.shadow.elapsed", Data: map[string]any{"deadline": deadline},
	}}, a.scheduleShadowCall)
}
