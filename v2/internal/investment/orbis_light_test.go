package investment

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/kallsyms/ad-astra/internal/bapwire"
)

func TestOrbisEquippedLightUsesQualifiedRangeWithoutChangingLegacy(t *testing.T) {
	data, err := os.ReadFile("../../../progress_logs/ps4-port/roi-hunter-gear-fixture-source.json")
	if err != nil {
		t.Fatal(err)
	}
	var source struct {
		Items []struct {
			Bucket string `json:"bucket"`
			Stat   struct {
				Maximum int `json:"maximum"`
			} `json:"source_computed_primary_stat"`
		} `json:"items"`
	}
	if err := json.Unmarshal(data, &source); err != nil {
		t.Fatal(err)
	}
	powers := map[string]int{}
	for _, item := range source.Items {
		if item.Bucket == "primary" || item.Bucket == "special" || item.Bucket == "heavy" {
			powers[item.Bucket] = item.Stat.Maximum
		}
	}
	if len(powers) != 3 || powers["primary"] != 400 || powers["special"] != 400 || powers["heavy"] != 400 {
		t.Fatal("independently joined equipment range changed", powers)
	}
	if got := EquippedLightForBuild(powers, bapwire.ClientBuildOrbis56578); got != 400 {
		t.Fatal("supported native range was clamped to legacy", got)
	}
	if got := EquippedLight(powers); got != 335 {
		t.Fatal("legacy policy changed", got)
	}
	// Clamping the final average is insufficient: each slot has its own cap.
	mixed := map[string]int{"primary": 400, "helmet": 300, "ship": 999}
	if got := EquippedLightForBuild(mixed, bapwire.ClientBuildOrbis56578); got != 354 {
		t.Fatal("native weighted average changed", got)
	}
	if got := EquippedLight(mixed); got != 319 {
		t.Fatal("legacy slot cap changed", got)
	}
	if got := EquippedLightForBuild(map[string]int{"primary": 450, "ghost": -1}, bapwire.ClientBuildOrbis56578); got != 240 {
		t.Fatal("native bounds or missing-slot weights changed", got)
	}
}
