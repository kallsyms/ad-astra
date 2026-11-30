package investment

import (
	_ "embed"
	"slices"
	"sync"
)

// AccountOfferEntryCount is the wire capacity of account808018c7 field14.1.
// The active package maps253 source entries. Raw0..3 are retained without
// claiming that this cached wire state alone authorizes a platform entitlement.
const AccountOfferEntryCount = 256

//go:embed demo_account_offers.json.gz
var demoAccountOffersGzip []byte

var loadDemoAccountOffers = sync.OnceValue(parseDemoAccountOffers)

func parseDemoAccountOffers() map[string][]uint8 {
	seeds := decodeEmbeddedGzipJSON[map[string]struct {
		Offers string `json:"offers_hex"`
	}](demoAccountOffersGzip)
	out := make(map[string][]uint8, len(seeds))
	for name := range seeds {
		offers := decodeDemoTwoBitState(seeds[name].Offers, AccountOfferEntryCount)
		out[name] = offers
	}
	return out
}

func DemoAccountOffers(intro bool) []uint8 {
	return slices.Clone(loadDemoAccountOffers()[demoProfileName(intro)])
}
