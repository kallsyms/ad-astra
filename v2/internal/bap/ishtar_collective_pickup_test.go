package bap

import (
	"testing"
)

func TestIshtarCollectiveCorePickupKeepsPrimaryAuthorityAndWorldReporter(t *testing.T) {
	t.Parallel()
	spec := ishtarCollectiveSpec()
	scenes, err := spec.resolve()
	if err != nil {
		t.Fatal(err)
	}
	key := StorySensorKey{ishtarMission, 35, 6}
	binding, found := scenes[80].bindings[key]
	if !found || binding.ID != "core_pickup" || binding.sourceRole() != 1 || binding.ReportRole != 2 ||
		binding.Catalog != "" || binding.PickupToken != ishtarCorePickupToken {
		t.Fatal("core binding changed controller authority or report scope", binding)
	}
	world := &selectedAccountCore{Catalog: "venus_world", Selection: ishtarCollectiveSelection,
		Role: SelectedAccountCurrentWorldStream}
	if spec.adapter().WorldSceneRole(world, 80) != 2 || spec.adapter().WorldSceneRole(world, 168) != 0 {
		t.Fatal("public pickup reporter was detached or borrowed private Campus")
	}
	for _, stage := range []struct {
		name    string
		enabled bool
	}{{"cyclops", true}, {"collect_core", true}, {"campus", false}} {
		commands, err := ishtarCollectivePopulation(stage.name)
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, command := range commands {
			if command.Family != 35 {
				continue
			}
			state, ok := command.State.(LootSensorState)
			actualKey, err := command.sensorKey("ishtar-collective")
			if err != nil || actualKey != key || command.Role != 1 || !ok ||
				state.Enabled != stage.enabled || state.Unknown0C != 0 || state.Source != nullSensorReference() {
				t.Fatal("phase fabricated a loot count, generation or authority", stage.name, command)
			}
			found = true
		}
		if !found {
			t.Fatal("phase omitted owned loot authority", stage.name)
		}
	}
}
