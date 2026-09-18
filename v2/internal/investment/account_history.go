package investment

import (
	_ "embed"
	"encoding/hex"
	"encoding/json"
)

// AccountHistoryEntryCount is the capacity of account808018c7 field10. Its
// source scope differs from selected-character2048-entry history. Preserve
// all raw two-bit values, including captured2; do not normalize them to bool.
const AccountHistoryEntryCount = 2560

//go:embed demo_account_history.json
var demoAccountHistoryJSON []byte

// DemoAccountHistory is explicit database seed data, never a runtime fallback.
func DemoAccountHistory(intro bool) []uint8 {
	var seeds map[string]struct {
		History string `json:"history_hex"`
	}
	if err := json.Unmarshal(demoAccountHistoryJSON, &seeds); err != nil {
		panic(err)
	}
	name := "tower-solo-gold"
	if intro {
		name = "guardian-intro"
	}
	history, err := hex.DecodeString(seeds[name].History)
	if err != nil || len(history) != AccountHistoryEntryCount {
		panic("invalid demo account history")
	}
	for _, v := range history {
		if v > 3 {
			panic("invalid demo account history value")
		}
	}
	return history
}
