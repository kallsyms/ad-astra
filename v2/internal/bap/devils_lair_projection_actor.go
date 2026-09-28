package bap

import "fmt"

// Structural reader for the Walker's observed 80800868 authority. Numeric
// fields are deliberately unnamed. The runtime type38 registry was read from
// strike D (UUID and static ELF provenance are in encounter-effects.jsonl).
// e45744 reads biased4/2-bit selectors, then 289f30/289ec4 select these codecs.
// This validates script-list boundaries; it does not interpret their commands.
type devilsLairScriptEntry struct {
	KeySelector, ValueSelector int
	Start, End                 int
}
type devilsLairActorAuthority struct {
	Field0                       *uint32
	Field5Ref                    StorySensorKey
	Field5Value                  uint32
	Field6Revision, Field6Offset uint32
	Field6Present                bool
	Scripts                      []devilsLairScriptEntry
}

func readDevilsLairActorAuthority(record initialSensorRecord) (devilsLairActorAuthority, error) {
	var out devilsLairActorAuthority
	r := newBubbleReader(record.Data)
	r.bit() // reset
	if !r.bit() {
		return out, fmt.Errorf("walker actor authority absent")
	}
	if r.bit() {
		n := uint32(r.u(31))
		out.Field0 = &n
	}
	r.u(2)
	r.u(3)
	r.bit()
	if r.bit() {
		return out, fmt.Errorf("unsupported walker actor field4")
	}
	ref := func() StorySensorKey { return StorySensorKey{uint32(r.u(32)), int(r.u(7)) - 1, int(r.u(16)) - 32768} }
	skip := func(n int) { readOpaqueBits(r, n) }
	if r.bit() { //80800836
		r.u(31)
		r.u(5)
		r.u(5)
		n := r.u(3)
		if n > 6 {
			return out, fmt.Errorf("walker actor route list overflow")
		}
		skip(int(n) * 32)
		out.Field5Ref = ref()
		out.Field5Value = uint32(r.u(32))
		n = r.u(3)
		if n > 4 {
			return out, fmt.Errorf("walker actor argument list overflow")
		}
		//8080078e: u32 plus8080433c, four mandatory32-bit reals.
		skip(int(n) * 160)
	}
	if r.bit() { //80800512 ->80804370 ->80804242
		out.Field6Present = true
		out.Field6Revision = uint32(r.u(31))
		out.Field6Offset = uint32(r.u(6))
		n := r.u(6)
		if n > 32 {
			return out, fmt.Errorf("walker script list overflow")
		}
		for range n {
			if !r.bit() {
				continue
			}
			e := devilsLairScriptEntry{Start: r.BitOffset()}
			e.KeySelector = int(r.u(4)) - 1
			e.ValueSelector = int(r.u(2)) - 1
			// Native key schemas0..9 respectively:80800547,047d,0716,040b,
			//0842,0335,079f,051e,0661,08d3. All widths follow full descriptors.
			// 80800335 is a fixed pair of five-bit values, not one scalar.
			widths := []int{63, 32, 32, 64, 0, 10, 33, 160, 63, 162}
			if e.KeySelector < 0 || e.KeySelector >= len(widths) {
				return out, fmt.Errorf("unsupported walker script key selector")
			}
			skip(widths[e.KeySelector])
			switch e.ValueSelector {
			case 0, 1: //808007b3/80800453: empty
			case 2:
				r.u(11) //8080046b: quantized real
			default:
				return out, fmt.Errorf("unsupported walker script value selector")
			}
			e.End = r.BitOffset()
			out.Scripts = append(out.Scripts, e)
		}
	}
	if r.bit() { //808007a9: up to8 sensor refs, then31-bit scalar
		n := r.u(4)
		if n > 8 {
			return out, fmt.Errorf("walker actor reference list overflow")
		}
		for range n {
			ref()
		}
		r.u(31)
	}
	if r.bit() {
		return out, fmt.Errorf("walker actor has sensed payload")
	}
	if r.err != nil || r.BitOffset() != record.Bits {
		return out, fmt.Errorf("invalid walker actor extent")
	}
	return out, nil
}
