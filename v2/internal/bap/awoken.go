package bap

import (
	"fmt"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

const (
	awokenMovie       uint32 = 0x4af77757
	awokenFirstPhase  uint32 = 0x4b52a9be
	awokenSecondPhase uint32 = 0x4b52a9bd
	awokenFirstSlice  int32  = 17
	awokenSecondSlice int32  = 1
	awokenCatalog            = "awoken"
)

var awokenSelection = DirectorSelection{ActivityHash: 0x9a7acc78, ActivityType: directorActivityTypeCinematic}

// The first Queen audience is a separate installed activity from A Key Awaits.
// Its two declared films run in package phase order. Only the second owned
// retirement releases the activity result and its original quest decision.
func awokenDefinition() activityDefinition {
	spec := authoredStrikeSpec{
		Catalog: awokenCatalog, Definition: awokenGameDefinition,
		Initialize: awokenInitial, Effects: awokenEffects,
		Scenes: []authoredStrikeScene{{ID: "first", Index: awokenFirstSlice,
			Bindings: []authoredStrikeBinding{{ID: "player", Registry: storyCommonRegistry, Name: "players[0]", Family: 12}}}},
	}
	adapter := spec.adapter()
	adapter.CombatInput, adapter.PrepareResults = false, false
	adapter.Cinematics = []missionCinematicDefinition{
		{Name: "first", Registry: awokenMovie, SensorName: "phase_cine_1.pf_115_rfr._cinematic",
			Scene:        WorldLoadReference{Unknown00: 1, Index: awokenFirstSlice, Hash: EmptyDefinitionHash},
			RetiredEvent: "awoken.first.retired", PhaseIndex: 0, PhaseHash: awokenFirstPhase},
		{Name: "second", Registry: awokenMovie, SensorName: "phase_cine_2.pf_116_cro._cinematic",
			Scene:        WorldLoadReference{Unknown00: 1, Index: awokenSecondSlice, Hash: EmptyDefinitionHash},
			RetiredEvent: "awoken.second.retired", PhaseIndex: 1, PhaseHash: awokenSecondPhase,
			Result: missionCinematicResultAfterRetirement},
	}
	return activityDefinition{
		Kind: awokenCatalog, Catalog: awokenCatalog, Destination: "cinematic_queen",
		StoryProtocol: true, Mission: adapter,
		RespawnRestriction:       unrestrictedRespawnPolicy(),
		PrimaryHostsPrivateAreas: true, PrimaryHostsPrivateGlobals: true,
		Global: ActivityGlobalDefinition{
			ActivityIndex: 183, ActivityIdentifier: "act_cinematic_queen_101", BubbleCount: 3,
			InitialLoad: InitialActivityLoadCinematic,
			// Initial admission/spawn are reconstructed from the first declared
			// film scene; no retained native S01 for node183 qualifies them yet.
			InitialInsertion: awokenFirstSlice, InitialSpawnHash: EmptyDefinitionHash,
			PrimaryChecksum: 0x14cda256, WorldChecksum: 0x8a286828, ResolverControl: 1,
			InitialVariables: []ActivityVariable{
				activityByteArray(activityVariableObjectiveType, [16]int8{}),
				activityByteArray(activityVariableObjectiveParameter, [16]int8{}),
				activityReal(activityVariableCompleteTimer, 0),
				activityReal(activityVariablePostgameTimer, 0),
			},
		},
	}
}

func awokenLifetime(phase ActivityLifetimePhase) ActivityLifetimeState {
	life := initialActivityLifetimeState(phase)
	life.PhaseIndex, life.PhaseHash, life.MapBubble = 0, awokenFirstPhase, 2
	if phase == ActivityLifetimePhase(8) {
		life.Unknown01 = 0
		life.PhaseIndex, life.PhaseHash, life.MapBubble = 2, EmptyDefinitionHash, -1
	}
	return life
}

func awokenInitial(scene packageSceneDefinition) ([]namedSensorInitialState, []storySensorCommand, error) {
	annotations, commands, err := authoredStrikeBaseline(scene, authoredStrikeInitialPolicy{
		Registries: []uint32{storyCommonRegistry}, Lifetime: awokenLifetime(ActivityLifetimeInitial),
	})
	if err != nil {
		return nil, nil, err
	}
	name := ""
	switch {
	case scene.MapBubble == 2 && scene.StateIndex == 1:
		name = "phase_cine_1.pf_115_rfr._cinematic"
	case scene.MapBubble == 0 && scene.StateIndex == 1:
		name = "phase_cine_2.pf_116_cro._cinematic"
	}
	if name != "" {
		commands = append(commands, storySensorCommand{Role: 1, Registry: awokenMovie, Name: name, Family: 6,
			State: CinematicSensorState{Revision: cinematicInitialRevision, Source: nullSensorReference(), Team: -1}})
	}
	return annotations, commands, nil
}

func awokenEffects(command game.Command, state map[string]any) ([]storySensorCommand, error) {
	if command.Type != "objective.activate" || command.Objective != "postgame" || state["scene"] != "first" ||
		state["phase"] != "postgame" || state["firstRetired"] != true || state["secondRetired"] != true {
		return nil, fmt.Errorf("awoken postgame requires both retired admitted films")
	}
	return []storySensorCommand{{Role: 1, Registry: storyCommonRegistry, Name: "lifetime", Family: 16,
		State: awokenLifetime(ActivityLifetimePhase(8))}}, nil
}

func awokenGameDefinition() game.Definition {
	return game.Definition{
		Activity: awokenCatalog,
		Commands: []game.CommandCapability{
			{Type: "cinematic.activate", Names: []string{"first", "second"}},
			{Type: "objective.activate", Names: []string{"postgame"}},
		},
		Source: game.AuthoredStrikeScript(`(function(ctx) {
    var common = AuthoredStrikeCommon;
    ctx.on("activity.created", function() {
        common.initialize(ctx.state);
        ctx.state.phase = "loading";
        ctx.state.firstRetired = false;
        ctx.state.secondRetired = false;
    });
    ctx.on("activity.ready", function() {
        if (ctx.state.phase === "loading" && !ctx.state.firstRetired)
            ctx.state.phase = "first-film";
    });
    ctx.on("strike.scene.ready", function(event) {
        if (event.epoch !== ctx.state.sceneEpoch ||
            event.observationEpoch !== ctx.state.observationEpoch || event.id !== "first") return;
        common.enterScene(ctx.state, event.id);
        if (ctx.state.phase === "first-film" && !ctx.state.firstRetired)
            ctx.emit("cinematic.activate", {id:"first"});
    });
    ctx.on("awoken.first.retired", function() {
        if (ctx.state.phase !== "first-film" || ctx.state.firstRetired) return;
        ctx.state.firstRetired = true;
        ctx.state.phase = "second-film";
        ctx.emit("cinematic.activate", {id:"second"});
    });
    ctx.on("awoken.second.retired", function() {
        if (ctx.state.phase !== "second-film" || !ctx.state.firstRetired || ctx.state.secondRetired) return;
        ctx.state.secondRetired = true;
        ctx.state.phase = "postgame";
        ctx.emit("objective.activate", {id:"postgame"});
    });
    ctx.on("strike.observation.restarted", function() {
        common.restartObservations(ctx.state);
    });
})`),
	}
}
