package bap

import (
	"errors"
	"fmt"
	"io"
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestROIRaidFoundryRearmSelectsOneActualMemberAndRetiresItsPoolFirst(t *testing.T) {
	scene, err := destinationPackageScene(roiRaidCatalog, 21<<3)
	if err != nil {
		t.Fatal(err)
	}
	for pool := range 4 {
		for member := range 10 {
			command := game.Command{Type: "encounter.activate", Objective: fmt.Sprintf("foundry-beacon-next-%d-%d", pool, member)}
			commands, handled, err := roiRaidFoundryBeaconRearmCommands(command, map[string]any{"phase": "foundry"})
			if err != nil || !handled || len(commands) != 10 {
				t.Fatal("successor did not account for the complete source pool", pool, member, err)
			}
			seen := make(map[int]bool)
			for index, update := range commands {
				definition, err := scene.sensorNamed("9248431d", update.Name, 4)
				if err != nil || seen[definition.Index] || update.Family != 4 || !update.Restart {
					t.Fatal("successor lost an independent source placement", update, err)
				}
				seen[definition.Index] = true
				state := update.State.(ObjectInitialState)
				if state.Enabled != (index == 9) {
					t.Fatal("native pool enabled a second member or enabled before retirement", index, update)
				}
				if state.Enabled && (update.Name != fmt.Sprintf("%s[%d]", roiRaidFoundryBeaconPools[pool], member) ||
					len(state.Arguments) != 2 || !state.Arguments[0].ReportBoundEntity) {
					t.Fatal("successor does not request its actual native contact allocation", update)
				}
			}
		}
	}
	for _, name := range []string{"foundry-beacon-next-4-0", "foundry-beacon-next-0-10", "foundry-beacon-next-0--1", "foundry-beacon-next-00-1", "foundry-beacon-next-0-1-extra"} {
		if _, handled, err := roiRaidFoundryBeaconRearmCommands(game.Command{Type: "encounter.activate", Objective: name}, map[string]any{"phase": "foundry"}); !handled || err == nil {
			t.Fatal("invalid native pool member accepted", name)
		}
	}
}

func TestROIRaidFoundryActualRearmFreezesFailedWriteAndKeepsFourAllocations(t *testing.T) {
	activity, session, connection, written := resumeAllocationFixture(t)
	definition := roiRaidCandidateDefinition()
	activity.kind, activity.policy, activity.selection = definition.Kind, &definition, roiRaidNormalSelection
	session.selectedCore.Catalog = roiRaidCatalog
	session.selectedCore.Admission = &ActivityAdmissionLayout{Registry: roiRaidCommonRegistry, FirstPlayer: 4, PlayerSlots: 16}
	state := map[string]any{"phase": "foundry", "sceneEpoch": float64(1)}
	if err := activity.projectROIRaid(t.Context(), game.Command{ID: "opening", Type: "encounter.activate", Objective: "foundry-opening"}, state); err != nil {
		t.Fatal(err)
	}
	<-written
	oldKey, newKey := StorySensorKey{roiRaidFoundryRegistry, 4, 33}, StorySensorKey{roiRaidFoundryRegistry, 4, 34}
	oldGeneration := session.selectedCore.MissionAuthority[newKey].(ObjectInitialState).Generation
	boss := session.selectedCore.MissionAuthority[StorySensorKey{roiRaidFoundryRegistry, 2, 50}]
	command := game.Command{ID: "current-bound-retirement", Type: "encounter.activate", Objective: "foundry-beacon-next-3-1"}
	connection.fail = true
	if err := activity.projectROIRaid(t.Context(), command, state); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal("successor did not fail through its actual writer", err)
	}
	failed := <-written
	old := activity.publishedStrikeCaptureAuthority(session, session.selectedCore, oldKey).(ObjectInitialState)
	next := activity.publishedStrikeCaptureAuthority(session, session.selectedCore, newKey).(ObjectInitialState)
	if !old.Enabled || next.Enabled {
		t.Fatal("incomplete native successor became published authority")
	}
	connection.fail = false
	// A changed later reducer view cannot reinterpret the queued successor.
	if err := activity.projectROIRaid(t.Context(), command, map[string]any{"phase": "nest-boss"}); err != nil {
		t.Fatal(err)
	}
	if retry := <-written; !reflect.DeepEqual(failed, retry) {
		t.Fatal("successor retry changed its original frozen native packet")
	}
	active := 0
	for index := 3; index <= 42; index++ {
		value := session.selectedCore.MissionAuthority[StorySensorKey{roiRaidFoundryRegistry, 4, index}].(ObjectInitialState)
		if value.Enabled {
			active++
		}
	}
	old = session.selectedCore.MissionAuthority[oldKey].(ObjectInitialState)
	next = session.selectedCore.MissionAuthority[newKey].(ObjectInitialState)
	if active != 4 || old.Enabled || !next.Enabled || next.Generation <= oldGeneration ||
		!reflect.DeepEqual(boss, session.selectedCore.MissionAuthority[StorySensorKey{roiRaidFoundryRegistry, 2, 50}]) {
		t.Fatal("successor changed the four-beacon budget or boss lifetime", active, old, next)
	}
	if err := activity.projectROIRaid(t.Context(), command, state); err != nil || len(written) != 0 {
		t.Fatal("duplicate retirement restarted a successor again", err)
	}
}
