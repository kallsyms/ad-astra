package accountservice

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	oauth "github.com/go-oauth2/oauth2/v4"
	"github.com/go-oauth2/oauth2/v4/models"
	"github.com/jmoiron/sqlx"
	"github.com/kallsyms/ad-astra/v2/internal/persistence"
	"github.com/kallsyms/ad-astra/v2/internal/securetoken"
)

type Store struct {
	SQL  *sqlx.DB
	seal cipher.AEAD
}

const authMigrationLock int64 = 1144083250

type txKey struct{}
type queryer interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

func Open(path string, key []byte) (*Store, error) {
	if len(key) != 32 {
		return nil, fmt.Errorf("account encryption key must contain 32 bytes")
	}
	d, e := persistence.Open(context.Background(), path, 0700)
	if e != nil {
		return nil, e
	}
	s := &Store{SQL: d}
	b, e := aes.NewCipher(key)
	if e != nil {
		d.Close()
		return nil, e
	}
	s.seal, e = cipher.NewGCM(b)
	if e != nil {
		d.Close()
		return nil, e
	}
	if e = persistence.Migrate(context.Background(), d.DB, d.DriverName() == "pgx", authMigrationLock, "aa_schema_migrations", []persistence.Migration{
		{Name: "ps4-account-schema", Apply: func(ctx context.Context, tx *sql.Tx) error {
			for _, statement := range schema {
				if _, err := tx.ExecContext(ctx, statement); err != nil {
					return err
				}
			}
			return nil
		}},
		{Name: "bungie-account-import", Apply: func(ctx context.Context, tx *sql.Tx) error {
			if _, err := tx.ExecContext(ctx, `CREATE TABLE aa_bungie_links(user_id TEXT PRIMARY KEY REFERENCES aa_users(id), external_id TEXT NOT NULL UNIQUE, display_name TEXT NOT NULL, credential TEXT NOT NULL)`); err != nil {
				return err
			}
			_, err := tx.ExecContext(ctx, `CREATE TABLE aa_bungie_states(token TEXT PRIMARY KEY,user_id TEXT NOT NULL REFERENCES aa_users(id),session_hash TEXT NOT NULL,expiry BIGINT NOT NULL)`)
			return err
		}},
	}); e != nil {
		d.Close()
		return nil, e
	}
	return s, nil
}

var schema = []string{
	`CREATE TABLE aa_users(id TEXT PRIMARY KEY, username TEXT NOT NULL UNIQUE, password_hash TEXT NOT NULL, created_at BIGINT NOT NULL)`,
	`CREATE TABLE aa_links(issuer TEXT NOT NULL, external_id TEXT NOT NULL, user_id TEXT NOT NULL REFERENCES aa_users(id), display_name TEXT NOT NULL, PRIMARY KEY(issuer,external_id))`,
	`CREATE TABLE aa_sessions(token TEXT PRIMARY KEY, data TEXT NOT NULL, expiry BIGINT NOT NULL)`,
	`CREATE TABLE aa_tokens(id TEXT PRIMARY KEY, code TEXT UNIQUE, access TEXT UNIQUE, refresh TEXT UNIQUE, user_id TEXT NOT NULL, data TEXT NOT NULL, expiry BIGINT NOT NULL)`,
	`CREATE TABLE aa_attempts(key TEXT PRIMARY KEY, count BIGINT NOT NULL, expiry BIGINT NOT NULL)`,
}

func (s *Store) q(ctx context.Context) queryer {
	if tx, ok := ctx.Value(txKey{}).(*sql.Tx); ok {
		return tx
	}
	return s.SQL.DB
}
func (s *Store) exec(ctx context.Context, q string, a ...any) (sql.Result, error) {
	result, err := s.q(ctx).ExecContext(ctx, persistence.Bind(q, s.SQL.DriverName() == "pgx"), a...)
	persistence.ObserveError(ctx, err)
	return result, err
}
func (s *Store) row(ctx context.Context, q string, a ...any) persistence.Scanner {
	return persistence.ObserveRow(ctx, s.q(ctx).QueryRowContext(ctx, persistence.Bind(q, s.SQL.DriverName() == "pgx"), a...))
}

// atomic retries database-only work. Callbacks must replace attempt-local
// outputs and defer HTTP/session publication until this function succeeds.
func (s *Store) atomic(ctx context.Context, f func(context.Context) error) error {
	return persistence.Retry(ctx, func(ctx context.Context) error {
		tx, e := persistence.BeginTx(ctx, s.SQL.DB, s.SQL.DriverName() == "pgx", nil)
		if e != nil {
			return e
		}
		defer tx.Rollback()
		if e = f(context.WithValue(ctx, txKey{}, tx)); e != nil {
			return e
		}
		return tx.Commit()
	})
}

func digest(v string) string { h := sha256.Sum256([]byte(v)); return hex.EncodeToString(h[:]) }
func (s *Store) encrypt(b []byte) string {
	n := make([]byte, s.seal.NonceSize())
	if _, e := rand.Read(n); e != nil {
		panic(e)
	}
	return base64.RawStdEncoding.EncodeToString(s.seal.Seal(n, n, b, nil))
}
func (s *Store) decrypt(v string) ([]byte, error) {
	b, e := base64.RawStdEncoding.DecodeString(v)
	if e != nil || len(b) < s.seal.NonceSize() {
		return nil, errors.New("invalid encrypted record")
	}
	return s.seal.Open(nil, b[:s.seal.NonceSize()], b[s.seal.NonceSize():], nil)
}

// SCS hashes browser tokens before calling this store; credential bytes are also
// encrypted at rest. These methods implement scs.Store without an ORM.
func (s *Store) Find(t string) ([]byte, bool, error) {
	var v string
	e := s.row(context.Background(), `SELECT data FROM aa_sessions WHERE token=? AND expiry>?`, t, time.Now().Unix()).Scan(&v)
	if errors.Is(e, sql.ErrNoRows) {
		return nil, false, nil
	}
	if e != nil {
		return nil, false, e
	}
	b, e := s.decrypt(v)
	return b, e == nil, e
}
func (s *Store) Commit(t string, b []byte, expiry time.Time) error {
	_, e := s.exec(context.Background(), `INSERT INTO aa_sessions(token,data,expiry) VALUES(?,?,?) ON CONFLICT(token) DO UPDATE SET data=excluded.data,expiry=excluded.expiry`, t, s.encrypt(b), expiry.Unix())
	return e
}
func (s *Store) Delete(t string) error {
	_, e := s.exec(context.Background(), `DELETE FROM aa_sessions WHERE token=?`, t)
	return e
}
func nullableHash(v string) any {
	if v == "" {
		return nil
	}
	return digest(v)
}
func (s *Store) Create(ctx context.Context, t oauth.TokenInfo) error {
	b, e := json.Marshal(t)
	if e != nil {
		return e
	}
	expiry := t.GetCodeCreateAt().Add(t.GetCodeExpiresIn())
	for _, v := range []time.Time{t.GetAccessCreateAt().Add(t.GetAccessExpiresIn()), t.GetRefreshCreateAt().Add(t.GetRefreshExpiresIn())} {
		if v.After(expiry) {
			expiry = v
		}
	}
	_, e = s.exec(ctx, `INSERT INTO aa_tokens(id,code,access,refresh,user_id,data,expiry) VALUES(?,?,?,?,?,?,?)`, securetoken.New(), nullableHash(t.GetCode()), nullableHash(t.GetAccess()), nullableHash(t.GetRefresh()), t.GetUserID(), s.encrypt(b), expiry.Unix())
	return e
}
func (s *Store) get(ctx context.Context, col, v string) (oauth.TokenInfo, error) {
	var b string
	e := s.row(ctx, `SELECT data FROM aa_tokens WHERE `+col+`=? AND expiry>?`, digest(v), time.Now().Unix()).Scan(&b)
	if errors.Is(e, sql.ErrNoRows) {
		return nil, nil
	}
	if e != nil {
		return nil, e
	}
	raw, e := s.decrypt(b)
	if e != nil {
		return nil, e
	}
	var t models.Token
	e = json.Unmarshal(raw, &t)
	return &t, e
}
func (s *Store) remove(ctx context.Context, col, v string) error {
	_, e := s.exec(ctx, `DELETE FROM aa_tokens WHERE `+col+`=?`, digest(v))
	return e
}
func (s *Store) GetByCode(c context.Context, v string) (oauth.TokenInfo, error) {
	return s.get(c, "code", v)
}
func (s *Store) GetByAccess(c context.Context, v string) (oauth.TokenInfo, error) {
	return s.get(c, "access", v)
}
func (s *Store) GetByRefresh(c context.Context, v string) (oauth.TokenInfo, error) {
	return s.get(c, "refresh", v)
}
func (s *Store) RemoveByCode(c context.Context, v string) error    { return s.remove(c, "code", v) }
func (s *Store) RemoveByAccess(c context.Context, v string) error  { return s.remove(c, "access", v) }
func (s *Store) RemoveByRefresh(c context.Context, v string) error { return s.remove(c, "refresh", v) }

var errBungieLinkConflict = errors.New("an account is already linked to a different Bungie identity or user")

// The user and provider account must keep the same pairing when renewing authorization.
func (s *Store) linkBungie(ctx context.Context, uid, id, name, credential string) error {
	return s.atomic(ctx, func(ctx context.Context) error {
		result, err := s.exec(ctx, `INSERT INTO aa_bungie_links(user_id,external_id,display_name,credential) VALUES(?,?,?,?) ON CONFLICT DO NOTHING`, uid, id, name, credential)
		if err != nil {
			return err
		}
		if n, err := result.RowsAffected(); err != nil || n == 1 {
			return err
		}
		result, err = s.exec(ctx, `UPDATE aa_bungie_links SET display_name=?,credential=? WHERE user_id=? AND external_id=?`, name, credential, uid, id)
		if err != nil {
			return err
		}
		n, err := result.RowsAffected()
		if err == nil && n == 0 {
			return errBungieLinkConflict
		}
		return err
	})
}

var errAlreadyLinked = errors.New("shadNet account already linked to another user")

func (s *Store) link(ctx context.Context, uid, issuer, id, name string) error {
	res, err := s.exec(ctx, `INSERT INTO aa_links(issuer,external_id,user_id,display_name) VALUES(?,?,?,?) ON CONFLICT(issuer,external_id) DO UPDATE SET display_name=excluded.display_name WHERE aa_links.user_id=excluded.user_id`, issuer, id, uid, name)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err == nil && n == 0 {
		return errAlreadyLinked
	}
	return err
}

// Distributed, bounded fixed-window throttling for expensive password work.
func (s *Store) allow(ctx context.Context, key string) bool {
	var count int
	now := time.Now().Unix()
	e := s.row(ctx, `INSERT INTO aa_attempts(key,count,expiry) VALUES(?,1,?) ON CONFLICT(key) DO UPDATE SET count=CASE WHEN aa_attempts.expiry<=? THEN 1 ELSE aa_attempts.count+1 END,expiry=CASE WHEN aa_attempts.expiry<=? THEN excluded.expiry ELSE aa_attempts.expiry END RETURNING count`, digest(key), now+300, now, now).Scan(&count)
	if e != nil {
		slog.ErrorContext(ctx, "rate limit check failed", "err", e)
		return false
	}
	return count <= 20
}
func (s *Store) Cleanup(ctx context.Context) error {
	for _, table := range []string{"aa_sessions", "aa_tokens", "aa_attempts", "aa_bungie_states"} {
		if _, e := s.exec(ctx, `DELETE FROM `+table+` WHERE expiry<=?`, time.Now().Unix()); e != nil {
			return e
		}
	}
	return nil
}
