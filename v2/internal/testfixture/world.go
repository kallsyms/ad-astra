// Package testfixture loads historical accounts for offline regression tests.
package testfixture

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"strings"
)

// The Tower and Guardian rows are the capture-derived regression profiles
// from 372a6a0b, with fixed timestamps and explicit foreign-key ordering.
//
//go:embed testdata/*.sql
var worlds embed.FS

const accountRow = "INSERT INTO accounts(id,display_name,parent_key_hex,selected_character_id,service_token_hex,created_at,updated_at) VALUES('local-account','User_1','4000000007bad13f','','0000f1376a2dc728','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')"

// Load materializes the named fixture once. Reopening a database preserves
// mutations made since the first load. Each captured row has explicit columns.
func Load(ctx context.Context, pool *sql.DB, postgres bool, seed string) error {
	var script string
	switch seed {
	case "", "none":
		return nil
	case "account":
		script = accountRow
	case "tower-solo-gold", "guardian-intro":
		data, err := worlds.ReadFile("testdata/" + seed + ".sql")
		if err != nil {
			return err
		}
		script = string(data)
	default:
		return fmt.Errorf("unknown test fixture %q", seed)
	}
	tx, err := pool.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var count int
	if err := tx.QueryRowContext(ctx, "SELECT count(*) FROM accounts").Scan(&count); err != nil {
		return err
	}
	if count != 0 {
		return nil
	}
	for _, statement := range strings.Split(strings.TrimSpace(script), "\n") {
		if _, err := tx.ExecContext(ctx, statement); err != nil {
			return fmt.Errorf("load %s: %w", seed, err)
		}
	}
	if postgres {
		// Captured keys above the sequence's start must remain reserved.
		for resource, sequence := range map[int]string{2: "runtime_key_seq_character", 6: "runtime_key_seq_item"} {
			q := "SELECT setval('" + sequence + "', last_key, true) FROM runtime_key_high_water WHERE resource_type=$1 AND last_key >= (SELECT last_value FROM " + sequence + ")"
			if _, err := tx.ExecContext(ctx, q, resource); err != nil {
				return err
			}
		}
	}
	return tx.Commit()
}
