package db

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"testing"
)

// Run the same persistence contract against either backend. Every temp SQLite
// path maps to an isolated PostgreSQL schema; reopen tests retain their schema.
func openBackendStore(t *testing.T, ctx context.Context, path, seed string) (*Store, error) {
	t.Helper()
	dsn := os.Getenv("D1_TEST_POSTGRES")
	if dsn == "" {
		return openFixture(ctx, path, seed)
	}
	u, err := url.Parse(dsn)
	if err != nil {
		return nil, err
	}
	name := fmt.Sprintf("test_%x", sha256.Sum256([]byte(path)))[:40]
	admin, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, err
	}
	defer admin.Close()
	if _, err = admin.ExecContext(ctx, "CREATE SCHEMA IF NOT EXISTS "+name); err != nil {
		return nil, err
	}
	t.Cleanup(func() {
		d, e := sql.Open("pgx", dsn)
		if e == nil {
			defer d.Close()
			d.Exec("DROP SCHEMA IF EXISTS " + name + " CASCADE")
		}
	})
	q := u.Query()
	q.Set("search_path", name)
	u.RawQuery = q.Encode()
	return openFixture(ctx, u.String(), seed)
}

func TestCopyDurableStateToBackend(t *testing.T) {
	ctx := context.Background()
	source, err := openFixture(ctx, filepath.Join(t.TempDir(), "source.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer source.Close()
	if err = source.CommitGameState(ctx, "copied-mission", 0, []byte(`{"revision":1}`), []byte(`{"event_id":"awarded"}`), "awarded"); err != nil {
		t.Fatal(err)
	}
	target, err := openBackendStore(t, ctx, filepath.Join(t.TempDir(), "target.sqlite"), "none")
	if err != nil {
		t.Fatal(err)
	}
	defer target.Close()
	counts, err := source.CopyTo(ctx, target)
	if err != nil {
		t.Fatal(err)
	}
	if seen, err := target.GameEventSeen(ctx, "copied-mission", "awarded", 1); err != nil || !seen {
		t.Fatal("lost mission deduplication during copy", err)
	}
	if counts["characters"] == 0 || counts["items"] == 0 {
		t.Fatal("missing durable data", counts)
	}
	_, character, err := target.SelectedAccount(ctx)
	if err != nil || character.ID != "titan-light8" {
		t.Fatal("copied account selection", err)
	}
	if _, err = source.CopyTo(ctx, target); err == nil {
		t.Fatal("overwrote populated destination")
	}
	back, err := openFixture(ctx, filepath.Join(t.TempDir(), "roundtrip.sqlite"), "none")
	if err != nil {
		t.Fatal(err)
	}
	defer back.Close()
	returned, err := target.CopyTo(ctx, back)
	if err != nil {
		t.Fatal(err)
	}
	if seen, err := back.GameEventSeen(ctx, "copied-mission", "awarded", 1); err != nil || !seen {
		t.Fatal("lost mission deduplication during roundtrip", err)
	}
	if returned["items"] != counts["items"] {
		t.Fatal("roundtrip changed item count")
	}
}
