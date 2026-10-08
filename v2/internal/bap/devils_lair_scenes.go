package bap

const devilsLairHash uint32 = 4227723344

// Authored encounter identity is shared by input ownership, initial admission
// and checkpoint reconstruction. Entry phase is server policy; it does not
// establish retail checkpoint placement or shared-party recovery semantics.
type devilsSceneIdentity struct {
	state          string
	index          int32
	hash, registry uint32
	entryPhase     int32
}

var devilsSceneIdentities = map[string]devilsSceneIdentity{
	"refinery": {state: "aa58dac2", index: 152, hash: 0x3b7ef6f6, registry: 0x4c63792c, entryPhase: 1},
	"blast":    {state: "e54193d4", index: 16, hash: 0xf70c9918, registry: 0x634863c2, entryPhase: 4},
	"lair":     {state: "9c04bad4", index: 168, hash: 0x37565730, registry: 0xfe8501fa, entryPhase: 5},
}

func (s devilsSceneIdentity) checkpointScene() checkpointScenePolicy {
	return checkpointScenePolicy{Index: s.index, Registry: s.registry, EntryPhaseIndex: s.entryPhase}
}
