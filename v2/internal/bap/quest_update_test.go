package bap

import (
	"testing"
)

func TestBuildQuestUpdateBundleEncodesReplacement(t *testing.T) {
	meta1 := int32(100)
	meta2 := int32(0)
	payload, list, err := BuildQuestUpdateBundle(QuestUpdateBundleInput{
		ParentKeyHex:             "4000000000001234",
		Sequence:                 0x184,
		OldRuntimeKeyHex:         "60000019d5aaacaf",
		RuntimeKeyHex:            "60000019d5b19243",
		RawBAPKind:               0x98ba,
		SelectedReferenceCount:   101,
		SelectedSlot:             278,
		SelectedMeta:             [3]*int32{nil, &meta1, &meta2},
		IncludeSelectedReference: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := ParseResourceListPayload(payload)
	if err != nil {
		t.Fatal(err)
	}
	if parsed.ParentCount() != list.ParentCount() || parsed.ChildCount() != list.ChildCount() {
		t.Fatalf("round-trip counts = %d/%d, want %d/%d", parsed.ParentCount(), parsed.ChildCount(), list.ParentCount(), list.ChildCount())
	}
	parent := parsed.Parents[0]
	if parent.Type != 4 || parent.Key != 0x4000000000001234 || parent.Sequence != 0x184 || parent.Flags != 0 {
		t.Fatalf("parent = type %#x key %#x seq %#x flags %#x", parent.Type, parent.Key, parent.Sequence, parent.Flags)
	}
	if len(parent.Children) != 3 {
		t.Fatalf("child count = %d, want 3", len(parent.Children))
	}
	tombstone := parent.Children[0]
	if tombstone.Token != runtimeItemChildToken || tombstone.Key != 0x60000019d5aaacaf || len(tombstone.Body) != 0 {
		t.Fatalf("tombstone child = token %#x key %#x len %d", tombstone.Token, tombstone.Key, len(tombstone.Body))
	}
	runtime := parent.Children[1]
	if runtime.Token != runtimeItemChildToken || runtime.Key != 0x60000019d5b19243 || len(runtime.Body) != itemRowBodyLen {
		t.Fatalf("runtime child = token %#x key %#x len %d", runtime.Token, runtime.Key, len(runtime.Body))
	}
	if got := readMSBUintBits(runtime.Body, itemKindBitOffset, itemKindBitWidth); got != 0x98ba {
		t.Fatalf("runtime kind = %#x, want 0x98ba", got)
	}
	if got := uint16(runtime.Body[questRuntimeTailSelectorOffset])<<8 | uint16(runtime.Body[questRuntimeTailSelectorOffset+1]); got != 0x1b6b {
		t.Fatalf("runtime tail selector = %#x, want 0x1b6b", got)
	}
	selected := parent.Children[2]
	if selected.Token != selectedCharacterSummaryChildToken || selected.Key != selectedCharacterResourceKey {
		t.Fatalf("selected child = token %#x key %#x", selected.Token, selected.Key)
	}
	assertSelectedReferenceHeader(t, selected.Body, 101)
	bit := selectedReferenceArrayStartBit + 278*5
	assertSelectedPresentUint(t, selected.Body, &bit, 16, 0x98ba)
	assertSelectedPresentUint(t, selected.Body, &bit, 64, 0x60000019d5b19243)
	assertSelectedAbsent(t, selected.Body, &bit)
	assertSelectedPresentUint(t, selected.Body, &bit, 32, selectedReferenceCountBias+100)
	assertSelectedPresentUint(t, selected.Body, &bit, 32, selectedReferenceCountBias)
}

func TestKnownQuestKindByPublicHash(t *testing.T) {
	def, ok := KnownQuestKindByPublicHash(0x311c2f0e)
	if !ok {
		t.Fatal("public hash 0x311c2f0e did not resolve")
	}
	if def.RawBAPKind != 0x98ba || def.TailSelector != 0x1b6b || def.SelectedSlot != 278 {
		t.Fatalf("definition = %+v", def)
	}
}

func TestKnownShowcaseQuestKinds(t *testing.T) {
	for publicHash, want := range map[uint32]QuestKindDefinition{
		0x46a22710: {RawBAPKind: 0x98e6, TailSelector: 0x1d8b, SelectedSlot: 280},
		0xaaf54adb: {RawBAPKind: 0x98e5, TailSelector: 0x1d8b, SelectedSlot: 280},
		0x3b110443: {RawBAPKind: 0x980e, TailSelector: 0x0000, SelectedSlot: 284},
	} {
		got, ok := KnownQuestKindByPublicHash(publicHash)
		if !ok {
			t.Fatalf("showcase public hash %#x did not resolve", publicHash)
		}
		if got.RawBAPKind != want.RawBAPKind || got.TailSelector != want.TailSelector || got.SelectedSlot != want.SelectedSlot {
			t.Fatalf("showcase public hash %#x definition = %+v, want %+v", publicHash, got, want)
		}
	}
}

func TestQuestUpdateParentIdentity(t *testing.T) {
	meta1, meta2 := int32(100), int32(0)
	for _, captured := range []bool{false, true} {
		path := "general"
		if captured {
			path = "captured-step"
		}
		for _, tc := range []struct {
			name    string
			key     string
			want    uint64
			invalid bool
		}{
			{name: "default", want: defaultAccountParentKey},
			{name: "another-account", key: "4000000000005678", want: 0x4000000000005678},
			{name: "malformed", key: "not-a-key", invalid: true},
			{name: "overflow", key: "14000000000005678", invalid: true},
		} {
			t.Run(path+"/"+tc.name, func(t *testing.T) {
				input := QuestUpdateBundleInput{
					ParentKeyHex:             tc.key,
					OldRuntimeKeyHex:         "6000000000000011",
					RuntimeKeyHex:            "6000000000000022",
					RawBAPKind:               0x98ba,
					SelectedReferenceCount:   101,
					SelectedSlot:             278,
					SelectedMeta:             [3]*int32{nil, &meta1, &meta2},
					IncludeSelectedReference: captured,
				}
				payload, _, err := BuildQuestUpdateBundle(input)
				if tc.invalid {
					if err == nil {
						t.Fatal("accepted invalid parent identity")
					}
					return
				}
				if err != nil {
					t.Fatal(err)
				}
				list, err := ParseResourceListPayload(payload)
				if err != nil {
					t.Fatal(err)
				}
				if len(list.Parents) != 1 || list.Parents[0].Key != tc.want {
					t.Fatalf("wrong account: %+v, want key %#x", list.Parents, tc.want)
				}
			})
		}
	}
}
