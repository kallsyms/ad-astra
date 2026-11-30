package bap

import "testing"

func TestEchoChamberPoliciesResolveAgainstInstalledResources(t *testing.T) {
	t.Parallel()
	if _, err := echoChamberSpec().resolve(); err != nil {
		t.Fatal(err)
	}
	for _, index := range []int32{224, 168, 104, 200} {
		scene, err := destinationPackageScene("echo-chamber", index)
		if err != nil {
			t.Fatal(err)
		}
		annotations, commands, err := echoChamberInitialize(scene)
		if err != nil {
			t.Fatal(err)
		}
		core := &selectedAccountCore{Catalog: "echo-chamber", Role: SelectedAccountPrimaryStream}
		if err := core.initializeMissionScene(scene, annotations, commands); err != nil {
			t.Fatalf("slice%d: %v", index, err)
		}
	}
	state := map[string]any{"southernGate": float64(1), "bossRoute": float64(0), "bossPreviousRoute": float64(2)}
	effects := []string{"southern_charge", "southern_open", "north_charge", "north_open", "initial_charge", "boss", "boss_window", "boss_charge_delivered", "boss_charge_reset", "finished"}
	for id := range echoChamberEncounters {
		effects = append(effects, id)
	}
	for _, effect := range effects {
		commands, err := echoChamberPopulation(effect, state)
		if err != nil {
			t.Fatalf("%s: %v", effect, err)
		}
		for _, command := range commands {
			if _, err := command.sensorKey("echo-chamber"); err != nil {
				t.Fatalf("%s: %v", effect, err)
			}
			if command.State != nil {
				if _, err := command.State.record(false); err != nil {
					t.Fatalf("%s: %v", effect, err)
				}
			}
		}
	}
	for _, id := range []string{"campus", "find_charge", "bring_charge", "steps", "tracker_door", "tracker", "arena", "disrupt", "boss"} {
		commands, err := echoChamberObjective(id, state)
		if err != nil {
			t.Fatal(err)
		}
		for _, command := range commands {
			if _, err := command.sensorKey("echo-chamber"); err != nil {
				t.Fatal(err)
			}
			if _, err := command.State.record(false); err != nil {
				t.Fatal(err)
			}
		}
	}
}

func TestEchoChamberDoesNotAuthorizeUnprovenCarrier(t *testing.T) {
	t.Parallel()
	for _, charge := range echoChamberAllCharges() {
		commands := echoChamberChargeCommands(charge, true)
		carry := commands[0].State.(ObjectInitialState)
		if !carry.Enabled || len(carry.Arguments) != 1 || !carry.Arguments[0].ReportBoundEntity {
			t.Fatalf("%s omitted its native attachment-parent report", charge.ID)
		}
		deposit := commands[len(commands)-1].State.(ObjectInitialState)
		if deposit.Enabled || deposit.Arguments[0].Filter.Field3 {
			t.Fatalf("%s admitted an unproven carrier or forced the accepted interaction", charge.ID)
		}
	}
	commands, err := echoChamberPopulation("boss", map[string]any{"bossRoute": float64(0)})
	if err != nil {
		t.Fatal(err)
	}
	actorCount, shieldCount := 0, 0
	for _, command := range commands {
		if command.Family == 2 {
			actorCount++
			if command.Name != "sq_boss__ultra_harpy" || command.Restart {
				t.Fatal("boss continuation recreated an actor")
			}
		}
		if command.Name == "ho_boss_invulnerability" {
			shieldCount++
			if command.State.(HolderSensorState).Filter != (SensorReference{echoTracker, 33, 115}) {
				t.Fatal("boss admission removed its native shield without a carrier")
			}
		}
	}
	if actorCount != 1 || shieldCount != 1 {
		t.Fatalf("actor/shield commands=%d/%d", actorCount, shieldCount)
	}
}

func TestEchoEarnedGateRetiresOnlyDeliveredCharge(t *testing.T) {
	t.Parallel()
	commands, err := echoChamberPopulation("southern_open", map[string]any{"southernGate": float64(1)})
	if err != nil {
		t.Fatal(err)
	}
	retired := 0
	for _, command := range commands {
		if !command.Restart {
			continue
		}
		key, err := command.sensorKey("echo-chamber")
		if err != nil {
			t.Fatal(err)
		}
		object, ok := command.State.(ObjectInitialState)
		if key != (StorySensorKey{0x8e24a7e8, 4, 122}) || !ok || object.Enabled {
			t.Fatal("earned first gate retired an unrelated lifetime", command)
		}
		retired++
	}
	if retired != 1 {
		t.Fatalf("earned first gate issued %d lifetime retirements", retired)
	}
	for _, charge := range echoChamberCharges {
		for _, command := range echoChamberChargeCommands(charge, false) {
			if command.Restart {
				t.Fatal("ordinary charge withdrawal consumes its lifetime", command)
			}
		}
	}
}

func TestEchoClosedArenaWindowLeavesOneReachableChargeAndRecovery(t *testing.T) {
	t.Parallel()
	for route := range echoChamberArenaCharges {
		state := map[string]any{"bossRoute": float64(route), "bossWindowOpen": false}
		commands, err := echoChamberPopulation("boss", state)
		if err != nil {
			t.Fatal(err)
		}
		enabledPickups := 0
		for _, command := range commands {
			for index, charge := range echoChamberArenaCharges {
				if command.Registry != charge.Registry || command.Name != charge.Name+".carry_object" {
					continue
				}
				object := command.State.(ObjectInitialState)
				if object.Enabled {
					enabledPickups++
					if index != route || command.Restart {
						t.Fatal("window closure changed the current lifetime", command)
					}
				}
			}
		}
		if enabledPickups != 1 {
			t.Fatalf("closed route%d has%d available pickups", route, enabledPickups)
		}
		window, err := echoChamberPopulation("boss_window", state)
		if err != nil || len(window) != 1 || window[0].Name != "ho_boss_invulnerability" {
			t.Fatal("timer closure changed a charge or native AI input", window, err)
		}
		recovery, err := echoChamberPopulation("boss_charge_reset", state)
		if err != nil {
			t.Fatal(err)
		}
		restarts := 0
		for _, command := range recovery {
			if !command.Restart {
				continue
			}
			charge := echoChamberArenaCharges[route]
			if command.Name != charge.Name+".carry_object" || !command.State.(ObjectInitialState).Enabled {
				t.Fatal("lost charge recovery changed an unrelated lifetime", command)
			}
			restarts++
		}
		if restarts != 1 {
			t.Fatalf("route%d recovery restarted%d objects", route, restarts)
		}
	}
}
