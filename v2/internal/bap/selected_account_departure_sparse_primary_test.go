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

func capturedSparsePrimaryDeparture(t *testing.T, session *Session) [2]SelectedAccountRequest {
	t.Helper()
	blob, err := os.ReadFile("testdata/crota-primary-sparse-departure-tail.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		SourceSHA string `json:"source_sha256"`
		Records   []struct {
			Frame int
			Kind  SelectedAccountKind `json:"selected_account_kind"`
			Body  string              `json:"inner_hex"`
			SHA   string              `json:"inner_sha256"`
		}
	}
	if err := json.Unmarshal(blob, &fixture); err != nil {
		t.Fatal(err)
	}
	if fixture.SourceSHA != "da4199435bf4744985e27c856fe71086097ef8f935c0fc677f32125b8f647c9d" || len(fixture.Records) != 2 {
		t.Fatal("actual sparse primary departure provenance changed")
	}
	var requests [2]SelectedAccountRequest
	for index, row := range fixture.Records {
		body, err := hex.DecodeString(row.Body)
		if err != nil {
			t.Fatal(err)
		}
		digest := sha256.Sum256(body)
		if row.Frame != 1964+index || hex.EncodeToString(digest[:]) != row.SHA {
			t.Fatal("actual departure bytes/order changed")
		}
		requests[index] = NewSelectedAccountRequest(session.serviceToken, row.Kind, body, 0)
	}
	if requests[0].Kind != SAPeerLeaveRequest || requests[1].Kind != SAClientAuthoritativeDataUpdate ||
		len(requests[0].Body) != 20 || len(requests[1].Body) != 14 {
		t.Fatal("actual C0e/C15 envelope changed")
	}
	return requests
}

func TestDepartedPrimaryConsumesCapturedSparseWithdrawalSilently(t *testing.T) {
	activity, primary, _ := primaryLootPickupContext(t)
	requests := capturedSparsePrimaryDeparture(t, primary)
	core := primary.selectedCore
	if handled, err := primary.handleDepartedSelectedAccountTail(requests[1]); handled || err != nil {
		t.Fatal("live admission was handled as departed cleanup", handled, err)
	}
	runDepartureAccountRequest(t, primary, requests[0])
	receipt := primary.selectedDeparture
	if primary.selectedCore != nil || primary.resourceJoin != nil || receipt == nil || receipt.owner != primary.associatedMain() {
		t.Fatal("whole actual C0e did not establish the owned departure receipt")
	}
	before := activity.game.Snapshot()
	membership, err := json.Marshal(core.Membership)
	if err != nil {
		t.Fatal(err)
	}
	world := append([]byte(nil), core.World.Marshal()...)
	for range 2 {
		runDepartureAccountRequest(t, primary, requests[1])
	}
	afterMembership, err := json.Marshal(core.Membership)
	if err != nil {
		t.Fatal(err)
	}
	if primary.selectedCore != nil || primary.resourceJoin != nil || primary.selectedDeparture != receipt || primary.closed.Load() ||
		!reflect.DeepEqual(activity.game.Snapshot(), before) || string(membership) != string(afterMembership) ||
		!reflect.DeepEqual(world, core.World.Marshal()) {
		t.Fatal("sparse terminal feedback restored authority or changed the retired world")
	}
}

func TestDepartedPrimarySparseWithdrawalPreservesOwnerAndGenerationGuards(t *testing.T) {
	for _, trial := range []struct {
		name   string
		change func(*Session, *SelectedAccountRequest)
	}{
		{"wrong_token", func(_ *Session, req *SelectedAccountRequest) { req.ServiceToken[0] ^= 1 }},
		{"closed_owner", func(s *Session, _ *SelectedAccountRequest) { s.selectedDeparture.owner.closed.Store(true) }},
		{"new_selection", func(s *Session, _ *SelectedAccountRequest) {
			if _, err := s.selectedDeparture.owner.resourceActivity.selectActivity(towerActivity); err != nil {
				panic(err)
			}
		}},
		{"replacement_generation", func(s *Session, _ *SelectedAccountRequest) { s.resourceJoinGeneration++ }},
		{"service_not_owned", func(s *Session, _ *SelectedAccountRequest) { s.resourceServiceOwned = false }},
	} {
		t.Run(trial.name, func(t *testing.T) {
			activity, primary, _ := primaryLootPickupContext(t)
			requests := capturedSparsePrimaryDeparture(t, primary)
			runDepartureAccountRequest(t, primary, requests[0])
			before := activity.game.Snapshot()
			trial.change(primary, &requests[1])
			if handled, err := primary.handleDepartedSelectedAccountTail(requests[1]); !handled || err == nil {
				t.Fatal("foreign or retired lifetime accepted sparse cleanup", handled, err)
			}
			if primary.selectedCore != nil || !reflect.DeepEqual(activity.game.Snapshot(), before) {
				t.Fatal("rejected sparse tail changed gameplay")
			}
		})
	}
}

func TestDepartedPrimarySparseWithdrawalRefusesAuthorityLeaves(t *testing.T) {
	for _, trial := range []struct {
		name   string
		change func(*worldAuthority)
	}{
		{"no_current", func(a *worldAuthority) { a.Current = nil }},
		{"live_current", func(a *worldAuthority) { a.Current.Index = 32 }},
		{"current_peer", func(a *worldAuthority) { a.Current.Peer = &worldPeer{Owner: 99} }},
		{"current_extra", func(a *worldAuthority) { a.Current.Extra = resourcePointer(byte(0)) }},
		{"new_requested", func(a *worldAuthority) { a.Requested = &worldReference{bubbleReference: bubbleReference{Index: 32}} }},
		{"requested_peer", func(a *worldAuthority) { copy := *a.Current; copy.Peer = &worldPeer{Owner: 99}; a.Requested = &copy }},
		{"missing_flags", func(a *worldAuthority) { a.Flags = nil }},
		{"nonzero_flags", func(a *worldAuthority) { a.Flags = resourcePointer(byte(1)) }},
		{"nonzero_other_flags", func(a *worldAuthority) { a.OtherFlags = resourcePointer(byte(1)) }},
		{"nonzero_state", func(a *worldAuthority) { a.State = resourcePointer(int8(1)) }},
		{"identity", func(a *worldAuthority) { a.Identity[0] = 0 }},
		{"reset", func(a *worldAuthority) { a.ResetState = make([]byte, 6) }},
		{"slice_transition", func(a *worldAuthority) { a.SliceTransitionState = make([]byte, 11) }},
	} {
		t.Run(trial.name, func(t *testing.T) {
			requests := capturedSparsePrimaryDeparture(t, &Session{})
			authority, ok := decodeWorldAuthority(requests[1].Body)
			if !ok || !terminalDepartedPrimaryWithdrawal(requests[1].Body) {
				t.Fatal("original sparse delta did not qualify")
			}
			trial.change(&authority)
			var writer SchemaBitWriter
			writer.WriteBit(true)
			writeWorldDelta(&writer, authority)
			if terminalDepartedPrimaryWithdrawal(writer.Bytes()) {
				t.Fatal("nonterminal or unobserved hybrid shape qualified")
			}
		})
	}
}

func TestDepartedPrimaryWithdrawalZeroOrAbsentDeltaLeavesAreInert(t *testing.T) {
	requests := capturedSparsePrimaryDeparture(t, &Session{})
	for optional := 0; optional < 8; optional++ {
		name := fmt.Sprintf("requested_%t_state_%t_other_flags_%t", optional&1 != 0, optional&2 != 0, optional&4 != 0)
		t.Run(name, func(t *testing.T) {
			authority, ok := decodeWorldAuthority(requests[1].Body)
			if !ok {
				t.Fatal("actual captured delta did not decode")
			}
			authority.Requested, authority.State, authority.OtherFlags = nil, nil, nil
			if optional&1 != 0 {
				copy := *authority.Current
				authority.Requested = &copy
			}
			if optional&2 != 0 {
				authority.State = resourcePointer(int8(0))
			}
			if optional&4 != 0 {
				authority.OtherFlags = resourcePointer(byte(0))
			}
			var writer SchemaBitWriter
			writer.WriteBit(true)
			writeWorldDelta(&writer, authority)
			if !terminalDepartedPrimaryWithdrawal(writer.Bytes()) {
				t.Fatal("zero or absent optional delta leaves were treated as authority")
			}
		})
	}
}

func TestDepartedPrimarySparseWithdrawalRequiresWholeLeaveWrite(t *testing.T) {
	primary, core, ctx := pendingWithdrawalForTest(t)
	primary.role = "activity"
	core.Publication.pending.globals = []SelectedAccountResponse{NewSelectedAccountResponse(primary.serviceToken, 2, []byte{1})}
	requests := capturedSparsePrimaryDeparture(t, primary)
	done := make(chan error, 1)
	go func() { done <- primary.leaveSelectedAccount(ctx, core) }()
	batch := nextStoryBatch(t, ctx, primary)
	primary.conn = &storyPartialWriteConn{fail: true}
	if err := finishStoryBatch(primary, batch); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
	if err := awaitLeaveResult(t, ctx, done); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
	if primary.selectedCore != core || primary.selectedDeparture != nil {
		t.Fatal("failed output acquired a completed departure")
	}
	primary.retireSelectedAccountCore()
	if handled, _ := primary.handleDepartedSelectedAccountTail(requests[1]); handled {
		t.Fatal("failed leave authorized the captured sparse tail")
	}
}
