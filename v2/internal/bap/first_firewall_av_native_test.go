package bap

import (
	"testing"
)

// Relocate only the victim identity and map/serial of the independent ordinary
// Darkblade terminal layout. These are encoded First Firewall test inputs,
// never an original260 client capture or an attribution to one identical Knight.
func firewallAVNativeTerminal(t *testing.T, source []byte, combatant, member, serial uint32) SelectedAccountRequest {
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

	return risingTideEncodeTerminalContext(t, raw, 17, serial)
}

func (trial *firewallAVTrial) nativeInput(request SelectedAccountRequest) {
	trial.t.Helper()
	session := trial.serving.sessions[1]
	if request.Kind == SAKind06 {
		if _, err := session.destinationCoreSensorFeedback(request); err != nil {
			trial.t.Fatal("actual accepted native feedback", err)
		}
	}
	activity := trial.serving.activity
	activity.mu.Lock()
	defer activity.mu.Unlock()
	if err := activity.input(trial.serving.ctx, session, request); err != nil {
		trial.t.Fatal("actual registered client-input adapter", err)
	}
}
