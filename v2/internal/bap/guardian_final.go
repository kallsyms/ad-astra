package bap

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

const guardianShipCinematicBubble int32 = 105

// Caller holds the validated owning activity and session locks.
func (s *Session) startGuardianShipLoadLocked(core *selectedAccountCore) {
	core.Load.GoalPhase = 2
	core.Load.Goal = WorldLoadReference{Unknown00: 3, Index: guardianShipCinematicBubble, Hash: EmptyDefinitionHash}
	core.Membership.Load = core.Load.Marshal()
	core.Globals.InsertionPoint = guardianShipCinematicBubble
	core.Globals.SpawnHash = EmptyDefinitionHash
	s.guardianShipGoalReady = false
	s.guardianShipContentOrdinal = nil
}
func (s *Session) handleGuardianFinalLoad(ctx context.Context, req SelectedAccountRequest, _ []byte) (bool, error) {
	return s.advanceGuardianFinalLoad(ctx, req, false)
}

// A coordinator retry resumes player/movie publication even after the durable
// completion succeeded. It is not another client sensor report.
func (s *Session) resumeGuardianFinalLoad(ctx context.Context, token [8]byte) error {
	_, err := s.advanceGuardianFinalLoad(ctx, SelectedAccountRequest{ServiceToken: token}, true)
	return err
}

func (s *Session) advanceGuardianFinalLoad(ctx context.Context, req SelectedAccountRequest, coordinator bool) (bool, error) {
	s.mu.Lock()
	active := s.restorationSent["guardian-effect/ship-ready"]
	core := s.selectedCore
	if !active || core == nil || core.Guardian == nil {
		s.mu.Unlock()
		return false, nil
	}
	if req.Kind == SAActivityClientRequestRefresh {
		refresh, err := ParseActivityClientRefresh(req.Body)
		if err != nil {
			s.mu.Unlock()
			return true, fmt.Errorf("invalid Guardian content refresh")
		}
		ordinal := refresh.MapBubbleIndex
		s.guardianShipContentOrdinal = nil
		if ordinal >= 0 {
			s.guardianShipContentOrdinal = &ordinal
		}
	}
	ready := core.Load.Goal.Index == guardianShipCinematicBubble && core.Load.GoalPhase == 0 && !core.Publication.loadPending()
	newlyReady := ready && !s.guardianShipGoalReady
	generation := s.resourceJoinGeneration
	if !ready {
		s.guardianShipGoalReady = false
	}
	s.mu.Unlock()
	if newlyReady {
		a := s.missionInstance()
		if a == nil {
			return true, fmt.Errorf("intro instance unavailable")
		}
		a.mu.Lock()
		if a.retired || a.sockets[0] != s || s.closed.Load() {
			a.mu.Unlock()
			return true, fmt.Errorf("guardian completion lost primary ownership")
		}
		s.mu.Lock()
		ownsLoad := s.selectedCore == core && s.resourceJoinGeneration == generation && core.Load.Goal.Index == guardianShipCinematicBubble && core.Load.GoalPhase == 0 && !core.Publication.loadPending()
		s.mu.Unlock()
		if !ownsLoad {
			a.mu.Unlock()
			return true, errStoryStreamPending
		}
		err := a.completeMission(ctx)
		if err == nil {
			s.mu.Lock()
			if s.selectedCore != core || s.resourceJoinGeneration != generation || s.closed.Load() || core.Load.Goal.Index != guardianShipCinematicBubble || core.Load.GoalPhase != 0 || core.Publication.loadPending() {
				err = errStoryStreamPending
			} else {
				s.guardianShipGoalReady = true
			}
			s.mu.Unlock()
		}
		a.mu.Unlock()
		if err != nil {
			return true, err
		}
	}
	if req.Kind == SAKind06 || req.Kind == SAActivityClientRequestRefresh || newlyReady || coordinator && ready {
		if err := s.sendGuardianShipPlayer(ctx, req); err != nil {
			return true, err
		}
		return true, s.tryGuardianShipCinematic(ctx, req)
	}
	return false, nil
}

func (s *Session) sendGuardianShipPlayer(ctx context.Context, req SelectedAccountRequest) error {
	_, character, err := s.accountProjectionState(ctx)
	if err != nil {
		return err
	}
	var profile struct {
		Initial [][3]int32 `json:"initial_progressions"`
	}
	if err := json.Unmarshal([]byte(character.ProgressionJSON), &profile); err != nil {
		return err
	}
	values := make([][3]int32, 127)
	copy(values, profile.Initial)
	progress, err := s.server.Store.ListRewardProgressions(ctx, character.ID)
	if err != nil {
		return err
	}
	for _, p := range progress {
		if p.Slot < 0 || p.Slot >= len(values) {
			return fmt.Errorf("invalid progression slot")
		}
		values[p.Slot] = p.Values
	}
	unlock, err := s.lockDestinationAdmission(req)
	if err != nil {
		return err
	}
	core := s.selectedCore
	if core == nil || s.guardianShipContentOrdinal == nil {
		unlock()
		return nil
	}
	observed, ok := core.Senses[StorySensorKey{0x4786c0e0, 12, 5}]
	if !ok || observed.PlayerState == nil {
		unlock()
		return nil
	}
	state := initialPlayerSensorState(core.Join.Identity.CharacterKey)
	state.Core = observed.PlayerState.Core
	state.Core.ContentOrdinal = *s.guardianShipContentOrdinal
	state.Level = float32(character.Level) + storedLevelFraction(values)
	state.Unknown44 = 1
	record, err := (PlayerSensorRecord{Authority: &state}).marshal()
	if err != nil {
		unlock()
		return err
	}
	body, err := marshalSensorUpdates(map[StorySensorKey]initialSensorRecord{{0x4786c0e0, 12, 5}: record})
	if err != nil {
		unlock()
		return err
	}
	row := s.restorationWire().sensorResponse(req.ServiceToken, body)
	unlock()
	return s.sendSelectedAccountResponsesAndWait(ctx, []SelectedAccountResponse{row})
}
func (s *Session) tryGuardianShipCinematic(ctx context.Context, req SelectedAccountRequest) error {
	s.mu.Lock()
	core := s.selectedCore
	ready := false
	if core != nil && !core.Publication.loadPending() && s.guardianShipGoalReady && s.guardianShipContentOrdinal != nil {
		player, ok := core.Senses[StorySensorKey{0x4786c0e0, 12, 5}]
		ready = ok && player.PlayerState != nil && player.PlayerState.Core.ContentOrdinal == *s.guardianShipContentOrdinal && player.PlayerState.Core.DefinitionHash == EmptyDefinitionHash && player.PlayerState.Core.Started()
	}
	s.mu.Unlock()
	if !ready {
		return nil
	}
	return s.sendGuardianEffect(ctx, req, "ship-cinematic")
}

// Called with activity.mu held, after the owning frozen plan is removed. The
// runtime cannot be entered from its own outbox callback, and nested countdown
// or results publication must not recursively resume this same continuation.
func (a *activityInstance) resumeGuardianCompletion(ctx context.Context) error {
	if a.kind != "guardian-intro" || a.retired || a.projectingCommands || a.guardianCompletionRunning || len(a.storyPending) != 0 {
		return nil
	}
	s := a.sockets[0]
	if s == nil {
		return nil
	}
	s.mu.Lock()
	core, generation := s.selectedCore, s.resourceJoinGeneration
	ready := !s.closed.Load() && core != nil && core.Guardian != nil && core.Guardian.completionPending && core.Guardian.completionPublished && !core.MissionPublishing
	s.mu.Unlock()
	if !ready {
		return nil
	}
	if a.game == nil {
		return fmt.Errorf("guardian completion has no owned gameplay instance")
	}
	a.guardianCompletionRunning = true
	defer func() { a.guardianCompletionRunning = false }()
	if err := a.publishGuardianCompletionCountdown(ctx); err != nil {
		return err
	}
	if err := a.game.Dispatch(ctx, game.Event{ID: "ship-cinematic-retired", Type: "guardian.cinematic.retired"}); err != nil {
		return err
	}
	if err := a.drain(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.selectedCore != core || s.resourceJoinGeneration != generation || s.closed.Load() {
		return errStoryStreamPending
	}
	core.Guardian.completionPending = false
	return nil
}

// The zero countdown is shared by the cinematic continuation and its durable
// ship-results outbox command. One successful frozen publication satisfies both.
func (a *activityInstance) publishGuardianCompletionCountdown(ctx context.Context) error {
	const id = "guardian-completion-countdown"
	if a.storyApplied[id] {
		return nil
	}
	if plan := a.storyPending[id]; plan != nil {
		return a.deliverStoryPlan(ctx, id, plan)
	}
	if a.startedAt.IsZero() {
		return fmt.Errorf("mission launch clock unavailable")
	}
	s := a.sockets[0]
	if s == nil || s.closed.Load() {
		return errStoryStreamPending
	}
	if err := a.publishDueSensorStatus(s); err != nil {
		return err
	}
	s.mu.Lock()
	core := s.selectedCore
	if core == nil || core.Guardian == nil || core.MissionPublishing || len(a.storyPending) != 0 {
		s.mu.Unlock()
		return errStoryStreamPending
	}
	baseline, err := core.storyBaselineAuthorities()
	if err != nil {
		s.mu.Unlock()
		return err
	}
	wire := *s.restorationWire()
	if err := reserveMissionSequence(&wire, 1); err != nil {
		s.mu.Unlock()
		return err
	}
	if wire.sensorSequence > 0x7fffffff {
		s.mu.Unlock()
		return fmt.Errorf("mission clock outside wire range")
	}
	timer := missionTimerState{missionCountdownState(0, int32(wire.sensorSequence))}
	record, err := timer.record(true)
	if err != nil {
		s.mu.Unlock()
		return err
	}
	stage := missionPublicationStage{commands: 1, records: []orderedInitialSensorRecord{{Key: missionCountdownKey, initialSensorRecord: record}}}
	stage.body, err = marshalOrderedSensorRecords(stage.records, false)
	if err != nil {
		s.mu.Unlock()
		return err
	}
	receipt := &missionPublicationReceipt{core: core, generation: s.resourceJoinGeneration}
	row := wire.sensorResponseAtCurrentSequence(s.serviceToken, stage.body)
	row.missionPublication = receipt
	after := map[StorySensorKey]missionSensorState{missionCountdownKey: timer}
	owner := &storyDeliveryOwner{target: s, core: core, generation: s.resourceJoinGeneration, baseline: map[StorySensorKey]missionSensorState{missionCountdownKey: baseline[missionCountdownKey]}, initial: maps.Clone(core.SensorAuthority)}
	plan := &storyDeliveryPlan{owners: map[int]*storyDeliveryOwner{1: owner}, batches: []*storyDeliveryBatch{{role: 1, rows: []SelectedAccountResponse{row}, stages: []missionPublicationStage{stage}, after: after, receipt: receipt}}}
	core.retainMissionSensorStates(after)
	core.MissionPublishing = true
	*s.restorationWire() = wire
	if a.storyPending == nil {
		a.storyPending = make(map[string]*storyDeliveryPlan)
	}
	a.storyPending[id] = plan
	s.mu.Unlock()
	return a.deliverStoryPlan(ctx, id, plan)
}
