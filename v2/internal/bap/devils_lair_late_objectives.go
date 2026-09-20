package bap

import "fmt"

// Late objectives use the native completed presentation shape: state3 plus
// field8 waypoints (8420), or state0 plus neutral waypoints on retirement
// (8735). The bindings and locations are authored; their late activation
// policy remains reconstructed without a captured Walker victory/Sepiks end.
func devilsLairLateObjective(command string) ([]byte, bool, error) {
	type change struct {
		name  string
		state uint64
	}
	var changes []change
	switch command {
	case "objective.retire/devils_lair_approach":
		changes = []change{{"phase00.obj_s1_phase00_m1._player_objective", 0}, {"phase01.obj_s1_phase01_m1._player_objective", 0}, {"phase01.obj_s1_phase01_m2._player_objective", 0}}
	case "objective.complete/devils_lair_walker":
		changes = []change{{"phase04.obj_s1_phase04_m1._player_objective", 0}}
	case "objective.activate/devils_lair_reach_lair":
		changes = []change{{"phase05.obj_s1_phase05_m1._player_objective", 2}}
	case "objective.activate/devils_lair_sepiks_guards":
		changes = []change{{"phase05.obj_s1_phase05_m1._player_objective", 0}, {"phase05.obj_s1_phase05_m2._player_objective", 2}}
	case "objective.activate/devils_lair_sepiks":
		changes = []change{{"phase05.obj_s1_phase05_m2._player_objective", 0}, {"phase06.obj_s1_phase06_m1._player_objective", 2}}
	case "objective.complete/devils_lair_sepiks":
		changes = []change{{"phase06.obj_s1_phase06_m1._player_objective", 0}}
	default:
		return nil, false, nil
	}
	scene, err := devilsLairSepiksSceneDefinition()
	if err != nil {
		return nil, true, err
	}
	var w SchemaBitWriter
	w.WriteUint(0, 8)
	w.WriteBit(false)
	w.WriteUint(0, 32)
	w.WriteBit(false)
	for _, c := range changes {
		def, err := scene.sensorNamed("3c3ec728", c.name, 32)
		if err != nil {
			return nil, true, err
		}
		if def.AuthSchema == nil || *def.AuthSchema != "80802a1b" || def.SenseSchema != nil {
			return nil, true, fmt.Errorf("unsupported strike objective schema")
		}
		key, err := def.sensorKey()
		if err != nil {
			return nil, true, err
		}
		var point *devilsObjectiveWaypoint
		if c.state != 0 {
			point = devilsLateWaypoint(c.name)
			if point == nil {
				return nil, true, fmt.Errorf("missing authored strike waypoint: %s", c.name)
			}
		}
		r := buildDevilsObjectiveWaypoint(point)
		w.WriteBit(true)
		w.WriteUint(uint64(key.Key), 32)
		w.WriteUint(uint64(key.Variant+1), 7)
		w.WriteUint(uint64(key.Index+32768), 16)
		w.WriteUint(uint64(r.Bits), 32)
		writeOpaqueBits(&w, r.Data, r.Bits)
	}
	w.WriteBit(false)
	return w.Bytes(), true, nil
}
