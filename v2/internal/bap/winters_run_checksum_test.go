package bap

import (
	"encoding/json"
	"strconv"
	"testing"
	"time"
)

func TestWintersRunGlobalsMatchAuthoredChecksums(t *testing.T) {
	type activityNode struct {
		node  int16
		level uint8
	}
	for _, variant := range []struct {
		catalog string
		factory func(int16, uint8) activityDefinition
		nodes   []activityNode
	}{
		{"winters-run", wintersRunActivityDefinition, []activityNode{{307, 14}, {86, 42}, {316, 20}}},
		{"winters-run-taken", wintersRunTakenDefinition, []activityNode{{88, 42}, {328, 41}, {337, 36}}},
	} {
		t.Run(variant.catalog, func(t *testing.T) {
			blob, err := readEmbeddedContentJSON(sensorCatalogFiles, "content/"+variant.catalog+"_sensor_catalog.json.gz")
			if err != nil {
				t.Fatal(err)
			}
			var catalog struct {
				Provenance struct {
					PrimaryChecksum string `json:"primary_checksum"`
					WorldChecksum   string `json:"world_checksum"`
				} `json:"provenance"`
			}
			if err := json.Unmarshal(blob, &catalog); err != nil {
				t.Fatal(err)
			}
			// The exporter reads these integers directly from the authored
			// scenario header. They are independent of the server factories.
			for _, stream := range []struct {
				role     SelectedAccountStreamRole
				checksum string
			}{
				{SelectedAccountPrimaryStream, catalog.Provenance.PrimaryChecksum},
				{SelectedAccountCurrentWorldStream, catalog.Provenance.WorldChecksum},
			} {
				expected, err := strconv.ParseUint(stream.checksum, 16, 32)
				if err != nil {
					t.Fatal(err)
				}
				for _, node := range variant.nodes {
					definition := variant.factory(node.node, node.level)
					state, err := definition.Global.State(ActivityGlobalInputs{
						Role: stream.role, InstanceTime: time.Unix(1, 0),
					})
					if err != nil {
						t.Fatal(err)
					}
					if state.ResourceChecksum != uint32(expected) {
						t.Errorf("node %d role %d: published %08x, authored %08x",
							node.node, stream.role, state.ResourceChecksum, expected)
					}
				}
			}
		})
	}
}
