package investment

import (
	_ "embed"
	"encoding/json"
)

// These policies authorize only the source-qualified free deterministic steps.
// Eligibility uses owned item XP, and the ordinary native node request still
// performs the purchase. Character level does not acquire a talent.
type TalentNodeUpgradePolicy struct {
	GridHash            uint32   `json:"gridHash"`
	NodeIndex           int      `json:"nodeIndex"`
	NativeStep          int      `json:"nativeStep"`
	XPIndex             int      `json:"xpIndex"`
	MinimumXP           int32    `json:"minimumXP"`
	RequiredNodes       []int    `json:"requiredNodes,omitempty"`
	RequiredNodeSetHash uint32   `json:"requiredNodeSetHash"`
	RequiredAnyNodes    []int    `json:"requiredAnyNodes,omitempty"`
	DefinitionVersion   string   `json:"definitionVersion"`
	Sources             []string `json:"sources"`
}

// The native unset content hash means there is no required node set. A real
// set is satisfied by any acquired member, independently of explicit required
// nodes, which must all be acquired (00c54a24).
const NoRequiredTalentNodeSet uint32 = 0x811c9dc5

//go:embed talent_node_upgrades.json
var talentNodeUpgradeJSON []byte

var talentNodeUpgradePolicies = func() []TalentNodeUpgradePolicy {
	var catalog struct {
		Version  int                       `json:"version"`
		Policies []TalentNodeUpgradePolicy `json:"policies"`
	}
	if err := json.Unmarshal(talentNodeUpgradeJSON, &catalog); err != nil {
		panic(err)
	}
	if catalog.Version != 1 {
		panic("unsupported native talent upgrade policy version")
	}
	seen := make(map[[2]uint32]bool)
	for _, policy := range catalog.Policies {
		grid, known := TalentGridByHash(policy.GridHash)
		key := [2]uint32{policy.GridHash, uint32(policy.NodeIndex)}
		if !known || policy.NodeIndex < 0 || policy.NodeIndex >= len(grid.Nodes) || policy.NodeIndex >= 36 ||
			policy.NativeStep != 0 || policy.XPIndex < 0 || policy.XPIndex >= 3 || policy.MinimumXP < 0 ||
			policy.DefinitionVersion == "" || len(policy.Sources) == 0 || seen[key] {
			panic("invalid native talent upgrade policy")
		}
		seen[key] = true
		node := grid.Nodes[policy.NodeIndex]
		if node.StepCount != 1 || len(node.Steps) != 1 || node.Steps[0].Step != policy.NativeStep ||
			node.Steps[0].Property != 0 || node.Steps[0].PropertyCount != 1 {
			panic("native talent upgrade is not a sole deterministic step")
		}
		if (policy.RequiredNodeSetHash == NoRequiredTalentNodeSet) != (len(policy.RequiredAnyNodes) == 0) || policy.RequiredNodeSetHash == 0 {
			panic("native talent upgrade has an unresolved required node set")
		}
		for _, requirements := range [][]int{policy.RequiredNodes, policy.RequiredAnyNodes} {
			members := make(map[int]bool)
			for _, index := range requirements {
				if index < 0 || index >= len(grid.Nodes) || index >= 36 || index == policy.NodeIndex || members[index] {
					panic("native talent upgrade has an invalid prerequisite node")
				}
				members[index] = true
			}
		}
	}
	return catalog.Policies
}()

func TalentNodeUpgradePolicyByGridNode(gridHash uint32, nodeIndex int) (TalentNodeUpgradePolicy, bool) {
	for _, policy := range talentNodeUpgradePolicies {
		if policy.GridHash == gridHash && policy.NodeIndex == nodeIndex {
			policy.RequiredNodes = append([]int(nil), policy.RequiredNodes...)
			policy.RequiredAnyNodes = append([]int(nil), policy.RequiredAnyNodes...)
			policy.Sources = append([]string(nil), policy.Sources...)
			return policy, true
		}
	}
	return TalentNodeUpgradePolicy{}, false
}
