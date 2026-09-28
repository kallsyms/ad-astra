package bap

import (
	"fmt"
	"sort"
)

// EntityAuthorityMask is three4096-bit class masks. SourceGroup belongs to
// the request's ownership namespace; masks from different groups cannot merge.
// The optional C19 three-bit biased enum has no established policy meaning.
type EntityAuthorityMask struct {
	SourceGroup uint8
	Entities    [entityMaskBytes]byte
	UnknownKind *int8
}

func parseEntityAuthorityMask(body []byte, abandonment bool) (EntityAuthorityMask, error) {
	r := newBubbleReader(body)
	value := EntityAuthorityMask{SourceGroup: uint8(r.u(8))}
	for i := range value.Entities {
		value.Entities[i] = uint8(r.u(8))
	}
	if abandonment {
		value.UnknownKind = resourcePointer(int8(r.u(3)) - 1)
	}
	if !r.padding() {
		return value, fmt.Errorf("invalid entity authority mask")
	}
	return value, nil
}

// EntityAuthorityClaim is S17. The observed solo authority-kind is4, encoded
// with bias1 in three bits; 0xa0 was this enum plus padding, not an opaque tail.
type EntityAuthorityClaim struct {
	Epoch       uint8
	Entities    [entityMaskBytes]byte
	UnknownKind int8
}

func (c EntityAuthorityClaim) marshal() ([]byte, error) {
	if c.UnknownKind < -1 || c.UnknownKind > 6 {
		return nil, fmt.Errorf("entity authority claim enum")
	}
	var w SchemaBitWriter
	w.WriteUint(uint64(c.Epoch), 8)
	for _, v := range c.Entities {
		w.WriteUint(uint64(v), 8)
	}
	w.WriteUint(uint64(c.UnknownKind+1), 3)
	return w.Bytes(), nil
}

type EntityAuthorityPurge struct {
	UnknownKind uint8
	Entities    [entityMaskBytes]byte
}

func parseEntityAuthorityPurge(body []byte) (EntityAuthorityPurge, error) {
	r := newBubbleReader(body)
	p := EntityAuthorityPurge{UnknownKind: uint8(r.u(3))}
	for i := range p.Entities {
		p.Entities[i] = uint8(r.u(8))
	}
	if !r.padding() {
		return p, fmt.Errorf("invalid entity authority purge")
	}
	return p, nil
}
func (p EntityAuthorityPurge) acknowledgement(epoch uint8) []byte {
	var w SchemaBitWriter
	w.WriteUint(uint64(p.UnknownKind), 3)
	w.WriteUint(uint64(epoch), 8)
	for _, v := range p.Entities {
		w.WriteUint(uint64(v), 8)
	}
	return w.Bytes()
}

func (p *bubbleRelease) addEntityAuthorityMask(value EntityAuthorityMask) {
	if p.sourceMasks == nil {
		p.sourceMasks = make(map[byte]*[entityMaskBytes]byte)
	}
	mask := p.sourceMasks[value.SourceGroup]
	if mask == nil {
		mask = new([entityMaskBytes]byte)
		p.sourceMasks[value.SourceGroup] = mask
	}
	for i := range mask {
		mask[i] |= value.Entities[i]
		p.masks[i] |= value.Entities[i]
	}
}

func (p *bubbleRelease) entityAuthorityClaims(epoch byte) [][]byte {
	keys := make([]int, 0, len(p.sourceMasks))
	for key := range p.sourceMasks {
		keys = append(keys, int(key))
	}
	sort.Ints(keys)
	var bodies [][]byte
	for _, key := range keys {
		if *p.sourceMasks[byte(key)] == ([entityMaskBytes]byte{}) {
			continue
		}
		body, _ := (EntityAuthorityClaim{Epoch: epoch, Entities: *p.sourceMasks[byte(key)], UnknownKind: 4}).marshal()
		bodies = append(bodies, body)
	}
	return bodies
}
