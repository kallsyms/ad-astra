package bap

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// The earlier station/charge/shield/body mechanics have independent tests and
// native captures. This declared cutoff isolates the actual C15/load/F12 path.
func roiRaidFoundryRequestTrial(t *testing.T, mutate func(map[string]any)) *retailPresentationTrial {
	t.Helper()
	definition := roiRaidCandidateDefinition()
	previous, existed := activityDefinitions[roiRaidNormalSelection]
	activityDefinitions[roiRaidNormalSelection] = definition
	t.Cleanup(func() {
		if existed {
			activityDefinitions[roiRaidNormalSelection] = previous
		} else {
			delete(activityDefinitions, roiRaidNormalSelection)
		}
	})
	prefix, err := game.OpenDefinition(t.Context(), t.Name()+"/cutoff", "fixture", game.ROIRaidDefinition(), nil)
	if err != nil {
		t.Fatal(err)
	}
	for index, event := range []game.Event{{Type: "activity.created"},
		{Type: "activity.checkpoint.admitted", Data: map[string]any{"phase": "foundry"}}, {Type: "activity.ready"}} {
		event.ID = fmt.Sprintf("setup/%d", index)
		if err := prefix.Dispatch(t.Context(), event); err != nil {
			t.Fatal(err)
		}
	}
	cutoff := prefix.Snapshot().State
	cutoff["sceneEpoch"], cutoff["phaseCleared"] = float64(4), true
	foundry := cutoff["foundry"].(map[string]any)
	foundry["stage"], foundry["stations"] = "retreat", []any{float64(4), float64(4), float64(4)}
	if mutate != nil {
		mutate(cutoff)
	}
	trial := newRetailPresentationTrial(t, retailPresentationOptions{
		Kind: definition.Kind, Selection: roiRaidNormalSelection, Scenes: map[int]int32{1: 21 << 3},
		MainWriter: true, CutoffState: cutoff,
		CutoffEvidence: []string{"explicit offline earned Foundry retreat fixture; native physical pipe Requested192 is independent evidence"},
	})
	roiCampaignPublishNativeWorld(t, trial)
	session := trial.sessions[1]
	roiRaidFoundryRequestIngress(t, session, roiRaidFoundryAuthorityRequest(session,
		worldAuthority{Current: &worldReference{bubbleReference: bubbleReference{Index: 21 << 3,
			Ordinal: 21 << 3, Hash: EmptyDefinitionHash}}}))
	roiRaidFoundryRequestIngress(t, session, roiCampaignNativePlayerFeedback(t, session, 21, 5, true))
	return trial
}

func roiRaidFoundryAuthorityRequest(session *Session, authority worldAuthority) SelectedAccountRequest {
	var writer SchemaBitWriter
	writer.WriteBit(true)
	writeWorldDelta(&writer, authority)
	return NewSelectedAccountRequest(session.serviceToken, SAClientAuthoritativeDataUpdate, writer.Bytes(), 0)
}

func roiRaidFoundryNestRequest(session *Session) SelectedAccountRequest {
	return roiRaidFoundryAuthorityRequest(session, worldAuthority{Requested: &worldReference{
		bubbleReference: bubbleReference{Index: 24 << 3, Ordinal: 24 << 3, Hash: roiRaidNestEntranceHash}}})
}

func roiRaidFoundryRequestIngress(t *testing.T, session *Session, request SelectedAccountRequest) {
	t.Helper()
	if err := session.handleSelectedAccount(t.Context(), Plaintext{Payload: request.Marshal()}); err != nil {
		t.Fatal("ordinary selected-account ingress", request.Kind, err)
	}
	if err := session.flushSelectedAccountPublication(t.Context(), session.selectedCore); err != nil {
		t.Fatal("ordinary membership receipt", err)
	}
}

func roiRaidFoundryCompleteRequest(t *testing.T, trial *retailPresentationTrial, readySequence uint32, started bool) {
	t.Helper()
	session := trial.sessions[1]
	join := NewSelectedAccountRequest(session.serviceToken, SAJoinRequest, nil, 0)
	target := WorldLoadReference{Unknown00: 1, Index: 192, Hash: roiRaidNestEntranceHash}
	roiRaidFoundryRequestIngress(t, session, roiRaidFoundryAuthorityRequest(session, worldAuthority{
		Current: &worldReference{bubbleReference: bubbleReference{Index: 192, Ordinal: 192, Hash: roiRaidNestEntranceHash}}}))
	roiRaidFoundryRequestIngress(t, session, startupLoadRequest(join, 3, target))
	roiRaidFoundryRequestIngress(t, session, startupLoadRequest(join, 0, target))
	roiRaidFoundryRequestIngress(t, session, roiCampaignNativePlayerFeedback(t, session, 24, readySequence, started))
}

func TestROIRaidFoundryRequestActualHandlerWaitsForCompletedAdjacentScene(t *testing.T) {
	trial := roiRaidFoundryRequestTrial(t, nil)
	activity, session := trial.activity, trial.sessions[1]
	request := roiRaidFoundryCapturedNestRequest(t, session)
	roiRaidFoundryRequestIngress(t, session, request)
	core := session.selectedCore
	if core.Load.Goal.Index != 192 || core.Load.Goal.Hash != roiRaidNestEntranceHash || core.Load.GoalPhase != 2 ||
		session.restorationWire().current.Index != 168 || activity.game.Snapshot().State["phase"] != "foundry" {
		t.Fatal("sparse Requested did not publish only its adjacent load intent", core.Load)
	}
	// A new-map Started without actual Current cannot complete the transition.
	roiRaidFoundryRequestIngress(t, session, roiCampaignNativePlayerFeedback(t, session, 24, 6, true))
	if activity.game.Snapshot().State["phase"] != "foundry" {
		t.Fatal("missing Current borrowed a destination readiness report")
	}
	// Later native Ready-only feedback supersedes that early target candidate;
	// a receipt-qualified new manager may otherwise retain one-shot Started.
	roiRaidFoundryRequestIngress(t, session, roiCampaignNativePlayerFeedback(t, session, 24, 7, false))
	roiRaidFoundryCompleteRequest(t, trial, 8, false)
	if activity.game.Snapshot().State["phase"] != "foundry" {
		t.Fatal("Ready-only destination completed Foundry")
	}
	roiRaidFoundryRequestIngress(t, session, roiCampaignNativePlayerFeedback(t, session, 24, 9, true))
	state := activity.game.Snapshot().State
	if state["phase"] != "nest" || state["phaseCleared"] == true || state["completed"] == true || state["sceneEpoch"] != float64(5) {
		t.Fatal("completed native load did not enter only the first Nest travel phase", state["phase"], state["sceneEpoch"])
	}
	before := activity.game.Snapshot().Revision
	roiRaidFoundryRequestIngress(t, session, roiCampaignNativePlayerFeedback(t, session, 24, 9, true))
	roiRaidFoundryRequestIngress(t, session, request)
	if activity.game.Snapshot().State["phase"] != "nest" || activity.game.Snapshot().State["sceneEpoch"] != float64(5) ||
		activity.game.Snapshot().Revision != before {
		t.Fatal("duplicate request/readiness granted another phase")
	}
	// No upper monitor occupancy or arena evidence was fabricated.
	if sense := core.Senses[StorySensorKey{roiRaidScenarioRegistry, 28, 223}]; sense.Sequence != 0 {
		t.Fatal("adjacent load invented Nest upper travel occupancy")
	}
}

func TestROIRaidFoundryRequestRejectsUnearnedAndForeignIntent(t *testing.T) {
	for _, test := range []struct {
		name   string
		state  func(map[string]any)
		mutate func(*Session, *SelectedAccountRequest)
	}{
		{name: "uncleared", state: func(state map[string]any) { state["phaseCleared"] = false }},
		{name: "not-retreat", state: func(state map[string]any) { state["foundry"].(map[string]any)["stage"] = "charges" }},
		{name: "incomplete-station", state: func(state map[string]any) {
			state["foundry"].(map[string]any)["stations"].([]any)[1] = float64(3)
		}},
		{name: "wrong-target", mutate: func(session *Session, request *SelectedAccountRequest) {
			*request = roiRaidFoundryAuthorityRequest(session, worldAuthority{Requested: &worldReference{
				bubbleReference: bubbleReference{Index: 184, Ordinal: 184, Hash: roiRaidNestEntranceHash}}})
		}},
		{name: "wrong-spawn", mutate: func(session *Session, request *SelectedAccountRequest) {
			*request = roiRaidFoundryAuthorityRequest(session, worldAuthority{Requested: &worldReference{
				bubbleReference: bubbleReference{Index: 192, Ordinal: 192, Hash: EmptyDefinitionHash}}})
		}},
		{name: "foreign-peer", mutate: func(session *Session, request *SelectedAccountRequest) {
			*request = roiRaidFoundryAuthorityRequest(session, worldAuthority{Requested: &worldReference{
				bubbleReference: bubbleReference{Index: 192, Ordinal: 192, Hash: roiRaidNestEntranceHash},
				Peer:            &worldPeer{Owner: session.selectedCore.Join.ServiceToken + 1}}})
		}},
		{name: "foreign-current", mutate: func(session *Session, _ *SelectedAccountRequest) {
			roiRaidFoundryRequestIngress(t, session, roiRaidFoundryAuthorityRequest(session, worldAuthority{
				Current: &worldReference{bubbleReference: bubbleReference{Index: 184, Ordinal: 184, Hash: EmptyDefinitionHash}}}))
		}},
		{name: "stale-source-readiness", mutate: func(session *Session, _ *SelectedAccountRequest) {
			for _, index := range []int32{184, 168} {
				roiRaidFoundryRequestIngress(t, session, roiRaidFoundryAuthorityRequest(session, worldAuthority{
					Current: &worldReference{bubbleReference: bubbleReference{Index: index, Ordinal: index, Hash: EmptyDefinitionHash}}}))
			}
		}},
		{name: "source-ready-only", mutate: func(session *Session, _ *SelectedAccountRequest) {
			roiRaidFoundryRequestIngress(t, session, roiCampaignNativePlayerFeedback(t, session, 21, 6, false))
		}},
		{name: "unobserved-source-current", mutate: func(session *Session, _ *SelectedAccountRequest) {
			session.mu.Lock()
			session.selectedCore.missionSceneReadiness = nil
			session.mu.Unlock()
		}},
		{name: "withdrawn-owner", mutate: func(session *Session, _ *SelectedAccountRequest) {
			session.mu.Lock()
			session.selectedCore.PeerWithdrawn = true
			session.mu.Unlock()
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			trial := roiRaidFoundryRequestTrial(t, test.state)
			session := trial.sessions[1]
			request := roiRaidFoundryNestRequest(session)
			if test.mutate != nil {
				test.mutate(session, &request)
			}
			// Foreign world references may be rejected by generic admission even
			// before the activity adapter. Either path must leave no load credit.
			err := session.handleSelectedAccount(t.Context(), Plaintext{Payload: request.Marshal()})
			if err != nil && test.name != "foreign-peer" && test.name != "withdrawn-owner" {
				t.Fatal(err)
			}
			if session.selectedCore.Load.Goal.Index == 192 ||
				getActivityExtension[roiRaidFoundryRequest](&session.selectedCore.extensions) != nil ||
				trial.activity.game.Snapshot().State["phase"] != "foundry" {
				t.Fatal("unqualified intent acquired adjacent load or phase credit", test.name)
			}
		})
	}
}

func TestROIRaidFoundryRequestCancellationCannotReuseAppliedLoad(t *testing.T) {
	trial := roiRaidFoundryRequestTrial(t, nil)
	activity, session := trial.activity, trial.sessions[1]
	request := roiRaidFoundryNestRequest(session)
	roiRaidFoundryRequestIngress(t, session, request)
	first := getActivityExtension[roiRaidFoundryRequest](&session.selectedCore.extensions)
	if first == nil || !activity.storyApplied[first.loadID] {
		t.Fatal("initial written load fixture was not applied")
	}
	// A client can finish the goal protocol before actually reporting Current.
	// That alone still cannot exit Foundry, and a later request cancels intent.
	join := NewSelectedAccountRequest(session.serviceToken, SAJoinRequest, nil, 0)
	roiRaidFoundryRequestIngress(t, session, startupLoadRequest(join, 3, first.target))
	roiRaidFoundryRequestIngress(t, session, startupLoadRequest(join, 0, first.target))
	roiRaidFoundryRequestIngress(t, session, roiRaidFoundryAuthorityRequest(session, worldAuthority{Requested: &worldReference{
		bubbleReference: bubbleReference{Index: 184, Ordinal: 184, Hash: EmptyDefinitionHash}}}))
	if getActivityExtension[roiRaidFoundryRequest](&session.selectedCore.extensions) != nil {
		t.Fatal("different positive Requested did not cancel the old intent")
	}
	roiRaidFoundryRequestIngress(t, session, request)
	second := getActivityExtension[roiRaidFoundryRequest](&session.selectedCore.extensions)
	if second == nil || second.loadID == first.loadID || !activity.storyApplied[second.loadID] ||
		session.selectedCore.Load.GoalPhase != 2 || activity.game.Snapshot().State["phase"] != "foundry" {
		t.Fatal("fresh post-cancellation intent borrowed the applied prior load")
	}
	roiRaidFoundryRequestIngress(t, session, request)
	if getActivityExtension[roiRaidFoundryRequest](&session.selectedCore.extensions) != second {
		t.Fatal("duplicate active request replaced its frozen request occurrence")
	}
}

func TestROIRaidFoundryRequestDestinationStartedWaitsForGoalIdle(t *testing.T) {
	trial := roiRaidFoundryRequestTrial(t, nil)
	activity, session := trial.activity, trial.sessions[1]
	roiRaidFoundryRequestIngress(t, session, roiRaidFoundryNestRequest(session))
	roiRaidFoundryRequestIngress(t, session, roiRaidFoundryAuthorityRequest(session, worldAuthority{
		Current: &worldReference{bubbleReference: bubbleReference{Index: 192, Ordinal: 192, Hash: roiRaidNestEntranceHash}}}))
	roiRaidFoundryRequestIngress(t, session, roiCampaignNativePlayerFeedback(t, session, 24, 6, true))
	if activity.game.Snapshot().State["phase"] != "foundry" || session.selectedCore.Load.GoalPhase != 2 {
		t.Fatal("destination Current/Started bypassed the incomplete load goal")
	}
	join := NewSelectedAccountRequest(session.serviceToken, SAJoinRequest, nil, 0)
	target := WorldLoadReference{Unknown00: 1, Index: 192, Hash: roiRaidNestEntranceHash}
	roiRaidFoundryRequestIngress(t, session, startupLoadRequest(join, 3, target))
	if activity.game.Snapshot().State["phase"] != "foundry" {
		t.Fatal("goal phase3 was mistaken for completed idle")
	}
	roiRaidFoundryRequestIngress(t, session, startupLoadRequest(join, 0, target))
	if activity.game.Snapshot().State["phase"] != "nest" {
		t.Fatal("completed goal failed to reconcile its already received fresh Started")
	}
}

func TestROIRaidFoundryRequestDestinationSequenceOneUsesWrittenManagerDomain(t *testing.T) {
	trial := roiRaidFoundryRequestTrial(t, nil)
	session := trial.sessions[1]
	roiRaidFoundryRequestIngress(t, session, roiRaidFoundryNestRequest(session))
	roiRaidFoundryCompleteRequest(t, trial, 1, true)
	if trial.activity.game.Snapshot().State["phase"] != "nest" {
		t.Fatal("new destination manager sequence1 could not complete its own written load")
	}
}

func TestROIRaidFoundryRequestSameCurrentLoadCannotResetPlayerSequence(t *testing.T) {
	trial := roiRaidFoundryRequestTrial(t, nil)
	activity, session := trial.activity, trial.sessions[1]
	target := WorldLoadReference{Unknown00: 1, Index: 168, Hash: EmptyDefinitionHash}
	activity.mu.Lock()
	err := activity.projectMissionSceneLoad(t.Context(), "same-current-negative", target)
	activity.mu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	roiRaidFoundryRequestIngress(t, session, roiRaidFoundryAuthorityRequest(session, worldAuthority{Current: &worldReference{
		bubbleReference: bubbleReference{Index: 168, Ordinal: 168, Hash: EmptyDefinitionHash}}}))
	roiRaidFoundryRequestIngress(t, session, roiCampaignNativePlayerFeedback(t, session, 21, 1, true))
	session.mu.Lock()
	sequence := session.selectedCore.Senses[session.selectedCore.primaryPlayerSensorKey()].Sequence
	session.mu.Unlock()
	if sequence != 5 || activity.game.Snapshot().State["phase"] != "foundry" {
		t.Fatal("same-Current load rewound the native player highwater", sequence)
	}
}

func TestROIRaidFoundryRequestCurrentPrefixCannotCompleteUnwrittenLoad(t *testing.T) {
	trial := roiRaidFoundryRequestTrial(t, nil)
	activity, session := trial.activity, trial.sessions[1]
	request := roiRaidFoundryNestRequest(session)
	if handled, err := session.handleSelectedAccountCore(t.Context(), request); !handled || err != nil {
		t.Fatal(handled, err)
	}
	if err := session.flushSelectedAccountPublication(t.Context(), session.selectedCore); err != nil {
		t.Fatal(err)
	}
	trial.connections[1].fail.Store(true)
	activity.mu.Lock()
	err := activity.input(t.Context(), session, request)
	activity.mu.Unlock()
	if !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal("expected failed load publication", err)
	}
	// A partially received load can already cause native Current. Apply that
	// actual C15 while its constructor remains deferred behind the frozen load.
	current := roiRaidFoundryAuthorityRequest(session, worldAuthority{Current: &worldReference{
		bubbleReference: bubbleReference{Index: 192, Ordinal: 192, Hash: roiRaidNestEntranceHash}}})
	if handled, err := session.handleSelectedAccountCore(t.Context(), current); !handled || err != nil {
		t.Fatal("early native Current", handled, err)
	}
	// A target F12 received after only an uncertain load prefix cannot be
	// inherited by the manager established by the eventual whole-write receipt.
	earlyPlayer := roiCampaignNativePlayerFeedback(t, session, 24, 6, true)
	if err := session.handleSelectedAccount(t.Context(), Plaintext{Payload: earlyPlayer.Marshal()}); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal("early target F12 must still await the failed frozen load", err)
	}
	session.mu.Lock()
	core := session.selectedCore
	proof := getActivityExtension[roiRaidFoundryRequest](&core.extensions)
	if proof == nil || core.Load.Goal.Index == 192 || core.ClientSceneInitialized ||
		core.PendingMissionSceneLoad == nil || session.restorationWire().current.Index != 192 {
		session.mu.Unlock()
		t.Fatal("early Current committed an unwritten load or scene")
	}
	session.mu.Unlock()
	if activity.game.Snapshot().State["phase"] != "foundry" || activity.storyApplied[proof.loadID] {
		t.Fatal("load prefix produced phase exit credit")
	}
	trial.connections[1].fail.Store(false)
	activity.mu.Lock()
	err = activity.reconcileROIRaidFoundryRequest(t.Context(), session)
	activity.mu.Unlock()
	if err != nil {
		session.mu.Lock()
		t.Logf("current=%+v load=%+v occurrence=%d epoch=%d guard=%v applied=%v initialized=%v pending=%+v",
			session.restorationWire().current, core.Load, core.PhaseScenes.occurrence, session.restorationWire().sensorEpoch,
			proof.validateStoryPublication(session, core), activity.storyApplied[proof.loadID], core.ClientSceneInitialized, core.PendingMissionSceneLoad)
		session.mu.Unlock()
		t.Fatal("same-admission frozen retry after early Current", err)
	}
	if session.selectedCore.Load.GoalPhase != 2 || activity.game.Snapshot().State["phase"] != "foundry" {
		t.Fatal("successful whole-write retry bypassed native load completion")
	}
	join := NewSelectedAccountRequest(session.serviceToken, SAJoinRequest, nil, 0)
	roiRaidFoundryRequestIngress(t, session, startupLoadRequest(join, 3, proof.target))
	roiRaidFoundryRequestIngress(t, session, startupLoadRequest(join, 0, proof.target))
	if activity.game.Snapshot().State["phase"] != "foundry" {
		t.Fatal("pre-write target F12 was loaned to the subsequently written manager")
	}
	roiRaidFoundryRequestIngress(t, session, roiCampaignNativePlayerFeedback(t, session, 24, 1, true))
	if activity.game.Snapshot().State["phase"] != "nest" {
		t.Fatal("early Current could not finish through the ordinary completed load")
	}
}

func TestROIRaidFoundryRequestFailedLoadRejectsExcursionAndReconnect(t *testing.T) {
	for _, mode := range []string{"excursion", "reconnect"} {
		t.Run(mode, func(t *testing.T) {
			trial := roiRaidFoundryRequestTrial(t, nil)
			activity, session := trial.activity, trial.sessions[1]
			request := roiRaidFoundryNestRequest(session)
			// Settle generic C15 replication first, then fail this adapter's
			// distinct load transaction through the actual serialized writer.
			if handled, err := session.handleSelectedAccountCore(t.Context(), request); !handled || err != nil {
				t.Fatal("generic sparse request receipt", handled, err)
			}
			if err := session.flushSelectedAccountPublication(t.Context(), session.selectedCore); err != nil {
				t.Fatal(err)
			}
			trial.connections[1].fail.Store(true)
			activity.mu.Lock()
			err := activity.input(t.Context(), session, request)
			activity.mu.Unlock()
			if !errors.Is(err, io.ErrClosedPipe) {
				t.Fatal("expected actual load whole-write failure", err)
			}
			session.mu.Lock()
			core := session.selectedCore
			proof := getActivityExtension[roiRaidFoundryRequest](&core.extensions)
			if proof == nil {
				session.mu.Unlock()
				t.Fatal("failed load lost received intent")
			}
			var frozen *missionPublicationReceipt
			for _, batch := range activity.storyPending[proof.loadID].batches {
				frozen = batch.receipt
			}
			if mode == "reconnect" {
				replacement := *core
				replacement.extensions = activityExtensions{}
				session.selectedCore = &replacement
				session.resourceJoinGeneration++
			} else {
				current := bubbleReference{Index: 184, Ordinal: 184, Hash: EmptyDefinitionHash}
				session.restorationWire().setCurrent(&current)
				core.PhaseScenes.observeCurrent(current)
				core.observeMissionSceneCurrent(session)
			}
			session.mu.Unlock()
			trial.connections[1].fail.Store(false)
			if err := session.validateMissionPublication(frozen); err == nil {
				t.Fatal("stale frozen load retained write authority after", mode)
			}
			activity.mu.Lock()
			err = activity.reconcileROIRaidFoundryRequest(t.Context(), session)
			activity.mu.Unlock()
			if err != nil || activity.storyPending[proof.loadID] != nil || frozen.written.Load() || !frozen.retired.Load() ||
				activity.game.Snapshot().State["phase"] != "foundry" {
				t.Fatal("stale failed load did not retire without completion", mode, err)
			}
		})
	}
}

func TestROIRaidFoundryRequestCannotBorrowStalePlayerOrCurrentExcursion(t *testing.T) {
	for _, mode := range []string{"stale-player", "unrelated-current-return", "changed-admission", "changed-join", "replacement-core"} {
		t.Run(mode, func(t *testing.T) {
			trial := roiRaidFoundryRequestTrial(t, nil)
			session := trial.sessions[1]
			roiRaidFoundryRequestIngress(t, session, roiRaidFoundryNestRequest(session))
			switch mode {
			case "unrelated-current-return":
				for _, index := range []int32{184, 168} {
					roiRaidFoundryRequestIngress(t, session, roiRaidFoundryAuthorityRequest(session, worldAuthority{
						Current: &worldReference{bubbleReference: bubbleReference{Index: index, Ordinal: index, Hash: EmptyDefinitionHash}}}))
				}
			case "changed-admission":
				session.mu.Lock()
				session.selectedCore.combatAdmissionIdentity[0] ^= 1
				session.mu.Unlock()
			case "changed-join":
				session.mu.Lock()
				session.resourceJoinGeneration++
				session.mu.Unlock()
			case "replacement-core":
				session.mu.Lock()
				replacement := *session.selectedCore
				replacement.extensions = activityExtensions{}
				session.selectedCore = &replacement
				session.mu.Unlock()
			}
			if mode == "changed-join" || mode == "replacement-core" {
				// These stale admission controls must not be replayed through the
				// authenticated service lease. Reconcile the replacement directly.
				trial.activity.mu.Lock()
				err := trial.activity.reconcileROIRaidFoundryRequest(t.Context(), session)
				trial.activity.mu.Unlock()
				if err != nil {
					t.Fatal(err)
				}
			} else {
				if mode == "stale-player" {
					// Numeric sequences may legitimately restart in a written
					// new manager. This stale report still belongs to the old map.
					roiRaidFoundryRequestIngress(t, session, roiRaidFoundryAuthorityRequest(session, worldAuthority{
						Current: &worldReference{bubbleReference: bubbleReference{Index: 192, Ordinal: 192, Hash: roiRaidNestEntranceHash}}}))
					join := NewSelectedAccountRequest(session.serviceToken, SAJoinRequest, nil, 0)
					target := WorldLoadReference{Unknown00: 1, Index: 192, Hash: roiRaidNestEntranceHash}
					roiRaidFoundryRequestIngress(t, session, startupLoadRequest(join, 3, target))
					roiRaidFoundryRequestIngress(t, session, startupLoadRequest(join, 0, target))
					roiRaidFoundryRequestIngress(t, session, roiCampaignNativePlayerFeedback(t, session, 21, 100, true))
				} else {
					roiRaidFoundryCompleteRequest(t, trial, 6, true)
				}
			}
			if trial.activity.game.Snapshot().State["phase"] != "foundry" {
				t.Fatal("stale manager/Current/player proof completed Foundry", mode)
			}
		})
	}
}

func TestROIRaidFoundryRequestFailedLoadKeepsFrozenBytesAndNoCompletion(t *testing.T) {
	activity, session, connection, written := roiRaidStationWriterFixture(t)
	snapshot := activity.game.Snapshot()
	snapshot.State["phaseCleared"] = true
	foundry := snapshot.State["foundry"].(map[string]any)
	foundry["stage"], foundry["stations"] = "retreat", []any{float64(4), float64(4), float64(4)}
	// This companion fixture exposes serialized batches for partial-write
	// comparison; the tests above exercise the complete selected-account path.
	store := &roiRaidPillarFixtureStore{seen: make(map[string]bool)}
	store.state = mustROIRaidFoundrySnapshot(t, snapshot)
	runtime, err := game.OpenDefinition(t.Context(), snapshot.ID, snapshot.Owner, game.ROIRaidDefinition(), store)
	if err != nil {
		t.Fatal(err)
	}
	activity.game = runtime
	session.mu.Lock()
	session.restorationWire().current.Ordinal = 168
	session.restorationWire().requested = &bubbleReference{Index: 192, Ordinal: 192, Hash: roiRaidNestEntranceHash}
	session.selectedCore.observeMissionSceneCurrent(session)
	session.mu.Unlock()
	connection.fail = true
	request := roiRaidFoundryNestRequest(session)
	err = activity.roiRaidFoundryRequestInput(t.Context(), session, request)
	if !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal("expected real failed load write", err)
	}
	first := <-written
	proof := getActivityExtension[roiRaidFoundryRequest](&session.selectedCore.extensions)
	if proof == nil || session.selectedCore.Load.Goal.Index == 192 || activity.storyApplied[proof.loadID] ||
		activity.game.Snapshot().State["phase"] != "foundry" {
		t.Fatal("failed whole write committed the requested load or phase")
	}
	connection.fail = false
	if err := activity.reconcileROIRaidFoundryRequest(t.Context(), session); err != nil {
		t.Fatal(err)
	}
	retried := <-written
	if len(first) != len(retried) {
		t.Fatal("frozen load retry changed row count")
	}
	for index := range first {
		if !bytes.Equal(first[index].payload, retried[index].payload) {
			t.Fatal("failed load retry regenerated its frozen bytes", index)
		}
	}
	if !activity.storyApplied[proof.loadID] || session.selectedCore.Load.Goal.Index != 192 ||
		activity.game.Snapshot().State["phase"] != "foundry" {
		t.Fatal("written retry did not retain separate request/completion lifetimes")
	}
}

func mustROIRaidFoundrySnapshot(t *testing.T, snapshot game.Snapshot) []byte {
	t.Helper()
	data, err := json.Marshal(snapshot)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func roiRaidFoundryCapturedNestRequest(t *testing.T, session *Session) SelectedAccountRequest {
	t.Helper()
	data, err := os.ReadFile("../../../progress_logs/ps4-port/roi-raid-foundry-native-nest-request.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Source struct {
			Frame  int
			SHA256 string `json:"body_sha256"`
		}
		Request struct {
			Kind SelectedAccountKind
			Body string `json:"body_hex"`
		}
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	body, err := hex.DecodeString(fixture.Request.Body)
	if err != nil || len(body) != 13 || fixture.Source.Frame != 3418 ||
		fmt.Sprintf("%x", sha256.Sum256(body)) != fixture.Source.SHA256 || fixture.Request.Kind != SAClientAuthoritativeDataUpdate {
		t.Fatal("independent native pipe request fixture changed", err)
	}
	authority, ok := decodeWorldAuthority(body)
	if !ok || authority.Current != nil || !roiRaidFoundryNestReference(authority.Requested) {
		t.Fatalf("native sparse request differs from the typed adjacent reference: requested=%+v authority=%+v", authority.Requested, authority)
	}
	return NewSelectedAccountRequest(session.serviceToken, fixture.Request.Kind, body, 0)
}
