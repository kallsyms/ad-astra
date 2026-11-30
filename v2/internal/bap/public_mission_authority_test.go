package bap

import (
	"errors"
	"fmt"
	"io"
	"reflect"
	"testing"
)

// Replay the existing complete authenticated C03/Current/player order before
// the final trigger, so mission policy has not published the tested cohort yet.
// Positive contexts are established by handlers, never by installing a core,
// world socket, initialized flag or retained squad authority in the fixture.
func admittedPublicMissionAuthority(t *testing.T) (*Session, *activityInstance, *Session) {
	t.Helper()
	main := newPeerPublicationSession(t, NewRegistry(), nil, t.Name())
	main.outbound = make(chan outboundBatch, 8)
	startTriggerAdmissionWriter(t, main)
	if _, err := main.resourceActivity.selectActivity(lastArraySelection); err != nil {
		t.Fatal(err)
	}
	if err := main.selectMissionInstance(t.Context(), true, 1, lastArraySelection); err != nil {
		t.Fatal(err)
	}
	activity := main.missionInstance()
	primary, _ := admitTriggerReporter(t, main, "retained-primary", 1234)
	runTriggerAdmissionRequest(t, primary, NewSelectedAccountRequest(primary.serviceToken, SASendClientHeartbeat, []byte{0}, 0))
	peer, _ := admitTriggerReporter(t, main, "retained-earlier-world", 122)
	var world *Session
	for _, packet := range triggerAdmissionFixture(t) {
		if packet.Kind == SAIncident {
			continue
		}
		if packet.Kind == SAJoinRequest {
			world, _ = admitTriggerReporter(t, main, "retained-current-world", 124)
			peer = world
			continue
		}
		target := primary
		if packet.Connection == 4 {
			target = world
		}
		runTriggerAdmissionRequest(t, target, triggerAdmissionRequest(t, packet, target, peer))
	}
	if activity.sockets[1] != world || !world.selectedCore.ClientSceneInitialized || world.selectedCore.Catalog != "patrol_world" {
		t.Fatal("captured actual world admission did not establish publication context")
	}
	return main, activity, world
}

func publicMissionSquadCommand(t *testing.T, counts int16) (storySensorCommand, StorySensorKey) {
	t.Helper()
	scene, err := destinationPackageScene("patrol_world", 0)
	if err != nil {
		t.Fatal(err)
	}
	definition, err := scene.sensorNamed("34e80eed", "amb_smpl_fallen_domec01._squad[1]", 1)
	if err != nil || !sensorResourceScopeAllows(definition, SelectedAccountCurrentWorldStream) {
		t.Fatal("declared omitted cohort is outside public source scope", err)
	}
	key, err := definition.sensorKey()
	if err != nil {
		t.Fatal(err)
	}
	command := storySensorCommand{Role: 2, Registry: key.Key, Name: definition.Name, Family: 1, RetainWorld: true,
		State: missionRoutedSquadState(SensorReference{key.Key, 3, 8}, 2, 0, []int16{counts})}
	return command, key
}

func projectPublicMissionAuthority(t *testing.T, activity *activityInstance, id string, command storySensorCommand) error {
	t.Helper()
	activity.mu.Lock()
	defer activity.mu.Unlock()
	return activity.projectStoryCommands(t.Context(), id, []storySensorCommand{command})
}

func replacePublicMissionWorld(t *testing.T, main, old *Session) *Session {
	t.Helper()
	// Normal transport close retains its admitted core for the validated
	// story replacement transfer, while releasing the public scene claim.
	connection := old.selectedCore.Join.Identity.ConnectionIdentity + 1
	old.closed.Store(true)
	replacement, _ := admitTriggerReporter(t, main, fmt.Sprintf("retained-replacement-world-%d", connection), connection)
	for _, packet := range triggerAdmissionFixture(t) {
		if packet.Connection == 4 && packet.Kind != SAJoinRequest && packet.Kind != SAIncident {
			runTriggerAdmissionRequest(t, replacement, triggerAdmissionRequest(t, packet, replacement, replacement))
		}
	}
	if !replacement.selectedCore.ClientSceneInitialized {
		t.Fatal("replacement actual Current did not initialize the public scene")
	}
	return replacement
}

func TestPublicMissionAuthoritySurvivesActualWorldReplacement(t *testing.T) {
	t.Parallel()
	main, activity, world := admittedPublicMissionAuthority(t)
	command, key := publicMissionSquadCommand(t, 3)
	scene := world.selectedCore.PublicWorld.Scenes[0]
	if _, exists := scene.Authority[key]; exists {
		t.Fatal("omitted source cohort was already selected by ambient policy")
	}
	if err := projectPublicMissionAuthority(t, activity, "finite-world-cohort", command); err != nil {
		t.Fatal(err)
	}
	initial := world.selectedCore.MissionAuthority[key].(SquadSensorState)
	if initial.Generation == nil || *initial.Generation != 1 || initial.SpawnSeed == nil ||
		!reflect.DeepEqual(scene.Authority[key], initial) || scene.Squads[key] != nil {
		t.Fatal("successful explicit cohort publication did not retain its distinct lifetime")
	}
	replacement := replacePublicMissionWorld(t, main, world)
	if got := replacement.selectedCore.MissionAuthority[key]; !reflect.DeepEqual(got, initial) {
		t.Fatal("replacement lost published finite demand, generation or seed")
	}
	if err := projectPublicMissionAuthority(t, activity, "same-occurrence", command); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(replacement.selectedCore.MissionAuthority[key], initial) {
		t.Fatal("ordinary re-projection restarted a finite occurrence")
	}
	command.State = SquadSensorState{DesiredMemberCounts: resourcePointer([]int16{0})}
	if err := projectPublicMissionAuthority(t, activity, "finite-world-exhausted", command); err != nil {
		t.Fatal(err)
	}
	exhausted := replacement.selectedCore.MissionAuthority[key].(SquadSensorState)
	replacement = replacePublicMissionWorld(t, main, replacement)
	if got := replacement.selectedCore.MissionAuthority[key]; !reflect.DeepEqual(got, exhausted) ||
		!reflect.DeepEqual(*exhausted.DesiredMemberCounts, []int16{0}) || *exhausted.Generation != *initial.Generation {
		t.Fatal("replacement refilled the exhausted occurrence")
	}
}

func TestPublicMissionAuthorityRequiresOptInAndWholeWrite(t *testing.T) {
	t.Parallel()
	_, activity, world := admittedPublicMissionAuthority(t)
	command, key := publicMissionSquadCommand(t, 3)
	scene := world.selectedCore.PublicWorld.Scenes[0]
	command.RetainWorld = false
	if err := projectPublicMissionAuthority(t, activity, "ordinary-unretained", command); err != nil {
		t.Fatal(err)
	}
	if _, exists := scene.Authority[key]; exists {
		t.Fatal("ordinary authority silently enrolled an omitted ambient controller")
	}
	command.RetainWorld = true
	connection := world.conn.(*storyPartialWriteConn)
	connection.fail = true
	if err := projectPublicMissionAuthority(t, activity, "failed-retained", command); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal("partial whole write unexpectedly succeeded", err)
	}
	if _, exists := scene.Authority[key]; exists {
		t.Fatal("failed whole write leaked new authority into replacement cache")
	}
	plan := activity.storyPending["failed-retained"]
	before := clonePublicationRows(plan.batches[0].rows)
	connection.fail = false
	if err := projectPublicMissionAuthority(t, activity, "failed-retained", command); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(before, plan.batches[0].rows) || !reflect.DeepEqual(scene.Authority[key], world.selectedCore.MissionAuthority[key]) {
		t.Fatal("whole-write retry changed bytes or failed to commit exact retained authority")
	}
	published := scene.Authority[key]
	command.State = SquadSensorState{DesiredMemberCounts: resourcePointer([]int16{0})}
	connection.fail = true
	if err := projectPublicMissionAuthority(t, activity, "failed-existing-retained", command); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(scene.Authority[key], published) {
		t.Fatal("failed update changed an already published finite world baseline")
	}
	connection.fail = false
	if err := projectPublicMissionAuthority(t, activity, "failed-existing-retained", command); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(scene.Authority[key], world.selectedCore.MissionAuthority[key]) {
		t.Fatal("successful retry did not retain the exhausted baseline")
	}
}

func TestPublicMissionAuthorityRejectsForeignAndStaleContexts(t *testing.T) {
	t.Parallel()
	for _, trial := range []struct {
		name   string
		mutate func(*Session)
	}{
		{"requested only", func(s *Session) { s.selectedCore.Membership.Slots[0].Authority.Current = nil }},
		{"uninitialized", func(s *Session) { s.selectedCore.ClientSceneInitialized = false }},
		{"withdrawn", func(s *Session) { s.selectedCore.PeerWithdrawn = true }},
		{"lost claim", func(s *Session) { delete(s.selectedCore.PublicWorld.Owners, 0) }},
		{"closed", func(s *Session) { s.closed.Store(true) }},
	} {
		t.Run(trial.name, func(t *testing.T) {
			_, _, world := admittedPublicMissionAuthority(t)
			command, key := publicMissionSquadCommand(t, 3)
			world.mu.Lock()
			publication, err := world.preparePublicMissionAuthority(world.selectedCore, map[StorySensorKey]missionSensorState{key: command.State})
			if err != nil {
				t.Fatal(err)
			}
			trial.mutate(world)
			receipt := &missionPublicationReceipt{core: world.selectedCore, generation: world.resourceJoinGeneration, worldAuthority: publication}
			world.mu.Unlock()
			if err := world.validateMissionPublication(receipt); err == nil {
				t.Fatal("stale publication owner was accepted")
			}
			world.commitMissionPublication(receipt)
			if receipt.written.Load() || len(publication.world.Scenes[0].Authority) == 0 {
				t.Fatal("stale receipt committed or destroyed unrelated ambient state")
			}
			if _, exists := publication.world.Scenes[0].Authority[key]; exists {
				t.Fatal("stale receipt adopted new mission authority")
			}
		})
	}
	_, _, world := admittedPublicMissionAuthority(t)
	world.mu.Lock()
	_, err := world.preparePublicMissionAuthority(world.selectedCore, map[StorySensorKey]missionSensorState{
		{lastArrayMission, 35, 6}: LootSensorState{Enabled: true, Source: nullSensorReference()},
	})
	world.mu.Unlock()
	if err == nil {
		t.Fatal("primary resource was adopted by the reporting world service")
	}
}
