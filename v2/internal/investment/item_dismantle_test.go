package investment

import (
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"math"
	"os"
	"reflect"
	"strings"
	"testing"
)

func TestWeaponDismantleMinimumSalvageAcrossNormalTiers(t *testing.T) {
	for _, trial := range []struct {
		name string
		kind uint16
	}{
		{name: "uncommon Cydonia", kind: 35046},
		{name: "rare Her Right Hand", kind: 34911},
		{name: "legendary Unwilling Soul", kind: 34861},
	} {
		t.Run(trial.name, func(t *testing.T) {
			reward, err := WeaponDismantlePolicy(trial.kind, InitialTalentState(trial.kind))
			if err != nil {
				t.Fatal(err)
			}
			want := []QuestRewardItem{{Hash: 1898539128, RawKind: 34372, Quantity: 1}}
			if reward.Version != "d1-weapon-minimum-salvage-v1" || reward.Glimmer != 0 || reward.Marks != 0 || !reflect.DeepEqual(reward.Items, want) {
				t.Fatalf("minimum salvage invented an unqualified yield: %+v", reward)
			}
		})
	}
}

func TestWeaponDismantleRejectsUnsupportedDeletion(t *testing.T) {
	for _, trial := range []struct {
		name  string
		kind  uint16
		error string
	}{
		{name: "unknown kind", kind: 0xffff, error: "no qualified Dismantle action"},
		{name: "material Discard action", kind: 34372, error: "no qualified Dismantle action"},
		{name: "Marshal-A0 has no action", kind: 36365, error: "no qualified Dismantle action"},
		{name: "common Marshal-A", kind: 34785, error: "no qualified nonzero salvage"},
	} {
		t.Run(trial.name, func(t *testing.T) {
			reward, err := WeaponDismantlePolicy(trial.kind, TalentState{})
			if err == nil || !strings.Contains(err.Error(), trial.error) || reward.Version != "" || len(reward.Items) != 0 {
				t.Fatalf("unsupported item may be deleted: reward=%+v err=%v", reward, err)
			}
		})
	}
}

func TestExoticDismantleUsesEarnedXPIndependentlyOfPurchasedNodes(t *testing.T) {
	for _, trial := range []struct {
		name      string
		kind      uint16
		grid      int
		progress  int
		minimumXP int32
	}{
		{name: "legacy Gjallarhorn", kind: 34853, grid: 303, progress: 216, minimumXP: 12636},
		{name: "current Thunderlord", kind: 37856, grid: 950, progress: 214, minimumXP: 7496},
	} {
		t.Run(trial.name, func(t *testing.T) {
			state := TalentState{Grid: trial.grid, Progression: trial.progress}
			checkShards := func(want int) {
				t.Helper()
				reward, err := WeaponDismantlePolicy(trial.kind, state)
				if err != nil {
					t.Fatal(err)
				}
				expected := []QuestRewardItem{
					{Hash: 1898539128, RawKind: 34372, Quantity: 1},
					{Hash: 452597397, RawKind: 33647, Quantity: want},
				}
				if !reflect.DeepEqual(reward.Items, expected) || reward.Glimmer != 0 || reward.Marks != 0 {
					t.Fatalf("salvage at %+v: %+v", state, reward)
				}
			}
			checkShards(1)
			state.XP[0] = trial.minimumXP - 1
			checkShards(1)
			state.XP[0] = trial.minimumXP
			checkShards(2)
			state.Grid++
			checkShards(1)
			state.Grid = trial.grid
			state.Progression++
			checkShards(1)
			state.Progression = trial.progress
			state.XP[0] = 0
			for node := range state.Nodes {
				state.Nodes[node] = 1
			}
			checkShards(1)
			state.XP[0], state.XP[1], state.XP[2] = -1, math.MaxInt32, math.MaxInt32
			checkShards(1)
		})
	}
}

func TestExoticDismantleWithoutQualifiedGridKeepsBaseShard(t *testing.T) {
	catalog := loadWeaponDismantleCatalog()
	checked := 0
	for kind := range catalog.permissions {
		definition, _ := APIItemByRawKind(kind)
		if definition.TierType != TierExotic {
			continue
		}
		if _, qualified := catalog.exoticXP[kind]; qualified {
			continue
		}
		state := InitialTalentState(kind)
		state.XP[0] = math.MaxInt32
		reward, err := WeaponDismantlePolicy(kind, state)
		if err != nil || len(reward.Items) != 2 || reward.Items[1].Hash != 452597397 || reward.Items[1].Quantity != 1 {
			t.Fatalf("unqualified Exotic grid received a completion bonus: %04x %+v %v", kind, reward, err)
		}
		checked++
	}
	if checked == 0 {
		t.Fatal("missing coverage for unqualified Exotic XP thresholds")
	}
}

func TestWeaponDismantleRewardsAreIndependentValues(t *testing.T) {
	reward, err := WeaponDismantlePolicy(34853, InitialTalentState(34853))
	if err != nil {
		t.Fatal(err)
	}
	reward.Items[0].Quantity = 999
	reward.Items[1].Hash = 0
	again, err := WeaponDismantlePolicy(34853, InitialTalentState(34853))
	if err != nil || again.Items[0].Quantity != 1 || again.Items[1].Hash != 452597397 {
		t.Fatal("caller changed the shared salvage policy", again, err)
	}
}

func TestWeaponDismantleThresholdsMatchIndependentNativeSourceRecords(t *testing.T) {
	var fixture struct {
		Weapons []struct {
			RawKind          uint16 `json:"rawKind"`
			Hash             uint32 `json:"hash"`
			GridHash         uint32 `json:"gridHash"`
			GridIndex        int    `json:"gridIndex"`
			ProgressionIndex int    `json:"progressionIndex"`
			Action           struct {
				Name     string `json:"actionName"`
				Has      bool   `json:"hasAction"`
				Deletes  bool   `json:"deleteOnAction"`
				Allows   bool   `json:"allowActions"`
				Instance bool   `json:"instanced"`
			} `json:"action"`
			Progression struct {
				Repeat         bool   `json:"repeat"`
				RowHex         string `json:"rowHex"`
				StepRecordsHex string `json:"stepRecordsHex"`
			} `json:"progression"`
			Activations []struct {
				RecordHex string `json:"recordHex"`
			} `json:"activations"`
		} `json:"weapons"`
	}
	data, err := os.ReadFile("testdata/weapon_dismantle_sources.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	if len(fixture.Weapons) != 2 {
		t.Fatal("expected independent legacy and current weapon source records")
	}
	catalog := loadWeaponDismantleCatalog()
	for _, source := range fixture.Weapons {
		permission, permitted := catalog.permissions[source.RawKind]
		if !permitted || permission.Hash != source.Hash || source.Action.Name != "Dismantle" ||
			!source.Action.Has || !source.Action.Deletes || !source.Action.Allows || !source.Action.Instance {
			t.Fatal("permission differs from the public action source", source.RawKind)
		}
		threshold, qualified := catalog.exoticXP[source.RawKind]
		if !qualified || threshold.GridHash != source.GridHash || threshold.GridIndex != source.GridIndex || threshold.ProgressionIndex != source.ProgressionIndex {
			t.Fatal("native threshold identity differs", source.RawKind)
		}
		maximumRank := 0
		for _, activation := range source.Activations {
			record, err := hex.DecodeString(activation.RecordHex)
			if err != nil || len(record) != 56 {
				t.Fatal("invalid native activation source", err)
			}
			maximumRank = max(maximumRank, int(record[20]))
		}
		row, rowErr := hex.DecodeString(source.Progression.RowHex)
		steps, stepErr := hex.DecodeString(source.Progression.StepRecordsHex)
		if rowErr != nil || stepErr != nil || len(row) != 32 || len(steps) != int(binary.BigEndian.Uint32(row[8:]))*8 ||
			!source.Progression.Repeat || row[5] != 1 {
			t.Fatal("invalid native repeating progression source", rowErr, stepErr)
		}
		var minimumXP int32
		for rank := 0; rank < maximumRank; rank++ {
			offset := min(rank, len(steps)/8-1) * 8
			minimumXP += int32(binary.BigEndian.Uint32(steps[offset:]))
		}
		if maximumRank != threshold.MinimumGridRank || minimumXP != threshold.MinimumXP {
			t.Fatal("salvage threshold differs from native activation/progression bytes", source.RawKind)
		}
	}
}
