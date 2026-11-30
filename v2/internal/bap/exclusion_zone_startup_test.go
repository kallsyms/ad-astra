package bap

import (
	"reflect"
	"testing"
)

// Reconstructed client inputs exercise authenticated outer C03, the ordinary
// constructor heartbeat, movie retirement and separate playable readiness.
// They are not a historical193 startup capture or a gameplay completion proof.
func TestExclusionZoneStartsThroughActualMovieCurrentReadyAndStarted(t *testing.T) {
	t.Parallel()
	main := newPeerPublicationSession(t, NewRegistry(), nil, t.Name())
	main.outbound = make(chan outboundBatch, 8)
	startTriggerAdmissionWriter(t, main)
	if _, err := main.resourceActivity.selectActivity(marsExclusionZoneActivity); err != nil {
		t.Fatal(err)
	}
	if err := main.selectMissionInstance(t.Context(), true, 1, marsExclusionZoneActivity); err != nil {
		t.Fatal(err)
	}
	activity := main.missionInstance()
	primary, join := admitTriggerReporter(t, main, "exclusion-primary", 1931)
	advance := func(request SelectedAccountRequest) {
		t.Helper()
		runTriggerAdmissionRequest(t, primary, request)
		// Observations become demand at the ordinary publication boundary.
		// A completed handler alone does not commit the dependent load write.
		if err := primary.flushSelectedAccountPublication(t.Context(), primary.selectedCore); err != nil {
			t.Fatal(err)
		}
	}
	advance(NewSelectedAccountRequest(primary.serviceToken, SASendClientHeartbeat, []byte{0}, 0))
	core := primary.selectedCore
	if core.Catalog != "exclusion-zone" || core.Startup == nil || core.Startup.CinematicKey == nil {
		t.Fatal("ordinary C03 did not construct the canonical193 adapter")
	}
	assertUnplayed := func() {
		t.Helper()
		state := activity.game.Snapshot().State
		if state["phase"] != "loading" || state["ventOpened"] == true || state["controlHacked"] == true || state["assaultComplete"] == true {
			t.Fatal("movie/readiness shortcut advanced the mission", state)
		}
	}
	current := func(index int32, hash uint32, ordinal int32) {
		t.Helper()
		var body SchemaBitWriter
		body.WriteBit(true)
		writeWorldDelta(&body, worldAuthority{Current: &worldReference{bubbleReference: bubbleReference{
			Index: index, Hash: hash, Ordinal: ordinal, Kind: 1, Mode: 0,
		}}})
		advance(NewSelectedAccountRequest(primary.serviceToken, SAClientAuthoritativeDataUpdate, body.Bytes(), 0))
	}
	assertUnplayed()
	current(145, EmptyDefinitionHash, 18)
	advance(startupLoadRequest(join, 3, core.Load.Goal))
	advance(startupLoadRequest(join, 0, core.Load.Goal))
	player := core.primaryPlayerSensorKey()
	advance(startupPlayerSensorRequest(t, join, player, 18, 1, true, false))
	assertUnplayed()
	if core.Startup.Cinematic.Revision != cinematicInitialRevision || !core.Startup.InitialLoadComplete {
		t.Fatal("intro Ready-only lost the completed load or started the film")
	}
	advance(startupPlayerSensorRequest(t, join, player, 18, 2, true, true))
	assertUnplayed()
	if core.Startup.Cinematic.Revision != cinematicStartRevision || core.Story.Started {
		t.Fatal("intro Started did not start only its natural movie")
	}
	key := *core.Startup.CinematicKey
	advance(cinematicRequest(t, join, IncidentCinematicStarted, 10, core.Join.Identity.CharacterKey, key))
	advance(cinematicRequest(t, join, IncidentCinematicRetired, 11, core.Join.Identity.CharacterKey, key))
	if !core.Startup.PlayableRequested || core.Startup.Playable.Index != 144 {
		t.Fatal("actual owned retirement did not request the playable scene")
	}
	assertUnplayed()
	current(144, 0x4398aad3, 18)
	if _, found := core.Senses[player]; found {
		t.Fatal("same-map intro readiness survived the playable scene reset")
	}
	advance(startupLoadRequest(join, 3, core.Startup.Playable))
	advance(startupLoadRequest(join, 0, core.Startup.Playable))
	advance(startupPlayerSensorRequest(t, join, player, 18, 1, true, false))
	if activity.game.Snapshot().State["scene"] == "bunker" {
		t.Fatal("Ready-only allocated the playable bunker mission")
	}
	advance(startupPlayerSensorRequest(t, join, player, 18, 2, true, true))
	snapshot := activity.game.Snapshot()
	if !core.Published || !core.ClientSceneInitialized || !core.Story.Started || !core.Startup.Complete ||
		snapshot.State["scene"] != "bunker" || snapshot.State["phase"] != "vent" || len(snapshot.Pending) != 0 {
		t.Fatal("separate playable Started failed to expose only the first actual vent interaction", snapshot)
	}
	advance(startupPlayerSensorRequest(t, join, player, 18, 3, true, true))
	if !reflect.DeepEqual(snapshot.State, activity.game.Snapshot().State) {
		t.Fatal("duplicate Started changed mission progress")
	}
}
