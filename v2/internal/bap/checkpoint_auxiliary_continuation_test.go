package bap

import (
	"context"
	"reflect"
	"sync/atomic"
	"testing"
	"time"
)

// A fake transport makes fatal-close policy observable without pretending a
// genuinely failed socket can recover in-session.
type checkpointContinuationFaultConn struct {
	checkpointAuxiliaryFaultConn
	closes atomic.Uint32
}

func (c *checkpointContinuationFaultConn) Close() error {
	c.closes.Add(1)
	return nil
}

// The sanitized native Queen13 prefix supplies real admission, two delivered
// claims, source withdrawal, one Requested, and independent primary controls.
// No client input or explicit resumer is sent after the contention is released.
func queenContinuationBeforeAcquire(t *testing.T) (playerLifecycleTrial, *checkpointAuxiliaryRequested) {
	t.Helper()
	trial := queenMultipleClaimPrefixUntil(t, 1470)
	trial.activity.mu.Lock()
	proof := trial.activity.checkpoint.auxiliaryReloads[trial.world]
	trial.activity.mu.Unlock()
	if proof.requested == nil || proof.requested.applied || proof.requested.prepared != nil {
		t.Fatal("native prefix lacks unapplied one-shot before primary acquisition")
	}
	return trial, proof.requested
}

func queenContinuationAcquire(t *testing.T, trial playerLifecycleTrial) {
	t.Helper()
	request := queenMultipleClaimRequest(t, trial, 1473)
	runQueenAuxiliaryAccountRequest(t, trial.primary, request)
	trial.activity.mu.Lock()
	defer trial.activity.mu.Unlock()
	c := &trial.activity.checkpoint
	if c.state == nil || c.state.step != 3 || c.pending != nil || c.acquired == nil || !c.primarySceneAcquired(trial.primary) {
		t.Fatal("actual primary State3 did not whole-write its qualified acquisition")
	}
}

func waitQueenContinuation(t *testing.T, predicate func() bool) {
	t.Helper()
	deadline := time.NewTimer(4 * time.Second)
	defer deadline.Stop()
	tick := time.NewTicker(10 * time.Millisecond)
	defer tick.Stop()
	for {
		if predicate() {
			return
		}
		select {
		case <-tick.C:
		case <-deadline.C:
			t.Fatal("existing publication worker did not settle retained continuation")
		}
	}
}

func queenContinuationWritten(source *Session, pending *checkpointAuxiliaryRequested) bool {
	source.mu.Lock()
	defer source.mu.Unlock()
	return pending.prepared != nil && pending.prepared.written && source.selectedCore.Publication.continuation == nil
}

func TestCheckpointAuxiliaryContinuationSurvivesLockContentionWithoutInput(t *testing.T) {
	for _, busy := range []string{"requested_mutex", "activity_mutex"} {
		t.Run(busy, func(t *testing.T) {
			trial, pending := queenContinuationBeforeAcquire(t)
			before := trial.activity.game.Snapshot()
			pending.mu.Lock()
			queenContinuationAcquire(t, trial)
			// Check before unlock: the fixed worker may legitimately win as
			// soon as that mutex is released.
			trial.world.mu.Lock()
			unwritten := pending.prepared == nil && trial.world.selectedCore.Publication.continuation != nil
			trial.world.mu.Unlock()
			if !unwritten {
				pending.mu.Unlock()
				t.Fatal("preload applied despite its held intent mutex")
			}
			if busy == "activity_mutex" {
				trial.activity.mu.Lock()
				pending.mu.Unlock()
				// The outer discovery TryLock also returns immediately. Its
				// missed wake is covered by the same retained worker demand.
				if err := trial.primary.resumeCheckpointAuxiliaryRequested(t.Context()); err != nil {
					trial.activity.mu.Unlock()
					t.Fatal(err)
				}
			}
			time.Sleep(2 * selectedAccountPublicationInterval)
			trial.world.mu.Lock()
			unwritten = pending.prepared == nil
			trial.world.mu.Unlock()
			if busy == "activity_mutex" {
				trial.activity.mu.Unlock()
			} else {
				pending.mu.Unlock()
			}
			if !unwritten {
				t.Fatal("busy worker bypassed the activity/intent lock")
			}
			waitQueenContinuation(t, func() bool { return queenContinuationWritten(trial.world, pending) })
			trial.world.mu.Lock()
			core := trial.world.selectedCore
			fabricated := core.ClientSceneInitialized || !core.PeerWithdrawn || core.PhaseScenes.observed || trial.world.towerBubble.sensorOwners[4].enabled
			trial.world.mu.Unlock()
			if fabricated || !reflect.DeepEqual(before, trial.activity.game.Snapshot()) || len(trial.events(t, "strike.checkpoint.retry")) != 0 {
				t.Fatal("automatic preload fabricated Current/readiness/retry or durable mission progress")
			}
		})
	}
}

func TestCheckpointAuxiliaryContinuationWaitsForAcquireAndStopsAfterRetirement(t *testing.T) {
	for _, end := range []string{"acquire", "cancel", "source_core", "source_lease"} {
		t.Run(end, func(t *testing.T) {
			trial, pending := queenContinuationBeforeAcquire(t)
			source := trial.world
			source.mu.Lock()
			core := source.selectedCore
			ordinaryContext := core.Publication.ctx
			source.mu.Unlock()
			time.Sleep(2 * selectedAccountPublicationInterval)
			source.mu.Lock()
			waiting := core.Publication.continuation != nil && pending.prepared == nil && core.Publication.ctx == ordinaryContext
			source.mu.Unlock()
			if !waiting {
				t.Fatal("pre-acquisition wake disappeared or installed an ordinary publication context")
			}
			switch end {
			case "acquire":
				queenContinuationAcquire(t, trial)
				waitQueenContinuation(t, func() bool { return queenContinuationWritten(source, pending) })
				return
			case "cancel":
				trial.activity.mu.Lock()
				trial.activity.checkpoint.cancel()
				trial.activity.mu.Unlock()
			case "source_core":
				source.mu.Lock()
				copy := *core
				source.selectedCore = &copy
				if source.ownsCheckpointAuxiliaryContinuation(&copy, copy.Publication.continuation) {
					source.mu.Unlock()
					t.Fatal("replacement core inherited another core's wake authority")
				}
				source.mu.Unlock()
			case "source_lease":
				trial.main.mu.Lock()
				delete(trial.main.activityServiceLeases, source.id)
				trial.main.mu.Unlock()
			}
			waitQueenContinuation(t, func() bool {
				source.mu.Lock()
				defer source.mu.Unlock()
				return core.Publication.continuation == nil && core.Publication.timer == nil
			})
			source.mu.Lock()
			prepared := pending.prepared
			source.mu.Unlock()
			if prepared != nil {
				t.Fatal("retired continuation created a preload publication")
			}
		})
	}
}

func TestCheckpointAuxiliaryContinuationRetriesFrozenFailedReceipt(t *testing.T) {
	trial, pending, connection := queenAuxiliaryFailPreload(t)
	source := trial.world
	source.mu.Lock()
	prepared := pending.prepared
	rows := clonePublicationRows(prepared.rows)
	revision := source.selectedCore.Membership.Revision
	source.mu.Unlock()
	// Keep the fault active for an actual worker attempt. A fatal write still
	// closes its transport, while the same demand/receipt remains inspectable.
	waitQueenContinuation(t, func() bool { return connection.closes.Load() != 0 })
	source.mu.Lock()
	if pending.prepared != prepared || prepared.written || source.selectedCore.Membership.Revision != revision {
		source.mu.Unlock()
		t.Fatal("failed worker attempt lost or committed its frozen demand")
	}
	source.mu.Unlock()
	connection.fail.Store(false)
	// Reopen only the fake fault. This checks frozen scheduling, not real socket
	// reconnection. No resumer, heartbeat or native resend is supplied.
	waitQueenContinuation(t, func() bool { return queenContinuationWritten(source, pending) })
	source.mu.Lock()
	defer source.mu.Unlock()
	if pending.prepared != prepared || !reflect.DeepEqual(rows, prepared.rows) || source.selectedCore.Membership.Revision != revision || !source.selectedCore.PeerWithdrawn || source.selectedCore.ClientSceneInitialized {
		t.Fatal("worker rebuilt failed semantic input or admitted a scene")
	}
}

func TestCheckpointAuxiliaryContinuationQueuedWriterOwnsExactWake(t *testing.T) {
	for _, end := range []string{"valid_busy_activity", "cancel", "source_core"} {
		t.Run(end, func(t *testing.T) {
			trial := queenClaimManualSourceTrial(t)
			queenClaimServeManual(t, trial.world, queenClaimFrameRequest(t, trial, 1391))
			proof := trial.activity.checkpoint.auxiliaryReloads[trial.world]
			pending := proof.requested
			pending.mu.Lock()
			queenAuxiliaryPrimaryAcquisition(t, trial)
			pending.mu.Unlock()
			var held outboundBatch
			select {
			case held = <-trial.world.outbound:
			case <-time.After(4 * time.Second):
				t.Fatal("existing worker did not enqueue retained preload without new input")
			}
			trial.world.mu.Lock()
			prepared := pending.prepared
			queued := prepared != nil && prepared.enqueued && !prepared.written
			trial.world.mu.Unlock()
			if !queued {
				t.Fatal("not holding the worker's actual frozen preload")
			}
			fault := &checkpointContinuationFaultConn{}
			trial.world.conn = fault
			switch end {
			case "valid_busy_activity":
				trial.activity.mu.Lock()
			case "cancel":
				trial.activity.mu.Lock()
				trial.activity.checkpoint.cancel()
				trial.activity.mu.Unlock()
			case "source_core":
				trial.world.mu.Lock()
				copy := *proof.core
				trial.world.selectedCore = &copy
				trial.world.mu.Unlock()
			}
			writerContext, cancelWriter := context.WithCancel(t.Context())
			defer cancelWriter()
			writerDone := make(chan struct{})
			trial.world.outbound <- held
			go func() { defer close(writerDone); trial.world.writer(writerContext) }()
			if end == "valid_busy_activity" {
				waitQueenContinuation(t, func() bool { return queenContinuationWritten(trial.world, pending) })
				trial.activity.mu.Unlock()
				cancelWriter()
			}
			select {
			case <-writerDone:
			case <-time.After(4 * time.Second):
				t.Fatal("actual writer did not finish its exact wake batch")
			}
			trial.world.mu.Lock()
			written := prepared.written
			trial.world.mu.Unlock()
			if end == "valid_busy_activity" {
				if !written || fault.writes.Load() != 1 {
					t.Fatal("valid worker writer depended on activity lock")
				}
			} else if written || fault.writes.Load() != 0 || fault.closes.Load() != 0 {
				t.Fatal("retired queued wake wrote bytes or old waiter closed a replacement transport")
			}
		})
	}
}

func TestCheckpointAuxiliaryContinuationRealCurrentPreservesOrdinaryPublication(t *testing.T) {
	for _, failed := range []bool{false, true} {
		t.Run(map[bool]string{false: "unapplied_wake", true: "failed_prepared"}[failed], func(t *testing.T) {
			var trial playerLifecycleTrial
			var pending *checkpointAuxiliaryRequested
			if failed {
				var connection *checkpointAuxiliaryFaultConn
				trial, pending, connection = queenAuxiliaryFailPreload(t)
				connection.fail.Store(false)
			} else {
				trial, pending = queenContinuationBeforeAcquire(t)
				pending.mu.Lock()
				queenContinuationAcquire(t, trial)
				pending.mu.Unlock()
			}
			proof := trial.activity.checkpoint.auxiliaryReloads[trial.world]
			var body SchemaBitWriter
			body.WriteBit(true)
			writeWorldDelta(&body, worldAuthority{Current: &worldReference{bubbleReference: proof.peerScene()},
				Requested: &worldReference{bubbleReference: bubbleReference{Ordinal: -1, Index: -1, Hash: EmptyDefinitionHash}}, State: resourcePointer(int8(5))})
			runQueenAuxiliaryAccountRequest(t, trial.world, NewSelectedAccountRequest(trial.world.serviceToken, SAClientAuthoritativeDataUpdate, body.Bytes(), 0))
			runQueenAuxiliaryAccountRequest(t, trial.world, NewSelectedAccountRequest(trial.world.serviceToken, SASendClientHeartbeat, []byte{0}, 0))
			if err := trial.world.flushSelectedAccountPublication(trial.world.lifetime, proof.core); err != nil {
				t.Fatal("new actual Current inherited canceled wake context", err)
			}
			trial.world.mu.Lock()
			defer trial.world.mu.Unlock()
			if !pending.retired.Load() || proof.core.Publication.continuation != nil || !proof.core.ClientSceneInitialized || proof.core.PeerWithdrawn || proof.core.Publication.ctx != nil && proof.core.Publication.ctx.Err() != nil {
				t.Fatal("old wake poisoned later ordinary scene publication")
			}
		})
	}
}
