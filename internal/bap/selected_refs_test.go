package bap

import (
	"strings"
	"testing"
)

func TestSelectedReferenceDeltaBodyEncodesXanderQuestSlot(t *testing.T) {
	kind := uint16(0x972c)
	key := uint64(0x60000019d5b18973)
	meta2 := int32(1)
	meta3 := int32(92)

	body, err := selectedReferenceDeltaBody(93, []selectedReferenceEntry{{
		Slot: 282,
		Kind: &kind,
		Key:  &key,
		Meta: [3]*int32{&meta2, &meta3, nil},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if got, want := len(body), 225; got != want {
		t.Fatalf("body len = %d, want %d", got, want)
	}
	assertSelectedReferenceHeader(t, body, 93)

	bit := selectedReferenceArrayStartBit + 282*5
	assertPresentUint(t, body, &bit, 16, 0x972c)
	assertPresentUint(t, body, &bit, 64, key)
	assertPresentUint(t, body, &bit, 32, selectedReferenceCountBias+1)
	assertPresentUint(t, body, &bit, 32, selectedReferenceCountBias+92)
	assertAbsent(t, body, &bit)

	if got, want := bit, 0x63d; got != want {
		t.Fatalf("entry end bit = %#x, want %#x", got, want)
	}
	if got := readMSBUintBitsForTest(body, 0x6f6, 1); got != 0 {
		t.Fatalf("root.0.4 presence bit = %d, want absent", got)
	}
}

func TestSelectedReferenceDeltaBodyEncodesQuestProgressionSlot(t *testing.T) {
	kind := uint16(0x98b5)
	key := uint64(0x60000019d5a40af6)
	meta3 := int32(61)

	body, err := selectedReferenceDeltaBody(62, []selectedReferenceEntry{{
		Slot: 278,
		Kind: &kind,
		Key:  &key,
		Meta: [3]*int32{nil, &meta3, nil},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if got, want := len(body), 221; got != want {
		t.Fatalf("body len = %d, want %d", got, want)
	}
	assertSelectedReferenceHeader(t, body, 62)

	bit := selectedReferenceArrayStartBit + 278*5
	assertPresentUint(t, body, &bit, 16, 0x98b5)
	assertPresentUint(t, body, &bit, 64, key)
	assertAbsent(t, body, &bit)
	assertPresentUint(t, body, &bit, 32, selectedReferenceCountBias+61)
	assertAbsent(t, body, &bit)

	if got, want := bit, 0x609; got != want {
		t.Fatalf("entry end bit = %#x, want %#x", got, want)
	}
	if got := readMSBUintBitsForTest(body, 0x6d6, 1); got != 0 {
		t.Fatalf("root.0.4 presence bit = %d, want absent", got)
	}
}

func TestSelectedReferenceDeltaBodyRejectsInvalidSlots(t *testing.T) {
	if _, err := selectedReferenceDeltaBody(0, []selectedReferenceEntry{{Slot: -1}}); err == nil || !strings.Contains(err.Error(), "out of range") {
		t.Fatalf("slot -1 err = %v, want out of range", err)
	}
	if _, err := selectedReferenceDeltaBody(0, []selectedReferenceEntry{{Slot: selectedReferenceArraySlotCount}}); err == nil || !strings.Contains(err.Error(), "out of range") {
		t.Fatalf("slot max err = %v, want out of range", err)
	}
	if _, err := selectedReferenceDeltaBody(0, []selectedReferenceEntry{{Slot: 1}, {Slot: 1}}); err == nil || !strings.Contains(err.Error(), "duplicate") {
		t.Fatalf("duplicate slot err = %v, want duplicate", err)
	}
}

func TestSelectedReferenceDeltaFrameShape(t *testing.T) {
	kind := uint16(0x954b)
	key := uint64(0x60000019d5b18807)
	meta2 := int32(1)
	meta3 := int32(109)

	frame, err := selectedReferenceDeltaFrame(0x44, 0x18b, 112, []selectedReferenceEntry{{
		Slot: 59,
		Kind: &kind,
		Key:  &key,
		Meta: [3]*int32{&meta2, &meta3, nil},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if frame.id != 0x7b || frame.context != 0x44 || frame.resource == nil {
		t.Fatalf("frame id/context/resource = %#x/%#x/%v", frame.id, frame.context, frame.resource != nil)
	}

	payload, err := frame.wirePayload()
	if err != nil {
		t.Fatal(err)
	}
	list, err := ParseResourceListPayload(payload)
	if err != nil {
		t.Fatal(err)
	}
	if got := list.ParentCount(); got != 1 {
		t.Fatalf("parent count = %d, want 1", got)
	}
	parent := list.Parents[0]
	if parent.Type != demoVaultResourceParentType || parent.Key != demoVaultResourceParentKey || parent.Sequence != 0x18b {
		t.Fatalf("parent = type %#x key %#x seq %#x", parent.Type, parent.Key, parent.Sequence)
	}
	if got := len(parent.Children); got != 1 {
		t.Fatalf("child count = %d, want 1", got)
	}
	child := parent.Children[0]
	if child.Token != demoVaultSelectedToken || child.Key != demoVaultCapturedWeaponSelectedChildKey {
		t.Fatalf("child = token %#x key %#x", child.Token, child.Key)
	}

	bit := selectedReferenceArrayStartBit + 59*5
	assertPresentUint(t, child.Body, &bit, 16, 0x954b)
	assertPresentUint(t, child.Body, &bit, 64, key)
	assertPresentUint(t, child.Body, &bit, 32, selectedReferenceCountBias+1)
	assertPresentUint(t, child.Body, &bit, 32, selectedReferenceCountBias+109)
	assertAbsent(t, child.Body, &bit)
}

func assertSelectedReferenceHeader(t *testing.T, body []byte, count uint32) {
	t.Helper()
	if got := readMSBUintBitsForTest(body, 0, 3); got != 0 {
		t.Fatalf("root.0.0..2 presence bits = %#x, want all absent", got)
	}
	if got := readMSBUintBitsForTest(body, 3, 1); got != 1 {
		t.Fatalf("root.0.3 presence = %d, want present", got)
	}
	if got := readMSBUintBitsForTest(body, 4, 1); got != 1 {
		t.Fatalf("root.0.3.0 presence = %d, want present", got)
	}
	if got := readMSBUintBitsForTest(body, 5, 32); got != uint64(selectedReferenceCountBias+count) {
		t.Fatalf("root.0.3.0 count raw = %#x, want %#x", got, selectedReferenceCountBias+count)
	}
	if got := readMSBUintBitsForTest(body, 37, 1); got != 1 {
		t.Fatalf("root.0.3.1 presence = %d, want present", got)
	}
}

func assertPresentUint(t *testing.T, body []byte, bit *int, width int, value uint64) {
	t.Helper()
	if got := readMSBUintBitsForTest(body, *bit, 1); got != 1 {
		t.Fatalf("presence at bit %#x = %d, want present", *bit, got)
	}
	*bit += 1
	if got := readMSBUintBitsForTest(body, *bit, width); got != value {
		t.Fatalf("value at bit %#x width %d = %#x, want %#x", *bit, width, got, value)
	}
	*bit += width
}

func assertAbsent(t *testing.T, body []byte, bit *int) {
	t.Helper()
	if got := readMSBUintBitsForTest(body, *bit, 1); got != 0 {
		t.Fatalf("presence at bit %#x = %d, want absent", *bit, got)
	}
	*bit += 1
}
