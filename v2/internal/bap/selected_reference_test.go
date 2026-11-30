package bap

import (
	"strings"
	"testing"
)

func TestBuildSelectedReferenceDeltaBodyEncodesXanderQuestSlot(t *testing.T) {
	t.Parallel()
	kind := uint16(0x972c)
	key := uint64(0x60000019d5b18973)
	meta0 := int32(1)
	itemOrder := int32(92)

	body, err := BuildSelectedReferenceDeltaBody(93, []SelectedReferenceEntry{{
		Slot: 282,
		Kind: &kind,
		Key:  &key,
		Meta: [3]*int32{&meta0, &itemOrder, nil},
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
	assertSelectedPresentUint(t, body, &bit, 32, selectedReferenceInt32Bias+1)
	assertSelectedPresentUint(t, body, &bit, 32, selectedReferenceInt32Bias+92)
	assertSelectedAbsent(t, body, &bit)

	if got, want := bit, 0x63d; got != want {
		t.Fatalf("entry end bit = %#x, want %#x", got, want)
	}
	if got := readMSBUintBits(body, 0x6f6, 1); got != 0 {
		t.Fatalf("root.0.4 presence bit = %d, want absent", got)
	}
}

func TestBuildSelectedReferenceDeltaBodyEncodesQuestProgressionSlot(t *testing.T) {
	t.Parallel()
	kind := uint16(0x98b5)
	key := uint64(0x60000019d5a40af6)
	itemOrder := int32(61)

	body, err := BuildSelectedReferenceDeltaBody(62, []SelectedReferenceEntry{{
		Slot: 278,
		Kind: &kind,
		Key:  &key,
		Meta: [3]*int32{nil, &itemOrder, nil},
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
	assertSelectedPresentUint(t, body, &bit, 32, selectedReferenceInt32Bias+61)
	assertSelectedAbsent(t, body, &bit)

	if got, want := bit, 0x609; got != want {
		t.Fatalf("entry end bit = %#x, want %#x", got, want)
	}
	if got := readMSBUintBits(body, 0x6d6, 1); got != 0 {
		t.Fatalf("root.0.4 presence bit = %d, want absent", got)
	}
}

func TestBuildSelectedReferenceDeltaBodyRejectsInvalidSlots(t *testing.T) {
	t.Parallel()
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
	if got := readMSBUintBits(body, 5, 32); got != uint64(selectedReferenceInt32Bias+count) {
		t.Fatalf("root.0.3.0 count raw = %#x, want %#x", got, selectedReferenceInt32Bias+count)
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
