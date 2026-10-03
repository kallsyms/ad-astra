//go:build offlineaudit

package bap

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"strings"
	"testing"
)

// This is a full-schema/reset survey, not command-generation parity: decoded
// values are used only to verify that the typed serializer covers every bit.
func TestOfflineLifetimeFullResetSurvey(t *testing.T) {
	paths := strings.Split(os.Getenv("D1_LIFETIME_CORPUS"), ":")
	if paths[0] == "" {
		t.Skip("set D1_LIFETIME_CORPUS to decoded capture paths")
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
				if record.Key.Variant != 16 {
					continue
				}
				if record.Bits < 2 || bitAt(record.Data, 1) == 0 {
					counts["authority_absent"]++
					continue
				}
				state, err := readActivityLifetimeRecord(record.initialSensorRecord)
				if err != nil {
					t.Fatalf("%s frame%d key%+v: %v", path, frame.FrameOrder, record.Key, err)
				}
				counts[fmt.Sprintf("phase%d_reset%d", state.Phase, bitAt(record.Data, 0))]++
				full, err := state.record(true)
				if err != nil || full.Bits != record.Bits || !bytes.Equal(full.Data, record.Data) {
					t.Errorf("%s frame%d key%+v phase%d differs from complete reset schema: %v", path, frame.FrameOrder, record.Key, state.Phase, err)
				} else {
					counts["full_schema_exact"]++
				}
			}
		}
		if err := scanner.Err(); err != nil {
			t.Fatal(err)
		}
		file.Close()
		t.Logf("%s counts%v", path, counts)
		if counts["full_schema_exact"] == 0 {
			t.Fatal("no full lifetime observations")
		}
	}
}

// Structural full-schema survey only; decoded output is not an input to generation.
func TestOfflineCinematicFullResetSurvey(t *testing.T) {
	paths := strings.Split(os.Getenv("D1_CINEMATIC_CORPUS"), ":")
	if paths[0] == "" {
		t.Skip("set D1_CINEMATIC_CORPUS to decoded capture paths")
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
				if record.Key.Variant != 6 {
					continue
				}
				if record.Bits < 2 || bitAt(record.Data, 1) == 0 {
					counts["authority_absent"]++
					continue
				}
				state, err := readCinematicSensorRecord(record.initialSensorRecord)
				if err != nil {
					t.Fatalf("%s frame%d key%+v: %v", path, frame.FrameOrder, record.Key, err)
				}
				counts[fmt.Sprintf("phase%d_reset%d", state.Phase, bitAt(record.Data, 0))]++
				full, err := state.record(true)
				if err != nil || full.Bits != record.Bits || !bytes.Equal(full.Data, record.Data) {
					t.Errorf("%s frame%d key%+v phase%d differs from complete reset schema: %v", path, frame.FrameOrder, record.Key, state.Phase, err)
				} else {
					counts["full_schema_exact"]++
				}
			}
		}
		if err := scanner.Err(); err != nil {
			t.Fatal(err)
		}
		file.Close()
		t.Logf("%s counts%v", path, counts)
		if counts["full_schema_exact"] == 0 {
			t.Fatal("no full cinematic observations")
		}
	}
}
