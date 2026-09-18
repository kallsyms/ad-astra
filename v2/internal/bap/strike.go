package bap

import (
	"bytes"
	"encoding/binary"
	"strings"
)

// The transport setup rewriter does not replace all investment identity fields
// in legacy scene rows. Bind the solo fixture's self slot and sensed character
// key to C03, just as shared Tower's initial host bootstrap does.
func projectStrikeIdentity(response SelectedAccountResponse, joinData []byte) SelectedAccountResponse {
	if len(joinData) < 52 {
		return response
	}
	var capturedKey [8]byte
	binary.BigEndian.PutUint64(capturedKey[:], selectedCharacterResourceKey)
	if response.RowKind == SAReplicateMembership {
		if m, ok := decodeTowerMembership(response.Body); ok && len(m.Slots[0].Identity) == 40 {
			copy(m.Slots[0].Identity[:32], joinData[12:44])
			response.Body = m.marshal()
		}
	}
	if response.RowKind == SASensorAuthUpdate && !bytes.Equal(capturedKey[:], joinData[36:44]) {
		response.Body = append([]byte(nil), response.Body...)
		replaceAllEqualLengthBits(response.Body, capturedKey[:], joinData[36:44])
	}
	return response
}

// July 29 hardware: sixty seconds of solo matchmaking followed by a native
// Devils' Lair launch. These fixtures stop at arrival; they contain no mission
// completion, inventory awards, or scripted combat progression.
const strikeFixtureSource = "captures/ps3/analysis/20260914-strike-matchmaking/devils-lair-startup.jsonl"
const devilsLairHash uint32 = 4227723344

var devilsLairSelection = []byte{0x08, 0xd0, 0xe0, 0xf7, 0xdf, 0x0f, 0x10, 0x87, 0xba, 0x8b, 0xa8, 0x0f}

func (s *Session) strikeActive() bool {
	a := s.missionInstance()
	return a != nil && a.kind == "devils-lair"
}

func init() {
	directorActivityStatusFixtureDefs["strike-director"] = directorActivityStatusFixtureDef{name: "strike-director", source: strikeFixtureSource, frameOrder: 1650, subtype: DirectorActivitySubtypeDirectorSelection}
	for suffix, frame := range map[string]int{"post-director-1": 1660, "post-director-2": 1661, "prep-1": 1770, "prep-2": 1771, "prep-3": 1773, "prep-4": 1775} {
		name := "strike-" + suffix
		resourceFixtureDefs[name] = resourceFixtureDef{name: name, sourcePath: strikeFixtureSource, frameOrder: frame}
	}
	for suffix, p := range map[string][3]int{
		"setup": {1738, 3, 0}, "heartbeat-1": {1752, 5, 0}, "heartbeat-2": {1755, 8, 0},
		"authority-2": {1804, 15, 0}, "authority-3": {1814, 17, 0}, "authority-4": {1850, 23, 0},
		"admission-peer": {1864, 25, 0}, "authority-5": {1869, 26, 0}, "member-7": {1877, 27, 0},
		"peer-confirm":     {1903, 30, 1904},
		"rocketyard-ready": {2086, 46, 2089}, "rocketyard-clear": {2163, 53, 2165},
		"handoff": {1907, 32, 0}, "member-9": {1925, 33, 0}, "sense-start": {1954, 35, 1963}, "player-ready": {2069, 45, 0},
	} {
		name := "strike-" + suffix
		selectedAccountFixtureDefs[name] = selectedAccountBurstDef{name: name, source: strikeFixtureSource, conn: 2, frameOrder: p[0], context: uint32(p[1]), responseFrameOrder: p[2]}
	}
	for suffix, p := range map[string][3]int{
		"secondary-setup": {1885, 3, 0}, "secondary-admission-peer": {1900, 6, 0},
		"secondary-init": {1909, 10, 0}, "secondary-member-3": {1951, 11, 0},
		"secondary-rocketyard-ready": {2083, 70, 2093}, "secondary-rocketyard-clear": {2168, 128, 2176},
		"secondary-sense-ready": {1964, 15, 1966}, "secondary-authority-18": {1976, 29, 1980}, "secondary-player-ready": {2070, 68, 0},
	} {
		name := "strike-" + suffix
		selectedAccountFixtureDefs[name] = selectedAccountBurstDef{name: name, source: strikeFixtureSource, conn: 3, frameOrder: p[0], context: uint32(p[1]), responseFrameOrder: p[2]}
	}
}

func strikeAdmissionPeer(req SelectedAccountRequest) bool {
	if req.Kind != SAClientAuthoritativeDataUpdate {
		return false
	}
	d, ok := decodeWorldAuthority(req.Marshal()[21:])
	return ok && d.Requested != nil && d.Requested.Ordinal == 160 && d.Requested.Index == 160 && d.Requested.Hash == 0x70808b57 && d.Requested.Peer != nil && d.Requested.Peer.Role == 1 && len(d.Requested.Peer.Record) == 78
}

func strikeInsertion(ref *worldReference) bool {
	return ref != nil && ref.Ordinal == 160 && ref.Index == 160 && ref.Hash == 0x70808b57
}

// Reuse the decoded admission state machine, substituting only this activity's
// captured state. The secondary starts in the Rocketyard rather than Steppes.
func (s *Session) strikePhase(req SelectedAccountRequest, name string) string {
	if !s.strikeActive() {
		return name
	}
	if s.restorationSocket == 1 {
		if name == "restoration-handoff" {
			name = ""
		}
		if s.storyStartupHandoffRequest(req, 160, 0x70808b57) {
			return "restoration-handoff"
		}
	}
	if req.Kind == SAClientAuthoritativeDataUpdate {
		d, ok := decodeWorldAuthority(req.Marshal()[21:])
		if ok && d.Requested != nil && d.Requested.Peer == nil {
			phase := ""
			if len(req.Body) == 13 && d.Requested.Ordinal == 96 && d.Requested.Index == 96 && d.Requested.Hash == 0xf2131e8b {
				phase = "rocketyard-ready"
			}
			if len(req.Body) == 12 && d.Requested.Ordinal == -1 && d.Requested.Index == -1 && d.Requested.Hash == EmptyDefinitionHash {
				phase = "rocketyard-clear"
			}
			if phase != "" {
				if s.restorationSocket == 2 {
					phase = "secondary-" + phase
				}
				return "strike-" + phase
			}
		}
	}
	if strings.Contains(name, "keepalive") || strings.Contains(name, "steppes") || name == "restoration-opening-objective" {
		return ""
	}
	if name == "restoration-authority-2" || name == "restoration-authority-3" {
		d, ok := decodeWorldAuthority(req.Marshal()[21:])
		if !ok || (!strikeInsertion(d.Current) && !strikeInsertion(d.Requested)) {
			return ""
		}
	}
	if strikeAdmissionPeer(req) {
		if s.restorationSocket == 1 {
			return "strike-admission-peer"
		}
		return "strike-secondary-admission-peer"
	}
	if s.restorationSocket == 1 {
		if req.Kind == SAClientAuthoritativeDataUpdate {
			d, ok := decodeWorldAuthority(req.Marshal()[21:])
			if ok && strikeInsertion(d.Requested) && d.Requested.Peer != nil && d.Requested.Peer.Role == 2 && len(d.Requested.Peer.Record) == 78 {
				return "strike-peer-confirm"
			}
		}
		// Native acks may combine membership revisions9 and10. Admission is
		// complete in either case; exact equality with9 loses the next wave.
		if req.Kind == SAMembershipAcknowledgement {
			schema := req.Marshal()[21:]
			if len(schema) == 4 && binary.BigEndian.Uint32(schema) >= 9 {
				return "restoration-member-9"
			}
		}
	}
	if s.restorationSocket == 2 && req.Kind == SAKind06 {
		s.mu.Lock()
		ready := s.restorationSent["restoration-secondary-init"] && !s.restorationSent["restoration-secondary-sense-ready"]
		s.mu.Unlock()
		schema := req.Marshal()[21:]
		if ready && len(schema) > 0 && schema[0]&0x80 == 0 &&
			(restorationSenseKey(schema, 0x3d2fa81a, 1, 19) || restorationSenseKey(schema, 0xf447f610, 1, 12)) {
			return "restoration-secondary-sense-ready"
		}
	}
	return name
}
