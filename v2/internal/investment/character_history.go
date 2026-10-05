package investment

import (
	"encoding/json"
	"fmt"
)

// History values contain validity and value bits. A known false flag is 1;
// a known true flag is 3. Zero is uninitialized, not a completed objective.
const (
	HistoryEntryCount       = 2048
	HistoryUnknown    uint8 = 0
	HistoryFalse      uint8 = 1
	HistoryTrue       uint8 = 3
	// Legacy probes included the following entry's presence bit, normally one.
	// These are compatibility values for progression_json.unlock_flags, not
	// native history values and not a third bit of the flag being overridden.
	LegacyHistoryFalse = HistoryFalse<<1 | 1
	LegacyHistoryTrue  = HistoryTrue<<1 | 1
	// Source slot 673 is flag hash 2c39ab77 (native runtime ID 0b18) in the
	// active 8080189f table. Isolated RPCS3 trials show that enabling this flag
	// on a new character enables the initial restoration cinematic. Other
	// captured true flags are not necessary and must not be copied as history.
	HistoryInitialRestoration = 673
)

// NativeHistoryFromLegacyProbe decodes a validated three-bit compatibility
// value. All eight raw values remain distinct in storage; the adjacent presence
// bit is irrelevant when projecting this entry through the structural codec.
func NativeHistoryFromLegacyProbe(value uint8) uint8 {
	return value >> 1
}

func NewCharacterHistory() []uint8 {
	history := make([]uint8, HistoryEntryCount)
	for i := range history {
		history[i] = HistoryFalse
	}
	history[HistoryInitialRestoration] = HistoryTrue
	return history
}

// StoredCharacterHistory composes persisted native values with explicit legacy
// overrides. Live projection and transactional discovery checks use the same
// precedence, including imported characters whose history has no receipt.
func StoredCharacterHistory(progressionJSON string) ([]uint8, error) {
	var profile struct {
		History []uint8 `json:"native_history"`
	}
	if err := json.Unmarshal([]byte(progressionJSON), &profile); err != nil {
		return nil, err
	}
	history := make([]uint8, HistoryEntryCount)
	copy(history, profile.History)
	flags, err := CharacterUnlockFlags(progressionJSON)
	if err != nil {
		return nil, err
	}
	for slot, value := range flags {
		if slot < 0 || slot >= len(history) {
			return nil, fmt.Errorf("invalid history slot")
		}
		history[slot] = NativeHistoryFromLegacyProbe(value)
	}
	return history, nil
}
