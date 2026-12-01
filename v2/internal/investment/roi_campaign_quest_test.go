package investment

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestROICampaignInstalledOrderAndNativeNamespaces(t *testing.T) {
	// Independent public parent setItemHashes and native parent808019e0 stages.
	hashes := []uint32{3731538857, 581887669, 2555403513, 1484598280, 3345400587, 3021092578, 991959023, 3345400586, 2653973253, 2555403515, 1176783853, 3021092579, 3345400585}
	stages := []int32{100, 200, 300, 400, 500, 600, 700, 900, 1000, 1100, 1200, 1300, 1400}
	steps := ROICampaignQuestSteps()
	if len(steps) != len(hashes) {
		t.Fatal("installed campaign step count changed")
	}
	for index, hash := range hashes {
		step := steps[index]
		definition, known := APIItemByHash(hash)
		native, found := OrbisQuestByPublicHash(hash)
		wire, installed := OrbisItemIndex(hash)
		if !known || !found || !installed || definition.Hash != hash || wire != int16(8462+index) || step.NativeIndex != wire || step.Stage != stages[index] || native.Objectives[0].Selector != int16(1474+index) {
			t.Fatalf("step %d crossed a source namespace", index)
		}
		if _, known := PS3ItemRawKind(hash); known {
			t.Fatal("Orbis-only definition acquired a PS3 compact index")
		}
		if definition.RawKind == uint16(wire)|0x8000 {
			t.Fatal("canonical persistence identity accidentally equals native wire index")
		}
	}
	if steps[3].Objective.Target != 3 || steps[3].Vendor != nil || steps[3].ActivityHash != 0 {
		t.Fatal("three distinct brazier interactions became a vendor or mission completion")
	}
	if binding := steps[12].Vendor; binding == nil || binding.VendorIndex != 121 || binding.EventIndex != 2 || binding.SaleIndex != -1 {
		t.Fatal("final Tyra dialog differs from installed native tuple")
	}
	legacy, known := APIItemByRawKind(39129)
	if !known || legacy.Hash == 1623420384 {
		t.Fatal("native sword compact index replaced the legacy Petra quest kind")
	}
}

func TestROICampaignRequiresIndependentNativeScalarBaseline(t *testing.T) {
	if values, err := OrbisCharacterNativeValues(`{"native_values":[1,2,3]}`); err != nil || values != nil {
		t.Fatal("PS3 scalar baseline was reinterpreted as Orbis", values, err)
	}
	if _, err := OrbisCharacterNativeValues(`{"orbis_native_values":[1,2,3]}`); err == nil {
		t.Fatal("partial vector accepted for fixed native field12")
	}
	baseline := make([]int32, NativeValueEntryCount)
	baseline[17], baseline[ROICampaignScalarSlot] = 777, 900
	raw, _ := json.Marshal(map[string]any{"orbis_native_values": baseline})
	actual, err := OrbisCharacterNativeValues(string(raw))
	if err != nil || !reflect.DeepEqual(actual, baseline) {
		t.Fatal("qualified native vector changed", err)
	}
}
