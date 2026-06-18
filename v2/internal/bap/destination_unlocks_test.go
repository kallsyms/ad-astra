package bap

import (
	"crypto/sha256"
	"encoding/hex"
	"testing"
)

func TestDestinationUnlockRouteRowsMatchOldServerPayloads(t *testing.T) {
	seqs := map[uint64]uint32{}
	lists := buildDestinationUnlockResourceLists("routebits4c4e", func(parentKey uint64) uint32 {
		out := seqs[parentKey]
		seqs[parentKey] = out + 1
		return out
	})
	if len(lists) != 4 {
		t.Fatalf("routebits4c4e list count = %d, want 4", len(lists))
	}

	tests := []struct {
		name       string
		index      int
		payloadLen int
		sha8       string
		head       string
	}{
		{
			name:       "4c-parent",
			index:      0,
			payloadLen: 25,
			sha8:       "19a95c70e2807acd",
			head:       "0000000100000004e5ad5231721d2d43",
		},
		{
			name:       "4c-child",
			index:      1,
			payloadLen: 83,
			sha8:       "91f6840392e31e33",
			head:       "0000000100000004e5ad5231721d2d43",
		},
		{
			name:       "4e-parent",
			index:      2,
			payloadLen: 25,
			sha8:       "296d3443e8ea4722",
			head:       "000000010000000439103557c456a048",
		},
		{
			name:       "4e-child",
			index:      3,
			payloadLen: 83,
			sha8:       "ace773ea0e8aa598",
			head:       "000000010000000439103557c456a048",
		},
	}

	for _, tt := range tests {
		payload, err := lists[tt.index].MarshalPayload()
		if err != nil {
			t.Fatalf("%s marshal: %v", tt.name, err)
		}
		if len(payload) != tt.payloadLen {
			t.Fatalf("%s payload len = %d, want %d", tt.name, len(payload), tt.payloadLen)
		}
		if got := hex.EncodeToString(payload[:16]); got != tt.head {
			t.Fatalf("%s head = %s, want %s", tt.name, got, tt.head)
		}
		sum := sha256.Sum256(payload)
		if got := hex.EncodeToString(sum[:8]); got != tt.sha8 {
			t.Fatalf("%s sha8 = %s, want %s", tt.name, got, tt.sha8)
		}
	}
}

func TestDestinationUnlockAllIncludesRouteBits4CThrough4F(t *testing.T) {
	keys := destinationUnlockRouteKeys("all")
	want := []uint64{
		type4RouteBit4CDescriptorKey,
		type4RouteBit4DDescriptorKey,
		type4RouteBit4EDescriptorKey,
		type4RouteBit4FDescriptorKey,
	}
	if len(keys) != len(want) {
		t.Fatalf("all route keys len = %d, want %d", len(keys), len(want))
	}
	for i := range want {
		if keys[i] != want[i] {
			t.Fatalf("all route key %d = 0x%016x, want 0x%016x", i, keys[i], want[i])
		}
	}
	if bodyLen := len(buildType4Class0MinimalBodyForKey(type4RouteBit4CDescriptorKey)); bodyLen != 42 {
		t.Fatalf("minimal class0 body len = %d, want 42", bodyLen)
	}
}

func TestDestinationUnlockAllIncludesFullStage20DependencySet(t *testing.T) {
	rows := destinationUnlockRows("all")
	seen := make(map[uint64]bool)
	for _, row := range rows {
		seen[row.key] = true
	}
	for _, key := range []uint64{
		0xb25d4a440572c1af,
		0x08e0b32b5562154b,
		0x000000000d20b3dd,
		0x0000000080aa24e2,
		0x0000000080aa2615,
	} {
		if !seen[key] {
			t.Fatalf("destination unlock dependency 0x%016x missing", key)
		}
	}
}

func TestDestinationUnlockAccountEmbeddedBodyStartsWithAccountKeyAndField5(t *testing.T) {
	body := buildAccountEmbeddedDestinationUnlockBody(defaultAccountParentKey)
	reader := NewSchemaBitReader(body)

	present, err := reader.ReadBit()
	if err != nil {
		t.Fatalf("field 0 presence: %v", err)
	}
	if !present {
		t.Fatalf("field 0 is absent")
	}
	key, err := reader.ReadUint(64)
	if err != nil {
		t.Fatalf("field 0 key: %v", err)
	}
	if key != defaultAccountParentKey {
		t.Fatalf("field 0 key = 0x%016x, want 0x%016x", key, uint64(defaultAccountParentKey))
	}
	for field := 1; field <= 3; field++ {
		present, err := reader.ReadBit()
		if err != nil {
			t.Fatalf("field %d presence: %v", field, err)
		}
		if present {
			t.Fatalf("field %d is present", field)
		}
	}
	present, err = reader.ReadBit()
	if err != nil {
		t.Fatalf("field 4 presence: %v", err)
	}
	if !present {
		t.Fatalf("field 4 is absent")
	}
	field40, err := reader.ReadBit()
	if err != nil {
		t.Fatalf("field 4.0 presence: %v", err)
	}
	if field40 {
		t.Fatalf("field 4.0 is present")
	}
	present, err = reader.ReadBit()
	if err != nil {
		t.Fatalf("field 5 presence: %v", err)
	}
	if !present {
		t.Fatalf("field 5 is absent")
	}
	if len(body) <= len(buildType4Class0MinimalBodyForKey(defaultAccountParentKey)) {
		t.Fatalf("embedded body len = %d, expected larger than minimal class0 body", len(body))
	}
}

func TestDestinationUnlockAccountEmbeddedModeBuildsB5DFUpdate(t *testing.T) {
	lists := buildDestinationUnlockResourceLists("account", func(parentKey uint64) uint32 {
		if parentKey != defaultAccountParentKey {
			t.Fatalf("parent key = 0x%016x, want 0x%016x", parentKey, uint64(defaultAccountParentKey))
		}
		return 0x42
	})
	if len(lists) != 1 {
		t.Fatalf("embedded list count = %d, want 1", len(lists))
	}
	parent := lists[0].Parents[0]
	if parent.Key != defaultAccountParentKey || parent.Sequence != 0x42 {
		t.Fatalf("parent key/seq = 0x%016x/%d", parent.Key, parent.Sequence)
	}
	if len(parent.Children) != 1 {
		t.Fatalf("child count = %d, want 1", len(parent.Children))
	}
	child := parent.Children[0]
	if child.Token != BAP7BTokenAccountContainer || child.Key != defaultAccountParentKey {
		t.Fatalf("child token/key = 0x%08x/0x%016x", child.Token, child.Key)
	}
}
