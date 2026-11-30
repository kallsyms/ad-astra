package bap

import "testing"

func TestShieldBrothersPoliciesResolveAgainstAuthoredResources(t *testing.T) {
	t.Parallel()
	if _, err := shieldBrothersSpec().resolve(); err != nil {
		t.Fatal(err)
	}
	for _, index := range []int32{152, 96, 88, 80} {
		scene, err := destinationPackageScene("shield-brothers", index)
		if err != nil {
			t.Fatal(err)
		}
		annotations, commands, err := shieldBrothersInitialize(scene)
		if err != nil {
			t.Fatal(err)
		}
		core := &selectedAccountCore{Catalog: "shield-brothers", Role: SelectedAccountPrimaryStream}
		if err := core.initializeMissionScene(scene, annotations, commands); err != nil {
			t.Fatal(err)
		}
	}
	effects := []string{"tank", "hold_open", "scan_arm", "arena_reset", "melee", "melee_resume", "melee_retreat", "mortar", "mortar_resume",
		"mortar_retreat", "joint", "melee_empowered", "mortar_empowered", "finished"}
	for id := range shieldBrothersEncounters {
		effects = append(effects, id)
	}
	for _, effect := range effects {
		commands, err := shieldBrothersPopulation(effect, nil)
		if err != nil {
			t.Fatalf("%s: %v", effect, err)
		}
		for _, command := range commands {
			if _, err := command.sensorKey("shield-brothers"); err != nil {
				t.Fatalf("%s: %v", effect, err)
			}
			if command.State != nil {
				if _, err := command.State.record(false); err != nil {
					t.Fatalf("%s: %v", effect, err)
				}
			}
		}
	}
	for _, id := range []string{"approach", "tank", "deck", "arena", "scan", "brothers"} {
		commands, err := shieldBrothersObjective(id)
		if err != nil {
			t.Fatal(err)
		}
		for _, command := range commands {
			if _, err := command.sensorKey("shield-brothers"); err != nil {
				t.Fatal(err)
			}
			if _, err := command.State.record(false); err != nil {
				t.Fatal(err)
			}
		}
	}
}

func TestShieldBrothersRetreatAndJointRetainActors(t *testing.T) {
	t.Parallel()
	core := &selectedAccountCore{Catalog: "shield-brothers"}
	var generation uint32
	for step, effect := range []string{"melee", "melee_retreat", "melee_resume", "mortar", "mortar_retreat", "mortar_resume", "joint"} {
		commands, err := shieldBrothersPopulation(effect, nil)
		if err != nil {
			t.Fatal(err)
		}
		for _, command := range commands {
			if command.ActorArguments != nil || command.DeviceTargets != nil {
				continue
			}
			key, err := command.sensorKey("shield-brothers")
			if err != nil {
				t.Fatal(err)
			}
			if _, _, err := core.applyMissionSensorCommand(key, command.State, command.Restart, uint32(step+1)); err != nil {
				t.Fatal(err)
			}
		}
		actor := core.MissionAuthority[StorySensorKey{shieldNarthex, 2, 14}].(ActorSensorState)
		if step == 0 {
			generation = *actor.Generation
		} else if *actor.Generation != generation || !actor.Enabled {
			t.Fatalf("%s retired or recreated the melee brother", effect)
		}
	}
	commands, err := shieldBrothersPopulation("joint", map[string]any{"brotherDeaths": map[string]any{"melee": true}})
	if err != nil {
		t.Fatal(err)
	}
	for _, command := range commands {
		if command.Family == 2 && command.Name == "sq_boss_melee__boss_melee" {
			t.Fatal("joint admission resurrects an already killed brother")
		}
	}
}

func TestShieldBrothersJointHealthUsesExactActorsAndDoesNotRestart(t *testing.T) {
	t.Parallel()
	scene, err := destinationPackageScene("shield-brothers", 80)
	if err != nil {
		t.Fatal(err)
	}
	_, initial, err := shieldBrothersInitialize(scene)
	if err != nil {
		t.Fatal(err)
	}
	core := &selectedAccountCore{Catalog: "shield-brothers"}
	apply := func(commands []storySensorCommand) bool {
		t.Helper()
		healthChanged := false
		for _, command := range commands {
			if command.State == nil {
				continue
			}
			key, err := command.sensorKey("shield-brothers")
			if err != nil {
				t.Fatal(err)
			}
			previous, hadPrevious := core.MissionAuthority[key].(HolderSensorState)
			_, _, err = core.applyMissionSensorCommand(key, command.State, command.Restart, 1)
			if err != nil {
				t.Fatal(err)
			}
			if command.Name == "ho_ultra_health" {
				if command.Restart {
					t.Fatal("health holder restarts on normal joint admission")
				}
				current := core.MissionAuthority[key].(HolderSensorState)
				healthChanged = !hadPrevious || previous.Filter != current.Filter
			}
		}
		return healthChanged
	}
	apply(initial)
	filter := core.MissionAuthority[StorySensorKey{shieldNarthex, 33, 39}].(ObjectFilterState)
	if len(filter.Predicates) != 2 {
		t.Fatal("joint health filter does not select both fixed actors")
	}
	for i, index := range []int16{14, 12} {
		actor, ok := filter.Predicates[i].(ActorFilterPredicate)
		if !ok || actor.Actor != (SensorReference{shieldNarthex, 2, index}) {
			t.Fatalf("health predicate %d selects %v", i, filter.Predicates[i])
		}
	}
	for _, effect := range []string{"melee", "melee_retreat", "mortar", "mortar_retreat"} {
		commands, err := shieldBrothersPopulation(effect, nil)
		if err != nil {
			t.Fatal(err)
		}
		apply(commands)
		health := core.MissionAuthority[StorySensorKey{shieldNarthex, 24, 34}].(HolderSensorState)
		if health.Filter != nullSensorReference() {
			t.Fatalf("%s applies joint health during a solo round", effect)
		}
	}
	joint, err := shieldBrothersPopulation("joint", nil)
	if err != nil {
		t.Fatal(err)
	}
	if !apply(joint) {
		t.Fatal("joint admission did not activate native half-health holder")
	}
	if apply(joint) {
		t.Fatal("normal joint reentry reapplies unchanged health authority")
	}
	health := core.MissionAuthority[StorySensorKey{shieldNarthex, 24, 34}].(HolderSensorState)
	if health.Filter != (SensorReference{shieldNarthex, 33, 39}) {
		t.Fatal("joint holder does not use the exact brother filter")
	}
}
