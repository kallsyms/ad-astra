package bap

// Blast's reload handshake is captured. Refinery deliberately reuses that
// lifecycle with its OWN entry baseline, restarting at the console. Lair uses
// generated guard-entry state and authored phase5/map21. Both entry resets are
// reconstruction policies, not recovered retail checkpoint selection.
type devilsCheckpointScenePolicy struct {
	Index           int32
	Hash, Registry  uint32
	EntryPhaseIndex int32
}

func devilsCheckpointPolicy(scene string) (devilsCheckpointScenePolicy, bool) {
	identity, ok := devilsSceneIdentities[scene]
	if !ok {
		return devilsCheckpointScenePolicy{}, false
	}
	return devilsCheckpointScenePolicy{identity.index, identity.hash, identity.registry, identity.entryPhase}, true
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

func devilsRefineryCheckpointScene() ([]byte, error) {
	return generatedDevilsLairScene(devilsSceneIdentities["refinery"].state)
}
