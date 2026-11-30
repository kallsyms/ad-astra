package bap

import (
	"fmt"
	"testing"
)

// The Lens cold constructor and checkpoint rebuild must carry the Husk's own
// setup: the pickup reports its bound entity (carry death recovery depends on
// it) and the deposit filters on the holder. Generic object defaults built
// earlier in the same constructor must not shadow them.
func TestLastRitesColdLensKeepsHuskCarrySetup(t *testing.T) {
	t.Parallel()
	d := lastRitesDefinition()
	scene, err := destinationPackageScene(d.Catalog, 32)
	if err != nil {
		t.Fatal(err)
	}
	core := &selectedAccountCore{Catalog: d.Catalog, Selection: lastRitesSelection, Definition: d.Global, Role: SelectedAccountPrimaryStream}
	if err := d.Adapter.InitializeScene(core, scene); err != nil {
		t.Fatal(err)
	}
	authority := func(name string) missionSensorState {
		t.Helper()
		definition, err := scene.sensorNamed(fmt.Sprintf("%08x", lastRitesMission), name, 4)
		if err != nil {
			t.Fatal(err)
		}
		key, err := definition.sensorKey()
		if err != nil {
			t.Fatal(err)
		}
		return core.MissionAuthority[key]
	}
	pickup, ok := authority("lens_bridge_phase.carry_hive.carry_object").(ObjectInitialState)
	if !ok || len(pickup.Arguments) == 0 || !pickup.Arguments[0].ReportBoundEntity {
		t.Fatalf("cold Husk pickup lost its bound-entity report: %+v", pickup)
	}
	deposit, ok := authority("lens_bridge_phase.carry_hive.interact_object").(ObjectInitialState)
	if !ok || len(deposit.Arguments) == 0 || deposit.Arguments[0].Filter == nil || deposit.Arguments[0].Filter.Field2 != 1 {
		t.Fatalf("cold Husk deposit lost its holder filter: %+v", deposit)
	}
}
