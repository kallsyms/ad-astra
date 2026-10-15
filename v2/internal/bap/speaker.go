package bap

import (
	"fmt"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

const (
	speakerCommon  uint32 = 0x4786c0e0
	speakerMovie   uint32 = 0x796b3b8c
	speakerPhase   uint32 = 0xb2b6296f
	speakerEntry   int32  = 8
	speakerSlice   int32  = 1
	speakerCatalog        = "speaker"
)

var speakerSelection = DirectorSelection{ActivityHash: 0xd8b2ad53, ActivityType: directorActivityTypeCinematic}

// The Speaker has its own installed cinematic_trv scenario and movie. Retail
// publishes the activity result before playback; the quest decision belongs
// to that whole result write rather than a fabricated Tower NPC action.
func speakerDefinition() activityDefinition {
	spec := authoredStrikeSpec{
		Catalog: speakerCatalog, Definition: speakerGameDefinition,
		Initialize: speakerInitial, Effects: speakerEffects,
		Scenes: []authoredStrikeScene{{ID: "entry", Index: speakerEntry,
			Bindings: []authoredStrikeBinding{{ID: "player", Registry: speakerCommon, Name: "players[0]", Family: 12}}}},
	}
	adapter := spec.adapter()
	adapter.CombatInput, adapter.PrepareResults = false, false
	adapter.Cinematics = []missionCinematicDefinition{{
		Name: "speaker", Registry: speakerMovie,
		SensorName:   "cine_108_spk_phase.cine_108_spk._cinematic",
		Scene:        WorldLoadReference{Unknown00: 1, Index: speakerSlice, Hash: EmptyDefinitionHash},
		RetiredEvent: "speaker.movie.retired", PhaseIndex: 0, PhaseHash: speakerPhase,
		Result:            missionCinematicResultBeforePlayback,
		LifetimeUnknown02: resourcePointer(false),
	}}
	return activityDefinition{
		Kind: speakerCatalog, Catalog: speakerCatalog, Destination: "cinematic_trv",
		StoryProtocol: true, Mission: adapter,
		PrimaryHostsPrivateAreas: true, PrimaryHostsPrivateGlobals: true,
		Global: ActivityGlobalDefinition{
			ActivityIndex: 164, ActivityIdentifier: "cine_speaker", BubbleCount: 4,
			InitialLoad:      InitialActivityLoadCinematic,
			InitialInsertion: speakerEntry, InitialSpawnHash: EmptyDefinitionHash,
			PrimaryChecksum: 0xa3198561, WorldChecksum: 0xd56dca6e, ResolverControl: 1,
			InitialVariables: []ActivityVariable{
				activityByteArray(activityVariableObjectiveType, [16]int8{}),
				activityByteArray(activityVariableObjectiveParameter, [16]int8{}),
				activityReal(activityVariableCompleteTimer, 0),
				activityReal(activityVariablePostgameTimer, 0),
			},
		},
	}
}

func speakerLifetime(phase ActivityLifetimePhase) ActivityLifetimeState {
	life := initialActivityLifetimeState(phase)
	life.Unknown02 = false
	life.PhaseIndex, life.PhaseHash, life.MapBubble = 0, speakerPhase, 0
	if phase == ActivityLifetimePhase(8) {
		life.Unknown01 = 0
		life.PhaseIndex, life.PhaseHash, life.MapBubble = 1, EmptyDefinitionHash, -1
	}
	return life
}

func speakerInitial(scene packageSceneDefinition) ([]namedSensorInitialState, []storySensorCommand, error) {
	annotations, commands, err := authoredStrikeBaseline(scene, authoredStrikeInitialPolicy{
		Registries: []uint32{speakerCommon}, Lifetime: speakerLifetime(ActivityLifetimeInitial),
	})
	if err != nil {
		return nil, nil, err
	}
	if scene.MapBubble == 0 && scene.StateIndex == 1 {
		commands = append(commands, storySensorCommand{Role: 1, Registry: speakerMovie,
			Name: "cine_108_spk_phase.cine_108_spk._cinematic", Family: 6,
			State: CinematicSensorState{Phase: CinematicIdle, Source: nullSensorReference(), Team: -1}})
	}
	return annotations, commands, nil
}

func speakerEffects(command game.Command, state map[string]any) ([]storySensorCommand, error) {
	if command.Type != "objective.activate" || command.Objective != "postgame" ||
		state["filmRetired"] != true || state["scene"] != "entry" || state["phase"] != "postgame" {
		return nil, fmt.Errorf("speaker postgame requires its retired admitted film")
	}
	return []storySensorCommand{{Role: 1, Registry: speakerCommon, Name: "lifetime", Family: 16,
		State: speakerLifetime(ActivityLifetimePhase(8))}}, nil
}

func speakerGameDefinition() game.Definition {
	return game.Definition{
		Activity: speakerCatalog,
		Commands: []game.CommandCapability{
			{Type: "cinematic.activate", Names: []string{"speaker"}},
			{Type: "objective.activate", Names: []string{"postgame"}},
		},
		Source: game.AuthoredStrikeScript(`(function(ctx) {
    var common = AuthoredStrikeCommon;
    ctx.on("activity.created", function() {
        common.initialize(ctx.state);
        ctx.state.phase = "loading";
        ctx.state.filmRetired = false;
    });
    ctx.on("activity.ready", function() {
        if (ctx.state.phase !== "loading" || ctx.state.filmRetired) return;
        ctx.state.phase = "movie";
    });
    ctx.on("strike.scene.ready", function(event) {
        if (event.epoch !== ctx.state.sceneEpoch ||
            event.observationEpoch !== ctx.state.observationEpoch || event.id !== "entry") return;
        common.enterScene(ctx.state, event.id);
        if (!ctx.state.filmRetired && ctx.state.phase === "movie")
            ctx.emit("cinematic.activate", {id:"speaker"});
        else if (ctx.state.filmRetired && ctx.state.phase === "postgame")
            ctx.emit("objective.activate", {id:"postgame"});
    });
    ctx.on("speaker.movie.retired", function() {
        if (ctx.state.phase !== "movie" || ctx.state.filmRetired) return;
        ctx.state.filmRetired = true;
        ctx.state.phase = "postgame";
        ctx.emit("objective.activate", {id:"postgame"});
    });
    ctx.on("strike.observation.restarted", function() {
        common.restartObservations(ctx.state);
    });
})`),
	}
}
