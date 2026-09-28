package bap

// Blast's reload handshake is captured. Refinery deliberately reuses that
// lifecycle with its OWN entry baseline, restarting at the console. Lair uses
// generated guard-entry state and authored phase5/map21. Both entry resets are
// reconstruction policies, not recovered retail checkpoint selection.
type devilsCheckpointScenePolicy struct {
	Index            int32
	Hash, Registry   uint32
	ControllerField3 int32
}

func devilsCheckpointPolicy(scene string) (devilsCheckpointScenePolicy, bool) {
	switch scene {
	case "blast":
		return devilsCheckpointScenePolicy{16, 0xf70c9918, 0x634863c2, 4}, true
	case "refinery":
		return devilsCheckpointScenePolicy{152, 0x3b7ef6f6, 0x4c63792c, 1}, true
	case "lair":
		return devilsCheckpointScenePolicy{168, 0x37565730, 0xfe8501fa, 5}, true
	default:
		return devilsCheckpointScenePolicy{}, false
	}
}

func devilsCheckpointPhase(scene, phase string) bool {
	switch scene {
	case "blast":
		return phase == "walker"
	case "lair":
		return phase == "sepiks_guards" || phase == "sepiks"
	case "refinery":
		return phase == "barrier" || phase == "refinery_wave_1" || phase == "refinery_wave_2" || phase == "refinery_wave_3"
	default:
		return false
	}
}

func devilsRefineryCheckpointScene() ([]byte, error) { return generatedDevilsLairScene("aa58dac2") }
