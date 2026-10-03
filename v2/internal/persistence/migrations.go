package persistence

import (
	"context"
	"database/sql"
	"fmt"
	"regexp"
	"time"
)

type Migration struct {
	Name  string
	Apply func(context.Context, *sql.Tx) error
}

var identifier = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

// Migrate adopts an empty legacy version table and applies pending versions in
// one transaction under a schema-adoption lock. Neither schema/data nor
// history advances on failure. Names make an unrelated or edited history fail
// closed instead of silently treating its version numbers as our own.
func Migrate(ctx context.Context, db *sql.DB, postgres bool, lockID int64, table string, migrations []Migration) error {
	if !identifier.MatchString(table) {
		return fmt.Errorf("invalid migration table %q", table)
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	// DDL adoption is infrequent and must remain exclusive between processes.
	// Ordinary mutations do not acquire this lock.
	if postgres {
		if _, err = tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock($1)", lockID); err != nil {
			return err
		}
	}
	if _, err = tx.ExecContext(ctx, "CREATE TABLE IF NOT EXISTS "+table+" (version BIGINT PRIMARY KEY, name TEXT NOT NULL, applied_at TEXT NOT NULL)"); err != nil {
		return err
	}
	columns, err := tableColumns(ctx, tx, table)
	if err != nil {
		return err
	}
	if !columns["version"] || !columns["applied_at"] {
		return fmt.Errorf("unsupported migration history shape in %s", table)
	}
	if !columns["name"] {
		var count int
		if err = tx.QueryRowContext(ctx, "SELECT count(*) FROM "+table).Scan(&count); err != nil {
			return err
		}
		if count != 0 {
			return fmt.Errorf("unsupported unnamed migration history in %s", table)
		}
		if _, err = tx.ExecContext(ctx, "ALTER TABLE "+table+" ADD COLUMN name TEXT NOT NULL DEFAULT ''"); err != nil {
			return err
		}
	}
	rows, err := tx.QueryContext(ctx, "SELECT version,name FROM "+table+" ORDER BY version")
	if err != nil {
		return err
	}
	applied := 0
	for rows.Next() {
		var version int
		var name string
		if err = rows.Scan(&version, &name); err != nil {
			rows.Close()
			return err
		}
		if version > len(migrations) {
			rows.Close()
			return fmt.Errorf("%s version %d is newer than supported version %d", table, version, len(migrations))
		}
		if version != applied+1 || name != migrations[applied].Name {
			rows.Close()
			return fmt.Errorf("unsupported %s history at version %d (%q)", table, version, name)
		}
		applied++
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return err
	}
	for i := applied; i < len(migrations); i++ {
		migration := migrations[i]
		if err = migration.Apply(ctx, tx); err != nil {
			return fmt.Errorf("%s migration %d %s: %w", table, i+1, migration.Name, err)
		}
		if _, err = tx.ExecContext(ctx, Bind("INSERT INTO "+table+"(version,name,applied_at) VALUES(?,?,?)", postgres), i+1, migration.Name, time.Now().UTC().Format(time.RFC3339Nano)); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// EnsureColumn handles a documented pre-versioning schema difference. It is not
// a substitute for describing future shape changes in an ordered migration.
func EnsureColumn(ctx context.Context, tx *sql.Tx, table, column, definition string) error {
	if !identifier.MatchString(table) || !identifier.MatchString(column) {
		return fmt.Errorf("invalid schema identifier")
	}
	columns, err := tableColumns(ctx, tx, table)
	if err != nil || columns[column] {
		return err
	}
	_, err = tx.ExecContext(ctx, "ALTER TABLE "+table+" ADD COLUMN "+column+" "+definition)
	return err
}

func tableColumns(ctx context.Context, tx *sql.Tx, table string) (map[string]bool, error) {
	rows, err := tx.QueryContext(ctx, "SELECT * FROM "+table+" LIMIT 0")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	columns, err := rows.Columns()
	if err != nil {
		return nil, err
	}
	result := make(map[string]bool, len(columns))
	for _, column := range columns {
		result[column] = true
	}
	return result, rows.Err()
}
