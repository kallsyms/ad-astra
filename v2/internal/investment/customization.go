package investment

import (
	_ "embed"
	"sync"
)

//go:embed customization.json.gz
var customizationGzip []byte

type customizationCatalog struct {
	Faces, Colors, Channels map[uint32]int
	FaceHashes, ColorHashes []uint32
}

var loadCustomization = sync.OnceValue(func() customizationCatalog {
	raw := decodeEmbeddedGzipJSON[struct{ Faces, Colors, Channels []uint32 }](customizationGzip)
	index := func(values []uint32) map[uint32]int {
		out := make(map[uint32]int, len(values))
		for n, hash := range values {
			if _, found := out[hash]; !found {
				out[hash] = n
			}
		}
		return out
	}
	return customizationCatalog{index(raw.Faces), index(raw.Colors), index(raw.Channels), raw.Faces, raw.Colors}
})

func CustomizationIndex(hash uint32, face bool) (int, bool) {
	// Empty FNV name is the API representation of the -1 asset selector.
	if hash == 0x811c9dc5 {
		return -1, true
	}
	catalog := loadCustomization()
	if face {
		n, ok := catalog.Faces[hash]
		return n, ok
	}
	n, ok := catalog.Colors[hash]
	return n, ok
}

func DyeChannelIndex(hash uint32) (int, bool) {
	n, ok := loadCustomization().Channels[hash]
	return n, ok
}

func DyeChannelHash(index int) (uint32, bool) {
	for hash, n := range loadCustomization().Channels {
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
	catalog := loadCustomization()
	values := catalog.ColorHashes
	if face {
		values = catalog.FaceHashes
	}
	if index < 0 || index >= len(values) {
		return 0, false
	}
	return values[index], true
}
