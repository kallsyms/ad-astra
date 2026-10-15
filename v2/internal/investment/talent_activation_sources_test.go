package investment

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"os"
	"reflect"
	"testing"
)

func TestTalentUpgradePoliciesMatchNativeActivationSources(t *testing.T) {
	var fixture struct {
		Grids []struct {
			GridHash    uint32                  `json:"gridHash"`
			GridHex     string                  `json:"gridHex"`
			Source      struct{ SHA256 string } `json:"source"`
			Progression struct {
				RowHex         string `json:"rowHex"`
				StepRecordsHex string `json:"stepRecordsHex"`
			} `json:"progression"`
		} `json:"grids"`
	}
	data, err := os.ReadFile("testdata/talent_activation_sources.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	verified := 0
	for _, source := range fixture.Grids {
		gridBytes, err := hex.DecodeString(source.GridHex)
		if err != nil {
			t.Fatal(err)
		}
		digest := sha256.Sum256(gridBytes)
		if hex.EncodeToString(digest[:]) != source.Source.SHA256 {
			t.Fatal("native grid fixture source changed")
		}
		word := func(offset int) uint32 { return binary.BigEndian.Uint32(gridBytes[offset:]) }
		grid, known := TalentGridByHash(source.GridHash)
		if !known {
			t.Fatalf("unknown source grid %d", source.GridHash)
		}
		progression, err := hex.DecodeString(source.Progression.RowHex)
		if err != nil {
			t.Fatal(err)
		}
		amounts, err := hex.DecodeString(source.Progression.StepRecordsHex)
		if err != nil {
			t.Fatal(err)
		}
		if binary.BigEndian.Uint32(progression) != grid.ProgressionHash || len(amounts) != int(binary.BigEndian.Uint32(progression[8:]))*8 {
			t.Fatal("native progression fixture identity changed")
		}
		start := int(word(12)) + 28
		for index := 0; index < int(word(8)); index++ {
			policy, supported := TalentNodeUpgradePolicyByGridNode(source.GridHash, index)
			if !supported {
				continue
			}
			verified++
			node := start + index*36
			// 00c54a24 addresses activation at node+relative+0x28. The
			// property header eight bytes earlier is a different structure.
			activation := node + int(word(node+16)) + 40
			requiredSet := word(activation + 16)
			var members []int
			if requiredSet != 0x811c9dc5 {
				for candidate := 0; candidate < int(word(8)); candidate++ {
					if word(start+candidate*36+28) == requiredSet {
						members = append(members, candidate)
					}
				}
			}
			if policy.RequiredNodeSetHash != requiredSet || !reflect.DeepEqual(policy.RequiredAnyNodes, members) || len(policy.RequiredNodes) != 0 || word(node+4) != 0 {
				t.Fatalf("grid%d node%d prerequisite policy differs from native activation", source.GridHash, index)
			}
			if word(activation) != 0 || word(activation+8) != 0 || word(activation+52) != 0 || gridBytes[activation+21] != 0 || word(node+12) != 1 || word(node+20) != 0 || gridBytes[node+32] != 0 {
				t.Fatal("policy permits an unsupported condition, cost, restriction or random step")
			}
			var minimumXP int32
			for rank := 0; rank < int(gridBytes[activation+20]); rank++ {
				minimumXP += int32(binary.BigEndian.Uint32(amounts[rank*8:]))
			}
			if policy.MinimumXP != minimumXP || policy.XPIndex != 0 {
				t.Fatalf("grid%d node%d XP policy differs from native progression", source.GridHash, index)
			}
			propertyHeader := activation - 8
			if word(propertyHeader) != 1 {
				t.Fatal("activation has more than one property")
			}
			property := propertyHeader + int(word(propertyHeader+4)) + 20
			var abilities [][2]int
			var patterns []int8
			for ability := 0; ability < int(word(property)); ability++ {
				entry := property + int(word(property+4)) + 20 + ability*16
				patterns = append(patterns, int8(gridBytes[entry+11]))
				slot := int(int8(gridBytes[entry+12]))
				if slot != -1 {
					abilities = append(abilities, [2]int{slot, ability})
				}
			}
			step := grid.Nodes[index].Steps[0]
			if !reflect.DeepEqual(step.Abilities, abilities) || !reflect.DeepEqual(step.AbilityPatterns, patterns) {
				t.Fatal("stored ability selection order differs from native property")
			}
		}
	}
	if verified != 30 {
		t.Fatalf("verified %d policies, expected complete six-grid prerequisite closure of30", verified)
	}
}

func TestTalentUpgradePolicyPrerequisitesCannotMutateCatalog(t *testing.T) {
	policy, known := TalentNodeUpgradePolicyByGridNode(4027063972, 20)
	if !known || !reflect.DeepEqual(policy.RequiredAnyNodes, []int{0}) {
		t.Fatal("Striker Super requires its actual Lift set")
	}
	policy.RequiredAnyNodes[0] = 15
	current, _ := TalentNodeUpgradePolicyByGridNode(4027063972, 20)
	if !reflect.DeepEqual(current.RequiredAnyNodes, []int{0}) {
		t.Fatal("caller changed shared eligibility")
	}
}
