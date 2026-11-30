package bap

import (
	"bytes"
	"reflect"
	"testing"
)

func nativePlayerObjectRecord(t *testing.T, frame, size int, key StorySensorKey) initialSensorRecord {
	t.Helper()
	parsed, err := parseSensorInitializationRecords(nativeInitialFrameForReplacement(t, frame, size))
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range parsed.Records {
		if row.Key == key {
			return row.initialSensorRecord
		}
	}
	t.Fatalf("player sensor absent in native frame %d", frame)
	return initialSensorRecord{}
}

func TestPlayerObjectTokensNativeRoundTrip(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		frame, size int
		key         StorySensorKey
		tokens      []uint32
	}{
		{56706, 1139, StorySensorKey{0x4786c0e0, 12, 5}, []uint32{0xc9a2ca78, 0x9742d95d}},
		{56718, 55, StorySensorKey{0xeaaf16e2, 12, 0}, []uint32{0xc9a2ca78, 0x9742d95d}},
		{57291, 1184, StorySensorKey{0x4786c0e0, 12, 5}, []uint32{0xc9a2ca78}},
		{57303, 67, StorySensorKey{0xeaaf16e2, 12, 0}, []uint32{0xc9a2ca78}},
		{57910, 1097, StorySensorKey{0x4786c0e0, 12, 5}, nil},
		{57915, 63, StorySensorKey{0xeaaf16e2, 12, 0}, nil},
	} {
		source := nativePlayerObjectRecord(t, tc.frame, tc.size, tc.key)
		out, err := replacePlayerObjectTokens(source, tc.tokens)
		if err != nil {
			t.Fatalf("frame %d: %v", tc.frame, err)
		}
		if !reflect.DeepEqual(out, source) {
			t.Fatalf("frame %d changed outside known token encoding", tc.frame)
		}
	}
}

func TestPlayerObjectTokensReverseOrderPreservesOtherState(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		frame, size int
		key         StorySensorKey
	}{
		{57291, 1184, StorySensorKey{0x4786c0e0, 12, 5}},
		{57303, 67, StorySensorKey{0xeaaf16e2, 12, 0}},
	} {
		source := nativePlayerObjectRecord(t, tc.frame, tc.size, tc.key)
		// These native records contain two 64-bit root1 entries before root2.
		const countBit = 190 + 128
		if readMSBUintBits(source.Data, countBit, 4) != 1 || readMSBUintBits(source.Data, countBit+4, 32) != 0xc9a2ca78 {
			t.Fatal("native structure changed")
		}
		for _, tokens := range [][]uint32{{0x9742d95d}, nil, {0xc9a2ca78, 0x9742d95d}} {
			out, err := replacePlayerObjectTokens(source, tokens)
			if err != nil {
				t.Fatal(err)
			}
			if out.Bits != source.Bits+32*(len(tokens)-1) {
				t.Fatal("wrong extent")
			}
			if readMSBUintBits(out.Data, countBit, 4) != uint64(len(tokens)) {
				t.Fatal("wrong count")
			}
			for i, token := range tokens {
				if readMSBUintBits(out.Data, countBit+4+i*32, 32) != uint64(token) {
					t.Fatal("wrong token")
				}
			}
			var before, after SchemaBitWriter
			copySchemaBits(&before, source.Data, 0, countBit)
			copySchemaBits(&before, source.Data, countBit+36, source.Bits)
			copySchemaBits(&after, out.Data, 0, countBit)
			copySchemaBits(&after, out.Data, countBit+4+32*len(tokens), out.Bits)
			if before.BitLen() != after.BitLen() || !bytes.Equal(before.Bytes(), after.Bytes()) {
				t.Fatal("changed identity or unrelated state")
			}
		}
	}
}

func TestPlayerObjectTokensRejectMalformedRecords(t *testing.T) {
	t.Parallel()
	source := nativePlayerObjectRecord(t, 57303, 67, StorySensorKey{0xeaaf16e2, 12, 0})
	mutate := func(bit, width int, value uint64) initialSensorRecord {
		var w SchemaBitWriter
		copySchemaBits(&w, source.Data, 0, bit)
		w.WriteUint(value, width)
		copySchemaBits(&w, source.Data, bit+width, source.Bits)
		return initialSensorRecord{w.Bytes(), w.BitLen()}
	}
	cases := []initialSensorRecord{
		nativePlayerObjectRecord(t, 54890, 6024, StorySensorKey{0x4786c0e0, 12, 5}), // separate initial sensed envelope
		{}, {source.Data, source.Bits - 1}, mutate(1, 1, 0), mutate(74, 3, 5), mutate(318, 4, 9), mutate(source.Bits-1, 1, 1),
	}
	badPadding := initialSensorRecord{append([]byte(nil), source.Data...), source.Bits}
	badPadding.Data[len(badPadding.Data)-1] |= 1
	cases = append(cases, badPadding)
	for i, row := range cases {
		if _, err := replacePlayerObjectTokens(row, nil); err == nil {
			t.Fatalf("accepted malformed %d", i)
		}
	}
	if _, err := replacePlayerObjectTokens(source, make([]uint32, 9)); err == nil {
		t.Fatal("accepted excessive tokens")
	}
}
