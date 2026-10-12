package bap

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"testing"
)

func TestLastArrayFinishApproachMatchesActualOwnedIncidentAndSource(t *testing.T) {
	data, err := os.ReadFile("testdata/last-array-finish-approach.json")
	if err != nil {
		t.Fatal(err)
	}
	var captured struct {
		Frame  int
		Body   string `json:"schema_body_hex"`
		SHA256 string `json:"schema_body_sha256"`
	}
	if err := json.Unmarshal(data, &captured); err != nil {
		t.Fatal(err)
	}
	body, err := hex.DecodeString(captured.Body)
	if err != nil {
		t.Fatal(err)
	}
	hash := sha256.Sum256(body)
	if captured.Frame != 9639 || len(body) != 53 || hex.EncodeToString(hash[:]) != captured.SHA256 {
		t.Fatal("actual pre-defense approach fixture changed")
	}
	incident, err := DecodeStoryIncident(body)
	if err != nil {
		t.Fatal(err)
	}
	trigger, err := DecodeTriggerIncident(incident)
	if err != nil || !trigger.ownedBy(0x2000000011f35ec8) || trigger.Header.Serial != 1354288194 ||
		trigger.Sensor != (SensorReference{lastArrayMission, 29, 23}) {
		t.Fatal("captured console approach does not name the owned finish controller", trigger, err)
	}
	source := lastArrayFixture(t).raw(t, "80cb8c41")
	root := int(lastArrayRawWord(t, source, 12)) + 12
	if lastArrayRawWord(t, source, root-4) != 0x80800360 ||
		lastArrayRawWord(t, source, root+0x24) != lastArrayMission ||
		lastArrayRawWord(t, source, root+0x28) != 0x1d000017 ||
		lastArrayRawWord(t, source, root+0x6c) != lastArrayMission ||
		lastArrayRawWord(t, source, root+0x70) != 0x3a000021 {
		t.Fatal("installed finish trigger lost its exact Family58 console volume")
	}
	scenes, err := lastArraySpec().resolve()
	if err != nil {
		t.Fatal(err)
	}
	binding := scenes[72].bindings[StorySensorKey{lastArrayMission, 29, 23}]
	if binding.ID != "finish_approach" || binding.sourceRole() != 1 || binding.ReportRole != 0 || binding.InteractionToken != 0 {
		t.Fatal("actual primary approach became another interaction or world authority", binding)
	}
}

func TestLastArrayFinishTriggerArmsOnlyAfterDefenseAndDisarmsOnCompletion(t *testing.T) {
	scene, err := destinationPackageScene("last-array", 72)
	if err != nil {
		t.Fatal(err)
	}
	core := &selectedAccountCore{Catalog: "last-array", Selection: lastArraySelection,
		Role: SelectedAccountPrimaryStream, Definition: lastArrayDefinition().Global}
	if err := lastArraySpec().adapter().InitializeScene(core, scene); err != nil {
		t.Fatal(err)
	}
	key := StorySensorKey{lastArrayMission, 29, 23}
	if state, ok := core.MissionAuthority[key].(TriggerInitialState); !ok || state.Enabled {
		t.Fatal("cold Array consumed return approach before defense", state)
	}
	for _, phase := range []string{"station", "terminal", "wave_1", "wave_2", "wave_3", "finish", "finished"} {
		commands, err := lastArrayPopulation(phase)
		if err != nil {
			t.Fatal(err)
		}
		for range 2 {
			records := missionPolicyRecords(t, core, commands)
			state, ok := core.MissionAuthority[key].(TriggerInitialState)
			if !ok || state.Enabled != (phase == "finish") || records[key].Bits != 35 {
				t.Fatal("phase did not publish the typed return-trigger gate", phase, state, records[key])
			}
			if phase != "finish" {
				continue
			}
			for _, command := range commands {
				if tokens := command.PlayerTokens; tokens != nil && len(*tokens) != 0 {
					t.Fatal("return approach requires an invented second interaction token", command)
				}
				if object, ok := command.State.(ObjectInitialState); ok && object.Enabled {
					t.Fatal("return phase enabled another Ghost deployment", command)
				}
			}
		}
	}
}
