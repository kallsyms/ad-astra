package bap

import "fmt"

// July27 9818 C20 + 9820 C19 -> 9823 S18: OR both masks, encode the
// three-bit source kind and the live eight-bit release epoch. This operation
// does not use Guardian's S17 / subsequent C1a handshake.
type devilsCheckpointRelease struct {
	Source         byte
	Mask           [entityMaskBytes]byte
	Seen20, Seen19 bool
}

func (p devilsCheckpointRelease) add(kind SelectedAccountKind, body []byte, source byte) (devilsCheckpointRelease, error) {
	n := entityMaskBytes + 1
	if kind == 0x19 {
		n++
	} else if kind != 0x20 {
		return p, fmt.Errorf("unsupported checkpoint release kind")
	}
	if source > 7 || len(body) != n || body[0] != source || kind == 0x19 && body[len(body)-1] != 0x80 {
		return p, fmt.Errorf("invalid checkpoint release mask")
	}
	if (p.Seen19 || p.Seen20) && p.Source != source {
		return p, fmt.Errorf("checkpoint release source changed")
	}
	p.Source = source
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
	w.WriteUint(uint64(p.Source), 3)
	w.WriteUint(uint64(epoch), 8)
	for _, b := range p.Mask {
		w.WriteUint(uint64(b), 8)
	}
	return w.Bytes(), nil
}
