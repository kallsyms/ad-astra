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

	"github.com/kallsyms/d1-server/v2/internal/db"
)

const (
	characterInventoryFixtureEnv                       = "D1_V2_CHARACTER_INVENTORY_FIXTURE"
	defaultAccountParentKey                            = 0x4000000007bad13f
	runtimeItemChildToken                              = BAP7BTokenRuntimeItem
	accountSummaryChildToken                           = BAP7BTokenAccountContainer
	selectedCharacterSummaryChildToken                 = BAP7BTokenSelectedActivity
	itemRowBodyLen                                     = 155
	itemKindBitOffset                                  = 217
	itemKindBitWidth                                   = 16
	itemReferenceKindBeforeKey                         = 17
	DefaultCharacterInventoryFixtureName               = "tower-solo-gold-character-select-inventory"
	defaultCharacterInventoryFixtureSource             = "captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl"
	defaultCharacterInventoryFixtureFrame              = 152
	BootstrapResourceFixtureName                       = "tower-solo-gold-bootstrap-resource"
	bootstrapResourceFixtureSource                     = "captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl"
	bootstrapResourceFixtureFrame                      = 118
	ResourceFixtureTowerSolo02BEFirst                  = "tower-solo-gold-generated-0x02be-first-resource"
	ResourceFixtureTowerSoloAckGateOne                 = "tower-solo-gold-generated-ack-gate-resource-1"
	ResourceFixtureTowerSoloAckGateTwo                 = "tower-solo-gold-generated-ack-gate-resource-2"
	ResourceFixtureTowerSolo02BEDeferredOne            = "tower-solo-gold-generated-0x02be-deferred-resource-1"
	ResourceFixtureTowerSolo02BEDeferredTwo            = "tower-solo-gold-generated-0x02be-deferred-resource-2"
	ResourceFixtureTowerSolo0068Director               = "tower-solo-gold-generated-0x0068-director-resource"
	ResourceFixtureTowerSoloPostDirectorOne            = "tower-solo-gold-post-director-0x02be-resource-1"
	ResourceFixtureTowerSoloPostDirectorTwo            = "tower-solo-gold-post-director-0x02be-resource-2"
	ResourceFixtureTowerSoloActivityPrepOne            = "tower-solo-gold-activity-prep-resource-1"
	ResourceFixtureTowerSoloActivityPrepTwo            = "tower-solo-gold-activity-prep-resource-2"
	ResourceFixtureTowerSoloActivityPrepThree          = "tower-solo-gold-activity-prep-resource-3"
	ResourceFixtureTowerSoloActivityPrepFour           = "tower-solo-gold-activity-prep-resource-4"
	ResourceFixtureCosmodromeBootstrap                 = "cosmodrome-first-mission-bootstrap-resource"
	ResourceFixtureCosmodromeSelectCharacter           = "cosmodrome-first-mission-0x01f8-selected-character-resource"
	ResourceFixtureCosmodromePreDirector02BE           = "cosmodrome-first-mission-0x02be-pre-director-resource"
	ResourceFixtureCosmodrome0069                      = "cosmodrome-first-mission-0x0069-resource"
	ResourceFixtureCosmodrome0068                      = "cosmodrome-first-mission-0x0068-director-resource"
	ResourceFixtureCosmodromePostDirectorImmediate     = "cosmodrome-first-mission-post-director-0x02be-resource-immediate"
	ResourceFixtureCosmodromePostDirectorAckGateOne    = "cosmodrome-first-mission-post-director-ack-gate-resource-1"
	ResourceFixtureCosmodromePostDirectorAckGateTwo    = "cosmodrome-first-mission-post-director-ack-gate-resource-2"
	ResourceFixtureCosmodromePostDirectorSecondOne     = "cosmodrome-first-mission-post-director-0x02be-resource-2-1"
	ResourceFixtureCosmodromePostDirectorSecondTwo     = "cosmodrome-first-mission-post-director-0x02be-resource-2-2"
	ResourceFixtureCosmodromeActivityPrepOne           = "cosmodrome-first-mission-activity-prep-resource-1"
	ResourceFixtureCosmodromeActivityPrepTwo           = "cosmodrome-first-mission-activity-prep-resource-2"
	ResourceFixtureCosmodromeActivityPrepThree         = "cosmodrome-first-mission-activity-prep-resource-3"
	ResourceFixtureCosmodromeActivityPrepFour          = "cosmodrome-first-mission-activity-prep-resource-4"
	ResourceFixtureCosmodromeRouteCounter100000        = "cosmodrome-first-mission-b5df-route-counter-0x00100000"
	ResourceFixtureCosmodromePostHandoffOne            = "cosmodrome-first-mission-post-handoff-0x02be-resource-1"
	ResourceFixtureCosmodromePostHandoffTwo            = "cosmodrome-first-mission-post-handoff-0x02be-resource-2"
	ResourceFixtureCosmodromePostHandoffThree          = "cosmodrome-first-mission-post-handoff-0x02be-resource-3"
	ResourceFixtureCreateInitialLoadout                = "create-warlock-0x01f5-initial-loadout"
	ResourceFixtureCreate02BEFirst                     = "create-warlock-0x02be-first-resource"
	ResourceFixtureCreate0069                          = "create-warlock-0x0069-resource"
	ResourceFixtureCreate0068                          = "create-warlock-0x0068-resource"
	ResourceFixtureCreate02BESecond                    = "create-warlock-0x02be-second-resource"
	ResourceFixtureCreateAckGateOne                    = "create-warlock-ack-gate-resource-1"
	ResourceFixtureCreateAckGateTwo                    = "create-warlock-ack-gate-resource-2"
	ResourceFixtureMay29Level2Bootstrap                = "may29-level2-bootstrap-resource"
	ResourceFixtureMay29Level2SelectedInventory        = "may29-level2-selected-character-inventory"
	ResourceFixtureMay29Level2SecondSelectedInventory  = "may29-level2-second-selected-character-inventory"
	ResourceFixtureMay29Level2Second02BEFirst          = "may29-level2-second-0x02be-first-resource"
	ResourceFixtureMay29Level2SecondAckGateType0       = "may29-level2-second-ack-gate-type0-resource"
	ResourceFixtureMay29Level2SecondAckGateType2       = "may29-level2-second-ack-gate-type2-resource"
	ResourceFixtureMay29Level2Second02BEDeferredOne    = "may29-level2-second-0x02be-deferred-resource-1"
	ResourceFixtureMay29Level2Second02BEDeferredTwo    = "may29-level2-second-0x02be-deferred-resource-2"
	ResourceFixtureMay29Level2Second0068Director       = "may29-level2-second-0x0068-director-resource"
	ResourceFixtureMay29Level2Type0CharacterState      = "may29-level2-type0-character-state"
	ResourceFixtureMay29Level2Type2CharacterState      = "may29-level2-type2-character-state"
	ResourceFixtureMay29Light8Bootstrap                = "may29-light8-bootstrap-resource"
	ResourceFixtureMay29Light8SelectedInventory        = "may29-light8-selected-character-inventory"
	ResourceFixtureMay29Light8EB4BDelta103             = "may29-light8-eb4b-delta-0x103"
	ResourceFixtureMay29Light8Type2State4A             = "may29-light8-type2-state-0x4a"
	ResourceFixtureMay29Light8Type0State54             = "may29-light8-type0-state-0x54"
	ResourceFixtureMay29Light8Type2E2744B              = "may29-light8-type2-e274-0x4b"
	ResourceFixtureMay29Light8EB4BDelta104             = "may29-light8-eb4b-delta-0x104"
	ResourceFixtureMay29Light8EB4BDelta105             = "may29-light8-eb4b-delta-0x105"
	ResourceFixtureMay29Light8EB4BDelta106             = "may29-light8-eb4b-delta-0x106"
	ResourceFixtureMay29Light8Type0State55             = "may29-light8-type0-state-0x55"
	ResourceFixtureMay29Light8EB4BDelta107             = "may29-light8-eb4b-delta-0x107"
	ResourceFixtureMay29Light8Type0State56             = "may29-light8-type0-state-0x56"
	ResourceFixtureMay29Light8EB4BDelta108             = "may29-light8-eb4b-delta-0x108"
	ResourceFixtureMay29Light8Type0State57             = "may29-light8-type0-state-0x57"
	ResourceFixtureMay29Light8EB4BDelta109             = "may29-light8-eb4b-delta-0x109"
	ResourceFixtureMay29Light8Type0State58             = "may29-light8-type0-state-0x58"
	ResourceFixtureMay29Light8EB4BDelta10A             = "may29-light8-eb4b-delta-0x10a"
	ResourceFixtureJun09Bootstrap                      = "hardware-20260609-bootstrap-resource"
	ResourceFixtureJun09Type0CharacterState            = "hardware-20260609-type0-character-state"
	ResourceFixtureJun09Type2CharacterState            = "hardware-20260609-type2-character-state"
	ResourceFixtureJun04TowerPostmasterInventory       = "hardware-20260604-tower-postmaster-selected-character-inventory"
	ResourceFixtureJun04TowerPostmaster02BEFirst       = "hardware-20260604-tower-postmaster-0x02be-first-resource"
	ResourceFixtureJun04TowerPostmaster02BESecond      = "hardware-20260604-tower-postmaster-0x02be-second-resource"
	ResourceFixtureJun04TowerPostmasterAckGateOne      = "hardware-20260604-tower-postmaster-ack-gate-resource-1"
	ResourceFixtureJun04TowerPostmasterAckGateTwo      = "hardware-20260604-tower-postmaster-ack-gate-resource-2"
	ResourceFixtureJun04TowerPostmaster02BEDeferredOne = "hardware-20260604-tower-postmaster-0x02be-deferred-resource-1"
	ResourceFixtureJun04TowerPostmaster02BEDeferredTwo = "hardware-20260604-tower-postmaster-0x02be-deferred-resource-2"
	ResourceFixtureJun04TowerPostmaster0068Director    = "hardware-20260604-tower-postmaster-0x0068-director-resource"
	ResourceFixtureJun04TowerPostmasterPostDirector1   = "hardware-20260604-tower-postmaster-post-director-0x02be-resource-1"
	ResourceFixtureJun04TowerPostmasterPostDirector2   = "hardware-20260604-tower-postmaster-post-director-0x02be-resource-2"
	ResourceFixtureMoonUnlockedSelectedInventory       = "moon-unlocked-selected-character-inventory"
	ResourceFixtureMoonUnlocked02BEFirst               = "moon-unlocked-0x02be-first-resource"
	ResourceFixtureMoonUnlockedAckGateType2            = "moon-unlocked-ack-gate-type2-resource"
	ResourceFixtureMoonUnlockedAckGateType0            = "moon-unlocked-ack-gate-type0-resource"
	ResourceFixtureMoonUnlocked02BEDeferredOne         = "moon-unlocked-0x02be-deferred-resource-1"
	ResourceFixtureMoonUnlocked02BEDeferredTwo         = "moon-unlocked-0x02be-deferred-resource-2"
	ResourceFixtureMoonUnlocked0068Director            = "moon-unlocked-0x0068-director-resource"
	ResourceFixtureMoonUnlockTransition0068Type2       = "moon-unlock-transition-0x0068-type2-resource"
	ResourceFixtureMoonUnlockTransition0068Director    = "moon-unlock-transition-0x0068-director-resource"
	ResourceFixtureMoonUnlockTransition02BEType2       = "moon-unlock-transition-0x02be-type2-resource"
	ResourceFixtureMoonUnlockTransition02BE            = "moon-unlock-transition-0x02be-resource"
	fallbackCharacterInventoryFixtureName              = "hardware-20260609-character-select-inventory"
	fallbackCharacterInventoryFixtureSource            = "captures/ps3/traffic/20260609-154432/decrypted/decrypted_bap.jsonl"
	fallbackCharacterInventoryFixtureFrame             = 153
	createCharacterFixtureSource                       = "captures/ps3/traffic/20260528-235221/decrypted/decrypted_bap.jsonl"
	capturedCreateCharacterKey                         = 0x200000000ef38648
	may29Level2FixtureSource                           = "captures/ps3/traffic/20260529-001245/decrypted/decrypted_bap.jsonl"
	may29Light8FixtureSource                           = "captures/ps3/traffic/20260529-003132/decrypted/decrypted_bap.jsonl"
	jun04TowerPostmasterFixtureSource                  = "captures/ps3/traffic/20260604-192149/decrypted/decrypted_bap.jsonl"
	moonUnlockedFixtureSource                          = "captures/ps3/traffic/20260616-172247/decrypted/decrypted_bap.jsonl"
	moonUnlockTransitionFixtureSource                  = "captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl"
)

type ProjectionOptions struct {
	UseFixture  bool
	FixtureName string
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

var resourceFixtureDefs = map[string]resourceFixtureDef{
	BootstrapResourceFixtureName: {
		name:       BootstrapResourceFixtureName,
		sourcePath: bootstrapResourceFixtureSource,
		frameOrder: bootstrapResourceFixtureFrame,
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
	ResourceFixtureCosmodromeBootstrap: {
		name:       ResourceFixtureCosmodromeBootstrap,
		sourcePath: cosmodromeFirstMissionFixtureSource,
		frameOrder: 374,
	},
	ResourceFixtureCosmodromeSelectCharacter: {
		name:       ResourceFixtureCosmodromeSelectCharacter,
		sourcePath: cosmodromeFirstMissionFixtureSource,
		frameOrder: 403,
	},
	ResourceFixtureCosmodromePreDirector02BE: {
		name:       ResourceFixtureCosmodromePreDirector02BE,
		sourcePath: cosmodromeFirstMissionFixtureSource,
		frameOrder: 434,
	},
	ResourceFixtureCosmodrome0069: {
		name:       ResourceFixtureCosmodrome0069,
		sourcePath: cosmodromeFirstMissionFixtureSource,
		frameOrder: 441,
	},
	ResourceFixtureCosmodrome0068: {
		name:       ResourceFixtureCosmodrome0068,
		sourcePath: cosmodromeFirstMissionFixtureSource,
		frameOrder: 453,
	},
	ResourceFixtureCosmodromePostDirectorImmediate: {
		name:       ResourceFixtureCosmodromePostDirectorImmediate,
		sourcePath: cosmodromeFirstMissionFixtureSource,
		frameOrder: 460,
	},
	ResourceFixtureCosmodromePostDirectorAckGateOne: {
		name:       ResourceFixtureCosmodromePostDirectorAckGateOne,
		sourcePath: cosmodromeFirstMissionFixtureSource,
		frameOrder: 467,
	},
	ResourceFixtureCosmodromePostDirectorAckGateTwo: {
		name:       ResourceFixtureCosmodromePostDirectorAckGateTwo,
		sourcePath: cosmodromeFirstMissionFixtureSource,
		frameOrder: 468,
	},
	ResourceFixtureCosmodromePostDirectorSecondOne: {
		name:       ResourceFixtureCosmodromePostDirectorSecondOne,
		sourcePath: cosmodromeFirstMissionFixtureSource,
		frameOrder: 475,
	},
	ResourceFixtureCosmodromePostDirectorSecondTwo: {
		name:       ResourceFixtureCosmodromePostDirectorSecondTwo,
		sourcePath: cosmodromeFirstMissionFixtureSource,
		frameOrder: 476,
	},
	ResourceFixtureCosmodromeActivityPrepOne: {
		name:       ResourceFixtureCosmodromeActivityPrepOne,
		sourcePath: cosmodromeFirstMissionFixtureSource,
		frameOrder: 519,
	},
	ResourceFixtureCosmodromeActivityPrepTwo: {
		name:       ResourceFixtureCosmodromeActivityPrepTwo,
		sourcePath: cosmodromeFirstMissionFixtureSource,
		frameOrder: 520,
	},
	ResourceFixtureCosmodromeActivityPrepThree: {
		name:       ResourceFixtureCosmodromeActivityPrepThree,
		sourcePath: cosmodromeFirstMissionFixtureSource,
		frameOrder: 522,
	},
	ResourceFixtureCosmodromeActivityPrepFour: {
		name:       ResourceFixtureCosmodromeActivityPrepFour,
		sourcePath: cosmodromeFirstMissionFixtureSource,
		frameOrder: 523,
	},
	ResourceFixtureCosmodromeRouteCounter100000: {
		name:       ResourceFixtureCosmodromeRouteCounter100000,
		sourcePath: cosmodromeFirstMissionFixtureSource,
		frameOrder: 972,
	},
	ResourceFixtureCosmodromePostHandoffOne: {
		name:       ResourceFixtureCosmodromePostHandoffOne,
		sourcePath: cosmodromeFirstMissionFixtureSource,
		frameOrder: 532,
	},
	ResourceFixtureCosmodromePostHandoffTwo: {
		name:       ResourceFixtureCosmodromePostHandoffTwo,
		sourcePath: cosmodromeFirstMissionFixtureSource,
		frameOrder: 612,
	},
	ResourceFixtureCosmodromePostHandoffThree: {
		name:       ResourceFixtureCosmodromePostHandoffThree,
		sourcePath: cosmodromeFirstMissionFixtureSource,
		frameOrder: 613,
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
	ResourceFixtureMay29Level2Bootstrap: {
		name:       ResourceFixtureMay29Level2Bootstrap,
		sourcePath: may29Level2FixtureSource,
		frameOrder: 296,
	},
	ResourceFixtureMay29Level2SelectedInventory: {
		name:       ResourceFixtureMay29Level2SelectedInventory,
		sourcePath: may29Level2FixtureSource,
		frameOrder: 332,
	},
	ResourceFixtureMay29Level2SecondSelectedInventory: {
		name:       ResourceFixtureMay29Level2SecondSelectedInventory,
		sourcePath: may29Level2FixtureSource,
		frameOrder: 520,
	},
	ResourceFixtureMay29Level2Second02BEFirst: {
		name:       ResourceFixtureMay29Level2Second02BEFirst,
		sourcePath: may29Level2FixtureSource,
		frameOrder: 558,
	},
	ResourceFixtureMay29Level2SecondAckGateType0: {
		name:       ResourceFixtureMay29Level2SecondAckGateType0,
		sourcePath: may29Level2FixtureSource,
		frameOrder: 565,
	},
	ResourceFixtureMay29Level2SecondAckGateType2: {
		name:       ResourceFixtureMay29Level2SecondAckGateType2,
		sourcePath: may29Level2FixtureSource,
		frameOrder: 567,
	},
	ResourceFixtureMay29Level2Second02BEDeferredOne: {
		name:       ResourceFixtureMay29Level2Second02BEDeferredOne,
		sourcePath: may29Level2FixtureSource,
		frameOrder: 573,
	},
	ResourceFixtureMay29Level2Second02BEDeferredTwo: {
		name:       ResourceFixtureMay29Level2Second02BEDeferredTwo,
		sourcePath: may29Level2FixtureSource,
		frameOrder: 574,
	},
	ResourceFixtureMay29Level2Second0068Director: {
		name:       ResourceFixtureMay29Level2Second0068Director,
		sourcePath: may29Level2FixtureSource,
		frameOrder: 582,
	},
	ResourceFixtureMay29Level2Type0CharacterState: {
		name:       ResourceFixtureMay29Level2Type0CharacterState,
		sourcePath: may29Level2FixtureSource,
		frameOrder: 377,
	},
	ResourceFixtureMay29Level2Type2CharacterState: {
		name:       ResourceFixtureMay29Level2Type2CharacterState,
		sourcePath: may29Level2FixtureSource,
		frameOrder: 379,
	},
	ResourceFixtureMay29Light8Bootstrap: {
		name:       ResourceFixtureMay29Light8Bootstrap,
		sourcePath: may29Light8FixtureSource,
		frameOrder: 262,
	},
	ResourceFixtureMay29Light8SelectedInventory: {
		name:       ResourceFixtureMay29Light8SelectedInventory,
		sourcePath: may29Light8FixtureSource,
		frameOrder: 291,
	},
	ResourceFixtureMay29Light8EB4BDelta103: {
		name:       ResourceFixtureMay29Light8EB4BDelta103,
		sourcePath: may29Light8FixtureSource,
		frameOrder: 323,
	},
	ResourceFixtureMay29Light8Type2State4A: {
		name:       ResourceFixtureMay29Light8Type2State4A,
		sourcePath: may29Light8FixtureSource,
		frameOrder: 335,
	},
	ResourceFixtureMay29Light8Type0State54: {
		name:       ResourceFixtureMay29Light8Type0State54,
		sourcePath: may29Light8FixtureSource,
		frameOrder: 336,
	},
	ResourceFixtureMay29Light8Type2E2744B: {
		name:       ResourceFixtureMay29Light8Type2E2744B,
		sourcePath: may29Light8FixtureSource,
		frameOrder: 343,
	},
	ResourceFixtureMay29Light8EB4BDelta104: {
		name:       ResourceFixtureMay29Light8EB4BDelta104,
		sourcePath: may29Light8FixtureSource,
		frameOrder: 344,
	},
	ResourceFixtureMay29Light8EB4BDelta105: {
		name:       ResourceFixtureMay29Light8EB4BDelta105,
		sourcePath: may29Light8FixtureSource,
		frameOrder: 351,
	},
	ResourceFixtureMay29Light8EB4BDelta106: {
		name:       ResourceFixtureMay29Light8EB4BDelta106,
		sourcePath: may29Light8FixtureSource,
		frameOrder: 377,
	},
	ResourceFixtureMay29Light8Type0State55: {
		name:       ResourceFixtureMay29Light8Type0State55,
		sourcePath: may29Light8FixtureSource,
		frameOrder: 403,
	},
	ResourceFixtureMay29Light8EB4BDelta107: {
		name:       ResourceFixtureMay29Light8EB4BDelta107,
		sourcePath: may29Light8FixtureSource,
		frameOrder: 404,
	},
	ResourceFixtureMay29Light8Type0State56: {
		name:       ResourceFixtureMay29Light8Type0State56,
		sourcePath: may29Light8FixtureSource,
		frameOrder: 415,
	},
	ResourceFixtureMay29Light8EB4BDelta108: {
		name:       ResourceFixtureMay29Light8EB4BDelta108,
		sourcePath: may29Light8FixtureSource,
		frameOrder: 416,
	},
	ResourceFixtureMay29Light8Type0State57: {
		name:       ResourceFixtureMay29Light8Type0State57,
		sourcePath: may29Light8FixtureSource,
		frameOrder: 441,
	},
	ResourceFixtureMay29Light8EB4BDelta109: {
		name:       ResourceFixtureMay29Light8EB4BDelta109,
		sourcePath: may29Light8FixtureSource,
		frameOrder: 442,
	},
	ResourceFixtureMay29Light8Type0State58: {
		name:       ResourceFixtureMay29Light8Type0State58,
		sourcePath: may29Light8FixtureSource,
		frameOrder: 453,
	},
	ResourceFixtureMay29Light8EB4BDelta10A: {
		name:       ResourceFixtureMay29Light8EB4BDelta10A,
		sourcePath: may29Light8FixtureSource,
		frameOrder: 454,
	},
	ResourceFixtureJun09Bootstrap: {
		name:       ResourceFixtureJun09Bootstrap,
		sourcePath: fallbackCharacterInventoryFixtureSource,
		frameOrder: 124,
	},
	ResourceFixtureJun09Type0CharacterState: {
		name:       ResourceFixtureJun09Type0CharacterState,
		sourcePath: fallbackCharacterInventoryFixtureSource,
		frameOrder: 204,
	},
	ResourceFixtureJun09Type2CharacterState: {
		name:       ResourceFixtureJun09Type2CharacterState,
		sourcePath: fallbackCharacterInventoryFixtureSource,
		frameOrder: 207,
	},
	ResourceFixtureJun04TowerPostmasterInventory: {
		name:       ResourceFixtureJun04TowerPostmasterInventory,
		sourcePath: jun04TowerPostmasterFixtureSource,
		frameOrder: 450,
	},
	ResourceFixtureJun04TowerPostmaster02BEFirst: {
		name:       ResourceFixtureJun04TowerPostmaster02BEFirst,
		sourcePath: jun04TowerPostmasterFixtureSource,
		frameOrder: 481,
	},
	ResourceFixtureJun04TowerPostmaster02BESecond: {
		name:       ResourceFixtureJun04TowerPostmaster02BESecond,
		sourcePath: jun04TowerPostmasterFixtureSource,
		frameOrder: 494,
	},
	ResourceFixtureJun04TowerPostmasterAckGateOne: {
		name:       ResourceFixtureJun04TowerPostmasterAckGateOne,
		sourcePath: jun04TowerPostmasterFixtureSource,
		frameOrder: 501,
	},
	ResourceFixtureJun04TowerPostmasterAckGateTwo: {
		name:       ResourceFixtureJun04TowerPostmasterAckGateTwo,
		sourcePath: jun04TowerPostmasterFixtureSource,
		frameOrder: 503,
	},
	ResourceFixtureJun04TowerPostmaster02BEDeferredOne: {
		name:       ResourceFixtureJun04TowerPostmaster02BEDeferredOne,
		sourcePath: jun04TowerPostmasterFixtureSource,
		frameOrder: 509,
	},
	ResourceFixtureJun04TowerPostmaster02BEDeferredTwo: {
		name:       ResourceFixtureJun04TowerPostmaster02BEDeferredTwo,
		sourcePath: jun04TowerPostmasterFixtureSource,
		frameOrder: 510,
	},
	ResourceFixtureJun04TowerPostmaster0068Director: {
		name:       ResourceFixtureJun04TowerPostmaster0068Director,
		sourcePath: jun04TowerPostmasterFixtureSource,
		frameOrder: 517,
	},
	ResourceFixtureJun04TowerPostmasterPostDirector1: {
		name:       ResourceFixtureJun04TowerPostmasterPostDirector1,
		sourcePath: jun04TowerPostmasterFixtureSource,
		frameOrder: 540,
	},
	ResourceFixtureJun04TowerPostmasterPostDirector2: {
		name:       ResourceFixtureJun04TowerPostmasterPostDirector2,
		sourcePath: jun04TowerPostmasterFixtureSource,
		frameOrder: 541,
	},
	ResourceFixtureMoonUnlockedSelectedInventory: {
		name:       ResourceFixtureMoonUnlockedSelectedInventory,
		sourcePath: moonUnlockedFixtureSource,
		frameOrder: 153,
	},
	ResourceFixtureMoonUnlocked02BEFirst: {
		name:       ResourceFixtureMoonUnlocked02BEFirst,
		sourcePath: moonUnlockedFixtureSource,
		frameOrder: 188,
	},
	ResourceFixtureMoonUnlockedAckGateType2: {
		name:       ResourceFixtureMoonUnlockedAckGateType2,
		sourcePath: moonUnlockedFixtureSource,
		frameOrder: 202,
	},
	ResourceFixtureMoonUnlockedAckGateType0: {
		name:       ResourceFixtureMoonUnlockedAckGateType0,
		sourcePath: moonUnlockedFixtureSource,
		frameOrder: 203,
	},
	ResourceFixtureMoonUnlocked02BEDeferredOne: {
		name:       ResourceFixtureMoonUnlocked02BEDeferredOne,
		sourcePath: moonUnlockedFixtureSource,
		frameOrder: 210,
	},
	ResourceFixtureMoonUnlocked02BEDeferredTwo: {
		name:       ResourceFixtureMoonUnlocked02BEDeferredTwo,
		sourcePath: moonUnlockedFixtureSource,
		frameOrder: 211,
	},
	ResourceFixtureMoonUnlocked0068Director: {
		name:       ResourceFixtureMoonUnlocked0068Director,
		sourcePath: moonUnlockedFixtureSource,
		frameOrder: 217,
	},
	ResourceFixtureMoonUnlockTransition0068Type2: {
		name:       ResourceFixtureMoonUnlockTransition0068Type2,
		sourcePath: moonUnlockTransitionFixtureSource,
		frameOrder: 61679,
	},
	ResourceFixtureMoonUnlockTransition0068Director: {
		name:       ResourceFixtureMoonUnlockTransition0068Director,
		sourcePath: moonUnlockTransitionFixtureSource,
		frameOrder: 61680,
	},
	ResourceFixtureMoonUnlockTransition02BEType2: {
		name:       ResourceFixtureMoonUnlockTransition02BEType2,
		sourcePath: moonUnlockTransitionFixtureSource,
		frameOrder: 61687,
	},
	ResourceFixtureMoonUnlockTransition02BE: {
		name:       ResourceFixtureMoonUnlockTransition02BE,
		sourcePath: moonUnlockTransitionFixtureSource,
		frameOrder: 61688,
	},
}

func ProjectCharacterInventory(ctx context.Context, store *db.Store, characterID string, sequence uint32) ([]byte, error) {
	fixtureName := strings.TrimSpace(os.Getenv(characterInventoryFixtureEnv))
	if fixtureName == "" {
		fixtureName = DefaultCharacterInventoryFixtureName
	}
	return ProjectCharacterInventoryWithOptions(ctx, store, characterID, sequence, ProjectionOptions{
		UseFixture:  true,
		FixtureName: fixtureName,
	})
}

func ProjectCharacterInventoryWithOptions(ctx context.Context, store *db.Store, characterID string, sequence uint32, opts ProjectionOptions) ([]byte, error) {
	if store == nil {
		return nil, fmt.Errorf("nil DB store")
	}
	items, err := store.ItemsForCharacter(ctx, characterID)
	if err != nil {
		return nil, err
	}
	if opts.UseFixture {
		name := opts.FixtureName
		if name == "" {
			name = DefaultCharacterInventoryFixtureName
		}
		if fixture, ok, err := LoadNamedResourceFixture(name); err != nil {
			return nil, err
		} else if ok {
			payload, err := projectCharacterInventoryFromFixture(fixture, items, sequence)
			if err != nil {
				return nil, err
			}
			return payload, nil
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
	return ResourceList{Parents: []ResourceParent{parent}}.MarshalPayload()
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

func projectCharacterInventoryFromFixture(fixture ResourceFixture, items []db.Item, sequence uint32) ([]byte, error) {
	if len(fixture.List.Parents) == 0 {
		return nil, fmt.Errorf("resource fixture %q has no parents", fixture.Name)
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

	fixtureKinds := make(map[uint64]uint16)
	var itemTemplate []byte
	existing := make(map[uint64]bool)
	for i := range parent.Children {
		child := &parent.Children[i]
		if child.Token != runtimeItemChildToken {
			continue
		}
		if len(child.Body) >= itemRowBodyLen && itemTemplate == nil {
			itemTemplate = append([]byte(nil), child.Body...)
		}
		if len(child.Body)*8 >= itemKindBitOffset+itemKindBitWidth {
			fixtureKinds[child.Key] = uint16(readMSBUintBits(child.Body, itemKindBitOffset, itemKindBitWidth))
		}
		if item, ok := itemsByKey[child.Key]; ok {
			rewriteRuntimeItemRow(child.Body, child.Key, uint16(item.RawBAPKind))
			existing[child.Key] = true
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
			rewriteResourceListItemReferences(child.Body, key, sourceKind, uint16(item.RawBAPKind))
		}
	}

	for key, item := range itemsByKey {
		if existing[key] {
			continue
		}
		body := append([]byte(nil), itemTemplate...)
		rewriteRuntimeItemRow(body, key, uint16(item.RawBAPKind))
		parent.Children = append(parent.Children, ResourceChild{
			Token: runtimeItemChildToken,
			Key:   key,
			Body:  body,
		})
	}
	if err := applyConfiguredResourceMutations(fixture.Name, &list); err != nil {
		return nil, err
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
			replaceAllU64(child.Body, capturedCreateCharacterKey, characterKey)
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
	if err := applyConfiguredResourceMutations(fixture.Name, &list); err != nil {
		return nil, err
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
