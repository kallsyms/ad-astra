package bap

import (
	"context"
	"encoding/json"
	"path/filepath"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/testfixture/dbfixture"
)

func TestWarmindSparrowDeltaBuildersIncludeEquipmentAndOwnedHistory(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store, err := dbfixture.Open(ctx, filepath.Join(t.TempDir(), "sparrow.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	a, c, err := store.SelectedAccount(ctx)
	if err != nil {
		t.Fatal(err)
	}
	state, _ := json.Marshal(map[string]string{"owner": a.ID + "/" + c.ID, "activity": "warmind"})
	if err = store.CommitGameState(ctx, "warmind", 0, state, []byte(`{}`)); err != nil {
		t.Fatal(err)
	}
	if _, err = store.GrantWarmindSparrow(ctx, "warmind", a.ID, c.ID); err != nil {
		t.Fatal(err)
	}
	inventory, err := ProjectCharacterInventory(ctx, store, c.ID, 17)
	if err != nil {
		t.Fatal(err)
	}
	slots := []int{530, 613, 617, 708}
	history, err := selectedHistoryDeltaFromInventory(inventory, slots)
	if err != nil {
		t.Fatal(err)
	}
	spans, err := selectedFieldSpans(history)
	if err != nil {
		t.Fatal(err)
	}
	for field, span := range spans {
		if span.Present != (field == 11) {
			t.Fatalf("unexpected root%d presence%v", field, span.Present)
		}
	}
	r := newBubbleReader(history)
	r.Position = spans[11].Start
	r.bit()
	got := map[int]uint64{}
	for slot := 0; slot < 2048; slot++ {
		if r.bit() {
			got[slot] = r.u(2)
		}
	}
	if r.err != nil || len(got) != 4 {
		t.Fatal(got, r.err)
	}
	for _, slot := range slots {
		if got[slot] != 3 {
			t.Errorf("history%d=%d", slot, got[slot])
		}
	}
	if _, err = selectedHistoryDeltaFromInventory(inventory, []int{530, 530}); err == nil {
		t.Fatal("duplicate history slot accepted")
	}
	if _, err = selectedHistoryDeltaFromInventory(inventory, []int{2048}); err == nil {
		t.Fatal("out of range history accepted")
	}
	delta, err := BuildAPIInventoryUpdate(ctx, store, c.ID, 18)
	if err != nil {
		t.Fatal(err)
	}
	list, err := ParseResourceListPayload(delta)
	if err != nil {
		t.Fatal(err)
	}
	// The fixture's Ship and Primary discoveries remain true; actual Sparrow
	// delivery adds613. Inventory may publish only these owned bucket facts,
	// separately from the Warmind story/history flags asserted above.
	discoveries := apiDiscoveryHistoryForTest(t, delta)
	wantDiscoveries := map[int]uint64{610: 3, 613: 3, 615: 3}
	if len(discoveries) != len(wantDiscoveries) {
		t.Fatalf("unexpected discovery history: %v", discoveries)
	}
	for slot, want := range wantDiscoveries {
		if discoveries[slot] != want {
			t.Fatalf("discovery history%d=%d want%d", slot, discoveries[slot], want)
		}
	}
	equipped := false
	for _, p := range list.Parents {
		for _, child := range p.Children {
			if child.Token != selectedCharacterSummaryChildToken {
				continue
			}
			fields, err := selectedFieldSpans(child.Body)
			if err != nil {
				t.Fatal(err)
			}
			if fields[6].Present || fields[7].Present {
				t.Fatal("inventory reinstalls unrelated state")
			}
			equipment, has, err := selectedEquipmentPrefix(child.Body)
			if err != nil {
				t.Fatal(err)
			}
			if has && equipment[10] != 0 {
				equipped = true
			}
		}
	}
	if !equipped {
		t.Fatal("Sparrow absent from equipment slot10")
	}
}
