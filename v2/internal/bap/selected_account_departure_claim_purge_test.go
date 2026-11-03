package bap

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"reflect"
	"testing"
)

func capturedTowerClaimDeparture(t *testing.T) map[int]SelectedAccountRequest {
	t.Helper()
	raw, err := os.ReadFile("testdata/tower-post-leave-claim-purge.json")
	if err != nil {
		t.Fatal(err)
	}
	if sum := sha256.Sum256(raw); hex.EncodeToString(sum[:]) != "db963c385b4ec8815ba248efa166c2a949d0ceb51a3ba790bcc90d153e07c67e" {
		t.Fatal("Tower departure fixture changed")
	}
	var fixture struct {
		Source string `json:"source_trace_sha256"`
		Rows   []struct {
			Frame int
			Kind  SelectedAccountKind `json:"selected_account_kind"`
			Bytes int                 `json:"body_bytes"`
			SHA   string              `json:"body_sha256"`
			Body  string              `json:"body_hex"`
		} `json:"records"`
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	if fixture.Source != "55dbc6c458f0c71170326cce73746cbca683a517c014a8d150ac1c0a45e0d3f2" || len(fixture.Rows) != 4 {
		t.Fatal("original Tower trace provenance changed")
	}
	requests := make(map[int]SelectedAccountRequest)
	for _, row := range fixture.Rows {
		body, err := hex.DecodeString(row.Body)
		if err != nil {
			t.Fatal(err)
		}
		sum := sha256.Sum256(body)
		if len(body) != row.Bytes || hex.EncodeToString(sum[:]) != row.SHA {
			t.Fatal("complete captured body changed", row.Frame)
		}
		requests[row.Frame] = NewSelectedAccountRequest([8]byte{}, row.Kind, body, 0)
	}
	if requests[1858].Kind != selectedAccountEntityAbdication || requests[1861].Kind != 0x17 ||
		requests[1865].Kind != SAPeerLeaveRequest || requests[1867].Kind != selectedAccountEntityPurge {
		t.Fatal("captured claim/leave/purge chronology changed")
	}
	return requests
}

// Admit the existing test's published owner, then exercise the real detached
// claim builder, whole writer and outer C0e/C1a handlers. No Story or Results
// state is supplied: the new evidence is the departing source's written claim.
func towerClaimDepartureContext(t *testing.T) (*Session, map[int]SelectedAccountRequest) {
	t.Helper()
	s, core, _ := pendingWithdrawalForTest(t)
	registry := NewRegistry()
	server := &Server{Registry: registry}
	main := &Session{id: "tower-claim-main", role: "main", server: server}
	registry.register(main)
	t.Cleanup(func() { registry.unregister(main.id) })
	if _, err := main.resourceActivity.selectActivity(towerActivity); err != nil {
		t.Fatal(err)
	}
	s.id, s.role, s.server = "tower-claim-activity", "activity", server
	requestTowerServiceForTest(t, s)
	core.Join.ServiceToken = binary.BigEndian.Uint64(s.serviceToken[:])
	join := core.Join
	s.resourceJoin = &join
	core.Selection = towerActivity
	core.Role = SelectedAccountPrimaryStream
	s.towerBubble.current = &bubbleReference{Index: 24, Ordinal: 24, Hash: EmptyDefinitionHash}
	requests := capturedTowerClaimDeparture(t)
	for frame, request := range requests {
		request.ServiceToken = s.serviceToken
		requests[frame] = request
	}
	return s, requests
}

func publishCapturedTowerClaim(t *testing.T, s *Session, request, expected SelectedAccountRequest, fail bool) {
	t.Helper()
	mask, err := parseEntityAuthorityMask(request.Body, false)
	if err != nil {
		t.Fatal(err)
	}
	s.mu.Lock()
	core := s.selectedCore
	next, responses := s.towerBubble.prepareEntityAuthority(s.serviceToken, mask, true)
	if s.towerBubble.snapshotDepartedEntityClaims() != nil {
		s.mu.Unlock()
		t.Fatal("detached preparation became committed claim evidence")
	}
	s.mu.Unlock()
	var claim []byte
	for _, response := range responses {
		if response.RowKind == 0x17 {
			claim = response.Body
		}
	}
	if !reflect.DeepEqual(claim, expected.Body) {
		t.Fatal("normal claim builder differs from the complete original S17")
	}
	done := make(chan error, 1)
	go func() { done <- s.publishEntityAuthority(t.Context(), &s.towerBubble, core, next, responses) }()
	batch := nextStoryBatch(t, t.Context(), s)
	s.mu.Lock()
	queued := s.towerBubble.snapshotDepartedEntityClaims()
	s.mu.Unlock()
	if queued != nil {
		t.Fatal("queued but unwritten claim became cleanup evidence")
	}
	s.conn.(*storyPartialWriteConn).fail = fail
	writeErr := finishStoryBatch(s, batch)
	result := awaitLeaveResult(t, t.Context(), done)
	if fail {
		if !errors.Is(writeErr, io.ErrClosedPipe) || !errors.Is(result, io.ErrClosedPipe) {
			t.Fatal("claim write failure was not preserved", writeErr, result)
		}
	} else if writeErr != nil || result != nil {
		t.Fatal(writeErr, result)
	}
}

func TestDepartedClaimPurgeAcceptsCapturedTowerTailWithoutOutput(t *testing.T) {
	s, requests := towerClaimDepartureContext(t)
	publishCapturedTowerClaim(t, s, requests[1858], requests[1861], false)
	core := s.selectedCore
	sourceRelease := s.towerBubble.entityReleases[3]
	if count, err := clearedDepartureOuterRequest(t, s, requests[1865]); err != nil || count == 0 {
		t.Fatal("captured C0e did not drain its pending publication", count, err)
	}
	receipt := s.selectedDeparture
	if receipt == nil || receipt.owner == nil || receipt.entityClaims == nil || len(receipt.entityClaims.claims) != 1 {
		t.Fatal("completed leave lost its immutable written-claim receipt")
	}
	// Mutating the retired wire's former release cannot alter the receipt.
	claim := receipt.entityClaims.claims[0]
	sourceRelease.deliveredClaims[0].claim.Entities = [entityMaskBytes]byte{}
	if receipt.entityClaims.claims[0] != claim {
		t.Fatal("receipt aliases mutable release state")
	}
	wire, allocated, membership := s.towerBubble, core.Allocated, cloneMembershipDelta(core.Membership)
	for range 2 {
		if count, err := clearedDepartureOuterRequest(t, s, requests[1867]); err != nil || count != 0 {
			t.Fatal("captured terminal purge was rejected or produced authority output", count, err)
		}
	}
	if s.selectedCore != nil || s.resourceJoin != nil || s.selectedDeparture != receipt || s.closed.Load() ||
		!reflect.DeepEqual(s.towerBubble, wire) || core.Allocated != allocated || !reflect.DeepEqual(core.Membership, membership) {
		t.Fatal("inert purge revived or changed retired authority")
	}
}

func TestDepartedClaimPurgeRejectsForeignOrChangedTail(t *testing.T) {
	for _, trial := range []struct {
		name   string
		change func(*Session, *SelectedAccountRequest)
	}{
		{"wrong-source", func(s *Session, _ *SelectedAccountRequest) { s.selectedDeparture.entityClaims.sourceMapSlot++ }},
		{"wrong-kind", func(_ *Session, r *SelectedAccountRequest) { r.Body[0] ^= 0x20 }},
		{"foreign-mask", func(_ *Session, r *SelectedAccountRequest) { r.Body[100] = 1 }},
		{"empty-mask", func(_ *Session, r *SelectedAccountRequest) { clear(r.Body); r.Body[0] = 0xa0 }},
		{"nonzero-padding", func(_ *Session, r *SelectedAccountRequest) { r.Body[len(r.Body)-1] |= 1 }},
		{"truncated", func(_ *Session, r *SelectedAccountRequest) { r.Body = r.Body[:len(r.Body)-1] }},
		{"wrong-token", func(_ *Session, r *SelectedAccountRequest) { r.ServiceToken[0] ^= 1 }},
		{"stale-generation", func(s *Session, _ *SelectedAccountRequest) { s.resourceJoinGeneration++ }},
		{"new-selection", func(s *Session, _ *SelectedAccountRequest) {
			if _, err := s.selectedDeparture.owner.resourceActivity.selectActivity(restorationActivity); err != nil {
				panic(err)
			}
		}},
		{"closed-owner", func(s *Session, _ *SelectedAccountRequest) { s.selectedDeparture.owner.closed.Store(true) }},
	} {
		t.Run(trial.name, func(t *testing.T) {
			s, requests := towerClaimDepartureContext(t)
			publishCapturedTowerClaim(t, s, requests[1858], requests[1861], false)
			if _, err := clearedDepartureOuterRequest(t, s, requests[1865]); err != nil {
				t.Fatal(err)
			}
			request := requests[1867]
			trial.change(s, &request)
			wire := s.towerBubble
			if count, err := clearedDepartureOuterRequest(t, s, request); err == nil || count != 0 {
				t.Fatal("foreign terminal purge was accepted or published output", count, err)
			}
			if s.selectedCore != nil || s.resourceJoin != nil || !reflect.DeepEqual(s.towerBubble, wire) {
				t.Fatal("rejected cleanup changed retired authority")
			}
		})
	}
}

func TestDepartedClaimPurgeDoesNotRetainUnwrittenClaims(t *testing.T) {
	s, requests := towerClaimDepartureContext(t)
	publishCapturedTowerClaim(t, s, requests[1858], requests[1861], true)
	if s.towerBubble.snapshotDepartedEntityClaims() != nil {
		t.Fatal("failed claim write became departure evidence")
	}
	s.conn = &storyPartialWriteConn{}
	if _, err := clearedDepartureOuterRequest(t, s, requests[1865]); err != nil {
		t.Fatal(err)
	}
	if s.selectedDeparture.entityClaims != nil {
		t.Fatal("successful leave retained a previously failed claim")
	}
	if _, err := clearedDepartureOuterRequest(t, s, requests[1867]); err == nil {
		t.Fatal("unwritten claim allowed a terminal purge")
	}
}

func TestDepartedClaimPurgeRequiresSuccessfulLeave(t *testing.T) {
	s, requests := towerClaimDepartureContext(t)
	publishCapturedTowerClaim(t, s, requests[1858], requests[1861], false)
	core := s.selectedCore
	core.Publication.pending.globals = []SelectedAccountResponse{NewSelectedAccountResponse(s.serviceToken, 2, []byte{1})}
	done := make(chan error, 1)
	go func() { done <- s.leaveSelectedAccount(t.Context(), core) }()
	batch := nextStoryBatch(t, t.Context(), s)
	s.conn = &storyPartialWriteConn{fail: true}
	if err := finishStoryBatch(s, batch); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
	if err := awaitLeaveResult(t, t.Context(), done); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
	if s.selectedDeparture != nil || s.selectedCore != core {
		t.Fatal("failed leave attached a completed cleanup receipt")
	}
	s.retireSelectedAccountCore()
	if handled, _ := s.handleDepartedSelectedAccountTail(requests[1867]); handled {
		t.Fatal("forced retirement after a failed leave admitted the purge")
	}
}

func TestDepartedClaimPurgeCannotConsumeNewAdmissionInput(t *testing.T) {
	s, requests := towerClaimDepartureContext(t)
	publishCapturedTowerClaim(t, s, requests[1858], requests[1861], false)
	if _, err := clearedDepartureOuterRequest(t, s, requests[1865]); err != nil {
		t.Fatal(err)
	}
	replacement := &selectedAccountCore{Published: true}
	s.selectedCore = replacement
	if handled, err := s.handleDepartedSelectedAccountTail(requests[1867]); handled || err != nil || s.selectedCore != replacement {
		t.Fatal("old cleanup consumed input from a replacement admission", handled, err)
	}
}
