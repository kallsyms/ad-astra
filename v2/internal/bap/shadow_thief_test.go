package bap

import (
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestShadowThiefAuthoredProjectionAndCheckpoints(t *testing.T) {
	t.Parallel()
	spec := shadowThiefSpec()
	if _, err := spec.resolve(); err != nil {
		t.Fatal(err)
	}
	for _, capability := range game.ShadowThiefDefinition().Commands {
		if capability.Type != "objective.activate" && capability.Type != "encounter.activate" {
			continue
		}
		for _, name := range capability.Names {
			if projectAuthoredStrikeCommonCapability(t, spec, capability.Type, name) {
				continue
			}
			commands, err := shadowThiefEffects(game.Command{Type: capability.Type, Objective: name}, nil)
			if err != nil {
				t.Fatalf("%s: %v", name, err)
			}
			for _, command := range commands {
				if _, err := command.sensorKey("shadow-thief"); err != nil {
					t.Fatalf("%s/%s: %v", name, command.Name, err)
				}
				if command.DeviceTargets == nil {
					if _, err := command.State.record(false); err != nil {
						t.Fatalf("%s/%s: %v", name, command.Name, err)
					}
				}
			}
		}
	}
	definition := shadowThiefDefinition()
	for name := range definition.Checkpoints.Scenes {
		if _, err := definition.Checkpoints.Generate(name); err != nil {
			t.Fatalf("%s checkpoint: %v", name, err)
		}
	}
}

func TestShadowThiefContinuityUsesOnlyItsActiveIncarnation(t *testing.T) {
	t.Parallel()
	// These indices independently follow the installed actor/filter/holder
	// descriptors. One shared Taniks name must not join other incarnations.
	for _, expected := range []struct {
		id          string
		actorIndex  int16
		filterIndex int16
		holder      string
	}{
		{"eye-taniks", 165, 199, "ho_boss_damage_spider_tank"},
		{"chase-taniks", 125, 200, "ho_boss_damage_chase"},
		{"final-taniks", 127, 201, "ho_boss_damage_final"},
	} {
		var actor shadowFixedActor
		for _, candidate := range shadowFixedActors {
			if candidate.ID == expected.id {
				actor = candidate
			}
		}
		commands := shadowThiefContinuity(actor, true)
		filter := commands[0].State.(ObjectFilterState)
		predicate := filter.Predicates[0].(ActorFilterPredicate)
		if predicate.Actor != (SensorReference{shadowKetch, 2, expected.actorIndex}) ||
			commands[1].Name != expected.holder ||
			commands[1].State.(HolderSensorState).Filter != (SensorReference{shadowKetch, 33, expected.filterIndex}) {
			t.Fatalf("%s bound another incarnation", expected.id)
		}
		retired := shadowThiefContinuity(actor, false)
		if len(retired[0].State.(ObjectFilterState).Predicates) != 0 ||
			retired[1].State.(HolderSensorState).Filter != nullSensorReference() {
			t.Fatalf("%s retained continuity after retreat", expected.id)
		}
		fixed, err := shadowThiefFixed(actor, true, true)
		if err != nil {
			t.Fatal(err)
		}
		if (*fixed[0].State.(SquadSensorState).DesiredMemberCounts)[0] != 0 ||
			!fixed[1].State.(ActorSensorState).Enabled {
			t.Fatal("fixed Taniks has duplicate dynamic demand")
		}
	}
}
