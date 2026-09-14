package bap

import (
	"bufio"
	"bytes"
	"context"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"

	"github.com/kallsyms/d1-server/v2/internal/db"
	"github.com/kallsyms/d1-server/v2/internal/investment"
)

const (
	defaultAccountParentKey                          = 0x4000000007bad13f
	runtimeItemChildToken                            = BAP7BTokenRuntimeItem
	accountSummaryChildToken                         = BAP7BTokenAccountContainer
	selectedCharacterSummaryChildToken               = BAP7BTokenSelectedActivity
	itemRowBodyLen                                   = 155
	itemKindBitOffset                                = 217
	itemKindBitWidth                                 = 16
	itemReferenceKindBeforeKey                       = 17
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

type ProjectionOptions struct {
	UseFixture  bool
	FixtureName string
}

// NormalizeCharacterInventoryFixtureName maps user-facing progression
// snapshot aliases to the capture-backed fixture names used by the projector.
// Keeping this independent from destination projection lets experiments use a
// later, coherent character snapshot without also replacing Director/launch
// choreography.
func NormalizeCharacterInventoryFixtureName(value string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "":
		return "", nil
	case "tower", "tower-solo", DefaultCharacterInventoryFixtureName:
		return DefaultCharacterInventoryFixtureName, nil
	case "moon", "moon-unlocked", ResourceFixtureMoonUnlockedInventory:
		return ResourceFixtureMoonUnlockedInventory, nil
	case "venus", "venus-mission", ResourceFixtureVenusMissionInventory:
		return ResourceFixtureVenusMissionInventory, nil
	case "mars", "mars-exclusion", ResourceFixtureMarsExclusionInventory:
		return ResourceFixtureMarsExclusionInventory, nil
	case "reef", "reef-unlocked", ResourceFixtureReefUnlockedInventory:
		return ResourceFixtureReefUnlockedInventory, nil
	case "reef-preunlock", ResourceFixtureReefPreUnlockInventory:
		return ResourceFixtureReefPreUnlockInventory, nil
	default:
		return "", fmt.Errorf("unknown character inventory fixture %q", value)
	}
}

const (
	DestinationProjectionModeTowerInventory                          = "tower_inventory"
	DestinationProjectionModeMoonInventory                           = "moon_inventory"
	DestinationProjectionModeMoonAccount                             = "moon_account"
	DestinationProjectionModeMoonSelected                            = "moon_selected"
	DestinationProjectionModeMoonRuntime                             = "moon_runtime"
	DestinationProjectionModeMoonSelectedRuntime                     = "moon_selected_runtime"
	DestinationProjectionModeMoonSelectedDestRows                    = "moon_selected_destrows"
	DestinationProjectionModeMoonSelectedQuestRows                   = "moon_selected_questrows"
	DestinationProjectionModeMoonSelected8DBE                        = "moon_selected_8dbe"
	DestinationProjectionModeMoonSelectedSupport87                   = "moon_selected_support87"
	DestinationProjectionModeMoonSelected8DC9                        = "moon_selected_8dc9"
	DestinationProjectionModeMoonSelected98C1                        = "moon_selected_98c1"
	DestinationProjectionModeMoonSelectedDest98C1                    = "moon_selected_destrows_98c1"
	DestinationProjectionModeMoonSelectedDest98C3                    = "moon_selected_destrows_98c3"
	DestinationProjectionModeMoonWorldsGrave                         = "moon_worldsgrave_inventory"
	DestinationProjectionModeMoonWorldsGraveDest                     = "moon_worldsgrave_dest"
	DestinationProjectionModeMoonWorldsGraveQuest                    = "moon_worldsgrave_quest"
	DestinationProjectionModeMoonWorldsGraveMinimal                  = "moon_worldsgrave_dest_quest"
	DestinationProjectionModeMoonWorldsGraveRevertQuest              = "moon_worldsgrave_revert_quest"
	DestinationProjectionModeMoonWorldsGraveWithStaleOther           = "moon_worldsgrave_with_stale_other"
	DestinationProjectionModeMoonWorldsGraveRevertOther              = "moon_worldsgrave_revert_other"
	DestinationProjectionModeMoonWorldsGraveRevertOther81            = "moon_worldsgrave_revert_other_add_81xx"
	DestinationProjectionModeMoonWorldsGraveRevertOther95            = "moon_worldsgrave_revert_other_add_95xx"
	DestinationProjectionModeMoonWorldsGraveRevertOther8150          = "moon_worldsgrave_revert_other_add_8150"
	DestinationProjectionModeMoonWorldsGraveRevertOther8158          = "moon_worldsgrave_revert_other_add_8158"
	DestinationProjectionModeMoonWorldsGraveRevertOther954E          = "moon_worldsgrave_revert_other_add_954e"
	DestinationProjectionModeMoonWorldsGraveRevertOther9558          = "moon_worldsgrave_revert_other_add_9558"
	DestinationProjectionModeMoonP0                                  = "moon_p0"
	DestinationProjectionModeMoonP0P2                                = "moon_p0_p2"
	DestinationProjectionModeMoonP0P2P4                              = "moon_p0_p2_p4"
	DestinationProjectionModeMoonPre2A                               = "moon_pre2a"
	DestinationProjectionModeMoonFullCompanions                      = "moon_full_companions"
	DestinationProjectionModeMarsExclusionZoneFullCompanions         = "mars_exclusion_zone_full_companions"
	DestinationProjectionModeVenusMission                            = "venus_20260728_mission"
	DestinationProjectionModeReefInventory                           = "reef_20260731_inventory"
	DestinationProjectionModeReefPreUnlock                           = "reef_20260730_preunlock"
	DestinationProjectionModeReefQuest98E6                           = "reef_20260731_quest_98e6"
	DestinationProjectionModeReefQuestBlock                          = "reef_20260731_quest_block"
	DestinationProjectionModeReefWithoutLateQuest                    = "reef_20260731_without_late_quest"
	DestinationProjectionModeReefRevertRefsAll                       = "reef_20260731_revert_refs_all"
	DestinationProjectionModeReefRevertRefsLow                       = "reef_20260731_revert_refs_low"
	DestinationProjectionModeReefRevertRefsMid                       = "reef_20260731_revert_refs_mid"
	DestinationProjectionModeReefRevertRefsHigh                      = "reef_20260731_revert_refs_high"
	DestinationProjectionModeReefTowerAddRefsAll                     = "reef_tower_add_refs_all"
	DestinationProjectionModeReefTowerAddRefsLow                     = "reef_tower_add_refs_low"
	DestinationProjectionModeReefTowerAddRefsMid                     = "reef_tower_add_refs_mid"
	DestinationProjectionModeReefTowerAddRefsHigh                    = "reef_tower_add_refs_high"
	DestinationProjectionModeReefTowerAddRefsSelected                = "reef_tower_add_refs_selected"
	DestinationProjectionModeReefTowerAddRefsSelectedLow             = "reef_tower_add_refs_selected_low"
	DestinationProjectionModeReefTowerAddRefsSelectedMid             = "reef_tower_add_refs_selected_mid"
	DestinationProjectionModeReefTowerAddRefsSelectedMidA            = "reef_tower_add_refs_selected_mid_a"
	DestinationProjectionModeReefTowerAddRefsSelectedMidB            = "reef_tower_add_refs_selected_mid_b"
	DestinationProjectionModeReefTowerAddRefsSelectedMidB1           = "reef_tower_add_refs_selected_mid_b1"
	DestinationProjectionModeReefTowerAddRefsSelectedMidB2           = "reef_tower_add_refs_selected_mid_b2"
	DestinationProjectionModeReefTowerAddRefsSelectedMidB1A          = "reef_tower_add_refs_selected_mid_b1_a"
	DestinationProjectionModeReefTowerAddRefsSelectedMidB1B          = "reef_tower_add_refs_selected_mid_b1_b"
	DestinationProjectionModeReefTowerAddRefsSelectedMidB1AHead      = "reef_tower_add_refs_selected_mid_b1_a_head"
	DestinationProjectionModeReefTowerAddRefsSelectedMidB1ATail      = "reef_tower_add_refs_selected_mid_b1_a_tail"
	DestinationProjectionModeReefTowerAddRefsSelectedHeadEarly       = "reef_tower_add_refs_selected_head_early"
	DestinationProjectionModeReefTowerAddRefsSelectedHeadLate        = "reef_tower_add_refs_selected_head_late"
	DestinationProjectionModeReefTowerAddRefsSelectedBytes3829To382D = "reef_tower_add_refs_selected_bytes_3829_382d"
	DestinationProjectionModeReefTowerAddRefsSelectedBytes382FTo3832 = "reef_tower_add_refs_selected_bytes_382f_3832"
	DestinationProjectionModeReefTowerAddRefsSelectedEntries515254   = "reef_tower_add_refs_selected_entries_51_52_54"
	DestinationProjectionModeReefTowerAddRefsSelectedEntries575859   = "reef_tower_add_refs_selected_entries_57_58_59"
	DestinationProjectionModeReefTowerAddRefsSelectedEntries5859     = "reef_tower_add_refs_selected_entries_58_59"
	DestinationProjectionModeReefTowerAddRefsSelectedEntry51         = "reef_tower_add_refs_selected_entry_51"
	DestinationProjectionModeReefTowerAddRefsSelectedEntry52         = "reef_tower_add_refs_selected_entry_52"
	DestinationProjectionModeReefTowerAddRefsSelectedEntry54         = "reef_tower_add_refs_selected_entry_54"
	DestinationProjectionModeReefTowerAddRefsSelectedEntry57         = "reef_tower_add_refs_selected_entry_57"
	DestinationProjectionModeReefTowerAddRefsSelectedEntry58         = "reef_tower_add_refs_selected_entry_58"
	DestinationProjectionModeReefTowerAddRefsSelectedEntry59         = "reef_tower_add_refs_selected_entry_59"
	DestinationProjectionModeReefTowerSelectedEntry57                = "reef_tower_selected_entry_57"
	DestinationProjectionModeReefRevertSelectedEntry57               = "reef_20260731_revert_selected_entry_57"
	DestinationProjectionModeReefTowerSelectedMarsDelta              = "reef_tower_selected_mars_delta"
	DestinationProjectionModeReefTowerSelectedMarsDeltaLow           = "reef_tower_selected_mars_delta_low"
	DestinationProjectionModeReefTowerSelectedMarsDeltaHigh          = "reef_tower_selected_mars_delta_high"
	DestinationProjectionModeReefTowerSelectedEntry47                = "reef_tower_selected_entry_47"
	DestinationProjectionModeReefTowerSelectedEntries6465            = "reef_tower_selected_entries_64_65"
	DestinationProjectionModeReefTowerSelectedEntry64                = "reef_tower_selected_entry_64"
	DestinationProjectionModeReefTowerSelectedEntry65                = "reef_tower_selected_entry_65"
	DestinationProjectionModeReefRevertSelectedEntry65               = "reef_20260731_revert_selected_entry_65"
	DestinationProjectionModeReefTowerSelectedAllEntries7            = "reef_tower_selected_all_entries_7"
	DestinationProjectionModeReefTowerSelectedAll2048Entries7        = "reef_tower_selected_all_2048_entries_7"
	DestinationProjectionModeReefTowerSelectedDreadnaughtEntry879    = "reef_tower_selected_entry_879_dreadnaught"
	DestinationProjectionModeReefTowerSelectedTakenKingCampaign7     = "reef_tower_selected_taken_king_campaign_entries_7"
	DestinationProjectionModeReefTowerAddRefsSelectedByte3834        = "reef_tower_add_refs_selected_byte_3834"
	DestinationProjectionModeReefTowerAddRefsSelectedHigh            = "reef_tower_add_refs_selected_high"
	DestinationProjectionModeReefTowerAddRefsSelectedLowMid          = "reef_tower_add_refs_selected_low_mid"
	DestinationProjectionModeReefTowerAddRefsRuntime82C6             = "reef_tower_add_refs_runtime_82c6"
	DestinationProjectionModeReefTowerAddRefsAccount                 = "reef_tower_add_refs_account"
	DestinationProjectionModeReefTowerAccountOnly                    = "reef_tower_account_only"
	DestinationProjectionModeReefWithoutAccountField                 = "reef_without_account_field"
)

const (
	selectedInventoryReferenceKeyBaseBit        = 0x17d
	selectedInventoryReferenceEntryBeforeKeyBit = 18
	selectedInventoryReferenceSlotWidthBit      = 0xb5
)

type ItemReceivedResourceUpdateInput struct {
	ParentKeyHex  string
	Sequence      uint32
	RuntimeKeyHex string
	RawBAPKind    uint16
}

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

const (
	marsExclusionProgressionFirstFrame = 10848
	marsExclusionProgressionLastFrame  = 37888
	marsExclusionProgressionFrameCount = 526
)

var marsExclusionProgressionFixtureCache struct {
	sync.Once
	fixtures []ResourceFixture
	err      error
}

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

func ProjectCharacterInventory(ctx context.Context, store *db.Store, characterID string, sequence uint32) ([]byte, error) {
	return ProjectCharacterInventoryWithOptions(ctx, store, characterID, sequence, ProjectionOptions{
		UseFixture: true,
	})
}

func ProjectCharacterInventoryWithOptions(ctx context.Context, store *db.Store, characterID string, sequence uint32, opts ProjectionOptions) ([]byte, error) {
	if store == nil {
		return nil, fmt.Errorf("nil DB store")
	}
	character, err := store.Character(ctx, characterID)
	if err != nil {
		return nil, err
	}
	unlockFlagOverrides, err := investment.CharacterUnlockFlags(character.ProgressionJSON)
	if err != nil {
		return nil, fmt.Errorf("character %s unlock flags: %w", characterID, err)
	}
	mode := CharacterDestinationProjectionMode(ctx, store, characterID)
	if mode == DestinationProjectionModeMarsExclusionZoneFullCompanions {
		// Mars visibility and the two direct statuses on Director node 0x00c1
		// are distinct. The retail Exclusion Zone launch snapshot has the book
		// visibility flag exposed while both node statuses remain at their
		// captured pre-completion value. Preserve any explicit character override.
		for sourceSlot, value := range map[int]uint8{70: 7, 555: 3, 556: 3} {
			if _, exists := unlockFlagOverrides[sourceSlot]; !exists {
				unlockFlagOverrides[sourceSlot] = value
			}
		}
	}
	applyUnlockFlagOverrides := func(payload []byte, projectionErr error) ([]byte, error) {
		if projectionErr != nil {
			return nil, projectionErr
		}
		payload, err := applyCharacterUnlockFlagOverrides(payload, unlockFlagOverrides)
		if err != nil {
			return nil, err
		}
		return ProjectPersistedQuestProgress(ctx, store, characterID, payload)
	}
	items, err := store.ItemsForCharacter(ctx, characterID)
	if err != nil {
		return nil, err
	}
	selectedRefs, err := store.ListSelectedItemReferences(ctx, characterID)
	if err != nil {
		return nil, err
	}
	if opts.UseFixture {
		name := opts.FixtureName
		if name == "" {
			name = characterInventoryFixtureName(ctx, store, characterID)
		}
		if opts.FixtureName == "" && isReefBisectionMode(mode) {
			return applyUnlockFlagOverrides(projectMixedDestinationInventoryFixture(mode, sequence))
		}
		if opts.FixtureName == "" && name == ResourceFixtureMoonUnlockedInventory {
			switch {
			case mode == DestinationProjectionModeTowerInventory:
				name = DefaultCharacterInventoryFixtureName
			case mode == DestinationProjectionModeMoonWorldsGrave:
				name = ResourceFixtureMoonWorldsGraveInventory
			case isMixedDestinationInventoryMode(mode):
				return applyUnlockFlagOverrides(projectMixedDestinationInventoryFixture(mode, sequence))
			}
		}
		if fixture, ok, err := LoadNamedResourceFixture(name); err != nil {
			return nil, err
		} else if ok {
			return applyUnlockFlagOverrides(projectCharacterInventoryFromFixture(fixture, items, selectedRefs, sequence))
		}
	}
	parent := ResourceParent{
		Type:     4,
		Key:      defaultAccountParentKey,
		Sequence: sequence,
		Flags:    1,
	}
	for _, item := range items {
		runtimeKey, err := parseHexUint64(item.RuntimeKeyHex)
		if err != nil {
			return nil, fmt.Errorf("item %s runtime key: %w", item.ID, err)
		}
		parent.Children = append(parent.Children, ResourceChild{
			Token: runtimeItemChildToken,
			Key:   runtimeKey,
			Body:  projectRuntimeItemRow(runtimeKey, uint16(item.RawBAPKind)),
		})
	}
	return applyUnlockFlagOverrides(ResourceList{Parents: []ResourceParent{parent}}.MarshalPayload())
}

func characterInventoryFixtureName(ctx context.Context, store *db.Store, characterID string) string {
	progression := characterProgressionMap(ctx, store, characterID)
	if progression["guardian_intro"] == true {
		return "guardian-inventory"
	}
	if normalizeProjectedDestination(progression["last_destination"]) == "venus" ||
		normalizeProjectedDestination(progression["orbit_background"]) == "venus" {
		return ResourceFixtureVenusMissionInventory
	}
	if normalizeProjectedDestination(progression["last_destination"]) == "reef" ||
		normalizeProjectedDestination(progression["orbit_background"]) == "reef" {
		return ResourceFixtureReefUnlockedInventory
	}
	if normalizeProjectedDestination(progression["last_destination"]) == "moon" ||
		normalizeProjectedDestination(progression["orbit_background"]) == "moon" {
		return ResourceFixtureMoonUnlockedInventory
	}
	if normalizeProjectedDestination(progression["last_destination"]) == "mars" ||
		normalizeProjectedDestination(progression["orbit_background"]) == "mars" {
		return ResourceFixtureMarsExclusionInventory
	}
	return DefaultCharacterInventoryFixtureName
}

func CharacterDestinationProjectionMode(ctx context.Context, store *db.Store, characterID string) string {
	progression := characterProgressionMap(ctx, store, characterID)
	destination := normalizeProjectedDestination(progression["last_destination"])
	if destination == "" {
		destination = normalizeProjectedDestination(progression["orbit_background"])
	}
	if destination == "venus" {
		return DestinationProjectionModeVenusMission
	}
	if destination == "mars" {
		return DestinationProjectionModeMarsExclusionZoneFullCompanions
	}
	if destination != "moon" && destination != "reef" {
		return ""
	}
	mode, err := NormalizeDestinationProjectionMode(progression["destination_projection_mode"])
	if err != nil {
		return ""
	}
	if destination == "reef" && mode == "" {
		return DestinationProjectionModeReefInventory
	}
	return mode
}

func characterProgressionMap(ctx context.Context, store *db.Store, characterID string) map[string]any {
	progression := map[string]any{}
	if store == nil || strings.TrimSpace(characterID) == "" {
		return progression
	}
	character, err := store.Character(ctx, characterID)
	if err != nil || character.ProgressionJSON == "" {
		return progression
	}
	if err := json.Unmarshal([]byte(character.ProgressionJSON), &progression); err != nil {
		return map[string]any{}
	}
	return progression
}

func normalizeProjectedDestination(value any) string {
	text, ok := value.(string)
	if !ok {
		return ""
	}
	text = strings.ToLower(strings.TrimSpace(text))
	text = strings.ReplaceAll(text, " ", "_")
	text = strings.ReplaceAll(text, "-", "_")
	switch text {
	case "moon", "luna", "the_moon":
		return "moon"
	default:
		return text
	}
}

func SupportedDestinationProjectionModes() []string {
	return []string{
		DestinationProjectionModeTowerInventory,
		DestinationProjectionModeMoonInventory,
		DestinationProjectionModeMoonAccount,
		DestinationProjectionModeMoonSelected,
		DestinationProjectionModeMoonRuntime,
		DestinationProjectionModeMoonSelectedRuntime,
		DestinationProjectionModeMoonSelectedDestRows,
		DestinationProjectionModeMoonSelectedQuestRows,
		DestinationProjectionModeMoonSelected8DBE,
		DestinationProjectionModeMoonSelectedSupport87,
		DestinationProjectionModeMoonSelected8DC9,
		DestinationProjectionModeMoonSelected98C1,
		DestinationProjectionModeMoonSelectedDest98C1,
		DestinationProjectionModeMoonSelectedDest98C3,
		DestinationProjectionModeMoonWorldsGrave,
		DestinationProjectionModeMoonWorldsGraveDest,
		DestinationProjectionModeMoonWorldsGraveQuest,
		DestinationProjectionModeMoonWorldsGraveMinimal,
		DestinationProjectionModeMoonWorldsGraveRevertQuest,
		DestinationProjectionModeMoonWorldsGraveWithStaleOther,
		DestinationProjectionModeMoonWorldsGraveRevertOther,
		DestinationProjectionModeMoonWorldsGraveRevertOther81,
		DestinationProjectionModeMoonWorldsGraveRevertOther95,
		DestinationProjectionModeMoonWorldsGraveRevertOther8150,
		DestinationProjectionModeMoonWorldsGraveRevertOther8158,
		DestinationProjectionModeMoonWorldsGraveRevertOther954E,
		DestinationProjectionModeMoonWorldsGraveRevertOther9558,
		DestinationProjectionModeMoonP0,
		DestinationProjectionModeMoonP0P2,
		DestinationProjectionModeMoonP0P2P4,
		DestinationProjectionModeMoonPre2A,
		DestinationProjectionModeMoonFullCompanions,
		DestinationProjectionModeMarsExclusionZoneFullCompanions,
		DestinationProjectionModeVenusMission,
		DestinationProjectionModeReefInventory,
		DestinationProjectionModeReefPreUnlock,
		DestinationProjectionModeReefQuest98E6,
		DestinationProjectionModeReefQuestBlock,
		DestinationProjectionModeReefWithoutLateQuest,
		DestinationProjectionModeReefRevertRefsAll,
		DestinationProjectionModeReefRevertRefsLow,
		DestinationProjectionModeReefRevertRefsMid,
		DestinationProjectionModeReefRevertRefsHigh,
		DestinationProjectionModeReefTowerAddRefsAll,
		DestinationProjectionModeReefTowerAddRefsLow,
		DestinationProjectionModeReefTowerAddRefsMid,
		DestinationProjectionModeReefTowerAddRefsHigh,
		DestinationProjectionModeReefTowerAddRefsSelected,
		DestinationProjectionModeReefTowerAddRefsSelectedLow,
		DestinationProjectionModeReefTowerAddRefsSelectedMid,
		DestinationProjectionModeReefTowerAddRefsSelectedMidA,
		DestinationProjectionModeReefTowerAddRefsSelectedMidB,
		DestinationProjectionModeReefTowerAddRefsSelectedMidB1,
		DestinationProjectionModeReefTowerAddRefsSelectedMidB2,
		DestinationProjectionModeReefTowerAddRefsSelectedMidB1A,
		DestinationProjectionModeReefTowerAddRefsSelectedMidB1B,
		DestinationProjectionModeReefTowerAddRefsSelectedMidB1AHead,
		DestinationProjectionModeReefTowerAddRefsSelectedMidB1ATail,
		DestinationProjectionModeReefTowerAddRefsSelectedHeadEarly,
		DestinationProjectionModeReefTowerAddRefsSelectedHeadLate,
		DestinationProjectionModeReefTowerAddRefsSelectedBytes3829To382D,
		DestinationProjectionModeReefTowerAddRefsSelectedBytes382FTo3832,
		DestinationProjectionModeReefTowerAddRefsSelectedEntries515254,
		DestinationProjectionModeReefTowerAddRefsSelectedEntries575859,
		DestinationProjectionModeReefTowerAddRefsSelectedEntries5859,
		DestinationProjectionModeReefTowerAddRefsSelectedEntry51,
		DestinationProjectionModeReefTowerAddRefsSelectedEntry52,
		DestinationProjectionModeReefTowerAddRefsSelectedEntry54,
		DestinationProjectionModeReefTowerAddRefsSelectedEntry57,
		DestinationProjectionModeReefTowerAddRefsSelectedEntry58,
		DestinationProjectionModeReefTowerAddRefsSelectedEntry59,
		DestinationProjectionModeReefTowerSelectedEntry57,
		DestinationProjectionModeReefRevertSelectedEntry57,
		DestinationProjectionModeReefTowerSelectedMarsDelta,
		DestinationProjectionModeReefTowerSelectedMarsDeltaLow,
		DestinationProjectionModeReefTowerSelectedMarsDeltaHigh,
		DestinationProjectionModeReefTowerSelectedEntry47,
		DestinationProjectionModeReefTowerSelectedEntries6465,
		DestinationProjectionModeReefTowerSelectedEntry64,
		DestinationProjectionModeReefTowerSelectedEntry65,
		DestinationProjectionModeReefRevertSelectedEntry65,
		DestinationProjectionModeReefTowerSelectedAllEntries7,
		DestinationProjectionModeReefTowerSelectedAll2048Entries7,
		DestinationProjectionModeReefTowerSelectedDreadnaughtEntry879,
		DestinationProjectionModeReefTowerSelectedTakenKingCampaign7,
		DestinationProjectionModeReefTowerAddRefsSelectedByte3834,
		DestinationProjectionModeReefTowerAddRefsSelectedHigh,
		DestinationProjectionModeReefTowerAddRefsSelectedLowMid,
		DestinationProjectionModeReefTowerAddRefsRuntime82C6,
		DestinationProjectionModeReefTowerAddRefsAccount,
		DestinationProjectionModeReefTowerAccountOnly,
		DestinationProjectionModeReefWithoutAccountField,
	}
}

func NormalizeDestinationProjectionMode(value any) (string, error) {
	text, ok := value.(string)
	if !ok {
		return "", nil
	}
	text = strings.ToLower(strings.TrimSpace(text))
	text = strings.ReplaceAll(text, " ", "_")
	text = strings.ReplaceAll(text, "-", "_")
	switch text {
	case "tower", "tower_inventory", "none", "no_moon_inventory":
		return DestinationProjectionModeTowerInventory, nil
	case "", "default", "inventory", "selected_inventory", "moon":
		return DestinationProjectionModeMoonInventory, nil
	case DestinationProjectionModeMoonInventory:
		return DestinationProjectionModeMoonInventory, nil
	case "account", "moon_account":
		return DestinationProjectionModeMoonAccount, nil
	case "selected", "selected_only", "moon_selected":
		return DestinationProjectionModeMoonSelected, nil
	case "runtime", "runtime_only", "moon_runtime":
		return DestinationProjectionModeMoonRuntime, nil
	case "selected_runtime", "moon_selected_runtime":
		return DestinationProjectionModeMoonSelectedRuntime, nil
	case "selected_destrows", "destrows", "destination_rows", "moon_selected_destrows":
		return DestinationProjectionModeMoonSelectedDestRows, nil
	case "selected_questrows", "questrows", "quest_rows", "moon_selected_questrows":
		return DestinationProjectionModeMoonSelectedQuestRows, nil
	case "selected_8dbe", "8dbe", "moon_8dbe", "moon_selected_8dbe":
		return DestinationProjectionModeMoonSelected8DBE, nil
	case "selected_support87", "support87", "87_support", "moon_support87", "moon_selected_support87":
		return DestinationProjectionModeMoonSelectedSupport87, nil
	case "selected_8dc9", "8dc9", "moon_8dc9", "moon_selected_8dc9":
		return DestinationProjectionModeMoonSelected8DC9, nil
	case "selected_98c1", "98c1", "dark_beyond", "moon_98c1", "moon_selected_98c1":
		return DestinationProjectionModeMoonSelected98C1, nil
	case "selected_destrows_98c1", "destrows_98c1", "destination_rows_98c1", "moon_selected_destrows_98c1":
		return DestinationProjectionModeMoonSelectedDest98C1, nil
	case "selected_destrows_98c3", "destrows_98c3", "destination_rows_98c3", "moon_selected_destrows_98c3":
		return DestinationProjectionModeMoonSelectedDest98C3, nil
	case "worlds_grave", "world's_grave", "worlds_grave_full", "world's_grave_full", "moon_worldsgrave", "moon_worlds_grave", "moon_worldsgrave_inventory", "moon_worlds_grave_inventory", "post_dark_beyond":
		return DestinationProjectionModeMoonWorldsGrave, nil
	case "worlds_grave_dest", "world's_grave_dest", "worlds_grave_destination", "world's_grave_destination", "moon_worldsgrave_dest", "moon_worlds_grave_dest", "post_dark_beyond_dest":
		return DestinationProjectionModeMoonWorldsGraveDest, nil
	case "worlds_grave_quest", "world's_grave_quest", "worlds_grave_progress", "world's_grave_progress", "moon_worldsgrave_quest", "moon_worlds_grave_quest", "moon_worldsgrave_progress", "moon_worlds_grave_progress", "post_dark_beyond_quest", "post_dark_beyond_progress":
		return DestinationProjectionModeMoonWorldsGraveQuest, nil
	case "worlds_grave_dest_quest", "world's_grave_dest_quest", "worlds_grave_destination_quest", "worlds_grave_minimal", "world's_grave_minimal", "moon_worldsgrave_dest_quest", "moon_worlds_grave_dest_quest", "post_dark_beyond_minimal":
		return DestinationProjectionModeMoonWorldsGraveMinimal, nil
	case "worlds_grave_revert_quest", "world's_grave_revert_quest", "moon_worldsgrave_revert_quest", "moon_worlds_grave_revert_quest", "post_dark_beyond_revert_quest":
		return DestinationProjectionModeMoonWorldsGraveRevertQuest, nil
	case "worlds_grave_with_stale_other", "world's_grave_with_stale_other", "moon_worldsgrave_with_stale_other", "moon_worlds_grave_with_stale_other", "post_dark_beyond_with_stale_other":
		return DestinationProjectionModeMoonWorldsGraveWithStaleOther, nil
	case "worlds_grave_revert_other", "world's_grave_revert_other", "moon_worldsgrave_revert_other", "moon_worlds_grave_revert_other", "post_dark_beyond_revert_other":
		return DestinationProjectionModeMoonWorldsGraveRevertOther, nil
	case "worlds_grave_revert_other_add_81xx", "worlds_grave_revert_other_81xx", "moon_worldsgrave_revert_other_add_81xx", "moon_worlds_grave_revert_other_add_81xx", "post_dark_beyond_revert_other_add_81xx":
		return DestinationProjectionModeMoonWorldsGraveRevertOther81, nil
	case "worlds_grave_revert_other_add_95xx", "worlds_grave_revert_other_95xx", "moon_worldsgrave_revert_other_add_95xx", "moon_worlds_grave_revert_other_add_95xx", "post_dark_beyond_revert_other_add_95xx":
		return DestinationProjectionModeMoonWorldsGraveRevertOther95, nil
	case "worlds_grave_revert_other_add_8150", "moon_worldsgrave_revert_other_add_8150", "post_dark_beyond_revert_other_add_8150":
		return DestinationProjectionModeMoonWorldsGraveRevertOther8150, nil
	case "worlds_grave_revert_other_add_8158", "moon_worldsgrave_revert_other_add_8158", "post_dark_beyond_revert_other_add_8158":
		return DestinationProjectionModeMoonWorldsGraveRevertOther8158, nil
	case "worlds_grave_revert_other_add_954e", "moon_worldsgrave_revert_other_add_954e", "post_dark_beyond_revert_other_add_954e":
		return DestinationProjectionModeMoonWorldsGraveRevertOther954E, nil
	case "worlds_grave_revert_other_add_9558", "moon_worldsgrave_revert_other_add_9558", "post_dark_beyond_revert_other_add_9558":
		return DestinationProjectionModeMoonWorldsGraveRevertOther9558, nil
	case "p0", DestinationProjectionModeMoonP0:
		return DestinationProjectionModeMoonP0, nil
	case "p0_p2", DestinationProjectionModeMoonP0P2:
		return DestinationProjectionModeMoonP0P2, nil
	case "p0_p2_p4", "director", DestinationProjectionModeMoonP0P2P4:
		return DestinationProjectionModeMoonP0P2P4, nil
	case "pre2a", "pre_2a", DestinationProjectionModeMoonPre2A:
		return DestinationProjectionModeMoonPre2A, nil
	case "full", "companions", "full_companions", DestinationProjectionModeMoonFullCompanions:
		return DestinationProjectionModeMoonFullCompanions, nil
	case "mars", "mars_exclusion", "mars_exclusion_zone", DestinationProjectionModeMarsExclusionZoneFullCompanions:
		return DestinationProjectionModeMarsExclusionZoneFullCompanions, nil
	case "venus", "venus_mission", DestinationProjectionModeVenusMission:
		return DestinationProjectionModeVenusMission, nil
	case "reef", "reef_inventory", DestinationProjectionModeReefInventory:
		return DestinationProjectionModeReefInventory, nil
	case "reef_preunlock", "preunlock", DestinationProjectionModeReefPreUnlock:
		return DestinationProjectionModeReefPreUnlock, nil
	case "reef_quest", "reef_quest_98e6", "quest_98e6", DestinationProjectionModeReefQuest98E6:
		return DestinationProjectionModeReefQuest98E6, nil
	case "reef_quest_block", "quest_block", DestinationProjectionModeReefQuestBlock:
		return DestinationProjectionModeReefQuestBlock, nil
	case "reef_without_late_quest", "without_late_quest", "reef_revert_quest", DestinationProjectionModeReefWithoutLateQuest:
		return DestinationProjectionModeReefWithoutLateQuest, nil
	case "reef_revert_refs_all", "revert_refs_all", DestinationProjectionModeReefRevertRefsAll:
		return DestinationProjectionModeReefRevertRefsAll, nil
	case "reef_revert_refs_low", "revert_refs_low", DestinationProjectionModeReefRevertRefsLow:
		return DestinationProjectionModeReefRevertRefsLow, nil
	case "reef_revert_refs_mid", "revert_refs_mid", DestinationProjectionModeReefRevertRefsMid:
		return DestinationProjectionModeReefRevertRefsMid, nil
	case "reef_revert_refs_high", "revert_refs_high", DestinationProjectionModeReefRevertRefsHigh:
		return DestinationProjectionModeReefRevertRefsHigh, nil
	case "reef_add_refs_all", "tower_add_refs_all", DestinationProjectionModeReefTowerAddRefsAll:
		return DestinationProjectionModeReefTowerAddRefsAll, nil
	case "reef_add_refs_low", "tower_add_refs_low", DestinationProjectionModeReefTowerAddRefsLow:
		return DestinationProjectionModeReefTowerAddRefsLow, nil
	case "reef_add_refs_mid", "tower_add_refs_mid", DestinationProjectionModeReefTowerAddRefsMid:
		return DestinationProjectionModeReefTowerAddRefsMid, nil
	case "reef_add_refs_high", "tower_add_refs_high", DestinationProjectionModeReefTowerAddRefsHigh:
		return DestinationProjectionModeReefTowerAddRefsHigh, nil
	case "reef_add_refs_selected", "tower_add_refs_selected", DestinationProjectionModeReefTowerAddRefsSelected:
		return DestinationProjectionModeReefTowerAddRefsSelected, nil
	case "reef_add_refs_selected_low", "tower_add_refs_selected_low", DestinationProjectionModeReefTowerAddRefsSelectedLow:
		return DestinationProjectionModeReefTowerAddRefsSelectedLow, nil
	case "reef_add_refs_selected_mid", "tower_add_refs_selected_mid", DestinationProjectionModeReefTowerAddRefsSelectedMid:
		return DestinationProjectionModeReefTowerAddRefsSelectedMid, nil
	case "reef_add_refs_selected_mid_a", "tower_add_refs_selected_mid_a", DestinationProjectionModeReefTowerAddRefsSelectedMidA:
		return DestinationProjectionModeReefTowerAddRefsSelectedMidA, nil
	case "reef_add_refs_selected_mid_b", "tower_add_refs_selected_mid_b", DestinationProjectionModeReefTowerAddRefsSelectedMidB:
		return DestinationProjectionModeReefTowerAddRefsSelectedMidB, nil
	case "reef_add_refs_selected_mid_b1", "tower_add_refs_selected_mid_b1", DestinationProjectionModeReefTowerAddRefsSelectedMidB1:
		return DestinationProjectionModeReefTowerAddRefsSelectedMidB1, nil
	case "reef_add_refs_selected_mid_b2", "tower_add_refs_selected_mid_b2", DestinationProjectionModeReefTowerAddRefsSelectedMidB2:
		return DestinationProjectionModeReefTowerAddRefsSelectedMidB2, nil
	case "reef_add_refs_selected_mid_b1_a", "tower_add_refs_selected_mid_b1_a", DestinationProjectionModeReefTowerAddRefsSelectedMidB1A:
		return DestinationProjectionModeReefTowerAddRefsSelectedMidB1A, nil
	case "reef_add_refs_selected_mid_b1_b", "tower_add_refs_selected_mid_b1_b", DestinationProjectionModeReefTowerAddRefsSelectedMidB1B:
		return DestinationProjectionModeReefTowerAddRefsSelectedMidB1B, nil
	case "reef_add_refs_selected_mid_b1_a_head", "tower_add_refs_selected_mid_b1_a_head", DestinationProjectionModeReefTowerAddRefsSelectedMidB1AHead:
		return DestinationProjectionModeReefTowerAddRefsSelectedMidB1AHead, nil
	case "reef_add_refs_selected_mid_b1_a_tail", "tower_add_refs_selected_mid_b1_a_tail", DestinationProjectionModeReefTowerAddRefsSelectedMidB1ATail:
		return DestinationProjectionModeReefTowerAddRefsSelectedMidB1ATail, nil
	case "reef_add_refs_selected_head_early", "tower_add_refs_selected_head_early", DestinationProjectionModeReefTowerAddRefsSelectedHeadEarly:
		return DestinationProjectionModeReefTowerAddRefsSelectedHeadEarly, nil
	case "reef_add_refs_selected_head_late", "tower_add_refs_selected_head_late", DestinationProjectionModeReefTowerAddRefsSelectedHeadLate:
		return DestinationProjectionModeReefTowerAddRefsSelectedHeadLate, nil
	case "reef_add_refs_selected_bytes_3829_382d", "tower_add_refs_selected_bytes_3829_382d", DestinationProjectionModeReefTowerAddRefsSelectedBytes3829To382D:
		return DestinationProjectionModeReefTowerAddRefsSelectedBytes3829To382D, nil
	case "reef_add_refs_selected_bytes_382f_3832", "tower_add_refs_selected_bytes_382f_3832", DestinationProjectionModeReefTowerAddRefsSelectedBytes382FTo3832:
		return DestinationProjectionModeReefTowerAddRefsSelectedBytes382FTo3832, nil
	case "reef_add_refs_selected_entries_51_52_54", "tower_add_refs_selected_entries_51_52_54", DestinationProjectionModeReefTowerAddRefsSelectedEntries515254:
		return DestinationProjectionModeReefTowerAddRefsSelectedEntries515254, nil
	case "reef_add_refs_selected_entries_57_58_59", "tower_add_refs_selected_entries_57_58_59", DestinationProjectionModeReefTowerAddRefsSelectedEntries575859:
		return DestinationProjectionModeReefTowerAddRefsSelectedEntries575859, nil
	case "reef_add_refs_selected_entries_58_59", "tower_add_refs_selected_entries_58_59", DestinationProjectionModeReefTowerAddRefsSelectedEntries5859:
		return DestinationProjectionModeReefTowerAddRefsSelectedEntries5859, nil
	case "reef_add_refs_selected_entry_51", "tower_add_refs_selected_entry_51", DestinationProjectionModeReefTowerAddRefsSelectedEntry51:
		return DestinationProjectionModeReefTowerAddRefsSelectedEntry51, nil
	case "reef_add_refs_selected_entry_52", "tower_add_refs_selected_entry_52", DestinationProjectionModeReefTowerAddRefsSelectedEntry52:
		return DestinationProjectionModeReefTowerAddRefsSelectedEntry52, nil
	case "reef_add_refs_selected_entry_54", "tower_add_refs_selected_entry_54", DestinationProjectionModeReefTowerAddRefsSelectedEntry54:
		return DestinationProjectionModeReefTowerAddRefsSelectedEntry54, nil
	case "reef_add_refs_selected_entry_57", "tower_add_refs_selected_entry_57", DestinationProjectionModeReefTowerAddRefsSelectedEntry57:
		return DestinationProjectionModeReefTowerAddRefsSelectedEntry57, nil
	case "reef_add_refs_selected_entry_58", "tower_add_refs_selected_entry_58", DestinationProjectionModeReefTowerAddRefsSelectedEntry58:
		return DestinationProjectionModeReefTowerAddRefsSelectedEntry58, nil
	case "reef_add_refs_selected_entry_59", "tower_add_refs_selected_entry_59", DestinationProjectionModeReefTowerAddRefsSelectedEntry59:
		return DestinationProjectionModeReefTowerAddRefsSelectedEntry59, nil
	case "reef_selected_entry_57", "tower_selected_entry_57", DestinationProjectionModeReefTowerSelectedEntry57:
		return DestinationProjectionModeReefTowerSelectedEntry57, nil
	case "reef_revert_selected_entry_57", DestinationProjectionModeReefRevertSelectedEntry57:
		return DestinationProjectionModeReefRevertSelectedEntry57, nil
	case "tower_selected_mars_delta", DestinationProjectionModeReefTowerSelectedMarsDelta:
		return DestinationProjectionModeReefTowerSelectedMarsDelta, nil
	case "tower_selected_mars_delta_low", DestinationProjectionModeReefTowerSelectedMarsDeltaLow:
		return DestinationProjectionModeReefTowerSelectedMarsDeltaLow, nil
	case "tower_selected_mars_delta_high", DestinationProjectionModeReefTowerSelectedMarsDeltaHigh:
		return DestinationProjectionModeReefTowerSelectedMarsDeltaHigh, nil
	case "tower_selected_entry_47", DestinationProjectionModeReefTowerSelectedEntry47:
		return DestinationProjectionModeReefTowerSelectedEntry47, nil
	case "tower_selected_entries_64_65", DestinationProjectionModeReefTowerSelectedEntries6465:
		return DestinationProjectionModeReefTowerSelectedEntries6465, nil
	case "tower_selected_entry_64", DestinationProjectionModeReefTowerSelectedEntry64:
		return DestinationProjectionModeReefTowerSelectedEntry64, nil
	case "tower_selected_entry_65", DestinationProjectionModeReefTowerSelectedEntry65:
		return DestinationProjectionModeReefTowerSelectedEntry65, nil
	case "reef_revert_selected_entry_65", DestinationProjectionModeReefRevertSelectedEntry65:
		return DestinationProjectionModeReefRevertSelectedEntry65, nil
	case "tower_selected_all_entries_7", DestinationProjectionModeReefTowerSelectedAllEntries7:
		return DestinationProjectionModeReefTowerSelectedAllEntries7, nil
	case "tower_selected_all_2048_entries_7", DestinationProjectionModeReefTowerSelectedAll2048Entries7:
		return DestinationProjectionModeReefTowerSelectedAll2048Entries7, nil
	case "tower_selected_entry_879", "tower_selected_dreadnaught_entry_879", DestinationProjectionModeReefTowerSelectedDreadnaughtEntry879:
		return DestinationProjectionModeReefTowerSelectedDreadnaughtEntry879, nil
	case "tower_selected_taken_king_campaign_entries_7", "tower_selected_ttk_campaign_entries_7", DestinationProjectionModeReefTowerSelectedTakenKingCampaign7:
		return DestinationProjectionModeReefTowerSelectedTakenKingCampaign7, nil
	case "reef_add_refs_selected_byte_3834", "tower_add_refs_selected_byte_3834", DestinationProjectionModeReefTowerAddRefsSelectedByte3834:
		return DestinationProjectionModeReefTowerAddRefsSelectedByte3834, nil
	case "reef_add_refs_selected_high", "tower_add_refs_selected_high", DestinationProjectionModeReefTowerAddRefsSelectedHigh:
		return DestinationProjectionModeReefTowerAddRefsSelectedHigh, nil
	case "reef_add_refs_selected_low_mid", "tower_add_refs_selected_low_mid", DestinationProjectionModeReefTowerAddRefsSelectedLowMid:
		return DestinationProjectionModeReefTowerAddRefsSelectedLowMid, nil
	case "reef_add_refs_runtime_82c6", "tower_add_refs_runtime_82c6", DestinationProjectionModeReefTowerAddRefsRuntime82C6:
		return DestinationProjectionModeReefTowerAddRefsRuntime82C6, nil
	case "reef_add_refs_account", "tower_add_refs_account", DestinationProjectionModeReefTowerAddRefsAccount:
		return DestinationProjectionModeReefTowerAddRefsAccount, nil
	case "reef_account_only", "tower_account_only", DestinationProjectionModeReefTowerAccountOnly:
		return DestinationProjectionModeReefTowerAccountOnly, nil
	case "reef_no_account_field", "without_account_field", DestinationProjectionModeReefWithoutAccountField:
		return DestinationProjectionModeReefWithoutAccountField, nil
	default:
		return "", fmt.Errorf("unsupported destination_projection_mode %q", text)
	}
}

func isMixedDestinationInventoryMode(mode string) bool {
	switch mode {
	case DestinationProjectionModeMoonAccount,
		DestinationProjectionModeMoonSelected,
		DestinationProjectionModeMoonRuntime,
		DestinationProjectionModeMoonSelectedRuntime,
		DestinationProjectionModeMoonSelectedDestRows,
		DestinationProjectionModeMoonSelectedQuestRows,
		DestinationProjectionModeMoonSelected8DBE,
		DestinationProjectionModeMoonSelectedSupport87,
		DestinationProjectionModeMoonSelected8DC9,
		DestinationProjectionModeMoonSelected98C1,
		DestinationProjectionModeMoonSelectedDest98C1,
		DestinationProjectionModeMoonSelectedDest98C3,
		DestinationProjectionModeMoonWorldsGraveDest,
		DestinationProjectionModeMoonWorldsGraveQuest,
		DestinationProjectionModeMoonWorldsGraveMinimal,
		DestinationProjectionModeMoonWorldsGraveRevertQuest,
		DestinationProjectionModeMoonWorldsGraveWithStaleOther,
		DestinationProjectionModeMoonWorldsGraveRevertOther,
		DestinationProjectionModeMoonWorldsGraveRevertOther81,
		DestinationProjectionModeMoonWorldsGraveRevertOther95,
		DestinationProjectionModeMoonWorldsGraveRevertOther8150,
		DestinationProjectionModeMoonWorldsGraveRevertOther8158,
		DestinationProjectionModeMoonWorldsGraveRevertOther954E,
		DestinationProjectionModeMoonWorldsGraveRevertOther9558,
		DestinationProjectionModeReefQuest98E6,
		DestinationProjectionModeReefQuestBlock,
		DestinationProjectionModeReefWithoutLateQuest,
		DestinationProjectionModeReefPreUnlock,
		DestinationProjectionModeReefRevertRefsAll,
		DestinationProjectionModeReefRevertRefsLow,
		DestinationProjectionModeReefRevertRefsMid,
		DestinationProjectionModeReefRevertRefsHigh,
		DestinationProjectionModeReefTowerAddRefsAll,
		DestinationProjectionModeReefTowerAddRefsLow,
		DestinationProjectionModeReefTowerAddRefsMid,
		DestinationProjectionModeReefTowerAddRefsHigh,
		DestinationProjectionModeReefTowerAddRefsSelected,
		DestinationProjectionModeReefTowerAddRefsSelectedLow,
		DestinationProjectionModeReefTowerAddRefsSelectedMid,
		DestinationProjectionModeReefTowerAddRefsSelectedMidA,
		DestinationProjectionModeReefTowerAddRefsSelectedMidB,
		DestinationProjectionModeReefTowerAddRefsSelectedMidB1,
		DestinationProjectionModeReefTowerAddRefsSelectedMidB2,
		DestinationProjectionModeReefTowerAddRefsSelectedMidB1A,
		DestinationProjectionModeReefTowerAddRefsSelectedMidB1B,
		DestinationProjectionModeReefTowerAddRefsSelectedMidB1AHead,
		DestinationProjectionModeReefTowerAddRefsSelectedMidB1ATail,
		DestinationProjectionModeReefTowerAddRefsSelectedHeadEarly,
		DestinationProjectionModeReefTowerAddRefsSelectedHeadLate,
		DestinationProjectionModeReefTowerAddRefsSelectedBytes3829To382D,
		DestinationProjectionModeReefTowerAddRefsSelectedBytes382FTo3832,
		DestinationProjectionModeReefTowerAddRefsSelectedEntries515254,
		DestinationProjectionModeReefTowerAddRefsSelectedEntries575859,
		DestinationProjectionModeReefTowerAddRefsSelectedEntries5859,
		DestinationProjectionModeReefTowerAddRefsSelectedEntry51,
		DestinationProjectionModeReefTowerAddRefsSelectedEntry52,
		DestinationProjectionModeReefTowerAddRefsSelectedEntry54,
		DestinationProjectionModeReefTowerAddRefsSelectedEntry57,
		DestinationProjectionModeReefTowerAddRefsSelectedEntry58,
		DestinationProjectionModeReefTowerAddRefsSelectedEntry59,
		DestinationProjectionModeReefTowerSelectedEntry57,
		DestinationProjectionModeReefRevertSelectedEntry57,
		DestinationProjectionModeReefTowerSelectedMarsDelta,
		DestinationProjectionModeReefTowerSelectedMarsDeltaLow,
		DestinationProjectionModeReefTowerSelectedMarsDeltaHigh,
		DestinationProjectionModeReefTowerSelectedEntry47,
		DestinationProjectionModeReefTowerSelectedEntries6465,
		DestinationProjectionModeReefTowerSelectedEntry64,
		DestinationProjectionModeReefTowerSelectedEntry65,
		DestinationProjectionModeReefRevertSelectedEntry65,
		DestinationProjectionModeReefTowerSelectedAllEntries7,
		DestinationProjectionModeReefTowerSelectedAll2048Entries7,
		DestinationProjectionModeReefTowerSelectedDreadnaughtEntry879,
		DestinationProjectionModeReefTowerSelectedTakenKingCampaign7,
		DestinationProjectionModeReefTowerAddRefsSelectedByte3834,
		DestinationProjectionModeReefTowerAddRefsSelectedHigh,
		DestinationProjectionModeReefTowerAddRefsSelectedLowMid,
		DestinationProjectionModeReefTowerAddRefsRuntime82C6,
		DestinationProjectionModeReefTowerAddRefsAccount,
		DestinationProjectionModeReefTowerAccountOnly,
		DestinationProjectionModeReefWithoutAccountField:
		return true
	default:
		return false
	}
}

func projectMixedDestinationInventoryFixture(mode string, sequence uint32) ([]byte, error) {
	if isReefBisectionMode(mode) {
		return projectReefBisectionInventoryFixture(mode, sequence)
	}
	if isWorldsGraveBisectionMode(mode) {
		return projectWorldsGraveBisectionFixture(mode, sequence)
	}
	base, ok, err := LoadNamedResourceFixture(DefaultCharacterInventoryFixtureName)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, fmt.Errorf("resource fixture %q unavailable", DefaultCharacterInventoryFixtureName)
	}
	moon, ok, err := LoadNamedResourceFixture(ResourceFixtureMoonUnlockedInventory)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, fmt.Errorf("resource fixture %q unavailable", ResourceFixtureMoonUnlockedInventory)
	}
	if len(base.List.Parents) == 0 || len(moon.List.Parents) == 0 {
		return nil, fmt.Errorf("destination inventory fixture missing parent")
	}
	list := base.List.Clone()
	parent := &list.Parents[0]
	parent.Sequence = sequence
	moonParent := moon.List.Parents[0]

	switch mode {
	case DestinationProjectionModeMoonAccount:
		replaceResourceChild(parent, moonParent, BAP7BTokenAccountContainer, defaultAccountParentKey)
	case DestinationProjectionModeMoonSelected:
		replaceResourceChild(parent, moonParent, BAP7BTokenSelectedActivity, selectedCharacterResourceKey)
	case DestinationProjectionModeMoonRuntime:
		applyMoonRuntimeChildren(parent, moonParent, mode)
	case DestinationProjectionModeMoonSelectedRuntime:
		replaceResourceChild(parent, moonParent, BAP7BTokenSelectedActivity, selectedCharacterResourceKey)
		applyMoonRuntimeChildren(parent, moonParent, mode)
	case DestinationProjectionModeMoonSelectedDestRows:
		if err := replaceSelectedReferenceSlots(parent, moonParent, moonDestinationSelectedReferenceSlots); err != nil {
			return nil, err
		}
		applyMoonRuntimeChildren(parent, moonParent, mode)
	case DestinationProjectionModeMoonSelectedQuestRows:
		if err := replaceSelectedReferenceSlots(parent, moonParent, moonQuestSelectedReferenceSlots); err != nil {
			return nil, err
		}
		applyMoonRuntimeChildren(parent, moonParent, mode)
	case DestinationProjectionModeMoonSelected8DBE:
		if err := replaceSelectedReferenceSlots(parent, moonParent, moon8DBESelectedReferenceSlots); err != nil {
			return nil, err
		}
		applyMoonRuntimeChildren(parent, moonParent, mode)
	case DestinationProjectionModeMoonSelectedSupport87:
		if err := replaceSelectedReferenceSlots(parent, moonParent, moonSupport87SelectedReferenceSlots); err != nil {
			return nil, err
		}
		applyMoonRuntimeChildren(parent, moonParent, mode)
	case DestinationProjectionModeMoonSelected8DC9:
		if err := replaceSelectedReferenceSlots(parent, moonParent, moon8DC9SelectedReferenceSlots); err != nil {
			return nil, err
		}
		applyMoonRuntimeChildren(parent, moonParent, mode)
	case DestinationProjectionModeMoonSelected98C1:
		if err := replaceSelectedReferenceSlots(parent, moonParent, moon98C1SelectedReferenceSlots); err != nil {
			return nil, err
		}
		applyMoonRuntimeChildren(parent, moonParent, mode)
	case DestinationProjectionModeMoonSelectedDest98C1:
		if err := replaceSelectedReferenceSlots(parent, moonParent, moonDestination98C1SelectedReferenceSlots); err != nil {
			return nil, err
		}
		applyMoonRuntimeChildren(parent, moonParent, mode)
	case DestinationProjectionModeMoonSelectedDest98C3:
		if err := replaceSelectedReferenceSlots(parent, moonParent, moonDestination98C1SelectedReferenceSlots); err != nil {
			return nil, err
		}
		applyMoonRuntimeChildren(parent, moonParent, mode)
		applyMoonWorldsGraveProgress(parent)
	default:
		return nil, fmt.Errorf("unsupported mixed destination inventory mode %q", mode)
	}
	return list.MarshalPayload()
}

func isReefBisectionMode(mode string) bool {
	switch mode {
	case DestinationProjectionModeReefQuest98E6,
		DestinationProjectionModeReefQuestBlock,
		DestinationProjectionModeReefWithoutLateQuest,
		DestinationProjectionModeReefPreUnlock,
		DestinationProjectionModeReefRevertRefsAll,
		DestinationProjectionModeReefRevertRefsLow,
		DestinationProjectionModeReefRevertRefsMid,
		DestinationProjectionModeReefRevertRefsHigh,
		DestinationProjectionModeReefTowerAddRefsAll,
		DestinationProjectionModeReefTowerAddRefsLow,
		DestinationProjectionModeReefTowerAddRefsMid,
		DestinationProjectionModeReefTowerAddRefsHigh,
		DestinationProjectionModeReefTowerAddRefsSelected,
		DestinationProjectionModeReefTowerAddRefsSelectedLow,
		DestinationProjectionModeReefTowerAddRefsSelectedMid,
		DestinationProjectionModeReefTowerAddRefsSelectedMidA,
		DestinationProjectionModeReefTowerAddRefsSelectedMidB,
		DestinationProjectionModeReefTowerAddRefsSelectedMidB1,
		DestinationProjectionModeReefTowerAddRefsSelectedMidB2,
		DestinationProjectionModeReefTowerAddRefsSelectedMidB1A,
		DestinationProjectionModeReefTowerAddRefsSelectedMidB1B,
		DestinationProjectionModeReefTowerAddRefsSelectedMidB1AHead,
		DestinationProjectionModeReefTowerAddRefsSelectedMidB1ATail,
		DestinationProjectionModeReefTowerAddRefsSelectedHeadEarly,
		DestinationProjectionModeReefTowerAddRefsSelectedHeadLate,
		DestinationProjectionModeReefTowerAddRefsSelectedBytes3829To382D,
		DestinationProjectionModeReefTowerAddRefsSelectedBytes382FTo3832,
		DestinationProjectionModeReefTowerAddRefsSelectedEntries515254,
		DestinationProjectionModeReefTowerAddRefsSelectedEntries575859,
		DestinationProjectionModeReefTowerAddRefsSelectedEntries5859,
		DestinationProjectionModeReefTowerAddRefsSelectedEntry51,
		DestinationProjectionModeReefTowerAddRefsSelectedEntry52,
		DestinationProjectionModeReefTowerAddRefsSelectedEntry54,
		DestinationProjectionModeReefTowerAddRefsSelectedEntry57,
		DestinationProjectionModeReefTowerAddRefsSelectedEntry58,
		DestinationProjectionModeReefTowerAddRefsSelectedEntry59,
		DestinationProjectionModeReefTowerSelectedEntry57,
		DestinationProjectionModeReefRevertSelectedEntry57,
		DestinationProjectionModeReefTowerSelectedMarsDelta,
		DestinationProjectionModeReefTowerSelectedMarsDeltaLow,
		DestinationProjectionModeReefTowerSelectedMarsDeltaHigh,
		DestinationProjectionModeReefTowerSelectedEntry47,
		DestinationProjectionModeReefTowerSelectedEntries6465,
		DestinationProjectionModeReefTowerSelectedEntry64,
		DestinationProjectionModeReefTowerSelectedEntry65,
		DestinationProjectionModeReefRevertSelectedEntry65,
		DestinationProjectionModeReefTowerSelectedAllEntries7,
		DestinationProjectionModeReefTowerSelectedAll2048Entries7,
		DestinationProjectionModeReefTowerSelectedDreadnaughtEntry879,
		DestinationProjectionModeReefTowerSelectedTakenKingCampaign7,
		DestinationProjectionModeReefTowerAddRefsSelectedByte3834,
		DestinationProjectionModeReefTowerAddRefsSelectedHigh,
		DestinationProjectionModeReefTowerAddRefsSelectedLowMid,
		DestinationProjectionModeReefTowerAddRefsRuntime82C6,
		DestinationProjectionModeReefTowerAddRefsAccount,
		DestinationProjectionModeReefTowerAccountOnly,
		DestinationProjectionModeReefWithoutAccountField:
		return true
	default:
		return false
	}
}

func projectReefBisectionInventoryFixture(mode string, sequence uint32) ([]byte, error) {
	baseFixtureName := DefaultCharacterInventoryFixtureName
	sourceFixtureName := ResourceFixtureReefUnlockedInventory
	if mode == DestinationProjectionModeReefPreUnlock {
		baseFixtureName = ResourceFixtureReefPreUnlockInventory
	} else if mode == DestinationProjectionModeReefWithoutLateQuest || isReefReferenceRevertMode(mode) {
		baseFixtureName = ResourceFixtureReefUnlockedInventory
		sourceFixtureName = ResourceFixtureReefPreUnlockInventory
	} else if mode == DestinationProjectionModeReefWithoutAccountField {
		baseFixtureName = ResourceFixtureReefUnlockedInventory
		sourceFixtureName = DefaultCharacterInventoryFixtureName
	} else if mode == DestinationProjectionModeReefRevertSelectedEntry57 || mode == DestinationProjectionModeReefRevertSelectedEntry65 {
		baseFixtureName = ResourceFixtureReefUnlockedInventory
		sourceFixtureName = DefaultCharacterInventoryFixtureName
	}
	base, ok, err := LoadNamedResourceFixture(baseFixtureName)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, fmt.Errorf("resource fixture %q unavailable", baseFixtureName)
	}
	source, ok, err := LoadNamedResourceFixture(sourceFixtureName)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, fmt.Errorf("resource fixture %q unavailable", sourceFixtureName)
	}
	if len(base.List.Parents) == 0 || len(source.List.Parents) == 0 {
		return nil, fmt.Errorf("reef bisection fixture missing parent")
	}

	list := base.List.Clone()
	parent := &list.Parents[0]
	parent.Sequence = sequence
	sourceParent := source.List.Parents[0]
	switch mode {
	case DestinationProjectionModeReefPreUnlock:
		// The same-character pre-unlock fixture is the negative control.
	case DestinationProjectionModeReefQuest98E6:
		if err := replaceSelectedReferenceSlots(parent, sourceParent, reefQuest98E6SelectedReferenceSlots); err != nil {
			return nil, err
		}
		removeRuntimeChildrenByKind(parent, map[uint16]bool{
			0x9773: true,
			0x98e6: true,
		})
		applyRuntimeChildrenByKind(parent, sourceParent, map[uint16]bool{0x98e6: true})
	case DestinationProjectionModeReefQuestBlock:
		if err := replaceSelectedReferenceSlots(parent, sourceParent, reefQuestSelectedReferenceSlots); err != nil {
			return nil, err
		}
		removeRuntimeChildrenByKind(parent, map[uint16]bool{
			0x975b: true,
			0x9773: true,
		})
		applyRuntimeChildrenByKind(parent, sourceParent, reefPostUnlockQuestRuntimeKinds)
	case DestinationProjectionModeReefWithoutLateQuest:
		if err := replaceSelectedReferenceSlots(parent, sourceParent, reefQuestSelectedReferenceSlots); err != nil {
			return nil, err
		}
		removeRuntimeChildrenByKind(parent, reefPostUnlockQuestRuntimeKinds)
		applyRuntimeChildrenByKind(parent, sourceParent, reefPreUnlockQuestRuntimeKinds)
	case DestinationProjectionModeReefRevertRefsAll,
		DestinationProjectionModeReefRevertRefsLow,
		DestinationProjectionModeReefRevertRefsMid,
		DestinationProjectionModeReefRevertRefsHigh:
		if err := replaceSelectedReferenceSlotsAndRuntimeChildren(parent, sourceParent, reefReferenceRevertSlots(mode)); err != nil {
			return nil, err
		}
	case DestinationProjectionModeReefTowerAddRefsAll,
		DestinationProjectionModeReefTowerAddRefsLow,
		DestinationProjectionModeReefTowerAddRefsMid,
		DestinationProjectionModeReefTowerAddRefsHigh:
		if err := replaceSelectedReferenceSlotsAndRuntimeChildren(parent, sourceParent, reefTowerAddReferenceSlots(mode)); err != nil {
			return nil, err
		}
	case DestinationProjectionModeReefTowerSelectedEntry57,
		DestinationProjectionModeReefTowerSelectedMarsDelta,
		DestinationProjectionModeReefTowerSelectedMarsDeltaLow,
		DestinationProjectionModeReefTowerSelectedMarsDeltaHigh,
		DestinationProjectionModeReefTowerSelectedEntry47,
		DestinationProjectionModeReefTowerSelectedEntries6465,
		DestinationProjectionModeReefTowerSelectedEntry64,
		DestinationProjectionModeReefTowerSelectedEntry65,
		DestinationProjectionModeReefRevertSelectedEntry65,
		DestinationProjectionModeReefRevertSelectedEntry57:
		if err := replaceSelectedBodyThreeBitEntries(parent, sourceParent, reefSelectedBodyExactThreeBitEntries(mode)); err != nil {
			return nil, err
		}
	case DestinationProjectionModeReefTowerSelectedAllEntries7:
		entries := make([]int, reefSelectedBodyThreeBitEntryCount)
		for entry := range entries {
			entries[entry] = entry
		}
		if err := setSelectedBodyThreeBitEntries(parent, entries, 7); err != nil {
			return nil, err
		}
	case DestinationProjectionModeReefTowerSelectedAll2048Entries7:
		entries := make([]int, reefSelectedBodyUnlockFlagCapacity)
		for entry := range entries {
			entries[entry] = entry
		}
		if err := setSelectedBodyThreeBitEntries(parent, entries, 7); err != nil {
			return nil, err
		}
	case DestinationProjectionModeReefTowerSelectedDreadnaughtEntry879:
		// Runtime unlock 0x0ecf is the simple requirement on Activity node
		// 0x0110 ("The Dreadnaught"). The active 1.24 unlock-flag table maps
		// that runtime ID to selected-character source slot 879. The historical
		// diagnostic anchor begins at source slot 5, so this writes old entry 874.
		if err := setSelectedBodyUnlockFlagSlots(parent, []int{879}, 7); err != nil {
			return nil, err
		}
	case DestinationProjectionModeReefTowerSelectedTakenKingCampaign7:
		// These are all selected-character source slots reached by the direct
		// simple requirements on the Taken King campaign Activity nodes in the
		// active 1.24 node table. Regicide uses 469/470; the remaining campaign
		// nodes use the contiguous 871..880 range.
		slots := []int{469, 470, 871, 872, 873, 874, 875, 876, 877, 878, 879, 880}
		if err := setSelectedBodyUnlockFlagSlots(parent, slots, 7); err != nil {
			return nil, err
		}
	case DestinationProjectionModeReefTowerAddRefsSelected,
		DestinationProjectionModeReefTowerAddRefsSelectedLow,
		DestinationProjectionModeReefTowerAddRefsSelectedMid,
		DestinationProjectionModeReefTowerAddRefsSelectedMidA,
		DestinationProjectionModeReefTowerAddRefsSelectedMidB,
		DestinationProjectionModeReefTowerAddRefsSelectedMidB1,
		DestinationProjectionModeReefTowerAddRefsSelectedMidB2,
		DestinationProjectionModeReefTowerAddRefsSelectedMidB1A,
		DestinationProjectionModeReefTowerAddRefsSelectedMidB1B,
		DestinationProjectionModeReefTowerAddRefsSelectedMidB1AHead,
		DestinationProjectionModeReefTowerAddRefsSelectedMidB1ATail,
		DestinationProjectionModeReefTowerAddRefsSelectedHeadEarly,
		DestinationProjectionModeReefTowerAddRefsSelectedHeadLate,
		DestinationProjectionModeReefTowerAddRefsSelectedBytes3829To382D,
		DestinationProjectionModeReefTowerAddRefsSelectedBytes382FTo3832,
		DestinationProjectionModeReefTowerAddRefsSelectedEntries515254,
		DestinationProjectionModeReefTowerAddRefsSelectedEntries575859,
		DestinationProjectionModeReefTowerAddRefsSelectedEntries5859,
		DestinationProjectionModeReefTowerAddRefsSelectedEntry51,
		DestinationProjectionModeReefTowerAddRefsSelectedEntry52,
		DestinationProjectionModeReefTowerAddRefsSelectedEntry54,
		DestinationProjectionModeReefTowerAddRefsSelectedEntry57,
		DestinationProjectionModeReefTowerAddRefsSelectedEntry58,
		DestinationProjectionModeReefTowerAddRefsSelectedEntry59,
		DestinationProjectionModeReefTowerAddRefsSelectedByte3834,
		DestinationProjectionModeReefTowerAddRefsSelectedHigh,
		DestinationProjectionModeReefTowerAddRefsSelectedLowMid,
		DestinationProjectionModeReefTowerAddRefsRuntime82C6,
		DestinationProjectionModeReefTowerAddRefsAccount:
		if err := replaceSelectedReferenceSlotsAndRuntimeChildren(parent, sourceParent, reefTowerChangedReferenceSlotsAll); err != nil {
			return nil, err
		}
		switch mode {
		case DestinationProjectionModeReefTowerAddRefsSelected:
			if !replaceResourceChild(parent, sourceParent, BAP7BTokenSelectedActivity, selectedCharacterResourceKey) {
				return nil, fmt.Errorf("Reef source fixture missing selected-character body")
			}
		case DestinationProjectionModeReefTowerAddRefsSelectedLow,
			DestinationProjectionModeReefTowerAddRefsSelectedMid,
			DestinationProjectionModeReefTowerAddRefsSelectedMidA,
			DestinationProjectionModeReefTowerAddRefsSelectedMidB,
			DestinationProjectionModeReefTowerAddRefsSelectedMidB1,
			DestinationProjectionModeReefTowerAddRefsSelectedMidB2,
			DestinationProjectionModeReefTowerAddRefsSelectedMidB1A,
			DestinationProjectionModeReefTowerAddRefsSelectedMidB1B,
			DestinationProjectionModeReefTowerAddRefsSelectedMidB1AHead,
			DestinationProjectionModeReefTowerAddRefsSelectedMidB1ATail,
			DestinationProjectionModeReefTowerAddRefsSelectedHeadEarly,
			DestinationProjectionModeReefTowerAddRefsSelectedHeadLate,
			DestinationProjectionModeReefTowerAddRefsSelectedBytes3829To382D,
			DestinationProjectionModeReefTowerAddRefsSelectedBytes382FTo3832,
			DestinationProjectionModeReefTowerAddRefsSelectedByte3834,
			DestinationProjectionModeReefTowerAddRefsSelectedHigh,
			DestinationProjectionModeReefTowerAddRefsSelectedLowMid:
			if err := replaceSelectedBodyByteRanges(parent, sourceParent, reefSelectedBodyByteRanges(mode)); err != nil {
				return nil, err
			}
		case DestinationProjectionModeReefTowerAddRefsSelectedEntries515254,
			DestinationProjectionModeReefTowerAddRefsSelectedEntries575859,
			DestinationProjectionModeReefTowerAddRefsSelectedEntries5859,
			DestinationProjectionModeReefTowerAddRefsSelectedEntry51,
			DestinationProjectionModeReefTowerAddRefsSelectedEntry52,
			DestinationProjectionModeReefTowerAddRefsSelectedEntry54,
			DestinationProjectionModeReefTowerAddRefsSelectedEntry57,
			DestinationProjectionModeReefTowerAddRefsSelectedEntry58,
			DestinationProjectionModeReefTowerAddRefsSelectedEntry59:
			if err := replaceSelectedBodyThreeBitEntries(parent, sourceParent, reefSelectedBodyThreeBitEntries(mode)); err != nil {
				return nil, err
			}
		case DestinationProjectionModeReefTowerAddRefsRuntime82C6:
			if !replaceResourceChild(parent, sourceParent, runtimeItemChildToken, 0x60000019d42416a9) {
				return nil, fmt.Errorf("Reef source fixture missing shared 0x82c6 runtime row")
			}
		case DestinationProjectionModeReefTowerAddRefsAccount:
			if !replaceResourceChild(parent, sourceParent, BAP7BTokenAccountContainer, defaultAccountParentKey) {
				return nil, fmt.Errorf("Reef source fixture missing account-container body")
			}
		}
	case DestinationProjectionModeReefTowerAccountOnly,
		DestinationProjectionModeReefWithoutAccountField:
		if !replaceResourceChild(parent, sourceParent, BAP7BTokenAccountContainer, defaultAccountParentKey) {
			return nil, fmt.Errorf("source fixture missing account-container body")
		}
	default:
		return nil, fmt.Errorf("unsupported reef bisection mode %q", mode)
	}
	return list.MarshalPayload()
}

func isReefReferenceRevertMode(mode string) bool {
	switch mode {
	case DestinationProjectionModeReefRevertRefsAll,
		DestinationProjectionModeReefRevertRefsLow,
		DestinationProjectionModeReefRevertRefsMid,
		DestinationProjectionModeReefRevertRefsHigh:
		return true
	default:
		return false
	}
}

func reefReferenceRevertSlots(mode string) []int {
	switch mode {
	case DestinationProjectionModeReefRevertRefsLow:
		return reefChangedReferenceSlotsLow
	case DestinationProjectionModeReefRevertRefsMid:
		return reefChangedReferenceSlotsMid
	case DestinationProjectionModeReefRevertRefsHigh:
		return reefChangedReferenceSlotsHigh
	case DestinationProjectionModeReefRevertRefsAll:
		return reefChangedReferenceSlotsAll
	default:
		return nil
	}
}

func reefTowerAddReferenceSlots(mode string) []int {
	switch mode {
	case DestinationProjectionModeReefTowerAddRefsLow:
		return reefTowerChangedReferenceSlotsLow
	case DestinationProjectionModeReefTowerAddRefsMid:
		return reefTowerChangedReferenceSlotsMid
	case DestinationProjectionModeReefTowerAddRefsHigh:
		return reefTowerChangedReferenceSlotsHigh
	case DestinationProjectionModeReefTowerAddRefsAll:
		return reefTowerChangedReferenceSlotsAll
	default:
		return nil
	}
}

func isWorldsGraveBisectionMode(mode string) bool {
	switch mode {
	case DestinationProjectionModeMoonWorldsGraveDest,
		DestinationProjectionModeMoonWorldsGraveQuest,
		DestinationProjectionModeMoonWorldsGraveMinimal,
		DestinationProjectionModeMoonWorldsGraveRevertQuest,
		DestinationProjectionModeMoonWorldsGraveWithStaleOther,
		DestinationProjectionModeMoonWorldsGraveRevertOther,
		DestinationProjectionModeMoonWorldsGraveRevertOther81,
		DestinationProjectionModeMoonWorldsGraveRevertOther95,
		DestinationProjectionModeMoonWorldsGraveRevertOther8150,
		DestinationProjectionModeMoonWorldsGraveRevertOther8158,
		DestinationProjectionModeMoonWorldsGraveRevertOther954E,
		DestinationProjectionModeMoonWorldsGraveRevertOther9558:
		return true
	default:
		return false
	}
}

func projectWorldsGraveBisectionFixture(mode string, sequence uint32) ([]byte, error) {
	base, ok, err := LoadNamedResourceFixture(ResourceFixtureMoonUnlockedInventory)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, fmt.Errorf("resource fixture %q unavailable", ResourceFixtureMoonUnlockedInventory)
	}
	worldsGrave, ok, err := LoadNamedResourceFixture(ResourceFixtureMoonWorldsGraveInventory)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, fmt.Errorf("resource fixture %q unavailable", ResourceFixtureMoonWorldsGraveInventory)
	}
	if len(base.List.Parents) == 0 || len(worldsGrave.List.Parents) == 0 {
		return nil, fmt.Errorf("worlds grave bisection fixture missing parent")
	}

	startFromWorldsGrave := mode == DestinationProjectionModeMoonWorldsGraveRevertQuest ||
		mode == DestinationProjectionModeMoonWorldsGraveWithStaleOther ||
		isWorldsGraveRevertOtherFamilyMode(mode)
	list := base.List.Clone()
	moonParent := base.List.Parents[0]
	worldsGraveParent := worldsGrave.List.Parents[0]
	sourceParent := worldsGraveParent
	if startFromWorldsGrave {
		list = worldsGrave.List.Clone()
		sourceParent = moonParent
	}
	parent := &list.Parents[0]
	parent.Sequence = sequence

	switch mode {
	case DestinationProjectionModeMoonWorldsGraveDest:
		if err := replaceSelectedReferenceSlots(parent, sourceParent, moonWorldsGraveDestinationSelectedReferenceSlots); err != nil {
			return nil, err
		}
		applyRuntimeChildrenByKind(parent, sourceParent, moonWorldsGraveDestinationRuntimeKinds)
	case DestinationProjectionModeMoonWorldsGraveQuest:
		if err := replaceSelectedReferenceSlots(parent, sourceParent, moonWorldsGraveQuestSelectedReferenceSlots); err != nil {
			return nil, err
		}
		removeRuntimeChildrenByKind(parent, map[uint16]bool{0x98c1: true})
		applyRuntimeChildrenByKind(parent, sourceParent, moonWorldsGraveQuestRuntimeKinds)
	case DestinationProjectionModeMoonWorldsGraveMinimal:
		if err := replaceSelectedReferenceSlots(parent, sourceParent, moonWorldsGraveDestinationSelectedReferenceSlots); err != nil {
			return nil, err
		}
		if err := replaceSelectedReferenceSlots(parent, sourceParent, moonWorldsGraveQuestSelectedReferenceSlots); err != nil {
			return nil, err
		}
		removeRuntimeChildrenByKind(parent, map[uint16]bool{0x98c1: true})
		applyRuntimeChildrenByKind(parent, sourceParent, moonWorldsGraveDestinationRuntimeKinds)
		applyRuntimeChildrenByKind(parent, sourceParent, moonWorldsGraveQuestRuntimeKinds)
	case DestinationProjectionModeMoonWorldsGraveRevertQuest:
		if err := replaceSelectedReferenceSlots(parent, sourceParent, moonWorldsGraveQuestSelectedReferenceSlots); err != nil {
			return nil, err
		}
		removeRuntimeChildrenByKind(parent, moonWorldsGraveQuestRuntimeKinds)
		applyRuntimeChildrenByKind(parent, sourceParent, map[uint16]bool{0x98c1: true})
	case DestinationProjectionModeMoonWorldsGraveWithStaleOther:
		if err := replaceSelectedReferenceSlots(parent, sourceParent, moonWorldsGraveOldOtherSelectedReferenceSlots); err != nil {
			return nil, err
		}
		applyRuntimeChildrenByKind(parent, sourceParent, moonWorldsGraveOldOtherRuntimeKinds)
	case DestinationProjectionModeMoonWorldsGraveRevertOther,
		DestinationProjectionModeMoonWorldsGraveRevertOther81,
		DestinationProjectionModeMoonWorldsGraveRevertOther95,
		DestinationProjectionModeMoonWorldsGraveRevertOther8150,
		DestinationProjectionModeMoonWorldsGraveRevertOther8158,
		DestinationProjectionModeMoonWorldsGraveRevertOther954E,
		DestinationProjectionModeMoonWorldsGraveRevertOther9558:
		if err := applyWorldsGraveRevertedOther(parent, sourceParent); err != nil {
			return nil, err
		}
		slots, kinds := worldsGraveRevertOtherAddBack(mode)
		if len(slots) > 0 {
			if err := replaceSelectedReferenceSlots(parent, worldsGraveParent, slots); err != nil {
				return nil, err
			}
			applyRuntimeChildrenByKind(parent, worldsGraveParent, kinds)
		}
	default:
		return nil, fmt.Errorf("unsupported worlds grave bisection mode %q", mode)
	}
	return list.MarshalPayload()
}

func isWorldsGraveRevertOtherFamilyMode(mode string) bool {
	switch mode {
	case DestinationProjectionModeMoonWorldsGraveRevertOther,
		DestinationProjectionModeMoonWorldsGraveRevertOther81,
		DestinationProjectionModeMoonWorldsGraveRevertOther95,
		DestinationProjectionModeMoonWorldsGraveRevertOther8150,
		DestinationProjectionModeMoonWorldsGraveRevertOther8158,
		DestinationProjectionModeMoonWorldsGraveRevertOther954E,
		DestinationProjectionModeMoonWorldsGraveRevertOther9558:
		return true
	default:
		return false
	}
}

func applyWorldsGraveRevertedOther(parent *ResourceParent, moonParent ResourceParent) error {
	if err := replaceSelectedReferenceSlots(parent, moonParent, moonWorldsGraveOtherSelectedReferenceSlots); err != nil {
		return err
	}
	removeRuntimeChildrenByKind(parent, moonWorldsGraveNewOtherRuntimeKinds)
	applyRuntimeChildrenByKind(parent, moonParent, moonWorldsGraveOldOtherRuntimeKinds)
	return nil
}

func worldsGraveRevertOtherAddBack(mode string) ([]int, map[uint16]bool) {
	switch mode {
	case DestinationProjectionModeMoonWorldsGraveRevertOther81:
		return moonWorldsGraveNew81SelectedReferenceSlots, moonWorldsGraveNew81RuntimeKinds
	case DestinationProjectionModeMoonWorldsGraveRevertOther95:
		return moonWorldsGraveNew95SelectedReferenceSlots, moonWorldsGraveNew95RuntimeKinds
	case DestinationProjectionModeMoonWorldsGraveRevertOther8150:
		return moonWorldsGraveNew8150SelectedReferenceSlots, map[uint16]bool{0x8150: true}
	case DestinationProjectionModeMoonWorldsGraveRevertOther8158:
		return moonWorldsGraveNew8158SelectedReferenceSlots, map[uint16]bool{0x8158: true}
	case DestinationProjectionModeMoonWorldsGraveRevertOther954E:
		return moonWorldsGraveNew954ESelectedReferenceSlots, map[uint16]bool{0x954e: true}
	case DestinationProjectionModeMoonWorldsGraveRevertOther9558:
		return moonWorldsGraveNew9558SelectedReferenceSlots, map[uint16]bool{0x9558: true}
	default:
		return nil, nil
	}
}

type selectedBodyByteRange struct {
	start int
	end   int
}

var reefSelectedBodyByteRangesLow = []selectedBodyByteRange{
	{start: 0x2c, end: 0x2e},
	{start: 0x1c77, end: 0x23bf},
}

var reefSelectedBodyByteRangesMidA = []selectedBodyByteRange{
	{start: 0x2732, end: 0x2953},
}

var reefSelectedBodyByteRangesHeadEarly = []selectedBodyByteRange{
	{start: 0x3820, end: 0x3821},
	{start: 0x3822, end: 0x3823},
}

var reefSelectedBodyByteRangesHeadLate = []selectedBodyByteRange{
	{start: 0x3829, end: 0x3835},
}

var reefSelectedBodyByteRanges3829To382D = []selectedBodyByteRange{
	{start: 0x3829, end: 0x382e},
}

var reefSelectedBodyByteRanges382FTo3832 = []selectedBodyByteRange{
	{start: 0x382f, end: 0x3833},
}

var reefSelectedBodyByteRangesByte3834 = []selectedBodyByteRange{
	{start: 0x3834, end: 0x3835},
}

var reefSelectedBodyByteRangesMidB1AHead = append(
	append([]selectedBodyByteRange{}, reefSelectedBodyByteRangesHeadEarly...),
	reefSelectedBodyByteRangesHeadLate...,
)

var reefSelectedBodyByteRangesMidB1ATail = []selectedBodyByteRange{
	{start: 0x3853, end: 0x3854},
	{start: 0x387d, end: 0x387f},
	{start: 0x38c4, end: 0x38c6},
}

var reefSelectedBodyByteRangesMidB1A = append(
	append([]selectedBodyByteRange{}, reefSelectedBodyByteRangesMidB1AHead...),
	reefSelectedBodyByteRangesMidB1ATail...,
)

var reefSelectedBodyByteRangesMidB1B = []selectedBodyByteRange{
	{start: 0x3900, end: 0x3a50},
}

var reefSelectedBodyByteRangesMidB1 = append(
	append([]selectedBodyByteRange{}, reefSelectedBodyByteRangesMidB1A...),
	reefSelectedBodyByteRangesMidB1B...,
)

var reefSelectedBodyByteRangesMidB2 = []selectedBodyByteRange{
	{start: 0x3b1d, end: 0x3cbe},
}

var reefSelectedBodyByteRangesMidB = append(
	append([]selectedBodyByteRange{}, reefSelectedBodyByteRangesMidB1...),
	reefSelectedBodyByteRangesMidB2...,
)

var reefSelectedBodyByteRangesMid = append(
	append([]selectedBodyByteRange{}, reefSelectedBodyByteRangesMidA...),
	reefSelectedBodyByteRangesMidB...,
)

var reefSelectedBodyByteRangesHigh = []selectedBodyByteRange{
	{start: 0x4d27, end: 0x4fbe},
}

func reefSelectedBodyByteRanges(mode string) []selectedBodyByteRange {
	switch mode {
	case DestinationProjectionModeReefTowerAddRefsSelectedLow:
		return reefSelectedBodyByteRangesLow
	case DestinationProjectionModeReefTowerAddRefsSelectedMid:
		return reefSelectedBodyByteRangesMid
	case DestinationProjectionModeReefTowerAddRefsSelectedMidA:
		return reefSelectedBodyByteRangesMidA
	case DestinationProjectionModeReefTowerAddRefsSelectedMidB:
		return reefSelectedBodyByteRangesMidB
	case DestinationProjectionModeReefTowerAddRefsSelectedMidB1:
		return reefSelectedBodyByteRangesMidB1
	case DestinationProjectionModeReefTowerAddRefsSelectedMidB2:
		return reefSelectedBodyByteRangesMidB2
	case DestinationProjectionModeReefTowerAddRefsSelectedMidB1A:
		return reefSelectedBodyByteRangesMidB1A
	case DestinationProjectionModeReefTowerAddRefsSelectedMidB1B:
		return reefSelectedBodyByteRangesMidB1B
	case DestinationProjectionModeReefTowerAddRefsSelectedMidB1AHead:
		return reefSelectedBodyByteRangesMidB1AHead
	case DestinationProjectionModeReefTowerAddRefsSelectedMidB1ATail:
		return reefSelectedBodyByteRangesMidB1ATail
	case DestinationProjectionModeReefTowerAddRefsSelectedHeadEarly:
		return reefSelectedBodyByteRangesHeadEarly
	case DestinationProjectionModeReefTowerAddRefsSelectedHeadLate:
		return reefSelectedBodyByteRangesHeadLate
	case DestinationProjectionModeReefTowerAddRefsSelectedBytes3829To382D:
		return reefSelectedBodyByteRanges3829To382D
	case DestinationProjectionModeReefTowerAddRefsSelectedBytes382FTo3832:
		return reefSelectedBodyByteRanges382FTo3832
	case DestinationProjectionModeReefTowerAddRefsSelectedByte3834:
		return reefSelectedBodyByteRangesByte3834
	case DestinationProjectionModeReefTowerAddRefsSelectedHigh:
		return reefSelectedBodyByteRangesHigh
	case DestinationProjectionModeReefTowerAddRefsSelectedLowMid:
		return append(append([]selectedBodyByteRange{}, reefSelectedBodyByteRangesLow...), reefSelectedBodyByteRangesMid...)
	default:
		return nil
	}
}

const reefSelectedBodyThreeBitEntryAnchor = 0x381c * 8
const reefSelectedBodyThreeBitEntryShortAnchor = 0x37ce * 8
const reefSelectedBodyThreeBitEntryCount = 668
const reefSelectedBodyUnlockFlagCapacity = 2048
const reefSelectedBodyUnlockFlagAnchor = reefSelectedBodyThreeBitEntryAnchor - 5*3
const reefSelectedBodyUnlockFlagShortAnchor = reefSelectedBodyThreeBitEntryShortAnchor - 5*3

const selectedCharacterUnlockFlagLongBodyLength = 20416
const selectedCharacterUnlockFlagShortBodyLength = 20338

func reefSelectedBodyExactThreeBitEntries(mode string) []int {
	switch mode {
	case DestinationProjectionModeReefTowerSelectedEntry57,
		DestinationProjectionModeReefRevertSelectedEntry57:
		return []int{57}
	case DestinationProjectionModeReefTowerSelectedMarsDelta:
		return []int{13, 18, 43, 47, 64, 65}
	case DestinationProjectionModeReefTowerSelectedMarsDeltaLow:
		return []int{13, 18, 43}
	case DestinationProjectionModeReefTowerSelectedMarsDeltaHigh:
		return []int{47, 64, 65}
	case DestinationProjectionModeReefTowerSelectedEntry47:
		return []int{47}
	case DestinationProjectionModeReefTowerSelectedEntries6465:
		return []int{64, 65}
	case DestinationProjectionModeReefTowerSelectedEntry64:
		return []int{64}
	case DestinationProjectionModeReefTowerSelectedEntry65:
		return []int{65}
	case DestinationProjectionModeReefRevertSelectedEntry65:
		return []int{65}
	default:
		return nil
	}
}

func reefSelectedBodyThreeBitEntries(mode string) []int {
	switch mode {
	case DestinationProjectionModeReefTowerAddRefsSelectedEntries515254:
		return []int{51, 52, 54}
	case DestinationProjectionModeReefTowerAddRefsSelectedEntries575859:
		return []int{57, 58, 59}
	case DestinationProjectionModeReefTowerAddRefsSelectedEntries5859:
		return []int{58, 59}
	case DestinationProjectionModeReefTowerAddRefsSelectedEntry51:
		return []int{51}
	case DestinationProjectionModeReefTowerAddRefsSelectedEntry52:
		return []int{52}
	case DestinationProjectionModeReefTowerAddRefsSelectedEntry54:
		return []int{54}
	case DestinationProjectionModeReefTowerAddRefsSelectedEntry57:
		return []int{57}
	case DestinationProjectionModeReefTowerAddRefsSelectedEntry58:
		return []int{58}
	case DestinationProjectionModeReefTowerAddRefsSelectedEntry59:
		return []int{59}
	default:
		return nil
	}
}

func replaceSelectedBodyThreeBitEntries(parent *ResourceParent, source ResourceParent, entries []int) error {
	return replaceSelectedBodyThreeBitEntriesAtAnchors(parent, source, entries, reefSelectedBodyThreeBitEntryAnchor, reefSelectedBodyThreeBitEntryAnchor)
}

func setSelectedBodyThreeBitEntries(parent *ResourceParent, entries []int, value uint64) error {
	return setSelectedBodyThreeBitEntriesAtAnchor(parent, entries, value, reefSelectedBodyThreeBitEntryAnchor)
}

func setSelectedBodyUnlockFlagSlots(parent *ResourceParent, slots []int, value uint64) error {
	return setSelectedBodyThreeBitEntriesAtAnchor(parent, slots, value, reefSelectedBodyUnlockFlagAnchor)
}

// CharacterUnlockFlagValues reads all active investment-table values from the
// full selected-character body in a projected resource-list payload.
func CharacterUnlockFlagValues(payload []byte) (map[int]uint8, error) {
	list, err := ParseResourceListPayload(payload)
	if err != nil {
		return nil, err
	}
	body, anchorBit, err := selectedCharacterUnlockFlagBody(list)
	if err != nil {
		return nil, err
	}
	values := make(map[int]uint8, investment.UnlockFlagCount)
	for sourceSlot := 0; sourceSlot < investment.UnlockFlagCount; sourceSlot++ {
		values[sourceSlot] = uint8(readMSBUintBits(body, anchorBit+sourceSlot*3, 3))
	}
	return values, nil
}

func applyCharacterUnlockFlagOverrides(payload []byte, values map[int]uint8) ([]byte, error) {
	if len(values) == 0 {
		return payload, nil
	}
	list, err := ParseResourceListPayload(payload)
	if err != nil {
		return nil, err
	}
	body, anchorBit, err := selectedCharacterUnlockFlagBody(list)
	if err != nil {
		return nil, err
	}
	for _, sourceSlot := range investment.SortedSourceSlots(values) {
		value := values[sourceSlot]
		if sourceSlot < 0 || sourceSlot >= investment.UnlockFlagCount {
			return nil, fmt.Errorf("unlock-flag source slot %d is outside the active investment table", sourceSlot)
		}
		if value > 7 {
			return nil, fmt.Errorf("unlock-flag source slot %d value %d exceeds three bits", sourceSlot, value)
		}
		writeMSBUintBits(body, anchorBit+sourceSlot*3, 3, uint64(value))
	}
	return list.MarshalPayload()
}

func selectedCharacterUnlockFlagBody(list ResourceList) ([]byte, int, error) {
	var candidateLengths []int
	for parentIndex := range list.Parents {
		parent := &list.Parents[parentIndex]
		for childIndex := range parent.Children {
			child := &parent.Children[childIndex]
			if child.Token != BAP7BTokenSelectedActivity || child.Key != selectedCharacterResourceKey {
				continue
			}
			candidateLengths = append(candidateLengths, len(child.Body))
			switch len(child.Body) {
			case selectedCharacterUnlockFlagLongBodyLength:
				return child.Body, reefSelectedBodyUnlockFlagAnchor, nil
			case selectedCharacterUnlockFlagShortBodyLength:
				return child.Body, reefSelectedBodyUnlockFlagShortAnchor, nil
			}
		}
	}
	return nil, 0, fmt.Errorf("resource list missing full selected-character unlock-flag body (candidate lengths %v)", candidateLengths)
}

func setSelectedBodyThreeBitEntriesAtAnchor(parent *ResourceParent, entries []int, value uint64, anchorBit int) error {
	if value > 7 {
		return fmt.Errorf("selected activity 3-bit value %d exceeds 3 bits", value)
	}
	for i := range parent.Children {
		child := &parent.Children[i]
		if child.Token != BAP7BTokenSelectedActivity || child.Key != selectedCharacterResourceKey {
			continue
		}
		body := append([]byte(nil), child.Body...)
		for _, entry := range entries {
			startBit := anchorBit + entry*3
			if entry < 0 || startBit+3 > len(body)*8 {
				return fmt.Errorf("selected activity 3-bit entry %d at bit %#x invalid for %d-byte body", entry, startBit, len(body))
			}
			writeMSBUintBits(body, startBit, 3, value)
		}
		child.Body = body
		return nil
	}
	return fmt.Errorf("parent fixture missing selected activity child %#x", selectedCharacterResourceKey)
}

func replaceSelectedBodyThreeBitEntriesAtAnchors(parent *ResourceParent, source ResourceParent, entries []int, destinationAnchorBit, sourceAnchorBit int) error {
	var sourceBody []byte
	for _, child := range source.Children {
		if child.Token == BAP7BTokenSelectedActivity && child.Key == selectedCharacterResourceKey {
			sourceBody = child.Body
			break
		}
	}
	if sourceBody == nil {
		return fmt.Errorf("source fixture missing selected activity child %#x", selectedCharacterResourceKey)
	}

	for i := range parent.Children {
		child := &parent.Children[i]
		if child.Token != BAP7BTokenSelectedActivity || child.Key != selectedCharacterResourceKey {
			continue
		}
		if destinationAnchorBit == sourceAnchorBit && len(child.Body) != len(sourceBody) {
			return fmt.Errorf("selected activity body lengths differ: destination=%d source=%d", len(child.Body), len(sourceBody))
		}
		body := append([]byte(nil), child.Body...)
		for _, entry := range entries {
			destinationStartBit := destinationAnchorBit + entry*3
			sourceStartBit := sourceAnchorBit + entry*3
			if entry < 0 || destinationStartBit+3 > len(body)*8 {
				return fmt.Errorf("selected activity 3-bit entry %d at destination bit %#x invalid for %d-byte body", entry, destinationStartBit, len(body))
			}
			if entry < 0 || sourceStartBit+3 > len(sourceBody)*8 {
				return fmt.Errorf("selected activity 3-bit entry %d at source bit %#x invalid for %d-byte body", entry, sourceStartBit, len(sourceBody))
			}
			for bitOffset := 0; bitOffset < 3; bitOffset++ {
				destinationBit := destinationStartBit + bitOffset
				sourceBit := sourceStartBit + bitOffset
				destinationMask := byte(1 << (7 - destinationBit%8))
				sourceMask := byte(1 << (7 - sourceBit%8))
				if sourceBody[sourceBit/8]&sourceMask != 0 {
					body[destinationBit/8] |= destinationMask
				} else {
					body[destinationBit/8] &^= destinationMask
				}
			}
		}
		child.Body = body
		return nil
	}
	return fmt.Errorf("parent fixture missing selected activity child %#x", selectedCharacterResourceKey)
}

func replaceSelectedBodyByteRanges(parent *ResourceParent, source ResourceParent, ranges []selectedBodyByteRange) error {
	var sourceBody []byte
	for _, child := range source.Children {
		if child.Token == BAP7BTokenSelectedActivity && child.Key == selectedCharacterResourceKey {
			sourceBody = child.Body
			break
		}
	}
	if sourceBody == nil {
		return fmt.Errorf("source fixture missing selected activity child %#x", selectedCharacterResourceKey)
	}

	for i := range parent.Children {
		child := &parent.Children[i]
		if child.Token != BAP7BTokenSelectedActivity || child.Key != selectedCharacterResourceKey {
			continue
		}
		if len(child.Body) != len(sourceBody) {
			return fmt.Errorf("selected activity body lengths differ: destination=%d source=%d", len(child.Body), len(sourceBody))
		}
		body := append([]byte(nil), child.Body...)
		for _, byteRange := range ranges {
			if byteRange.start < 0 || byteRange.start > byteRange.end || byteRange.end > len(body) {
				return fmt.Errorf("selected activity byte range [%#x,%#x) invalid for %d-byte body", byteRange.start, byteRange.end, len(body))
			}
			copy(body[byteRange.start:byteRange.end], sourceBody[byteRange.start:byteRange.end])
		}
		child.Body = body
		return nil
	}
	return fmt.Errorf("parent fixture missing selected activity child %#x", selectedCharacterResourceKey)
}

func replaceSelectedReferenceSlots(parent *ResourceParent, source ResourceParent, slots []int) error {
	var sourceBody []byte
	for _, child := range source.Children {
		if child.Token == BAP7BTokenSelectedActivity && child.Key == selectedCharacterResourceKey {
			sourceBody = child.Body
			break
		}
	}
	if sourceBody == nil {
		return fmt.Errorf("source fixture missing selected activity child %#x", selectedCharacterResourceKey)
	}

	for i := range parent.Children {
		child := &parent.Children[i]
		if child.Token != BAP7BTokenSelectedActivity || child.Key != selectedCharacterResourceKey {
			continue
		}
		body := append([]byte(nil), child.Body...)
		for _, slot := range slots {
			if err := copySelectedReferenceSlot(body, sourceBody, slot); err != nil {
				return err
			}
		}
		child.Body = body
		return nil
	}
	return fmt.Errorf("parent fixture missing selected activity child %#x", selectedCharacterResourceKey)
}

func replaceSelectedReferenceSlotsAndRuntimeChildren(parent *ResourceParent, source ResourceParent, slots []int) error {
	var targetBody []byte
	var sourceBody []byte
	for _, child := range parent.Children {
		if child.Token == BAP7BTokenSelectedActivity && child.Key == selectedCharacterResourceKey {
			targetBody = child.Body
			break
		}
	}
	for _, child := range source.Children {
		if child.Token == BAP7BTokenSelectedActivity && child.Key == selectedCharacterResourceKey {
			sourceBody = child.Body
			break
		}
	}
	if targetBody == nil || sourceBody == nil {
		return fmt.Errorf("selected activity child missing while replacing reference/runtime slots")
	}

	targetKeys := map[uint64]bool{}
	sourceKeys := map[uint64]bool{}
	for _, slot := range slots {
		if key, ok, err := selectedReferenceSlotRuntimeKey(targetBody, slot); err != nil {
			return err
		} else if ok {
			targetKeys[key] = true
		}
		if key, ok, err := selectedReferenceSlotRuntimeKey(sourceBody, slot); err != nil {
			return err
		} else if ok {
			sourceKeys[key] = true
		}
	}
	if err := replaceSelectedReferenceSlots(parent, source, slots); err != nil {
		return err
	}

	filtered := parent.Children[:0]
	for _, child := range parent.Children {
		if child.Token == runtimeItemChildToken && targetKeys[child.Key] {
			continue
		}
		filtered = append(filtered, child)
	}
	parent.Children = filtered
	for key := range sourceKeys {
		if !replaceResourceChild(parent, source, runtimeItemChildToken, key) {
			return fmt.Errorf("source fixture missing runtime child %#x for selected reference revert", key)
		}
	}
	return nil
}

func selectedReferenceSlotRuntimeKey(body []byte, slot int) (uint64, bool, error) {
	if slot < 0 || slot >= selectedReferenceArraySlotCount {
		return 0, false, fmt.Errorf("selected inventory reference slot %d out of range", slot)
	}
	keyBit := selectedInventoryReferenceKeyBaseBit + slot*selectedInventoryReferenceSlotWidthBit
	if keyBit+64 > len(body)*8 {
		return 0, false, fmt.Errorf("selected activity body has %d bits, need slot %d key end bit %d", len(body)*8, slot, keyBit+64)
	}
	if readMSBUintBits(body, keyBit-1, 1) == 0 {
		return 0, false, nil
	}
	key := readMSBUintBits(body, keyBit, 64)
	if key == 0 {
		return 0, false, nil
	}
	return key, true, nil
}

func copySelectedReferenceSlot(dst []byte, src []byte, slot int) error {
	if slot < 0 || slot >= selectedReferenceArraySlotCount {
		return fmt.Errorf("selected inventory reference slot %d out of range", slot)
	}
	bitOffset := selectedInventoryReferenceKeyBaseBit + slot*selectedInventoryReferenceSlotWidthBit - selectedInventoryReferenceEntryBeforeKeyBit
	bitEnd := bitOffset + selectedInventoryReferenceSlotWidthBit
	if bitEnd > len(dst)*8 {
		return fmt.Errorf("destination selected activity body has %d bits, need slot %d end bit %d", len(dst)*8, slot, bitEnd)
	}
	if bitEnd > len(src)*8 {
		return fmt.Errorf("source selected activity body has %d bits, need slot %d end bit %d", len(src)*8, slot, bitEnd)
	}
	for bit := 0; bit < selectedInventoryReferenceSlotWidthBit; bit++ {
		value := readMSBUintBits(src, bitOffset+bit, 1) == 1
		setMSBBit(dst, bitOffset+bit, value)
	}
	return nil
}

func replaceResourceChild(parent *ResourceParent, source ResourceParent, token uint32, key uint64) bool {
	for _, child := range source.Children {
		if child.Token != token || child.Key != key {
			continue
		}
		replacement := ResourceChild{Token: child.Token, Key: child.Key, Body: append([]byte(nil), child.Body...)}
		for i := range parent.Children {
			if parent.Children[i].Token == token && parent.Children[i].Key == key {
				parent.Children[i] = replacement
				return true
			}
		}
		parent.Children = append(parent.Children, replacement)
		return true
	}
	return false
}

func applyMoonRuntimeChildren(parent *ResourceParent, moonParent ResourceParent, mode string) {
	removeKinds := moonRemovedRuntimeKindsForMode(mode)
	if len(removeKinds) > 0 {
		removeRuntimeChildrenByKind(parent, removeKinds)
	}

	allowedKinds := make(map[uint16]bool)
	for _, child := range moonParent.Children {
		rawKind, ok := resourceChildRuntimeKind(child)
		if !ok || !moonRuntimeKindAllowedForMode(mode, rawKind) {
			continue
		}
		allowedKinds[rawKind] = true
	}
	applyRuntimeChildrenByKind(parent, moonParent, allowedKinds)
}

func removeRuntimeChildrenByKind(parent *ResourceParent, removeKinds map[uint16]bool) {
	filtered := parent.Children[:0]
	for _, child := range parent.Children {
		rawKind, ok := resourceChildRuntimeKind(child)
		if ok && removeKinds[rawKind] {
			continue
		}
		filtered = append(filtered, child)
	}
	parent.Children = filtered
}

func applyRuntimeChildrenByKind(parent *ResourceParent, source ResourceParent, allowedKinds map[uint16]bool) {
	existing := make(map[[2]uint64]int, len(parent.Children))
	for i, child := range parent.Children {
		existing[resourceChildIdentity(child)] = i
	}
	for _, child := range source.Children {
		rawKind, ok := resourceChildRuntimeKind(child)
		if !ok || !allowedKinds[rawKind] {
			continue
		}
		replacement := ResourceChild{Token: child.Token, Key: child.Key, Body: append([]byte(nil), child.Body...)}
		identity := resourceChildIdentity(child)
		if index, ok := existing[identity]; ok {
			parent.Children[index] = replacement
			continue
		}
		existing[identity] = len(parent.Children)
		parent.Children = append(parent.Children, replacement)
	}
}

func resourceChildIdentity(child ResourceChild) [2]uint64 {
	return [2]uint64{uint64(child.Token), child.Key}
}

func resourceChildRuntimeKind(child ResourceChild) (uint16, bool) {
	if child.Token != runtimeItemChildToken || len(child.Body)*8 < itemKindBitOffset+itemKindBitWidth {
		return 0, false
	}
	return uint16(readMSBUintBits(child.Body, itemKindBitOffset, itemKindBitWidth)), true
}

func moonRemovedRuntimeKindsForMode(mode string) map[uint16]bool {
	switch mode {
	case DestinationProjectionModeMoonRuntime, DestinationProjectionModeMoonSelectedRuntime:
		return map[uint16]bool{0x8dbd: true, 0x975b: true, 0x9773: true}
	case DestinationProjectionModeMoonSelectedDestRows,
		DestinationProjectionModeMoonSelected8DBE,
		DestinationProjectionModeMoonSelectedDest98C1,
		DestinationProjectionModeMoonSelectedDest98C3:
		return map[uint16]bool{0x8dbd: true}
	case DestinationProjectionModeMoonSelectedQuestRows:
		return map[uint16]bool{0x975b: true, 0x9773: true}
	default:
		return nil
	}
}

func moonRuntimeKindAllowedForMode(mode string, rawKind uint16) bool {
	switch mode {
	case DestinationProjectionModeMoonRuntime, DestinationProjectionModeMoonSelectedRuntime:
		return true
	case DestinationProjectionModeMoonSelectedDestRows:
		return moonDestinationRuntimeKinds[rawKind]
	case DestinationProjectionModeMoonSelectedQuestRows:
		return moonQuestRuntimeKinds[rawKind]
	case DestinationProjectionModeMoonSelected8DBE:
		return rawKind == 0x8dbe
	case DestinationProjectionModeMoonSelectedSupport87:
		return moonSupport87RuntimeKinds[rawKind]
	case DestinationProjectionModeMoonSelected8DC9:
		return rawKind == 0x8dc9
	case DestinationProjectionModeMoonSelected98C1:
		return rawKind == 0x98c1
	case DestinationProjectionModeMoonSelectedDest98C1:
		return moonDestinationRuntimeKinds[rawKind] || rawKind == 0x98c1
	case DestinationProjectionModeMoonSelectedDest98C3:
		return moonDestinationRuntimeKinds[rawKind]
	default:
		return false
	}
}

var moonDestinationSelectedReferenceSlots = []int{95, 96, 97, 98, 103, 104, 105, 123, 143}
var moonSupport87SelectedReferenceSlots = []int{95, 96, 97, 98, 103, 104, 105}
var moon8DBESelectedReferenceSlots = []int{123}
var moon8DC9SelectedReferenceSlots = []int{143}
var moon98C1SelectedReferenceSlots = []int{280}
var moonDestination98C1SelectedReferenceSlots = []int{95, 96, 97, 98, 103, 104, 105, 123, 143, 280}
var moonQuestSelectedReferenceSlots = []int{278, 279, 280, 281, 282, 283, 284}
var reefQuest98E6SelectedReferenceSlots = []int{279}
var reefQuestSelectedReferenceSlots = []int{278, 279, 280, 281, 282, 283, 284}

// These are every fixed-width selected-reference slot that differs between
// the same character's pre-Reef snapshot (20260730 frame 10848) and clean
// post-unlock login (20260731 frame 152), split into coarse bisection bands.
var reefChangedReferenceSlotsLow = []int{
	44, 46, 47, 53, 56, 57, 60, 64, 65, 74, 75, 76, 77, 85, 86, 87, 88, 90,
}

var reefChangedReferenceSlotsMid = []int{
	93, 94, 95, 96, 97, 98, 99, 102, 103, 105, 107, 108, 110, 111, 112, 114,
}

var reefChangedReferenceSlotsHigh = []int{
	250, 251, 252, 254, 255, 257, 279, 280, 281, 282, 285,
}

var reefChangedReferenceSlotsAll = append(
	append(append([]int{}, reefChangedReferenceSlotsLow...), reefChangedReferenceSlotsMid...),
	reefChangedReferenceSlotsHigh...,
)

// These are every fixed-width selected-reference slot that differs between
// the known Reef-negative Tower baseline and the clean Reef-positive login.
// Include metadata-only entries whose runtime key is absent so the all-slots
// mode reproduces the complete selected-reference-array delta.
var reefTowerChangedReferenceSlotsLow = []int{
	0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10,
	20, 21, 22, 23,
	43, 44, 45, 47, 53, 55, 56, 58, 59, 60, 63, 64, 65, 73, 75, 76, 77, 83, 84, 85, 87, 89, 90,
}

var reefTowerChangedReferenceSlotsMid = []int{
	93, 94, 95, 97, 98, 100, 101, 104, 107, 109, 110, 112, 113, 115, 116, 123, 143, 153, 154,
}

var reefTowerChangedReferenceSlotsHigh = []int{
	251, 253, 257, 278, 279, 280, 281, 282, 283, 284, 285,
}

var reefTowerChangedReferenceSlotsAll = append(
	append(append([]int{}, reefTowerChangedReferenceSlotsLow...), reefTowerChangedReferenceSlotsMid...),
	reefTowerChangedReferenceSlotsHigh...,
)

var reefPostUnlockQuestRuntimeKinds = map[uint16]bool{
	0x9779: true,
	0x97c8: true,
	0x9887: true,
	0x98bd: true,
	0x98ca: true,
	0x98e6: true,
	0x98f3: true,
}

var reefPreUnlockQuestRuntimeKinds = map[uint16]bool{
	0x972c: true,
	0x9777: true,
	0x97c4: true,
	0x9887: true,
	0x98bd: true,
	0x98e0: true,
	0x98f3: true,
}

const (
	moonDarkBeyondRuntimeKey  = 0x60000019d5b18597
	moonWorldsGraveRuntimeKey = 0x60000019d60feaba
	moonWorldsGraveRawKind    = 0x98c3
)

var moonDestinationRuntimeKinds = map[uint16]bool{
	0x87e2: true,
	0x87e7: true,
	0x87ea: true,
	0x87ee: true,
	0x87f0: true,
	0x87f1: true,
	0x8dbe: true,
	0x8dc9: true,
}

var moonSupport87RuntimeKinds = map[uint16]bool{
	0x87e2: true,
	0x87e7: true,
	0x87ea: true,
	0x87ee: true,
	0x87f0: true,
	0x87f1: true,
}

var moonQuestRuntimeKinds = map[uint16]bool{
	0x972c: true,
	0x9775: true,
	0x97c2: true,
	0x9887: true,
	0x98ba: true,
	0x98c1: true,
	0x98f3: true,
}

var moonWorldsGraveDestinationSelectedReferenceSlots = []int{95, 96, 97, 98, 99, 100, 103, 104, 105, 106, 107, 123, 143}
var moonWorldsGraveQuestSelectedReferenceSlots = []int{280}
var moonWorldsGraveOldOtherSelectedReferenceSlots = []int{43, 44, 53, 55, 56, 63, 64, 65, 66, 73, 83, 84, 94}
var moonWorldsGraveOtherSelectedReferenceSlots = []int{43, 44, 46, 53, 55, 56, 63, 64, 65, 66, 67, 73, 83, 84, 94}
var moonWorldsGraveNew81SelectedReferenceSlots = []int{46, 67}
var moonWorldsGraveNew95SelectedReferenceSlots = []int{83, 84}
var moonWorldsGraveNew8150SelectedReferenceSlots = []int{67}
var moonWorldsGraveNew8158SelectedReferenceSlots = []int{46}
var moonWorldsGraveNew954ESelectedReferenceSlots = []int{84}
var moonWorldsGraveNew9558SelectedReferenceSlots = []int{83}

var moonWorldsGraveDestinationRuntimeKinds = map[uint16]bool{
	0x87e2: true,
	0x87e7: true,
	0x87ea: true,
	0x87eb: true,
	0x87ee: true,
	0x87f0: true,
	0x87f1: true,
	0x88fd: true,
	0x8dbe: true,
	0x8dc9: true,
}

var moonWorldsGraveQuestRuntimeKinds = map[uint16]bool{
	0x98c3: true,
}

var moonWorldsGraveOldOtherRuntimeKinds = map[uint16]bool{
	0x80c6: true,
	0x80c8: true,
	0x80ca: true,
	0x80cc: true,
	0x80ce: true,
	0x80cf: true,
	0x80d0: true,
	0x80d3: true,
	0x80e5: true,
	0x80e8: true,
	0x8145: true,
	0x8e17: true,
}

var moonWorldsGraveNewOtherRuntimeKinds = map[uint16]bool{
	0x8150: true,
	0x8158: true,
	0x954e: true,
	0x9558: true,
}

var moonWorldsGraveNew81RuntimeKinds = map[uint16]bool{
	0x8150: true,
	0x8158: true,
}

var moonWorldsGraveNew95RuntimeKinds = map[uint16]bool{
	0x954e: true,
	0x9558: true,
}

func applyMoonWorldsGraveProgress(parent *ResourceParent) {
	meta0 := 1
	meta1 := 133
	meta2 := 0
	ref := db.SelectedItemReference{
		Meta0: &meta0,
		Meta1: &meta1,
		Meta2: &meta2,
	}
	for i := range parent.Children {
		child := &parent.Children[i]
		if child.Token != BAP7BTokenSelectedActivity || child.Key != selectedCharacterResourceKey {
			continue
		}
		rewriteResourceListSelectedReferenceKeyKindMeta(child.Body, moonDarkBeyondRuntimeKey, moonWorldsGraveRuntimeKey, 0x98c1, moonWorldsGraveRawKind, ref)
	}
	parent.Children = append(parent.Children, ResourceChild{
		Token: runtimeItemChildToken,
		Key:   moonWorldsGraveRuntimeKey,
		Body:  projectQuestRuntimeRow(moonWorldsGraveRuntimeKey, moonWorldsGraveRawKind, 0),
	})
}

func DestinationProjectionResourceFixtureNames(mode string, name string) []string {
	if mode == DestinationProjectionModeMarsExclusionZoneFullCompanions {
		switch name {
		case ResourceFixtureTowerSolo0068Director:
			// The full selected-character snapshot is frame 10848, while the
			// client does not select Exclusion Zone until frame 37911. Retail
			// applies 526 schema deltas between those boundaries. Replaying only
			// the final seven exposes the node marker but leaves it unselectable;
			// publish the complete catch-up during local Director initialization.
			return []string{ResourceFixtureMarsExclusionProgressionCatchup}
		case ResourceFixtureTowerSoloPostDirectorOne:
			return []string{ResourceFixtureMarsExclusionPostDirectorOne}
		case ResourceFixtureTowerSoloPostDirectorTwo:
			return []string{ResourceFixtureMarsExclusionPostDirectorTwo}
		case ResourceFixtureTowerSoloActivityPrepOne:
			return []string{ResourceFixtureMarsExclusionActivityPrepZero, ResourceFixtureMarsExclusionActivityPrepOne}
		case ResourceFixtureTowerSoloActivityPrepTwo:
			return []string{ResourceFixtureMarsExclusionActivityPrepTwo}
		case ResourceFixtureTowerSoloActivityPrepThree:
			return []string{ResourceFixtureMarsExclusionActivityPrepThree}
		case ResourceFixtureTowerSoloActivityPrepFour:
			return []string{ResourceFixtureMarsExclusionActivityPrepFour}
		}
	}
	if mode == DestinationProjectionModeVenusMission {
		switch name {
		case ResourceFixtureTowerSolo02BEFirst:
			return []string{ResourceFixtureVenusMission02BEFirst}
		case ResourceFixtureTowerSoloAckGateOne:
			return []string{ResourceFixtureVenusMissionAckGateOne}
		case ResourceFixtureTowerSoloAckGateTwo:
			return []string{ResourceFixtureVenusMissionAckGateTwo}
		case ResourceFixtureTowerSolo02BEDeferredOne:
			return []string{ResourceFixtureVenusMission02BEDeferredOne}
		case ResourceFixtureTowerSolo02BEDeferredTwo:
			return []string{ResourceFixtureVenusMission02BEDeferredTwo}
		case ResourceFixtureTowerSolo0068Director:
			return []string{ResourceFixtureVenusMission0068Director}
		}
	}
	rank := destinationProjectionModeRank(mode)
	if rank <= 0 {
		return []string{name}
	}
	switch name {
	case ResourceFixtureTowerSoloAckGateTwo:
		if rank >= 1 {
			return []string{ResourceFixtureMoonUnlockedAckGateTwo}
		}
	case ResourceFixtureTowerSoloAckGateOne:
		if rank >= 2 {
			return []string{ResourceFixtureMoonUnlockedAckGateOne}
		}
	case ResourceFixtureTowerSolo02BEDeferredOne:
		if rank >= 2 {
			return []string{ResourceFixtureMoonUnlocked02BEDeferredOne}
		}
	case ResourceFixtureTowerSolo02BEDeferredTwo:
		if rank >= 3 {
			return []string{ResourceFixtureMoonUnlocked02BEDeferredTwo}
		}
	case ResourceFixtureTowerSolo0068Director:
		if rank >= 3 {
			return []string{ResourceFixtureMoonUnlocked0068Director}
		}
	case ResourceFixtureTowerSoloPostDirectorOne:
		if rank >= 5 {
			return []string{ResourceFixtureMoonUnlockedPre2ASelected, ResourceFixtureMoonUnlockedPost2ACompact}
		}
		if rank >= 4 {
			return []string{ResourceFixtureMoonUnlockedPre2ASelected}
		}
	case ResourceFixtureTowerSoloPostDirectorTwo:
		if rank >= 5 {
			return []string{ResourceFixtureMoonUnlockedPost2ASelected}
		}
		if rank >= 4 {
			return nil
		}
	case ResourceFixtureTowerSoloActivityPrepOne:
		if rank >= 5 {
			return []string{ResourceFixtureMoonUnlockedActivityPrepOne}
		}
	case ResourceFixtureTowerSoloActivityPrepTwo:
		if rank >= 5 {
			return []string{ResourceFixtureMoonUnlockedActivityPrepTwo}
		}
	case ResourceFixtureTowerSoloActivityPrepThree:
		if rank >= 5 {
			return []string{ResourceFixtureMoonUnlockedActivityPrepThree}
		}
	case ResourceFixtureTowerSoloActivityPrepFour:
		if rank >= 5 {
			return []string{ResourceFixtureMoonUnlockedActivityPrepFour}
		}
	}
	return []string{name}
}

func destinationProjectionModeRank(mode string) int {
	switch mode {
	case DestinationProjectionModeMoonP0:
		return 1
	case DestinationProjectionModeMoonP0P2:
		return 2
	case DestinationProjectionModeMoonP0P2P4:
		return 3
	case DestinationProjectionModeMoonPre2A:
		return 4
	case DestinationProjectionModeMoonFullCompanions:
		return 5
	default:
		return 0
	}
}

func BuildItemReceivedResourceUpdate(input ItemReceivedResourceUpdateInput) ([]byte, error) {
	parentKey := uint64(defaultAccountParentKey)
	if strings.TrimSpace(input.ParentKeyHex) != "" {
		parsed, err := parseHexUint64(input.ParentKeyHex)
		if err != nil {
			return nil, fmt.Errorf("parent key: %w", err)
		}
		parentKey = parsed
	}
	runtimeKey, err := parseHexUint64(input.RuntimeKeyHex)
	if err != nil {
		return nil, fmt.Errorf("runtime key: %w", err)
	}
	if input.RawBAPKind == 0 {
		return nil, fmt.Errorf("raw BAP kind is required")
	}
	list := ResourceList{Parents: []ResourceParent{{
		Type:     4,
		Key:      parentKey,
		Sequence: input.Sequence,
		Flags:    1,
		Children: []ResourceChild{{
			Token: runtimeItemChildToken,
			Key:   runtimeKey,
			Body:  projectRuntimeItemRow(runtimeKey, input.RawBAPKind),
		}},
	}}}
	return list.MarshalPayload()
}

func ProjectCreatedCharacterInitialResources(ctx context.Context, store *db.Store, characterID string, sequence uint32) ([]byte, error) {
	return ProjectCharacterResourceFixture(ctx, store, characterID, sequence, ResourceFixtureCreateInitialLoadout)
}

func ProjectCharacterResourceFixture(ctx context.Context, store *db.Store, characterID string, sequence uint32, fixtureName string) ([]byte, error) {
	if store == nil {
		return nil, fmt.Errorf("nil DB store")
	}
	character, err := store.Character(ctx, characterID)
	if err != nil {
		return nil, err
	}
	items, err := store.ItemsForCharacter(ctx, characterID)
	if err != nil {
		return nil, err
	}
	fixture, ok, err := LoadNamedResourceFixture(fixtureName)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, fmt.Errorf("resource fixture %q unavailable", fixtureName)
	}
	return projectCharacterResourceFixture(fixture, character, items, sequence)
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
		if name == ResourceFixtureMoonWorldsGraveInventory {
			if err := applyDebugRuntimeItemPatches(&list, os.Getenv(debugMoonWorldsGraveItemPatchesEnv)); err != nil {
				return ResourceFixture{}, err
			}
			payload, err = list.MarshalPayload()
			if err != nil {
				return ResourceFixture{}, fmt.Errorf("%s:%d patched resource payload: %w", sourcePath, lineNo, err)
			}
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

// LoadMarsExclusionProgressionResourceFixtures returns the complete ordered
// resource delta stream between the last full selected-character snapshot and
// the last resource push before the captured Exclusion Zone subtype-4 request.
// The caller must rewrite parent sequences against its live session.
func LoadMarsExclusionProgressionResourceFixtures() ([]ResourceFixture, error) {
	marsExclusionProgressionFixtureCache.Do(func() {
		resolvedPath, err := resolveRepoRelativePath(marsExclusionFixtureSource)
		if err != nil {
			marsExclusionProgressionFixtureCache.err = err
			return
		}
		file, err := os.Open(resolvedPath)
		if err != nil {
			marsExclusionProgressionFixtureCache.err = err
			return
		}
		defer file.Close()

		scanner := bufio.NewScanner(file)
		scanner.Buffer(make([]byte, 64*1024), 8*1024*1024)
		for lineNo := 1; scanner.Scan(); lineNo++ {
			var row struct {
				Kind       string `json:"kind"`
				Direction  string `json:"direction"`
				ID         int    `json:"id"`
				Context    uint32 `json:"context"`
				FrameOrder int    `json:"frame_order"`
				PayloadHex string `json:"payload_hex"`
			}
			if err := json.Unmarshal(scanner.Bytes(), &row); err != nil {
				marsExclusionProgressionFixtureCache.err = fmt.Errorf("%s:%d: %w", marsExclusionFixtureSource, lineNo, err)
				return
			}
			if row.Kind != "bap_frame" || row.Direction != "server_to_client" || row.ID != int(MsgResourceList) ||
				row.FrameOrder <= marsExclusionProgressionFirstFrame || row.FrameOrder > marsExclusionProgressionLastFrame {
				continue
			}
			payload, err := hex.DecodeString(row.PayloadHex)
			if err != nil {
				marsExclusionProgressionFixtureCache.err = fmt.Errorf("%s:%d payload: %w", marsExclusionFixtureSource, lineNo, err)
				return
			}
			list, err := ParseResourceListPayload(payload)
			if err != nil {
				marsExclusionProgressionFixtureCache.err = fmt.Errorf("%s:%d resource payload: %w", marsExclusionFixtureSource, lineNo, err)
				return
			}
			marsExclusionProgressionFixtureCache.fixtures = append(marsExclusionProgressionFixtureCache.fixtures, ResourceFixture{
				Name:       fmt.Sprintf("%s-%d", ResourceFixtureMarsExclusionProgressionCatchup, row.FrameOrder),
				SourcePath: marsExclusionFixtureSource,
				FrameOrder: row.FrameOrder,
				Context:    row.Context,
				Payload:    append([]byte(nil), payload...),
				List:       list,
			})
		}
		if err := scanner.Err(); err != nil {
			marsExclusionProgressionFixtureCache.err = err
			return
		}
		if got := len(marsExclusionProgressionFixtureCache.fixtures); got != marsExclusionProgressionFrameCount {
			marsExclusionProgressionFixtureCache.err = fmt.Errorf("Mars Exclusion progression resource fixture count %d, want %d", got, marsExclusionProgressionFrameCount)
		}
	})
	if marsExclusionProgressionFixtureCache.err != nil {
		return nil, marsExclusionProgressionFixtureCache.err
	}
	fixtures := make([]ResourceFixture, len(marsExclusionProgressionFixtureCache.fixtures))
	for i, fixture := range marsExclusionProgressionFixtureCache.fixtures {
		fixtures[i] = cloneResourceFixture(fixture)
	}
	return fixtures, nil
}

func resolveRepoRelativePath(path string) (string, error) {
	if filepath.IsAbs(path) {
		return path, nil
	}
	if _, err := os.Stat(path); err == nil {
		return path, nil
	} else if !os.IsNotExist(err) {
		return "", err
	}
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		candidate := filepath.Join(dir, path)
		if _, err := os.Stat(candidate); err == nil {
			return candidate, nil
		} else if !os.IsNotExist(err) {
			return "", err
		}
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return candidate, os.ErrNotExist
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return path, os.ErrNotExist
		}
		dir = parent
	}
}

func projectCharacterInventoryFromFixture(fixture ResourceFixture, items []db.Item, selectedRefs []db.SelectedItemReference, sequence uint32) ([]byte, error) {
	if len(fixture.List.Parents) == 0 {
		return nil, fmt.Errorf("resource fixture %q has no parents", fixture.Name)
	}
	if fixture.Name == ResourceFixtureMoonUnlockedInventory ||
		fixture.Name == ResourceFixtureVenusMissionInventory ||
		fixture.Name == ResourceFixtureReefUnlockedInventory {
		return projectResourceFixtureListOnly(fixture, sequence)
	}
	list := fixture.List.Clone()
	parent := &list.Parents[0]
	parent.Type = 4
	parent.Key = defaultAccountParentKey
	parent.Sequence = sequence

	itemsByKey := make(map[uint64]db.Item, len(items))
	for _, item := range items {
		key, err := parseHexUint64(item.RuntimeKeyHex)
		if err != nil {
			return nil, fmt.Errorf("item %s runtime key: %w", item.ID, err)
		}
		itemsByKey[key] = item
	}
	selectedRefsByKey := make(map[uint64]db.SelectedItemReference, len(selectedRefs))
	for _, ref := range selectedRefs {
		key, err := parseHexUint64(ref.RuntimeKeyHex)
		if err != nil {
			return nil, fmt.Errorf("selected reference %s runtime key: %w", ref.RuntimeKeyHex, err)
		}
		selectedRefsByKey[key] = ref
	}

	fixtureKinds := make(map[uint64]uint16)
	var itemTemplate []byte
	var weaponItemTemplate []byte
	weaponTemplates := make(map[string][]byte)
	weaponKeys := make(map[uint64]string)
	for _, child := range parent.Children {
		if child.Token != selectedCharacterSummaryChildToken {
			continue
		}
		keys, present, err := selectedEquipmentPrefix(child.Body)
		if err != nil {
			return nil, fmt.Errorf("weapon template equipment: %w", err)
		}
		if present {
			for bucket, slot := range map[string]int{"primary": 6, "special": 7, "heavy": 8} {
				if keys[slot] != 0 {
					weaponKeys[keys[slot]] = bucket
				}
			}
		}
	}
	existing := make(map[uint64]bool)
	for i := range parent.Children {
		child := &parent.Children[i]
		if child.Token != runtimeItemChildToken {
			continue
		}
		if len(child.Body) >= itemRowBodyLen && itemTemplate == nil {
			itemTemplate = append([]byte(nil), child.Body...)
		}
		if bucket, ok := weaponKeys[child.Key]; ok && len(child.Body) >= itemRowBodyLen {
			weaponTemplates[bucket] = append([]byte(nil), child.Body...)
		}
		if len(child.Body) >= itemRowBodyLen && child.Key == 0x60000019d4579372 {
			// The first runtime row in the selected-character fixture is an
			// armor item. Weapon rows carry additional category-specific fields,
			// so use the captured Khvostov row when materializing DB-only weapons.
			weaponItemTemplate = append([]byte(nil), child.Body...)
		}
		if len(child.Body)*8 >= itemKindBitOffset+itemKindBitWidth {
			fixtureKinds[child.Key] = uint16(readMSBUintBits(child.Body, itemKindBitOffset, itemKindBitWidth))
		}
		if item, ok := itemsByKey[child.Key]; ok {
			rewriteRuntimeItemRowForDBItem(child.Body, child.Key, item)
			existing[child.Key] = true
		}
	}
	if fixture.Name == "guardian-inventory" && weaponItemTemplate == nil {
		if _, needed := itemsByKey[0x60000019d4579372]; needed {
			grant, ok, err := LoadNamedResourceFixture("guardian-grant-p4")
			if err != nil {
				return nil, err
			}
			if !ok {
				return nil, fmt.Errorf("intro weapon serializer unavailable")
			}
			for _, p := range grant.List.Parents {
				for _, child := range p.Children {
					if child.Token == runtimeItemChildToken && child.Key == 0x60000019d4579372 {
						weaponItemTemplate = append([]byte(nil), child.Body...)
					}
				}
			}
			if weaponItemTemplate == nil {
				return nil, fmt.Errorf("intro weapon row missing")
			}
		}
	}

	if itemTemplate == nil {
		itemTemplate = projectRuntimeItemRow(0, 0)
	}

	for i := range parent.Children {
		child := &parent.Children[i]
		if child.Token == runtimeItemChildToken {
			continue
		}
		for key, item := range itemsByKey {
			sourceKind, ok := fixtureKinds[key]
			if !ok || sourceKind == 0 || sourceKind == uint16(item.RawBAPKind) {
				continue
			}
			if ref, ok := selectedRefsByKey[key]; ok {
				rewriteResourceListSelectedReference(child.Body, key, sourceKind, uint16(item.RawBAPKind), ref)
			}
			rewriteResourceListItemReferences(child.Body, key, sourceKind, uint16(item.RawBAPKind))
		}
	}

	for key, item := range itemsByKey {
		if existing[key] {
			continue
		}
		template := itemTemplate
		if weapon := weaponTemplates[strings.ToLower(item.Bucket)]; len(weapon) != 0 {
			template = weapon
		} else if isWeaponDBItem(item) && weaponItemTemplate != nil {
			template = weaponItemTemplate
		}
		body := append([]byte(nil), template...)
		rewriteRuntimeItemRowForDBItem(body, key, item)
		parent.Children = append(parent.Children, ResourceChild{
			Token: runtimeItemChildToken,
			Key:   key,
			Body:  body,
		})
	}
	if child, ok, err := buildSelectedReferenceOverlayChild(selectedRefs); err != nil {
		return nil, err
	} else if ok {
		parent.Children = append(parent.Children, child)
	}
	if err := projectEquippedWeapons(parent, items); err != nil {
		return nil, err
	}
	return list.MarshalPayload()
}

func isWeaponDBItem(item db.Item) bool {
	switch strings.ToLower(item.Bucket) {
	case "primary", "special", "heavy":
		return true
	default:
		return false
	}
}

func projectResourceFixtureListOnly(fixture ResourceFixture, sequence uint32) ([]byte, error) {
	list := fixture.List.Clone()
	if len(list.Parents) == 0 {
		return nil, fmt.Errorf("resource fixture %q has no parents", fixture.Name)
	}
	for i := range list.Parents {
		list.Parents[i].Sequence = sequence
	}
	return list.MarshalPayload()
}

func projectCharacterResourceFixture(fixture ResourceFixture, character db.Character, items []db.Item, sequence uint32) ([]byte, error) {
	characterKey, err := parseHexUint64(character.RuntimeKeyHex)
	if err != nil {
		return nil, fmt.Errorf("character %s runtime key: %w", character.ID, err)
	}
	list := fixture.List.Clone()
	itemsByRawKind := make(map[uint16]db.Item, len(items))
	itemKeysByCaptured := make(map[uint64]uint64)
	for _, item := range items {
		key, err := parseHexUint64(item.RuntimeKeyHex)
		if err != nil {
			return nil, fmt.Errorf("item %s runtime key: %w", item.ID, err)
		}
		itemsByRawKind[uint16(item.RawBAPKind)] = item
		if capturedKey, ok := capturedItemKeyForRawKind(uint16(item.RawBAPKind)); ok {
			itemKeysByCaptured[capturedKey] = key
		}
	}

	for pi := range list.Parents {
		parent := &list.Parents[pi]
		parent.Key = replaceParentKey(parent.Key, characterKey)
		parent.Sequence = sequence
		for ci := range parent.Children {
			child := &parent.Children[ci]
			if child.Key == capturedCreateCharacterKey {
				child.Key = characterKey
			} else if replacement, ok := itemKeysByCaptured[child.Key]; ok {
				child.Key = replacement
			}
			replaceCharacterKeyBits(child.Body, capturedCreateCharacterKey, characterKey)
			for capturedKey, replacement := range itemKeysByCaptured {
				replaceAllU64(child.Body, capturedKey, replacement)
			}
			if child.Token != runtimeItemChildToken || len(child.Body)*8 < itemKindBitOffset+itemKindBitWidth {
				continue
			}
			rawKind := uint16(readMSBUintBits(child.Body, itemKindBitOffset, itemKindBitWidth))
			item, ok := itemsByRawKind[rawKind]
			if !ok {
				continue
			}
			itemKey, err := parseHexUint64(item.RuntimeKeyHex)
			if err != nil {
				return nil, fmt.Errorf("item %s runtime key: %w", item.ID, err)
			}
			child.Key = itemKey
			rewriteRuntimeItemRow(child.Body, itemKey, rawKind)
		}
	}
	return list.MarshalPayload()
}

func replaceParentKey(key uint64, characterKey uint64) uint64 {
	if key == capturedCreateCharacterKey {
		return characterKey
	}
	return key
}

func capturedItemKeyForRawKind(rawKind uint16) (uint64, bool) {
	switch rawKind {
	case 0x82c9:
		return 0x60000019d457b198, true
	case 0x82c8:
		return 0x60000019d457b199, true
	case 0x8188:
		return 0x60000019d457b193, true
	case 0x8182:
		return 0x60000019d457b194, true
	case 0x8184:
		return 0x60000019d457b195, true
	case 0x818a:
		return 0x60000019d457b196, true
	case 0x8186:
		return 0x60000019d457b197, true
	case 0x835e:
		return 0x60000019d457b19a, true
	case 0x833d:
		return 0x60000019d457b19b, true
	case 0x8d70:
		return 0x60000019d457b15c, true
	case 0x9176:
		return 0x60000019d457b15d, true
	case 0x975d:
		return 0x60000019d457b15e, true
	default:
		return 0, false
	}
}

func replaceAllU64(buf []byte, oldValue uint64, newValue uint64) int {
	if oldValue == newValue || len(buf) < 8 {
		return 0
	}
	var oldBytes [8]byte
	var newBytes [8]byte
	binary.BigEndian.PutUint64(oldBytes[:], oldValue)
	binary.BigEndian.PutUint64(newBytes[:], newValue)
	count := 0
	for offset := 0; ; {
		index := bytes.Index(buf[offset:], oldBytes[:])
		if index < 0 {
			return count
		}
		start := offset + index
		copy(buf[start:start+8], newBytes[:])
		count++
		offset = start + 8
		if offset >= len(buf) {
			return count
		}
	}
}

func projectRuntimeItemRow(runtimeKey uint64, rawKind uint16) []byte {
	body := make([]byte, itemRowBodyLen)
	rewriteRuntimeItemRow(body, runtimeKey, rawKind)
	return body
}

func rewriteRuntimeItemRow(body []byte, runtimeKey uint64, rawKind uint16) {
	writeMSBUintBits(body, 0, 1, 1)
	writeMSBUintBits(body, 1, 64, runtimeKey)
	writeMSBUintBits(body, itemKindBitOffset, itemKindBitWidth, uint64(rawKind))
}

func rewriteRuntimeItemRowForDBItem(body []byte, runtimeKey uint64, item db.Item) {
	rawKind := uint16(item.RawBAPKind)
	if bounty, ok := buildBountyRuntimeRow(runtimeKey, rawKind); ok && len(body) == len(bounty) {
		copy(body, bounty)
		return
	}
	rewriteRuntimeItemRow(body, runtimeKey, rawKind)
	if !isQuestDBItem(item) || len(body) < questRuntimeTailSelectorOffset+2 {
		return
	}
	if def, ok := KnownQuestKindByRawKind(rawKind); ok {
		binary.BigEndian.PutUint16(body[questRuntimeTailSelectorOffset:questRuntimeTailSelectorOffset+2], def.TailSelector)
	}
}

func isQuestDBItem(item db.Item) bool {
	if strings.EqualFold(item.Bucket, "quest") {
		return true
	}
	_, ok := KnownQuestKindByRawKind(uint16(item.RawBAPKind))
	return ok
}

func buildSelectedReferenceOverlayChild(selectedRefs []db.SelectedItemReference) (ResourceChild, bool, error) {
	if len(selectedRefs) == 0 {
		return ResourceChild{}, false, nil
	}
	entries := make([]SelectedReferenceEntry, 0, len(selectedRefs))
	count := uint32(0)
	for _, ref := range selectedRefs {
		key, err := parseHexUint64(ref.RuntimeKeyHex)
		if err != nil {
			return ResourceChild{}, false, fmt.Errorf("selected reference %s runtime key: %w", ref.RuntimeKeyHex, err)
		}
		if ref.SelectedCount > 0 && uint32(ref.SelectedCount) > count {
			count = uint32(ref.SelectedCount)
		}
		kind := uint16(ref.RawBAPKind)
		meta0, err := selectedReferenceMetaInt32(ref.Meta0)
		if err != nil {
			return ResourceChild{}, false, fmt.Errorf("selected reference slot %d meta0: %w", ref.Slot, err)
		}
		meta1, err := selectedReferenceMetaInt32(ref.Meta1)
		if err != nil {
			return ResourceChild{}, false, fmt.Errorf("selected reference slot %d meta1: %w", ref.Slot, err)
		}
		meta2, err := selectedReferenceMetaInt32(ref.Meta2)
		if err != nil {
			return ResourceChild{}, false, fmt.Errorf("selected reference slot %d meta2: %w", ref.Slot, err)
		}
		entries = append(entries, SelectedReferenceEntry{
			Slot: ref.Slot,
			Kind: &kind,
			Key:  &key,
			Meta: [3]*int32{meta0, meta1, meta2},
		})
	}
	body, err := BuildSelectedReferenceDeltaBody(count, entries)
	if err != nil {
		return ResourceChild{}, false, err
	}
	return ResourceChild{
		Token: selectedCharacterSummaryChildToken,
		Key:   selectedCharacterResourceKey,
		Body:  body,
	}, true, nil
}

func selectedReferenceMetaInt32(value *int) (*int32, error) {
	if value == nil {
		return nil, nil
	}
	if *value < -selectedReferenceCountBias || *value > selectedReferenceCountBias-1 {
		return nil, fmt.Errorf("value %d outside biased i32 range", *value)
	}
	out := int32(*value)
	return &out, nil
}

func rewriteResourceListItemReferences(body []byte, targetKey uint64, sourceKind uint16, overrideKind uint16) int {
	bitLen := len(body) * 8
	if bitLen < 64+itemReferenceKindBeforeKey {
		return 0
	}

	rewrites := 0
	for keyBit := 0; keyBit <= bitLen-64; keyBit++ {
		if readMSBUintBits(body, keyBit, 64) != targetKey {
			continue
		}
		kindBit := keyBit - itemReferenceKindBeforeKey
		if kindBit < 0 || kindBit+itemKindBitWidth > bitLen {
			continue
		}
		if current := readMSBUintBits(body, kindBit, itemKindBitWidth); current != uint64(sourceKind) {
			continue
		}
		writeMSBUintBits(body, kindBit, itemKindBitWidth, uint64(overrideKind))
		rewrites++
	}
	return rewrites
}

func rewriteResourceListSelectedReference(body []byte, targetKey uint64, sourceKind uint16, overrideKind uint16, ref db.SelectedItemReference) int {
	bitLen := len(body) * 8
	if bitLen < 64+itemReferenceKindBeforeKey+1 {
		return 0
	}

	rewrites := 0
	for keyBit := 0; keyBit <= bitLen-64; keyBit++ {
		if readMSBUintBits(body, keyBit, 64) != targetKey {
			continue
		}
		kindBit := keyBit - itemReferenceKindBeforeKey
		kindPresentBit := kindBit - 1
		keyPresentBit := keyBit - 1
		if kindPresentBit < 0 || keyPresentBit < 0 || kindBit+itemKindBitWidth > bitLen {
			continue
		}
		if readMSBUintBits(body, kindPresentBit, 1) != 1 || readMSBUintBits(body, keyPresentBit, 1) != 1 {
			continue
		}
		if current := readMSBUintBits(body, kindBit, itemKindBitWidth); current != uint64(sourceKind) {
			continue
		}
		writeMSBUintBits(body, kindBit, itemKindBitWidth, uint64(overrideKind))
		metaBit := keyBit + 64
		rewriteOptionalSelectedReferenceMeta(body, bitLen, &metaBit, ref.Meta0)
		rewriteOptionalSelectedReferenceMeta(body, bitLen, &metaBit, ref.Meta1)
		rewriteOptionalSelectedReferenceMeta(body, bitLen, &metaBit, ref.Meta2)
		rewrites++
	}
	return rewrites
}

func rewriteResourceListSelectedReferenceKeyKindMeta(body []byte, sourceKey uint64, targetKey uint64, sourceKind uint16, targetKind uint16, ref db.SelectedItemReference) int {
	bitLen := len(body) * 8
	if bitLen < 64+itemReferenceKindBeforeKey+1 {
		return 0
	}

	rewrites := 0
	for keyBit := 0; keyBit <= bitLen-64; keyBit++ {
		if readMSBUintBits(body, keyBit, 64) != sourceKey {
			continue
		}
		kindBit := keyBit - itemReferenceKindBeforeKey
		kindPresentBit := kindBit - 1
		keyPresentBit := keyBit - 1
		if kindPresentBit < 0 || keyPresentBit < 0 || kindBit+itemKindBitWidth > bitLen {
			continue
		}
		if readMSBUintBits(body, kindPresentBit, 1) != 1 || readMSBUintBits(body, keyPresentBit, 1) != 1 {
			continue
		}
		if current := readMSBUintBits(body, kindBit, itemKindBitWidth); current != uint64(sourceKind) {
			continue
		}
		writeMSBUintBits(body, kindBit, itemKindBitWidth, uint64(targetKind))
		writeMSBUintBits(body, keyBit, 64, targetKey)
		metaBit := keyBit + 64
		rewriteOptionalSelectedReferenceMeta(body, bitLen, &metaBit, ref.Meta0)
		rewriteOptionalSelectedReferenceMeta(body, bitLen, &metaBit, ref.Meta1)
		rewriteOptionalSelectedReferenceMeta(body, bitLen, &metaBit, ref.Meta2)
		rewrites++
	}
	return rewrites
}

func rewriteOptionalSelectedReferenceMeta(body []byte, bitLen int, bit *int, value *int) {
	if *bit >= bitLen {
		return
	}
	present := readMSBUintBits(body, *bit, 1)
	*bit++
	if present == 0 {
		return
	}
	if *bit+32 > bitLen {
		return
	}
	if value != nil {
		writeMSBUintBits(body, *bit, 32, uint64(uint32(int64(*value)+selectedReferenceCountBias)))
	}
	*bit += 32
}

func rewriteResourceListItemReferenceKeyAndKind(body []byte, sourceKey uint64, targetKey uint64, sourceKind uint16, targetKind uint16) int {
	bitLen := len(body) * 8
	if bitLen < 64+itemReferenceKindBeforeKey {
		return 0
	}

	rewrites := 0
	for keyBit := 0; keyBit <= bitLen-64; keyBit++ {
		if readMSBUintBits(body, keyBit, 64) != sourceKey {
			continue
		}
		kindBit := keyBit - itemReferenceKindBeforeKey
		if kindBit < 0 || kindBit+itemKindBitWidth > bitLen {
			continue
		}
		if current := readMSBUintBits(body, kindBit, itemKindBitWidth); current != uint64(sourceKind) {
			continue
		}
		writeMSBUintBits(body, kindBit, itemKindBitWidth, uint64(targetKind))
		writeMSBUintBits(body, keyBit, 64, targetKey)
		rewrites++
	}
	return rewrites
}

func writeMSBUintBits(buf []byte, bitOffset int, width int, value uint64) {
	for i := 0; i < width; i++ {
		shift := width - 1 - i
		bit := (value >> shift) & 1
		setMSBBit(buf, bitOffset+i, bit == 1)
	}
}

func setMSBBit(buf []byte, bitOffset int, value bool) {
	byteIndex := bitOffset / 8
	if byteIndex < 0 || byteIndex >= len(buf) {
		return
	}
	mask := byte(1 << uint(7-(bitOffset%8)))
	if value {
		buf[byteIndex] |= mask
		return
	}
	buf[byteIndex] &^= mask
}

func readMSBUintBits(buf []byte, bitOffset int, width int) uint64 {
	var out uint64
	for i := 0; i < width; i++ {
		byteIndex := (bitOffset + i) / 8
		if byteIndex < 0 || byteIndex >= len(buf) {
			return out
		}
		mask := byte(1 << uint(7-((bitOffset+i)%8)))
		out <<= 1
		if buf[byteIndex]&mask != 0 {
			out |= 1
		}
	}
	return out
}

func parseHexUint64(text string) (uint64, error) {
	if len(text) == 16 {
		return strconv.ParseUint(text, 16, 64)
	}
	if _, err := hex.DecodeString(text); err != nil {
		return 0, err
	}
	return strconv.ParseUint(text, 16, 64)
}
