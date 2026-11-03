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

func TestTalentSwitchPoliciesMatchIndependentNativeDefinitions(t *testing.T) {
	var fixture struct {
		Grids []struct {
			GridHash    uint32                  `json:"gridHash"`
			GridHex     string                  `json:"gridHex"`
			Source      struct{ SHA256 string } `json:"source"`
			Progression struct {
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
		raw, err := hex.DecodeString(source.GridHex)
		if err != nil {
			t.Fatal(err)
		}
		digest := sha256.Sum256(raw)
		if hex.EncodeToString(digest[:]) != source.Source.SHA256 {
			t.Fatal("native fixture changed")
		}
		word := func(at int) uint32 { return binary.BigEndian.Uint32(raw[at:]) }
		amounts, err := hex.DecodeString(source.Progression.StepRecordsHex)
		if err != nil {
			t.Fatal(err)
		}
		start := int(word(12)) + 28
		for index := 0; index < int(word(8)); index++ {
			policy, supported := TalentNodeSwitchPolicyByGridNode(source.GridHash, index)
			if !supported {
				continue
			}
			verified++
			node := start + 36*index
			activation := node + int(word(node+16)) + 40
			ownSet, requiredSet := word(node+28), word(activation+16)
			var own, required []int
			for candidate := 0; candidate < int(word(8)); candidate++ {
				set := word(start + 36*candidate + 28)
				if set == ownSet {
					own = append(own, candidate)
				}
				if requiredSet != NoRequiredTalentNodeSet && set == requiredSet {
					required = append(required, candidate)
				}
			}
			if ownSet == NoRequiredTalentNodeSet || len(own) < 2 || policy.NodeSetHash != ownSet || !reflect.DeepEqual(policy.SameSetNodes, own) || policy.RequiredNodeSetHash != requiredSet || !reflect.DeepEqual(policy.RequiredAnyNodes, required) {
				t.Fatalf("grid%d node%d own/prerequisite sets differ from source", source.GridHash, index)
			}
			if word(node+4) != 0 || word(node+12) != 1 || word(node+20) != 0 || raw[node+32] != 0 || word(activation-8) != 1 || word(activation) != 0 || word(activation+8) != 0 || word(activation+52) != 0 || raw[activation+21] != 0 {
				t.Fatal("switch permits unresolved costs/conditions/random/sequential step")
			}
			var xp int32
			for rank := 0; rank < int(raw[activation+20]); rank++ {
				xp += int32(binary.BigEndian.Uint32(amounts[rank*8:]))
			}
			if policy.MinimumXP != xp || policy.XPIndex != 0 {
				t.Fatal("switch XP differs from native progression")
			}
		}
	}
	if verified != 144 {
		t.Fatalf("verified%d policies, expected144 exact free same-set members", verified)
	}
}

func TestTalentSwitchPolicyOwnSetAndCopiesRemainSeparate(t *testing.T) {
	policy, known := TalentNodeSwitchPolicyByGridNode(4027063972, 27)
	if !known || policy.NodeSetHash != 0x71603276 || policy.RequiredNodeSetHash != 0x9c92f19a || !reflect.DeepEqual(policy.SameSetNodes, []int{19, 25, 27}) {
		t.Fatal("own set was replaced with prerequisite set", policy)
	}
	policy.SameSetNodes[0] = 0
	policy.RequiredAnyNodes[0] = 0
	current, _ := TalentNodeSwitchPolicyByGridNode(4027063972, 27)
	if current.SameSetNodes[0] != 19 || current.RequiredAnyNodes[0] == 0 {
		t.Fatal("caller changed shared switch metadata")
	}
	if _, known := TalentNodeSwitchPolicyByGridNode(4027063972, 9); known {
		t.Fatal("unsupported sequential step admitted")
	}
	if _, known := TalentNodeUpgradePolicyByGridNode(4027063972, 27); known {
		t.Fatal("switch metadata broadened purchase support")
	}
}
