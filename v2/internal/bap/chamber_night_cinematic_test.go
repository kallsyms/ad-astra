package bap

import (
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"testing"
)

func chamberNightAdvancePendingMovie(t *testing.T, primary *Session) {
	t.Helper()
	// Normal outbound publication/drain runs between native requests. The
	// synchronous test request helper does not run that server loop itself.
	if err := primary.flushSelectedAccountPublication(t.Context(), primary.selectedCore); err != nil {
		t.Fatal(err)
	}
	activity := primary.activity
	activity.mu.Lock()
	err := activity.advanceMissionCinematic(t.Context(), primary)
	if err == nil || errors.Is(err, errStoryStreamPending) {
		err = activity.drain(t.Context())
	}
	activity.mu.Unlock()
	if err != nil && !errors.Is(err, errStoryStreamPending) {
		t.Fatal(err)
	}
}

// Reuse an independent complete native Family29 shape. Only the labelled
// serial, selected test character and source controller reference change.
func chamberNightGateApproachRequest(t *testing.T, primary *Session) SelectedAccountRequest {
	t.Helper()
	blob, err := os.ReadFile("testdata/last-array-finish-approach.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Body string `json:"schema_body_hex"`
	}
	if err := json.Unmarshal(blob, &fixture); err != nil {
		t.Fatal(err)
	}
	body, err := hex.DecodeString(fixture.Body)
	if err != nil {
		t.Fatal(err)
	}
	incident, err := DecodeStoryIncident(body)
	if err != nil {
		t.Fatal(err)
	}
	trigger, err := DecodeTriggerIncident(incident)
	if err != nil || trigger.Sensor != (SensorReference{lastArrayMission, 29, 23}) {
		t.Fatal("independent trigger fixture changed", err)
	}
	trigger.Header.Serial = 17703
	trigger.Header.Subject.Key = primary.selectedCore.Join.Identity.CharacterKey
	trigger.Player.CharacterKey = trigger.Header.Subject.Key
	trigger.Sensor = SensorReference{chamberNightMission, 29, 29}
	var writer SchemaBitWriter
	for _, write := range []func(*SchemaBitWriter) error{trigger.Header.write, trigger.Player.write, trigger.Sensor.write} {
		if err := write(&writer); err != nil {
			t.Fatal(err)
		}
	}
	writer.WriteUint(uint64(trigger.Unknown48), 32)
	incident.Payload = writer.Bytes()
	body, err = incident.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	return NewSelectedAccountRequest(primary.serviceToken, SAIncident, body, 0)
}

func TestChamberNightRealGateApproachMovieRequiresNewManagersAndReturnStarted(t *testing.T) {
	chamberNightRegisterForTest(t)
	main := newPeerPublicationSession(t, NewRegistry(), nil, t.Name())
	main.outbound = make(chan outboundBatch, 8)
	startTriggerAdmissionWriter(t, main)
	if _, err := main.resourceActivity.selectActivity(chamberNightSelection); err != nil {
		t.Fatal(err)
	}
	if err := main.selectMissionInstance(t.Context(), true, 1, chamberNightSelection); err != nil {
		t.Fatal(err)
	}
	activity := main.missionInstance()
	primary, join := admitTriggerReporter(t, main, "movie-primary", 17725)
	runTriggerAdmissionRequest(t, primary, NewSelectedAccountRequest(primary.serviceToken, SASendClientHeartbeat, []byte{0}, 0))
	runTriggerAdmissionRequest(t, primary, movieCurrentRequest(join, 8, EmptyDefinitionHash))
	key := primary.selectedCore.primaryPlayerSensorKey()
	runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, join, key, 1, 1, true, false))
	runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, join, key, 1, 2, true, true))
	if !primary.selectedCore.Story.Started {
		t.Fatal("ordinary authenticated startup did not finish")
	}
	// The two prior scans are earned through the real policy fixture, not
	// assigned state. Their socket ingress is covered separately. Reentry
	// invalidates its historical observations before the real Temple handlers.
	activity.game = chamberNightPolicy(t, "gate", activity.id, activity.owner)
	if err := activity.activityAdapter().Resume(t.Context(), activity, "new-temple-admission"); err != nil {
		t.Fatal(err)
	}
	runTriggerAdmissionRequest(t, primary, movieCurrentRequest(join, 24, EmptyDefinitionHash))
	// Ordinary travel retains this common manager's increasing sequence.
	// Explicit movie/return loads below create a fresh sequence boundary.
	runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, join, key, 3, 3, true, false))
	runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, join, key, 3, 4, true, true))
	approach := chamberNightGateApproachRequest(t, primary)
	runTriggerAdmissionRequest(t, primary, approach)
	state := activity.cinematic
	if state == nil || state.playing || state.definition.Scene.Index != 25 || primary.selectedCore.Load.GoalPhase != 2 {
		t.Fatal("current gate approach did not request a separately admitted movie",
			activity.game.Snapshot().State["phase"], activity.game.Snapshot().State["scene"],
			primary.selectedCore.Load, primary.selectedCore.Senses[key].Sequence,
			primary.selectedCore.MissionAuthority[StorySensorKey{chamberNightMission, 29, 29}])
	}
	runTriggerAdmissionRequest(t, primary, movieCurrentRequest(join, 25, EmptyDefinitionHash))
	runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, join, key, 3, 1, true, false))
	if state.playing || activity.game.Snapshot().State["movieRetired"] == true {
		t.Fatal("movie borrowed predecessor Started or Ready-only")
	}
	runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, join, key, 3, 2, true, true))
	runTriggerAdmissionRequest(t, primary, startupLoadRequest(join, 3, state.definition.Scene))
	chamberNightAdvancePendingMovie(t, primary)
	runTriggerAdmissionRequest(t, primary, startupLoadRequest(join, 0, state.definition.Scene))
	chamberNightAdvancePendingMovie(t, primary)
	if !state.playing || state.movie.Revision != cinematicStartRevision {
		core, wire := primary.selectedCore, primary.restorationWire()
		player := core.Senses[key]
		t.Fatal("fresh movie current/load/Started did not publish typed playback",
			"current", wire.current.Index, "pendingScene", wire.pendingScene != nil,
			"handoff", wire.handoff, "purge", wire.purgeReceived,
			"goal", core.Load.Goal, "loadPhase", core.Load.GoalPhase,
			"published", core.Published, "initialized", core.ClientSceneInitialized,
			"loadPending", core.Publication.loadPending(), "playerSequence", player.Sequence,
			"playerCore", player.PlayerState.Core)
	}
	for i, event := range []uint16{IncidentCinematicStarted, IncidentCinematicEnded, IncidentCinematicRetired} {
		runTriggerAdmissionRequest(t, primary, cinematicRequest(t, join, event, uint32(17740+i), state.owner, state.key))
	}
	if state.completed || !state.returned || primary.selectedCore.Load.Goal.Index != 24 || activity.game.Snapshot().State["movieRetired"] == true {
		t.Fatal("movie retirement borrowed the return manager's admission")
	}
	target := *state.definition.Return
	runTriggerAdmissionRequest(t, primary, movieCurrentRequest(join, target.Index, target.Hash))
	runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, join, key, 3, 1, true, false))
	if state.completed {
		t.Fatal("return Ready-only completed the movie lifecycle")
	}
	runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, join, key, 3, 2, true, true))
	runTriggerAdmissionRequest(t, primary, startupLoadRequest(join, 3, target))
	chamberNightAdvancePendingMovie(t, primary)
	runTriggerAdmissionRequest(t, primary, startupLoadRequest(join, 0, target))
	chamberNightAdvancePendingMovie(t, primary)
	if !state.completed || activity.game.Snapshot().State["movieRetired"] != true || activity.game.Snapshot().State["phase"] != "reach-grave" {
		t.Fatal("fresh ordinary return did not release the Grave objective")
	}
	before := activity.game.Snapshot().Revision
	runTriggerAdmissionRequest(t, primary, approach)
	if activity.game.Snapshot().Revision != before || primary.selectedCore.Load.Goal.Index != 24 {
		t.Fatal("duplicate old approach replayed the completed movie")
	}
	// The movie's completed playable return leaves an active sequence domain.
	// Ordinary onward travel must observe its own C15 instead of only changing
	// the cached wire Current. It retains this manager's increasing highwater.
	runTriggerAdmissionRequest(t, primary, movieCurrentRequest(join, 88, EmptyDefinitionHash))
	runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, join, key, 11, 1, true, true))
	if activity.game.Snapshot().State["scene"] != "temple" || primary.selectedCore.Senses[key].Sequence != 2 {
		t.Fatal("onward Current rewound the completed return manager's player sequence")
	}
	runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, join, key, 11, 3, true, false))
	if activity.game.Snapshot().State["scene"] != "temple" {
		t.Fatal("onward Ready-only feedback admitted Grave")
	}
	runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, join, key, 11, 4, true, true))
	if activity.game.Snapshot().State["scene"] != "grave" || primary.selectedCore.Senses[key].Sequence != 4 {
		t.Fatal("ordinary onward Current and fresh Started failed to admit Grave", activity.game.Snapshot().State)
	}
}
