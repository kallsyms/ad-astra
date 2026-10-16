package bap

import "fmt"

// Initial admission reserves space for player-owned entities; subsequent C00
// requests allocate from the same shared pool. This is allocation policy, not
// a captured mask or a world entity identifier.
const initialPlayerEntityGrant = 100

// SelectedAccountHostState owns the server-added portion of join_result.
// These values are per-host protocol policy, never imported from a capture.
// Unknown tail semantics remain unresolved after decoder/consumer RE; fresh
// hosts use zero for unowned node-local values. The two 2000 values are copied
// to selected-account+6ba8/+6bac; the first bounds a recent-activity time gate.
type SelectedAccountHostState struct {
	Name                   string
	ReplicationEpoch       byte
	Unknown184             uint32
	Unknown188             int32
	Unknown18C             uint32
	ClockAnchorTicks       int32
	Unknown196, Unknown198 uint16
	Unknown19C, Unknown1A0 uint32
	Unknown1A4             uint16
}

func (h SelectedAccountHostState) JoinResult(join SelectedAccountJoin) (SelectedAccountJoinResult, error) {
	if len(h.Name) > 128 {
		return SelectedAccountJoinResult{}, fmt.Errorf("selected-account host name exceeds native capacity")
	}
	out := SelectedAccountJoinResult{Join: join, ReplicationEpoch: h.ReplicationEpoch, Unknown184: h.Unknown184, Unknown188: h.Unknown188, Unknown18C: h.Unknown18C, ClockAnchorTicks: h.ClockAnchorTicks, Unknown196: h.Unknown196, Unknown198: h.Unknown198, Unknown19C: h.Unknown19C, Unknown1A0: h.Unknown1A0, Unknown1A4: h.Unknown1A4}
	copy(out.HostTag[:], h.Name)
	return out, nil
}

func (s *Session) selectedAccountHostState(epoch byte, clock uint32) SelectedAccountHostState {
	name := "ad-astra"
	if s.server != nil && s.server.WorldHost != nil {
		name = s.server.WorldHost.Name
	}
	return SelectedAccountHostState{Name: name, ReplicationEpoch: epoch, ClockAnchorTicks: int32(clock), Unknown196: 2000, Unknown198: 2000, Unknown19C: 0x972fc43d}
}

func (s SelectedAccountJoinIdentity) Marshal() []byte {
	var w SchemaBitWriter
	s.write(&w)
	return w.Bytes()
}
func ParseSelectedAccountJoinIdentity(body []byte) (SelectedAccountJoinIdentity, error) {
	r := newBubbleReader(body)
	s := readSelectedAccountJoinIdentity(r)
	if r.err != nil || !r.padding() {
		return SelectedAccountJoinIdentity{}, fmt.Errorf("invalid selected-account identity")
	}
	return s, nil
}

// Profile storage is still indexed in the existing shared-world state. Keep
// conversion at that boundary; joins and world authority use one native codec.
func worldAuthorityProfile(profile SelectedAccountJoinProfile) worldAuthority {
	d := worldAuthority{Identity: map[int]uint64{}, IdentityArrays: map[int][]byte{}}
	if profile.Unknown00 != nil {
		d.Identity[0] = uint64(*profile.Unknown00)
	}
	if profile.ClientTag != nil {
		v := make([]byte, 128)
		for i, b := range profile.ClientTag {
			v[i] = b ^ 0x80
		}
		d.IdentityArrays[1] = v
	}
	for i, p := range []*uint64{profile.Unknown88, profile.Unknown90, profile.Unknown98, profile.ConnectionIdentity} {
		if p != nil {
			d.Identity[i+2] = *p
		}
	}
	for i, p := range []*int32{profile.UnknownA8, profile.UnknownAC} {
		if p != nil {
			d.Identity[i+6] = uint64(uint32(*p) ^ 0x80000000)
		}
	}
	if profile.HardwareID != nil {
		d.IdentityArrays[8] = append([]byte(nil), profile.HardwareID[:]...)
	}
	return d
}
func (d worldAuthority) profile() SelectedAccountJoinProfile {
	var p SelectedAccountJoinProfile
	if x, ok := d.Identity[0]; ok {
		v := uint8(x)
		p.Unknown00 = &v
	}
	if x, ok := d.IdentityArrays[1]; ok {
		p.ClientTag = new([128]byte)
		for i, v := range x {
			if i < 128 {
				p.ClientTag[i] = v ^ 0x80
			}
		}
	}
	fields := []**uint64{&p.Unknown88, &p.Unknown90, &p.Unknown98, &p.ConnectionIdentity}
	for i, dst := range fields {
		if x, ok := d.Identity[i+2]; ok {
			v := x
			*dst = &v
		}
	}
	ints := []**int32{&p.UnknownA8, &p.UnknownAC}
	for i, dst := range ints {
		if x, ok := d.Identity[i+6]; ok {
			v := int32(uint32(x) ^ 0x80000000)
			*dst = &v
		}
	}
	if x, ok := d.IdentityArrays[8]; ok {
		p.HardwareID = new([8]byte)
		copy(p.HardwareID[:], x)
	}
	return p
}

func newSelectedAccountGroup(join SelectedAccountJoin) towerGroup {
	authority := worldAuthorityProfile(join.Profile)
	zero := byte(0)
	state := int8(0)
	empty := func() *worldReference {
		return &worldReference{bubbleReference: bubbleReference{Ordinal: -1, Hash: EmptyDefinitionHash, Index: -1}, Peer: &worldPeer{Record: []byte{}}, Extra: &zero}
	}
	authority.Current, authority.Requested = empty(), empty()
	authority.Flags, authority.OtherFlags, authority.State = &zero, &zero, &state
	authority.WorldPresent = true
	authority.ResetState = (WorldResetState{}).Marshal()
	authority.SliceTransitionState = (WorldSliceTransitionState{Reference: WorldLoadReference{Index: -1, Hash: EmptyDefinitionHash}}).Marshal()
	none := towerDisconnectNone
	return towerGroup{Identity: join.Identity.Marshal(), Authority: &authority, DisconnectReason: &none}
}

// The connected guest response binds the profile to the existing world host.
// These three fields are shared by the validated Tower C0c/C03 path; the
// remaining profile and world-reference fields retain their typed defaults.
func connectedWorldAuthorityProfile(profile SelectedAccountJoinProfile, host []byte) worldAuthority {
	authority := worldAuthorityProfile(profile)
	authority.Identity[0] = 2 // Connected to an existing world host.
	authority.Identity[3] = 0
	authority.IdentityArrays[8] = append([]byte(nil), host...)
	return authority
}

func newConnectedSelectedAccountGroup(join SelectedAccountJoin, host []byte) towerGroup {
	group := newSelectedAccountGroup(join)
	mergeWorldAuthority(group.Authority, connectedWorldAuthorityProfile(join.Profile, host))
	return group
}

func (s *Session) admittedSelectedAccountIdentity() (SelectedAccountJoinIdentity, bool) {
	s.mu.Lock()
	if s.resourceJoin != nil {
		identity := s.resourceJoin.Identity
		s.mu.Unlock()
		return identity, true
	}
	s.mu.Unlock()
	return SelectedAccountJoinIdentity{}, false
}

// localMembershipGroup locates this admission, rather than assuming the first
// occupied group belongs to it. ConnectionIdentity can change through C14;
// the other identity fields remain admission-owned. Ambiguous or inactive
// matches are not permission to update another group's authority.
func (core *selectedAccountCore) localMembershipGroup() (int, bool) {
	found := -1
	var active uint32
	hasMask := false
	for _, mask := range core.Membership.Counters[:2] {
		if mask != nil {
			active |= *mask
			hasMask = true
		}
	}
	for slot, group := range core.Membership.Slots {
		if hasMask && active&(1<<slot) == 0 || group.DisconnectReason != nil && *group.DisconnectReason != towerDisconnectNone {
			continue
		}
		identity, err := ParseSelectedAccountJoinIdentity(group.Identity)
		if err != nil {
			continue
		}
		identity.ConnectionIdentity = core.Join.Identity.ConnectionIdentity
		if identity != core.Join.Identity {
			continue
		}
		if found >= 0 {
			return 0, false
		}
		found = slot
	}
	return found, found >= 0
}
