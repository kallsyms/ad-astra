package bap

import (
	"fmt"
	"strings"
)

const RahoolDecryptionEngramTo8149 = "rahool_0x0385_engram_to_8149"

// rahoolDecryptionEngramTo8149PrefixHex is a capture-derived protocol
// fixture. Source:
// captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl
// frame_order=78639, timestamp 17:12:47.245, server-to-client BAP 0x7b.
//
// This is the live Rahool generated-token 0x0385 decryption response. It
// tombstones the encrypted engram runtime row, creates compact kind 0x8149,
// updates the account container, and rewrites the selected-character
// references. The long selected-character bitstream contains a repeated
// nibble-shifted 0x40000000-like span; keep the byte-aligned 0x04000000 repeat
// explicit so the fixture remains exact and reviewable.
const rahoolDecryptionEngramTo8149PrefixHex = `
00000001000000044000000007bad13f0000015f00000000040eb6ac3860000019d5b19ad0000000000eb6ac38600000
19d5b179f90000009bb000000cead8bcfcc0000000000000001e0000001b0000000d8000c0a4f80000000c0000000600
000003000f7f7f7f7f7f7f7f7f7f7f7f7f7f7f7fc013c100400000000000000000000000000000000000000000000000
0000000000000000000029600b8000000000100bfffbfffbfffbfffbfffbfffbfffbfffe000000020000000200000002
0000000200000002000000020000000200000000b5df29074000000007bad13f000000180080000000000000000c0000
000800000000000000000000eb4b8439200000000ef35ec8000011251c000002e4000000000000000000000000000000
00000000000000000000000000000000000000000000000000000000000000c0a4d8000006756c5e7e58000005b00000
000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000
000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000
000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000
000000000000038000c0184000000000000003005f8000005ba052800000000000060000007b0000003d8000001e0000
00000000000000000004c0000cc5e00002dbe00000000d463ccfe3800000210c000000f4000000040000000400000004
000000040000000400000004000000040000000400000004000000040000000400000004000000040000000400000004
000000040000000400000004000000040000000400000004000000040000000400000004000000040000000400000004
00000004000000040000000400000003fffffffc00000004000000040000000400000644000000040000000400000004
000000040000000400000004000000040000000400000004000000040000000400000324000000040000000400000004
000000040000000400000004000000040000000400000004000000040000000400000004000000040000000400000004
000000040000000400000004000000040000000400000004000000040000000400000004000000040000000400000004
0000000400000004000000040000000400000004000000040000000400000fa400000644000000
`

const (
	rahoolDecryptionEngramTo8149RepeatedWord      = "04000000"
	rahoolDecryptionEngramTo8149RepeatedWordCount = 938
	rahoolDecryptionEngramTo8149SuffixHex         = "0000"
)

func BuildRahoolDecryptionBundle(marker string, sequence uint32) ([]byte, ResourceList, error) {
	if normalizeRahoolDecryptionMarker(marker) != RahoolDecryptionEngramTo8149 {
		return nil, ResourceList{}, fmt.Errorf("unsupported Rahool decryption marker %q", marker)
	}
	payload, err := decodeEmbeddedHex(rahoolDecryptionEngramTo8149Hex())
	if err != nil {
		return nil, ResourceList{}, err
	}
	list, err := ParseResourceListPayload(payload)
	if err != nil {
		return nil, ResourceList{}, err
	}
	if len(list.Parents) != 1 {
		return nil, ResourceList{}, fmt.Errorf("Rahool decryption fixture parent count = %d, want 1", len(list.Parents))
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

func rahoolDecryptionEngramTo8149Hex() string {
	return rahoolDecryptionEngramTo8149PrefixHex +
		strings.Repeat(rahoolDecryptionEngramTo8149RepeatedWord, rahoolDecryptionEngramTo8149RepeatedWordCount) +
		rahoolDecryptionEngramTo8149SuffixHex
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

func rahoolDecryptionEngramTo8149Patch(sequence uint32) map[string]any {
	return map[string]any{
		"rahool_decryption_debug": map[string]any{
			"marker":                      RahoolDecryptionEngramTo8149,
			"generated_token":             "0x0385",
			"source_capture":              "captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl",
			"source_request_frame_order":  78638,
			"source_response_frame_order": 78639,
			"engram_runtime_key":          "0x60000019d5b19ad0",
			"decoded_runtime_key":         "0x60000019d5b179f9",
			"decoded_raw_bap_kind":        "0x8149",
			"p4_sequence":                 fmt.Sprintf("0x%x", sequence),
			"selected_ref_metadata":       "-,91,-",
		},
	}
}
