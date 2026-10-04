package db

import (
	"context"
	"database/sql"
)

// Require callers to provide membership identity. SQLite cannot drop a column
// default directly: replacing just this column preserves the account table and
// all incoming foreign keys. Triggers retain NOT NULL semantics on upgraded
// tables; fresh tables have the ordinary NOT NULL column constraint.
func removeAccountParentDefaultTx(ctx context.Context, tx *transaction) error {
	if tx.postgres {
		_, err := tx.ExecContext(ctx, `ALTER TABLE accounts ALTER COLUMN parent_key_hex DROP DEFAULT`)
		return err
	}
	rows, err := tx.QueryContext(ctx, `PRAGMA table_info(accounts)`)
	if err != nil {
		return err
	}
	hasDefault := false
	for rows.Next() {
		var index, notNull, primary int
		var name, kind string
		var value sql.NullString
		if err := rows.Scan(&index, &name, &kind, &notNull, &value, &primary); err != nil {
			rows.Close()
			return err
		}
		if name == "parent_key_hex" {
			hasDefault = value.Valid
		}
	}
	err = rows.Err()
	rows.Close()
	if err != nil || !hasDefault {
		return err
	}
	for _, statement := range []string{
		`ALTER TABLE accounts ADD COLUMN explicit_parent_key TEXT`,
		`UPDATE accounts SET explicit_parent_key=parent_key_hex`,
		`DROP INDEX IF EXISTS accounts_parent_key_unique`,
		`ALTER TABLE accounts DROP COLUMN parent_key_hex`,
		`ALTER TABLE accounts RENAME COLUMN explicit_parent_key TO parent_key_hex`,
		`CREATE UNIQUE INDEX accounts_parent_key_unique ON accounts(parent_key_hex)`,
		`CREATE TRIGGER accounts_parent_required_insert BEFORE INSERT ON accounts WHEN NEW.parent_key_hex IS NULL BEGIN SELECT RAISE(ABORT, 'account parent key required'); END`,
		`CREATE TRIGGER accounts_parent_required_update BEFORE UPDATE OF parent_key_hex ON accounts WHEN NEW.parent_key_hex IS NULL BEGIN SELECT RAISE(ABORT, 'account parent key required'); END`,
	} {
		if _, err := tx.ExecContext(ctx, statement); err != nil {
			return err
		}
	}
	return nil
}
