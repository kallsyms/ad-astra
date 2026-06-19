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

func TestInventoryAcquisitionMeta3DiagnosticPushesUseSequentialLiveResourceSequences(t *testing.T) {
	state := &bapConnState{}
	state.noteResourceListSequences(ResourceList{Parents: []ResourceParent{{
		Type:     demoVaultResourceParentType,
		Key:      demoVaultResourceParentKey,
		Sequence: 0x400,
	}}})

	pushes, err := inventoryAcquisitionMeta3DiagnosticPushes(state)
	if err != nil {
		t.Fatal(err)
	}
	if got := len(pushes); got != 2 {
		t.Fatalf("push count = %d, want 2", got)
	}
	for index, push := range pushes {
		if push.bapID != 0x7b {
			t.Fatalf("push %d BAP id = %#x, want 0x7b", index, push.bapID)
		}
	}

	acquisition, err := ParseResourceListPayload(pushes[0].payload)
	if err != nil {
		t.Fatal(err)
	}
	if got := acquisition.Parents[0].Sequence; got != 0x401 {
		t.Fatalf("acquisition sequence = %#x, want 0x401", got)
	}
	if got := len(acquisition.Parents[0].Children); got != 2 {
		t.Fatalf("acquisition child count = %d, want 2", got)
	}

	meta3, err := ParseResourceListPayload(pushes[1].payload)
	if err != nil {
		t.Fatal(err)
	}
	if got := meta3.Parents[0].Sequence; got != 0x402 {
		t.Fatalf("meta3 sequence = %#x, want 0x402", got)
	}
	if got := len(meta3.Parents[0].Children); got != 1 {
		t.Fatalf("meta3 child count = %d, want 1", got)
	}
	selected := meta3.Parents[0].Children[0]
	if selected.Token != demoVaultSelectedToken || selected.Key != demoVaultCapturedWeaponSelectedChildKey {
		t.Fatalf("meta3 selected child = token %#x key %#x", selected.Token, selected.Key)
	}
	if got := len(selected.Body); got != 0x101 {
		t.Fatalf("meta3 selected body len = %#x, want 0x101", got)
	}
}

func TestInventoryGearAcquisitionDiagnosticPayloadShape(t *testing.T) {
	payload, err := inventoryGearAcquisitionDiagnosticPayload(0x345)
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

	item := parent.Children[1]
	if item.Token != demoVaultItemToken || item.Key != inventoryGearAcquisitionItemKey {
		t.Fatalf("item child = token %#x key %#x", item.Token, item.Key)
	}
	if got := len(item.Body); got != inventoryGearAcquisitionItemBodyLen {
		t.Fatalf("item body len = %#x, want %#x", got, inventoryGearAcquisitionItemBodyLen)
	}
	if got := readMSBUintBitsForTest(item.Body, inventoryRuntimeItemKeyBit, 64); got != inventoryGearAcquisitionItemKey {
		t.Fatalf("item key = %#x, want %#x", got, uint64(inventoryGearAcquisitionItemKey))
	}
	if got := readMSBUintBitsForTest(item.Body, demoVaultItemKindValueBit, demoVaultItemKindValueWidth); got != inventoryGearAcquisitionItemKind {
		t.Fatalf("item kind = %#x, want %#x", got, uint16(inventoryGearAcquisitionItemKind))
	}
}

func TestInventoryGearAcquisitionDiagnosticPushesUseNextLiveResourceSequence(t *testing.T) {
	state := &bapConnState{}
	state.noteResourceListSequences(ResourceList{Parents: []ResourceParent{{
		Type:     demoVaultResourceParentType,
		Key:      demoVaultResourceParentKey,
		Sequence: 0x400,
	}}})

	pushes, err := inventoryGearAcquisitionDiagnosticPushes(state)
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

func TestBuildPushesInventoryAcquisitionMeta3DiagnosticMode(t *testing.T) {
	pushes, err := buildPushes(inventoryAcquisitionMeta3DiagnosticPushMode, "")
	if err != nil {
		t.Fatal(err)
	}
	if got := len(pushes); got != 2 {
		t.Fatalf("push count = %d, want 2", got)
	}
	first, err := ParseResourceListPayload(pushes[0].payload)
	if err != nil {
		t.Fatal(err)
	}
	second, err := ParseResourceListPayload(pushes[1].payload)
	if err != nil {
		t.Fatal(err)
	}
	if got := first.Parents[0].Sequence; got != inventoryAcquisitionFallbackSequence {
		t.Fatalf("first fallback sequence = %#x, want %#x", got, uint32(inventoryAcquisitionFallbackSequence))
	}
	if got := second.Parents[0].Sequence; got != inventoryAcquisitionFallbackSequence+1 {
		t.Fatalf("second fallback sequence = %#x, want %#x", got, uint32(inventoryAcquisitionFallbackSequence+1))
	}
}

func TestBuildPushesInventoryGearAcquisitionDiagnosticMode(t *testing.T) {
	pushes, err := buildPushes(inventoryGearAcquisitionDiagnosticPushMode, "")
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
	if got := list.Parents[0].Sequence; got != inventoryGearAcquisitionFallbackSequence {
		t.Fatalf("fallback sequence = %#x, want %#x", got, uint32(inventoryGearAcquisitionFallbackSequence))
	}
}
