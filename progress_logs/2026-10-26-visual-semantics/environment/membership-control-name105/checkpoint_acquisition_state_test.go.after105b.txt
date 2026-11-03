package bap

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"reflect"
	"testing"
)

type queenCheckpointPacket struct {
	Frame      int
	Kind       string
	BodyHex    string `json:"body_hex"`
	BodySHA256 string `json:"body_sha256"`
}

func queenCheckpointPackets(t *testing.T) []queenCheckpointPacket {
	t.Helper()
	data, err := os.ReadFile("testdata/queen-checkpoint-acquisition.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct{ Records []queenCheckpointPacket }
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	var frames []int
	for _, packet := range fixture.Records {
		frames = append(frames, packet.Frame)
	}
	if !reflect.DeepEqual(frames, []int{1602, 1605, 1618, 1624, 1631, 1634, 1644}) {
		t.Fatal("captured Queen sequence changed", frames)
	}
	return fixture.Records
}

func (packet queenCheckpointPacket) report(t *testing.T) checkpointReport {
	t.Helper()
	body, err := hex.DecodeString(packet.BodyHex)
	if err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256(body)
	if hex.EncodeToString(digest[:]) != packet.BodySHA256 {
		t.Fatal("captured body changed", packet.Frame)
	}
	switch packet.Kind {
	case "0x15":
		authority, ok := decodeWorldAuthority(body)
		if !ok {
			t.Fatal("captured C15 did not decode", packet.Frame)
		}
		return checkpointReport{Authority: &authority}
	case "0x20":
		mask, err := parseEntityAuthorityMask(body, false)
		if err != nil || mask.SourceMapSlot != 4 || mask.Entities != [entityMaskBytes]byte{} {
			t.Fatal("captured release lost its exact empty source4 mask", err)
		}
		// This owned C20 permits the direct S18 purge; no C19 was captured.
		return checkpointReport{Released: true, Purged: true}
	default:
		t.Fatal("unexpected captured request", packet.Kind)
		return checkpointReport{}
	}
}

func queenCheckpointContext(t *testing.T) (sceneCheckpoint, checkpointLive) {
	t.Helper()
	requested := queenCheckpointPackets(t)[2].report(t).Authority.Requested
	if requested == nil || requested.Index != 32 || requested.Ordinal != 32 || requested.Hash != 0xee9a1f90 {
		t.Fatal("captured Queen target changed")
	}
	_, live := checkpointTestContext(t)
	live.Membership.Members[2].Index = 32
	live.SceneEpoch, live.SensorEpoch, live.WaitForPlayer = 2, 0, true
	state, err := armSceneCheckpoint(checkpointScenePolicy{Index: 32}, "strike.checkpoint.retry", "citadel", 2, 0, *requested, "native-queen-death")
	if err != nil {
		t.Fatal(err)
	}
	plan, err := state.begin(live, checkpointTestScene)
	if err != nil {
		t.Fatal(err)
	}
	applyCheckpointPlan(&live, plan)
	return plan.Next, live
}

func queenCheckpointAcquisitions(plan checkpointPlan) int {
	count := 0
	for _, action := range plan.Actions {
		if action.Kind == "acquire" {
			count++
		}
	}
	return count
}

func TestCheckpointQueenCapturedAcquisitionStates(t *testing.T) {
	for _, skipStateThree := range []bool{false, true} {
		t.Run(fmt.Sprintf("firstState4=%t", skipStateThree), func(t *testing.T) {
			state, live := queenCheckpointContext(t)
			acquisitions := 0
			for _, packet := range queenCheckpointPackets(t) {
				if skipStateThree && packet.Frame == 1634 {
					continue
				}
				report := packet.report(t)
				if report.Authority != nil && report.Authority.State != nil && *report.Authority.State == 2 {
					t.Fatal("fixture gained the missing State2 sample")
				}
				plan := checkpointAxisApply(t, &state, &live, report)
				acquisitions += queenCheckpointAcquisitions(plan)
				for _, action := range plan.Actions {
					if action.Kind == "scene" || action.Retry != nil {
						t.Fatal("captured acquisition bypassed Goal0/fresh player")
					}
				}
				if packet.Frame < 1634 && acquisitions != 0 {
					t.Fatal("acquired before explicit native status", packet.Frame)
				}
				if queenCheckpointAcquisitions(plan) != 0 {
					if acquisitions != 1 || len(plan.Actions) != 2 || plan.Actions[0].Kind != "acquire" {
						t.Fatal("acquisition was not one complete acquire/membership plan")
					}
					load, err := ParseMembershipLoadState(plan.Actions[1].Membership.Load)
					if err != nil || load.Phase != 2 || load.GoalPhase != 3 || load.Goal.Index != 32 || load.Goal.Hash != 0xee9a1f90 || load.Unknown04 != state.publicationClock {
						t.Fatal("acquisition changed the frozen load/target/clock", load, err)
					}
				}
			}
			if acquisitions != 1 || state.step != 3 || state.playerReadyAck || state.generation != 6 {
				t.Fatal("native acquisition remained stranded or resumed early", acquisitions, state)
			}
		})
	}
}

// Establish the captured operation/release, then withdraw with Extra2 alone.
// The following field splits are explicit synthetic ordering variations.
func queenCheckpointWithdrawn(t *testing.T) (sceneCheckpoint, checkpointLive, worldAuthority) {
	t.Helper()
	state, live := queenCheckpointContext(t)
	packets := queenCheckpointPackets(t)
	for _, packet := range packets[:2] {
		checkpointAxisApply(t, &state, &live, packet.report(t))
	}
	request := packets[2].report(t).Authority
	reset := worldAuthority{ResetState: request.ResetState}
	checkpointAxisApply(t, &state, &live, checkpointReport{Authority: &reset})
	empty := packets[3].report(t).Authority.Current
	if state.step != 2 || empty == nil || !checkpointEmptyReference(empty) {
		t.Fatal("missing captured withdrawal/empty Current")
	}
	return state, live, worldAuthority{Requested: request.Requested, Flags: request.Flags, Current: empty, SliceTransitionState: request.SliceTransitionState}
}

func TestCheckpointAcquisitionStateSplitAndCoalesced(t *testing.T) {
	orders := checkpointAxisInterleavings([][]int{{0}, {1}, {2}, {3}, {4}})
	for _, nativeState := range []int8{2, 3, 4} {
		for index, order := range orders {
			t.Run(fmt.Sprintf("state%d/split%d", nativeState, index), func(t *testing.T) {
				state, live, tuple := queenCheckpointWithdrawn(t)
				parts := []worldAuthority{{State: &nativeState}, {Current: tuple.Current}, {Requested: tuple.Requested}, {Flags: tuple.Flags}, {SliceTransitionState: tuple.SliceTransitionState}}
				for position, field := range order {
					plan := checkpointAxisApply(t, &state, &live, checkpointReport{Authority: &parts[field]})
					want := 0
					if position == len(order)-1 {
						want = 1
					}
					if queenCheckpointAcquisitions(plan) != want {
						t.Fatal("partial tuple acquired or complete tuple stalled", order, position)
					}
				}
				if state.step != 3 || state.playerReadyAck {
					t.Fatal("split acquisition bypassed the fresh player")
				}
			})
		}
		t.Run(fmt.Sprintf("state%d/coalesced", nativeState), func(t *testing.T) {
			state, live, tuple := queenCheckpointWithdrawn(t)
			tuple.State = &nativeState
			plan := checkpointAxisApply(t, &state, &live, checkpointReport{Authority: &tuple})
			if queenCheckpointAcquisitions(plan) != 1 || state.step != 3 {
				t.Fatal("coalesced acquisition stalled")
			}
		})
	}
}

func TestCheckpointAcquisitionStateKeepsBoundaries(t *testing.T) {
	names := []string{"nil-state", "state-1", "state0", "state1", "state5", "state6", "no-current", "nonempty-current", "foreign-empty", "no-request", "foreign-request", "no-flags", "no-release", "no-purge", "scene-epoch", "sensor-epoch", "goal-tick", "goal-reference", "reset-tick", "generation"}
	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			state, live, tuple := queenCheckpointWithdrawn(t)
			value := int8(3)
			tuple.State = &value
			switch name {
			case "nil-state":
				tuple.State = nil
			case "state-1":
				value = -1
			case "state0":
				value = 0
			case "state1":
				value = 1
			case "state5":
				value = 5
			case "state6":
				value = 6
			case "no-current":
				tuple.Current = nil
			case "nonempty-current":
				tuple.Current = &state.current
			case "foreign-empty":
				current := *tuple.Current
				current.Hash++
				tuple.Current = &current
			case "no-request":
				tuple.Requested = nil
			case "foreign-request":
				requested := *tuple.Requested
				requested.Hash++
				tuple.Requested = &requested
			case "no-flags":
				tuple.Flags = nil
			case "no-release":
				state.step, state.released = 1, false
			case "no-purge":
				state.purged = false
			case "scene-epoch":
				live.SceneEpoch++
			case "sensor-epoch":
				live.SensorEpoch++
			case "goal-tick":
				tuple.SliceTransitionState = checkpointGoalFields(3, state.current, state.sliceReferenceUnknown00, state.sliceTransitionStartTickWire+1)
			case "goal-reference":
				tuple.SliceTransitionState = checkpointGoalFields(3, state.current, state.sliceReferenceUnknown00+1, state.sliceTransitionStartTickWire)
			case "reset-tick":
				tuple.ResetState = checkpointExtraFields(2, state.resetUnknown01, state.resetStartTickWire+1)
			case "generation":
				flags := *tuple.Flags + 1
				state.observed.Flags = &flags
			}
			before := state
			plan, _ := state.advance(live, checkpointReport{Authority: &tuple}, checkpointTestScene)
			if queenCheckpointAcquisitions(plan) != 0 || !reflect.DeepEqual(before, state) {
				t.Fatal("unqualified tuple acquired or mutated retained state", name)
			}
		})
	}
	for _, value := range []int8{3, 4} {
		state, live := queenCheckpointContext(t)
		_, _, tuple := queenCheckpointWithdrawn(t)
		tuple.State = &value
		tuple.ResetState = checkpointExtraFields(2, 1, 0x80001b40)
		tuple.SliceTransitionState = checkpointGoalFields(2, state.current, 1, 0x80001b40)
		if plan, err := state.advance(live, checkpointReport{Authority: &tuple, Released: true, Purged: true}, checkpointTestScene); err == nil || len(plan.Actions) != 0 {
			t.Fatal("late acquisition State broadened initial phase-two admission", value)
		}
	}
}

func TestCheckpointQueenAcquisitionWholeWriteRetry(t *testing.T) {
	state, live := queenCheckpointContext(t)
	packets := queenCheckpointPackets(t)
	for _, packet := range packets[:5] {
		checkpointAxisApply(t, &state, &live, packet.report(t))
	}
	plan, err := state.advance(live, packets[5].report(t), checkpointTestScene)
	if err != nil || queenCheckpointAcquisitions(plan) != 1 {
		t.Fatal("captured State3 did not prepare acquisition", err)
	}
	checkpoint, activity, session, ctx := checkpointWipeSession(t)
	checkpoint.state, checkpoint.sourceOwner = &state, 123
	wire := session.restorationWire()
	wire.members, wire.sensorEpoch = live.Membership.Members, state.epoch
	wire.current, wire.requested = &state.observed.Current.bubbleReference, &state.current.bubbleReference
	wire.sensorOwners[4] = bubbleSensorOwner{owner: 123, generation: 1}
	before := *checkpoint.state
	beforeLoad := session.selectedCore.Load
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
		!reflect.DeepEqual(session.selectedCore.Load, beforeLoad) || checkpoint.pending.batch.receipt.written.Load() {
		t.Fatal("partial acquisition write committed planner/load state or receipt")
	}
	conn.fail = false
	go func() { done <- checkpoint.flush(ctx, activity, session) }()
	retry := nextStoryBatch(t, ctx, session)
	if !reflect.DeepEqual(failed.messages, retry.messages) {
		t.Fatal("acquisition retry changed frozen wire bytes")
	}
	if err := finishStoryBatch(session, retry); err != nil {
		t.Fatal(err)
	}
	if err := waitStartupDelivery(t, ctx, done); err != nil {
		t.Fatal(err)
	}
	if checkpoint.pending != nil || checkpoint.state.step != 3 || session.selectedCore.Load.GoalPhase != 3 ||
		!wire.sensorOwners[4].enabled || wire.sensorOwners[4].generation != 2 {
		t.Fatal("whole acquisition did not commit exactly once")
	}
	duplicate, err := checkpoint.state.advance(live, packets[5].report(t), checkpointTestScene)
	if err != nil || queenCheckpointAcquisitions(duplicate) != 0 {
		t.Fatal("duplicate State3 reacquired", err)
	}
}
