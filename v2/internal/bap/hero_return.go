package bap

import (
	"fmt"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

const (
	heroReturnCommon  uint32 = 0x4786c0e0
	heroReturnMovie   uint32 = 0x5c6751f4
	heroReturnPhase   uint32 = 0x721afe96
	heroReturnSlice   int32  = 17
	heroReturnCatalog        = "heroes-return"
	// Existing cinematic publication qualifies phase8 as the terminal lifetime.
	// Its use for this single-film dependency still requires native validation.
	heroReturnPostgame = ActivityLifetimePhase(8)
)

var heroReturnSelection = DirectorSelection{ActivityHash: 0x55173a82, ActivityType: directorActivityTypeCinematic}

// A Hero's Return is the installed cinematic requested after The Black Garden.
// Its category and departure admission belong to the shared activity registry.
// This adapter owns only its declared film and subsequent lifetime publication.
func heroReturnDefinition() activityDefinition {
	spec := authoredStrikeSpec{
		Catalog: heroReturnCatalog, Definition: heroReturnGameDefinition,
		Initialize: heroReturnInitial, Effects: heroReturnEffects,
		Scenes: []authoredStrikeScene{{ID: "end", Index: heroReturnSlice,
			Bindings: []authoredStrikeBinding{{ID: "player", Registry: heroReturnCommon, Name: "players[0]", Family: 12}}}},
	}
	adapter := spec.adapter()
	adapter.CombatInput, adapter.PrepareResults = false, false
	adapter.Cinematics = []missionCinematicDefinition{{
		Name: "end", Registry: heroReturnMovie,
		SensorName:   "cine_123a_end_phase.cine_123a_end._cinematic",
		Scene:        WorldLoadReference{Unknown00: 1, Index: heroReturnSlice, Hash: EmptyDefinitionHash},
		RetiredEvent: "heroes-return.movie.retired", PhaseIndex: 0, PhaseHash: heroReturnPhase,
		Result: missionCinematicResultAfterRetirement,
	}}
	return activityDefinition{
		Kind: heroReturnCatalog, Catalog: heroReturnCatalog, Destination: "cinematic_trv",
		StoryProtocol: true, Mission: adapter,
		PrimaryHostsPrivateAreas: true, PrimaryHostsPrivateGlobals: true,
		Global: ActivityGlobalDefinition{
			ActivityIndex: 203, ActivityIdentifier: "cine_end", BubbleCount: 4,
			InitialLoad: InitialActivityLoadCinematic,
			// Map2/state1 owns the only declared F6 movie. The default spawn,
			// and initial load protocol are reconstructed until native admission.
			// The single-film phase ordinal0 is literal in its source phase array.
			InitialInsertion: heroReturnSlice, InitialSpawnHash: EmptyDefinitionHash,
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

func heroReturnLifetime(phase ActivityLifetimePhase) ActivityLifetimeState {
	life := initialActivityLifetimeState(phase)
	life.PhaseIndex, life.PhaseHash, life.MapBubble = 0, heroReturnPhase, 2
	if phase == heroReturnPostgame {
		life.Unknown01 = 0
		life.PhaseIndex, life.PhaseHash, life.MapBubble = 1, EmptyDefinitionHash, -1
	}
	return life
}

func heroReturnInitial(scene packageSceneDefinition) ([]namedSensorInitialState, []storySensorCommand, error) {
	annotations, commands, err := authoredStrikeBaseline(scene, authoredStrikeInitialPolicy{
		Registries: []uint32{heroReturnCommon}, Lifetime: heroReturnLifetime(ActivityLifetimeInitial),
	})
	if err != nil {
		return nil, nil, err
	}
	if scene.MapBubble == 2 && scene.StateIndex == 1 {
		commands = append(commands, storySensorCommand{Role: 1, Registry: heroReturnMovie,
			Name: "cine_123a_end_phase.cine_123a_end._cinematic", Family: 6,
			State: CinematicSensorState{Phase: CinematicIdle, Source: nullSensorReference(), Team: -1}})
	}
	return annotations, commands, nil
}

func heroReturnEffects(command game.Command, state map[string]any) ([]storySensorCommand, error) {
	if command.Type != "objective.activate" || command.Objective != "postgame" {
		return nil, fmt.Errorf("unsupported end cinematic effect %s/%s", command.Type, command.Objective)
	}
	if state["filmRetired"] != true || state["scene"] != "end" || state["phase"] != "postgame" {
		return nil, fmt.Errorf("end postgame requires its retired admitted film")
	}
	return []storySensorCommand{{Role: 1, Registry: heroReturnCommon, Name: "lifetime", Family: 16,
		State: heroReturnLifetime(heroReturnPostgame)}}, nil
}

func heroReturnGameDefinition() game.Definition {
	return game.Definition{
		Activity: heroReturnCatalog,
		Commands: []game.CommandCapability{
			{Type: "cinematic.activate", Names: []string{"end"}},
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
        // Complete ordinary startup before asking the movie projector for its
        // Started-gated authority. Actual scene reconciliation follows below.
        ctx.state.phase = "movie";
    });
    ctx.on("strike.scene.ready", function(event) {
        if (event.epoch !== ctx.state.sceneEpoch ||
            event.observationEpoch !== ctx.state.observationEpoch || event.id !== "end") return;
        common.enterScene(ctx.state, event.id);
        if (!ctx.state.filmRetired && ctx.state.phase === "movie")
            ctx.emit("cinematic.activate", {id:"end"});
        else if (ctx.state.filmRetired && ctx.state.phase === "postgame")
            ctx.emit("objective.activate", {id:"postgame"});
    });
    ctx.on("heroes-return.movie.retired", function() {
        if (ctx.state.phase !== "movie" || ctx.state.filmRetired) return;
        ctx.state.filmRetired = true;
        ctx.state.phase = "postgame";
        ctx.emit("objective.activate", {id:"postgame"});
    });
    ctx.on("strike.observation.restarted", function() {
        common.restartObservations(ctx.state);
        // The shared movie bridge requalifies replacement ownership/readiness
        // and retains its exact committed movie, rather than starting it twice.
    });
})`),
	}
}
