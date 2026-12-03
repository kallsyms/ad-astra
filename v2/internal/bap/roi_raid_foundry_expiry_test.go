package bap

import (
	"compress/gzip"
	"encoding/json"
	"os"
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestROIRaidFoundryExpiryPublishesActualFlagAndAuthoredDamageHolder(t *testing.T) {
	file, err := os.Open("../../../progress_logs/ps4-port/roi-raid-foundry-attached-source-v5.json.gz")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader, err := gzip.NewReader(file)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	var source struct {
		Flag struct {
			Identifier string `json:"identifier"`
		} `json:"expiry_flag"`
		Punishment struct {
			Holder   string `json:"holder"`
			Config   string `json:"config"`
			Entity   string `json:"entity"`
			Resource string `json:"damage_resource"`
			Kind     int    `json:"dispatch_kind"`
			Handler  string `json:"handler"`
		} `json:"authored_punishment"`
	}
	if err := json.NewDecoder(reader).Decode(&source); err != nil {
		t.Fatal(err)
	}
	if source.Flag.Identifier != "e2fbb5ec" || source.Punishment.Holder != "9248431d:24:77" ||
		source.Punishment.Config != "8179ee73" || source.Punishment.Entity != "8179ee96" ||
		source.Punishment.Resource != "8179eeed" || source.Punishment.Kind != 24 || source.Punishment.Handler != "00516160" {
		t.Fatal("independent installed expiry/damage source changed", source)
	}
	scene, err := destinationPackageScene(roiRaidCatalog, 21<<3)
	if err != nil {
		t.Fatal(err)
	}
	for _, effect := range []string{"foundry-opening", "foundry-retreat", "raid-wipe"} {
		commands, handled, err := roiRaidFoundryCommands(game.Command{Type: "encounter.activate", Objective: effect},
			map[string]any{"phase": "foundry", "sceneEpoch": float64(1)})
		if err != nil || !handled {
			t.Fatal(effect, err)
		}
		seen := map[int]bool{}
		for _, command := range commands {
			if command.Name != "of_charge_detonation" && command.Name != "ho_charge_detonation" {
				continue
			}
			definition, err := scene.sensorNamed("9248431d", command.Name, command.Family)
			if err != nil || seen[definition.Index] {
				t.Fatal("expiry publication has no distinct actual source controller", command.Name, err)
			}
			seen[definition.Index] = true
			switch state := command.State.(type) {
			case ObjectFilterState:
				var expected []ObjectFilterPredicate
				if effect == "foundry-opening" {
					expected = []ObjectFilterPredicate{PlayerEffectFilterPredicate{Operation: ObjectFilterInclude, Identifier: 0xe2fbb5ec}}
				}
				if definition.Index != 88 || !reflect.DeepEqual(state.Predicates, expected) {
					t.Fatal("expiry filter selected a charge, owner or unrelated effect", state)
				}
			case HolderSensorState:
				filter := nullSensorReference()
				if effect == "foundry-opening" {
					filter = SensorReference{roiRaidFoundryRegistry, 33, 88}
				}
				if definition.Index != 77 || state.Filter != filter {
					t.Fatal("expiry holder did not follow its paired phase lifecycle", state)
				}
			default:
				t.Fatal("expiry command is not a typed native filter/holder")
			}
		}
		if len(seen) != 2 {
			t.Fatal("phase omitted native punishment or its withdrawal", effect, seen)
		}
	}
}
