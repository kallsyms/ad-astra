package bap

import (
	"encoding/binary"
	"fmt"
	"sort"
	"strconv"
	"strings"
)

const questRuntimeTailSelectorOffset = 0x6b

type QuestKindDefinition struct {
	RawBAPKind   uint16 `json:"raw_bap_kind"`
	PublicHash   uint32 `json:"public_hash"`
	Name         string `json:"name"`
	TailSelector uint16 `json:"tail_selector"`
	SelectedSlot int    `json:"selected_slot"`
}

var knownQuestKinds = []QuestKindDefinition{
	{RawBAPKind: 0x980e, PublicHash: 0x3b110443, Name: "The Taken King / Regicide", TailSelector: 0x0000, SelectedSlot: 284},
	{RawBAPKind: 0x9864, PublicHash: 0x0ece2ad8, Name: "Oryx / King's Fall quest step", TailSelector: 0x0000, SelectedSlot: 283},
	{RawBAPKind: 0x972c, PublicHash: 0x62c1fca6, Name: "Bounty Hunter / Complete a Bounty", TailSelector: 0x0d93, SelectedSlot: 282},
	{RawBAPKind: 0x975b, PublicHash: 0x170ac85d, Name: "A Titan Rises / Retrieve Your Ship", TailSelector: 0x0f43, SelectedSlot: 278},
	{RawBAPKind: 0x9773, PublicHash: 0x04c9d6f2, Name: "Legend of the Titan / Early Days", TailSelector: 0x1003, SelectedSlot: 279},
	{RawBAPKind: 0x9774, PublicHash: 0xf5920218, Name: "Front Lines predecessor", TailSelector: 0x100b, SelectedSlot: 279},
	{RawBAPKind: 0x9775, PublicHash: 0x80bd66e5, Name: "Front Lines", TailSelector: 0x1013, SelectedSlot: 279},
	{RawBAPKind: 0x97c1, PublicHash: 0xc0426eaf, Name: "Path of the Striker predecessor", TailSelector: 0x1293, SelectedSlot: 281},
	{RawBAPKind: 0x97c2, PublicHash: 0x96f3548a, Name: "Path of the Striker / Slay Enemies", TailSelector: 0x129b, SelectedSlot: 281},
	{RawBAPKind: 0x9887, PublicHash: 0xe878a5ca, Name: "A Lay of the Land", TailSelector: 0x1974, SelectedSlot: 284},
	{RawBAPKind: 0x98af, PublicHash: 0x12d665fe, Name: "The Dark Below / The Wakening", TailSelector: 0x0000, SelectedSlot: 281},
	{RawBAPKind: 0x98b4, PublicHash: 0xea5192f0, Name: "Nothing Left but the Fall / Talk to Zavala", TailSelector: 0x1b33, SelectedSlot: 278},
	{RawBAPKind: 0x98b5, PublicHash: 0x311c2f0a, Name: "Restoration", TailSelector: 0x1b3b, SelectedSlot: 278},
	{RawBAPKind: 0x98b6, PublicHash: 0xea5192f1, Name: "Nothing Left but the Fall intermediate", TailSelector: 0x1b43, SelectedSlot: 278},
	{RawBAPKind: 0x98b7, PublicHash: 0x22cae56f, Name: "Nothing Left but the Fall intermediate", TailSelector: 0x1b4c, SelectedSlot: 278},
	{RawBAPKind: 0x98b8, PublicHash: 0xea5192f2, Name: "Nothing Left but the Fall intermediate", TailSelector: 0x1b5b, SelectedSlot: 278},
	{RawBAPKind: 0x98b9, PublicHash: 0x05965e79, Name: "Nothing Left but the Fall transient", TailSelector: 0x1b63, SelectedSlot: 278},
	{RawBAPKind: 0x98ba, PublicHash: 0x311c2f0e, Name: "Nothing Left but the Fall / The Last Array", TailSelector: 0x1b6b, SelectedSlot: 278},
	{RawBAPKind: 0x98c0, PublicHash: 0xad2cc218, Name: "The Dark Beyond predecessor", TailSelector: 0x1b9b, SelectedSlot: 280},
	{RawBAPKind: 0x98c1, PublicHash: 0x986ee4a3, Name: "The Dark Beyond", TailSelector: 0x1ba3, SelectedSlot: 280},
	{RawBAPKind: 0x98c3, PublicHash: 0x986ee4a1, Name: "The World's Grave", TailSelector: 0x1bb3, SelectedSlot: 280},
	{RawBAPKind: 0x98c5, PublicHash: 0x986ee4a7, Name: "Against the Hive / Chamber of Night", TailSelector: 0x1bc3, SelectedSlot: 278},
	{RawBAPKind: 0x98d8, PublicHash: 0xfc66feb3, Name: "House of Wolves / Queen's Ransom", TailSelector: 0x0000, SelectedSlot: 282},
	{RawBAPKind: 0x98dc, PublicHash: 0x077b61aa, Name: "A Stranger's Call", TailSelector: 0x1d8b, SelectedSlot: 280},
	{RawBAPKind: 0x98e0, PublicHash: 0x077b61ac, Name: "Fruit of the Garden / Eye of a Gate Lord", TailSelector: 0x1d8b, SelectedSlot: 279},
	{RawBAPKind: 0x98e5, PublicHash: 0xaaf54adb, Name: "Fruit of the Garden / Talk to Ikora", TailSelector: 0x1d8b, SelectedSlot: 280},
	{RawBAPKind: 0x98e6, PublicHash: 0x46a22710, Name: "Fruit of the Garden / The Black Garden", TailSelector: 0x1d8b, SelectedSlot: 280},
	{RawBAPKind: 0x98f3, PublicHash: 0x71d1aeda, Name: "Staking a Claim", TailSelector: 0x1d8b, SelectedSlot: 283},
}

func KnownQuestKinds() []QuestKindDefinition {
	out := append([]QuestKindDefinition(nil), knownQuestKinds...)
	sort.Slice(out, func(i, j int) bool {
		return out[i].RawBAPKind < out[j].RawBAPKind
	})
	return out
}

func KnownQuestKindByRawKind(rawKind uint16) (QuestKindDefinition, bool) {
	for _, def := range knownQuestKinds {
		if def.RawBAPKind == rawKind {
			return def, true
		}
	}
	return QuestKindDefinition{}, false
}

func KnownQuestKindByPublicHash(publicHash uint32) (QuestKindDefinition, bool) {
	for _, def := range knownQuestKinds {
		if def.PublicHash == publicHash {
			return def, true
		}
	}
	return QuestKindDefinition{}, false
}

func KnownQuestKindByName(name string) (QuestKindDefinition, bool) {
	needle := normalizeQuestKindName(name)
	if needle == "" {
		return QuestKindDefinition{}, false
	}
	for _, def := range knownQuestKinds {
		if normalizeQuestKindName(def.Name) == needle {
			return def, true
		}
	}
	for _, def := range knownQuestKinds {
		if strings.Contains(normalizeQuestKindName(def.Name), needle) {
			return def, true
		}
	}
	return QuestKindDefinition{}, false
}

func normalizeQuestKindName(name string) string {
	text := strings.ToLower(strings.TrimSpace(name))
	text = strings.ReplaceAll(text, "_", " ")
	text = strings.ReplaceAll(text, "-", " ")
	return strings.Join(strings.Fields(text), " ")
}

type QuestUpdateBundleInput struct {
	ParentKeyHex             string
	Sequence                 uint32
	OldRuntimeKeyHex         string
	RuntimeKeyHex            string
	RawBAPKind               uint16
	TailSelector             uint16
	SelectedReferenceCount   uint32
	SelectedSlot             int
	SelectedMeta             [3]*int32
	IncludeSelectedReference bool
}

func BuildQuestUpdateBundle(input QuestUpdateBundleInput) ([]byte, ResourceList, error) {
	if payload, list, ok, err := buildCapturedQuestUpdate98B9To98BA(input); ok || err != nil {
		return payload, list, err
	}

	parentKey := uint64(defaultAccountParentKey)
	if strings.TrimSpace(input.ParentKeyHex) != "" {
		parsed, err := parseQuestHexUint64(input.ParentKeyHex)
		if err != nil {
			return nil, ResourceList{}, fmt.Errorf("parent key: %w", err)
		}
		parentKey = parsed
	}

	children := []ResourceChild{}
	if strings.TrimSpace(input.OldRuntimeKeyHex) != "" {
		oldRuntimeKey, err := parseQuestHexUint64(input.OldRuntimeKeyHex)
		if err != nil {
			return nil, ResourceList{}, fmt.Errorf("old runtime key: %w", err)
		}
		children = append(children, BuildZeroLengthResourceUpdate(runtimeItemChildToken, oldRuntimeKey))
	}

	var runtimeKey uint64
	if strings.TrimSpace(input.RuntimeKeyHex) != "" {
		if input.RawBAPKind == 0 {
			return nil, ResourceList{}, fmt.Errorf("raw BAP kind is required for new quest runtime row")
		}
		parsed, err := parseQuestHexUint64(input.RuntimeKeyHex)
		if err != nil {
			return nil, ResourceList{}, fmt.Errorf("runtime key: %w", err)
		}
		runtimeKey = parsed
		body := projectQuestRuntimeRow(runtimeKey, input.RawBAPKind, input.TailSelector)
		children = append(children, ResourceChild{
			Token: runtimeItemChildToken,
			Key:   runtimeKey,
			Body:  body,
		})
	}

	if input.IncludeSelectedReference {
		if runtimeKey == 0 {
			return nil, ResourceList{}, fmt.Errorf("runtime key is required for selected quest reference")
		}
		kind := input.RawBAPKind
		body, err := BuildSelectedReferenceDeltaBody(input.SelectedReferenceCount, []SelectedReferenceEntry{{
			Slot: input.SelectedSlot,
			Kind: &kind,
			Key:  &runtimeKey,
			Meta: input.SelectedMeta,
		}})
		if err != nil {
			return nil, ResourceList{}, err
		}
		children = append(children, ResourceChild{
			Token: selectedCharacterSummaryChildToken,
			Key:   selectedCharacterResourceKey,
			Body:  body,
		})
	}

	if len(children) == 0 {
		return nil, ResourceList{}, fmt.Errorf("quest update needs at least one tombstone, runtime row, or selected reference")
	}
	list := ResourceList{Parents: []ResourceParent{{
		Type:     4,
		Key:      parentKey,
		Sequence: input.Sequence,
		Flags:    0,
		Children: children,
	}}}
	payload, err := list.MarshalPayload()
	if err != nil {
		return nil, ResourceList{}, err
	}
	return payload, list, nil
}

func buildCapturedQuestUpdate98B9To98BA(input QuestUpdateBundleInput) ([]byte, ResourceList, bool, error) {
	if !isCapturedQuestUpdate98B9To98BAInput(input) {
		return nil, ResourceList{}, false, nil
	}
	oldRuntimeKey, err := parseQuestHexUint64(input.OldRuntimeKeyHex)
	if err != nil {
		return nil, ResourceList{}, true, fmt.Errorf("old runtime key: %w", err)
	}
	runtimeKey, err := parseQuestHexUint64(input.RuntimeKeyHex)
	if err != nil {
		return nil, ResourceList{}, true, fmt.Errorf("runtime key: %w", err)
	}

	payload, err := decodeEmbeddedHex(questUpdate98B9To98BACapturedPayloadHex)
	if err != nil {
		return nil, ResourceList{}, true, err
	}
	list, err := ParseResourceListPayload(payload)
	if err != nil {
		return nil, ResourceList{}, true, err
	}
	if len(list.Parents) != 1 || len(list.Parents[0].Children) != 3 {
		return nil, ResourceList{}, true, fmt.Errorf("captured 0x98b9 -> 0x98ba quest update shape changed")
	}
	parent := &list.Parents[0]
	parent.Sequence = input.Sequence
	parent.Children[0].Key = oldRuntimeKey
	parent.Children[1].Key = runtimeKey
	rewriteRuntimeItemRow(parent.Children[1].Body, runtimeKey, input.RawBAPKind)
	binary.BigEndian.PutUint16(parent.Children[1].Body[questRuntimeTailSelectorOffset:questRuntimeTailSelectorOffset+2], questUpdate98B9To98BATailSelector)
	if runtimeKey != questUpdate98B9To98BACapturedNewKey {
		rewrites := rewriteResourceListItemReferenceKeyAndKind(
			parent.Children[2].Body,
			questUpdate98B9To98BACapturedNewKey,
			runtimeKey,
			questUpdate98B9To98BARawKind,
			input.RawBAPKind,
		)
		if rewrites == 0 {
			return nil, ResourceList{}, true, fmt.Errorf("captured 0x98b9 -> 0x98ba selected reference did not contain source key")
		}
	}
	rewritten, err := list.MarshalPayload()
	if err != nil {
		return nil, ResourceList{}, true, err
	}
	return rewritten, list, true, nil
}

func isCapturedQuestUpdate98B9To98BAInput(input QuestUpdateBundleInput) bool {
	if input.RawBAPKind != questUpdate98B9To98BARawKind || !input.IncludeSelectedReference {
		return false
	}
	if strings.TrimSpace(input.OldRuntimeKeyHex) == "" || strings.TrimSpace(input.RuntimeKeyHex) == "" {
		return false
	}
	if input.TailSelector != 0 && input.TailSelector != questUpdate98B9To98BATailSelector {
		return false
	}
	if input.SelectedSlot != questUpdate98B9To98BASelectedSlot || input.SelectedReferenceCount != questUpdate98B9To98BASelectedCount {
		return false
	}
	if input.SelectedMeta[0] != nil {
		return false
	}
	if input.SelectedMeta[1] == nil || *input.SelectedMeta[1] != questUpdate98B9To98BAMeta1 {
		return false
	}
	if input.SelectedMeta[2] == nil || *input.SelectedMeta[2] != questUpdate98B9To98BAMeta2 {
		return false
	}
	return true
}

func projectQuestRuntimeRow(runtimeKey uint64, rawKind uint16, tailSelector uint16) []byte {
	if body, ok := buildBountyRuntimeRow(runtimeKey, rawKind); ok {
		return body
	}
	body := projectRuntimeItemRow(runtimeKey, rawKind)
	if tailSelector == 0 {
		if def, ok := KnownQuestKindByRawKind(rawKind); ok {
			tailSelector = def.TailSelector
		}
	}
	if tailSelector != 0 && len(body) >= questRuntimeTailSelectorOffset+2 {
		binary.BigEndian.PutUint16(body[questRuntimeTailSelectorOffset:questRuntimeTailSelectorOffset+2], tailSelector)
	}
	return body
}

func parseQuestHexUint64(text string) (uint64, error) {
	trimmed := strings.TrimSpace(strings.ToLower(text))
	trimmed = strings.TrimPrefix(trimmed, "0x")
	if trimmed == "" {
		return 0, fmt.Errorf("empty hex value")
	}
	if len(trimmed) > 16 {
		return 0, fmt.Errorf("hex value %q exceeds u64", text)
	}
	return strconv.ParseUint(trimmed, 16, 64)
}
