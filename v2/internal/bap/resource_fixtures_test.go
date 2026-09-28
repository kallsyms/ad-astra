package bap

import (
	"bufio"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"sync"
)

// Historical resource readers are test-only. The serving binary has no resource
// fixture catalog or resource capture scanner.
const (
	DefaultCharacterInventoryFixtureName             = "tower-solo-gold-character-select-inventory"
	defaultCharacterInventoryFixtureSource           = "captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl"
	defaultCharacterInventoryFixtureFrame            = 152
	BootstrapResourceFixtureName                     = "tower-solo-gold-bootstrap-resource"
	bootstrapResourceFixtureSource                   = "captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl"
	bootstrapResourceFixtureFrame                    = 118
	ResourceFixtureVenusMissionBootstrap             = "venus-20260728-bootstrap-resource"
	ResourceFixtureTowerSolo02BEFirst                = "tower-solo-gold-generated-0x02be-first-resource"
	ResourceFixtureTowerSoloAckGateOne               = "tower-solo-gold-generated-ack-gate-resource-1"
	ResourceFixtureTowerSoloAckGateTwo               = "tower-solo-gold-generated-ack-gate-resource-2"
	ResourceFixtureTowerSolo02BEDeferredOne          = "tower-solo-gold-generated-0x02be-deferred-resource-1"
	ResourceFixtureTowerSolo02BEDeferredTwo          = "tower-solo-gold-generated-0x02be-deferred-resource-2"
	ResourceFixtureTowerSolo0068Director             = "tower-solo-gold-generated-0x0068-director-resource"
	ResourceFixtureTowerSoloPostDirectorOne          = "tower-solo-gold-post-director-0x02be-resource-1"
	ResourceFixtureTowerSoloPostDirectorTwo          = "tower-solo-gold-post-director-0x02be-resource-2"
	ResourceFixtureTowerSoloActivityPrepOne          = "tower-solo-gold-activity-prep-resource-1"
	ResourceFixtureTowerSoloActivityPrepTwo          = "tower-solo-gold-activity-prep-resource-2"
	ResourceFixtureTowerSoloActivityPrepThree        = "tower-solo-gold-activity-prep-resource-3"
	ResourceFixtureTowerSoloActivityPrepFour         = "tower-solo-gold-activity-prep-resource-4"
	ResourceFixtureMoonUnlockedInventory             = "moon-unlocked-selected-character-inventory"
	ResourceFixtureVenusMissionInventory             = "venus-20260728-selected-character-inventory"
	ResourceFixtureVenusMission02BEFirst             = "venus-20260728-generated-0x02be-first-resource"
	ResourceFixtureVenusMission02BESecond            = "venus-20260728-generated-0x02be-second-resource"
	ResourceFixtureVenusMissionAckGateOne            = "venus-20260728-generated-ack-gate-resource-1"
	ResourceFixtureVenusMissionAckGateTwo            = "venus-20260728-generated-ack-gate-resource-2"
	ResourceFixtureVenusMission02BEDeferredOne       = "venus-20260728-generated-0x02be-deferred-resource-1"
	ResourceFixtureVenusMission02BEDeferredTwo       = "venus-20260728-generated-0x02be-deferred-resource-2"
	ResourceFixtureVenusMission0068Director          = "venus-20260728-generated-0x0068-director-resource"
	ResourceFixtureVenusMissionSelectionPrelude      = "venus-20260728-selection-prelude-resource"
	ResourceFixtureVenusMissionSelectionOne          = "venus-20260728-selection-resource-1"
	ResourceFixtureVenusMissionSelectionTwo          = "venus-20260728-selection-resource-2"
	ResourceFixtureVenusMissionSelectionThree        = "venus-20260728-selection-resource-3"
	ResourceFixtureVenusMissionSelectionFour         = "venus-20260728-selection-resource-4"
	ResourceFixtureVenusMissionSelectionFive         = "venus-20260728-selection-resource-5"
	ResourceFixtureVenusMissionSelectionSix          = "venus-20260728-selection-resource-6"
	ResourceFixtureVenusMissionPostDirectorOne       = "venus-20260728-post-director-resource-1"
	ResourceFixtureVenusMissionPostDirectorTwo       = "venus-20260728-post-director-resource-2"
	ResourceFixtureVenusMissionActivityPrepOne       = "venus-20260728-activity-prep-resource-1"
	ResourceFixtureVenusMissionActivityPrepTwo       = "venus-20260728-activity-prep-resource-2"
	ResourceFixtureVenusMissionActivityPrepThree     = "venus-20260728-activity-prep-resource-3"
	ResourceFixtureVenusMissionActivityPrepFour      = "venus-20260728-activity-prep-resource-4"
	ResourceFixtureVenusMissionPreLatePeerState      = "venus-20260728-pre-late-peer-state-resource"
	ResourceFixtureVenusMissionLatePeerStateOne      = "venus-20260728-late-peer-state-resource-1"
	ResourceFixtureVenusMissionLatePeerStateTwo      = "venus-20260728-late-peer-state-resource-2"
	ResourceFixtureVenusMissionLatePeerStateThree    = "venus-20260728-late-peer-state-resource-3"
	ResourceFixtureMoonUnlockedAckGateOne            = "moon-unlocked-generated-ack-gate-resource-1"
	ResourceFixtureMoonUnlockedAckGateTwo            = "moon-unlocked-generated-ack-gate-resource-2"
	ResourceFixtureMoonUnlocked02BEDeferredOne       = "moon-unlocked-generated-0x02be-deferred-resource-1"
	ResourceFixtureMoonUnlocked02BEDeferredTwo       = "moon-unlocked-generated-0x02be-deferred-resource-2"
	ResourceFixtureMoonUnlocked0068Director          = "moon-unlocked-generated-0x0068-director-resource"
	ResourceFixtureMoonUnlockedPre2ASelected         = "moon-unlocked-pre-0x2a-selected-resource"
	ResourceFixtureMoonUnlockedPost2ACompact         = "moon-unlocked-post-0x2a-compact-resource"
	ResourceFixtureMoonUnlockedPost2ASelected        = "moon-unlocked-post-0x2a-selected-resource"
	ResourceFixtureMoonUnlockedActivityPrepOne       = "moon-unlocked-activity-prep-resource-1"
	ResourceFixtureMoonUnlockedActivityPrepTwo       = "moon-unlocked-activity-prep-resource-2"
	ResourceFixtureMoonUnlockedActivityPrepThree     = "moon-unlocked-activity-prep-resource-3"
	ResourceFixtureMoonUnlockedActivityPrepFour      = "moon-unlocked-activity-prep-resource-4"
	ResourceFixtureMarsExclusionSelectionOne         = "mars-exclusion-zone-selection-resource-1"
	ResourceFixtureMarsExclusionSelectionTwo         = "mars-exclusion-zone-selection-resource-2"
	ResourceFixtureMarsExclusionSelectionThree       = "mars-exclusion-zone-selection-resource-3"
	ResourceFixtureMarsExclusionSelectionFour        = "mars-exclusion-zone-selection-resource-4"
	ResourceFixtureMarsExclusionSelectionFive        = "mars-exclusion-zone-selection-resource-5"
	ResourceFixtureMarsExclusionSelectionSix         = "mars-exclusion-zone-selection-resource-6"
	ResourceFixtureMarsExclusionSelectionSeven       = "mars-exclusion-zone-selection-resource-7"
	ResourceFixtureMarsExclusionProgressionCatchup   = "mars-exclusion-zone-progression-catchup"
	ResourceFixtureMarsExclusionPostDirectorOne      = "mars-exclusion-zone-post-director-resource-1"
	ResourceFixtureMarsExclusionPostDirectorTwo      = "mars-exclusion-zone-post-director-resource-2"
	ResourceFixtureMarsExclusionActivityPrepZero     = "mars-exclusion-zone-activity-prep-resource-0"
	ResourceFixtureMarsExclusionActivityPrepOne      = "mars-exclusion-zone-activity-prep-resource-1"
	ResourceFixtureMarsExclusionActivityPrepTwo      = "mars-exclusion-zone-activity-prep-resource-2"
	ResourceFixtureMarsExclusionActivityPrepThree    = "mars-exclusion-zone-activity-prep-resource-3"
	ResourceFixtureMarsExclusionActivityPrepFour     = "mars-exclusion-zone-activity-prep-resource-4"
	ResourceFixtureMarsExclusionInventory            = "mars-exclusion-zone-selected-character-inventory"
	ResourceFixtureCosmodromePatrolPostDirectorOne   = "cosmodrome-patrol-post-director-resource-1"
	ResourceFixtureCosmodromePatrolPostDirectorTwo   = "cosmodrome-patrol-post-director-resource-2"
	ResourceFixtureCosmodromePatrolActivityPrepOne   = "cosmodrome-patrol-activity-prep-resource-1"
	ResourceFixtureCosmodromePatrolActivityPrepTwo   = "cosmodrome-patrol-activity-prep-resource-2"
	ResourceFixtureCosmodromePatrolActivityPrepThree = "cosmodrome-patrol-activity-prep-resource-3"
	ResourceFixtureCosmodromePatrolActivityPrepFour  = "cosmodrome-patrol-activity-prep-resource-4"
	ResourceFixtureMoonWorldsGraveInventory          = "moon-worldsgrave-selected-character-inventory"
	ResourceFixtureReefUnlockedInventory             = "reef-20260731-selected-character-inventory"
	ResourceFixtureReefPreUnlockInventory            = "reef-20260730-pre-unlock-selected-character-inventory"
	ResourceFixtureCreateInitialLoadout              = "create-warlock-0x01f5-initial-loadout"
	ResourceFixtureCreate02BEFirst                   = "create-warlock-0x02be-first-resource"
	ResourceFixtureCreate0069                        = "create-warlock-0x0069-resource"
	ResourceFixtureCreate0068                        = "create-warlock-0x0068-resource"
	ResourceFixtureCreate02BESecond                  = "create-warlock-0x02be-second-resource"
	ResourceFixtureCreateAckGateOne                  = "create-warlock-ack-gate-resource-1"
	ResourceFixtureCreateAckGateTwo                  = "create-warlock-ack-gate-resource-2"
	fallbackCharacterInventoryFixtureName            = "hardware-20260609-character-select-inventory"
	fallbackCharacterInventoryFixtureSource          = "captures/ps3/traffic/20260609-154432/decrypted/decrypted_bap.jsonl"
	fallbackCharacterInventoryFixtureFrame           = 153
	moonUnlockedInventoryFixtureSource               = "captures/ps3/traffic/20260616-172247/decrypted/decrypted_bap.jsonl"
	moonUnlockedInventoryFixtureFrame                = 153
	moonWorldsGraveInventoryFixtureSource            = "captures/ps3/traffic/20260626-112811/decrypted/decrypted_bap.jsonl"
	moonWorldsGraveInventoryFixtureFrame             = 152
	venusMissionInventoryFixtureSource               = "captures/ps3/traffic/20260728-122404/decrypted/decrypted_bap.jsonl"
	venusMissionInventoryFixtureFrame                = 603
	reefUnlockedInventoryFixtureSource               = "captures/ps3/traffic/20260731-002503/decrypted/decrypted_bap.jsonl"
	reefUnlockedInventoryFixtureFrame                = 152
	reefPreUnlockInventoryFixtureSource              = "captures/ps3/traffic/20260730-222358/decrypted/decrypted_bap.jsonl"
	reefPreUnlockInventoryFixtureFrame               = 10848
	createCharacterFixtureSource                     = "captures/ps3/traffic/20260528-235221/decrypted/decrypted_bap.jsonl"
	capturedCreateCharacterKey                       = 0x200000000ef38648
)

type ResourceFixture struct {
	Name       string
	SourcePath string
	FrameOrder int
	Context    uint32
	Payload    []byte
	List       ResourceList
}

type resourceFixtureDef struct {
	name       string
	sourcePath string
	frameOrder int
}

type resourceFixtureCacheEntry struct {
	fixture ResourceFixture
	ok      bool
	err     error
}

var resourceFixtureCache = struct {
	sync.RWMutex
	entries map[string]resourceFixtureCacheEntry
}{entries: make(map[string]resourceFixtureCacheEntry)}

var resourceFixtureDefs = map[string]resourceFixtureDef{
	"zavala-restoration-p0": {name: "zavala-restoration-p0", sourcePath: "captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl", frameOrder: 1613},
	"zavala-restoration-p4": {name: "zavala-restoration-p4", sourcePath: "captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl", frameOrder: 1614},
	BootstrapResourceFixtureName: {
		name:       BootstrapResourceFixtureName,
		sourcePath: bootstrapResourceFixtureSource,
		frameOrder: bootstrapResourceFixtureFrame,
	},
	ResourceFixtureVenusMissionBootstrap: {
		name:       ResourceFixtureVenusMissionBootstrap,
		sourcePath: venusMissionInventoryFixtureSource,
		frameOrder: 574,
	},
	ResourceFixtureTowerSolo02BEFirst: {
		name:       ResourceFixtureTowerSolo02BEFirst,
		sourcePath: towerSoloGoldFixtureSource,
		frameOrder: 190,
	},
	ResourceFixtureTowerSoloAckGateOne: {
		name:       ResourceFixtureTowerSoloAckGateOne,
		sourcePath: towerSoloGoldFixtureSource,
		frameOrder: 197,
	},
	ResourceFixtureTowerSoloAckGateTwo: {
		name:       ResourceFixtureTowerSoloAckGateTwo,
		sourcePath: towerSoloGoldFixtureSource,
		frameOrder: 198,
	},
	ResourceFixtureTowerSolo02BEDeferredOne: {
		name:       ResourceFixtureTowerSolo02BEDeferredOne,
		sourcePath: towerSoloGoldFixtureSource,
		frameOrder: 205,
	},
	ResourceFixtureTowerSolo02BEDeferredTwo: {
		name:       ResourceFixtureTowerSolo02BEDeferredTwo,
		sourcePath: towerSoloGoldFixtureSource,
		frameOrder: 206,
	},
	ResourceFixtureTowerSolo0068Director: {
		name:       ResourceFixtureTowerSolo0068Director,
		sourcePath: towerSoloGoldFixtureSource,
		frameOrder: 213,
	},
	ResourceFixtureTowerSoloPostDirectorOne: {
		name:       ResourceFixtureTowerSoloPostDirectorOne,
		sourcePath: towerSoloGoldFixtureSource,
		frameOrder: 237,
	},
	ResourceFixtureTowerSoloPostDirectorTwo: {
		name:       ResourceFixtureTowerSoloPostDirectorTwo,
		sourcePath: towerSoloGoldFixtureSource,
		frameOrder: 238,
	},
	ResourceFixtureTowerSoloActivityPrepOne: {
		name:       ResourceFixtureTowerSoloActivityPrepOne,
		sourcePath: towerSoloGoldFixtureSource,
		frameOrder: 302,
	},
	ResourceFixtureTowerSoloActivityPrepTwo: {
		name:       ResourceFixtureTowerSoloActivityPrepTwo,
		sourcePath: towerSoloGoldFixtureSource,
		frameOrder: 303,
	},
	ResourceFixtureTowerSoloActivityPrepThree: {
		name:       ResourceFixtureTowerSoloActivityPrepThree,
		sourcePath: towerSoloGoldFixtureSource,
		frameOrder: 305,
	},
	ResourceFixtureTowerSoloActivityPrepFour: {
		name:       ResourceFixtureTowerSoloActivityPrepFour,
		sourcePath: towerSoloGoldFixtureSource,
		frameOrder: 307,
	},
	ResourceFixtureMoonUnlockedInventory: {
		name:       ResourceFixtureMoonUnlockedInventory,
		sourcePath: moonUnlockedInventoryFixtureSource,
		frameOrder: moonUnlockedInventoryFixtureFrame,
	},
	ResourceFixtureMoonWorldsGraveInventory: {
		name:       ResourceFixtureMoonWorldsGraveInventory,
		sourcePath: moonWorldsGraveInventoryFixtureSource,
		frameOrder: moonWorldsGraveInventoryFixtureFrame,
	},
	ResourceFixtureVenusMissionInventory: {
		name:       ResourceFixtureVenusMissionInventory,
		sourcePath: venusMissionInventoryFixtureSource,
		frameOrder: venusMissionInventoryFixtureFrame,
	},
	ResourceFixtureReefUnlockedInventory: {
		name:       ResourceFixtureReefUnlockedInventory,
		sourcePath: reefUnlockedInventoryFixtureSource,
		frameOrder: reefUnlockedInventoryFixtureFrame,
	},
	ResourceFixtureReefPreUnlockInventory: {
		name:       ResourceFixtureReefPreUnlockInventory,
		sourcePath: reefPreUnlockInventoryFixtureSource,
		frameOrder: reefPreUnlockInventoryFixtureFrame,
	},
	ResourceFixtureVenusMission02BEFirst: {
		name:       ResourceFixtureVenusMission02BEFirst,
		sourcePath: venusMissionInventoryFixtureSource,
		frameOrder: 645,
	},
	ResourceFixtureVenusMission02BESecond: {
		name:       ResourceFixtureVenusMission02BESecond,
		sourcePath: venusMissionInventoryFixtureSource,
		frameOrder: 656,
	},
	ResourceFixtureVenusMissionAckGateOne: {
		name:       ResourceFixtureVenusMissionAckGateOne,
		sourcePath: venusMissionInventoryFixtureSource,
		frameOrder: 663,
	},
	ResourceFixtureVenusMissionAckGateTwo: {
		name:       ResourceFixtureVenusMissionAckGateTwo,
		sourcePath: venusMissionInventoryFixtureSource,
		frameOrder: 664,
	},
	ResourceFixtureVenusMission02BEDeferredOne: {
		name:       ResourceFixtureVenusMission02BEDeferredOne,
		sourcePath: venusMissionInventoryFixtureSource,
		frameOrder: 672,
	},
	ResourceFixtureVenusMission02BEDeferredTwo: {
		name:       ResourceFixtureVenusMission02BEDeferredTwo,
		sourcePath: venusMissionInventoryFixtureSource,
		frameOrder: 673,
	},
	ResourceFixtureVenusMission0068Director: {
		name:       ResourceFixtureVenusMission0068Director,
		sourcePath: venusMissionInventoryFixtureSource,
		frameOrder: 680,
	},
	ResourceFixtureVenusMissionSelectionPrelude: {
		name:       ResourceFixtureVenusMissionSelectionPrelude,
		sourcePath: venusMissionInventoryFixtureSource,
		frameOrder: 13625,
	},
	ResourceFixtureVenusMissionSelectionOne: {
		name:       ResourceFixtureVenusMissionSelectionOne,
		sourcePath: venusMissionInventoryFixtureSource,
		frameOrder: 13720,
	},
	ResourceFixtureVenusMissionSelectionTwo: {
		name:       ResourceFixtureVenusMissionSelectionTwo,
		sourcePath: venusMissionInventoryFixtureSource,
		frameOrder: 13721,
	},
	ResourceFixtureVenusMissionSelectionThree: {
		name:       ResourceFixtureVenusMissionSelectionThree,
		sourcePath: venusMissionInventoryFixtureSource,
		frameOrder: 13754,
	},
	ResourceFixtureVenusMissionSelectionFour: {
		name:       ResourceFixtureVenusMissionSelectionFour,
		sourcePath: venusMissionInventoryFixtureSource,
		frameOrder: 13755,
	},
	ResourceFixtureVenusMissionSelectionFive: {
		name:       ResourceFixtureVenusMissionSelectionFive,
		sourcePath: venusMissionInventoryFixtureSource,
		frameOrder: 13765,
	},
	ResourceFixtureVenusMissionSelectionSix: {
		name:       ResourceFixtureVenusMissionSelectionSix,
		sourcePath: venusMissionInventoryFixtureSource,
		frameOrder: 13766,
	},
	ResourceFixtureVenusMissionPostDirectorOne: {
		name:       ResourceFixtureVenusMissionPostDirectorOne,
		sourcePath: venusMissionInventoryFixtureSource,
		frameOrder: 13798,
	},
	ResourceFixtureVenusMissionPostDirectorTwo: {
		name:       ResourceFixtureVenusMissionPostDirectorTwo,
		sourcePath: venusMissionInventoryFixtureSource,
		frameOrder: 13799,
	},
	ResourceFixtureVenusMissionActivityPrepOne: {
		name:       ResourceFixtureVenusMissionActivityPrepOne,
		sourcePath: venusMissionInventoryFixtureSource,
		frameOrder: 13841,
	},
	ResourceFixtureVenusMissionActivityPrepTwo: {
		name:       ResourceFixtureVenusMissionActivityPrepTwo,
		sourcePath: venusMissionInventoryFixtureSource,
		frameOrder: 13842,
	},
	ResourceFixtureVenusMissionActivityPrepThree: {
		name:       ResourceFixtureVenusMissionActivityPrepThree,
		sourcePath: venusMissionInventoryFixtureSource,
		frameOrder: 13844,
	},
	ResourceFixtureVenusMissionActivityPrepFour: {
		name:       ResourceFixtureVenusMissionActivityPrepFour,
		sourcePath: venusMissionInventoryFixtureSource,
		frameOrder: 13846,
	},
	ResourceFixtureVenusMissionPreLatePeerState: {
		name:       ResourceFixtureVenusMissionPreLatePeerState,
		sourcePath: venusMissionInventoryFixtureSource,
		frameOrder: 13865,
	},
	ResourceFixtureVenusMissionLatePeerStateOne: {
		name:       ResourceFixtureVenusMissionLatePeerStateOne,
		sourcePath: venusMissionInventoryFixtureSource,
		frameOrder: 14086,
	},
	ResourceFixtureVenusMissionLatePeerStateTwo: {
		name:       ResourceFixtureVenusMissionLatePeerStateTwo,
		sourcePath: venusMissionInventoryFixtureSource,
		frameOrder: 14090,
	},
	ResourceFixtureVenusMissionLatePeerStateThree: {
		name:       ResourceFixtureVenusMissionLatePeerStateThree,
		sourcePath: venusMissionInventoryFixtureSource,
		frameOrder: 14091,
	},
	ResourceFixtureMoonUnlockedAckGateOne: {
		name:       ResourceFixtureMoonUnlockedAckGateOne,
		sourcePath: moonUnlockedInventoryFixtureSource,
		frameOrder: 202,
	},
	ResourceFixtureMoonUnlockedAckGateTwo: {
		name:       ResourceFixtureMoonUnlockedAckGateTwo,
		sourcePath: moonUnlockedInventoryFixtureSource,
		frameOrder: 203,
	},
	ResourceFixtureMoonUnlocked02BEDeferredOne: {
		name:       ResourceFixtureMoonUnlocked02BEDeferredOne,
		sourcePath: moonUnlockedInventoryFixtureSource,
		frameOrder: 210,
	},
	ResourceFixtureMoonUnlocked02BEDeferredTwo: {
		name:       ResourceFixtureMoonUnlocked02BEDeferredTwo,
		sourcePath: moonUnlockedInventoryFixtureSource,
		frameOrder: 211,
	},
	ResourceFixtureMoonUnlocked0068Director: {
		name:       ResourceFixtureMoonUnlocked0068Director,
		sourcePath: moonUnlockedInventoryFixtureSource,
		frameOrder: 217,
	},
	ResourceFixtureMoonUnlockedPre2ASelected: {
		name:       ResourceFixtureMoonUnlockedPre2ASelected,
		sourcePath: moonUnlockedInventoryFixtureSource,
		frameOrder: 240,
	},
	ResourceFixtureMoonUnlockedPost2ACompact: {
		name:       ResourceFixtureMoonUnlockedPost2ACompact,
		sourcePath: moonUnlockedInventoryFixtureSource,
		frameOrder: 259,
	},
	ResourceFixtureMoonUnlockedPost2ASelected: {
		name:       ResourceFixtureMoonUnlockedPost2ASelected,
		sourcePath: moonUnlockedInventoryFixtureSource,
		frameOrder: 260,
	},
	ResourceFixtureMoonUnlockedActivityPrepOne: {
		name:       ResourceFixtureMoonUnlockedActivityPrepOne,
		sourcePath: moonUnlockedInventoryFixtureSource,
		frameOrder: 308,
	},
	ResourceFixtureMoonUnlockedActivityPrepTwo: {
		name:       ResourceFixtureMoonUnlockedActivityPrepTwo,
		sourcePath: moonUnlockedInventoryFixtureSource,
		frameOrder: 309,
	},
	ResourceFixtureMoonUnlockedActivityPrepThree: {
		name:       ResourceFixtureMoonUnlockedActivityPrepThree,
		sourcePath: moonUnlockedInventoryFixtureSource,
		frameOrder: 311,
	},
	ResourceFixtureMoonUnlockedActivityPrepFour: {
		name:       ResourceFixtureMoonUnlockedActivityPrepFour,
		sourcePath: moonUnlockedInventoryFixtureSource,
		frameOrder: 313,
	},
	ResourceFixtureMarsExclusionSelectionOne: {
		name:       ResourceFixtureMarsExclusionSelectionOne,
		sourcePath: marsExclusionFixtureSource,
		frameOrder: 37864,
	},
	ResourceFixtureMarsExclusionInventory: {
		name:       ResourceFixtureMarsExclusionInventory,
		sourcePath: marsExclusionFixtureSource,
		frameOrder: 10848,
	},
	ResourceFixtureMarsExclusionSelectionTwo: {
		name:       ResourceFixtureMarsExclusionSelectionTwo,
		sourcePath: marsExclusionFixtureSource,
		frameOrder: 37869,
	},
	ResourceFixtureMarsExclusionSelectionThree: {
		name:       ResourceFixtureMarsExclusionSelectionThree,
		sourcePath: marsExclusionFixtureSource,
		frameOrder: 37870,
	},
	ResourceFixtureMarsExclusionSelectionFour: {
		name:       ResourceFixtureMarsExclusionSelectionFour,
		sourcePath: marsExclusionFixtureSource,
		frameOrder: 37877,
	},
	ResourceFixtureMarsExclusionSelectionFive: {
		name:       ResourceFixtureMarsExclusionSelectionFive,
		sourcePath: marsExclusionFixtureSource,
		frameOrder: 37878,
	},
	ResourceFixtureMarsExclusionSelectionSix: {
		name:       ResourceFixtureMarsExclusionSelectionSix,
		sourcePath: marsExclusionFixtureSource,
		frameOrder: 37887,
	},
	ResourceFixtureMarsExclusionSelectionSeven: {
		name:       ResourceFixtureMarsExclusionSelectionSeven,
		sourcePath: marsExclusionFixtureSource,
		frameOrder: 37888,
	},
	ResourceFixtureMarsExclusionPostDirectorOne: {
		name:       ResourceFixtureMarsExclusionPostDirectorOne,
		sourcePath: marsExclusionFixtureSource,
		frameOrder: 37925,
	},
	ResourceFixtureMarsExclusionPostDirectorTwo: {
		name:       ResourceFixtureMarsExclusionPostDirectorTwo,
		sourcePath: marsExclusionFixtureSource,
		frameOrder: 37926,
	},
	ResourceFixtureMarsExclusionActivityPrepZero: {
		name:       ResourceFixtureMarsExclusionActivityPrepZero,
		sourcePath: marsExclusionFixtureSource,
		frameOrder: 37969,
	},
	ResourceFixtureMarsExclusionActivityPrepOne: {
		name:       ResourceFixtureMarsExclusionActivityPrepOne,
		sourcePath: marsExclusionFixtureSource,
		frameOrder: 37970,
	},
	ResourceFixtureMarsExclusionActivityPrepTwo: {
		name:       ResourceFixtureMarsExclusionActivityPrepTwo,
		sourcePath: marsExclusionFixtureSource,
		frameOrder: 37971,
	},
	ResourceFixtureMarsExclusionActivityPrepThree: {
		name:       ResourceFixtureMarsExclusionActivityPrepThree,
		sourcePath: marsExclusionFixtureSource,
		frameOrder: 37974,
	},
	ResourceFixtureMarsExclusionActivityPrepFour: {
		name:       ResourceFixtureMarsExclusionActivityPrepFour,
		sourcePath: marsExclusionFixtureSource,
		frameOrder: 37976,
	},
	ResourceFixtureCosmodromePatrolPostDirectorOne: {
		name:       ResourceFixtureCosmodromePatrolPostDirectorOne,
		sourcePath: marsExclusionFixtureSource,
		frameOrder: 13464,
	},
	ResourceFixtureCosmodromePatrolPostDirectorTwo: {
		name:       ResourceFixtureCosmodromePatrolPostDirectorTwo,
		sourcePath: marsExclusionFixtureSource,
		frameOrder: 13465,
	},
	ResourceFixtureCosmodromePatrolActivityPrepOne: {
		name:       ResourceFixtureCosmodromePatrolActivityPrepOne,
		sourcePath: marsExclusionFixtureSource,
		frameOrder: 13538,
	},
	ResourceFixtureCosmodromePatrolActivityPrepTwo: {
		name:       ResourceFixtureCosmodromePatrolActivityPrepTwo,
		sourcePath: marsExclusionFixtureSource,
		frameOrder: 13539,
	},
	ResourceFixtureCosmodromePatrolActivityPrepThree: {
		name:       ResourceFixtureCosmodromePatrolActivityPrepThree,
		sourcePath: marsExclusionFixtureSource,
		frameOrder: 13541,
	},
	ResourceFixtureCosmodromePatrolActivityPrepFour: {
		name:       ResourceFixtureCosmodromePatrolActivityPrepFour,
		sourcePath: marsExclusionFixtureSource,
		frameOrder: 13543,
	},
	ResourceFixtureCreateInitialLoadout: {
		name:       ResourceFixtureCreateInitialLoadout,
		sourcePath: createCharacterFixtureSource,
		frameOrder: 364,
	},
	ResourceFixtureCreate02BEFirst: {
		name:       ResourceFixtureCreate02BEFirst,
		sourcePath: createCharacterFixtureSource,
		frameOrder: 399,
	},
	ResourceFixtureCreate0069: {
		name:       ResourceFixtureCreate0069,
		sourcePath: createCharacterFixtureSource,
		frameOrder: 408,
	},
	ResourceFixtureCreate0068: {
		name:       ResourceFixtureCreate0068,
		sourcePath: createCharacterFixtureSource,
		frameOrder: 420,
	},
	ResourceFixtureCreate02BESecond: {
		name:       ResourceFixtureCreate02BESecond,
		sourcePath: createCharacterFixtureSource,
		frameOrder: 428,
	},
	ResourceFixtureCreateAckGateOne: {
		name:       ResourceFixtureCreateAckGateOne,
		sourcePath: createCharacterFixtureSource,
		frameOrder: 435,
	},
	ResourceFixtureCreateAckGateTwo: {
		name:       ResourceFixtureCreateAckGateTwo,
		sourcePath: createCharacterFixtureSource,
		frameOrder: 436,
	},
}

func LoadNamedResourceFixture(name string) (ResourceFixture, bool, error) {
	resourceFixtureCache.RLock()
	cached, cachedOK := resourceFixtureCache.entries[name]
	resourceFixtureCache.RUnlock()
	if cachedOK {
		return cloneResourceFixture(cached.fixture), cached.ok, cached.err
	}

	fixture, ok, err := loadNamedResourceFixtureUncached(name)
	entry := resourceFixtureCacheEntry{fixture: fixture, ok: ok, err: err}
	resourceFixtureCache.Lock()
	if existing, exists := resourceFixtureCache.entries[name]; exists {
		entry = existing
	} else {
		resourceFixtureCache.entries[name] = entry
	}
	resourceFixtureCache.Unlock()
	return cloneResourceFixture(entry.fixture), entry.ok, entry.err
}

func loadNamedResourceFixtureUncached(name string) (ResourceFixture, bool, error) {
	switch name {
	case "", DefaultCharacterInventoryFixtureName:
		fixture, err := loadResourceFixtureFromCapture(DefaultCharacterInventoryFixtureName, defaultCharacterInventoryFixtureSource, defaultCharacterInventoryFixtureFrame)
		if err == nil {
			return fixture, true, nil
		}
		if !os.IsNotExist(err) {
			return ResourceFixture{}, false, err
		}
		fixture, err = loadResourceFixtureFromCapture(fallbackCharacterInventoryFixtureName, fallbackCharacterInventoryFixtureSource, fallbackCharacterInventoryFixtureFrame)
		if err == nil {
			return fixture, true, nil
		}
		if os.IsNotExist(err) {
			return ResourceFixture{}, false, nil
		}
		return ResourceFixture{}, false, err
	case fallbackCharacterInventoryFixtureName:
		fixture, err := loadResourceFixtureFromCapture(fallbackCharacterInventoryFixtureName, fallbackCharacterInventoryFixtureSource, fallbackCharacterInventoryFixtureFrame)
		if os.IsNotExist(err) {
			return ResourceFixture{}, false, nil
		}
		return fixture, err == nil, err
	default:
		def, ok := resourceFixtureDefs[name]
		if !ok {
			return ResourceFixture{}, false, fmt.Errorf("unknown resource fixture %q", name)
		}
		fixture, err := loadResourceFixtureFromCapture(def.name, def.sourcePath, def.frameOrder)
		if os.IsNotExist(err) {
			return ResourceFixture{}, false, nil
		}
		return fixture, err == nil, err
	}
}

func cloneResourceFixture(fixture ResourceFixture) ResourceFixture {
	fixture.Payload = append([]byte(nil), fixture.Payload...)
	fixture.List = fixture.List.Clone()
	return fixture
}

func loadResourceFixtureFromCapture(name string, sourcePath string, frameOrder int) (ResourceFixture, error) {
	resolvedPath, err := resolveRepoRelativePath(sourcePath)
	if err != nil {
		return ResourceFixture{}, err
	}
	file, err := os.Open(resolvedPath)
	if err != nil {
		return ResourceFixture{}, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 64*1024), 8*1024*1024)
	for lineNo := 1; scanner.Scan(); lineNo++ {
		var row struct {
			Kind       string `json:"kind"`
			ID         int    `json:"id"`
			Context    uint32 `json:"context"`
			FrameOrder int    `json:"frame_order"`
			PayloadHex string `json:"payload_hex"`
		}
		if err := json.Unmarshal(scanner.Bytes(), &row); err != nil {
			return ResourceFixture{}, fmt.Errorf("%s:%d: %w", sourcePath, lineNo, err)
		}
		if row.Kind != "bap_frame" || row.ID != int(MsgResourceList) || row.FrameOrder != frameOrder {
			continue
		}
		payload, err := hex.DecodeString(row.PayloadHex)
		if err != nil {
			return ResourceFixture{}, fmt.Errorf("%s:%d payload: %w", sourcePath, lineNo, err)
		}
		list, err := ParseResourceListPayload(payload)
		if err != nil {
			return ResourceFixture{}, fmt.Errorf("%s:%d resource payload: %w", sourcePath, lineNo, err)
		}

		return ResourceFixture{
			Name:       name,
			SourcePath: sourcePath,
			FrameOrder: frameOrder,
			Context:    row.Context,
			Payload:    append([]byte(nil), payload...),
			List:       list,
		}, nil
	}
	if err := scanner.Err(); err != nil {
		return ResourceFixture{}, err
	}
	return ResourceFixture{}, fmt.Errorf("resource fixture %q frame_order=%d not found in %s", name, frameOrder, sourcePath)
}

func init() {
	for name, frame := range map[string]int{
		"guardian-bootstrap": 374, "guardian-inventory": 403,
		"guardian-sync-1": 434, "guardian-0069": 441, "guardian-0068": 453, "guardian-sync-2": 460,
		"guardian-ack-1": 467, "guardian-ack-2": 468, "guardian-post-1": 475, "guardian-post-2": 476,
		"guardian-prep-1": 519, "guardian-prep-2": 520, "guardian-prep-3": 522, "guardian-prep-4": 523,
		"guardian-grant-p0": 1201, "guardian-grant-p4": 1202, "guardian-equip-p4": 1204,
		"guardian-sync-4": 532, "guardian-sync-5a": 612, "guardian-sync-5b": 613,
	} {
		resourceFixtureDefs[name] = resourceFixtureDef{name: name, sourcePath: guardianSource, frameOrder: frame}
	}
}

func init() {
	for name, frame := range map[string]int{"city-prep-1": 3540, "city-prep-2": 3541, "city-prep-3": 3543, "city-prep-4": 3544, "city-completion": 3686} {
		resourceFixtureDefs[name] = resourceFixtureDef{name: name, sourcePath: cityArrivalSource, frameOrder: frame}
	}
}

func init() {
	for name, frame := range map[string]int{
		"restoration-post-director-1": 1899, "restoration-post-director-2": 1900,
		"restoration-prep-1": 1942, "restoration-prep-2": 1943, "restoration-prep-3": 1945, "restoration-prep-4": 1947,
	} {
		resourceFixtureDefs[name] = resourceFixtureDef{name: name, sourcePath: restorationFixtureSource, frameOrder: frame}
	}
}

func init() {
	for suffix, frame := range map[string]int{"post-director-1": 44736, "post-director-2": 44737, "prep-1": 44777, "prep-2": 44778, "prep-3": 44780, "prep-4": 44782} {
		name := "dark-within-" + suffix
		resourceFixtureDefs[name] = resourceFixtureDef{name: name, sourcePath: restorationFixtureSource, frameOrder: frame}
	}
}

func init() {
	for suffix, frame := range map[string]int{"post-director-1": 54858, "post-director-2": 54859, "prep-1": 54903, "prep-2": 54904, "prep-3": 54906, "prep-4": 54908} {
		name := "warmind-" + suffix
		resourceFixtureDefs[name] = resourceFixtureDef{name: name, sourcePath: restorationFixtureSource, frameOrder: frame}
	}
}

func init() {
	for suffix, frame := range map[string]int{"post-director-1": 1660, "post-director-2": 1661, "prep-1": 1770, "prep-2": 1771, "prep-3": 1773, "prep-4": 1775} {
		name := "strike-" + suffix
		resourceFixtureDefs[name] = resourceFixtureDef{name: name, sourcePath: strikeFixtureSource, frameOrder: frame}
	}
}
