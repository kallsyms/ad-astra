package bap

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// One launch owns mission state and its replication streams. Session keeps
// transport state; retiring a launch never rebinds its outgoing connections.
// Each launch is bound to its selected account; parallel streams share state.
type activityInstance struct {
	mu                      sync.Mutex
	id, owner               string
	kind                    string
	game                    *game.Instance
	startedAt               time.Time
	gameplayStartedAt       time.Time
	gameplayCompletedAt     time.Time
	resultsScheduled        bool
	missionStatsInitialized bool
	lastSenseStatus         [4]time.Time // activity lock; bounded liveness during active simulation
	sockets                 [4]*Session
	streams                 [4]towerBubbleState     // accessed with the corresponding Session.mu held
	strikeAdmission         [2]strikeAdmissionState // activity mutex; separate private/public generations
	retired                 bool
}

func (s *Session) missionInstance() *activityInstance {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.activity
}
func (s *Session) selectStoryInstance(ctx context.Context, selected bool, launchContext uint32, kinds ...string) error {
	kind := "restoration"
	if len(kinds) != 0 && kinds[0] != "" {
		kind = kinds[0]
	}
	s.mu.Lock()
	old, previousContext := s.activity, s.activityLaunchContext
	s.mu.Unlock()
	if selected && old != nil && old.kind == kind && previousContext == launchContext {
		return nil
	}
	var next *activityInstance
	if selected {
		owner := s.id
		var store game.Store
		if s.server != nil && s.server.Store != nil {
			account, character, err := s.server.selectedAccount(ctx)
			if err != nil {
				return err
			}
			owner = account.ID + "/" + character.ID
			store = s.server.Store
		}
		var nonce [16]byte
		if _, err := rand.Read(nonce[:]); err != nil {
			return err
		}
		id := kind + "-" + hex.EncodeToString(nonce[:])
		var runtime *game.Instance
		if kind == "warmind" || kind == "restoration" || kind == "dark-within" || kind == "guardian-intro" || kind == "city-arrival" {
			var err error
			script := game.RestorationScript
			if kind == "warmind" {
				script = game.WarmindScript
			}
			if kind == "dark-within" {
				script = game.DarkWithinScript
			}
			if kind == "guardian-intro" {
				script = game.GuardianScript
			}
			if kind == "city-arrival" {
				script = `(function(ctx) {})`
			}
			if kind == "warmind" {
				runtime, err = game.OpenDefinition(ctx, id, owner, game.WarmindDefinition(), store)
			} else {
				runtime, err = game.Open(ctx, id, owner, kind, script, store)
			}
			if err != nil {
				return err
			}
			if err = runtime.Dispatch(ctx, game.Event{ID: "created", Type: "activity.created"}); err != nil {
				return err
			}
		} else if kind != "cosmodrome-patrol" && kind != "devils-lair" {
			return fmt.Errorf("unknown activity kind %q", kind)
		}
		next = &activityInstance{id: id, owner: owner, kind: kind, game: runtime, startedAt: time.Now()}
		if s.server != nil {
			s.server.Metrics.WorldEvent(kind, "created")
		}
		slog.Info("mission instance created", "instance_id", id, "owner", owner)
	}
	if old != nil {
		old.mu.Lock()
		if !old.retired && s.server != nil {
			s.server.Metrics.WorldEvent(old.kind, "retired")
		}
		old.retired = true
		old.mu.Unlock()
	}
	s.mu.Lock()
	s.activity = next
	s.activityLaunchContext = launchContext
	s.mu.Unlock()
	return nil
}
func (s *Session) attachStoryInstance() (*activityInstance, int, error) {
	if a := s.missionInstance(); a != nil {
		return a, s.restorationSocket, nil
	}
	if s.server == nil || s.server.Registry == nil {
		return nil, 0, nil
	}
	var candidate *activityInstance
	for _, main := range s.server.Registry.sessionsForRole("main") {
		if !s.matchesActivityAccount(main) {
			continue
		}
		if a := main.missionInstance(); a != nil {
			if candidate != nil && candidate != a {
				return nil, 0, fmt.Errorf("ambiguous mission admission")
			}
			candidate = a
		}
	}
	if candidate == nil {
		return nil, 0, nil
	}
	a := candidate
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.retired {
		return nil, 0, fmt.Errorf("mission is retired")
	}
	for n := range a.sockets {
		if a.kind == "cosmodrome-patrol" && n >= 3 {
			return nil, 0, fmt.Errorf("patrol supports initial streams and the first Mothyards host")
		}
		// Reconnect requires an explicit role/resume handshake which is not decoded
		// yet. Do not guess a closed secondary is a new primary or third host.
		if a.sockets[n] == nil {
			if n == 2 {
				primary := a.sockets[0]
				primary.mu.Lock()
				prepared := primary.restorationSent["mothyards-primary-prepare"] && primary.mothyardsRequested && !primary.closed.Load()
				primary.mu.Unlock()
				if !prepared {
					return nil, 0, fmt.Errorf("public host admission requires a prepared Mothyards peer")
				}
			}
			if n == 3 {
				primary := a.sockets[0]
				primary.mu.Lock()
				prepared := primary.restorationSent["shore-primary-ready"] && primary.shorePreparation.requested && !primary.closed.Load()
				primary.mu.Unlock()
				if !prepared {
					return nil, 0, fmt.Errorf("public host admission requires a prepared shore peer")
				}
			}
			a.sockets[n] = s
			s.mu.Lock()
			s.activity = a
			s.restorationSocket = n + 1
			s.mu.Unlock()
			return a, n + 1, nil
		}
	}
	return nil, 0, fmt.Errorf("restoration mission-host/resume admission not implemented")
}

// Caller holds Session.mu. Role bindings are immutable once admitted.
func (s *Session) restorationWire() *towerBubbleState {
	if s.strikeGuest {
		return &s.towerBubble
	}
	if s.activity != nil && s.restorationSocket >= 1 && s.restorationSocket <= len(s.activity.streams) {
		return &s.activity.streams[s.restorationSocket-1]
	}
	return &s.towerBubble
}
func (a *activityInstance) ready(ctx context.Context) error {
	if a.gameplayStartedAt.IsZero() {
		a.gameplayStartedAt = time.Now()
	}
	if err := a.game.Dispatch(ctx, game.Event{ID: "opening-ready", Type: "activity.ready"}); err != nil {
		return err
	}
	return a.drain(ctx)
}
func (a *activityInstance) drain(ctx context.Context) error {
	if a.game == nil {
		return nil
	}
	// Drain holds the runtime mutex while delivering its outbox. Read the
	// projection state first; the caller's activity lock prevents new input.
	snapshot := a.game.Snapshot()
	return a.game.Drain(ctx, func(c game.Command) error {
		if c.Type == "guardian.effect" {
			s := a.sockets[0]
			if s == nil {
				return fmt.Errorf("guardian activity stream unavailable")
			}
			s.mu.Lock()
			token := s.serviceToken
			s.mu.Unlock()
			if c.Objective == "ship-results" {
				if err := a.sendMissionCountdown(ctx, 0); err != nil {
					return err
				}
			}
			return s.sendGuardianEffect(ctx, SelectedAccountRequest{ServiceToken: token}, c.Objective)
		}
		if c.Type == "activity.complete" {
			return a.completeMission(ctx)
		}
		if c.Type == "activity.results" {
			if err := a.sendMissionCountdown(ctx, 0); err != nil {
				return err
			}
			return a.project(ctx, game.Command{ID: c.ID, Type: "results.present", Objective: c.Objective})
		}
		if c.Type == "activity.xp" {
			return a.awardMissionXP(ctx, c)
		}
		if c.Type == "activity.stats" {
			return a.projectMissionStatsState(ctx, snapshot.State["stats"])
		}
		return a.project(ctx, c)
	})
}

// Full decoding must succeed before any record is applied. Unknown families and
// event-specific incident payloads never acquire guessed mission semantics.
func (a *activityInstance) input(ctx context.Context, s *Session, req SelectedAccountRequest) error {
	if a.retired {
		return nil
	}
	if a.kind == "warmind" {
		if err := a.missionCombatInput(ctx, s, req); err != nil {
			return err
		}
		return a.warmindObjectiveInput(ctx, s, req)
	}
	if a.kind == "dark-within" {
		if err := a.missionCombatInput(ctx, s, req); err != nil {
			return err
		}
		return a.darkWithinObjectiveInput(ctx, s, req)
	}
	if a.kind != "restoration" || s.restorationSocket != 2 {
		return nil
	}
	if a.game.Snapshot().State["phase"] != "crash_site" {
		return nil
	}
	schema := req.Marshal()[21:]
	var event game.Event
	switch req.Kind {
	case SAIncident:
		x, err := DecodeStoryIncident(schema)
		if err != nil {
			return nil
		}
		if len(x.Events) != 1 || len(x.Arguments) != 0 {
			return nil
		}
		id := x.Events[0]
		if (id != 2934 || len(x.Payload) != 13) && (id != 2805 || len(x.Payload) != 58) {
			return nil
		}
		event = game.Event{ID: fmt.Sprintf("ghost/incident/%d", id), Type: "interaction.evidence", Data: map[string]any{"incident": id}}
	case SAKind06:
		x, err := DecodeStorySense(schema)
		if err != nil || x.Prefix != 0 {
			return nil
		}
		for _, r := range x.Records {
			if !restorationGhostSense(r) {
				continue
			}
			event = game.Event{ID: fmt.Sprintf("ghost/sense/%d", r.Sequence), Type: "interaction.evidence", Data: map[string]any{"sensor": true, "sequence": r.Sequence, "record": r}}
			if err := a.game.Dispatch(ctx, event); err != nil {
				return err
			}
			slog.Info("mission sensed interaction", "instance_id", a.id, "sensor", r.Sensor, "sequence", r.Sequence)
		}
		return a.drain(ctx)
	default:
		return nil
	}
	if err := a.game.Dispatch(ctx, event); err != nil {
		return err
	}
	return a.drain(ctx)
}
func restorationGhostSense(r StorySenseRecord) bool {
	if r.Sensor != (StorySensorKey{0xd7f68da0, 4, 52}) || r.State != 1 || !r.Enabled || r.Counter != 0 || r.Words != [2]uint32{1, 0} || len(r.Values) != 2 || r.Sequence == 0 {
		return false
	}
	x, y := r.Values[0], r.Values[1]
	if x.Schema != 0x80802021 || !x.Bool || len(x.Integers) != 1 || x.Integers[0] != 0 || y.Schema != 0x80802a74 || len(y.Integers) != 6 || len(y.Reals) != 3 {
		return false
	}
	for _, n := range y.Integers {
		if n != 0 {
			return false
		}
	}
	return y.Reals[0] == 1 && y.Reals[1] == 0 && y.Reals[2] == 0
}

// Account binding is independent of source port, so authenticated clients behind
// one NAT cannot accidentally attach to another player's mission.
func (s *Session) matchesActivityAccount(main *Session) bool {
	if s.server != nil && s.server.RequireAuthentication {
		return s.authenticatedAccountID != "" && s.authenticatedAccountID == main.authenticatedAccountID
	}
	if host := connectionHost(s.remote); host != "" {
		return host == connectionHost(main.remote)
	}
	return true // transport-free unit harnesses still detect ambiguous selection
}
