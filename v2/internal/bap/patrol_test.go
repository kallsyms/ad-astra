package bap

import (
	"context"
	"testing"
	"time"
)

func TestPatrolCapturedBootstrapPhases(t *testing.T) {
	cases := []struct {
		name          string
		role, ordinal int
	}{
		{"patrol-setup", 1, 1}, {"patrol-heartbeat-1", 1, 1}, {"patrol-heartbeat-2", 1, 2},
		{"patrol-ready", 1, 2}, {"patrol-prepare", 1, 3}, {"patrol-empty-peer", 1, 4},
		{"patrol-wait", 1, 5}, {"patrol-peer", 1, 6}, {"patrol-member-7", 1, 7},
		{"patrol-commit", 1, 9}, {"patrol-player-ready", 1, 1},
		{"patrol-world-setup", 2, 1}, {"patrol-world-commit", 2, 4},
		{"patrol-world-member-3", 2, 2}, {"patrol-world-sense-ready", 2, 3}, {"patrol-world-player-ready", 2, 6},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f, ok, err := LoadSelectedAccountBurstFixture(tc.name)
			if err != nil || !ok {
				t.Fatalf("fixture %v %v", ok, err)
			}
			if len(f.Responses) == 0 {
				t.Fatal("empty bootstrap burst")
			}
			req, err := ParseSelectedAccountRequest(f.CapturedRequestPayload)
			if err != nil {
				t.Fatal(err)
			}
			s := &Session{restorationSocket: tc.role}
			name, _ := s.patrolPhase(req, tc.ordinal)
			if name != tc.name {
				t.Fatalf("phase %q want %q (kind %x body %d)", name, tc.name, req.Kind, len(req.Body))
			}
			if tc.name == "patrol-ready" && len(f.Responses) != 6 {
				t.Fatalf("ready burst %d", len(f.Responses))
			}
		})
	}
}
func TestPatrolAdmissionAndRetirement(t *testing.T) {
	registry := NewRegistry()
	server := &Server{Registry: registry}
	main := &Session{id: "main", role: "main", server: server}
	registry.register(main)
	if err := main.selectStoryInstance(context.Background(), true, 12, "cosmodrome-patrol"); err != nil {
		t.Fatal(err)
	}
	old := main.missionInstance()
	for n := 1; n <= 3; n++ {
		s := &Session{id: "activity", role: "activity", server: server}
		handled, err := s.bindPatrolProfile()
		if !handled {
			t.Fatal("not bound")
		}
		if n == 3 {
			if err == nil {
				t.Fatal("accepted unsupported third stream")
			}
			break
		}
		if err != nil || s.missionInstance() != old || s.restorationSocket != n || s.restorationSelectionActive() {
			t.Fatalf("bad Patrol binding %d: %v", n, err)
		}
		locator := cosmodromePatrolServiceSelectLocator
		if n == 2 {
			locator = patrolSteppesLocator
		}
		if s.serviceSelectLocator() != locator {
			t.Fatal("wrong locator")
		}
	}
	if err := main.selectStoryInstance(context.Background(), false, 13); err != nil {
		t.Fatal(err)
	}
	if !old.retired || main.missionInstance() != nil {
		t.Fatal("old launch not retired")
	}
}

// RPCS3 coalesces the preceding sensor batch differently from the hardware
// capture. Final readiness must drain both pending stages exactly once.
func TestPatrolCoalescedReadiness(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	s := &Session{role: "activity", restorationSocket: 2,
		activity:        &activityInstance{kind: "cosmodrome-patrol"},
		restorationSent: map[string]bool{"patrol-world-member-3": true},
		outbound:        make(chan outboundBatch, 2)}
	f, _, err := LoadSelectedAccountBurstFixture("patrol-world-player-ready")
	if err != nil {
		t.Fatal(err)
	}
	req, err := ParseSelectedAccountRequest(f.CapturedRequestPayload)
	if err != nil {
		t.Fatal(err)
	}
	plain := Plaintext{Context: 16, Payload: req.Marshal()}
	done := make(chan error, 1)
	go func() { done <- s.handlePatrolSelectedAccount(ctx, plain, req, 5) }()
	for _, want := range []int{2, 3} {
		select {
		case batch := <-s.outbound:
			if len(batch.messages) != want {
				t.Errorf("burst size %d want %d", len(batch.messages), want)
			}
			batch.done <- nil
		case err := <-done:
			t.Fatalf("missing readiness burst: %v", err)
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		}
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if err := s.handlePatrolSelectedAccount(ctx, plain, req, 6); err != nil {
		t.Fatal(err)
	}
	if len(s.outbound) != 0 {
		t.Fatal("duplicate readiness sent again")
	}
}

func TestPatrolMothyardsReadinessAndAdmission(t *testing.T) {
	registry := NewRegistry()
	server := &Server{Registry: registry}
	main := &Session{id: "main", role: "main", server: server}
	registry.register(main)
	if err := main.selectStoryInstance(context.Background(), true, 12, "cosmodrome-patrol"); err != nil {
		t.Fatal(err)
	}
	requested := loadSelectedAccountBurstFixtureForTest(t, "restoration-steppes-authority-1")
	ready := loadSelectedAccountBurstFixtureForTest(t, "mothyards-primary-prepare")
	request, _ := ParseSelectedAccountRequest(requested.CapturedRequestPayload)
	state, _ := ParseSelectedAccountRequest(ready.CapturedRequestPayload)
	for role := 1; role <= 2; role++ {
		s := &Session{role: "activity", server: server, restorationSent: make(map[string]bool)}
		if _, err := s.bindPatrolProfile(); err != nil {
			t.Fatal(err)
		}
		s.mothyardsPreparation(request)
		if got := s.mothyardsPreparation(state); got != "" {
			t.Fatal("uninitialized Patrol admitted Mothyards")
		}
		key, want := "patrol-player-ready", "mothyards-primary-prepare"
		if role == 2 {
			key, want = "patrol-world-player-ready", "mothyards-secondary-prepare"
		}
		s.restorationSent[key] = true
		if got := s.mothyardsPreparation(state); got != want {
			t.Fatalf("role %d: got %q want %q", role, got, want)
		}
	}
	host := &Session{role: "activity", server: server}
	if _, err := host.bindPatrolProfile(); err == nil {
		t.Fatal("host admitted before preparation sent")
	}
	main.activity.sockets[0].restorationSent["mothyards-primary-prepare"] = true
	if _, err := host.bindPatrolProfile(); err != nil {
		t.Fatal(err)
	}
	if host.restorationSocket != 3 || host.serviceSelectLocator() != mothyardsServiceLocator {
		t.Fatal("wrong public-host binding")
	}
	fourth := &Session{role: "activity", server: server}
	if _, err := fourth.bindPatrolProfile(); err == nil {
		t.Fatal("admitted unsupported later host")
	}
}
