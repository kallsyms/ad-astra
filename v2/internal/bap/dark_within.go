package bap

import "strings"

// June 16, connections 9/10: Dark Within's native startup has the same
// admission phases as Restoration, with its own activity and sensor state.
var darkWithinDirectorSelectionRaw = []byte{0x08, 0xc2, 0x95, 0xf3, 0xcf, 0x0b, 0x10, 0xf4, 0xb3, 0xa6, 0xa4, 0x06}

func (s *Session) darkWithinActive() bool {
	if a := s.missionInstance(); a != nil {
		return a.kind == "dark-within"
	}
	return false
}
func (s *Session) storyFixtureName(name string) string {
	if s.warmindActive() && strings.HasPrefix(name, "restoration-") {
		return "warmind-" + strings.TrimPrefix(name, "restoration-")
	}
	if s.strikeActive() && strings.HasPrefix(name, "restoration-") {
		return "strike-" + strings.TrimPrefix(name, "restoration-")
	}
	if s.darkWithinActive() && strings.HasPrefix(name, "restoration-") {
		return "dark-within-" + strings.TrimPrefix(name, "restoration-")
	}
	return name
}
func init() {
	directorActivityStatusFixtureDefs["dark-within-director"] = directorActivityStatusFixtureDef{name: "dark-within-director", source: restorationFixtureSource, frameOrder: 44723, subtype: DirectorActivitySubtypeDirectorSelection}
	for suffix, frame := range map[string]int{"post-director-1": 44736, "post-director-2": 44737, "prep-1": 44777, "prep-2": 44778, "prep-3": 44780, "prep-4": 44782} {
		name := "dark-within-" + suffix
		resourceFixtureDefs[name] = resourceFixtureDef{name: name, sourcePath: restorationFixtureSource, frameOrder: frame}
	}
	for suffix, pair := range map[string][2]int{
		"setup": {44750, 3}, "heartbeat-1": {44764, 5}, "heartbeat-2": {44766, 7},
		"keepalive-1": {44788, 9}, "keepalive-2": {44795, 10}, "authority-2": {44810, 14}, "authority-3": {44818, 16},
		"keepalive-4": {44824, 18}, "keepalive-5": {44828, 19}, "authority-4": {44840, 22}, "authority-5": {44863, 25},
		"member-7": {44872, 26}, "handoff": {44903, 31}, "member-9": {44940, 32}, "sense-start": {44956, 34},
		"player-ready": {44997, 38}, "steppes-authority-1": {45012, 39}, "steppes-authority-2": {45023, 41},
	} {
		name := "dark-within-" + suffix
		selectedAccountFixtureDefs[name] = selectedAccountBurstDef{name: name, source: restorationFixtureSource, conn: 9, frameOrder: pair[0], context: uint32(pair[1])}
	}
	for suffix, pair := range map[string][2]int{
		"secondary-setup": {44880, 3}, "secondary-init": {44901, 10}, "secondary-sense-ready": {44961, 15},
		"secondary-member-3": {44942, 11}, "secondary-authority-18": {44968, 19}, "secondary-player-ready": {44998, 25},
	} {
		name := "dark-within-" + suffix
		selectedAccountFixtureDefs[name] = selectedAccountBurstDef{name: name, source: restorationFixtureSource, conn: 10, frameOrder: pair[0], context: uint32(pair[1])}
	}
	for suffix, def := range map[string]selectedAccountBurstDef{
		"secondary-admission-peer": {conn: 10, frameOrder: 44894, context: 6, responseFrameOrder: 44895},
		"admission-peer":           {conn: 9, frameOrder: 44859, context: 24, responseFrameOrder: 44862},
		"secondary-authority-18":   {conn: 10, frameOrder: 44968, context: 19, responseFrameOrder: 44970},
		"opening-objective":        {conn: 9, frameOrder: 45033, context: 42, responseFrameOrder: 45035},
		"secondary-steppes-1":      {conn: 10, frameOrder: 45013, context: 27, responseFrameOrder: 45024},
		"secondary-steppes-2":      {conn: 10, frameOrder: 45021, context: 32, responseFrameOrder: 45027},
	} {
		def.name = "dark-within-" + suffix
		def.source = restorationFixtureSource
		selectedAccountFixtureDefs[def.name] = def
	}
}

// The Dark Within publishes its peer before the state-4 acknowledgement.
// Restoration's capture coalesced that response into its later phase.
func darkWithinAdmissionPeer(req SelectedAccountRequest) bool {
	if req.Kind != SAClientAuthoritativeDataUpdate {
		return false
	}
	d, ok := decodeWorldAuthority(req.Marshal()[21:])
	return ok && d.Requested != nil && d.Requested.Ordinal == 56 && d.Requested.Index == 56 &&
		d.Requested.Hash == 0xae62b01b && d.Requested.Kind == 1 && d.Requested.Peer != nil &&
		d.Requested.Peer.Role == 1 && len(d.Requested.Peer.Record) == 78
}
