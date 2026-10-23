package bap

import (
	"errors"
	"io"
	"reflect"
	"testing"
)

// The exact C03/heartbeat/Current/player order is shared with the accepted
// ordinary190 public scan regression, not a prepared-core readiness fixture.
func admittedGateLordAVCitadel(t *testing.T) (*Session, *activityInstance, *Session, *Session) {
	t.Helper()
	gateLordTestDefinition(t)
	main := newPeerPublicationSession(t, NewRegistry(), nil, t.Name())
	main.outbound = make(chan outboundBatch, 8)
	startTriggerAdmissionWriter(t, main)
	if _, err := main.resourceActivity.selectActivity(eyeGateLordSelection); err != nil {
		t.Fatal(err)
	}
	if err := main.selectMissionInstance(t.Context(), true, 1, eyeGateLordSelection); err != nil {
		t.Fatal(err)
	}
	activity := main.missionInstance()
	t.Cleanup(activity.cancelMissionDeadline)
	primary, join := admitTriggerReporter(t, main, "gate-lord-primary", 190)
	runTriggerAdmissionRequest(t, primary, NewSelectedAccountRequest(primary.serviceToken, SASendClientHeartbeat, []byte{0}, 0))
	runTriggerAdmissionRequest(t, primary, movieCurrentRequest(join, 24, 0x2ea8fb98))
	runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, join, primary.selectedCore.primaryPlayerSensorKey(), 3, 1, true, false))
	runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, join, primary.selectedCore.primaryPlayerSensorKey(), 3, 2, true, true))
	world, worldJoin := admitTriggerReporter(t, main, "gate-lord-citadel-world", 191)
	runTriggerAdmissionRequest(t, world, NewSelectedAccountRequest(world.serviceToken, SASendClientHeartbeat, []byte{0}, 0))
	runTriggerAdmissionRequest(t, world, movieCurrentRequest(worldJoin, 32, EmptyDefinitionHash))
	runTriggerAdmissionRequest(t, primary, movieCurrentRequest(join, 32, EmptyDefinitionHash))
	runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, join, primary.selectedCore.primaryPlayerSensorKey(), 4, 3, true, false))
	if activity.game.Snapshot().State["scene"] == "citadel" {
		t.Fatal("public Current and Ready-only admitted the mission scene")
	}
	runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, join, primary.selectedCore.primaryPlayerSensorKey(), 4, 4, true, true))
	if world.activity != activity || world.restorationSocket != 2 || activity.sockets[1] != world ||
		world.selectedCore.Catalog != "venus_world" || world.selectedCore.Role != SelectedAccountCurrentWorldStream {
		t.Fatal("normal public C03/Current did not acquire the exact reporter socket")
	}
	return main, activity, primary, world
}

func TestEyeGateLordAVPublicSurvivorWholeWriteAndReplacement(t *testing.T) {
	main, activity, _, world := admittedGateLordAVCitadel(t)
	state := activity.game.Snapshot().State
	commands, err := gateLordPopulation("resume/citadel", state)
	if err != nil {
		t.Fatal(err)
	}
	var command storySensorCommand
	for _, row := range commands {
		if row.Role == 2 && row.Family == 1 {
			command = row
		}
	}
	if !command.RetainWorld || command.Restart || command.ResumeAllocation {
		t.Fatal("public cohort lost exclusive retained-world policy", command)
	}
	key, err := command.sensorKey("venus_world")
	if err != nil {
		t.Fatal(err)
	}
	before := world.selectedCore.MissionAuthority[key].(SquadSensorState)
	if before.Generation == nil || *before.Generation == 0 || before.SpawnSeed == nil {
		t.Fatal("cold positive cohort lacks actual published generation/seed", before)
	}
	scene := world.selectedCore.PublicWorld.Scenes[32]
	if !reflect.DeepEqual(scene.Authority[key], before) {
		t.Fatal("whole write did not retain exact world occurrence")
	}
	if err := projectPublicMissionAuthority(t, activity, "eye-same-public-occurrence", command); err != nil {
		t.Fatal(err)
	}
	if got := world.selectedCore.MissionAuthority[key]; !reflect.DeepEqual(got, before) {
		t.Fatal("same-world resume restarted survivors", before, got)
	}
	connection, ok := world.conn.(*storyPartialWriteConn)
	if !ok {
		t.Fatal("actual writer fixture changed connection type")
	}
	command.State = SquadSensorState{DesiredMemberCounts: resourcePointer([]int16{0, 0})}
	connection.fail = true
	if err := projectPublicMissionAuthority(t, activity, "eye-failed-retire", command); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal("control did not fail actual public whole write", err)
	}
	if !reflect.DeepEqual(scene.Authority[key], before) {
		t.Fatal("unwritten retirement changed public replacement baseline")
	}
	plan := activity.storyPending["eye-failed-retire"]
	frozen := clonePublicationRows(plan.batches[0].rows)
	connection.fail = false
	if err := projectPublicMissionAuthority(t, activity, "eye-failed-retire", command); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(frozen, plan.batches[0].rows) {
		t.Fatal("whole-write retry changed frozen public bytes")
	}
	retired := world.selectedCore.MissionAuthority[key].(SquadSensorState)
	if *retired.Generation != *before.Generation || !reflect.DeepEqual(retired.SpawnSeed, before.SpawnSeed) || !reflect.DeepEqual(*retired.DesiredMemberCounts, []int16{0, 0}) {
		t.Fatal("retirement invented fresh generation or demand", before, retired)
	}
	world.closed.Store(true)
	replacement, join := admitTriggerReporter(t, main, "eye-world-replacement", 192)
	runTriggerAdmissionRequest(t, replacement, NewSelectedAccountRequest(replacement.serviceToken, SASendClientHeartbeat, []byte{0}, 0))
	runTriggerAdmissionRequest(t, replacement, movieCurrentRequest(join, 32, EmptyDefinitionHash))
	if !replacement.selectedCore.ClientSceneInitialized || replacement.selectedCore.PublicWorld != world.selectedCore.PublicWorld {
		t.Fatal("actual replacement lost admitted world lifetime")
	}
	if got := replacement.selectedCore.MissionAuthority[key]; !reflect.DeepEqual(got, retired) {
		t.Fatal("replacement refilled retired conflux or changed generation", retired, got)
	}
}

func TestEyeGateLordAVPublicRetentionRejectsLostWorldClaim(t *testing.T) {
	_, activity, _, world := admittedGateLordAVCitadel(t)
	commands, err := gateLordPopulation("resume/citadel", activity.game.Snapshot().State)
	if err != nil {
		t.Fatal(err)
	}
	var command storySensorCommand
	for _, row := range commands {
		if row.Role == 2 && row.Family == 1 {
			command = row
		}
	}
	key, err := command.sensorKey("venus_world")
	if err != nil {
		t.Fatal(err)
	}
	world.mu.Lock()
	publication, err := world.preparePublicMissionAuthority(world.selectedCore, map[StorySensorKey]missionSensorState{key: command.State})
	if err != nil {
		world.mu.Unlock()
		t.Fatal(err)
	}
	before := publication.world.Scenes[32].Authority[key]
	delete(publication.world.Owners, 32)
	receipt := &missionPublicationReceipt{core: world.selectedCore, generation: world.resourceJoinGeneration, worldAuthority: publication}
	world.mu.Unlock()
	if err := world.validateMissionPublication(receipt); err == nil {
		t.Fatal("lost public scene claim accepted frozen mission authority")
	}
	world.commitMissionPublication(receipt)
	if receipt.written.Load() || !reflect.DeepEqual(publication.world.Scenes[32].Authority[key], before) {
		t.Fatal("stale world receipt changed retained occurrence")
	}
}
