package bap

import "github.com/kallsyms/ad-astra/internal/bapwire"

type ResourceList = bapwire.ResourceList
type ResourceParent = bapwire.ResourceParent
type ResourceChild = bapwire.ResourceChild

func ParseResourceListPayload(payload []byte) (ResourceList, error) {
	return bapwire.ParseResourceListPayload(payload)
}

const (
	BAP7BTokenAccountContainer uint32 = 0xb5df2907
	BAP7BTokenSelectedActivity uint32 = 0xeb4b8439
	BAP7BTokenCompactActivity  uint32 = 0xe274e8af
	BAP7BTokenCharacterState   uint32 = 0x30d274d2
	BAP7BTokenRuntimeItem      uint32 = 0x0eb6ac38
	BAP7BTokenType0Link        uint32 = 0x1d7bb8f6
	BAP7BTokenType2Link        uint32 = 0x3e3ace74
)

// ResourceList is the structured payload for BAP id 0x7b.
//
// The child bodies are schema-directed bitstreams. Until more schemas are
// mapped, keep them as opaque row payloads but preserve their token/key
// identity in ResourceChild.

// Parent namespaces select the client resource manager; they are not row kinds.
const (
	ResourceParentWorld           uint32 = 0
	ResourceParentCompactActivity uint32 = 2
	ResourceParentRoster          uint32 = 3
	ResourceParentInvestment      uint32 = 4
)

// ResourceChildBody is the typed layer over a child schema bitstream. Most
// current bodies remain opaque, but zero-length updates are semantic row
// invalidations and should be modeled explicitly rather than as malformed rows.
type ResourceChildBody interface {
	SchemaBits() []byte
}

type OpaqueBitstream struct {
	Bytes []byte
}

func (b OpaqueBitstream) SchemaBits() []byte {
	return append([]byte(nil), b.Bytes...)
}

type ZeroLengthUpdate struct{}

func (ZeroLengthUpdate) SchemaBits() []byte {
	return nil
}

type AccountContainerB5DF struct {
	AccountKey      uint64
	Field23Raw      []byte
	Field24U64      *uint64
	Field25U32      *uint32
	KnownItemKeyBit *int
	Raw             []byte
}

type SelectedActivityEB4B struct {
	CharacterKey uint64
	Field6State  []byte
	Field10Value *uint32
	Raw          []byte
}

type CompactActivityE274 struct {
	CharacterKey  uint64
	RowKeyPresent bool
	StateS16      *int16
	SmallU8       *uint8
	Nested3Raw    []byte
	Nested4Raw    []byte
	Raw           []byte
}

type CharacterState30D struct {
	CharacterKey   uint64
	HeaderSmall    [3]uint8
	AppearanceRaw  []byte
	ProgressionRaw []byte
	RawTail        []byte
	Raw            []byte
}

type RuntimeItem0EB6 struct {
	RuntimeKey  uint64
	Root1Raw    []byte
	Root2Raw    []byte
	ItemKindRaw uint16
	Root4Raw    []byte
	Root5Raw    []byte
	Root6Raw    []byte
	Raw         []byte
}

type AccountCharacterLink struct {
	Token        uint32
	SchemaHandle uint32
	AccountKey   uint64
	CharacterKey uint64
	SmallState   int16
	RefRaw       []byte
	RawTail      []byte
	Raw          []byte
}

func BuildOpaqueResourceChild(token uint32, key uint64, body ResourceChildBody) ResourceChild {
	if body == nil {
		body = ZeroLengthUpdate{}
	}
	return ResourceChild{Token: token, Key: key, Body: body.SchemaBits()}
}

func BuildAccountContainerChild(v AccountContainerB5DF) ResourceChild {
	return BuildOpaqueResourceChild(BAP7BTokenAccountContainer, v.AccountKey, OpaqueBitstream{Bytes: v.Raw})
}

func BuildSelectedActivityChild(v SelectedActivityEB4B) ResourceChild {
	return BuildOpaqueResourceChild(BAP7BTokenSelectedActivity, v.CharacterKey, OpaqueBitstream{Bytes: v.Raw})
}

func BuildCompactActivityState(characterKey uint64, raw []byte) ResourceChild {
	return BuildOpaqueResourceChild(BAP7BTokenCompactActivity, characterKey, OpaqueBitstream{Bytes: raw})
}

func BuildCharacterStateChild(v CharacterState30D) ResourceChild {
	return BuildOpaqueResourceChild(BAP7BTokenCharacterState, v.CharacterKey, OpaqueBitstream{Bytes: v.Raw})
}

func BuildRuntimeItemChild(v RuntimeItem0EB6) ResourceChild {
	return BuildOpaqueResourceChild(BAP7BTokenRuntimeItem, v.RuntimeKey, OpaqueBitstream{Bytes: v.Raw})
}

func BuildAccountCharacterLink(v AccountCharacterLink) ResourceChild {
	return BuildOpaqueResourceChild(v.Token, v.AccountKey, OpaqueBitstream{Bytes: v.Raw})
}

func BuildZeroLengthResourceUpdate(token uint32, key uint64) ResourceChild {
	return BuildOpaqueResourceChild(token, key, ZeroLengthUpdate{})
}
