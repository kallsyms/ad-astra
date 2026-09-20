package bap

import "math"

// These area/navpoint transforms and family44 references come from the paired
// 808003e0/808005da arrays in config80cc3b82 (scenario80cb80a8). They are HUD
// targets, never validated player landings. Late marker policy is reconstructed:
// native8420 establishes route kind1; native4142 establishes area kind8.
// See progress_logs/2026-09-20-devils-lair-authored-navigation.md.
type devilsObjectiveWaypoint struct {
	kind      uint64
	mapBubble int32
	target    StorySensorKey
	position  [3]float32
}

func devilsLateWaypoint(name string) *devilsObjectiveWaypoint {
	point := devilsObjectiveWaypoint{mapBubble: 21, target: StorySensorKey{0x3c3ec728, 44, 0}}
	switch name {
	case "phase05.obj_s1_phase05_m1._player_objective":
		point.kind, point.target.Index = 1, 63
		point.position = [3]float32{-2.8700859546661377, -375.455810546875, 25.09902572631836}
	case "phase05.obj_s1_phase05_m2._player_objective":
		point.kind, point.target.Index = 8, 57
		point.position = [3]float32{-20.311582565307617, -383.3960266113281, 24.35576820373535}
	case "phase06.obj_s1_phase06_m1._player_objective":
		point.kind, point.target.Index = 8, 71
		point.position = [3]float32{-35.627098083496094, -398.54638671875, 24.48088264465332}
	default:
		return nil
	}
	return &point
}

// Only schema80802a1b fields0/8 are present. Native route presentation uses
// state3 with a populated marker; retirement uses state0 and ten neutral
// entries, so an old target cannot survive a sparse state-only retirement.
func buildDevilsObjectiveWaypoint(point *devilsObjectiveWaypoint) initialSensorRecord {
	var w SchemaBitWriter
	w.WriteBit(false)
	w.WriteBit(true)
	w.WriteBit(true)
	state := uint64(0)
	if point != nil {
		state = 3
	}
	w.WriteUint(state+1, 3)
	w.WriteUint(0, 7) // fields1..7 absent
	w.WriteBit(true)  // field8 fixed ten-entry array
	ref := func(key StorySensorKey) {
		w.WriteUint(uint64(key.Key), 32)
		w.WriteUint(uint64(key.Variant+1), 7)
		w.WriteUint(uint64(key.Index+32768), 16)
	}
	empty := StorySensorKey{0x811c9dc5, -1, -1}
	for i := range 10 {
		kind, value, target, position := uint64(0), int32(-1), empty, [3]float32{}
		if i == 0 && point != nil {
			kind, value, target, position = point.kind, point.mapBubble, point.target, point.position
		}
		w.WriteUint(kind+1, 5)
		w.WriteUint(1, 3) // decoded mode0
		ref(empty)
		w.WriteUint(uint64(uint32(value)^0x80000000), 32)
		for _, v := range position {
			w.WriteUint(uint64(math.Float32bits(v)), 32)
		}
		ref(target)
	}
	w.WriteUint(0, 7) // fields9..15 absent; no sensed schema
	return initialSensorRecord{Data: w.Bytes(), Bits: w.BitLen()}
}
