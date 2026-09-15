package investment

import (
	_ "embed"
	"encoding/json"
)

// Public progression hashes, resolved to native slots through the package catalog.
const (
	ProgressionCharacterLevel uint32 = 1716568313
	ProgressionDisplayXP      uint32 = 3298204156
)

type ProgressionDefinition struct {
	Hash    uint32  `json:"hash"`
	Slot    int     `json:"slot"`
	Runtime int     `json:"runtime"`
	Name    string  `json:"name"`
	Repeat  bool    `json:"repeat"`
	Steps   []int64 `json:"steps"`
}

//go:embed import_progressions.json
var progressionJSON []byte
var progressionDefinitions = func() []ProgressionDefinition {
	var c struct{ Progressions []ProgressionDefinition }
	if err := json.Unmarshal(progressionJSON, &c); err != nil {
		panic(err)
	}
	return c.Progressions
}()

func ProgressionDefinitions() []ProgressionDefinition {
	return append([]ProgressionDefinition(nil), progressionDefinitions...)
}
func ProgressionByHash(hash uint32) (ProgressionDefinition, bool) {
	for _, d := range progressionDefinitions {
		if d.Hash == hash {
			return d, true
		}
	}
	return ProgressionDefinition{}, false
}
func (d ProgressionDefinition) Rank(total int64) (level int, progress, next int64) {
	for _, n := range d.Steps {
		if n < 0 || total < n {
			return level, total, n
		}
		total -= n
		level++
	}
	if d.Repeat && len(d.Steps) > 0 {
		n := d.Steps[len(d.Steps)-1]
		if n > 0 {
			return level + int(total/n), total % n, n
		}
	}
	return level, 0, 0
}
