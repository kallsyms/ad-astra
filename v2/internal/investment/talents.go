package investment

import (
	_ "embed"
	"sync"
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

// ItemCreationParameters supplies the three independent native 80801711 inputs
// for an authored grant. They are not the provider primary stat or stored Power.
// Omitted grant parameters retain the existing caller-specific fallback policy.
type ItemCreationParameters struct {
	ItemLevel     int32
	RequiredLevel int32
	QualityLevel  int16
}

// TalentState is the materialized 80801846 state, separate from provider JSON.
// Nodes encode native step state: a nonzero value identifies step value-1;
// zero is inactive. Native switches clear the previous same-set alternative,
// so this is not durable purchase history. Sequential nodes also use this byte
// for upgrade progress, distinct from the API's flattened step index.
type TalentState struct {
	// ItemLevel is the native base/creation-level input (80801711.0),
	// distinct from displayed Attack/Defense and character Light. The client
	// derives item stats from this input and the quality scalar below.
	ItemLevel int `json:"itemLevel"`
	// RequiredLevel is the character-level equip prerequisite (80801711.1),
	// independent of the item's base level and derived Attack/Defense.
	RequiredLevel int `json:"requiredLevel"`
	// QualityLevel is the native quality scalar (80801711.2), not TierType
	// rarity or displayed Attack. Same-item native controls are recorded in
	// progress_logs/2026-10-26-visual-semantics/equipment/eq-quality-001-result.json.
	QualityLevel int `json:"qualityLevel"`
	// Grid selects an installed talent-grid record, separate from the XP curve.
	Grid int `json:"grid"`
	// Progression selects the installed XP-to-rank curve used by the native
	// Upgrade editor's progress rings and node markers; XP is held separately.
	Progression int        `json:"progression"`
	XP          [3]int32   `json:"xp"`
	Nodes       [36]byte   `json:"nodes"`
	Rolls       [8]byte    `json:"rolls"`
	Abilities   [5][3]int8 `json:"abilities"`
}

//go:embed talent_grids.json.gz
var talentGzip []byte

var (
	talentGridsOnce       sync.Once
	talentGrids           map[uint32]TalentGrid
	talentGridHashByIndex map[int]uint32
)

func ensureTalentGridsLoaded() {
	talentGridsOnce.Do(func() {
		doc := decodeEmbeddedGzipJSON[struct{ Grids []TalentGrid }](talentGzip)
		byHash := make(map[uint32]TalentGrid, len(doc.Grids))
		hashByIndex := make(map[int]uint32, len(doc.Grids))
		for _, g := range doc.Grids {
			byHash[g.Hash] = g
			hashByIndex[g.Index] = g.Hash
		}
		talentGrids = byHash
		talentGridHashByIndex = hashByIndex
	})
}

func talentGridByIndex(index int) (TalentGrid, bool) {
	ensureTalentGridsLoaded()
	if hash, ok := talentGridHashByIndex[index]; ok {
		if g, exists := talentGrids[hash]; exists && g.Index == index {
			return g, true
		}
	}
	if len(talentGrids) == len(talentGridHashByIndex) {
		return TalentGrid{}, false
	}
	for _, g := range talentGrids {
		if g.Index == index {
			return g, true
		}
	}
	return TalentGrid{}, false
}

func TalentGridByHash(hash uint32) (TalentGrid, bool) {
	ensureTalentGridsLoaded()
	g, ok := talentGrids[hash]
	return g, ok
}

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
		if n < 0 || n >= len(s.Nodes) {
			continue
		}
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
				if a[0] >= 0 && a[0] < len(s.Abilities) {
					s.Abilities[a[0]] = [3]int8{int8(n), int8(step.Step), int8(a[1])}
				}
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
	grid, ok := talentGridByIndex(state.Grid)
	if !ok {
		return out
	}
	for slot, selected := range state.Abilities {
		nodeIndex, stepIndex, abilityIndex := int(selected[0]), int(selected[1]), int(selected[2])
		if nodeIndex < 0 || nodeIndex >= len(grid.Nodes) || nodeIndex >= len(state.Nodes) || stepIndex < 0 || abilityIndex < 0 {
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
	grid, ok := talentGridByIndex(state.Grid)
	if !ok {
		return nil
	}
	var out []int16
	for n, node := range grid.Nodes {
		if n >= len(state.Nodes) {
			break
		}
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
	return out
}
