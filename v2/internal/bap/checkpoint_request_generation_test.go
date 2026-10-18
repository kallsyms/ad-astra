package bap

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"reflect"
	"testing"
)

func queenCheckpointRequestRetry(t *testing.T) worldAuthority {
	t.Helper()
	raw, err := os.ReadFile("testdata/queen-checkpoint-same-target-retry.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Prefix string `json:"source_prefix_sha256"`
		Frame  int
		Body   string `json:"body_hex"`
		SHA    string `json:"body_sha256"`
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	body, err := hex.DecodeString(fixture.Body)
	if err != nil || fixture.Prefix != "6f0bf1beabfa62540a4f045795963867127836492f616f886c2f8b1751c3a0c4" || fixture.Frame != 1764 {
		t.Fatal("native request retry provenance changed", err)
	}
	sum := sha256.Sum256(body)
	if hex.EncodeToString(sum[:]) != fixture.SHA {
		t.Fatal("native request retry body changed")
	}
	d, ok := decodeWorldAuthority(body)
	if !ok || len(d.Identity) != 0 || len(d.IdentityArrays) != 0 || d.Current != nil || d.OtherFlags != nil ||
		len(d.ResetState) != 0 || len(d.SliceTransitionState) != 0 || d.Flags == nil || *d.Flags != 7 || d.State == nil || *d.State != 2 ||
		d.Requested == nil || d.Requested.Index != 32 || d.Requested.Ordinal != 32 || d.Requested.Hash != 0xee9a1f90 ||
		d.Requested.Peer == nil || d.Requested.Peer.Role != 0 || d.Requested.Peer.Owner != 0 || len(d.Requested.Peer.Record) != 0 {
		t.Fatal("native retry no longer has its exact safe same-target shape")
	}
	return d
}

func TestCheckpointRequestGenerationCapturedRetry(t *testing.T) {
	trial := newCheckpointAvailabilityTrial(t)
	trial.status(t, 3)
	d := queenCheckpointRequestRetry(t)
	request := snapshotAuthorityRequest(trial.primary, d)
	if err := trial.primary.handleSelectedAccount(trial.primary.lifetime, Plaintext{Payload: request.Marshal()}); err != nil {
		t.Fatal("actual same-target retry rejected", err)
	}
	member := trial.outgoingTarget(t)
	if member.Ready || member.GroupStates[0] != 7 {
		t.Fatal("actual retry did not publish unavailable target with request generation7")
	}
	trial.requireAcquiredOnly(t)
	trial.status(t, 3)
	member = trial.outgoingTarget(t)
	if !member.Ready || member.GroupStates[0] != 7 {
		t.Fatal("sparse State3 lost the acknowledged retry generation")
	}
	trial.requireAcquiredOnly(t)
}

func TestCheckpointRequestGenerationSparseWrapAndCoalesced(t *testing.T) {
	state, live, tuple := queenCheckpointWithdrawn(t)
	tuple.State = resourcePointer(int8(3))
	checkpointAxisApply(t, &state, &live, checkpointReport{Authority: &tuple})
	for _, generation := range []byte{7, 255, 1} {
		// Flags-only is an explicit sparse/coalescing control. Native stores an
		// independent optional byte; Queen23 itself sent State2 with Flags7.
		d := worldAuthority{Flags: &generation, ResetState: append([]byte(nil), state.observed.ResetState...)}
		plan := checkpointAxisApply(t, &state, &live, checkpointReport{Authority: &d})
		if len(plan.Actions) != 1 || plan.Actions[0].Kind != "membership" || state.generation != generation {
			t.Fatal("generation-only report did not publish one membership")
		}
		member := plan.Actions[0].Membership.Members[2]
		if !member.Ready || member.GroupStates[live.Group] != generation {
			t.Fatal("generation-only update changed Ready or lost latest byte")
		}
		duplicate := checkpointAxisApply(t, &state, &live, checkpointReport{Authority: &d})
		if len(duplicate.Actions) != 0 {
			t.Fatal("coalesced generation retransmission repeated output")
		}
	}
}

func TestCheckpointRequestGenerationRejectsUnsupportedScope(t *testing.T) {
	for _, invalid := range []string{"before-acquire", "nonempty-current", "foreign-request", "scene-epoch", "sensor-epoch", "reset-identity", "goal-identity", "zero-generation", "state5"} {
		t.Run(invalid, func(t *testing.T) {
			state, live, tuple := queenCheckpointWithdrawn(t)
			tuple.State = resourcePointer(int8(3))
			if invalid != "before-acquire" {
				checkpointAxisApply(t, &state, &live, checkpointReport{Authority: &tuple})
			} else {
				checkpointAxisApply(t, &state, &live, checkpointReport{Authority: &worldAuthority{Flags: resourcePointer(byte(6))}})
			}
			d := queenCheckpointRequestRetry(t)
			switch invalid {
			case "nonempty-current":
				d.Current = cloneWorldReference(&worldReference{bubbleReference: state.current.bubbleReference})
			case "foreign-request":
				d.Requested.Index++
			case "scene-epoch":
				live.SceneEpoch++
			case "sensor-epoch":
				live.SensorEpoch++
			case "reset-identity":
				d.ResetState = checkpointExtraFields(2, state.resetUnknown01, state.resetStartTickWire+1)
			case "goal-identity":
				d.SliceTransitionState = checkpointGoalFields(3, state.current, state.sliceReferenceUnknown00, state.sliceTransitionStartTickWire+1)
			case "zero-generation":
				d.Flags = resourcePointer(byte(0))
			case "state5":
				d.State = resourcePointer(int8(5))
			}
			before := state
			plan, err := state.advance(live, checkpointReport{Authority: &d}, checkpointTestScene)
			if err == nil || len(plan.Actions) != 0 || !reflect.DeepEqual(before, state) {
				t.Fatal("unsupported generation change escaped exact acquired request scope", err)
			}
		})
	}
}

func TestCheckpointRequestGenerationFrozenWriteLifetime(t *testing.T) {
	for _, outcome := range []string{"retry", "cancel", "replacement"} {
		t.Run(outcome, func(t *testing.T) {
			state, live, tuple := queenCheckpointWithdrawn(t)
			tuple.State = resourcePointer(int8(3))
			checkpointAxisApply(t, &state, &live, checkpointReport{Authority: &tuple})
			d := queenCheckpointRequestRetry(t)
			plan, err := state.advance(live, checkpointReport{Authority: &d}, checkpointTestScene)
			if err != nil || len(plan.Actions) != 1 || plan.Actions[0].Kind != "membership" {
				t.Fatal("actual retry did not prepare one membership", err)
			}
			checkpoint, activity, session, ctx := checkpointWipeSession(t)
			checkpoint.state = &state
			committed, ok := decodeTowerMembership(live.Membership.marshal())
			if !ok {
				t.Fatal("invalid acquired membership")
			}
			session.selectedCore.Membership = committed
			wire := session.restorationWire()
			wire.members, wire.sensorEpoch, wire.revision = live.Membership.Members, state.epoch, live.Membership.Revision
			wire.current, wire.requested = &state.observed.Current.bubbleReference, &state.current.bubbleReference
			beforeState, beforeLoad := *checkpoint.state, session.selectedCore.Load
			beforeMembership := append([]byte(nil), session.selectedCore.Membership.marshal()...)
			conn := session.conn.(*storyPartialWriteConn)
			conn.fail = true
			done := make(chan error, 1)
			go func() { done <- checkpoint.deliver(ctx, activity, session, plan) }()
			failed := nextStoryBatch(t, ctx, session)
			if err := finishStoryBatch(session, failed); !errors.Is(err, io.ErrClosedPipe) {
				t.Fatal(err)
			}
			if err := waitStartupDelivery(t, ctx, done); !errors.Is(err, io.ErrClosedPipe) {
				t.Fatal(err)
			}
			retained := checkpoint.pending
			if retained == nil || !reflect.DeepEqual(*checkpoint.state, beforeState) ||
				!reflect.DeepEqual(session.selectedCore.Load, beforeLoad) ||
				!reflect.DeepEqual(session.selectedCore.Membership.marshal(), beforeMembership) || retained.batch.receipt.written.Load() {
				t.Fatal("partial retry write committed request generation or readiness")
			}
			conn.fail = false
			if outcome == "cancel" {
				checkpoint.cancel()
				if err := checkpoint.flush(ctx, activity, session); err != nil || len(session.outbound) != 0 ||
					!reflect.DeepEqual(session.selectedCore.Membership.marshal(), beforeMembership) {
					t.Fatal("cancelled request generation was published", err)
				}
				return
			}
			if outcome == "replacement" {
				replacement := gameplayClockTestCore()
				session.selectedCore = replacement
				before := append([]byte(nil), replacement.Membership.marshal()...)
				if err := checkpoint.flush(ctx, activity, session); !errors.Is(err, errStoryStreamPending) || len(session.outbound) != 0 ||
					!reflect.DeepEqual(replacement.Membership.marshal(), before) || session.closed.Load() {
					t.Fatal("old request-generation receipt changed replacement admission", err)
				}
				return
			}
			go func() { done <- checkpoint.flush(ctx, activity, session) }()
			retry := nextStoryBatch(t, ctx, session)
			if checkpoint.pending != retained || !reflect.DeepEqual(failed.messages, retry.messages) {
				t.Fatal("retry changed exact pending receipt or frozen wire bytes")
			}
			if err := finishStoryBatch(session, retry); err != nil {
				t.Fatal(err)
			}
			if err := waitStartupDelivery(t, ctx, done); err != nil {
				t.Fatal(err)
			}
			member := session.selectedCore.Membership.Members[2]
			if checkpoint.pending != nil || checkpoint.state.generation != 7 || checkpoint.state.step != 3 || checkpoint.state.playerReadyAck || member.Ready || member.GroupStates[0] != 7 {
				t.Fatal("whole retry receipt lost generation or fabricated convergence")
			}
			live.Membership.Members, live.Membership.Revision = wire.members, wire.revision
			d.ResetState = append([]byte(nil), checkpoint.state.observed.ResetState...)
			duplicate, err := checkpoint.state.advance(live, checkpointReport{Authority: &d}, checkpointTestScene)
			if err != nil || len(duplicate.Actions) != 0 {
				t.Fatal("coalesced retry repeated output after its whole receipt", err)
			}
		})
	}
}
