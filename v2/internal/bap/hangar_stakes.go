package bap

import (
	"fmt"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

const (
	hangarStakesCommon  uint32 = 0x4786c0e0
	hangarStakesMovie   uint32 = 0x0329a724
	hangarStakesPhase   uint32 = 0x6859bd82
	hangarStakesSlice   int32  = 17
	hangarStakesCatalog        = "hangar-stakes"
	// Existing cinematic publication qualifies phase8 as the terminal lifetime.
	// Its use for this single-film dependency still requires native validation.
	hangarStakesPostgame = ActivityLifetimePhase(8)
)

var hangarStakesSelection = DirectorSelection{ActivityHash: 0x0f0a84cb, ActivityType: directorActivityTypeHangarCinematic}

// Hangar Stakes is the installed cinematic requested after Cayde's Stash.
// Its category and departure admission belong to the shared activity registry.
// This adapter owns only its declared film and subsequent lifetime publication.
func hangarStakesDefinition() activityDefinition {
	spec := authoredStrikeSpec{
		Catalog: hangarStakesCatalog, Definition: hangarStakesGameDefinition,
		Initialize: hangarStakesInitial, Effects: hangarStakesEffects,
		Scenes: []authoredStrikeScene{{ID: "hangar", Index: hangarStakesSlice,
			Bindings: []authoredStrikeBinding{{ID: "player", Registry: hangarStakesCommon, Name: "players[0]", Family: 12}}}},
	}
	adapter := spec.adapter()
	adapter.CombatInput, adapter.PrepareResults = false, false
	adapter.Cinematics = []missionCinematicDefinition{{
		Name: "hangar", Registry: hangarStakesMovie,
		SensorName:   "cine_175_hng_phase.cine_175_hng._cinematic",
		Scene:        WorldLoadReference{Unknown00: 1, Index: hangarStakesSlice, Hash: EmptyDefinitionHash},
		RetiredEvent: "hangar.movie.retired", PhaseIndex: 0, PhaseHash: hangarStakesPhase,
	}}
	return activityDefinition{
		Kind: hangarStakesCatalog, Catalog: hangarStakesCatalog, Destination: "tower",
		StoryProtocol: true, Mission: adapter,
		PrimaryHostsPrivateAreas: true, PrimaryHostsPrivateGlobals: true,
		Global: ActivityGlobalDefinition{
			ActivityIndex: 226, ActivityIdentifier: "cine_hangar", BubbleCount: 4,
			InitialLoad: InitialActivityLoadCinematic,
			// Map2/state1 owns the only declared F6 movie. The default spawn,
			// initial load protocol and single-film phase ordinal are reconstructed
			// until normal native admission qualifies them. No City spawn is used.
			InitialInsertion: hangarStakesSlice, InitialSpawnHash: EmptyDefinitionHash,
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

func hangarStakesLifetime(phase ActivityLifetimePhase) ActivityLifetimeState {
	life := initialActivityLifetimeState(phase)
	life.PhaseIndex, life.PhaseHash, life.MapBubble = 0, hangarStakesPhase, 2
	if phase == hangarStakesPostgame {
		life.Unknown01 = 0
		life.PhaseIndex, life.PhaseHash, life.MapBubble = 1, EmptyDefinitionHash, -1
	}
	return life
}

func hangarStakesInitial(scene packageSceneDefinition) ([]namedSensorInitialState, []storySensorCommand, error) {
	annotations, commands, err := authoredStrikeBaseline(scene, authoredStrikeInitialPolicy{
		Registries: []uint32{hangarStakesCommon}, Lifetime: hangarStakesLifetime(ActivityLifetimeInitial),
	})
	if err != nil {
		return nil, nil, err
	}
	if scene.MapBubble == 2 && scene.StateIndex == 1 {
		commands = append(commands, storySensorCommand{Role: 1, Registry: hangarStakesMovie,
			Name: "cine_175_hng_phase.cine_175_hng._cinematic", Family: 6,
			State: CinematicSensorState{Phase: CinematicIdle, Source: nullSensorReference(), Team: -1}})
	}
	return annotations, commands, nil
}

func hangarStakesEffects(command game.Command, state map[string]any) ([]storySensorCommand, error) {
	if command.Type != "objective.activate" || command.Objective != "postgame" {
		return nil, fmt.Errorf("unsupported hangar cinematic effect %s/%s", command.Type, command.Objective)
	}
	if state["filmRetired"] != true || state["scene"] != "hangar" || state["phase"] != "postgame" {
		return nil, fmt.Errorf("hangar postgame requires its retired admitted film")
	}
	return []storySensorCommand{{Role: 1, Registry: hangarStakesCommon, Name: "lifetime", Family: 16,
		State: hangarStakesLifetime(hangarStakesPostgame)}}, nil
}

func hangarStakesGameDefinition() game.Definition {
	return game.Definition{
		Activity: hangarStakesCatalog,
		Commands: []game.CommandCapability{
			{Type: "cinematic.activate", Names: []string{"hangar"}},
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
            event.observationEpoch !== ctx.state.observationEpoch || event.id !== "hangar") return;
        common.enterScene(ctx.state, event.id);
        if (!ctx.state.filmRetired && ctx.state.phase === "movie")
            ctx.emit("cinematic.activate", {id:"hangar"});
        else if (ctx.state.filmRetired && ctx.state.phase === "postgame")
            ctx.emit("objective.activate", {id:"postgame"});
    });
    ctx.on("hangar.movie.retired", function() {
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
