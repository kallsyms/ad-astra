package bap

import "fmt"

// These are installed Orbis incident indices, joined by the actual named
// actions in the station, repair-socket and Aksis back accepted-use patterns. They must be
// translated through fromOrbisIncident before matching a normalized C12.
const (
	ROIRaidNativeStationUsed   uint16 = 107
	ROIRaidNativeSocketUsed    uint16 = 1244
	ROIRaidNativeAksisBackUsed uint16 = 1932
	ROIRaidNativeSocketB       uint16 = 3574
	ROIRaidNativeSocketC       uint16 = 3575
	ROIRaidNativeSocketA       uint16 = 3576
	ROIRaidNativeChargeThrown  uint16 = 1920
)

// ROIRaidNamedPlayerIncident is native80800854: a header and player, without a
// sensor, position or target. The native2761 executor resolves each context
// target to a player and dispatches this payload for the installed selector3.
// See progress_logs/ps4-port/roi-raid-named-incident-source-v2.json.gz.
// Decoding this record alone does not establish an encounter, socket or station.
type ROIRaidNamedPlayerIncident struct {
	Header SensorIncidentHeader
	Player SensorIncidentPlayer
}

func DecodeROIRaidNamedPlayerIncident(in StoryIncident, nativeEvent uint16) (ROIRaidNamedPlayerIncident, error) {
	var result ROIRaidNamedPlayerIncident
	switch nativeEvent {
	case ROIRaidNativeStationUsed, ROIRaidNativeChargeHeldCallback, ROIRaidNativeChargeThrown, ROIRaidNativeSocketUsed, ROIRaidNativeSocketA, ROIRaidNativeSocketB, ROIRaidNativeSocketC, ROIRaidNativeAksisBackUsed:
	default:
		return result, fmt.Errorf("unsupported raid named player incident")
	}
	expected, ok := fromOrbisIncident[nativeEvent]
	if !ok || len(in.Arguments) != 0 || len(in.Payload) != 38 {
		return result, fmt.Errorf("unsupported raid named player payload")
	}
	occurrences := 0
	for _, event := range in.Events {
		if event == expected {
			occurrences++
		}
	}
	if occurrences != 1 {
		return result, fmt.Errorf("raid named player event must occur once")
	}
	r := newBubbleReader(in.Payload)
	result.Header = readIncidentHeader(r)
	result.Player = readIncidentPlayer(r)
	if err := storyPadding(r, len(in.Payload)); err != nil {
		return ROIRaidNamedPlayerIncident{}, err
	}
	return result, nil
}

func (x ROIRaidNamedPlayerIncident) ownedBy(character uint64) bool {
	return character != 0 && x.Header.Subject.Kind == 1 && x.Header.Subject.Key == character && x.Player.CharacterKey == character
}
