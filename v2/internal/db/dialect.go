package db

import (
	"context"
	"database/sql"

	"github.com/kallsyms/ad-astra/v2/internal/persistence"
)

// database keeps handwritten SQL and database/sql scanning. sqlx is used only
// for placeholder binding; no model mapping or ORM is involved.
type database struct {
	*sql.DB
	postgres bool
}
type transaction struct {
	*sql.Tx
	ctx      context.Context
	postgres bool
}

func wrapDatabase(db *sql.DB, postgres bool) *database { return &database{db, postgres} }
func (d *database) ExecContext(c context.Context, q string, a ...any) (sql.Result, error) {
	return d.DB.ExecContext(c, persistence.Bind(q, d.postgres), sqlArgs(a, d.postgres)...)
}
func (d *database) QueryContext(c context.Context, q string, a ...any) (*sql.Rows, error) {
	return d.DB.QueryContext(c, persistence.Bind(q, d.postgres), sqlArgs(a, d.postgres)...)
}
func (d *database) QueryRowContext(c context.Context, q string, a ...any) persistence.Scanner {
	return d.DB.QueryRowContext(c, persistence.Bind(q, d.postgres), sqlArgs(a, d.postgres)...)
}
func (t *transaction) ExecContext(c context.Context, q string, a ...any) (sql.Result, error) {
	result, err := t.Tx.ExecContext(c, persistence.Bind(q, t.postgres), sqlArgs(a, t.postgres)...)
	persistence.ObserveError(c, err)
	return result, err
}
func (t *transaction) QueryContext(c context.Context, q string, a ...any) (*sql.Rows, error) {
	rows, err := t.Tx.QueryContext(c, persistence.Bind(q, t.postgres), sqlArgs(a, t.postgres)...)
	persistence.ObserveError(c, err)
	return rows, err
}
func (t *transaction) QueryRowContext(c context.Context, q string, a ...any) persistence.Scanner {
	return persistence.ObserveRow(c, t.Tx.QueryRowContext(c, persistence.Bind(q, t.postgres), sqlArgs(a, t.postgres)...))
}
func (t *transaction) Commit() error {
	err := t.Tx.Commit()
	if t.ctx != nil {
		persistence.ObserveError(t.ctx, err)
	}
	return err
}

// Read-write mutations run at SERIALIZABLE isolation on PostgreSQL and retry as
// a whole, preserving write-skew and phantom checks without a domain-wide mutex;
// native runtime-key sequences and secondary lookup indexes keep SSI conflicts
// scoped to genuinely contending domain rows. ReadOnly transactions use
// REPEATABLE READ snapshot isolation with zero SIREAD lock overhead.
func (d *database) BeginTx(c context.Context, o *sql.TxOptions) (*transaction, error) {
	tx, err := persistence.BeginTx(c, d.DB, d.postgres, o)
	if err != nil {
		persistence.ObserveError(c, err)
		return nil, err
	}
	return &transaction{Tx: tx, ctx: c, postgres: d.postgres}, nil
}

var postgresTriggers = []string{
	`CREATE OR REPLACE FUNCTION d1_quest_identity_changed() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN
 IF OLD.character_id IS DISTINCT FROM NEW.character_id OR OLD.raw_bap_kind <> NEW.raw_bap_kind OR OLD.public_hash <> NEW.public_hash THEN
 DELETE FROM quest_progress WHERE runtime_key_hex=OLD.runtime_key_hex; END IF; RETURN NEW; END $$`,
	`DROP TRIGGER IF EXISTS quest_progress_identity_changed ON items`,
	`CREATE TRIGGER quest_progress_identity_changed AFTER UPDATE OF character_id,raw_bap_kind,public_hash ON items FOR EACH ROW EXECUTE FUNCTION d1_quest_identity_changed()`,
	`CREATE OR REPLACE FUNCTION d1_pending_reward_guard() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN
 IF EXISTS(SELECT 1 FROM activity_pending_rewards WHERE runtime_key_hex=OLD.runtime_key_hex) THEN RAISE EXCEPTION 'activity reward is pending results return'; END IF;
 IF TG_OP='DELETE' THEN RETURN OLD; END IF; RETURN NEW; END $$`,
	`DROP TRIGGER IF EXISTS pending_activity_reward_guard ON items`,
	`CREATE TRIGGER pending_activity_reward_guard BEFORE UPDATE OR DELETE ON items FOR EACH ROW EXECUTE FUNCTION d1_pending_reward_guard()`,
}

func (d *database) Exec(q string, a ...any) (sql.Result, error) {
	return d.ExecContext(context.Background(), q, a...)
}
func (d *database) QueryRow(q string, a ...any) persistence.Scanner {
	return d.QueryRowContext(context.Background(), q, a...)
}

func sqlArgs(args []any, postgres bool) []any {
	if !postgres {
		return args
	}
	out := append([]any(nil), args...)
	for i, a := range out {
		if v, ok := a.(bool); ok {
			if v {
				out[i] = int64(1)
			} else {
				out[i] = int64(0)
			}
		}
	}
	return out
}
