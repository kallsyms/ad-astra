package bap

import (
	"encoding/hex"
	"math"
	"testing"
	"testing/synctest"

	"github.com/kallsyms/ad-astra/internal/bapwire"
)

// Counterfactual inputs use the independently established native collectible
// layout and Darkblade terminal schema. Only mission identity/map/serial fields
// change. These are not original retail240 packets.
func shadowAVChestRequest(t *testing.T, session *Session, target uint32) SelectedAccountRequest {
	t.Helper()
	owner := session.selectedCore.Join.Identity.CharacterKey
	var writer SchemaBitWriter
	if err := (SensorIncidentHeader{Serial: 800, Subject: IncidentSubject{Kind: 1, Key: owner}}).write(&writer); err != nil {
		t.Fatal(err)
	}
	writer.WriteUint(0, 25)
	writer.WriteBit(false)
	writer.WriteBit(false)
	writer.WriteBit(false)
	writer.WriteUint(1, 2)
	for range 3 {
		writer.WriteUint(uint64(EmptyDefinitionHash), 32)
	}
	writer.WriteUint(owner, 64)
	writer.WriteUint(3, 6)
	writer.WriteUint(0, 64)
	writer.WriteUint(1, 3)
	writer.WriteUint(1, 2)
	writer.WriteUint(0, 64)
	writer.WriteUint(uint64(target), 32)
	for _, v := range []float32{-143.3568878, -512.9852905, 512.2797241} {
		writer.WriteUint(uint64(math.Float32bits(v)), 32)
	}
	writer.WriteUint(0x80000001, 32)
	if writer.BitLen() != 588 {
		t.Fatal("collectible layout extent changed", writer.BitLen())
	}
	incident := StoryIncident{Events: []uint16{incidentCollectibleInteraction}, Payload: writer.Bytes()}
	if _, err := DecodeCollectibleIncident(incident); err != nil {
		t.Fatal(err)
	}
	body, err := incident.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	return NewSelectedAccountRequest(session.serviceToken, SAIncident, body, 0)
}
func shadowAVWizardRequest(t *testing.T, serial uint32, combatant uint32) SelectedAccountRequest {
	t.Helper()
	fixture := loadDarkbladeTerminalFixture(t)
	for _, frame := range fixture.Frames {
		if frame.RequestKind != SAIncident {
			continue
		}
		source, err := hex.DecodeString(frame.RequestBodyHex)
		if err != nil {
			t.Fatal(err)
		}
		incident, err := DecodeStoryIncident(source)
		if err != nil {
			t.Fatal(err)
		}
		reader := newBubbleReader(incident.Payload)
		readCombatContext(reader)
		readCombatActor(reader)
		reader.u(3)
		if !reader.bit() {
			t.Fatal("independent victim identity absent")
		}
		offset := reader.Position
		writeMSBUintBits(incident.Payload, offset, 32, uint64(combatant))
		raw, err := incident.Marshal()
		if err != nil {
			t.Fatal(err)
		}
		return risingTideEncodeTerminalContext(t, raw, 1, serial)
	}
	t.Fatal("independent terminal fixture absent")
	return SelectedAccountRequest{}
}
func shadowAVQuotaRequest(t *testing.T, session *Session, generation, sequence uint32, consumed int32) SelectedAccountRequest {
	t.Helper()
	schemas, err := loadSensedSchemas()
	if err != nil {
		t.Fatal(err)
	}
	var writer SchemaBitWriter
	writer.WriteUint(uint64(session.restorationWire().sensorEpoch)<<1, 10)
	writer.WriteBit(true)
	writer.WriteUint(uint64(shadowAVWizards.Key), 32)
	writer.WriteUint(2, 7)
	writer.WriteUint(uint64(shadowAVWizards.Index+32768), 16)
	writer.WriteBit(true)
	// Same native F1 schema and quota framing as the independent Nexus cohort
	// fixtures. This deliberately supplies a fresh generation then its terminal.
	fields := bapwire.SchemaFields{0: {Scalar: uint64(generation)}, 3: {Scalar: 1}, 6: {}, 7: {}, 8: {}, 9: {}, 10: {Fields: bapwire.SchemaFields{
		0: {Scalar: 1}, 1: {Array: &bapwire.SchemaArray{Count: 1, Entries: map[int]bapwire.SchemaFields{0: {0: {Scalar: uint64(uint32(consumed) ^ 0x80000000)}}}}},
	}}}
	if err := (bapwire.SchemaRecord{Schema: bapwire.SchemaID(schemas[1]), Fields: fields}).WriteTo(&writer); err != nil {
		t.Fatal(err)
	}
	writer.WriteUint(uint64(sequence), 32)
	writer.WriteBit(false)
	return NewSelectedAccountRequest(session.serviceToken, SAKind06, writer.Bytes(), 0)
}
func TestShadowCallAVNativeChestWizardAndQuotaContinuation(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newShadowAVTrial(t)
		session := trial.serving.sessions[1]
		trial.input(shadowAVWizardRequest(t, 901, 0xf1f5294a))
		if trial.serving.activity.game.Snapshot().State["wizardKills"] != float64(0) {
			t.Fatal("pre-chest death credited")
		}
		trial.input(shadowAVChestRequest(t, session, 0xb2033054))
		if trial.serving.activity.game.Snapshot().State["phase"] != "ascent" {
			t.Fatal("foreign chest credited")
		}
		trial.input(shadowAVChestRequest(t, session, 0xb2033053))
		if trial.serving.activity.game.Snapshot().State["phase"] != "wizards" {
			t.Fatal("native owned chest did not admit final encounter")
		}
		trial.music(2)
		generation := trial.generation()
		trial.input(shadowAVQuotaRequest(t, session, generation, 1, 0))
		trial.input(shadowAVWizardRequest(t, 902, 0xf1f5294b))
		trial.input(shadowAVWizardRequest(t, 903, 0xf1f5294a))
		trial.input(shadowAVWizardRequest(t, 903, 0xf1f5294a))
		trial.input(shadowAVWizardRequest(t, 904, 0xf1f5294a))
		trial.input(shadowAVQuotaRequest(t, session, generation, 2, 3))
		state := trial.serving.activity.game.Snapshot().State
		if state["wizardKills"] != float64(2) || state["completed"] == true {
			t.Fatal("native partial/duplicate/foreign continuation lost quota guard", state)
		}
		squad := state["squads"].(map[string]any)["wizards"].(map[string]any)
		if squad["cleared"] != true || squad["authorityGeneration"] != float64(generation) {
			t.Fatal("native same-generation quota was not admitted", squad)
		}
		// The third unique decoder-boundary event completes the same serving path;
		// DB transactions have separate original-ownership/idempotence regressions.
		trial.declaredKill("third-after-native-boundary")
		trial.music(4)
	})
}

func TestShadowCallAVFloorUsesCommittedControllerWithPendingPublication(t *testing.T) {
	for _, which := range []string{"unwritten enable", "unrelated pending sequence"} {
		t.Run(which, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				trial := newShadowAVTrial(t)
				a := trial.serving.activity
				session := trial.serving.sessions[1]
				floor := func(enabled bool) []storySensorCommand {
					return []storySensorCommand{{Role: 1, Registry: shadowCallSpire, Name: "pt_floor00_start", Family: 29, State: TriggerInitialState{Enabled: enabled}}}
				}
				if which == "unwritten enable" {
					if err := a.projectStoryCommands(trial.serving.ctx, "floor-off", floor(false)); err != nil {
						t.Fatal(err)
					}
				}
				trial.serving.connections[1].fail.Store(true)
				id := "pending/" + which
				commands := floor(true)
				if which == "unrelated pending sequence" {
					commands = []storySensorCommand{primarySequenceCommand(0xbe7daf71, "cdm_hel_010_010_seq", 0)}
				}
				if err := a.projectStoryCommands(trial.serving.ctx, id, commands); err == nil {
					t.Fatal("control did not withhold actual write")
				}
				request := gateLordOptionalTriggerRequest(t, session, shadowAVFloor, 700)
				a.mu.Lock()
				err := a.input(trial.serving.ctx, session, request)
				a.cancelMissionDeadline()
				a.mu.Unlock()
				stage := a.game.Snapshot().State["musicStage"]
				if which == "unwritten enable" && (stage != float64(1) || err != nil) {
					t.Fatal("planned enable admitted event", stage, err)
				}
				if which == "unrelated pending sequence" && stage != float64(2) {
					t.Fatal("unrelated pending output suppressed committed floor", stage, err)
				}
				trial.serving.connections[1].fail.Store(false)
				if err := a.projectStoryCommands(trial.serving.ctx, id, commands); err != nil {
					t.Fatal(err)
				}
				if err := a.drain(trial.serving.ctx); err != nil {
					t.Fatal(err)
				}
				a.cancelMissionDeadline()
				trial.floor(701)
				trial.music(2)
				t.Logf("%s: actual failed write refused/retained correct controller; final F11[2] published", which)
			})
		})
	}
}
