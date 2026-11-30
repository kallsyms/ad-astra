package investment

import (
	_ "embed"
	"sync"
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

// NodeSetHash is the node's own exclusive set (native node+0x1c), not the
// activation's prerequisite RequiredNodeSetHash. Only independently qualified
// free, deterministic, single-step members can be selected by a switch.
type TalentNodeSwitchPolicy struct {
	TalentNodeUpgradePolicy
	NodeSetHash  uint32 `json:"nodeSetHash"`
	SameSetNodes []int  `json:"sameSetNodes"`
}

// The native unset content hash means there is no required node set. A real
// set is satisfied by any acquired member, independently of explicit required
// nodes, which must all be acquired (00c54a24).
const NoRequiredTalentNodeSet uint32 = 0x811c9dc5

//go:embed talent_node_upgrades.json.gz
var talentNodeUpgradeGzip []byte

type talentNodePolicyIndex struct {
	upgrades map[[2]uint32]TalentNodeUpgradePolicy
	switches map[[2]uint32]TalentNodeSwitchPolicy
}

var loadTalentNodePolicies = sync.OnceValue(func() talentNodePolicyIndex {
	catalog := decodeEmbeddedGzipJSON[struct {
		Version        int                       `json:"version"`
		Policies       []TalentNodeUpgradePolicy `json:"policies"`
		SwitchPolicies []TalentNodeSwitchPolicy  `json:"switchPolicies"`
	}](talentNodeUpgradeGzip)
	if catalog.Version != 1 {
		panic("unsupported native talent upgrade policy version")
	}
	upgrades := make(map[[2]uint32]TalentNodeUpgradePolicy, len(catalog.Policies))
	for _, policy := range catalog.Policies {
		grid, known := TalentGridByHash(policy.GridHash)
		key := [2]uint32{policy.GridHash, uint32(policy.NodeIndex)}
		if !known || policy.NodeIndex < 0 || policy.NodeIndex >= len(grid.Nodes) || policy.NodeIndex >= 36 ||
			policy.NativeStep != 0 || policy.XPIndex < 0 || policy.XPIndex >= 3 || policy.MinimumXP < 0 ||
			policy.DefinitionVersion == "" || len(policy.Sources) == 0 || upgrades[key].DefinitionVersion != "" {
			panic("invalid native talent upgrade policy")
		}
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
		upgrades[key] = policy
	}
	switches := make(map[[2]uint32]TalentNodeSwitchPolicy, len(catalog.SwitchPolicies))
	for _, policy := range catalog.SwitchPolicies {
		grid, known := TalentGridByHash(policy.GridHash)
		key := [2]uint32{policy.GridHash, uint32(policy.NodeIndex)}
		if !known || policy.NodeIndex < 0 || policy.NodeIndex >= len(grid.Nodes) || policy.NodeIndex >= 36 ||
			policy.NativeStep != 0 || policy.XPIndex < 0 || policy.XPIndex >= 3 || policy.MinimumXP < 0 ||
			policy.DefinitionVersion == "" || len(policy.Sources) == 0 || switches[key].DefinitionVersion != "" ||
			policy.NodeSetHash == 0 || policy.NodeSetHash == NoRequiredTalentNodeSet || len(policy.SameSetNodes) < 2 {
			panic("invalid native talent switch policy")
		}
		node := grid.Nodes[policy.NodeIndex]
		if node.StepCount != 1 || node.Variable != -1 || len(node.Steps) != 1 || node.Steps[0].Step != 0 ||
			node.Steps[0].Property != 0 || node.Steps[0].PropertyCount != 1 ||
			(policy.RequiredNodeSetHash == NoRequiredTalentNodeSet) != (len(policy.RequiredAnyNodes) == 0) || policy.RequiredNodeSetHash == 0 {
			panic("unsupported native talent switch step")
		}
		for _, indices := range [][]int{policy.SameSetNodes, policy.RequiredNodes, policy.RequiredAnyNodes} {
			seen := map[int]bool{}
			for _, index := range indices {
				if index < 0 || index >= len(grid.Nodes) || index >= 36 || seen[index] {
					panic("invalid native talent switch node set")
				}
				seen[index] = true
			}
		}
		member := false
		for _, index := range policy.SameSetNodes {
			member = member || index == policy.NodeIndex
		}
		if !member {
			panic("native talent switch set omits its own node")
		}
		switches[key] = policy
	}
	return talentNodePolicyIndex{upgrades: upgrades, switches: switches}
})

func TalentNodeUpgradePolicyByGridNode(gridHash uint32, nodeIndex int) (TalentNodeUpgradePolicy, bool) {
	if nodeIndex < 0 {
		return TalentNodeUpgradePolicy{}, false
	}
	policy, known := loadTalentNodePolicies().upgrades[[2]uint32{gridHash, uint32(nodeIndex)}]
	if !known {
		return TalentNodeUpgradePolicy{}, false
	}
	policy.RequiredNodes = append([]int(nil), policy.RequiredNodes...)
	policy.RequiredAnyNodes = append([]int(nil), policy.RequiredAnyNodes...)
	policy.Sources = append([]string(nil), policy.Sources...)
	return policy, true
}

func TalentNodeSwitchPolicyByGridNode(gridHash uint32, nodeIndex int) (TalentNodeSwitchPolicy, bool) {
	if nodeIndex < 0 {
		return TalentNodeSwitchPolicy{}, false
	}
	policy, known := loadTalentNodePolicies().switches[[2]uint32{gridHash, uint32(nodeIndex)}]
	if !known {
		return TalentNodeSwitchPolicy{}, false
	}
	policy.RequiredNodes = append([]int(nil), policy.RequiredNodes...)
	policy.RequiredAnyNodes = append([]int(nil), policy.RequiredAnyNodes...)
	policy.Sources = append([]string(nil), policy.Sources...)
	policy.SameSetNodes = append([]int(nil), policy.SameSetNodes...)
	return policy, true
}
