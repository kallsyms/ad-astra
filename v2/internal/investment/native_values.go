package investment

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"slices"
	"sync"
)

// NativeValueEntryCount is selected 80801714 field12's fixed signed32 capacity.
// Package80a5f24b maps the first121 source slots into runtime scalar unlocks.
const NativeValueEntryCount = 1024
const NativeValuesProgressionKey = "native_values"

// CharacterNativeValues returns nil when no trusted baseline exists. Values are
// semantic signed32 integers; wire encoding applies the 0x80000000 bias.
func CharacterNativeValues(profile string) ([]int32, error) {
	var p struct {
		Values []int32 `json:"native_values"`
	}
	if err := json.Unmarshal([]byte(profile), &p); err != nil {
		return nil, fmt.Errorf("native values: %w", err)
	}
	if p.Values != nil && len(p.Values) != NativeValueEntryCount {
		return nil, fmt.Errorf("native values require %d entries", NativeValueEntryCount)
	}
	return p.Values, nil
}

//go:embed demo_native_values.json.gz
var demoNativeValuesGzip []byte

var loadDemoNativeValues = sync.OnceValue(parseDemoNativeValues)

func parseDemoNativeValues() map[string][]int32 {
	seeds := decodeEmbeddedGzipJSON[map[string]struct {
		Values []int32 `json:"values"`
	}](demoNativeValuesGzip)
	out := make(map[string][]int32, len(seeds))
	for name := range seeds {
		values := seeds[name].Values
		if len(values) != NativeValueEntryCount {
			panic("invalid native value demo baseline")
		}
		out[name] = values
	}
	return out
}

func DemoNativeValues(intro bool) []int32 {
	return slices.Clone(loadDemoNativeValues()[demoProfileName(intro)])
}
