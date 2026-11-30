package investment

import (
	_ "embed"
	"encoding/json"
	"sync"
)

// Public progression hashes, resolved to native slots through the package catalog.
const (
	ProgressionCharacterLevel     uint32 = 1716568313
	ProgressionDisplayXP          uint32 = 3298204156
	ProgressionVanguardReputation uint32 = 3233510749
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

var (
	progressionsOnce       sync.Once
	progressionDefinitions []ProgressionDefinition
	progressionIndexByHash map[uint32]int
)

func ensureProgressionsLoaded() {
	progressionsOnce.Do(func() {
		var c struct{ Progressions []ProgressionDefinition }
		if err := json.Unmarshal(progressionJSON, &c); err != nil {
			panic(err)
		}
		byHash := make(map[uint32]int, len(c.Progressions))
		for i, d := range c.Progressions {
			if _, exists := byHash[d.Hash]; !exists {
				byHash[d.Hash] = i
			}
		}
		progressionDefinitions = c.Progressions
		progressionIndexByHash = byHash
	})
}

func ProgressionDefinitions() []ProgressionDefinition {
	ensureProgressionsLoaded()
	out := make([]ProgressionDefinition, len(progressionDefinitions))
	for i, d := range progressionDefinitions {
		out[i] = cloneProgressionDefinition(d)
	}
	return out
}
func ProgressionByHash(hash uint32) (ProgressionDefinition, bool) {
	ensureProgressionsLoaded()
	if idx, ok := progressionIndexByHash[hash]; ok && idx < len(progressionDefinitions) && progressionDefinitions[idx].Hash == hash {
		return cloneProgressionDefinition(progressionDefinitions[idx]), true
	}
	for _, d := range progressionDefinitions {
		if d.Hash == hash {
			return cloneProgressionDefinition(d), true
		}
	}
	return ProgressionDefinition{}, false
}

func cloneProgressionDefinition(d ProgressionDefinition) ProgressionDefinition {
	d.Steps = append([]int64(nil), d.Steps...)
	return d
}

// CharacterXPProgressions are the two character counters credited by the
// supported mission XP policy. Equipment and subclass XP are separate state.
func CharacterXPProgressions() [2]ProgressionDefinition {
	var out [2]ProgressionDefinition
	for i, hash := range [...]uint32{ProgressionDisplayXP, ProgressionCharacterLevel} {
		d, ok := ProgressionByHash(hash)
		if !ok {
			panic("character XP progression missing from embedded catalog")
		}
		out[i] = d
	}
	return out
}
func (d ProgressionDefinition) Rank(total int64) (level int, progress, next int64) {
	if total < 0 {
		total = 0
	}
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
