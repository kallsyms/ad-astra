package bap

import (
	"bytes"
	"testing"
)

func TestMissionSequenceEffectClocksCoverNativeRows(t *testing.T) {
	rows, err := loadStoryProjection()
	if err != nil {
		t.Fatal(err)
	}
	changed := map[string]int{}
	for source, response := range rows {
		activity := ""
		if source.frame >= 2500 && source.frame < 5480 {
			activity = "restoration"
		}
		if source.frame >= 55000 {
			activity = "warmind"
		}
		if activity == "" {
			continue
		}
		body, _, err := filterSensorRecords(response.Body, keepLiveMissionEffect)
		if err != nil {
			t.Fatal(err)
		}
		captured := uint32(readMSBUintBits(body, 9, 32))
		outgoing := captured + 50000 // a player explored much longer than retail
		writeMSBUintBits(body, 9, 32, uint64(outgoing))
		projected, err := rebaseMissionSequenceEffects(activity, body, captured)
		if err != nil {
			t.Fatalf("%s frame%d: %v", activity, source.frame, err)
		}
		before, err := readInitialSensorRecords(body)
		if err != nil {
			t.Fatal(err)
		}
		after, err := readInitialSensorRecords(projected)
		if err != nil {
			t.Fatal(err)
		}
		for key, record := range before {
			result := after[key]
			if bytes.Equal(record.Data, result.Data) && record.Bits == result.Bits {
				continue
			}
			if key.Variant != 5 || record.Bits < 42 || result.Bits != record.Bits {
				t.Fatalf("unexpected record rewrite %+v", key)
			}
			if readMSBUintBits(record.Data, 2, 32)^0x80000000 != uint64(captured-1) || readMSBUintBits(result.Data, 2, 32)^0x80000000 != uint64(outgoing-1) {
				t.Fatal("new start not tied to final outgoing clock")
			}
			for bit := range record.Bits {
				if bit >= 2 && bit < 34 {
					continue
				}
				if bitAt(record.Data, bit) != bitAt(result.Data, bit) {
					t.Fatal("unrelated sequence state changed")
				}
			}
			changed[activity]++
		}
	}
	for _, activity := range []string{"restoration", "warmind"} {
		if changed[activity] < 3 {
			t.Fatalf("insufficient native start coverage for%s: %d", activity, changed[activity])
		}
	}
}

func TestMissionSequenceProjectionRejectsUnknownSchema(t *testing.T) {
	body := nativeInitialFrameForReplacement(t, 2832, 82)
	parsed, err := parseSensorInitializationRecords(body)
	if err != nil {
		t.Fatal(err)
	}
	for i := range parsed.Records {
		if parsed.Records[i].Key.Variant == 5 {
			parsed.Records[i].Key.Key = 0x01020304
			break
		}
	}
	body, err = replaceInitialSensorRecords(body, parsed, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = rebaseMissionSequenceEffects("restoration", body, 1293); err == nil {
		t.Fatal("unknown sequence schema accepted")
	}
	// Other adapters retain their existing projection until their content bindings
	// and sequence lifetimes have been separately audited.
	out, err := rebaseMissionSequenceEffects("dark-within", body, 1293)
	if err != nil || !bytes.Equal(out, body) {
		t.Fatal("unrelated adapter changed")
	}
}
