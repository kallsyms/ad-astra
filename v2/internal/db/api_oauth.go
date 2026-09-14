package db

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"time"
)

func oauthHash(v string) string { s := sha256.Sum256([]byte(v)); return hex.EncodeToString(s[:]) }
func (s *Store) SaveAPIAuthorization(ctx context.Context, state, cookie, verifier string) error {
	_, e := s.db.ExecContext(ctx, `DELETE FROM api_authorizations WHERE expiry<=?`, time.Now().Unix())
	if e != nil {
		return e
	}
	_, e = s.db.ExecContext(ctx, `INSERT INTO api_authorizations(state,cookie,verifier,expiry) VALUES(?,?,?,?)`, oauthHash(state), oauthHash(cookie), verifier, time.Now().Add(10*time.Minute).Unix())
	return e
}
func (s *Store) ConsumeAPIAuthorization(ctx context.Context, state, cookie string) (string, error) {
	var verifier string
	e := s.db.QueryRowContext(ctx, `DELETE FROM api_authorizations WHERE state=? AND cookie=? AND expiry>? RETURNING verifier`, oauthHash(state), oauthHash(cookie), time.Now().Unix()).Scan(&verifier)
	return verifier, e
}
