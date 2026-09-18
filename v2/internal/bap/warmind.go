package bap

// Warmind native admission: June 16 hardware connections 13/14.
var warmindDirectorSelectionRaw = []byte{0x08, 0xc1, 0x95, 0xf3, 0xcf, 0x0b, 0x10, 0xf4, 0xb3, 0xa6, 0xa4, 0x06}

func (s *Session) warmindActive() bool {
	if a := s.missionInstance(); a != nil {
		return a.kind == "warmind"
	}
	return false
}
func init() {
	directorActivityStatusFixtureDefs["warmind-director"] = directorActivityStatusFixtureDef{name: "warmind-director", source: restorationFixtureSource, frameOrder: 54845, subtype: DirectorActivitySubtypeDirectorSelection}
	for suffix, frame := range map[string]int{"post-director-1": 54858, "post-director-2": 54859, "prep-1": 54903, "prep-2": 54904, "prep-3": 54906, "prep-4": 54908} {
		name := "warmind-" + suffix
		resourceFixtureDefs[name] = resourceFixtureDef{name: name, sourcePath: restorationFixtureSource, frameOrder: frame}
	}
	for suffix, pair := range map[string][2]int{
		"setup": {54872, 3}, "heartbeat-1": {54886, 5}, "heartbeat-2": {54889, 8},
		"keepalive-1": {54914, 10}, "keepalive-2": {54920, 11}, "authority-2": {54933, 15}, "authority-3": {54940, 17},
		"keepalive-4": {54948, 19}, "keepalive-5": {54953, 20}, "authority-4": {54964, 23}, "authority-5": {54987, 26},
		"member-7": {54996, 27}, "handoff": {55028, 32}, "member-9": {55078, 33}, "sense-start": {55082, 35},
		"player-ready": {55122, 39}, "steppes-authority-1": {55139, 40}, "steppes-authority-2": {55150, 42},
	} {
		name := "warmind-" + suffix
		selectedAccountFixtureDefs[name] = selectedAccountBurstDef{name: name, source: restorationFixtureSource, conn: 13, frameOrder: pair[0], context: uint32(pair[1])}
	}
	for suffix, pair := range map[string][2]int{
		"secondary-setup": {55006, 3}, "secondary-init": {55026, 10}, "secondary-sense-ready": {55083, 15},
		"secondary-member-3": {55066, 11}, "secondary-authority-18": {55091, 19}, "secondary-player-ready": {55123, 25},
	} {
		name := "warmind-" + suffix
		selectedAccountFixtureDefs[name] = selectedAccountBurstDef{name: name, source: restorationFixtureSource, conn: 14, frameOrder: pair[0], context: uint32(pair[1])}
	}
	for suffix, def := range map[string]selectedAccountBurstDef{
		"secondary-admission-peer": {conn: 14, frameOrder: 55021, context: 6, responseFrameOrder: 55030},
		"admission-peer":           {conn: 13, frameOrder: 54980, context: 25, responseFrameOrder: 54986},
		"secondary-authority-18":   {conn: 14, frameOrder: 55091, context: 19, responseFrameOrder: 55094},
		"opening-objective":        {conn: 13, frameOrder: 55161, context: 43, responseFrameOrder: 55162},
		"secondary-steppes-1":      {conn: 14, frameOrder: 55135, context: 29, responseFrameOrder: 55146},
		"secondary-steppes-2":      {conn: 14, frameOrder: 55153, context: 33, responseFrameOrder: 55156},
	} {
		def.name = "warmind-" + suffix
		def.source = restorationFixtureSource
		selectedAccountFixtureDefs[def.name] = def
	}
}
