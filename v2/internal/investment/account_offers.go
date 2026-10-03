package investment

import (
	_ "embed"
	"encoding/json"
	"slices"
)

// AccountOfferEntryCount is the wire capacity of account808018c7 field14.1.
// The active package maps253 source entries. Raw0..3 are retained without
// claiming that this cached wire state alone authorizes a platform entitlement.
const AccountOfferEntryCount = 256

//go:embed demo_account_offers.json
var demoAccountOffersJSON []byte

var demoAccountOffers = parseDemoAccountOffers()

func parseDemoAccountOffers() map[string][]uint8 {
	var seeds map[string]struct {
		Offers string `json:"offers_hex"`
	}
	if err := json.Unmarshal(demoAccountOffersJSON, &seeds); err != nil {
		panic(err)
	}
	out := make(map[string][]uint8, len(seeds))
	for name := range seeds {
		offers := decodeDemoTwoBitState(seeds[name].Offers, AccountOfferEntryCount)
		out[name] = offers
	}
	return out
}

func DemoAccountOffers(intro bool) []uint8 {
	return slices.Clone(demoAccountOffers[demoProfileName(intro)])
}
