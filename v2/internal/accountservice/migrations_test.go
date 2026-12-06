package accountservice

import (
	"bytes"
	"context"
	"sync"
	"testing"
	"time"
)

func TestConcurrentPS4AuthUpgradePreservesEncryptedSessions(t *testing.T) {
	path := authTestPath(t)
	key := bytes.Repeat([]byte{7}, 32)
	s, err := Open(path, key)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if _, err := s.exec(ctx, `INSERT INTO aa_users(id,username,password_hash,created_at) VALUES('user','old-name','unchanged-hash',1234567890)`); err != nil {
		t.Fatal(err)
	}
	if err := s.Commit("live-session", []byte("original encrypted session"), time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	var beforeData string
	var beforeExpiry int64
	if err := s.row(ctx, `SELECT data,expiry FROM aa_sessions WHERE token='live-session'`).Scan(&beforeData, &beforeExpiry); err != nil {
		t.Fatal(err)
	}
	// Recreate the deployed PS4 account schema before Bungie links were added.
	for _, stmt := range []string{"DROP TABLE aa_bungie_links", "DROP TABLE aa_bungie_states", "DELETE FROM aa_schema_migrations WHERE version=2"} {
		if _, err := s.exec(ctx, stmt); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.SQL.Close(); err != nil {
		t.Fatal(err)
	}
	var stores [2]*Store
	var failures [2]error
	var wg sync.WaitGroup
	for i := range stores {
		wg.Add(1)
		go func() {
			defer wg.Done()
			stores[i], failures[i] = Open(path, key)
		}()
	}
	wg.Wait()
	for _, store := range stores {
		if store != nil {
			defer store.SQL.Close()
		}
	}
	for i, store := range stores {
		if failures[i] != nil {
			t.Fatal(failures[i])
		}
		data, found, err := store.Find("live-session")
		if err != nil || !found || string(data) != "original encrypted session" {
			t.Fatalf("lost session: %q %v %v", data, found, err)
		}
		var encrypted string
		var expiry int64
		if err := store.row(ctx, `SELECT data,expiry FROM aa_sessions WHERE token='live-session'`).Scan(&encrypted, &expiry); err != nil || encrypted != beforeData || expiry != beforeExpiry {
			t.Fatalf("reopen rewrote ciphertext/expiry: %v", err)
		}
		var password string
		var created int64
		if err := store.row(ctx, `SELECT password_hash,created_at FROM aa_users WHERE id='user'`).Scan(&password, &created); err != nil || password != "unchanged-hash" || created != 1234567890 {
			t.Fatalf("reopen changed login identity: %v", err)
		}
		var versions int
		if err := store.row(ctx, `SELECT count(*) FROM aa_schema_migrations`).Scan(&versions); err != nil || versions != 2 {
			t.Fatalf("bad auth history: %d %v", versions, err)
		}
	}
}

func TestAuthRejectsOtherSchema(t *testing.T) {
	for name, statement := range map[string]string{
		"previous platform": `UPDATE aa_schema_migrations SET name='account-schema' WHERE version=1`,
		"unversioned":       `DROP TABLE aa_schema_migrations`,
	} {
		t.Run(name, func(t *testing.T) {
			path := authTestPath(t)
			key := bytes.Repeat([]byte{7}, 32)
			store, err := Open(path, key)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := store.exec(t.Context(), statement); err != nil {
				store.SQL.Close()
				t.Fatal(err)
			}
			if err := store.SQL.Close(); err != nil {
				t.Fatal(err)
			}
			if reopened, err := Open(path, key); err == nil {
				reopened.SQL.Close()
				t.Fatal("opened account database with incompatible schema")
			}
		})
	}
}
