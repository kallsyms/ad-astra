package bap

import (
	"slices"
	"testing"
)

func TestSunlessCellPoliciesResolveAgainstAuthoredResources(t *testing.T) {
	t.Parallel()
	if _, err := sunlessCellSpec().resolve(); err != nil {
		t.Fatal(err)
	}
	for _, index := range []int32{152, 0, 136, 24} {
		scene, err := destinationPackageScene("sunless-cell", index)
		if err != nil {
			t.Fatal(err)
		}
		annotations, commands, err := sunlessCellInitialize(scene)
		if err != nil {
			t.Fatal(err)
		}
		core := &selectedAccountCore{Catalog: "sunless-cell", Role: SelectedAccountPrimaryStream}
		if err := core.initializeMissionScene(scene, annotations, commands); err != nil {
			t.Fatal(err)
		}
	}
	effects := []string{"founts_reset", "founts_open", "runes_arm", "runes_complete", "asylum_open", "cell_reset", "darkblade", "enrage", "finished"}
	for id := range sunlessCellEncounters {
		effects = append(effects, id)
	}
	for _, effect := range effects {
		commands, err := sunlessCellPopulation(effect, nil)
		if err != nil {
			t.Fatalf("%s: %v", effect, err)
		}
		for _, command := range commands {
			if _, err := command.sensorKey("sunless-cell"); err != nil {
				t.Fatalf("%s: %v", effect, err)
			}
			if command.State != nil {
				if _, err := command.State.record(false); err != nil {
					t.Fatalf("%s: %v", effect, err)
				}
			}
		}
	}
	for _, id := range []string{"approach", "asylum", "runes", "defense", "crypts", "cell_intro", "darkblade"} {
		commands, err := sunlessCellObjective(id)
		if err != nil {
			t.Fatal(err)
		}
		for _, command := range commands {
			if _, err := command.sensorKey("sunless-cell"); err != nil {
				t.Fatal(err)
			}
			if _, err := command.State.record(false); err != nil {
				t.Fatal(err)
			}
		}
	}
}

func TestSunlessCellFountsGateProjectsAuthoredWizardRowsAndClosedDoor(t *testing.T) {
	t.Parallel()
	scene, err := destinationPackageScene("sunless-cell", 0)
	if err != nil {
		t.Fatal(err)
	}
	_, initial, err := sunlessCellInitialize(scene)
	if err != nil {
		t.Fatal(err)
	}
	foundDoor := false
	for _, command := range initial {
		if command.Registry != sunlessFountDoors || command.Name != "tower_door_device" {
			continue
		}
		foundDoor = true
		state, ok := command.State.(DeviceControllerState)
		if !ok || state.Channels[deviceControllerMotionChannel].Target != 0 {
			t.Fatal("Founts constructor opened the unearned door")
		}
	}
	if !foundDoor {
		t.Fatal("Founts door was absent from the constructor")
	}
	commands, err := sunlessCellPopulation("founts", nil)
	if err != nil {
		t.Fatal(err)
	}
	// Independent exported resource rows: obj_pandora_block index7;
	// sq_wizard1/2/anchor index22/23/28, policy rows9/10/12, selectors11/14/16.
	for _, expected := range []struct {
		name             string
		index            int
		selector, policy int32
		counts           []int16
	}{
		{"sq_wizard1", 22, 11, 9, []int16{1, 1}},
		{"sq_wizard2", 23, 14, 10, []int16{1}},
		{"sq_anchor_wizard", 28, 16, 12, []int16{1}},
	} {
		found := false
		for _, command := range commands {
			if command.Name != expected.name {
				continue
			}
			found = true
			key, err := command.sensorKey("sunless-cell")
			if err != nil || key != (StorySensorKey{sunlessFounts, 1, expected.index}) {
				t.Fatalf("%s has wrong authored sensor: %v/%v", expected.name, key, err)
			}
			state, ok := command.State.(SquadSensorState)
			if !ok || state.AIObjective == nil || *state.AIObjective != (SensorReference{sunlessFounts, 3, 7}) ||
				state.Unknown68 == nil || *state.Unknown68 != expected.selector ||
				state.ObjectiveAttachment == nil || *state.ObjectiveAttachment != expected.policy ||
				state.DesiredMemberCounts == nil || !slices.Equal(*state.DesiredMemberCounts, expected.counts) ||
				state.MemberSelection == nil || state.MemberSelection.CandidateSet != 0 || !command.Restart {
				t.Fatalf("%s lost the authored route or explicit population policy", expected.name)
			}
		}
		if !found {
			t.Fatalf("%s was not admitted", expected.name)
		}
	}
	for _, effect := range []struct {
		id     string
		target float32
	}{{"founts_reset", 0}, {"founts_open", 1}} {
		commands, err := sunlessCellPopulation(effect.id, nil)
		if err != nil {
			t.Fatal(err)
		}
		last := commands[len(commands)-1]
		if last.Registry != sunlessFountDoors || last.Name != "tower_door_device" ||
			len(last.DeviceTargets) != 1 || last.DeviceTargets[0] != (DeviceChannelTarget{Channel: deviceControllerMotionChannel, Target: effect.target}) {
			t.Fatalf("%s changed the wrong native door channel", effect.id)
		}
	}
}
