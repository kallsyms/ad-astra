package main

import (
	"path/filepath"
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
	"github.com/kallsyms/ad-astra/v2/internal/testfixture/dbfixture"
)

func TestPreparedMainQuestFixturePreservesUncompletedWretchedAndNoGameplayReceipts(t *testing.T) {
	ctx := t.Context()
	path := filepath.Join(t.TempDir(), "local-fixture.sqlite")
	store, err := dbfixture.Open(ctx, path, "account")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	created, err := store.CreateCharacter(ctx, db.CreateCharacterInput{Class: "hunter", Race: "awoken", Gender: "masculine"})
	if err != nil {
		t.Fatal(err)
	}
	character := created.Character
	// Explicit test starting-rank scaffold. The command itself never changes
	// level, equipment, history or an activity's gameplay state.
	if _, err := store.DB().ExecContext(ctx, `UPDATE characters SET level=40 WHERE id=?`, character.ID); err != nil {
		t.Fatal(err)
	}
	level, known := investment.ProgressionByHash(investment.ProgressionCharacterLevel)
	if !known || len(level.Steps) < 40 {
		t.Fatal("source level progression missing")
	}
	var xp int64
	for _, amount := range level.Steps[:40] {
		xp += amount
	}
	if _, err := store.DB().ExecContext(ctx, `INSERT INTO reward_progressions(character_id,slot,value0,value1,value2) VALUES(?,?,?,0,0) ON CONFLICT(character_id,slot) DO UPDATE SET value0=excluded.value0`,
		character.ID, level.Slot, xp); err != nil {
		t.Fatal(err)
	}
	definition, known := investment.APIItemByHash(16529350)
	if !known {
		t.Fatal("source Wretched step missing")
	}
	item, err := store.GrantItem(ctx, db.GrantItemInput{OwnerAccountID: character.AccountID, CharacterID: character.ID,
		PublicHash: int64(definition.Hash), RawBAPKind: int(definition.RawKind), Name: definition.Name, Bucket: "quest", Container: "backpack", StackCount: 1})
	if err != nil {
		t.Fatal(err)
	}
	// Supply the unrelated Wretched step's current native stage alongside its
	// item. The campaign fixture must preserve both parts of this progress.
	slot, stage, known := investment.OrbisQuestStageByPublicHash(definition.Hash)
	if !known {
		t.Fatal("source Wretched scalar missing")
	}
	values, err := investment.OrbisCharacterNativeValues(character.ProgressionJSON)
	if err != nil || len(values) != investment.NativeValueEntryCount {
		t.Fatal("fresh PS4 character lacks native scalars", err)
	}
	values[slot] = stage
	if _, err := store.UpdateCharacterProgression(ctx, character.ID, map[string]any{"orbis_native_values": values}); err != nil {
		t.Fatal(err)
	}
	quest, known := investment.QuestByRawKind(definition.RawKind)
	if !known {
		t.Fatal("Wretched objective unavailable")
	}
	if _, _, err := store.ApplyQuestProgress(ctx, db.QuestProgressMutation{CharacterID: character.ID, RuntimeKeyHex: item.RuntimeKeyHex,
		EventID: "fixture-owned-Wretched-zero", Mode: "set", Objectives: []db.QuestObjectiveChange{{Hash: quest.Objectives[0].Hash, Value: 0}}}); err != nil {
		t.Fatal(err)
	}
	readWretched := func() db.QuestProgress {
		t.Helper()
		states, err := store.ListQuestProgress(ctx, character.ID)
		if err != nil {
			t.Fatal(err)
		}
		for _, state := range states {
			if state.RuntimeKeyHex == item.RuntimeKeyHex {
				return state
			}
		}
		t.Fatal("independently owned Wretched state disappeared")
		return db.QuestProgress{}
	}
	before := readWretched()
	profileBefore, err := store.Character(ctx, character.ID)
	if err != nil {
		t.Fatal(err)
	}
	legacyBefore, err := investment.CharacterNativeValues(profileBefore.ProgressionJSON)
	if err != nil {
		t.Fatal(err)
	}
	result, err := run(path, character.AccountID, character.ID, "test-local-Store-created-prerequisite")
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Supplied) != 13 || result.MainClaims != 13 || result.CampaignScalar != -1 || result.CacheKeysAdded != 1 ||
		result.SwordAdded || result.ActivityAwardsSupplied || result.NativeEventsSupplied || result.EarnedCampaignGameplay {
		t.Fatal("prepared fixture misreported its supplied scope", result)
	}
	after := readWretched()
	if !reflect.DeepEqual(after, before) {
		t.Fatal("campaign fixture altered the independently owned Wretched step")
	}
	profileAfter, err := store.Character(ctx, character.ID)
	if err != nil {
		t.Fatal(err)
	}
	values, err = investment.OrbisCharacterNativeValues(profileAfter.ProgressionJSON)
	if err != nil || values[156] != 200 || values[159] != -1 {
		t.Fatal("prepared fixture missed source terminal or changed Wretched stage", err)
	}
	legacyAfter, err := investment.CharacterNativeValues(profileAfter.ProgressionJSON)
	if err != nil || !reflect.DeepEqual(legacyAfter, legacyBefore) {
		t.Fatal("campaign fixture changed legacy values", err)
	}
	for _, table := range []string{"activity_awards", "game_instances", "native_activity_results"} {
		var count int
		if err := store.DB().QueryRowContext(ctx, "SELECT COUNT(*) FROM "+table).Scan(&count); err != nil || count != 0 {
			t.Fatal("prepared quest claims fabricated gameplay/film receipts", table, count, err)
		}
	}
	replay, err := run(path, character.AccountID, character.ID, "test-replay")
	if err != nil || len(replay.Supplied) != 0 || replay.CacheKeysAdded != 0 || replay.MainClaims != 13 {
		t.Fatal("replaying fixture changed its committed result", replay, err)
	}
	if result.Evidence != "test-local-Store-created-prerequisite" {
		t.Fatal("supplied fixture provenance omitted from receipt", result.Evidence)
	}
}
