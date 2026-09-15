package investment

import (
	_ "embed"
	"encoding/json"
)

//go:embed customization.json
var customizationJSON []byte
var customization = func() struct{ Faces, Colors, Channels map[uint32]int } {
	var raw struct{ Faces, Colors, Channels []uint32 }
	if err := json.Unmarshal(customizationJSON, &raw); err != nil {
		panic(err)
	}
	index := func(values []uint32) map[uint32]int {
		out := make(map[uint32]int, len(values))
		for n, hash := range values {
			if _, found := out[hash]; !found {
				out[hash] = n
			}
		}
		return out
	}
	return struct{ Faces, Colors, Channels map[uint32]int }{index(raw.Faces), index(raw.Colors), index(raw.Channels)}
}()

func CustomizationIndex(hash uint32, face bool) (int, bool) {
	// Empty FNV name is the API representation of the -1 asset selector.
	if hash == 0x811c9dc5 {
		return -1, true
	}
	if face {
		n, ok := customization.Faces[hash]
		return n, ok
	}
	n, ok := customization.Colors[hash]
	return n, ok
}

func DyeChannelIndex(hash uint32) (int, bool) { n, ok := customization.Channels[hash]; return n, ok }

func DyeChannelHash(index int) (uint32, bool) {
	for hash, n := range customization.Channels {
		if n == index {
			return hash, true
		}
	}
	return 0, false
}

func CustomizationHash(index int, face bool) (uint32, bool) {
	if index == -1 {
		return 0x811c9dc5, true
	}
	// Keep duplicate asset entries addressable by their native index too.
	var raw struct{ Faces, Colors []uint32 }
	if json.Unmarshal(customizationJSON, &raw) != nil {
		return 0, false
	}
	values := raw.Colors
	if face {
		values = raw.Faces
	}
	if index < 0 || index >= len(values) {
		return 0, false
	}
	return values[index], true
}
