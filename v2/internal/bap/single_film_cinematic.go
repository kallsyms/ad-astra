package bap

import (
	"fmt"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// singleFilmPostgame is the terminal lifetime phase used by installed one-movie
// activities. Hero's Return203 has an observed phase8 publication after film
// retirement and before return to Orbit. Other single-film dependencies and
// independent phase8 control remain unverified.
const singleFilmPostgame = ActivityLifetimePhase(8)

// singleFilmCinematic describes an installed activity whose whole mission is
// one declared F6 movie followed by a postgame lifetime. Only the film's
// identity, admission metadata and result timing differ between activities;
// see each declaring file for the provenance of its values.
type singleFilmCinematic struct {
	Catalog     string // activity kind and package catalog
	Destination string
	// Scene is the authored scene ID; Film names the movie in commands and
	// its retirement event "<RetiredPrefix>.movie.retired".
	Scene, Film, RetiredPrefix string
	Movie                      uint32 // movie registry
	SensorName                 string // F6 cinematic sensor
	Phase                      uint32 // film phase hash
	Entry                      int32  // admitted scene slice (initial insertion)
	FilmSlice                  int32  // scene slice that plays the movie
	MapBubble                  int32  // map bubble that owns the movie (state1)
	Result                     missionCinematicResultBoundary
	// LifetimeUnknown02, when set, overrides the published lifetime flag.
	LifetimeUnknown02 *bool
	Global            singleFilmGlobal
}

// singleFilmGlobal holds the admission identifiers of a single-film activity.
type singleFilmGlobal struct {
	ActivityIndex                  int16
	ActivityIdentifier             string
	BubbleCount                    int32
	PrimaryChecksum, WorldChecksum uint32
}

func (film singleFilmCinematic) retiredEvent() string {
	return film.RetiredPrefix + ".movie.retired"
}

func (film singleFilmCinematic) definition() activityDefinition {
	spec := authoredStrikeSpec{
		Catalog: film.Catalog, Definition: film.gameDefinition,
		Initialize: film.initial, Effects: film.effects,
		Scenes: []authoredStrikeScene{{ID: film.Scene, Index: film.Entry,
			Bindings: []authoredStrikeBinding{{ID: "player", Registry: storyCommonRegistry, Name: "players[0]", Family: 12}}}},
	}
	adapter := spec.adapter()
	adapter.CombatInput, adapter.PrepareResults = false, false
	adapter.Cinematics = []missionCinematicDefinition{{
		Name: film.Film, Registry: film.Movie, SensorName: film.SensorName,
		Scene:        WorldLoadReference{Unknown00: 1, Index: film.FilmSlice, Hash: EmptyDefinitionHash},
		RetiredEvent: film.retiredEvent(), PhaseIndex: 0, PhaseHash: film.Phase,
		Result: film.Result, LifetimeUnknown02: film.LifetimeUnknown02,
	}}
	return activityDefinition{
		Kind: film.Catalog, Catalog: film.Catalog, Destination: film.Destination,
		RespawnRestriction: unrestrictedRespawnPolicy(),
		StoryProtocol:      true, Mission: adapter,
		PrimaryHostsPrivateAreas: true, PrimaryHostsPrivateGlobals: true,
		Global: ActivityGlobalDefinition{
			ActivityIndex: film.Global.ActivityIndex, ActivityIdentifier: film.Global.ActivityIdentifier, BubbleCount: film.Global.BubbleCount,
			InitialLoad:      InitialActivityLoadCinematic,
			InitialInsertion: film.Entry, InitialSpawnHash: EmptyDefinitionHash,
			PrimaryChecksum: film.Global.PrimaryChecksum, WorldChecksum: film.Global.WorldChecksum, ResolverControl: 1,
			InitialVariables: []ActivityVariable{
				activityByteArray(activityVariableObjectiveType, [16]int8{}),
				activityByteArray(activityVariableObjectiveParameter, [16]int8{}),
				activityReal(activityVariableCompleteTimer, 0),
				activityReal(activityVariablePostgameTimer, 0),
			},
		},
	}
}

func (film singleFilmCinematic) lifetime(phase ActivityLifetimePhase) ActivityLifetimeState {
	life := initialActivityLifetimeState(phase)
	if film.LifetimeUnknown02 != nil {
		life.Unknown02 = *film.LifetimeUnknown02
	}
	life.PhaseIndex, life.PhaseHash, life.MapBubble = 0, film.Phase, film.MapBubble
	if phase == singleFilmPostgame {
		life.Unknown01 = 0
		life.PhaseIndex, life.PhaseHash, life.MapBubble = 1, EmptyDefinitionHash, -1
	}
	return life
}

func (film singleFilmCinematic) initial(scene packageSceneDefinition) ([]namedSensorInitialState, []storySensorCommand, error) {
	annotations, commands, err := authoredStrikeBaseline(scene, authoredStrikeInitialPolicy{
		Registries: []uint32{storyCommonRegistry}, Lifetime: film.lifetime(ActivityLifetimeInitial),
	})
	if err != nil {
		return nil, nil, err
	}
	if scene.MapBubble == film.MapBubble && scene.StateIndex == 1 {
		commands = append(commands, storySensorCommand{Role: 1, Registry: film.Movie,
			Name: film.SensorName, Family: 6,
			State: CinematicSensorState{Revision: cinematicInitialRevision, Source: nullSensorReference(), Team: -1}})
	}
	return annotations, commands, nil
}

func (film singleFilmCinematic) effects(command game.Command, state map[string]any) ([]storySensorCommand, error) {
	if command.Type != "objective.activate" || command.Objective != "postgame" {
		return nil, fmt.Errorf("unsupported %s cinematic effect %s/%s", film.Film, command.Type, command.Objective)
	}
	if state["filmRetired"] != true || state["scene"] != film.Scene || state["phase"] != "postgame" {
		return nil, fmt.Errorf("%s postgame requires its retired admitted film", film.Film)
	}
	return []storySensorCommand{{Role: 1, Registry: storyCommonRegistry, Name: "lifetime", Family: 16,
		State: film.lifetime(singleFilmPostgame)}}, nil
}

func (film singleFilmCinematic) gameDefinition() game.Definition {
	return game.Definition{
		Activity: film.Catalog,
		Commands: []game.CommandCapability{
			{Type: "cinematic.activate", Names: []string{film.Film}},
			{Type: "objective.activate", Names: []string{"postgame"}},
		},
		Source: game.AuthoredStrikeScript(fmt.Sprintf(`(function(ctx) {
    var common = AuthoredStrikeCommon;
    var scene = %q, film = %q;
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
            event.observationEpoch !== ctx.state.observationEpoch || event.id !== scene) return;
        common.enterScene(ctx.state, event.id);
        if (!ctx.state.filmRetired && ctx.state.phase === "movie")
            ctx.emit("cinematic.activate", {id:film});
        else if (ctx.state.filmRetired && ctx.state.phase === "postgame")
            ctx.emit("objective.activate", {id:"postgame"});
    });
    ctx.on(%q, function() {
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
})`, film.Scene, film.Film, film.retiredEvent())),
	}
}
