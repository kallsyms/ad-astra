package bap

import (
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestLastArrayRecoveryPublishesOnlyItsFiniteWorldCohort(t *testing.T) {
	t.Parallel()
	activity, _, world, pickup := admittedLootPickupContext(t)
	key := StorySensorKey{lastArrayRecoveryWorld, 1, 7}
	initial, ok := world.selectedCore.MissionAuthority[key].(SquadSensorState)
	if !ok || initial.Generation == nil || *initial.Generation != 1 || initial.DesiredMemberCounts == nil ||
		!reflect.DeepEqual(*initial.DesiredMemberCounts, []int16{3}) || initial.AIObjective == nil ||
		*initial.AIObjective != (SensorReference{lastArrayRecoveryWorld, 3, 8}) ||
		initial.Unknown68 == nil || *initial.Unknown68 != 2 || initial.ObjectiveAttachment == nil || *initial.ObjectiveAttachment != 0 {
		t.Fatal("authenticated arrival did not publish the source-qualified finite world cohort", initial)
	}
	ambient := map[StorySensorKey]missionSensorState{}
	for candidate, state := range world.selectedCore.MissionAuthority {
		if candidate != key {
			ambient[candidate] = state
		}
	}
	commands, err := lastArrayEffects(game.Command{Type: "encounter.activate", Objective: "recover_ghosts"}, activity.game.Snapshot().State)
	if err != nil {
		t.Fatal(err)
	}
	if err := activity.projectStoryCommands(t.Context(), "recovery-refresh", commands); err != nil {
		t.Fatal(err)
	}
	if actual := world.selectedCore.MissionAuthority[key].(SquadSensorState); !reflect.DeepEqual(actual, initial) {
		t.Fatal("phase refresh changed generation, seed or quota", actual)
	}
	for serial := uint32(101); serial <= 103; serial++ {
		pickup.Header.Serial = serial
		runTriggerAdmissionRequest(t, world, lootPickupRequest(t, world, pickup))
	}
	stopped := world.selectedCore.MissionAuthority[key].(SquadSensorState)
	if stopped.Generation == nil || *stopped.Generation != 2 || stopped.DesiredMemberCounts == nil ||
		!reflect.DeepEqual(*stopped.DesiredMemberCounts, []int16{0}) || activity.game.Snapshot().State["phase"] != "station" {
		t.Fatal("third real pickup did not retire only the mission supply", stopped)
	}
	for candidate, before := range ambient {
		if !reflect.DeepEqual(world.selectedCore.MissionAuthority[candidate], before) {
			t.Fatal("recovery changed unrelated ambient authority", candidate)
		}
	}
}

func TestLastArrayRecoveryOldSnapshotAndExhaustedResumeDemand(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		name  string
		state map[string]any
		quota int16
	}{
		{"older_two_pickup_snapshot", map[string]any{"recoveredGhosts": float64(2)}, 1},
		{"ongoing_occurrence", map[string]any{"recoveredGhosts": float64(2), "recoveryQuota": float64(3)}, 3},
		{"exhausted_occurrence", map[string]any{"recoveredGhosts": float64(2), "recoveryQuota": float64(3), "recoveryExhausted": true}, 0},
	} {
		t.Run(test.name, func(t *testing.T) {
			commands, err := lastArrayPopulationForState("recover_ghosts", test.state)
			if err != nil || len(commands) != 2 {
				t.Fatal(commands, err)
			}
			command := commands[1]
			state, ok := command.State.(SquadSensorState)
			if !ok || command.Role != 2 || command.Restart || state.DesiredMemberCounts == nil ||
				!reflect.DeepEqual(*state.DesiredMemberCounts, []int16{test.quota}) {
				t.Fatal("resume replaced the finite occurrence or its remaining demand", command)
			}
		})
	}
}

// The ordinary public scene has no Darkness checkpoint. Replay the independently
// captured owned personal-respawn class through missionCombatInput instead.
func TestLastArrayRecoveryNativePersonalRespawnWithoutSkywatchWipe(t *testing.T) {
	t.Parallel()
	activity, primary, world, pickup := admittedLootPickupContext(t)
	for serial := uint32(101); serial <= 102; serial++ {
		pickup.Header.Serial = serial
		runTriggerAdmissionRequest(t, world, lootPickupRequest(t, world, pickup))
	}
	if _, configured := activity.checkpointPolicy().Scenes["skywatch"]; configured {
		t.Fatal("public Skywatch acquired an invented Darkness checkpoint")
	}
	// Unit setup supplies a prior admitted death; the callback being tested is
	// the existing native respawn dispatcher, not a fabricated in-world death.
	if err := activity.game.Dispatch(t.Context(), game.Event{ID: "unit-owned-death", Type: "combat.report",
		Data: map[string]any{"kind": "death", "solo": true}}); err != nil {
		t.Fatal(err)
	}
	if err := activity.drain(t.Context()); err != nil {
		t.Fatal(err)
	}
	incident, err := DecodeStoryIncident(nativeMissionRespawnForTest(t, 56885).Body)
	if err != nil {
		t.Fatal(err)
	}
	writeMSBUintBits(incident.Payload, 35, 64, primary.selectedCore.Join.Identity.CharacterKey)
	body, err := incident.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	request := NewSelectedAccountRequest(primary.serviceToken, SAIncident, body, 0)
	if err := activity.missionCombatInput(t.Context(), primary, request); err != nil {
		t.Fatal(err)
	}
	state := activity.game.Snapshot().State
	key := StorySensorKey{lastArrayRecoveryWorld, 1, 7}
	demand := world.selectedCore.MissionAuthority[key].(SquadSensorState)
	if state["interrupted"] != false || state["recoveredGhosts"] != float64(2) || state["recoveryQuota"] != float64(1) ||
		demand.Generation == nil || *demand.Generation != 2 || demand.DesiredMemberCounts == nil ||
		!reflect.DeepEqual(*demand.DesiredMemberCounts, []int16{1}) {
		t.Fatal("native personal respawn did not restart exactly the remaining finite supply", state, demand)
	}
	before := activity.game.Snapshot()
	if err := activity.missionCombatInput(t.Context(), primary, request); err != nil {
		t.Fatal(err)
	}
	if after := activity.game.Snapshot(); after.Revision != before.Revision || !reflect.DeepEqual(after.State, before.State) {
		t.Fatal("duplicate native respawn restarted another occurrence")
	}
}
