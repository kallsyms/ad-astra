package bap

import "fmt"

// SelectedAccountJoinResult is80800a58 (native424 bytes). It contains a full
// 80800e98 join object followed immediately by a three-bit biased result; the
// historical234-byte echo/u32 status split crossed native field boundaries.
// Native00270e4c correlates Join.CorrelationID and installs this snapshot.
type SelectedAccountJoinResult struct {
	Join                   SelectedAccountJoin
	Result                 int8      // native+100, biased by1; zero is successful
	HostTag                [128]byte // native+101, biased UTF-8 units
	Unknown184             uint32
	Unknown188             int32
	Unknown18C             uint32
	ClockAnchorTicks       int32 // native+190, world simulation-clock anchor; see001da358/001da410
	ReplicationEpoch       uint8 // native+194
	Unknown196, Unknown198 uint16
	Unknown19C, Unknown1A0 uint32
	Unknown1A4             uint16
}

func (s SelectedAccountJoinResult) Marshal() ([]byte, error) {
	if s.Result < -1 || s.Result > 6 {
		return nil, fmt.Errorf("join result outside native range")
	}
	var w SchemaBitWriter
	if err := s.Join.write(&w); err != nil {
		return nil, err
	}
	w.WriteUint(uint64(s.Result+1), 3)
	for _, v := range s.HostTag {
		w.WriteUint(uint64(v^0x80), 8)
	}
	w.WriteUint(uint64(s.Unknown184), 32)
	w.WriteUint(uint64(uint32(s.Unknown188)^0x80000000), 32)
	w.WriteUint(uint64(s.Unknown18C), 32)
	w.WriteUint(uint64(uint32(s.ClockAnchorTicks)^0x80000000), 32)
	w.WriteUint(uint64(s.ReplicationEpoch), 8)
	w.WriteUint(uint64(s.Unknown196), 16)
	w.WriteUint(uint64(s.Unknown198), 16)
	w.WriteUint(uint64(s.Unknown19C), 32)
	w.WriteUint(uint64(s.Unknown1A0), 32)
	w.WriteUint(uint64(s.Unknown1A4), 16)
	return w.Bytes(), nil
}
func ParseSelectedAccountJoinResult(body []byte) (SelectedAccountJoinResult, error) {
	var out SelectedAccountJoinResult
	r := newBubbleReader(body)
	join, err := readSelectedAccountJoin(r)
	if err != nil {
		return out, err
	}
	out.Join = join
	out.Result = int8(r.u(3)) - 1
	for i := range out.HostTag {
		out.HostTag[i] = byte(r.u(8)) ^ 0x80
	}
	out.Unknown184 = uint32(r.u(32))
	out.Unknown188 = int32(uint32(r.u(32)) ^ 0x80000000)
	out.Unknown18C = uint32(r.u(32))
	out.ClockAnchorTicks = int32(uint32(r.u(32)) ^ 0x80000000)
	out.ReplicationEpoch = uint8(r.u(8))
	out.Unknown196 = uint16(r.u(16))
	out.Unknown198 = uint16(r.u(16))
	out.Unknown19C = uint32(r.u(32))
	out.Unknown1A0 = uint32(r.u(32))
	out.Unknown1A4 = uint16(r.u(16))
	if r.err != nil || !r.padding() {
		return SelectedAccountJoinResult{}, fmt.Errorf("invalid join result: %v", r.err)
	}
	return out, nil
}
