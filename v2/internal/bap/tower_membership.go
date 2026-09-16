package bap

type towerDisconnectReason int8

const (
	towerDisconnectNone towerDisconnectReason = 0
	// Native membership termination subtype 6, observed in retail June 9
	// frame2819. The client does not contain a more specific subtype name.
	towerDisconnectRemoved towerDisconnectReason = 6
)

type towerGroup struct {
	Identity         []byte // 80800c2d: platform ID, session ID, account, character, reserved.
	Authority        *worldAuthority
	DisconnectReason *towerDisconnectReason // native +0x248; wire value is reason+1
}

// Membership is a fixed twenty-slot group array, followed by forty bubble
// records. The group count is a generation/count field, not an array length.
// This codec preserves absent fields and the small load/goal structures whose
// semantics are not required for joining an existing Tower.
type towerMembership struct {
	Revision, Groups uint32
	Slots            [20]towerGroup
	Members          []bubbleMember
	Load             []byte // 80800c93 + 80800bf9, 96 bits
	Owner            []byte
	Counters         [3]*uint32 // connected, reserved, entity-replication recipients (20-bit masks)
}

// The third mask enables sending entities TO a member, not ownership of bubble
// simulation. Native 1dabd0 -> 91ffa4 -> 92ce90 sets the peer entity codec's
// send gate. Keep it latched until departure: clearing it destroys that view.
// A reservation alone must not enable replication before the client requests
// its first bubble. The solo hardware transition is frames 24462 -> 24467 in
// captures/ps3/traffic/20260911-214510.
func (m *towerMembership) enableRequestedRecipients() bool {
	var connected, before uint32
	if m.Counters[0] != nil {
		connected = *m.Counters[0]
	}
	if m.Counters[2] != nil {
		before = *m.Counters[2]
	}
	after := before & connected
	for slot, group := range m.Slots {
		a := group.Authority
		if connected&(1<<slot) == 0 || a == nil {
			continue
		}
		if (a.Current != nil && a.Current.Index >= 0) || (a.Requested != nil && a.Requested.Index >= 0) {
			after |= 1 << slot
		}
	}
	if after == before {
		return false
	}
	m.Counters[2] = &after
	return true
}

func readOpaqueBits(r *bubbleReader, n int) []byte {
	var w SchemaBitWriter
	for range n {
		w.WriteBit(r.bit())
	}
	return w.Bytes()
}
func writeOpaqueBits(w *SchemaBitWriter, b []byte, n int) {
	for i := 0; i < n; i++ {
		w.WriteBit(bitAt(b, i) != 0)
	}
}
func decodeTowerMembership(b []byte) (towerMembership, bool) {
	r := newBubbleReader(b)
	var m towerMembership
	if !r.bit() {
		return m, false
	}
	m.Revision = uint32(r.u(32))
	m.Groups = uint32(r.u(32))
	for i := range m.Slots {
		g := &m.Slots[i]
		if r.bit() {
			g.Identity = readOpaqueBits(r, 320)
		}
		if r.bit() {
			v := readWorldDelta(r)
			g.Authority = &v
		}
		if r.bit() {
			v := towerDisconnectReason(r.u(4)) - 1
			g.DisconnectReason = &v
		}
	}
	if r.bit() {
		m.Members = make([]bubbleMember, 40)
		for i := range m.Members {
			m.Members[i] = readBubbleMember(r)
		}
		m.Load = readOpaqueBits(r, 96)
		if r.bit() {
			m.Owner = readOpaqueBits(r, 64)
		}
	}
	for i := range m.Counters {
		if r.bit() {
			v := uint32(r.u(20))
			m.Counters[i] = &v
		}
	}
	return m, r.padding()
}
func (m towerMembership) marshal() []byte {
	var w SchemaBitWriter
	w.WriteBit(true)
	w.WriteUint(uint64(m.Revision), 32)
	w.WriteUint(uint64(m.Groups), 32)
	for _, g := range m.Slots {
		w.WriteBit(g.Identity != nil)
		if g.Identity != nil {
			writeOpaqueBits(&w, g.Identity, 320)
		}
		w.WriteBit(g.Authority != nil)
		if g.Authority != nil {
			writeWorldDelta(&w, *g.Authority)
		}
		w.WriteBit(g.DisconnectReason != nil)
		if g.DisconnectReason != nil {
			w.WriteUint(uint64(*g.DisconnectReason+1), 4)
		}
	}
	w.WriteBit(m.Members != nil)
	if m.Members != nil {
		for _, v := range m.Members {
			writeBubbleMember(&w, v)
		}
		writeOpaqueBits(&w, m.Load, 96)
		w.WriteBit(m.Owner != nil)
		if m.Owner != nil {
			writeOpaqueBits(&w, m.Owner, 64)
		}
	}
	for _, v := range m.Counters {
		w.WriteBit(v != nil)
		if v != nil {
			w.WriteUint(uint64(*v), 20)
		}
	}
	return w.Bytes()
}
