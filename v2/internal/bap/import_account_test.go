package bap

import (
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/identity"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func TestImportedSharedReferencesMatchRetailLayout(t *testing.T) {
	t.Parallel()
	// Independent expectations: June 9 hardware weapon deposit is at slot 200;
	// June 8 account inventory has keyless Glimmer at slot 308, value 50.
	items := []db.Item{{RuntimeKeyHex: "60000019d4579372", RawBAPKind: 0x8e0e, Bucket: "primary", Container: "vault", StackCount: 1, Locked: true}}
	body, err := buildStoredAccountReferences(items, []identity.Currency{{Hash: 3159615086, Value: 50}, {Hash: 2534352370, Value: 123}, {Hash: 2749350776, Value: 456}})
	if err != nil {
		t.Fatal(err)
	}
	r := newBubbleReader(body)
	if r.u(6) != 0 || !r.bit() || !r.bit() || r.u(32) != 0x80000146 || !r.bit() {
		t.Fatal("account inventory header")
	}
	for slot := 0; slot < 326; slot++ {
		var vals [5]uint64
		for i, w := range []int{16, 64, 32, 32, 32} {
			if !r.bit() {
				t.Fatal("missing reference", slot, i)
			}
			vals[i] = r.u(w)
		}
		switch slot {
		case 200:
			if vals[0] != 0x8e0e || vals[1] != 0x60000019d4579372 || vals[2] != 0x80000001 || vals[4] != 0x80000001 {
				t.Fatal(slot, vals)
			}
		case 308:
			if vals[0] != 0x8365 || vals[1] != 0 || vals[2] != 0x80000032 {
				t.Fatal(slot, vals)
			}
		case 309:
			if vals[0] != 0x8369 || vals[1] != 0 || vals[2] != 0x800001c8 {
				t.Fatal(slot, vals)
			}
		case 310:
			if vals[0] != 0x91dc || vals[1] != 0 || vals[2] != 0x8000007b {
				t.Fatal(slot, vals)
			}
		default:
			if vals[0] != 0x7fff || vals[1] != 0 || vals[2] != 0x80000000 {
				t.Fatal("captured item leaked", slot, vals)
			}
		}
	}
	if r.u(19) != 0 || r.err != nil {
		t.Fatal("account tail", r.err)
	}
	for _, hash := range []uint32{3159615086, 2749350776, 2534352370} {
		d, ok := investment.APIItemByHash(hash)
		if !ok {
			t.Fatal(hash)
		}
		layout, ok := investment.InventoryLayout(d.BucketHash)
		if !ok || !layout.Shared || layout.Capacity != 1 {
			t.Fatal(layout)
		}
	}
}
