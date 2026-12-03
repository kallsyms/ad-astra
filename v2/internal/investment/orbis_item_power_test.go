package investment

import (
	"encoding/json"
	"os"
	"testing"
)

func TestOrbisItemPrimaryStatMatchesIndependentRecipeEndpoints(t *testing.T) {
	data, err := os.ReadFile("../../../progress_logs/ps4-port/roi-hunter-gear-fixture-source.json")
	if err != nil {
		t.Fatal(err)
	}
	var source struct {
		Items []struct {
			Hash    uint32 `json:"public_hash"`
			Primary uint32 `json:"primary_stat_hash"`
			Recipe  struct {
				Level   int `json:"level"`
				Quality int `json:"maxQuality"`
			} `json:"source_recipe"`
			Stat struct {
				Minimum int32 `json:"minimum"`
				Maximum int32 `json:"maximum"`
			} `json:"source_computed_primary_stat"`
		} `json:"items"`
	}
	if err := json.Unmarshal(data, &source); err != nil {
		t.Fatal(err)
	}
	if len(source.Items) != 10 {
		t.Fatal("independent selected-item cohort changed")
	}
	for _, item := range source.Items {
		for _, endpoint := range []struct {
			quality int
			want    int32
		}{{0, item.Stat.Minimum}, {item.Recipe.Quality, item.Stat.Maximum}} {
			got, qualified := OrbisItemPrimaryStat(item.Hash, item.Recipe.Level, endpoint.quality)
			if !qualified || got != endpoint.want {
				t.Fatal("native computation differs from independent drop endpoint", item.Hash, endpoint, got, qualified)
			}
		}
		// The installed consumer uses its global quality curve, not the drop
		// recipe's maximum roll. No infusion-cost or earned-drop claim follows.
		if got, qualified := OrbisItemPrimaryStat(item.Hash, 50, 100); !qualified || got != 400 {
			t.Fatal("native creation curve lost its supported400 endpoint", item.Hash, got, qualified)
		}
		attack, weapon := OrbisItemAttack(item.Hash, 50, 0)
		if weapon != (item.Primary == 368428387) || weapon && attack != 300 {
			t.Fatal("armor was treated as Attack or weapon creation changed", item.Hash, attack, weapon)
		}
	}
	for _, input := range []struct {
		hash           uint32
		level, quality int
	}{{0, 50, 0}, {1475134443, 1, 0}, {1475134443, 50, -1}, {1475134443, 50, 101}} {
		if _, qualified := OrbisItemPrimaryStat(input.hash, input.level, input.quality); qualified {
			t.Fatal("unqualified item or creation input computed a native primary stat", input)
		}
	}
}
