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
	StartAcknowledged   bool
	CompletionPublished bool
	completionPending   bool
	countdownPending    bool
	loadRevision        uint32
	continuation        cityContinuation
	observed            map[StorySensorKey]observedCinematicState
	nextObservation     uint64
	entryLoadPending    bool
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
	if core.MissionAuthority == nil {
		core.MissionAuthority = make(map[StorySensorKey]missionSensorState)
	}
	core.MissionAuthority[StorySensorKey{0x4786c0e0, 16, 3}] = state.Lifetime
	for i, key := range state.Keys {
		core.MissionAuthority[key] = state.Movies[i]
	}
	return state, nil
}
func (state *cityArrivalState) selectPhase(phase int) {
	state.Phase = phase
	state.LoadReady = false
	state.StartAcknowledged = false
	state.loadRevision = 0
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
		if published, ok := core.MissionAuthority[state.Keys[i]].(CinematicSensorState); ok {
			movie = published
		}
		record, err := missionCommandRecord(movie, reset)
		if err != nil {
			return nil, err
		}
		records[state.Keys[i]] = record
	}
	lifetime := state.Lifetime
	if published, ok := core.MissionAuthority[StorySensorKey{0x4786c0e0, 16, 3}].(ActivityLifetimeState); ok {
		lifetime = published
	}
	life, err := missionCommandRecord(lifetime, reset)
	if err != nil {
		return nil, err
	}
	records[StorySensorKey{0x4786c0e0, 16, 3}] = life
	// Cinematic activities have empty statistics vectors, unlike combat.
	// The admitted clock reference is retained with the owned scoreboard.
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
func (state *cityArrivalState) advance(core *selectedAccountCore, startAcknowledged bool) (bool, error) {
	if !core.Published || state.Phase > 1 {
		return false, nil
	}
	if startAcknowledged && core.Load.GoalPhase == 0 && core.Load.Goal.Index == int32(25+state.Phase) {
		state.StartAcknowledged = true
	}
	ready, started := false, false
	if player, ok := core.Senses[StorySensorKey{0x4786c0e0, 12, 5}]; ok && player.PlayerState != nil {
		metadata := player.PlayerState.Core
		ready = metadata.ContentOrdinal == 3 && metadata.Ready()
		started = ready && metadata.Started()
	}
	changed := false
	// Manager readiness precedes load application in hardware3591→3596.
	// Only cinematic activation depends on the successfully applied load.
	if state.Phase == 0 && ready && state.Lifetime.Phase == ActivityLifetimeInitial {
		state.Lifetime.Phase = ActivityLifetimeReady
		core.observeCityState(StorySensorKey{0x4786c0e0, 16, 3}, state.Lifetime)
		changed = true
	}
	if core.Publication.loadPending() {
		return changed, nil
	}
	if core.Load.GoalPhase == 0 && core.Load.Goal.Index == int32(25+state.Phase) {
		state.LoadReady = true
	}
	if !state.LoadReady {
		return changed, nil
	}
	movie := &state.Movies[state.Phase]
	if movie.Phase != CinematicIdle {
		return changed, nil
	}
	if state.Phase == 1 {
		started = state.StartAcknowledged
	}
	if started {
		lifetimeChanged := state.Lifetime.Phase != ActivityLifetimeCinematic
		state.Lifetime.Phase = ActivityLifetimeCinematic
		movie.Phase = CinematicPlaying
		movie.Unknown08 = true
		if lifetimeChanged {
			core.observeCityState(StorySensorKey{0x4786c0e0, 16, 3}, state.Lifetime)
		}
		core.observeCityState(state.Keys[state.Phase], *movie)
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
		// The exact retirement receipt makes the next phase eligible.
		// Do not mutate load/lifetime ahead of this singleton publication.
	default:
		return false, nil
	}
	state.LastIncident[phase] = resourcePointer(in.Header.Serial)
	if event != IncidentCinematicStarted {
		core.observeCityState(key, *movie)
	}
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
	return s.publishCityArrivalInput(ctx, req)
}

// Reconsider retained input after the coordinator writes the matching load.
func (s *Session) publishCityArrivalInput(ctx context.Context, req SelectedAccountRequest) error {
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
			if _, err := state.incident(core, in.Events[0], movie); err != nil {
				unlock()
				return err
			}
		}
	}
	s.towerBubble.advanceSensorClock(time.Now())
	acknowledged := state.loadRevision != 0 && core.MembershipAcknowledged >= state.loadRevision
	if _, err := state.advance(core, acknowledged); err != nil {
		unlock()
		return err
	}
	if state.Phase == 1 && state.LoadReady && !state.CompletionPublished {
		state.completionPending = true
	}
	if core.Publication.loadPending() {
		// Retain this request context for the exact baseline/application receipt
		// to reconsider an acknowledgment received while its write was pending.
		s.scheduleSelectedAccountPublication(ctx, core)
	}
	complete := state.completionPending
	generation := s.resourceJoinGeneration
	unlock()
	// This outer adapter does not hold activity.mu. Award/character refresh
	// remains independent retained work if a later movie incident changes phase.
	if complete {
		if err := s.completeCityArrival(ctx); err != nil {
			return err
		}
		s.mu.Lock()
		if s.selectedCore != core || s.resourceJoinGeneration != generation || s.closed.Load() {
			s.mu.Unlock()
			return errStoryStreamPending
		}
		state.CompletionPublished, state.completionPending = true, false
		s.mu.Unlock()
	}
	return s.sendOwnedCinematicState(ctx, req, false, "city-state")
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
	completion, err := main.captureActivityCompletion(s, a)
	if err != nil {
		return err
	}
	owner := strings.SplitN(a.owner, "/", 2)
	if len(owner) != 2 {
		return fmt.Errorf("invalid City arrival owner")
	}
	_, _, err = s.server.Store.ApplyActivityAward(ctx, db.ActivityAward{InstanceID: a.id, EventID: "city-arrival", AccountID: owner[0], CharacterID: owner[1], CompletedHistory: []int{41}})
	if err != nil {
		return err
	}
	if main.closed.Load() {
		return fmt.Errorf("city arrival investment connection unavailable")
	}
	return main.sendOwnedCharacterRefresh(ctx, completion)
}
