package bap

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"math"
	"os"
	"strconv"
	"testing"
	"time"
)

type capturedPlayerMetric struct {
	Level               int    `json:"level"`
	Light               int    `json:"light"`
	MetricWord          string `json:"metric_word"`
	AuthorityRecordBits int    `json:"authority_record_bits"`
	AuthorityRecordHex  string `json:"authority_record_hex"`
	AuthorityRecordSHA  string `json:"authority_record_sha256"`
	metric              float32
}

func capturedPlayerMetrics(t *testing.T) []capturedPlayerMetric {
	t.Helper()
	path, err := resolveRepoRelativePath("v2/testdata/research/ps3/analysis/20261101-player-level-metric/captured-authority.json")
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Samples []capturedPlayerMetric `json:"samples"`
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	if len(fixture.Samples) != 2 {
		t.Fatal("missing independent captured authority expectations")
	}
	for index := range fixture.Samples {
		sample := &fixture.Samples[index]
		raw, err := hex.DecodeString(sample.AuthorityRecordHex)
		if err != nil {
			t.Fatal(err)
		}
		digest := sha256.Sum256(raw)
		if hex.EncodeToString(digest[:]) != sample.AuthorityRecordSHA {
			t.Fatal("captured authority fixture changed")
		}
		captured, err := parsePlayerSensorRecord(initialSensorRecord{raw, sample.AuthorityRecordBits})
		if err != nil || captured.Authority == nil {
			t.Fatal("incomplete original authority record", err)
		}
		word, err := strconv.ParseUint(sample.MetricWord, 16, 32)
		if err != nil || math.Float32bits(captured.Authority.LevelMetric) != uint32(word) {
			t.Fatal("original authority differs from pristine-native decoded expectation", err)
		}
		sample.metric = captured.Authority.LevelMetric
	}
	return fixture.Samples
}

func TestCapturedPlayerMetricAtOwnedCheckpointReentry(t *testing.T) {
	for _, sample := range capturedPlayerMetrics(t) {
		t.Run(sample.MetricWord, func(t *testing.T) {
			ctx := t.Context()
			store, _, character := checkpointPlayerTestStore(t, ctx)
			if _, err := store.DB().ExecContext(ctx, `UPDATE characters SET level=?, light=? WHERE id=?`, sample.Level, sample.Light, character.ID); err != nil {
				t.Fatal(err)
			}
			key, err := parseHexUint64(character.RuntimeKeyHex)
			if err != nil {
				t.Fatal(err)
			}
			core := PlayerCore{ContentOrdinal: 19, DefinitionHash: EmptyDefinitionHash,
				Unknown08: true, Unknown09: true, Unknown0B: 2, Unknown0C: 1}
			var writer SchemaBitWriter
			if err := core.write(&writer); err != nil {
				t.Fatal(err)
			}
			admission := checkpointPlayerAdmission{ordinal: &core.ContentOrdinal, core: writer.Bytes(), sequence: 1}
			session := &Session{server: &Server{Store: store}}
			record, err := checkpointResumePlayer(ctx, session, admission, key)
			if err != nil {
				t.Fatal(err)
			}
			got, err := parsePlayerSensorRecord(record)
			if err != nil || got.Authority == nil || !got.Reset || got.Sense != nil {
				t.Fatal("reentry changed authority/reset framing", err)
			}
			if got.Authority.LevelMetric != sample.metric || got.Authority.CharacterKey != key || got.Authority.Core != core || got.Authority.Unknown44 != 1 {
				t.Fatal("reentry omitted captured effective metric or changed owned core", got.Authority)
			}
			if _, err := checkpointResumePlayer(ctx, session, admission, key+1); err == nil {
				t.Fatal("foreign reentry key accepted")
			}
			admission.sequence = 0
			if _, err := checkpointResumePlayer(ctx, session, admission, key); err == nil {
				t.Fatal("unqualified reentry accepted")
			}
		})
	}
}

func TestCapturedPlayerMetricInGuardianWholePublication(t *testing.T) {
	for _, sample := range capturedPlayerMetrics(t) {
		t.Run(sample.MetricWord, func(t *testing.T) {
			ctx := t.Context()
			main := newPeerPublicationSession(t, NewRegistry(), nil, "captured-level-metric")
			_, _ = main.resourceActivity.selectActivity(guardianActivity)
			_, character, err := main.accountProjectionState(ctx)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := main.server.Store.DB().ExecContext(ctx, `UPDATE characters SET level=?, light=? WHERE id=?`, sample.Level, sample.Light, character.ID); err != nil {
				t.Fatal(err)
			}
			session, request := admitGeneratedMissionForTest(t, main, "guardian-metric", guardianActivity)
			core := session.selectedCore
			ordinal := int32(19)
			observedCore := PlayerCore{ContentOrdinal: ordinal, DefinitionHash: EmptyDefinitionHash,
				Unknown08: true, Unknown09: true, Unknown0B: 1, Unknown0C: 2}
			playerKey := StorySensorKey{storyCommonRegistry, 12, 5}
			core.Senses = make(map[StorySensorKey]StorySenseRecord)
			core.Senses[playerKey] = StorySenseRecord{PlayerState: &PlayerSensorState{Core: observedCore, LevelMetric: -10}}
			session.guardianState().shipContentOrdinal = &ordinal
			connection := &storyPartialWriteConn{}
			session.conn, session.cryptoReady, session.crypto = connection, true, newSessionCryptoFromPlaintext(sessionPlaintext())
			session.outbound = make(chan outboundBatch, 1)
			operation, cancel := context.WithTimeout(ctx, 5*time.Second)
			defer cancel()
			done := make(chan error, 1)
			go func() { done <- session.sendGuardianShipPlayer(operation, request) }()
			batch := nextStoryBatch(t, operation, session)
			rows := feedbackBatchRows(t, batch)
			if len(rows) != 1 || rows[0].RowKind != SASensorAuthUpdate {
				t.Fatal("Guardian sender changed publication shape")
			}
			stream, err := parseSensorInitializationRecords(rows[0].Body)
			if err != nil || len(stream.Records) != 1 || stream.Records[0].Key != playerKey {
				t.Fatal("Guardian sender changed complete sensor envelope", err)
			}
			got, err := parsePlayerSensorRecord(stream.Records[0].initialSensorRecord)
			if err != nil || got.Authority == nil || got.Reset || got.Sense != nil {
				t.Fatal("Guardian sender changed independent sensed/reset framing", err)
			}
			if got.Authority.LevelMetric != sample.metric || got.Authority.CharacterKey != core.Join.Identity.CharacterKey || got.Authority.Core != observedCore || got.Authority.Unknown44 != 1 {
				t.Fatal("Guardian sender omitted captured effective metric or changed owned core", got.Authority)
			}
			if err := finishStoryBatch(session, batch); err != nil {
				t.Fatal(err)
			}
			if err := <-done; err != nil || connection.writes == 0 {
				t.Fatal("Guardian publication did not complete its whole transport write", err)
			}
		})
	}
}

func TestAdmittedPlayerMetricRefusesInvalidInputs(t *testing.T) {
	core := make([]byte, 9)
	for _, metric := range []float32{0, -1, float32(math.NaN()), float32(math.Inf(1)), float32(math.Inf(-1))} {
		if _, _, err := buildAdmittedPlayerRecord(core, 19, 1, metric); err == nil {
			t.Fatal("invalid active level metric accepted", metric)
		}
	}
	for _, bad := range []struct {
		core    []byte
		ordinal int32
		key     uint64
	}{{core[:8], 19, 1}, {core, -1, 1}, {core, 19, 0}} {
		if _, _, err := buildAdmittedPlayerRecord(bad.core, bad.ordinal, bad.key, 53.5); err == nil {
			t.Fatal("level metric bypassed core or identity guard")
		}
	}
}
