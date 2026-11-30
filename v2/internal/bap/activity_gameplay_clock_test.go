package bap

import (
	"context"
	"errors"
	"io"
	"sync"
	"testing"
	"time"
)

func TestTerminalGameplayClockSurvivesFailedWriteAndReplacement(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	main := newPeerPublicationSession(t, NewRegistry(), nil, "terminal-clock")
	_, _ = main.resourceActivity.selectActivity(restorationActivity)
	a := &activityInstance{kind: "restoration", id: "terminal-clock", gameplayCompletedAt: time.Now()}
	main.activity = a
	old, request := admitGeneratedMissionForTest(t, main, "clock-old", restorationActivity)
	if err := old.attachGeneratedMission(a.kind); err != nil {
		t.Fatal(err)
	}
	if _, err := old.publishSelectedAccountCore(request); err != nil {
		t.Fatal(err)
	}
	_, world := old.selectedCore.publicationGameplayClock()
	clock, err := newGameplayClock(world, 100)
	if err != nil {
		t.Fatal(err)
	}
	old.selectedCore.commitGameplayClock(clock)
	old.towerBubble.restoreSensorClock(sensorClockState{Sequence: 400, Frame: 400, At: time.Now()})
	old.conn, old.cryptoReady = &storyPartialWriteConn{fail: true}, true
	old.crypto = newSessionCryptoFromPlaintext(sessionPlaintext())
	old.outbound = make(chan outboundBatch, 1)
	done := make(chan error, 1)
	go func() { done <- a.publishTerminalGameplayClock(ctx) }()
	failed := nextStoryBatch(t, ctx, old)
	first := feedbackBatchRows(t, failed)[0]
	decodeClock := func(row SelectedAccountResponse) int32 {
		t.Helper()
		records, err := readInitialSensorRecords(row.Body)
		if err != nil {
			t.Fatal(err)
		}
		board, _, err := parseActivityScoreboard(records[activityScoreboardKey])
		if err != nil || board.ClockReference == nil {
			t.Fatal("missing emitted clock", err)
		}
		return board.ClockReference.Ticks
	}
	terminalTicks := decodeClock(first)
	if err := finishStoryBatch(old, failed); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
	if err := waitStartupDelivery(t, ctx, done); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
	if retained, _ := old.selectedCore.publicationGameplayClock(); retained.stopped || !old.selectedCore.MissionPublishing {
		t.Fatal("failed terminal write committed stop or released publication ownership")
	}
	// Later world progress and ordinary refresh demand cannot advance the
	// pending terminal sample. It remains owned by the failed frozen plan.
	old.mu.Lock()
	old.towerBubble.restoreSensorClock(sensorClockState{Sequence: 900, Frame: 900, At: time.Now()})
	body, err := old.selectedCore.destinationSensorSnapshot(old.selectedCore.Definition.InitialInsertion, true)
	old.mu.Unlock()
	if err != nil || body != nil {
		t.Fatal("pending terminal publication did not defer refresh", err)
	}
	old.closed.Store(true)
	replacement, join := admitGeneratedMissionForTest(t, main, "clock-new", restorationActivity)
	if _, err := replacement.publishSelectedAccountCore(join); err != nil {
		t.Fatal(err)
	}
	replacement.conn, replacement.cryptoReady = &storyPartialWriteConn{}, true
	replacement.crypto = newSessionCryptoFromPlaintext(sessionPlaintext())
	replacement.outbound = make(chan outboundBatch, 4)
	go func() { done <- a.publishTerminalGameplayClock(ctx) }()
	baseline := nextStoryBatch(t, ctx, replacement)
	if err := finishStoryBatch(replacement, baseline); err != nil {
		t.Fatal(err)
	}
	terminal := nextStoryBatch(t, ctx, replacement)
	rebased := feedbackBatchRows(t, terminal)[0]
	_, _, firstSequence, _ := admissionStreamForTest(t, first.Body)
	_, _, nextSequence, _ := admissionStreamForTest(t, rebased.Body)
	if nextSequence <= firstSequence || decodeClock(rebased) != terminalTicks {
		t.Fatal("replacement did not rebase framing while preserving terminal sample")
	}
	if err := finishStoryBatch(replacement, terminal); err != nil {
		t.Fatal(err)
	}
	// The earlier refresh demand is rebuilt after terminal delivery.
	refresh := nextStoryBatch(t, ctx, replacement)
	if err := finishStoryBatch(replacement, refresh); err != nil {
		t.Fatal(err)
	}
	if err := waitStartupDelivery(t, ctx, done); err != nil {
		t.Fatal(err)
	}
	retained, retainedWorld := replacement.selectedCore.publicationGameplayClock()
	if !retained.stopped || retained.origin != clock.origin || retained.ticks != terminalTicks || retainedWorld != world {
		t.Fatal("replacement lost terminal world lifetime", retained, retainedWorld)
	}
}

func gameplayClockTestCore() *selectedAccountCore {
	return &selectedAccountCore{MissionAuthority: map[StorySensorKey]missionSensorState{
		activityScoreboardKey: ActivityScoreboard{ClockReference: &ActivityClockReference{WorldID: resourcePointer(uint64(700))}},
	}}
}

func TestGameplayClockBlockedWriteCannotCommitAnotherWorld(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	core := gameplayClockTestCore()
	conn := &completionBlockedConn{entered: make(chan struct{}), release: make(chan struct{})}
	var release sync.Once
	t.Cleanup(func() { release.Do(func() { close(conn.release) }) })
	s := &Session{selectedCore: core, resourceJoinGeneration: 4, conn: conn, cryptoReady: true, crypto: newSessionCryptoFromPlaintext(sessionPlaintext())}
	clock, err := newGameplayClock(700, 50)
	if err != nil {
		t.Fatal(err)
	}
	receipt := &missionPublicationReceipt{core: core, generation: 4, clock: clock}
	row := s.towerBubble.sensorResponse([8]byte{7: 9}, (SensorStreamStatus{}).Marshal())
	row.missionPublication = receipt
	done := make(chan error, 1)
	go func() { done <- s.writeMessages(selectedAccountResponseBatch([]SelectedAccountResponse{row})) }()
	select {
	case <-conn.entered:
	case err := <-done:
		t.Fatal("writer did not reach transport", err)
	case <-ctx.Done():
		t.Fatal("writer did not reach transport")
	}
	s.mu.Lock()
	core.retainMissionSensorState(activityScoreboardKey, ActivityScoreboard{ClockReference: &ActivityClockReference{WorldID: resourcePointer(uint64(701))}})
	s.mu.Unlock()
	release.Do(func() { close(conn.release) })
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-ctx.Done():
		t.Fatal("writer did not finish")
	}
	retained, world := core.publicationGameplayClock()
	if receipt.written.Load() || retained.started || world != 701 {
		t.Fatal("late write committed a retired scoreboard world")
	}
}

func TestGameplayClockPublicationRequiresSuccessfulOwnedWrite(t *testing.T) {
	t.Parallel()
	core := gameplayClockTestCore()
	connection := &storyPartialWriteConn{fail: true}
	s := &Session{selectedCore: core, resourceJoinGeneration: 4, conn: connection, cryptoReady: true, crypto: newSessionCryptoFromPlaintext(sessionPlaintext())}
	lifetime, err := initialActivityLifetimeState(ActivityLifetimePlaying).record(true)
	if err != nil {
		t.Fatal(err)
	}
	lifetimeBody, err := marshalOrderedSensorRecords([]orderedInitialSensorRecord{{Key: StorySensorKey{0x4786c0e0, 16, 3}, initialSensorRecord: lifetime}}, false)
	if err != nil {
		t.Fatal(err)
	}
	// The clock record's typed late-sampling intent supplies its value only
	// after its row has reserved a sequence. The earlier Playing row starts
	// the plan-local origin while the committed scoreboard remains unstarted.
	start := missionPublicationStage{body: lifetimeBody, commands: 1, startsGameplay: true}
	record, bits, err := buildMissionClockRecord(0)
	if err != nil {
		t.Fatal(err)
	}
	clockStage := missionPublicationStage{commands: 1, clockRecord: resourcePointer(0), records: []orderedInitialSensorRecord{{Key: activityScoreboardKey, initialSensorRecord: initialSensorRecord{record, bits}}}}
	wire := towerBubbleState{sensorSequence: 49}
	first, candidate, err := start.responseWithGameplayClock(&wire, [8]byte{7: 9}, gameplayClockState{}, 700)
	if err != nil {
		t.Fatal(err)
	}
	row, candidate, err := clockStage.responseWithGameplayClock(&wire, [8]byte{7: 9}, candidate, 700)
	if err != nil {
		t.Fatal(err)
	}
	stream, _, sequence, _ := admissionStreamForTest(t, row.Body)
	if len(stream.Records) != 1 {
		t.Fatal("late clock stage lost its record")
	}
	delta, _, err := parseActivityScoreboard(stream.Records[0].initialSensorRecord)
	if err != nil || delta.ClockReference == nil || delta.ClockReference.Ticks != int32(sequence-candidate.origin) || delta.ClockReference.WorldID != nil {
		t.Fatal("clock did not sample its own final row reservation", err)
	}
	receipt := &missionPublicationReceipt{core: core, generation: 4, clock: candidate}
	first.missionPublication, row.missionPublication = receipt, receipt
	messages := selectedAccountResponseBatch([]SelectedAccountResponse{first, row})
	if core.MissionAuthority[activityScoreboardKey].(ActivityScoreboard).gameplayClock.started {
		t.Fatal("preparing a clock changed the live scoreboard")
	}
	if err := s.writeMessages(messages); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal("partial transport failure missing", err)
	}
	if receipt.written.Load() || core.MissionAuthority[activityScoreboardKey].(ActivityScoreboard).gameplayClock.started {
		t.Fatal("partial write started gameplay time")
	}
	connection.fail = false
	if err := s.writeMessages(messages); err != nil {
		t.Fatal(err)
	}
	committed := core.MissionAuthority[activityScoreboardKey].(ActivityScoreboard)
	if !receipt.written.Load() || !committed.gameplayClock.started || committed.gameplayClock.origin != 50 || committed.ClockReference.Ticks != 1 || *committed.ClockReference.WorldID != 700 {
		t.Fatal("successful frozen retry lost its world origin/reference")
	}
	// A stat/authority baseline prepared before the write cannot erase the
	// independently committed clock or alias its reference through restoration.
	core.retainMissionSensorState(activityScoreboardKey, ActivityScoreboard{ClockReference: &ActivityClockReference{WorldID: resourcePointer(uint64(700))}})
	retained := core.MissionAuthority[activityScoreboardKey].(ActivityScoreboard)
	if retained.gameplayClock != committed.gameplayClock || retained.ClockReference.Ticks != 1 {
		t.Fatal("older authority baseline rewound the published clock")
	}
	retained.ClockReference.Ticks = 999
	if committed.ClockReference.Ticks != 1 {
		t.Fatal("restoring clock state aliased an older snapshot")
	}
	// The same service token on another admitted core does not authorize a
	// late callback from the old core. New admission retains the old world clock.
	replacement := gameplayClockTestCore()
	replacement.MissionAuthority[activityScoreboardKey] = committed
	s.selectedCore = replacement
	late := receipt.clock
	late, err = late.sample(80, false)
	if err != nil {
		t.Fatal(err)
	}
	s.commitMissionPublication(&missionPublicationReceipt{core: core, generation: 4, clock: late})
	if replacement.MissionAuthority[activityScoreboardKey].(ActivityScoreboard).gameplayClock.ticks != 1 {
		t.Fatal("late old-core write changed the replacement clock")
	}
}

func TestGameplayClockFreezeAndLifetimeIsolation(t *testing.T) {
	t.Parallel()
	clock, err := newGameplayClock(700, 50)
	if err != nil {
		t.Fatal(err)
	}
	clock, err = clock.sample(80, true)
	if err != nil {
		t.Fatal(err)
	}
	later, err := clock.sample(800, false)
	if err != nil || later != clock || later.ticks != 30 {
		t.Fatal("postgame publication advanced the frozen clock", err)
	}
	older, err := newGameplayClock(700, 50)
	if err != nil {
		t.Fatal(err)
	}
	if kept, err := clock.retain(older); err != nil || kept != clock {
		t.Fatal("late start receipt reopened a completed clock", err)
	}
	foreign, err := newGameplayClock(701, 50)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := clock.retain(foreign); err == nil {
		t.Fatal("guest world replaced the gameplay origin")
	}
	if _, err := older.sample(49, false); err == nil {
		t.Fatal("sample before Playing origin was accepted")
	}
	if _, err := older.sample(^uint32(0), false); err == nil {
		t.Fatal("unrepresentable gameplay sample was accepted")
	}
	newer, err := older.sample(90, false)
	if err != nil {
		t.Fatal(err)
	}
	lateStop, err := newer.retain(clock)
	if err != nil || !lateStop.stopped || lateStop.ticks != newer.ticks {
		t.Fatal("late terminal receipt reopened or rewound the clock", err)
	}
	core := gameplayClockTestCore()
	core.commitGameplayClock(newer)
	foreignBoard := ActivityScoreboard{ClockReference: &ActivityClockReference{WorldID: resourcePointer(uint64(701))}}
	core.retainMissionSensorState(activityScoreboardKey, foreignBoard)
	retained := core.MissionAuthority[activityScoreboardKey].(ActivityScoreboard)
	if retained.gameplayClock.started || *retained.ClockReference.WorldID != 701 {
		t.Fatal("new world inherited another lifetime's gameplay clock")
	}
}

func TestGameplayClockManagerPauseResumeOrdersReceipts(t *testing.T) {
	t.Parallel()
	clock, err := newGameplayClock(700, 100)
	if err != nil {
		t.Fatal(err)
	}
	clock, err = clock.sample(120, false)
	if err != nil {
		t.Fatal(err)
	}
	// A sample prepared in the old running segment is still uncommitted.
	late, err := clock.sample(200, false)
	if err != nil {
		t.Fatal(err)
	}
	paused, err := clock.pause(151)
	if err != nil || !paused.paused || paused.ticks != 50 || paused.origin != 100 {
		t.Fatal("Initial did not pause at its application tick", paused, err)
	}
	if kept, err := paused.retain(late); err != nil || kept != paused {
		t.Fatal("late old-segment write counted paused time", kept, err)
	}
	if repeated, err := paused.pause(300); err != nil || repeated != paused {
		t.Fatal("repeated Initial counted time or advanced lifecycle", repeated, err)
	}
	resumed, err := paused.resume(400)
	if err != nil || resumed.paused || resumed.ticks != 50 || resumed.origin != 100 {
		t.Fatal("Playing discarded cumulative world time", resumed, err)
	}
	resumed, err = resumed.sample(401, false)
	if err != nil || resumed.ticks != 51 {
		t.Fatal("resumed first sample counted the paused interval", resumed, err)
	}
	if kept, err := resumed.retain(paused); err != nil || kept != resumed {
		t.Fatal("late pause receipt rewound a newer running segment", kept, err)
	}
	if kept, err := resumed.retain(late); err != nil || kept != resumed {
		t.Fatal("late pre-pause sample inflated resumed time", kept, err)
	}
	if _, err := late.pause(151); err == nil {
		t.Fatal("pause factory hid an earlier boundary behind a max sample")
	}
	if _, err := late.retain(paused); err == nil {
		t.Fatal("pause earlier than already committed time was accepted")
	}
	terminal, err := resumed.sample(410, true)
	if err != nil || !terminal.stopped || terminal.ticks != 60 {
		t.Fatal("terminal sample lost resumed segment", terminal, err)
	}
	if kept, err := terminal.resume(500); err != nil || kept != terminal {
		t.Fatal("Playing reopened terminal world", kept, err)
	}
}
