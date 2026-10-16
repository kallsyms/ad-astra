package bap

import (
	"context"
	"fmt"
	"maps"
	"math"
)

func gameplayClockStage(key StorySensorKey, commands uint32, stop bool) (missionPublicationStage, error) {
	record, bits, err := buildMissionClockRecord(0)
	if err != nil {
		return missionPublicationStage{}, err
	}
	stage := missionPublicationStage{commands: commands, stopsGameplay: stop, clockRecord: resourcePointer(0),
		records: []orderedInitialSensorRecord{{Key: key, initialSensorRecord: initialSensorRecord{record, bits}}}}
	stage.body, err = marshalOrderedSensorRecords(stage.records, false)
	return stage, err
}

// Caller holds Session.mu. Idle uses the already reserved world tick; explicit
// demand reserves one publication tick. Clock state changes only after write.
func (s *Session) gameplayStatusResponse(token [8]byte, reserve bool) (SelectedAccountResponse, error) {
	wire := *s.restorationWire()
	commands := uint32(0)
	if reserve {
		commands = 1
	}
	stage := missionPublicationStage{commands: commands, body: (SensorStreamStatus{}).Marshal()}
	var clock gameplayClockState
	var world uint64
	if s.selectedCore != nil && s.selectedCore.Role == SelectedAccountPrimaryStream && s.restorationSocket == 1 {
		clock, world = s.selectedCore.publicationGameplayClock()
		if clock.started && !clock.stopped && !clock.paused {
			var err error
			stage, err = gameplayClockStage(s.selectedCore.scoreboardSensorKey(), commands, false)
			if err != nil {
				return SelectedAccountResponse{}, err
			}
		}
	}
	row, candidate, err := stage.responseWithGameplayClock(&wire, token, clock, world)
	if err != nil {
		return SelectedAccountResponse{}, err
	}
	if stage.clockRecord != nil {
		row.missionPublication = &missionPublicationReceipt{core: s.selectedCore, generation: s.resourceJoinGeneration, clock: candidate}
	}
	*s.restorationWire() = wire
	return row, nil
}

// Completion's durable reward timestamp is independent of its wire clock.
// This terminal sample is frozen in the existing delivery plan, so a failed
// write or replacement cannot turn a later retry into additional play time.
// Caller holds activityInstance.mu.
func (a *activityInstance) publishTerminalGameplayClock(ctx context.Context) error {
	const id = "gameplay-clock-terminal"
	if a.storyApplied[id] {
		return nil
	}
	if plan := a.storyPending[id]; plan != nil {
		return a.deliverStoryPlan(ctx, id, plan)
	}
	if len(a.storyPending) != 0 {
		return errStoryStreamPending
	}
	s := a.sockets[0]
	if s == nil || a.retired || s.closed.Load() {
		return errStoryStreamPending
	}
	if err := a.publishDueSensorStatus(s); err != nil {
		return err
	}
	s.mu.Lock()
	core := s.selectedCore
	if core == nil || core.Role != SelectedAccountPrimaryStream || core.MissionPublishing {
		s.mu.Unlock()
		return errStoryStreamPending
	}
	clock, world := core.publicationGameplayClock()
	if !clock.started || clock.stopped {
		s.mu.Unlock()
		return nil
	}
	stage, err := gameplayClockStage(core.scoreboardSensorKey(), 1, true)
	if err != nil {
		s.mu.Unlock()
		return err
	}
	wire := *s.restorationWire()
	row, candidate, err := stage.responseWithGameplayClock(&wire, s.serviceToken, clock, world)
	if err != nil {
		s.mu.Unlock()
		return err
	}
	stage.frozenClock = candidate
	board := core.MissionAuthority[core.scoreboardSensorKey()].(ActivityScoreboard)
	receipt := &missionPublicationReceipt{core: core, generation: s.resourceJoinGeneration, clock: candidate}
	row.missionPublication = receipt
	owner := &storyDeliveryOwner{target: s, core: core, generation: s.resourceJoinGeneration,
		baseline: map[StorySensorKey]missionSensorState{core.scoreboardSensorKey(): board}, initial: maps.Clone(core.SensorAuthority)}
	core.MissionPublishing = true
	*s.restorationWire() = wire
	s.mu.Unlock()
	plan := &storyDeliveryPlan{owners: map[int]*storyDeliveryOwner{1: owner}, batches: []*storyDeliveryBatch{{
		role: 1, stages: []missionPublicationStage{stage}, rows: []SelectedAccountResponse{row}, receipt: receipt,
	}}}
	if a.storyPending == nil {
		a.storyPending = make(map[string]*storyDeliveryPlan)
	}
	a.storyPending[id] = plan
	return a.deliverStoryPlan(ctx, id, plan)
}

// gameplayClockState belongs to the scoreboard's referenced world lifetime,
// independently of any receiving socket. A candidate stays in a publication
// plan until its exact-admission whole-write receipt commits it. Values contain
// no mutable pointers, so preparing or restoring a snapshot cannot modify the
// committed clock through an alias.
type gameplayClockState struct {
	started bool
	worldID uint64
	origin  uint32
	ticks   int32
	stopped bool
	// Reinitializing a native manager pauses this world, not its cumulative
	// lifetime. Segment revisions order late receipts independently of sockets.
	paused       bool
	segmentStart uint32
	segmentTicks int32
	revision     uint64
}

func newGameplayClock(worldID uint64, playingSequence uint32) (gameplayClockState, error) {
	if worldID == 0 {
		return gameplayClockState{}, fmt.Errorf("gameplay clock has no retained world reference")
	}
	return gameplayClockState{started: true, worldID: worldID, origin: playingSequence, segmentStart: playingSequence}, nil
}

// The caller supplies the final reserved sequence of the clock's own world,
// not a guest's response counter or a wall-time award timestamp.
func (s gameplayClockState) sample(sequence uint32, stop bool) (gameplayClockState, error) {
	if !s.started {
		return s, fmt.Errorf("gameplay clock has no Playing publication")
	}
	if s.stopped {
		return s, nil
	}
	if !s.paused {
		if sequence < s.segmentStart || uint64(sequence-s.segmentStart)+uint64(s.segmentTicks) > math.MaxInt32 {
			return s, fmt.Errorf("gameplay clock sample outside retained world range")
		}
		s.ticks = max(s.ticks, s.segmentTicks+int32(sequence-s.segmentStart))
	}
	s.stopped = stop
	return s, nil
}

// Initial applies at the tick before its publication; Playing resumes at its
// own publication. The three independent same-world manager reloads retain
// cumulative ticks throughout. Cinematic phases do not imply this transition.
func (s gameplayClockState) pause(publication uint32) (gameplayClockState, error) {
	if !s.started || s.stopped || s.paused {
		return s, nil
	}
	if publication == 0 || s.revision == math.MaxUint64 {
		return s, fmt.Errorf("gameplay pause boundary exhausted")
	}
	next, err := s.sample(publication-1, false)
	if err != nil {
		return s, err
	}
	if next.segmentTicks+int32(publication-1-next.segmentStart) < s.ticks {
		return s, fmt.Errorf("gameplay pause precedes committed sample")
	}
	next.paused = true
	next.segmentTicks = next.ticks
	next.revision++
	return next, nil
}

func (s gameplayClockState) resume(publication uint32) (gameplayClockState, error) {
	if !s.started || s.stopped || !s.paused {
		return s, nil
	}
	if s.revision == math.MaxUint64 || publication < s.segmentStart {
		return s, fmt.Errorf("gameplay resume boundary outside retained world range")
	}
	s.paused = false
	s.segmentStart, s.segmentTicks = publication, s.ticks
	s.revision++
	return s, nil
}

func (s gameplayClockState) sameWorld(other gameplayClockState) bool {
	return s.started && other.started && s.worldID == other.worldID && s.origin == other.origin
}

// A late successful receipt cannot rewind a newer sample or reopen a terminal
// clock. A different origin is a different lifetime, never a refresh operation.
func (s gameplayClockState) retain(candidate gameplayClockState) (gameplayClockState, error) {
	if !candidate.started {
		return s, nil
	}
	if !s.started {
		return candidate, nil
	}
	if !s.sameWorld(candidate) {
		return s, fmt.Errorf("gameplay clock publication changed retained world origin")
	}
	if s.stopped {
		return s, nil
	}
	if candidate.revision < s.revision {
		// A prepared sample belongs to its segment even if transport finishes
		// later. It cannot count paused time or reopen a newer segment.
		return s, nil
	}
	if candidate.revision > s.revision {
		if candidate.segmentTicks < s.ticks {
			return s, fmt.Errorf("gameplay lifecycle boundary precedes committed sample")
		}
		return candidate, nil
	}
	if candidate.paused != s.paused || candidate.segmentStart != s.segmentStart || candidate.segmentTicks != s.segmentTicks {
		return s, fmt.Errorf("gameplay clock segment changed without a lifecycle transition")
	}
	candidate.ticks = max(s.ticks, candidate.ticks)
	return candidate, nil
}

var (
	activityScoreboardKey       = StorySensorKey{storyCommonRegistry, 15, 0}
	socialActivityScoreboardKey = StorySensorKey{0x40aebf90, 15, 0}
)

func (core *selectedAccountCore) publicationGameplayClock() (gameplayClockState, uint64) {
	board, ok := core.MissionAuthority[core.scoreboardSensorKey()].(ActivityScoreboard)
	if !ok || board.ClockReference == nil || board.ClockReference.WorldID == nil {
		return gameplayClockState{}, 0
	}
	return board.gameplayClock, *board.ClockReference.WorldID
}

func (core *selectedAccountCore) validateGameplayClock(candidate gameplayClockState) error {
	if !candidate.started {
		return nil
	}
	board, ok := core.MissionAuthority[core.scoreboardSensorKey()].(ActivityScoreboard)
	if !ok || board.ClockReference == nil || board.ClockReference.WorldID == nil || *board.ClockReference.WorldID != candidate.worldID {
		return fmt.Errorf("gameplay clock publication lost its scoreboard world reference")
	}
	_, err := board.gameplayClock.retain(candidate)
	return err
}

// Caller holds the owning Session.mu after a successful full transport write.
func (core *selectedAccountCore) commitGameplayClock(candidate gameplayClockState) {
	if !candidate.started || core.validateGameplayClock(candidate) != nil {
		return
	}
	board := core.MissionAuthority[core.scoreboardSensorKey()].(ActivityScoreboard)
	clock, err := board.gameplayClock.retain(candidate)
	if err != nil {
		return
	}
	board.gameplayClock = clock
	reference := *board.ClockReference
	reference.Ticks = clock.ticks
	board.ClockReference = &reference
	core.MissionAuthority[core.scoreboardSensorKey()] = board
}

// Older authority baselines may predate a successfully published clock. Its
// lifetime metadata and sampled reference survive those authority restorations,
// just as independently observed passenger lifetime metadata does.
func (core *selectedAccountCore) preserveGameplayClock(key StorySensorKey, state missionSensorState) missionSensorState {
	board, ok := state.(ActivityScoreboard)
	if !ok {
		return state
	}
	previous, ok := core.MissionAuthority[key].(ActivityScoreboard)
	if !ok || !previous.gameplayClock.started {
		return state
	}
	if board.ClockReference != nil && board.ClockReference.WorldID != nil && *board.ClockReference.WorldID != previous.gameplayClock.worldID {
		return state // An explicit new world reference is a different lifetime.
	}
	board.gameplayClock = previous.gameplayClock
	if previous.ClockReference != nil {
		reference := *previous.ClockReference
		reference.Ticks = previous.gameplayClock.ticks
		board.ClockReference = &reference
	}
	return board
}
