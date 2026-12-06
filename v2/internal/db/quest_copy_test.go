package db

import (
	"path/filepath"
	"reflect"
	"testing"
)

func TestQuestLootAndTalentDecisionsSurviveDurableCopy(t *testing.T) {
	source, account, cid, _, kill, _ := questLootFixture(t, true)
	if _, _, err := source.RecordQuestPersonalKill(t.Context(), kill); err != nil {
		t.Fatal(err)
	}
	kill.EventID, kill.SourceSerial = "native-kill/2", 2
	if _, _, err := source.RecordQuestPersonalKill(t.Context(), kill); err != nil {
		t.Fatal(err)
	}
	state, err := source.ListQuestLootState(t.Context(), account, cid, kill.InstanceID, kill.LifetimeID)
	if err != nil || len(state.Slots) != 2 {
		t.Fatal("pending source allocations unavailable", state, err)
	}
	pickup := lootPickup(kill, state.Slots[0], "native-pickup/first")
	first, _, err := source.PickupQuestLoot(t.Context(), pickup)
	if err != nil {
		t.Fatal(err)
	}
	items, err := source.ItemsForCharacter(t.Context(), cid)
	if err != nil {
		t.Fatal(err)
	}
	var item Item
	for _, candidate := range items {
		if candidate.RawBAPKind == 0x82c6 {
			item = candidate
		}
	}
	talents, err := source.ItemTalents(t.Context(), item.ID)
	if err != nil {
		t.Fatal(err)
	}
	talents.XP = [3]int32{10000, 500, 200}
	// The copy fixture declares source-required Lift already acquired; the
	// operation being copied is the one actual Super purchase receipt.
	talents.Nodes[0] = 1
	talents.Abilities[3] = [3]int8{0, 0, 0}
	writeTalentFixture(t, source, item, talents)
	upgrade := TalentNodeUpgradeRequest{AccountID: account, CharacterID: cid, RequestID: "native-node/qualified", ItemKey: item.RuntimeKeyHex, NodeIndex: 20}
	upgraded, _, err := source.UpgradeItemTalent(t.Context(), upgrade)
	if err != nil {
		t.Fatal(err)
	}
	// The source may be PostgreSQL; a durable offline move must preserve both
	// consumed receipts and still-pending physical allocations across backends.
	destination, err := openFixture(t.Context(), filepath.Join(t.TempDir(), "copied.sqlite"), "none")
	if err != nil {
		t.Fatal(err)
	}
	defer destination.Close()
	counts, err := source.CopyTo(t.Context(), destination)
	if err != nil || counts["quest_loot_allocations"] != 2 || counts["quest_loot_pickups"] != 1 || counts["quest_loot_counters"] != 1 || counts["item_talent_upgrades"] != 1 {
		t.Fatal("durable move omitted source decisions", counts, err)
	}
	if retry, applied, err := destination.UpgradeItemTalent(t.Context(), upgrade); err != nil || applied || !reflect.DeepEqual(retry, upgraded) {
		t.Fatal("copied native upgrade lost its once receipt", retry, applied, err)
	}
	if retry, applied, err := destination.PickupQuestLoot(t.Context(), pickup); err != nil || applied || !reflect.DeepEqual(retry, first) {
		t.Fatal("copied consumed drop credited twice", retry, applied, err)
	}
	if _, applied, err := destination.RecordQuestPersonalKill(t.Context(), kill); err != nil || applied {
		t.Fatal("copied original kill allocated another drop", applied, err)
	}
	if _, applied, err := destination.PickupQuestLoot(t.Context(), lootPickup(kill, state.Slots[1], "native-pickup/second")); err != nil || !applied {
		t.Fatal("copied pending allocation could not be consumed", applied, err)
	}
	progress, err := destination.ListQuestProgress(t.Context(), cid)
	if err != nil || findQuestProgressKind(t, progress, 39118).Values[0] != 8 {
		t.Fatal("durable move changed original pickup credit", progress, err)
	}
}
