package bap

import "fmt"

// selectedHistoryValuesFromInventory reads only stored/projected history.
// A nil slot list selects all present entries. An explicit list requires every
// requested entry from the same projection snapshot.
func selectedHistoryValuesFromInventory(payload []byte, slots []int) (map[int]uint64, error) {
	selected := map[int]bool{}
	for _, slot := range slots {
		if slot < 0 || slot >= 2048 || selected[slot] {
			return nil, fmt.Errorf("invalid/duplicate history slot%d", slot)
		}
		selected[slot] = true
	}
	list, err := ParseResourceListPayload(payload)
	if err != nil {
		return nil, err
	}
	values := map[int]uint64{}
	found := false
	for _, parent := range list.Parents {
		if parent.Type != ResourceParentInvestment {
			continue
		}
		for _, child := range parent.Children {
			if child.Token != selectedCharacterSummaryChildToken {
				continue
			}
			spans, err := selectedFieldSpans(child.Body)
			if err != nil {
				return nil, err
			}
			if !spans[11].Present {
				continue
			}
			if found {
				return nil, fmt.Errorf("ambiguous projected history")
			}
			found = true
			r := newBubbleReader(child.Body)
			r.Position = spans[11].Start
			if !r.bit() {
				return nil, fmt.Errorf("history presence mismatch")
			}
			for slot := 0; slot < 2048; slot++ {
				if r.bit() {
					value := r.u(2)
					if slots == nil || selected[slot] {
						values[slot] = value
					}
				}
			}
			if r.err != nil {
				return nil, r.err
			}
		}
	}
	if !found {
		return nil, fmt.Errorf("projected history unavailable")
	}
	for slot := range selected {
		if _, ok := values[slot]; !ok {
			return nil, fmt.Errorf("history slot%d unavailable", slot)
		}
	}
	return values, nil
}

// selectedHistoryDeltaFromInventory retains only stored/projected history.
// Fields6/7 and all other initialization state remain absent.
func selectedHistoryDeltaFromInventory(payload []byte, slots []int) ([]byte, error) {
	values, err := selectedHistoryValuesFromInventory(payload, slots)
	if err != nil {
		return nil, err
	}
	return buildSelectedHistoryDelta(values), nil
}

func buildSelectedHistoryDelta(values map[int]uint64) []byte {
	var w SchemaBitWriter
	for field := 0; field < 18; field++ {
		w.WriteBit(field == 11)
		if field == 11 {
			for slot := 0; slot < 2048; slot++ {
				value, ok := values[slot]
				w.WriteBit(ok)
				if ok {
					w.WriteUint(value, 2)
				}
			}
		}
	}
	return w.Bytes()
}
