package bap

import (
	"encoding/json"
	"os"
	"testing"
)

func TestROIWallsInitialSpawnUsesInstalledScenarioGroup(t *testing.T) {
	body, err := os.ReadFile("../../../progress_logs/ps4-port/roi-campaign-downstream-spawns.json")
	if err != nil {
		t.Fatal(err)
	}
	var source struct {
		Root     string `json:"destination_root"`
		Chapters []struct {
			Kind   string `json:"kind"`
			Symbol string `json:"symbol"`
			Map    int32  `json:"map_index"`
			Group  string `json:"qualified_group"`
			Groups map[string][]struct {
				Position []float64 `json:"position"`
			} `json:"groups"`
		} `json:"chapters"`
	}
	if err := json.Unmarshal(body, &source); err != nil {
		t.Fatal(err)
	}
	if source.Root != "817da002" || len(source.Chapters) != 3 {
		t.Fatal("incomplete installed downstream map preflight")
	}
	for _, chapter := range source.Chapters {
		if chapter.Kind != "the-walls-come-down" {
			continue
		}
		definition := roiWallsChapter().definition()
		if chapter.Symbol != definition.Scenario || chapter.Map != 11 || chapter.Group != "e2277a66" ||
			len(chapter.Groups[chapter.Group]) != 3 || len(chapter.Groups["811c9dc5"]) != 2 {
			t.Fatal("Walls lost its exact installed scenario-specific spawn group", chapter)
		}
		if definition.Global.InitialInsertion != chapter.Map*8 || definition.Global.InitialSpawnHash != authoredNameHash(chapter.Symbol) ||
			definition.Adapter.Startup.Playable.Hash != definition.Global.InitialSpawnHash {
			t.Fatal("Walls startup did not select its authored scenario group")
		}
		return
	}
	t.Fatal("no independent Walls spawn evidence")
}
