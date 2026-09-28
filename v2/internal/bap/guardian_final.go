package bap

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

const guardianShipCinematicBubble int32 = 105

func (s *Session) startGuardianShipLoad(ctx context.Context, req SelectedAccountRequest) error {
	unlock, err := s.lockDestinationAdmission(req)
	if err != nil {
		return err
	}
	core := s.selectedCore
	if core == nil || core.Guardian == nil {
		unlock()
		return fmt.Errorf("guardian ship load before admission")
	}
	core.Load.GoalPhase = 2
	core.Load.Goal = WorldLoadReference{Unknown00: 3, Index: guardianShipCinematicBubble, Hash: EmptyDefinitionHash}
	core.Membership.Load = core.Load.Marshal()
	core.Globals.InsertionPoint = guardianShipCinematicBubble
	core.Globals.SpawnHash = EmptyDefinitionHash
	s.guardianShipGoalReady = false
	s.guardianShipContentOrdinal = nil
	unlock()
	return s.sendGuardianOwnedState(ctx, req, true)
}
func (s *Session) handleGuardianFinalLoad(ctx context.Context, req SelectedAccountRequest, _ []byte) (bool, error) {
	s.mu.Lock()
	active := s.restorationSent["guardian-effect/ship-ready"]
	core := s.selectedCore
	if !active || core == nil || core.Guardian == nil {
		s.mu.Unlock()
		return false, nil
	}
	if req.Kind == SAActivityClientRequestRefresh {
		if len(req.Body) != 8 {
			s.mu.Unlock()
			return true, fmt.Errorf("invalid Guardian content refresh")
		}
		ordinal := int32(binary.BigEndian.Uint32(req.Body[4:]) ^ 0x80000000)
		s.guardianShipContentOrdinal = nil
		if ordinal >= 0 {
			s.guardianShipContentOrdinal = &ordinal
		}
	}
	ready := core.Load.Goal.Index == guardianShipCinematicBubble && core.Load.GoalPhase == 0
	newlyReady := ready && !s.guardianShipGoalReady
	s.guardianShipGoalReady = ready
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
		err := a.completeMission(ctx)
		a.mu.Unlock()
		if err != nil {
			return true, err
		}
	}
	if req.Kind == SAKind06 || req.Kind == SAActivityClientRequestRefresh || newlyReady {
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
	if core != nil && s.guardianShipGoalReady && s.guardianShipContentOrdinal != nil {
		player, ok := core.Senses[StorySensorKey{0x4786c0e0, 12, 5}]
		ready = ok && player.PlayerState != nil && player.PlayerState.Core.ContentOrdinal == *s.guardianShipContentOrdinal && player.PlayerState.Core.DefinitionHash == EmptyDefinitionHash && player.PlayerState.Core.Started()
	}
	s.mu.Unlock()
	if !ready {
		return nil
	}
	return s.sendGuardianEffect(ctx, req, "ship-cinematic")
}
func (s *Session) finishGuardianCinematic(ctx context.Context) error {
	a := s.missionInstance()
	if a == nil {
		return fmt.Errorf("intro instance unavailable")
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.retired || a.sockets[0] != s || s.closed.Load() {
		return fmt.Errorf("guardian cinematic retirement lost primary ownership")
	}
	if err := a.sendMissionCountdown(ctx, 0); err != nil {
		return err
	}
	if err := a.game.Dispatch(ctx, game.Event{ID: "ship-cinematic-retired", Type: "guardian.cinematic.retired"}); err != nil {
		return err
	}
	return a.drain(ctx)
}
