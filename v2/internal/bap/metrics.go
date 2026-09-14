package bap

import (
	"context"
	"strings"
	"time"

	"github.com/prometheus/client_golang/prometheus"
)

var metricDestinations = []string{"tower", "reef", "cosmodrome", "moon", "venus", "mars", "dreadnaught", "unknown"}

// Record admission on the receiving stream, not the Director selection or the
// persisted last destination (which can remain set while the player is in orbit).
func (s *Session) noteMetricsAdmission(ctx context.Context) {
	mode := s.destinationProjectionMode(ctx)
	destination := "unknown"
	switch {
	case strings.HasPrefix(mode, "moon_"):
		destination = "moon"
	case strings.HasPrefix(mode, "venus_"):
		destination = "venus"
	case strings.HasPrefix(mode, "mars_"):
		destination = "mars"
	case strings.HasPrefix(mode, "reef_"):
		destination = "reef"
	case mode == "" || mode == DestinationProjectionModeTowerInventory:
		destination = "tower"
	}
	guardian := s.guardianIntro(ctx)
	if guardian {
		destination = "cosmodrome"
	}
	s.mu.Lock()
	if s.activity != nil {
		destination = "cosmodrome"
	} // supported story/patrol instances
	if s.server != nil && strings.HasPrefix(s.server.ActivityAuthorityOverride, "dreadnaught") {
		destination = "dreadnaught"
	}
	s.metricsDestination = destination
	if guardian {
		s.metricsActivity = "guardian-rises"
	}
	s.mu.Unlock()
}

type gameMetrics struct {
	registry                                   *Registry
	connected, active, players, worlds, queues *prometheus.Desc
	activityPlayers, activityWorlds            *prometheus.Desc
	matchmakingPlayers, matchmakingGroups      *prometheus.Desc
}

func NewMetricsCollector(r *Registry) prometheus.Collector {
	labels := prometheus.Labels{"service": "d1"}
	return &gameMetrics{r,
		prometheus.NewDesc("ad_astra_players_connected", "Distinct accounts with live registered main BAP sessions (includes menus and orbit).", nil, labels),
		prometheus.NewDesc("ad_astra_players_active", "Distinct accounts with an admitted, live activity stream; includes loading, excludes orbit-only accounts.", nil, labels),
		prometheus.NewDesc("ad_astra_destination_players", "Distinct accounts with admitted activity streams by destination; overlap is possible during travel.", []string{"destination"}, labels),
		prometheus.NewDesc("ad_astra_world_instances", "Live admitted world instances by destination; parallel bubble streams share an instance.", []string{"destination"}, labels),
		prometheus.NewDesc("ad_astra_bap_outbound_batches_queued", "Queued outbound batches summed across live sessions.", []string{"role"}, labels),
		prometheus.NewDesc("ad_astra_activity_players", "Admitted accounts by bounded activity name.", []string{"activity"}, labels),
		prometheus.NewDesc("ad_astra_activity_world_instances", "Live admitted world instances by bounded activity name.", []string{"activity"}, labels),
		prometheus.NewDesc("ad_astra_matchmaking_searches", "Unexpired strike searches awaiting activity handoff.", nil, labels),
		prometheus.NewDesc("ad_astra_matchmaking_groups", "FIFO strike search groups with waiting accounts; not proof of joined fireteams.", nil, labels),
	}
}
func (c *gameMetrics) Describe(ch chan<- *prometheus.Desc) {
	for _, d := range []*prometheus.Desc{c.connected, c.active, c.players, c.worlds, c.queues, c.activityPlayers, c.activityWorlds, c.matchmakingPlayers, c.matchmakingGroups} {
		ch <- d
	}
}

func (c *gameMetrics) Collect(ch chan<- prometheus.Metric) {
	r := c.registry
	searching, groups := r.matchmaker.count(time.Now())
	ch <- prometheus.MustNewConstMetric(c.matchmakingPlayers, prometheus.GaugeValue, float64(searching))
	ch <- prometheus.MustNewConstMetric(c.matchmakingGroups, prometheus.GaugeValue, float64(groups))
	// Never hold the registry mutex while taking a session/instance mutex: the
	// gameplay paths use instance -> registry and instance -> session ordering.
	r.mu.RLock()
	sessions := make([]*Session, 0, len(r.sessions))
	for _, s := range r.sessions {
		sessions = append(sessions, s)
	}
	r.mu.RUnlock()
	activityPlayers := map[string]map[string]bool{}
	activityWorlds := map[string]map[any]bool{}
	for _, name := range []string{"tower", "reef", "guardian-rises", "restoration", "dark-within", "devils-lair", "cosmodrome-patrol", "moon-replay", "venus-replay", "mars-replay", "dreadnaught-replay", "unknown"} {
		activityPlayers[name] = map[string]bool{}
		activityWorlds[name] = map[any]bool{}
	}
	connected := map[string]bool{}
	active := map[string]bool{}
	players := map[string]map[string]bool{}
	worlds := map[string]map[any]bool{}
	queues := map[string]int{"main": 0, "activity": 0}
	for _, d := range metricDestinations {
		players[d] = map[string]bool{}
		worlds[d] = map[any]bool{}
	}
	for _, s := range sessions {
		if s.closed.Load() {
			continue
		}
		account := s.metricsAccountID
		if account == "" {
			account = s.authenticatedAccountID
		}
		if account == "" {
			continue
		} // no guessed player counts from source IPs
		if s.role == "main" {
			connected[account] = true
		}
		role := s.role
		if role != "main" && role != "activity" {
			role = "other"
		}
		queues[role] += len(s.outbound)
		s.mu.Lock()
		d, a, activity := s.metricsDestination, s.activity, s.metricsActivity
		s.mu.Unlock()
		if s.role != "activity" || d == "" {
			continue
		}
		if players[d] == nil {
			d = "unknown"
		}
		var instance any = account // legacy solo worlds: all streams for account/destination
		if a != nil {
			a.mu.Lock()
			retired := a.retired
			activity = a.kind
			a.mu.Unlock()
			if retired {
				continue
			}
			instance = a
		} else {
			r.towerMu.Lock()
			tower := s.sharedTower
			r.towerMu.Unlock()
			if tower != nil {
				tower.mu.Lock()
				retired := tower.retired
				tower.mu.Unlock()
				if retired {
					continue
				}
				instance = tower
				d = "tower"
			}
		}
		// Re-check after taking locks: teardown may have happened during the snapshot.
		if s.closed.Load() {
			continue
		}
		if activity == "" {
			activity = d
			switch d {
			case "moon", "venus", "mars", "dreadnaught":
				activity = d + "-replay"
			}
		}
		if activityPlayers[activity] == nil {
			activity = "unknown"
		}
		activityPlayers[activity][account] = true
		activityWorlds[activity][instance] = true
		active[account] = true
		players[d][account] = true
		worlds[d][instance] = true
	}
	ch <- prometheus.MustNewConstMetric(c.connected, prometheus.GaugeValue, float64(len(connected)))
	ch <- prometheus.MustNewConstMetric(c.active, prometheus.GaugeValue, float64(len(active)))
	for _, d := range metricDestinations {
		ch <- prometheus.MustNewConstMetric(c.players, prometheus.GaugeValue, float64(len(players[d])), d)
		ch <- prometheus.MustNewConstMetric(c.worlds, prometheus.GaugeValue, float64(len(worlds[d])), d)
	}
	for name, players := range activityPlayers {
		ch <- prometheus.MustNewConstMetric(c.activityPlayers, prometheus.GaugeValue, float64(len(players)), name)
		ch <- prometheus.MustNewConstMetric(c.activityWorlds, prometheus.GaugeValue, float64(len(activityWorlds[name])), name)
	}
	for role, n := range queues {
		ch <- prometheus.MustNewConstMetric(c.queues, prometheus.GaugeValue, float64(n), role)
	}
}
