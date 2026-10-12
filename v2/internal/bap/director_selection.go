package bap

import (
	"fmt"

	"github.com/kallsyms/ad-astra/internal/wire"
)

// DirectorSelection identifies an activity and its category. The activity hash
// includes difficulty. These are protobuf fields 1 and 2, not an opaque key.
type DirectorSelection struct {
	ActivityHash uint32
	ActivityType uint32
}

func ParseDirectorSelection(raw []byte) (DirectorSelection, error) {
	fields, err := wire.Parse(raw)
	if err != nil {
		return DirectorSelection{}, err
	}
	var out DirectorSelection
	var seen [3]bool
	for _, field := range fields {
		if field.Number < 1 || field.Number > 2 || field.Type != wire.TypeVarint || field.Value == 0 || field.Value > 0xffffffff || seen[field.Number] {
			return DirectorSelection{}, fmt.Errorf("unsupported or duplicate Director selection field %d", field.Number)
		}
		seen[field.Number] = true
		if field.Number == 1 {
			out.ActivityHash = uint32(field.Value)
		} else {
			out.ActivityType = uint32(field.Value)
		}
	}
	if !seen[1] || !seen[2] {
		return DirectorSelection{}, fmt.Errorf("incomplete Director selection")
	}
	return out, nil
}

func (s DirectorSelection) Marshal() []byte {
	e := wire.NewEncoder()
	e.Varint(1, uint64(s.ActivityHash))
	e.Varint(2, uint64(s.ActivityType))
	return e.BytesValue()
}

func directorSelectionMatches(raw []byte, activity DirectorSelection) bool {
	selection, err := ParseDirectorSelection(raw)
	return err == nil && selection == activity
}

const (
	directorActivityTypeStory           uint32 = 1686739444
	directorActivityTypeSocial          uint32 = 1589650888
	directorActivityTypeStrike          uint32 = 4110605575
	directorActivityTypeStrikePlaylist  uint32 = 0xac34f818
	directorActivityTypeNightfall       uint32 = 0x224e8c03
	directorActivityTypeCinematic       uint32 = 1299744814
	directorActivityTypeHangarCinematic uint32 = 0x833234ad // Installed node226 and actual post-Cayde automatic selection.
	directorActivityTypePatrol          uint32 = 3497767639
	directorActivityTypeMoonRaid        uint32 = 837773392
)

func isCinematicActivityType(kind uint32) bool {
	return kind == directorActivityTypeCinematic || kind == directorActivityTypeHangarCinematic
}

func isStrikeActivityType(kind uint32) bool {
	switch kind {
	case directorActivityTypeStrike, directorActivityTypeStrikePlaylist, directorActivityTypeNightfall:
		return true
	default:
		return false
	}
}

// Activity/category pairs from hardware selections and authored Director nodes.
// Keeping the
// decoded identities here makes routing independent of protobuf field order.
var (
	crotasEndActivity         = DirectorSelection{ActivityHash: 1836893116, ActivityType: directorActivityTypeMoonRaid}
	crotasEndHardActivity     = DirectorSelection{ActivityHash: 1836893119, ActivityType: directorActivityTypeMoonRaid}
	darkWithinActivity        = DirectorSelection{ActivityHash: 3120351938, ActivityType: directorActivityTypeStory}
	devilsLairActivity        = DirectorSelection{ActivityHash: 4227723344, ActivityType: 4110605575}
	towerActivity             = DirectorSelection{ActivityHash: 3743955707, ActivityType: directorActivityTypeSocial}
	moonDarkBeyondActivity    = DirectorSelection{ActivityHash: 3711414564, ActivityType: directorActivityTypeStory}
	marsExclusionZoneActivity = DirectorSelection{ActivityHash: 1403880580, ActivityType: directorActivityTypeStory}
	venusIshtarActivity       = DirectorSelection{ActivityHash: 3399843403, ActivityType: directorActivityTypeStory}
	cosmodromePatrolActivity  = DirectorSelection{ActivityHash: 167419252, ActivityType: directorActivityTypePatrol}
	moonPatrolActivity        = DirectorSelection{ActivityHash: 1234230734, ActivityType: directorActivityTypePatrol}
	venusPatrolActivity       = DirectorSelection{ActivityHash: 2045385030, ActivityType: directorActivityTypePatrol}
	marsPatrolActivity        = DirectorSelection{ActivityHash: 2398459666, ActivityType: directorActivityTypePatrol}
	reefActivity              = DirectorSelection{ActivityHash: 1390160729, ActivityType: directorActivityTypeSocial}
	cityArrivalActivity       = DirectorSelection{ActivityHash: 1856964953, ActivityType: 1299744814}
	guardianActivity          = DirectorSelection{ActivityHash: 1846390409, ActivityType: directorActivityTypeStory}
	restorationActivity       = DirectorSelection{ActivityHash: 3120351939, ActivityType: directorActivityTypeStory}
	warmindActivity           = DirectorSelection{ActivityHash: 3120351937, ActivityType: directorActivityTypeStory}
)
