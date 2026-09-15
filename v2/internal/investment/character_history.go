package investment

// History values contain validity and value bits. A known false flag is 1;
// a known true flag is 3. Zero is uninitialized, not a completed objective.
const (
	HistoryEntryCount       = 2048
	HistoryUnknown    uint8 = 0
	HistoryFalse      uint8 = 1
	HistoryTrue       uint8 = 3
	// Source slot 673 is flag hash 2c39ab77 (native runtime ID 0b18) in the
	// active 8080189f table. Isolated RPCS3 trials show that enabling this flag
	// on a new character enables the initial restoration cinematic. Other
	// captured true flags are not necessary and must not be copied as history.
	HistoryInitialRestoration = 673
)

func NewCharacterHistory() []uint8 {
	history := make([]uint8, HistoryEntryCount)
	for i := range history {
		history[i] = HistoryFalse
	}
	history[HistoryInitialRestoration] = HistoryTrue
	return history
}
