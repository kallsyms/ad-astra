package bap

import (
	"encoding/hex"
	"testing"
)

func TestVendorPurchaseCapturedRequestAndMalformedInputs(t *testing.T) {
	t.Parallel()
	// Hardware June 16 Rahool purchase: vendor 17, sale 113. This is an
	// independent request fixture, not a serialization round trip.
	p, _ := hex.DecodeString("0385918071800000003518f33e80")
	r, ok := ParseVendorPurchaseRequest(p)
	if !ok || r.Vendor != 17 || r.Sale != 113 || !r.HasTimestamp || r.Timestamp != 0x6a31e67d {
		t.Fatalf("%+v %v", r, ok)
	}
	for _, data := range [][]byte{p[:5], p[:12], append(append([]byte{}, p...), 0), {3, 0x85, 0x7f, 0x80, 0, 0}, {3, 0x85, 0x91, 0x7f, 0xff, 0}, {3, 0x85, 0x91, 0x80, 0x71, 1}} {
		if _, ok := ParseVendorPurchaseRequest(data); ok {
			t.Fatalf("accepted malformed request %x", data)
		}
	}
	if r, ok := ParseVendorPurchaseRequest([]byte{3, 0x85, 0x91, 0x80, 0x71, 0}); !ok || r.HasTimestamp {
		t.Fatal(r, ok)
	}
}
