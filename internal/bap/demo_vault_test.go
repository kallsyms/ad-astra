package bap

import (
	"bytes"
	"encoding/hex"
	"testing"
)

func TestDemoVaultCapturedWeaponFrameShape(t *testing.T) {
	if demoVaultResourceParentKey != 0x4000000007bad13f {
		t.Fatalf("resource parent key = %#x, want account/root inventory parent 0x4000000007bad13f", uint64(demoVaultResourceParentKey))
	}

	frame := demoVaultCapturedWeaponFrame(0x80, 0x23)
	if frame.id != 0x7b || frame.context != 0x80 || frame.resource == nil {
		t.Fatalf("frame header = id %#x context %#x resource nil %v", frame.id, frame.context, frame.resource == nil)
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
	if parent.Type != demoVaultResourceParentType || parent.Key != demoVaultResourceParentKey || parent.Sequence != 0x23 {
		t.Fatalf("parent = type %#x key %#x seq %#x", parent.Type, parent.Key, parent.Sequence)
	}
	if got := len(parent.Children); got != 2 {
		t.Fatalf("child count = %d, want captured weapon deposit container deltas only", got)
	}

	accountChild := parent.Children[0]
	if accountChild.Token != demoVaultAccountToken || accountChild.Key != demoVaultResourceParentKey {
		t.Fatalf("account child = token %#x key %#x", accountChild.Token, accountChild.Key)
	}
	if got := len(accountChild.Body); got != 249 {
		t.Fatalf("account body len = %d, want 249", got)
	}
	if got := readMSBUint64BitsForTest(accountChild.Body, demoVaultWeaponDepositItemKeyBit); got != demoVaultCapturedWeaponItemKey {
		t.Fatalf("bit-packed account item key = %#x, want %#x", got, uint64(demoVaultCapturedWeaponItemKey))
	}

	selectedChild := parent.Children[1]
	if selectedChild.Token != demoVaultSelectedToken || selectedChild.Key != demoVaultCapturedWeaponSelectedChildKey {
		t.Fatalf("selected child = token %#x key %#x", selectedChild.Token, selectedChild.Key)
	}
	if got := len(selectedChild.Body); got != 238 {
		t.Fatalf("selected body len = %d, want 238", got)
	}
}

func TestDemoVaultCapturedWeaponStatusFrame(t *testing.T) {
	frame := demoVaultCapturedWeaponStatusFrame(0x62, 0x7b)
	if frame.id != 0x0b || frame.context != 0x62 {
		t.Fatalf("frame = id %#x context %#x", frame.id, frame.context)
	}
	if got := hex.EncodeToString(frame.payload); got != "00c8019518000007b0" {
		t.Fatalf("payload = %s, want real captured gun-deposit 0x0195 status shape", got)
	}
}

func TestCapturedServerFramesAdvanceSyntheticContextForAllIDs(t *testing.T) {
	state := &bapConnState{}
	state.noteCapturedServerFrame(capturedBAPFrame{id: 0x09, context: 0x40})

	if got := state.nextPushSeq; got != 0x41 {
		t.Fatalf("next push seq = %#x, want 0x41", got)
	}
}

func TestDemoVaultResourceSequenceTracksCapturedFrames(t *testing.T) {
	state := &bapConnState{}
	state.noteCapturedServerFrame(demoVaultCapturedWeaponFrame(5, 0x30))

	if got := state.nextPushSeq; got != 6 {
		t.Fatalf("next push seq = %#x, want 0x6", got)
	}
	if got := state.nextResourceSequence(demoVaultResourceParentType, demoVaultResourceParentKey, 0x22); got != 0x31 {
		t.Fatalf("next resource sequence = %#x, want 0x31", got)
	}
}

func TestWriteMSBUint64BitsPreservesNeighborBits(t *testing.T) {
	body := demoVaultCapturedWeaponItemBody()
	originalNeighbor := body[8] & 0x7f
	writeMSBUint64Bits(body, 1, 0x60000019d42416a4)

	if got := readMSBUint64BitsForTest(body, 1); got != 0x60000019d42416a4 {
		t.Fatalf("rewritten key = %#x", got)
	}
	if got := body[8] & 0x7f; got != originalNeighbor {
		t.Fatalf("neighbor bits changed: got %#x want %#x", got, originalNeighbor)
	}
}

func TestRewriteDemoVaultCapturedWeaponItemKind(t *testing.T) {
	body := demoVaultCapturedWeaponItemBody()
	if got := readMSBUintBitsForTest(body, demoVaultItemKindValueBit, demoVaultItemKindValueWidth); got != demoVaultCapturedWeaponItemKindRaw {
		t.Fatalf("fixture item kind = %#x, want %#x", got, uint64(demoVaultCapturedWeaponItemKindRaw))
	}
	list := ResourceList{Parents: []ResourceParent{{
		Type:     demoVaultResourceParentType,
		Key:      demoVaultResourceParentKey,
		Sequence: 0x44,
		Flags:    0,
		Children: []ResourceChild{{
			Token: demoVaultItemToken,
			Key:   demoVaultCapturedWeaponItemKey,
			Body:  body,
		}},
	}}}
	payload, err := list.MarshalPayload()
	if err != nil {
		t.Fatal(err)
	}

	rewritten, ok := (&Server{
		ReplayDemoVaultGjallarhorn:      true,
		ReplayDemoVaultItemKindOverride: demoVaultProbeWeaponItemKindRaw,
	}).rewriteDemoVaultCapturedWeaponItemKind(capturedBAPFrame{id: 0x7b}, payload)
	if !ok {
		t.Fatal("rewriteDemoVaultCapturedWeaponItemKind did not rewrite")
	}
	parsed, err := ParseResourceListPayload(rewritten)
	if err != nil {
		t.Fatal(err)
	}
	gotBody := parsed.Parents[0].Children[0].Body
	if got := readMSBUintBitsForTest(gotBody, demoVaultItemKindValueBit, demoVaultItemKindValueWidth); got != demoVaultProbeWeaponItemKindRaw {
		t.Fatalf("rewritten item kind = %#x, want %#x", got, uint64(demoVaultProbeWeaponItemKindRaw))
	}
	if got := readMSBUint64BitsForTest(gotBody, 1); got != demoVaultCapturedWeaponItemKey {
		t.Fatalf("item key changed = %#x, want %#x", got, uint64(demoVaultCapturedWeaponItemKey))
	}
}

func TestRewriteDemoVaultCapturedWeaponItemKindReferences(t *testing.T) {
	body := demoVaultCapturedWeaponAccountBody()
	keyBit := demoVaultWeaponDepositItemKeyBit
	kindBit := keyBit - demoVaultItemReferenceKindBeforeKey
	if got := readMSBUint64BitsForTest(body, keyBit); got != demoVaultCapturedWeaponItemKey {
		t.Fatalf("fixture item key = %#x, want %#x", got, uint64(demoVaultCapturedWeaponItemKey))
	}
	if got := readMSBUintBitsForTest(body, kindBit, demoVaultItemKindValueWidth); got != demoVaultCapturedWeaponItemKindRaw {
		t.Fatalf("fixture item reference kind = %#x, want %#x", got, uint64(demoVaultCapturedWeaponItemKindRaw))
	}

	if rewrites := rewriteDemoVaultCapturedWeaponItemReferences(body, demoVaultProbeWeaponItemKindRaw); rewrites != 1 {
		t.Fatalf("rewrite count = %d, want 1", rewrites)
	}
	if got := readMSBUintBitsForTest(body, kindBit, demoVaultItemKindValueWidth); got != demoVaultProbeWeaponItemKindRaw {
		t.Fatalf("rewritten item reference kind = %#x, want %#x", got, uint64(demoVaultProbeWeaponItemKindRaw))
	}
	if got := readMSBUint64BitsForTest(body, keyBit); got != demoVaultCapturedWeaponItemKey {
		t.Fatalf("item key changed = %#x, want %#x", got, uint64(demoVaultCapturedWeaponItemKey))
	}
}

func TestRewriteDemoVaultCapturedWeaponItemReferencesFindsNonByteAlignedPattern(t *testing.T) {
	body := make([]byte, 16)
	kindBit := 3
	keyBit := kindBit + demoVaultItemReferenceKindBeforeKey
	writeMSBUintBits(body, kindBit, demoVaultItemKindValueWidth, demoVaultCapturedWeaponItemKindRaw)
	writeMSBUint64Bits(body, keyBit, demoVaultCapturedWeaponItemKey)

	if rewrites := rewriteDemoVaultCapturedWeaponItemReferences(body, demoVaultProbeWeaponItemKindRaw); rewrites != 1 {
		t.Fatalf("rewrite count = %d, want 1", rewrites)
	}
	if got := readMSBUintBitsForTest(body, kindBit, demoVaultItemKindValueWidth); got != demoVaultProbeWeaponItemKindRaw {
		t.Fatalf("rewritten item reference kind = %#x, want %#x", got, uint64(demoVaultProbeWeaponItemKindRaw))
	}
	if got := readMSBUint64BitsForTest(body, keyBit); got != demoVaultCapturedWeaponItemKey {
		t.Fatalf("item key changed = %#x, want %#x", got, uint64(demoVaultCapturedWeaponItemKey))
	}
}

func TestRewriteDemoVaultCapturedWeaponFrameItemKinds(t *testing.T) {
	frame := demoVaultCapturedWeaponFrame(0x80, 0x23)
	payload, err := frame.wirePayload()
	if err != nil {
		t.Fatal(err)
	}

	rewritten, ok := (&Server{
		ReplayDemoVaultGjallarhorn:      true,
		ReplayDemoVaultItemKindOverride: demoVaultProbeWeaponItemKindRaw,
	}).rewriteDemoVaultCapturedWeaponItemKind(frame, payload)
	if !ok {
		t.Fatal("rewriteDemoVaultCapturedWeaponItemKind did not rewrite demo frame references")
	}
	parsed, err := ParseResourceListPayload(rewritten)
	if err != nil {
		t.Fatal(err)
	}
	children := parsed.Parents[0].Children
	accountBody := children[0].Body
	accountKindBit := demoVaultWeaponDepositItemKeyBit - demoVaultItemReferenceKindBeforeKey
	if got := readMSBUintBitsForTest(accountBody, accountKindBit, demoVaultItemKindValueWidth); got != demoVaultProbeWeaponItemKindRaw {
		t.Fatalf("account item reference kind = %#x, want %#x", got, uint64(demoVaultProbeWeaponItemKindRaw))
	}
}

func TestRewriteDemoVaultCapturedWeaponItemKindDisabled(t *testing.T) {
	list := ResourceList{Parents: []ResourceParent{{
		Type:     demoVaultResourceParentType,
		Key:      demoVaultResourceParentKey,
		Sequence: 0x44,
		Flags:    0,
		Children: []ResourceChild{{
			Token: demoVaultItemToken,
			Key:   demoVaultCapturedWeaponItemKey,
			Body:  demoVaultCapturedWeaponItemBody(),
		}},
	}}}
	payload, err := list.MarshalPayload()
	if err != nil {
		t.Fatal(err)
	}

	rewritten, ok := (&Server{
		ReplayDemoVaultGjallarhorn:      true,
		ReplayDemoVaultItemKindOverride: 0,
	}).rewriteDemoVaultCapturedWeaponItemKind(capturedBAPFrame{id: 0x7b}, payload)
	if ok {
		t.Fatal("rewriteDemoVaultCapturedWeaponItemKind rewrote with override disabled")
	}
	if hex.EncodeToString(rewritten) != hex.EncodeToString(payload) {
		t.Fatal("disabled rewrite changed payload bytes")
	}
}

func TestRewriteDemoCharacterItemKindInCapturedSelectedCharacterPayload(t *testing.T) {
	payload, list := capturedSelectedCharacterResourceList(t)
	khvostov := requireResourceChild(t, list, demoVaultItemToken, demoVaultCapturedWeaponItemKey)
	otherPrimary := requireResourceChild(t, list, demoVaultItemToken, demoCharacterEquippedPrimaryItemKey)
	selected := requireResourceChild(t, list, demoVaultSelectedToken, demoVaultCapturedWeaponSelectedChildKey)

	if got := readMSBUintBitsForTest(khvostov.Body, demoVaultItemKindValueBit, demoVaultItemKindValueWidth); got != demoVaultCapturedWeaponItemKindRaw {
		t.Fatalf("captured Khvostov runtime kind = %#x, want %#x", got, uint64(demoVaultCapturedWeaponItemKindRaw))
	}
	if got := readMSBUintBitsForTest(otherPrimary.Body, demoVaultItemKindValueBit, demoVaultItemKindValueWidth); got != demoCharacterEquippedPrimaryKindRaw {
		t.Fatalf("captured other primary runtime kind = %#x, want %#x", got, uint64(demoCharacterEquippedPrimaryKindRaw))
	}
	refBits := findResourceListItemReferenceBits(selected.Body, demoVaultCapturedWeaponItemKey, demoVaultCapturedWeaponItemKindRaw)
	if got, want := refBits, []int{0x432d}; !equalInts(got, want) {
		t.Fatalf("selected-character Khvostov reference kind bits = %#v, want %#v", got, want)
	}
	refBits = findResourceListItemReferenceBits(selected.Body, demoCharacterEquippedPrimaryItemKey, demoCharacterEquippedPrimaryKindRaw)
	if got, want := refBits, []int{0x43e2}; !equalInts(got, want) {
		t.Fatalf("selected-character equipped-primary reference kind bits = %#v, want %#v", got, want)
	}

	rewritten, ok := (&Server{
		ReplayDemoCharacterItemTargetKey:    demoVaultCapturedWeaponItemKey,
		ReplayDemoCharacterItemSourceKind:   demoVaultCapturedWeaponItemKindRaw,
		ReplayDemoCharacterItemKindOverride: demoCharacterEquippedPrimaryKindRaw,
		ReplayDemoCharacterItemRewriteMode:  itemKindRewriteModeCoherent,
	}).rewriteDemoCharacterItemKind(capturedBAPFrame{id: 0x7b}, payload)
	if !ok {
		t.Fatal("rewriteDemoCharacterItemKind did not rewrite captured character payload")
	}
	if bytes.Equal(rewritten, payload) {
		t.Fatal("rewrite returned unchanged payload")
	}
	parsed, err := ParseResourceListPayload(rewritten)
	if err != nil {
		t.Fatal(err)
	}

	rewrittenKhvostov := requireResourceChild(t, parsed, demoVaultItemToken, demoVaultCapturedWeaponItemKey)
	if got := readMSBUintBitsForTest(rewrittenKhvostov.Body, demoVaultItemKindValueBit, demoVaultItemKindValueWidth); got != demoCharacterEquippedPrimaryKindRaw {
		t.Fatalf("rewritten Khvostov runtime kind = %#x, want %#x", got, uint64(demoCharacterEquippedPrimaryKindRaw))
	}
	if got := readMSBUint64BitsForTest(rewrittenKhvostov.Body, 1); got != demoVaultCapturedWeaponItemKey {
		t.Fatalf("rewritten Khvostov runtime key = %#x, want %#x", got, uint64(demoVaultCapturedWeaponItemKey))
	}
	rewrittenOtherPrimary := requireResourceChild(t, parsed, demoVaultItemToken, demoCharacterEquippedPrimaryItemKey)
	if got := readMSBUintBitsForTest(rewrittenOtherPrimary.Body, demoVaultItemKindValueBit, demoVaultItemKindValueWidth); got != demoCharacterEquippedPrimaryKindRaw {
		t.Fatalf("other primary runtime kind changed = %#x, want %#x", got, uint64(demoCharacterEquippedPrimaryKindRaw))
	}
	rewrittenSelected := requireResourceChild(t, parsed, demoVaultSelectedToken, demoVaultCapturedWeaponSelectedChildKey)
	if got := findResourceListItemReferenceBits(rewrittenSelected.Body, demoVaultCapturedWeaponItemKey, demoVaultCapturedWeaponItemKindRaw); len(got) != 0 {
		t.Fatalf("selected-character still has source Khvostov reference bits %#v", got)
	}
	if got, want := findResourceListItemReferenceBits(rewrittenSelected.Body, demoVaultCapturedWeaponItemKey, demoCharacterEquippedPrimaryKindRaw), []int{0x432d}; !equalInts(got, want) {
		t.Fatalf("selected-character rewritten reference kind bits = %#v, want %#v", got, want)
	}
}

func TestRewriteDemoCharacterEquippedPrimaryKindInCapturedSelectedCharacterPayload(t *testing.T) {
	payload, _ := capturedSelectedCharacterResourceList(t)

	rewritten, ok := (&Server{
		ReplayDemoCharacterItemTargetKey:    demoCharacterEquippedPrimaryItemKey,
		ReplayDemoCharacterItemSourceKind:   demoCharacterEquippedPrimaryKindRaw,
		ReplayDemoCharacterItemKindOverride: demoVaultCapturedWeaponItemKindRaw,
		ReplayDemoCharacterItemRewriteMode:  itemKindRewriteModeCoherent,
	}).rewriteDemoCharacterItemKind(capturedBAPFrame{id: 0x7b}, payload)
	if !ok {
		t.Fatal("rewriteDemoCharacterItemKind did not rewrite equipped primary")
	}
	parsed, err := ParseResourceListPayload(rewritten)
	if err != nil {
		t.Fatal(err)
	}

	khvostov := requireResourceChild(t, parsed, demoVaultItemToken, demoVaultCapturedWeaponItemKey)
	if got := readMSBUintBitsForTest(khvostov.Body, demoVaultItemKindValueBit, demoVaultItemKindValueWidth); got != demoVaultCapturedWeaponItemKindRaw {
		t.Fatalf("Khvostov runtime kind changed = %#x, want %#x", got, uint64(demoVaultCapturedWeaponItemKindRaw))
	}
	equippedPrimary := requireResourceChild(t, parsed, demoVaultItemToken, demoCharacterEquippedPrimaryItemKey)
	if got := readMSBUintBitsForTest(equippedPrimary.Body, demoVaultItemKindValueBit, demoVaultItemKindValueWidth); got != demoVaultCapturedWeaponItemKindRaw {
		t.Fatalf("rewritten equipped primary runtime kind = %#x, want %#x", got, uint64(demoVaultCapturedWeaponItemKindRaw))
	}
	if got := readMSBUint64BitsForTest(equippedPrimary.Body, 1); got != demoCharacterEquippedPrimaryItemKey {
		t.Fatalf("rewritten equipped primary key = %#x, want %#x", got, uint64(demoCharacterEquippedPrimaryItemKey))
	}

	selected := requireResourceChild(t, parsed, demoVaultSelectedToken, demoVaultCapturedWeaponSelectedChildKey)
	if got := findResourceListItemReferenceBits(selected.Body, demoCharacterEquippedPrimaryItemKey, demoCharacterEquippedPrimaryKindRaw); len(got) != 0 {
		t.Fatalf("selected-character still has source equipped-primary reference bits %#v", got)
	}
	if got, want := findResourceListItemReferenceBits(selected.Body, demoCharacterEquippedPrimaryItemKey, demoVaultCapturedWeaponItemKindRaw), []int{0x43e2}; !equalInts(got, want) {
		t.Fatalf("selected-character rewritten equipped-primary reference kind bits = %#v, want %#v", got, want)
	}
}

func TestRewriteDemoCharacterItemKindModes(t *testing.T) {
	payload, _ := capturedSelectedCharacterResourceList(t)

	t.Run("runtime only", func(t *testing.T) {
		rewritten, ok := (&Server{
			ReplayDemoCharacterItemTargetKey:    demoVaultCapturedWeaponItemKey,
			ReplayDemoCharacterItemSourceKind:   demoVaultCapturedWeaponItemKindRaw,
			ReplayDemoCharacterItemKindOverride: 0x8e17,
			ReplayDemoCharacterItemRewriteMode:  itemKindRewriteModeRuntimeOnly,
		}).rewriteDemoCharacterItemKind(capturedBAPFrame{id: 0x7b}, payload)
		if !ok {
			t.Fatal("runtime-only rewrite did not rewrite")
		}
		parsed, err := ParseResourceListPayload(rewritten)
		if err != nil {
			t.Fatal(err)
		}
		item := requireResourceChild(t, parsed, demoVaultItemToken, demoVaultCapturedWeaponItemKey)
		selected := requireResourceChild(t, parsed, demoVaultSelectedToken, demoVaultCapturedWeaponSelectedChildKey)
		if got := readMSBUintBitsForTest(item.Body, demoVaultItemKindValueBit, demoVaultItemKindValueWidth); got != 0x8e17 {
			t.Fatalf("runtime-only item kind = %#x, want 0x8e17", got)
		}
		if got := findResourceListItemReferenceBits(selected.Body, demoVaultCapturedWeaponItemKey, demoVaultCapturedWeaponItemKindRaw); len(got) != 1 {
			t.Fatalf("runtime-only selected reference source count = %d, want 1", len(got))
		}
	})

	t.Run("references only", func(t *testing.T) {
		rewritten, ok := (&Server{
			ReplayDemoCharacterItemTargetKey:    demoVaultCapturedWeaponItemKey,
			ReplayDemoCharacterItemSourceKind:   demoVaultCapturedWeaponItemKindRaw,
			ReplayDemoCharacterItemKindOverride: 0x8e17,
			ReplayDemoCharacterItemRewriteMode:  itemKindRewriteModeReferencesOnly,
		}).rewriteDemoCharacterItemKind(capturedBAPFrame{id: 0x7b}, payload)
		if !ok {
			t.Fatal("references-only rewrite did not rewrite")
		}
		parsed, err := ParseResourceListPayload(rewritten)
		if err != nil {
			t.Fatal(err)
		}
		item := requireResourceChild(t, parsed, demoVaultItemToken, demoVaultCapturedWeaponItemKey)
		selected := requireResourceChild(t, parsed, demoVaultSelectedToken, demoVaultCapturedWeaponSelectedChildKey)
		if got := readMSBUintBitsForTest(item.Body, demoVaultItemKindValueBit, demoVaultItemKindValueWidth); got != demoVaultCapturedWeaponItemKindRaw {
			t.Fatalf("references-only item kind = %#x, want captured source", got)
		}
		if got := findResourceListItemReferenceBits(selected.Body, demoVaultCapturedWeaponItemKey, 0x8e17); len(got) != 1 {
			t.Fatalf("references-only selected reference override count = %d, want 1", len(got))
		}
	})
}

func TestParseVaultTransferRequest(t *testing.T) {
	payload, err := hex.DecodeString("01959a8260000019d45793728e0e8000000100")
	if err != nil {
		t.Fatal(err)
	}
	request, ok := ParseVaultTransferRequest(payload)
	if !ok {
		t.Fatal("ParseVaultTransferRequest returned false")
	}
	if request.Operation != 0x9a82 || request.ItemKey != demoVaultCapturedWeaponItemKey {
		t.Fatalf("request = op %#x key %#x", request.Operation, request.ItemKey)
	}
	if got := hex.EncodeToString(request.Tail); got != "8e0e8000000100" {
		t.Fatalf("tail = %s", got)
	}
}

func capturedSelectedCharacterResourceList(t *testing.T) ([]byte, ResourceList) {
	t.Helper()

	replay, err := loadCaptureReplay(repoPath(t,
		"captures", "ps3", "traffic", "20260609-154432",
		"decrypted", "decrypted_bap.jsonl",
	))
	if err != nil {
		t.Fatal(err)
	}
	for connIndex := range replay.connections {
		for frameIndex := range replay.connections[connIndex].serverFrames {
			frame := replay.connections[connIndex].serverFrames[frameIndex]
			if frame.id != 0x7b || frame.context != 2 || frame.resource == nil {
				continue
			}
			for _, parent := range frame.resource.Parents {
				if parent.Type == demoVaultResourceParentType && parent.Key == demoVaultResourceParentKey && parent.Sequence == 0x62 && len(parent.Children) == 22 {
					payload, err := frame.wirePayload()
					if err != nil {
						t.Fatal(err)
					}
					return payload, *frame.resource
				}
			}
		}
	}
	t.Fatal("missing captured selected-character resource-list frame")
	return nil, ResourceList{}
}

func requireResourceChild(t *testing.T, list ResourceList, token uint32, key uint64) ResourceChild {
	t.Helper()

	for _, parent := range list.Parents {
		for _, child := range parent.Children {
			if child.Token == token && child.Key == key {
				return child
			}
		}
	}
	t.Fatalf("missing resource child token %#x key %#x", token, key)
	return ResourceChild{}
}

func equalInts(a []int, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func readMSBUint64BitsForTest(data []byte, startBit int) uint64 {
	return readMSBUintBitsForTest(data, startBit, 64)
}

func readMSBUintBitsForTest(data []byte, startBit int, width int) uint64 {
	var out uint64
	for i := 0; i < width; i++ {
		bitIndex := startBit + i
		bit := (data[bitIndex/8] >> (7 - bitIndex%8)) & 1
		out = (out << 1) | uint64(bit)
	}
	return out
}
