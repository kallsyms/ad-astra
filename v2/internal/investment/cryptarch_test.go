package investment

import "testing"

func TestCryptarchAuthoredBindingsAndRewardConstraints(t *testing.T) {
	for _, binding := range []struct{ vendor, sale int }{{17, 113}, {37, 105}} {
		sale, ok := CryptarchSaleByIndex(binding.vendor, binding.sale)
		if !ok || sale.CostKind != 0x87af || sale.RewardProxyKind != 0x86ca {
			t.Fatal(sale, ok)
		}
		for _, class := range []string{"titan", "hunter", "warlock"} {
			c, _ := ParseClass(class)
			for _, key := range []string{"6000000000000001", "6000000000000002"} {
				item, err := CryptarchReward(sale, class, key)
				if err != nil || item.TierType != 3 || item.BucketHash != 20886954 || item.ClassType != int(c) {
					t.Fatal(item, err)
				}
			}
		}
	}
	if _, ok := CryptarchSaleByIndex(17, 198); ok {
		t.Fatal("ordinary currency sale treated as an engram")
	}
}
