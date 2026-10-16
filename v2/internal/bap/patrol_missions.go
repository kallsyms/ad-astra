package bap

import (
	"context"
	"fmt"
	"log/slog"
	"maps"
	"strconv"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

// Retail offer selection is not reconstructed. This bounded local combat
// Patrol policy does not reproduce the retail lottery, goal, or refresh schedule.
const patrolCombatKills int32 = 10
const patrolCompletionDisplay = 4 * time.Second

type patrolTerminal struct {
	Key       string     `json:"key"`
	Index     int        `json:"index"`
	Name      string     `json:"name"`
	MapBubble int32      `json:"map_bubble"`
	Token     string     `json:"token"`
	Position  [3]float32 `json:"position"`
	ConfigTag string     `json:"config_tag"`
}

func (t patrolTerminal) sensor() StorySensorKey {
	key, err := strconv.ParseUint(t.Key, 16, 32)
	if err != nil {
		panic(err)
	}
	return StorySensorKey{uint32(key), 4, t.Index}
}

func patrolTerminalState(available bool) ObjectInitialState {
	filterMode := int8(1)
	visible := float32(0)
	if available {
		filterMode, visible = 2, 1
	}
	// Retail withdraws terminal controllers after blocking their offers (July
	// 30 frames 19965–20128). Re-enabling through the shared object lifecycle
	// advances their generation and rearms the native interaction after use.
	return ObjectInitialState{Enabled: available, Arguments: []ObjectInitialArgument{
		{Filter: &ObjectFilterArgument{Field0: filterMode, Field2: 1}},
		{Patrol: &PatrolTerminalArgument{Available: available, Unknown0C: -1, Unknown10: EmptyDefinitionHash, Unknown14: 0}},
		{Fields: &ObjectArgumentFields{Channel0Target: 1, Channel2Revision: 1, Channel2Target: visible}},
	}}
}

func (d *patrolDestinationDefinition) offerObjective() PlayerObjectiveState {
	points := emptyObjectiveWaypoints()
	seen := map[int32]bool{}
	next := 0
	for _, terminal := range d.Terminals {
		if seen[terminal.MapBubble] || next == len(points) {
			continue
		}
		seen[terminal.MapBubble] = true
		key := terminal.sensor()
		points[next] = ObjectiveWaypoint{
			Kind: 1, Source: nullSensorReference(), MapBubble: terminal.MapBubble,
			Position: terminal.Position, Target: SensorReference{key.Key, 4, int16(key.Index)},
		}
		next++
	}
	return PlayerObjectiveState{Phase: 3, Waypoints: &points}
}

func (core *selectedAccountCore) initializePatrolTerminals(scene packageSceneDefinition) error {
	d := patrolDestinations[core.Catalog]
	if d == nil || core.Role != SelectedAccountPrimaryStream {
		return nil
	}
	if _, exists := core.MissionAuthority[d.Meta.sensor()]; !exists {
		core.retainMissionSensorState(d.Meta.sensor(), d.offerObjective())
	}
	offered := core.MissionAuthority[d.Meta.sensor()].(PlayerObjectiveState).Phase == 3
	for _, terminal := range d.Terminals {
		if terminal.MapBubble != scene.MapBubble {
			continue
		}
		key := terminal.sensor()
		if _, exists := core.MissionAuthority[key]; exists {
			continue
		}
		if _, err := scene.sensorNamed(terminal.Key, terminal.Name, 4); err != nil {
			return err
		}
		if _, _, err := core.applyMissionSensorCommand(key, patrolTerminalState(offered), false, core.MissionClock); err != nil {
			return err
		}
	}
	return nil
}

// Owned by the launch activity mutex. Transport replacement keeps this state;
// selecting a new activity retires it. Durable rewards have their own receipt.
type patrolMissionState struct {
	Definition      *patrolMissionDefinition
	ScanStartedAt   time.Time
	ScanInteraction bool
	Serial          uint32
	Progress        int32
	Seen            map[uint32]bool
	PendingID       string
	Pending         []storySensorCommand
	CompletedAt     time.Time
	Rewarded        bool
	Abandoned       bool
}

func (a *activityInstance) patrolOfferCommands(available bool) []storySensorCommand {
	d := a.patrolDestination()
	var visited map[StorySensorKey]bool
	if primary := a.sockets[0]; primary != nil {
		primary.mu.Lock()
		// A retired primary core has no visited terminals to update.
		if core := primary.selectedCore; core != nil {
			visited = maps.Clone(core.VisitedSensors)
		}
		primary.mu.Unlock()
	}
	commands := []storySensorCommand{}
	for _, terminal := range d.Terminals {
		if !visited[terminal.sensor()] {
			continue
		}
		commands = append(commands, storySensorCommand{Role: 1, Registry: terminal.sensor().Key, Name: terminal.Name, Family: 4, State: patrolTerminalState(available)})
	}
	state := PlayerObjectiveState{Phase: 0, Waypoints: objectiveWaypoints()}
	if available {
		state = d.offerObjective()
	}
	return append(commands, d.Meta.command(state))
}

// Called after admission and scene/sense processing, under the activity lock.
func (a *activityInstance) patrolMissionInput(ctx context.Context, s *Session, req SelectedAccountRequest) error {
	d := a.patrolDestination()
	if d == nil || a.sockets[0] == nil {
		return nil
	}
	if err := a.flushPatrolMission(ctx, s); err != nil {
		return err
	}
	if req.Kind != SAIncident {
		return nil
	}
	incident, err := DecodeStoryIncident(req.Body)
	if err != nil {
		return nil
	}
	s.mu.Lock()
	core := s.selectedCore
	if core == nil {
		s.mu.Unlock()
		return nil
	}
	characterKey := core.PlayerCharacterKey
	s.mu.Unlock()
	if a.patrolMission == nil {
		report, err := DecodeInteractionIncident(incident)
		if err != nil || !report.ownedBy(characterKey) || a.lastPatrolSerial != nil && int32(report.Header.Serial-*a.lastPatrolSerial) <= 0 {
			return nil
		}

		terminal, offered := a.offeredPatrolInteraction(s, report)
		if !offered {
			return nil
		}
		state := &patrolMissionState{Definition: d.missionAt(terminal), Serial: report.Header.Serial, Seen: map[uint32]bool{}}
		state.PendingID = fmt.Sprintf("patrol/%08x/start", state.Serial)
		state.Pending = a.patrolOfferCommands(false)
		state.Pending = append(state.Pending, state.startCommands()...)
		a.patrolMission = state
		a.lastPatrolSerial = resourcePointer(state.Serial)
		slog.Info("patrol mission accepted", "instance", a.id, "serial", state.Serial, "mission", state.Definition.Title, "target", fmt.Sprintf("%08x", report.Target))
	} else {
		state := a.patrolMission
		if !state.CompletedAt.IsZero() {
			return nil
		}
		if report, err := DecodeObjectiveAbandonIncident(incident); err == nil {
			primary := a.sockets[0]
			primary.mu.Lock()
			core := primary.selectedCore
			valid := core != nil && core.PlayerCharacterKey == characterKey && state.abandon(report, characterKey, core.Join.ServiceToken)
			primary.mu.Unlock()
			if !valid {
				return nil
			}
			a.lastPatrolSerial = resourcePointer(report.Header.Serial)
			state.PendingID = fmt.Sprintf("patrol/%08x/abandon", state.Serial)
			state.Pending = a.patrolResetCommands()
			slog.Info("patrol mission abandoned", "instance", a.id, "serial", state.Serial)
			return a.flushPatrolMission(ctx, s)
		}
		if state.Definition.Scan != nil {
			if report, err := DecodeInteractionIncident(incident); err == nil {
				a.patrolScanInteraction(s, report)
			}
			return a.flushPatrolMission(ctx, s)
		}
		if !state.creditKill(incident, characterKey) {
			return nil
		}
		state.PendingID = fmt.Sprintf("patrol/%08x/progress/%d", state.Serial, state.Progress)
		state.Pending = []storySensorCommand{state.Definition.Objective.command(PlayerObjectiveState{OmitPhase: true, Completed: resourcePointer(state.Progress)})}
		if state.Progress == state.Definition.required() {
			state.Pending = append(state.Pending, state.Definition.Objective.command(PlayerObjectiveState{Phase: 4, Waypoints: objectiveWaypoints()}))
			state.CompletedAt = time.Now()
		}
		slog.Info("patrol mission progress", "instance", a.id, "serial", state.Serial, "kills", state.Progress)
	}
	return a.flushPatrolMission(ctx, s)
}

func (a *activityInstance) flushPatrolMission(ctx context.Context, s *Session) error {
	state := a.patrolMission
	if state == nil {
		return nil
	}
	state.advanceScan(time.Now())
	if state.PendingID != "" {
		if err := a.projectStoryCommands(ctx, state.PendingID, state.Pending); err != nil {
			return err
		}
		state.PendingID, state.Pending = "", nil
	}
	if state.Abandoned {
		a.patrolMission = nil
		return nil
	}
	if state.CompletedAt.IsZero() {
		return nil
	}
	if !state.Rewarded {
		ownerAccount, ownerCharacter, ownerKnown := a.ownerIdentity()
		if !ownerKnown {
			return fmt.Errorf("patrol lacks character owner")
		}
		progression, ok := investment.ProgressionByHash(investment.ProgressionVanguardReputation)
		if !ok {
			return fmt.Errorf("missing Vanguard progression")
		}
		// D1 ordinary Patrol missions grant ten Vanguard reputation. The native
		// reward scaling/XP lottery remains separate from this guaranteed award.
		award := db.ActivityAward{
			InstanceID: a.id, EventID: fmt.Sprintf("patrol/%08x/complete", state.Serial),
			AccountID: ownerAccount, CharacterID: ownerCharacter,
			Progressions: []db.ActivityProgressionAward{{Slot: progression.Slot, Amount: 10}},
		}
		receipt, _, err := s.server.Store.ApplyActivityAward(ctx, award)
		if err != nil {
			return err
		}
		main := s.associatedMain()
		if main == nil {
			return fmt.Errorf("patrol investment stream unavailable")
		}
		if err := main.pushRewardProgressions(ctx, receipt); err != nil {
			return err
		}
		state.Rewarded = true
	}
	if time.Since(state.CompletedAt) < patrolCompletionDisplay {
		return nil
	}
	if err := a.projectStoryCommands(ctx, fmt.Sprintf("patrol/%08x/reset", state.Serial), a.patrolResetCommands()); err != nil {
		return err
	}
	a.patrolMission = nil
	return nil
}

func (a *activityInstance) patrolResetCommands() []storySensorCommand {
	state := a.patrolMission
	commands := []storySensorCommand{state.Definition.Objective.command(PlayerObjectiveState{
		Phase: 0, Completed: resourcePointer(int32(0)), Required: resourcePointer(int32(0)), Waypoints: objectiveWaypoints(),
	})}
	commands = append(commands, state.scanResetCommands()...)
	return append(commands, a.patrolOfferCommands(true)...)
}

func (state *patrolMissionState) abandon(report ObjectiveAbandonIncident, character, service uint64) bool {
	if state.Abandoned || !state.CompletedAt.IsZero() || character == 0 || service == 0 ||
		report.Header.Subject.Kind != 1 || report.Header.Subject.Key != character ||
		report.ServiceToken != service || int32(report.Header.Serial-state.Serial) <= 0 {
		return false
	}
	state.Abandoned = true
	return true
}

// The interaction position identifies the authored terminal; it is not used
// as an authoritative player position. The native report origin can be above
// the placement origin (0.2 units in the July 30 hardware capture).
func (core *selectedAccountCore) offeredPatrolTerminal(report InteractionIncident, mapBubble int32) (patrolTerminal, bool) {
	d := patrolDestinations[core.Catalog]
	if d == nil {
		return patrolTerminal{}, false
	}
	for _, terminal := range d.Terminals {
		token, _ := strconv.ParseUint(terminal.Token, 16, 32)
		state, exists := core.MissionAuthority[terminal.sensor()].(ObjectInitialState)
		if uint32(token) != report.Target || !exists || !state.Enabled || !core.VisitedSensors[terminal.sensor()] {
			continue
		}
		if terminal.MapBubble != mapBubble || !collectiblePositionMatches(terminal.Position, report.Position) {
			continue
		}
		for _, arg := range state.Arguments {
			if arg.Patrol != nil && arg.Patrol.Available {
				return terminal, true
			}
		}
	}
	return patrolTerminal{}, false
}

func (state *patrolMissionState) creditKill(incident StoryIncident, characterKey uint64) bool {
	if state.Definition == nil || state.Definition.Scan != nil || state.Progress >= state.Definition.required() || !state.CompletedAt.IsZero() || state.Abandoned {
		return false
	}
	kind, _, _ := classifyMissionCombat(incident)
	if kind != "kill" {
		return false
	}
	report, err := DecodeCombatIncident(incident)
	if err != nil || report.Context.Header.Subject.Key != characterKey || int32(report.Context.Header.Serial-state.Serial) <= 0 || state.Seen[report.Context.Header.Serial] {
		return false
	}
	state.Seen[report.Context.Header.Serial] = true
	state.Progress++
	return true
}

// Native interactions arrive on the world stream even though terminal offers
// and objectives belong to the primary scenario stream. The caller has already
// validated this session's activity lease and holds the activity mutex.
func (a *activityInstance) offeredPatrolInteraction(s *Session, report InteractionIncident) (patrolTerminal, bool) {
	s.mu.Lock()
	var mapBubble *int32
	if s.selectedCore != nil && report.ownedBy(s.selectedCore.PlayerCharacterKey) && s.towerBubble.current != nil {
		mapBubble = resourcePointer(s.towerBubble.current.Index >> 3)
	}
	s.mu.Unlock()
	primary := a.sockets[0]
	if mapBubble == nil || primary == nil {
		return patrolTerminal{}, false
	}
	primary.mu.Lock()
	defer primary.mu.Unlock()
	core := primary.selectedCore
	if core == nil || !report.ownedBy(core.PlayerCharacterKey) {
		return patrolTerminal{}, false
	}
	return core.offeredPatrolTerminal(report, *mapBubble)
}
