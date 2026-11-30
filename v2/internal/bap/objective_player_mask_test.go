package bap

import (
	"reflect"
	"testing"
	"time"
)

func objectiveMaskCore(localGroup int) *selectedAccountCore {
	join := SelectedAccountJoin{Identity: SelectedAccountJoinIdentity{
		HardwareID: [8]byte{1, 2, 3, 4, 5, 6, 7, 8}, AccountKey: 7, CharacterKey: 11, ConnectionIdentity: 13,
	}}
	foreign := join
	foreign.Identity.HardwareID[0] = 9
	foreign.Identity.AccountKey, foreign.Identity.CharacterKey = 17, 19
	membership := initialSelectedAccountMembership(join)
	membership.Slots[0] = towerGroup{}
	membership.Slots[2] = newSelectedAccountGroup(foreign)
	membership.Slots[localGroup] = newSelectedAccountGroup(join)
	mask := uint32(1<<localGroup | 1<<2)
	membership.Counters[0], membership.Counters[1] = resourcePointer(mask), resourcePointer(mask)
	// Entity recipients and F12 assignments deliberately use different indices.
	membership.Counters[2] = resourcePointer(uint32(1 << 9))
	return &selectedAccountCore{
		Join: join, Membership: membership,
		Admission: &ActivityAdmissionLayout{Registry: 0xeaaf16e2, PlayerSlots: 16},
		MissionAuthority: map[StorySensorKey]missionSensorState{
			{0xeaaf16e2, 12, 9}: missionPlayerState{initialPlayerSensorState(join.Identity.CharacterKey)},
			{0xeaaf16e2, 12, 4}: missionPlayerState{initialPlayerSensorState(foreign.Identity.CharacterKey)},
		},
	}
}

func TestObjectivePlayerMaskFollowsReservedHardwareGroup(t *testing.T) {
	t.Parallel()
	// Native 001dac78 selects reserved GROUP by HardwareID; 003a6a48 tests
	// the resulting network index. F12 ordinal and entity-recipient bits are
	// independent namespaces. See category-eligibility-evidence.json.
	for _, group := range []int{4, 18} {
		core := objectiveMaskCore(group)
		if got := core.localObjectivePlayerMask(); got != ObjectivePlayerMask(1<<group) {
			t.Fatalf("GROUP %d selected mask %#x", group, got)
		}
		updated := core.Join.Identity
		updated.ConnectionIdentity++
		core.Membership.Slots[group].Identity = updated.Marshal()
		if got := core.localObjectivePlayerMask(); got != ObjectivePlayerMask(1<<group) {
			t.Fatal("C14 connection identity replacement lost the admitted hardware GROUP", got)
		}
	}
}

func TestObjectivePlayerMaskRejectsUnresolvedOwners(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		name   string
		change func(*selectedAccountCore)
	}{
		{name: "reserved without connected", change: func(core *selectedAccountCore) {
			core.Membership.Counters[0] = resourcePointer(uint32(1 << 2))
		}},
		{name: "connected without reservation", change: func(core *selectedAccountCore) {
			core.Membership.Counters[1] = resourcePointer(uint32(1 << 2))
		}},
		{name: "connected mask absent", change: func(core *selectedAccountCore) {
			core.Membership.Counters[0] = nil
		}},
		{name: "reserved mask absent", change: func(core *selectedAccountCore) {
			core.Membership.Counters[1] = nil
		}},
		{name: "disconnected owner", change: func(core *selectedAccountCore) {
			core.Membership.Slots[4].DisconnectReason = resourcePointer(towerDisconnectRemoved)
		}},
		{name: "replaced character", change: func(core *selectedAccountCore) {
			identity := core.Join.Identity
			identity.CharacterKey++
			core.Membership.Slots[4].Identity = identity.Marshal()
		}},
		{name: "duplicate reserved hardware", change: func(core *selectedAccountCore) {
			identity := core.Join.Identity
			identity.AccountKey, identity.CharacterKey = 23, 29
			core.Membership.Slots[3] = newSelectedAccountGroup(SelectedAccountJoin{Identity: identity})
			*core.Membership.Counters[1] |= 1 << 3
		}},
		{name: "duplicate admitted identity", change: func(core *selectedAccountCore) {
			core.Membership.Slots[3] = core.Membership.Slots[4]
			*core.Membership.Counters[0] |= 1 << 3
			*core.Membership.Counters[1] |= 1 << 3
		}},
		{name: "malformed identity", change: func(core *selectedAccountCore) {
			core.Membership.Slots[4].Identity = nil
		}},
		{name: "twentieth group outside native lookup", change: func(core *selectedAccountCore) {
			*core = *objectiveMaskCore(19)
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			core := objectiveMaskCore(4)
			test.change(core)
			if got := core.localObjectivePlayerMask(); got != 0 {
				t.Fatal("unresolved owner selected a native player", got)
			}
		})
	}
}

func TestWarsatPresentationResolvesCurrentPublicationOwnerAndClearsStaleMask(t *testing.T) {
	t.Parallel()
	sites, err := publicEventSites()
	if err != nil {
		t.Fatal(err)
	}
	site := sites[0]
	core := objectiveMaskCore(4)
	// A retained event owner must not choose recipients for a new publication.
	event := &patrolPublicEvent{Phase: publicEventDeploy, Deadline: 1700000090000, owner: objectiveMaskCore(1)}
	now := time.Unix(1700000000, 0)
	key := site.Objective.key()
	project := func() PlayerObjectiveState {
		t.Helper()
		commands := site.commands(event, core, 777, now, false, false)
		objective := commands[0].state.(PlayerObjectiveState)
		if _, _, err := core.applyMissionSensorCommand(key, objective, false, 777); err != nil {
			t.Fatal(err)
		}
		return core.MissionAuthority[key].(PlayerObjectiveState)
	}
	selected := project()
	if selected.PlayerMask == nil || *selected.PlayerMask != 1<<4 {
		t.Fatal("publication used retained event owner or F12 slot", selected.PlayerMask)
	}
	*core.Membership.Counters[0] &^= 1 << 4
	cleared := project()
	if cleared.PlayerMask == nil || *cleared.PlayerMask != 0 {
		t.Fatal("owner departure retained stale objective player selection", cleared.PlayerMask)
	}
	if cleared.ShowTimer == nil || !*cleared.ShowTimer || !reflect.DeepEqual(cleared.Timer, selected.Timer) || event.Deadline != 1700000090000 {
		t.Fatal("presentation identity failure changed the authoritative countdown", cleared.Timer)
	}
	*core.Membership.Counters[0] |= 1 << 4
	event.Phase = publicEventDefend
	defend := project()
	if defend.PlayerMask == nil || *defend.PlayerMask != 1<<4 {
		t.Fatal("defense failed to select the current admitted player", defend.PlayerMask)
	}
	event.Phase = publicEventSuccess
	terminal := project()
	if terminal.PlayerMask == nil || *terminal.PlayerMask != 0 || terminal.ShowTimer == nil || *terminal.ShowTimer {
		t.Fatal("terminal objective retained active countdown presentation", terminal)
	}
}
