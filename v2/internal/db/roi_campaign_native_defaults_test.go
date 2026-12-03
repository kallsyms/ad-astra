package db

import (
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func TestROINativeFreshCharacterDefaultsStayBuildScoped(t *testing.T) {
	store, account, legacyID, _ := freshQuestCharacterStore(t)
	legacy, err := store.Character(t.Context(), legacyID)
	if err != nil {
		t.Fatal(err)
	}
	if values, err := investment.OrbisCharacterNativeValues(legacy.ProgressionJSON); err != nil || values != nil {
		t.Fatal("default creation synthesized a native baseline", err)
	}
	native, err := store.CreateCharacter(t.Context(), CreateCharacterInput{AccountID: account, Class: "hunter", Race: "awoken", Gender: "masculine", OrbisNativeDefaults: true})
	if err != nil {
		t.Fatal(err)
	}
	values, err := investment.OrbisCharacterNativeValues(native.Character.ProgressionJSON)
	if err != nil || len(values) != 1024 {
		t.Fatal("native creation omitted its source-qualified complete baseline", err)
	}
	for slot, value := range values {
		if value != 0 {
			t.Fatal("fresh constructor invented a nonzero scalar", slot, value)
		}
	}
}

func TestROILocalNativeDefaultsUseOwnedQuestAndPreserveLaterValues(t *testing.T) {
	store, account, cid, _ := freshQuestCharacterStore(t)
	setQuestCharacterRank(t, store, cid, 40)
	before, err := store.Character(t.Context(), cid)
	if err != nil {
		t.Fatal(err)
	}
	legacy, err := investment.CharacterNativeValues(before.ProgressionJSON)
	if err != nil {
		t.Fatal(err)
	}
	roiQuestInstance(t, store, account, cid, "default-king-admission", "king-of-the-mountain", 103493304, false)
	if _, applied, err := store.ApplyQuestActivityStart(t.Context(), account, cid, "default-king-admission"); err != nil || !applied {
		t.Fatal("ordinary acquisition did not retain the actual King step", applied, err)
	}
	if applied, err := store.AdoptLocalROICampaignNativeDefaults(t.Context(), cid, ""); err == nil || applied {
		t.Fatal("unknown origin adopted defaults without evidence")
	}
	if applied, err := store.AdoptLocalROICampaignNativeDefaults(t.Context(), cid, "test-local-Store-create-and-owned-King"); err != nil || !applied {
		t.Fatal("attested local fixture failed to adopt source defaults", applied, err)
	}
	character, err := store.Character(t.Context(), cid)
	if err != nil {
		t.Fatal(err)
	}
	values, err := investment.OrbisCharacterNativeValues(character.ProgressionJSON)
	if err != nil || values[159] != 100 {
		t.Fatal("adoption did not derive actual owned King stage", values, err)
	}
	if after, err := investment.CharacterNativeValues(character.ProgressionJSON); err != nil || !reflect.DeepEqual(after, legacy) {
		t.Fatal("native baseline adoption altered the legacy vector", err)
	}
	values[17], values[999] = 777, -7
	if _, err := store.UpdateCharacterProgression(t.Context(), cid, map[string]any{"orbis_native_values": values}); err != nil {
		t.Fatal(err)
	}
	roiQuestInstance(t, store, account, cid, "default-earned-king", "king-of-the-mountain", 103493304, true)
	award := ActivityAward{AccountID: account, CharacterID: cid, InstanceID: "default-earned-king", EventID: "mission-complete", CompletionCommandID: "native-ending-retired"}
	if receipt, applied, err := store.ApplyActivityAward(t.Context(), award); err != nil || !applied || receipt.QuestChanges == nil {
		t.Fatal("earned King did not advance the adopted profile", applied, err)
	}
	if applied, err := store.AdoptLocalROICampaignNativeDefaults(t.Context(), cid, "replay"); err != nil || applied {
		t.Fatal("repeated adoption replaced an existing native vector", applied, err)
	}
	character, err = store.Character(t.Context(), cid)
	if err != nil {
		t.Fatal(err)
	}
	values, err = investment.OrbisCharacterNativeValues(character.ProgressionJSON)
	if err != nil || values[159] != 200 || values[17] != 777 || values[999] != -7 {
		t.Fatal("quest transition or replay erased owned native values", values, err)
	}
}

func TestROINativeDefaultsRejectImportedAndForeignProfiles(t *testing.T) {
	store, _, cid, _ := freshQuestCharacterStore(t)
	if _, err := store.UpdateCharacterProgression(t.Context(), cid, map[string]any{"created_by": "bungie-import"}); err != nil {
		t.Fatal(err)
	}
	if applied, err := store.AdoptLocalROICampaignNativeDefaults(t.Context(), cid, "operator-local-claim"); err == nil || applied {
		t.Fatal("imported profile accepted fresh defaults")
	}
	character, err := store.Character(t.Context(), cid)
	if err != nil {
		t.Fatal(err)
	}
	if values, err := investment.OrbisCharacterNativeValues(character.ProgressionJSON); err != nil || values != nil {
		t.Fatal("rejected import acquired a native baseline", err)
	}
	other, err := store.ResolveRPCNAccount(t.Context(), "fixture-issuer", "other-local-owner", "other")
	if err != nil {
		t.Fatal(err)
	}
	scoped, err := store.WithAccount(t.Context(), other.ID)
	if err != nil {
		t.Fatal(err)
	}
	if applied, err := scoped.AdoptLocalROICampaignNativeDefaults(t.Context(), cid, "foreign"); err == nil || applied {
		t.Fatal("foreign account adopted another character's baseline")
	}
	if _, err := store.DB().ExecContext(t.Context(), `UPDATE characters SET progression_json='null' WHERE id=?`, cid); err != nil {
		t.Fatal(err)
	}
	if applied, err := store.AdoptLocalROICampaignNativeDefaults(t.Context(), cid, "unknown-null-profile"); err == nil || applied {
		t.Fatal("unknown null profile adopted fresh defaults")
	}
}

func TestROILocalNativeDefaultsUseIndependentOwnedKovikStage(t *testing.T) {
	store, account, cid, _ := freshQuestCharacterStore(t)
	// Installed Kovik step2 is independently owned. Its grant supplies no
	// prior Bad Blood claim, campaign stage, history or activity completion.
	definition, known := investment.APIItemByHash(16529350)
	if !known || definition.RawKind != 0xa202 {
		t.Fatal("source Wretched step is unavailable")
	}
	if _, err := store.GrantItem(t.Context(), GrantItemInput{OwnerAccountID: account, CharacterID: cid,
		PublicHash: int64(definition.Hash), RawBAPKind: int(definition.RawKind), Name: definition.Name,
		Bucket: "quest", Container: "backpack", StackCount: 1}); err != nil {
		t.Fatal(err)
	}
	if applied, err := store.AdoptLocalROICampaignNativeDefaults(t.Context(), cid, "test-local-Store-created-owned-Wretched"); err != nil || !applied {
		t.Fatal("owned sidequest failed native baseline reconciliation", err)
	}
	character, err := store.Character(t.Context(), cid)
	if err != nil {
		t.Fatal(err)
	}
	values, err := investment.OrbisCharacterNativeValues(character.ProgressionJSON)
	if err != nil || values[156] != 200 || values[159] != 0 {
		t.Fatal("sidequest stage borrowed main campaign progression", values, err)
	}
	if claims, err := store.ListQuestRewardClaims(t.Context(), cid); err != nil || len(claims) != 0 {
		t.Fatal("baseline reconciliation manufactured a predecessor claim", claims, err)
	}
}

func TestROILocalNativeDefaultsRestoreOnlySourceTerminalClaim(t *testing.T) {
	store, _, cid, _ := freshQuestCharacterStore(t)
	steps := investment.ROICampaignQuestSteps()
	final := steps[len(steps)-1]
	// Explicit retained-terminal receipt scaffolding tests reconstruction only.
	// This is not an activity/vendor producer or native gameplay acceptance.
	if _, err := store.DB().ExecContext(t.Context(), `INSERT INTO quest_reward_claims(character_id,step_hash,runtime_key_hex,receipt_json) VALUES(?,?,?,?)`,
		cid, final.Item.Hash, "retained-final-step", "{}"); err != nil {
		t.Fatal(err)
	}
	before, err := store.ItemsForCharacter(t.Context(), cid)
	if err != nil {
		t.Fatal(err)
	}
	if applied, err := store.AdoptLocalROICampaignNativeDefaults(t.Context(), cid, "test-local-retained-final-claim"); err != nil || !applied {
		t.Fatal(err)
	}
	character, err := store.Character(t.Context(), cid)
	if err != nil {
		t.Fatal(err)
	}
	values, err := investment.OrbisCharacterNativeValues(character.ProgressionJSON)
	if err != nil || values[159] != -1 || values[156] != 0 {
		t.Fatal("terminal claim failed its exact source scalar", values, err)
	}
	after, err := store.ItemsForCharacter(t.Context(), cid)
	if err != nil || !reflect.DeepEqual(after, before) {
		t.Fatal("native defaults granted or retired an item", err)
	}
}
