package bap

import (
	"encoding/binary"
	"fmt"
)

const GeneratedTokenLootPickup uint16 = 0x0259

type lootPickupResult uint8

const (
	lootPickupSucceeded lootPickupResult = 0
	// Reconstructed generic non-success policy. The native four-bit error field
	// is qualified; the specific D1 failure enum name is not captured. Related
	// builds list generic failure after success. Never encode denial as error0.
	lootPickupRejected lootPickupResult = 1
)

type LootPickupRequest struct {
	Category        int
	SourceSerial    int32
	SourceCharacter uint64
	AllocationID    int32
}

// Native808017ab is required80801796(result, sequence), then required818ff
// nonce. The two independently captured completions return a zero nonce; that
// field is not an inventory item key and must not be synthesized as a reward.
func buildLootPickupCompletion(sequence uint32) []byte {
	return buildLootPickupResult(lootPickupSucceeded, sequence)
}

func buildLootPickupResult(result lootPickupResult, sequence uint32) []byte {
	var writer SchemaBitWriter
	writeGeneratedCompletionHeader(&writer, GeneratedTokenLootPickup, uint8(result), int32(sequence>>4))
	writer.WriteUint(0x80000000, 32) // Zero signed source serial.
	writer.WriteUint(0, 64)          // Zero source character.
	writer.WriteUint(0x80000000, 32) // Zero signed allocation ID.
	return writer.Bytes()
}

// Native80801757 contains an ungated four-bit enum and808018ff nonce.
// Category5 is the observed generic-drop value; no broader enum meaning is
// inferred. Requests5346/5354 independently echo the allocation nonce.
func ParseLootPickupRequest(payload []byte) (LootPickupRequest, bool) {
	if len(payload) != 19 || binary.BigEndian.Uint16(payload[:2]) != GeneratedTokenLootPickup {
		return LootPickupRequest{}, false
	}
	reader := newBubbleReader(payload[2:])
	request := LootPickupRequest{
		Category:        int(reader.u(4)) - 1,
		SourceSerial:    int32(uint32(reader.u(32)) ^ 0x80000000),
		SourceCharacter: reader.u(64),
		AllocationID:    int32(uint32(reader.u(32)) ^ 0x80000000),
	}
	return request, reader.padding() && request.Category == 5 && request.SourceCharacter>>60 == 2 && request.AllocationID > 0
}

type lootAllocation struct {
	Slot            int
	RawKind         int   // Installed biased kind; -1 is the native disabled slot.
	Quantity        int32 // Current quest policy credits this amount; not a bauble count.
	Category        int
	SourceSerial    int32
	SourceCharacter uint64
	AllocationID    int32
	HasExtras       bool
}

type lootAllocationDelta struct {
	Counter *int32
	Slots   []lootAllocation
}

// Publish only selected-character field10, preserving all unrelated selected
// state. Empty array elements remain sparse; previously consumed slots carry
// an explicit disabled state so the native physical bauble is removed.
func buildLootAllocationDelta(state lootAllocationDelta) ([]byte, error) {
	bySlot := make(map[int]lootAllocation, len(state.Slots))
	for _, slot := range state.Slots {
		if slot.Slot < 0 || slot.Slot >= 64 || slot.RawKind != -1 && (slot.RawKind < 0x8000 || slot.RawKind > 0xffff) ||
			slot.Quantity < 0 || slot.Category < 0 || slot.Category > 14 || slot.HasExtras {
			return nil, fmt.Errorf("unsupported native loot allocation")
		}
		if _, exists := bySlot[slot.Slot]; exists {
			return nil, fmt.Errorf("duplicate native loot slot")
		}
		if slot.RawKind == -1 && (slot.Quantity != 0 || slot.Category != 0 || slot.SourceSerial != 0 || slot.SourceCharacter != 0 || slot.AllocationID != 0) {
			return nil, fmt.Errorf("disabled native loot slot retains live state")
		}
		if slot.RawKind != -1 && (slot.Quantity == 0 || slot.Category != 5 || slot.SourceCharacter>>60 != 2 || slot.AllocationID <= 0) {
			return nil, fmt.Errorf("live native loot slot lacks its owned nonce")
		}
		bySlot[slot.Slot] = slot
	}
	var writer SchemaBitWriter
	for field := range selectedSchemas[SchemaSelectedCharacter].Fields {
		writer.WriteBit(field == 10)
		if field != 10 {
			continue
		}
		writer.WriteBit(state.Counter != nil)
		if state.Counter != nil {
			if *state.Counter < 0 {
				return nil, fmt.Errorf("negative native allocation counter")
			}
			writer.WriteUint(uint64(uint32(*state.Counter)^0x80000000), 32)
		}
		writer.WriteBit(true) //80801701.field1, fixed64-element81829 array.
		for index := range 64 {
			slot, present := bySlot[index]
			if !present {
				for range 5 {
					writer.WriteBit(false)
				}
				continue
			}
			writer.WriteBit(true)
			kind := uint16(slot.RawKind)
			if slot.RawKind == -1 {
				kind = 0x7fff
			}
			writer.WriteUint(uint64(kind), 16)
			writer.WriteBit(true)
			writer.WriteUint(uint64(uint32(slot.Quantity)^0x80000000), 32)
			writer.WriteBit(true)
			writer.WriteUint(uint64(slot.Category+1), 4)
			writer.WriteBit(true)
			writer.WriteUint(uint64(uint32(slot.SourceSerial)^0x80000000), 32)
			writer.WriteUint(slot.SourceCharacter, 64)
			writer.WriteUint(uint64(uint32(slot.AllocationID)^0x80000000), 32)
			writer.WriteBit(false) //81829 optional extras; Shiplink policy has none.
		}
		writer.WriteBit(false) //80801701.field2.
		writer.WriteBit(false) //80801701.field3.
	}
	return writer.Bytes(), nil
}

func decodeLootAllocationDelta(body []byte) (lootAllocationDelta, error) {
	reader := newBubbleReader(body)
	fields, err := scanSelectedSchemaState(reader, SchemaSelectedCharacter, -1, 0, true)
	if err != nil {
		return lootAllocationDelta{}, err
	}
	if err := storyPadding(reader, len(body)); err != nil {
		return lootAllocationDelta{}, err
	}
	if !fields[10].Present {
		return lootAllocationDelta{}, nil
	}
	var result lootAllocationDelta
	allocation := fields[10].Children
	if allocation[0].Present {
		value := int32(uint32(allocation[0].Value) ^ 0x80000000)
		result.Counter = &value
	}
	if !allocation[1].Present {
		return result, nil
	}
	for index, wrapper := range allocation[1].Children {
		fields := wrapper.Children
		if !fields[0].Present && !fields[1].Present && !fields[2].Present && !fields[3].Present && !fields[4].Present {
			continue
		}
		if !fields[0].Present || !fields[1].Present || !fields[2].Present || !fields[3].Present {
			return lootAllocationDelta{}, fmt.Errorf("partial native loot allocation is not a complete slot")
		}
		kind := int(fields[0].Value)
		if kind == 0x7fff {
			kind = -1
		}
		nonce := fields[3].Children
		result.Slots = append(result.Slots, lootAllocation{Slot: index, RawKind: kind,
			Quantity: int32(uint32(fields[1].Value) ^ 0x80000000), Category: int(fields[2].Value) - 1,
			SourceSerial: int32(uint32(nonce[0].Children[0].Value) ^ 0x80000000), SourceCharacter: nonce[0].Children[1].Value,
			AllocationID: int32(uint32(nonce[1].Value) ^ 0x80000000), HasExtras: fields[4].Present})
	}
	return result, nil
}
