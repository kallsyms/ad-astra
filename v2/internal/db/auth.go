package db

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/kallsyms/ad-astra/internal/bapwire"
)

// IssueLogin binds a verified issuer/user pair, never an online-name or remote
// address, to an account. Only a hash of the random bearer is persisted.
func (s *Store) IssueLogin(ctx context.Context, issuer, user, name string, expires time.Time) ([]byte, error) {
	return s.IssuePlatformLogin(ctx, issuer, user, name, expires, bapwire.ClientBuildPS3)
}

func (s *Store) IssuePlatformLogin(ctx context.Context, issuer, user, name string, expires time.Time, build bapwire.ClientBuild) ([]byte, error) {
	return retryValue(ctx, func(ctx context.Context) ([]byte, error) {
		return s.issueLoginAttempt(ctx, issuer, user, name, expires, build)
	})
}

func (s *Store) issueLoginAttempt(ctx context.Context, issuer, user, name string, expires time.Time, build bapwire.ClientBuild) ([]byte, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	account, err := rpcnAccountTx(ctx, tx, issuer, user, name)
	if err != nil {
		return nil, err
	}
	token, err := issueLoginTx(ctx, tx, account, expires, build)
	if err != nil {
		return nil, err
	}
	return token, tx.Commit()
}

// IssueLocalLogin binds an explicitly insecure local SignOn to the explicit account view or the sole
// account in a local database, including an empty roster.
// It never manufactures an RPCN identity or seeds a character.
func (s *Store) IssueLocalLogin(ctx context.Context, expires time.Time) ([]byte, error) {
	return retryValue(ctx, func(ctx context.Context) ([]byte, error) {
		return s.issueLocalLoginAttempt(ctx, expires)
	})
}

func (s *Store) issueLocalLoginAttempt(ctx context.Context, expires time.Time) ([]byte, error) {
	account, err := s.CurrentAccount(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		account, err = s.EnsureDefaultAccount(ctx)
	}
	if err != nil {
		return nil, err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	token, err := issueLoginTx(ctx, tx, account.ID, expires, bapwire.ClientBuildPS3)
	if err != nil {
		return nil, err
	}
	return token, tx.Commit()
}

func issueLoginTx(ctx context.Context, tx *transaction, account string, expires time.Time, build bapwire.ClientBuild) ([]byte, error) {
	token := make([]byte, 32)
	if _, err := rand.Read(token); err != nil {
		return nil, err
	}
	hash := sha256.Sum256(token)
	if _, err := tx.ExecContext(ctx, `DELETE FROM login_sessions WHERE expires_ms<=?`, time.Now().UnixMilli()); err != nil {
		return nil, err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO login_sessions(token_hash,account_id,expires_ms,client_build) VALUES(?,?,?,?)`, hex.EncodeToString(hash[:]), account, expires.UnixMilli(), build); err != nil {
		return nil, err
	}
	keys, err := bapwire.NewTokenKeys()
	if err != nil {
		return nil, err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO login_session_keys(token_hash,key_hex,mac_key_hex) VALUES(?,?,?)`, hex.EncodeToString(hash[:]), hex.EncodeToString(keys.Key[:]), hex.EncodeToString(keys.MACKey[:])); err != nil {
		return nil, err
	}
	return token, nil
}

func (s *Store) AuthenticateLogin(ctx context.Context, token []byte) (string, error) {
	login, err := s.AuthenticatedLogin(ctx, token)
	return login.AccountID, err
}

type LoginIdentity struct {
	AccountID string
	Build     bapwire.ClientBuild
}

func (s *Store) AuthenticatedLogin(ctx context.Context, token []byte) (LoginIdentity, error) {
	var login LoginIdentity
	if len(token) != 32 {
		return login, errors.New("invalid login credential")
	}
	hash := sha256.Sum256(token)
	err := s.db.QueryRowContext(ctx, `SELECT account_id,client_build FROM login_sessions WHERE token_hash=? AND expires_ms>?`, hex.EncodeToString(hash[:]), time.Now().UnixMilli()).Scan(&login.AccountID, &login.Build)
	if err != nil {
		return LoginIdentity{}, fmt.Errorf("login credential rejected: %w", err)
	}
	if login.Build != bapwire.ClientBuildPS3 && login.Build != bapwire.ClientBuildOrbis56578 {
		return LoginIdentity{}, errors.New("unsupported login build")
	}
	return login, nil
}

func rpcnAccountTx(ctx context.Context, tx *transaction, issuer, user, name string) (string, error) {
	var account string
	err := tx.QueryRowContext(ctx, `SELECT account_id FROM rpcn_identities WHERE issuer=? AND user_id=?`, issuer, user).Scan(&account)
	now := time.Now().UTC().Format(time.RFC3339Nano)
	if errors.Is(err, sql.ErrNoRows) {
		id := sha256.Sum256([]byte(issuer + ":" + user))
		account = "rpcn-" + hex.EncodeToString(id[:16])
		var keys [16]byte
		if _, err = rand.Read(keys[:]); err != nil {
			return "", err
		}
		keys[0] = (keys[0] & 15) | 0x40
		_, err = tx.ExecContext(ctx, `INSERT INTO accounts(id,display_name,parent_key_hex,service_token_hex,created_at,updated_at) VALUES(?,?,?,?,?,?) ON CONFLICT(id) DO NOTHING`, account, name, hex.EncodeToString(keys[:8]), hex.EncodeToString(keys[8:]), now, now)
		if err != nil {
			return "", err
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO rpcn_identities(issuer,user_id,account_id) VALUES(?,?,?) ON CONFLICT(issuer,user_id) DO NOTHING`, issuer, user, account)
		if err == nil {
			err = tx.QueryRowContext(ctx, `SELECT account_id FROM rpcn_identities WHERE issuer=? AND user_id=?`, issuer, user).Scan(&account)
		}
	}
	if err != nil {
		return "", err
	}
	if _, err = tx.ExecContext(ctx, `UPDATE accounts SET display_name=?,updated_at=? WHERE id=?`, name, now, account); err != nil {
		return "", err
	}

	return account, nil
}

// ResolveRPCNAccount accepts only a cryptographically verified provider identity.
// It shares the exact mapping used by game SignOn, including older accounts.
func (s *Store) ResolveRPCNAccount(ctx context.Context, issuer, user, name string) (Account, error) {
	return retryValue(ctx, func(ctx context.Context) (Account, error) {
		return s.resolveRPCNAccountAttempt(ctx, issuer, user, name)
	})
}

func (s *Store) resolveRPCNAccountAttempt(ctx context.Context, issuer, user, name string) (Account, error) {
	tx, e := s.db.BeginTx(ctx, nil)
	if e != nil {
		return Account{}, e
	}
	defer tx.Rollback()
	id, e := rpcnAccountTx(ctx, tx, issuer, user, name)
	if e != nil {
		return Account{}, e
	}
	if e = tx.Commit(); e != nil {
		return Account{}, e
	}
	return s.Account(ctx, id)
}
func (s *Store) FindRPCNAccount(ctx context.Context, issuer, user string) (Account, error) {
	var id string
	e := s.db.QueryRowContext(ctx, "SELECT account_id FROM rpcn_identities WHERE issuer=? AND user_id=?", issuer, user).Scan(&id)
	if e != nil {
		return Account{}, e
	}
	return s.Account(ctx, id)
}

func (s *Store) LoginTokenKeys(ctx context.Context, token []byte) (bapwire.TokenKeys, error) {
	var keys bapwire.TokenKeys
	if len(token) != 32 {
		return keys, errors.New("invalid login credential")
	}
	hash := sha256.Sum256(token)
	var keyHex, macHex string
	err := s.db.QueryRowContext(ctx, `SELECT k.key_hex,k.mac_key_hex FROM login_session_keys k JOIN login_sessions s ON s.token_hash=k.token_hash WHERE s.token_hash=? AND s.expires_ms>? AND (?='' OR s.account_id=?)`, hex.EncodeToString(hash[:]), time.Now().UnixMilli(), s.accountID, s.accountID).Scan(&keyHex, &macHex)
	if err != nil {
		return keys, err
	}
	key, err := hex.DecodeString(keyHex)
	if err != nil || len(key) != len(keys.Key) {
		return keys, errors.New("invalid login encryption key")
	}
	mac, err := hex.DecodeString(macHex)
	if err != nil || len(mac) != len(keys.MACKey) {
		return keys, errors.New("invalid login MAC key")
	}
	copy(keys.Key[:], key)
	copy(keys.MACKey[:], mac)
	return keys, nil
}
