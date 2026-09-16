package investment

import "testing"

func TestEquippedLightWeightsMissingSlotsAndCap(t *testing.T) {
	// A 300 weapon plus 200 chest: floor((300*6+200*5)/11) = 254.
	if got := EquippedLight(map[string]int{"primary": 300, "chest": 200, "ship": 999}); got != 254 {
		t.Fatal(got)
	}
	if got := EquippedLight(map[string]int{"primary": 300, "chest": 200, "artifact": 100}); got != 213 {
		t.Fatal(got)
	}
	if got := EquippedLight(map[string]int{"primary": 400, "ghost": 400}); got != MaxLightTakenKing {
		t.Fatal(got)
	}
	if got := EquippedLight(nil); got != 0 {
		t.Fatal(got)
	}
}

func TestLightEquipmentBuckets(t *testing.T) {
	for _, bucket := range []string{"primary", "special", "heavy", "helmet", "gauntlets", "chest", "legs", "class_item", "ghost", "artifact"} {
		if !(APIItemDefinition{BucketHash: BucketHash(bucket)}).ContributesToLight() {
			t.Errorf("%s must contribute to Light", bucket)
		}
	}
	for _, bucket := range []string{"subclass", "shader", "emblem", "ship", "vehicle", "horn", "emote", "material", "consumable", "quest", "bounty", "mission", "unknown"} {
		if (APIItemDefinition{BucketHash: BucketHash(bucket)}).ContributesToLight() {
			t.Errorf("%s must not contribute to Light", bucket)
		}
	}
}

func TestPS3CatalogExcludesRiseOfIron(t *testing.T) {
	// Public hashes from the final D1 manifest. Name matching would incorrectly
	// turn the Year 3 Gjallarhorn into the supported Year 1 weapon.
	for _, hash := range []uint32{
		3742521821, // Outbreak Prime
		1758882169, // Khvostov 7G-0X
		1623420384, // The Young Wolf's Howl
		1170904292, // Iron Gjallarhorn
		3564229425, // Year 3 Gjallarhorn
		2672107542, // Memory of Jolder
		4244618453, // Splicer Key
		110672197,  // Silver Dust
		1292865184, // Outbreak Prime quest step
	} {
		if def, ok := APIItemByHash(hash); ok {
			t.Errorf("Rise of Iron item %d (%s) admitted by PS3 catalog", hash, def.Name)
		}
	}
	for _, hash := range []uint32{1274330687, 3577482763} { // Year 1 Gjallarhorn, Wyestar X9
		if _, ok := APIItemByHash(hash); !ok {
			t.Errorf("supported weapon %d missing", hash)
		}
	}
}
