package db

import (
	"path/filepath"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

// equippedItemsWithoutSlot lists equipped items that no equipment slot row
// references. Equipment readers join both, so such items are invisible to them.
func equippedItemsWithoutSlot(t *testing.T, store *Store) []string {
	t.Helper()
	rows, err := store.db.QueryContext(t.Context(), `SELECT i.runtime_key_hex FROM items i
		LEFT JOIN character_equipment e ON e.item_id = i.id AND e.character_id = i.character_id AND e.bucket = i.bucket
		WHERE i.container = 'equipped' AND e.item_id IS NULL`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var missing []string
	for rows.Next() {
		var key string
		if err := rows.Scan(&key); err != nil {
			t.Fatal(err)
		}
		missing = append(missing, key)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return missing
}

func seededCharacter(t *testing.T, store *Store) Character {
	t.Helper()
	characters, err := store.ListCharacters(t.Context())
	if err != nil || len(characters) == 0 {
		t.Fatal("seed has no character", err)
	}
	return characters[0]
}

func TestSeededEquippedItemsReceiveEarnedSubclassXP(t *testing.T) {
	store := openTestStore(t, t.Context())
	defer store.Close()
	if missing := equippedItemsWithoutSlot(t, store); len(missing) != 0 {
		t.Fatal("seeded equipped items lack slot rows", missing)
	}
	character := seededCharacter(t, store)
	const instance = "seeded-subclass-xp"
	if err := game.CreateUnscriptedActivity(t.Context(), instance, character.AccountID+"/"+character.ID, "cosmodrome-patrol", store); err != nil {
		t.Fatal(err)
	}
	level := investment.CharacterXPProgressions()[1]
	receipt, applied, err := store.ApplyActivityAward(t.Context(), ActivityAward{
		AccountID: character.AccountID, CharacterID: character.ID, InstanceID: instance, EventID: "seeded-base-xp",
		Progressions: []ActivityProgressionAward{{Slot: level.Slot, Amount: 5}},
	})
	if err != nil || !applied {
		t.Fatal(applied, err)
	}
	if receipt.SubclassXP == nil || receipt.SubclassXP.Amount != 5 {
		t.Fatal("earned XP did not reach the seeded character's equipped subclass", receipt.SubclassXP)
	}
}

func TestEquipmentSlotBackfillRepairsContainerOnlyStores(t *testing.T) {
	path := filepath.Join(t.TempDir(), "container-only-equipment.sqlite")
	store, err := openBackendStore(t, t.Context(), path, "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	character := seededCharacter(t, store)
	// Reproduce stores written before seeds recorded slot rows, plus one
	// ambiguous bucket that the backfill must not resolve by guessing.
	if _, err := store.db.ExecContext(t.Context(), `DELETE FROM character_equipment`); err != nil {
		t.Fatal(err)
	}
	var ambiguousBucket string
	if err := store.db.QueryRowContext(t.Context(), `SELECT bucket FROM items WHERE character_id=? AND container='equipped' AND bucket<>'subclass' ORDER BY bucket LIMIT 1`, character.ID).Scan(&ambiguousBucket); err != nil {
		t.Fatal(err)
	}
	if _, err := store.db.ExecContext(t.Context(), `UPDATE items SET container='equipped' WHERE id=(SELECT id FROM items WHERE character_id=? AND bucket=? AND container<>'equipped' ORDER BY id LIMIT 1)`, character.ID, ambiguousBucket); err != nil {
		t.Fatal(err)
	}
	var ambiguousCount int
	if err := store.db.QueryRowContext(t.Context(), `SELECT count(*) FROM items WHERE character_id=? AND bucket=? AND container='equipped'`, character.ID, ambiguousBucket).Scan(&ambiguousCount); err != nil || ambiguousCount != 2 {
		t.Fatal("fixture needs a second unequipped item in the ambiguous bucket", ambiguousBucket, ambiguousCount, err)
	}
	if _, err := store.db.ExecContext(t.Context(), `DELETE FROM schema_migrations WHERE version>=(SELECT version FROM schema_migrations WHERE name='equipped-container-slot-rows')`); err != nil {
		t.Fatal(err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}

	upgraded, err := openBackendStore(t, t.Context(), path, "none")
	if err != nil {
		t.Fatal(err)
	}
	defer upgraded.Close()
	missing := equippedItemsWithoutSlot(t, upgraded)
	if len(missing) != 2 {
		t.Fatal("backfill should repair every unambiguous slot and leave only the ambiguous pair", missing)
	}
	var slotRows int
	if err := upgraded.db.QueryRowContext(t.Context(), `SELECT count(*) FROM character_equipment WHERE character_id=? AND bucket=?`, character.ID, ambiguousBucket).Scan(&slotRows); err != nil || slotRows != 0 {
		t.Fatal("backfill guessed an occupant for an ambiguous bucket", slotRows, err)
	}
}
