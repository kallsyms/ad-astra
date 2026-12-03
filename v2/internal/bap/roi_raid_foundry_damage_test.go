package bap

import (
	"errors"
	"io"
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestROIRaidFoundryDamageEffectsKeepNativeBossAndFreezeFailedWrite(t *testing.T) {
	activity, session, connection, written := resumeAllocationFixture(t)
	definition := roiRaidCandidateDefinition()
	activity.kind, activity.policy, activity.selection = definition.Kind, &definition, roiRaidNormalSelection
	session.selectedCore.Catalog = roiRaidCatalog
	session.selectedCore.Admission = &ActivityAdmissionLayout{Registry: roiRaidCommonRegistry, FirstPlayer: 4, PlayerSlots: 16}
	state := map[string]any{"phase": "foundry", "sceneEpoch": float64(1)}
	connection.fail = false
	if err := activity.projectROIRaid(t.Context(), game.Command{
		ID: "prior-native-opening", Type: "encounter.activate", Objective: "foundry-opening"}, state); err != nil {
		t.Fatal(err)
	}
	<-written
	bossKey := StorySensorKey{roiRaidFoundryRegistry, 2, 50}
	beaconKey := StorySensorKey{roiRaidFoundryRegistry, 4, 5}
	boss := session.selectedCore.MissionAuthority[bossKey]
	beacon := session.selectedCore.MissionAuthority[beaconKey]
	command := game.Command{ID: "earned-shield-depletion", Type: "encounter.activate", Objective: "foundry-damage"}
	connection.fail = true
	if err := activity.projectROIRaid(t.Context(), command, state); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal("damage gate did not exercise the actual failed transport", err)
	}
	failed := <-written
	connection.fail = false
	if err := activity.projectROIRaid(t.Context(), command, map[string]any{
		"phase": "foundry", "sceneEpoch": float64(1), "foundry": map[string]any{"stage": "voltage"},
	}); err != nil {
		t.Fatal(err)
	}
	if retry := <-written; !reflect.DeepEqual(failed, retry) {
		t.Fatal("a newer stage reinterpreted the frozen earned damage effect")
	}
	assertGates := func(enabled bool) {
		t.Helper()
		scene, err := destinationPackageScene(roiRaidCatalog, 21<<3)
		if err != nil {
			t.Fatal(err)
		}
		filter := session.selectedCore.MissionAuthority[StorySensorKey{roiRaidFoundryRegistry, 33, 86}].(ObjectFilterState)
		if enabled {
			expected := []ObjectFilterPredicate{ActorFilterPredicate{Actor: SensorReference{roiRaidFoundryRegistry, 2, 50}}}
			if !reflect.DeepEqual(filter.Predicates, expected) {
				t.Fatal("rearmed gates no longer select only the current source boss", filter)
			}
		} else if len(filter.Predicates) != 0 {
			t.Fatal("damage gate retained a shield recipient", filter)
		}
		for _, name := range []string{"ho_fallen_shield", "ho_invincibility"} {
			controller, err := scene.sensorNamed("9248431d", name, 24)
			if err != nil {
				t.Fatal(err)
			}
			holder := session.selectedCore.MissionAuthority[StorySensorKey{roiRaidFoundryRegistry, 24, controller.Index}].(HolderSensorState)
			wanted := nullSensorReference()
			if enabled {
				wanted = SensorReference{roiRaidFoundryRegistry, 33, 86}
			}
			if holder.Filter != wanted {
				t.Fatal("boss gate did not follow its exact paired source filter", name, holder)
			}
		}
		if !reflect.DeepEqual(boss, session.selectedCore.MissionAuthority[bossKey]) ||
			!reflect.DeepEqual(beacon, session.selectedCore.MissionAuthority[beaconKey]) {
			t.Fatal("shield transition replaced native actor or beacon life")
		}
	}
	assertGates(false)
	if err := activity.projectROIRaid(t.Context(), command, state); err != nil || len(written) != 0 {
		t.Fatal("duplicate shield depletion republished its effects", err)
	}
	if err := activity.projectROIRaid(t.Context(), game.Command{
		ID: "earned-shield-return", Type: "encounter.activate", Objective: "foundry-shield"}, state); err != nil {
		t.Fatal(err)
	}
	<-written
	assertGates(true)
}
