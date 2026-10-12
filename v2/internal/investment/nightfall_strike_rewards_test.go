package investment

import (
	"encoding/json"
	"os"
	"strconv"
	"testing"
)

func TestNightfallStrikeEligibilityMatchesInstalledPlaylistChildren(t *testing.T) {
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
			kind, admitted := NightfallStrikeActivity(uint32(hash))
			if admitted != (parent.Node == 71) || admitted && kind == "" {
				t.Fatalf("parent %d hash %s: %q %v", parent.Node, child.Hash, kind, admitted)
			}
			if admitted {
				eligible++
			}
		}
	}
	if eligible != 18 || len(nightfallStrikeActivities) != eligible {
		t.Fatalf("eligible aliases=%d policy=%d", eligible, len(nightfallStrikeActivities))
	}
	for _, hash := range []uint32{0, 0x6841edf8, 0xfbfdf050, 0xf9988d64, 0x8529c59a, 0xd51e1dca, 0x31a01db8} {
		if _, admitted := NightfallStrikeActivity(hash); admitted {
			t.Fatalf("nonchild %08x admitted", hash)
		}
	}
}

func TestNightfallReputationMatchesInstalledProgression(t *testing.T) {
	progression, found := ProgressionByHash(ProgressionVanguardReputation)
	if !found || progression.Hash != 3233510749 || progression.Runtime != 130 || progression.Slot != 17 || progression.Name != "faction_fotc_vanguard" {
		t.Fatalf("Vanguard progression identity changed: %+v", progression)
	}
	if NightfallVanguardReputationAmount != 500 {
		t.Fatal("published Nightfall weekly quantity changed")
	}
}
