package investment

import (
	_ "embed"
	"encoding/json"
)

type TalentStep struct {
	Step          int      `json:"step"`
	Property      int      `json:"property"`
	PropertyCount int      `json:"propertyCount"`
	Abilities     [][2]int `json:"abilities"`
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
