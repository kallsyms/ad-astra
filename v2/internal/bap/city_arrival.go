package bap

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/db"
)

// City owns two authored cinematic phases in map3. Transport admission and
// world replication are shared with other generated activities.
type cityArrivalState struct {
	Movies              [2]CinematicSensorState
	Keys                [2]StorySensorKey
	LastIncident        [2]*uint32
	Started             [2]bool
	Lifetime            ActivityLifetimeState
	Phase               int
	LoadReady           bool
	CompletionPublished bool
}

func newCityArrivalState(core *selectedAccountCore) (*cityArrivalState, error) {
	state := &cityArrivalState{Lifetime: initialActivityLifetimeState(ActivityLifetimeInitial)}
	for i, name := range []string{"cine_106_trv_phase.cine_106_trv._cinematic", "cine_107_twr_phase.cine_107_twr._cinematic"} {
		scene, err := destinationPackageScene("city", int32(25+i))
		if err != nil {
			return nil, err
		}
		def, err := scene.sensorNamed("2fe7dbe6", name, 6)
		if err != nil {
			return nil, err
		}
		state.Keys[i], err = def.sensorKey()
		if err != nil {
			return nil, err
		}
		state.Movies[i] = CinematicSensorState{Phase: CinematicIdle, Source: nullSensorReference(), Team: -1}
	}
	state.Lifetime.Unknown02 = false
	state.selectPhase(0)
	return state, nil
}
func (state *cityArrivalState) selectPhase(phase int) {
	state.Phase = phase
	state.LoadReady = false
	state.Lifetime.PhaseIndex = int32(phase)
	state.Lifetime.MapBubble = 3
	name := "cine_106_trv_phase"
	if phase == 1 {
		name = "cine_107_twr_phase"
	}
	state.Lifetime.PhaseHash = authoredPhaseHash(name)
}
func (state *cityArrivalState) records(core *selectedAccountCore, reset bool) (map[StorySensorKey]initialSensorRecord, error) {
	records := map[StorySensorKey]initialSensorRecord{}
	for i, movie := range state.Movies {
		record, err := movie.record(reset)
		if err != nil {
			return nil, err
		}
		records[state.Keys[i]] = record
	}
	life, err := state.Lifetime.record(reset)
	if err != nil {
		return nil, err
	}
	records[StorySensorKey{0x4786c0e0, 16, 3}] = life
	// Cinematic activities have empty statistics vectors, unlike combat. The
	// unresolved optional scoreboard reference retains its native absent default.
	board := initialActivityScoreboard([20]uint64{core.Join.Identity.CharacterKey}, core.Definition.HasGameplayStatistics)
	// Cinematic defaults apply only until this activity owns a scoreboard.
	// Reinitializing a client scene must retain committed statistics/rewards;
	// the cinematic and lifetime records above remain owned by this policy.
	if retained, ok := core.MissionAuthority[StorySensorKey{0x4786c0e0, 15, 0}].(ActivityScoreboard); ok {
		board = retained
	}
	record, err := board.marshal(reset)
	if err != nil {
		return nil, err
	}
	records[StorySensorKey{0x4786c0e0, 15, 0}] = record
	return records, nil
}
func (state *cityArrivalState) advance(core *selectedAccountCore, clock uint32, startAcknowledged bool) (bool, error) {
	if !core.Published || state.Phase > 1 {
		return false, nil
	}
	if core.Load.GoalPhase == 0 && core.Load.Goal.Index == int32(25+state.Phase) {
		state.LoadReady = true
	}
	if !state.LoadReady {
		return false, nil
	}
	movie := &state.Movies[state.Phase]
	if movie.Phase != CinematicIdle {
		return false, nil
	}
	ready, started := false, false
	if player, ok := core.Senses[StorySensorKey{0x4786c0e0, 12, 5}]; ok && player.PlayerState != nil {
		metadata := player.PlayerState.Core
		ready = metadata.ContentOrdinal == 3 && metadata.Ready()
		started = ready && metadata.Started()
	}
	if state.Phase == 1 {
		ready = true
		started = startAcknowledged
	}
	changed := false
	if ready && state.Lifetime.Phase == ActivityLifetimeInitial {
		state.Lifetime.Phase = ActivityLifetimeReady
		changed = true
	}
	if started {
		if clock > 0x7fffffff {
			return false, fmt.Errorf("city cinematic clock exceeds signed range")
		}
		state.Lifetime.Phase = ActivityLifetimeCinematic
		movie.Unknown00 = int32(clock)
		movie.Phase = CinematicPlaying
		movie.Unknown08 = true
		changed = true
	}
	return changed, nil
}
func (state *cityArrivalState) incident(core *selectedAccountCore, event uint16, in CinematicIncident) (bool, error) {
	if state.Phase > 1 || !in.ownedBy(core.Join.Identity.CharacterKey) {
		return false, nil
	}
	phase := state.Phase
	key := StorySensorKey{in.Sensor.Registry, int(in.Sensor.Family), int(in.Sensor.Index)}
	if key != state.Keys[phase] {
		return false, nil
	}
	movie := &state.Movies[phase]
	if movie.Phase != CinematicPlaying && movie.Phase != CinematicStopping {
		return false, nil
	}
	last := state.LastIncident[phase]
	if last != nil && int32(in.Header.Serial-*last) <= 0 {
		return false, nil
	}
	switch event {
	case IncidentCinematicStarted:
		state.Started[phase] = true
	case IncidentCinematicEnded:
		if !state.Started[phase] || movie.Phase != CinematicPlaying {
			return false, nil
		}
		movie.Phase = CinematicStopping
		movie.Unknown08 = false
		movie.Unknown18 = []uint64{core.Join.Identity.CharacterKey}
	case IncidentCinematicRetired:
		if !state.Started[phase] {
			return false, nil
		}
		*movie = CinematicSensorState{Phase: CinematicRetired, Source: nullSensorReference(), Team: -1}
		if phase == 0 {
			state.selectPhase(1)
			core.Load.Goal = WorldLoadReference{Unknown00: 2, Index: 26, Hash: EmptyDefinitionHash}
			core.Load.GoalPhase = 2
			core.Globals.InsertionPoint = 26
		} else {
			state.Phase = 2
			state.Lifetime.Phase = ActivityLifetimePhase(8)
			state.Lifetime.Unknown01 = 0
			state.Lifetime.PhaseIndex = 2
			state.Lifetime.PhaseHash = EmptyDefinitionHash
			state.Lifetime.MapBubble = -1
			core.Load.Goal = WorldLoadReference{Unknown00: 3, Index: -1, Hash: EmptyDefinitionHash}
			core.Load.GoalPhase = 2
			core.Globals.InsertionPoint = -1
		}
		core.Membership.Load = core.Load.Marshal()
	default:
		return false, nil
	}
	state.LastIncident[phase] = resourcePointer(in.Header.Serial)
	return event != IncidentCinematicStarted, nil
}
func (s *Session) cityArrival() bool {
	s.mu.Lock()
	core := s.selectedCore
	a := s.activity
	s.mu.Unlock()
	if core != nil {
		return core.City != nil
	}
	if a != nil {
		return a.kind == "city-arrival"
	}
	return s.role == "activity" && s.ownedActivitySelection() == cityArrivalActivity
}

func (s *Session) handleCityArrival(ctx context.Context, _ Plaintext, req SelectedAccountRequest, _ int) error {
	// Private source-mask release uses the same live entity ownership machinery
	// as Guardian and other private missions.
	if req.Kind == 0x20 || req.Kind == 0x19 || req.Kind == 0x1a {
		unlock, err := s.lockDestinationAdmission(req)
		if err != nil {
			return err
		}
		unlock()
		if handled, err := s.handlePrivateBubble(ctx, req, req.Body, func(bubbleReference) ([]byte, error) { return nil, nil }); handled || err != nil {
			return err
		}
	}
	if req.Kind != SAIncident {
		if _, err := s.handleSelectedAccountCore(ctx, req); err != nil {
			return err
		}
	}
	if req.Kind == SAJoinRequest {
		s.mu.Lock()
		primary := s.selectedCore != nil && s.selectedCore.City != nil
		s.mu.Unlock()
		if primary {
			if err := s.attachGeneratedMission("city-arrival"); err != nil {
				return err
			}
		}
	}
	unlock, err := s.lockDestinationAdmission(req)
	if err != nil {
		return err
	}
	core := s.selectedCore
	if core == nil || core.City == nil {
		unlock()
		return nil
	}
	state := core.City
	changed, loadChanged := false, false
	if req.Kind == SAIncident {
		in, err := DecodeStoryIncident(req.Body)
		if err != nil {
			unlock()
			return err
		}
		if len(in.Events) == 1 && (in.Events[0] == IncidentCinematicStarted || in.Events[0] == IncidentCinematicEnded || in.Events[0] == IncidentCinematicRetired) {
			movie, err := DecodeCinematicIncident(in)
			if err != nil {
				unlock()
				return err
			}
			previous := core.Load.Goal
			changed, err = state.incident(core, in.Events[0], movie)
			if err != nil {
				unlock()
				return err
			}
			loadChanged = previous != core.Load.Goal
		}
	}
	s.towerBubble.advanceSensorClock(time.Now())
	advanced, err := state.advance(core, s.towerBubble.sensorSequence, req.Kind == SARefreshInspirations)
	if err != nil {
		unlock()
		return err
	}
	changed = changed || advanced
	complete := state.Phase == 1 && state.LoadReady && !state.CompletionPublished
	var rows []SelectedAccountResponse
	if changed {
		records, err := state.records(core, false)
		if err != nil {
			unlock()
			return err
		}
		body, err := marshalSensorUpdates(records)
		if err != nil {
			unlock()
			return err
		}
		rows = append(rows, s.towerBubble.sensorResponse(req.ServiceToken, body))
	}
	if loadChanged {
		globals, err := core.Globals.Marshal()
		if err != nil {
			unlock()
			return err
		}
		s.towerBubble.global = globals
		core.Membership.Revision++
		s.towerBubble.revision = core.Membership.Revision
		rows = append(rows, s.towerBubble.generatedResponse(req.ServiceToken, SAGlobalActivityState, globals), s.towerBubble.generatedResponse(req.ServiceToken, SAReplicateMembership, core.Membership.marshal()))
	}
	unlock()
	if complete {
		if err := s.completeCityArrival(ctx); err != nil {
			return err
		}
		s.mu.Lock()
		if s.selectedCore == core {
			state.CompletionPublished = true
		}
		s.mu.Unlock()
	}
	return s.sendSelectedAccountResponsesAndWait(ctx, rows)
}

// Retail records City history41 when the second scene reports load-goal ready,
// before starting its fly-in movie. Combat completion40 is a distinct activity.
func (s *Session) completeCityArrival(ctx context.Context) error {
	main := s.associatedMain()
	if main == nil {
		return fmt.Errorf("city completion lost investment owner")
	}
	main.resourcePublishMu.Lock()
	defer main.resourcePublishMu.Unlock()
	s.mu.Lock()
	join := s.resourceJoin
	s.mu.Unlock()
	if join == nil {
		return fmt.Errorf("city completion before admission")
	}
	if err := s.validateActivityServiceLease(*join); err != nil {
		return err
	}
	a := s.missionInstance()
	if a == nil || a.kind != "city-arrival" {
		return fmt.Errorf("city arrival instance unavailable")
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.retired || main.missionInstance() != a || a.sockets[0] != s {
		return fmt.Errorf("city completion belongs to retired mission")
	}
	owner := strings.SplitN(a.owner, "/", 2)
	if len(owner) != 2 {
		return fmt.Errorf("invalid City arrival owner")
	}
	_, _, err := s.server.Store.ApplyActivityAward(ctx, db.ActivityAward{InstanceID: a.id, EventID: "city-arrival", AccountID: owner[0], CharacterID: owner[1], CompletedHistory: []int{41}})
	if err != nil {
		return err
	}
	if main.closed.Load() {
		return fmt.Errorf("city arrival investment connection unavailable")
	}
	return main.sendOwnedCharacterRefresh(ctx)
}
