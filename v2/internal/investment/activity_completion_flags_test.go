package investment

import "testing"

func TestCharacterHistoryPackageJoins(t *testing.T) {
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

func TestImportedNativeActivityCompletionAndTowerAccess(t *testing.T) {
	for _, row := range []struct{ activity, flag uint32 }{
		{ActivityGuardianRises, 2606717522},
		{103493304, 4132184118}, // King of the Mountain
		{260765522, ROIRaidNormalCompletionFlag},
		{3101766066, 2526551104}, // Wretched Eye
	} {
		flag, ok := OrbisActivityCompletionFlag(row.activity)
		if !ok || flag != row.flag {
			t.Fatalf("activity %d returned flag %d", row.activity, flag)
		}
	}
	if flag, ok := ImportedActivityAccessFlag(ActivityTower, true); !ok || flag.PublicHash != 2606717522 {
		t.Fatal("missing Tower access did not recover its supported intro prerequisite", flag)
	}
	for _, row := range []struct {
		activity uint32
		canLead  bool
	}{
		{ActivityTower, false}, {103493304, true}, {0, true},
	} {
		if _, ok := ImportedActivityAccessFlag(row.activity, row.canLead); ok {
			t.Fatal("unsourced activity gate", row)
		}
	}
	if _, ok := OrbisActivityCompletionFlag(ActivityTower); ok {
		t.Fatal("Tower access inferred a completion flag")
	}
}
