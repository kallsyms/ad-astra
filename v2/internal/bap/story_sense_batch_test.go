package bap

import (
	"os"
	"reflect"
	"testing"
)

func TestSensedStreamEmptyAndTruncatedFraming(t *testing.T) {
	for _, data := range [][]byte{nil, {0}, {0, 0x20}, {0, 0x40}, {0, 0, 0}} {
		if _, err := DecodeStorySense(data); err == nil {
			t.Fatalf("accepted incomplete or invalid framing %x", data)
		}
	}
	update, err := DecodeStorySense([]byte{0, 0})
	if err != nil || len(update.Records) != 0 {
		t.Fatal("empty terminated stream rejected", err)
	}
}

func TestNativeLargeSensedBatchAdmissionAndScope(t *testing.T) {
	// The native client emits all 76 initial Breach encounter observations in
	// one linked C06 stream. This is independent client output, not a server
	// encoder round trip. Provenance is adjacent to the binary fixture.
	body, err := os.ReadFile("testdata/guardian-breach-initial-sense.bin")
	if err != nil {
		t.Fatal(err)
	}
	update, err := DecodeStorySense(body)
	if err != nil {
		t.Fatal(err)
	}
	if update.Prefix != 0 || len(update.Records) != 76 {
		t.Fatalf("initial batch: prefix=%d records=%d", update.Prefix, len(update.Records))
	}
	families := map[int]int{}
	seen := map[StorySensorKey]bool{}
	for _, record := range update.Records {
		if record.Sensor.Key != 0xfc0e45a3 || record.Sequence != 1 || seen[record.Sensor] {
			t.Fatalf("unexpected native identity/sequence: %+v", record)
		}
		seen[record.Sensor] = true
		families[record.Sensor.Variant]++
	}
	if !reflect.DeepEqual(families, map[int]int{1: 30, 2: 45, 3: 1}) || update.Records[64].Sensor != (StorySensorKey{0xfc0e45a3, 2, 82}) {
		t.Fatalf("records lost beyond former limit: %v", families)
	}

	s, join, ctx := startupSession(t, guardianActivity, 42)
	request := NewSelectedAccountRequest(join.ServiceToken, SAKind06, body, 0)
	s.towerBubble.current = &bubbleReference{Index: 113}
	if handled, err := s.handleSelectedAccountCore(ctx, request); !handled || err == nil || len(s.selectedCore.Senses) != 0 {
		t.Fatal("foreign scene observations escaped whole-batch ownership check", handled, err)
	}
	s.towerBubble.current = &bubbleReference{Index: 24}
	if handled, err := s.handleSelectedAccountCore(ctx, request); !handled || err != nil {
		t.Fatal("owned native initial batch rejected", handled, err)
	}
	if len(s.selectedCore.Senses) != 76 || s.selectedCore.Senses[update.Records[75].Sensor].Sequence != 1 {
		t.Fatal("initial observations were not committed completely")
	}
	before := make(map[StorySensorKey]StorySenseRecord, len(s.selectedCore.Senses))
	for key, record := range s.selectedCore.Senses {
		before[key] = record
	}
	request.Body = append(append([]byte(nil), body...), 0)
	if handled, err := s.handleSelectedAccountCore(ctx, request); !handled || err == nil || !reflect.DeepEqual(before, s.selectedCore.Senses) {
		t.Fatal("malformed trailing data changed observations", handled, err)
	}
	for size := 0; size < len(body); size++ {
		if _, err := DecodeStorySense(body[:size]); err == nil {
			t.Fatalf("accepted truncated native stream at byte %d", size)
		}
	}
}

func TestNativeHolderObservationScope(t *testing.T) {
	body, err := os.ReadFile("testdata/guardian-holder-sense.bin")
	if err != nil {
		t.Fatal(err)
	}
	update, err := DecodeStorySense(body)
	if err != nil || len(update.Records) != 1 {
		t.Fatal("holder observation rejected", err)
	}
	record := update.Records[0]
	key := StorySensorKey{0xfc0e45a3, 24, 101}
	if record.Sensor != key || record.Sequence != 1 || record.NativeFields[0] != 0x80000000 || record.NativeFields[1] != 1 {
		t.Fatalf("native holder fields lost: %+v", record)
	}
	s, join, ctx := startupSession(t, guardianActivity, 42)
	request := NewSelectedAccountRequest(join.ServiceToken, SAKind06, body, 0)
	s.towerBubble.current = &bubbleReference{Index: 112}
	if handled, err := s.handleSelectedAccountCore(ctx, request); !handled || err == nil || len(s.selectedCore.Senses) != 0 {
		t.Fatal("holder observation escaped scene scope", handled, err)
	}
	s.towerBubble.current = &bubbleReference{Index: 24}
	if handled, err := s.handleSelectedAccountCore(ctx, request); !handled || err != nil || !reflect.DeepEqual(s.selectedCore.Senses[key], record) {
		t.Fatal("owned holder observation was not retained", handled, err)
	}
	for size := 0; size < len(body); size++ {
		if _, err := DecodeStorySense(body[:size]); err == nil {
			t.Fatalf("accepted truncated holder at byte %d", size)
		}
	}
	request.Body = append(append([]byte(nil), body...), 0)
	if _, err := s.handleSelectedAccountCore(ctx, request); err == nil || !reflect.DeepEqual(s.selectedCore.Senses[key], record) {
		t.Fatal("malformed holder changed retained state", err)
	}
}

func TestCatalogReporterSparseFieldsAndArrayBounds(t *testing.T) {
	// Native descriptor011dcf48 has six optional scalars;0117b070 contains
	// a counted16-entry vector with independently optional32-bit entries.
	// Keep a trailing holder record to verify exact mixed-stream boundaries.
	holder, err := os.ReadFile("testdata/guardian-holder-sense.bin")
	if err != nil {
		t.Fatal(err)
	}
	for _, count := range []int{0, 16, 17} {
		var w SchemaBitWriter
		w.WriteUint(0, 10)
		key := func(family int) {
			w.WriteBit(true)
			w.WriteUint(0x4786c0e0, 32)
			w.WriteUint(uint64(family+1), 7)
			w.WriteUint(32768, 16)
			w.WriteBit(true)
		}
		key(22)
		for i := 0; i < 6; i++ {
			w.WriteBit(i == 0 || i == 5)
			if i == 0 {
				w.WriteUint(0x3fc00000, 32)
			}
			if i == 5 {
				w.WriteUint(0x80000000, 32)
			}
		}
		w.WriteUint(7, 32)
		key(39)
		w.WriteUint(uint64(count), 5)
		for i := 0; i < count; i++ {
			w.WriteBit(i == count-1)
			if i == count-1 {
				w.WriteUint(0, 32)
			}
		}
		w.WriteUint(8, 32)
		for bit := 10; bit < 133; bit++ {
			w.WriteBit(readMSBUintBits(holder, bit, 1) != 0)
		}
		update, err := DecodeStorySense(w.Bytes())
		if count == 17 {
			if err == nil {
				t.Fatal("accepted vector beyond native capacity")
			}
			continue
		}
		if err != nil || len(update.Records) != 3 {
			t.Fatal("mixed reporter batch rejected", count, err)
		}
		scalars, vector, tail := update.Records[0], update.Records[1], update.Records[2]
		if len(scalars.SchemaFields) != 2 || scalars.NativeFields[0] != 0x3fc00000 || scalars.NativeFields[5] != 0x80000000 || scalars.Sequence != 7 {
			t.Fatal("optional reporter scalars were lost or synthesized", scalars)
		}
		fields := vector.SchemaFields[0].Children
		if fields[0].Value != uint64(count) || len(fields[1].Children) != min(count, 1) || vector.Sequence != 8 {
			t.Fatal("sparse vector/sequence lost", vector)
		}
		if count != 0 {
			if _, present := fields[1].Children[count-1]; !present {
				t.Fatal("present zero became absent")
			}
		}
		if tail.Sensor != (StorySensorKey{0xfc0e45a3, 24, 101}) || tail.Sequence != 1 {
			t.Fatal("trailing holder misaligned", tail)
		}
	}
}

func TestCatalogRejectsConflictingOrUnknownSenseSchemas(t *testing.T) {
	holder, monitor, unknown := "8080048a", "808005c3", "deadbeef"
	for _, other := range []*string{&monitor, &unknown} {
		scenes := map[string][]packageSceneDefinition{"test": {{Sensors: []SensorInitialDefinition{
			{Variant: 24, SenseSchema: &holder}, {Variant: 24, SenseSchema: other},
		}}}}
		if _, err := catalogSensedSchemas(scenes); err == nil {
			t.Fatal("accepted invalid sensed schema binding", *other)
		}
	}
}
