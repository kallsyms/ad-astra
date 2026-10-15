package bap

import (
	"fmt"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

const (
	keyAwaitsCommon  uint32 = 0x4786c0e0
	keyAwaitsMovie   uint32 = 0x4af77754
	keyAwaitsPhase   uint32 = 0xdaa4094e
	keyAwaitsSlice   int32  = 1
	keyAwaitsCatalog        = "key-awaits"
	// Existing cinematic publication qualifies phase8 as the terminal lifetime.
	// Its use for this single-film dependency still requires native validation.
	keyAwaitsPostgame = ActivityLifetimePhase(8)
)

var keyAwaitsSelection = DirectorSelection{ActivityHash: 0xfcaa4806, ActivityType: directorActivityTypeCinematic}

// A Key Awaits is the installed cinematic requested after Eye of a Gate Lord.
// Its category and departure admission belong to the shared activity registry.
// This adapter owns only its declared film and subsequent lifetime publication.
func keyAwaitsDefinition() activityDefinition {
	spec := authoredStrikeSpec{
		Catalog: keyAwaitsCatalog, Definition: keyAwaitsGameDefinition,
		Initialize: keyAwaitsInitial, Effects: keyAwaitsEffects,
		Scenes: []authoredStrikeScene{{ID: "queen", Index: keyAwaitsSlice,
			Bindings: []authoredStrikeBinding{{ID: "player", Registry: keyAwaitsCommon, Name: "players[0]", Family: 12}}}},
	}
	adapter := spec.adapter()
	adapter.CombatInput, adapter.PrepareResults = false, false
	adapter.Cinematics = []missionCinematicDefinition{{
		Name: "queen", Registry: keyAwaitsMovie,
		SensorName:   "phase_cine.pf_117_que._cinematic",
		Scene:        WorldLoadReference{Unknown00: 1, Index: keyAwaitsSlice, Hash: EmptyDefinitionHash},
		RetiredEvent: "key-awaits.movie.retired", PhaseIndex: 0, PhaseHash: keyAwaitsPhase,
		Result: missionCinematicResultAfterRetirement,
	}}
	return activityDefinition{
		Kind: keyAwaitsCatalog, Catalog: keyAwaitsCatalog, Destination: "cinematic_queen",
		StoryProtocol: true, Mission: adapter,
		PrimaryHostsPrivateAreas: true, PrimaryHostsPrivateGlobals: true,
		Global: ActivityGlobalDefinition{
			ActivityIndex: 192, ActivityIdentifier: "act_cinematic_queen_102", BubbleCount: 3,
			InitialLoad: InitialActivityLoadCinematic,
			// Map0/state1 owns the only declared F6 movie. The default spawn,
			// initial load protocol and single-film phase ordinal are reconstructed
			// until normal native admission qualifies them.
			InitialInsertion: keyAwaitsSlice, InitialSpawnHash: EmptyDefinitionHash,
			PrimaryChecksum: 0xa3198561, WorldChecksum: 0x8a286828, ResolverControl: 1,
			InitialVariables: []ActivityVariable{
				activityByteArray(activityVariableObjectiveType, [16]int8{}),
				activityByteArray(activityVariableObjectiveParameter, [16]int8{}),
				activityReal(activityVariableCompleteTimer, 0),
				activityReal(activityVariablePostgameTimer, 0),
			},
		},
	}
}

func keyAwaitsLifetime(phase ActivityLifetimePhase) ActivityLifetimeState {
	life := initialActivityLifetimeState(phase)
	life.PhaseIndex, life.PhaseHash, life.MapBubble = 0, keyAwaitsPhase, 0
	if phase == keyAwaitsPostgame {
		life.Unknown01 = 0
		life.PhaseIndex, life.PhaseHash, life.MapBubble = 1, EmptyDefinitionHash, -1
	}
	return life
}

func keyAwaitsInitial(scene packageSceneDefinition) ([]namedSensorInitialState, []storySensorCommand, error) {
	annotations, commands, err := authoredStrikeBaseline(scene, authoredStrikeInitialPolicy{
		Registries: []uint32{keyAwaitsCommon}, Lifetime: keyAwaitsLifetime(ActivityLifetimeInitial),
	})
	if err != nil {
		return nil, nil, err
	}
	if scene.MapBubble == 0 && scene.StateIndex == 1 {
		commands = append(commands, storySensorCommand{Role: 1, Registry: keyAwaitsMovie,
			Name: "phase_cine.pf_117_que._cinematic", Family: 6,
			State: CinematicSensorState{Phase: CinematicIdle, Source: nullSensorReference(), Team: -1}})
	}
	return annotations, commands, nil
}

func keyAwaitsEffects(command game.Command, state map[string]any) ([]storySensorCommand, error) {
	if command.Type != "objective.activate" || command.Objective != "postgame" {
		return nil, fmt.Errorf("unsupported queen cinematic effect %s/%s", command.Type, command.Objective)
	}
	if state["filmRetired"] != true || state["scene"] != "queen" || state["phase"] != "postgame" {
		return nil, fmt.Errorf("queen postgame requires its retired admitted film")
	}
	return []storySensorCommand{{Role: 1, Registry: keyAwaitsCommon, Name: "lifetime", Family: 16,
		State: keyAwaitsLifetime(keyAwaitsPostgame)}}, nil
}

func keyAwaitsGameDefinition() game.Definition {
	return game.Definition{
		Activity: keyAwaitsCatalog,
		Commands: []game.CommandCapability{
			{Type: "cinematic.activate", Names: []string{"queen"}},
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
            event.observationEpoch !== ctx.state.observationEpoch || event.id !== "queen") return;
        common.enterScene(ctx.state, event.id);
        if (!ctx.state.filmRetired && ctx.state.phase === "movie")
            ctx.emit("cinematic.activate", {id:"queen"});
        else if (ctx.state.filmRetired && ctx.state.phase === "postgame")
            ctx.emit("objective.activate", {id:"postgame"});
    });
    ctx.on("key-awaits.movie.retired", function() {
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
