package bap

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"testing"
)

func TestParseResourceMutations(t *testing.T) {
	t.Parallel()

	mutations, err := parseResourceMutations(
		"fixture=foo,token=0xeb4b8439,key=0x200000000ef35ec8,op=byte-or,offset=0x10,len=0x4,value=0xff;" +
			"fixture=*,op=bit-set,bit=7,width=1;" +
			"fixture=bar,op=body-from-fixture,source_fixture=source,source_token=0xb5df2907,source_key=0x4000000007bad13f;" +
			"fixture=baz,op=range-from-fixture,offset=0x20,len=0x10,source_fixture=source,source_offset=0x30;" +
			"fixture=qux,op=eb4b-progress-unlock-all,mode=earth-clone,slots=0x20,count=0x800000ff;" +
			"fixture=route,token=0xeb4b8439,key=0x200000000ef35ec8,op=eb4b-progress-triplet-max,offset=0x2700,len=0x300,value=0x0000ffff;" +
			"fixture=acct,token=0xb5df2907,key=0x4000000007bad13f,op=b5df-account-route-block;" +
			"fixture=acct,token=0xb5df2907,key=0x4000000007bad13f,op=b5df-account-route-counter,value=0x01700000;" +
			"fixture=sel,token=0xb5df2907,key=0x4000000007bad13f,op=b5df-selected-route-block;" +
			"fixture=sel,token=0xb5df2907,key=0x4000000007bad13f,op=b5df-selected-route-counter,value=0x01700000;" +
			"fixture=table,token=0xeb4b8439,key=0x200000000ef35ec8,op=u32-or,offset=0x3c00,len=0x10,value=0x00008000;" +
			"fixture=moon,token=0xeb4b8439,key=0x200000000ef35ec8,op=eb4b-progress-moon-clone-groups;" +
			"fixture=list,op=list-from-fixture,source_fixture=moon-unlock-transition-0x0068-director-resource;" +
			"fixture=merge,token=0x0eb6ac38,op=merge-children-from-fixture,source_fixture=moon-unlocked-selected-character-inventory,source_keys=0x60000019d5aa9d50+0x60000019d5aa9dd2;" +
			"fixture=remove,token=0x0eb6ac38,op=remove-children,keys=0x60000019d4579597|0x60000019d45798ec;" +
			"fixture=synthetic,op=add-runtime-items-from-fixture,source_fixture=moon-unlocked-selected-character-inventory,source_key=0x60000019d5b18597,key_base=0x60000019d6000000,values=0x98c0+0x98c1;" +
			"fixture=highlist,token=0xeb4b8439,key=0x200000000ef35ec8,op=eb4b-high-list-fill,source_offset=0xc764,offset=0xcaed,len=0xb5,key_base=0x60000019d6000000,values=0x98c2+0x98c3",
	)
	if err != nil {
		t.Fatalf("parseResourceMutations: %v", err)
	}
	if len(mutations) != 17 {
		t.Fatalf("len(mutations) = %d, want 17", len(mutations))
	}
	first := mutations[0]
	if first.fixture != "foo" || first.token == nil || *first.token != BAP7BTokenSelectedActivity ||
		first.key == nil || *first.key != 0x200000000ef35ec8 ||
		first.op != "byte-or" || first.offset != 0x10 || first.length != 4 || first.value != 0xff {
		t.Fatalf("first mutation parsed incorrectly: %#v", first)
	}
	second := mutations[1]
	if second.fixture != "*" || second.op != "bit-set" || second.offset != 7 || second.length != 1 {
		t.Fatalf("second mutation parsed incorrectly: %#v", second)
	}
	third := mutations[2]
	if third.fixture != "bar" || third.op != "body-from-fixture" || third.sourceFixture != "source" ||
		third.sourceToken == nil || *third.sourceToken != BAP7BTokenAccountContainer ||
		third.sourceKey == nil || *third.sourceKey != 0x4000000007bad13f {
		t.Fatalf("third mutation parsed incorrectly: %#v", third)
	}
	fourth := mutations[3]
	if fourth.fixture != "baz" || fourth.op != "range-from-fixture" || fourth.offset != 0x20 || fourth.length != 0x10 ||
		fourth.sourceFixture != "source" || fourth.sourceOffset == nil || *fourth.sourceOffset != 0x30 {
		t.Fatalf("fourth mutation parsed incorrectly: %#v", fourth)
	}
	fifth := mutations[4]
	if fifth.fixture != "qux" || fifth.op != "eb4b-progress-unlock-all" || fifth.mode != "earth-clone" ||
		fifth.length != 0x20 || !fifth.lengthSet || fifth.countRaw == nil || *fifth.countRaw != 0x800000ff {
		t.Fatalf("fifth mutation parsed incorrectly: %#v", fifth)
	}
	sixth := mutations[5]
	if sixth.fixture != "route" || sixth.op != "eb4b-progress-triplet-max" ||
		sixth.token == nil || *sixth.token != BAP7BTokenSelectedActivity ||
		sixth.key == nil || *sixth.key != 0x200000000ef35ec8 ||
		sixth.offset != 0x2700 || sixth.length != 0x300 || !sixth.lengthSet ||
		!sixth.valueSet || sixth.value != 0x0000ffff {
		t.Fatalf("sixth mutation parsed incorrectly: %#v", sixth)
	}
	seventh := mutations[6]
	if seventh.fixture != "acct" || seventh.op != "b5df-account-route-block" ||
		seventh.token == nil || *seventh.token != BAP7BTokenAccountContainer ||
		seventh.key == nil || *seventh.key != defaultAccountParentKey {
		t.Fatalf("seventh mutation parsed incorrectly: %#v", seventh)
	}
	eighth := mutations[7]
	if eighth.fixture != "acct" || eighth.op != "b5df-account-route-counter" ||
		eighth.token == nil || *eighth.token != BAP7BTokenAccountContainer ||
		eighth.key == nil || *eighth.key != defaultAccountParentKey ||
		!eighth.valueSet || eighth.value != 0x01700000 {
		t.Fatalf("eighth mutation parsed incorrectly: %#v", eighth)
	}
	ninth := mutations[8]
	if ninth.fixture != "sel" || ninth.op != "b5df-selected-route-block" ||
		ninth.token == nil || *ninth.token != BAP7BTokenAccountContainer ||
		ninth.key == nil || *ninth.key != defaultAccountParentKey {
		t.Fatalf("ninth mutation parsed incorrectly: %#v", ninth)
	}
	tenth := mutations[9]
	if tenth.fixture != "sel" || tenth.op != "b5df-selected-route-counter" ||
		tenth.token == nil || *tenth.token != BAP7BTokenAccountContainer ||
		tenth.key == nil || *tenth.key != defaultAccountParentKey ||
		!tenth.valueSet || tenth.value != 0x01700000 {
		t.Fatalf("tenth mutation parsed incorrectly: %#v", tenth)
	}
	eleventh := mutations[10]
	if eleventh.fixture != "table" || eleventh.op != "u32-or" ||
		eleventh.token == nil || *eleventh.token != BAP7BTokenSelectedActivity ||
		eleventh.key == nil || *eleventh.key != 0x200000000ef35ec8 ||
		eleventh.offset != 0x3c00 || eleventh.length != 0x10 ||
		!eleventh.valueSet || eleventh.value != 0x00008000 {
		t.Fatalf("eleventh mutation parsed incorrectly: %#v", eleventh)
	}
	twelfth := mutations[11]
	if twelfth.fixture != "moon" || twelfth.op != "eb4b-progress-moon-clone-groups" ||
		twelfth.token == nil || *twelfth.token != BAP7BTokenSelectedActivity ||
		twelfth.key == nil || *twelfth.key != 0x200000000ef35ec8 {
		t.Fatalf("twelfth mutation parsed incorrectly: %#v", twelfth)
	}
	thirteenth := mutations[12]
	if thirteenth.fixture != "list" || thirteenth.op != "list-from-fixture" ||
		thirteenth.sourceFixture != ResourceFixtureMoonUnlockTransition0068Director {
		t.Fatalf("thirteenth mutation parsed incorrectly: %#v", thirteenth)
	}
	fourteenth := mutations[13]
	if fourteenth.fixture != "merge" || fourteenth.op != "merge-children-from-fixture" ||
		fourteenth.token == nil || *fourteenth.token != BAP7BTokenRuntimeItem ||
		fourteenth.sourceFixture != ResourceFixtureMoonUnlockedSelectedInventory ||
		len(fourteenth.sourceKeys) != 2 ||
		fourteenth.sourceKeys[0] != 0x60000019d5aa9d50 ||
		fourteenth.sourceKeys[1] != 0x60000019d5aa9dd2 {
		t.Fatalf("fourteenth mutation parsed incorrectly: %#v", fourteenth)
	}
	fifteenth := mutations[14]
	if fifteenth.fixture != "remove" || fifteenth.op != "remove-children" ||
		fifteenth.token == nil || *fifteenth.token != BAP7BTokenRuntimeItem ||
		len(fifteenth.keys) != 2 ||
		fifteenth.keys[0] != 0x60000019d4579597 ||
		fifteenth.keys[1] != 0x60000019d45798ec {
		t.Fatalf("fifteenth mutation parsed incorrectly: %#v", fifteenth)
	}
	sixteenth := mutations[15]
	if sixteenth.fixture != "synthetic" || sixteenth.op != "add-runtime-items-from-fixture" ||
		sixteenth.sourceFixture != ResourceFixtureMoonUnlockedSelectedInventory ||
		sixteenth.sourceKey == nil || *sixteenth.sourceKey != 0x60000019d5b18597 ||
		sixteenth.keyBase == nil || *sixteenth.keyBase != 0x60000019d6000000 ||
		len(sixteenth.values) != 2 ||
		sixteenth.values[0] != 0x98c0 ||
		sixteenth.values[1] != 0x98c1 {
		t.Fatalf("sixteenth mutation parsed incorrectly: %#v", sixteenth)
	}
	seventeenth := mutations[16]
	if seventeenth.fixture != "highlist" || seventeenth.op != "eb4b-high-list-fill" ||
		seventeenth.token == nil || *seventeenth.token != BAP7BTokenSelectedActivity ||
		seventeenth.key == nil || *seventeenth.key != 0x200000000ef35ec8 ||
		seventeenth.sourceOffset == nil || *seventeenth.sourceOffset != 0xc764 ||
		seventeenth.offset != 0xcaed || seventeenth.length != 0xb5 ||
		seventeenth.keyBase == nil || *seventeenth.keyBase != 0x60000019d6000000 ||
		len(seventeenth.values) != 2 ||
		seventeenth.values[0] != 0x98c2 ||
		seventeenth.values[1] != 0x98c3 {
		t.Fatalf("seventeenth mutation parsed incorrectly: %#v", seventeenth)
	}
}

func TestApplyResourceMutationByteAndBitOps(t *testing.T) {
	t.Parallel()

	body := []byte{0x00, 0x00, 0x00}
	if err := applyResourceMutation(body, resourceMutation{op: "byte-or", offset: 1, length: 2, value: 0x0f}); err != nil {
		t.Fatalf("byte-or: %v", err)
	}
	if got, want := body, []byte{0x00, 0x0f, 0x0f}; string(got) != string(want) {
		t.Fatalf("after byte-or got % x, want % x", got, want)
	}
	if err := applyResourceMutation(body, resourceMutation{op: "bit-set", offset: 0, length: 1}); err != nil {
		t.Fatalf("bit-set: %v", err)
	}
	if err := applyResourceMutation(body, resourceMutation{op: "bit-xor", offset: 11, length: 1}); err != nil {
		t.Fatalf("bit-xor: %v", err)
	}
	if got, want := body, []byte{0x80, 0x1f, 0x0f}; string(got) != string(want) {
		t.Fatalf("after bit ops got % x, want % x", got, want)
	}
	if err := applyResourceMutation(body, resourceMutation{op: "bit-write", offset: 16, length: 8, value: 0xa5}); err != nil {
		t.Fatalf("bit-write: %v", err)
	}
	if got, want := body, []byte{0x80, 0x1f, 0xa5}; string(got) != string(want) {
		t.Fatalf("after bit-write got % x, want % x", got, want)
	}
}

func TestApplyResourceMutationUint32Ops(t *testing.T) {
	t.Parallel()

	body := []byte{
		0x00, 0x00, 0x40, 0x00,
		0x00, 0x00, 0x00, 0x01,
	}
	if err := applyResourceMutation(body, resourceMutation{op: "u32-or", offset: 0, length: 8, value: 0x00008000}); err != nil {
		t.Fatalf("u32-or: %v", err)
	}
	if got, want := body, []byte{
		0x00, 0x00, 0xc0, 0x00,
		0x00, 0x00, 0x80, 0x01,
	}; string(got) != string(want) {
		t.Fatalf("after u32-or got % x, want % x", got, want)
	}
	if err := applyResourceMutation(body, resourceMutation{op: "u32-xor", offset: 4, length: 4, value: 0x00008000}); err != nil {
		t.Fatalf("u32-xor: %v", err)
	}
	if got, want := body, []byte{
		0x00, 0x00, 0xc0, 0x00,
		0x00, 0x00, 0x00, 0x01,
	}; string(got) != string(want) {
		t.Fatalf("after u32-xor got % x, want % x", got, want)
	}
	if err := applyResourceMutation(body, resourceMutation{op: "u32-set", offset: 0, length: 4, value: 0x12345678}); err != nil {
		t.Fatalf("u32-set: %v", err)
	}
	if got, want := binary.BigEndian.Uint32(body[:4]), uint32(0x12345678); got != want {
		t.Fatalf("after u32-set got 0x%x, want 0x%x", got, want)
	}
}

func TestApplyResourceRangeFromFixture(t *testing.T) {
	t.Parallel()

	body := []byte{0x00, 0x00, 0x00, 0x00}
	source := []byte{0x10, 0x11, 0x12, 0x13}
	if err := applyResourceRangeFromFixture(body, source, resourceMutation{op: "range-from-fixture", offset: 1, length: 2, sourceOffset: intPtr(2)}); err != nil {
		t.Fatalf("range-from-fixture: %v", err)
	}
	if got, want := body, []byte{0x00, 0x12, 0x13, 0x00}; string(got) != string(want) {
		t.Fatalf("after range copy got % x, want % x", got, want)
	}
}

func TestApplyResourceMergeChildrenFromFixture(t *testing.T) {
	list := ResourceList{Parents: []ResourceParent{{
		Type:     4,
		Key:      0x4000000007bad13f,
		Sequence: 0x37,
		Flags:    1,
		Children: []ResourceChild{
			{Token: BAP7BTokenRuntimeItem, Key: 0x100, Body: []byte{0x01}},
			{Token: BAP7BTokenSelectedActivity, Key: 0x200, Body: []byte{0x02}},
		},
	}}}
	source := ResourceList{Parents: []ResourceParent{{
		Type:     4,
		Key:      0x4000000007bad13f,
		Sequence: 0x1af,
		Flags:    1,
		Children: []ResourceChild{
			{Token: BAP7BTokenRuntimeItem, Key: 0x100, Body: []byte{0xaa}},
			{Token: BAP7BTokenRuntimeItem, Key: 0x101, Body: []byte{0xbb}},
			{Token: BAP7BTokenRuntimeItem, Key: 0x102, Body: []byte{0xcc}},
		},
	}}}
	mutation := resourceMutation{
		token:      uint32Ptr(BAP7BTokenRuntimeItem),
		op:         "merge-children-from-fixture",
		sourceKeys: []uint64{0x100, 0x102},
	}
	added, replaced, err := applyResourceMergeChildrenFromFixture(&list, source, mutation)
	if err != nil {
		t.Fatalf("applyResourceMergeChildrenFromFixture: %v", err)
	}
	if added != 1 || replaced != 1 {
		t.Fatalf("added/replaced = %d/%d, want 1/1", added, replaced)
	}
	parent := list.Parents[0]
	if parent.Sequence != 0x37 {
		t.Fatalf("sequence = %#x, want original sequence", parent.Sequence)
	}
	if len(parent.Children) != 3 {
		t.Fatalf("children = %d, want 3", len(parent.Children))
	}
	if got, want := parent.Children[0].Body, []byte{0xaa}; !bytes.Equal(got, want) {
		t.Fatalf("replaced body got % x, want % x", got, want)
	}
	if got := parent.Children[2]; got.Token != BAP7BTokenRuntimeItem || got.Key != 0x102 || !bytes.Equal(got.Body, []byte{0xcc}) {
		t.Fatalf("appended child = %#v", got)
	}
}

func TestApplyResourceAddRuntimeItemsFromFixture(t *testing.T) {
	list := ResourceList{Parents: []ResourceParent{{
		Type:     4,
		Key:      0x4000000007bad13f,
		Sequence: 0x37,
		Flags:    1,
	}}}
	keyBase := uint64(0x60000019d6000000)
	sourceKey := uint64(0x60000019d5b18597)
	added, replaced, err := applyResourceAddRuntimeItemsFromFixture(&list, resourceMutation{
		op:            "add-runtime-items-from-fixture",
		sourceFixture: ResourceFixtureMoonUnlockedSelectedInventory,
		sourceKey:     &sourceKey,
		keyBase:       &keyBase,
		values:        []uint64{0x98c0, 0x98c1},
	})
	if err != nil {
		t.Fatalf("applyResourceAddRuntimeItemsFromFixture: %v", err)
	}
	if added != 2 || replaced != 0 {
		t.Fatalf("added/replaced = %d/%d, want 2/0", added, replaced)
	}
	if len(list.Parents) != 1 || len(list.Parents[0].Children) != 2 {
		t.Fatalf("children = %d, want 2", len(list.Parents[0].Children))
	}
	for _, rawKind := range []uint64{0x98c0, 0x98c1} {
		runtimeKey := keyBase + rawKind
		index := findResourceChildIndex(list.Parents[0].Children, BAP7BTokenRuntimeItem, runtimeKey)
		if index < 0 {
			t.Fatalf("generated runtime item key 0x%016x not found", runtimeKey)
		}
		body := list.Parents[0].Children[index].Body
		if got := readMSBUintBits(body, 1, 64); got != runtimeKey {
			t.Fatalf("runtime key bits = 0x%016x, want 0x%016x", got, runtimeKey)
		}
		if got := readMSBUintBits(body, itemKindBitOffset, itemKindBitWidth); got != rawKind {
			t.Fatalf("item kind bits = 0x%04x, want 0x%04x", got, rawKind)
		}
	}
}

func TestApplyEB4BHighListFillMutation(t *testing.T) {
	body := loadSelectedActivityBodyFromFixtureForTest(t, ResourceFixtureMoonUnlockedSelectedInventory)
	keyBase := uint64(0x60000019d6000000)
	sourceOffset := 0xc764
	targetOffset := 0xcaed
	mutated := append([]byte(nil), body...)
	count, err := applyEB4BHighListFillMutation(mutated, resourceMutation{
		op:           "eb4b-high-list-fill",
		offset:       targetOffset,
		length:       0xb5,
		sourceOffset: &sourceOffset,
		keyBase:      &keyBase,
		values:       []uint64{0x98c2, 0x98c3},
	})
	if err != nil {
		t.Fatalf("applyEB4BHighListFillMutation: %v", err)
	}
	if count != 2 {
		t.Fatalf("count = %d, want 2", count)
	}
	for i, rawKind := range []uint64{0x98c2, 0x98c3} {
		slotOffset := targetOffset + i*0xb5
		if got := readMSBUintBits(mutated, slotOffset, itemKindBitWidth); got != rawKind {
			t.Fatalf("slot %d raw kind = 0x%04x, want 0x%04x", i, got, rawKind)
		}
		if got, want := readMSBUintBits(mutated, slotOffset+itemReferenceKindBeforeKey, 64), keyBase+rawKind; got != want {
			t.Fatalf("slot %d key = 0x%016x, want 0x%016x", i, got, want)
		}
	}
	if got := readMSBUintBits(body, targetOffset, itemKindBitWidth); got == 0x98c2 {
		t.Fatalf("source fixture body was modified")
	}
}

func TestApplyResourceRemoveChildren(t *testing.T) {
	list := ResourceList{Parents: []ResourceParent{{
		Type:  4,
		Key:   1,
		Flags: 1,
		Children: []ResourceChild{
			{Token: BAP7BTokenRuntimeItem, Key: 0x100, Body: []byte{0x01}},
			{Token: BAP7BTokenRuntimeItem, Key: 0x101, Body: []byte{0x02}},
			{Token: BAP7BTokenSelectedActivity, Key: 0x101, Body: []byte{0x03}},
		},
	}}}
	removed, err := applyResourceRemoveChildren(&list, resourceMutation{
		token: uint32Ptr(BAP7BTokenRuntimeItem),
		keys:  []uint64{0x101},
	})
	if err != nil {
		t.Fatalf("applyResourceRemoveChildren: %v", err)
	}
	if removed != 1 {
		t.Fatalf("removed = %d, want 1", removed)
	}
	if len(list.Parents[0].Children) != 2 {
		t.Fatalf("children = %d, want 2", len(list.Parents[0].Children))
	}
	if got := list.Parents[0].Children[1]; got.Token != BAP7BTokenSelectedActivity || got.Key != 0x101 {
		t.Fatalf("unexpected child retained/removed: %#v", got)
	}
}

func TestApplyConfiguredResourceMutations(t *testing.T) {
	t.Setenv(resourceMutationEnv, "fixture=target,token=0xeb4b8439,key=0x22,op=byte-set,offset=0,len=1,value=0xaa")

	list := ResourceList{Parents: []ResourceParent{{
		Type:     4,
		Key:      1,
		Sequence: 2,
		Flags:    1,
		Children: []ResourceChild{
			{Token: BAP7BTokenSelectedActivity, Key: 0x22, Body: []byte{0x00, 0x00}},
			{Token: BAP7BTokenAccountContainer, Key: 0x22, Body: []byte{0x00, 0x00}},
		},
	}}}
	if err := applyConfiguredResourceMutations("target", &list); err != nil {
		t.Fatalf("applyConfiguredResourceMutations: %v", err)
	}
	if got, want := list.Parents[0].Children[0].Body, []byte{0xaa, 0x00}; string(got) != string(want) {
		t.Fatalf("selected child got % x, want % x", got, want)
	}
	if got, want := list.Parents[0].Children[1].Body, []byte{0x00, 0x00}; string(got) != string(want) {
		t.Fatalf("account child got % x, want % x", got, want)
	}
}

func TestApplyConfiguredResourceMutationBodyFromFixture(t *testing.T) {
	t.Setenv(resourceMutationEnv, "fixture=tower-solo-gold-bootstrap-resource,token=0xb5df2907,key=0x4000000007bad13f,op=body-from-fixture,source_fixture=may29-level2-bootstrap-resource")

	list := ResourceList{Parents: []ResourceParent{{
		Type:     4,
		Key:      1,
		Sequence: 2,
		Flags:    1,
		Children: []ResourceChild{
			{Token: BAP7BTokenAccountContainer, Key: 0x4000000007bad13f, Body: []byte{0x00, 0x00}},
		},
	}}}
	if err := applyConfiguredResourceMutations(BootstrapResourceFixtureName, &list); err != nil {
		t.Fatalf("applyConfiguredResourceMutations: %v", err)
	}
	source, ok, err := LoadNamedResourceFixture(ResourceFixtureMay29Level2Bootstrap)
	if err != nil {
		t.Fatalf("LoadNamedResourceFixture: %v", err)
	}
	if !ok {
		t.Fatal("May 29 source fixture unavailable")
	}
	var want []byte
	for _, parent := range source.List.Parents {
		for _, child := range parent.Children {
			if child.Token == BAP7BTokenAccountContainer && child.Key == 0x4000000007bad13f {
				want = child.Body
			}
		}
	}
	if len(want) == 0 {
		t.Fatal("source fixture missing account child")
	}
	if got := list.Parents[0].Children[0].Body; string(got) != string(want) {
		t.Fatalf("overlay len=%d, want %d", len(got), len(want))
	}
}

func TestApplyConfiguredResourceMutationRangeFromFixture(t *testing.T) {
	t.Setenv(resourceMutationEnv, "fixture=tower-solo-gold-character-select-inventory,token=0xeb4b8439,key=0x200000000ef35ec8,op=range-from-fixture,offset=0x2c,len=4,source_fixture=may29-level2-selected-character-inventory")

	list := ResourceList{Parents: []ResourceParent{{
		Type:     4,
		Key:      1,
		Sequence: 2,
		Flags:    1,
		Children: []ResourceChild{
			{Token: BAP7BTokenSelectedActivity, Key: 0x200000000ef35ec8, Body: []byte{
				0x00, 0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07,
				0x08, 0x09, 0x0a, 0x0b, 0x0c, 0x0d, 0x0e, 0x0f,
				0x10, 0x11, 0x12, 0x13, 0x14, 0x15, 0x16, 0x17,
				0x18, 0x19, 0x1a, 0x1b, 0x1c, 0x1d, 0x1e, 0x1f,
				0x20, 0x21, 0x22, 0x23, 0x24, 0x25, 0x26, 0x27,
				0x28, 0x29, 0x2a, 0x2b, 0xaa, 0xaa, 0xaa, 0xaa,
			}},
		},
	}}}
	if err := applyConfiguredResourceMutations(DefaultCharacterInventoryFixtureName, &list); err != nil {
		t.Fatalf("applyConfiguredResourceMutations: %v", err)
	}
	source, ok, err := LoadNamedResourceFixture(ResourceFixtureMay29Level2SelectedInventory)
	if err != nil {
		t.Fatalf("LoadNamedResourceFixture: %v", err)
	}
	if !ok {
		t.Fatal("May 29 source fixture unavailable")
	}
	var want []byte
	for _, parent := range source.List.Parents {
		for _, child := range parent.Children {
			if child.Token == BAP7BTokenSelectedActivity && child.Key == 0x200000000ef35ec8 {
				want = child.Body[0x2c:0x30]
			}
		}
	}
	if len(want) != 4 {
		t.Fatal("source fixture missing selected-character child range")
	}
	if got := list.Parents[0].Children[0].Body[0x2c:0x30]; string(got) != string(want) {
		t.Fatalf("range got % x, want % x", got, want)
	}
	if got, want := list.Parents[0].Children[0].Body[0x28:0x2c], []byte{0x28, 0x29, 0x2a, 0x2b}; string(got) != string(want) {
		t.Fatalf("prefix changed got % x, want % x", got, want)
	}
}

func TestApplyConfiguredResourceMutationListFromFixture(t *testing.T) {
	t.Setenv(resourceMutationEnv, "fixture=tower-solo-gold-generated-0x0068-director-resource,op=list-from-fixture,source_fixture=moon-unlock-transition-0x0068-director-resource")

	list := ResourceList{Parents: []ResourceParent{{
		Type:     4,
		Key:      defaultAccountParentKey,
		Sequence: 0x99,
		Flags:    0,
		Children: []ResourceChild{
			{Token: BAP7BTokenSelectedActivity, Key: 0x200000000ef35ec8, Body: []byte{0x00}},
		},
	}}}
	if err := applyConfiguredResourceMutations(ResourceFixtureTowerSolo0068Director, &list); err != nil {
		t.Fatalf("applyConfiguredResourceMutations: %v", err)
	}
	if got, want := len(list.Parents), 1; got != want {
		t.Fatalf("parents got %d, want %d", got, want)
	}
	parent := list.Parents[0]
	if parent.Type != 4 || parent.Key != defaultAccountParentKey || parent.Sequence != 0x99 {
		t.Fatalf("parent after list replacement = type %d key 0x%x seq 0x%x", parent.Type, parent.Key, parent.Sequence)
	}
	if got, want := len(parent.Children), 2; got != want {
		t.Fatalf("children got %d, want %d", got, want)
	}
	if parent.Children[0].Token != BAP7BTokenAccountContainer || parent.Children[1].Token != BAP7BTokenSelectedActivity {
		t.Fatalf("children after list replacement = %#v", parent.Children)
	}
}

func TestApplyEB4BProgressUnlockMutationRebuildsSelectedCharacterProgressTable(t *testing.T) {
	body := loadDefaultSelectedActivityBodyForTest(t)
	originalEntries, originalEndBit, err := parseEB4BProgressEntries(body)
	if err != nil {
		t.Fatalf("parse original progress entries: %v", err)
	}
	if !originalEntries[0].hasAnyField() {
		t.Fatal("gold fixture progress slot 0 is empty")
	}
	countRaw := uint32(0x800000ff)
	mutated, err := applyEB4BProgressUnlockMutation(body, resourceMutation{
		op:        "eb4b-progress-unlock-all",
		mode:      "earth-clone",
		length:    32,
		lengthSet: true,
		countRaw:  &countRaw,
	})
	if err != nil {
		t.Fatalf("applyEB4BProgressUnlockMutation: %v", err)
	}
	if len(mutated) <= len(body) {
		t.Fatalf("mutated body len = %d, want greater than original %d", len(mutated), len(body))
	}
	if got := readMSBUintBits(mutated, eb4bProgressCountRawBit, 32); got != uint64(countRaw) {
		t.Fatalf("progress count raw = 0x%x, want 0x%x", got, countRaw)
	}

	mutatedEntries, mutatedEndBit, err := parseEB4BProgressEntries(mutated)
	if err != nil {
		t.Fatalf("parse mutated progress entries: %v", err)
	}
	for i := 0; i < 32; i++ {
		if mutatedEntries[i] != originalEntries[0] {
			t.Fatalf("mutated slot %d = %#v, want slot 0 %#v", i, mutatedEntries[i], originalEntries[0])
		}
	}
	if mutatedEntries[52] != originalEntries[52] {
		t.Fatalf("slot 52 changed from %#v to %#v", originalEntries[52], mutatedEntries[52])
	}
	assertMSBBitRangesEqual(t, mutated, mutatedEndBit, body, originalEndBit, len(body)*8-originalEndBit)
}

func TestApplyConfiguredResourceMutationEB4BProgressUnlockAll(t *testing.T) {
	body := loadDefaultSelectedActivityBodyForTest(t)
	list := ResourceList{Parents: []ResourceParent{{
		Type:     4,
		Key:      1,
		Sequence: 2,
		Flags:    1,
		Children: []ResourceChild{{
			Token: BAP7BTokenSelectedActivity,
			Key:   0x200000000ef35ec8,
			Body:  append([]byte(nil), body...),
		}},
	}}}
	t.Setenv(resourceMutationEnv, "fixture=tower-solo-gold-character-select-inventory,token=0xeb4b8439,key=0x200000000ef35ec8,op=eb4b-progress-unlock-all,mode=minimal,slots=32")

	if err := applyConfiguredResourceMutations(DefaultCharacterInventoryFixtureName, &list); err != nil {
		t.Fatalf("applyConfiguredResourceMutations: %v", err)
	}
	mutated := list.Parents[0].Children[0].Body
	if len(mutated) <= len(body) {
		t.Fatalf("mutated child body len = %d, want greater than original %d", len(mutated), len(body))
	}
	entries, _, err := parseEB4BProgressEntries(mutated)
	if err != nil {
		t.Fatalf("parse mutated entries: %v", err)
	}
	for i := 0; i < 32; i++ {
		if !entries[i].present[0] || entries[i].values[0] != 0x8000 {
			t.Fatalf("minimal slot %d = %#v", i, entries[i])
		}
		for field := 1; field < 4; field++ {
			if entries[i].present[field] {
				t.Fatalf("minimal slot %d unexpectedly has field %d: %#v", i, field, entries[i])
			}
		}
	}
}

func TestApplyEB4BProgressMoonCloneGroupsMutation(t *testing.T) {
	body := loadSelectedActivityBodyFromFixtureForTest(t, ResourceFixtureMoonUnlockedSelectedInventory)
	originalEntries, originalEndBit, err := parseEB4BProgressEntries(body)
	if err != nil {
		t.Fatalf("parse original progress entries: %v", err)
	}
	source := append([]eb4bProgressEntry(nil), originalEntries[eb4bMoonProgressGroupStart:eb4bMoonProgressGroupStart+eb4bProgressGroupSlots]...)

	mutated, err := applyEB4BProgressMoonCloneGroupsMutation(body)
	if err != nil {
		t.Fatalf("applyEB4BProgressMoonCloneGroupsMutation: %v", err)
	}
	mutatedEntries, mutatedEndBit, err := parseEB4BProgressEntries(mutated)
	if err != nil {
		t.Fatalf("parse mutated progress entries: %v", err)
	}
	for _, start := range eb4bDestinationProgressGroupStarts {
		for i, want := range source {
			if got := mutatedEntries[start+i]; got != want {
				t.Fatalf("group %d slot %d = %#v, want %#v", start, start+i, got, want)
			}
		}
	}
	for i, want := range source {
		if got := mutatedEntries[eb4bMoonProgressGroupStart+i]; got != want {
			t.Fatalf("source Moon slot %d changed to %#v, want %#v", eb4bMoonProgressGroupStart+i, got, want)
		}
	}
	assertMSBBitRangesEqual(t, mutated, mutatedEndBit, body, originalEndBit, len(body)*8-originalEndBit)
}

func TestApplyEB4BProgressTripletMaxMutation(t *testing.T) {
	body := append([]byte{0xaa}, eb4bLowProgressTriplet...)
	body = append(body, 0xbb)
	body = append(body, eb4bLowProgressTriplet...)
	body = append(body, 0xcc)

	count, err := applyEB4BProgressTripletMaxMutation(body, resourceMutation{
		op:        "eb4b-progress-triplet-max",
		offset:    1,
		length:    len(eb4bLowProgressTriplet),
		lengthSet: true,
		value:     0x0000ffff,
		valueSet:  true,
	})
	if err != nil {
		t.Fatalf("applyEB4BProgressTripletMaxMutation: %v", err)
	}
	if count != 1 {
		t.Fatalf("rewrite count = %d, want 1", count)
	}
	for offset := 1; offset < 1+len(eb4bLowProgressTriplet); offset += 4 {
		if got := binary.BigEndian.Uint32(body[offset : offset+4]); got != 0x0000ffff {
			t.Fatalf("rewritten word at offset %d = 0x%x, want 0xffff", offset, got)
		}
	}
	if bytes.Count(body, eb4bLowProgressTriplet) != 1 {
		t.Fatalf("second low triplet should remain outside mutation range: %x", body)
	}
}

func TestApplyConfiguredResourceMutationEB4BProgressTripletMax(t *testing.T) {
	body := loadDefaultSelectedActivityBodyForTest(t)
	start := 0x2700
	width := 0x300
	if got := bytes.Count(body[start:start+width], eb4bLowProgressTriplet); got == 0 {
		t.Fatal("default selected-character fixture missing route-progress triplets in target range")
	}
	list := ResourceList{Parents: []ResourceParent{{
		Type:     4,
		Key:      1,
		Sequence: 2,
		Flags:    1,
		Children: []ResourceChild{{
			Token: BAP7BTokenSelectedActivity,
			Key:   0x200000000ef35ec8,
			Body:  append([]byte(nil), body...),
		}},
	}}}
	t.Setenv(resourceMutationEnv, "fixture=tower-solo-gold-character-select-inventory,token=0xeb4b8439,key=0x200000000ef35ec8,op=eb4b-progress-triplet-max,offset=0x2700,len=0x300,value=0x0000ffff")

	if err := applyConfiguredResourceMutations(DefaultCharacterInventoryFixtureName, &list); err != nil {
		t.Fatalf("applyConfiguredResourceMutations: %v", err)
	}
	mutated := list.Parents[0].Children[0].Body
	if len(mutated) != len(body) {
		t.Fatalf("mutated child body len = %d, want original %d", len(mutated), len(body))
	}
	if got := bytes.Count(mutated[start:start+width], eb4bLowProgressTriplet); got != 0 {
		t.Fatalf("remaining low triplets in target range = %d, want 0", got)
	}
	if !bytes.Equal(mutated[:start], body[:start]) {
		t.Fatal("prefix before triplet target range changed")
	}
	if !bytes.Equal(mutated[start+width:], body[start+width:]) {
		t.Fatal("suffix after triplet target range changed")
	}
}

func TestApplyB5DFAccountRouteBlockMutation(t *testing.T) {
	body := loadDefaultAccountBodyForTest(t)
	mutated, err := applyB5DFAccountRouteBlockMutation(body)
	if err != nil {
		t.Fatalf("applyB5DFAccountRouteBlockMutation: %v", err)
	}

	routeBitLen := destinationRouteProgressionStage20BitLen()
	if len(mutated) <= len(body) {
		t.Fatalf("mutated body len = %d, want greater than original %d", len(mutated), len(body))
	}
	if readMSBUintBits(mutated, b5dfAccountRouteBlockPresenceBit, 1) != 1 {
		t.Fatalf("field 5 presence bit not set")
	}
	assertMSBBitRangesEqual(t, mutated, 0, body, 0, b5dfAccountRouteBlockPresenceBit)
	assertMSBBitRangesEqual(
		t,
		mutated,
		b5dfAccountField6StartBit+routeBitLen,
		body,
		b5dfAccountField6StartBit,
		len(body)*8-b5dfAccountField6StartBit,
	)
}

func TestApplyConfiguredResourceMutationB5DFAccountRouteBlock(t *testing.T) {
	body := loadDefaultAccountBodyForTest(t)
	list := ResourceList{Parents: []ResourceParent{{
		Type:     4,
		Key:      defaultAccountParentKey,
		Sequence: 2,
		Flags:    1,
		Children: []ResourceChild{{
			Token: BAP7BTokenAccountContainer,
			Key:   defaultAccountParentKey,
			Body:  append([]byte(nil), body...),
		}},
	}}}
	t.Setenv(resourceMutationEnv, "fixture=tower-solo-gold-bootstrap-resource,token=0xb5df2907,key=0x4000000007bad13f,op=b5df-account-route-block")

	if err := applyConfiguredResourceMutations(BootstrapResourceFixtureName, &list); err != nil {
		t.Fatalf("applyConfiguredResourceMutations: %v", err)
	}
	mutated := list.Parents[0].Children[0].Body
	if len(mutated) <= len(body) {
		t.Fatalf("mutated child body len = %d, want greater than original %d", len(mutated), len(body))
	}
	if readMSBUintBits(mutated, b5dfAccountRouteBlockPresenceBit, 1) != 1 {
		t.Fatalf("field 5 presence bit not set")
	}
}

func TestApplyB5DFAccountRouteCounterMutation(t *testing.T) {
	body := loadDefaultAccountBodyForTest(t)
	mutated, err := applyB5DFAccountRouteCounterMutation(body, 0x01700000)
	if err != nil {
		t.Fatalf("applyB5DFAccountRouteCounterMutation: %v", err)
	}

	routeBitLen := destinationRouteCounterBitLen()
	if len(mutated) <= len(body) {
		t.Fatalf("mutated body len = %d, want greater than original %d", len(mutated), len(body))
	}
	if readMSBUintBits(mutated, b5dfAccountRouteBlockPresenceBit, 1) != 1 {
		t.Fatalf("field 5 presence bit not set")
	}
	if readMSBUintBits(mutated, b5dfAccountRouteBlockPresenceBit+1, 1) != 1 {
		t.Fatalf("field 5.0 presence bit not set")
	}
	if readMSBUintBits(mutated, b5dfAccountRouteBlockPresenceBit+2, 1) != 0 {
		t.Fatalf("field 5.0.0 unexpectedly present")
	}
	if readMSBUintBits(mutated, b5dfAccountRouteBlockPresenceBit+3, 1) != 1 {
		t.Fatalf("field 5.0.1 presence bit not set")
	}
	if got := readMSBUintBits(mutated, b5dfAccountRouteBlockPresenceBit+4, 32); got != 0x01700000 {
		t.Fatalf("field 5.0.1.0 = 0x%x, want 0x01700000", got)
	}
	if readMSBUintBits(mutated, b5dfAccountRouteBlockPresenceBit+36, 1) != 0 {
		t.Fatalf("field 5.1 unexpectedly present")
	}
	assertMSBBitRangesEqual(t, mutated, 0, body, 0, b5dfAccountRouteBlockPresenceBit)
	assertMSBBitRangesEqual(
		t,
		mutated,
		b5dfAccountField6StartBit+routeBitLen,
		body,
		b5dfAccountField6StartBit,
		len(body)*8-b5dfAccountField6StartBit,
	)
}

func TestApplyConfiguredResourceMutationB5DFAccountRouteCounter(t *testing.T) {
	body := loadDefaultAccountBodyForTest(t)
	list := ResourceList{Parents: []ResourceParent{{
		Type:     4,
		Key:      defaultAccountParentKey,
		Sequence: 2,
		Flags:    1,
		Children: []ResourceChild{{
			Token: BAP7BTokenAccountContainer,
			Key:   defaultAccountParentKey,
			Body:  append([]byte(nil), body...),
		}},
	}}}
	t.Setenv(resourceMutationEnv, "fixture=tower-solo-gold-bootstrap-resource,token=0xb5df2907,key=0x4000000007bad13f,op=b5df-account-route-counter,value=0x01700000")

	if err := applyConfiguredResourceMutations(BootstrapResourceFixtureName, &list); err != nil {
		t.Fatalf("applyConfiguredResourceMutations: %v", err)
	}
	mutated := list.Parents[0].Children[0].Body
	if len(mutated) <= len(body) {
		t.Fatalf("mutated child body len = %d, want greater than original %d", len(mutated), len(body))
	}
	if got := readMSBUintBits(mutated, b5dfAccountRouteBlockPresenceBit+4, 32); got != 0x01700000 {
		t.Fatalf("field 5.0.1.0 = 0x%x, want 0x01700000", got)
	}
}

func TestApplyB5DFSelectedRouteBlockMutation(t *testing.T) {
	body := loadAccountBodyFromFixtureForTest(t, DefaultCharacterInventoryFixtureName)
	mutated, err := applyB5DFSelectedRouteBlockMutation(body)
	if err != nil {
		t.Fatalf("applyB5DFSelectedRouteBlockMutation: %v", err)
	}

	routeBitLen := destinationRouteProgressionStage20BitLen()
	if len(mutated) <= len(body) {
		t.Fatalf("mutated body len = %d, want greater than original %d", len(mutated), len(body))
	}
	if got := readMSBUintBits(mutated, 4, 64); got != 0x200000000ef35ec8 {
		t.Fatalf("selected character key = 0x%x, want 0x200000000ef35ec8", got)
	}
	if readMSBUintBits(mutated, b5dfSelectedRouteBlockPresenceBit, 1) != 1 {
		t.Fatalf("field 5 presence bit not set")
	}
	if readMSBUintBits(mutated, b5dfSelectedRouteBlockPresenceBit+1, 1) != 1 {
		t.Fatalf("field 5.0 presence bit not set")
	}
	if readMSBUintBits(mutated, b5dfSelectedRouteBlockPresenceBit+2, 1) != 1 {
		t.Fatalf("field 5.0.0 presence bit not set")
	}
	assertMSBBitRangesEqual(t, mutated, 0, body, 0, b5dfSelectedRouteBlockPresenceBit)
	assertMSBBitRangesEqual(
		t,
		mutated,
		b5dfSelectedField6StartBit+routeBitLen,
		body,
		b5dfSelectedField6StartBit,
		len(body)*8-b5dfSelectedField6StartBit,
	)
}

func TestApplyB5DFSelectedRouteCounterMutation(t *testing.T) {
	body := loadAccountBodyFromFixtureForTest(t, DefaultCharacterInventoryFixtureName)
	mutated, err := applyB5DFSelectedRouteCounterMutation(body, 0x01700000)
	if err != nil {
		t.Fatalf("applyB5DFSelectedRouteCounterMutation: %v", err)
	}

	routeBitLen := destinationRouteCounterBitLen()
	if len(mutated) <= len(body) {
		t.Fatalf("mutated body len = %d, want greater than original %d", len(mutated), len(body))
	}
	if got := readMSBUintBits(mutated, 4, 64); got != 0x200000000ef35ec8 {
		t.Fatalf("selected character key = 0x%x, want 0x200000000ef35ec8", got)
	}
	if readMSBUintBits(mutated, b5dfSelectedRouteBlockPresenceBit, 1) != 1 {
		t.Fatalf("field 5 presence bit not set")
	}
	if readMSBUintBits(mutated, b5dfSelectedRouteBlockPresenceBit+1, 1) != 1 {
		t.Fatalf("field 5.0 presence bit not set")
	}
	if readMSBUintBits(mutated, b5dfSelectedRouteBlockPresenceBit+2, 1) != 0 {
		t.Fatalf("field 5.0.0 unexpectedly present")
	}
	if readMSBUintBits(mutated, b5dfSelectedRouteBlockPresenceBit+3, 1) != 1 {
		t.Fatalf("field 5.0.1 presence bit not set")
	}
	if got := readMSBUintBits(mutated, b5dfSelectedRouteBlockPresenceBit+4, 32); got != 0x01700000 {
		t.Fatalf("field 5.0.1.0 = 0x%x, want 0x01700000", got)
	}
	if readMSBUintBits(mutated, b5dfSelectedRouteBlockPresenceBit+36, 1) != 0 {
		t.Fatalf("field 5.1 unexpectedly present")
	}
	assertMSBBitRangesEqual(t, mutated, 0, body, 0, b5dfSelectedRouteBlockPresenceBit)
	assertMSBBitRangesEqual(
		t,
		mutated,
		b5dfSelectedField6StartBit+routeBitLen,
		body,
		b5dfSelectedField6StartBit,
		len(body)*8-b5dfSelectedField6StartBit,
	)
}

func TestApplyConfiguredResourceMutationB5DFSelectedRouteCounter(t *testing.T) {
	body := loadAccountBodyFromFixtureForTest(t, DefaultCharacterInventoryFixtureName)
	list := ResourceList{Parents: []ResourceParent{{
		Type:     4,
		Key:      defaultAccountParentKey,
		Sequence: 2,
		Flags:    1,
		Children: []ResourceChild{{
			Token: BAP7BTokenAccountContainer,
			Key:   defaultAccountParentKey,
			Body:  append([]byte(nil), body...),
		}},
	}}}
	t.Setenv(resourceMutationEnv, "fixture=tower-solo-gold-character-select-inventory,token=0xb5df2907,key=0x4000000007bad13f,op=b5df-selected-route-counter,value=0x01700000")

	if err := applyConfiguredResourceMutations(DefaultCharacterInventoryFixtureName, &list); err != nil {
		t.Fatalf("applyConfiguredResourceMutations: %v", err)
	}
	mutated := list.Parents[0].Children[0].Body
	if len(mutated) <= len(body) {
		t.Fatalf("mutated child body len = %d, want greater than original %d", len(mutated), len(body))
	}
	if got := readMSBUintBits(mutated, b5dfSelectedRouteBlockPresenceBit+4, 32); got != 0x01700000 {
		t.Fatalf("field 5.0.1.0 = 0x%x, want 0x01700000", got)
	}
}

func TestEB4BProgressCountRawMatchesCapturedBodies(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		fixture    string
		wantCount  uint32
		wantSHA8   string
		wantLength int
	}{
		{
			name:       "tower solo gold",
			fixture:    DefaultCharacterInventoryFixtureName,
			wantCount:  0xc0000017,
			wantSHA8:   "63c23a97",
			wantLength: 20416,
		},
		{
			name:       "may29 light8",
			fixture:    ResourceFixtureMay29Light8SelectedInventory,
			wantCount:  0xc0000010,
			wantSHA8:   "00713f39",
			wantLength: 20416,
		},
		{
			name:       "may29 level2",
			fixture:    ResourceFixtureMay29Level2SelectedInventory,
			wantCount:  0xc0000009,
			wantSHA8:   "c4a2bcc4",
			wantLength: 20416,
		},
		{
			name:       "hardware 20260609",
			fixture:    fallbackCharacterInventoryFixtureName,
			wantCount:  0xc000001a,
			wantSHA8:   "fe1c49f0",
			wantLength: 20416,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			body := loadSelectedActivityBodyFromFixtureForTest(t, tt.fixture)
			if got := len(body); got != tt.wantLength {
				t.Fatalf("selected-character body len = %d, want %d", got, tt.wantLength)
			}
			if got := sha256Hex8(body); got != tt.wantSHA8 {
				t.Fatalf("selected-character body sha8 = %s, want %s", got, tt.wantSHA8)
			}
			if got := readMSBUintBits(body, eb4bProgressCountRawBit, 32); got != uint64(tt.wantCount) {
				t.Fatalf("progress count raw = 0x%x, want 0x%x", got, tt.wantCount)
			}
		})
	}
}

func intPtr(v int) *int {
	return &v
}

func uint32Ptr(v uint32) *uint32 {
	return &v
}

func loadDefaultSelectedActivityBodyForTest(t *testing.T) []byte {
	t.Helper()
	return loadSelectedActivityBodyFromFixtureForTest(t, DefaultCharacterInventoryFixtureName)
}

func loadDefaultAccountBodyForTest(t *testing.T) []byte {
	t.Helper()
	return loadAccountBodyFromFixtureForTest(t, BootstrapResourceFixtureName)
}

func loadAccountBodyFromFixtureForTest(t *testing.T, fixtureName string) []byte {
	t.Helper()
	fixture, ok, err := LoadNamedResourceFixture(fixtureName)
	if err != nil {
		t.Fatalf("LoadNamedResourceFixture: %v", err)
	}
	if !ok {
		t.Fatalf("%s fixture unavailable", fixtureName)
	}
	for _, parent := range fixture.List.Parents {
		for _, child := range parent.Children {
			if child.Token == BAP7BTokenAccountContainer && child.Key == defaultAccountParentKey {
				return append([]byte(nil), child.Body...)
			}
		}
	}
	t.Fatalf("%s missing account child", fixtureName)
	return nil
}

func loadSelectedActivityBodyFromFixtureForTest(t *testing.T, fixtureName string) []byte {
	t.Helper()
	fixture, ok, err := LoadNamedResourceFixture(fixtureName)
	if err != nil {
		t.Fatalf("LoadNamedResourceFixture: %v", err)
	}
	if !ok {
		t.Fatalf("%s fixture unavailable", fixtureName)
	}
	for _, parent := range fixture.List.Parents {
		for _, child := range parent.Children {
			if child.Token == BAP7BTokenSelectedActivity && child.Key == 0x200000000ef35ec8 {
				return append([]byte(nil), child.Body...)
			}
		}
	}
	t.Fatalf("%s missing selected-character child", fixtureName)
	return nil
}

func assertMSBBitRangesEqual(t *testing.T, got []byte, gotStartBit int, want []byte, wantStartBit int, width int) {
	t.Helper()
	for i := 0; i < width; i++ {
		gotBit := readMSBUintBits(got, gotStartBit+i, 1)
		wantBit := readMSBUintBits(want, wantStartBit+i, 1)
		if gotBit != wantBit {
			t.Fatalf("bit %d in compared range got %d, want %d", i, gotBit, wantBit)
		}
	}
}

func sha256Hex8(body []byte) string {
	sum := sha256.Sum256(body)
	return hex.EncodeToString(sum[:])[:8]
}
