package bap

import (
	"encoding/binary"
	"errors"
	"fmt"
)

const resourceListParentHeaderLen = 21
const resourceListChildHeaderLen = 16
const maxUint32 = uint64(^uint32(0))

// ResourceList is the structured payload for BAP id 0x7b.
//
// The child bodies are schema-directed bitstreams. Until more schemas are
// mapped, keep them as opaque row payloads but preserve their token/key
// identity in ResourceChild.
type ResourceList struct {
	Parents []ResourceParent
}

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

func resourceListPayload(list ResourceList) []byte {
	payload, err := list.MarshalPayload()
	if err != nil {
		panic(err)
	}
	return payload
}
