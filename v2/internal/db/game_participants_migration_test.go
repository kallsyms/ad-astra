package db

import (
	"bytes"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

const gameParticipantsMigrationName = "durable-game-participants"

func TestGameParticipantFreshStoreRecordsMigration(t *testing.T) {
	store, _ := newParticipantTestCharacters(t)
	var count int
	if err := store.db.QueryRowContext(t.Context(), `SELECT count(*) FROM game_participants`).Scan(&count); err != nil || count != 0 {
		t.Fatal("fresh store lacks its participant table", count, err)
	}
	var before, after string
	if err := store.db.QueryRowContext(t.Context(), `SELECT applied_at FROM schema_migrations WHERE name=?`, gameParticipantsMigrationName).Scan(&before); err != nil {
		t.Fatal("fresh schema omitted the independently named migration", err)
	}
	if err := store.migrate(t.Context()); err != nil {
		t.Fatal(err)
	}
	if err := store.db.QueryRowContext(t.Context(), `SELECT applied_at FROM schema_migrations WHERE name=?`, gameParticipantsMigrationName).Scan(&after); err != nil || before != after {
		t.Fatal("ordinary startup rewrote the completed migration", before, after, err)
	}
}

func TestGameParticipantUpgradeReopensExistingStoreAndScopesBothAccounts(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pre-participant.sqlite")
	store, players := newParticipantTestCharactersAtPath(t, path)
	host, guest := players[0], players[1]
	runtime, err := game.Open(t.Context(), t.Name(), host.owner(), "dark-within", game.DarkWithinScript, host.store)
	if err != nil {
		t.Fatal(err)
	}
	if err := runtime.Dispatch(t.Context(), game.Event{ID: "created", Type: "activity.created"}); err != nil {
		t.Fatal(err)
	}
	stateBefore, err := store.LoadGameState(t.Context(), t.Name())
	if err != nil {
		t.Fatal(err)
	}
	beforeItems := map[string][]Item{}
	for _, player := range []participantTestCharacter{host, guest} {
		items, err := player.store.ItemsForCharacter(t.Context(), player.character.ID)
		if err != nil {
			t.Fatal(err)
		}
		beforeItems[player.character.ID] = items
	}
	// Reproduce the deployed pre-feature shape: all previous named steps,
	// including adopt-game-schema, are complete; the new table and its own
	// migration are absent. Do not erase/replay adoption to repair this fixture.
	var featureVersion int
	if err := store.db.QueryRowContext(t.Context(), `SELECT version FROM schema_migrations WHERE name=?`, gameParticipantsMigrationName).Scan(&featureVersion); err != nil || featureVersion <= 1 {
		t.Fatal("participant migration missing or not after initial schema adoption", featureVersion, err)
	}
	if _, err := store.db.ExecContext(t.Context(), `DROP TABLE game_participants`); err != nil {
		t.Fatal(err)
	}
	if _, err := store.db.ExecContext(t.Context(), `DELETE FROM schema_migrations WHERE version>=?`, featureVersion); err != nil {
		t.Fatal(err)
	}
	type migrationReceipt struct {
		Version       int
		Name, Applied string
	}
	readHistory := func(store *Store) []migrationReceipt {
		t.Helper()
		rows, err := store.db.QueryContext(t.Context(), `SELECT version,name,applied_at FROM schema_migrations WHERE version<? ORDER BY version`, featureVersion)
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		var receipts []migrationReceipt
		for rows.Next() {
			var receipt migrationReceipt
			if err := rows.Scan(&receipt.Version, &receipt.Name, &receipt.Applied); err != nil {
				t.Fatal(err)
			}
			receipts = append(receipts, receipt)
		}
		if err := rows.Err(); err != nil {
			t.Fatal(err)
		}
		return receipts
	}
	beforeHistory := readHistory(store)
	if len(beforeHistory) == 0 || beforeHistory[0].Name != "adopt-game-schema" {
		t.Fatal("fixture lacks prior migration history starting from adopt-game-schema", beforeHistory)
	}
	if err := guest.store.DepartGameParticipant(t.Context(), t.Name(), guest.account.ID, guest.character.ID); err == nil {
		t.Fatal("pre-feature fixture unexpectedly contains the participant table")
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	upgraded, err := openBackendStore(t, t.Context(), path, "none")
	if err != nil {
		t.Fatal(err)
	}
	defer upgraded.Close()
	if history := readHistory(upgraded); !reflect.DeepEqual(history, beforeHistory) {
		t.Fatal("upgrade rewrote previous migration receipts", history)
	}
	stateAfter, err := upgraded.LoadGameState(t.Context(), t.Name())
	if err != nil || !bytes.Equal(stateBefore, stateAfter) {
		t.Fatal("participant upgrade rewrote existing mission state", err)
	}
	for _, player := range []*participantTestCharacter{&host, &guest} {
		player.store, err = upgraded.WithAccount(t.Context(), player.account.ID)
		if err != nil {
			t.Fatal(err)
		}
		character, err := player.store.Character(t.Context(), player.character.ID)
		if err != nil || !reflect.DeepEqual(character, player.character) {
			t.Fatal("upgrade changed the selected character's durable state", err)
		}
		items, err := player.store.ItemsForCharacter(t.Context(), player.character.ID)
		if err != nil || !reflect.DeepEqual(items, beforeItems[player.character.ID]) {
			t.Fatal("upgrade changed earned inventory", err)
		}
	}
	if err := guest.store.AdmitGameParticipant(t.Context(), t.Name(), guest.account.ID, guest.character.ID); err != nil {
		t.Fatal("upgraded guest view cannot admit its own character", err)
	}
	var active int
	if err := upgraded.db.QueryRowContext(t.Context(), `SELECT active FROM game_participants WHERE instance_id=? AND account_id=? AND character_id=?`, t.Name(), guest.account.ID, guest.character.ID).Scan(&active); err != nil || active != 1 {
		t.Fatal("scoped admission did not reach the reopened root database", active, err)
	}
	if err := host.store.DepartGameParticipant(t.Context(), t.Name(), guest.account.ID, guest.character.ID); err == nil {
		t.Fatal("upgraded host view borrowed the guest's participation authority")
	}
	if err := guest.store.DepartGameParticipant(t.Context(), t.Name(), guest.account.ID, guest.character.ID); err != nil {
		t.Fatal("upgraded guest view cannot persist its own departure", err)
	}
	if err := upgraded.db.QueryRowContext(t.Context(), `SELECT active FROM game_participants WHERE instance_id=? AND character_id=?`, t.Name(), guest.character.ID).Scan(&active); err != nil || active != 0 {
		t.Fatal("scoped departure did not reach the reopened root database", active, err)
	}
}
