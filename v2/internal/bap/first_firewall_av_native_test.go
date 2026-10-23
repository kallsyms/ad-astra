package bap

import (
	"encoding/hex"
	"encoding/json"
	"testing"
	"testing/synctest"

	"github.com/kallsyms/ad-astra/v2/internal/game"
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
	// Existing schema-span helper changes only the decoded map and serial.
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

func TestFirstFirewallAVNativeAdapterAdvancesOneExactFormation(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		fixture := loadDarkbladeTerminalFixture(t)
		source, err := hex.DecodeString(fixture.Frames[5].RequestBodyHex)
		if err != nil {
			t.Fatal(err)
		}
		incident, err := DecodeStoryIncident(source)
		if err != nil {
			t.Fatal(err)
		}
		report, err := DecodeCombatIncident(incident)
		if err != nil {
			t.Fatal(err)
		}
		serving := newRetailPresentationTrial(t, retailPresentationOptions{Kind: "first-firewall", Selection: firstFirewallSelection,
			Scenes: map[int]int32{1: 144}, OwnerCharacterKey: report.Context.Header.Subject.Key})
		if serving.activity.selection != firstFirewallSelection || serving.sessions[1].selectedCore.Selection != serving.activity.selection {
			t.Fatal("registered harness activity and selected primary disagree on launch identity")
		}
		if serving.activity.game.Snapshot().ActivityHash != firstFirewallSelection.ActivityHash {
			t.Fatal("registered native continuation lost its selected activity hash")
		}
		trial := &firewallAVTrial{t: t, serving: serving}
		trial.scene("bunker", 144)
		trial.send("activity.ready", nil)
		trial.defend()
		trial.sequence(firewallAVMusic, 0, []uint32{31})
		scenes, err := firstFirewallSpec().resolve()
		if err != nil {
			t.Fatal(err)
		}
		session := serving.sessions[1]
		sense := func(key StorySensorKey, generation, sequence uint32, vitality uint64, retired bool) {
			body := aKellRisingActorSense(t, key, generation, sequence, vitality, retired)
			writeMSBUintBits(body, 0, 10, uint64(session.restorationWire().sensorEpoch)<<1)
			trial.nativeInput(NewSelectedAccountRequest(session.serviceToken, SAKind06, body, 0))
		}
		for kind, group := range game.FirstFirewallWaveCohorts()[0] {
			var bindings []resolvedStrikeBinding
			for _, name := range group.Actors {
				for _, binding := range scenes[136].bindings {
					if binding.ID == name {
						bindings = append(bindings, binding)
					}
				}
			}
			if len(bindings) != len(group.Actors) {
				t.Fatal("formation lost a source binding")
			}
			for _, binding := range bindings {
				actor := session.selectedCore.MissionAuthority[binding.key].(ActorSensorState)
				if !actor.Enabled || actor.Generation == nil {
					t.Fatal("source formation lacks published enabled authority")
				}
				sense(binding.key, *actor.Generation, 100, 14, false)
			}
			if kind == 0 {
				// The production collector must still refuse a foreign launch
				// identity. This is an explicit fixture control, not a new policy.
				serving.activity.selection = DirectorSelection{}
				first := bindings[0]
				trial.nativeInput(firewallAVNativeTerminal(t, source, first.CombatantHash, first.MemberNameHash, 900))
				if collected := serving.activity.actorCohorts[group.ID]; collected != nil && len(collected.serials) != 0 {
					t.Fatal("foreign activity selection acquired a terminal receipt")
				}
				serving.activity.selection = firstFirewallSelection
			}
			for index, binding := range bindings {
				serial := uint32(1000 + kind*16 + index)
				request := firewallAVNativeTerminal(t, source, binding.CombatantHash, binding.MemberNameHash, serial)
				trial.nativeInput(request)
				trial.nativeInput(request) // One producer occurrence cannot count twice.
				actor := session.selectedCore.MissionAuthority[binding.key].(ActorSensorState)
				sense(binding.key, *actor.Generation, 101, 0, true)
				if index == 0 && serving.activity.game.Snapshot().State["wave"] != float64(0) {
					t.Fatal("a partial native terminal set cleared the whole formation")
				}
			}
		}
		state := serving.activity.game.Snapshot().State
		if state["wave"] != float64(1) || state["phase"] != "waves" {
			t.Fatal("nine source-native lifetimes/unique terminals failed to release formation2", state)
		}
		stored, err := serving.main.server.Store.LoadGameState(serving.ctx, serving.activity.id)
		if err != nil {
			t.Fatal(err)
		}
		var persisted game.Snapshot
		if err := json.Unmarshal(stored, &persisted); err != nil || persisted.ActivityHash != firstFirewallSelection.ActivityHash || persisted.Activity != "first-firewall" {
			t.Fatal("persisted mission identity differs from admitted native selection", persisted.Activity, persisted.ActivityHash, err)
		}
		trial.sequence(firewallAVMusic, 0, []uint32{31})
	})
}
