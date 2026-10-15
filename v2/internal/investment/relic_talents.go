package investment

import (
	_ "embed"
	"encoding/json"
	"slices"
)

// RelicTalentPolicy describes an inventory puzzle, independently of subclass
// XP purchases. Sources are the installed PS3 1.24 grids, qualified by
// tools/package_relic_talent_policies.py. A successor replaces the current
// owned item only after every required node has been selected.
type RelicTalentPolicy struct {
	RawKind      uint16                  `json:"rawKind"`
	GridHash     uint32                  `json:"gridHash"`
	SourceTag    string                  `json:"sourceTag"`
	SourceSHA256 string                  `json:"sourceSHA256"`
	Nodes        []RelicTalentNodePolicy `json:"nodes"`
}

type RelicTalentNodePolicy struct {
	Index          int      `json:"index"`
	ExclusiveNodes []int    `json:"exclusiveNodes,omitempty"`
	RequiredNodes  []int    `json:"requiredNodes,omitempty"`
	HistoryFlags   []uint16 `json:"historyFlags,omitempty"`
	SuccessorKind  uint16   `json:"successorKind,omitempty"`
}

//go:embed relic_talent_policies.json
var relicTalentPoliciesJSON []byte

var relicTalentPolicies = func() map[uint16]RelicTalentPolicy {
	var catalog struct {
		Version  int                 `json:"version"`
		Policies []RelicTalentPolicy `json:"policies"`
	}
	if err := json.Unmarshal(relicTalentPoliciesJSON, &catalog); err != nil {
		panic(err)
	}
	if catalog.Version != 1 {
		panic("unsupported relic talent policy version")
	}
	result := make(map[uint16]RelicTalentPolicy)
	for _, policy := range catalog.Policies {
		item, itemKnown := APIItemByRawKind(policy.RawKind)
		grid, gridKnown := TalentGridByHash(policy.GridHash)
		_, duplicate := result[policy.RawKind]
		if !itemKnown || !gridKnown || duplicate || item.TalentGridHash != policy.GridHash ||
			len(policy.SourceTag) != 8 || len(policy.SourceSHA256) != 64 || len(policy.Nodes) != len(grid.Nodes) ||
			len(policy.Nodes) > 36 || len(policy.Nodes) == 0 {
			panic("invalid relic talent source identity")
		}
		for index, node := range policy.Nodes {
			if node.Index != index || grid.Nodes[index].StepCount != 1 {
				panic("invalid relic talent node identity")
			}
			for _, references := range [][]int{node.ExclusiveNodes, node.RequiredNodes} {
				seen := make(map[int]bool)
				for _, reference := range references {
					if reference < 0 || reference >= len(policy.Nodes) || reference == index || seen[reference] {
						panic("invalid relic talent node reference")
					}
					seen[reference] = true
				}
			}
			for _, other := range node.ExclusiveNodes {
				if !slices.Contains(policy.Nodes[other].ExclusiveNodes, index) {
					panic("asymmetric relic talent exclusion")
				}
			}
			for _, runtimeID := range node.HistoryFlags {
				flag, known := QuestNativeFlagDefinitionByRuntimeID(runtimeID)
				if !known || flag.Scope != "character_history" {
					panic("unqualified relic talent history condition")
				}
			}
			if node.SuccessorKind != 0 {
				if _, known := APIItemByRawKind(node.SuccessorKind); !known || node.SuccessorKind == policy.RawKind || len(node.RequiredNodes) == 0 {
					panic("invalid relic talent successor")
				}
			}
		}
		result[policy.RawKind] = policy
	}
	return result
}()

func RelicTalentPolicyByKind(kind uint16) (RelicTalentPolicy, bool) {
	policy, known := relicTalentPolicies[kind]
	policy.Nodes = slices.Clone(policy.Nodes)
	for index := range policy.Nodes {
		policy.Nodes[index].ExclusiveNodes = slices.Clone(policy.Nodes[index].ExclusiveNodes)
		policy.Nodes[index].RequiredNodes = slices.Clone(policy.Nodes[index].RequiredNodes)
		policy.Nodes[index].HistoryFlags = slices.Clone(policy.Nodes[index].HistoryFlags)
	}
	return policy, known
}
