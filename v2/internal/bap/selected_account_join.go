package bap

import "fmt"

// SelectedAccountJoinIdentity is 80800c2d, native 40 bytes. The required
// connection identity is also optionally repeated by the client profile.
type SelectedAccountJoinIdentity struct {
	HardwareID         [8]byte
	Unknown08          [8]byte
	AccountKey         uint64
	CharacterKey       uint64
	ConnectionIdentity uint64
}

// SelectedAccountJoinProfile is 80800b1f. The client instance tag occupies 128
// biased byte units. Remaining names use native offsets pending semantic RE.
type SelectedAccountJoinProfile struct {
	Unknown00                       *uint8
	ClientTag                       *[128]byte
	Unknown88, Unknown90, Unknown98 *uint64
	ConnectionIdentity              *uint64
	UnknownA8, UnknownAC            *int32
	HardwareID                      *[8]byte
}

// SelectedAccountJoin is the entire native 80800e98 schema. CorrelationID is
// generated from 4 random bytes by 003388b8 and compared by 00270e54. It starts
// at payload+21, after the C08 header word, not the former +17 Body view.
type SelectedAccountJoin struct {
	CorrelationID uint32
	ServiceToken  uint64
	Identity      SelectedAccountJoinIdentity
	Profile       SelectedAccountJoinProfile
	UnknownF0     bool
	UnknownF4     uint32 //17 bits
	UnknownF8     uint32
	UnknownFC     uint16
}

func ParseSelectedAccountJoin(body []byte) (SelectedAccountJoin, error) {
	r := newBubbleReader(body)
	out, err := readSelectedAccountJoin(r)
	if err != nil {
		return out, err
	}
	if err := storyPadding(r, len(body)); err != nil {
		return SelectedAccountJoin{}, err
	}
	return out, nil
}

func readSelectedAccountJoin(r *bubbleReader) (SelectedAccountJoin, error) {
	var out SelectedAccountJoin
	out.CorrelationID = uint32(r.u(32))
	out.ServiceToken = r.u(64)
	out.Identity = readSelectedAccountJoinIdentity(r)
	out.Profile = readSelectedAccountJoinProfile(r)
	out.UnknownF0 = r.bit()
	out.UnknownF4 = uint32(r.u(17))
	out.UnknownF8 = uint32(r.u(32))
	out.UnknownFC = uint16(r.u(16))
	if r.err != nil {
		return SelectedAccountJoin{}, r.err
	}
	if out.Profile.ConnectionIdentity != nil && *out.Profile.ConnectionIdentity != out.Identity.ConnectionIdentity {
		return SelectedAccountJoin{}, fmt.Errorf("join connection identity disagrees with profile")
	}
	return out, nil
}

func writeJoinScalar[T ~uint8 | ~int32 | ~uint64](w *SchemaBitWriter, p *T, width int, bias uint64) {
	w.WriteBit(p != nil)
	if p != nil {
		w.WriteUint(uint64(*p)^bias, width)
	}
}

func (s SelectedAccountJoin) Marshal() ([]byte, error) {
	var w SchemaBitWriter
	if err := s.write(&w); err != nil {
		return nil, err
	}
	return w.Bytes(), nil
}

func (s SelectedAccountJoin) write(w *SchemaBitWriter) error {
	if s.UnknownF4 >= 1<<17 {
		return fmt.Errorf("join UnknownF4 exceeds17 bits")
	}
	p := s.Profile
	if p.Unknown00 != nil && *p.Unknown00 > 15 {
		return fmt.Errorf("join profile flags exceed4 bits")
	}
	if p.ConnectionIdentity != nil && *p.ConnectionIdentity != s.Identity.ConnectionIdentity {
		return fmt.Errorf("join connection identity disagrees with profile")
	}
	w.WriteUint(uint64(s.CorrelationID), 32)
	w.WriteUint(s.ServiceToken, 64)
	s.Identity.write(w)
	p.write(w)
	w.WriteBit(s.UnknownF0)
	w.WriteUint(uint64(s.UnknownF4), 17)
	w.WriteUint(uint64(s.UnknownF8), 32)
	w.WriteUint(uint64(s.UnknownFC), 16)
	return nil
}

func readSelectedAccountJoinIdentity(r *bubbleReader) SelectedAccountJoinIdentity {
	var out SelectedAccountJoinIdentity
	for i := range out.HardwareID {
		out.HardwareID[i] = byte(r.u(8))
	}
	for i := range out.Unknown08 {
		out.Unknown08[i] = byte(r.u(8))
	}
	out.AccountKey = r.u(64)
	out.CharacterKey = r.u(64)
	out.ConnectionIdentity = r.u(64)
	return out
}

func readSelectedAccountJoinProfile(r *bubbleReader) SelectedAccountJoinProfile {
	var out SelectedAccountJoinProfile
	p := &out
	p.Unknown00 = readParticipationScalar(r, p.Unknown00, 4, 0)
	if r.bit() {
		p.ClientTag = new([128]byte)
		for i := range p.ClientTag {
			p.ClientTag[i] = byte(r.u(8)) ^ 0x80
		}
	}
	p.Unknown88 = readParticipationScalar(r, p.Unknown88, 64, 0)
	p.Unknown90 = readParticipationScalar(r, p.Unknown90, 64, 0)
	p.Unknown98 = readParticipationScalar(r, p.Unknown98, 64, 0)
	p.ConnectionIdentity = readParticipationScalar(r, p.ConnectionIdentity, 64, 0)
	p.UnknownA8 = readParticipationScalar(r, p.UnknownA8, 32, 0x80000000)
	p.UnknownAC = readParticipationScalar(r, p.UnknownAC, 32, 0x80000000)
	if r.bit() {
		p.HardwareID = new([8]byte)
		for i := range p.HardwareID {
			p.HardwareID[i] = byte(r.u(8))
		}
	}
	return out
}

func (s SelectedAccountJoinIdentity) write(w *SchemaBitWriter) {
	for _, b := range s.HardwareID {
		w.WriteUint(uint64(b), 8)
	}
	for _, b := range s.Unknown08 {
		w.WriteUint(uint64(b), 8)
	}
	w.WriteUint(s.AccountKey, 64)
	w.WriteUint(s.CharacterKey, 64)
	w.WriteUint(s.ConnectionIdentity, 64)
}

func (p SelectedAccountJoinProfile) write(w *SchemaBitWriter) {
	writeJoinScalar(w, p.Unknown00, 4, 0)
	w.WriteBit(p.ClientTag != nil)
	if p.ClientTag != nil {
		for _, b := range p.ClientTag {
			w.WriteUint(uint64(b^0x80), 8)
		}
	}
	for _, v := range []*uint64{p.Unknown88, p.Unknown90, p.Unknown98, p.ConnectionIdentity} {
		writeJoinScalar(w, v, 64, 0)
	}
	writeJoinScalar(w, p.UnknownA8, 32, 0x80000000)
	writeJoinScalar(w, p.UnknownAC, 32, 0x80000000)
	w.WriteBit(p.HardwareID != nil)
	if p.HardwareID != nil {
		for _, b := range p.HardwareID {
			w.WriteUint(uint64(b), 8)
		}
	}
}
