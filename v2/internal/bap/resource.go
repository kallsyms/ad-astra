package bap

import (
	"encoding/binary"
	"errors"
	"fmt"
)

const resourceListParentHeaderLen = 21
const resourceListChildHeaderLen = 16
const maxUint32 = uint64(^uint32(0))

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
type ResourceList struct {
	Parents []ResourceParent
}

// Parent namespaces select the client resource manager; they are not row kinds.
const (
	ResourceParentWorld           uint32 = 0
	ResourceParentCompactActivity uint32 = 2
	ResourceParentRoster          uint32 = 3
	ResourceParentInvestment      uint32 = 4
)

type ResourceParent struct {
	Type     uint32
	Key      uint64
	Sequence uint32
	Flags    byte
	Children []ResourceChild
}

type ResourceChild struct {
	Token uint32
	Key   uint64
	Body  []byte
}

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

func (c ResourceChild) IsZeroLengthUpdate() bool {
	return len(c.Body) == 0
}

func ParseResourceListPayload(payload []byte) (ResourceList, error) {
	if len(payload) < 4 {
		return ResourceList{}, fmt.Errorf("resource list too short: %d", len(payload))
	}

	parentCount := binary.BigEndian.Uint32(payload[:4])
	offset := 4
	if parentCount > uint32((len(payload)-offset)/resourceListParentHeaderLen) {
		return ResourceList{}, fmt.Errorf("resource list parent count %d exceeds remaining payload %d", parentCount, len(payload)-offset)
	}
	out := ResourceList{Parents: make([]ResourceParent, 0, parentCount)}
	for parentIndex := uint32(0); parentIndex < parentCount; parentIndex++ {
		if len(payload)-offset < resourceListParentHeaderLen {
			return ResourceList{}, fmt.Errorf("resource parent %d truncated at offset %#x", parentIndex, offset)
		}

		parent := ResourceParent{
			Type:     binary.BigEndian.Uint32(payload[offset : offset+4]),
			Key:      binary.BigEndian.Uint64(payload[offset+4 : offset+12]),
			Sequence: binary.BigEndian.Uint32(payload[offset+12 : offset+16]),
			Flags:    payload[offset+16],
		}
		childCount := binary.BigEndian.Uint32(payload[offset+17 : offset+21])
		offset += resourceListParentHeaderLen

		if childCount > uint32((len(payload)-offset)/resourceListChildHeaderLen) {
			return ResourceList{}, fmt.Errorf("resource parent %d child count %d exceeds remaining payload %d", parentIndex, childCount, len(payload)-offset)
		}
		parent.Children = make([]ResourceChild, 0, childCount)
		for childIndex := uint32(0); childIndex < childCount; childIndex++ {
			if len(payload)-offset < resourceListChildHeaderLen {
				return ResourceList{}, fmt.Errorf("resource parent %d child %d truncated at offset %#x", parentIndex, childIndex, offset)
			}
			bodyLen := binary.BigEndian.Uint32(payload[offset+12 : offset+16])
			if uint32(len(payload)-offset-resourceListChildHeaderLen) < bodyLen {
				return ResourceList{}, fmt.Errorf("resource parent %d child %d body truncated at offset %#x: len %d", parentIndex, childIndex, offset, bodyLen)
			}

			bodyStart := offset + resourceListChildHeaderLen
			bodyEnd := bodyStart + int(bodyLen)
			parent.Children = append(parent.Children, ResourceChild{
				Token: binary.BigEndian.Uint32(payload[offset : offset+4]),
				Key:   binary.BigEndian.Uint64(payload[offset+4 : offset+12]),
				Body:  append([]byte(nil), payload[bodyStart:bodyEnd]...),
			})
			offset = bodyEnd
		}

		out.Parents = append(out.Parents, parent)
	}

	if offset != len(payload) {
		return ResourceList{}, fmt.Errorf("resource list has %d trailing bytes", len(payload)-offset)
	}
	return out, nil
}

func (l ResourceList) MarshalPayload() ([]byte, error) {
	if uint64(len(l.Parents)) > maxUint32 {
		return nil, errors.New("resource list parent count overflows u32")
	}

	total := 4
	for i, parent := range l.Parents {
		if uint64(len(parent.Children)) > maxUint32 {
			return nil, fmt.Errorf("resource parent %d child count overflows u32", i)
		}
		total += resourceListParentHeaderLen
		for j, child := range parent.Children {
			if uint64(len(child.Body)) > maxUint32 {
				return nil, fmt.Errorf("resource parent %d child %d body length overflows u32", i, j)
			}
			total += resourceListChildHeaderLen + len(child.Body)
		}
	}

	out := make([]byte, total)
	binary.BigEndian.PutUint32(out[:4], uint32(len(l.Parents)))
	offset := 4
	for _, parent := range l.Parents {
		binary.BigEndian.PutUint32(out[offset:offset+4], parent.Type)
		binary.BigEndian.PutUint64(out[offset+4:offset+12], parent.Key)
		binary.BigEndian.PutUint32(out[offset+12:offset+16], parent.Sequence)
		out[offset+16] = parent.Flags
		binary.BigEndian.PutUint32(out[offset+17:offset+21], uint32(len(parent.Children)))
		offset += resourceListParentHeaderLen

		for _, child := range parent.Children {
			binary.BigEndian.PutUint32(out[offset:offset+4], child.Token)
			binary.BigEndian.PutUint64(out[offset+4:offset+12], child.Key)
			binary.BigEndian.PutUint32(out[offset+12:offset+16], uint32(len(child.Body)))
			copy(out[offset+16:], child.Body)
			offset += resourceListChildHeaderLen + len(child.Body)
		}
	}
	return out, nil
}

func (l ResourceList) ParentCount() int {
	return len(l.Parents)
}

func (l ResourceList) ChildCount() int {
	count := 0
	for _, parent := range l.Parents {
		count += len(parent.Children)
	}
	return count
}

func (l ResourceList) Clone() ResourceList {
	out := ResourceList{Parents: make([]ResourceParent, len(l.Parents))}
	for i, parent := range l.Parents {
		out.Parents[i] = ResourceParent{
			Type:     parent.Type,
			Key:      parent.Key,
			Sequence: parent.Sequence,
			Flags:    parent.Flags,
			Children: make([]ResourceChild, len(parent.Children)),
		}
		for j, child := range parent.Children {
			out.Parents[i].Children[j] = ResourceChild{
				Token: child.Token,
				Key:   child.Key,
				Body:  append([]byte(nil), child.Body...),
			}
		}
	}
	return out
}
