package investment

import (
	"encoding/json"
	"os"
	"strconv"
	"testing"
)

func TestHeroicStrikeEligibilityMatchesInstalledPlaylistChildren(t *testing.T) {
	data, err := os.ReadFile("../../../progress_logs/2026-10-09-strike-mode-audit-evidence/installed-reward-selectors.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Parents []struct {
			Node     int `json:"node_index"`
			Children []struct {
				Hash string `json:"activity_hash"`
			} `json:"children"`
		} `json:"parents"`
	}
	if err = json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	eligible := 0
	for _, parent := range fixture.Parents {
		for _, child := range parent.Children {
			hash, err := strconv.ParseUint(child.Hash, 16, 32)
			if err != nil {
				t.Fatal(err)
			}
			kind, admitted := HeroicStrikeActivity(uint32(hash))
			if admitted != (parent.Node == 317) || admitted && kind == "" {
				t.Fatalf("parent%d hash%s: %q %v", parent.Node, child.Hash, kind, admitted)
			}
			if admitted {
				eligible++
			}
		}
	}
	if eligible != 11 || len(heroicStrikeActivities) != eligible {
		t.Fatalf("eligible aliases=%d policy=%d", eligible, len(heroicStrikeActivities))
	}
	for _, hash := range []uint32{0, 0xcf3577bb, 0xf9988d64, 0x8529c59a, 0xd51e1dca} {
		if _, admitted := HeroicStrikeActivity(hash); admitted {
			t.Fatalf("nonchild %08x admitted", hash)
		}
	}
}

func TestHeroicStrikeEngramSupportsOrdinaryCryptarchConsumption(t *testing.T) {
	engram, _ := APIItemByHash(HeroicStrikeEngramHash)
	for _, vendor := range []struct{ index, sale int }{{17, 88}, {37, 80}} {
		sale, found := CryptarchSaleByIndex(vendor.index, vendor.sale)
		if !found || sale.CostKind != engram.RawKind {
			t.Fatal("engram input identity mismatch", vendor)
		}
		for _, class := range []string{"titan", "hunter", "warlock"} {
			reward, err := CryptarchReward(sale, class, "60000019feed0001")
			if err != nil || !reward.Equippable || reward.TierType != engram.TierType || reward.BucketHash != engram.BucketHash {
				t.Fatalf("%s decryption: %+v %v", class, reward, err)
			}
		}
	}
}
