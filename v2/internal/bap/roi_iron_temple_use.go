package bap

import "fmt"

// Installed8080298a accepted-use messages, joined to selector3/header+player.
// The three corresponding F4 definitions deliberately disable GetSense.
// See progress_logs/ps4-port/roi-iron-temple-use-source.json.
var roiTempleUses = [...]struct {
	NativeEvent uint16
	PublicHash  uint32
	Slot        int
}{
	{2884, 0xbc3294bf, 9},
	{2882, 0xbc3294bc, 10},
	{2883, 0xbc3294bd, 11},
}

type roiTempleUseIncident struct {
	Header      SensorIncidentHeader
	Player      SensorIncidentPlayer
	NativeEvent uint16
	PublicHash  uint32
	Slot        int
}

func decodeROITempleUse(in StoryIncident) (roiTempleUseIncident, error) {
	var result roiTempleUseIncident
	if len(in.Events) != 1 || len(in.Arguments) != 0 || len(in.Payload) != 38 {
		return result, fmt.Errorf("native Temple use requires one player event without arguments")
	}
	for _, source := range roiTempleUses {
		canonical, known := fromOrbisIncident[source.NativeEvent]
		if known && in.Events[0] == canonical {
			result.NativeEvent, result.PublicHash, result.Slot = source.NativeEvent, source.PublicHash, source.Slot
			break
		}
	}
	if result.Slot == 0 {
		return result, fmt.Errorf("unsupported native Temple use event")
	}
	r := newBubbleReader(in.Payload)
	result.Header, result.Player = readIncidentHeader(r), readIncidentPlayer(r)
	if err := storyPadding(r, len(in.Payload)); err != nil {
		return roiTempleUseIncident{}, err
	}
	return result, nil
}

func (use roiTempleUseIncident) ownedBy(character uint64) bool {
	return character != 0 && use.Header.Subject.Kind == 1 && use.Header.Subject.Key == character && use.Player.CharacterKey == character
}

// This checks delivered eligibility, not a feedback acknowledgement. The actual
// use witness is the native incident, whose player comes from the saved Use
// argument. No F4 echo is requested from the source-disabled getter.
func roiTempleUseAuthority(demand ObjectInitialState) bool {
	if !demand.Enabled || demand.Generation <= 0 || len(demand.Arguments) != 1 {
		return false
	}
	filter := demand.Arguments[0].Filter
	return filter != nil && filter.Reference == nil && filter.Field0 == ObjectFilterIntrinsicOnly && !filter.Field3 && filter.Field2 > 0
}
