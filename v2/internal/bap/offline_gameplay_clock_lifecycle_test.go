//go:build offlineaudit

package bap

import (
	"bytes"
	"encoding/hex"
	"testing"
)

// A bounded prefix survey of schema8080254d, distinct from the family5
// activation clock rule. The structural stream reader establishes record
// boundaries; only its mandatory sample/phase prefix is interpreted here.
func TestOfflineGuardianCinematicSampleSurvey(t *testing.T) {
	for _, source := range []struct {
		path string
		end  int
	}{
		{"captures/ps3/analysis/guardian-intro/reassembled-full-mission.jsonl", 3400},
		{"captures/ps3/traffic/20260730-222358/decrypted/decrypted_bap.jsonl", 5500},
	} {
		path, err := resolveRepoRelativePath(source.path)
		if err != nil {
			t.Fatal(err)
		}
		type cinematicPrefix struct {
			phase  CinematicRevision
			sample int32
		}
		prior := map[StorySensorKey]cinematicPrefix{}
		var lastSequence uint32
		records, starts := 0, 0
		for _, frame := range startupAuditConnectionFrames(t, path, 1, source.end) {
			if frame.ID != MsgSelectedAccountResp {
				continue
			}
			payload, err := hex.DecodeString(frame.PayloadHex)
			if err != nil {
				t.Fatal(err)
			}
			row, err := ParseSelectedAccountResponse(payload)
			if err != nil {
				t.Fatal(err)
			}
			if row.RowKind != SASensorAuthUpdate {
				continue
			}
			stream, _, sequence, _ := admissionStreamForTest(t, row.Body)
			for _, record := range stream.Records {
				if record.Key.Variant != 6 || record.Bits < 66 || bitAt(record.Data, 1) == 0 {
					continue
				}
				r := newBubbleReader(record.Data)
				reset := r.u(1) != 0
				r.u(1)
				value := cinematicPrefix{sample: int32(uint32(r.u(32)) ^ 0x80000000), phase: CinematicRevision(r.u(32))}
				previous, exists := prior[record.Key]
				records++
				if value.phase == cinematicStartRevision && (!exists || previous.phase != cinematicStartRevision) {
					starts++
				}
				t.Logf("source%s frame%d context%d sequence%d priorSequence%d key%08x:%d:%d reset%v sample%d phase%d priorPresent%v priorSample%d priorPhase%d", source.path, frame.Order, frame.Context, sequence, lastSequence, record.Key.Key, record.Key.Variant, record.Key.Index, reset, value.sample, value.phase, exists, previous.sample, previous.phase)
				prior[record.Key] = value
			}
			lastSequence = sequence
		}
		if records == 0 || starts < 3 {
			t.Fatalf("%s incomplete cinematic survey: records%d starts%d", source.path, records, starts)
		}
	}
}

// Observational only: full reward scoreboards require the existing typed item
// reader beyond the generic native descriptor inspector's type34 support.
// This test does not infer pause or completion causes from packet adjacency.
func TestOfflineGuardianOutroClockSurvey(t *testing.T) {
	for _, sample := range []struct {
		path     string
		from, to int
	}{
		{"captures/ps3/analysis/guardian-intro/reassembled-full-mission.jsonl", 3344, 3399},
		{"captures/ps3/traffic/20260730-222358/decrypted/decrypted_bap.jsonl", 5427, 5486},
	} {
		path, err := resolveRepoRelativePath(sample.path)
		if err != nil {
			t.Fatal(err)
		}
		records, fullBoards := 0, 0
		for _, frame := range startupAuditConnectionFrames(t, path, 1, sample.to) {
			if frame.Order < sample.from || frame.ID != MsgSelectedAccountResp {
				continue
			}
			payload, err := hex.DecodeString(frame.PayloadHex)
			if err != nil {
				t.Fatal(err)
			}
			row, err := ParseSelectedAccountResponse(payload)
			if err != nil {
				t.Fatal(err)
			}
			if row.RowKind != SASensorAuthUpdate {
				continue
			}
			stream, _, sequence, _ := admissionStreamForTest(t, row.Body)
			for _, record := range stream.Records {
				if record.Key != activityScoreboardKey {
					continue
				}
				board, reset, err := parseActivityScoreboard(record.initialSensorRecord)
				if err != nil {
					t.Fatalf("%s frame%d scoreboard: %v", sample.path, frame.Order, err)
				}
				records++
				if board.ClockReference != nil && board.ClockReference.WorldID != nil {
					fullBoards++
				}
				if board.ClockReference != nil {
					t.Logf("source%s frame%d context%d sequence%d bits%d reset%v ticks%d worldPresent%v", sample.path, frame.Order, frame.Context, sequence, record.Bits, reset, board.ClockReference.Ticks, board.ClockReference.WorldID != nil)
				} else {
					t.Logf("source%s frame%d context%d sequence%d bits%d reset%v clockAbsent", sample.path, frame.Order, frame.Context, sequence, record.Bits, reset)
				}
			}
		}
		if records == 0 || fullBoards == 0 {
			t.Fatalf("%s missing selected window: scoreboard records=%d full world references=%d", sample.path, records, fullBoards)
		}
	}
}

// This is a clock/reference audit at declared simulation dispatch inputs. It
// does not recover dispatch time from network arrival, or compare the other
// Initial scene/statistics records. The July28 case chains both pauses from
// one earlier Playing origin; the comparison target is opened only afterward.
func TestOfflineGameplayClockManagerReinitialization(t *testing.T) {
	type input struct {
		kind  string
		floor uint32
	}
	type target struct {
		frame   int
		context uint32
	}
	for _, sample := range []struct {
		name, path         string
		connection, cutoff int
		inputs             []input
		targets            []target
	}{
		{"july28-two-reinitializations", "captures/ps3/traffic/20260728-122404/decrypted/decrypted_bap.jsonl", 2, 16180,
			[]input{{"initial", 4907}, {"initial", 4919}, {"playing", 4922}, {"clock", 4923}, {"initial", 7108}, {"initial", 7120}, {"playing", 7123}, {"clock", 7124}},
			[]target{{17382, 564}, {17424, 577}, {17456, 585}, {17456, 586}, {18707, 849}, {18752, 862}, {18785, 870}, {18785, 871}}},
		{"july30-reinitialization", "captures/ps3/traffic/20260730-222358/decrypted/decrypted_bap.jsonl", 20, 38394,
			[]input{{"initial", 1392}, {"initial", 1404}, {"playing", 1407}, {"clock", 1408}},
			[]target{{38590, 163}, {38627, 176}, {38653, 184}, {38656, 185}}},
	} {
		t.Run(sample.name, func(t *testing.T) {
			path, err := resolveRepoRelativePath(sample.path)
			if err != nil {
				t.Fatal(err)
			}
			var life ActivityLifetimeState
			var board ActivityScoreboard
			var origin, lastSequence uint32
			var lastTicks int32
			for _, frame := range startupAuditConnectionFrames(t, path, sample.connection, sample.cutoff) {
				if frame.ID != MsgSelectedAccountResp {
					continue
				}
				payload, err := hex.DecodeString(frame.PayloadHex)
				if err != nil {
					t.Fatal(err)
				}
				row, err := ParseSelectedAccountResponse(payload)
				if err != nil {
					t.Fatal(err)
				}
				if row.RowKind != SASensorAuthUpdate {
					continue
				}
				stream, _, sequence, _ := admissionStreamForTest(t, row.Body)
				for _, record := range stream.Records {
					switch record.Key {
					case (StorySensorKey{0x4786c0e0, 16, 3}):
						life, err = readActivityLifetimeRecord(record.initialSensorRecord)
						if err != nil {
							t.Fatal(err)
						}
						if life.Phase == ActivityLifetimePlaying && origin == 0 {
							origin = sequence
						}
					case activityScoreboardKey:
						delta, _, err := parseActivityScoreboard(record.initialSensorRecord)
						if err != nil {
							t.Fatal(err)
						}
						if delta.ClockReference == nil {
							continue
						}
						if delta.ClockReference.WorldID != nil {
							board = delta
						}
						lastSequence, lastTicks = sequence, delta.ClockReference.Ticks
					}
				}
			}
			if origin == 0 || board.ClockReference == nil || board.ClockReference.WorldID == nil || life.Phase != ActivityLifetimePlaying {
				t.Fatal("earlier prefix lacks running world authority")
			}
			clock, err := newGameplayClock(*board.ClockReference.WorldID, origin)
			if err != nil {
				t.Fatal(err)
			}
			clock, err = clock.sample(lastSequence, false)
			if err != nil || clock.ticks != lastTicks {
				t.Fatal("earlier Playing origin disagrees with earlier clock", clock, lastTicks, err)
			}
			core := &selectedAccountCore{MissionAuthority: map[StorySensorKey]missionSensorState{activityScoreboardKey: board}}
			core.commitGameplayClock(clock)
			s := &Session{selectedCore: core, resourceJoinGeneration: 1, conn: &storyPartialWriteConn{}, cryptoReady: true, crypto: newSessionCryptoFromPlaintext(sessionPlaintext())}
			var generated []SelectedAccountResponse
			for _, event := range sample.inputs {
				clock, world := core.publicationGameplayClock()
				var stage missionPublicationStage
				if event.kind == "clock" {
					stage, err = gameplayClockStage(activityScoreboardKey, 1, false)
				} else {
					next := life
					next.Phase = ActivityLifetimeInitial
					if event.kind == "playing" {
						next.Phase = ActivityLifetimePlaying
					}
					lifeRecord, recordErr := missionCommandRecord(next, false)
					if recordErr != nil {
						t.Fatal(recordErr)
					}
					records := []orderedInitialSensorRecord{{Key: StorySensorKey{0x4786c0e0, 16, 3}, initialSensorRecord: lifeRecord}}
					if event.kind == "initial" {
						priorBoard := core.MissionAuthority[activityScoreboardKey].(ActivityScoreboard)
						record, recordErr := priorBoard.marshal(true)
						if recordErr != nil {
							t.Fatal(recordErr)
						}
						records = append(records, orderedInitialSensorRecord{Key: activityScoreboardKey, initialSensorRecord: record})
					}
					body, bodyErr := marshalOrderedSensorRecords(records, event.kind == "initial")
					if bodyErr != nil {
						t.Fatal(bodyErr)
					}
					stage, err = checkpointGameplayStageFor(body, clock, activityScoreboardKey)
					life = next
				}
				if err != nil {
					t.Fatal(err)
				}
				wire := towerBubbleState{sensorSequence: event.floor}
				row, candidate, err := stage.responseWithGameplayClock(&wire, [8]byte{}, clock, world)
				if err != nil {
					t.Fatal(err)
				}
				row.missionPublication = &missionPublicationReceipt{core: core, generation: 1, clock: candidate}
				if err := s.writeMessages(selectedAccountResponseBatch([]SelectedAccountResponse{row})); err != nil {
					t.Fatal(err)
				}
				if !row.missionPublication.written.Load() {
					t.Fatal("clock receipt did not commit")
				}
				generated = append(generated, row)
			}
			// Comparison begins here. No target contents informed prior state,
			// segment offset, generated phase command or scoreboard value.
			frames := startupAuditConnectionFrames(t, path, sample.connection, sample.targets[len(sample.targets)-1].frame)
			for index, expected := range sample.targets {
				var want *SelectedAccountResponse
				for _, frame := range frames {
					if frame.Order != expected.frame || frame.Context != expected.context || frame.ID != MsgSelectedAccountResp {
						continue
					}
					payload, err := hex.DecodeString(frame.PayloadHex)
					if err != nil {
						t.Fatal(err)
					}
					row, err := ParseSelectedAccountResponse(payload)
					if err != nil {
						t.Fatal(err)
					}
					want = &row
				}
				if want == nil {
					t.Fatalf("missing target%d/%d", expected.frame, expected.context)
				}
				gotRecords, err := readInitialSensorRecords(generated[index].Body)
				if err != nil {
					t.Fatal(err)
				}
				wantRecords, err := readInitialSensorRecords(want.Body)
				if err != nil {
					t.Fatal(err)
				}
				gotRecord, gotClock := gotRecords[activityScoreboardKey]
				wantRecord, wantClock := wantRecords[activityScoreboardKey]
				if gotClock != wantClock {
					t.Fatalf("target%d clock presence got%v want%v", expected.frame, gotClock, wantClock)
				}
				if !wantClock {
					continue
				}
				got, gotBits := auditScoreboardClockBytes(t, gotRecord)
				wantBytes, wantBits := auditScoreboardClockBytes(t, wantRecord)
				if gotBits != wantBits || !bytes.Equal(got, wantBytes) {
					t.Fatalf("target%d/%d clock reference mismatch got%d:%x want%d:%x", expected.frame, expected.context, gotBits, got, wantBits, wantBytes)
				}
				if sample.inputs[index].kind == "clock" && (gotRecord.Bits != wantRecord.Bits || !bytes.Equal(gotRecord.Data, wantRecord.Data)) {
					t.Fatalf("target%d/%d sparse scoreboard record mismatch", expected.frame, expected.context)
				}
				t.Logf("target%d/%d clock/reference%d bits exact; sparseRecord%v", expected.frame, expected.context, gotBits, sample.inputs[index].kind == "clock")
			}
		})
	}
}

// ClockReference is the last optional field in schema808008d0. The shared
// typed parser validates the whole record; comparison extracts the original
// bits, including presence and optional WorldID, without target re-encoding.
func auditScoreboardClockBytes(t *testing.T, record initialSensorRecord) ([]byte, int) {
	t.Helper()
	board, _, err := parseActivityScoreboard(record)
	if err != nil || board.ClockReference == nil {
		t.Fatal("missing target clock", err)
	}
	bits := 34
	if board.ClockReference.WorldID != nil {
		bits += 64
	}
	r := newBubbleReader(record.Data)
	r.Position = record.Bits - bits
	return readOpaqueBits(r, bits), bits
}
