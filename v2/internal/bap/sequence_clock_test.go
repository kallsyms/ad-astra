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

func TestSequenceClockPreservesNativeArgumentsAndReferences(t *testing.T) {
	for _, tc := range []struct {
		frame, size, index int
		key                uint32
		arguments          []uint64
		reference          [3]uint64
	}{
		{3317, 207, 1, 0x0de80b0d, []uint64{3}, [3]uint64{0x811c9dc5, 0, 0x7fff}},
		{59212, 68, 46, 0x85639451, nil, [3]uint64{0x85639451, 45, 32905}},
		{60822, 29, 24, 0x82945a01, nil, [3]uint64{0x82945a01, 45, 32794}},
	} {
		body := nativeInitialFrameForReplacement(t, tc.frame, tc.size)
		rows, err := parseSensorInitializationRecords(body)
		if err != nil {
			t.Fatal(err)
		}
		clock := uint32(readMSBUintBits(body, 9, 32))
		found := false
		for _, row := range rows.Records {
			if row.Key != (StorySensorKey{tc.key, 5, tc.index}) {
				continue
			}
			found = true
			r := newBubbleReader(row.Data)
			r.u(42)
			if r.u(2) != uint64(len(tc.arguments)) {
				t.Fatal("native argument count changed")
			}
			for _, arg := range tc.arguments {
				if r.u(32) != arg {
					t.Fatal("native argument changed")
				}
			}
			if r.u(32) != tc.reference[0] || r.u(7) != tc.reference[1] || r.u(16) != tc.reference[2] {
				t.Fatal("native reference changed")
			}
			got, err := rebaseNewSequenceStart(row.initialSensorRecord, clock, clock+50000)
			if err != nil || readMSBUintBits(got.Data, 2, 32) != uint64((clock+49999)^0x80000000) {
				t.Fatal("rich native start not rebased", tc.frame, err)
			}
			restored := sequenceClockReplaceBits(got, 2, 32, readMSBUintBits(row.Data, 2, 32))
			if !reflect.DeepEqual(restored, row.initialSensorRecord) {
				t.Fatal("changed native argument/reference or unrelated bits")
			}
		}
		if !found {
			t.Fatal("rich native sequence absent", tc.frame)
		}
	}
}

func TestSequenceClockArgumentCapacity(t *testing.T) {
	base := sequenceClockFixture(t)
	for count := 0; count <= 3; count++ {
		var w SchemaBitWriter
		copySchemaBits(&w, base.Data, 0, 42)
		w.WriteUint(uint64(count), 2)
		for i := 0; i < count; i++ {
			w.WriteUint(uint64(0x10203040+i), 32)
		}
		copySchemaBits(&w, base.Data, 44, base.Bits)
		record := initialSensorRecord{Data: w.Bytes(), Bits: w.BitLen()}
		got, err := rebaseNewSequenceStart(record, 1293, 50000)
		if err != nil {
			t.Fatal("valid argument capacity rejected", count, err)
		}
		restored := sequenceClockReplaceBits(got, 2, 32, readMSBUintBits(base.Data, 2, 32))
		if !reflect.DeepEqual(restored, record) {
			t.Fatal("argument array changed")
		}
		// An extra advertised argument requires another complete32-bit word.
		if count < 3 {
			broken := sequenceClockReplaceBits(record, 42, 2, uint64(count+1))
			if _, err := rebaseNewSequenceStart(broken, 1293, 50000); err == nil {
				t.Fatal("accepted truncated argument array")
			}
		}
	}
}
