package investment

import (
	_ "embed"
	"encoding/hex"
	"encoding/json"
)

// AccountOfferEntryCount is the wire capacity of account808018c7 field14.1.
// The active package maps253 source entries. Raw0..3 are retained without
// claiming that this cached wire state alone authorizes a platform entitlement.
const AccountOfferEntryCount = 256

//go:embed demo_account_offers.json
var demoAccountOffersJSON []byte

func DemoAccountOffers(intro bool) []uint8 {
	var seeds map[string]struct {
		Offers string `json:"offers_hex"`
	}
	if err := json.Unmarshal(demoAccountOffersJSON, &seeds); err != nil {
		panic(err)
	}
	name := "tower-solo-gold"
	if intro {
		name = "guardian-intro"
	}
	offers, err := hex.DecodeString(seeds[name].Offers)
	if err != nil || len(offers) != AccountOfferEntryCount {
		panic("invalid demo account offers")
	}
	for _, v := range offers {
		if v > 3 {
			panic("invalid demo account offer value")
		}
	}
	return offers
}
