package investment

import "testing"

func TestImportedHistoryPackageJoins(t *testing.T) {
	for _, pair := range []struct {
		bucket string
		slot   int
	}{{"primary", 615}, {"special", 616}, {"heavy", 614}, {"ship", 610}, {"vehicle", 613}, {"shader", 609}} {
		d, ok := InventoryDiscoveryFlag(BucketHash(pair.bucket))
		if !ok || d.SourceSlot != pair.slot {
			t.Fatalf("%s: %+v %v", pair.bucket, d, ok)
		}
	}
	if _, ok := InventoryDiscoveryFlag(BucketHash("helmet")); ok {
		t.Fatal("invented armor gate")
	}
	for _, pair := range []struct {
		hash uint32
		slot int
	}{{3120351939, 42}, {3120351938, 43}, {1846390409, 40}, {2321224098, 62}} {
		d, ok := ActivityCompletionFlag(pair.hash)
		if !ok || d.SourceSlot != pair.slot {
			t.Fatalf("%d: %+v %v", pair.hash, d, ok)
		}
	}
	for _, hash := range []uint32{0, 2330516073, 4294967295} {
		if _, ok := ActivityCompletionFlag(hash); ok {
			t.Fatal("invented completion", hash)
		}
	}
}

func TestTowerImportAccessDoesNotInventOtherCompletions(t *testing.T) {
	d, ok := ImportedActivityAccessFlag(ActivityTower, true)
	if !ok || d.SourceSlot != 41 {
		t.Fatal(d, ok)
	}
	for _, tc := range []struct {
		activity uint32
		lead     bool
	}{{ActivityTower, false}, {3120351939, true}, {0, true}} {
		if _, ok := ImportedActivityAccessFlag(tc.activity, tc.lead); ok {
			t.Fatal("invented access prerequisite", tc)
		}
	}
}
