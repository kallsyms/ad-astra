package bap

import (
	"bytes"
	"testing"
)

func TestResourceChildBuildersCopyOpaqueBodies(t *testing.T) {
	raw := []byte{0xaa, 0xbb, 0xcc}
	child := BuildRuntimeItemChild(RuntimeItem0EB6{
		RuntimeKey: 0x60000019d4579372,
		Raw:        raw,
	})
	raw[0] = 0xff

	if child.Token != BAP7BTokenRuntimeItem || child.Key != 0x60000019d4579372 {
		t.Fatalf("runtime item child selector = %#x/%#x", child.Token, child.Key)
	}
	if !bytes.Equal(child.Body, []byte{0xaa, 0xbb, 0xcc}) {
		t.Fatalf("runtime item body = %x", child.Body)
	}

	child.Body[1] = 0xee
	roundTrip := OpaqueBitstream{Bytes: child.Body}.SchemaBits()
	child.Body[1] = 0xdd
	if !bytes.Equal(roundTrip, []byte{0xaa, 0xee, 0xcc}) {
		t.Fatalf("opaque schema bits were not copied: %x", roundTrip)
	}
}

func TestBuildZeroLengthResourceUpdate(t *testing.T) {
	child := BuildZeroLengthResourceUpdate(BAP7BTokenRuntimeItem, 0x60000019d42416a9)
	if child.Token != BAP7BTokenRuntimeItem || child.Key != 0x60000019d42416a9 {
		t.Fatalf("zero-length child selector = %#x/%#x", child.Token, child.Key)
	}
	if !child.IsZeroLengthUpdate() {
		t.Fatalf("zero-length child body len = %d", len(child.Body))
	}

	payload, err := (ResourceList{Parents: []ResourceParent{{
		Type:     4,
		Key:      defaultAccountParentKey,
		Sequence: 0x6f,
		Children: []ResourceChild{
			child,
			BuildAccountContainerChild(AccountContainerB5DF{
				AccountKey: defaultAccountParentKey,
				Raw:        []byte{0x10, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
			}),
		},
	}}}).MarshalPayload()
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := ParseResourceListPayload(payload)
	if err != nil {
		t.Fatal(err)
	}
	if !parsed.Parents[0].Children[0].IsZeroLengthUpdate() {
		t.Fatal("zero-length child did not survive resource-list round trip")
	}
	if len(parsed.Parents[0].Children[1].Body) != 12 {
		t.Fatalf("account child body len = %d, want 12", len(parsed.Parents[0].Children[1].Body))
	}
}

func TestChangeCharacterZeroLengthChildrenFromCapture(t *testing.T) {
	source := "captures/ps3/traffic/20260601-195044/decrypted/decrypted_bap.jsonl"
	tests := []struct {
		name          string
		frameOrder    int
		parentType    uint32
		parentSeq     uint32
		zeroToken     uint32
		nonZeroToken  uint32
		nonZeroBody   int
		runtimeZeros  int
		childCount    int
		expectedFlags byte
	}{
		{
			name:          "p0 character teardown",
			frameOrder:    2613,
			parentType:    0,
			parentSeq:     0x07,
			zeroToken:     BAP7BTokenCharacterState,
			nonZeroToken:  BAP7BTokenType0Link,
			nonZeroBody:   9,
			childCount:    2,
			expectedFlags: 0,
		},
		{
			name:          "p2 compact teardown",
			frameOrder:    2614,
			parentType:    2,
			parentSeq:     0x3a,
			zeroToken:     BAP7BTokenCompactActivity,
			nonZeroToken:  BAP7BTokenType2Link,
			nonZeroBody:   9,
			childCount:    2,
			expectedFlags: 0,
		},
		{
			name:          "p4 inventory tombstones",
			frameOrder:    2616,
			parentType:    4,
			parentSeq:     0x6f,
			zeroToken:     BAP7BTokenSelectedActivity,
			nonZeroToken:  BAP7BTokenAccountContainer,
			nonZeroBody:   12,
			runtimeZeros:  20,
			childCount:    22,
			expectedFlags: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fixture, err := loadResourceFixtureFromCapture(tt.name, source, tt.frameOrder)
			if err != nil {
				t.Fatal(err)
			}
			if fixture.Context == 0 || fixture.FrameOrder != tt.frameOrder {
				t.Fatalf("fixture metadata = %+v", fixture)
			}
			if fixture.List.ParentCount() != 1 || fixture.List.ChildCount() != tt.childCount {
				t.Fatalf("resource counts = parents %d children %d, want 1/%d", fixture.List.ParentCount(), fixture.List.ChildCount(), tt.childCount)
			}
			parent := fixture.List.Parents[0]
			if parent.Type != tt.parentType || parent.Key != defaultAccountParentKey ||
				parent.Sequence != tt.parentSeq || parent.Flags != tt.expectedFlags {
				t.Fatalf("parent = %+v", parent)
			}

			sawZero := false
			sawNonZero := false
			runtimeZeros := 0
			for _, child := range parent.Children {
				switch {
				case child.Token == tt.zeroToken && child.IsZeroLengthUpdate():
					sawZero = true
				case child.Token == tt.nonZeroToken:
					sawNonZero = true
					if len(child.Body) != tt.nonZeroBody {
						t.Fatalf("non-zero child body len = %d, want %d", len(child.Body), tt.nonZeroBody)
					}
				case child.Token == BAP7BTokenRuntimeItem && child.IsZeroLengthUpdate():
					runtimeZeros++
				case child.IsZeroLengthUpdate():
					t.Fatalf("unexpected zero-length child token %#x key %#x", child.Token, child.Key)
				}
			}
			if !sawZero {
				t.Fatalf("missing zero-length token %#x", tt.zeroToken)
			}
			if !sawNonZero {
				t.Fatalf("missing non-zero token %#x", tt.nonZeroToken)
			}
			if runtimeZeros != tt.runtimeZeros {
				t.Fatalf("runtime tombstone count = %d, want %d", runtimeZeros, tt.runtimeZeros)
			}
		})
	}
}
