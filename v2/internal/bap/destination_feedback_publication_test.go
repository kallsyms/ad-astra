package bap

import (
	"context"
	"errors"
	"io"
	"os"
	"testing"
	"time"
)

func feedbackRecordKeys(t *testing.T, rows []SelectedAccountResponse) map[StorySensorKey]initialSensorRecord {
	t.Helper()
	records := map[StorySensorKey]initialSensorRecord{}
	for _, row := range rows {
		if row.RowKind != SASensorAuthUpdate {
			t.Fatalf("feedback emitted unrelated row %d", row.RowKind)
		}
		parsed, err := parseSensorInitializationRecords(row.Body)
		if err != nil {
			t.Fatal(err)
		}
		for _, record := range parsed.Records {
			if _, duplicate := records[record.Key]; duplicate {
				t.Fatal("feedback repeated a sensor", record.Key)
			}
			records[record.Key] = record.initialSensorRecord
		}
	}
	return records
}

func TestOrdinaryNativeFeedbackDoesNotRepublishScene(t *testing.T) {
	s, req, _ := startupSession(t, guardianActivity, 42)
	s.towerBubble.current = &bubbleReference{Index: 24}
	body, err := os.ReadFile("testdata/guardian-breach-initial-sense.bin")
	if err != nil {
		t.Fatal(err)
	}
	rows, err := s.destinationCoreSensorFeedback(NewSelectedAccountRequest(req.ServiceToken, SAKind06, body, 0))
	if err != nil || len(rows) != 0 {
		t.Fatal("ordinary native observations republished scene", len(rows), err)
	}
	if len(s.selectedCore.Senses) != 76 {
		t.Fatal("silent feedback lost native observations")
	}
}

func TestStartupFeedbackKeepsTransitionSnapshotAndSilencesUnchangedPlayer(t *testing.T) {
	s, req, _ := startupSession(t, venusIshtarActivity, 42)
	lifetime := StorySensorKey{0x4786c0e0, 16, 3}
	ready := feedbackRecordKeys(t, startupPlayer(t, s, req, 1, true, false))
	if ready[StorySensorKey{0x4786c0e0, 12, 5}].Bits == 0 || ready[lifetime].Bits == 0 || bitAt(ready[lifetime].Data, 0) != 1 {
		t.Fatal("readiness lost full lifetime or admitted player")
	}
	started := feedbackRecordKeys(t, startupPlayer(t, s, req, 2, true, true))
	if started[StorySensorKey{0x4786c0e0, 15, 0}].Bits == 0 || started[lifetime].Bits == 0 || started[s.selectedCore.Startup.ObjectiveKey].Bits == 0 {
		t.Fatal("startup lost lifetime/objective or scoreboard companion")
	}
	if rows := startupPlayer(t, s, req, 3, true, true); len(rows) != 0 {
		t.Fatal("unchanged live player observation republished startup")
	}
}

func TestSatisfiedInitialDemandDrainsNewFeedbackBehindPendingWrite(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	main := newPeerPublicationSession(t, NewRegistry(), nil, "feedback-write")
	_, _ = main.resourceActivity.selectActivity(venusIshtarActivity)
	s, req := admitGeneratedMissionForTest(t, main, "feedback-primary", venusIshtarActivity)
	if _, err := s.publishSelectedAccountCore(req); err != nil {
		t.Fatal(err)
	}
	s.outbound = make(chan outboundBatch, 4)
	s.conn = &storyPartialWriteConn{}
	s.cryptoReady, s.crypto = true, newSessionCryptoFromPlaintext(sessionPlaintext())
	core := s.selectedCore
	core.MissionPublishing = true
	core.DeferredMissionSnapshot = &missionSnapshotDemand{initial: true}
	if rows := startupPlayer(t, s, req, 1, true, false); len(rows) != 0 {
		t.Fatal("feedback bypassed mission publication")
	}
	owner := &storyDeliveryOwner{target: s, core: core, generation: s.resourceJoinGeneration}
	done := make(chan error, 1)
	go func() { done <- (&activityInstance{}).flushStorySnapshots(ctx, owner) }()
	first := nextStoryBatch(t, ctx, s)
	firstRecords := feedbackRecordKeys(t, feedbackBatchRows(t, first))
	lifetime := StorySensorKey{0x4786c0e0, 16, 3}
	life, err := readActivityLifetimeRecord(firstRecords[lifetime])
	if err != nil || firstRecords[StorySensorKey{0x4786c0e0, 12, 5}].Bits == 0 || life.Phase != ActivityLifetimeReady {
		t.Fatal("satisfied initial demand swallowed fresh readiness", err)
	}
	if rows := startupPlayer(t, s, req, 2, true, true); len(rows) != 0 {
		t.Fatal("new feedback bypassed pending snapshot")
	}
	if len(s.outbound) != 0 {
		t.Fatal("second snapshot overtook first receipt")
	}
	if err := finishStoryBatch(s, first); err != nil {
		t.Fatal(err)
	}
	second := nextStoryBatch(t, ctx, s)
	records := feedbackRecordKeys(t, feedbackBatchRows(t, second))
	life, err = readActivityLifetimeRecord(records[lifetime])
	if err != nil || records[StorySensorKey{0x4786c0e0, 15, 0}].Bits == 0 || life.Phase != ActivityLifetimePlaying || records[core.Startup.ObjectiveKey].Bits == 0 {
		t.Fatal("late feedback lost latest lifetime/objective", err)
	}
	s.mu.Lock()
	publishing := core.MissionPublishing
	s.mu.Unlock()
	if !publishing {
		t.Fatal("publication ownership released before second receipt")
	}
	if err := finishStoryBatch(s, second); err != nil {
		t.Fatal(err)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if core.DeferredMissionSnapshot != nil || core.MissionPublishing {
		t.Fatal("successful sparse writes retained demand")
	}
}

func feedbackBatchRows(t *testing.T, batch outboundBatch) []SelectedAccountResponse {
	t.Helper()
	var rows []SelectedAccountResponse
	for _, message := range batch.messages {
		row, err := ParseSelectedAccountResponse(message.payload)
		if err != nil {
			t.Fatal(err)
		}
		row.Context = message.context
		rows = append(rows, row)
	}
	return rows
}

// Native squad sensed schema80800357: optional count+3 and unrelated sparse
// fields, followed by mandatory lifecycle flags. This is a client report, not
// an authority encoder reused to create its own expected answer.
func populationFeedbackRequest(token [8]byte, key StorySensorKey, count uint64, sequence uint32) SelectedAccountRequest {
	var w SchemaBitWriter
	w.WriteUint(0, 10)
	w.WriteBit(true)
	w.WriteUint(uint64(key.Key), 32)
	w.WriteUint(2, 7)
	w.WriteUint(uint64(key.Index+32768), 16)
	w.WriteBit(true)
	for field := 0; field < 6; field++ {
		// Physical PS3 public Venus b9d50318:1:26 reports generation1 at
		// sequence1 (20260728/frame14015); the cohort fixture retains its
		// exact C06. Seed these simulated populations before sparse clears.
		seed := field == 0 && sequence == 1
		w.WriteBit(seed || field == 3)
		if seed {
			w.WriteUint(1, 31)
		}
		if field == 3 {
			w.WriteUint(count, 6)
		}
	}
	w.WriteUint(0, 2)
	w.WriteUint(0, 3)
	w.WriteBit(false)
	w.WriteBit(false)
	w.WriteBit(false)
	w.WriteBit(false)
	w.WriteUint(uint64(sequence), 32)
	w.WriteBit(false)
	return NewSelectedAccountRequest(token, SAKind06, w.Bytes(), 0)
}

func TestPopulationFeedbackPublishesOnlyOwnedChangedKey(t *testing.T) {
	_, s := admittedPublicWorldForTest(t, venusIshtarActivity)
	core := s.selectedCore
	const index = int32(80)
	core.Published = true
	core.Membership.Slots[0].Authority.Current = &worldReference{bubbleReference: bubbleReference{Index: index}}
	if err := s.claimPublicScene(core, index); err != nil {
		t.Fatal(err)
	}
	if _, err := core.destinationSensorSnapshot(index, true); err != nil {
		t.Fatal(err)
	}
	var key StorySensorKey
	for candidate, state := range core.MissionAuthority {
		squad, ok := state.(SquadSensorState)
		if !ok || squad.DesiredMemberCounts == nil {
			continue
		}
		for _, count := range *squad.DesiredMemberCounts {
			if count > 0 {
				key = candidate
				break
			}
		}
		if key.Key != 0 {
			break
		}
	}
	if key.Key == 0 {
		t.Fatal("fixture has no populated squad")
	}
	feedback := func(count uint64, sequence uint32) []SelectedAccountResponse {
		t.Helper()
		rows, err := s.destinationCoreSensorFeedback(populationFeedbackRequest(s.currentServiceToken(), key, count, sequence))
		if err != nil {
			t.Fatal(err)
		}
		return rows
	}
	if rows := feedback(2, 1); len(rows) != 0 {
		t.Fatal("positive observed count republished authority")
	}
	records := feedbackRecordKeys(t, feedback(0, 2))
	if len(records) != 1 || records[key].Bits == 0 || bitAt(records[key].Data, 0) != 0 {
		t.Fatal("population clear omitted changed key or reset unrelated authority")
	}
	for _, count := range feedbackSquadCounts(t, records[key]) {
		if count != 0 {
			t.Fatal("emitted authority did not retain clear")
		}
	}
	if rows := feedback(0, 3); len(rows) != 0 {
		t.Fatal("unchanged cleared population republished authority")
	}
	// Deferred keys cannot cross a scene departure, even while the old scene's
	// lifetime remains retained in the shared world.
	core.Membership.Slots[0].Authority.Current = &worldReference{bubbleReference: bubbleReference{Index: 224}}
	token := s.currentServiceToken()
	s.mu.Lock()
	rows, err := s.destinationFeedbackRowsLocked(token, map[StorySensorKey]int32{key: index}, false)
	s.mu.Unlock()
	if err != nil || len(rows) != 0 {
		t.Fatal("departed scene feedback leaked into successor", err)
	}
}

func feedbackSquadCounts(t *testing.T, record initialSensorRecord) []int16 {
	t.Helper()
	r := newBubbleReader(record.Data)
	r.bit()
	if !r.bit() {
		t.Fatal("missing squad authority")
	}
	fields, err := scanSelectedSchemaState(r, 0x8080071e, -1, 0, true)
	if err != nil || !fields[3].Present {
		t.Fatal("missing emitted squad demand", err)
	}
	var counts []int16
	for _, entry := range fields[3].Children[1].Children {
		counts = append(counts, int16(entry.Value^0x8000))
	}
	if len(counts) == 0 {
		t.Fatal("empty emitted squad demand")
	}
	return counts
}

func TestFailedFeedbackSnapshotRetainsNewDemandAcrossReplacement(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	main, old := admittedPublicWorldForTest(t, venusIshtarActivity)
	const index = int32(80)
	bind := func(s *Session) {
		s.selectedCore.Published = true
		s.selectedCore.Membership.Slots[0].Authority.Current = &worldReference{bubbleReference: bubbleReference{Index: index}}
		if err := s.claimPublicScene(s.selectedCore, index); err != nil {
			t.Fatal(err)
		}
		if _, err := s.selectedCore.destinationSensorSnapshot(index, true); err != nil {
			t.Fatal(err)
		}
		s.outbound = make(chan outboundBatch, 4)
		s.cryptoReady, s.crypto = true, newSessionCryptoFromPlaintext(sessionPlaintext())
		s.conn = &storyPartialWriteConn{}
	}
	bind(old)
	var keys []StorySensorKey
	for key, state := range old.selectedCore.MissionAuthority {
		squad, ok := state.(SquadSensorState)
		if !ok || squad.DesiredMemberCounts == nil {
			continue
		}
		for _, count := range *squad.DesiredMemberCounts {
			if count > 0 {
				keys = append(keys, key)
				break
			}
		}
	}
	if len(keys) < 2 {
		t.Fatal("fixture requires two independent populated squads")
	}
	old.selectedCore.MissionPublishing = true
	report := func(key StorySensorKey, count uint64, seq uint32) {
		t.Helper()
		rows, err := old.destinationCoreSensorFeedback(populationFeedbackRequest(old.currentServiceToken(), key, count, seq))
		if err != nil || len(rows) != 0 {
			t.Fatal("feedback escaped pending owner", err)
		}
	}
	report(keys[0], 2, 1)
	report(keys[0], 0, 2)
	owner := &storyDeliveryOwner{target: old, core: old.selectedCore, generation: old.resourceJoinGeneration}
	a := &activityInstance{storyPending: map[string]*storyDeliveryPlan{"feedback": {owners: map[int]*storyDeliveryOwner{2: owner}}}}
	done := make(chan error, 1)
	go func() { done <- a.flushStorySnapshots(ctx, owner) }()
	first := nextStoryBatch(t, ctx, old)
	report(keys[1], 2, 1)
	report(keys[1], 0, 2)
	if _, changed := owner.snapshotDemand.feedback[keys[1]]; changed {
		t.Fatal("new feedback mutated frozen snapshot demand")
	}
	old.conn.(*storyPartialWriteConn).fail = true
	if err := finishStoryBatch(old, first); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
	if err := <-done; !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
	old.closed.Store(true)
	replacement, _ := admitGeneratedMissionForTest(t, main, "feedback-replacement", venusIshtarActivity)
	bind(replacement)
	// This test enters the shared delivery boundary after the mission-role
	// binder has retained its lifetime seed. It does not exercise that binder.
	replacement.selectedCore.MissionSeed = old.selectedCore.MissionSeed
	if err := a.resumeStoryDelivery(old, replacement, replacement.selectedCore, 2, index); err != nil {
		t.Fatal(err)
	}
	demand := replacement.selectedCore.DeferredMissionSnapshot
	if len(demand.feedback) != 2 {
		t.Fatal("replacement lost frozen or newer demand")
	}
	delete(old.selectedCore.DeferredMissionSnapshot.feedback, keys[1])
	if len(demand.feedback) != 2 {
		t.Fatal("replacement demand aliases retired core")
	}
	go func() {
		if err := replacement.sendStoryBaseline(ctx, owner.recovery); err != nil {
			done <- err
			return
		}
		done <- a.flushStorySnapshots(ctx, owner)
	}()
	baseline := nextStoryBatch(t, ctx, replacement)
	if err := finishStoryBatch(replacement, baseline); err != nil {
		t.Fatal(err)
	}
	changed := nextStoryBatch(t, ctx, replacement)
	records := feedbackRecordKeys(t, feedbackBatchRows(t, changed))
	if len(records) != 2 {
		t.Fatal("replacement published unrelated scene instead of retained demand")
	}
	for _, key := range keys[:2] {
		for _, count := range feedbackSquadCounts(t, records[key]) {
			if count != 0 {
				t.Fatal("replacement resurrected cleared demand")
			}
		}
	}
	if err := finishStoryBatch(replacement, changed); err != nil {
		t.Fatal(err)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if replacement.selectedCore.MissionPublishing || replacement.selectedCore.DeferredMissionSnapshot != nil {
		t.Fatal("replacement failed to retire delivered demand")
	}
}
