package bap

import "fmt"

// July27 9818 C20 + 9820 C19 -> 9823 S18: OR owned-source masks
// received before readiness. Native0091f914 emits C20 independently of
// optional per-map C19 abandonment. Will300 instead abandons another slot.
// Its validated C20 can use the same direct S18 reload publication; reset
// and transition readiness still gate that publication in sceneCheckpoint.
// Native0092bdd0/008e6c84 process the purge epoch/mask without a C19 dependency.
// See captures/ps3/analysis/20261009-checkpoint-release/.
//
// The incoming eight-bit source slot and outgoing three-bit authority kind are
// different fields. This direct checkpoint path does not use S17 / C1a.
// 80800d10 field0 is width3, bias1: raw2 decodes1. Its semantic enum name
// remains unresolved; retain only the captured Blast checkpoint policy.
const checkpointPurgeKind = 2

type checkpointRelease struct {
	SensorSlot     byte
	Mask           [entityMaskBytes]byte
	Seen20, Seen19 bool
}

func (p checkpointRelease) add(kind SelectedAccountKind, body []byte, sensorSlot byte) (checkpointRelease, error) {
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

// Only the pre-reset simulator owes authored-source abdication (C20).
// Other views can independently abandon held actors (C19), or have no eligible
// abandonment to send. This does not infer how many native actors they hold.
func (p checkpointRelease) ready(authoredAbdication bool) bool {
	return !authoredAbdication || p.Seen20
}

func (p checkpointRelease) response(epoch byte) ([]byte, error) {
	return p.responseForRole(epoch, true)
}

func (p checkpointRelease) responseForRole(epoch byte, authoredAbdication bool) ([]byte, error) {
	if !p.ready(authoredAbdication) {
		return nil, fmt.Errorf("checkpoint release incomplete")
	}
	var w SchemaBitWriter
	w.WriteUint(checkpointPurgeKind, 3)
	w.WriteUint(uint64(epoch), 8)
	for _, b := range p.Mask {
		w.WriteUint(uint64(b), 8)
	}
	return w.Bytes(), nil
}
