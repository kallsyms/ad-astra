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
	"os"
	"path/filepath"
	"strings"
	"time"

	oauth "github.com/go-oauth2/oauth2/v4"
	"github.com/go-oauth2/oauth2/v4/models"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/jmoiron/sqlx"
	_ "modernc.org/sqlite"
)

type Store struct {
	SQL  *sqlx.DB
	seal cipher.AEAD
}
type txKey struct{}
type queryer interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

func Open(path string, key []byte) (*Store, error) {
	if len(key) != 32 {
		return nil, fmt.Errorf("account encryption key must contain 32 bytes")
	}
	driver := "sqlite"
	if strings.HasPrefix(path, "postgres://") || strings.HasPrefix(path, "postgresql://") {
		driver = "pgx"
	} else {
		if e := os.MkdirAll(filepath.Dir(path), 0700); e != nil {
			return nil, e
		}
	}
	d, e := sqlx.Open(driver, path)
	if e != nil {
		return nil, e
	}
	d.MapperFunc(strings.ToLower)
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
	if driver == "sqlite" {
		d.SetMaxOpenConns(1)
		for _, q := range []string{"PRAGMA journal_mode=WAL", "PRAGMA foreign_keys=ON", "PRAGMA busy_timeout=5000"} {
			if _, e = d.Exec(q); e != nil {
				d.Close()
				return nil, e
			}
		}
	}
	for _, q := range schema {
		if _, e = d.Exec(q); e != nil {
			d.Close()
			return nil, e
		}
	}
	return s, nil
}

var schema = []string{
	`CREATE TABLE IF NOT EXISTS aa_users(id TEXT PRIMARY KEY, username TEXT NOT NULL UNIQUE, password_hash TEXT NOT NULL, created_at BIGINT NOT NULL)`,
	`CREATE TABLE IF NOT EXISTS aa_links(provider TEXT NOT NULL, issuer TEXT NOT NULL, external_id TEXT NOT NULL, user_id TEXT NOT NULL REFERENCES aa_users(id), display_name TEXT NOT NULL, credential TEXT NOT NULL DEFAULT '', PRIMARY KEY(provider,issuer,external_id))`,
	`CREATE UNIQUE INDEX IF NOT EXISTS aa_one_bungie_per_user ON aa_links(user_id) WHERE provider='bungie'`,
	`CREATE TABLE IF NOT EXISTS aa_sessions(token TEXT PRIMARY KEY, data TEXT NOT NULL, expiry BIGINT NOT NULL)`,
	`CREATE TABLE IF NOT EXISTS aa_tokens(id TEXT PRIMARY KEY, code TEXT UNIQUE, access TEXT UNIQUE, refresh TEXT UNIQUE, user_id TEXT NOT NULL, data TEXT NOT NULL, expiry BIGINT NOT NULL)`,
	`CREATE TABLE IF NOT EXISTS aa_states(token TEXT PRIMARY KEY, user_id TEXT NOT NULL REFERENCES aa_users(id), session_hash TEXT NOT NULL, expiry BIGINT NOT NULL)`,
	`CREATE TABLE IF NOT EXISTS aa_attempts(key TEXT PRIMARY KEY, count BIGINT NOT NULL, expiry BIGINT NOT NULL)`,
}

func (s *Store) q(ctx context.Context) queryer {
	if tx, ok := ctx.Value(txKey{}).(*sql.Tx); ok {
		return tx
	}
	return s.SQL.DB
}
func (s *Store) exec(ctx context.Context, q string, a ...any) (sql.Result, error) {
	return s.q(ctx).ExecContext(ctx, s.SQL.Rebind(q), a...)
}
func (s *Store) row(ctx context.Context, q string, a ...any) *sql.Row {
	return s.q(ctx).QueryRowContext(ctx, s.SQL.Rebind(q), a...)
}
func (s *Store) atomic(ctx context.Context, f func(context.Context) error) error {
	tx, e := s.SQL.BeginTx(ctx, nil)
	if e != nil {
		return e
	}
	defer tx.Rollback()
	if s.SQL.DriverName() == "pgx" {
		if _, e = tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock(1144083250)"); e != nil {
			return e
		}
	}
	if e = f(context.WithValue(ctx, txKey{}, tx)); e != nil {
		return e
	}
	return tx.Commit()
}
func random() string {
	b := make([]byte, 32)
	if _, e := rand.Read(b); e != nil {
		panic(e)
	}
	return base64.RawURLEncoding.EncodeToString(b)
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
	_, e = s.exec(ctx, `INSERT INTO aa_tokens(id,code,access,refresh,user_id,data,expiry) VALUES(?,?,?,?,?,?,?)`, random(), nullableHash(t.GetCode()), nullableHash(t.GetAccess()), nullableHash(t.GetRefresh()), t.GetUserID(), s.encrypt(b), expiry.Unix())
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
func (s *Store) link(ctx context.Context, uid, provider, issuer, id, name, credential string) error {
	return s.atomic(ctx, func(ctx context.Context) error {
		var owner string
		e := s.row(ctx, `SELECT user_id FROM aa_links WHERE provider=? AND issuer=? AND external_id=?`, provider, issuer, id).Scan(&owner)
		if e == nil && owner != uid {
			return errors.New("this provider account is linked to another Ad Astra account")
		}
		if e != nil && !errors.Is(e, sql.ErrNoRows) {
			return e
		}
		_, e = s.exec(ctx, `INSERT INTO aa_links(provider,issuer,external_id,user_id,display_name,credential) VALUES(?,?,?,?,?,?) ON CONFLICT(provider,issuer,external_id) DO UPDATE SET display_name=excluded.display_name,credential=excluded.credential`, provider, issuer, id, uid, name, credential)
		return e
	})
}

// Distributed, bounded fixed-window throttling for expensive password work.
func (s *Store) allow(ctx context.Context, key string) bool {
	var count int
	now := time.Now().Unix()
	e := s.row(ctx, `INSERT INTO aa_attempts(key,count,expiry) VALUES(?,1,?) ON CONFLICT(key) DO UPDATE SET count=CASE WHEN aa_attempts.expiry<=? THEN 1 ELSE aa_attempts.count+1 END,expiry=CASE WHEN aa_attempts.expiry<=? THEN excluded.expiry ELSE aa_attempts.expiry END RETURNING count`, digest(key), now+300, now, now).Scan(&count)
	return e == nil && count <= 20
}
func (s *Store) Cleanup(ctx context.Context) error {
	for _, table := range []string{"aa_sessions", "aa_tokens", "aa_states", "aa_attempts"} {
		if _, e := s.exec(ctx, `DELETE FROM `+table+` WHERE expiry<=?`, time.Now().Unix()); e != nil {
			return e
		}
	}
	return nil
}
