package bap

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"maps"
	"reflect"
	"testing"
	"time"
)

type boundRequestedTrial struct {
	activity                 *activityInstance
	main, primary, auxiliary *Session
	requested                SelectedAccountRequest
	primaryPackets           []checkpointAxisPacket
	manualAuxiliary          bool
}

// The existing Will fixture supplies an armed, interrupted operation. Only
// acquisition is under test here: its independent native C15/C20 bodies pass
// through the top-level handler and real whole-write receipts. No test helper
// marks primary acquisition complete, and Requested is never resent to start it.
func newBoundRequestedTrial(t *testing.T) boundRequestedTrial {
	t.Helper()
	trial := prepareBoundRequestedTrial(t, false)
	trial.withdraw(t)
	return trial
}

func prepareBoundRequestedTrial(t *testing.T, manualAuxiliary bool) boundRequestedTrial {
	t.Helper()
	if _, err := loadPackageScenes(); err != nil {
		t.Fatal(err)
	}
	a, main, primary, auxiliary := checkpointAuxiliaryTrial(t)
	packets := checkpointAxisSamples(t)[0]
	state, live := checkpointAxisContext(t, packets)
	definition, err := a.checkpointDefinition("terrestrial", "indoor")
	if err != nil {
		t.Fatal(err)
	}
	policy := a.checkpointPolicy()
	if policy == nil {
		t.Fatal("ordinary Will checkpoint policy is missing")
	}
	c := &a.checkpoint
	c.state, c.definition, c.sourceOwner = &state, definition, 23
	c.admissionCore, c.admissionGeneration = primary.selectedCore, primary.resourceJoinGeneration
	c.generate = func(scene string, _ byte) ([]byte, error) { return policy.Generate(scene) }
	wire := primary.restorationWire()
	wire.current = resourcePointer(state.current.bubbleReference)
	wire.members = append([]bubbleMember(nil), live.Membership.Members...)
	wire.sensorEpoch = live.SensorEpoch
	wire.sensorOwner = c.sourceOwner
	wire.sensorOwners[9] = bubbleSensorOwner{enabled: true, owner: c.sourceOwner, generation: 1}
	auxiliary.selectedCore.AuxiliaryScene = cloneWorldReference(&state.current)
	auxiliary.restorationWire().current = resourcePointer(state.current.bubbleReference)
	for _, session := range []*Session{main, primary, auxiliary} {
		if session.outbound == nil {
			session.outbound = make(chan outboundBatch, 8)
		}
		if session == auxiliary && manualAuxiliary {
			session.lifetime = t.Context()
			session.conn = &storyPartialWriteConn{}
			session.cryptoReady, session.crypto = true, newSessionCryptoFromPlaintext(sessionPlaintext())
		} else {
			startTriggerAdmissionWriter(t, session)
		}
	}
	_, _, requested := checkpointAuxiliaryPackets(t)
	if got := fmt.Sprintf("%x", sha256.Sum256(requested.Body)); got != "3c24d53c97cb756f19a26e21f9ca1e5b841b1de96701e6ce0e1fb67000c8a04f" {
		t.Fatal("original same-transport Will Requested body changed", got)
	}
	authority, valid := decodeWorldAuthority(requested.Body)
	if !valid || authority.Current != nil || authority.Requested == nil || authority.Requested.bubbleReference != state.current.bubbleReference ||
		authority.State == nil || *authority.State != 2 || authority.Flags == nil || *authority.Flags != 3 ||
		authority.OtherFlags != nil || len(authority.ResetState) != 0 || len(authority.SliceTransitionState) != 0 {
		t.Fatal("native Will Requested is not the exact descriptive State2 preload")
	}
	return boundRequestedTrial{a, main, primary, auxiliary, requested, packets, manualAuxiliary}
}

func (trial boundRequestedTrial) withdraw(t *testing.T) {
	t.Helper()
	leave, drain, _ := checkpointAuxiliaryPackets(t)
	// C0e consumes only its recovered 20-byte structural extent here. The
	// opaque native selector and tail words are unnecessary to this test.
	leave.Body = make([]byte, 20)
	trial.request(t, trial.auxiliary, leave)
	trial.request(t, trial.auxiliary, drain)
	c := &trial.activity.checkpoint
	if !trial.auxiliary.selectedCore.PeerWithdrawn || c.auxiliaryReloads[trial.auxiliary].socket != 2 || c.state.step != 1 {
		t.Fatal("ordinary bound source did not enter its same-transport reload")
	}
}

func (trial boundRequestedTrial) request(t *testing.T, session *Session, request SelectedAccountRequest) {
	t.Helper()
	if err := trial.requestResult(t, session, request); err != nil {
		t.Fatal(err)
	}
}

func (trial boundRequestedTrial) requestResult(t *testing.T, session *Session, request SelectedAccountRequest) error {
	t.Helper()
	done := make(chan error, 1)
	go func() { done <- session.handleSelectedAccount(session.lifetime, Plaintext{Payload: request.Marshal()}) }()
	var outbound <-chan outboundBatch
	if trial.manualAuxiliary && session == trial.auxiliary {
		outbound = session.outbound
	}
	deadline := time.NewTimer(10 * time.Second)
	defer deadline.Stop()
	for {
		select {
		case batch := <-outbound:
			// No competing writer exists in the manual variant. Validation,
			// whole-write and receipt use the ordinary transport path.
			_ = finishStoryBatch(session, batch)
		case err := <-done:
			return err
		case <-deadline.C:
			t.Fatal("bound checkpoint top-level request did not finish")
			return context.DeadlineExceeded
		}
	}
}

func (trial boundRequestedTrial) acquirePrimary(t *testing.T) error {
	t.Helper()
	var firstError error
	for _, packet := range trial.primaryPackets {
		body, err := hex.DecodeString(packet.Body)
		if err != nil {
			t.Fatal(err)
		}
		request := NewSelectedAccountRequest(trial.primary.serviceToken, packet.Kind, body, 0)
		if err := trial.requestResult(t, trial.primary, request); err != nil && firstError == nil {
			firstError = err
		}
	}
	return firstError
}

func (trial boundRequestedTrial) retain(t *testing.T) *checkpointAuxiliaryRequested {
	t.Helper()
	trial.request(t, trial.auxiliary, trial.requested)
	proof := trial.activity.checkpoint.auxiliaryReloads[trial.auxiliary]
	if proof.requested == nil || proof.requested.applied || proof.requested.prepared != nil || !trial.auxiliary.selectedCore.PeerWithdrawn {
		t.Fatal("one-shot bound Requested was discarded or published before primary acquisition")
	}
	return proof.requested
}

func TestCheckpointBoundRequestedOneShotSurvivesPrimaryAcquisition(t *testing.T) {
	trial := newBoundRequestedTrial(t)
	before := trial.activity.game.Snapshot()
	lease := trial.main.activityServiceLeases[trial.auxiliary.id]
	core := trial.auxiliary.selectedCore
	pending := trial.retain(t)
	trial.request(t, trial.auxiliary, trial.requested)
	if trial.activity.checkpoint.auxiliaryReloads[trial.auxiliary].requested != pending {
		t.Fatal("duplicate replaced the retained bound intent")
	}
	original := bytes.Clone(pending.request.Body)
	trial.requested.Body[0] ^= 1
	if !bytes.Equal(original, pending.request.Body) {
		t.Fatal("retained bound request aliases its input bytes")
	}
	trial.requested.Body[0] ^= 1
	if err := trial.acquirePrimary(t); err != nil {
		t.Fatal(err)
	}
	c := &trial.activity.checkpoint
	if c.state == nil || c.state.step != 3 || c.pending != nil || !pending.applied || pending.prepared == nil || !pending.prepared.written {
		t.Fatal("actual primary whole acquisition required resending bound Requested")
	}
	if trial.auxiliary.selectedCore != core || trial.auxiliary.activity != trial.activity || trial.auxiliary.restorationSocket != 2 ||
		trial.main.activityServiceLeases[trial.auxiliary.id] != lease || !core.PeerWithdrawn || core.ClientSceneInitialized ||
		trial.auxiliary.restorationWire().sensorOwners[9].enabled || !reflect.DeepEqual(before, trial.activity.game.Snapshot()) {
		t.Fatal("bound preload changed its admission or bypassed Current/fresh-player gates")
	}
	revision := core.Membership.Revision
	trial.request(t, trial.primary, NewSelectedAccountRequest(trial.primary.serviceToken, SASendClientHeartbeat, []byte{0}, 0))
	trial.request(t, trial.auxiliary, trial.requested)
	if core.Membership.Revision != revision || trial.activity.checkpoint.auxiliaryReloads[trial.auxiliary].requested != pending {
		t.Fatal("ordinary traffic or duplicate reapplied the completed bound preload")
	}
	trial.request(t, trial.auxiliary, checkpointReplacementCurrent(t, trial.auxiliary))
	if core.PeerWithdrawn || !core.ClientSceneInitialized || !trial.auxiliary.restorationWire().sensorOwners[9].enabled ||
		len(c.auxiliaryReloads) != 0 || trial.auxiliary.selectedCore != core {
		t.Fatal("actual source Current did not resume exactly the bound peer")
	}
}

func boundRequestedFailedPreload(t *testing.T) (boundRequestedTrial, *checkpointAuxiliaryRequested, *checkpointAuxiliaryFaultConn) {
	t.Helper()
	trial := newBoundRequestedTrial(t)
	pending := trial.retain(t)
	connection := &checkpointAuxiliaryFaultConn{}
	connection.fail.Store(true)
	trial.auxiliary.mu.Lock()
	trial.auxiliary.conn = connection
	trial.auxiliary.mu.Unlock()
	// The publication waiter reports its missing whole-write receipt. The
	// injected transport's failure counter proves the underlying half-write;
	// this handler need not preserve the writer's concrete error type.
	if err := trial.acquirePrimary(t); err == nil || connection.failures.Load() == 0 {
		t.Fatal("bound continuation did not reach its actual half-write failure", err)
	}
	if !pending.applied || pending.prepared == nil || pending.prepared.written || !trial.auxiliary.selectedCore.PeerWithdrawn ||
		trial.auxiliary.selectedCore.ClientSceneInitialized || trial.activity.checkpoint.state.step != 3 {
		t.Fatal("failed bound preload acquired a receipt or bypassed Current")
	}
	return trial, pending, connection
}

func TestCheckpointBoundRequestedPartialWriteRetainsOnePublication(t *testing.T) {
	trial, pending, connection := boundRequestedFailedPreload(t)
	core := trial.auxiliary.selectedCore
	revision := core.Membership.Revision
	rows := clonePublicationRows(pending.prepared.rows)
	connection.fail.Store(false)
	trial.request(t, trial.primary, NewSelectedAccountRequest(trial.primary.serviceToken, SASendClientHeartbeat, []byte{0}, 0))
	if !pending.prepared.written || !reflect.DeepEqual(rows, pending.prepared.rows) || core.Membership.Revision != revision ||
		!core.PeerWithdrawn || core.ClientSceneInitialized || trial.activity.checkpoint.state.step != 3 {
		t.Fatal("ordinary retry rebuilt the bound preload or admitted gameplay")
	}
}

func TestCheckpointBoundRequestedRejectsLifecycleAndForeignCurrent(t *testing.T) {
	for _, field := range []string{"State5", "OtherFlags", "reset", "goal"} {
		t.Run(field, func(t *testing.T) {
			trial := newBoundRequestedTrial(t)
			authority, _ := decodeWorldAuthority(trial.requested.Body)
			switch field {
			case "State5":
				authority.State = resourcePointer(int8(5))
			case "OtherFlags":
				authority.OtherFlags = resourcePointer(byte(1))
			case "reset":
				authority.ResetState = checkpointExtraFields(2, 1, 5)
			case "goal":
				authority.SliceTransitionState = checkpointGoalFields(3, *authority.Requested, 1, 5)
			}
			_ = trial.requestResult(t, trial.auxiliary, postResetPreloadRequest(trial.auxiliary, authority))
			if trial.activity.checkpoint.auxiliaryReloads[trial.auxiliary].requested != nil || !trial.auxiliary.selectedCore.PeerWithdrawn ||
				trial.auxiliary.selectedCore.ClientSceneInitialized || trial.activity.checkpoint.state.step != 1 {
				t.Fatal("unsupported lifecycle fields became retained preload or gameplay")
			}
		})
	}
	t.Run("same index foreign reference", func(t *testing.T) {
		trial := newBoundRequestedTrial(t)
		pending := trial.retain(t)
		if err := trial.acquirePrimary(t); err != nil {
			t.Fatal(err)
		}
		current, _ := decodeWorldAuthority(checkpointReplacementCurrent(t, trial.auxiliary).Body)
		current.Current.Hash++
		if err := trial.requestResult(t, trial.auxiliary, postResetPreloadRequest(trial.auxiliary, current)); err == nil {
			t.Fatal("different source hash was accepted as the retained peer Current")
		}
		if pending.retired.Load() || trial.activity.checkpoint.auxiliaryReloads[trial.auxiliary].requested != pending ||
			!trial.auxiliary.selectedCore.PeerWithdrawn || trial.auxiliary.selectedCore.ClientSceneInitialized {
			t.Fatal("foreign Current consumed valid bound intent or admitted gameplay")
		}
	})
}

func TestCheckpointBoundRequestedCancellationRetiresFailedReceipt(t *testing.T) {
	trial, pending, connection := boundRequestedFailedPreload(t)
	core, prepared := trial.auxiliary.selectedCore, pending.prepared
	before := trial.activity.game.Snapshot()
	trial.activity.mu.Lock()
	trial.activity.checkpoint.cancel()
	trial.activity.mu.Unlock()
	connection.fail.Store(false)
	writes := connection.writes.Load()
	trial.request(t, trial.primary, NewSelectedAccountRequest(trial.primary.serviceToken, SASendClientHeartbeat, []byte{0}, 0))
	trial.auxiliary.commitSelectedAccountPublication(&selectedAccountPublicationReceipt{ctx: t.Context(), core: core,
		generation: trial.auxiliary.resourceJoinGeneration, prepared: prepared, finished: prepared.finished})
	if !pending.retired.Load() || prepared.written || connection.writes.Load() != writes || !core.PeerWithdrawn || core.ClientSceneInitialized ||
		!reflect.DeepEqual(before, trial.activity.game.Snapshot()) {
		t.Fatal("cancellation replayed a failed bound preload or committed its old receipt")
	}
}

func TestCheckpointBoundRequestedQueuedWriterKeepsExactBoundOwner(t *testing.T) {
	for _, change := range []string{"valid_busy_activity", "cancel", "bound_role_changed", "closed_slot_replaced"} {
		t.Run(change, func(t *testing.T) {
			trial := prepareBoundRequestedTrial(t, true)
			trial.withdraw(t)
			pending := trial.retain(t)
			primaryDone := make(chan error, 1)
			go func() { primaryDone <- trial.acquirePrimary(t) }()
			var held outboundBatch
			select {
			case held = <-trial.auxiliary.outbound:
			case err := <-primaryDone:
				t.Fatal("primary returned without the retained bound preload", err)
			case <-time.After(10 * time.Second):
				t.Fatal("bound preload was not queued")
			}
			if pending.prepared == nil || !pending.prepared.enqueued || pending.prepared.written ||
				trial.auxiliary.restorationWire().sensorEpoch == 0 {
				t.Fatal("test did not hold an actual receipt from the independent bound source epoch")
			}
			connection := &checkpointAuxiliaryFaultConn{}
			trial.auxiliary.mu.Lock()
			trial.auxiliary.conn = connection
			trial.auxiliary.mu.Unlock()
			switch change {
			case "valid_busy_activity":
				trial.activity.mu.Lock()
			case "cancel":
				trial.activity.mu.Lock()
				trial.activity.checkpoint.cancel()
				trial.activity.mu.Unlock()
			case "bound_role_changed":
				trial.auxiliary.mu.Lock()
				trial.auxiliary.restorationSocket = 3
				trial.auxiliary.mu.Unlock()
			case "closed_slot_replaced":
				fresh := admitFreshPreloadServiceNamed(t, trial.main, "bound-slot-replacement")
				// The ordinary public Mothyards reference selects authored role2.
				// It must not displace a live owner; closing that owner is the
				// actual production prerequisite for replacement of this slot.
				authority := worldAuthority{Current: &worldReference{bubbleReference: bubbleReference{
					Ordinal: 56, Index: 56, Hash: EmptyDefinitionHash, Kind: 1}}}
				if err := fresh.bindStoryWorld(authority); err == nil {
					t.Fatal("new admission replaced a different live authored owner")
				}
				trial.auxiliary.closed.Store(true)
				if err := fresh.bindStoryWorld(authority); err != nil {
					t.Fatal(err)
				}
				if fresh.activity != trial.activity || fresh.restorationSocket != 2 || trial.activity.sockets[1] != fresh {
					t.Fatal("ordinary closed-owner replacement did not bind the actual authored slot")
				}
			}
			// Exercise Session.writer, including the queued receipt's scope,
			// rather than calling the ownership predicate directly.
			writerContext, cancelWriter := context.WithCancel(t.Context())
			writerDone := make(chan struct{})
			trial.auxiliary.outbound <- held
			go func() { defer close(writerDone); trial.auxiliary.writer(writerContext) }()
			select {
			case err := <-held.done:
				if change == "valid_busy_activity" {
					trial.activity.mu.Unlock()
					if err != nil || connection.writes.Load() != 1 || !pending.prepared.written {
						t.Fatal("valid bound writer needed the activity lock", err)
					}
				} else if err == nil || connection.writes.Load() != 0 || pending.prepared.written {
					t.Fatal("retired bound writer sent bytes or committed its old receipt", err)
				}
			case <-time.After(10 * time.Second):
				if change == "valid_busy_activity" {
					trial.activity.mu.Unlock()
				}
				cancelWriter()
				t.Fatal("actual bound writer did not resolve the held publication")
			}
			cancelWriter()
			<-writerDone
			select {
			case err := <-primaryDone:
				if change == "valid_busy_activity" && err != nil {
					t.Fatal(err)
				}
			case <-time.After(10 * time.Second):
				t.Fatal("original primary continuation did not finish")
			}
		})
	}
}

func TestCheckpointBoundRequestedFollowsCompletedSourcePublication(t *testing.T) {
	trial := prepareBoundRequestedTrial(t, false)
	old := trial.auxiliary.selectedCore
	key := old.lifetimeSensorKey()
	command := storySensorCommand{Role: 2, Registry: key.Key, Name: "lifetime", Family: 16,
		State: initialActivityLifetimeState(ActivityLifetimePlaying)}
	trial.activity.mu.Lock()
	err := trial.activity.projectStoryCommands(t.Context(), "bound-before-withdrawal", []storySensorCommand{command})
	applied := trial.activity.storyApplied["bound-before-withdrawal"]
	remaining := len(trial.activity.storyPending)
	trial.activity.mu.Unlock()
	if err != nil || !applied || remaining != 0 || old.MissionPublishing {
		t.Fatal("real source publication did not finish its receipt before withdrawal", err)
	}
	trial.withdraw(t)
	fresh := trial.auxiliary.selectedCore
	if fresh == old || fresh.MissionPublishing || fresh.DeferredMissionSnapshot != nil {
		t.Fatal("same-transport withdrawal inherited old source publication demand")
	}
	pending := trial.retain(t)
	if err := trial.acquirePrimary(t); err != nil {
		t.Fatal(err)
	}
	if !pending.applied || pending.prepared == nil || !pending.prepared.written || !fresh.PeerWithdrawn || fresh.ClientSceneInitialized {
		t.Fatal("completed prior source publication prevented one-shot acquisition or bypassed Current")
	}
}

// This is the callback API's defensive pre-apply contract on an active bound
// core. It does not assert that a publisher can exist on the fresh withdrawn
// checkpoint core; normal withdrawal constructs that core without one.
func TestCheckpointBoundRequestedCallbackDefersToActiveSourcePublisher(t *testing.T) {
	trial := prepareBoundRequestedTrial(t, false)
	core := trial.auxiliary.selectedCore
	connection := &checkpointAuxiliaryFaultConn{}
	connection.fail.Store(true)
	trial.auxiliary.mu.Lock()
	trial.auxiliary.conn = connection
	trial.auxiliary.mu.Unlock()
	key := core.lifetimeSensorKey()
	command := storySensorCommand{Role: 2, Registry: key.Key, Name: "lifetime", Family: 16,
		State: initialActivityLifetimeState(ActivityLifetimePlaying)}
	const publicationID = "active-bound-callback-contract"
	trial.activity.mu.Lock()
	err := trial.activity.projectStoryCommands(t.Context(), publicationID, []storySensorCommand{command})
	plan := trial.activity.storyPending[publicationID]
	trial.activity.mu.Unlock()
	if err == nil || connection.failures.Load() == 0 || plan == nil || !core.MissionPublishing || core.PeerWithdrawn {
		t.Fatal("test did not establish an actual failed publisher on an active bound source", err)
	}
	membership := cloneMembershipDelta(core.Membership)
	scene := cloneWorldReference(core.AuxiliaryScene)
	visited := maps.Clone(core.VisitedScenes)
	sensors := maps.Clone(core.VisitedSensors)
	authority := maps.Clone(core.MissionAuthority)
	deferred := core.DeferredMissionSnapshot
	writes := connection.writes.Load()
	callbackCalled := false
	handled, err := trial.auxiliary.handleSelectedAccountCoreWithAuthorityPublication(t.Context(), trial.requested,
		func([]SelectedAccountResponse) error { callbackCalled = true; return nil })
	if !handled || err != errCheckpointAuxiliaryPublicationBusy || callbackCalled || connection.writes.Load() != writes ||
		!reflect.DeepEqual(membership, core.Membership) || !reflect.DeepEqual(scene, core.AuxiliaryScene) ||
		!reflect.DeepEqual(visited, core.VisitedScenes) || !reflect.DeepEqual(sensors, core.VisitedSensors) ||
		!reflect.DeepEqual(authority, core.MissionAuthority) || deferred != core.DeferredMissionSnapshot {
		t.Fatal("callback changed source semantics before its publisher completed", err)
	}
	connection.fail.Store(false)
	trial.activity.mu.Lock()
	err = trial.activity.projectStoryCommands(t.Context(), publicationID, []storySensorCommand{command})
	applied := trial.activity.storyApplied[publicationID]
	remaining := len(trial.activity.storyPending)
	trial.activity.mu.Unlock()
	if err != nil || !applied || remaining != 0 || core.MissionPublishing {
		t.Fatal("defensive callback guard disturbed the original source publication retry", err)
	}
}
