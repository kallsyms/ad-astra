package bap

import (
	"encoding/hex"
	"encoding/json"
	"os"
	"reflect"
	"testing"
)

// This is the complete captured C06 from the real four-second Square hold,
// including its native sensor identity and dynamic interaction getter. The
// positive handler test sends these bytes unchanged after normal admission.
func capturedLastRitesCoffinACK(t *testing.T) []byte {
	t.Helper()
	data, err := os.ReadFile("testdata/last-rites-coffin-ack-native.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Frame     int    `json:"frame"`
		InnerHex  string `json:"safe_inner_hex"`
		OuterHash string `json:"outer_sha256"`
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	if fixture.Frame != 2251 || fixture.OuterHash != "66fad2ef8e384f04fe142fa7121017f918979f560a98be8b446dabef82980289" {
		t.Fatal("native coffin fixture provenance changed")
	}
	body, err := hex.DecodeString(fixture.InnerHex)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := DecodeStorySense(body)
	if err != nil || len(decoded.Records) != 1 {
		t.Fatal("complete native coffin C06 refused", err)
	}
	record := decoded.Records[0]
	object, ok := record.ObjectState()
	interaction, present := object.Interaction()
	if !ok || !present || record.Sensor != (StorySensorKey{lastRitesMission, 4, 34}) ||
		record.Sequence != 2 || object.Generation != 1 || !object.HasLiveEntity ||
		object.SelectedPlacement != 0 || object.UsedPlacements != [2]uint32{1, 0} ||
		!interaction.Active || interaction.Revision != 1 {
		t.Fatal("canonical native coffin acknowledgement differs", record)
	}
	return body
}

func TestLastRitesCapturedCoffinACKStartsSurvivalOnce(t *testing.T) {
	t.Parallel()
	body := capturedLastRitesCoffinACK(t)
	trial := newLastRitesInputTrial(t)
	earnLastRitesFuneralInput(t, trial)
	key := StorySensorKey{lastRitesMission, 4, 34}
	demand := trial.core.MissionAuthority[key].(ObjectInitialState)
	assertLastRitesCoffinEligibility(t, demand, true)
	if demand.Generation != 1 || demand.Arguments[0].Filter.Field2 != 1 {
		t.Fatal("normal publication differs from actual native allocation", demand)
	}
	trial.advance(NewSelectedAccountRequest(trial.primary.serviceToken, SAKind06, body, 0))
	after := trial.activity.game.Snapshot()
	if after.State["phase"] != "survive" || after.State["coffinScanned"] != true ||
		after.State["huskDelivered"] != true || after.State["survivalDeadline"] == nil ||
		after.State["completed"] == true {
		t.Fatal("real object acknowledgement did not begin independent survival", after)
	}
	trial.advance(NewSelectedAccountRequest(trial.primary.serviceToken, SAKind06, body, 0))
	if !reflect.DeepEqual(after, trial.activity.game.Snapshot()) {
		t.Fatal("duplicate native acknowledgement changed state or timer")
	}
}

func TestLastRitesCoffinACKRejectsOtherObjectPlacementAndStaleValues(t *testing.T) {
	t.Parallel()
	original := capturedLastRitesCoffinACK(t)
	for _, test := range []struct {
		name   string
		change func(*StorySenseRecord)
	}{
		{"other object", func(record *StorySenseRecord) { record.Sensor.Index = 31 }},
		{"other placement", func(record *StorySenseRecord) { record.Counter = 1 }},
		{"old generation", func(record *StorySenseRecord) { record.State = 0 }},
		{"missing live entity", func(record *StorySenseRecord) { record.Enabled = false }},
		{"zero sequence", func(record *StorySenseRecord) { record.Sequence = 0 }},
		{"old interaction revision", func(record *StorySenseRecord) { record.Values[0].Integers[0] = 0 }},
		{"inactive interaction", func(record *StorySenseRecord) { record.Values[0].Bool = false }},
		{"missing interaction getter", func(record *StorySenseRecord) { record.Values = nil }},
		{"duplicate interaction getter", func(record *StorySenseRecord) { record.Values = append(record.Values, record.Values[0]) }},
	} {
		t.Run(test.name, func(t *testing.T) {
			trial := newLastRitesInputTrial(t)
			earnLastRitesFuneralInput(t, trial)
			decoded, err := DecodeStorySense(original)
			if err != nil {
				t.Fatal(err)
			}
			record := decoded.Records[0]
			test.change(&record)
			body := carryRecoverySenseBatch(record)
			trial.advance(NewSelectedAccountRequest(trial.primary.serviceToken, SAKind06, body, 0))
			state := trial.activity.game.Snapshot().State
			if state["phase"] != "funeral" || state["coffinScanned"] == true || state["survivalDeadline"] != nil {
				t.Fatal("unqualified object observation acquired coffin credit", state)
			}
		})
	}
}

func TestLastRitesCoffinACKCannotReplaceCarryOrColdAdmission(t *testing.T) {
	t.Parallel()
	body := capturedLastRitesCoffinACK(t)
	for _, test := range []struct {
		name string
		open func(*testing.T) lastRitesInputTrial
	}{
		{"never Started", func(t *testing.T) lastRitesInputTrial { return newLastRitesAbyssAdmissionTrial(t, false) }},
		{"no Husk deposit", newLastRitesInputTrial},
	} {
		t.Run(test.name, func(t *testing.T) {
			trial := test.open(t)
			request := NewSelectedAccountRequest(trial.primary.serviceToken, SAKind06, body, 0)
			if test.name == "never Started" {
				// Normal ingress refuses a Lens observation before the source
				// scene is admitted. Require that exact existing refusal; a
				// transport, decoder or publication error is not this negative.
				err := trial.primary.handleGeneratedStory(t.Context(), request)
				if err == nil || err.Error() != "destination observation outside current authored resource scope" {
					t.Fatal("unadmitted coffin observation did not fail closed", err)
				}
			} else {
				trial.advance(request)
			}
			state := trial.activity.game.Snapshot().State
			if state["huskDelivered"] == true || state["coffinScanned"] == true || state["survivalDeadline"] != nil {
				t.Fatal("future coffin acknowledgement skipped ordinary mission admission", state)
			}
		})
	}
}
