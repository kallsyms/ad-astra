// Package persistence provides connection and migration mechanics shared by the
// game and account stores. Domain schemas, credentials and write-lock identities
// remain with their respective stores.
package persistence

import (
	"context"
	"database/sql"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/jmoiron/sqlx"
	_ "modernc.org/sqlite"
)

func Open(ctx context.Context, path string, directoryMode fs.FileMode) (*sqlx.DB, error) {
	if strings.TrimSpace(path) == "" {
		return nil, fmt.Errorf("database path is required")
	}
	driver := "sqlite"
	if strings.HasPrefix(path, "postgres://") || strings.HasPrefix(path, "postgresql://") {
		driver = "pgx"
	} else {
		parts := strings.SplitN(path, "?", 2)
		query := url.Values{}
		if len(parts) == 2 {
			var err error
			query, err = url.ParseQuery(parts[1])
			if err != nil {
				return nil, err
			}
		}
		filename := parts[0]
		if strings.HasPrefix(filename, "file:") {
			uri, err := url.Parse(filename)
			if err != nil {
				return nil, err
			}
			if uri.Host != "" && uri.Host != "localhost" {
				return nil, fmt.Errorf("unsupported SQLite URI host %q", uri.Host)
			}
			filename = uri.Path
			if uri.Opaque != "" {
				filename, err = url.PathUnescape(uri.Opaque)
				if err != nil {
					return nil, err
				}
			}
		}
		if filename != ":memory:" && query.Get("mode") != "memory" {
			if err := os.MkdirAll(filepath.Dir(filename), directoryMode); err != nil {
				return nil, err
			}
		}
		// Apply these to every physical connection, including replacements. An
		// immediate transaction serializes read/allocate/write across Store handles.
		query.Set("_txlock", "immediate")
		query.Add("_pragma", "busy_timeout(5000)")
		query.Add("_pragma", "foreign_keys(ON)")
		query.Add("_pragma", "journal_mode(WAL)")
		path = parts[0] + "?" + query.Encode()
	}
	db, err := sqlx.Open(driver, path)
	if err != nil {
		return nil, err
	}
	db.MapperFunc(strings.ToLower)
	if driver == "sqlite" {
		db.SetMaxOpenConns(1)
	} else {
		db.SetMaxOpenConns(16)
	}
	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

func Bind(query string, postgres bool) string {
	if postgres {
		return sqlx.Rebind(sqlx.DOLLAR, query)
	}
	return query
}

// BeginTx retains the domain's global PostgreSQL write serialization. Multi-step
// identity, allocation and receipt operations depend on it across processes;
// replacing it requires a separate concurrency design, not a migration cleanup.
func BeginTx(ctx context.Context, db *sql.DB, postgres bool, lockID int64, options *sql.TxOptions) (*sql.Tx, error) {
	tx, err := db.BeginTx(ctx, options)
	if err != nil {
		return nil, err
	}
	if postgres {
		if _, err = tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock($1)", lockID); err != nil {
			tx.Rollback()
			return nil, err
		}
	}
	return tx, nil
}
