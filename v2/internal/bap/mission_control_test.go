package bap

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"os"
	"testing"
)

func TestMissionTimerMatchesHardware(t *testing.T) {
	t.Parallel()
	data, err := os.ReadFile("../../../captures/ps3/analysis/20260912-mission-reconciliation/timer-records.json")
	if err != nil {
		t.Fatal(err)
	}
	var f struct {
		Records []struct {
			Frame, Bits int
			Payload     string `json:"payload_hex"`
		}
	}
	if err = json.Unmarshal(data, &f); err != nil {
		t.Fatal(err)
	}
	values := map[int][2]int32{46403: {300, 2110}, 51422: {300, 4303}, 53386: {0, 4603}}
	if len(f.Records) != len(values) {
		t.Fatal("missing timer samples")
	}
	for _, r := range f.Records {
		v, ok := values[r.Frame]
		if !ok {
			t.Fatal("unexpected timer sample")
		}
		got, bits, err := buildMissionTimerRecord(v[0], v[1])
		want, decodeErr := hex.DecodeString(r.Payload)
		if err != nil || decodeErr != nil || bits != r.Bits || !bytes.Equal(got, want) {
			t.Fatalf("timer frame %d differs", r.Frame)
		}
	}
	if _, _, err := buildMissionTimerRecord(-1, 0); err == nil {
		t.Fatal("negative countdown accepted")
	}
}

func TestMissionClockMatchesHardware(t *testing.T) {
	t.Parallel()
	data, err := os.ReadFile("../../../captures/ps3/analysis/20260912-mission-reconciliation/clock-records.json")
	if err != nil {
		t.Fatal(err)
	}
	var f struct {
		Records []struct {
			Frame, Bits int
			Ticks       int32
			Payload     string `json:"payload_hex"`
		}
	}
	if err = json.Unmarshal(data, &f); err != nil {
		t.Fatal(err)
	}
	if len(f.Records) != 3 {
		t.Fatal("missing clock samples")
	}
	for _, r := range f.Records {
		got, bits, err := buildMissionClockRecord(r.Ticks)
		want, e := hex.DecodeString(r.Payload)
		if err != nil || e != nil || bits != r.Bits || !bytes.Equal(got, want) {
			t.Fatalf("clock frame%d differs", r.Frame)
		}
	}
	if _, _, err := buildMissionClockRecord(-1); err == nil {
		t.Fatal("negative clock accepted")
	}
}
