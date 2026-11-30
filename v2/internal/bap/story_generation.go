package bap

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/kallsyms/ad-astra/v2/internal/game"
)

type storyMissionState struct {
	Kind              string
	Ready             bool
	Started           bool
	PlayerReadmission bool // The encounter already started before transport replacement.
	Request           *bubbleReference
	RequestGeneration byte
	RequestState      int8
}

func generatedStoryKind(selection DirectorSelection) string {
	definition := activityDefinitions[selection]
	if definition.StoryProtocol {
		return definition.Kind
	}
	return ""
}
func (s *Session) generatedStoryActive() bool {
	s.mu.Lock()
	core := s.selectedCore
	s.mu.Unlock()
	if core != nil {
		return core.Story != nil
	}
	return generatedStoryKind(s.ownedActivitySelection()) != ""
}
func (s *Session) handleGeneratedStory(ctx context.Context, req SelectedAccountRequest) (err error) {
	defer func() {
		if errors.Is(err, errStoryStreamPending) {
			err = nil
		}
	}()
	if req.Kind == SAJoinRequest {

		if _, err := s.handleSelectedAccountCore(ctx, req); err != nil {
			return err
		}
		s.mu.Lock()
		core := s.selectedCore
		s.mu.Unlock()
		if core == nil || core.Story == nil {
			return fmt.Errorf("story join lacks owned mission")
		}
		if core.Role == SelectedAccountPrimaryStream {
			if err := s.attachGeneratedMission(core.Story.Kind); err != nil {
				return err
			}
			return nil
		}
		return nil
	}
	if handled, err := s.handleCheckpointAuxiliaryReload(ctx, req); handled || err != nil {
		return err
	}
	unlock, err := s.lockDestinationAdmission(req)
	if err != nil {
		return err
	}
	core := s.selectedCore
	if core == nil || core.Story == nil {
		unlock()
		return fmt.Errorf("story request before admission")
	}
	if core.PeerWithdrawn && (req.Kind == SAKind06 || req.Kind == SAIncident) {
		unlock()
		return fmt.Errorf("withdrawn peer cannot report gameplay")
	}
	unlock()
	if handled, err := s.handleGeneratedArmedCheckpointRelease(ctx, req); handled || err != nil {
		return err
	}
	if handled, err := s.handleMissionGroupCrossing(ctx, req); handled || err != nil {
		return err
	}
	if handled, err := s.handleGeneratedCheckpointControl(ctx, req); handled || err != nil {
		return err
	}
	if req.Kind == SAClientAuthoritativeDataUpdate {
		authority, ok := decodeWorldAuthority(req.Body)
		if !ok {
			return fmt.Errorf("invalid story world authority")
		}
		if err := s.bindStoryWorld(authority); err != nil {
			return err
		}
	}
	crossingHandled := false
	if req.Kind == 0x20 || req.Kind == 0x19 || req.Kind == 0x1a {
		crossingHandled, err = s.handlePrivateBubble(ctx, req, req.Body, func(bubbleReference) ([]byte, error) { return nil, nil })
		if err != nil {
			return err
		}
		// Authored scenes reconcile retained player readiness after a successful
		// crossing acknowledgement. Other adapters keep their existing flow.
		if crossingHandled {
			adapter := core.activityAdapter()
			if adapter == nil || adapter.ReconcileScene == nil {
				return nil
			}
		}
	}
	// Scripted destinations retain the existing owned intro-cinematic
	// consumer. Other mission incidents still enter only the adapter below.
	if (req.Kind != SAIncident || core.Startup != nil) && !crossingHandled {
		if _, err := s.handleSelectedAccountCore(ctx, req); err != nil {
			return err
		}
		if req.Kind == SAPeerLeaveRequest {
			// The core has finished publication and retired this admission.
			// Departure cannot continue through gameplay admission checks.
			return nil
		}
	}
	if withdrawn, err := s.finishCheckpointAuxiliaryReload(ctx); withdrawn || err != nil {
		return err
	}
	main := s.associatedMain()
	if main == nil {
		return fmt.Errorf("story event lost investment owner")
	}
	main.resourcePublishMu.Lock()
	mainLocked := true
	defer func() {
		if mainLocked {
			main.resourcePublishMu.Unlock()
		}
	}()
	s.mu.Lock()
	join := s.resourceJoin
	s.mu.Unlock()
	if join == nil {
		return fmt.Errorf("story event lacks admission")
	}
	if err := s.validateActivityServiceLease(*join); err != nil {
		return err
	}
	a := s.missionInstance()
	if a == nil {
		// Ambient public managers intentionally have no authored story socket.
		// Personal combat observers join their authenticated current service to
		// the owned player without making that manager a mission authority.
		a = main.missionInstance()
		if a == nil {
			return nil
		}
		a.mu.Lock()
		defer a.mu.Unlock()
		main.resourcePublishMu.Unlock()
		mainLocked = false
		if err := a.publicEventInput(ctx, main, s, req); err != nil {
			return err
		}
		if err := a.ambientMissionDeathInput(ctx, s, req); err != nil {
			return err
		}
		return a.ambientQuestKillInput(ctx, main, s, req)
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	main.resourcePublishMu.Unlock()
	mainLocked = false
	if a.retired || s.restorationSocket < 1 || a.sockets[s.restorationSocket-1] != s {
		return nil
	}
	// Cosmodrome public areas retain authored auxiliary sockets. Only their
	// current-world producer enters event persistence; primary startup still
	// follows its existing admission path without a public world.
	if core.Role == SelectedAccountCurrentWorldStream {
		if err := a.publicEventInput(ctx, main, s, req); err != nil {
			return err
		}
	}
	if core.Role == SelectedAccountPrimaryStream && core.Story != nil && core.Story.PlayerReadmission {
		// Retained mission output can require this replacement's Started
		// receipt. Admit its native player first through the ordinary whole-write
		// handshake, before an input or cinematic readiness fence can wait on it.
		if err := a.advanceRetainedStoryStartup(ctx, s, core); err != nil {
			return err
		}
	}
	if err := a.observeMissionCinematic(ctx, s, req); err != nil {
		return err
	}
	if err := a.advanceMissionCinematic(ctx, s); err != nil {
		return err
	}
	movieActive := a.cinematic != nil && !a.cinematic.completed
	if !movieActive {
		if err := a.input(ctx, s, req); err != nil {
			return err
		}
	}
	if err := s.handleCollectibleIncident(ctx, a, req); err != nil {
		return err
	}
	if err := a.advanceStoryStartup(ctx, s, req, core); err != nil {
		return err
	}
	if adapter := a.activityAdapter(); !movieActive && adapter != nil && adapter.ReconcileScene != nil {
		if err := adapter.ReconcileScene(ctx, a, s); err != nil {
			return err
		}
	}
	if a.patrolDestination() != nil {
		if err := a.patrolMissionInput(ctx, s, req); err != nil {
			return err
		}
		return s.handlePatrolBountyIncident(ctx, a, req)
	}
	if a.checkpointPolicy() != nil && s.restorationSocket == 1 {
		a.observeCheckpointLife()
	}

	if req.Kind == SAKind06 {
		if response, ok, err := a.senseStatus(s, req, time.Now()); err != nil {
			return err
		} else if ok {
			return s.sendSelectedAccountResponsesAndWait(ctx, []SelectedAccountResponse{response})
		}
	}
	return a.drain(ctx)
}

// Caller holds the launch's activity mutex after admission and sensed-state
// validation. Readiness owns a phase transition; investment/resource traffic
// and ordinary sensor feedback retain their separate publication demands.
func (a *activityInstance) advanceStoryStartup(ctx context.Context, s *Session, _ SelectedAccountRequest, core *selectedAccountCore) error {
	// Validated manager observations remain demand after a projection, dispatch
	// or outbox failure. Ordinary owned traffic may retry them without another
	// C06; a manager that never reported readiness remains ineligible below.
	return a.advanceRetainedStoryStartup(ctx, s, core)
}

func (a *activityInstance) advanceRetainedStoryStartup(ctx context.Context, s *Session, core *selectedAccountCore) error {
	if core != nil && core.Role == SelectedAccountPrimaryStream {
		s.mu.Lock()
		if a.retired || a.sockets[0] != s || s.selectedCore != core || core.Story == nil || core.Story.Kind != a.kind || s.closed.Load() {
			s.mu.Unlock()
			return errStoryStreamPending
		}
		sensed, ok := core.Senses[core.primaryPlayerSensorKey()]
		current := s.towerBubble.current
		insertion := core.Definition.InitialInsertion
		startupComplete := true
		if core.Story.PlayerReadmission {
			insertion = core.ResumedScene
		} else if core.Startup != nil {
			insertion = core.Startup.Playable.Index
			startupComplete = core.Startup.Complete
		}
		ready := startupComplete && core.Published && current != nil && current.Index == insertion && ok && sensed.PlayerState != nil && sensed.PlayerState.Core.ContentOrdinal == insertion>>3 && sensed.PlayerState.Core.Ready()
		started := ready && sensed.PlayerState.Core.Started() && core.Load.GoalPhase == 0 && !core.Publication.loadPending()
		acknowledged, opened := core.Story.Ready, core.Story.Started
		s.mu.Unlock()
		if started && !opened && !core.Story.PlayerReadmission {
			if err := a.acquireActivityStartQuests(ctx, s); err != nil {
				return err
			}
		}
		if core.Story.PlayerReadmission || core.Selection.ActivityType == directorActivityTypePatrol || core.Selection.ActivityType == directorActivityTypeSocial {
			return a.advancePlayerAdmission(ctx, s, core, ready, started, acknowledged, opened)
		}
		if ready && !started && !acknowledged {
			life := initialActivityLifetimeState(ActivityLifetimeReady)
			if a.checkpointPolicy() != nil {
				s.mu.Lock()
				if retained, ok := core.MissionAuthority[core.lifetimeSensorKey()].(ActivityLifetimeState); ok {
					life = retained
					life.Phase = ActivityLifetimeReady
				}
				s.mu.Unlock()
			}
			if err := a.projectStoryCommands(ctx, "activity.ready", []storySensorCommand{{Role: 1, Registry: core.lifetimeSensorKey().Key, Name: "lifetime", Family: 16, State: life}}); err != nil {
				return err
			}
			s.mu.Lock()
			core.Story.Ready = true
			s.mu.Unlock()
		}
		if started && !opened {
			stages := []string{"player-ready", "opening-objective"}
			if a.group != nil && a.group.started {
				stages = stages[:1]
			}
			for _, stage := range stages {
				if err := a.project(ctx, game.Command{Type: "activity." + stage, Objective: a.kind}); err != nil {
					return err
				}
				if stage == "player-ready" {
					if adapter := a.activityAdapter(); adapter != nil && adapter.StartupPresentation != nil && len(adapter.StartupPresentation.InitialCommands) != 0 {
						if err := a.projectStoryCommands(ctx, "activity.startup-presentation-initial", adapter.StartupPresentation.InitialCommands); err != nil {
							return err
						}
					}
				}
			}
			s.mu.Lock()
			core.Story.Ready = true
			s.mu.Unlock()
			if err := a.ready(ctx); err != nil {
				return err
			}
			if err := a.armStartupPresentation(ctx, s, core); err != nil {
				return err
			}
			if a.group != nil {
				a.group.started = true
			}
			s.mu.Lock()
			if s.selectedCore != core || a.sockets[0] != s || s.closed.Load() {
				s.mu.Unlock()
				return errStoryStreamPending
			}
			core.Story.Started = true
			s.mu.Unlock()
			a.scheduleStartupPresentation(ctx)
		}
	}
	return nil
}

// Open-world activity startup acknowledges the admitted player without advancing a
// scripted mission lifetime. July30 primary frames13742/13917 retain lifetime
// Initial and acknowledge Ready/Started respectively; neither starts a mission
// objective or changes its already-running gameplay clock. Reef social uses
// the same player handshake with an initially Playing social lifetime
// (July30 frames37247/37261/37298).
// Transport replacement uses this same player-only handshake: replaying a
// mission's opening commands would rewind the retained encounter and clock.
func (a *activityInstance) advancePlayerAdmission(ctx context.Context, s *Session, core *selectedAccountCore, ready, started, acknowledged, opened bool) error {
	if !ready || (acknowledged && !started) || opened {
		return nil
	}
	s.mu.Lock()
	player := core.currentMissionPlayer(core.primaryPlayerSensorKey())
	if core.playerAdmissionID == "" {
		core.playerAdmissionID = uuid.NewString()
	}
	admissionID := core.playerAdmissionID
	s.mu.Unlock()
	stage := "admission.player-ready"
	if started {
		player.Unknown44 = 1
		stage = "admission.player-started"
	}
	// The activity's delivery ledger outlives a transport. A new native
	// manager needs its own acknowledgement even when C03 reclaims the same
	// service token and selection generation. Retry this core's frozen plan.
	stage += "/" + admissionID
	if err := a.projectStoryCommands(ctx, stage, []storySensorCommand{{Role: 1, Registry: core.primaryPlayerSensorKey().Key, Name: "players[0]", Family: 12, State: missionPlayerState{player}}}); err != nil {
		return err
	}
	s.mu.Lock()
	core.Story.Ready = true
	core.Story.Started = started
	s.mu.Unlock()
	return nil
}

// Bind ambient mission services by their first live authored world reference.
// Primary and auxiliary service leases are already authenticated. Reconnects
// replace only a closed owner, retaining its authority before the first scene.
func (s *Session) bindStoryWorld(authority worldAuthority) error {
	s.mu.Lock()
	core := s.selectedCore
	already := s.activity != nil
	var reference *worldReference
	if core != nil && core.Role != SelectedAccountPrimaryStream {
		reference, _ = core.auxiliarySceneReference(&authority)
	}
	s.mu.Unlock()
	if core == nil || core.Story == nil || core.Role == SelectedAccountPrimaryStream {
		return nil
	}
	main := s.associatedMain()
	if main == nil {
		return fmt.Errorf("story world has no investment owner")
	}
	main.resourcePublishMu.Lock()
	defer main.resourcePublishMu.Unlock()
	s.mu.Lock()
	join := s.resourceJoin
	s.mu.Unlock()
	if join == nil {
		return fmt.Errorf("story world lacks admission")
	}
	if err := s.validateActivityServiceLease(*join); err != nil {
		return err
	}
	a := main.missionInstance()
	if a == nil || a.kind != core.Story.Kind {
		return fmt.Errorf("story world selection retired")
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.retired {
		return fmt.Errorf("story world mission retired")
	}
	if already {
		if s.missionInstance() != a {
			return fmt.Errorf("story world belongs to a retired mission")
		}
		return nil
	}
	// Fresh target intent uses the same authored ownership split with or
	// without checkpoint history. It does not inherit the context Current.
	target := core.initialPublicAuxiliaryTarget(authority)
	if target != nil {
		reference = target
	}
	if reference == nil || reference.Index < 0 {
		return nil
	}
	if _, err := destinationPackageScene(core.Catalog, reference.Index); err != nil {
		return err
	}
	role := 0
	if adapter := a.activityAdapter(); adapter != nil && adapter.WorldSceneRole != nil {
		role = adapter.WorldSceneRole(core, reference.Index)
	}
	if role == 0 && activityDefinitions[core.Selection].Destination == "cosmodrome" {
		// Older Cosmodrome scripts have separate auxiliary projections for
		// authored public areas. These service roles are not player slots.
		switch reference.Index >> 3 {
		case 7, 12:
			role = 2
		case 6:
			role = 3
		case 11:
			role = 4
		}
	}
	if role == 0 {
		// A checkpoint may recreate its Current service in a mission scene
		// normally projected by the primary. Only the retained operation and
		// fresh authenticated Current lease can recover that former socket.
		for socket, expiry := range a.checkpoint.expiredAuxiliaries {
			if expiry.current.Index != reference.Index {
				continue
			}
			previous := a.sockets[socket-1]
			replaced, err := s.bindExpiredCheckpointAuxiliary(a, previous, core, socket, *reference, authority)
			if err != nil {
				return err
			}
			if replaced {
				s.adoptStoryWorldSocket(a, socket)
				return nil
			}
		}
		if role == 0 {
			// A public scene can use its ambient manager without an authored
			// story socket. Its validated preload target still fences scene
			// publication; the group's private Current is only context.
			if target != nil {
				s.mu.Lock()
				stillCurrent := s.selectedCore == core
				s.mu.Unlock()
				if !stillCurrent {
					return fmt.Errorf("public target admission retired")
				}
				if err := s.validatePublicWorldReferences(core, authority); err != nil {
					return err
				}
				s.mu.Lock()
				if s.selectedCore != core {
					s.mu.Unlock()
					return fmt.Errorf("public target admission retired")
				}
				core.AuxiliaryTarget = resourcePointer(target.bubbleReference)
				core.AuxiliaryScene = cloneWorldReference(target)
				s.mu.Unlock()
				return nil
			}
			return nil
		}
	}
	previous := a.sockets[role-1]
	if previous != nil && previous != s {
		if !previous.closed.Load() {
			return fmt.Errorf("story world already has an admitted owner")
		}
		replaced, err := s.bindExpiredCheckpointAuxiliary(a, previous, core, role, *reference, authority)
		if err != nil {
			return err
		}
		if replaced {
			s.adoptStoryWorldSocket(a, role)
			return nil
		}
		// The replacement core is already s.selectedCore, so its fields are
		// published to s's other goroutines only under s.mu.
		unlockPair := lockSessionPair(previous, s)
		old := previous.selectedCore
		if old == nil || old.Catalog != core.Catalog || (old.Join.Identity.AccountKey != 0 && core.Join.Identity.AccountKey != 0 && old.Join.Identity.AccountKey != core.Join.Identity.AccountKey) || old.PlayerCharacterKey != core.PlayerCharacterKey || previous.resourceJoinGeneration != s.resourceJoinGeneration {
			unlockPair()
			return fmt.Errorf("story world replacement does not match admitted ownership")
		}
		core.MissionAuthority, core.SensorAuthority = old.MissionAuthority, old.SensorAuthority
		core.MissionSeed = old.MissionSeed
		core.Globals, core.World, core.Load = old.Globals, old.World, old.Load
		core.Membership.Load = core.Load.Marshal()
		core.MissionClock = old.MissionClock
		if err := a.resumeStoryDelivery(previous, s, core, role, reference.Index); err != nil {
			unlockPair()
			return err
		}
		s.towerBubble.sensorSequence = previous.towerBubble.sensorSequence
		s.towerBubble.sensorClockAt = previous.towerBubble.sensorClockAt
		s.towerBubble.sensorClockFrame = previous.towerBubble.sensorClockFrame
		unlockPair()
		main.mu.Lock()
		delete(main.activityServiceLeases, previous.id)
		main.mu.Unlock()
	}
	s.mu.Lock()
	if target != nil {
		core.AuxiliaryTarget = resourcePointer(target.bubbleReference)
		core.AuxiliaryScene = cloneWorldReference(target)
	}
	s.activity, s.restorationSocket = a, role
	s.mu.Unlock()
	a.sockets[role-1] = s

	return nil
}

// Mission preload stages are monotonic for one requested reference/generation.
// A changed request starts a new transition; an old state-2 acknowledgment
// cannot undo state 3 for the same transition.
func (story *storyMissionState) observeWorldStage(authority worldAuthority, state int8) int8 {
	if authority.Requested != nil && (story.Request == nil || *story.Request != authority.Requested.bubbleReference) {
		ref := authority.Requested.bubbleReference
		story.Request = &ref
		story.RequestState = 0
	}
	if authority.Flags != nil && *authority.Flags != story.RequestGeneration {
		story.RequestGeneration = *authority.Flags
		story.RequestState = 0
	}
	if authority.State != nil {
		story.RequestState = max(story.RequestState, state)
	}
	return story.RequestState
}

// adoptStoryWorldSocket binds this session to an authored story socket whose
// expired checkpoint auxiliary it has just replaced. Caller holds a.mu.
func (s *Session) adoptStoryWorldSocket(a *activityInstance, role int) {
	s.mu.Lock()
	s.activity, s.restorationSocket = a, role
	s.mu.Unlock()
	a.sockets[role-1] = s
}
