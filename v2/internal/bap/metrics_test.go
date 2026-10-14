package bap

import (
	"context"
	"net"
	"sync"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/observability"
	"github.com/prometheus/client_golang/prometheus"
)

func gameGauge(t *testing.T, m *observability.Metrics, name, destination string) float64 {
	t.Helper()
	families, e := m.Registry.Gather()
	if e != nil {
		t.Fatal(e)
	}
	for _, f := range families {
		if f.GetName() != name {
			continue
		}
		for _, v := range f.Metric {
			match := destination == ""
			for _, l := range v.Label {
				if l.GetName() == "destination" && l.GetValue() == destination {
					match = true
				}
			}
			if match {
				return v.Gauge.GetValue()
			}
		}
	}
	t.Fatalf("missing %s %s", name, destination)
	return 0
}
func TestGameMetricsDeduplicateAndRetire(t *testing.T) {
	r := NewRegistry()
	m := observability.New("d1", nil)
	m.Registry.MustRegister(NewMetricsCollector(r))
	add := func(id, account, role, destination string) *Session {
		s := &Session{id: id, metricsAccountID: account, role: role, metricsDestination: destination}
		r.register(s)
		return s
	}
	add("menu", "menu-player", "main", "")
	add("alice-main", "alice", "main", "")
	add("bob-main", "bob", "main", "")
	a := add("alice-world", "alice", "activity", "tower")
	parallel := add("alice-secondary", "alice", "activity", "tower")
	b := add("bob-world", "bob", "activity", "tower")
	tower := &towerInstance{}
	a.sharedTower = tower
	parallel.sharedTower = tower
	b.sharedTower = tower
	if gameGauge(t, m, "ad_astra_players_connected", "") != 3 || gameGauge(t, m, "ad_astra_players_active", "") != 2 || gameGauge(t, m, "ad_astra_world_instances", "tower") != 1 {
		t.Fatal("parallel streams counted as players/worlds")
	}
	b.closed.Store(true)
	if gameGauge(t, m, "ad_astra_destination_players", "tower") != 1 || gameGauge(t, m, "ad_astra_world_instances", "tower") != 1 {
		t.Fatal("guest teardown removed host")
	}
	tower.mu.Lock()
	tower.retired = true
	tower.mu.Unlock()
	if gameGauge(t, m, "ad_astra_world_instances", "tower") != 0 || gameGauge(t, m, "ad_astra_players_active", "") != 0 {
		t.Fatal("retired room counted")
	}
	mission := &activityInstance{kind: "cosmodrome-patrol"}
	story := add("patrol", "alice", "activity", "cosmodrome")
	story.activity = mission
	extra := add("bubble-host", "alice", "activity", "cosmodrome")
	extra.activity = mission
	if gameGauge(t, m, "ad_astra_world_instances", "cosmodrome") != 1 || gameGauge(t, m, "ad_astra_players_active", "") != 1 {
		t.Fatal("bubble double count")
	}
	mission.mu.Lock()
	mission.retired = true
	mission.mu.Unlock()
	if gameGauge(t, m, "ad_astra_world_instances", "cosmodrome") != 0 {
		t.Fatal("mission retired")
	}
	// Retiring sessions and concurrent scrapes must not race or deadlock.
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		for range 50 {
			if _, e := m.Registry.Gather(); e != nil {
				t.Error(e)
			}
		}
	}()
	go func() {
		defer wg.Done()
		for range 50 {
			mission.mu.Lock()
			mission.retired = !mission.retired
			mission.mu.Unlock()
			r.unregister("patrol")
			r.register(story)
		}
	}()
	wg.Wait()
}
func TestBAPMetricsRejectedConnectionAndCancellation(t *testing.T) {
	for _, cancelled := range []bool{false, true} {
		ctx, cancel := context.WithCancel(context.Background())
		m := observability.New("d1", nil)
		r := NewRegistry()
		m.Registry.MustRegister(NewMetricsCollector(r))
		// Missing auth store rejects immediately. A nonauthenticated idle connection
		// exercises cancellation of a pending frame read.
		server := &Server{RequireAuthentication: !cancelled, Registry: r, Metrics: m, Role: "main"}
		a, b := net.Pipe()
		done := make(chan struct{})
		go func() { server.handleConn(ctx, a); close(done) }()
		if cancelled {
			cancel()
		}
		select {
		case <-done:
		case <-time.After(3 * time.Second):
			t.Fatal("connection did not close")
		}
		b.Close()
		cancel()
		if gameGauge(t, m, "ad_astra_connections_active", "") != 0 {
			t.Fatal("connection gauge leaked")
		}
		if gameGauge(t, m, "ad_astra_players_connected", "") != 0 {
			t.Fatal("invalid session counted as player")
		}
		// Registry also satisfies the strict collector consistency checks.
		pedantic := prometheus.NewPedanticRegistry()
		pedantic.MustRegister(NewMetricsCollector(r))
		if _, e := pedantic.Gather(); e != nil {
			t.Fatal(e)
		}
	}
}

func TestMissionMetricsUseActualDestination(t *testing.T) {
	for _, tc := range []struct{ kind, destination string }{
		{"moon", "moon"}, {"venus", "venus"}, {"mars", "mars"},
		{"dark-beyond", "moon"}, {"a-strangers-call", "venus"}, {"coming-war", "unknown"},
		{"ishtar-collective", "venus"},
		{"the-archive", "venus"},
		{"scourge-of-winter", "venus"},
		{"eye-of-a-gate-lord", "venus"},
		{"fist-of-crota", "cosmodrome"},
		{"siege-warmind", "cosmodrome"},
		{"the-dreadnaught", "dreadnaught"},
		{"enemy-of-my-enemy", "dreadnaught"},
		{"promethean-code", "cosmodrome"},
		{"last-rites", "moon"},
		{"regicide", "dreadnaught"},
		{"lost-to-light", "moon"},
		{"sword-crota", "moon"},
		{"the-wakening", "moon"},
		{"exclusion-zone", "mars"},
		{"buried-city", "mars"},
		{"gardens-spire", "mars"},
		{"rising-tide", "mars"},
		{"black-garden", "mars"},
		{"ruling-house", "cosmodrome"},
		{"queens-ransom", "venus"},
		{"wolves-gambit", "venus"},
		{"a-kell-rising", "venus"},
		{"the-silent-fang", "cosmodrome"},
		{"chamber-night", "moon"},
		{"shrine-oryx", "moon"},
		{"guardian-intro", "cosmodrome"}, {"city-arrival", "tower"}, {"warmind", "cosmodrome"},
	} {
		t.Run(tc.kind, func(t *testing.T) {
			if tc.kind == "moon" {
				useBuiltinDestinationSurveyForTest(t, moonDarkBeyondActivity)
			} else if tc.kind == "venus" {
				useBuiltinDestinationSurveyForTest(t, venusIshtarActivity)
			} else if tc.kind == "mars" {
				useBuiltinDestinationSurveyForTest(t, marsExclusionZoneActivity)
			}
			registry := NewRegistry()
			metrics := observability.New("d1", nil)
			metrics.Registry.MustRegister(NewMetricsCollector(registry))
			session := &Session{id: "activity", role: "activity", metricsAccountID: "player", metricsDestination: "cosmodrome", activity: &activityInstance{kind: tc.kind}}
			registry.register(session)
			if gameGauge(t, metrics, "ad_astra_destination_players", tc.destination) != 1 {
				t.Fatal("activity assigned to wrong destination")
			}
			families, err := metrics.Registry.Gather()
			if err != nil {
				t.Fatal(err)
			}
			found := false
			for _, family := range families {
				if family.GetName() != "ad_astra_activity_players" {
					continue
				}
				for _, metric := range family.Metric {
					for _, label := range metric.Label {
						if label.GetName() == "activity" && label.GetValue() == tc.kind && metric.Gauge.GetValue() == 1 {
							found = true
						}
					}
				}
			}
			if !found {
				t.Fatal("known activity counted as unknown")
			}
		})
	}
}

func TestSessionDiagnosticsRetainRecentTraffic(t *testing.T) {
	session := &Session{}
	for i := range 1000 {
		session.recordClientMessage(uint16(i))
		session.recordServerMessage(uint16(i + 1))
	}
	info := session.Snapshot()
	if len(info.ClientIDs) != messageHistoryLimit || len(info.ServerIDs) != messageHistoryLimit {
		t.Fatal("unbounded diagnostics")
	}
	if info.ClientIDs[0] != 1000-messageHistoryLimit || info.ClientIDs[len(info.ClientIDs)-1] != 999 || info.ServerIDs[len(info.ServerIDs)-1] != 1000 {
		t.Fatal("lost most recent traffic")
	}
}
