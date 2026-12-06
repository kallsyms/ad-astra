package bap

import (
	"strings"
)

type ItemReceivedBundleInput struct {
	ParentKeyHex          string
	Sequence              uint32
	RuntimeKeyHex         string
	RawBAPKind            uint16
	Marker                string
	SelectedReferenceMode string
	NextItemOrder         uint32
	SelectedReferenceSlot *int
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

func NormalizeItemReceivedMarker(marker string) string {
	if normalized := normalizeDebugMarker(marker); normalized != "" && normalized != "default" {
		return normalized
	}
	return "item_received"
}

func normalizeDebugMarker(marker string) string {
	text := strings.ToLower(strings.TrimSpace(marker))
	text = strings.ReplaceAll(text, " ", "_")
	text = strings.ReplaceAll(text, "-", "_")
	return text
}
