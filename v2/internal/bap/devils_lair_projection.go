package bap

import (
	"context"
	"fmt"
	"strings"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

var devilsLairPresentationScenes = []authoredStrikeScene{
	{ID: "refinery", Index: 152},
	{ID: "blast", Index: 16},
	{ID: "lair", Index: 168},
}

func (a *activityInstance) projectDevilsLair(ctx context.Context, c game.Command) error {
	var state map[string]any
	if c.Type == "results.prepare" || c.Type == "results.present" || c.Type == "encounter.activate" && strings.HasPrefix(c.Objective, "presentation/") {
		state = a.game.Snapshot().State
	}
	return a.projectDevilsLairState(ctx, c, state)
}

// Drain supplies its immutable snapshot because it holds the game mutex.
func (a *activityInstance) projectDevilsLairState(ctx context.Context, c game.Command, state map[string]any) error {
	if handled, err := a.preflightMissionPresentation(c, state, devilsLairPresentationScenes); handled || err != nil {
		return err
	}
	effect := c.Type + "/" + c.Objective
	if c.Type == "results.prepare" || c.Type == "results.present" {
		if state["postgameControllerPhase"] != "complete" {
			return fmt.Errorf("strike postgame controller policy missing")
		}
		phase, err := devilsLairPostgamePhaseIndex()
		if err != nil {
			return err
		}
		life := initialActivityLifetimeState(ActivityLifetimeCountdown)
		if c.Type == "results.present" {
			life.Phase = ActivityLifetimeResults
		}
		life.Unknown01, life.Unknown02, life.PhaseIndex = 0, false, phase
		return a.projectStoryCommands(ctx, effect+"/"+c.ID, []storySensorCommand{{Role: 1, Registry: storyCommonRegistry, Name: "lifetime", Family: 16, State: life}})
	}
	commands, handled, err := devilsLairLateCommands(effect)
	if err != nil {
		return err
	}
	if !handled {
		commands, err = devilsLairEffectCommands(effect)
		if err != nil {
			return err
		}
	}
	if effect == "objective.activate/devils_lair_barrier" {
		retired, _, err := devilsLairLateCommands("objective.retire/devils_lair_approach")
		if err != nil {
			return err
		}
		commands = append(retired, commands...)
	}
	return a.projectMissionPresentationCommands(ctx, c, state, commands, devilsLairPresentationScenes)
}

// The late encounter remains the documented reconstruction policy. Only its
// serialization and owned command lifetime change here.
func devilsLairLateCommands(effect string) ([]storySensorCommand, bool, error) {
	var commands []storySensorCommand
	add := func(registry uint32, name string, family int, state missionSensorState, restart bool) {
		commands = append(commands, storySensorCommand{Role: 1, Registry: registry, Name: name, Family: family, State: state, Restart: restart})
	}
	objective := func(name string, active bool) {
		state := PlayerObjectiveState{Waypoints: objectiveWaypoints()}
		if active {
			p := devilsLateWaypoint(name)
			state.Phase = 3
			state.Waypoints = objectiveWaypoints(ObjectiveWaypoint{Kind: int8(p.kind), Source: nullSensorReference(), MapBubble: p.mapBubble, Position: p.position, Target: SensorReference{p.target.Key, int8(p.target.Variant), int16(p.target.Index)}})
		}
		add(0x3c3ec728, name, 32, state, false)
	}
	var phaseErr error
	phase := func(objective string) {
		life, err := devilsLairAuthoredLatePhase(objective)
		if err != nil {
			phaseErr = err
			return
		}
		add(storyCommonRegistry, "lifetime", 16, life, false)
	}
	switch effect {
	case "activity.opening-objective/devils-lair":
		return nil, true, nil
	case "objective.retire/devils_lair_approach":
		for _, name := range []string{"phase00.obj_s1_phase00_m1._player_objective", "phase01.obj_s1_phase01_m1._player_objective", "phase01.obj_s1_phase01_m2._player_objective"} {
			objective(name, false)
		}
	case "objective.complete/devils_lair_walker":
		// This is an empirical opening candidate, not a recovered retail script:
		// native Blast22 is generation1/enabled with the third8080279a triplet[1,0,0];
		// native Warmind58520 opens its door with[1,0,1]. After the owned Walker clear
		// we preserve all other fields and send[2,0,1]. Trial W verified Blast22 visibly
		// opening after the actual Walker clear (notes/devils-lair-runtime.md).
		// Shared8080279a is also used by FX objects with repeated commands; neither
		// integer2 nor float1 is established as a general door-open enum. This result
		// does not independently validate the separate Lair hangar26 write.
		objective("phase04.obj_s1_phase04_m1._player_objective", false)
		add(0x3c3ec728, "phase04.o_cosmo_strike01_door01", 4, ObjectInitialState{Enabled: true, Arguments: []ObjectInitialArgument{{Fields: &ObjectArgumentFields{Channel0Target: 1, Channel2Revision: 2, Channel2Target: 1}}}}, false)
	case "objective.activate/devils_lair_reach_lair":
		objective("phase05.obj_s1_phase05_m1._player_objective", true)
		phase("phase05.obj_s1_phase05_m1._player_objective")
	case "objective.activate/devils_lair_sepiks_guards":
		objective("phase05.obj_s1_phase05_m1._player_objective", false)
		objective("phase05.obj_s1_phase05_m2._player_objective", true)
		phase("phase05.obj_s1_phase05_m2._player_objective")
	case "objective.activate/devils_lair_sepiks":
		objective("phase05.obj_s1_phase05_m2._player_objective", false)
		objective("phase06.obj_s1_phase06_m1._player_objective", true)
		phase("phase06.obj_s1_phase06_m1._player_objective")
	case "objective.complete/devils_lair_sepiks":
		objective("phase06.obj_s1_phase06_m1._player_objective", false)
	case "encounter.activate/devils_lair_sepiks_guards", "encounter.activate/devils_lair_sepiks":
		scene, err := devilsLairSepiksSceneDefinition()
		if err != nil {
			return nil, true, err
		}
		key, err := devilsLairSepiksNamedKey(scene, "obj_bossbattle_fallen", 3)
		if err != nil {
			return nil, true, err
		}
		ai := SensorReference{key.Key, int8(key.Variant), int16(key.Index)}
		holder := HolderSensorState{Filter: nullSensorReference()}
		if effect == "encounter.activate/devils_lair_sepiks_guards" {
			filter, err := devilsLairSepiksNamedKey(scene, "of_ultra_servitor", 33)
			if err != nil {
				return nil, true, err
			}
			actor, err := devilsLairSepiksNamedKey(scene, "sq_bossbattle_boss01__servitor", 2)
			if err != nil {
				return nil, true, err
			}
			holder.Filter = SensorReference{filter.Key, int8(filter.Variant), int16(filter.Index)}
			add(0x3c3ec728, devilsLairHangarDoorName, 4, ObjectInitialState{Enabled: true, Arguments: []ObjectInitialArgument{{Fields: &ObjectArgumentFields{Channel0Target: 1, Channel2Revision: 1, Channel2Target: 1}}}}, false)
			add(0xfe8501fa, "of_ultra_servitor", 33, ObjectFilterState{Predicates: []ObjectFilterPredicate{ActorFilterPredicate{Actor: SensorReference{actor.Key, int8(actor.Variant), int16(actor.Index)}}}}, false)
			add(0xfe8501fa, "ho_servitor_invulnerable01", 24, holder, false)
			add(0xfe8501fa, "sq_bossbattle_boss01__servitor", 2, ActorSensorState{Enabled: true}, true)
			for _, guard := range devilsLairSepiksGuardCounts {
				counts := append([]int16(nil), guard.Counts...)
				add(0xfe8501fa, guard.Name, 1, SquadSensorState{AIObjective: &ai, DesiredMemberCounts: &counts}, true)
			}
		} else {
			add(0xfe8501fa, "ho_servitor_invulnerable01", 24, holder, false)
			add(0xfe8501fa, "sq_bossbattle_boss01", 1, fixedActorSquadState(ai, 3, 6), true)
		}
	case "encounter.activate/devils_lair_sepiks_reinforcements_1", "encounter.activate/devils_lair_sepiks_reinforcements_2":
		scene, err := devilsLairSepiksSceneDefinition()
		if err != nil {
			return nil, true, err
		}
		key, err := devilsLairSepiksNamedKey(scene, "obj_bossbattle_fallen", 3)
		if err != nil {
			return nil, true, err
		}
		ai := SensorReference{key.Key, int8(key.Variant), int16(key.Index)}
		for i, name := range []string{"sq_bossbattle_reinf01", "sq_bossbattle_reinf02"} {
			add(0xfe8501fa, name, 1, SquadSensorState{AIObjective: &ai, DesiredMemberCounts: resourcePointer([]int16{1, 1}), Unknown68: resourcePointer(int32(12 + i)), ObjectiveAttachment: resourcePointer(int32(8 + i))}, true)
		}
	default:
		return nil, false, nil
	}
	return commands, true, phaseErr
}
