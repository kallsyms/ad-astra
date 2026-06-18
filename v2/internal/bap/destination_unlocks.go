package bap

import "strings"

const (
	type4RouteBit4CDescriptorKey = 0xe5ad5231721d2d43
	type4RouteBit4DDescriptorKey = 0x93179419e7eb3bb2
	type4RouteBit4EDescriptorKey = 0x39103557c456a048
	type4RouteBit4FDescriptorKey = 0xfd783812182c38e3
	type4Class0ChildHeaderToken  = 0x88190fe1
)

type destinationUnlockBodyMode int

const (
	destinationUnlockBodyMinimal destinationUnlockBodyMode = iota
	destinationUnlockBodyField3Stage20
)

type destinationUnlockResourceRow struct {
	key  uint64
	body destinationUnlockBodyMode
}

var destinationUnlockDependencyKeys = []uint64{
	// Ported from the old Stage20 route-resource diagnostics. These are the
	// route branch/package/selector/source rows that sat next to the 0x4c/0x4e
	// route bit descriptors in static package analysis.
	0x0000000070037e22,
	0xf1c2f4c2bcc0c446,
	0x00000000b4ad3452,
	0x9bd5f6b74e1ee9af,
	0xa7deec214caee1cb,
	0x44453e42388d4bef,
	0x19b23bff8e0b2203,
	0x3a3c6696507daf1a,
	0x00000000b82eac56,
	0x00000000a50bcb42,
	0x26e802d776adc197,
	0x00000000869e4b9f,
	0x00000000b5fe16a5,
	0x000000002f9af702,
	0x0000000050da29e8,
	0xd867a6127bdf6671,
	0x537e615d7dccd2d7,
	0x76fadc9a6ef5051c,
	0xb25d4a440572c1af,
	0xa7082b5bbacaf3fa,
	0x38b4af906dfd3218,
	0x5a57a99656ff5c52,
	0xacc210fcc5d55b49,
	0x00000000609a75f0,
	0x41ab3c3150b09277,
	0x000000003c22e1da,
	0x000000006bfa47d2,
	0x00000000cdc8f2b2,
	0x00000000d21c3a38,
	0x67781cea24371eb5,
	0xcbbc3b66595648c7,
	0xe91dc9d6ce3a53db,
	0x00000000cccbecb2,
	0x2e86ce22cfabebe6,
	0xe57b39d18dcb069e,
	0x000000002f4ef26b,
	0x00000000cc89a6bd,
	0x000000002ff97421,
	0x08e0b32b5562154b,
	0x000000000d20b3dd,
	0x0000000080aa24e2,
	0x0000000080aa2615,
}

func normalizeDestinationUnlockMode(mode string) string {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case "", "none", "off", "false", "0":
		return ""
	case "routebits4c4e", "4c4e":
		return "routebits4c4e"
	case "routebits4d4f", "4d4f":
		return "routebits4d4f"
	case "routebits", "routebits4c4d4e4f", "4c4d4e4f":
		return "routebits4c4d4e4f"
	case "all", "full", "deps", "dependencies", "routebits-deps", "routebits4c4d4e4f-deps":
		return "routebits4c4d4e4f-deps"
	case "account", "embedded", "account-embedded", "profile":
		return "account-embedded"
	default:
		return ""
	}
}

func destinationUnlockRouteKeys(mode string) []uint64 {
	switch normalizeDestinationUnlockMode(mode) {
	case "routebits4c4e":
		return []uint64{type4RouteBit4CDescriptorKey, type4RouteBit4EDescriptorKey}
	case "routebits4d4f":
		return []uint64{type4RouteBit4DDescriptorKey, type4RouteBit4FDescriptorKey}
	case "routebits4c4d4e4f", "routebits4c4d4e4f-deps":
		return []uint64{
			type4RouteBit4CDescriptorKey,
			type4RouteBit4DDescriptorKey,
			type4RouteBit4EDescriptorKey,
			type4RouteBit4FDescriptorKey,
		}
	default:
		return nil
	}
}

func destinationUnlockRows(mode string) []destinationUnlockResourceRow {
	keys := destinationUnlockRouteKeys(mode)
	if len(keys) == 0 {
		return nil
	}
	out := make([]destinationUnlockResourceRow, 0, len(keys)+len(destinationUnlockDependencyKeys))
	seen := make(map[uint64]bool)
	for _, key := range keys {
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, destinationUnlockResourceRow{key: key, body: destinationUnlockBodyMinimal})
	}
	if normalizeDestinationUnlockMode(mode) != "routebits4c4d4e4f-deps" {
		return out
	}
	for _, key := range destinationUnlockDependencyKeys {
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, destinationUnlockResourceRow{key: key, body: destinationUnlockBodyField3Stage20})
	}
	return out
}

func buildDestinationUnlockResourceLists(mode string, nextSequence func(parentKey uint64) uint32) []ResourceList {
	if normalizeDestinationUnlockMode(mode) == "account-embedded" {
		return buildAccountEmbeddedDestinationUnlockResourceLists(nextSequence)
	}
	rows := destinationUnlockRows(mode)
	if len(rows) == 0 {
		return nil
	}
	out := make([]ResourceList, 0, len(rows)*2)
	for _, row := range rows {
		out = append(out,
			ResourceList{Parents: []ResourceParent{{
				Type:     4,
				Key:      row.key,
				Sequence: nextSequence(row.key),
				Flags:    1,
			}}},
			ResourceList{Parents: []ResourceParent{{
				Type:     4,
				Key:      row.key,
				Sequence: nextSequence(row.key),
				Flags:    1,
				Children: []ResourceChild{{
					Token: type4Class0ChildHeaderToken,
					Key:   row.key,
					Body:  buildType4Class0BodyForKey(row.key, row.body),
				}},
			}}},
		)
	}
	return out
}

func buildAccountEmbeddedDestinationUnlockResourceLists(nextSequence func(parentKey uint64) uint32) []ResourceList {
	return []ResourceList{{
		Parents: []ResourceParent{{
			Type:     4,
			Key:      defaultAccountParentKey,
			Sequence: nextSequence(defaultAccountParentKey),
			Flags:    1,
			Children: []ResourceChild{{
				Token: BAP7BTokenAccountContainer,
				Key:   defaultAccountParentKey,
				Body:  buildAccountEmbeddedDestinationUnlockBody(defaultAccountParentKey),
			}},
		}},
	}}
}

func buildAccountEmbeddedDestinationUnlockBody(accountKey uint64) []byte {
	var bits SchemaBitWriter

	// 0x80801803 is a one-field wrapper around 0x808018c7. The wrapper field
	// has no presence bit, so this starts directly at 0x808018c7 field 0.
	// In the v1.24 descriptor, field 5 is the nested 0x80801716
	// route/progression block. Field 4 is present-but-empty in the Tower gold
	// bootstrap row, so this mirrors that shape before setting field 5.
	bits.WriteBit(true)
	bits.WriteUint(accountKey, 64)

	bits.WriteBit(false) // field 1 absent.
	bits.WriteBit(false) // field 2 absent.
	bits.WriteBit(false) // field 3 absent.
	bits.WriteBit(true)  // field 4: nested 0x808019c6.
	bits.WriteBit(false) // field 4.0 absent.
	bits.WriteBit(true)  // field 5: nested 0x80801716.
	writeDestinationRouteProgressionStage20(&bits)
	for i := 6; i <= 25; i++ {
		bits.WriteBit(false)
	}

	return bits.Bytes()
}

func buildType4Class0MinimalBodyForKey(key uint64) []byte {
	return buildType4Class0BodyForKey(key, destinationUnlockBodyMinimal)
}

func buildType4Class0BodyForKey(key uint64, mode destinationUnlockBodyMode) []byte {
	var bits SchemaBitWriter

	bits.WriteBit(true)
	bits.WriteUint(key, 64)

	bits.WriteBit(false) // field 1 absent.
	bits.WriteBit(false) // field 2 absent.
	bits.WriteBit(mode == destinationUnlockBodyField3Stage20)
	if mode == destinationUnlockBodyField3Stage20 {
		writeDestinationRouteProgressionStage20(&bits)
	}
	bits.WriteBit(false) // field 4 absent.
	bits.WriteBit(false) // field 5 absent.
	bits.WriteBit(false) // field 6 absent.
	bits.WriteBit(false) // field 7 absent.
	for i := 0; i < 256; i++ {
		bits.WriteBit(false)
	}
	for i := 0; i < 5; i++ {
		bits.WriteBit(false)
	}

	return bits.Bytes()
}

func writeDestinationRouteProgressionStage20(bits *SchemaBitWriter) {
	bits.WriteBit(true) // 0x80801716 field 0: nested 0x8080172c.
	bits.WriteBit(true) // 0x8080172c field 0: nested 0x808047c9.
	writeDestinationUnlockPresentU64Block(bits, 128)
	bits.WriteBit(true) // 0x8080172c field 1: nested 0x808041c3.
	writeDestinationUnlockNoPresenceU32Block(bits, 4)
	bits.WriteBit(true) // 0x80801716 field 1: nested 0x808017d6.
	bits.WriteBit(true) // 0x808017d6 field 0: nested 0x80801705.
	bits.WriteBit(true) // 0x80801705 field 0: nested 0x808018c5.
	bits.WriteBit(true) // 0x80801705 field 1: nested 0x808018c5.
	bits.WriteBit(true) // 0x808017d6 field 1: nested 0x808017f0.
	writeDestinationUnlockField017F0Ones(bits)
}

func writeDestinationRouteCounter(bits *SchemaBitWriter, counter uint32) {
	bits.WriteBit(true)  // 0x80801716 field 0: nested 0x8080172c.
	bits.WriteBit(false) // 0x8080172c field 0 absent.
	bits.WriteBit(true)  // 0x8080172c field 1: nested 0x808041c3.
	bits.WriteUint(uint64(counter), 32)
	bits.WriteBit(false) // 0x80801716 field 1 absent.
}

func writeDestinationUnlockField017F0Ones(bits *SchemaBitWriter) {
	bits.WriteBit(false)
	for _, width := range []int{4, 3, 4, 2, 2, 3} {
		bits.WriteBit(true)
		bits.WriteUint(2, width)
	}
	for i := 0; i < 5; i++ {
		bits.WriteBit(false)
	}
}

func writeDestinationUnlockPresentU64Block(bits *SchemaBitWriter, count int) {
	for i := 0; i < count; i++ {
		bits.WriteBit(true)
		bits.WriteUint(1, 64)
	}
}

func writeDestinationUnlockNoPresenceU32Block(bits *SchemaBitWriter, count int) {
	for i := 0; i < count; i++ {
		bits.WriteUint(1, 32)
	}
}
