package bap

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"reflect"
	"testing"
	"time"
)

func capturedResultsDeparture(t *testing.T, primary *Session) (SelectedAccountRequest, SelectedAccountRequest) {
	t.Helper()
	blob, err := os.ReadFile("testdata/cayde-results-leave-acknowledgement.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		SourceSHA256 string `json:"source_sha256"`
		Records      []struct {
			Connection int
			Frame      int
			Kind       SelectedAccountKind `json:"selected_account_kind"`
			Body       string              `json:"inner_hex"`
			SHA256     string              `json:"inner_sha256"`
		}
	}
	if err := json.Unmarshal(blob, &fixture); err != nil {
		t.Fatal(err)
	}
	if fixture.SourceSHA256 != "30f016de2759f99e68384e33a00bfee063719a0581e30885cecfda196269a72e" || len(fixture.Records) != 2 {
		t.Fatal("captured Results departure provenance changed")
	}
	var requests [2]SelectedAccountRequest
	for i, record := range fixture.Records {
		body, err := hex.DecodeString(record.Body)
		if err != nil {
			t.Fatal(err)
		}
		hash := sha256.Sum256(body)
		if record.Connection != 1 || hex.EncodeToString(hash[:]) != record.SHA256 {
			t.Fatal("captured departure body changed")
		}
		requests[i] = NewSelectedAccountRequest(primary.serviceToken, record.Kind, body, 0)
	}
	if fixture.Records[0].Frame != 3900 || requests[0].Kind != SAPeerLeaveRequest ||
		fixture.Records[1].Frame != 3903 || requests[1].Kind != SAMembershipAcknowledgement ||
		len(requests[1].Body) != 4 || binary.BigEndian.Uint32(requests[1].Body) != 7 {
		t.Fatal("captured C0e then C24 chronology changed")
	}
	return requests[0], requests[1]
}

func runDepartureAccountRequest(t *testing.T, primary *Session, request SelectedAccountRequest) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	if err := primary.handleSelectedAccount(ctx, Plaintext{Payload: request.Marshal()}); err != nil {
		t.Fatal(err)
	}
}

func TestDepartedMembershipAcknowledgementCompletesCapturedResultsExit(t *testing.T) {
	// Real admission loads immutable package data before protocol requests.
	// Keep the first race-run catalog decode outside their existing deadlines.
	if _, err := loadPackageScenes(); err != nil {
		t.Fatal(err)
	}
	activity, primary, _ := primaryLootPickupContext(t)
	leave, ack := capturedResultsDeparture(t, primary)
	// This fixture admits a normal private mission through the real handler,
	// rather than replaying Cayde's earlier peer inventories. Publish owned
	// identity updates until revision7 exists; never seed a membership counter.
	for primary.selectedCore.Membership.Revision < 7 {
		previous := primary.selectedCore.Membership.Revision
		update := NewSelectedAccountRequest(primary.serviceToken, SAClientIdentityUpdate, primary.selectedCore.Join.Identity.Marshal(), 0)
		runDepartureAccountRequest(t, primary, update)
		if primary.selectedCore.Membership.Revision != previous+1 {
			t.Fatal("ordinary owned identity update did not publish its next membership")
		}
	}
	before := activity.game.Snapshot()
	runDepartureAccountRequest(t, primary, leave)
	if primary.selectedCore != nil || primary.resourceJoin != nil || primary.closed.Load() {
		t.Fatal("successful leave did not retire only its admission")
	}
	runDepartureAccountRequest(t, primary, ack)
	runDepartureAccountRequest(t, primary, ack)
	if primary.selectedCore != nil || primary.resourceJoin != nil || primary.closed.Load() ||
		!reflect.DeepEqual(activity.game.Snapshot(), before) {
		t.Fatal("post-leave acknowledgement revived authority or changed earned mission state")
	}
}

func TestDepartedMembershipAcknowledgementRejectsForeignOrRetiredContexts(t *testing.T) {
	for _, trial := range []struct {
		name   string
		change func(*Session, *SelectedAccountRequest)
	}{
		{"wrong_token", func(_ *Session, req *SelectedAccountRequest) { req.ServiceToken[0] ^= 1 }},
		{"future_revision", func(s *Session, req *SelectedAccountRequest) {
			binary.BigEndian.PutUint32(req.Body, s.selectedDeparture.revision+1)
		}},
		{"malformed_revision", func(_ *Session, req *SelectedAccountRequest) { req.Body = []byte{0} }},
		{"closed_transport", func(s *Session, _ *SelectedAccountRequest) { s.closed.Store(true) }},
		{"closed_owner", func(s *Session, _ *SelectedAccountRequest) { s.selectedDeparture.owner.closed.Store(true) }},
		{"retired_selection", func(s *Session, _ *SelectedAccountRequest) {
			if _, err := s.selectedDeparture.owner.resourceActivity.selectActivity(towerActivity); err != nil {
				panic(err)
			}
		}},
		{"replacement_generation", func(s *Session, _ *SelectedAccountRequest) { s.resourceJoinGeneration++ }},
		{"replacement_core", func(s *Session, _ *SelectedAccountRequest) { s.selectedCore = &selectedAccountCore{} }},
	} {
		t.Run(trial.name, func(t *testing.T) {
			activity, primary, _ := primaryLootPickupContext(t)
			leave, ack := capturedResultsDeparture(t, primary)
			runDepartureAccountRequest(t, primary, leave)
			before := activity.game.Snapshot()
			trial.change(primary, &ack)
			if err := primary.handleSelectedAccount(t.Context(), Plaintext{Payload: ack.Marshal()}); err == nil {
				t.Fatal("foreign or replaced departure acquired acknowledgement applicability")
			}
			if !reflect.DeepEqual(activity.game.Snapshot(), before) {
				t.Fatal("rejected acknowledgement changed mission state")
			}
		})
	}
}

func TestDepartedMembershipAcknowledgementDoesNotAdmitGameplayOrUncompletedLeave(t *testing.T) {
	for _, trial := range []struct {
		name  string
		leave bool
		kind  SelectedAccountKind
	}{
		{"no_leave", false, SAMembershipAcknowledgement},
		{"getter_after_leave", true, SAKind06},
		{"incident_after_leave", true, SAIncident},
		{"authority_after_leave", true, SAClientAuthoritativeDataUpdate},
		{"heartbeat_after_leave", true, SASendClientHeartbeat},
	} {
		t.Run(trial.name, func(t *testing.T) {
			activity, primary, _ := primaryLootPickupContext(t)
			leave, ack := capturedResultsDeparture(t, primary)
			if trial.leave {
				runDepartureAccountRequest(t, primary, leave)
			} else {
				primary.retireSelectedAccountCore()
			}
			before := activity.game.Snapshot()
			request := NewSelectedAccountRequest(ack.ServiceToken, trial.kind, ack.Body, 0)
			if err := primary.handleSelectedAccount(t.Context(), Plaintext{Payload: request.Marshal()}); err == nil {
				t.Fatal("retired admission accepted input beyond the completed leave acknowledgement")
			}
			if primary.selectedCore != nil || !reflect.DeepEqual(activity.game.Snapshot(), before) {
				t.Fatal("rejected post-departure request revived gameplay")
			}
		})
	}
}

func TestDepartedMembershipAcknowledgementRequiresSuccessfulLeaveWrite(t *testing.T) {
	primary, core, ctx := pendingWithdrawalForTest(t)
	primary.role = "activity"
	core.Publication.pending.globals = []SelectedAccountResponse{NewSelectedAccountResponse(primary.serviceToken, 2, []byte{1})}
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
		t.Fatal("failed leave publication acquired a departure receipt")
	}
	// Forced transport cleanup after the failure must not turn the pending
	// leave into a successful native departure.
	primary.retireSelectedAccountCore()
	ack := NewSelectedAccountRequest(primary.serviceToken, SAMembershipAcknowledgement, []byte{0, 0, 0, 0}, 0)
	if handled, _ := primary.handleDepartedSelectedAccountTail(ack); handled {
		t.Fatal("failed leave acquired post-departure acknowledgement applicability")
	}
}
