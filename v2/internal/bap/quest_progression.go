package bap

import (
	"encoding/hex"
	"fmt"
	"strings"
)

const QuestProgressionInitial975BTo98B4 = "initial_975b_to_98b4"
const QuestProgressionZavalaRestoration = "zavala_restoration"

// The June 16 Titan's normal Zavala turn-in: request 1612, p0 1613,
// p4 1614, completion 1618. These remain capture-backed quest deltas;
// durable login reprojection and general quest evaluation are separate work.
func buildZavalaQuestBundle(parentType, sequence uint32) ([]byte, ResourceList, error) {
	name := "zavala-restoration-p4"
	if parentType == 0 {
		name = "zavala-restoration-p0"
	}
	fixture, ok, err := LoadNamedResourceFixture(name)
	if err != nil {
		return nil, ResourceList{}, err
	}
	if !ok {
		return nil, ResourceList{}, fmt.Errorf("missing quest fixture %q", name)
	}
	list, err := ParseResourceListPayload(fixture.Payload)
	if err != nil {
		return nil, ResourceList{}, err
	}
	if len(list.Parents) != 1 || list.Parents[0].Type != parentType {
		return nil, ResourceList{}, fmt.Errorf("unexpected quest fixture parent")
	}
	if sequence != 0 {
		list.Parents[0].Sequence = sequence
	}
	payload, err := list.MarshalPayload()
	return payload, list, err
}

func questProgressionPatch(marker string, sequence uint32) map[string]any {
	if marker != QuestProgressionZavalaRestoration {
		return questProgressionInitial975BTo98B4Patch(sequence)
	}
	return map[string]any{"quest_progression_debug": map[string]any{
		"quest": "Nothing Left but the Fall", "marker": marker,
		"from_kind": "0x98b4", "to_kind": "0x98b5",
		"ui_before":          "Nothing Left but the Fall / Talk to Zavala",
		"ui_after":           "Nothing Left but the Fall / Restoration",
		"source_capture":     "captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl",
		"source_frame_order": 1614, "p4_sequence": fmt.Sprintf("0x%x", sequence),
	}}
}

// questProgressionInitial975BTo98B4P0Hex is the companion p0
// character-state update sent immediately before the p4 quest bundle in
// captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl
// frame_order=1279, timestamp 16:26:11.623, server-to-client BAP 0x7b.
const questProgressionInitial975BTo98B4P0Hex = `
00000001000000004000000007bad13f00000003000000000130d274d2200000000ef35ec80000002e
1500ceac52806756282000000000000058000006756c602431b7cc4892cba100000000000000000000cfd3ab1540
`

// questProgressionInitial975BTo98B4PrefixHex is a capture-derived protocol
// fixture. Source:
// captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl
// frame_order=1280, timestamp 16:26:11.623, server-to-client BAP 0x7b.
//
// This is the live-proven active Titan quest progression bundle that changes
// the Quest UI from 0x975b to 0x98b4. The final 0xeb4b8439 body ends with a
// long repeated 0x40000000 field run; keep it as an explicit repeat count so
// the fixture remains reviewable while still reconstructing the exact payload.
// Known unknowns are inside the 0xeb4b8439 selected-character body; keep the
// full body until that schema is fully typed.
const questProgressionInitial975BTo98B4PrefixHex = `
00000001000000044000000007bad13f0000000f00000000070eb6ac3860000019d4579597000000000eb6ac38600000
19d45798ec000000000eb6ac3860000019d42416a90000000f0f000020e5800003e8c00001f400000eb6ac3860000019
d5b180900000009bb000000cead8c04840000000000000001e00000003000000018000c6df780000000c000000060000
0002ffff7f7f7f7f7f7f7f7f7f7f7f7f7f7f7fc044400000000000000000000000000000000000000000000000000000
0000000000000000002000000000000000100bfffbfffbfffbfffbfffbfffbfffbfffe00000002000000020000000200
000002000000020000000200000002000000000eb6ac3860000019d5b1808f0000009bb000000cead8c047c000000000
0000001e00000003000000018000cc5a780000000c0000000600000002ffff7f7f7f7f7f7f7f7f7f7f7f7f7f7f7fbfff
c000000000000000000000000000000000000000000000000000000000000000000000002000000000000000100c1b33
fffbfffbfffbfffbfffbfffbfffe0000000200000002000000020000000200000002000000020000000200000000b5df
29074000000007bad13f0000014400200000000000000000000000000000000000000000000000000000000000000000
000000000000000000000000000007000000000000000000000000000000000000000000000000000000000000000000
000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000
000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000
000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000
000000000000000000000000000000000000000000000038000000000000000000000000000000000000000000000000
000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000
0000eb4b8439200000000ef35ec8000012ec1c000001ec00000000000000000000000000000000000000000000000000
000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000
0000000636fac0000033ab630120c000001e000000000000000000000000000000000000000000000000000000000000
000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000
0000000000000000000000000000000000000cc5a58000006756c6023d8000003b000000000000000000000000000000
00000000000000000000038008c004400003000b8000001fdb000d8000003ba5c003e000000f3000000000b000000cea
120b54b000000cea120b523000000cea120b52b000000cea2bd3c4b000000cea120b53b000000cea120b543000000cea
2422cb800000000000000000000000000000003000000cead8c04800000000000000003000000cea120b55b000000cea
120b56b000000cea120b573000000cea2bd9973000000cea12093f800000000000000000000000000000000000000000
000000000000000000000014a001800003e8c00001f4600000fa0180001072c00001f4600000fa000000000000000000
00000000000001300001d3f80000083800000003518edc98e00000010400000000000000000000000000000000000000
e00000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000
000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000
000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000
000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000
000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000c00000
004000000040000000400000004000000040000000400000004000000040000000400000004000000040000000400000
004000000040000000400000004000000040000000400000004000000040000000400000004000000040000000400000
00400000004000000040000000400000004000000040000000400000003fffffffc00000004000000040000000400000
324000000040000000400000004000000040000000400000004000000040000000400000004000000040000000400000
004000000040000000400000004000000040000000400000004000000040000000400000004000000040000000400000
004000000040000000400000004000000040000000400000004000000040000000400000004000000040000000400000
004000000040000000400000004000000040000000400000004000000040000000400000004000000040000032
`

const (
	questProgressionInitial975BTo98B4RepeatedWord      = "40000000"
	questProgressionInitial975BTo98B4RepeatedWordCount = 940
	questProgressionInitial975BTo98B4SuffixHex         = "00"
)

func BuildQuestProgressionCharacterStateBundle(marker string, sequence uint32) ([]byte, ResourceList, error) {
	if marker == QuestProgressionZavalaRestoration {
		return buildZavalaQuestBundle(0, sequence)
	}
	if normalizeQuestProgressionMarker(marker) != QuestProgressionInitial975BTo98B4 {
		return nil, ResourceList{}, fmt.Errorf("unsupported quest progression marker %q", marker)
	}
	payload, err := decodeEmbeddedHex(questProgressionInitial975BTo98B4P0Hex)
	if err != nil {
		return nil, ResourceList{}, err
	}
	list, err := ParseResourceListPayload(payload)
	if err != nil {
		return nil, ResourceList{}, err
	}
	if len(list.Parents) != 1 {
		return nil, ResourceList{}, fmt.Errorf("quest progression p0 fixture parent count = %d, want 1", len(list.Parents))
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

func BuildQuestProgressionBundle(marker string, sequence uint32) ([]byte, ResourceList, error) {
	if marker == QuestProgressionZavalaRestoration {
		return buildZavalaQuestBundle(4, sequence)
	}
	if normalizeQuestProgressionMarker(marker) != QuestProgressionInitial975BTo98B4 {
		return nil, ResourceList{}, fmt.Errorf("unsupported quest progression marker %q", marker)
	}
	payload, err := decodeEmbeddedHex(questProgressionInitial975BTo98B4Hex())
	if err != nil {
		return nil, ResourceList{}, err
	}
	list, err := ParseResourceListPayload(payload)
	if err != nil {
		return nil, ResourceList{}, err
	}
	if len(list.Parents) != 1 {
		return nil, ResourceList{}, fmt.Errorf("quest progression fixture parent count = %d, want 1", len(list.Parents))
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

func questProgressionInitial975BTo98B4Hex() string {
	return questProgressionInitial975BTo98B4PrefixHex +
		strings.Repeat(questProgressionInitial975BTo98B4RepeatedWord, questProgressionInitial975BTo98B4RepeatedWordCount) +
		questProgressionInitial975BTo98B4SuffixHex
}

func normalizeQuestProgressionMarker(marker string) string {
	text := strings.ToLower(strings.TrimSpace(marker))
	text = strings.ReplaceAll(text, " ", "_")
	text = strings.ReplaceAll(text, "-", "_")
	switch text {
	case "", "default", "a_titan_rises", "a_titan_rises_to_nothing_left", "975b_to_98b4", QuestProgressionInitial975BTo98B4:
		return QuestProgressionInitial975BTo98B4
	default:
		return text
	}
}

func questProgressionInitial975BTo98B4Patch(sequence uint32) map[string]any {
	return map[string]any{
		"quest_progression_debug": map[string]any{
			"quest":              "A Titan Rises",
			"marker":             QuestProgressionInitial975BTo98B4,
			"from_kind":          "0x975b",
			"to_kind":            "0x98b4",
			"to_runtime_key":     "0x60000019d5b1808f",
			"selected_slot":      278,
			"selected_metadata":  "-,59,-",
			"objective_row_key":  "0x60000019d42416a9",
			"objective_tuple":    "4210/1000/1000",
			"ui_before":          "A Titan Rises / Retrieve Your Ship",
			"ui_after":           "Nothing Left but the Fall / Talk to Zavala",
			"source_capture":     "captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl",
			"source_frame_order": 1280,
			"p4_sequence":        fmt.Sprintf("0x%x", sequence),
		},
	}
}

func decodeEmbeddedHex(value string) ([]byte, error) {
	cleaned := strings.Join(strings.Fields(value), "")
	payload, err := hex.DecodeString(cleaned)
	if err != nil {
		return nil, err
	}
	return payload, nil
}
