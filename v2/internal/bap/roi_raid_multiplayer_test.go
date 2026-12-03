package bap

import "testing"

func roiRaidTwoAdmittedPlayers(t *testing.T) (*activityInstance, *Session, *activityInstance, *Session) {
	t.Helper()
	return roiRaidTwoAdmittedPlayersInPhase(t, "foundry")
}

func roiRaidTwoAdmittedPlayersInPhase(t *testing.T, phaseName string) (*activityInstance, *Session, *activityInstance, *Session) {
	t.Helper()
	host, primary := roiRaidInputFixture(t, phaseName)
	guest, other := roiRaidInputFixture(t, phaseName)
	guest.game = host.game
	room := &missionReplicationRoom{primary: true, host: primary,
		streams: map[*Session]int{}, cores: map[*Session]*selectedAccountCore{}}
	room.state.Counters[0], room.state.Counters[1] = resourcePointer(uint32(3)), resourcePointer(uint32(3))
	group := &missionGroup{host: host, participants: []*activityInstance{host, guest},
		admitted: map[*activityInstance]bool{host: true, guest: true},
		mains:    map[*activityInstance]*Session{}, rooms: map[string]*missionReplicationRoom{"primary": room}}
	for slot, view := range []*activityInstance{host, guest} {
		session := []*Session{primary, other}[slot]
		core := session.selectedCore
		observed := core.Senses[core.primaryPlayerSensorKey()]
		view.group, core.MissionGroup, core.MissionGroupSlot, core.MissionRoomKey = group, group, slot, "primary"
		view.owner = []string{"account/host", "account/guest"}[slot]
		core.Join.Identity.AccountKey = uint64(slot + 1)
		core.Join.Identity.CharacterKey = 0x12345678 + uint64(slot)
		core.combatAdmissionIdentity = missionCombatAdmissionIdentity(core.Join)
		observed.Sensor = core.primaryPlayerSensorKey()
		core.Senses[observed.Sensor] = observed
		group.mains[view] = &Session{activity: view}
		room.streams[session], room.cores[session] = slot, core
		room.state.Slots[slot] = newSelectedAccountGroup(core.Join)
	}
	_, phase, _ := roiRaidPhase(phaseName)
	for slot, view := range []*activityInstance{host, guest} {
		session := []*Session{primary, other}[slot]
		if err := view.roiRaidPlayerInput(t.Context(), session,
			SelectedAccountRequest{ServiceToken: session.serviceToken}, host.game.Snapshot().State, phase); err != nil {
			t.Fatal(err)
		}
	}
	return host, primary, guest, other
}

func TestROIRaidWorldOwnerCanResolveLivingGuestWhileItsOwnPlayerIsDead(t *testing.T) {
	host, primary, guest, other := roiRaidTwoAdmittedPlayers(t)
	host.checkpointLife.dead = true
	primary.selectedCore.Senses[primary.selectedCore.primaryPlayerSensorKey()].PlayerState.Core.Unknown0A = true
	state := host.game.Snapshot().State
	id, life, valid := host.roiRaidPlayerForCharacter(primary, other.selectedCore.Join.Identity.CharacterKey, state)
	if !valid || id != "0000000012345679" || life != 1 {
		t.Fatal("native simulator borrowed its own dead life or rejected the admitted guest", id, life, valid)
	}
	if _, _, valid := host.roiRaidCurrentPlayer(primary, state); valid {
		t.Fatal("world report permission revived the reporting player's personal actions")
	}
	if _, _, valid := host.roiRaidPlayerForCharacter(primary, 0x12345670, state); valid {
		t.Fatal("a native parent outside the authenticated roster became a player")
	}
	guest.checkpointLife.dead = true
	if _, _, valid := host.roiRaidPlayerForCharacter(primary, other.selectedCore.Join.Identity.CharacterKey, state); valid {
		t.Fatal("an admitted dead target borrowed a living personal mechanic")
	}
	guest.checkpointLife.dead = false
	other.selectedCore.Join.CorrelationID++
	other.selectedCore.combatAdmissionIdentity = missionCombatAdmissionIdentity(other.selectedCore.Join)
	if _, _, valid := host.roiRaidPlayerForCharacter(primary, other.selectedCore.Join.Identity.CharacterKey, state); valid {
		t.Fatal("replacement guest admission borrowed its predecessor's unobserved life")
	}
}

func TestROIRaidNativeParentResolutionRejectsDepartedOrColdGuest(t *testing.T) {
	host, primary, guest, other := roiRaidTwoAdmittedPlayers(t)
	state := host.game.Snapshot().State
	key := other.selectedCore.Join.Identity.CharacterKey
	other.selectedCore.Senses[other.selectedCore.primaryPlayerSensorKey()].PlayerState.Core.Unknown09 = false
	if _, _, valid := host.roiRaidPlayerForCharacter(primary, key, state); valid {
		t.Fatal("cold guest F12 admitted a personal native attachment")
	}
	other.selectedCore.Senses[other.selectedCore.primaryPlayerSensorKey()].PlayerState.Core.Unknown09 = true
	host.group.admitted[guest] = false
	if _, _, valid := host.roiRaidPlayerForCharacter(primary, key, state); valid {
		t.Fatal("native parent retained a departed participant's permissions")
	}
}
