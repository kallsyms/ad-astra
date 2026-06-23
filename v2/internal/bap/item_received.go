package bap

import (
	"fmt"
	"strings"
)

const ItemReceivedSterling954B = "sterling_0x0192_954b"

const (
	itemReceivedSterling954BSourceKey  = 0x60000019d5b18807
	itemReceivedSterling954BSourceKind = 0x954b

	itemReceivedSterling954BSelectedCount = 112
	itemReceivedSterling954BSelectedSlot  = 59
	itemReceivedSterling954BMeta0         = 1
	itemReceivedSterling954BMeta1         = 109
)

// itemReceivedSterling954BHex is a capture-derived protocol fixture. Source:
// captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl
// frame_order=85773, timestamp 17:18:14.978, server-to-client BAP 0x7b.
//
// This is the state-coherent Sterling Treasure acquisition bundle for Yellow
// Chroma. It contains both the selected-character reference update
// (0xeb4b8439) and the runtime item row (0x0eb6ac38). The selected-reference
// body is still opaque, but the runtime key and compact kind pair are rewritten
// bitwise before dispatch.
const itemReceivedSterling954BHex = `
00000001000000044000000007bad13f0000018b0000000002eb4b8439200000000ef35ec8000001
321c00000384000180000003c0000037819623600000007000000dc000000000000000002fffec00
00000600000000000000000000000000000000000000000000000000000006552ec0000033ab6310
0f80000001c000003680000000000000000000000000000000000000000000000000000000000000
00000000000000000000000000000000000000000000000000000000000000000000000000000000
00000000000000000000000000000000000000000000000000000000000000000000000000000000
00000000000000000000000000000000000000000000000000000000000000000000000000000000
0000000000000000000000038009c024c000003008d8000006da3008f8000006ea300918000006f4
00000000980001ad2c000065b400000001a8c79f187000000660000eb6ac3860000019d5b1880700
00009bb000000cead8c403c0000000000000001e00000003000000518000caa5f80000000c000000
060000000300117f7f7f7f7f7f7f7f7f7f7f7f7f7f7fc21f40400000000000404000000000000000
000000000000000000000000000000000000000032d0a02020004000100bfffbfffbfffbfffbfffb
fffbfffbfffe0000000200000002000000020000000200000002000000020000000200000000
`

type ItemReceivedBundleInput struct {
	ParentKeyHex           string
	Sequence               uint32
	RuntimeKeyHex          string
	RawBAPKind             uint16
	Marker                 string
	SelectedReferenceMode  string
	SelectedReferenceCount uint32
	SelectedReferenceSlot  *int
}

func BuildItemReceivedBundle(input ItemReceivedBundleInput) ([]byte, ResourceList, error) {
	if normalizeItemReceivedMarker(input.Marker) != ItemReceivedSterling954B {
		return nil, ResourceList{}, fmt.Errorf("unsupported item received marker %q", input.Marker)
	}
	payload, err := decodeEmbeddedHex(itemReceivedSterling954BHex)
	if err != nil {
		return nil, ResourceList{}, err
	}
	list, err := ParseResourceListPayload(payload)
	if err != nil {
		return nil, ResourceList{}, err
	}
	if len(list.Parents) != 1 {
		return nil, ResourceList{}, fmt.Errorf("item received fixture parent count = %d, want 1", len(list.Parents))
	}
	parent := &list.Parents[0]
	if input.ParentKeyHex != "" {
		parentKey, err := parseHexUint64(input.ParentKeyHex)
		if err != nil {
			return nil, ResourceList{}, fmt.Errorf("parent key: %w", err)
		}
		parent.Key = parentKey
	}
	if input.Sequence != 0 {
		parent.Sequence = input.Sequence
	}
	runtimeKey, err := parseHexUint64(input.RuntimeKeyHex)
	if err != nil {
		return nil, ResourceList{}, fmt.Errorf("runtime key: %w", err)
	}
	if input.RawBAPKind == 0 {
		return nil, ResourceList{}, fmt.Errorf("raw BAP kind is required")
	}
	selectedMode := normalizeItemReceivedSelectedReferenceMode(input.SelectedReferenceMode)
	for i := range parent.Children {
		child := &parent.Children[i]
		if child.Key == itemReceivedSterling954BSourceKey {
			child.Key = runtimeKey
		}
		switch child.Token {
		case runtimeItemChildToken:
			rewriteRuntimeItemRow(child.Body, runtimeKey, input.RawBAPKind)
		case selectedCharacterSummaryChildToken:
			if selectedMode == "typed_sparse" {
				body, err := buildItemReceivedTypedSelectedReferenceBody(input, runtimeKey)
				if err != nil {
					return nil, ResourceList{}, err
				}
				child.Body = body
			} else {
				rewriteResourceListItemReferenceKeyAndKind(
					child.Body,
					itemReceivedSterling954BSourceKey,
					runtimeKey,
					itemReceivedSterling954BSourceKind,
					input.RawBAPKind,
				)
			}
		default:
			rewriteResourceListItemReferenceKeyAndKind(
				child.Body,
				itemReceivedSterling954BSourceKey,
				runtimeKey,
				itemReceivedSterling954BSourceKind,
				input.RawBAPKind,
			)
		}
	}
	rewritten, err := list.MarshalPayload()
	if err != nil {
		return nil, ResourceList{}, err
	}
	return rewritten, list, nil
}

func buildItemReceivedTypedSelectedReferenceBody(input ItemReceivedBundleInput, runtimeKey uint64) ([]byte, error) {
	count := input.SelectedReferenceCount
	if count == 0 {
		count = itemReceivedSterling954BSelectedCount
	}
	slot := itemReceivedSterling954BSelectedSlot
	if input.SelectedReferenceSlot != nil {
		slot = *input.SelectedReferenceSlot
	}
	kind := input.RawBAPKind
	meta0 := int32(itemReceivedSterling954BMeta0)
	meta1 := int32(itemReceivedSterling954BMeta1)
	return BuildSelectedReferenceDeltaBody(count, []SelectedReferenceEntry{{
		Slot: slot,
		Kind: &kind,
		Key:  &runtimeKey,
		Meta: [3]*int32{&meta0, &meta1, nil},
	}})
}

func normalizeItemReceivedSelectedReferenceMode(mode string) string {
	switch normalizeDebugMarker(mode) {
	case "", "embedded", "captured", "fixture", "opaque":
		return "embedded"
	case "typed", "typed_sparse", "sparse", "selected_reference":
		return "typed_sparse"
	default:
		return normalizeDebugMarker(mode)
	}
}

func NormalizeItemReceivedSelectedReferenceMode(mode string) string {
	return normalizeItemReceivedSelectedReferenceMode(mode)
}

func normalizeItemReceivedMarker(marker string) string {
	switch normalizeDebugMarker(marker) {
	case "", "default", "sterling", "yellow_chroma", "954b", ItemReceivedSterling954B:
		return ItemReceivedSterling954B
	default:
		return normalizeDebugMarker(marker)
	}
}

func NormalizeItemReceivedMarker(marker string) string {
	return normalizeItemReceivedMarker(marker)
}

func normalizeDebugMarker(marker string) string {
	text := strings.ToLower(strings.TrimSpace(marker))
	text = strings.ReplaceAll(text, " ", "_")
	text = strings.ReplaceAll(text, "-", "_")
	return text
}
