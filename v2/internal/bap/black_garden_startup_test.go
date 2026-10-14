package bap

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// The owner focus supplies its definition explicitly; the independent central
// registration test separately proves the final production201 registry row.
// This fixture exercises actual C03/heartbeat/Current/load/Ready/Started outer
// handlers, not a historical201 native admission capture.
func TestBlackGardenActualOuterAdmissionWaitsForCurrentLoadAndStarted(t *testing.T) {
	previous, existed := activityDefinitions[marsBlackGardenActivity]
	activityDefinitions[marsBlackGardenActivity] = blackGardenDefinition()
	t.Cleanup(func() {
		if existed {
			activityDefinitions[marsBlackGardenActivity] = previous
		} else {
			delete(activityDefinitions, marsBlackGardenActivity)
		}
	})
	main := newPeerPublicationSession(t, NewRegistry(), nil, t.Name())
	main.outbound = make(chan outboundBatch, 8)
	startTriggerAdmissionWriter(t, main)
	if _, err := main.resourceActivity.selectActivity(marsBlackGardenActivity); err != nil {
		t.Fatal(err)
	}
	if err := main.selectMissionInstance(t.Context(), true, 1, marsBlackGardenActivity); err != nil {
		t.Fatal(err)
	}
	activity := main.missionInstance()
	primary, join := admitTriggerReporter(t, main, "black-garden-primary", 2011)
	advance := func(request SelectedAccountRequest) {
		t.Helper()
		runTriggerAdmissionRequest(t, primary, request)
		if err := primary.flushSelectedAccountPublication(t.Context(), primary.selectedCore); err != nil {
			t.Fatal("normal publication boundary", err)
		}
	}
	advance(NewSelectedAccountRequest(primary.serviceToken, SASendClientHeartbeat, []byte{0}, 0))
	core := primary.selectedCore
	if core.Catalog != "black-garden" || core.Startup == nil || core.Startup.Playable.Index != 144 || core.Startup.CinematicKey != nil {
		t.Fatal("ordinary201 C03 did not construct its reconstructed Barrens entry", core.Catalog, core.Startup)
	}
	assertUnearned := func() {
		t.Helper()
		state := activity.game.Snapshot().State
		if state["valleyReached"] == true || state["confluxScanned"] == true || state["worshippersCleared"] == true || state["completed"] == true {
			t.Fatal("admission manufactured gameplay", state)
		}
	}
	assertUnearned()
	goal := core.Startup.Playable
	var current SchemaBitWriter
	current.WriteBit(true)
	writeWorldDelta(&current, worldAuthority{Current: &worldReference{bubbleReference: bubbleReference{
		Index: goal.Index, Hash: goal.Hash, Ordinal: 18, Kind: 1, Mode: 0,
	}}})
	advance(NewSelectedAccountRequest(primary.serviceToken, SAClientAuthoritativeDataUpdate, current.Bytes(), 0))
	advance(startupLoadRequest(join, 3, goal))
	advance(startupLoadRequest(join, 0, goal))
	player := core.primaryPlayerSensorKey()
	advance(startupPlayerSensorRequest(t, join, player, 18, 1, true, false))
	assertUnearned()
	if core.Story == nil || core.Story.Started || activity.game.Snapshot().State["scene"] == "barrens" {
		t.Fatal("Ready-only admitted the actual Barrens gameplay scene")
	}
	advance(startupPlayerSensorRequest(t, join, player, 18, 2, true, true))
	assertUnearned()
	snapshot := activity.game.Snapshot()
	if !core.Published || !core.ClientSceneInitialized || !core.Story.Started || snapshot.State["scene"] != "barrens" ||
		snapshot.State["phase"] != "travel" || len(snapshot.Pending) != 0 {
		t.Fatal("actual Started did not publish only the initial travel objective", snapshot)
	}
	advance(startupPlayerSensorRequest(t, join, player, 18, 3, true, true))
	if next := activity.game.Snapshot(); !reflect.DeepEqual(snapshot.State, next.State) || len(next.Pending) != 0 {
		t.Fatal("duplicate Started changed progress or repeated the constructor", next)
	}
}

func TestBlackGardenPublicGateCohortPublishesThroughAuthenticatedWorldOwner(t *testing.T) {
	previous, existed := activityDefinitions[marsBlackGardenActivity]
	activityDefinitions[marsBlackGardenActivity] = blackGardenDefinition()
	t.Cleanup(func() {
		if existed {
			activityDefinitions[marsBlackGardenActivity] = previous
		} else {
			delete(activityDefinitions, marsBlackGardenActivity)
		}
	})
	main := newPeerPublicationSession(t, NewRegistry(), nil, t.Name())
	main.outbound = make(chan outboundBatch, 8)
	startTriggerAdmissionWriter(t, main)
	if _, err := main.resourceActivity.selectActivity(marsBlackGardenActivity); err != nil {
		t.Fatal(err)
	}
	if err := main.selectMissionInstance(t.Context(), true, 1, marsBlackGardenActivity); err != nil {
		t.Fatal(err)
	}
	activity := main.missionInstance()
	t.Cleanup(activity.cancelMissionDeadline)
	primary, join := admitTriggerReporter(t, main, "black-garden-primary-gate", 20101)
	advance := func(session *Session, request SelectedAccountRequest) {
		t.Helper()
		runTriggerAdmissionRequest(t, session, request)
		if err := session.flushSelectedAccountPublication(t.Context(), session.selectedCore); err != nil {
			t.Fatal(err)
		}
	}
	advance(primary, NewSelectedAccountRequest(primary.serviceToken, SASendClientHeartbeat, []byte{0}, 0))
	current := func(session *Session, request SelectedAccountRequest, index int32) {
		t.Helper()
		var w SchemaBitWriter
		w.WriteBit(true)
		writeWorldDelta(&w, worldAuthority{Current: &worldReference{bubbleReference: bubbleReference{Ordinal: index, Index: index, Hash: EmptyDefinitionHash, Kind: 1, Mode: 0}}})
		advance(session, NewSelectedAccountRequest(request.ServiceToken, SAClientAuthoritativeDataUpdate, w.Bytes(), 0))
	}
	goal := primary.selectedCore.Startup.Playable
	current(primary, join, 144)
	advance(primary, startupLoadRequest(join, 3, goal))
	advance(primary, startupLoadRequest(join, 0, goal))
	advance(primary, startupPlayerSensorRequest(t, join, primary.selectedCore.primaryPlayerSensorKey(), 18, 1, true, false))
	advance(primary, startupPlayerSensorRequest(t, join, primary.selectedCore.primaryPlayerSensorKey(), 18, 2, true, true))
	world, worldJoin := admitTriggerReporter(t, main, "black-garden-world-gate", 20102)
	advance(world, NewSelectedAccountRequest(world.serviceToken, SASendClientHeartbeat, []byte{0}, 0))
	current(world, worldJoin, 208)
	current(primary, join, 208)
	advance(primary, startupPlayerSensorRequest(t, join, primary.selectedCore.primaryPlayerSensorKey(), 26, 3, true, true))
	state := activity.game.Snapshot().State
	if state["scene"] != "valley" || state["gateGuardsCleared"] == true {
		t.Fatal("actual public admission invented gate credit", state)
	}
	// Labelled local policy prerequisite; serving still uses the actual world
	// C03, constructor heartbeat, owned Current and ordinary frozen writer.
	if err := activity.game.Dispatch(t.Context(), game.Event{ID: "offline-valley-approach", Type: "strike.trigger", Data: map[string]any{
		"name": "valley", "scene": state["scene"], "epoch": state["sceneEpoch"], "observationEpoch": state["observationEpoch"]}}); err != nil {
		t.Fatal(err)
	}
	if err := activity.drain(t.Context()); err != nil {
		t.Fatal("ordinary admitted-world gate projection", err)
	}
	for _, group := range blackGardenCohorts["gate"].Groups {
		scene, err := destinationPackageScene("mars_world", 208)
		if err != nil {
			t.Fatal(err)
		}
		source, err := scene.sensorNamed(fmt.Sprintf("%08x", blackGardenValley), group.Name, 1)
		if err != nil {
			t.Fatal(err)
		}
		key, err := source.sensorKey()
		if err != nil {
			t.Fatal(err)
		}
		actual, ok := world.selectedCore.MissionAuthority[key].(SquadSensorState)
		if !ok || actual.DesiredMemberCounts == nil || !reflect.DeepEqual(*actual.DesiredMemberCounts, group.Counts) {
			t.Fatal("actual world omitted source gate guard population", group.Name, actual)
		}
		if _, owned := primary.selectedCore.MissionAuthority[key]; owned {
			t.Fatal("primary acquired public-world squad authority", group.Name)
		}
	}
	if activity.game.Snapshot().State["phase"] != "gate-guards" || activity.game.Snapshot().State["gateEntered"] == true {
		t.Fatal("publication substituted for combat/crossing")
	}
}
