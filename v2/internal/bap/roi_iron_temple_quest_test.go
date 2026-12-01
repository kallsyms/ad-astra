package bap

import (
	"encoding/json"
	"os"
	"testing"
)

func TestROITempleNormalNativeSocialAdmissionUsesInstalledTorchControllers(t *testing.T) {
	_, primary, _ := roiFilmTrial(t, roiIronTempleSelection)
	core := primary.selectedCore
	if primary.activity.game != nil || core.Catalog != roiIronTempleCatalog || core.Definition.InitialInsertion != 8 || core.Role != SelectedAccountPrimaryStream {
		t.Fatal("normal Temple entry borrowed a mission or cinematic adapter")
	}
	if _, err := core.buildDestinationSensorSnapshot(8, true, true); err != nil {
		t.Fatal("native social scene constructor", err)
	}
	scene, err := destinationPackageScene(roiIronTempleCatalog, 8)
	if err != nil {
		t.Fatal(err)
	}
	layout, err := destinationAdmissionLayout(scene)
	if err != nil || layout.Registry != 0x40aebf90 || layout.PlayerSlots != 30 || layout.FirstPlayer != 4 {
		t.Fatal("installed social membership layout changed", layout, err)
	}
	var contract struct {
		Torches []struct{ Slot int } `json:"torches"`
	}
	data, err := os.ReadFile("../../../progress_logs/ps4-port/iron-temple-contract.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &contract); err != nil || len(contract.Torches) != 3 {
		t.Fatal("independent placed Temple contract", err)
	}
	for _, torch := range contract.Torches {
		key := StorySensorKey{0x2d745a7a, 4, torch.Slot}
		state, ok := core.MissionAuthority[key].(ObjectInitialState)
		if !ok || !state.Enabled || state.Generation <= 0 || len(state.Arguments) != 1 || state.Arguments[0].Filter == nil {
			t.Fatal("source-declared torch not initialized", key, state)
		}
		filter := state.Arguments[0].Filter
		if filter.Field0 != ObjectFilterRequireExternal || filter.Reference != nil || filter.Field3 {
			t.Fatal("unowned quest enabled or pre-lit a torch", key, state)
		}
	}
}

func TestROITempleInteractionRequiresActualCurrentNativeActivation(t *testing.T) {
	// The hardware interaction fixture independently establishes the dynamic
	// getter shape. Keys/generation/revision below are explicit Temple fixtures;
	// they do not claim an observed PS4 held-interaction playthrough.
	body, err := os.ReadFile("testdata/interaction-object-sense.bin")
	if err != nil {
		t.Fatal(err)
	}
	update, err := DecodeStorySense(body)
	if err != nil || len(update.Records) != 1 {
		t.Fatal("hardware interaction fixture", err)
	}
	base := update.Records[0]
	base.Sensor, base.State, base.Sequence = StorySensorKey{roiTempleTorchRegistry, 4, 9}, 3, 7
	base.Values = []StoryValue{{Schema: 0x80802021, Bool: true, Integers: []int32{4}}}
	for _, negative := range []struct {
		name   string
		change func(*StorySenseRecord, *ObjectInitialState)
	}{
		{"different registry", func(r *StorySenseRecord, _ *ObjectInitialState) { r.Sensor.Key++ }},
		{"fire pit", func(r *StorySenseRecord, _ *ObjectInitialState) { r.Sensor.Index = 8 }},
		{"bell", func(r *StorySenseRecord, _ *ObjectInitialState) { r.Sensor.Index = 5 }},
		{"wrong family", func(r *StorySenseRecord, _ *ObjectInitialState) { r.Sensor.Variant = 29 }},
		{"zero sequence", func(r *StorySenseRecord, _ *ObjectInitialState) { r.Sequence = 0 }},
		{"old allocation", func(r *StorySenseRecord, _ *ObjectInitialState) { r.State-- }},
		{"missing bound entity", func(r *StorySenseRecord, _ *ObjectInitialState) { r.Enabled = false }},
		{"missing dynamic getter", func(r *StorySenseRecord, _ *ObjectInitialState) { r.Values = nil }},
		{"inactive acknowledgement", func(r *StorySenseRecord, _ *ObjectInitialState) { r.Values[0].Bool = false }},
		{"different revision", func(r *StorySenseRecord, _ *ObjectInitialState) { r.Values[0].Integers = []int32{3} }},
		{"server already active", func(_ *StorySenseRecord, d *ObjectInitialState) { d.Arguments[0].Filter.Field3 = true }},
		{"unowned quest", func(_ *StorySenseRecord, d *ObjectInitialState) {
			d.Arguments[0].Filter.Field0 = ObjectFilterRequireExternal
		}},
		{"unpublished disabled controller", func(_ *StorySenseRecord, d *ObjectInitialState) { d.Enabled = false }},
	} {
		t.Run(negative.name, func(t *testing.T) {
			record := base
			record.Values = append([]StoryValue(nil), base.Values...)
			demand := roiTempleTorchState(true, false, 4)
			demand.Generation = 3
			if !roiTempleInteractionWitness(record, demand) {
				t.Fatal("qualified native interaction fixture rejected")
			}
			negative.change(&record, &demand)
			if roiTempleInteractionWitness(record, demand) {
				t.Fatal("unqualified interaction became a lit brazier")
			}
		})
	}
}
