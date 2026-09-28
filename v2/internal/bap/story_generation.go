package bap

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

type storyMissionState struct {
	LocalInitializationMode string
	Kind                    string
	Ready                   bool
	Started                 bool
	Request                 *bubbleReference
	RequestGeneration       byte
	RequestState            int8
}

func generatedStoryKind(selection DirectorSelection) string {
	switch selection {
	case devilsLairActivity:
		return "devils-lair"
	case cosmodromePatrolActivity:
		return "cosmodrome-patrol"
	case restorationActivity:
		return "restoration"
	case darkWithinActivity:
		return "dark-within"
	case warmindActivity:
		return "warmind"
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
		if s.strikeGuest {
			return s.admitGeneratedStrikeGuest(ctx, req)
		}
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
			return s.registerGeneratedStrikeHost()
		}
		return nil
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
	unlock()
	if core.Story.Kind == "devils-lair" {
		if handled, err := s.handleGeneratedStrikeControl(ctx, req); handled || err != nil {
			return err
		}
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
	if req.Kind == 0x20 || req.Kind == 0x19 || req.Kind == 0x1a {
		if handled, err := s.handlePrivateBubble(ctx, req, req.Body, func(bubbleReference) ([]byte, error) { return nil, nil }); handled || err != nil {
			return err
		}
	}
	if req.Kind != SAIncident {
		if _, err := s.handleSelectedAccountCore(ctx, req); err != nil {
			return err
		}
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
		return nil
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	main.resourcePublishMu.Unlock()
	mainLocked = false
	if a.retired || s.restorationSocket < 1 || a.sockets[s.restorationSocket-1] != s {
		return nil
	}
	if err := a.input(ctx, s, req); err != nil {
		return err
	}
	if a.kind == "cosmodrome-patrol" {
		if req.Kind == SAKind06 && core.Role == SelectedAccountPrimaryStream {
			s.mu.Lock()
			player, ok := core.Senses[StorySensorKey{0x4786c0e0, 12, 5}]
			current := s.towerBubble.current
			started := core.Published && current != nil && current.Index >= 0 && ok && player.PlayerState != nil && player.PlayerState.Core.ContentOrdinal == current.Index>>3 && player.PlayerState.Core.Ready() && player.PlayerState.Core.Started()
			s.mu.Unlock()
			if started {
				if err := a.projectStoryCommands(ctx, "activity.playing", []storySensorCommand{{Role: 1, Registry: 0x4786c0e0, Name: "lifetime", Family: 16, State: initialActivityLifetimeState(ActivityLifetimePlaying)}}); err != nil {
					return err
				}
			}
		}
		return s.handlePatrolBountyIncident(ctx, a, req)
	}
	if req.Kind == SAKind06 && core.Role == SelectedAccountPrimaryStream {
		s.mu.Lock()
		sensed, ok := core.Senses[StorySensorKey{0x4786c0e0, 12, 5}]
		current := s.towerBubble.current
		ready := core.Published && current != nil && current.Index == core.Definition.InitialInsertion && ok && sensed.PlayerState != nil && sensed.PlayerState.Core.ContentOrdinal == core.Definition.InitialInsertion>>3 && sensed.PlayerState.Core.Ready()
		started := ready && sensed.PlayerState.Core.Started()
		acknowledged, opened := core.Story.Ready, core.Story.Started
		s.mu.Unlock()
		if ready && !acknowledged {
			life := initialActivityLifetimeState(ActivityLifetimeReady)
			if a.kind == "devils-lair" {
				s.mu.Lock()
				if retained, ok := core.MissionAuthority[StorySensorKey{0x4786c0e0, 16, 3}].(ActivityLifetimeState); ok {
					life = retained
					life.Phase = ActivityLifetimeReady
				}
				s.mu.Unlock()
			}
			if err := a.projectStoryCommands(ctx, "activity.ready", []storySensorCommand{{Role: 1, Registry: 0x4786c0e0, Name: "lifetime", Family: 16, State: life}}); err != nil {
				return err
			}
			s.mu.Lock()
			core.Story.Ready = true
			s.mu.Unlock()
		}
		if started && !opened {
			for _, stage := range []string{"player-ready", "opening-objective"} {
				if err := a.project(ctx, game.Command{Type: "activity." + stage, Objective: a.kind}); err != nil {
					return err
				}
			}
			s.mu.Lock()
			core.Story.Started = true
			s.mu.Unlock()
			if err := a.ready(ctx); err != nil {
				return err
			}
		}
	}

	if req.Kind == SAKind06 {
		if response, ok := a.senseStatus(s, req, time.Now()); ok {
			return s.sendSelectedAccountResponsesAndWait(ctx, []SelectedAccountResponse{response})
		}
	}
	return a.drain(ctx)
}

// Bind ambient mission services by their first live authored world reference.
// Primary and auxiliary service leases are already authenticated. Reconnects
// replace only a closed owner, retaining its authority before the first scene.
func (s *Session) bindStoryWorld(authority worldAuthority) error {
	s.mu.Lock()
	core := s.selectedCore
	already := s.activity != nil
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
	reference := authority.Current
	if reference == nil {
		reference = authority.Requested
	}
	if reference == nil || reference.Index < 0 {
		return nil
	}
	if _, err := destinationPackageScene(core.Catalog, reference.Index); err != nil {
		return err
	}
	role := 0
	switch reference.Index >> 3 {
	case 7, 12:
		role = 2
	case 6:
		role = 3
	case 11:
		role = 4
	}
	if role == 0 {
		return nil
	}
	previous := a.sockets[role-1]
	if previous != nil && previous != s {
		if !previous.closed.Load() {
			return fmt.Errorf("story world already has an admitted owner")
		}
		previous.mu.Lock()
		old := previous.selectedCore
		if old == nil || old.Catalog != core.Catalog || (old.Join.Identity.AccountKey != 0 && core.Join.Identity.AccountKey != 0 && old.Join.Identity.AccountKey != core.Join.Identity.AccountKey) || old.PlayerCharacterKey != core.PlayerCharacterKey || previous.resourceJoinGeneration != s.resourceJoinGeneration {
			previous.mu.Unlock()
			return fmt.Errorf("story world replacement does not match admitted ownership")
		}
		s.mu.Lock()
		{
			core.MissionAuthority, core.SensorAuthority = old.MissionAuthority, old.SensorAuthority
			core.MissionSeed = old.MissionSeed
			core.Globals, core.World, core.Load = old.Globals, old.World, old.Load
			core.Membership.Load = core.Load.Marshal()
			core.MissionClock = old.MissionClock
			s.towerBubble.sensorSequence = previous.towerBubble.sensorSequence
			s.towerBubble.sensorClockAt = previous.towerBubble.sensorClockAt
			s.towerBubble.sensorClockFrame = previous.towerBubble.sensorClockFrame
		}
		s.mu.Unlock()
		previous.mu.Unlock()
		main.mu.Lock()
		delete(main.activityServiceLeases, previous.id)
		main.mu.Unlock()
	}
	s.mu.Lock()
	s.activity, s.restorationSocket = a, role
	s.mu.Unlock()
	a.sockets[role-1] = s
	if a.kind == "devils-lair" && role == 2 {
		a.strikeAdmission[1].host = s
	}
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
