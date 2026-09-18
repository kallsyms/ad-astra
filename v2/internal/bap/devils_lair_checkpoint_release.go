package bap

import "fmt"

// July27 9818 C20 + 9820 C19 -> 9823 S18: OR both masks. The
// incoming eight-bit source slot and outgoing three-bit authority kind are
// different fields. This direct checkpoint path does not use S17 / C1a.
// 80800d10 field0 is width3, bias1: raw2 decodes1. Its semantic enum name
// remains unresolved; retain only the captured Blast checkpoint policy.
const devilsCheckpointCapturedPurgeKind = 2

type devilsCheckpointRelease struct {
	SensorSlot     byte
	Mask           [entityMaskBytes]byte
	Seen20, Seen19 bool
}

func (p devilsCheckpointRelease) add(kind SelectedAccountKind, body []byte, sensorSlot byte) (devilsCheckpointRelease, error) {
	n := entityMaskBytes + 1
	if kind == 0x19 {
		n++
	} else if kind != 0x20 {
		return p, fmt.Errorf("unsupported checkpoint release kind")
	}
	if sensorSlot > 64 || len(body) != n || body[0] != sensorSlot || kind == 0x19 && body[len(body)-1] != 0x80 {
		return p, fmt.Errorf("invalid checkpoint release mask")
	}
	if (p.Seen19 || p.Seen20) && p.SensorSlot != sensorSlot {
		return p, fmt.Errorf("checkpoint release source changed")
	}
	p.SensorSlot = sensorSlot
	for i := range p.Mask {
		p.Mask[i] |= body[i+1]
	}
	p.Seen19 = p.Seen19 || kind == 0x19
	p.Seen20 = p.Seen20 || kind == 0x20
	return p, nil
}
func (p devilsCheckpointRelease) response(epoch byte) ([]byte, error) {
	if !p.Seen19 || !p.Seen20 {
		return nil, fmt.Errorf("checkpoint release incomplete")
	}
	var w SchemaBitWriter
	w.WriteUint(devilsCheckpointCapturedPurgeKind, 3)
	w.WriteUint(uint64(epoch), 8)
	for _, b := range p.Mask {
		w.WriteUint(uint64(b), 8)
	}
	return w.Bytes(), nil
}
