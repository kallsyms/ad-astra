package destinyapi

import (
	"context"
	"encoding/json"
	"os"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/identity"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func TestAPIImportedLightUsesTakenKingCap(t *testing.T) {
	s, c, _ := apiSetup(t)
	ctx := context.Background()
	store, err := s.Store.WithAccount(ctx, c.AccountID)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile("../db/testdata/bungie_weapon_roll.json")
	if err != nil {
		t.Fatal(err)
	}
	var weapon identity.Item
	if err = json.Unmarshal(raw, &weapon); err != nil {
		t.Fatal(err)
	}
	weapon.PrimaryStat.Value = 400
	weapon.Raw, err = json.Marshal(weapon)
	if err != nil {
		t.Fatal(err)
	}
	snap := identity.Snapshot{MembershipType: 1, MembershipID: "source", Character: identity.Character{
		Base: identity.CharacterBase{MembershipID: "source", CharacterID: "one", PowerLevel: 400}, Level: 40,
		Raw: json.RawMessage(`{"characterBase":{"powerLevel":400,"stats":{"STAT_LIGHT":{"value":400}}}}`),
	}, Progression: json.RawMessage(`{"levelProgression":{"progressionHash":1716568313,"currentProgress":346000}}`), Inventory: identity.Inventory{Buckets: map[string][]identity.Bucket{"Equippable": {{Items: []identity.Item{weapon}}}}}}
	result, err := store.ImportBungieCharacter(ctx, snap)
	if err != nil {
		t.Fatal(err)
	}
	imported, err := store.Character(ctx, result.CharacterID)
	if err != nil {
		t.Fatal(err)
	}
	account, err := store.Account(ctx, c.AccountID)
	if err != nil {
		t.Fatal(err)
	}
	view, err := storedCharView(ctx, store, account, imported)
	if err != nil {
		t.Fatal(err)
	}
	if view.CharacterBase.PowerLevel != 335 || view.CharacterBase.Stats["STAT_LIGHT"].Value != 335 {
		t.Fatal("source Light leaked into API", view.CharacterBase)
	}
	items, err := store.ItemsForCharacter(ctx, result.CharacterID)
	if err != nil || len(items) != 1 {
		t.Fatal(items, err)
	}
	item := itemView(ctx, store, items[0])
	if item.PrimaryStat == nil || item.PrimaryStat.Value != 335 || item.ItemLevel != 48 {
		t.Fatal("source Attack leaked into API or base level was changed", item)
	}
	// Ghosts and artifacts also have Defense, despite not all being classified
	// as armor in the manifest. Their primary stat must not disappear in the API.
	for _, bucket := range []string{"ghost", "artifact"} {
		def := investment.APIItemDefinition{BucketHash: investment.BucketHash(bucket)}
		item := storedItemView(ctx, store, items[0], def, itemViewDTO{})
		if item.PrimaryStat == nil || item.PrimaryStat.Value != 335 || item.PrimaryStat.StatHash != investment.StatDefense {
			t.Fatal(bucket, item.PrimaryStat)
		}
	}
}

func TestAPIUsesCurrentItemStateInsteadOfImportedSnapshot(t *testing.T) {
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
	_, err = store.DB().ExecContext(ctx, `INSERT INTO api_imported_items(item_id,source_json,equip_required_level) VALUES(?,?,?)`, item.ID, `{"itemLevel":999,"qualityLevel":999,"equipRequiredLevel":999,"canEquip":true,"cannotEquipReason":0,"nodes":[{"nodeHash":1}],"primaryStat":{"value":999},"providerOnly":"preserved"}`, 999)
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
	if view.ItemLevel != 8 || view.QualityLevel != 23 || view.EquipRequiredLevel != 5 || wire["providerOnly"] != "preserved" {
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
	// Lowering the current requirement must override the imported value too.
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
	_, err = store.UpdateCharacterProgression(ctx, c.ID, map[string]any{"bungie_character": map[string]any{
		"characterBase": map[string]any{"stats": map[string]any{"STAT_STRENGTH": map[string]any{"value": 999}}},
		"emblemHash":    999, "emblemPath": "/old-emblem.png", "backgroundPath": "/old-background.png",
	}})
	if err != nil {
		t.Fatal(err)
	}
	c, err = store.Character(ctx, c.ID)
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

func TestUnsupportedItemAggregationDoesNotReturnProviderSnapshot(t *testing.T) {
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
	applyItemSourceJSON(&base, []byte(`{"stats":[999],"nodes":[999],"talentGridHash":999,"progression":{"currentProgress":999},"providerOnly":"kept"}`))
	view := storedItemView(ctx, store, item, def, base)
	encoded, err := json.Marshal(view)
	if err != nil {
		t.Fatal(err)
	}
	var wire map[string]any
	if err := json.Unmarshal(encoded, &wire); err != nil {
		t.Fatal(err)
	}
	if len(view.Stats) != 0 || len(view.Nodes) != 0 || view.Progression != nil || view.TalentGridHash != def.TalentGridHash || wire["providerOnly"] != "kept" {
		t.Fatalf("view=%+v wire=%v", view, wire)
	}
}
