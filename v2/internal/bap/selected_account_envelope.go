package bap

import (
	"encoding/binary"
	"fmt"
)

// SelectedAccountEnvelope is C08's wire layout. The word at +17 precedes the
// schema body; it is not a trailing word. Its complete native meaning remains
// unresolved. All lengths refer to Body alone. C09 has a different 17-byte
// response header and does not contain this word.
type SelectedAccountEnvelope struct {
	nativeSense   *orbisSenseMetadata // Decoder-only source fields; never serialized.
	ServiceToken  [8]byte
	Variant       byte
	Kind          SelectedAccountKind
	UnknownHeader uint32
	Body          []byte
}

func ParseSelectedAccountEnvelope(payload []byte) (SelectedAccountEnvelope, error) {
	if len(payload) < 21 {
		return SelectedAccountEnvelope{}, fmt.Errorf("selected-account request too short: %d", len(payload))
	}
	size := uint64(binary.BigEndian.Uint32(payload[13:17]))
	if uint64(len(payload))-21 != size {
		return SelectedAccountEnvelope{}, fmt.Errorf("selected-account request length %d, declared body %d", len(payload), size)
	}
	var out SelectedAccountEnvelope
	copy(out.ServiceToken[:], payload[:8])
	out.Variant = payload[8]
	out.Kind = SelectedAccountKind(binary.BigEndian.Uint32(payload[9:13]))
	out.UnknownHeader = binary.BigEndian.Uint32(payload[17:21])
	out.Body = append([]byte(nil), payload[21:]...)
	return out, nil
}

func (r SelectedAccountEnvelope) Marshal() []byte {
	p := make([]byte, 21+len(r.Body))
	copy(p[:8], r.ServiceToken[:])
	p[8] = r.Variant
	if p[8] == 0 {
		p[8] = DefaultSelectedAccountVariant
	}
	binary.BigEndian.PutUint32(p[9:13], uint32(r.Kind))
	binary.BigEndian.PutUint32(p[13:17], uint32(len(r.Body)))
	binary.BigEndian.PutUint32(p[17:21], r.UnknownHeader)
	copy(p[21:], r.Body)
	return p
}

func ParseSelectedAccountJoinRequest(payload []byte) (SelectedAccountEnvelope, SelectedAccountJoin, error) {
	request, err := ParseSelectedAccountEnvelope(payload)
	if err != nil {
		return SelectedAccountEnvelope{}, SelectedAccountJoin{}, err
	}
	if request.Kind != SAJoinRequest {
		return request, SelectedAccountJoin{}, fmt.Errorf("expected selected-account join, got %#x", request.Kind)
	}
	join, err := ParseSelectedAccountJoin(request.Body)
	if err != nil {
		return request, join, err
	}
	if join.ServiceToken != binary.BigEndian.Uint64(request.ServiceToken[:]) {
		return request, join, fmt.Errorf("join service token disagrees with envelope")
	}
	return request, join, nil
}
