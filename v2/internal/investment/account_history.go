package investment

import (
	_ "embed"
	"encoding/hex"
	"slices"
	"sync"
)

// AccountHistoryEntryCount is the capacity of account808018c7 field10. Its
// source scope differs from selected-character2048-entry history. Preserve
// all raw two-bit values, including captured2; do not normalize them to bool.
const AccountHistoryEntryCount = 2560

//go:embed demo_account_history.json.gz
var demoAccountHistoryGzip []byte

var loadDemoAccountHistory = sync.OnceValue(parseDemoAccountHistory)

func parseDemoAccountHistory() map[string][]uint8 {
	seeds := decodeEmbeddedGzipJSON[map[string]struct {
		History string `json:"history_hex"`
	}](demoAccountHistoryGzip)
	out := make(map[string][]uint8, len(seeds))
	for name := range seeds {
		history := decodeDemoTwoBitState(seeds[name].History, AccountHistoryEntryCount)
		out[name] = history
	}
	return out
}

// DemoAccountHistory is explicit database seed data, never a runtime fallback.
func DemoAccountHistory(intro bool) []uint8 {
	return slices.Clone(loadDemoAccountHistory()[demoProfileName(intro)])
}

func decodeDemoTwoBitState(raw string, count int) []uint8 {
	values, err := hex.DecodeString(raw)
	if err != nil || len(values) != count {
		panic("invalid demo two-bit state")
	}
	for _, value := range values {
		if value > 3 {
			panic("invalid demo two-bit state value")
		}
	}
	return values
}
