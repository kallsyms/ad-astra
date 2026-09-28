package bap

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"fmt"
	"os"

	"github.com/kallsyms/ad-astra/internal/wire"
)

// Historical evidence readers are deliberately excluded from serving builds.
const (
	activityStateFixtureSource = "captures/ps3/traffic/20260609-154432/decrypted/decrypted_bap.jsonl"
	directorFixtureRestoration = "restoration-director"

	DirectorFixtureTowerSoloSubtype4          = "tower-solo-gold-director-subtype-4-selection"
	DirectorFixtureMoonDarkBeyondSubtype4     = "moon-dark-beyond-20260616-director-subtype-4-selection"
	DirectorFixtureMarsExclusionZoneSubtype4  = "mars-exclusion-zone-20260730-director-subtype-4-selection"
	DirectorFixtureCosmodromePatrolSubtype4   = "cosmodrome-patrol-20260730-director-subtype-4-selection"
	DirectorFixtureWorldMissionSubtype4       = "venus-20260728-world-mission-director-subtype-4-selection"
	DirectorFixtureVenusPeerReservationStatus = "venus-20260728-director-peer-reservation-status"

	ActivityStateFixtureHardware20260609PeerOne = "hardware-20260609-activity-state-peer-1"
)

type ActivityStateFixture struct {
	Name       string
	SourcePath string
	FrameOrder int
	Context    uint32
	State      ActivityStateIPv4
}

type DirectorActivityStatusFixture struct {
	Name       string
	SourcePath string
	FrameOrder int
	Subtype    DirectorActivitySubtype
	Payload    []byte
}

type directorActivityStatusFixtureDef struct {
	name       string
	source     string
	frameOrder int
	subtype    DirectorActivitySubtype
}

type activityStateFixtureDef struct {
	name       string
	source     string
	frameOrder int
}

var directorActivityStatusFixtureDefs = map[string]directorActivityStatusFixtureDef{
	DirectorFixtureTowerSoloSubtype4: {
		name:       DirectorFixtureTowerSoloSubtype4,
		source:     towerSoloGoldFixtureSource,
		frameOrder: 227,
		subtype:    DirectorActivitySubtypeDirectorSelection,
	},
	DirectorFixtureMoonDarkBeyondSubtype4: {
		name:       DirectorFixtureMoonDarkBeyondSubtype4,
		source:     moonDarkBeyondFixtureSource,
		frameOrder: 246,
		subtype:    DirectorActivitySubtypeDirectorSelection,
	},
	DirectorFixtureMarsExclusionZoneSubtype4: {
		name:       DirectorFixtureMarsExclusionZoneSubtype4,
		source:     marsExclusionFixtureSource,
		frameOrder: 37912,
		subtype:    DirectorActivitySubtypeDirectorSelection,
	},
	DirectorFixtureCosmodromePatrolSubtype4: {
		name:       DirectorFixtureCosmodromePatrolSubtype4,
		source:     marsExclusionFixtureSource,
		frameOrder: 13451,
		subtype:    DirectorActivitySubtypeDirectorSelection,
	},
	DirectorFixtureWorldMissionSubtype4: {
		name:       DirectorFixtureWorldMissionSubtype4,
		source:     venusMissionFixtureSource,
		frameOrder: 13785,
		subtype:    DirectorActivitySubtypeDirectorSelection,
	},
	DirectorFixtureVenusPeerReservationStatus: {
		name:       DirectorFixtureVenusPeerReservationStatus,
		source:     venusMissionFixtureSource,
		frameOrder: 14102,
		subtype:    DirectorActivitySubtypePeerReservation,
	},
}

var activityStateFixtureDefs = map[string]activityStateFixtureDef{
	ActivityStateFixtureHardware20260609PeerOne: {
		name:       ActivityStateFixtureHardware20260609PeerOne,
		source:     activityStateFixtureSource,
		frameOrder: 723,
	},
}

func LoadDirectorActivityStatusFixture(name string) (DirectorActivityStatusFixture, bool, error) {
	def, ok := directorActivityStatusFixtureDefs[name]
	if !ok {
		return DirectorActivityStatusFixture{}, false, fmt.Errorf("unknown director/activity fixture %q", name)
	}
	path, err := resolveRepoRelativePath(def.source)
	if err != nil {
		if os.IsNotExist(err) {
			return DirectorActivityStatusFixture{}, false, nil
		}
		return DirectorActivityStatusFixture{}, false, err
	}
	file, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return DirectorActivityStatusFixture{}, false, nil
		}
		return DirectorActivityStatusFixture{}, false, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 64*1024), 8*1024*1024)
	for lineNo := 1; scanner.Scan(); lineNo++ {
		row, err := parseFixtureFrame(scanner.Bytes())
		if err != nil {
			return DirectorActivityStatusFixture{}, false, fmt.Errorf("%s:%d: %w", def.source, lineNo, err)
		}
		if row.Kind != "bap_frame" || row.ID != int(MsgDirectorActivityResp) || row.FrameOrder != def.frameOrder {
			continue
		}
		subtype, ok := DirectorActivityStatusSubtype(row.Payload)
		if !ok || subtype != def.subtype {
			return DirectorActivityStatusFixture{}, false, fmt.Errorf("director/activity fixture %q subtype = %d, want %d", def.name, subtype, def.subtype)
		}
		return DirectorActivityStatusFixture{
			Name:       def.name,
			SourcePath: def.source,
			FrameOrder: def.frameOrder,
			Subtype:    def.subtype,
			Payload:    append([]byte(nil), row.Payload...),
		}, true, nil
	}
	if err := scanner.Err(); err != nil {
		return DirectorActivityStatusFixture{}, false, err
	}
	return DirectorActivityStatusFixture{}, false, fmt.Errorf("director/activity fixture %q frame_order=%d not found in %s", def.name, def.frameOrder, def.source)
}

func LoadActivityStateFixture(name string) (ActivityStateFixture, bool, error) {
	if name == "" {
		name = ActivityStateFixtureHardware20260609PeerOne
	}
	def, ok := activityStateFixtureDefs[name]
	if !ok {
		return ActivityStateFixture{}, false, fmt.Errorf("unknown activity-state fixture %q", name)
	}
	path, err := resolveRepoRelativePath(def.source)
	if err != nil {
		if os.IsNotExist(err) {
			return ActivityStateFixture{}, false, nil
		}
		return ActivityStateFixture{}, false, err
	}
	file, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return ActivityStateFixture{}, false, nil
		}
		return ActivityStateFixture{}, false, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 64*1024), 8*1024*1024)
	for lineNo := 1; scanner.Scan(); lineNo++ {
		row, err := parseFixtureFrame(scanner.Bytes())
		if err != nil {
			return ActivityStateFixture{}, false, fmt.Errorf("%s:%d: %w", def.source, lineNo, err)
		}
		if row.Kind != "bap_frame" || row.ID != int(MsgActivityState) || row.FrameOrder != def.frameOrder {
			continue
		}
		state, err := ParseActivityStateIPv4(row.Payload)
		if err != nil {
			return ActivityStateFixture{}, false, fmt.Errorf("%s:%d activity-state: %w", def.source, lineNo, err)
		}
		if state.Report.PeerKeyLength != 0x24 || state.ModePrefix != 0x0c02 {
			return ActivityStateFixture{}, false, fmt.Errorf("activity-state fixture %q failed marker validation", def.name)
		}
		return ActivityStateFixture{
			Name:       def.name,
			SourcePath: def.source,
			FrameOrder: def.frameOrder,
			Context:    row.Context,
			State:      state,
		}, true, nil
	}
	if err := scanner.Err(); err != nil {
		return ActivityStateFixture{}, false, err
	}
	return ActivityStateFixture{}, false, fmt.Errorf("activity-state fixture %q frame_order=%d not found in %s", def.name, def.frameOrder, def.source)
}

func init() {
	directorActivityStatusFixtureDefs["guardian-director"] = directorActivityStatusFixtureDef{name: "guardian-director", source: guardianSource, frameOrder: 459, subtype: DirectorActivitySubtypeDirectorSelection}
	directorActivityStatusFixtureDefs["city-arrival-director"] = directorActivityStatusFixtureDef{name: "city-arrival-director", source: cityArrivalSource, frameOrder: 3489, subtype: DirectorActivitySubtypeDirectorSelection}
	directorActivityStatusFixtureDefs[directorFixtureRestoration] = directorActivityStatusFixtureDef{
		name: directorFixtureRestoration, source: restorationFixtureSource, frameOrder: 1886,
		subtype: DirectorActivitySubtypeDirectorSelection,
	}
	directorActivityStatusFixtureDefs["dark-within-director"] = directorActivityStatusFixtureDef{name: "dark-within-director", source: restorationFixtureSource, frameOrder: 44723, subtype: DirectorActivitySubtypeDirectorSelection}
	directorActivityStatusFixtureDefs["warmind-director"] = directorActivityStatusFixtureDef{name: "warmind-director", source: restorationFixtureSource, frameOrder: 54845, subtype: DirectorActivitySubtypeDirectorSelection}
	directorActivityStatusFixtureDefs["strike-director"] = directorActivityStatusFixtureDef{name: "strike-director", source: strikeFixtureSource, frameOrder: 1650, subtype: DirectorActivitySubtypeDirectorSelection}
}

func RewriteDirectorActivityStatusToken(payload []byte, tokenRaw []byte) ([]byte, bool) {
	if len(tokenRaw) == 0 || len(payload) < 2 || binary.BigEndian.Uint16(payload[:2]) != StatusOK {
		return nil, false
	}
	return replaceProtoRawVarintField(payload, 2, 0x10, tokenRaw)
}

func rewriteDirectorActivityStatusPeerTransport(payload, liveRecord []byte, endpoint DemonwareSockAddr) ([]byte, int) {
	if len(payload) < 2 || binary.BigEndian.Uint16(payload[:2]) != StatusOK {
		return payload, 0
	}
	if liveRecord != nil && len(liveRecord) != selectedAccountPeerRecordLen {
		return payload, 0
	}
	out := append([]byte(nil), payload...)
	rewritten := 0
	for searchStart := 0; searchStart < len(out); {
		rel := bytes.Index(out[searchStart:], selectedAccountPeerNATMask)
		if rel < 0 {
			break
		}
		maskStart := searchStart + rel
		recordStart := maskStart - 14
		recordEnd := recordStart + selectedAccountPeerRecordLen
		if recordStart >= 0 && recordEnd <= len(out) {
			if liveRecord != nil {
				// Match selected-account membership projection: the session id,
				// endpoints, and security key identify the live transport, while
				// bytes 32:44 remain the server-owned account/membership span.
				copy(out[recordStart:recordStart+32], liveRecord[:32])
				copy(out[recordStart+44:recordEnd], liveRecord[44:])
			}
			wireEndpoint := endpoint.Marshal()
			copy(out[recordStart+8:recordStart+14], wireEndpoint)
			copy(out[recordStart+26:recordStart+32], wireEndpoint)
			rewritten++
			searchStart = recordEnd
			continue
		}
		searchStart = maskStart + len(selectedAccountPeerNATMask)
	}
	if rewritten == 0 {
		return payload, 0
	}
	return out, rewritten
}

// RewriteDirectorActivityStatusPeerEndpoints replaces both socket addresses in
// every byte-aligned 60-byte Demonware peer record carried by a Director
// status. It leaves all other captured peer fields unchanged.
func RewriteDirectorActivityStatusPeerEndpoints(payload []byte, endpoint DemonwareSockAddr) ([]byte, int) {
	return rewriteDirectorActivityStatusPeerTransport(payload, nil, endpoint)
}

// RewriteDirectorActivityStatusPeerTransport projects the live client's
// transport/session id and security key into each Director peer record and
// routes both advertised endpoints to the local world listener.
func RewriteDirectorActivityStatusPeerTransport(payload, liveRecord []byte, endpoint DemonwareSockAddr) ([]byte, int) {
	return rewriteDirectorActivityStatusPeerTransport(payload, liveRecord, endpoint)
}

// RewriteDirectorActivityStatusPeerIdentity rebuilds a peer-reservation
// status with the complete live peer record and name. Rebuilding the nested
// protobuf fields is required because a live peer name need not have the same
// byte length as the captured fixture name.
func RewriteDirectorActivityStatusPeerIdentity(payload, liveRecord []byte, endpoint DemonwareSockAddr, peerName string) ([]byte, int) {
	if len(payload) < 2 || binary.BigEndian.Uint16(payload[:2]) != StatusOK ||
		len(liveRecord) != selectedAccountPeerRecordLen || peerName == "" {
		return payload, 0
	}
	statusFields, err := wire.Parse(payload[2:])
	if err != nil {
		return payload, 0
	}
	rewritten := 0
	for statusIndex := range statusFields {
		statusField := &statusFields[statusIndex]
		if statusField.Number != 3 || statusField.Type != wire.TypeBytes {
			continue
		}
		reservationFields, err := wire.Parse(statusField.Bytes)
		if err != nil {
			continue
		}
		for reservationIndex := range reservationFields {
			reservationField := &reservationFields[reservationIndex]
			if reservationField.Number != 1 || reservationField.Type != wire.TypeBytes {
				continue
			}
			peerFields, err := wire.Parse(reservationField.Bytes)
			if err != nil {
				continue
			}
			peerRewritten := false
			for peerIndex := range peerFields {
				peerField := &peerFields[peerIndex]
				switch {
				case peerField.Number == 1 && peerField.Type == wire.TypeBytes:
					recordFields, err := wire.Parse(peerField.Bytes)
					if err != nil {
						continue
					}
					for recordIndex := range recordFields {
						recordField := &recordFields[recordIndex]
						if recordField.Number != 1 || recordField.Type != wire.TypeBytes || len(recordField.Bytes) != selectedAccountPeerRecordLen {
							continue
						}
						record := append([]byte(nil), liveRecord...)
						wireEndpoint := endpoint.Marshal()
						copy(record[8:14], wireEndpoint)
						copy(record[26:32], wireEndpoint)
						recordField.Bytes = record
						peerField.Bytes = marshalWireFields(recordFields)
						peerRewritten = true
						break
					}
				case peerField.Number == 2 && peerField.Type == wire.TypeBytes:
					peerField.Bytes = []byte(peerName)
				}
			}
			if !peerRewritten {
				continue
			}
			reservationField.Bytes = marshalWireFields(peerFields)
			rewritten++
		}
		statusField.Bytes = marshalWireFields(reservationFields)
	}
	if rewritten == 0 {
		return payload, 0
	}
	out := append([]byte{0x00, 0xc8}, marshalWireFields(statusFields)...)
	return out, rewritten
}

func marshalWireFields(fields []wire.Field) []byte {
	enc := wire.NewEncoder()
	for _, field := range fields {
		switch field.Type {
		case wire.TypeVarint:
			enc.Varint(field.Number, field.Value)
		case wire.TypeFixed64:
			if len(field.Bytes) == 8 {
				enc.Fixed64(field.Number, binary.LittleEndian.Uint64(field.Bytes))
			}
		case wire.TypeBytes:
			enc.Bytes(field.Number, field.Bytes)
		case wire.TypeFixed32:
			if len(field.Bytes) == 4 {
				enc.Fixed32(field.Number, binary.LittleEndian.Uint32(field.Bytes))
			}
		}
	}
	return enc.BytesValue()
}

// Hardware peer-record locator, used only by offline Director evidence tests.
var selectedAccountPeerNATMask = []byte{0, 255, 0, 255, 0, 0, 0, 255, 0, 255, 0, 0}
