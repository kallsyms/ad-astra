package bap

import (
	"fmt"
	"testing"
)

func TestInstalledStrikePublishesItsAdmittedPlayerEntry(t *testing.T) {
	for node, installed := range installedStrikeActivities {
		definition, enabled := activityDefinitions[installed.Selection]
		if !enabled {
			continue
		}
		t.Run(fmt.Sprintf("%s/%d", definition.Kind, node), func(t *testing.T) {
			main := newPeerPublicationSession(t, NewRegistry(), nil, "installed-entry")
			if _, err := main.resourceActivity.selectActivity(installed.Selection); err != nil {
				t.Fatal(err)
			}
			session, join := admitGeneratedMissionForTest(t, main, "primary", installed.Selection)
			core := session.selectedCore
			membership := cloneMembershipDelta(core.Membership)
			group, ok := core.localMembershipGroup()
			if !ok {
				t.Fatal("admission has no local group")
			}
			membership.Slots[group].Authority = &worldAuthority{Identity: map[int]uint64{
				0: 3, 3: core.Join.ServiceToken,
			}}
			binding := &selectedAccountPreparedPublication{data: selectedAccountPublicationData{membership: &membership}}
			if err := core.prepareActivityPlayerEntry(binding); err != nil {
				t.Fatal(err)
			}
			if binding.playerEntry == nil {
				t.Fatal("registered strike omitted its player-entry occurrence")
			}
			core.noteActivityEntryMembership(binding)
			publication, err := core.prepareActivityEntryEvent(join.ServiceToken)
			if err != nil || publication == nil || len(publication.rows) != 1 {
				t.Fatal("published membership did not release one entry", err)
			}
			incident, err := DecodeStoryIncident(publication.rows[0].Body)
			if err != nil {
				t.Fatal(err)
			}
			entry, err := DecodeActivityPlayerIncident(incident.Payload)
			if err != nil {
				t.Fatal(err)
			}
			if entry.ActivityHash != installed.Selection.ActivityHash || entry.Unknown48 != definition.EntryUnknown48 || entry.Player.CharacterKey != core.Join.Identity.CharacterKey {
				t.Fatal("player-entry lost the admitted alias or character", entry)
			}
			core.ActivityEvents.acknowledge(publication.events)
			core.acknowledgeActivityEntryEvents(publication.events)
			if again, err := core.prepareActivityEntryEvent(join.ServiceToken); err != nil || again != nil {
				t.Fatal("entry repeated after publication", err)
			}
		})
	}
}

func TestStrikeEntryRequiresExactRegisteredAlias(t *testing.T) {
	selection := devilsLairActivity
	selection.ActivityHash ^= 1
	if _, registered := activityDefinitions[selection]; registered {
		t.Fatal("test requires an unknown alias")
	}
	core := selectedAccountCore{Selection: selection}
	if _, supported := core.admittedEntrySelection(); supported {
		t.Fatal("unknown strike borrowed another activity's entry policy")
	}
	activityDefinitions[selection] = activityDefinition{}
	t.Cleanup(func() { delete(activityDefinitions, selection) })
	if _, supported := core.admittedEntrySelection(); supported {
		t.Fatal("strike without authored category metadata was admitted")
	}
}
