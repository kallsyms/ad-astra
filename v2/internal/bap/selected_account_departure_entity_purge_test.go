package bap

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"os"
	"reflect"
	"testing"
)

func capturedGateLordDeparture(t *testing.T, primary *Session) [3]SelectedAccountRequest {
	t.Helper()
	blob, err := os.ReadFile("testdata/gate-lord-results-entity-purge.json")
	if err != nil {
		t.Fatal(err)
	}
	if sum := sha256.Sum256(blob); hex.EncodeToString(sum[:]) != "a96639b1c0111f7811a1c9148044fe6bf392fda04e8d8f8b2556ffbc0897d0c1" {
		t.Fatal("complete captured departure fixture changed")
	}
	var fixture struct {
		SourceSHA256 string `json:"source_private_sha256"`
		Records      []struct {
			Frame  int
			Kind   SelectedAccountKind `json:"selected_account_kind"`
			Body   string              `json:"inner_hex"`
			SHA256 string              `json:"inner_sha256"`
			Bytes  int                 `json:"inner_bytes"`
		}
	}
	if err := json.Unmarshal(blob, &fixture); err != nil {
		t.Fatal(err)
	}
	if fixture.SourceSHA256 != "27d0c3ef587c69a4b4749702a7aae93cac4cfc7b9ddf33ec8d7a3aa2ddafb308" || len(fixture.Records) != 3 {
		t.Fatal("captured departure provenance changed")
	}
	var requests [3]SelectedAccountRequest
	for index, record := range fixture.Records {
		body, err := hex.DecodeString(record.Body)
		if err != nil {
			t.Fatal(err)
		}
		sum := sha256.Sum256(body)
		if len(body) != record.Bytes || hex.EncodeToString(sum[:]) != record.SHA256 {
			t.Fatal("captured complete body changed", record.Frame)
		}
		requests[index] = NewSelectedAccountRequest(primary.serviceToken, record.Kind, body, 0)
	}
	if fixture.Records[0].Frame != 1995 || requests[0].Kind != SAPeerLeaveRequest ||
		fixture.Records[1].Frame != 1998 || requests[1].Kind != SAMembershipAcknowledgement ||
		binary.BigEndian.Uint32(requests[1].Body) != 22 ||
		fixture.Records[2].Frame != 1999 || requests[2].Kind != selectedAccountEntityPurge {
		t.Fatal("actual C0e/C24/C1a ordering changed")
	}
	purge, err := parseEntityAuthorityPurge(requests[2].Body)
	var expected [entityMaskBytes]byte
	expected[49/8] = 0x80 >> (49 % 8)
	if err != nil || purge.UnknownKind != 5 || purge.Entities != expected {
		t.Fatal("actual kind5/one-entity purge differs", err)
	}
	return requests
}

// Real authenticated C03/current/readiness constructs the fixture. The normal
// projector writes Results; no lifetime, allocation or publication flag is seeded.
// Encounter completion and awards are independently covered by mission tests.
func publishedResultsDepartureContext(t *testing.T) (*activityInstance, *Session, [3]SelectedAccountRequest) {
	t.Helper()
	activity, primary, _ := primaryLootPickupContext(t)
	requests := capturedGateLordDeparture(t, primary)
	if handled, err := primary.handleDepartedSelectedAccountTail(requests[2]); handled || err != nil {
		t.Fatal("active admission entered retired-tail handling", handled, err)
	}
	for primary.selectedCore.Membership.Revision < 22 {
		prior := primary.selectedCore.Membership.Revision
		request := NewSelectedAccountRequest(primary.serviceToken, SAClientIdentityUpdate, primary.selectedCore.Join.Identity.Marshal(), 0)
		runDepartureAccountRequest(t, primary, request)
		if primary.selectedCore.Membership.Revision != prior+1 {
			t.Fatal("owned identity write did not advance membership")
		}
	}
	core := primary.selectedCore
	countdown := storySensorCommand{Role: 1, Registry: core.activityTimerSensorKey().Key,
		Name: "lifetime_timer", Family: 17, State: missionTimerState{missionCountdownState(0, 0)}}
	if err := activity.projectStoryCommands(t.Context(), "test-published-countdown", []storySensorCommand{countdown}); err != nil {
		t.Fatal(err)
	}
	lifetime := initialActivityLifetimeState(ActivityLifetimeResults)
	command := storySensorCommand{Role: 1, Registry: core.lifetimeSensorKey().Key, Name: "lifetime", Family: 16, State: lifetime}
	if err := activity.projectStoryCommands(t.Context(), "test-published-results", []storySensorCommand{command}); err != nil {
		t.Fatal(err)
	}
	if retained := core.MissionAuthority[core.lifetimeSensorKey()].(ActivityLifetimeState); retained.Phase != ActivityLifetimeResults {
		t.Fatal("normal whole-write publication did not commit Results")
	}
	return activity, primary, requests
}

func TestDepartedEntityPurgeAcceptsCapturedResultsTailAndLateAcknowledgement(t *testing.T) {
	for _, acknowledgementFirst := range []bool{true, false} {
		t.Run(map[bool]string{true: "captured-order", false: "late-membership-ack"}[acknowledgementFirst], func(t *testing.T) {
			activity, primary, requests := publishedResultsDepartureContext(t)
			before := activity.game.Snapshot()
			runDepartureAccountRequest(t, primary, requests[0])
			if acknowledgementFirst {
				runDepartureAccountRequest(t, primary, requests[1])
			}
			retiredWire := primary.towerBubble
			retiredCore := primary.selectedDeparture.core
			allocated := retiredCore.Allocated
			for range 2 {
				runDepartureAccountRequest(t, primary, requests[2])
			}
			if !acknowledgementFirst {
				runDepartureAccountRequest(t, primary, requests[1])
			}
			if primary.selectedCore != nil || primary.resourceJoin != nil || primary.closed.Load() ||
				!reflect.DeepEqual(primary.towerBubble, retiredWire) || retiredCore.Allocated != allocated ||
				!reflect.DeepEqual(activity.game.Snapshot(), before) {
				t.Fatal("terminal cleanup revived authority or changed state")
			}
		})
	}
}

func TestDepartedEntityPurgeRejectsForeignIncompleteAndChangedBodies(t *testing.T) {
	for _, trial := range []struct {
		name   string
		change func(*Session, *SelectedAccountRequest)
	}{
		{"wrong-token", func(_ *Session, req *SelectedAccountRequest) { req.ServiceToken[0] ^= 1 }},
		{"wrong-kind", func(_ *Session, req *SelectedAccountRequest) { req.Body[0] ^= 0x20 }},
		{"nonzero-padding", func(_ *Session, req *SelectedAccountRequest) { req.Body[len(req.Body)-1] |= 1 }},
		{"truncated", func(_ *Session, req *SelectedAccountRequest) { req.Body = req.Body[:len(req.Body)-1] }},
		{"empty-mask", func(_ *Session, req *SelectedAccountRequest) {
			for i := 1; i < len(req.Body); i++ {
				req.Body[i] = 0
			}
		}},
		{"ungranted-entity", func(_ *Session, req *SelectedAccountRequest) { req.Body[len(req.Body)-2] |= 0x20 }},
		{"not-results", func(s *Session, _ *SelectedAccountRequest) {
			core := s.selectedDeparture.core
			core.MissionAuthority[core.lifetimeSensorKey()] = initialActivityLifetimeState(ActivityLifetimePlaying)
		}},
		{"not-published", func(s *Session, _ *SelectedAccountRequest) { s.selectedDeparture.core.Published = false }},
		{"auxiliary-role", func(s *Session, _ *SelectedAccountRequest) {
			s.selectedDeparture.core.Role = SelectedAccountCurrentWorldStream
		}},
		{"closed-transport", func(s *Session, _ *SelectedAccountRequest) { s.closed.Store(true) }},
		{"closed-owner", func(s *Session, _ *SelectedAccountRequest) { s.selectedDeparture.owner.closed.Store(true) }},
		{"replacement-generation", func(s *Session, _ *SelectedAccountRequest) { s.resourceJoinGeneration++ }},
		{"replacement-core", func(s *Session, _ *SelectedAccountRequest) { s.selectedCore = &selectedAccountCore{} }},
		{"new-selection", func(s *Session, _ *SelectedAccountRequest) {
			if _, err := s.selectedDeparture.owner.resourceActivity.selectActivity(towerActivity); err != nil {
				panic(err)
			}
		}},
	} {
		t.Run(trial.name, func(t *testing.T) {
			activity, primary, requests := publishedResultsDepartureContext(t)
			runDepartureAccountRequest(t, primary, requests[0])
			before := activity.game.Snapshot()
			trial.change(primary, &requests[2])
			if err := primary.handleSelectedAccount(t.Context(), Plaintext{Payload: requests[2].Marshal()}); err == nil {
				t.Fatal("foreign or nonterminal purge acquired applicability")
			}
			if !reflect.DeepEqual(activity.game.Snapshot(), before) {
				t.Fatal("rejected purge changed mission state")
			}
		})
	}
}

func TestDepartedEntityPurgeRequiresResultsAndSuccessfulLeave(t *testing.T) {
	activity, primary, _ := primaryLootPickupContext(t)
	requests := capturedGateLordDeparture(t, primary)
	runDepartureAccountRequest(t, primary, requests[0])
	before := activity.game.Snapshot()
	if err := primary.handleSelectedAccount(t.Context(), Plaintext{Payload: requests[2].Marshal()}); err == nil ||
		!reflect.DeepEqual(activity.game.Snapshot(), before) {
		t.Fatal("ordinary incomplete leave acquired completed-tail applicability")
	}
	active, core, ctx := pendingWithdrawalForTest(t)
	active.role = "activity"
	core.Publication.pending.globals = []SelectedAccountResponse{NewSelectedAccountResponse(active.serviceToken, 2, []byte{1})}
	done := make(chan error, 1)
	go func() { done <- active.leaveSelectedAccount(ctx, core) }()
	batch := nextStoryBatch(t, ctx, active)
	active.conn = &storyPartialWriteConn{fail: true}
	if err := finishStoryBatch(active, batch); err == nil {
		t.Fatal("failed leave unexpectedly committed")
	}
	if err := awaitLeaveResult(t, ctx, done); err == nil {
		t.Fatal("failed leave acquired a receipt")
	}
	active.retireSelectedAccountCore()
	request := NewSelectedAccountRequest(active.serviceToken, selectedAccountEntityPurge, requests[2].Body, 0)
	if handled, _ := active.handleDepartedSelectedAccountTail(request); handled {
		t.Fatal("failed leave created terminal-tail applicability")
	}
}
