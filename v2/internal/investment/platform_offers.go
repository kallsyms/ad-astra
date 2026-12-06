package investment

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"sync"
)

const OrbisPlatformOfferLimit = 64
const OrbisAccountOfferCapacity = 512
const OrbisAccountOfferOwnedWire uint8 = 3 // Native enum2 plus schema80800302 bias1.
const OrbisRiseOfIronOffer uint32 = 0xe010002e
const OrbisTakenKingOffer uint32 = 0xe010000c
const OrbisPrivateMultiplayerOffer uint32 = 0xe0000002

// The native CheckPlus result produces this key. It is a current session
// feature, never a durable commercial entitlement.
func OrbisSessionFeatureOffer(key uint32) bool { return key == OrbisPrivateMultiplayerOffer }

// OrbisPlatformOfferTarget joins a purchase's packed scope2 operand through
// installed account source slots. A descriptive key alone never names a slot.
type OrbisPlatformOfferTarget struct {
	PublicHash    string `json:"public_hash"`
	SourceSlot    int    `json:"source_slot"`
	RuntimeFlag   uint32 `json:"runtime_flag"`
	PackedOperand string `json:"packed_operand"`
}

type OrbisPlatformOfferDefinition struct {
	DefinitionIndex int                        `json:"definition_index"`
	PublicHash      string                     `json:"public_hash"`
	Symbol          string                     `json:"symbol"`
	OfferKey        string                     `json:"offer_key"`
	Targets         []OrbisPlatformOfferTarget `json:"account_offer_targets"`
}

//go:embed orbis56578_platform_offers.json
var orbisPlatformOfferSource []byte

var loadOrbisPlatformOffers = sync.OnceValue(func() map[uint32]OrbisPlatformOfferDefinition {
	var source struct {
		Version int    `json:"version"`
		Build   string `json:"build"`
		Cache   struct {
			Capacity    int   `json:"capacity"`
			Width       int   `json:"wire_width_bits"`
			Bias        int   `json:"wire_bias"`
			DecodedTrue int   `json:"decoded_true"`
			WireTrue    uint8 `json:"wire_true"`
		} `json:"account_cache"`
		Offers []OrbisPlatformOfferDefinition `json:"offers"`
	}
	if err := json.Unmarshal(orbisPlatformOfferSource, &source); err != nil {
		panic(err)
	}
	if source.Version != 1 || source.Build != "56578.17.04.12.1251.evil" ||
		source.Cache.Capacity != OrbisAccountOfferCapacity || source.Cache.Width != 2 || source.Cache.Bias != 1 ||
		source.Cache.DecodedTrue != 2 || source.Cache.WireTrue != OrbisAccountOfferOwnedWire || len(source.Offers) != 35 {
		panic("unqualified native platform offer source")
	}
	definitions := make(map[uint32]OrbisPlatformOfferDefinition, len(source.Offers))
	for _, definition := range source.Offers {
		key, err := strconv.ParseUint(definition.OfferKey, 16, 32)
		if err != nil || uint32(key)>>28 != 0xe || len(definition.Targets) == 0 || definitions[uint32(key)].Symbol != "" {
			panic("invalid native platform offer identity")
		}
		for _, target := range definition.Targets {
			operand, err := strconv.ParseUint(target.PackedOperand, 16, 32)
			if err != nil || operand>>16 != 2 || uint32(operand)&0xffff != target.RuntimeFlag ||
				target.SourceSlot < 0 || target.SourceSlot >= OrbisAccountOfferCapacity {
				panic("invalid native account offer source target")
			}
		}
		definitions[uint32(key)] = definition
	}
	return definitions
})

func OrbisPlatformOffer(key uint32) (OrbisPlatformOfferDefinition, bool) {
	definition, known := loadOrbisPlatformOffers()[key]
	definition.Targets = slices.Clone(definition.Targets)
	return definition, known
}

func OrbisPlatformOfferSlots(keys []uint32) (map[int]uint8, error) {
	slots := make(map[int]uint8)
	for _, key := range keys {
		if OrbisSessionFeatureOffer(key) {
			return nil, fmt.Errorf("session feature cannot be projected as a durable offer")
		}
		definition, known := OrbisPlatformOffer(key)
		if !known {
			return nil, fmt.Errorf("unsupported native platform offer")
		}
		for _, target := range definition.Targets {
			slots[target.SourceSlot] = OrbisAccountOfferOwnedWire
		}
	}
	return slots, nil
}
