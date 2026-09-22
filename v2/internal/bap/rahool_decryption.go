package bap

import (
	"fmt"
	"strings"
)

const RahoolDecryptionEngramTo8149 = "rahool_0x0385_engram_to_8149"

func BuildRahoolDecryptionBundle(marker string, sequence uint32) ([]byte, ResourceList, error) {
	if normalizeRahoolDecryptionMarker(marker) != RahoolDecryptionEngramTo8149 {
		return nil, ResourceList{}, fmt.Errorf("unsupported Rahool decryption marker %q", marker)
	}
	list := rahoolDecryption()
	if len(list.Parents) != 1 {
		return nil, ResourceList{}, fmt.Errorf("rahool decryption fixture parent count = %d, want 1", len(list.Parents))
	}
	if sequence != 0 {
		list.Parents[0].Sequence = sequence
	}
	rewritten, err := list.MarshalPayload()
	if err != nil {
		return nil, ResourceList{}, err
	}
	return rewritten, list, nil
}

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
