package bap

import (
	"testing"
)

func gateLordAVKey(t *testing.T, registry uint32, family int, name string) StorySensorKey {
	t.Helper()
	key, err := (storySensorCommand{Role: 1, Registry: registry, Family: family, Name: name}).sensorKey("eye-of-a-gate-lord")
	if err != nil {
		t.Fatal(err)
	}
	return key
}

func gateLordAVEarnedCampus(t *testing.T) *earnedCheckpointTrial {
	t.Helper()
	trial := newEarnedCheckpointTrial(t, eyeGateLordDefinition(), eyeGateLordSpec())
	trial.send("strike.scene.ready", map[string]any{"id": "citadel"})
	trial.send("strike.squad", map[string]any{"name": "conflux-guards", "generation": 4, "authorityGeneration": 4,
		"quota": []int{1, 2}, "consumedByTemplate": []int{1, 2}})
	trial.send("strike.interaction", map[string]any{"name": "scan-node", "token": gateLordScanToken, "serial": 2, "authorityGeneration": 4})
	return trial
}

func gateLordAVNativeTerminal(t *testing.T, source []byte, actor gateLordFixedActor, serial uint32) SelectedAccountRequest {
	t.Helper()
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
	writeMSBUintBits(incident.Payload, combatantOffset, 32, uint64(actor.Combatant))
	writeMSBUintBits(incident.Payload, memberOffset, 32, uint64(actor.Member))
	report, err := DecodeCombatIncident(incident)
	if err != nil || !authoredStrikeOrdinaryActorKillReport(incident, report) ||
		*report.Victim.Identity.CombatantNameHash != actor.Combatant || *report.Victim.Unknown10 != actor.Member {
		t.Fatal("source identity failed complete native decoding", err)
	}
	raw, err := incident.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	return risingTideEncodeTerminalContext(t, raw, actor.Map, serial)
}
