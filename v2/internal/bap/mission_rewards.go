package bap

import "fmt"

// The results page embeds complete 80801732 item rows in type-34 entries
// selecting 808019a8. Publish the same item identities in pending selected
// membership first; normal gear delivery follows the post-results return.
type missionRewardItem struct {
	State    []byte
	Quantity uint32
	Kind     uint16
}

func buildMissionRewardRecord(items []missionRewardItem) ([]byte, int, error) {
	if len(items) > 4 {
		return nil, 0, fmt.Errorf("results reward capacity exceeded")
	}
	var w SchemaBitWriter
	w.WriteBit(false) // no reset
	w.WriteBit(true)  // authoritative state
	w.WriteBit(true)  // player array
	w.WriteUint(1, 5)
	w.WriteBit(false) // retain player identity
	w.WriteBit(false) // native flag
	w.WriteBit(false) // retain live statistics
	w.WriteBit(true)  // reward array
	w.WriteUint(uint64(len(items)), 3)
	for _, item := range items {
		// Full gear snapshots observed in June16 have 1238 meaningful bits.
		// Do not embed the two byte-padding bits in the nested schema.
		if len(item.State) != 155 || item.State[0]&0x80 == 0 || item.State[154]&3 != 0 || item.Quantity == 0 || item.Quantity > 0x7fffffff || item.Kind == 0 || readMSBUintBits(item.State, itemKindBitOffset, itemKindBitWidth) != uint64(item.Kind) {
			return nil, 0, fmt.Errorf("unsupported results item snapshot")
		}
		w.WriteBit(true)
		w.WriteUint(0x808019a8, 32)
		for bit := 0; bit < 1238; bit++ {
			w.WriteBit(readMSBUintBits(item.State, bit, 1) != 0)
		}
		w.WriteUint(uint64(item.Quantity)^0x80000000, 32)
		w.WriteUint(uint64(item.Kind), 16)
	}
	for i := 1; i < 6; i++ {
		w.WriteBit(false)
	}
	return w.Bytes(), w.BitLen(), nil
}
