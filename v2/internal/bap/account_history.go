package bap

import (
	"fmt"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

// Account808018c7 field10 is a distinct2560-entry source array. A full owned
// account snapshot initializes it; later sparse history deltas reproject stored
// truth instead of installing capture-time account progress.
func writeStoredAccountHistory(w *SchemaBitWriter, history []uint8) error {
	if len(history) != investment.AccountHistoryEntryCount {
		return fmt.Errorf("invalid account history length")
	}
	w.WriteBit(true)
	for _, value := range history {
		if value > 3 {
			return fmt.Errorf("invalid account history value")
		}
		w.WriteBit(true)
		w.WriteUint(uint64(value), 2)
	}
	return nil
}

func buildAccountHistoryDelta(history []uint8) ([]byte, error) {
	var w SchemaBitWriter
	for field := 0; field < 26; field++ {
		if field == 10 {
			if err := writeStoredAccountHistory(&w, history); err != nil {
				return nil, err
			}
		} else {
			w.WriteBit(false)
		}
	}
	return w.Bytes(), nil
}
