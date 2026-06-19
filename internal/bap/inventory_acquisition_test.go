package bap

import "testing"

func TestInventoryAcquisitionDiagnosticPayloadShape(t *testing.T) {
	payload, err := inventoryAcquisitionDiagnosticPayload(0x345)
	if err != nil {
		t.Fatal(err)
	}
	list, err := ParseResourceListPayload(payload)
	if err != nil {
		t.Fatal(err)
	}
	if got := len(list.Parents); got != 1 {
		t.Fatalf("parent count = %d, want 1", got)
	}
	parent := list.Parents[0]
	if parent.Type != demoVaultResourceParentType || parent.Key != demoVaultResourceParentKey || parent.Sequence != 0x345 {
		t.Fatalf("parent = type %#x key %#x seq %#x", parent.Type, parent.Key, parent.Sequence)
	}
	if got := len(parent.Children); got != 2 {
		t.Fatalf("child count = %d, want 2", got)
	}

	selected := parent.Children[0]
	if selected.Token != demoVaultSelectedToken || selected.Key != demoVaultCapturedWeaponSelectedChildKey {
		t.Fatalf("selected child = token %#x key %#x", selected.Token, selected.Key)
	}
	if got := len(selected.Body); got != inventoryAcquisitionSelectedBodyLen {
		t.Fatalf("selected body len = %#x, want %#x", got, inventoryAcquisitionSelectedBodyLen)
	}

	item := parent.Children[1]
	if item.Token != demoVaultItemToken || item.Key != inventoryAcquisitionItemKey {
		t.Fatalf("item child = token %#x key %#x", item.Token, item.Key)
	}
	if got := len(item.Body); got != inventoryAcquisitionItemBodyLen {
		t.Fatalf("item body len = %#x, want %#x", got, inventoryAcquisitionItemBodyLen)
	}
	if got := readMSBUintBitsForTest(item.Body, demoVaultItemKindValueBit, demoVaultItemKindValueWidth); got != inventoryAcquisitionItemKind {
		t.Fatalf("item kind = %#x, want %#x", got, inventoryAcquisitionItemKind)
	}
}

func TestInventoryAcquisitionDiagnosticPushesUseNextLiveResourceSequence(t *testing.T) {
	state := &bapConnState{}
	state.noteResourceListSequences(ResourceList{Parents: []ResourceParent{{
		Type:     demoVaultResourceParentType,
		Key:      demoVaultResourceParentKey,
		Sequence: 0x400,
	}}})

	pushes, err := inventoryAcquisitionDiagnosticPushes(state)
	if err != nil {
		t.Fatal(err)
	}
	if got := len(pushes); got != 1 {
		t.Fatalf("push count = %d, want 1", got)
	}
	if pushes[0].bapID != 0x7b {
		t.Fatalf("push BAP id = %#x, want 0x7b", pushes[0].bapID)
	}
	list, err := ParseResourceListPayload(pushes[0].payload)
	if err != nil {
		t.Fatal(err)
	}
	if got := list.Parents[0].Sequence; got != 0x401 {
		t.Fatalf("parent sequence = %#x, want next live sequence 0x401", got)
	}
}

func TestBuildPushesInventoryAcquisitionDiagnosticMode(t *testing.T) {
	pushes, err := buildPushes(inventoryAcquisitionDiagnosticPushMode, "")
	if err != nil {
		t.Fatal(err)
	}
	if got := len(pushes); got != 1 {
		t.Fatalf("push count = %d, want 1", got)
	}
	list, err := ParseResourceListPayload(pushes[0].payload)
	if err != nil {
		t.Fatal(err)
	}
	if got := list.Parents[0].Sequence; got != inventoryAcquisitionFallbackSequence {
		t.Fatalf("fallback sequence = %#x, want %#x", got, uint32(inventoryAcquisitionFallbackSequence))
	}
}
