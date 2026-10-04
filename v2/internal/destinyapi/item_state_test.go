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
	base := view["characterBase"].(map[string]any)
	if base["powerLevel"] != 335 || base["stats"].(map[string]any)["STAT_LIGHT"].(map[string]any)["value"] != 335 {
		t.Fatal("source Light leaked into API", base)
	}
	items, err := store.ItemsForCharacter(ctx, result.CharacterID)
	if err != nil || len(items) != 1 {
		t.Fatal(items, err)
	}
	item := itemView(ctx, store, items[0])
	if item["primaryStat"].(map[string]any)["value"] != 335 || item["itemLevel"] != 48 {
		t.Fatal("source Attack leaked into API or base level was changed", item)
	}
	// Ghosts and artifacts also have Defense, despite not all being classified
	// as armor in the manifest. Their primary stat must not disappear in the API.
	for _, bucket := range []string{"ghost", "artifact"} {
		def := investment.APIItemDefinition{BucketHash: investment.BucketHash(bucket)}
		item := storedItemView(ctx, store, items[0], def, map[string]any{})
		stat := item["primaryStat"].(map[string]any)
		if stat["value"] != 335 || stat["statHash"] != investment.StatDefense {
			t.Fatal(bucket, stat)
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
	if view["itemLevel"] != 8 || view["qualityLevel"] != 23 || view["equipRequiredLevel"] != 5 || view["providerOnly"] != "preserved" {
		t.Fatal(view)
	}
	if view["canEquip"] != false || view["cannotEquipReason"] != db.EquipFailedLevel {
		t.Fatal("stale eligibility", view)
	}
	stat := view["primaryStat"].(map[string]any)
	if stat["statHash"] != investment.StatAttack || stat["value"] != 19 {
		t.Fatal(stat)
	}
	def, _ := investment.APIItemByRawKind(0x8e0e)
	grid, _ := investment.TalentGridByHash(def.TalentGridHash)
	if len(view["nodes"].([]any)) != len(grid.Nodes) {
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
	if view["canEquip"] != true || view["cannotEquipReason"] != 0 {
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
	if view["emblemPath"] != "" || view["backgroundPath"] != "" {
		t.Fatal("previous emblem art survived", view)
	}
	stats := view["characterBase"].(map[string]any)["stats"].(map[string]any)
	if len(stats) != 1 || stats["STAT_LIGHT"] == nil {
		t.Fatal("stale aggregate stats", stats)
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
	view := storedItemView(ctx, store, item, def, map[string]any{"stats": []any{999}, "nodes": []any{999}, "talentGridHash": 999, "progression": map[string]any{"currentProgress": 999}, "providerOnly": "kept"})
	if len(view["stats"].([]any)) != 0 || len(view["nodes"].([]any)) != 0 || view["progression"] != nil || view["talentGridHash"] != def.TalentGridHash || view["providerOnly"] != "kept" {
		t.Fatal(view)
	}
}
