package db

import (
	"testing"
)

const gameParticipantsMigrationName = "orbis-56578-initial"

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
