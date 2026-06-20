package bap

import "testing"

func TestBlackGardenQuestRuntimeBodyCandidate(t *testing.T) {
	body, err := blackGardenQuestRuntimeBody()
	if err != nil {
		t.Fatal(err)
	}
	if got, want := len(body), 155; got != want {
		t.Fatalf("runtime body len = %d, want %d", got, want)
	}
	if got := readMSBUintBits(body, blackGardenQuestRuntimeKeyBit, 64); got != blackGardenQuestRuntimeKey {
		t.Fatalf("runtime embedded key = %#x, want %#x", got, uint64(blackGardenQuestRuntimeKey))
	}
	if got := readMSBUintBits(body, blackGardenQuestCompactKindBit, 16); got != blackGardenQuestRawKind {
		t.Fatalf("runtime raw kind = %#x, want %#x", got, uint16(blackGardenQuestRawKind))
	}
	if got := readMSBUintBits(body, 0x6b*8, 16); got != blackGardenQuestTail {
		t.Fatalf("runtime tail = %#x, want %#x", got, uint16(blackGardenQuestTail))
	}
}

func TestBlackGardenQuestSelectedReferenceUsesObserved98F3Shape(t *testing.T) {
	if blackGardenQuestSlot != 283 || blackGardenQuestCount != 94 || blackGardenQuestMeta2 != 1 || blackGardenQuestMeta3 != 93 {
		t.Fatalf(
			"selected reference shape = slot %d count %d meta %d,%d; want observed 0x98f3 shape slot 283 count 94 meta 1,93",
			blackGardenQuestSlot,
			blackGardenQuestCount,
			blackGardenQuestMeta2,
			blackGardenQuestMeta3,
		)
	}
}

func TestBlackGardenQuestDiagnosticPayloadShape(t *testing.T) {
	payload, err := blackGardenQuestDiagnosticPayload(0x345)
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
	count, entries, _ := parseSelectedReferenceBodyForTest(t, selected.Body)
	if count == nil || *count != blackGardenQuestCount {
		t.Fatalf("selected count = %v, want %d", count, blackGardenQuestCount)
	}
	if len(entries) != 1 {
		t.Fatalf("selected entries = %d, want 1", len(entries))
	}
	entry := entries[0]
	if entry.Slot != blackGardenQuestSlot || entry.Kind == nil || *entry.Kind != blackGardenQuestRawKind || entry.Key == nil || *entry.Key != blackGardenQuestRuntimeKey {
		t.Fatalf("selected entry = slot %d kind %v key %v", entry.Slot, entry.Kind, entry.Key)
	}
	if entry.Meta[0] == nil || *entry.Meta[0] != blackGardenQuestMeta2 || entry.Meta[1] == nil || *entry.Meta[1] != blackGardenQuestMeta3 || entry.Meta[2] != nil {
		t.Fatalf("selected entry meta = %v", entry.Meta)
	}

	runtime := parent.Children[1]
	if runtime.Token != demoVaultItemToken || runtime.Key != blackGardenQuestRuntimeKey {
		t.Fatalf("runtime child = token %#x key %#x", runtime.Token, runtime.Key)
	}
	if got := readMSBUintBits(runtime.Body, blackGardenQuestRuntimeKeyBit, 64); got != blackGardenQuestRuntimeKey {
		t.Fatalf("runtime embedded key = %#x, want %#x", got, uint64(blackGardenQuestRuntimeKey))
	}
	if got := readMSBUintBits(runtime.Body, blackGardenQuestCompactKindBit, 16); got != blackGardenQuestRawKind {
		t.Fatalf("runtime raw kind = %#x, want %#x", got, uint16(blackGardenQuestRawKind))
	}
}

func TestBlackGardenQuestDiagnosticPushUsesNextResourceSequence(t *testing.T) {
	state := &bapConnState{}
	state.noteResourceListSequences(ResourceList{Parents: []ResourceParent{{
		Type:     demoVaultResourceParentType,
		Key:      demoVaultResourceParentKey,
		Sequence: 0x222,
	}}})

	pushes, err := blackGardenQuestDiagnosticPushes(state)
	if err != nil {
		t.Fatal(err)
	}
	if len(pushes) != 1 || pushes[0].bapID != 0x7b {
		t.Fatalf("pushes = %#v", pushes)
	}
	list, err := ParseResourceListPayload(pushes[0].payload)
	if err != nil {
		t.Fatal(err)
	}
	if got := list.Parents[0].Sequence; got != 0x223 {
		t.Fatalf("parent sequence = %#x, want 0x223", got)
	}
}

func TestParameterizedBlackGardenQuestDiagnosticMode(t *testing.T) {
	mode := blackGardenQuestDiagnosticPushMode + "?tail=0x188b&meta=1,93,0&slot=284&count=95"
	pushes, err := buildPushes(mode, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(pushes) != 1 || pushes[0].bapID != 0x7b {
		t.Fatalf("pushes = %#v", pushes)
	}

	list, err := ParseResourceListPayload(pushes[0].payload)
	if err != nil {
		t.Fatal(err)
	}
	selected := list.Parents[0].Children[0]
	count, entries, _ := parseSelectedReferenceBodyForTest(t, selected.Body)
	if count == nil || *count != 95 {
		t.Fatalf("selected count = %v, want 95", count)
	}
	if len(entries) != 1 {
		t.Fatalf("selected entries = %d, want 1", len(entries))
	}
	entry := entries[0]
	if entry.Slot != 284 {
		t.Fatalf("selected slot = %d, want 284", entry.Slot)
	}
	if entry.Meta[0] == nil || *entry.Meta[0] != 1 || entry.Meta[1] == nil || *entry.Meta[1] != 93 || entry.Meta[2] == nil || *entry.Meta[2] != 0 {
		t.Fatalf("selected meta = %v, want 1,93,0", entry.Meta)
	}

	runtime := list.Parents[0].Children[1]
	if got := readMSBUintBits(runtime.Body, 0x6b*8, 16); got != 0x188b {
		t.Fatalf("runtime tail = %#x, want 0x188b", got)
	}
}

func TestParameterizedBlackGardenQuestDiagnosticTailRun(t *testing.T) {
	mode := blackGardenQuestDiagnosticPushMode + "?tail-run=0x188f,0x1d4a,0x1d4b,0x1d4c&meta=1,93,0"
	pushes, err := buildPushes(mode, "")
	if err != nil {
		t.Fatal(err)
	}
	list, err := ParseResourceListPayload(pushes[0].payload)
	if err != nil {
		t.Fatal(err)
	}
	runtime := list.Parents[0].Children[1]
	wantRun := []uint16{0x188f, 0x1d4a, 0x1d4b, 0x1d4c}
	for i, want := range wantRun {
		offset := (blackGardenQuestTailRunOffset + i*2) * 8
		if got := readMSBUintBits(runtime.Body, offset, 16); got != uint64(want) {
			t.Fatalf("tail-run[%d] = %#x, want %#x", i, got, want)
		}
	}
	if got := readMSBUintBits(runtime.Body, (blackGardenQuestTailRunOffset+len(wantRun)*2)*8, 16); got != 0xfffb {
		t.Fatalf("tail-run terminator-adjacent default = %#x, want 0xfffb", got)
	}
}

func TestParameterizedBlackGardenQuestDiagnosticRejectsBadMeta(t *testing.T) {
	_, err := buildPushes(blackGardenQuestDiagnosticPushMode+"?meta=1,2,3,4", "")
	if err == nil {
		t.Fatal("bad meta built successfully, want error")
	}
}

func TestParameterizedBlackGardenQuestDiagnosticRejectsBadTailRun(t *testing.T) {
	_, err := buildPushes(blackGardenQuestDiagnosticPushMode+"?tail-run=0x188f,", "")
	if err == nil {
		t.Fatal("bad tail-run built successfully, want error")
	}

	_, err = buildPushes(blackGardenQuestDiagnosticPushMode+"?tail-run=1,2,3,4,5,6,7,8", "")
	if err == nil {
		t.Fatal("oversized tail-run built successfully, want error")
	}
}

func TestBlackGardenQuestDiagnosticObservedClusterMode(t *testing.T) {
	pushes, err := buildPushes(blackGardenQuestDiagnosticPushMode+"?cluster=observed", "")
	if err != nil {
		t.Fatal(err)
	}
	list, err := ParseResourceListPayload(pushes[0].payload)
	if err != nil {
		t.Fatal(err)
	}
	parent := list.Parents[0]
	if got, want := len(parent.Children), 8; got != want {
		t.Fatalf("child count = %d, want %d", got, want)
	}

	selected := parent.Children[0]
	count, entries, _ := parseSelectedReferenceBodyForTest(t, selected.Body)
	if count == nil || *count != 101 {
		t.Fatalf("selected count = %v, want 101", count)
	}
	if got, want := len(entries), 7; got != want {
		t.Fatalf("selected entries = %d, want %d", got, want)
	}
	wantKinds := map[int]uint16{
		278: 0x98ba,
		279: 0x9775,
		280: 0x98c1,
		281: 0x97c2,
		282: 0x972c,
		283: 0x98f3,
		284: 0x9887,
	}
	for _, entry := range entries {
		wantKind, ok := wantKinds[entry.Slot]
		if !ok {
			t.Fatalf("unexpected cluster slot %d", entry.Slot)
		}
		if entry.Kind == nil || *entry.Kind != wantKind {
			t.Fatalf("slot %d kind = %v, want %#x", entry.Slot, entry.Kind, wantKind)
		}
		if entry.Key == nil {
			t.Fatalf("slot %d missing key", entry.Slot)
		}
		if entry.Meta[0] == nil || *entry.Meta[0] != 1 || entry.Meta[1] == nil || entry.Meta[2] == nil {
			t.Fatalf("slot %d meta = %v", entry.Slot, entry.Meta)
		}
	}

	seenKinds := map[uint16]bool{}
	for _, child := range parent.Children[1:] {
		if child.Token != demoVaultItemToken {
			t.Fatalf("runtime child token = %#x, want %#x", child.Token, demoVaultItemToken)
		}
		kind := uint16(readMSBUintBits(child.Body, blackGardenQuestCompactKindBit, 16))
		seenKinds[kind] = true
		if embedded := readMSBUintBits(child.Body, blackGardenQuestRuntimeKeyBit, 64); embedded != child.Key {
			t.Fatalf("runtime kind %#x embedded key = %#x, want child key %#x", kind, embedded, child.Key)
		}
	}
	for _, wantKind := range wantKinds {
		if !seenKinds[wantKind] {
			t.Fatalf("runtime kind %#x missing from cluster children", wantKind)
		}
	}
}

func TestBlackGardenQuestDiagnosticClusterReplace98F3Mode(t *testing.T) {
	mode := blackGardenQuestDiagnosticPushMode + "?cluster=replace-98f3&tail=0x188b&meta=1,93,0"
	pushes, err := buildPushes(mode, "")
	if err != nil {
		t.Fatal(err)
	}
	list, err := ParseResourceListPayload(pushes[0].payload)
	if err != nil {
		t.Fatal(err)
	}
	parent := list.Parents[0]
	if got, want := len(parent.Children), 8; got != want {
		t.Fatalf("child count = %d, want %d", got, want)
	}
	selected := parent.Children[0]
	count, entries, _ := parseSelectedReferenceBodyForTest(t, selected.Body)
	if count == nil || *count != 101 {
		t.Fatalf("selected count = %v, want 101", count)
	}
	var replacement *selectedReferenceEntry
	for i := range entries {
		if entries[i].Slot == blackGardenQuestSlot {
			replacement = &entries[i]
			break
		}
	}
	if replacement == nil {
		t.Fatalf("slot %d replacement missing from entries", blackGardenQuestSlot)
	}
	if replacement.Kind == nil || *replacement.Kind != blackGardenQuestRawKind {
		t.Fatalf("replacement kind = %v, want %#x", replacement.Kind, blackGardenQuestRawKind)
	}
	if replacement.Key == nil || *replacement.Key != blackGardenQuestRuntimeKey {
		t.Fatalf("replacement key = %v, want %#x", replacement.Key, uint64(blackGardenQuestRuntimeKey))
	}
	if replacement.Meta[0] == nil || *replacement.Meta[0] != 1 || replacement.Meta[1] == nil || *replacement.Meta[1] != 93 || replacement.Meta[2] == nil || *replacement.Meta[2] != 0 {
		t.Fatalf("replacement meta = %v, want 1,93,0", replacement.Meta)
	}

	foundReplacementRuntime := false
	found9887ExactTailRun := false
	for _, child := range parent.Children[1:] {
		kind := uint16(readMSBUintBits(child.Body, blackGardenQuestCompactKindBit, 16))
		tail := uint16(readMSBUintBits(child.Body, 0x6b*8, 16))
		switch kind {
		case blackGardenQuestRawKind:
			foundReplacementRuntime = true
			if child.Key != blackGardenQuestRuntimeKey || tail != 0x188b {
				t.Fatalf("replacement runtime key/tail = %#x/%#x, want %#x/0x188b", child.Key, tail, uint64(blackGardenQuestRuntimeKey))
			}
		case 0x9887:
			if tail == 0x1974 {
				found9887ExactTailRun = true
			}
		case 0x98f3:
			t.Fatal("observed 0x98f3 runtime should be replaced by Black Garden candidate")
		}
	}
	if !foundReplacementRuntime {
		t.Fatal("replacement runtime child missing")
	}
	if !found9887ExactTailRun {
		t.Fatal("captured 0x9887 exact runtime child missing")
	}
}

func TestBlackGardenQuestDiagnosticClusterReplace98F3TailRun(t *testing.T) {
	mode := blackGardenQuestDiagnosticPushMode + "?cluster=replace-98f3&tail-run=0x188f,0x1d4a,0x1d4b,0x1d4c&meta=1,93,0"
	pushes, err := buildPushes(mode, "")
	if err != nil {
		t.Fatal(err)
	}
	list, err := ParseResourceListPayload(pushes[0].payload)
	if err != nil {
		t.Fatal(err)
	}
	parent := list.Parents[0]
	foundReplacementRuntime := false
	for _, child := range parent.Children[1:] {
		kind := uint16(readMSBUintBits(child.Body, blackGardenQuestCompactKindBit, 16))
		if kind != blackGardenQuestRawKind {
			continue
		}
		foundReplacementRuntime = true
		wantRun := []uint16{0x188f, 0x1d4a, 0x1d4b, 0x1d4c}
		for i, want := range wantRun {
			offset := (blackGardenQuestTailRunOffset + i*2) * 8
			if got := readMSBUintBits(child.Body, offset, 16); got != uint64(want) {
				t.Fatalf("replacement tail-run[%d] = %#x, want %#x", i, got, want)
			}
		}
	}
	if !foundReplacementRuntime {
		t.Fatal("replacement runtime child missing")
	}
}

func TestBlackGardenQuestDiagnosticClusterAppendMode(t *testing.T) {
	mode := blackGardenQuestDiagnosticPushMode + "?cluster=append&slot=285&meta=1,100,0"
	pushes, err := buildPushes(mode, "")
	if err != nil {
		t.Fatal(err)
	}
	list, err := ParseResourceListPayload(pushes[0].payload)
	if err != nil {
		t.Fatal(err)
	}
	parent := list.Parents[0]
	if got, want := len(parent.Children), 9; got != want {
		t.Fatalf("child count = %d, want %d", got, want)
	}
	selected := parent.Children[0]
	count, entries, _ := parseSelectedReferenceBodyForTest(t, selected.Body)
	if count == nil || *count != 101 {
		t.Fatalf("selected count = %v, want 101", count)
	}
	if got, want := len(entries), 8; got != want {
		t.Fatalf("selected entries = %d, want %d", got, want)
	}
	var appended *selectedReferenceEntry
	foundOriginal98F3 := false
	for i := range entries {
		if entries[i].Slot == 283 && entries[i].Kind != nil && *entries[i].Kind == 0x98f3 {
			foundOriginal98F3 = true
		}
		if entries[i].Slot == 285 {
			appended = &entries[i]
		}
	}
	if !foundOriginal98F3 {
		t.Fatal("captured slot 283 0x98f3 entry missing")
	}
	if appended == nil {
		t.Fatal("appended slot 285 entry missing")
	}
	if appended.Kind == nil || *appended.Kind != blackGardenQuestRawKind {
		t.Fatalf("appended kind = %v, want %#x", appended.Kind, blackGardenQuestRawKind)
	}
	if appended.Key == nil || *appended.Key != blackGardenQuestRuntimeKey {
		t.Fatalf("appended key = %v, want %#x", appended.Key, uint64(blackGardenQuestRuntimeKey))
	}
	if appended.Meta[0] == nil || *appended.Meta[0] != 1 || appended.Meta[1] == nil || *appended.Meta[1] != 100 || appended.Meta[2] == nil || *appended.Meta[2] != 0 {
		t.Fatalf("appended meta = %v, want 1,100,0", appended.Meta)
	}

	foundAppendedRuntime := false
	foundOriginal98F3Runtime := false
	for _, child := range parent.Children[1:] {
		kind := uint16(readMSBUintBits(child.Body, blackGardenQuestCompactKindBit, 16))
		switch kind {
		case blackGardenQuestRawKind:
			foundAppendedRuntime = true
			if child.Key != blackGardenQuestRuntimeKey {
				t.Fatalf("appended runtime key = %#x, want %#x", child.Key, uint64(blackGardenQuestRuntimeKey))
			}
		case 0x98f3:
			foundOriginal98F3Runtime = true
		}
	}
	if !foundAppendedRuntime {
		t.Fatal("appended runtime child missing")
	}
	if !foundOriginal98F3Runtime {
		t.Fatal("captured 0x98f3 runtime child missing")
	}
}

func TestBlackGardenQuestDiagnosticRejectsBadCluster(t *testing.T) {
	_, err := buildPushes(blackGardenQuestDiagnosticPushMode+"?cluster=nope", "")
	if err == nil {
		t.Fatal("bad cluster built successfully, want error")
	}
}

func TestKnownPushModesIncludesBlackGardenDiagnostic(t *testing.T) {
	found := false
	for _, mode := range KnownPushModes() {
		if mode == blackGardenQuestDiagnosticPushMode {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("%q missing from KnownPushModes", blackGardenQuestDiagnosticPushMode)
	}
}

func parseSelectedReferenceBodyForTest(t *testing.T, body []byte) (*uint32, []selectedReferenceEntry, int) {
	t.Helper()

	reader := selectedReferenceTestBitReader{data: body}
	for i := 0; i < 3; i++ {
		if reader.readBit(t) != 0 {
			t.Fatalf("field %d before root.0.3 is present", i)
		}
	}
	if reader.readBit(t) == 0 {
		return nil, nil, reader.nbit
	}

	var count *uint32
	if reader.readBit(t) != 0 {
		value := uint32(reader.readUint(t, 32) - selectedReferenceCountBias)
		count = &value
	}
	if reader.readBit(t) == 0 {
		return count, nil, reader.nbit
	}

	var entries []selectedReferenceEntry
	for slot := 0; slot < selectedReferenceArraySlotCount; slot++ {
		startBit := reader.nbit
		entry := selectedReferenceEntry{Slot: slot}
		if reader.readBit(t) != 0 {
			value := uint16(reader.readUint(t, 16))
			entry.Kind = &value
		}
		if reader.readBit(t) != 0 {
			value := reader.readUint(t, 64)
			entry.Key = &value
		}
		for i := 0; i < 3; i++ {
			if reader.readBit(t) == 0 {
				continue
			}
			value := int32(reader.readUint(t, 32) - selectedReferenceCountBias)
			entry.Meta[i] = &value
		}
		if entry.Kind != nil || entry.Key != nil || entry.Meta[0] != nil || entry.Meta[1] != nil || entry.Meta[2] != nil {
			_ = startBit
			entries = append(entries, entry)
		}
	}
	return count, entries, reader.nbit
}

type selectedReferenceTestBitReader struct {
	data []byte
	nbit int
}

func (r *selectedReferenceTestBitReader) readBit(t *testing.T) uint64 {
	t.Helper()
	if r.nbit >= len(r.data)*8 {
		t.Fatalf("bitstream exhausted at bit %#x", r.nbit)
	}
	value := uint64((r.data[r.nbit/8] >> (7 - r.nbit%8)) & 1)
	r.nbit++
	return value
}

func (r *selectedReferenceTestBitReader) readUint(t *testing.T, width int) uint64 {
	t.Helper()
	var out uint64
	for i := 0; i < width; i++ {
		out = (out << 1) | r.readBit(t)
	}
	return out
}
