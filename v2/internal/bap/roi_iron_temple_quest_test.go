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
