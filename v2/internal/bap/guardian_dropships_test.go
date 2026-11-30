package bap

import (
	"bufio"
	"os"
	"reflect"
	"testing"
)

func TestGuardianHardwareDropshipAcknowledgments(t *testing.T) {
	t.Parallel()
	path, err := resolveRepoRelativePath(guardianSource)
	if err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	scan := bufio.NewScanner(f)
	scan.Buffer(make([]byte, 4096), 4<<20)
	got := map[string]int{}
	states := map[int]*guardianDropshipState{}
	for scan.Scan() {
		row, err := parseFixtureFrame(scan.Bytes())
		if err != nil {
			t.Fatal(err)
		}
		if row.ID != int(MsgSelectedAccountReq) || row.FrameOrder < 2250 || row.FrameOrder > 2700 {
			continue
		}
		req, err := ParseSelectedAccountRequest(row.Payload)
		if err != nil {
			t.Fatal(err)
		}
		if req.Kind != SAKind06 {
			continue
		}
		in, err := DecodeStorySense(row.Payload[21:])
		if err != nil {
			t.Fatalf("frame%d: %v", row.FrameOrder, err)
		}
		for _, record := range in.Records {
			prefix, _ := guardianDropshipPrefix(record.Sensor)
			if prefix == "" {
				continue
			}
			if states[record.Sensor.Index] == nil {
				states[record.Sensor.Index] = &guardianDropshipState{}
			}
			for _, stage := range states[record.Sensor.Index].observe(record) {
				name := prefix + "-" + stage
				if got[name] == 0 {
					got[name] = row.FrameOrder
				}
			}
		}
	}
	if err := scan.Err(); err != nil {
		t.Fatal(err)
	}
	want := map[string]int{"divide-first-drop": 2333, "divide-first-unloaded": 2358, "divide-first-departure": 2374, "divide-second-drop": 2412, "divide-second-unloaded": 2440, "divide-second-departure": 2460}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
	for _, key := range []StorySensorKey{{0x062dd95d, 2, 5}, {0x9243dffb, 1, 5}, {0x9243dffb, 2, 9}} {
		if effect, _ := guardianDropshipPrefix(key); effect != "" {
			t.Fatalf("unrelated sensor accepted: %v", key)
		}
	}
}

func TestGuardianDropshipEarlyDeparturePathWaitsForPassengers(t *testing.T) {
	t.Parallel()
	var state guardianDropshipState
	// N second ship: C06 frame4369 reports path3 with passengers1;
	// passenger2 follows at4394. The previous stateless gate lost departure.
	for i, raw := range []string{
		"0032487bff60a002a02d0000000972487bff60e002effe0000000c80000001a000000044000001232487bff60e002685410800000236490f7fec1c003d1302100000047c921effd82800f843128000000060",
		"0032487bff60e002e050000000420000009d9243dffb07000f42e0840000015f2487bff60a003a03351a00000000000280",
		"0032487bff60e002effe000000104100000050c921effd838007a14042000000b59243dffb05001d019a0840000000000150",
	} {
		data, _ := decodeEmbeddedHex(raw)
		in, err := DecodeStorySense(data)
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, record := range in.Records {
			if record.Sensor != (StorySensorKey{0x9243dffb, 2, 11}) {
				continue
			}
			found = true
			want := []string{"drop"}
			if i > 0 {
				want = []string{"drop", "unloaded", "departure"}
			}
			if got := state.observe(record); !reflect.DeepEqual(got, want) {
				t.Fatalf("effects %v want %v", got, want)
			}
		}
		if !found {
			t.Fatal("missing ship11 record")
		}
	}
}
