package bap

import "errors"

var errWorldPeerCapacity = errors.New("world peer record exceeds schema capacity")

// Strict subset of 80800c56 for public-world authority changes. Unlike the
// Tower's solo codec these references carry 80800b18 peer records. The initial
// 80800b1f identity can accompany the first peer report on a new host. Goal
// tails remain rejected. Fixed identity arrays retain their raw wire bytes.
// Hardware anchors: June 16 frames 45012, 45263, 45453 and 45454.

type worldPeer struct {
	Flags  byte
	Role   int8
	Record []byte
	Owner  uint64
}

type worldReference struct {
	bubbleReference
	Peer  *worldPeer
	Extra *byte
}

type worldAuthority struct {
	Identity           map[int]uint64
	IdentityArrays     map[int][]byte
	Current, Requested *worldReference
	Flags, OtherFlags  *byte
	State              *int8
	WorldPresent       bool
	ExtraState         []byte
	GoalState          []byte
}

func readWorldReference(r *bubbleReader) *worldReference {
	if !r.bit() {
		return nil
	}
	v := &worldReference{bubbleReference: bubbleReference{
		Ordinal: int32(r.u(10)) - 1, Hash: uint32(r.u(32)),
		Index: int32(uint32(r.u(32)) ^ 0x80000000), Kind: int8(r.u(2)) - 1, Mode: int8(r.u(2)) - 1,
	}}
	if r.bit() {
		x := byte(r.u(8))
		v.Extra = &x
	}
	if r.bit() {
		p := &worldPeer{Flags: byte(r.u(8)), Role: int8(r.u(2)) - 1}
		n := int(r.u(8))
		if n > 128 {
			r.err = errWorldPeerCapacity
			return v
		}
		p.Record = make([]byte, n)
		for i := range p.Record {
			p.Record[i] = byte(r.u(8))
		}
		p.Owner = r.u(64)
		v.Peer = p
	}
	return v
}

func decodeWorldAuthority(data []byte) (worldAuthority, bool) {
	r := newBubbleReader(data)
	d := worldAuthority{Identity: make(map[int]uint64), IdentityArrays: make(map[int][]byte)}
	if !r.bit() {
		return d, false
	}
	d = readWorldDelta(r)
	return d, r.padding()
}

func readWorldDelta(r *bubbleReader) worldAuthority {
	d := worldAuthority{Identity: make(map[int]uint64), IdentityArrays: make(map[int][]byte)}
	if r.bit() {
		readWorldIdentity(r, &d)
	}
	if r.bit() {
		d.WorldPresent = true
		d.Current, d.Requested = readWorldReference(r), readWorldReference(r)
		if r.bit() {
			v := byte(r.u(8))
			d.Flags = &v
		}
		if r.bit() {
			v := byte(r.u(8))
			d.OtherFlags = &v
		}
		if r.bit() {
			v := int8(r.u(3)) - 1
			d.State = &v
		}
	}
	if r.bit() {
		d.ExtraState = readOpaqueBits(r, 43)
	}
	if r.bit() {
		d.GoalState = readOpaqueBits(r, 85)
	}
	return d
}

// 80800b1f appears both in C03 join data and C15 authority deltas.
func readWorldIdentity(r *bubbleReader, d *worldAuthority) {
	for i := 0; i < 9; i++ {
		if r.bit() {
			switch i {
			case 0:
				d.Identity[i] = r.u(4)
			case 1, 8:
				n := 128
				if i == 8 {
					n = 8
				}
				v := make([]byte, n)
				for j := range v {
					v[j] = byte(r.u(8))
				}
				d.IdentityArrays[i] = v
			case 6, 7:
				d.Identity[i] = r.u(32)
			default:
				d.Identity[i] = r.u(64)
			}
		}
	}
}

func writeWorldReference(w *SchemaBitWriter, v *worldReference) {
	w.WriteBit(v != nil)
	if v == nil {
		return
	}
	w.WriteUint(uint64(v.Ordinal+1), 10)
	w.WriteUint(uint64(v.Hash), 32)
	w.WriteUint(uint64(uint32(v.Index)^0x80000000), 32)
	w.WriteUint(uint64(v.Kind+1), 2)
	w.WriteUint(uint64(v.Mode+1), 2)
	w.WriteBit(v.Extra != nil)
	if v.Extra != nil {
		w.WriteUint(uint64(*v.Extra), 8)
	}
	w.WriteBit(v.Peer != nil)
	if p := v.Peer; p != nil {
		w.WriteUint(uint64(p.Flags), 8)
		w.WriteUint(uint64(p.Role+1), 2)
		w.WriteUint(uint64(len(p.Record)), 8)
		for _, v := range p.Record {
			w.WriteUint(uint64(v), 8)
		}
		w.WriteUint(p.Owner, 64)
	}
}

func writeWorldDelta(w *SchemaBitWriter, d worldAuthority) {
	hasIdentity := len(d.Identity) != 0 || len(d.IdentityArrays) != 0
	w.WriteBit(hasIdentity)
	if hasIdentity {
		for i := 0; i < 9; i++ {
			v, ok := d.Identity[i]
			array, arrayOK := d.IdentityArrays[i]
			w.WriteBit(ok || arrayOK)
			if arrayOK {
				for _, b := range array {
					w.WriteUint(uint64(b), 8)
				}
				continue
			}
			if ok {
				width := 64
				if i == 0 {
					width = 4
				} else if i == 6 || i == 7 {
					width = 32
				}
				w.WriteUint(v, width)
			}
		}
	}
	hasWorld := d.WorldPresent || d.Current != nil || d.Requested != nil || d.Flags != nil || d.OtherFlags != nil || d.State != nil
	w.WriteBit(hasWorld)
	if hasWorld {
		writeWorldReference(w, d.Current)
		writeWorldReference(w, d.Requested)
		for _, v := range []*byte{d.Flags, d.OtherFlags} {
			w.WriteBit(v != nil)
			if v != nil {
				w.WriteUint(uint64(*v), 8)
			}
		}
		w.WriteBit(d.State != nil)
		if d.State != nil {
			w.WriteUint(uint64(*d.State+1), 3)
		}
	}
	w.WriteBit(d.ExtraState != nil)
	if d.ExtraState != nil {
		writeOpaqueBits(w, d.ExtraState, 43)
	}
	w.WriteBit(d.GoalState != nil)
	if d.GoalState != nil {
		writeOpaqueBits(w, d.GoalState, 85)
	}
}

func (b *towerBubbleState) worldMembership(d worldAuthority) []byte {
	b.revision++
	var w SchemaBitWriter
	w.WriteBit(true)
	w.WriteUint(uint64(b.revision), 32)
	w.WriteUint(1, 32)
	w.WriteBit(false)
	w.WriteBit(true)
	writeWorldDelta(&w, d)
	w.WriteBit(false)
	w.WriteUint(0, 57)
	w.WriteBit(false)
	w.WriteUint(0, 3)
	return w.Bytes()
}
