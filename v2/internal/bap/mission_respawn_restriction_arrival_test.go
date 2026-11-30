package bap

import (
	"bytes"

	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/db"
)

type restrictionArrivalCapture struct {
	Rows map[string]struct {
		Frame      int    `json:"frame"`
		SenseHex   string `json:"sense_hex"`
		SenseSHA   string `json:"sense_sha256"`
		RefreshHex string `json:"refresh_hex"`
	} `json:"rows"`
}

func capturedRestrictionArrival(t *testing.T) restrictionArrivalCapture {
	t.Helper()
	raw, err := os.ReadFile("testdata/queen-respawn-restriction-early-started.json")
	if err != nil {
		t.Fatal(err)
	}
	var capture restrictionArrivalCapture
	if err := json.Unmarshal(raw, &capture); err != nil {
		t.Fatal(err)
	}
	return capture
}

func (capture restrictionArrivalCapture) sense(t *testing.T, frame string) []byte {
	t.Helper()
	row := capture.Rows[frame]
	body, err := hex.DecodeString(row.SenseHex)
	if err != nil {
		t.Fatal("captured native player body changed", frame, err)
	}
	return body
}

type restrictionArrivalTrial struct {
	activity *activityInstance
	main     *Session
	session  *Session
	join     SelectedAccountRequest
	capture  restrictionArrivalCapture
}

func queenRestrictionArrivalTrial(t *testing.T) restrictionArrivalTrial {
	t.Helper()
	main := newPeerPublicationSession(t, NewRegistry(), nil, t.Name())
	main.outbound = make(chan outboundBatch, 8)
	startTriggerAdmissionWriter(t, main)
	account, character, err := main.accountProjectionState(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := main.server.Store.UpsertActivitySession(t.Context(), db.ActivitySessionInput{
		ID: main.id, AccountID: account.ID, CharacterID: character.ID, Kind: "main",
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := main.resourceActivity.selectActivity(queensRansomSelection); err != nil {
		t.Fatal(err)
	}
	if err := main.selectMissionInstance(t.Context(), true, 1, queensRansomSelection); err != nil {
		t.Fatal(err)
	}
	primary, join := admitTriggerReporter(t, main, "queen-early-started", 215)
	runTriggerAdmissionRequest(t, primary, NewSelectedAccountRequest(primary.serviceToken, SASendClientHeartbeat, []byte{0}, 0))
	missionSequenceCurrent(t, primary, 224)
	trial := restrictionArrivalTrial{activity: main.missionInstance(), main: main,
		session: primary, join: join, capture: capturedRestrictionArrival(t)}
	trial.feedback(t, trial.capture.sense(t, "733"))
	core := primary.selectedCore
	if !core.Story.Started || core.Senses[core.primaryPlayerSensorKey()].Sequence != 5 ||
		trial.activity.game.Snapshot().State["scene"] != "ruins" {
		t.Fatal("actual cold Queen adapter did not admit the source native Started")
	}
	return trial
}

func (trial restrictionArrivalTrial) feedback(t *testing.T, body []byte) {
	t.Helper()
	runTriggerAdmissionRequest(t, trial.session, NewSelectedAccountRequest(trial.session.serviceToken, SAKind06, body, 0))
}

func (trial restrictionArrivalTrial) player(t *testing.T, ordinal int32, sequence uint32) {
	t.Helper()
	core := trial.session.selectedCore
	request := startupPlayerSensorRequest(t, trial.join, core.primaryPlayerSensorKey(), ordinal, sequence, true, true)
	trial.feedback(t, request.Body)
}

func (trial restrictionArrivalTrial) restricted(t *testing.T) bool {
	t.Helper()
	trial.activity.mu.Lock()
	defer trial.activity.mu.Unlock()
	if err := trial.activity.reconcileRespawnRestriction(t.Context(), trial.activity.game.Snapshot().State, true); err != nil {
		t.Fatal(err)
	}
	return trial.activity.effectiveRespawnRestriction(trial.session)
}

func completeRestrictionArrivalLoad(t *testing.T, session *Session) {
	t.Helper()
	core := session.selectedCore
	if core.Load.GoalPhase == 0 {
		return
	}
	for _, phase := range []int8{3, 0} {
		var writer SchemaBitWriter
		writer.WriteBit(true)
		writeWorldDelta(&writer, worldAuthority{SliceTransitionState: (WorldSliceTransitionState{
			Phase: phase, Reference: core.Load.Goal,
		}).Marshal()})
		runTriggerAdmissionRequest(t, session, NewSelectedAccountRequest(session.serviceToken, SAClientAuthoritativeDataUpdate, writer.Bytes(), 0))
		if err := session.flushSelectedAccountPublication(t.Context(), core); err != nil {
			t.Fatal(err)
		}
	}
}

func TestRespawnRestrictionCapturedQueenStartedBeforeCurrent(t *testing.T) {
	t.Parallel()
	trial := queenRestrictionArrivalTrial(t)
	core := trial.session.selectedCore
	refresh, err := hex.DecodeString(trial.capture.Rows["1802"].RefreshHex)
	if err != nil {
		t.Fatal(err)
	}
	runTriggerAdmissionRequest(t, trial.session, NewSelectedAccountRequest(trial.session.serviceToken, SAActivityClientRequestRefresh, refresh, 0))
	trial.feedback(t, trial.capture.sense(t, "1806"))
	if trial.session.towerBubble.current.Index != 224 || trial.restricted(t) || core.respawnRestrictionArrival == nil {
		t.Fatal("received target Started advanced Current/restriction, or was lost")
	}
	missionSequenceCurrent(t, trial.session, 32)
	if !trial.restricted(t) || core.respawnRestrictionFloor != 5 ||
		core.Senses[core.primaryPlayerSensorKey()].Sequence != 6 {
		t.Fatal("actual Current stranded the already received native Started")
	}
	trial.activity.mu.Lock()
	ready := trial.activity.observeCheckpointLife()
	solo, team, qualified := trial.activity.checkpointDeathQualification(trial.session, "captured-ordering-death")
	trial.activity.mu.Unlock()
	if !ready || !solo || team || !qualified {
		t.Fatal("restriction rearmed without admitting the checkpoint life", ready, solo, team, qualified)
	}
}

func TestRespawnRestrictionEarlyStartedRepeatedSeamlessVisits(t *testing.T) {
	t.Parallel()
	trial := queenRestrictionArrivalTrial(t)
	for _, step := range []struct {
		index int32
		seq   uint32
		on    bool
	}{{32, 6, true}, {224, 7, false}, {32, 8, true}} {
		trial.player(t, step.index>>3, step.seq)
		missionSequenceCurrent(t, trial.session, step.index)
		if trial.restricted(t) != step.on {
			t.Fatal("genuine return lost new-map readiness", step)
		}
		trial.session.mu.Lock()
		ready := respawnRestrictionPlayerReady(trial.session.selectedCore, trial.session.restorationWire())
		trial.session.mu.Unlock()
		if !ready {
			t.Fatal("same native sequence domain did not admit a repeated visit", step)
		}
	}
}

func TestRespawnRestrictionEarlyStartedRejectsStaleScopes(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"old-map", "old-epoch", "visited-unready-source", "intervening-current", "withdrawal", "mismatched-report"} {
		t.Run(name, func(t *testing.T) {
			trial := queenRestrictionArrivalTrial(t)
			core := trial.session.selectedCore
			switch name {
			case "old-map":
				trial.player(t, 28, 6)
			case "old-epoch":
				body := trial.capture.sense(t, "1806")
				writeMSBUintBits(body, 1, 8, 1)
				trial.feedback(t, body)
			case "visited-unready-source":
				// Citadel was actually visited, but never supplied its own entry
				// readiness. An old Ruins report above the retained sequence must
				// not become a new return proof just because its ordinal matches.
				missionSequenceCurrent(t, trial.session, 32)
				trial.player(t, 28, 6)
				missionSequenceCurrent(t, trial.session, 224)
				if core.respawnRestrictionArrival != nil {
					t.Fatal("unadmitted source carried delayed readiness on return")
				}
			case "intervening-current":
				trial.player(t, 4, 6)
				missionSequenceCurrent(t, trial.session, 96)
			case "withdrawal":
				trial.player(t, 4, 6)
				missionSequenceCurrent(t, trial.session, -1)
			case "mismatched-report":
				trial.player(t, 4, 6)
				trial.player(t, 28, 7)
			}
			missionSequenceCurrent(t, trial.session, 32)
			if trial.restricted(t) || trial.activity.observeCheckpointLife() {
				t.Fatal("stale/foreign arrival admitted restriction or checkpoint life", name)
			}
		})
	}
}

func TestRespawnRestrictionArrivalConsumedByAdmissionAndReset(t *testing.T) {
	t.Parallel()
	trial := queenRestrictionArrivalTrial(t)
	trial.player(t, 4, 6)
	missionSequenceCurrent(t, trial.session, 32)
	if !trial.restricted(t) {
		t.Fatal("initial qualified arrival failed")
	}
	core := trial.session.selectedCore
	trial.session.mu.Lock()
	_, err := core.buildDestinationSensorSnapshot(32, true, true)
	trial.session.mu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	if trial.restricted(t) {
		t.Fatal("same-current constructor borrowed the consumed arrival")
	}
	trial.player(t, 4, 7)
	if !trial.restricted(t) {
		t.Fatal("fresh own-current Started did not rearm")
	}
	scene, err := destinationPackageScene(core.Catalog, 32)
	if err != nil {
		t.Fatal(err)
	}
	if err := core.clearCheckpointScene(scene); err != nil {
		t.Fatal(err)
	}
	if core.respawnRestrictionArrival != nil {
		t.Fatal("reset retained old arrival scope")
	}
}

func TestRespawnRestrictionScriptedLoadAdoptsActualStartedBeforeCurrent(t *testing.T) {
	t.Parallel()
	trial := queenRestrictionArrivalTrial(t)
	core, key := trial.session.selectedCore, trial.session.selectedCore.primaryPlayerSensorKey()
	if err := trial.activity.projectMissionLoad(t.Context(), "actual-scripted-entry", WorldLoadReference{Index: 32, Hash: EmptyDefinitionHash}); err != nil {
		t.Fatal(err)
	}
	trial.player(t, 4, 1)
	if core.Senses[key].Sequence != 5 || core.missionPlayerSequence.pending.candidate == nil {
		t.Fatal("uncommitted scripted candidate changed the source highwater")
	}
	missionSequenceCurrent(t, trial.session, 32)
	completeRestrictionArrivalLoad(t, trial.session)
	if core.Senses[key].Sequence != 1 || !trial.restricted(t) {
		t.Fatalf("written load/actual Current masked received target Started: sequence=%d floor=%d goal=%d arrival=%+v", core.Senses[key].Sequence, core.respawnRestrictionFloor, core.Load.GoalPhase, core.respawnRestrictionArrival)
	}
	trial.activity.mu.Lock()
	ready := trial.activity.observeCheckpointLife()
	trial.activity.mu.Unlock()
	if !ready {
		t.Fatal("scripted arrival did not qualify checkpoint life")
	}
}

func TestRespawnRestrictionEarlyStartedFailedConstructorCannotRearm(t *testing.T) {
	t.Parallel()
	trial := queenRestrictionArrivalTrial(t)
	trial.player(t, 4, 6)
	conn := &missionMembershipCaptureConn{key: bytes.Clone(trial.session.crypto.key), nonce: bytes.Clone(trial.session.crypto.txNonce), fail: true}
	trial.session.mu.Lock()
	trial.session.conn = conn
	trial.session.mu.Unlock()
	var writer SchemaBitWriter
	writer.WriteBit(true)
	writeWorldDelta(&writer, worldAuthority{Current: &worldReference{bubbleReference: bubbleReference{Ordinal: 32, Index: 32, Hash: EmptyDefinitionHash, Kind: 1}}})
	request := NewSelectedAccountRequest(trial.session.serviceToken, SAClientAuthoritativeDataUpdate, writer.Bytes(), 0)
	if err := trial.session.handleGeneratedStory(t.Context(), request); err == nil {
		t.Fatal("failed constructor write unexpectedly succeeded")
	}
	if trial.activity.effectiveRespawnRestriction(trial.session) {
		t.Fatal("early Started bypassed the failed constructor receipt")
	}
	conn.mu.Lock()
	conn.fail = false
	conn.mu.Unlock()
	runTriggerAdmissionRequest(t, trial.session, request)
	if !trial.restricted(t) {
		t.Fatal("retained constructor retry lost the actual early Started")
	}
}

func TestRespawnRestrictionBoundArrivalCannotSurviveFailedConstructorScopeChange(t *testing.T) {
	t.Parallel()
	for _, next := range []int32{-1, 96} {
		t.Run(fmt.Sprint(next), func(t *testing.T) {
			trial := queenRestrictionArrivalTrial(t)
			trial.player(t, 4, 6)
			conn := &missionMembershipCaptureConn{key: bytes.Clone(trial.session.crypto.key), nonce: bytes.Clone(trial.session.crypto.txNonce), fail: true}
			trial.session.mu.Lock()
			trial.session.conn = conn
			trial.session.mu.Unlock()
			currentRequest := func(index int32) SelectedAccountRequest {
				var writer SchemaBitWriter
				writer.WriteBit(true)
				writeWorldDelta(&writer, worldAuthority{Current: &worldReference{bubbleReference: bubbleReference{
					Ordinal: index, Index: index, Hash: EmptyDefinitionHash, Kind: 1,
				}}})
				return NewSelectedAccountRequest(trial.session.serviceToken, SAClientAuthoritativeDataUpdate, writer.Bytes(), 0)
			}
			if err := trial.session.handleGeneratedStory(t.Context(), currentRequest(32)); err == nil {
				t.Fatal("first constructor did not fail")
			}
			arrival := trial.session.selectedCore.respawnRestrictionArrival
			if arrival == nil || arrival.current == nil || arrival.current.Index != 32 {
				t.Fatal("test did not reach actual bound target before failed receipt")
			}
			// A second actual Current supersedes that unreceived constructor.
			if err := trial.session.handleGeneratedStory(t.Context(), currentRequest(next)); err == nil && next >= 0 {
				t.Fatal("new-scope failed write unexpectedly succeeded")
			}
			if trial.session.selectedCore.respawnRestrictionArrival != nil {
				t.Fatal("new Current retained the failed target's readiness floor")
			}
			conn.mu.Lock()
			conn.fail = false
			conn.mu.Unlock()
			runTriggerAdmissionRequest(t, trial.session, NewSelectedAccountRequest(trial.session.serviceToken, SASendClientHeartbeat, []byte{0}, 0))
			if trial.restricted(t) {
				t.Fatal("pending continuation rearmed from another actual Current")
			}
		})
	}
}

func TestRespawnRestrictionBoundArrivalIsNotInheritedByActualReplacement(t *testing.T) {
	t.Parallel()
	trial := queenRestrictionArrivalTrial(t)
	trial.player(t, 4, 6)
	conn := &missionMembershipCaptureConn{key: bytes.Clone(trial.session.crypto.key), nonce: bytes.Clone(trial.session.crypto.txNonce), fail: true}
	trial.session.mu.Lock()
	trial.session.conn = conn
	trial.session.mu.Unlock()
	var writer SchemaBitWriter
	writer.WriteBit(true)
	writeWorldDelta(&writer, worldAuthority{Current: &worldReference{bubbleReference: bubbleReference{
		Ordinal: 32, Index: 32, Hash: EmptyDefinitionHash, Kind: 1,
	}}})
	if err := trial.session.handleGeneratedStory(t.Context(), NewSelectedAccountRequest(
		trial.session.serviceToken, SAClientAuthoritativeDataUpdate, writer.Bytes(), 0)); err == nil {
		t.Fatal("source constructor did not fail before replacement")
	}
	if arrival := trial.session.selectedCore.respawnRestrictionArrival; arrival == nil || arrival.current == nil {
		t.Fatal("test did not bind the actual target before its failed constructor")
	}
	old := trial.session
	old.closed.Store(true)
	old.server.Registry.unregister(old.id)
	replacement, join := admitTriggerReporter(t, trial.main, "queen-ordering-replacement", 216)
	if replacement.selectedCore == old.selectedCore || replacement.selectedCore.respawnRestrictionArrival != nil {
		t.Fatal("replacement inherited the prior core's arrival witness")
	}
	runTriggerAdmissionRequest(t, replacement, NewSelectedAccountRequest(replacement.serviceToken, SASendClientHeartbeat, []byte{0}, 0))
	missionSequenceCurrent(t, replacement, 224)
	completeRestrictionArrivalLoad(t, replacement)
	if trial.activity.effectiveRespawnRestriction(replacement) {
		t.Fatal("replacement reused earlier Started")
	}
	if !replacement.selectedCore.ClientSceneInitialized {
		t.Fatal("replacement's own current initializer did not reach its writer")
	}
	// The in-flight readmission load remains independent of readiness. A
	// received target record cannot borrow the retired manager's arrival while
	// that load is still incomplete.
	trial.session, trial.join = replacement, join
	trial.player(t, 4, 1)
	if trial.restricted(t) || replacement.selectedCore.respawnRestrictionArrival != nil {
		t.Fatal("replacement borrowed earlier readiness during its own readmission")
	}
}
