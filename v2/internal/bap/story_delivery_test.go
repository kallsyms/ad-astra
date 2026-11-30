package bap

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net"
	"reflect"
	"sync/atomic"
	"testing"
	"time"
)

// A partial transport write intentionally provides no per-frame receipt.
type storyPartialWriteConn struct {
	net.Conn
	fail   bool
	writes int
	closed atomic.Bool
}

func (c *storyPartialWriteConn) Write(p []byte) (int, error) {
	c.writes++
	if c.closed.Load() {
		return 0, net.ErrClosed
	}
	if c.fail {
		return len(p) / 2, io.ErrClosedPipe
	}
	return len(p), nil
}

func (c *storyPartialWriteConn) Close() error {
	c.closed.Store(true)
	return nil
}

func nextStoryBatch(t *testing.T, ctx context.Context, s *Session) outboundBatch {
	t.Helper()
	select {
	case batch := <-s.outbound:
		return batch
	case <-ctx.Done():
		t.Fatal("mission publication did not arrive")
		return outboundBatch{}
	}
}
func finishStoryBatch(s *Session, batch outboundBatch) error {
	err := s.writeMessages(batch.messages)
	batch.done <- err
	return err
}

func TestStoryDeliveryRetriesFailedRoleBatchWithoutReapplying(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	a := &activityInstance{kind: "devils-lair"}
	conns := []*storyPartialWriteConn{{}, {fail: true}}
	for role := range 2 {
		a.sockets[role] = &Session{selectedCore: &selectedAccountCore{Catalog: "devils-lair"}, selectedCoreOwned: true, activity: a, restorationSocket: role + 1, outbound: make(chan outboundBatch, 1), conn: conns[role], cryptoReady: true, crypto: newSessionCryptoFromPlaintext(sessionPlaintext())}
	}
	initial, err := devilsLairEffectCommands("objective.activate/devils_lair_reach_refinery")
	if err != nil {
		t.Fatal(err)
	}
	first := initial[0]
	first.State = PlayerObjectiveState{Phase: 2}
	second := first
	second.Role = 2
	last := first
	last.State = PlayerObjectiveState{Phase: 3}
	squad := storySensorCommand{Role: 1, Registry: 0x4c63792c, Name: "sq_trash01_hive01", Family: 1, State: SquadSensorState{}, Restart: true}
	commands := []storySensorCommand{first, second, first, squad, last}
	done := make(chan error, 1)
	go func() { done <- a.projectStoryCommands(ctx, "retry", commands) }()
	if err := finishStoryBatch(a.sockets[0], nextStoryBatch(t, ctx, a.sockets[0])); err != nil {
		t.Fatal(err)
	}
	failed := nextStoryBatch(t, ctx, a.sockets[1])
	if err := finishStoryBatch(a.sockets[1], failed); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
	if err := <-done; !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
	key, err := squad.sensorKey(a.kind)
	if err != nil {
		t.Fatal(err)
	}
	generation := *a.sockets[0].selectedCore.MissionAuthority[key].(SquadSensorState).Generation
	if generation != 1 || a.storyApplied["retry"] {
		t.Fatal("failed send lost pending state")
	}
	nonce := append([]byte(nil), a.sockets[1].crypto.txNonce...)
	conns[1].fail = false
	go func() { done <- a.projectStoryCommands(ctx, "retry", commands) }()
	retried := nextStoryBatch(t, ctx, a.sockets[1])
	if len(retried.messages) != len(failed.messages) || !bytes.Equal(retried.messages[0].payload, failed.messages[0].payload) || retried.messages[0].context != failed.messages[0].context {
		t.Fatal("same-admission retry changed frozen application batch")
	}
	if err := finishStoryBatch(a.sockets[1], retried); err != nil {
		t.Fatal(err)
	}
	final := nextStoryBatch(t, ctx, a.sockets[0])
	if len(final.messages) != 2 {
		t.Fatal("repeated-key stages were collapsed or split into transport batches")
	}
	if err := finishStoryBatch(a.sockets[0], final); err != nil {
		t.Fatal(err)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if *a.sockets[0].selectedCore.MissionAuthority[key].(SquadSensorState).Generation != generation || !a.storyApplied["retry"] || len(a.storyPending) != 0 {
		t.Fatal("retry reapplied a generation or retained completed delivery")
	}
	if bytes.Equal(nonce, a.sockets[1].crypto.txNonce) {
		t.Fatal("retry reused transport nonce")
	}
	if conns[0].writes != 2 || conns[1].writes != 2 {
		t.Fatal("successful earlier role was resent")
	}
}

func TestStoryDeliveryLateReceiptAndSameTokenReplacement(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	a := &activityInstance{kind: "restoration"}
	definition, err := activityGlobalDefinition(restorationActivity)
	if err != nil {
		t.Fatal(err)
	}
	core := &selectedAccountCore{Catalog: "restoration", Definition: definition, Join: SelectedAccountJoin{ServiceToken: 9, Identity: SelectedAccountJoinIdentity{AccountKey: 11, CharacterKey: 22}}}
	s := &Session{selectedCore: core, selectedCoreOwned: true, activity: a, restorationSocket: 1, outbound: make(chan outboundBatch, 1), conn: &storyPartialWriteConn{}, cryptoReady: true, crypto: newSessionCryptoFromPlaintext(sessionPlaintext())}
	a.sockets[0] = s
	command := storySensorCommand{Role: 1, Registry: 0x4786c0e0, Name: "lifetime", Family: 16, State: initialActivityLifetimeState(ActivityLifetimeReady)}
	attempt, stop := context.WithCancel(ctx)
	done := make(chan error, 1)
	go func() { done <- a.projectStoryCommands(attempt, "late", []storySensorCommand{command}) }()
	batch := nextStoryBatch(t, ctx, s)
	stop()
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if err := s.writeMessages(batch.messages); err != nil {
		t.Fatal(err)
	}
	if err := a.projectStoryCommands(ctx, "late", []storySensorCommand{command}); err != nil {
		t.Fatal(err)
	}
	if len(s.outbound) != 0 {
		t.Fatal("late successful write was resent")
	}
	go func() { done <- a.projectStoryCommands(ctx, "replacement", []storySensorCommand{command}) }()
	stale := nextStoryBatch(t, ctx, s)
	old := s.selectedCore
	s.mu.Lock()
	s.selectedCore = &selectedAccountCore{Catalog: "restoration"}
	s.mu.Unlock()
	if err := finishStoryBatch(s, stale); !errors.Is(err, errStoryStreamPending) {
		t.Fatal(err)
	}
	if err := <-done; !errors.Is(err, errStoryStreamPending) {
		t.Fatal(err)
	}
	s.commitMissionPublication(stale.messages[0].missionPublication)
	if stale.messages[0].missionPublication.written.Load() || s.selectedCore == old || len(s.selectedCore.MissionAuthority) != 0 {
		t.Fatal("old receipt affected replacement with unchanged token")
	}
}

func TestStoryDeliveryDisconnectReleasesUnacknowledgedPublication(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	lifetime, disconnect := context.WithCancel(t.Context())
	defer disconnect()
	a := &activityInstance{kind: "restoration"}
	definition, err := activityGlobalDefinition(restorationActivity)
	if err != nil {
		t.Fatal(err)
	}
	core := &selectedAccountCore{Catalog: "restoration", Definition: definition,
		Join: SelectedAccountJoin{ServiceToken: 9, Identity: SelectedAccountJoinIdentity{AccountKey: 11, CharacterKey: 22}}}
	s := &Session{lifetime: lifetime, selectedCore: core, selectedCoreOwned: true,
		activity: a, restorationSocket: 1, outbound: make(chan outboundBatch, 1)}
	a.sockets[0] = s
	command := storySensorCommand{Role: 1, Registry: 0x4786c0e0, Name: "lifetime", Family: 16, State: initialActivityLifetimeState(ActivityLifetimeReady)}
	done := make(chan error, 1)
	go func() {
		a.mu.Lock()
		defer a.mu.Unlock()
		done <- a.projectStoryCommands(ctx, "disconnected", []storySensorCommand{command})
	}()
	batch := nextStoryBatch(t, ctx, s)
	// The recipient disappears after enqueue, without a writer acknowledgement.
	// The publisher's operation and shared mission remain alive.
	disconnect()
	select {
	case err := <-done:
		if !errors.Is(err, net.ErrClosed) || ctx.Err() != nil {
			t.Fatalf("recipient closure did not release the live publisher: %v", err)
		}
	case <-ctx.Done():
		t.Fatal("disconnected writer stranded mission publication")
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.storyApplied["disconnected"] || a.storyPending["disconnected"] == nil {
		t.Fatal("unacknowledged publication was lost or marked delivered")
	}
	for _, message := range batch.messages {
		if receipt := message.missionPublication; receipt != nil && receipt.written.Load() {
			t.Fatal("recipient closure fabricated a successful write")
		}
	}
}

func TestStoryReplacementResetPrecedesFrozenIntermediateStages(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	main := newPeerPublicationSession(t, NewRegistry(), nil, "frozen-replacement")
	_, _ = main.resourceActivity.selectActivity(restorationActivity)
	a := &activityInstance{kind: "restoration", id: "frozen-replacement"}
	main.activity = a
	old, req := admitGeneratedMissionForTest(t, main, "old", restorationActivity)
	if err := old.attachGeneratedMission(a.kind); err != nil {
		t.Fatal(err)
	}
	initialRows, err := old.publishSelectedAccountCore(req)
	if err != nil {
		t.Fatal(err)
	}
	old.conn = &storyPartialWriteConn{}
	old.cryptoReady, old.crypto = true, newSessionCryptoFromPlaintext(sessionPlaintext())
	if err := old.writeMessages(selectedAccountResponseBatch(initialRows)); err != nil {
		t.Fatal(err)
	}
	// Choose an authored local sequence actually initialized through the
	// constructor path before this effect, with no retained command authority.
	scene, err := destinationPackageScene(old.selectedCore.Catalog, old.selectedCore.Definition.InitialInsertion)
	if err != nil {
		t.Fatal(err)
	}
	var local storySensorCommand
	var localKey StorySensorKey
	for _, definition := range scene.Sensors {
		candidate, err := definition.sensorKey()
		if err != nil {
			t.Fatal(err)
		}
		if candidate.Variant == 5 && old.selectedCore.MissionAuthority[candidate] == nil && sensorResourceScopeAllows(definition, old.selectedCore.Role) {
			localKey = candidate
			local = storySensorCommand{Role: 1, Registry: candidate.Key, Name: definition.Name, Family: 5, State: SequenceSensorState{Marker: 1, Source: nullSensorReference()}}
			break
		}
	}
	if local.Name == "" {
		t.Fatal("fixture lacks a constructor-initialized sequence")
	}
	priorLocalFound := false
	for _, row := range initialRows {
		if row.RowKind != SASensorAuthUpdate {
			continue
		}
		parsed, err := parseSensorInitializationRecords(row.Body)
		if err != nil {
			t.Fatal(err)
		}
		for _, record := range parsed.Records {
			if record.Key == localKey {
				priorLocalFound = bitAt(record.Data, 0) == 1 && bitAt(record.Data, 1) == 0
			}
		}
	}
	if !priorLocalFound {
		t.Fatal("local sequence was not previously reset to constructor authority")
	}
	key := StorySensorKey{0x4786c0e0, 16, 3}
	prior := initialActivityLifetimeState(ActivityLifetimeReady)
	old.selectedCore.MissionAuthority[key] = prior
	absent := StorySensorKey{0x4786c0e0, 12, 5}
	delete(old.selectedCore.MissionAuthority, absent)
	unrelated := StorySensorKey{0x4786c0e0, 17, 2}
	unrelatedState := missionTimerState{missionCountdownState(50, 70)}
	old.selectedCore.MissionAuthority[unrelated] = unrelatedState
	old.outbound = make(chan outboundBatch, 1)
	old.conn = &storyPartialWriteConn{fail: true}
	old.cryptoReady = true
	old.crypto = newSessionCryptoFromPlaintext(sessionPlaintext())
	command := storySensorCommand{Role: 1, Registry: key.Key, Name: "lifetime", Family: 16, State: initialActivityLifetimeState(ActivityLifetimePlaying)}
	last := command
	last.State = initialActivityLifetimeState(ActivityLifetimeCountdown)
	tokens := storySensorCommand{Role: 1, Registry: absent.Key, Name: "players[0]", Family: 12, PlayerTokens: resourcePointer([]uint32{})}
	privateGlobal := StorySensorKey{0xbdf3e29c, 17, 30}
	privatePrior := old.selectedCore.MissionAuthority[privateGlobal].(missionTimerState)
	privateStop := storySensorCommand{Role: 1, Registry: privateGlobal.Key, Name: "wave_encounter_fallen_blast_transition._respawn_timer", Family: 17, State: missionTimerState{inactiveActivityTimer()}}
	commands := []storySensorCommand{command, tokens, local, privateStop, last}
	done := make(chan error, 1)
	go func() { done <- a.projectStoryCommands(ctx, "rejoin", commands) }()
	failed := nextStoryBatch(t, ctx, old)
	if err := finishStoryBatch(old, failed); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
	if err := waitStartupDelivery(t, ctx, done); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
	failedStart := old.selectedCore.MissionAuthority[localKey].(SequenceSensorState).StartTick
	old.closed.Store(true)
	replacement, replacementReq := admitGeneratedMissionForTest(t, main, "replacement", restorationActivity)
	if replacement.selectedCore.MissionAuthority[key].(ActivityLifetimeState).Phase != prior.Phase {
		t.Fatal("replacement began at final committed authority")
	}
	if player := replacement.selectedCore.MissionAuthority[absent].(missionPlayerState); player.CharacterKey != old.selectedCore.Join.Identity.CharacterKey || len(player.ObjectTokens) != 0 {
		t.Fatal("common admission baseline lost the bound player")
	}
	if !reflect.DeepEqual(replacement.selectedCore.MissionAuthority[unrelated], unrelatedState) {
		t.Fatal("baseline discarded unrelated state")
	}
	if _, exists := replacement.selectedCore.MissionAuthority[localKey]; exists {
		t.Fatal("replacement retained unreceived local command")
	}
	if _, err := replacement.publishSelectedAccountCore(replacementReq); err != nil {
		t.Fatal(err)
	}
	replacement.outbound = make(chan outboundBatch, 1)
	conn := &storyPartialWriteConn{fail: true}
	replacement.conn = conn
	replacement.cryptoReady = true
	replacement.crypto = newSessionCryptoFromPlaintext(sessionPlaintext())
	replacement.towerBubble.sensorSequence += 1000
	go func() { done <- a.projectStoryCommands(ctx, "rejoin", commands) }()
	reset := nextStoryBatch(t, ctx, replacement)
	found := map[StorySensorKey]initialSensorRecord{}
	for _, message := range reset.messages {
		row, err := ParseSelectedAccountResponse(message.payload)
		if err != nil {
			t.Fatal(err)
		}
		if row.RowKind != SASensorAuthUpdate {
			continue
		}
		parsed, err := parseSensorInitializationRecords(row.Body)
		if err != nil {
			t.Fatal(err)
		}
		for _, record := range parsed.Records {
			found[record.Key] = record.initialSensorRecord
		}
	}
	life, err := readActivityLifetimeRecord(found[key])
	if err != nil || life.Phase != prior.Phase || bitAt(found[key].Data, 0) == 0 {
		t.Fatalf("reset did not restore preceding lifetime: %+v %v", life, err)
	}
	player, err := parsePlayerSensorRecord(found[absent])
	if err != nil || !player.Reset || player.Authority == nil || player.Authority.CharacterKey != old.selectedCore.Join.Identity.CharacterKey || len(player.Authority.ObjectTokens) != 0 {
		t.Fatalf("common player baseline lost admission identity: %+v %v", player, err)
	}
	if bitAt(found[localKey].Data, 0) != 1 || bitAt(found[localKey].Data, 1) != 0 {
		t.Fatal("absent local authority was regenerated from final state")
	}
	privateReset, err := readActivityTimerRecord(found[privateGlobal])
	if err != nil || privateReset != privatePrior.ActivityTimerState {
		t.Fatal("replacement lost the admitted private global's preceding authority", privateReset, err)
	}
	if err := finishStoryBatch(replacement, reset); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
	if err := waitStartupDelivery(t, ctx, done); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
	if replacement.selectedCore.StoryRecovery.receipt.written.Load() {
		t.Fatal("failed reset authorized replay")
	}
	conn.fail = false
	go func() { done <- a.projectStoryCommands(ctx, "rejoin", commands) }()
	retryReset := nextStoryBatch(t, ctx, replacement)
	if len(retryReset.messages) != len(reset.messages) {
		t.Fatal("failed reset batch was not retained")
	}
	if err := finishStoryBatch(replacement, retryReset); err != nil {
		t.Fatal(err)
	}
	effect := nextStoryBatch(t, ctx, replacement)
	if len(effect.messages) != 2 {
		t.Fatal("replacement discarded intermediate lifetime stage")
	}
	var phases []ActivityLifetimePhase
	var resumedStart int32
	for _, message := range effect.messages {
		row, err := ParseSelectedAccountResponse(message.payload)
		if err != nil {
			t.Fatal(err)
		}
		parsed, _, publication, _ := admissionStreamForTest(t, row.Body)
		for _, record := range parsed.Records {
			if record.Key == localKey {
				reader := newBubbleReader(record.Data)
				reader.u(2)
				resumedStart = int32(uint32(reader.u(32)) ^ 0x80000000)
				if reader.err != nil || resumedStart != int32(publication-1) || resumedStart <= failedStart {
					t.Fatal("replacement did not rebind unpublished activation to its world sample")
				}
			}
			if record.Key == key {
				life, err := readActivityLifetimeRecord(record.initialSensorRecord)
				if err != nil {
					t.Fatal(err)
				}
				phases = append(phases, life.Phase)
			}
		}
	}
	if !reflect.DeepEqual(phases, []ActivityLifetimePhase{ActivityLifetimePlaying, ActivityLifetimeCountdown}) {
		t.Fatalf("replacement changed intermediate stages: %v", phases)
	}
	if err := finishStoryBatch(replacement, effect); err != nil {
		t.Fatal(err)
	}
	if err := waitStartupDelivery(t, ctx, done); err != nil {
		t.Fatal(err)
	}
	if retained := replacement.selectedCore.MissionAuthority[localKey].(SequenceSensorState); retained.StartTick != resumedStart {
		t.Fatal("replacement retained a preparation timestamp instead of its written activation")
	}
	if replacement.selectedCore.MissionAuthority[key].(ActivityLifetimeState).Phase != ActivityLifetimeCountdown {
		t.Fatal("recovery did not retain final authority")
	}
	if !reflect.DeepEqual(replacement.selectedCore.MissionAuthority[unrelated], unrelatedState) {
		t.Fatal("recovery overwrote unrelated timer")
	}
	if replacement.selectedCore.MissionAuthority[privateGlobal].(missionTimerState).Running {
		t.Fatal("recovery restarted the stopped private global")
	}
}

func TestStoryAuxiliaryRecoveryWaitsForLocalRegistration(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	main := newPeerPublicationSession(t, NewRegistry(), nil, "auxiliary-frozen-recovery")
	_, _ = main.resourceActivity.selectActivity(restorationActivity)
	a := &activityInstance{kind: "restoration", id: "auxiliary-frozen-recovery"}
	main.activity = a
	primary, _ := admitGeneratedMissionForTest(t, main, "primary", restorationActivity)
	if err := primary.attachGeneratedMission(a.kind); err != nil {
		t.Fatal(err)
	}
	current := worldAuthority{Current: &worldReference{bubbleReference: bubbleReference{Ordinal: 56, Index: 56, Hash: 0x2ea8fb98, Kind: 1}}}
	old, _ := admitGeneratedMissionForTest(t, main, "world", restorationActivity)
	if err := old.bindStoryWorld(current); err != nil {
		t.Fatal(err)
	}
	key := StorySensorKey{0xd7f68da0, 4, 52}
	old.selectedCore.MissionAuthority = map[StorySensorKey]missionSensorState{key: ObjectInitialState{Generation: 3, Enabled: false}}
	scene, err := destinationPackageScene("restoration", 56)
	if err != nil {
		t.Fatal(err)
	}
	var name string
	for _, definition := range scene.Sensors {
		candidate, err := definition.sensorKey()
		if err != nil {
			t.Fatal(err)
		}
		if candidate == key {
			name = definition.Name
		}
	}
	if name == "" {
		t.Fatal("fixture object is not authored")
	}
	command := storySensorCommand{Role: 2, Registry: key.Key, Name: name, Family: key.Variant, State: ObjectInitialState{Enabled: true}}
	old.outbound = make(chan outboundBatch, 1)
	old.conn = &storyPartialWriteConn{fail: true}
	old.cryptoReady = true
	old.crypto = newSessionCryptoFromPlaintext(sessionPlaintext())
	done := make(chan error, 1)
	go func() { done <- a.projectStoryCommands(ctx, "aux-retry", []storySensorCommand{command}) }()
	failed := nextStoryBatch(t, ctx, old)
	if err := finishStoryBatch(old, failed); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
	if err := <-done; !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
	old.closed.Store(true)
	replacement, req := admitGeneratedMissionForTest(t, main, "new-world", restorationActivity)
	preload := worldAuthority{Requested: current.Current}
	if err := replacement.bindStoryWorld(preload); err != nil {
		t.Fatal(err)
	}
	replacement.selectedCore.Membership.Slots[0].Authority = &preload
	replacement.outbound = make(chan outboundBatch, 1)
	replacement.conn = &storyPartialWriteConn{}
	replacement.cryptoReady = true
	replacement.crypto = newSessionCryptoFromPlaintext(sessionPlaintext())
	rows, err := replacement.publishSelectedAccountCore(req)
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range rows {
		if row.missionPublication != nil {
			t.Fatal("incomplete preload carries recovery receipt")
		}
		if row.RowKind != SASensorAuthUpdate {
			continue
		}
		parsed, err := parseSensorInitializationRecords(row.Body)
		if err != nil {
			t.Fatal(err)
		}
		for _, record := range parsed.Records {
			if record.Key == key {
				t.Fatal("preload leaked final local authority")
			}
		}
	}
	if err := replacement.writeMessages(selectedAccountResponseBatch(rows)); err != nil {
		t.Fatal(err)
	}
	if err := a.projectStoryCommands(ctx, "aux-retry", []storySensorCommand{command}); !errors.Is(err, errStoryStreamPending) {
		t.Fatal(err)
	}
	if len(replacement.outbound) != 0 || replacement.selectedCore.StoryRecovery.receipt.written.Load() {
		t.Fatal("incomplete preload authorized pending effect")
	}
	replacement.selectedCore.Membership.Slots[0].Authority = &current
	go func() { done <- a.projectStoryCommands(ctx, "aux-retry", []storySensorCommand{command}) }()
	reset := nextStoryBatch(t, ctx, replacement)
	if err := finishStoryBatch(replacement, reset); err != nil {
		t.Fatal(err)
	}
	effect := nextStoryBatch(t, ctx, replacement)
	if err := finishStoryBatch(replacement, effect); err != nil {
		t.Fatal(err)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	state := replacement.selectedCore.MissionAuthority[key].(ObjectInitialState)
	if !state.Enabled || state.Generation != 4 {
		t.Fatal("auxiliary replacement lost or reapplied activation")
	}
}

func (c *storyPartialWriteConn) SetWriteDeadline(time.Time) error { return nil }
