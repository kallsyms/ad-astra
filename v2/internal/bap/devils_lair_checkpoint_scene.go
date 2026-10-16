package bap

import "fmt"

// Blast's reload handshake is captured. Refinery deliberately reuses that
// lifecycle with its OWN entry baseline, restarting at the console. Lair uses
// generated guard-entry state and authored phase5/map21. Both entry resets are
// reconstruction policies, not recovered retail checkpoint selection.
func devilsRefineryCheckpointScene() ([]byte, error) {
	return generatedDevilsLairScene(devilsSceneIdentities["refinery"].state)
}

// Native reset9799/9839 -> resume9866 changes only controller root0 raw1 ->4
// (decoded0 ->3). Keep the callback's own strike variables, scene root3 and opaque
// tail; do not import another activity's controller or captured player records.
func devilsCheckpointSceneLifecycle(body []byte, scene string, resume bool) ([]byte, error) {
	policy, supported := missionCheckpointScene("devils-lair", scene)
	if !supported {
		return nil, fmt.Errorf("unsupported checkpoint scene %q", scene)
	}
	return checkpointSceneLifecycleFor(body, policy, StorySensorKey{storyCommonRegistry, 16, 3}, StorySensorKey{storyCommonRegistry, 34, 1}, resume)
}
