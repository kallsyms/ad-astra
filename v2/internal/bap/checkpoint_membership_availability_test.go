package bap

import (
	"bufio"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

type checkpointAvailabilityTrial struct {
	playerLifecycleTrial
	sources map[int]*Session
	packets []departedSnapshotPacket
	trace   string
	tracer  *FrameTracer
}

func newCheckpointAvailabilityTrial(t *testing.T) checkpointAvailabilityTrial {
	t.Helper()
	path := filepath.Join(t.TempDir(), "availability.jsonl")
	tracer, err := NewFrameTracer(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = tracer.Close() })
	trial, contextSource := departedSnapshotTrial(t, true, tracer)
	result := checkpointAvailabilityTrial{trial,
		map[int]*Session{1: trial.primary, 2: contextSource, 3: trial.world}, departedSnapshotPackets(t), path, tracer}
	result.replay(t, 0, 1435)
	return result
}

func (trial checkpointAvailabilityTrial) replay(t *testing.T, after, through int) {
	t.Helper()
	for _, packet := range trial.packets {
		if packet.Frame <= after || packet.Frame > through {
			continue
		}
		s := trial.sources[packet.Connection]
		if err := s.handleSelectedAccount(s.lifetime, Plaintext{Payload: packet.request(t, trial.sources).Marshal()}); err != nil {
			t.Fatalf("actual frame%d: %v", packet.Frame, err)
		}
		if packet.Frame == 1423 {
			retireSnapshotTransport(trial.sources[2])
			retireSnapshotTransport(trial.world)
		}
	}
}

func (trial checkpointAvailabilityTrial) status(t *testing.T, status int8) {
	t.Helper()
	request := snapshotAuthorityRequest(trial.primary, worldAuthority{State: &status})
	// Use the captured full envelope for3/4. Direct4 is an explicit ordering
	// variant; State2 is a typed lower-status control absent from Queen.
	frame := 0
	if status == 3 {
		frame = 1441
	} else if status == 4 {
		frame = 1456
	}
	for _, packet := range trial.packets {
		if packet.Frame == frame {
			request = packet.request(t, trial.sources)
		}
	}
	if err := trial.primary.handleSelectedAccount(trial.primary.lifetime, Plaintext{Payload: request.Marshal()}); err != nil {
		t.Fatal(err)
	}
}

func (trial checkpointAvailabilityTrial) outgoingMemberships(t *testing.T) []towerMembership {
	t.Helper()
	trial.tracer.mu.Lock()
	defer trial.tracer.mu.Unlock()
	file, err := os.Open(trial.trace)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 65536), 1<<20)
	var memberships []towerMembership
	for scanner.Scan() {
		var frame traceFrame
		if err := json.Unmarshal(scanner.Bytes(), &frame); err != nil {
			t.Fatal(err)
		}
		if frame.Direction != "server_to_client" || frame.ID != int(MsgSelectedAccountResp) {
			continue
		}
		payload, err := hex.DecodeString(frame.PayloadHex)
		if err != nil {
			t.Fatal(err)
		}
		response, err := ParseSelectedAccountResponse(payload)
		if err != nil {
			t.Fatal(err)
		}
		if response.ServiceToken != trial.primary.serviceToken || response.RowKind != SAReplicateMembership {
			continue
		}
		membership, ok := decodeTowerMembership(response.Body)
		if !ok {
			t.Fatal("invalid outgoing membership envelope")
		}
		memberships = append(memberships, membership)
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
	return memberships
}

func (trial checkpointAvailabilityTrial) outgoingTarget(t *testing.T) bubbleMember {
	t.Helper()
	var found *bubbleMember
	for _, membership := range trial.outgoingMemberships(t) {
		for _, member := range membership.Members {
			if member.Index == 32 {
				copy := member
				found = &copy
			}
		}
	}
	if found == nil {
		t.Fatal("no whole outgoing primary target membership")
	}
	return *found
}

func (trial checkpointAvailabilityTrial) requireAcquiredOnly(t *testing.T) {
	t.Helper()
	trial.activity.mu.Lock()
	defer trial.activity.mu.Unlock()
	c := &trial.activity.checkpoint
	if c.state == nil || c.state.step != 3 || c.state.playerReadyAck || c.playerReady() ||
		!c.primarySceneAcquired(trial.primary) || len(trial.events(t, "strike.checkpoint.retry")) != 0 {
		t.Fatal("member availability fabricated player readiness or checkpoint completion")
	}
	if !trial.sources[2].closed.Load() || !trial.world.closed.Load() {
		t.Fatal("availability relied on retaining an expired auxiliary")
	}
}

func TestCheckpointMembershipAvailabilityCapturedStateThree(t *testing.T) {
	t.Parallel()
	trial := newCheckpointAvailabilityTrial(t)
	trial.replay(t, 1435, 1441) // Original full C15 envelope/actual State3 body.
	member := trial.outgoingTarget(t)
	if !member.Ready || member.Owner != 1 || member.Unknown20 != 1 || member.GroupStates[0] != 6 {
		t.Fatalf("validated State3 did not publish ordinary target availability: ready=%t owner=%d unknown20=%d version=%d", member.Ready, member.Owner, member.Unknown20, member.GroupStates[0])
	}
	trial.requireAcquiredOnly(t)
}

func TestCheckpointMembershipAvailabilityDirectStateFour(t *testing.T) {
	t.Parallel()
	trial := newCheckpointAvailabilityTrial(t)
	trial.status(t, 4)
	if !trial.outgoingTarget(t).Ready {
		t.Fatal("captured State4-first ordering did not publish availability")
	}
	trial.requireAcquiredOnly(t)
}

func TestCheckpointMembershipAvailabilityTracksOnlyReceivedStatus(t *testing.T) {
	t.Parallel()
	trial := newCheckpointAvailabilityTrial(t)
	trial.status(t, 2)
	if trial.outgoingTarget(t).Ready {
		t.Fatal("State2 acquired availability without native status3/4")
	}
	trial.replay(t, 1441, 1449) // Actual Requested/Role1, no State.
	if trial.outgoingTarget(t).Ready {
		t.Fatal("omitted State changed availability")
	}
	trial.status(t, 3)
	if !trial.outgoingTarget(t).Ready {
		t.Fatal("later actual State3 did not update the acquired target")
	}
	trial.replay(t, 1441, 1449)
	if !trial.outgoingTarget(t).Ready {
		t.Fatal("omitted State erased availability")
	}
	trial.status(t, 4)
	if !trial.outgoingTarget(t).Ready {
		t.Fatal("later actual State4 erased availability")
	}
	trial.status(t, 2)
	if trial.outgoingTarget(t).Ready {
		t.Fatal("lower explicit State2 failed to reconcile ordinary availability")
	}
	trial.requireAcquiredOnly(t)
}

func TestCheckpointMembershipAvailabilityCoalescedResetStatus(t *testing.T) {
	t.Parallel()
	trial := newCheckpointAvailabilityTrial(t)
	trial.status(t, 2)
	trial.activity.mu.Lock()
	reset := append([]byte(nil), trial.activity.checkpoint.state.observed.ResetState...)
	trial.activity.mu.Unlock()
	// An explicit transport-coalescing control: same validated reset identity,
	// plus received State3. It neither changes Extra nor supplies Current.
	for _, test := range []struct {
		state  int8
		ready  bool
		writes int
	}{
		{2, false, 0},
		{3, true, 1},
		{3, true, 0},
		{4, true, 0},
		{2, false, 1},
		{2, false, 0},
		{4, true, 1},
	} {
		before := len(trial.outgoingMemberships(t))
		request := snapshotAuthorityRequest(trial.primary, worldAuthority{State: &test.state, ResetState: reset})
		if err := trial.primary.handleSelectedAccount(trial.primary.lifetime, Plaintext{Payload: request.Marshal()}); err != nil {
			t.Fatal(err)
		}
		if written := len(trial.outgoingMemberships(t)) - before; written != test.writes {
			t.Fatalf("coalesced State%d wrote%d memberships, want%d", test.state, written, test.writes)
		}
		if trial.outgoingTarget(t).Ready != test.ready {
			t.Fatalf("coalesced State%d did not reconcile target availability", test.state)
		}
	}
	trial.requireAcquiredOnly(t)
}

func TestCheckpointMembershipAvailabilityFrozenWriteRetry(t *testing.T) {
	t.Parallel()
	state, live, tuple := queenCheckpointWithdrawn(t)
	tuple.State = resourcePointer(int8(2))
	checkpointAxisApply(t, &state, &live, checkpointReport{Authority: &tuple})
	report := checkpointReport{Authority: &worldAuthority{
		State: resourcePointer(int8(3)), ResetState: append([]byte(nil), state.observed.ResetState...),
	}}
	plan, err := state.advance(live, report, checkpointTestScene)
	if err != nil || len(plan.Actions) != 1 || plan.Actions[0].Kind != "membership" {
		t.Fatal("availability change did not prepare one membership", err)
	}
	checkpoint, activity, session, ctx := checkpointWipeSession(t)
	checkpoint.state, checkpoint.sourceOwner = &state, 123
	committed, ok := decodeTowerMembership(live.Membership.marshal())
	if !ok {
		t.Fatal("invalid acquired membership")
	}
	session.selectedCore.Membership = committed
	wire := session.restorationWire()
	wire.members, wire.sensorEpoch, wire.revision = live.Membership.Members, state.epoch, live.Membership.Revision
	wire.current, wire.requested = &state.observed.Current.bubbleReference, &state.current.bubbleReference
	wire.sensorOwners[4] = bubbleSensorOwner{owner: 123, generation: 1}
	before := *checkpoint.state
	beforeLoad := session.selectedCore.Load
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
	if checkpoint.pending == nil || !reflect.DeepEqual(*checkpoint.state, before) ||
		!reflect.DeepEqual(session.selectedCore.Load, beforeLoad) ||
		!reflect.DeepEqual(session.selectedCore.Membership.marshal(), beforeMembership) || checkpoint.pending.batch.receipt.written.Load() {
		t.Fatal("partial availability write committed planner/load state or receipt")
	}
	retained := checkpoint.pending
	conn.fail = false
	go func() { done <- checkpoint.flush(ctx, activity, session) }()
	retry := nextStoryBatch(t, ctx, session)
	if checkpoint.pending != retained || !reflect.DeepEqual(failed.messages, retry.messages) {
		t.Fatal("availability retry changed the retained receipt or frozen wire bytes")
	}
	if err := finishStoryBatch(session, retry); err != nil {
		t.Fatal(err)
	}
	if err := waitStartupDelivery(t, ctx, done); err != nil {
		t.Fatal(err)
	}
	if checkpoint.pending != nil || checkpoint.state.step != 3 || *checkpoint.state.observed.State != 3 ||
		wire.sensorOwners[4].generation != 1 || checkpoint.state.playerReadyAck {
		t.Fatal("availability whole write changed acquisition or player convergence")
	}
	live.Membership.Members, live.Membership.Revision = wire.members, wire.revision
	for _, member := range session.selectedCore.Membership.Members {
		if member.Index == state.current.Index && !member.Ready {
			t.Fatal("whole availability write did not commit target readiness")
		}
	}
	duplicate, err := checkpoint.state.advance(live, report, checkpointTestScene)
	if err != nil || len(duplicate.Actions) != 0 {
		t.Fatal("whole availability receipt did not make coalesced retransmission silent", err)
	}
}
