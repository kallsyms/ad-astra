package bap

import (
	"bytes"
	"reflect"
	"testing"
)

func sequenceClockFixture(t *testing.T) initialSensorRecord {
	t.Helper()
	rows, err := parseSensorInitializationRecords(nativeInitialFrameForReplacement(t, 2832, 82))
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range rows.Records {
		if row.Key == (StorySensorKey{0x0de80b0d, 5, 7}) {
			return row.initialSensorRecord
		}
	}
	t.Fatal("native sequence absent")
	return initialSensorRecord{}
}

func sequenceClockReplaceBits(record initialSensorRecord, start, width int, value uint64) initialSensorRecord {
	var w SchemaBitWriter
	copySchemaBits(&w, record.Data, 0, start)
	w.WriteUint(value, width)
	copySchemaBits(&w, record.Data, start+width, record.Bits)
	return initialSensorRecord{Data: w.Bytes(), Bits: w.BitLen()}
}

func TestSequenceClockRebasesNativeNewStart(t *testing.T) {
	record := sequenceClockFixture(t)
	original := append([]byte(nil), record.Data...)
	for _, outgoing := range []uint32{1, 1293, 30000, 0x7fffffff} {
		got, err := rebaseNewSequenceStart(record, 1293, outgoing)
		if err != nil {
			t.Fatal(err)
		}
		if got.Bits != record.Bits || readMSBUintBits(got.Data, 2, 32) != uint64((outgoing-1)^0x80000000) {
			t.Fatalf("wrong activation clock for outgoing %d", outgoing)
		}
		// Mask the only permitted difference to prove every other bit remains.
		restored := sequenceClockReplaceBits(got, 2, 32, readMSBUintBits(record.Data, 2, 32))
		if !reflect.DeepEqual(restored, record) || !bytes.Equal(record.Data, original) {
			t.Fatal("rebasing changed unrelated data or mutated input")
		}
	}
}

func TestSequenceClockPreservesStopRetainedAndDelta(t *testing.T) {
	record := sequenceClockFixture(t)
	cases := map[string]initialSensorRecord{
		"older active":        sequenceClockReplaceBits(record, 2, 32, 0x80000400),
		"future active":       sequenceClockReplaceBits(record, 2, 32, 0x80000600),
		"negative activation": sequenceClockReplaceBits(record, 2, 32, 0x7fffffff),
		"stop marker":         sequenceClockReplaceBits(record, 34, 8, 255),
		"delta":               sequenceClockReplaceBits(record, 0, 1, 0),
		"no authority":        sequenceClockReplaceBits(record, 1, 1, 0),
	}
	for name, input := range cases {
		t.Run(name, func(t *testing.T) {
			got, err := rebaseNewSequenceStart(input, 1293, 30000)
			if err != nil || !reflect.DeepEqual(got, input) {
				t.Fatal("non-fresh record changed", err)
			}
		})
	}
	// Also check an actual captured stop, not merely a synthetic sentinel.
	rows, err := parseSensorInitializationRecords(nativeInitialFrameForReplacement(t, 3265, 1070))
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, row := range rows.Records {
		if row.Key == (StorySensorKey{0x0de80b0d, 5, 9}) {
			found = true
			got, err := rebaseNewSequenceStart(row.initialSensorRecord, 1939, 30000)
			if err != nil || !reflect.DeepEqual(got, row.initialSensorRecord) {
				t.Fatal("native stop changed", err)
			}
		}
	}
	if !found {
		t.Fatal("native stop absent")
	}
}

func TestSequenceClockRejectsMalformedAndUnsupportedStart(t *testing.T) {
	record := sequenceClockFixture(t)
	padding := initialSensorRecord{Data: append([]byte(nil), record.Data...), Bits: record.Bits}
	padding.Data[len(padding.Data)-1] |= 1
	cases := map[string]initialSensorRecord{
		"empty":               {},
		"bad extent":          {Data: record.Data, Bits: 1},
		"truncated authority": {Data: []byte{0xc0}, Bits: 2},
		"bad padding":         padding,
		"extra byte":          {Data: append(append([]byte(nil), record.Data...), 0), Bits: record.Bits},
		"argument list":       sequenceClockReplaceBits(record, 42, 2, 1),
		"reference key":       sequenceClockReplaceBits(record, 44, 32, 1),
		"reference family":    sequenceClockReplaceBits(record, 76, 7, 5),
		"reference index":     sequenceClockReplaceBits(record, 83, 16, 0x8000),
	}
	for name, input := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := rebaseNewSequenceStart(input, 1293, 30000); err == nil {
				t.Fatal("accepted invalid fresh sequence start")
			}
		})
	}
	for _, clock := range []uint32{0, 0x80000000, 0xffffffff} {
		if _, err := rebaseNewSequenceStart(record, clock, 30000); err == nil {
			t.Fatalf("accepted invalid source clock %x", clock)
		}
		if _, err := rebaseNewSequenceStart(record, 1293, clock); err == nil {
			t.Fatalf("accepted invalid outgoing clock %x", clock)
		}
	}
}
