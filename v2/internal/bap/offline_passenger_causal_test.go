//go:build offlineaudit

package bap

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"
)

// The initial Blast snapshot is earlier state, not an expected command output.
// Named attach/release commands are explicit domain inputs. This bounds the
// passenger proof independently of unavailable retail combat/dispatch policy.
func TestOfflinePassengerFromEarlierWorld(t *testing.T) {
	path := os.Getenv("D1_PASSENGER_CAPTURE")
	if path == "" {
		t.Skip("set D1_PASSENGER_CAPTURE to the July27 decoded capture")
	}
	key := StorySensorKey{0x634863c2, 37, 0}
	priorRows := passengerAuditRows(t, path, 8770)
	var prior PassengerSensorState
	var priorRecord initialSensorRecord
	found := false
	for _, row := range priorRows {
		if row.RowKind != SASensorAuthUpdate {
			continue
		}
		parsed, err := parseSensorInitializationRecords(row.Body)
		if err != nil {
			t.Fatal(err)
		}
		for _, record := range parsed.Records {
			if record.Key.Key == key.Key && record.Key.Variant == 37 {
				key = record.Key
				decoded, err := readPassengerForAudit(record.initialSensorRecord)
				if err != nil {
					t.Fatal(err)
				}
				if decoded.Authority == nil {
					t.Fatal("preceding passenger authority absent")
				}
				prior = *decoded.Authority
				priorRecord = record.initialSensorRecord
				found = true
			}
		}
	}
	if !found {
		t.Fatal("preceding Blast passenger snapshot missing")
	}
	main := newPeerPublicationSession(t, NewRegistry(), nil, "passenger-causal")
	_, _ = main.resourceActivity.selectActivity(devilsLairActivity)
	a := &activityInstance{kind: "devils-lair", id: "passenger-causal"}
	main.activity = a
	s, _ := admitGeneratedMissionForTest(t, main, "primary", devilsLairActivity)
	if err := s.attachGeneratedMission(a.kind); err != nil {
		t.Fatal(err)
	}
	initial, err := s.selectedCore.destinationSensorSnapshot(16, true)
	if err != nil {
		t.Fatal(err)
	}
	fresh := s.selectedCore.MissionAuthority[key].(PassengerSensorState)
	t.Logf("preceding frame8770 passenger %+v; generated fresh %+v", prior, fresh)
	freshRecords, err := readInitialSensorRecords(initial)
	if err != nil {
		t.Fatal(err)
	}
	freshRecord := freshRecords[key]
	if freshRecord.Bits != priorRecord.Bits || !bytes.Equal(freshRecord.Data, priorRecord.Data) {
		t.Errorf("fresh passenger record differs: generated%d bits, preceding initialization%d bits", freshRecord.Bits, priorRecord.Bits)
	}
	s.selectedCore.MissionAuthority[key] = prior
	s.outbound = make(chan outboundBatch, 1)
	s.conn = &storyPartialWriteConn{}
	s.cryptoReady = true
	s.crypto = newSessionCryptoFromPlaintext(sessionPlaintext())
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	for _, step := range []struct {
		name   string
		target int
	}{
		{"encounter.activate/devils_lair_walker", 8813},
		{"encounter.activate/devils_lair_walker_release", 8870},
	} {
		commands, err := devilsLairEffectCommands(step.name)
		if err != nil {
			t.Fatal(err)
		}
		done := make(chan error, 1)
		finished := make(chan struct{})
		t.Cleanup(func() { cancel(); <-finished })
		go func() {
			defer close(finished)
			done <- a.projectStoryCommands(ctx, step.name, commands)
		}()
		batch := nextStoryBatch(t, ctx, s)
		generated := make([]SelectedAccountResponse, 0, len(batch.messages))
		var generatedRecord initialSensorRecord
		for _, message := range batch.messages {
			row, err := ParseSelectedAccountResponse(message.payload)
			if err != nil {
				t.Fatal(err)
			}
			generated = append(generated, row)
			parsed, err := parseSensorInitializationRecords(row.Body)
			if err != nil {
				t.Fatal(err)
			}
			for _, record := range parsed.Records {
				if record.Key == key {
					generatedRecord = record.initialSensorRecord
				}
			}
		}
		if err := finishStoryBatch(s, batch); err != nil {
			t.Fatal(err)
		}
		if err := <-done; err != nil {
			t.Fatal(err)
		}
		// Only now can the comparison target be read. It never updates core.
		expected := passengerAuditRows(t, path, step.target)
		var expectedRecord initialSensorRecord
		for _, row := range expected {
			if row.RowKind != SASensorAuthUpdate {
				continue
			}
			parsed, err := parseSensorInitializationRecords(row.Body)
			if err != nil {
				t.Fatal(err)
			}
			for _, record := range parsed.Records {
				if record.Key == key {
					expectedRecord = record.initialSensorRecord
				}
			}
		}
		if generatedRecord.Bits == 0 || expectedRecord.Bits == 0 {
			t.Fatalf("%s lacks passenger record", step.name)
		}
		exact := generatedRecord.Bits == expectedRecord.Bits && bytes.Equal(generatedRecord.Data, expectedRecord.Data)
		decoded, err := readPassengerForAudit(expectedRecord)
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("target passenger reset=%v authority=%+v; generated reset=%v", decoded.Reset, decoded.Authority, bitAt(generatedRecord.Data, 0) != 0)
		whole := len(generated) == len(expected)
		if whole {
			for i := range generated {
				whole = whole && bytes.Equal(generated[i].Marshal(), expected[i].Marshal())
			}
		}
		t.Logf("%s target%d: passenger exact=%v bits%d/%d retained%+v; full selected payload window exact=%v rows%d/%d", step.name, step.target, exact, generatedRecord.Bits, expectedRecord.Bits, s.selectedCore.MissionAuthority[key], whole, len(generated), len(expected))
		if !exact {
			t.Error("passenger transition differs from independent target")
		}
	}
}

type passengerAuditRecord struct {
	Reset, SenseFlag, SenseReset bool
	Authority, Sense             *PassengerSensorState
	SenseSequence                uint32
}

// Both native schemas have the same mandatory scalar/reference fields. The
// S05 sense envelope remains separate from authority and its reset bit.
func readPassengerForAudit(record initialSensorRecord) (passengerAuditRecord, error) {
	r := newBubbleReader(record.Data)
	readState := func() *PassengerSensorState {
		if !r.bit() {
			return nil
		}
		return &PassengerSensorState{Unknown00: uint32(r.u(31)), Actor: readSensorReference(r)}
	}
	out := passengerAuditRecord{Reset: r.bit(), Authority: readState()}
	if r.bit() {
		out.SenseFlag, out.SenseReset = r.bit(), r.bit()
		out.Sense = readState()
		out.SenseSequence = uint32(r.u(32))
	}
	if r.err != nil || r.Position != record.Bits || !r.padding() {
		return out, fmt.Errorf("passenger record extent %d/%d: %v", r.Position, record.Bits, r.err)
	}
	return out, nil
}

func TestOfflinePassengerPublicationSurvey(t *testing.T) {
	paths := strings.Split(os.Getenv("D1_PASSENGER_CORPUS"), ":")
	if paths[0] == "" {
		t.Skip("set D1_PASSENGER_CORPUS to decoded capture paths")
	}
	fresh, err := initialPassengerSensorState().recordWithInitialSense(true, true)
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range paths {
		file, err := os.Open(path)
		if err != nil {
			t.Fatal(err)
		}
		scanner := bufio.NewScanner(file)
		scanner.Buffer(make([]byte, 65536), 16<<20)
		counts := map[string]int{}
		for scanner.Scan() {
			frame, err := parseFixtureFrame(scanner.Bytes())
			if err != nil {
				t.Fatal(err)
			}
			if frame.Kind == "bap_frame" && frame.ID == int(MsgSelectedAccountReq) {
				req, err := ParseSelectedAccountRequest(frame.Payload)
				if err == nil && req.Kind == SAKind06 {
					update, err := DecodeStorySense(req.Body)
					if err != nil {
						counts["unparsed_C06"]++
						t.Logf("%s frame%d C06 decode failure: %v", path, frame.FrameOrder, err)
					} else {
						for _, record := range update.Records {
							if record.Sensor.Variant == 37 {
								counts["C06_passenger"]++
								t.Logf("%s frame%d C06 key%+v sequence%d fields%v", path, frame.FrameOrder, record.Sensor, record.Sequence, record.NativeFields)
							}
						}
					}
				}
			}
			if frame.Kind != "bap_frame" || frame.ID != int(MsgSelectedAccountResp) {
				continue
			}
			row, err := ParseSelectedAccountResponse(frame.Payload)
			if err != nil || row.RowKind != SASensorAuthUpdate || len(row.Body) <= 6 {
				continue
			}
			parsed, err := parseSensorInitializationRecords(row.Body)
			if err != nil {
				counts["unparsed_S05"]++
				continue
			}
			for _, record := range parsed.Records {
				if record.Key.Variant != 37 {
					continue
				}
				state, err := readPassengerForAudit(record.initialSensorRecord)
				if err != nil {
					t.Fatalf("%s frame%d key%+v: %v", path, frame.FrameOrder, record.Key, err)
				}
				class := fmt.Sprintf("reset=%v authority=%v sense=%v", state.Reset, state.Authority != nil, state.Sense != nil)
				counts[class]++
				if state.Sense != nil {
					if fresh.Bits != record.Bits || !bytes.Equal(fresh.Data, record.Data) {
						t.Errorf("%s frame%d key%+v differs from generated fresh passenger", path, frame.FrameOrder, record.Key)
					} else {
						counts["exact_generated_fresh_record"]++
					}
				}
				t.Logf("%s frame%d key%+v %s authority%+v sense%+v metadata(flag=%v reset=%v sequence=%d)", path, frame.FrameOrder, record.Key, class, state.Authority, state.Sense, state.SenseFlag, state.SenseReset, state.SenseSequence)
			}
		}
		if err := scanner.Err(); err != nil {
			t.Fatal(err)
		}
		file.Close()
		t.Logf("%s counts%v", path, counts)
	}
}

func passengerAuditRows(t *testing.T, path string, order int) []SelectedAccountResponse {
	t.Helper()
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 65536), 16<<20)
	connection := -1
	var rows []SelectedAccountResponse
	for scanner.Scan() {
		var header struct {
			Kind string `json:"kind"`
		}
		if err := json.Unmarshal(scanner.Bytes(), &header); err != nil {
			t.Fatal(err)
		}
		if header.Kind == "bap_connection" {
			connection++
		}
		if header.Kind != "bap_frame" {
			continue
		}
		frame, err := parseFixtureFrame(scanner.Bytes())
		if err != nil {
			t.Fatal(err)
		}
		conn := connection
		if frame.HasConnIndex {
			conn = frame.ConnIndex
		}
		if conn != 1 || frame.FrameOrder != order || frame.ID != int(MsgSelectedAccountResp) {
			continue
		}
		row, err := ParseSelectedAccountResponse(frame.Payload)
		if err != nil {
			t.Fatal(err)
		}
		rows = append(rows, row)
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
	if len(rows) == 0 {
		t.Fatalf("no selected rows at connection1 frame%d", order)
	}
	return rows
}
