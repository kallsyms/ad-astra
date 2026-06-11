package bap

import (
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
