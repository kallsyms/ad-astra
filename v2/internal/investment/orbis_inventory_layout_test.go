package investment

import "testing"

func TestOrbisCharacterReferenceRangesUsePublicBuckets(t *testing.T) {
	for _, row := range []struct {
		hash              uint32
		canonical, native int
		capacity          int
	}{
		{OrbisOrnamentBucket, 320, 250, 12}, {1801258597, 278, 290, 32}, {434908299, 268, 280, 10}, {2197472680, 250, 262, 16},
		{1498876634, 93, 93, 10}, {3796357825, 240, 240, 10}, {2689798309, 266, 278, 1},
	} {
		legacy, known := InventoryLayout(row.hash)
		native, qualified := OrbisInventoryLayout(row.hash)
		if !known || !qualified || legacy.Start != row.canonical || native.Start != row.native || native.Capacity != row.capacity {
			t.Fatal("public bucket source ranges differ", row.hash, legacy, native)
		}
		for offset := range row.capacity {
			if got, ok := OrbisCharacterReferenceSlot(row.hash, row.canonical+offset); !ok || got != row.native+offset {
				t.Fatal("character bucket projection changed relative position", row.hash, offset, got, ok)
			}
		}
		for _, slot := range []int{row.canonical - 1, row.canonical + row.capacity} {
			if _, accepted := OrbisCharacterReferenceSlot(row.hash, slot); accepted {
				t.Fatal("out-of-bucket canonical reference accepted", row.hash, slot)
			}
		}
	}
	if got, known := OrbisInventoryLayout(3313201758); !known || got.Start != 250 || got.Capacity != 12 || got.Shared {
		t.Fatal("native Ornaments insertion was omitted", got)
	}
	for _, hash := range []uint32{3313201758, 4046403665, 1} {
		if _, accepted := OrbisCharacterReferenceSlot(hash, 250); accepted {
			t.Fatal("new/unknown/shared bucket borrowed a canonical character range", hash)
		}
	}
	if SelectedReferenceCapacity != 320 {
		t.Fatal("native projection changed the canonical PS3 capacity")
	}
}
