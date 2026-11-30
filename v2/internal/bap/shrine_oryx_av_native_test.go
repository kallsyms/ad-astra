package bap

import (
	"fmt"

	"slices"
	"testing"
)

// Independent Crota native terminal layout; only source179 identities/serial
// change. Encoded counterfactual input, not a retail Shrine packet claim.
func shrineOryxAVTerminal(t *testing.T, trial *shrineOryxAVTrial, combatant, member, serial uint32) SelectedAccountRequest {
	t.Helper()
	frame := loadFixtureBAPFrameForTest(t, "captures/rpcs3/analysis/20261007-crota-review/crota-terminal-kill-feedback.jsonl", MsgSelectedAccountReq, 2698)
	request, err := ParseSelectedAccountRequest(frame.Payload)
	if err != nil {
		t.Fatal(err)
	}
	incident, err := DecodeStoryIncident(request.Body)
	if err != nil {
		t.Fatal(err)
	}
	incident.Payload = slices.Clone(incident.Payload)
	for _, word := range [][2]uint32{{0x91f04fce, combatant}, {0x5cfe4c22, member}} {
		matches, offset := 0, 0
		for bit := 0; bit+32 <= len(incident.Payload)*8; bit++ {
			if readMSBUintBits(incident.Payload, bit, 32) == uint64(word[0]) {
				matches++
				offset = bit
			}
		}
		if matches != 1 {
			t.Fatal("independent native identity word not unique", fmt.Sprintf("%08x", word[0]), matches)
		}
		writeMSBUintBits(incident.Payload, offset, 32, uint64(word[1]))
	}
	writeMSBUintBits(incident.Payload, 0, 32, uint64(serial))
	report, err := DecodeCombatIncident(incident)
	if err != nil || report.Context.Header.Subject.Key != trial.sessions[1].selectedCore.Join.Identity.CharacterKey || report.Victim.Identity.CombatantNameHash == nil || *report.Victim.Identity.CombatantNameHash != combatant || report.Victim.Unknown10 == nil || *report.Victim.Unknown10 != member {
		t.Fatal("rebound native identities changed", err)
	}
	request.Body, err = incident.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	request.ServiceToken = trial.sessions[1].serviceToken
	return request
}
