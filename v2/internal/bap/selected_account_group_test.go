package bap

import "testing"

func TestAdmittedGroupRejectsMissingAmbiguousAndRetiredIdentity(t *testing.T) {
	t.Parallel()
	join := SelectedAccountJoin{Identity: SelectedAccountJoinIdentity{AccountKey: 7, CharacterKey: 11, ConnectionIdentity: 13}}
	core := &selectedAccountCore{Join: join, Membership: initialSelectedAccountMembership(join)}
	core.Membership.Slots[1] = core.Membership.Slots[0]
	core.Membership.Slots[0] = towerGroup{}
	active := uint32(2)
	core.Membership.Counters[0], core.Membership.Counters[1] = &active, &active
	updated := join.Identity
	updated.ConnectionIdentity++
	core.Membership.Slots[1].Identity = updated.Marshal()
	if slot, ok := core.localMembershipGroup(); !ok || slot != 1 {
		t.Fatal("connection identity update lost admitted group")
	}
	core.Membership.Slots[0] = newSelectedAccountGroup(join)
	active = 3
	if _, ok := core.localMembershipGroup(); ok {
		t.Fatal("ambiguous admission selected a group")
	}
	removed := towerDisconnectRemoved
	core.Membership.Slots[0].DisconnectReason = &removed
	if slot, ok := core.localMembershipGroup(); !ok || slot != 1 {
		t.Fatal("retired duplicate obscured active admission")
	}
	active = 1
	if _, ok := core.localMembershipGroup(); ok {
		t.Fatal("missing active admission fell back to foreign group")
	}
}
