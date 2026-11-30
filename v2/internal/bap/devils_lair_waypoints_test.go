package bap

import (
	"bytes"
	"math"
	"testing"
)

func TestDevilsObjectiveWaypointsMatchNativeWire(t *testing.T) {
	t.Parallel()
	cache, err := devilsLairProjectionCache()
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		frame, index int
		point        *devilsObjectiveWaypoint
	}{
		{8420, 19, &devilsObjectiveWaypoint{1, 19, StorySensorKey{0x3c3ec728, 44, 86}, [3]float32{60.171974182128906, -187.7069091796875, 8.058015823364258}}},
		{4142, 9, &devilsObjectiveWaypoint{8, 19, StorySensorKey{0x3c3ec728, 44, 55}, [3]float32{28.980728149414062, -132.450927734375, 9.499259948730469}}},
		{8735, 19, nil},
	} {
		var native *initialSensorRecord
		for key, row := range cache.rows {
			if key.frame != tc.frame || key.role != 1 {
				continue
			}
			records, err := readInitialSensorRecords(row.Body)
			if err != nil {
				t.Fatal(err)
			}
			if r, ok := records[StorySensorKey{0x3c3ec728, 32, tc.index}]; ok {
				copy := r
				native = &copy
			}
		}
		if native == nil {
			t.Fatalf("native frame%d objective%d absent", tc.frame, tc.index)
		}
		state := PlayerObjectiveState{Waypoints: objectiveWaypoints()}
		if tc.point != nil {
			p := tc.point
			state.Phase = 3
			state.Waypoints = objectiveWaypoints(ObjectiveWaypoint{Kind: int8(p.kind), MapBubble: p.mapBubble, Source: nullSensorReference(), Target: SensorReference{p.target.Key, int8(p.target.Variant), int16(p.target.Index)}, Position: p.position})
		}
		got, err := state.record(false)
		if err != nil {
			t.Fatal(err)
		}
		if got.Bits != native.Bits || !bytes.Equal(got.Data, native.Data) {
			t.Fatalf("frame%d differs: generated%d native%d", tc.frame, got.Bits, native.Bits)
		}
	}
}

func TestDevilsLateWaypointAuthoredGeometryAndRetirement(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name  string
		index int
		kind  uint64
		xyz   [3]uint32
	}{
		{"phase05.obj_s1_phase05_m1._player_objective", 63, 1, [3]uint32{0xc037af7d, 0xc3bbba58, 0x41c8cace}},
		{"phase05.obj_s1_phase05_m2._player_objective", 57, 8, [3]uint32{0xc1a27e1f, 0xc3bfb2b1, 0x41c2d89d}},
		{"phase06.obj_s1_phase06_m1._player_objective", 71, 8, [3]uint32{0xc20e8226, 0xc3c745f0, 0x41c3d8d9}},
	} {
		point := devilsLateWaypoint(tc.name)
		if point == nil || point.target != (StorySensorKey{0x3c3ec728, 44, tc.index}) || point.mapBubble != 21 || point.kind != tc.kind {
			t.Fatal("authored binding", tc.name)
		}
		for i, bits := range tc.xyz {
			if math.Float32bits(point.position[i]) != bits {
				t.Fatal("authored transform", tc.name)
			}
		}
		commands, handled, err := devilsLairLateCommands(map[string]string{"phase05.obj_s1_phase05_m1._player_objective": "objective.activate/devils_lair_reach_lair", "phase05.obj_s1_phase05_m2._player_objective": "objective.activate/devils_lair_sepiks_guards", "phase06.obj_s1_phase06_m1._player_objective": "objective.activate/devils_lair_sepiks"}[tc.name])
		if err != nil || !handled {
			t.Fatal(err)
		}
		var r initialSensorRecord
		for _, command := range commands {
			if command.Name == tc.name {
				r, err = missionCommandRecord(command.State, false)
				if err != nil {
					t.Fatal(err)
				}
			}
		}
		if r.Bits != 2481 || readMSBUintBits(r.Data, 3, 3) != 4 || readMSBUintBits(r.Data, 14, 5) != tc.kind+1 || readMSBUintBits(r.Data, 77, 32) != 0x80000015 {
			t.Fatal("active waypoint fields", tc.name)
		}
		// Exact source and target refs; no captured player/actor identity.
		if readMSBUintBits(r.Data, 22, 32) != 0x811c9dc5 || readMSBUintBits(r.Data, 205, 32) != 0x3c3ec728 || readMSBUintBits(r.Data, 237, 7) != 45 || readMSBUintBits(r.Data, 244, 16) != uint64(tc.index+32768) {
			t.Fatal("waypoint reference", tc.name)
		}
		neutral, err := (PlayerObjectiveState{Waypoints: objectiveWaypoints()}).record(false)
		if err != nil {
			t.Fatal(err)
		}
		for bit := 260; bit < r.Bits; bit++ {
			if bitAt(r.Data, bit) != bitAt(neutral.Data, bit) {
				t.Fatal("non-neutral trailing waypoint", tc.name, bit)
			}
		}
	}
	if devilsLateWaypoint("unknown") != nil {
		t.Fatal("unknown objective invented")
	}
	// Retirement must overwrite all ten entries, including a previously active
	// first entry; native8735 byte comparison above anchors the neutral template.
	records := devilsLatePolicyRecords(t, &selectedAccountCore{Catalog: "devils-lair"}, "objective.complete/devils_lair_sepiks")
	r := records[StorySensorKey{0x3c3ec728, 32, 34}]
	if readMSBUintBits(r.Data, 3, 3) != 1 {
		t.Fatal("retired state")
	}
	for i := range 10 {
		off := 14 + i*246
		if readMSBUintBits(r.Data, off, 5) != 1 || readMSBUintBits(r.Data, off+63, 32) != 0x7fffffff || readMSBUintBits(r.Data, off+191, 32) != 0x811c9dc5 {
			t.Fatal("retirement retains target", i)
		}
	}
}
