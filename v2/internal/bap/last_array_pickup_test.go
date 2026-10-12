package bap

import "testing"

func TestLastArrayPickupUsesInstalledDropTargetAndPrimaryAuthority(t *testing.T) {
	source := lastArrayFixture(t).raw(t, "80cb97e9")
	root := int(lastArrayRawWord(t, source, 12)) + 12
	if lastArrayRawWord(t, source, root+0x50) != lastArrayGhostPickupToken {
		t.Fatal("Ghost pickup target differs from the installed F35 definition+50")
	}
	scenes, err := lastArraySpec().resolve()
	if err != nil {
		t.Fatal(err)
	}
	key := StorySensorKey{lastArrayMission, 35, 6}
	pickup, present := scenes[0].bindings[key]
	if !present || pickup.ID != "ghost_pickup" || pickup.sourceRole() != 1 || pickup.Catalog != "" ||
		pickup.ReportRole != 2 || pickup.PickupToken != lastArrayGhostPickupToken {
		t.Fatal("pickup report changed the authored primary controller scope", pickup)
	}
	scene, err := destinationPackageScene("last-array", 0)
	if err != nil {
		t.Fatal(err)
	}
	annotations, commands, err := lastArrayInitialize(scene)
	if err != nil {
		t.Fatal(err)
	}
	core := &selectedAccountCore{Catalog: "last-array", Selection: lastArraySelection,
		Role: SelectedAccountPrimaryStream, Definition: lastArrayDefinition().Global}
	if err := core.initializeMissionScene(scene, annotations, commands); err != nil {
		t.Fatal(err)
	}
	initial, ok := core.MissionAuthority[key].(LootSensorState)
	if !ok || initial.Enabled || initial.Source != nullSensorReference() || initial.Unknown0C != 0 {
		t.Fatal("constructor granted recovery or enabled the drop before arrival", initial)
	}
	for _, stage := range []struct {
		name    string
		enabled bool
	}{{"recover_ghosts", true}, {"ghosts_recovered", false}} {
		commands, err := lastArrayPopulation(stage.name)
		if err != nil || len(commands) != 2 {
			t.Fatal(stage.name, commands, err)
		}
		prepared := core.prepareMissionCommands()
		command := commands[0]
		actualKey, err := command.sensorKey(core.Catalog)
		if err != nil || actualKey != key || command.Role != 1 {
			t.Fatal("phase changed the pickup authority identity", actualKey, err)
		}
		if _, err := prepared.apply(key, command.State, command.Restart, 1); err != nil {
			t.Fatal(err)
		}
		prepared.commit(core)
		state, ok := core.MissionAuthority[key].(LootSensorState)
		if !ok || state.Enabled != stage.enabled || state.Source != nullSensorReference() || state.Unknown0C != 0 {
			t.Fatal("phase fabricated a count, generation or source", stage.name, state)
		}
	}
}
