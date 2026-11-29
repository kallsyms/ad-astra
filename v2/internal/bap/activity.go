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
	wolvesPreload                 *wolvesGambitDoorPreload
	actorCohorts                  map[string]*authoredStrikeActorCohortState
	cinematic                     *missionCinematicState
	checkpointAdmission           *int8
	lastPatrolSerial              *uint32
	patrolMission                 *patrolMissionState
	publicEvents                  *patrolPublicEvents
	storyApplied                  map[string]bool
	storyPending                  map[string]*storyDeliveryPlan
	presentationRetired           map[string]bool // Handled stale one-shot intent; separate from successful wire delivery.
	retiredMissionPublications    map[string]bool // Cancelled delivery IDs; never successful wire receipts.
	mu                            activityMutex
	metaMu                        sync.RWMutex // Leaf lock synchronizing id/group/retired for readers that cannot acquire mu.
	group                         *missionGroup
	id, owner                     string
	kind                          string
	selection                     DirectorSelection
	policy                        *activityDefinition // Immutable catalog policy captured for this exact launch alias.
	game                          *game.Instance
	startedAt                     time.Time
	gameplayCompletedAt           time.Time
	resultsScheduled              bool
	resultsDeadline               time.Time
	resultsOwner                  *Session
	resultsGeneration             uint64
	resultsDelivered              bool
	resultsTimer                  *time.Timer
	lastSenseStatus               [4]time.Time // activity lock; bounded liveness during active simulation
	sockets                       [4]*Session
	streams                       [4]towerBubbleState // accessed with the corresponding Session.mu held
	missionTimer                  *time.Timer
	missionTimerID                string
	missionTimerGeneration        uint64
	missionTimerRequired          []int
	startupPresentationTimer      *time.Timer
	startupPresentationGeneration uint64
	startupPresentationRetryAt    time.Time
	devilsInteraction             devilsInteractionEvidence
	checkpoint                    checkpointSession
	checkpointLife                missionCheckpointLife
	playerLifecycle               *missionPlayerLifecycleEvidence
	processingPlayerLifecycle     bool
	respawnRestriction            *missionRespawnRestrictionPublication
	retired                       bool
	projectingCommands            bool
	guardianCompletionRunning     bool
}

func (a *activityInstance) instanceID() string {
	a.metaMu.RLock()
	id := a.id
	a.metaMu.RUnlock()
	return id
}

func (a *activityInstance) missionGroup() *missionGroup {
	a.metaMu.RLock()
	g := a.group
	a.metaMu.RUnlock()
	return g
}

func (a *activityInstance) isRetired() bool {
	a.metaMu.RLock()
	retired := a.retired
	a.metaMu.RUnlock()
	return retired
}

func (a *activityInstance) setRetired(retired bool) {
	a.metaMu.Lock()
	a.retired = retired
	a.metaMu.Unlock()
}

func (a *activityInstance) hasLiveSocket() bool {
	return a.hasLiveSocketExcept(nil)
}

func (a *activityInstance) hasLiveSocketExcept(excluded *Session) bool {
	for _, sock := range a.sockets {
		if sock != nil && sock != excluded && !sock.closed.Load() {
			return true
		}
	}
	return false
}

// Caller holds a.mu.
func (a *activityInstance) retireOnDisconnectLocked(s *Session) {
	if !a.isRetired() && s != nil && s.server != nil {
		s.server.Metrics.WorldEvent(a.kind, "retired")
	}
	party := a.checkpoint.party
	a.checkpoint.cancel()
	a.cancelRespawnRestriction()
	a.cancelMissionDeadline()
	a.cancelStartupPresentationTimer()
	a.cancelMissionResultsTimer()
	a.setRetired(true)
	a.leaveMissionGroup()
	if party != nil && party.committed {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		err := party.resume(ctx)
		cancel()
		if err != nil {
			slog.Warn("party checkpoint disconnect continuation", "instance_id", a.instanceID(), "error", err)
		}
	}
}

// Caller holds a.mu.
func (a *activityInstance) handleStreamDisconnectLocked(s, main *Session) {
	owned := false
	for role, sock := range a.sockets {
		if sock == s {
			owned = true
			for _, required := range a.missionTimerRequired {
				if required == role {
					a.cancelMissionDeadline()
					break
				}
			}
		}
	}
	if !owned {
		return
	}
	if a.sockets[0] == s {
		a.cancelStartupPresentationTimer()
		a.cancelMissionResultsTimer()
	}
	if a.respawnRestriction != nil && a.respawnRestriction.scope.session == s {
		a.cancelRespawnRestriction()
	}
	if !a.hasLiveSocketExcept(s) {
		a.cancelMissionDeadline()
		a.cancelStartupPresentationTimer()
		a.cancelMissionResultsTimer()
		a.cancelRespawnRestriction()
		if main == nil || main.closed.Load() {
			a.retireOnDisconnectLocked(s)
		}
	}
}

func (s *Session) missionInstance() *activityInstance {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.activity
}
func (s *Session) selectMissionInstance(ctx context.Context, selected bool, launchContext uint32, selection DirectorSelection) error {
	definition, supported := activityDefinitions[selection]
	kind := definition.Kind
	if selected && !supported {
		return fmt.Errorf("unknown activity selection %08x/%08x", selection.ActivityHash, selection.ActivityType)
	}
	s.mu.Lock()
	old, previousContext := s.activity, s.activityLaunchContext
	s.mu.Unlock()
	if selected && old != nil && old.selection == selection && previousContext == launchContext {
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
		if mission, ok := definition.gameDefinition(); ok {
			mission.ActivityHash = selection.ActivityHash
			var err error
			runtime, err = game.OpenDefinition(ctx, id, owner, mission, store)
			if err != nil {
				return err
			}
			if err = runtime.Dispatch(ctx, game.Event{ID: "created", Type: "activity.created"}); err != nil {
				return err
			}
		} else if definition.Catalog == "" {
			return fmt.Errorf("unknown activity kind %q", kind)
		} else if err := game.CreateUnscriptedActivityWithHash(ctx, id, owner, kind, selection.ActivityHash, store); err != nil {
			return err
		}
		next = &activityInstance{id: id, owner: owner, kind: kind, selection: selection, policy: &definition, game: runtime, startedAt: time.Now()}
		next.initializeMissionGroup(s)
		if s.server != nil {
			s.server.Metrics.WorldEvent(kind, "created")
		}
		slog.Info("mission instance created", "instance_id", id, "owner", owner)
	}
	// Retirement is final in memory. Finish switching to the new instance even
	// if recording the departure fails, so the session never keeps a retired
	// instance; the persistence error is still reported to the caller.
	var departErr error
	if old != nil {
		old.mu.Lock()
		if !old.isRetired() && s.server != nil {
			s.server.Metrics.WorldEvent(old.kind, "retired")
		}
		party := old.checkpoint.party
		old.checkpoint.cancel()
		old.cancelRespawnRestriction()
		old.cancelMissionDeadline()
		old.cancelStartupPresentationTimer()
		old.cancelMissionResultsTimer()
		old.setRetired(true)
		old.leaveMissionGroup()
		if party != nil && party.committed {
			if err := party.resume(ctx); err != nil {
				slog.Warn("party checkpoint launch departure continuation", "instance_id", old.id, "error", err)
			}
		}
		if s.server != nil && s.server.Store != nil {
			if account, character, ok := old.ownerIdentity(); ok {
				departErr = s.server.Store.DepartGameParticipant(ctx, old.id, account, character)
			}
		}
		old.mu.Unlock()
	}
	s.mu.Lock()
	s.activity = next
	s.activityLaunchContext = launchContext
	s.mu.Unlock()
	return departErr
}

// Caller holds Session.mu. Role bindings are immutable once admitted.
func (s *Session) restorationWire() *towerBubbleState {
	if s.selectedCoreOwned {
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
	// Replacement admissions obtain their own baseline; a committed retry
	// cannot wait on a departed participant's previous writer.
	participants := a.missionProjectionParticipants()
	if a.group != nil && a.group.checkpointAttempt != nil && a.group.checkpointAttempt.cancelEvent != nil {
		return a.group.checkpointAttempt.cancelForRevive(ctx)
	}
	for _, participant := range participants {
		if participant.checkpointPolicy() != nil {
			participant.observeCheckpointLife()
		}
		if err := participant.reconcileRespawnRestriction(ctx, snapshot.State, false); err != nil {
			return err
		}
	}
	previousProjection := make(map[*activityInstance]bool, len(participants))
	for _, participant := range participants {
		previousProjection[participant] = participant.projectingCommands
		participant.projectingCommands = true
	}
	err := a.game.Drain(ctx, func(c game.Command) error {
		for _, participant := range participants {
			if err := participant.deliverMissionCommand(ctx, c, snapshot.State); err != nil {
				return err
			}
		}
		return nil
	})
	for _, participant := range participants {
		participant.projectingCommands = previousProjection[participant]
	}
	if err == nil {
		for _, participant := range participants {
			if err := participant.reconcileRespawnRestriction(ctx, snapshot.State, true); err != nil {
				return err
			}
		}
		coordinator := a
		if g := a.missionGroup(); g != nil {
			g.mu.Lock()
			if g.host != nil {
				coordinator = g.host
			}
			g.mu.Unlock()
		}
		coordinator.scheduleRestorationScan(ctx)
		coordinator.scheduleWarmindScan(ctx)
		coordinator.scheduleStartupPresentation(ctx)
		if adapter := coordinator.missionAdapter(); adapter != nil && adapter.Schedule != nil {
			adapter.Schedule(ctx, coordinator)
		}
		for _, participant := range a.missionParticipants() {
			participant.resumeMissionResults(ctx)
			if err = participant.resumeGuardianCompletion(ctx); err != nil {
				return err
			}
		}
	}
	if err == nil {
		return a.resumeMissionPlayerLifecycle(ctx)
	}
	return err
}

// Each participant retains its own frozen publication receipts and private
// investment projection. The common outbox advances only after every active
// participant has acknowledged this command.
func (a *activityInstance) deliverMissionCommand(ctx context.Context, c game.Command, state map[string]any) error {
	project := a.missionProjector(state)
	if err := a.persistMissionCheckpoint(ctx, c); err != nil {
		return err
	}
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
		return a.completeMissionForSnapshot(ctx, project, c, state)
	}
	if c.Type == "activity.results" {
		return project(ctx, game.Command{ID: c.ID, Type: "results.present", Objective: c.Objective})
	}
	if c.Type == "activity.xp" {
		return a.awardMissionXP(ctx, c)
	}
	if c.Type == "activity.stats" {
		return a.projectParticipantMissionStats(ctx, state)
	}
	if a.kind == "warmind" && c.Type == "objective.activate" && c.Objective == "warmind_reach_shore" {
		if err := a.awardWarmindSparrow(ctx); err != nil {
			return err
		}
	}
	if a.kind == "warmind" && isWarmindAmplifierCommand(c) {
		return a.projectWarmindAmplifier(ctx, c, state)
	}
	return project(ctx, c)
}

// Full decoding must succeed before any record is applied. Unknown families and
// event-specific incident payloads never acquire guessed mission semantics.
func (a *activityInstance) input(ctx context.Context, s *Session, req SelectedAccountRequest) error {
	if a.isRetired() {
		return nil
	}
	if a.game == nil {
		return a.unscriptedQuestKillInput(ctx, s, req)
	}
	if adapter := a.missionAdapter(); adapter != nil && adapter.Input != nil {
		if a.game == nil {
			return nil
		}
		if adapter.CombatInput {
			if err := a.missionCombatInput(ctx, s, req); err != nil {
				return err
			}
		}
		return adapter.Input(ctx, a, s, req)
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
