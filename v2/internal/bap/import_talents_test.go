package bap

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/identity"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func TestTalentDeltaMatchesRetailSchema(t *testing.T) {
	// Retail 20260529-003132 selected inventory, sequence 258, key
	// 60000019d42416a9. Only the item row is retained here.
	full, err := hex.DecodeString("b000000cea120b54c0000000000000001e00000003000000018000c163780000c8ac000064560000322b00db8f80807f7f7f8980807f7f7f8c8080c0424000000000000000000040000040000040000000000000000040000000000000000000002000000000000000100bfffbfffbfffbfffbfffbfffbfffbfffe0000000200000002000000020000000200000002000000020000000200000000")
	if err != nil {
		t.Fatal(err)
	}
	state := investment.TalentState{Grid: 132, Progression: 109, XP: [3]int32{3210, 3210, 3210}, Abilities: [5][3]int8{{15, 0, 0}, {-1, -1, -1}, {9, 0, 0}, {-1, -1, -1}, {12, 0, 0}}}
	for _, n := range []int{9, 12, 15, 24} {
		state.Nodes[n] = 1
	}
	// Extract the entire retail root.4 except the unexported final variant byte.
	var want SchemaBitWriter
	for range 4 {
		want.WriteBit(false)
	}
	for at := 233; at < 843; at++ {
		want.WriteBit(readMSBUintBits(full, at, 1) != 0)
	}
	for range 3 {
		want.WriteBit(false)
	}
	got := BuildTalentStateDelta(state)
	if !bytes.Equal(got, want.Bytes()) {
		t.Fatalf("talent delta differs from retail\ngot %x\nwant %x", got, want.Bytes())
	}
}

func TestImportWireProjectionSurvivesCapturedRefreshAndKeepsOtherFields(t *testing.T) {
	ctx := context.Background()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "import.sqlite"), "none")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	a, err := store.ResolveRPCNAccount(ctx, "issuer", "wireimport", "Wire Import")
	if err != nil {
		t.Fatal(err)
	}
	scoped, _ := store.WithAccount(ctx, a.ID)
	raw, err := os.ReadFile("../db/testdata/bungie_weapon_roll.json")
	if err != nil {
		t.Fatal(err)
	}
	var weapon identity.Item
	if err = json.Unmarshal(raw, &weapon); err != nil {
		t.Fatal(err)
	}
	snapshot := identity.Snapshot{MembershipType: 1, MembershipID: "source", Character: identity.Character{Base: identity.CharacterBase{MembershipID: "source", CharacterID: "char", ClassType: 0}, Level: 40}, Progression: json.RawMessage(`{}`), Inventory: identity.Inventory{Buckets: map[string][]identity.Bucket{"Equippable": {{Items: []identity.Item{weapon}}}}}}
	result, err := scoped.ImportBungieCharacter(ctx, snapshot)
	if err != nil {
		t.Fatal(err)
	}
	states, err := scoped.ItemTalentsForCharacter(ctx, result.CharacterID)
	if err != nil || len(states) != 1 {
		t.Fatal(states, err)
	}
	key, _ := parseHexUint64(states[0].RuntimeKeyHex)
	def, _ := investment.APIItemByHash(weapon.Hash)
	stale := projectRuntimeItemRow(key, def.RawKind)
	input, _ := (ResourceList{Parents: []ResourceParent{{Type: 4, Key: defaultAccountParentKey, Children: []ResourceChild{{Token: runtimeItemChildToken, Key: key, Body: stale}, {Token: runtimeItemChildToken, Key: key + 1000, Body: []byte{1, 2, 3}}}}}}).MarshalPayload()
	projected, err := ProjectPersistedItemTalents(ctx, scoped, result.CharacterID, input)
	if err != nil {
		t.Fatal(err)
	}
	list, err := ParseResourceListPayload(projected)
	if err != nil {
		t.Fatal(err)
	}
	children := list.Parents[0].Children
	if len(children) != 3 || !bytes.Equal(children[0].Body, stale) || children[2].Key != key || !bytes.Equal(children[2].Body, buildImportedItemDelta(states[0].State)) {
		t.Fatal(children)
	}
	again, err := ProjectPersistedItemTalents(ctx, scoped, result.CharacterID, projected)
	if err != nil || !bytes.Equal(again, projected) {
		t.Fatal("projection is not idempotent", err)
	}
	other, err := store.ResolveRPCNAccount(ctx, "issuer", "otherimport", "Other")
	if err != nil {
		t.Fatal(err)
	}
	foreign, _ := store.WithAccount(ctx, other.ID)
	untouched, err := ProjectPersistedItemTalents(ctx, foreign, result.CharacterID, input)
	if err != nil || !bytes.Equal(untouched, input) {
		t.Fatal("projected another owner's talent state", err)
	}
	refs, err := scoped.ListSelectedItemReferences(ctx, result.CharacterID)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, ref := range refs {
		if ref.RuntimeKeyHex == states[0].RuntimeKeyHex {
			found = ref.Slot == 93
		}
	}
	if !found {
		t.Fatal("imported primary is outside its package bucket range", refs)
	}
}

func TestArmorAndShaderUseSameSlotsInSelectedAndGameplayEquipment(t *testing.T) {
	items := []db.Item{{RuntimeKeyHex: "6001000000000031", Bucket: "helmet", Container: "equipped", RawBAPKind: 0x8158}, {RuntimeKeyHex: "6001000000000032", Bucket: "shader", Container: "equipped", RawBAPKind: 0x954b}}
	var baseline [20]uint64
	p := ResourceParent{Children: []ResourceChild{{Token: selectedCharacterSummaryChildToken, Key: selectedCharacterResourceKey, Body: buildSelectedEquipmentBody(baseline)}}}
	if err := projectEquippedWeapons(&p, items); err != nil {
		t.Fatal(err)
	}
	keys, present, err := selectedEquipmentPrefix(p.Children[len(p.Children)-1].Body)
	if err != nil || !present || keys[1] != 0x6001000000000031 || keys[13] != 0x6001000000000032 {
		t.Fatal(keys, err)
	}
	body, err := buildGameplayEquipmentBody(items)
	if err != nil {
		t.Fatal(err)
	}
	// Decode the sparse 80801702 equipment wrapper, independently of the builder.
	r := newBubbleReader(body)
	r.u(3)
	if !r.bit() {
		t.Fatal("missing identity wrapper")
	}
	r.u(6)
	if !r.bit() {
		t.Fatal("missing equipment")
	}
	for slot := range 20 {
		hasKey := r.bit()
		var key uint64
		if hasKey {
			key = r.u(64)
		}
		hasKind := r.bit()
		if hasKind {
			r.u(16)
		}
		r.u(4)
		if (slot == 1 || slot == 13) != hasKey || hasKey != hasKind || (hasKey && key != keys[slot]) {
			t.Fatal("wrong gameplay equipment", slot, key)
		}
	}
	if r.err != nil {
		t.Fatal(r.err)
	}
}

func TestImportedDyeAndLevelWireFields(t *testing.T) {
	var w SchemaBitWriter
	writeEquipmentDyes(&w, []db.ItemDye{{Channel: 5, Color: 4276}})
	r := newBubbleReader(w.Bytes())
	if !r.bit() {
		t.Fatal("missing dye override")
	}
	for n := range 6 {
		if !r.bit() {
			t.Fatal("channel absent")
		}
		channel := int(r.u(8)) - 128
		if !r.bit() {
			t.Fatal("color absent")
		}
		color := int(r.u(16)) - 32768
		if n == 0 {
			if channel != 5 || color != 4276 {
				t.Fatal(channel, color)
			}
		} else if channel != -1 || color != -1 {
			t.Fatal("stale dye channel", n, channel, color)
		}
	}
	if r.err != nil {
		t.Fatal(r.err)
	}
	state := investment.TalentState{ItemLevel: 48, RequiredLevel: 40, QualityLevel: 0, Grid: 326, Progression: 228}
	body := buildImportedItemDelta(state)
	r = newBubbleReader(body)
	if r.u(2) != 0 || !r.bit() {
		t.Fatal("unexpected item root prefix")
	}
	for _, want := range []int{48, 40} {
		if !r.bit() {
			t.Fatal("missing level")
		}
		if got := int64(r.u(32)) - 2147483648; got != int64(want) {
			t.Fatal(got, want)
		}
	}
	if !r.bit() || r.u(16) != 32768 || r.bit() || !r.bit() {
		t.Fatal("bad quality/talent prefix")
	}
}
