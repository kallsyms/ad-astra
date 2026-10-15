package bap

import (
	"fmt"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func writeStoredAccountOffers(w *SchemaBitWriter, offers []uint8) error {
	if len(offers) != investment.AccountOfferEntryCount {
		return fmt.Errorf("invalid account offer length")
	}
	w.WriteBit(true)  // account field14
	w.WriteBit(false) // optional timestamp; no captured or invented refresh time
	// field14.1 has no outer presence bit; each of its256 elements does.
	for _, value := range offers {
		if value > 3 {
			return fmt.Errorf("invalid account offer value")
		}
		w.WriteBit(true)
		w.WriteUint(uint64(value), 2)
	}
	return nil
}

func buildAccountOffersDelta(offers []uint8) ([]byte, error) {
	var w SchemaBitWriter
	for field := 0; field < 26; field++ {
		if field == 14 {
			if err := writeStoredAccountOffers(&w, offers); err != nil {
				return nil, err
			}
		} else {
			w.WriteBit(false)
		}
	}
	return w.Bytes(), nil
}
