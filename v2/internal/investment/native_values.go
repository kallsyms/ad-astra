package investment

import (
	_ "embed"
	"encoding/json"
	"fmt"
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

//go:embed demo_native_values.json
var demoNativeValuesJSON []byte

func DemoNativeValues(intro bool) []int32 {
	var seeds map[string]struct {
		Values []int32 `json:"values"`
	}
	if err := json.Unmarshal(demoNativeValuesJSON, &seeds); err != nil {
		panic(err)
	}
	name := "tower-solo-gold"
	if intro {
		name = "guardian-intro"
	}
	values := seeds[name].Values
	if len(values) != NativeValueEntryCount {
		panic("invalid native value demo baseline")
	}
	return values
}
