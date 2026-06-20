package bap

import (
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"
)

const (
	blackGardenQuestDiagnosticPushMode = "black-garden-quest-diagnostic"

	// Diagnostic candidate only. A live slot-283 push admits this row into the
	// Quest UI, but this kind/tail/slot tuple renders a Jade Rabbit objective,
	// so this is not a proven Black Garden quest row.
	blackGardenQuestRuntimeKey       = 0x60000019d5b194b7
	blackGardenQuestRawKind          = 0x94b7
	blackGardenQuestTail             = 0x188f
	blackGardenQuestSlot             = 283
	blackGardenQuestCount            = 94
	blackGardenQuestMeta2      int32 = 1
	blackGardenQuestMeta3      int32 = 93

	blackGardenQuestRuntimeKeyBit  = 0x1
	blackGardenQuestCompactKindBit = 0xd9
	blackGardenQuestTailRunOffset  = 0x6b
	blackGardenQuestMaxTailRunLen  = 7
	blackGardenQuestFallbackSeq    = 0x200

	blackGardenQuestTemplateRuntimeKey = 0x60000019d5aac2d9
	blackGardenQuestTemplateRawKind    = 0x98f3
	blackGardenQuestTemplateTail       = 0x1d8b

	blackGardenQuestClusterNone        = ""
	blackGardenQuestClusterObserved    = "observed"
	blackGardenQuestClusterReplace98F3 = "replace-98f3"
	blackGardenQuestClusterAppend      = "append"
)

type blackGardenQuestDiagnosticOptions struct {
	RuntimeKey uint64
	RawKind    uint16
	Tail       uint16
	TailRun    []uint16
	Slot       int
	Count      uint32
	Meta       [3]*int32
	Cluster    string
}

type blackGardenQuestClusterRow struct {
	Slot         int
	RuntimeKey   uint64
	RawKind      uint16
	Tail         uint16
	Meta         [3]int32
	ExactBodyHex string
}

func defaultBlackGardenQuestDiagnosticOptions() blackGardenQuestDiagnosticOptions {
	meta2 := blackGardenQuestMeta2
	meta3 := blackGardenQuestMeta3
	return blackGardenQuestDiagnosticOptions{
		RuntimeKey: blackGardenQuestRuntimeKey,
		RawKind:    blackGardenQuestRawKind,
		Tail:       blackGardenQuestTail,
		Slot:       blackGardenQuestSlot,
		Count:      blackGardenQuestCount,
		Meta:       [3]*int32{&meta2, &meta3, nil},
	}
}

func blackGardenQuestDiagnosticPushes(state *bapConnState) ([]appPush, error) {
	return blackGardenQuestDiagnosticPushesWithOptions(state, defaultBlackGardenQuestDiagnosticOptions())
}

func blackGardenQuestDiagnosticPushesWithOptions(state *bapConnState, options blackGardenQuestDiagnosticOptions) ([]appPush, error) {
	sequence := uint32(blackGardenQuestFallbackSeq)
	if state != nil {
		sequence = state.nextResourceSequence(demoVaultResourceParentType, demoVaultResourceParentKey, blackGardenQuestFallbackSeq)
	}
	payload, err := blackGardenQuestDiagnosticPayloadWithOptions(sequence, options)
	if err != nil {
		return nil, err
	}
	return []appPush{{bapID: 0x7b, payload: payload}}, nil
}

func blackGardenQuestDiagnosticPayload(sequence uint32) ([]byte, error) {
	return blackGardenQuestDiagnosticPayloadWithOptions(sequence, defaultBlackGardenQuestDiagnosticOptions())
}

func blackGardenQuestDiagnosticPayloadWithOptions(sequence uint32, options blackGardenQuestDiagnosticOptions) ([]byte, error) {
	selectedBody, err := blackGardenQuestSelectedBodyWithOptions(options)
	if err != nil {
		return nil, err
	}
	runtimeChildren, err := blackGardenQuestRuntimeChildrenWithOptions(options)
	if err != nil {
		return nil, err
	}
	children := []ResourceChild{{
		Token: demoVaultSelectedToken,
		Key:   demoVaultCapturedWeaponSelectedChildKey,
		Body:  selectedBody,
	}}
	children = append(children, runtimeChildren...)
	list := ResourceList{Parents: []ResourceParent{{
		Type:     demoVaultResourceParentType,
		Key:      demoVaultResourceParentKey,
		Sequence: sequence,
		Flags:    0,
		Children: children,
	}}}
	return list.MarshalPayload()
}

func blackGardenQuestRuntimeChildrenWithOptions(options blackGardenQuestDiagnosticOptions) ([]ResourceChild, error) {
	if options.Cluster == blackGardenQuestClusterNone {
		body, err := blackGardenQuestRuntimeBodyWithOptions(options)
		if err != nil {
			return nil, err
		}
		return []ResourceChild{{
			Token: demoVaultItemToken,
			Key:   options.RuntimeKey,
			Body:  body,
		}}, nil
	}

	var children []ResourceChild
	for _, row := range blackGardenQuestClusterRows() {
		rowOptions := blackGardenQuestDiagnosticOptions{
			RuntimeKey: row.RuntimeKey,
			RawKind:    row.RawKind,
			Tail:       row.Tail,
		}
		exactBodyHex := row.ExactBodyHex
		if options.Cluster == blackGardenQuestClusterReplace98F3 && row.Slot == blackGardenQuestSlot {
			rowOptions.RuntimeKey = options.RuntimeKey
			rowOptions.RawKind = options.RawKind
			rowOptions.Tail = options.Tail
			rowOptions.TailRun = options.TailRun
			exactBodyHex = ""
		}

		var body []byte
		var err error
		if exactBodyHex != "" {
			body, err = blackGardenQuestRuntimeBodyFromHex(exactBodyHex, rowOptions.RuntimeKey, rowOptions.RawKind, rowOptions.Tail)
		} else {
			body, err = blackGardenQuestRuntimeBodyWithOptions(rowOptions)
		}
		if err != nil {
			return nil, err
		}
		children = append(children, ResourceChild{
			Token: demoVaultItemToken,
			Key:   rowOptions.RuntimeKey,
			Body:  body,
		})
	}
	if options.Cluster == blackGardenQuestClusterAppend {
		body, err := blackGardenQuestRuntimeBodyWithOptions(options)
		if err != nil {
			return nil, err
		}
		children = append(children, ResourceChild{
			Token: demoVaultItemToken,
			Key:   options.RuntimeKey,
			Body:  body,
		})
	}
	return children, nil
}

func blackGardenQuestRuntimeBody() ([]byte, error) {
	return blackGardenQuestRuntimeBodyWithOptions(defaultBlackGardenQuestDiagnosticOptions())
}

func blackGardenQuestRuntimeBodyWithOptions(options blackGardenQuestDiagnosticOptions) ([]byte, error) {
	body, err := hex.DecodeString(
		"b000000cead5616cc0000000000000001e00000003000000018000cc79f80000000c0000000600000002ffff7f7f7f7f7f7f7f7f7f7f7f7f7f7f7fbfffc000000000000000000000000000000000000000000000000000000000000000000000002000000000000000100c1d8bfffbfffbfffbfffbfffbfffbfffe0000000200000002000000020000000200000002000000020000000200000000",
	)
	if err != nil {
		return nil, err
	}
	if got := readMSBUintBits(body, blackGardenQuestRuntimeKeyBit, 64); got != blackGardenQuestTemplateRuntimeKey {
		return nil, fmt.Errorf("black garden runtime template key = %#x, want %#x", got, uint64(blackGardenQuestTemplateRuntimeKey))
	}
	if got := readMSBUintBits(body, blackGardenQuestCompactKindBit, 16); got != blackGardenQuestTemplateRawKind {
		return nil, fmt.Errorf("black garden runtime template kind = %#x, want %#x", got, uint16(blackGardenQuestTemplateRawKind))
	}
	if got := binary.BigEndian.Uint16(body[blackGardenQuestTailRunOffset : blackGardenQuestTailRunOffset+2]); got != blackGardenQuestTemplateTail {
		return nil, fmt.Errorf("black garden runtime template tail = %#x, want %#x", got, uint16(blackGardenQuestTemplateTail))
	}
	writeMSBUintBits(body, blackGardenQuestRuntimeKeyBit, 64, options.RuntimeKey)
	writeMSBUintBits(body, blackGardenQuestCompactKindBit, 16, uint64(options.RawKind))
	binary.BigEndian.PutUint16(body[blackGardenQuestTailRunOffset:blackGardenQuestTailRunOffset+2], options.Tail)
	for i, tail := range options.TailRun {
		offset := blackGardenQuestTailRunOffset + i*2
		binary.BigEndian.PutUint16(body[offset:offset+2], tail)
	}
	return body, nil
}

func blackGardenQuestRuntimeBodyFromHex(bodyHex string, key uint64, kind uint16, tail uint16) ([]byte, error) {
	body, err := hex.DecodeString(bodyHex)
	if err != nil {
		return nil, err
	}
	if got := readMSBUintBits(body, blackGardenQuestRuntimeKeyBit, 64); got != key {
		return nil, fmt.Errorf("cluster runtime template key = %#x, want %#x", got, key)
	}
	if got := readMSBUintBits(body, blackGardenQuestCompactKindBit, 16); got != uint64(kind) {
		return nil, fmt.Errorf("cluster runtime template kind = %#x, want %#x", got, kind)
	}
	if got := binary.BigEndian.Uint16(body[blackGardenQuestTailRunOffset : blackGardenQuestTailRunOffset+2]); got != tail {
		return nil, fmt.Errorf("cluster runtime template tail = %#x, want %#x", got, tail)
	}
	return body, nil
}

func blackGardenQuestSelectedBody() ([]byte, error) {
	return blackGardenQuestSelectedBodyWithOptions(defaultBlackGardenQuestDiagnosticOptions())
}

func blackGardenQuestSelectedBodyWithOptions(options blackGardenQuestDiagnosticOptions) ([]byte, error) {
	return selectedReferenceDeltaBody(options.Count, blackGardenQuestSelectedEntriesWithOptions(options))
}

func blackGardenQuestSelectedEntriesWithOptions(options blackGardenQuestDiagnosticOptions) []selectedReferenceEntry {
	if options.Cluster == blackGardenQuestClusterNone {
		kind := options.RawKind
		key := options.RuntimeKey
		return []selectedReferenceEntry{{
			Slot: options.Slot,
			Kind: &kind,
			Key:  &key,
			Meta: options.Meta,
		}}
	}

	var entries []selectedReferenceEntry
	for _, row := range blackGardenQuestClusterRows() {
		slot := row.Slot
		kind := row.RawKind
		key := row.RuntimeKey
		meta0 := row.Meta[0]
		meta1 := row.Meta[1]
		meta2 := row.Meta[2]
		meta := [3]*int32{&meta0, &meta1, &meta2}
		if options.Cluster == blackGardenQuestClusterReplace98F3 && row.Slot == blackGardenQuestSlot {
			slot = options.Slot
			kind = options.RawKind
			key = options.RuntimeKey
			meta = options.Meta
		}
		entries = append(entries, selectedReferenceEntry{
			Slot: slot,
			Kind: &kind,
			Key:  &key,
			Meta: meta,
		})
	}
	if options.Cluster == blackGardenQuestClusterAppend {
		kind := options.RawKind
		key := options.RuntimeKey
		entries = append(entries, selectedReferenceEntry{
			Slot: options.Slot,
			Kind: &kind,
			Key:  &key,
			Meta: options.Meta,
		})
	}
	return entries
}

func blackGardenQuestClusterRows() []blackGardenQuestClusterRow {
	return []blackGardenQuestClusterRow{{
		Slot:       278,
		RuntimeKey: 0x60000019d5b19243,
		RawKind:    0x98ba,
		Tail:       0x1b6b,
		Meta:       [3]int32{1, 100, 2},
	}, {
		Slot:       279,
		RuntimeKey: 0x60000019d5b19e1f,
		RawKind:    0x9775,
		Tail:       0x1013,
		Meta:       [3]int32{1, 95, 0},
	}, {
		Slot:       280,
		RuntimeKey: 0x60000019d5b18597,
		RawKind:    0x98c1,
		Tail:       0x1ba3,
		Meta:       [3]int32{1, 90, 0},
	}, {
		Slot:       281,
		RuntimeKey: 0x60000019d5b19b57,
		RawKind:    0x97c2,
		Tail:       0x129b,
		Meta:       [3]int32{1, 94, 0},
	}, {
		Slot:       282,
		RuntimeKey: 0x60000019d5b18973,
		RawKind:    0x972c,
		Tail:       0x0d93,
		Meta:       [3]int32{1, 92, 0},
	}, {
		Slot:       283,
		RuntimeKey: blackGardenQuestTemplateRuntimeKey,
		RawKind:    blackGardenQuestTemplateRawKind,
		Tail:       blackGardenQuestTemplateTail,
		Meta:       [3]int32{1, 93, 0},
	}, {
		Slot:         284,
		RuntimeKey:   0x60000019d5b17f56,
		RawKind:      0x9887,
		Tail:         0x1974,
		Meta:         [3]int32{1, 99, 0},
		ExactBodyHex: "b000000cead8bfab40000000000000001e00000003000000018000cc43f80000000c0000000600000002ffff7f7f7f7f7f7f7f7f7f7f7f7f7f7f7fbfffc000000000000000000000000000000000000000000000000000000000000000000000002000000000000000100c1974197c1984198c1994199bfffbfffe0000000200000002000000020000000200000002000000020000000200000000",
	}}
}

func parseBlackGardenQuestDiagnosticMode(mode string) (blackGardenQuestDiagnosticOptions, bool, error) {
	mode = strings.TrimSpace(mode)
	if mode == blackGardenQuestDiagnosticPushMode {
		return defaultBlackGardenQuestDiagnosticOptions(), true, nil
	}
	prefix := blackGardenQuestDiagnosticPushMode + "?"
	if !strings.HasPrefix(mode, prefix) {
		return blackGardenQuestDiagnosticOptions{}, false, nil
	}

	options := defaultBlackGardenQuestDiagnosticOptions()
	countSet := false
	query := strings.TrimPrefix(mode, prefix)
	if strings.TrimSpace(query) == "" {
		return options, true, nil
	}
	for _, part := range strings.Split(query, "&") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		key, value, ok := strings.Cut(part, "=")
		if !ok {
			return options, true, fmt.Errorf("black garden diagnostic option %q must be key=value", part)
		}
		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		switch key {
		case "runtime-key", "key":
			parsed, err := strconv.ParseUint(value, 0, 64)
			if err != nil {
				return options, true, fmt.Errorf("invalid black garden runtime key %q: %w", value, err)
			}
			options.RuntimeKey = parsed
		case "kind":
			parsed, err := strconv.ParseUint(value, 0, 16)
			if err != nil {
				return options, true, fmt.Errorf("invalid black garden kind %q: %w", value, err)
			}
			options.RawKind = uint16(parsed)
		case "tail":
			parsed, err := strconv.ParseUint(value, 0, 16)
			if err != nil {
				return options, true, fmt.Errorf("invalid black garden tail %q: %w", value, err)
			}
			options.Tail = uint16(parsed)
		case "tail-run", "tails":
			tails, err := parseBlackGardenQuestTailRunOption(value)
			if err != nil {
				return options, true, err
			}
			options.TailRun = tails
			options.Tail = tails[0]
		case "slot":
			parsed, err := strconv.ParseInt(value, 0, 32)
			if err != nil {
				return options, true, fmt.Errorf("invalid black garden slot %q: %w", value, err)
			}
			options.Slot = int(parsed)
		case "count":
			parsed, err := strconv.ParseUint(value, 0, 32)
			if err != nil {
				return options, true, fmt.Errorf("invalid black garden count %q: %w", value, err)
			}
			options.Count = uint32(parsed)
			countSet = true
		case "meta":
			meta, err := parseBlackGardenQuestMetaOption(value)
			if err != nil {
				return options, true, err
			}
			options.Meta = meta
		case "cluster":
			switch value {
			case blackGardenQuestClusterObserved, blackGardenQuestClusterReplace98F3, blackGardenQuestClusterAppend:
				options.Cluster = value
			default:
				return options, true, fmt.Errorf("unknown black garden diagnostic cluster %q", value)
			}
		default:
			return options, true, fmt.Errorf("unknown black garden diagnostic option %q", key)
		}
	}
	if options.Cluster != blackGardenQuestClusterNone && !countSet {
		options.Count = 101
	}
	return options, true, nil
}

func parseBlackGardenQuestTailRunOption(value string) ([]uint16, error) {
	parts := strings.Split(value, ",")
	if len(parts) == 0 || len(parts) > blackGardenQuestMaxTailRunLen {
		return nil, fmt.Errorf("black garden tail-run has %d fields, want 1..%d", len(parts), blackGardenQuestMaxTailRunLen)
	}
	out := make([]uint16, len(parts))
	for i, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			return nil, fmt.Errorf("black garden tail-run field %d is empty", i)
		}
		parsed, err := strconv.ParseUint(part, 0, 16)
		if err != nil {
			return nil, fmt.Errorf("invalid black garden tail-run field %d %q: %w", i, part, err)
		}
		out[i] = uint16(parsed)
	}
	return out, nil
}

func parseBlackGardenQuestMetaOption(value string) ([3]*int32, error) {
	var out [3]*int32
	parts := strings.Split(value, ",")
	if len(parts) > len(out) {
		return out, fmt.Errorf("black garden meta has %d fields, want at most 3", len(parts))
	}
	for i, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" || part == "-" || strings.EqualFold(part, "nil") || strings.EqualFold(part, "none") {
			continue
		}
		parsed, err := strconv.ParseInt(part, 0, 32)
		if err != nil {
			return out, fmt.Errorf("invalid black garden meta field %d %q: %w", i, part, err)
		}
		value := int32(parsed)
		out[i] = &value
	}
	return out, nil
}
