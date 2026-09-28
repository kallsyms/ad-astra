package bap

import (
	"strings"
)

const RahoolDecryptionEngramTo8149 = "rahool_0x0385_engram_to_8149"

func NormalizeRahoolDecryptionMarker(marker string) string {
	return normalizeRahoolDecryptionMarker(marker)
}

func normalizeRahoolDecryptionMarker(marker string) string {
	text := strings.ToLower(strings.TrimSpace(marker))
	text = strings.ReplaceAll(text, " ", "_")
	text = strings.ReplaceAll(text, "-", "_")
	switch text {
	case "", "default", "rahool", "rahool_decrypt", "engram_to_8149", RahoolDecryptionEngramTo8149:
		return RahoolDecryptionEngramTo8149
	default:
		return text
	}
}
