package signon

import "github.com/kallsyms/ad-astra/internal/wire"

// sessionParameters is success field 9. Native 0x0028d9ec copies these words
// from success +0x254/+0x258/+0x25c to session +0x41d8/+0x41dc/+0x41e0.
// Their downstream meanings remain unresolved; offsets are hexadecimal.
type sessionParameters struct {
	Unknown254 uint32
	Unknown258 uint32
	Unknown25C uint32
}

func (p sessionParameters) Marshal() []byte {
	out := wire.NewEncoder()
	out.Fixed32(1, p.Unknown254)
	out.Fixed32(2, p.Unknown258)
	out.Fixed32(3, p.Unknown25C)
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

var retailSessionParameters = sessionParameters{
	Unknown254: 0xc4d3de97,
	Unknown258: 0xc527a0ba,
	Unknown25C: 0x45183ee3,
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
