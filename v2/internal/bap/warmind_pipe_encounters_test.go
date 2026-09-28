package bap

import (
	"bufio"
	"context"
	"encoding/hex"
	"fmt"
	"os"
	"sort"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestWarmindPipeEncounterNativeSequence(t *testing.T) {
	bindings, err := warmindBindings()
	if err != nil {
		t.Fatal(err)
	}
	for name, key := range map[string]StorySensorKey{"pipe_spawn02": {0x85639451, 28, 49}, "pipe_room02a": {0x85639451, 1, 13}, "pipe_room02b": {0x85639451, 1, 15}} {
		if bindings[name].key != key {
			t.Fatalf("package binding%s %+v", name, bindings[name])
		}
	}
	ctx := context.Background()
	i, err := game.OpenDefinition(ctx, "pipe-native", "owner", game.WarmindDefinition(), nil)
	if err != nil {
		t.Fatal(err)
	}
	serial := 0
	send := func(kind string, data map[string]any) {
		serial++
		if err := i.Dispatch(ctx, game.Event{ID: fmt.Sprint(serial), Type: kind, Data: data}); err != nil {
			t.Fatal(err)
		}
	}
	interact := func(name string) {
		for _, d := range []map[string]any{{"sensor": name}, {"incident": 2934}, {"incident": 2805}} {
			send("interaction.evidence", d)
		}
	}
	send("activity.ready", nil)
	interact("sparrow_link")
	send("sensor.signal", map[string]any{"sensor": "shore_arrival"})
	interact("amplifier_ship")
	interact("amplifier_coast")
	f, err := os.Open("../../../captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	scan := bufio.NewScanner(f)
	scan.Buffer(make([]byte, 4096), 4<<20)
	type input struct {
		frame int
		event game.Event
	}
	var inputs []input
	for scan.Scan() {
		row, err := parseFixtureFrame(scan.Bytes())
		if err != nil {
			t.Fatal(err)
		}
		if row.ID != 8 || row.FrameOrder < 58532 || row.FrameOrder > 58623 {
			continue
		}
		req, err := ParseSelectedAccountRequest(row.Payload)
		if err != nil || req.Kind != SAKind06 {
			continue
		}
		in, err := DecodeStorySense(row.Payload[21:])
		if err != nil {
			t.Fatalf("native frame%d: %v", row.FrameOrder, err)
		}
		for _, r := range in.Records {
			if event, ok := warmindPipeEncounterEvent(1, "infiltrate_skywatch", bindings, r); ok {
				inputs = append(inputs, input{row.FrameOrder, event})
			}
		}
	}
	if err := scan.Err(); err != nil {
		t.Fatal(err)
	}
	sort.SliceStable(inputs, func(a, b int) bool { return inputs[a].frame < inputs[b].frame })
	activations := func(name string) int {
		n := 0
		for _, c := range i.Snapshot().Pending {
			if c.Objective == name {
				n++
			}
		}
		return n
	}
	monitorSeen, clearA, clearB := false, false, false
	for _, in := range inputs {
		if err := i.Dispatch(ctx, in.event); err != nil {
			t.Fatal(err)
		}
		if in.frame == 58532 {
			monitorSeen = true
			if activations("warmind_pipe_room02") != 1 {
				t.Fatal("native monitor did not activate room")
			}
		}
		if in.frame < 58581 && activations("warmind_pipe_reinforcement") != 0 {
			t.Fatal("premature reinforcement")
		}
		if in.frame == 58581 && in.event.Data["state"] == uint64(2) {
			if in.event.Data["sensor"] == "pipe_room02a" {
				clearA = true
			}
			if in.event.Data["sensor"] == "pipe_room02b" {
				clearB = true
			}
		}
	}
	if !monitorSeen || !clearA || !clearB || activations("warmind_pipe_room02") != 1 || activations("warmind_pipe_reinforcement") != 1 {
		t.Fatalf("incomplete native sequence %v %v %v %+v", monitorSeen, clearA, clearB, i.Snapshot())
	}
	// Re-delivery uses stable endpoint/sequence IDs and cannot add commands.
	for _, in := range inputs {
		if err := i.Dispatch(ctx, in.event); err != nil {
			t.Fatal(err)
		}
	}
	if activations("warmind_pipe_room02") != 1 || activations("warmind_pipe_reinforcement") != 1 {
		t.Fatal("duplicate native effects")
	}
}

func TestWarmindPipeEncounterAdmission(t *testing.T) {
	bindings, err := warmindBindings()
	if err != nil {
		t.Fatal(err)
	}
	base := StorySenseRecord{Sensor: bindings["pipe_spawn02"].key, Sequence: 1, NativeFields: map[int]uint64{0: 1, 1: 1, 2: 0x80000001, 3: 0x80000000}}
	for _, tc := range []struct {
		name  string
		role  int
		phase string
		r     StorySenseRecord
		want  bool
	}{
		{"owned", 1, "infiltrate_skywatch", base, true}, {"source", 4, "infiltrate_skywatch", base, false}, {"early", 1, "scan_amplifiers", base, false}, {"late", 1, "defend_wave_1", base, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, ok := warmindPipeEncounterEvent(tc.role, tc.phase, bindings, tc.r)
			if ok != tc.want {
				t.Fatal(ok)
			}
		})
	}
	for _, change := range []func(*StorySenseRecord){func(r *StorySenseRecord) { r.Sensor.Index = 50 }, func(r *StorySenseRecord) { r.Sensor.Key++ }, func(r *StorySenseRecord) { r.Sequence = 0 }, func(r *StorySenseRecord) { r.NativeFields = nil }, func(r *StorySenseRecord) { r.NativeFields = map[int]uint64{0: 1, 1: 1, 2: 0x80000001} }} {
		r := base
		change(&r)
		if _, ok := warmindPipeEncounterEvent(1, "infiltrate_skywatch", bindings, r); ok {
			t.Fatal("accepted foreign/incomplete monitor")
		}
	}
	for _, name := range []string{"pipe_room02a", "pipe_room02b"} {
		r := StorySenseRecord{Sensor: bindings[name].key, Sequence: 3}
		if _, ok := warmindPipeEncounterEvent(1, "infiltrate_skywatch", bindings, r); ok {
			t.Fatal("absent field7 accepted")
		}
		r.NativeFields = map[int]uint64{7: 3}
		if _, ok := warmindPipeEncounterEvent(1, "infiltrate_skywatch", bindings, r); !ok {
			t.Fatal("native present rejected")
		}
	}
}

func TestWarmindPipeEncounterProjectionRows(t *testing.T) {
	for _, tc := range []struct {
		name        string
		frame, size int
		indices     []int
	}{
		{"warmind_pipe_room02", 58536, 80, []int{13, 15}},
		{"warmind_pipe_reinforcement", 58597, 50, []int{16}},
	} {
		rows := storyObjectiveRows["encounter.activate/"+tc.name]
		if len(rows) != 1 || rows[0] != (storyProjectionRow{1, tc.frame, tc.size}) {
			t.Fatal(rows)
		}
		parsed, err := parseSensorInitializationRecords(nativeInitialFrameForReplacement(t, tc.frame, tc.size))
		if err != nil {
			t.Fatal(err)
		}
		var indices []int
		for _, r := range parsed.Records {
			if keepLiveMissionEffect(r.Key) {
				if r.Key.Key != 0x85639451 || r.Key.Variant != 1 {
					t.Fatal("unrelated projected record", r.Key)
				}
				indices = append(indices, r.Key.Index)
			}
		}
		if fmt.Sprint(indices) != fmt.Sprint(tc.indices) {
			t.Fatalf("native effect roster%v want%v", indices, tc.indices)
		}
	}
}

func TestWarmindMonitorNativeCodecBounds(t *testing.T) {
	var bodies [][]byte
	for i, raw := range []string{"0030ac728a27600c7c0000000c0000000000000008", "0030ac728a27600c64000000040000000000000010"} {
		body, _ := hex.DecodeString(raw)
		bodies = append(bodies, body)
		in, err := DecodeStorySense(body)
		if err != nil || len(in.Records) != 1 {
			t.Fatal(in, err)
		}
		r := in.Records[0]
		want := uint64(1 - i)
		if r.Sensor != (StorySensorKey{0x85639451, 28, 49}) || r.Sequence != uint32(i+1) || r.NativeFields[0] != want || r.NativeFields[1] != want || r.NativeFields[2] != 0x80000000+want || r.NativeFields[3] != 0x80000000 {
			t.Fatal(r)
		}
		for n := 0; n < len(body); n++ {
			if _, err := DecodeStorySense(body[:n]); err == nil {
				t.Fatalf("accepted truncation%d", n)
			}
		}
		absent := append([]byte(nil), body...)
		writeMSBUintBits(absent, 66, 1, 0)
		if _, err := DecodeStorySense(absent); err == nil {
			t.Fatal("accepted absent monitor state")
		}
	}
	var w SchemaBitWriter
	w.WriteUint(0, 10)
	for _, body := range bodies {
		for bit := 10; bit < 165; bit++ {
			w.WriteBit(bitAt(body, bit) != 0)
		}
	}
	w.WriteBit(false)
	in, err := DecodeStorySense(w.Bytes())
	if err != nil || len(in.Records) != 2 || in.Records[1].Sequence != 2 {
		t.Fatal("coalesced monitor framing", in, err)
	}
}
