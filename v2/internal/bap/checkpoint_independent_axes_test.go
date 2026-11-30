package bap

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"testing"
)

type checkpointAxisPacket struct {
	Frame int
	Kind  SelectedAccountKind
	Body  string `json:"schema_body_hex"`
}

func checkpointAxisSamples(t *testing.T) [][]checkpointAxisPacket {
	t.Helper()
	data, err := os.ReadFile("../../../testdata/research/ps3/analysis/20261009-checkpoint-release/will-independent-axes.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Samples []struct{ Packets []checkpointAxisPacket }
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	var samples [][]checkpointAxisPacket
	for _, sample := range fixture.Samples {
		samples = append(samples, sample.Packets)
	}
	if len(samples) != 2 {
		t.Fatal("missing independent native samples")
	}
	return samples
}

func checkpointAxisAuthority(t *testing.T, packet checkpointAxisPacket) worldAuthority {
	t.Helper()
	body, err := hex.DecodeString(packet.Body)
	if err != nil {
		t.Fatal(err)
	}
	authority, ok := decodeWorldAuthority(body)
	if !ok {
		t.Fatalf("invalid native C15 frame%d", packet.Frame)
	}
	return authority
}

func checkpointAxisContext(t *testing.T, packets []checkpointAxisPacket) (sceneCheckpoint, checkpointLive) {
	t.Helper()
	var ref worldReference
	for _, packet := range packets {
		if packet.Kind != SAClientAuthoritativeDataUpdate {
			continue
		}
		authority := checkpointAxisAuthority(t, packet)
		if authority.Requested != nil && authority.Requested.Index >= 0 {
			ref = *authority.Requested
			break
		}
	}
	if ref.Index != 72 || ref.Ordinal != 72 {
		t.Fatal("native fixture lost exact Will Current72")
	}
	_, live := checkpointTestContext(t)
	live.Membership.Members[2].Index = ref.Index
	live.SceneEpoch, live.SensorEpoch, live.WaitForPlayer = 2, 0, true
	state, err := armSceneCheckpoint(checkpointScenePolicy{Index: ref.Index}, "strike.checkpoint.retry", "terrestrial", 2, 0, ref, "native-will-death")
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

func checkpointAxisApply(t *testing.T, state *sceneCheckpoint, live *checkpointLive, report checkpointReport) checkpointPlan {
	t.Helper()
	plan, err := state.advance(*live, report, checkpointTestScene)
	if err != nil {
		t.Fatal(err)
	}
	applyCheckpointPlan(live, plan)
	*state = plan.Next
	return plan
}

func TestCheckpointNativeIndependentAxes(t *testing.T) {
	t.Parallel()
	for index, packets := range checkpointAxisSamples(t) {
		t.Run(fmt.Sprint(index), func(t *testing.T) {
			state, live := checkpointAxisContext(t, packets)
			for _, packet := range packets {
				var report checkpointReport
				switch packet.Kind {
				case SAClientAuthoritativeDataUpdate:
					authority := checkpointAxisAuthority(t, packet)
					report.Authority = &authority
				case 0x20:
					body, err := hex.DecodeString(packet.Body)
					if err != nil {
						t.Fatal(err)
					}
					mask, err := parseEntityAuthorityMask(body, false)
					if err != nil || mask.SourceMapSlot != 9 {
						t.Fatal("foreign release", err)
					}
					report.Released, report.Purged = true, true
				default:
					t.Fatal("unexpected fixture kind")
				}
				plan := checkpointAxisApply(t, &state, &live, report)
				for _, action := range plan.Actions {
					if action.Retry != nil {
						t.Fatal("native reports bypassed fresh player")
					}
				}
			}
			phase, _, err := decodeCheckpointExtra(state.observed.ResetState)
			if err != nil || phase != 3 {
				t.Fatal("lost native Extra3", err)
			}
			want := 3
			if index == 1 {
				want = 4
			}
			if state.step != want {
				t.Fatalf("step%d want%d", state.step, want)
			}
			if index == 0 && state.playerReadyAck {
				t.Fatal("Extra3 bypassed Goal0/current convergence")
			}
		})
	}
}

func TestCheckpointPendingResetPhasesConverge(t *testing.T) {
	t.Parallel()
	packets := checkpointAxisSamples(t)[0]
	var start, rejoin worldAuthority
	for _, packet := range packets {
		if packet.Frame == 1042 {
			start = checkpointAxisAuthority(t, packet)
		}
		if packet.Frame == 1053 {
			rejoin = checkpointAxisAuthority(t, packet)
		}
	}
	for _, phase := range []int8{3, 4} {
		for _, earlyStep := range []int{1, 2, 3} {
			for _, order := range checkpointAxisOrders() {
				t.Run(fmt.Sprintf("extra%d/step%d/order%v", phase, earlyStep, order), func(t *testing.T) {
					state, live := checkpointAxisContext(t, packets)
					checkpointAxisApply(t, &state, &live, checkpointReport{Authority: &start})
					readyReset := worldAuthority{ResetState: checkpointExtraFields(2, state.resetUnknown01, state.resetStartTickWire)}
					if earlyStep >= 2 {
						checkpointAxisApply(t, &state, &live, checkpointReport{Authority: &readyReset, Released: true, Purged: true})
					}
					if earlyStep == 3 {
						checkpointAxisApply(t, &state, &live, checkpointReport{Authority: &rejoin})
					}
					pending := worldAuthority{ResetState: checkpointExtraFields(phase, state.resetUnknown01, state.resetStartTickWire)}
					plan := checkpointAxisApply(t, &state, &live, checkpointReport{Authority: &pending})
					if len(plan.Actions) != 0 || state.step != earlyStep {
						t.Fatal("pending reset published before convergence")
					}
					for _, duplicate := range []worldAuthority{pending, readyReset, start} {
						plan := checkpointAxisApply(t, &state, &live, checkpointReport{Authority: &duplicate})
						if len(plan.Actions) != 0 {
							t.Fatal("duplicate replayed action")
						}
					}
					if earlyStep == 1 {
						checkpointAxisApply(t, &state, &live, checkpointReport{Released: true, Purged: true})
					}
					if earlyStep < 3 {
						checkpointAxisApply(t, &state, &live, checkpointReport{Authority: &rejoin})
					}
					if state.step != 3 {
						t.Fatal("missing delivered acquire")
					}
					current := state.current
					empty := worldReference{bubbleReference: bubbleReference{Ordinal: -1, Index: -1, Hash: EmptyDefinitionHash}}
					ready := int8(5)
					parts := []worldAuthority{{SliceTransitionState: checkpointGoalFields(0, state.current, state.sliceReferenceUnknown00, state.sliceTransitionStartTickWire)}, {Current: &current}, {Requested: &empty}, {State: &ready}}
					scenes := 0
					for n, i := range order {
						plan := checkpointAxisApply(t, &state, &live, checkpointReport{Authority: &parts[i]})
						for _, action := range plan.Actions {
							if action.Kind == "scene" {
								scenes++
							}
							if action.Retry != nil {
								t.Fatal("retry before player")
							}
						}
						if n < 3 && state.step != 3 {
							t.Fatal("incomplete axes restored scene")
						}
					}
					if state.step != 4 || !state.playerReadyAck || scenes != 1 {
						t.Fatal("convergence lost retained reset phase")
					}
					duplicate := checkpointAxisApply(t, &state, &live, checkpointReport{Authority: &pending})
					if len(duplicate.Actions) != 0 {
						t.Fatal("duplicate reset ACK")
					}
					live.WaitForPlayer = false
					resume := checkpointAxisApply(t, &state, &live, checkpointReport{})
					wantStep := 5
					if phase == 4 {
						wantStep = 6
					}
					if state.step != wantStep || resume.Actions[1].Retry == nil {
						t.Fatal("fresh player did not resume retained phase")
					}
				})
			}
		}
	}
}

func checkpointAxisOrders() [][]int {
	var orders [][]int
	for a := range 4 {
		for b := range 4 {
			for c := range 4 {
				for d := range 4 {
					if a != b && a != c && a != d && b != c && b != d && c != d {
						orders = append(orders, []int{a, b, c, d})
					}
				}
			}
		}
	}
	return orders
}

func TestCheckpointGoalProgressIndependentOfPendingReset(t *testing.T) {
	t.Parallel()
	packets := checkpointAxisSamples(t)[0]
	start := checkpointAxisAuthority(t, packets[0])
	var rejoin worldAuthority
	for _, packet := range packets {
		if packet.Frame == 1053 {
			rejoin = checkpointAxisAuthority(t, packet)
		}
	}
	for _, phase := range []int8{3, 4} {
		for _, resetFirst := range []bool{false, true} {
			t.Run(fmt.Sprintf("extra%d/reset-first%t", phase, resetFirst), func(t *testing.T) {
				state, live := checkpointAxisContext(t, packets)
				checkpointAxisApply(t, &state, &live, checkpointReport{Authority: &start})
				pending := worldAuthority{ResetState: checkpointExtraFields(phase, state.resetUnknown01, state.resetStartTickWire)}
				goal2 := worldAuthority{SliceTransitionState: checkpointGoalFields(2, state.current, state.sliceReferenceUnknown00, state.sliceTransitionStartTickWire)}
				parts := []worldAuthority{goal2, pending}
				if resetFirst {
					parts[0], parts[1] = parts[1], parts[0]
				}
				for _, part := range parts {
					plan := checkpointAxisApply(t, &state, &live, checkpointReport{Authority: &part})
					if len(plan.Actions) != 0 {
						t.Fatal("independent Goal2/reset bypassed release")
					}
				}
				withdraw := checkpointAxisApply(t, &state, &live, checkpointReport{Released: true, Purged: true})
				goal, _, err := decodeCheckpointGoal(withdraw.Actions[1].Membership.Slots[0].Authority.SliceTransitionState, state.current)
				if err != nil || goal != 2 {
					t.Fatal("withdrawal changed witnessed Goal2", err)
				}
				checkpointAxisApply(t, &state, &live, checkpointReport{Authority: &rejoin})
				current := state.current
				empty := worldReference{bubbleReference: bubbleReference{Ordinal: -1, Index: -1, Hash: EmptyDefinitionHash}}
				ready := int8(5)
				converged := worldAuthority{Current: &current, Requested: &empty, State: &ready, SliceTransitionState: checkpointGoalFields(0, state.current, state.sliceReferenceUnknown00, state.sliceTransitionStartTickWire)}
				checkpointAxisApply(t, &state, &live, checkpointReport{Authority: &converged})
				if state.step != 4 || !state.playerReadyAck {
					t.Fatal("lost independent convergence")
				}
				for _, lower := range []worldAuthority{goal2, start, rejoin} {
					plan := checkpointAxisApply(t, &state, &live, checkpointReport{Authority: &lower})
					if len(plan.Actions) != 0 {
						t.Fatal("lower axis snapshot replayed output")
					}
				}
				goal, _, err = decodeCheckpointGoal(state.observed.SliceTransitionState, state.current)
				if err != nil || goal != 0 {
					t.Fatal("lower snapshot erased Goal0")
				}
				if !checkpointReference(state.observed.Current, state.current) || state.observed.Requested.Index != -1 || *state.observed.State != 5 {
					t.Fatal("lower full snapshot erased delivered Current convergence")
				}
				for _, bad := range []worldAuthority{
					{ResetState: checkpointExtraFields(2, state.resetUnknown01, state.resetStartTickWire+1)},
					{SliceTransitionState: checkpointGoalFields(2, state.current, state.sliceReferenceUnknown00, state.sliceTransitionStartTickWire+1)},
					{SliceTransitionState: checkpointGoalFields(2, state.current, state.sliceReferenceUnknown00+1, state.sliceTransitionStartTickWire)},
					{Flags: resourcePointer(state.generation + 1)},
				} {
					plan, err := state.advance(live, checkpointReport{Authority: &bad}, checkpointTestScene)
					if err == nil || len(plan.Actions) != 0 {
						t.Fatal("dedup concealed foreign operation")
					}
				}
			})
		}
	}
}

func TestCheckpointResetPhasesRequireInitialProof(t *testing.T) {
	t.Parallel()
	packets := checkpointAxisSamples(t)[0]
	for _, phase := range []int8{0, 3, 4, 5} {
		state, live := checkpointAxisContext(t, packets)
		before := state
		unproved := worldAuthority{ResetState: checkpointExtraFields(phase, 1, 0x80001340)}
		plan, err := state.advance(live, checkpointReport{Authority: &unproved}, checkpointTestScene)
		if err == nil || len(plan.Actions) != 0 || !reflect.DeepEqual(before, state) {
			t.Fatalf("unproved phase%d admitted", phase)
		}
	}
}

func TestCheckpointAxisInterleavingsWaitForOwnedReleaseAndAcquire(t *testing.T) {
	t.Parallel()
	const (
		reset2 = iota
		reset3
		reset4
		goal2
		goal3
		released
		purged
	)
	packets := checkpointAxisSamples(t)[0]
	start := checkpointAxisAuthority(t, packets[0])
	var rejoin worldAuthority
	for _, packet := range packets {
		if packet.Frame == 1053 {
			rejoin = checkpointAxisAuthority(t, packet)
		}
	}
	orders := checkpointAxisInterleavings([][]int{{reset2, reset3, reset4}, {goal2, goal3}, {released}, {purged}})
	if len(orders) != 420 {
		t.Fatal("incomplete axis interleaving coverage", len(orders))
	}
	for _, order := range orders {
		t.Run(fmt.Sprint(order), func(t *testing.T) {
			state, live := checkpointAxisContext(t, packets)
			checkpointAxisApply(t, &state, &live, checkpointReport{Authority: &start})
			withdrawals, acquisitions := 0, 0
			for _, event := range order {
				var report checkpointReport
				switch event {
				case reset2, reset3, reset4:
					report.Authority = &worldAuthority{ResetState: checkpointExtraFields(int8(event-reset2+2), state.resetUnknown01, state.resetStartTickWire)}
				case goal2, goal3:
					delta := rejoin
					delta.ResetState = nil
					delta.SliceTransitionState = checkpointGoalFields(int8(event-goal2+2), state.current, state.sliceReferenceUnknown00, state.sliceTransitionStartTickWire)
					report.Authority = &delta
				case released:
					report.Released = true
				case purged:
					report.Purged = true
				}
				plan := checkpointAxisApply(t, &state, &live, report)
				for _, action := range plan.Actions {
					switch action.Kind {
					case "withdraw":
						withdrawals++
					case "acquire":
						acquisitions++
					case "scene", "retry":
						t.Fatal("axes published scene/gameplay before Current convergence")
					}
				}
				if acquisitions > 0 && (!state.released || !state.purged || !state.extraReady) {
					t.Fatal("acquire bypassed owned readiness")
				}
				duplicate := checkpointAxisApply(t, &state, &live, report)
				if len(duplicate.Actions) != 0 {
					t.Fatal("retransmission repeated axis output")
				}
			}
			if state.step != 3 || withdrawals != 1 || acquisitions != 1 || state.playerReadyAck {
				t.Fatal("legal interleaving failed to converge once")
			}
			phase, _, err := decodeCheckpointExtra(state.observed.ResetState)
			if err != nil || phase != 4 {
				t.Fatal("lost highest reset phase")
			}
			current := state.current
			empty := worldReference{bubbleReference: bubbleReference{Ordinal: -1, Index: -1, Hash: EmptyDefinitionHash}}
			ready := int8(5)
			complete := worldAuthority{Current: &current, Requested: &empty, State: &ready, SliceTransitionState: checkpointGoalFields(0, state.current, state.sliceReferenceUnknown00, state.sliceTransitionStartTickWire), ResetState: checkpointExtraFields(4, state.resetUnknown01, state.resetStartTickWire)}
			checkpointAxisApply(t, &state, &live, checkpointReport{Authority: &complete})
			if state.step != 4 || !state.playerReadyAck {
				t.Fatal("coalesced readiness lost pending axes")
			}
		})
	}
}

// Enumerate orderings that retain each native machine's internal phase order,
// while release/purge reports may be delayed independently of either machine.
func checkpointAxisInterleavings(chains [][]int) [][]int {
	var orders [][]int
	var visit func([]int, []int)
	visit = func(prefix, positions []int) {
		complete := true
		for index, chain := range chains {
			if positions[index] >= len(chain) {
				continue
			}
			complete = false
			next := append([]int(nil), positions...)
			next[index]++
			visit(append(append([]int(nil), prefix...), chain[positions[index]]), next)
		}
		if complete {
			orders = append(orders, prefix)
		}
	}
	visit(nil, make([]int, len(chains)))
	return orders
}

func TestCheckpointGoalCompletionRequiresDeliveredAcquire(t *testing.T) {
	t.Parallel()
	packets := checkpointAxisSamples(t)[0]
	start := checkpointAxisAuthority(t, packets[0])
	for _, release := range []bool{false, true} {
		state, live := checkpointAxisContext(t, packets)
		checkpointAxisApply(t, &state, &live, checkpointReport{Authority: &start})
		pending := worldAuthority{ResetState: checkpointExtraFields(4, state.resetUnknown01, state.resetStartTickWire)}
		checkpointAxisApply(t, &state, &live, checkpointReport{Authority: &pending, Released: release})
		current := state.current
		ready := int8(5)
		premature := worldAuthority{Current: &current, State: &ready, SliceTransitionState: checkpointGoalFields(0, state.current, state.sliceReferenceUnknown00, state.sliceTransitionStartTickWire)}
		plan, err := state.advance(live, checkpointReport{Authority: &premature}, checkpointTestScene)
		if err == nil || len(plan.Actions) != 0 {
			t.Fatal("Goal0 bypassed delivered acquisition")
		}
	}
}

func TestCheckpointLowerFullSnapshotPreservesPartialReadiness(t *testing.T) {
	t.Parallel()
	packets := checkpointAxisSamples(t)[0]
	start := checkpointAxisAuthority(t, packets[0])
	var rejoin worldAuthority
	for _, packet := range packets {
		if packet.Frame == 1053 {
			rejoin = checkpointAxisAuthority(t, packet)
		}
	}
	for _, goalFirst := range []bool{false, true} {
		t.Run(fmt.Sprintf("goal-first%t", goalFirst), func(t *testing.T) {
			state, live := checkpointAxisContext(t, packets)
			checkpointAxisApply(t, &state, &live, checkpointReport{Authority: &start})
			checkpointAxisApply(t, &state, &live, checkpointReport{Authority: &rejoin, Released: true, Purged: true})
			reset := worldAuthority{ResetState: checkpointExtraFields(4, state.resetUnknown01, state.resetStartTickWire)}
			checkpointAxisApply(t, &state, &live, checkpointReport{Authority: &reset})
			current := state.current
			empty := worldReference{bubbleReference: bubbleReference{Ordinal: -1, Index: -1, Hash: EmptyDefinitionHash}}
			ready := int8(5)
			goal0 := worldAuthority{SliceTransitionState: checkpointGoalFields(0, state.current, state.sliceReferenceUnknown00, state.sliceTransitionStartTickWire)}
			parts := []worldAuthority{{Current: &current}, {Requested: &empty}, {State: &ready}}
			if goalFirst {
				checkpointAxisApply(t, &state, &live, checkpointReport{Authority: &goal0})
				parts = parts[:2]
			}
			for _, part := range parts {
				checkpointAxisApply(t, &state, &live, checkpointReport{Authority: &part})
			}
			lower := rejoin
			lower.SliceTransitionState = checkpointGoalFields(2, state.current, state.sliceReferenceUnknown00, state.sliceTransitionStartTickWire)
			axisFree := rejoin
			axisFree.ResetState, axisFree.SliceTransitionState = nil, nil
			for _, old := range []worldAuthority{lower, rejoin, axisFree} {
				plan := checkpointAxisApply(t, &state, &live, checkpointReport{Authority: &old})
				if state.step != 3 || !checkpointReference(state.observed.Current, state.current) || state.observed.Requested.Index != -1 {
					t.Fatal("old full snapshot erased partial convergence")
				}
				for _, action := range plan.Actions {
					if action.Kind == "scene" || action.Kind == "retry" {
						t.Fatal("old snapshot resumed gameplay")
					}
					if action.Membership != nil {
						authority := action.Membership.Slots[0].Authority
						if !checkpointReference(authority.Current, state.current) || authority.Requested.Index != -1 {
							t.Fatal("sparse echo reinstated unloaded tuple")
						}
					}
				}
			}
			last := goal0
			if goalFirst {
				last = worldAuthority{State: &ready}
			}
			checkpointAxisApply(t, &state, &live, checkpointReport{Authority: &last})
			if state.step != 4 || !state.playerReadyAck {
				t.Fatal("missing final field did not converge")
			}
		})
	}
	// A coalesced fresh world tuple must still merge when its reset phase is
	// below the independently retained phase4; only regressions are suppressed.
	state, live := checkpointAxisContext(t, packets)
	checkpointAxisApply(t, &state, &live, checkpointReport{Authority: &start})
	checkpointAxisApply(t, &state, &live, checkpointReport{Authority: &rejoin, Released: true, Purged: true})
	reset := worldAuthority{ResetState: checkpointExtraFields(4, state.resetUnknown01, state.resetStartTickWire)}
	checkpointAxisApply(t, &state, &live, checkpointReport{Authority: &reset})
	current := state.current
	empty := worldReference{bubbleReference: bubbleReference{Ordinal: -1, Index: -1, Hash: EmptyDefinitionHash}}
	ready := int8(5)
	fresh := worldAuthority{Current: &current, Requested: &empty, State: &ready, ResetState: rejoin.ResetState, SliceTransitionState: checkpointGoalFields(0, state.current, state.sliceReferenceUnknown00, state.sliceTransitionStartTickWire)}
	checkpointAxisApply(t, &state, &live, checkpointReport{Authority: &fresh})
	if state.step != 4 || !state.playerReadyAck {
		t.Fatal("lower reset suppressed fresh Goal/current tuple")
	}
}

func TestCheckpointNewOperationDiscardsReadyTuple(t *testing.T) {
	t.Parallel()
	packets := checkpointAxisSamples(t)[1]
	state, live := checkpointAxisContext(t, packets)
	for _, packet := range packets {
		if packet.Kind != SAClientAuthoritativeDataUpdate {
			continue
		}
		authority := checkpointAxisAuthority(t, packet)
		checkpointAxisApply(t, &state, &live, checkpointReport{Authority: &authority, Released: true, Purged: true})
	}
	if state.step != 4 || !state.playerReadyAck {
		t.Fatal("missing prior ready operation")
	}
	session := checkpointSession{state: &state}
	session.cancel()
	if session.state != nil {
		t.Fatal("cancel retained readiness")
	}
	fresh, err := armSceneCheckpoint(checkpointScenePolicy{Index: state.current.Index}, state.retryType, state.scene, live.SceneEpoch, live.SensorEpoch, state.current, "new-owned-death")
	if err != nil {
		t.Fatal(err)
	}
	if fresh.haveExtra || fresh.haveGoal || fresh.playerReadyAck || fresh.observed.Current != nil || fresh.observed.Requested != nil || fresh.observed.State != nil {
		t.Fatal("new arm inherited ready tuple")
	}
	plan, err := fresh.begin(live, checkpointTestScene)
	if err != nil {
		t.Fatal(err)
	}
	applyCheckpointPlan(&live, plan)
	fresh = plan.Next
	noNewEvidence, err := fresh.advance(live, checkpointReport{Released: true, Purged: true}, checkpointTestScene)
	if err != nil || len(noNewEvidence.Actions) != 0 || noNewEvidence.Next.step != 1 {
		t.Fatal("old readiness satisfied new operation", err)
	}
}

func TestCheckpointReadyTupleValidatesEmptyIdentityBeforeRetention(t *testing.T) {
	t.Parallel()
	state, live := checkpointNRejoined(t)
	current := state.current
	empty := worldReference{bubbleReference: bubbleReference{Ordinal: -1, Index: -1, Hash: EmptyDefinitionHash}}
	ready := int8(5)
	complete := worldAuthority{Current: &current, Requested: &empty, State: &ready, SliceTransitionState: checkpointGoalFields(0, state.current, state.sliceReferenceUnknown00, state.sliceTransitionStartTickWire), ResetState: checkpointExtraFields(4, state.resetUnknown01, state.resetStartTickWire)}
	live.WaitForPlayer = true
	checkpointAxisApply(t, &state, &live, checkpointReport{Authority: &complete})
	for _, alter := range []func(*worldReference){func(ref *worldReference) { ref.Hash++ }, func(ref *worldReference) { ref.Ordinal = 0 }, func(ref *worldReference) { ref.Index = -2 }} {
		bad := empty
		alter(&bad)
		delta := worldAuthority{Requested: &bad}
		plan, err := state.advance(live, checkpointReport{Authority: &delta}, checkpointTestScene)
		if err == nil || len(plan.Actions) != 0 {
			t.Fatal("retention concealed unsupported empty reference")
		}
	}
}
