package investment

import (
	_ "embed"
	"encoding/json"
)

type TalentStep struct {
	InitiallyUnlocked bool     `json:"initiallyUnlocked"`
	Step              int      `json:"step"`
	Property          int      `json:"property"`
	PropertyCount     int      `json:"propertyCount"`
	Abilities         [][2]int `json:"abilities"`
	PassivePerks      []int16  `json:"passivePerks"`
	AbilityPatterns   []int8   `json:"abilityPatterns"`
}
type TalentNode struct {
	Hash      uint32       `json:"hash"`
	Variable  int          `json:"variable"`
	StepCount int          `json:"stepCount"`
	Steps     []TalentStep `json:"steps"`
}
type TalentGrid struct {
	Hash            uint32       `json:"hash"`
	Index           int          `json:"index"`
	Progression     int          `json:"progression"`
	ProgressionHash uint32       `json:"progressionHash"`
	Limits          []int        `json:"limits"`
	Nodes           []TalentNode `json:"nodes"`
}

// TalentState is the materialized 80801846 state, separate from provider JSON.
// Nodes store acquired native step + 1 (zero means inactive), not API step
// indices: the API flattens a native step's randomized properties into steps.
type TalentState struct {
	ItemLevel     int        `json:"itemLevel"`
	RequiredLevel int        `json:"requiredLevel"`
	QualityLevel  int        `json:"qualityLevel"`
	Grid          int        `json:"grid"`
	Progression   int        `json:"progression"`
	XP            [3]int32   `json:"xp"`
	Nodes         [36]byte   `json:"nodes"`
	Rolls         [8]byte    `json:"rolls"`
	Abilities     [5][3]int8 `json:"abilities"`
}

//go:embed talent_grids.json
var talentJSON []byte
var talentGrids = func() map[uint32]TalentGrid {
	var doc struct{ Grids []TalentGrid }
	if err := json.Unmarshal(talentJSON, &doc); err != nil {
		panic(err)
	}
	out := map[uint32]TalentGrid{}
	for _, g := range doc.Grids {
		out[g.Hash] = g
	}
	return out
}()

func TalentGridByHash(hash uint32) (TalentGrid, bool) { g, ok := talentGrids[hash]; return g, ok }

// InitialTalentState applies only definition-declared automatic zero-XP steps.
// It chooses the canonical first legal roll; imported or earned state replaces
// this initialization and is never recreated during outbound projection.
func InitialTalentState(kind uint16) TalentState {
	s := TalentState{Grid: -1, Progression: -1}
	for n := range s.Abilities {
		s.Abilities[n] = [3]int8{-1, -1, -1}
	}
	d, ok := APIItemByRawKind(kind)
	if !ok {
		return s
	}
	g, ok := TalentGridByHash(d.TalentGridHash)
	if !ok {
		return s
	}
	s.Grid, s.Progression = g.Index, g.Progression
	for n, node := range g.Nodes {
		for _, step := range node.Steps {
			if !step.InitiallyUnlocked {
				continue
			}
			property := step.PropertyCount - 1
			if node.Variable >= 0 {
				property = 0
			}
			if step.Step != 0 || step.Property != property {
				continue
			}
			s.Nodes[n] = 1
			for _, a := range step.Abilities {
				s.Abilities[a[0]] = [3]int8{int8(n), int8(step.Step), int8(a[1])}
			}
			break
		}
	}
	return s
}

// ActiveAbilityPatterns resolves the stored native node/step/ability selections
// through the package definitions. Random properties use the same modular roll
// selection as the client and importer; absent or invalid selections stay empty.
func ActiveAbilityPatterns(state TalentState) [5]int8 {
	out := [5]int8{-1, -1, -1, -1, -1}
	var grid TalentGrid
	for _, g := range talentGrids {
		if g.Index == state.Grid {
			grid = g
			break
		}
	}
	for slot, selected := range state.Abilities {
		nodeIndex, stepIndex, abilityIndex := int(selected[0]), int(selected[1]), int(selected[2])
		if nodeIndex < 0 || nodeIndex >= len(grid.Nodes) || stepIndex < 0 || abilityIndex < 0 {
			continue
		}
		node := grid.Nodes[nodeIndex]
		if int(state.Nodes[nodeIndex]) <= stepIndex {
			continue
		}
		for _, step := range node.Steps {
			if step.Step != stepIndex || step.PropertyCount <= 0 {
				continue
			}
			property := step.PropertyCount - 1
			if node.Variable >= 0 && node.Variable < len(state.Rolls) {
				property = int(state.Rolls[node.Variable]) % step.PropertyCount
			}
			if step.Property != property || abilityIndex >= len(step.AbilityPatterns) {
				continue
			}
			for _, a := range step.Abilities {
				if a == [2]int{slot, abilityIndex} {
					out[slot] = step.AbilityPatterns[abilityIndex]
				}
			}
		}
	}
	return out
}

// ActivePassivePerks resolves the same stored native node/step/random-property
// selections as active abilities. The definition's 80804628 list contains
// compact sandbox perk indices, not public perk hashes or earned counters.
func ActivePassivePerks(state TalentState) []int16 {
	var out []int16
	for _, grid := range talentGrids {
		if grid.Index != state.Grid {
			continue
		}
		for n, node := range grid.Nodes {
			acquired := int(state.Nodes[n]) - 1
			if acquired < 0 {
				continue
			}
			for _, step := range node.Steps {
				if step.Step != acquired || step.PropertyCount <= 0 {
					continue
				}
				property := step.PropertyCount - 1
				if node.Variable >= 0 && node.Variable < len(state.Rolls) {
					property = int(state.Rolls[node.Variable]) % step.PropertyCount
				}
				if step.Property == property {
					out = append(out, step.PassivePerks...)
				}
			}
		}
		break
	}
	return out
}
