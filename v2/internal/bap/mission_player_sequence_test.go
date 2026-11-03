package bap

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"
)

func capturedMissionPlayerSequenceRows(t *testing.T) []StorySenseRecord {
	t.Helper()
	data, err := os.ReadFile("testdata/mission-player-scripted-load-sequences.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		OldCurrent    int32 `json:"old_current"`
		TargetCurrent int32 `json:"target_current"`
		Rows          []struct {
			Hex    string `json:"inner_hex"`
			SHA256 string `json:"inner_sha256"`
			Bytes  int    `json:"inner_bytes"`
		}
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	if fixture.OldCurrent != 152 || fixture.TargetCurrent != 144 || len(fixture.Rows) != 5 {
		t.Fatal("captured wrong-destination sequence witness changed scope")
	}
	var records []StorySenseRecord
	for i, row := range fixture.Rows {
		body, err := hex.DecodeString(row.Hex)
		if err != nil || row.Bytes != 43 || len(body) != row.Bytes || fmt.Sprintf("%x", sha256.Sum256(body)) != row.SHA256 {
			t.Fatal("complete captured C06 changed", i, err)
		}
		update, err := DecodeStorySense(body)
		if err != nil || len(update.Records) != 1 {
			t.Fatal("complete captured F12 refused", i, err)
		}
		record := update.Records[0]
		ordinal, sequence := int32(18), uint32(i)
		if i == 0 {
			ordinal, sequence = 19, 4
		}
		if record.Sensor != (StorySensorKey{0x4786c0e0, 12, 5}) || record.Sequence != sequence ||
			record.PlayerState == nil || record.PlayerState.Core.ContentOrdinal != ordinal ||
			!record.PlayerState.Core.Ready() || !record.PlayerState.Core.Started() {
			t.Fatal("native old4/new1..4 witness changed", i, record)
		}
		records = append(records, record)
	}
	return records
}

func missionSequenceAuthenticatedSession(t *testing.T) (*Session, *activityInstance, SelectedAccountRequest) {
	t.Helper()
	main := newPeerPublicationSession(t, NewRegistry(), nil, t.Name())
	main.outbound = make(chan outboundBatch, 8)
	startTriggerAdmissionWriter(t, main)
	if _, err := main.resourceActivity.selectActivity(regicideSelection); err != nil {
		t.Fatal(err)
	}
	if err := main.selectMissionInstance(t.Context(), true, 1, regicideSelection); err != nil {
		t.Fatal(err)
	}
	primary, join := admitTriggerReporter(t, main, "portal-domain-primary", 270)
	runTriggerAdmissionRequest(t, primary, NewSelectedAccountRequest(primary.serviceToken, SASendClientHeartbeat, []byte{0}, 0))
	missionSequenceCurrent(t, primary, 8)
	key := primary.selectedCore.primaryPlayerSensorKey()
	runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, join, key, 1, 1, true, false))
	runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, join, key, 1, 2, true, true))
	if !primary.selectedCore.Story.Started {
		t.Fatal("normal leased C03/Current/Ready-only/Started did not admit")
	}
	missionSequenceCurrent(t, primary, 152)
	return primary, main.missionInstance(), join
}

func missionSequenceCurrent(t *testing.T, s *Session, index int32) {
	t.Helper()
	var writer SchemaBitWriter
	writer.WriteBit(true)
	writeWorldDelta(&writer, worldAuthority{Current: &worldReference{bubbleReference: bubbleReference{
		Ordinal: index, Index: index, Hash: EmptyDefinitionHash, Kind: 1}}})
	runTriggerAdmissionRequest(t, s, NewSelectedAccountRequest(s.serviceToken, SAClientAuthoritativeDataUpdate, writer.Bytes(), 0))
}

func missionSequenceFeedback(t *testing.T, s *Session, body []byte) {
	t.Helper()
	request := NewSelectedAccountRequest(s.serviceToken, SAKind06, body, 0)
	if _, err := s.destinationCoreSensorFeedback(request); err != nil {
		t.Fatal(err)
	}
}

func TestMissionPlayerScriptedLoadCapturedOldFourThenNewOneThroughFour(t *testing.T) {
	records := capturedMissionPlayerSequenceRows(t)
	primary, activity, join := missionSequenceAuthenticatedSession(t)
	key := primary.selectedCore.primaryPlayerSensorKey()
	old := startupPlayerSensorRequest(t, join, key, 19, 4, true, true)
	runTriggerAdmissionRequest(t, primary, old)
	if activity.game.Snapshot().State["scene"] != "mausoleum" {
		t.Fatal("actual source F12 did not reconcile the normal Mausoleum scene")
	}
	core := primary.selectedCore
	unrelated := StorySensorKey{0x7e4b6b19, 1, 10}
	core.Senses[unrelated] = StorySenseRecord{Sensor: unrelated, Sequence: 90}
	if core.Senses[key].Sequence != records[0].Sequence {
		t.Fatal("source manager highwater was not established")
	}
	// The historical native destination was wrong. This test uses that exact
	// 19->18 wire witness solely to exercise the shared manager handoff.
	if err := activity.projectMissionLoad(t.Context(), "captured-portal", WorldLoadReference{Index: 144, Hash: EmptyDefinitionHash}); err != nil {
		t.Fatal(err)
	}
	if core.Senses[key].Sequence != 4 || primary.towerBubble.current.Index != 152 {
		t.Fatal("whole load delivery fabricated native Current or reset early")
	}
	missionSequenceCurrent(t, primary, 144)
	if _, present := core.Senses[key]; present {
		t.Fatal("matching native Current retained predecessor readiness")
	}
	if core.Senses[unrelated].Sequence != 90 {
		t.Fatal("player-manager handoff reset an unrelated sensor highwater")
	}
	data, err := os.ReadFile("testdata/mission-player-scripted-load-sequences.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Rows []struct {
			Hex string `json:"inner_hex"`
		}
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	for i := 1; i < len(records); i++ {
		body, _ := hex.DecodeString(fixture.Rows[i].Hex)
		runTriggerAdmissionRequest(t, primary, NewSelectedAccountRequest(primary.serviceToken, SAKind06, body, 0))
		if activity.game.Snapshot().State["scene"] != "transept" {
			t.Fatal("actual target F12 left persisted scene behind after the portal", activity.game.Snapshot().State)
		}
		if !reflect.DeepEqual(core.Senses[key], records[i]) {
			t.Fatal("real fresh target F12 was rejected behind the old highwater", i)
		}
	}
	last := core.Senses[key]
	missionSequenceCurrent(t, primary, 144)
	missionSequenceFeedback(t, primary, old.Body)
	if !reflect.DeepEqual(core.Senses[key], last) {
		t.Fatal("duplicate Current or stale source report changed target readiness")
	}
	if err := activity.projectMissionLoad(t.Context(), "captured-portal", WorldLoadReference{Index: 144, Hash: EmptyDefinitionHash}); err != nil || !reflect.DeepEqual(core.Senses[key], last) {
		t.Fatal("duplicate delivered command rewound the target domain", err)
	}
	if err := activity.projectMissionLoad(t.Context(), "same-current", WorldLoadReference{Index: 144, Hash: EmptyDefinitionHash}); err != nil {
		t.Fatal(err)
	}
	missionSequenceCurrent(t, primary, 144)
	if !reflect.DeepEqual(core.Senses[key], last) || core.missionPlayerSequence.pending != nil {
		t.Fatal("same-current load publication created another reset domain")
	}
}

func TestMissionPlayerScriptedLoadRetainsFreshReadyBeforeCurrentWithoutEffects(t *testing.T) {
	primary, activity, join := missionSequenceAuthenticatedSession(t)
	core, key := primary.selectedCore, primary.selectedCore.primaryPlayerSensorKey()
	missionSequenceFeedback(t, primary, startupPlayerSensorRequest(t, join, key, 19, 40, true, true).Body)
	if err := activity.projectMissionLoad(t.Context(), "zero-portal", WorldLoadReference{Index: 0, Hash: EmptyDefinitionHash}); err != nil {
		t.Fatal(err)
	}
	ready := startupPlayerSensorRequest(t, join, key, 0, 1, true, false)
	missionSequenceFeedback(t, primary, ready.Body)
	if core.Senses[key].Sequence != 40 || core.Senses[key].PlayerState.Core.ContentOrdinal != 19 ||
		primary.towerBubble.current.Index != 152 || core.missionPlayerSequence.pending.candidate == nil {
		t.Fatal("pre-Current target report overwrote source readiness or was lost")
	}
	missionSequenceCurrent(t, primary, 0)
	observation := core.Senses[key]
	if observation.Sequence != 1 || !observation.PlayerState.Core.Ready() || observation.PlayerState.Core.Started() {
		t.Fatal("handoff lost actual Ready-only or invented Started")
	}
	missionSequenceFeedback(t, primary, startupPlayerSensorRequest(t, join, key, 0, 2, true, true).Body)
	if !core.Senses[key].PlayerState.Core.Started() || core.Senses[key].Sequence != 2 {
		t.Fatal("target manager did not retain its own fresh Started")
	}
	// Ordinary preload after the portal stays in the established sequence
	// domain; it must not reset merely because an ordinal changes.
	var writer SchemaBitWriter
	writer.WriteBit(true)
	writeWorldDelta(&writer, worldAuthority{Requested: &worldReference{bubbleReference: bubbleReference{Ordinal: 136, Index: 136, Hash: EmptyDefinitionHash, Kind: 1}}})
	runTriggerAdmissionRequest(t, primary, NewSelectedAccountRequest(primary.serviceToken, SAClientAuthoritativeDataUpdate, writer.Bytes(), 0))
	missionSequenceFeedback(t, primary, startupPlayerSensorRequest(t, join, key, 17, 3, true, true).Body)
	missionSequenceCurrent(t, primary, 136)
	if core.Senses[key].Sequence != 3 || core.Senses[key].PlayerState.Core.ContentOrdinal != 17 {
		t.Fatal("ordinary Ready-before-Current was reset by a portal receipt")
	}
	// The next genuine portal must reset independently, including after a
	// seamless public room used a higher sequence in the intervening domain.
	if err := activity.projectMissionLoad(t.Context(), "second-portal", WorldLoadReference{Index: 128, Hash: EmptyDefinitionHash}); err != nil {
		t.Fatal(err)
	}
	missionSequenceCurrent(t, primary, 128)
	missionSequenceFeedback(t, primary, startupPlayerSensorRequest(t, join, key, 16, 1, true, false).Body)
	if core.Senses[key].Sequence != 1 || core.Senses[key].PlayerState.Core.ContentOrdinal != 16 || core.Senses[key].PlayerState.Core.Started() {
		t.Fatal("later portal retained another manager's Started/highwater")
	}
}

func TestMissionPlayerScriptedLoadPartialWriteDoesNotResetAndRetryIsIdentical(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	main := newPeerPublicationSession(t, NewRegistry(), nil, t.Name())
	if _, err := main.resourceActivity.selectActivity(regicideSelection); err != nil {
		t.Fatal(err)
	}
	activity := &activityInstance{kind: "regicide", id: t.Name(), storyApplied: map[string]bool{}}
	main.activity = activity
	primary, join := admitGeneratedMissionForTest(t, main, "primary", regicideSelection)
	if err := primary.attachGeneratedMission(activity.kind); err != nil {
		t.Fatal(err)
	}
	if _, err := primary.publishSelectedAccountCore(join); err != nil {
		t.Fatal(err)
	}
	core, key := primary.selectedCore, primary.selectedCore.primaryPlayerSensorKey()
	primary.towerBubble.current = &bubbleReference{Index: 152, Hash: EmptyDefinitionHash}
	missionSequenceFeedback(t, primary, startupPlayerSensorRequest(t, join, key, 19, 40, true, true).Body)
	primary.conn, primary.cryptoReady, primary.crypto = &storyPartialWriteConn{fail: true}, true, newSessionCryptoFromPlaintext(sessionPlaintext())
	primary.outbound = make(chan outboundBatch, 1)
	target := WorldLoadReference{Index: 0, Hash: EmptyDefinitionHash}
	done := make(chan error, 1)
	go func() { done <- activity.projectMissionLoad(ctx, "failed-portal", target) }()
	failed := nextStoryBatch(t, ctx, primary)
	first := feedbackBatchRows(t, failed)
	if len(first) != 2 || first[0].RowKind != SAGlobalActivityState || first[1].RowKind != SAReplicateMembership {
		t.Fatal("portal reset was not bound to the whole global/membership pair")
	}
	if err := finishStoryBatch(primary, failed); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
	if err := waitStartupDelivery(t, ctx, done); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
	load := core.missionPlayerSequence.pending
	if load.receipt.written.Load() || activity.storyApplied["mission-load/failed-portal"] {
		t.Fatal("partial write obtained receipt authority")
	}
	missionSequenceFeedback(t, primary, startupPlayerSensorRequest(t, join, key, 0, 1, true, true).Body)
	if load.candidate != nil || core.Senses[key].Sequence != 40 {
		t.Fatal("unwritten target retained a candidate or reset source highwater")
	}
	core.observeMissionPlayerSequenceCurrent(primary, 0)
	if core.Senses[key].Sequence != 40 || core.missionPlayerSequence.pending != load {
		t.Fatal("an unwritten Current reset the player sequence")
	}
	primary.conn = &storyPartialWriteConn{}
	go func() { done <- activity.projectMissionLoad(ctx, "failed-portal", target) }()
	retry := nextStoryBatch(t, ctx, primary)
	rows := feedbackBatchRows(t, retry)
	if len(rows) != len(first) {
		t.Fatal("retry changed the frozen publication width")
	}
	for i := range first {
		if !bytes.Equal(first[i].Body, rows[i].Body) || first[i].Context != rows[i].Context {
			t.Fatal("retry regenerated the load transaction")
		}
	}
	if err := finishStoryBatch(primary, retry); err != nil {
		t.Fatal(err)
	}
	if err := waitStartupDelivery(t, ctx, done); err != nil {
		t.Fatal(err)
	}
	if !load.receipt.written.Load() || core.Senses[key].Sequence != 40 || load.candidate != nil {
		t.Fatal("receipt success borrowed an earlier unqualified target report")
	}
	// A duplicate Current cannot acquire reset eligibility from the later
	// receipt; the earlier rejected report is not reinterpreted.
	core.observeMissionPlayerSequenceCurrent(primary, 0)
	if core.Senses[key].Sequence != 40 {
		t.Fatal("duplicate Current acquired eligibility from a later receipt")
	}
}

func TestMissionPlayerScriptedLoadScopeAndOrdinalRejectionsCannotPoison(t *testing.T) {
	for _, test := range []struct {
		name   string
		change func(*Session, *selectedAccountCore, *missionPublicationReceipt)
	}{
		{"replacement-core", func(s *Session, _ *selectedAccountCore, _ *missionPublicationReceipt) {
			s.selectedCore = &selectedAccountCore{}
		}},
		{"replacement-generation", func(s *Session, _ *selectedAccountCore, _ *missionPublicationReceipt) { s.resourceJoinGeneration++ }},
		{"foreign-account", func(_ *Session, c *selectedAccountCore, _ *missionPublicationReceipt) { c.Join.Identity.AccountKey++ }},
		{"foreign-character", func(_ *Session, c *selectedAccountCore, _ *missionPublicationReceipt) { c.Join.Identity.CharacterKey++ }},
		{"foreign-connection", func(_ *Session, c *selectedAccountCore, _ *missionPublicationReceipt) {
			c.Join.Identity.ConnectionIdentity++
		}},
		{"foreign-service", func(_ *Session, c *selectedAccountCore, _ *missionPublicationReceipt) { c.Join.ServiceToken++ }},
		{"foreign-catalog", func(_ *Session, c *selectedAccountCore, _ *missionPublicationReceipt) { c.Catalog = "sunless-cell" }},
		{"foreign-selection", func(_ *Session, c *selectedAccountCore, _ *missionPublicationReceipt) { c.Selection = towerActivity }},
		{"foreign-role", func(_ *Session, c *selectedAccountCore, _ *missionPublicationReceipt) {
			c.Role = SelectedAccountCurrentWorldStream
		}},
		{"retired-publication", func(_ *Session, _ *selectedAccountCore, r *missionPublicationReceipt) { r.retired.Store(true) }},
		{"withdrawn-peer", func(_ *Session, c *selectedAccountCore, _ *missionPublicationReceipt) { c.PeerWithdrawn = true }},
	} {
		t.Run(test.name, func(t *testing.T) {
			records := capturedMissionPlayerSequenceRows(t)
			core := &selectedAccountCore{Catalog: "regicide", Selection: regicideSelection, Role: SelectedAccountPrimaryStream,
				Join:   SelectedAccountJoin{Identity: SelectedAccountJoinIdentity{AccountKey: 1, CharacterKey: 2, ConnectionIdentity: 3}, ServiceToken: 4},
				Senses: map[StorySensorKey]StorySenseRecord{records[0].Sensor: records[0]}}
			s := &Session{selectedCore: core, resourceJoinGeneration: 7}
			s.towerBubble.current = &bubbleReference{Index: 152}
			receipt := &missionPublicationReceipt{core: core, generation: 7}
			target := WorldLoadReference{Index: 144, Hash: EmptyDefinitionHash}
			core.Load.GoalPhase, core.Load.Goal = 2, target
			core.Globals.ReferenceIndex, core.Globals.ReferenceHash = target.Index, target.Hash
			core.prepareMissionPlayerSequenceLoad(s, receipt, target)
			receipt.written.Store(true)
			test.change(s, core, receipt)
			if core.admitSenseSequence(records[1]) || core.missionPlayerSequence.pending.candidate != nil {
				t.Fatal("rejected producer retained a target candidate")
			}
			core.observeMissionPlayerSequenceCurrent(s, 144)
			if !reflect.DeepEqual(core.Senses[records[0].Sensor], records[0]) {
				t.Fatal("foreign/retired context reset source readiness")
			}
		})
	}
	primary, activity, join := missionSequenceAuthenticatedSession(t)
	core, key := primary.selectedCore, primary.selectedCore.primaryPlayerSensorKey()
	missionSequenceFeedback(t, primary, startupPlayerSensorRequest(t, join, key, 19, 4, true, true).Body)
	// Even a matching ordinal retained before this load is not a fresh target
	// candidate. The load preparation must not reconstruct one from Senses.
	oldSource := core.Senses[key]
	priorTarget := *oldSource.PlayerState
	priorTarget.Core.ContentOrdinal = 0
	core.Senses[key] = StorySenseRecord{Sensor: key, Sequence: 900, PlayerState: &priorTarget}
	if err := activity.projectMissionLoad(t.Context(), "scope-portal", WorldLoadReference{Index: 0, Hash: EmptyDefinitionHash}); err != nil {
		t.Fatal(err)
	}
	if core.missionPlayerSequence.pending.candidate != nil {
		t.Fatal("scripted load reconstructed a target candidate from inherited Senses")
	}
	core.Senses[key] = oldSource
	future := startupPlayerSensorRequest(t, join, key, 16, 999, true, true)
	missionSequenceFeedback(t, primary, future.Body)
	if core.Senses[key].Sequence != 4 || core.missionPlayerSequence.pending.candidate != nil {
		t.Fatal("unrequested future ordinal poisoned source or pending target")
	}
	// The normal request gate rejects foreign service tokens and player slots
	// before this bounded domain can retain either observation.
	wrongService := startupPlayerSensorRequest(t, join, key, 0, 999, true, true)
	wrongService.ServiceToken[0] ^= 1
	if _, err := primary.destinationCoreSensorFeedback(wrongService); err == nil {
		t.Fatal("foreign service reached the candidate collector")
	}
	wrongPlayer := startupPlayerSensorRequest(t, join, StorySensorKey{key.Key, 12, key.Index + 1}, 0, 999, true, true)
	if _, err := primary.destinationCoreSensorFeedback(wrongPlayer); err == nil || core.missionPlayerSequence.pending.candidate != nil {
		t.Fatal("foreign player consumed target candidate scope")
	}
	missionSequenceCurrent(t, primary, 0)
	missionSequenceFeedback(t, primary, startupPlayerSensorRequest(t, join, key, 0, 1, true, false).Body)
	missionSequenceFeedback(t, primary, future.Body)
	missionSequenceFeedback(t, primary, startupPlayerSensorRequest(t, join, key, 19, 999, true, true).Body)
	if core.Senses[key].Sequence != 1 || core.Senses[key].PlayerState.Core.Started() {
		t.Fatal("stale/future reports raised target highwater or supplied Started")
	}
	missionSequenceFeedback(t, primary, startupPlayerSensorRequest(t, join, key, 0, 2, true, true).Body)
	if core.Senses[key].Sequence != 2 || !core.Senses[key].PlayerState.Core.Started() {
		t.Fatal("rejected high sequence poisoned the later valid Started")
	}
	core.observeMissionPlayerSequenceCurrent(primary, -1)
	if core.missionPlayerSequence.pending != nil || core.missionPlayerSequence.active != nil || core.admitSenseSequence(core.Senses[key]) {
		t.Fatal("withdrawal/reentry borrowed old manager proof")
	}
}

type capturedTransientPlayerRow struct {
	Frame  int    `json:"frame_index"`
	Hex    string `json:"inner_hex"`
	SHA256 string `json:"inner_sha256"`
	Bytes  int    `json:"inner_bytes"`
}

type capturedTransientReference struct {
	Ordinal int32  `json:"ordinal"`
	Index   int32  `json:"index"`
	Hash    string `json:"hash"`
	Kind    int8   `json:"kind"`
	Mode    int8   `json:"mode"`
}

type capturedTransientAuthority struct {
	Frame      int                         `json:"frame"`
	Current    *capturedTransientReference `json:"current"`
	Requested  *capturedTransientReference `json:"requested"`
	State      *int8                       `json:"state"`
	Flags      *byte                       `json:"flags"`
	OtherFlags *byte                       `json:"other_flags"`
	Goal       *struct {
		Phase   int8   `json:"phase"`
		Unknown byte   `json:"unknown"`
		Index   int32  `json:"index"`
		Hash    string `json:"hash"`
		Tick    int32  `json:"tick"`
	} `json:"goal"`
	Complete bool `json:"full_consumption"`
}

func transientPlayerBody(t *testing.T, row capturedTransientPlayerRow) []byte {
	t.Helper()
	body, err := hex.DecodeString(row.Hex)
	if err != nil || len(body) != row.Bytes || fmt.Sprintf("%x", sha256.Sum256(body)) != row.SHA256 {
		t.Fatal("complete transient-load C06 changed", row.Frame, err)
	}
	return body
}

func transientAuthorityUpdate(t *testing.T, s *Session, row capturedTransientAuthority) {
	t.Helper()
	if !row.Complete {
		t.Fatal("authority summary was not fully decoded", row.Frame)
	}
	hash := func(text string) uint32 {
		value, err := strconv.ParseUint(text, 16, 32)
		if err != nil {
			t.Fatal(err)
		}
		return uint32(value)
	}
	reference := func(value *capturedTransientReference) *worldReference {
		if value == nil {
			return nil
		}
		return &worldReference{bubbleReference: bubbleReference{
			Ordinal: value.Ordinal, Index: value.Index, Hash: hash(value.Hash), Kind: value.Kind, Mode: value.Mode,
		}}
	}
	authority := worldAuthority{Current: reference(row.Current), Requested: reference(row.Requested),
		State: row.State, Flags: row.Flags, OtherFlags: row.OtherFlags}
	if row.Goal != nil {
		authority.SliceTransitionState = (WorldSliceTransitionState{
			Phase: row.Goal.Phase, StartTick: row.Goal.Tick,
			Reference: WorldLoadReference{Unknown00: row.Goal.Unknown, Index: row.Goal.Index, Hash: hash(row.Goal.Hash)},
		}).Marshal()
	}
	var writer SchemaBitWriter
	writer.WriteBit(true)
	writeWorldDelta(&writer, authority)
	runTriggerAdmissionRequest(t, s, NewSelectedAccountRequest(s.serviceToken, SAClientAuthoritativeDataUpdate, writer.Bytes(), 0))
	if row.Goal != nil && (row.Goal.Phase == 3 || row.Goal.Phase == 0) {
		// Native membership7465 committed Goal3 before the first target F12;
		// membership7478 committed Goal0 before the next State0. The handler
		// only schedules these writes. Finish that actual coordinator boundary
		// rather than compressing the captured half-second write into zero time.
		if err := s.flushSelectedAccountPublication(t.Context(), s.selectedCore); err != nil {
			t.Fatal("captured load acknowledgement publication", row.Frame, err)
		}
	}
}

func TestMissionPlayerScriptedLoadCapturedTransientWithdrawalReconcilesScene(t *testing.T) {
	data, err := os.ReadFile("testdata/mission-player-transient-withdrawal.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		SourceCurrent  int32                        `json:"source_current"`
		TargetCurrent  int32                        `json:"target_current"`
		SourceSequence uint32                       `json:"source_player_sequence"`
		OldPlayer      capturedTransientPlayerRow   `json:"old_player"`
		Players        []capturedTransientPlayerRow `json:"players"`
		Authority      []capturedTransientAuthority `json:"authority"`
		Handshake      []struct {
			capturedTransientPlayerRow
			Kind uint32 `json:"kind"`
		} `json:"entity_handshake"`
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	if fixture.SourceCurrent != 136 || fixture.TargetCurrent != 128 || fixture.SourceSequence != 111 ||
		len(fixture.Players) != 3 || len(fixture.Authority) != 7 || len(fixture.Handshake) != 2 {
		t.Fatal("captured Asylum-to-Trenchway withdrawal changed scope")
	}
	for _, resumed := range []bool{false, true} {
		t.Run(fmt.Sprintf("resumed-%t", resumed), func(t *testing.T) {
			primary, activity, _ := missionSequenceAuthenticatedSession(t)
			missionSequenceCurrent(t, primary, fixture.SourceCurrent)
			core, key := primary.selectedCore, primary.selectedCore.primaryPlayerSensorKey()
			// Exercise the same load completion guard used by a resumed mission,
			// without seeding scene, phase, actor observations or counters.
			core.ResumedMission = resumed
			runTriggerAdmissionRequest(t, primary, NewSelectedAccountRequest(primary.serviceToken, SAKind06,
				transientPlayerBody(t, fixture.OldPlayer), 0))
			if core.Senses[key].Sequence != fixture.SourceSequence || activity.game.Snapshot().State["scene"] != "asylum" {
				t.Fatal("actual source manager was not admitted")
			}
			old := core.Senses[key]
			unrelated := StorySensorKey{0x7e4b6b19, 1, 10}
			core.Senses[unrelated] = StorySenseRecord{Sensor: unrelated, Sequence: 90}
			if err := activity.projectMissionLoad(t.Context(), "captured-transient-portal",
				WorldLoadReference{Unknown00: 2, Index: 128, Hash: EmptyDefinitionHash}); err != nil {
				t.Fatal(err)
			}
			// Actual requested/Goal2 precedes the temporary Current-1. The
			// complete publication is not itself native readiness or scene credit.
			transientAuthorityUpdate(t, primary, fixture.Authority[0])
			abdication, purge := fixture.Handshake[0], fixture.Handshake[1]
			if abdication.Frame != 7434 || abdication.Kind != 0x20 || purge.Frame != 7447 || purge.Kind != 0x1a {
				t.Fatal("native source abdication/purge order changed")
			}
			mask, err := parseEntityAuthorityMask(transientPlayerBody(t, abdication.capturedTransientPlayerRow), false)
			if err != nil || mask.SourceMapSlot != 17 {
				t.Fatal("source Asylum entity abdication refused", err)
			}
			runTriggerAdmissionRequest(t, primary, NewSelectedAccountRequest(primary.serviceToken, SelectedAccountKind(abdication.Kind),
				transientPlayerBody(t, abdication.capturedTransientPlayerRow), 0))
			transientAuthorityUpdate(t, primary, fixture.Authority[1])
			transientAuthorityUpdate(t, primary, fixture.Authority[2])
			if _, err := parseEntityAuthorityPurge(transientPlayerBody(t, purge.capturedTransientPlayerRow)); err != nil {
				t.Fatal("complete source entity purge refused", err)
			}
			runTriggerAdmissionRequest(t, primary, NewSelectedAccountRequest(primary.serviceToken, SelectedAccountKind(purge.Kind),
				transientPlayerBody(t, purge.capturedTransientPlayerRow), 0))
			transientAuthorityUpdate(t, primary, fixture.Authority[3])
			if core.missionPlayerSequence.pending == nil || core.missionPlayerSequence.current != -1 ||
				!reflect.DeepEqual(core.Senses[key], old) || activity.game.Snapshot().State["scene"] != "asylum" {
				t.Fatal("temporary load withdrawal lost its receipt or fabricated target readiness")
			}
			transientAuthorityUpdate(t, primary, fixture.Authority[4])
			if _, present := core.Senses[key]; present || core.missionPlayerSequence.active == nil {
				t.Fatal("actual target Current did not create a fresh manager domain")
			}
			for i, row := range fixture.Players {
				body := transientPlayerBody(t, row)
				update, err := DecodeStorySense(body)
				if err != nil || len(update.Records) == 0 {
					t.Fatal("whole captured target batch refused", row.Frame, err)
				}
				player := update.Records[0]
				if player.Sensor != key || player.Sequence != uint32(i+1) || player.PlayerState == nil ||
					player.PlayerState.Core.ContentOrdinal != 16 || !player.PlayerState.Core.Ready() || !player.PlayerState.Core.Started() {
					t.Fatal("captured target manager witness changed", row.Frame)
				}
				runTriggerAdmissionRequest(t, primary, NewSelectedAccountRequest(primary.serviceToken, SAKind06, body, 0))
				if !reflect.DeepEqual(core.Senses[key], player) {
					t.Fatal("fresh target sequence was rejected behind the old manager", row.Frame)
				}
			}
			for _, row := range fixture.Authority[5:] {
				transientAuthorityUpdate(t, primary, row)
			}
			if core.Load.GoalPhase != 0 || activity.game.Snapshot().State["scene"] != "trenchway" || core.Senses[unrelated].Sequence != 90 {
				t.Fatal("completed native load did not reconcile the persisted scene, or changed unrelated highwater")
			}
			last := core.Senses[key]
			missionSequenceCurrent(t, primary, 128)
			// The old whole batch also contains Asylum controllers. Its normal
			// source-resource admission must reject the entire batch in Trenchway.
			stale := NewSelectedAccountRequest(primary.serviceToken, SAKind06, transientPlayerBody(t, fixture.OldPlayer), 0)
			if err := primary.handleGeneratedStory(t.Context(), stale); err == nil || !strings.Contains(err.Error(), "outside current authored resource scope") {
				t.Fatal("stale source batch did not retain its normal scope refusal", err)
			}
			missionSequenceFeedback(t, primary, transientPlayerBody(t, fixture.Players[0]))
			if !reflect.DeepEqual(core.Senses[key], last) {
				t.Fatal("duplicate Current or stale/source sequence rewound the target")
			}
		})
	}
}

func TestMissionPlayerTransientWithdrawalRequiresSameWrittenLoad(t *testing.T) {
	for _, test := range []struct {
		name   string
		change func(*Session, *selectedAccountCore, *missionPlayerSequenceLoad)
	}{
		{"unwritten", func(_ *Session, _ *selectedAccountCore, load *missionPlayerSequenceLoad) {
			load.receipt.written.Store(false)
		}},
		{"retired", func(_ *Session, _ *selectedAccountCore, load *missionPlayerSequenceLoad) {
			load.receipt.retired.Store(true)
		}},
		{"canceled-goal", func(_ *Session, core *selectedAccountCore, _ *missionPlayerSequenceLoad) { core.Load.GoalPhase = 0 }},
		{"different-goal", func(_ *Session, core *selectedAccountCore, _ *missionPlayerSequenceLoad) { core.Load.Goal.Index = 104 }},
		{"different-goal-hash", func(_ *Session, core *selectedAccountCore, _ *missionPlayerSequenceLoad) { core.Load.Goal.Hash++ }},
		{"different-load-token", func(_ *Session, core *selectedAccountCore, _ *missionPlayerSequenceLoad) { core.Load.Goal.Unknown00++ }},
		{"different-reference-index", func(_ *Session, core *selectedAccountCore, _ *missionPlayerSequenceLoad) {
			core.Globals.ReferenceIndex = 104
		}},
		{"different-reference-hash", func(_ *Session, core *selectedAccountCore, _ *missionPlayerSequenceLoad) {
			core.Globals.ReferenceHash++
		}},
		{"different-request", func(_ *Session, core *selectedAccountCore, _ *missionPlayerSequenceLoad) {
			core.missionPlayerSequence.requested = 104
		}},
		{"actual-leave", func(_ *Session, core *selectedAccountCore, _ *missionPlayerSequenceLoad) { core.PeerWithdrawn = true }},
		{"replacement-generation", func(s *Session, _ *selectedAccountCore, _ *missionPlayerSequenceLoad) { s.resourceJoinGeneration++ }},
		{"replacement-core", func(s *Session, _ *selectedAccountCore, _ *missionPlayerSequenceLoad) {
			s.selectedCore = &selectedAccountCore{}
		}},
		{"foreign-service", func(_ *Session, core *selectedAccountCore, _ *missionPlayerSequenceLoad) { core.Join.ServiceToken++ }},
		{"foreign-character", func(_ *Session, core *selectedAccountCore, _ *missionPlayerSequenceLoad) {
			core.Join.Identity.CharacterKey++
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			primary, activity, join := missionSequenceAuthenticatedSession(t)
			core, key := primary.selectedCore, primary.selectedCore.primaryPlayerSensorKey()
			missionSequenceFeedback(t, primary, startupPlayerSensorRequest(t, join, key, 19, 40, true, true).Body)
			old := core.Senses[key]
			if err := activity.projectMissionLoad(t.Context(), "guarded-withdrawal", WorldLoadReference{Unknown00: 2, Index: 128, Hash: EmptyDefinitionHash}); err != nil {
				t.Fatal(err)
			}
			core.observeMissionPlayerSequenceRequested(primary, 128)
			load := core.missionPlayerSequence.pending
			test.change(primary, core, load)
			core.observeMissionPlayerSequenceCurrent(primary, -1)
			if core.missionPlayerSequence.pending != nil || core.missionPlayerSequence.active != nil {
				t.Fatal("unqualified withdrawal retained a load receipt")
			}
			core.observeMissionPlayerSequenceCurrent(primary, 128)
			if !reflect.DeepEqual(core.Senses[key], old) {
				t.Fatal("interrupted/foreign load reset an old manager")
			}
		})
	}
	primary, activity, join := missionSequenceAuthenticatedSession(t)
	core, key := primary.selectedCore, primary.selectedCore.primaryPlayerSensorKey()
	missionSequenceFeedback(t, primary, startupPlayerSensorRequest(t, join, key, 19, 40, true, true).Body)
	old := core.Senses[key]
	if err := activity.projectMissionLoad(t.Context(), "candidate-withdrawal", WorldLoadReference{Unknown00: 2, Index: 128, Hash: EmptyDefinitionHash}); err != nil {
		t.Fatal(err)
	}
	core.observeMissionPlayerSequenceRequested(primary, 128)
	core.observeMissionPlayerSequenceCurrent(primary, -1)
	ready := startupPlayerSensorRequest(t, join, key, 16, 1, true, false)
	missionSequenceFeedback(t, primary, ready.Body)
	if core.missionPlayerSequence.pending.candidate == nil || !reflect.DeepEqual(core.Senses[key], old) {
		t.Fatal("actually received pre-Current target readiness was lost or applied early")
	}
	core.observeMissionPlayerSequenceCurrent(primary, 128)
	if core.Senses[key].Sequence != 1 || !core.Senses[key].PlayerState.Core.Ready() || core.Senses[key].PlayerState.Core.Started() {
		t.Fatal("retained target candidate was not admitted exactly, or invented Started")
	}
	core.observeMissionPlayerSequenceCurrent(primary, -1)
	if core.missionPlayerSequence.pending != nil || core.missionPlayerSequence.active != nil || core.admitSenseSequence(core.Senses[key]) {
		t.Fatal("ordinary leave after target admission borrowed the old receipt")
	}

	// Cancellation after an initially qualified withdrawal must discard an
	// actually queued target too; restoring the old goal cannot resurrect it.
	primary, activity, join = missionSequenceAuthenticatedSession(t)
	core, key = primary.selectedCore, primary.selectedCore.primaryPlayerSensorKey()
	missionSequenceFeedback(t, primary, startupPlayerSensorRequest(t, join, key, 19, 40, true, true).Body)
	old = core.Senses[key]
	if err := activity.projectMissionLoad(t.Context(), "canceled-after-withdrawal", WorldLoadReference{Unknown00: 2, Index: 128, Hash: EmptyDefinitionHash}); err != nil {
		t.Fatal(err)
	}
	core.observeMissionPlayerSequenceRequested(primary, 128)
	core.observeMissionPlayerSequenceCurrent(primary, -1)
	ready = startupPlayerSensorRequest(t, join, key, 16, 1, true, false)
	missionSequenceFeedback(t, primary, ready.Body)
	core.Load.GoalPhase = 0
	core.observeMissionPlayerSequenceCurrent(primary, 128)
	if core.missionPlayerSequence.pending != nil || core.missionPlayerSequence.active != nil || !reflect.DeepEqual(core.Senses[key], old) {
		t.Fatal("canceled load retained or applied its pre-Current target candidate")
	}
	core.Load.GoalPhase = 2
	core.observeMissionPlayerSequenceCurrent(primary, 128)
	if !reflect.DeepEqual(core.Senses[key], old) {
		t.Fatal("duplicate Current resurrected a canceled load")
	}
}
