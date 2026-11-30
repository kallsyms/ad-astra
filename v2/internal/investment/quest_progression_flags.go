package investment

import (
	_ "embed"
	"sync"
)

//go:embed quest_progression_flags.json.gz
var questProgressionFlagsGzip []byte

var loadQuestProgressionFlags = sync.OnceValue(func() map[uint16][]QuestProgressionRequirement {
	catalog := decodeEmbeddedGzipJSON[struct {
		SourceSHA256 string `json:"sourceSHA256"`
		Progressions []struct {
			Hash  uint32 `json:"progressionHash"`
			Rules []struct {
				RuntimeID uint16 `json:"runtimeFlag"`
				MinRank   int    `json:"minRank"`
			} `json:"rules"`
		} `json:"progressions"`
	}](questProgressionFlagsGzip)
	if catalog.SourceSHA256 != "5e923583d06bbbdecb7e2bcb663469a805ebc6182a079726c53b05175f759157" {
		panic("quest progression flag source mismatch")
	}
	out := make(map[uint16][]QuestProgressionRequirement)
	for _, progression := range catalog.Progressions {
		if _, known := ProgressionByHash(progression.Hash); !known {
			continue // An unimplemented native progression remains unresolved.
		}
		for _, rule := range progression.Rules {
			if rule.MinRank < 1 {
				panic("invalid native progression flag rank")
			}
			out[rule.RuntimeID] = append(out[rule.RuntimeID], QuestProgressionRequirement{Hash: progression.Hash, MinRank: rule.MinRank})
		}
	}
	return out
})

// Native source8 only enables flags. Multiple producers are alternatives, so
// any matching owned progression rank is sufficient; no history is written.
func QuestComputedFlagProgressions(runtimeID uint16) []QuestProgressionRequirement {
	return append([]QuestProgressionRequirement(nil), loadQuestProgressionFlags()[runtimeID]...)
}
