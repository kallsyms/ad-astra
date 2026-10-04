package bap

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
