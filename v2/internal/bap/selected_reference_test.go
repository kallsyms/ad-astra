package bap

import (
	"strings"
	"testing"
)

func TestBuildSelectedReferenceDeltaBodyEncodesXanderQuestSlot(t *testing.T) {
	kind := uint16(0x972c)
	key := uint64(0x60000019d5b18973)
	meta0 := int32(1)
	meta1 := int32(92)

	body, err := BuildSelectedReferenceDeltaBody(93, []SelectedReferenceEntry{{
		Slot: 282,
		Kind: &kind,
		Key:  &key,
		Meta: [3]*int32{&meta0, &meta1, nil},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if got, want := len(body), 225; got != want {
		t.Fatalf("body len = %d, want %d", got, want)
	}
	assertSelectedReferenceHeader(t, body, 93)

	bit := selectedReferenceArrayStartBit + 282*5
	assertSelectedPresentUint(t, body, &bit, 16, 0x972c)
	assertSelectedPresentUint(t, body, &bit, 64, key)
	assertSelectedPresentUint(t, body, &bit, 32, selectedReferenceCountBias+1)
	assertSelectedPresentUint(t, body, &bit, 32, selectedReferenceCountBias+92)
	assertSelectedAbsent(t, body, &bit)

	if got, want := bit, 0x63d; got != want {
		t.Fatalf("entry end bit = %#x, want %#x", got, want)
	}
	if got := readMSBUintBits(body, 0x6f6, 1); got != 0 {
		t.Fatalf("root.0.4 presence bit = %d, want absent", got)
	}
}

func TestBuildSelectedReferenceDeltaBodyEncodesQuestProgressionSlot(t *testing.T) {
	kind := uint16(0x98b5)
	key := uint64(0x60000019d5a40af6)
	meta1 := int32(61)

	body, err := BuildSelectedReferenceDeltaBody(62, []SelectedReferenceEntry{{
		Slot: 278,
		Kind: &kind,
		Key:  &key,
		Meta: [3]*int32{nil, &meta1, nil},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if got, want := len(body), 221; got != want {
		t.Fatalf("body len = %d, want %d", got, want)
	}
	assertSelectedReferenceHeader(t, body, 62)

	bit := selectedReferenceArrayStartBit + 278*5
	assertSelectedPresentUint(t, body, &bit, 16, 0x98b5)
	assertSelectedPresentUint(t, body, &bit, 64, key)
	assertSelectedAbsent(t, body, &bit)
	assertSelectedPresentUint(t, body, &bit, 32, selectedReferenceCountBias+61)
	assertSelectedAbsent(t, body, &bit)

	if got, want := bit, 0x609; got != want {
		t.Fatalf("entry end bit = %#x, want %#x", got, want)
	}
	if got := readMSBUintBits(body, 0x6d6, 1); got != 0 {
		t.Fatalf("root.0.4 presence bit = %d, want absent", got)
	}
}

func TestBuildSelectedReferenceResourcePayloadEncodesSterlingSlot(t *testing.T) {
	kind := uint16(0x954b)
	key := uint64(0x60000019d5b18807)
	meta0 := int32(1)
	meta1 := int32(109)

	payload, list, err := BuildSelectedReferenceResourcePayload(0x18b, 112, []SelectedReferenceEntry{{
		Slot: 59,
		Kind: &kind,
		Key:  &key,
		Meta: [3]*int32{&meta0, &meta1, nil},
	}})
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
	if parent.Type != 4 || parent.Key != defaultAccountParentKey || parent.Sequence != 0x18b {
		t.Fatalf("parent = type %#x key %#x seq %#x", parent.Type, parent.Key, parent.Sequence)
	}
	if got := len(parent.Children); got != 1 {
		t.Fatalf("child count = %d, want 1", got)
	}
	child := parent.Children[0]
	if child.Token != selectedCharacterSummaryChildToken || child.Key != selectedCharacterResourceKey {
		t.Fatalf("child = token %#x key %#x", child.Token, child.Key)
	}

	bit := selectedReferenceArrayStartBit + 59*5
	assertSelectedPresentUint(t, child.Body, &bit, 16, 0x954b)
	assertSelectedPresentUint(t, child.Body, &bit, 64, key)
	assertSelectedPresentUint(t, child.Body, &bit, 32, selectedReferenceCountBias+1)
	assertSelectedPresentUint(t, child.Body, &bit, 32, selectedReferenceCountBias+109)
	assertSelectedAbsent(t, child.Body, &bit)
}

func TestBuildSelectedReferenceDeltaBodyRejectsInvalidSlots(t *testing.T) {
	if _, err := BuildSelectedReferenceDeltaBody(0, []SelectedReferenceEntry{{Slot: -1}}); err == nil || !strings.Contains(err.Error(), "out of range") {
		t.Fatalf("slot -1 err = %v, want out of range", err)
	}
	if _, err := BuildSelectedReferenceDeltaBody(0, []SelectedReferenceEntry{{Slot: selectedReferenceArraySlotCount}}); err == nil || !strings.Contains(err.Error(), "out of range") {
		t.Fatalf("slot max err = %v, want out of range", err)
	}
	if _, err := BuildSelectedReferenceDeltaBody(0, []SelectedReferenceEntry{{Slot: 1}, {Slot: 1}}); err == nil || !strings.Contains(err.Error(), "duplicate") {
		t.Fatalf("duplicate slot err = %v, want duplicate", err)
	}
	if _, err := BuildSelectedReferenceDeltaBody(0x80000000, nil); err == nil || !strings.Contains(err.Error(), "biased i32") {
		t.Fatalf("count overflow err = %v, want biased i32", err)
	}
}

func assertSelectedReferenceHeader(t *testing.T, body []byte, count uint32) {
	t.Helper()
	if got := readMSBUintBits(body, 0, 3); got != 0 {
		t.Fatalf("root.0.0..2 presence bits = %#x, want all absent", got)
	}
	if got := readMSBUintBits(body, 3, 1); got != 1 {
		t.Fatalf("root.0.3 presence = %d, want present", got)
	}
	if got := readMSBUintBits(body, 4, 1); got != 1 {
		t.Fatalf("root.0.3.0 presence = %d, want present", got)
	}
	if got := readMSBUintBits(body, 5, 32); got != uint64(selectedReferenceCountBias+count) {
		t.Fatalf("root.0.3.0 count raw = %#x, want %#x", got, selectedReferenceCountBias+count)
	}
	if got := readMSBUintBits(body, 37, 1); got != 1 {
		t.Fatalf("root.0.3.1 presence = %d, want present", got)
	}
}

func assertSelectedPresentUint(t *testing.T, body []byte, bit *int, width int, value uint64) {
	t.Helper()
	if got := readMSBUintBits(body, *bit, 1); got != 1 {
		t.Fatalf("presence at bit %#x = %d, want present", *bit, got)
	}
	*bit += 1
	if got := readMSBUintBits(body, *bit, width); got != value {
		t.Fatalf("value at bit %#x width %d = %#x, want %#x", *bit, width, got, value)
	}
	*bit += width
}

func assertSelectedAbsent(t *testing.T, body []byte, bit *int) {
	t.Helper()
	if got := readMSBUintBits(body, *bit, 1); got != 0 {
		t.Fatalf("presence at bit %#x = %d, want absent", *bit, got)
	}
	*bit += 1
}
