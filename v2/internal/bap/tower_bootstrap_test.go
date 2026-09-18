package bap

import (
	"context"
	"testing"
	"time"
)

func TestSoloTowerBootstrapKeepsAnsweringPolls(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	// No shared room and no loaded current reference: the client is still
	// loading after the six polls covered by the captured bootstrap.
	s := &Session{
		role:               "activity",
		outbound:           make(chan outboundBatch, 1),
		selectedKindCounts: map[SelectedAccountKind]int{SAActivityClientKeepaliveRequest: 6},
		towerBubble:        towerBubbleState{tower: true, responseContext: 25, sensorSequence: 130},
	}
	token := [8]byte{1, 2, 3, 4, 5, 6, 7, 8}
	req := NewSelectedAccountRequest(token, SAActivityClientKeepaliveRequest, nil, [4]byte{})
	for i := uint32(1); i <= 4; i++ {
		done := make(chan error, 1)
		go func() { done <- s.handleSelectedAccount(ctx, Plaintext{Context: 88, Payload: req.Marshal()}) }()
		var batch outboundBatch
		select {
		case batch = <-s.outbound:
		case err := <-done:
			t.Fatalf("bootstrap poll was left unanswered: %v", err)
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		}
		batch.done <- nil
		if err := <-done; err != nil {
			t.Fatal(err)
		}
		if len(batch.messages) != 1 || batch.messages[0].msgID != MsgSelectedAccountResp || batch.messages[0].context != 25+i {
			t.Fatalf("unexpected liveness reply: %+v", batch.messages)
		}
		r, err := ParseSelectedAccountResponse(batch.messages[0].payload)
		if err != nil || r.RowKind != SASensorAuthUpdate || r.ServiceToken != token || len(r.Body) != 6 {
			t.Fatal("expected empty sensor liveness update", r, err)
		}
		if got := readMSBUintBits(r.Body, 9, 32); got != uint64(130+i) {
			t.Fatalf("sensor clock %d, want %d", got, 130+i)
		}
		if s.towerBubble.active || s.towerBubble.current != nil {
			t.Fatal("liveness reply must not force the client into a loaded world")
		}
	}
}

func TestTowerBootstrapLivenessScope(t *testing.T) {
	for _, tc := range []struct {
		name, role string
		tower      bool
	}{
		{"unknown activity", "activity", false},
		{"main stream", "main", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := &Session{role: tc.role, outbound: make(chan outboundBatch, 1),
				selectedKindCounts: map[SelectedAccountKind]int{SAActivityClientKeepaliveRequest: 6},
				towerBubble:        towerBubbleState{tower: tc.tower}}
			req := NewSelectedAccountRequest([8]byte{}, SAActivityClientKeepaliveRequest, nil, [4]byte{})
			ctx, cancel := context.WithTimeout(context.Background(), time.Second)
			defer cancel()
			if err := s.handleSelectedAccount(ctx, Plaintext{Payload: req.Marshal()}); err != nil {
				t.Fatal(err)
			}
			if len(s.outbound) != 0 {
				t.Fatal("sent a Tower liveness reply on another stream")
			}
		})
	}
}

func TestTowerBootstrapHeartbeatUsesLaunchNotCapturedPlayerState(t *testing.T) {
	server := &Server{Registry: NewRegistry()}
	main := &Session{id: "main", role: "main", server: server, towerSelected: true}
	server.Registry.register(main)
	s := &Session{role: "activity", server: server}
	fixture := loadSelectedAccountBurstFixtureForTest(t, SAFixtureTowerSoloHeartbeatOne)
	req, err := ParseSelectedAccountRequest(fixture.CapturedRequestPayload)
	if err != nil {
		t.Fatal(err)
	}
	if s.towerBootstrapHeartbeat(req, 1) != "" {
		t.Fatal("accepted report before join")
	}
	setup := loadSelectedAccountBurstFixtureForTest(t, SAFixtureTowerSoloSetup)
	s.noteSelectedAccountSetup(setup.CapturedRequestPayload, setup.CapturedRequestPayload)
	req.Body[525] ^= 1 // Previously treated as stable; opaque player state must not gate admission.
	for ordinal, want := range map[int]string{1: SAFixtureTowerSoloHeartbeatOne, 2: SAFixtureTowerSoloHeartbeatTwo, 3: ""} {
		if got := s.towerBootstrapHeartbeat(req, ordinal); got != want {
			t.Fatalf("heartbeat%d=%q, want %q", ordinal, got, want)
		}
	}
	server.RequireAuthentication = true
	main.authenticatedAccountID = "owner-a"
	s.authenticatedAccountID = "owner-b"
	if s.towerBootstrapHeartbeat(req, 1) != "" {
		t.Fatal("matched another account's launch")
	}
	s.authenticatedAccountID = "owner-a"
	if s.towerBootstrapHeartbeat(req, 1) == "" {
		t.Fatal("lost matching account's launch")
	}
	main.towerSelected = false
	if s.towerBootstrapHeartbeat(req, 1) != "" {
		t.Fatal("matched another activity")
	}
	main.towerSelected = true
	req.Body = req.Body[:len(req.Body)-1]
	if s.towerBootstrapHeartbeat(req, 1) != "" {
		t.Fatal("matched truncated report")
	}
}
