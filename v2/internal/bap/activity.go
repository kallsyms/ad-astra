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
	storyApplied              map[string]bool
	storyPending              map[string]*storyDeliveryPlan
	mu                        sync.Mutex
	id, owner                 string
	kind                      string
	game                      *game.Instance
	startedAt                 time.Time
	gameplayCompletedAt       time.Time
	resultsScheduled          bool
	lastSenseStatus           [4]time.Time // activity lock; bounded liveness during active simulation
	sockets                   [4]*Session
	streams                   [4]towerBubbleState     // accessed with the corresponding Session.mu held
	strikeAdmission           [2]strikeAdmissionState // activity mutex; separate private/public generations
	warmindScanTimer          *time.Timer
	warmindScanTimerID        string
	devilsInteraction         devilsInteractionEvidence
	devilsCheckpoint          devilsCheckpointSession
	retired                   bool
	projectingCommands        bool
	guardianCompletionRunning bool

	restorationScanTimer      *time.Timer
	restorationScanTimerStage string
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
			account, character, err := s.accountProjectionState(ctx)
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
		if kind == "devils-lair" || kind == "warmind" || kind == "restoration" || kind == "dark-within" || kind == "guardian-intro" || kind == "city-arrival" {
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
			if kind == "devils-lair" {
				runtime, err = game.OpenDefinition(ctx, id, owner, game.DevilsLairDefinition(), store)
			} else if kind == "warmind" {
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
		} else if kind != "cosmodrome-patrol" && kind != "venus" && kind != "moon" && kind != "mars" {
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
		old.devilsCheckpoint.cancel()
		old.retired = true
		old.mu.Unlock()
	}
	s.mu.Lock()
	s.activity = next
	s.activityLaunchContext = launchContext
	s.mu.Unlock()
	return nil
}

// Caller holds Session.mu. Role bindings are immutable once admitted.
func (s *Session) restorationWire() *towerBubbleState {
	if s.strikeGuest || s.selectedCoreOwned {
		return &s.towerBubble
	}
	if s.activity != nil && s.restorationSocket >= 1 && s.restorationSocket <= len(s.activity.streams) {
		return &s.activity.streams[s.restorationSocket-1]
	}
	return &s.towerBubble
}
func (a *activityInstance) ready(ctx context.Context) error {
	if a.game == nil {
		return fmt.Errorf("activity %q has no gameplay script", a.kind)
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
	project := a.project
	if a.kind == "devils-lair" {
		project = func(ctx context.Context, c game.Command) error {
			return a.projectDevilsLairState(ctx, c, snapshot.State)
		}
	}
	wasProjecting := a.projectingCommands
	a.projectingCommands = true
	err := a.game.Drain(ctx, func(c game.Command) error {
		if c.Type == "guardian.effect" {
			s := a.sockets[0]
			if s == nil {
				return fmt.Errorf("guardian activity stream unavailable")
			}
			s.mu.Lock()
			token := s.serviceToken
			s.mu.Unlock()
			if c.Objective == "ship-results" {
				if err := a.publishGuardianCompletionCountdown(ctx); err != nil {
					return err
				}
			}
			return a.sendGuardianEffectLocked(ctx, s, SelectedAccountRequest{ServiceToken: token}, c.Objective)
		}
		if c.Type == "activity.complete" {
			return a.completeMissionWithProject(ctx, project)
		}
		if c.Type == "activity.results" {
			return project(ctx, game.Command{ID: c.ID, Type: "results.present", Objective: c.Objective})
		}
		if c.Type == "activity.xp" {
			return a.awardMissionXP(ctx, c)
		}
		if c.Type == "activity.stats" {
			return a.projectMissionStatsState(ctx, snapshot.State["stats"])
		}
		if a.kind == "warmind" && c.Type == "objective.activate" && c.Objective == "warmind_reach_shore" {
			if err := a.awardWarmindSparrow(ctx); err != nil {
				return err
			}
		}
		if a.kind == "warmind" && isWarmindAmplifierCommand(c) {
			return a.projectWarmindAmplifier(ctx, c, snapshot.State)
		}
		return project(ctx, c)
	})
	a.projectingCommands = wasProjecting
	if err == nil {
		a.scheduleRestorationScan(ctx)
		a.scheduleWarmindScan(ctx)
		err = a.resumeGuardianCompletion(ctx)
	}
	return err
}

// Full decoding must succeed before any record is applied. Unknown families and
// event-specific incident payloads never acquire guessed mission semantics.
func (a *activityInstance) input(ctx context.Context, s *Session, req SelectedAccountRequest) error {
	if a.retired {
		return nil
	}
	if a.kind == "devils-lair" {
		if a.game == nil {
			return nil
		}
		if err := a.missionCombatInput(ctx, s, req); err != nil {
			return err
		}
		return a.devilsObjectiveInput(ctx, s, req)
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
	if a.kind == "restoration" {
		return a.restorationMissionInput(ctx, s, req)
	}
	return nil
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
