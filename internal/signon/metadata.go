package signon

import (
	"math"

	"github.com/kallsyms/ad-astra/internal/wire"
)

// NetworkProfileVector is the optional success field 9. Native 0x0028d9ec
// reads three float32 components; 0x00340f08 forwards them to network profiles
// and session telemetry. A geographic position is plausible, but its coordinate
// system and units remain unproven.
// A nil Options.NetworkProfileVector omits the field, leaving the client's
// existing vector unchanged (zero on initial construction) instead of
// advertising capture-specific player data.
type NetworkProfileVector struct {
	X float32
	Y float32
	Z float32
}

func (v NetworkProfileVector) marshal() []byte {
	out := wire.NewEncoder()
	out.Fixed32(1, math.Float32bits(v.X))
	out.Fixed32(2, math.Float32bits(v.Y))
	out.Fixed32(3, math.Float32bits(v.Z))
	return out.BytesValue()
}

// rootParameters preserves the ordered repeated field in root field 10.
// The root object stores count at +0x634 and values at +0x638;
// 0x0028dbd4 copies the values to session +0x4578. Semantics remain unknown.
type rootParameters struct {
	Unknown638 []uint32
}

func (p rootParameters) Marshal() []byte {
	out := wire.NewEncoder()
	for _, value := range p.Unknown638 {
		out.Varint(1, uint64(value))
	}
	return out.BytesValue()
}

var retailRootParameters = rootParameters{
	Unknown638: []uint32{0xe0000002, 0xe0000001},
}

// retailRootMetadata retains stable observed metadata without treating the
// unknown words as clocks or guessing their bit fields. Root field 5's public
// option is historically called SiloID; its retail bit decomposition is unknown.
type rootMetadata struct {
	SiloID      uint64
	Environment string
}

var retailRootMetadata = rootMetadata{
	SiloID:      0x90e7330801f40000,
	Environment: "ProdRetail:500",
}
