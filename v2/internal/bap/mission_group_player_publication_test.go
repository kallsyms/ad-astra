package bap

import (
	"context"
	"reflect"
	"testing"
)

func destinationGuestPlayerFixture(t *testing.T, selection DirectorSelection, slot int) (*Session, SelectedAccountRequest) {
	t.Helper()
	token := [8]byte{7: 9}
	join := SelectedAccountJoin{ServiceToken: 9, Identity: SelectedAccountJoinIdentity{AccountKey: 11, CharacterKey: 77, ConnectionIdentity: 33}}
	body, err := join.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	req := NewSelectedAccountRequest(token, SAJoinRequest, body, 0)
	s := &Session{role: "activity", serviceToken: token}
	if _, err := s.admitSelectedAccountCore(context.Background(), req, selection); err != nil {
		t.Fatal(err)
	}
	core := s.selectedCore
	core.MissionGroupSlot = slot
	core.Membership.Slots[slot] = core.Membership.Slots[0]
	host := join
	host.Identity.AccountKey, host.Identity.CharacterKey = 22, 88
	core.Membership.Slots[0] = newSelectedAccountGroup(host)
	mask := uint32(1) | uint32(1)<<slot
	core.Membership.Counters[0], core.Membership.Counters[1] = &mask, &mask
	core.Published, core.ClientSceneInitialized = true, true
	s.towerBubble.admittedGroup, s.towerBubble.localGroup = true, slot
	s.towerBubble.current = &bubbleReference{Index: core.Definition.InitialInsertion, Ordinal: core.Definition.InitialInsertion}
	return s, req
}

func destinationPlayerObservation(t *testing.T, req SelectedAccountRequest, key StorySensorKey, player PlayerSensorState) SelectedAccountRequest {
	t.Helper()
	var w SchemaBitWriter
	w.WriteUint(0, 10)
	w.WriteBit(true)
	w.WriteUint(uint64(key.Key), 32)
	w.WriteUint(uint64(key.Variant+1), 7)
	w.WriteUint(uint64(key.Index+32768), 16)
	w.WriteBit(true)
	if err := player.write(&w); err != nil {
		t.Fatal(err)
	}
	w.WriteUint(71, 32)
	w.WriteBit(false)
	return NewSelectedAccountRequest(req.ServiceToken, SAKind06, w.Bytes(), 0)
}

func TestMissionGroupPrimaryRefreshRetainsOwnGuestPlayerFeedback(t *testing.T) {
	for _, test := range []struct {
		name      string
		selection DirectorSelection
		slot      int
	}{{"campaign-guest1", darkWithinActivity, 1}, {"campaign-guest2", darkWithinActivity, 2}, {"social-offset", reefActivity, 1}} {
		t.Run(test.name, func(t *testing.T) {
			s, req := destinationGuestPlayerFixture(t, test.selection, test.slot)
			core := s.selectedCore
			guestKey := core.primaryPlayerSensorKey()
			hostKey := StorySensorKey{core.Admission.Registry, 12, core.Admission.FirstPlayer}
			retained := initialPlayerSensorState(77)
			retained.ObjectTokens, retained.Unknown44 = []uint32{9, 10}, 1
			host := initialPlayerSensorState(88)
			host.LevelMetric = 4.5
			core.MissionAuthority[guestKey] = missionPlayerState{retained}
			core.MissionAuthority[hostKey] = missionPlayerState{host}
			observed := initialPlayerSensorState(0)
			observed.Core = PlayerCore{ContentOrdinal: core.Definition.InitialInsertion >> 3, DefinitionHash: EmptyDefinitionHash, Unknown08: true, Unknown09: true, Unknown0A: true}
			observed.LevelMetric, observed.Adjustments = 17.5, []PlayerAdjustment{{Unknown00: 3, Unknown04: 7}}
			observed.Unknown38, observed.Unknown39, observed.Unknown3A = true, false, true
			observed.ObjectTokens = []uint32{999} // Sensed ownership fields cannot replace authority.
			if _, err := s.destinationCoreSensorFeedback(destinationPlayerObservation(t, req, guestKey, observed)); err != nil {
				t.Fatal("own guest observation rejected", err)
			}
			rows, err := s.destinationCoreSensorSnapshot(req)
			if err != nil || len(rows) != 1 {
				t.Fatal("guest refresh did not publish a scene", err)
			}
			records, err := readInitialSensorRecords(rows[0].Body)
			if err != nil {
				t.Fatal(err)
			}
			player, err := parsePlayerSensorRecord(records[guestKey])
			if err != nil || player.Authority == nil {
				t.Fatal("guest player omitted from refresh", err)
			}
			if player.Reset || player.Sense != nil || player.Authority.CharacterKey != 77 || player.Authority.Core != observed.Core || player.Authority.LevelMetric != observed.LevelMetric || !reflect.DeepEqual(player.Authority.Adjustments, observed.Adjustments) || player.Authority.Unknown38 != observed.Unknown38 || player.Authority.Unknown39 != observed.Unknown39 || player.Authority.Unknown3A != observed.Unknown3A {
				t.Fatal("refresh lost the guest's Ready/Started or live shared fields")
			}
			if !reflect.DeepEqual(player.Authority.ObjectTokens, retained.ObjectTokens) || player.Authority.Unknown44 != retained.Unknown44 {
				t.Fatal("sensed fields replaced guest-owned authoritative state")
			}
			other, err := parsePlayerSensorRecord(records[hostKey])
			if err != nil || other.Authority == nil || other.Authority.CharacterKey != 88 || other.Authority.Core != host.Core || other.Authority.LevelMetric != host.LevelMetric {
				t.Fatal("guest refresh overwrote the host's player slot", err)
			}
		})
	}
}

func TestMissionGroupConfiguredDestinationStartupUsesOwnGuestReady(t *testing.T) {
	for _, selection := range []DirectorSelection{moonDarkBeyondActivity, marsExclusionZoneActivity, venusIshtarActivity} {
		t.Run(destinationCatalog(selection), func(t *testing.T) {
			useDestinationStartupProfileForTest(t, selection)
			s, _ := destinationGuestPlayerFixture(t, selection, 1)
			core := s.selectedCore
			if core.Startup == nil || core.Startup.definition == nil {
				t.Fatal("test did not exercise the configured destination startup")
			}
			hostKey := StorySensorKey{core.Admission.Registry, 12, core.Admission.FirstPlayer}
			ready := initialPlayerSensorState(0)
			ready.Core = PlayerCore{ContentOrdinal: core.Definition.InitialInsertion >> 3, DefinitionHash: EmptyDefinitionHash, Unknown08: true}
			core.Senses = map[StorySensorKey]StorySenseRecord{hostKey: {Sensor: hostKey, PlayerState: &ready, Sequence: 70}}
			if changed, err := core.advanceDestinationStartup(321); err != nil || changed || core.Startup.Lifetime.Phase != ActivityLifetimeInitial {
				t.Fatal("another player's Ready advanced the guest startup", err)
			}
			guestKey := core.primaryPlayerSensorKey()
			core.Senses[guestKey] = StorySenseRecord{Sensor: guestKey, PlayerState: &ready, Sequence: 71}
			if changed, err := core.advanceDestinationStartup(322); err != nil || !changed || core.Startup.Lifetime.Phase != ActivityLifetimeReady {
				t.Fatal("own guest Ready did not advance legacy startup", err)
			}
		})
	}
}
