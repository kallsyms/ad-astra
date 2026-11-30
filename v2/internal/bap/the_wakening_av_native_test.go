package bap

import (
	"encoding/hex"

	"testing"
)

func (trial *wakeningAVTrial) nativeActor(t *testing.T, index int, sequence uint32, retired bool) {
	t.Helper()
	session := trial.sessions[1]
	key := StorySensorKey{wakeningSelection, 2, index}
	actor := session.selectedCore.MissionAuthority[key].(ActorSensorState)
	if actor.Generation == nil || !actor.Enabled {
		t.Fatal("no published actor allocation", key)
	}
	vitality := uint64(14)
	if retired {
		vitality = 0
	}
	trial.native(t, NewSelectedAccountRequest(session.serviceToken, SAKind06, aKellRisingActorSense(t, key, *actor.Generation, sequence, vitality, retired), 0))
}

func wakeningAVWakerTerminal(t *testing.T, trial *wakeningAVTrial, serial uint32) SelectedAccountRequest {
	t.Helper()
	fixture := loadDarkbladeTerminalFixture(t)
	source, err := hex.DecodeString(fixture.Frames[5].RequestBodyHex)
	if err != nil {
		t.Fatal(err)
	}
	combatant, member := uint32(0xd0c26567), uint32(0xf1f5294a)
	incident, err := DecodeStoryIncident(source)
	if err != nil {
		t.Fatal(err)
	}
	reader := newBubbleReader(incident.Payload)
	readCombatContext(reader)
	readCombatActor(reader)
	reader.u(3)
	if !reader.bit() {
		t.Fatal("independent victim has no combatant identity")
	}
	combatantOffset := reader.Position
	reader.u(32)
	reader.u(3)
	reader.u(2)
	reader.u(6)
	reader.u(2)
	if reader.bit() {
		reader.u(32)
	}
	if !reader.bit() {
		t.Fatal("independent victim has no member identity")
	}
	memberOffset := reader.Position
	reader.u(32)
	if reader.err != nil {
		t.Fatal(reader.err)
	}
	writeMSBUintBits(incident.Payload, combatantOffset, 32, uint64(combatant))
	writeMSBUintBits(incident.Payload, memberOffset, 32, uint64(member))
	report, err := DecodeCombatIncident(incident)
	if err != nil || !authoredStrikeOrdinaryActorKillReport(incident, report) ||
		*report.Victim.Identity.CombatantNameHash != combatant || *report.Victim.Unknown10 != member {
		t.Fatal("counterfactual source identity failed complete typed decoding", err)
	}
	raw, err := incident.Marshal()
	if err != nil {
		t.Fatal(err)
	}

	request := risingTideEncodeTerminalContext(t, raw, 10, serial)
	request.ServiceToken = trial.sessions[1].serviceToken
	return request
}
