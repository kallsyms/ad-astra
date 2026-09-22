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
	list := sterlingItemReceived()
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
