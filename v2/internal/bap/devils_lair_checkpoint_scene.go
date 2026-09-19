package bap

import (
	"fmt"
	"sync"
)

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

// Load the existing first-entry fixture directly, without adding a second
// public fixture alias. The cached baseline is immutable; each call returns its
// own bytes for final live ownership/identity/epoch projection by the adapter.
var devilsRefineryCheckpointBaseline = sync.OnceValues(func() ([]byte, error) {
	fixture, err := loadSelectedAccountBurstFixture(selectedAccountBurstDef{
		name: "checkpoint-refinery-entry", source: "captures/ps3/analysis/20260918-devils-lair/refinery-transition.jsonl",
		conn: 2, frameOrder: 2384, context: 73, responseFrameOrder: 2396,
	})
	if err != nil {
		return nil, err
	}
	var scene []byte
	for _, row := range fixture.Responses {
		if row.RowKind != SASensorAuthUpdate {
			continue
		}
		parsed, err := parseSensorInitializationRecords(row.Body)
		if err != nil {
			return nil, err
		}
		local := false
		for _, r := range parsed.Records {
			if r.Key.Key == 0x4c63792c {
				local = true
				break
			}
		}
		if !local {
			continue
		}
		if scene != nil {
			return nil, fmt.Errorf("multiple refinery checkpoint entry snapshots")
		}
		scene, err = guardianBubbleSnapshot(row.Body, 0x4c63792c)
		if err != nil {
			return nil, err
		}
	}
	if scene == nil {
		return nil, fmt.Errorf("refinery checkpoint entry snapshot unavailable")
	}
	if _, err = checkpointOwnedScene(scene); err != nil {
		return nil, err
	}
	if _, err = checkpointSceneLifecycle(scene, "refinery", false); err != nil {
		return nil, err
	}
	return scene, nil
})

func devilsRefineryCheckpointScene() ([]byte, error) {
	baseline, err := devilsRefineryCheckpointBaseline()
	if err != nil {
		return nil, err
	}
	return append([]byte(nil), baseline...), nil
}
