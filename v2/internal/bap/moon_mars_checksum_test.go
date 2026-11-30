package bap

import (
	"encoding/json"
	"os"
	"strconv"
	"testing"
	"time"
)

func TestMoonMarsGlobalsMatchAuthoredChecksums(t *testing.T) {
	for _, variant := range []struct {
		catalog string
		factory func(int16, uint8) activityDefinition
		nodes   []int16
	}{
		{"undying-mind", ordinaryUndyingMindPolicy().definition, []int16{82, 303, 312}},
		{"undying-mind-taken", func(node int16, level uint8) activityDefinition {
			if node == 297 {
				return undyingMindHungerPangsDefinition()
			}
			return undyingMindTakenDefinition(node, level)
		}, []int16{77, 297, 298, 325}},
		{"summoning-pits", summoningPitsDefinitionFor, []int16{83, 304, 313}},
		{"shadow-thief", shadowThiefDefinitionFor, []int16{84, 284, 305, 314, 326}},
		{"dust-palace", dustPalaceDefinitionFor, []int16{80, 301, 310}},
		{"dust-palace-taken", dustPalaceTakenDefinition, []int16{75, 295, 323}},
		{"cerberus-vae-iii", cerberusVaeIIIDefinitionFor, []int16{81, 302, 311}},
		{"cerberus-vae-iii-taken", cerberusVaeIIITakenDefinition, []int16{76, 296, 324}},
		{"blighted-chalice", blightedChaliceDefinition, []int16{87, 327, 335, 336}},
	} {
		t.Run(variant.catalog, func(t *testing.T) {
			var expected struct {
				Primary string `json:"primary_checksum"`
				World   string `json:"world_checksum"`
			}
			if variant.catalog == "cerberus-vae-iii" {
				// Its older embedded catalog omits header provenance. Retain
				// the independent raw-package exporter result as a small fixture.
				blob, err := os.ReadFile("testdata/cerberus-vae-iii-checksums.json")
				if err != nil {
					t.Fatal(err)
				}
				if err := json.Unmarshal(blob, &expected); err != nil {
					t.Fatal(err)
				}
			} else {
				blob, err := readEmbeddedContentJSON(sensorCatalogFiles, "content/"+variant.catalog+"_sensor_catalog.json.gz")
				if err != nil {
					t.Fatal(err)
				}
				var catalog struct {
					Provenance json.RawMessage `json:"provenance"`
				}
				if err := json.Unmarshal(blob, &catalog); err != nil {
					t.Fatal(err)
				}
				if err := json.Unmarshal(catalog.Provenance, &expected); err != nil {
					t.Fatal(err)
				}
			}
			for _, stream := range []struct {
				role SelectedAccountStreamRole
				hex  string
			}{
				{SelectedAccountPrimaryStream, expected.Primary},
				{SelectedAccountCurrentWorldStream, expected.World},
			} {
				checksum, err := strconv.ParseUint(stream.hex, 16, 32)
				if err != nil {
					t.Fatal(err)
				}
				for _, node := range variant.nodes {
					definition := variant.factory(node, 20)
					state, err := definition.Global.State(ActivityGlobalInputs{
						Role: stream.role, InstanceTime: time.Unix(1, 0),
					})
					if err != nil {
						t.Fatal(err)
					}
					if state.ResourceChecksum != uint32(checksum) {
						t.Errorf("node %d role %d: published %08x, authored %08x", node, stream.role, state.ResourceChecksum, checksum)
					}
				}
			}
		})
	}
}
