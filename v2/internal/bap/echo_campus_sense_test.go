package bap

import (
	"encoding/hex"
	"os"
	"reflect"
	"strings"
	"testing"
)

func TestEchoCampusNativeSenseBatch(t *testing.T) {
	t.Parallel()
	// This independent client output crashed the server at the first ordinary
	// Echo Campus boundary. Its family27 schema8080077e repeats one descriptor
	// twice. Provenance is adjacent to the captured body fixture.
	data, err := os.ReadFile("testdata/echo_campus_c06_initial.hex")
	if err != nil {
		t.Fatal(err)
	}
	body, err := hex.DecodeString(strings.TrimSpace(string(data)))
	if err != nil {
		t.Fatal(err)
	}
	update, err := DecodeStorySense(body)
	if err != nil {
		t.Fatal(err)
	}
	if update.Prefix != 0 || len(update.Records) != 166 ||
		update.Records[0].Sensor != (StorySensorKey{0x8e24a7e8, 1, 9}) {
		t.Fatalf("native batch framing lost: prefix=%d records=%d", update.Prefix, len(update.Records))
	}
	arrays := 0
	for _, record := range update.Records {
		if record.Sensor.Variant != 27 {
			continue
		}
		if record.Sensor != (StorySensorKey{0x8e24a7e8, 27, 252 + arrays}) ||
			record.Sequence != 1 || len(record.SchemaFields) != 2 ||
			!reflect.DeepEqual(record.NativeFields, map[int]uint64{0: 0x80000005, 1: 0x80000000}) {
			t.Fatalf("repeated native counter fields lost: %+v", record)
		}
		arrays++
	}
	last := update.Records[len(update.Records)-1]
	if arrays != 3 || last.Sensor != (StorySensorKey{0x8e24a7e8, 27, 254}) || last.Sequence != 1 {
		t.Fatalf("native tail misaligned: arrays=%d last=%+v", arrays, last)
	}
	for size := 0; size < len(body); size++ {
		if _, err := DecodeStorySense(body[:size]); err == nil {
			t.Fatalf("accepted truncated native batch at byte%d", size)
		}
	}
	if _, err := DecodeStorySense(append(append([]byte(nil), body...), 0)); err == nil {
		t.Fatal("accepted an extra trailing byte")
	}
}
