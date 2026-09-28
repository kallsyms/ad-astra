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
	board := ActivityScoreboard{Players: resourcePointer([]ActivityScoreboardPlayer{{Rewards: &items}})}
	record, err := board.marshal(false)
	return record.Data, record.Bits, err
}

func writeMissionRewardItems(w *SchemaBitWriter, items []missionRewardItem) error {
	if len(items) > 4 {
		return fmt.Errorf("results reward capacity exceeded")
	}
	w.WriteUint(uint64(len(items)), 3)
	for _, item := range items {
		// Full gear snapshots observed in June16 have 1238 meaningful bits.
		// Do not embed the two byte-padding bits in the nested schema.
		if err := validateMissionRewardItem(item); err != nil {
			return err
		}
		w.WriteBit(true)
		w.WriteUint(0x808019a8, 32)
		for bit := 0; bit < 1238; bit++ {
			w.WriteBit(readMSBUintBits(item.State, bit, 1) != 0)
		}
		w.WriteUint(uint64(item.Quantity)^0x80000000, 32)
		w.WriteUint(uint64(item.Kind), 16)
	}
	return nil
}

func validateMissionRewardItem(item missionRewardItem) error {
	if len(item.State) != 155 || item.State[0]&0x80 == 0 || item.State[154]&3 != 0 || item.Quantity == 0 || item.Quantity > 0x7fffffff || item.Kind == 0 || readMSBUintBits(item.State, itemKindBitOffset, itemKindBitWidth) != uint64(item.Kind) {
		return fmt.Errorf("unsupported results item snapshot")
	}
	return nil
}

func readMissionRewardItems(r *bubbleReader) ([]missionRewardItem, error) {
	count := int(r.u(3))
	if count > 4 {
		return nil, fmt.Errorf("results reward capacity exceeded")
	}
	items := make([]missionRewardItem, count)
	for i := range items {
		if !r.bit() || r.u(32) != 0x808019a8 {
			return nil, fmt.Errorf("unsupported results reward schema")
		}
		item := missionRewardItem{
			State:    readOpaqueBits(r, 1238),
			Quantity: uint32(r.u(32)) ^ 0x80000000,
			Kind:     uint16(r.u(16)),
		}
		if r.err != nil {
			return nil, r.err
		}
		if err := validateMissionRewardItem(item); err != nil {
			return nil, err
		}
		items[i] = item
	}
	return items, r.err
}
