package bap

import (
	"fmt"
	"strconv"
	"time"
)

// A local analysis duration, separate from the native Ghost interaction. Retail
// duration/VO scheduling has not been recovered for these eight assignments.
const patrolScanDuration = 10 * time.Second

func (scan *patrolScanDefinition) token() uint32 {
	token, _ := strconv.ParseUint(scan.Token, 16, 32) // Validated embedded catalog.
	return uint32(token)
}

func (scan *patrolScanDefinition) objectState(available bool) ObjectInitialState {
	state := initialFilteredInteraction(scan.Filter.sensor())
	state.Enabled = available
	return state
}

func (state *patrolMissionState) startCommands() []storySensorCommand {
	d := state.Definition
	objective := PlayerObjectiveState{Phase: 3, Completed: resourcePointer(int32(0)), Required: resourcePointer(d.required()), Waypoints: objectiveWaypoints()}
	commands := []storySensorCommand{}
	if scan := d.Scan; scan != nil {
		commands = append(commands,
			scan.Filter.command(interactionTokenFilter(scan.token())),
			scan.Object.command(scan.objectState(true)))
		objective.Unknown04 = resourcePointer(scan.NavExclusion.reference())
		objective.ProgressSource = resourcePointer(scan.Target.reference())
		objective.Waypoints = objectiveWaypoints(ObjectiveWaypoint{
			Kind: 9, Source: nullSensorReference(), MapBubble: scan.MapBubble,
			Position: scan.Position, Target: scan.NavPoint.reference(),
		})
		commands = append(commands, storySensorCommand{Role: 1, Registry: storyCommonRegistry, Name: "players[0]", Family: 12, PlayerTokens: resourcePointer([]uint32{scan.token()})})
	}
	return append(commands, d.Objective.command(objective))
}

func (state *patrolMissionState) scanResetCommands() []storySensorCommand {
	scan := state.Definition.Scan
	if scan == nil {
		return nil
	}
	return []storySensorCommand{
		scan.Object.command(scan.objectState(false)),
		state.Definition.Objective.command(PlayerObjectiveState{OmitPhase: true,
			Unknown04: resourcePointer(nullSensorReference()), ProgressSource: resourcePointer(nullSensorReference())}),
		{Role: 1, Registry: storyCommonRegistry, Name: "players[0]", Family: 12, PlayerTokens: resourcePointer([]uint32{})},
	}
}

func (state *patrolMissionState) scanActive() bool {
	return state != nil && state.Definition.Scan != nil && state.CompletedAt.IsZero() && !state.Abandoned
}

func (state *patrolMissionState) advanceScan(now time.Time) {
	if !state.scanActive() || state.PendingID != "" || !state.ScanInteraction {
		return
	}
	if state.ScanStartedAt.IsZero() {
		state.ScanStartedAt = now
	}
	if now.Sub(state.ScanStartedAt) < patrolScanDuration {
		return
	}
	state.Progress = state.Definition.required()
	state.CompletedAt = now
	state.PendingID = fmt.Sprintf("patrol/%08x/scan-complete", state.Serial)
	state.Pending = []storySensorCommand{state.Definition.Objective.command(PlayerObjectiveState{
		Phase: 4, Completed: resourcePointer(state.Progress), Waypoints: objectiveWaypoints(),
	})}
	state.Pending = append(state.Pending, state.scanResetCommands()...)
}

func (a *activityInstance) patrolScanInteraction(s *Session, report InteractionIncident) {
	state := a.patrolMission
	if !state.scanActive() || int32(report.Header.Serial-state.Serial) <= 0 {
		return
	}
	scan := state.Definition.Scan
	s.mu.Lock()
	owned := s.selectedCore != nil && report.ownedBy(s.selectedCore.PlayerCharacterKey) &&
		s.towerBubble.current != nil && s.towerBubble.current.Index>>3 == scan.MapBubble
	s.mu.Unlock()
	if !owned || report.Target != scan.token() || !collectiblePositionMatches(scan.Position, report.Position) {
		return
	}
	primary := a.sockets[0]
	primary.mu.Lock()
	core := primary.selectedCore
	if core != nil && report.ownedBy(core.PlayerCharacterKey) && core.VisitedSensors[scan.Object.sensor()] {
		if object, ok := core.MissionAuthority[scan.Object.sensor()].(ObjectInitialState); ok && object.Enabled {
			state.ScanInteraction = true
		}
	}
	primary.mu.Unlock()
}
