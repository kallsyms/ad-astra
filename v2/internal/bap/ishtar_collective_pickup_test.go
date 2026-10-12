package bap

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"testing"
)

func TestIshtarCollectiveCapturedCorePickupMatchesInstalledTarget(t *testing.T) {
	data, err := os.ReadFile("testdata/ishtar-core-pickup.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Frame      int    `json:"frame"`
		Connection int    `json:"connection"`
		Inner      string `json:"inner_hex"`
		SHA256     string `json:"inner_sha256"`
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	body, err := hex.DecodeString(fixture.Inner)
	if err != nil {
		t.Fatal(err)
	}
	hash := sha256.Sum256(body)
	if fixture.Frame != 13088 || fixture.Connection != 2 || len(body) != 78 ||
		hex.EncodeToString(hash[:]) != fixture.SHA256 {
		t.Fatal("actual complete owned Ishtar pickup fixture changed")
	}
	incident, err := DecodeStoryIncident(body)
	if err != nil {
		t.Fatal(err)
	}
	pickup, err := DecodeLootPickupIncident(incident)
	if err != nil {
		t.Fatal(err)
	}
	if pickup.Target != ishtarCorePickupToken || pickup.MapBubble != 10 ||
		pickup.Header.Serial != 0x534ddbcc || !pickup.ownedBy(0x2000000011f35ec8) ||
		pickup.Position != [3]float32{-223.124755859375, -704.749755859375, 16.233062744140625} {
		t.Fatal("pickup no longer matches independent184 decode", pickup)
	}
	if _, err := DecodeCollectibleIncident(incident); err == nil {
		t.Fatal("core pickup acquired generic collectible reward applicability")
	}
	if ishtarFixture(t).word(t, "80fec241", 492+0x50) != pickup.Target {
		t.Fatal("actual core Target differs from installed F35 definition+50")
	}
}

func TestIshtarCollectiveCorePickupKeepsPrimaryAuthorityAndWorldReporter(t *testing.T) {
	spec := ishtarCollectiveSpec()
	scenes, err := spec.resolve()
	if err != nil {
		t.Fatal(err)
	}
	key := StorySensorKey{ishtarMission, 35, 6}
	binding, found := scenes[80].bindings[key]
	if !found || binding.ID != "core_pickup" || binding.sourceRole() != 1 || binding.ReportRole != 2 ||
		binding.Catalog != "" || binding.PickupToken != ishtarCorePickupToken {
		t.Fatal("core binding changed controller authority or report scope", binding)
	}
	world := &selectedAccountCore{Catalog: "venus_world", Selection: ishtarCollectiveSelection,
		Role: SelectedAccountCurrentWorldStream}
	if spec.adapter().WorldSceneRole(world, 80) != 2 || spec.adapter().WorldSceneRole(world, 168) != 0 {
		t.Fatal("public pickup reporter was detached or borrowed private Campus")
	}
	for _, stage := range []struct {
		name    string
		enabled bool
	}{{"cyclops", true}, {"collect_core", true}, {"campus", false}} {
		commands, err := ishtarCollectivePopulation(stage.name)
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, command := range commands {
			if command.Family != 35 {
				continue
			}
			state, ok := command.State.(LootSensorState)
			actualKey, err := command.sensorKey("ishtar-collective")
			if err != nil || actualKey != key || command.Role != 1 || !ok ||
				state.Enabled != stage.enabled || state.Unknown0C != 0 || state.Source != nullSensorReference() {
				t.Fatal("phase fabricated a loot count, generation or authority", stage.name, command)
			}
			found = true
		}
		if !found {
			t.Fatal("phase omitted owned loot authority", stage.name)
		}
	}
}
