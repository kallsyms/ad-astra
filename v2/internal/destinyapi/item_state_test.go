package destinyapi

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func TestAPIUsesCurrentItemState(t *testing.T) {
	s, c, _ := apiSetup(t)
	ctx := context.Background()
	store, err := s.Store.WithAccount(ctx, c.AccountID)
	if err != nil {
		t.Fatal(err)
	}
	item, err := store.GrantItem(ctx, db.GrantItemInput{CharacterID: c.ID, RawBAPKind: 0x8e0e, Bucket: "primary", Container: "backpack", StackCount: 1, PowerLevel: 19})
	if err != nil {
		t.Fatal(err)
	}
	talent, err := store.ItemTalents(ctx, item.ID)
	if err != nil {
		t.Fatal(err)
	}
	talent.ItemLevel, talent.QualityLevel, talent.RequiredLevel = 8, 23, 5
	talent.XP = [3]int32{100, 20, 50}
	raw, _ := json.Marshal(talent)
	if _, err := store.DB().ExecContext(ctx, `UPDATE item_talent_state SET state_json=? WHERE item_id=?`, string(raw), item.ID); err != nil {
		t.Fatal(err)
	}
	view := itemView(ctx, store, item)
	encoded, err := json.Marshal(view)
	if err != nil {
		t.Fatal(err)
	}
	var wire map[string]any
	if err := json.Unmarshal(encoded, &wire); err != nil {
		t.Fatal(err)
	}
	if view.ItemLevel != 8 || view.QualityLevel != 23 || view.EquipRequiredLevel != 5 {
		t.Fatalf("view=%+v wire=%v", view, wire)
	}
	if view.CanEquip != false || view.CannotEquipReason != db.EquipFailedLevel {
		t.Fatal("stale eligibility", view)
	}
	if view.PrimaryStat == nil || view.PrimaryStat.StatHash != investment.StatAttack || view.PrimaryStat.Value != 19 {
		t.Fatal(view.PrimaryStat)
	}
	def, _ := investment.APIItemByRawKind(0x8e0e)
	grid, _ := investment.TalentGridByHash(def.TalentGridHash)
	if len(view.Nodes) != len(grid.Nodes) {
		t.Fatal("stale or incomplete talent nodes")
	}
	if err := store.APIMutate(ctx, db.APIMutation{CharacterID: c.ID, Action: "EquipItem", ItemKey: item.RuntimeKeyHex}); err == nil {
		t.Fatal("level requirement ignored")
	}
	// Lowering the current requirement makes the weapon eligible.
	talent.RequiredLevel = 1
	raw, _ = json.Marshal(talent)
	if _, err := store.DB().ExecContext(ctx, `UPDATE item_talent_state SET state_json=? WHERE item_id=?`, string(raw), item.ID); err != nil {
		t.Fatal(err)
	}
	view = itemView(ctx, store, item)
	if view.CanEquip != true || view.CannotEquipReason != 0 {
		t.Fatal("eligibility did not refresh", view)
	}
	if err := store.APIMutate(ctx, db.APIMutation{CharacterID: c.ID, Action: "EquipItem", ItemKey: item.RuntimeKeyHex}); err != nil {
		t.Fatal(err)
	}
}

func TestAPICharacterClearsStaleEmblemAndAggregateStats(t *testing.T) {
	s, c, _ := apiSetup(t)
	ctx := context.Background()
	store, err := s.Store.WithAccount(ctx, c.AccountID)
	if err != nil {
		t.Fatal(err)
	}
	a, err := store.Account(ctx, c.AccountID)
	if err != nil {
		t.Fatal(err)
	}
	view, err := storedCharView(ctx, store, a, c)
	if err != nil {
		t.Fatal(err)
	}
	if view.EmblemPath != "" || view.BackgroundPath != "" {
		t.Fatal("previous emblem art survived", view)
	}
	if len(view.CharacterBase.Stats) != 1 {
		t.Fatal("stale aggregate stats", view.CharacterBase.Stats)
	}
	if _, ok := view.CharacterBase.Stats["STAT_LIGHT"]; !ok {
		t.Fatal("missing STAT_LIGHT", view.CharacterBase.Stats)
	}
}

func TestUnsupportedItemAggregationUsesEmptyDefaults(t *testing.T) {
	s, c, _ := apiSetup(t)
	ctx := context.Background()
	store, err := s.Store.WithAccount(ctx, c.AccountID)
	if err != nil {
		t.Fatal(err)
	}
	item, err := store.GrantItem(ctx, db.GrantItemInput{CharacterID: c.ID, RawBAPKind: int(investment.BountyKindInvincible), Bucket: "bounty", Container: "inventory", StackCount: 1})
	if err != nil {
		t.Fatal(err)
	}
	def, _ := investment.APIItemByRawKind(investment.BountyKindInvincible)
	var base itemViewDTO
	view := storedItemView(ctx, store, item, def, base)
	encoded, err := json.Marshal(view)
	if err != nil {
		t.Fatal(err)
	}
	var wire map[string]any
	if err := json.Unmarshal(encoded, &wire); err != nil {
		t.Fatal(err)
	}
	if len(view.Stats) != 0 || len(view.Nodes) != 0 || view.Progression != nil || view.TalentGridHash != def.TalentGridHash {
		t.Fatalf("view=%+v wire=%v", view, wire)
	}
}
