package bap

import (
	"strings"
)

const ItemReceivedSterling954B = "sterling_0x0192_954b"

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

func normalizeItemReceivedSelectedReferenceMode(mode string) string {
	switch normalizeDebugMarker(mode) {
	case "", "current", "owned":
		return "current"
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
