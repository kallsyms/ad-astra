package investment

import "testing"

func TestNativePlatformOffersFollowIndependentPurchaseSource(t *testing.T) {
	roi, known := OrbisPlatformOffer(0xe010002e)
	if !known || roi.DefinitionIndex != 242 || roi.Symbol != "purchase.entitlement_rise_of_iron" || len(roi.Targets) != 1 ||
		roi.Targets[0].SourceSlot != 254 || roi.Targets[0].RuntimeFlag != 6029 || roi.Targets[0].PublicHash != "a40a00fd" {
		t.Fatal("Rise of Iron crossed a purchase/source namespace", roi)
	}
	slots, err := OrbisPlatformOfferSlots([]uint32{0xe010002e})
	if err != nil || len(slots) != 1 || slots[254] != 3 {
		t.Fatal("Rise of Iron inferred unrelated ownership", slots, err)
	}
	for _, key := range []uint32{0xe0100032, 0xffffffff, 0xb010002e} {
		if _, known := OrbisPlatformOffer(key); known {
			t.Fatal("upsell/unknown/content key became a platform purchase", key)
		}
	}
	// A separately reported TTK purchase grants all three flags declared by
	// its own source operand vector. RoI above grants none of these flags.
	slots, err = OrbisPlatformOfferSlots([]uint32{0xe010000c})
	if err != nil || len(slots) != 3 || slots[249] != 3 || slots[219] != 3 || slots[220] != 3 {
		t.Fatal("TTK purchase lost its own three installed targets", slots, err)
	}
	roi.Targets[0].SourceSlot = 0
	fresh, _ := OrbisPlatformOffer(0xe010002e)
	if fresh.Targets[0].SourceSlot != 254 {
		t.Fatal("caller mutated shared source definitions")
	}
}
