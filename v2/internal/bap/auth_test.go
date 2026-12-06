package bap

import (
	"context"
	"net"
	"path/filepath"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/internal/wire"
	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/testfixture/dbfixture"
)

var retailBAPTokenKey, retailBAPTokenMACKey = bapwire.DefaultTokenKeys()

func TestAuthenticatedBAPRejectsBypassAndBindsAccount(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "auth.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	token, err := store.IssueLogin(ctx, "test-issuer", "42", "Player", time.Now().Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	account, err := store.AuthenticateLogin(ctx, token)
	if err != nil {
		t.Fatal(err)
	}
	for _, role := range []string{"main", "activity"} {
		for _, valid := range []bool{false, true} {
			t.Run(role+map[bool]string{false: "-forged", true: "-valid"}[valid], func(t *testing.T) {
				server := &Server{Store: store, Registry: NewRegistry(), Role: role}
				remote, client := net.Pipe()
				defer client.Close()
				client.SetDeadline(time.Now().Add(3 * time.Second))
				done := make(chan struct{})
				go func() { server.handleAdmittedConn(ctx, remote, func() {}); close(done) }()
				credential := append([]byte(nil), token...)
				if !valid {
					credential[0] ^= 1
				}
				enc := wire.NewEncoder()
				enc.Bytes(1, credential)
				enc.Varint(2, 1)
				writeClear(t, client, MsgSessionLoginReq, 0, enc.BytesValue())
				if !valid {
					if _, err := ReadFrame(client, 1024); err == nil {
						t.Fatal("forged token accepted")
					}
					if len(server.Registry.Sessions()) != 0 {
						t.Fatal("unauthenticated session registered")
					}
				} else {
					login := readClear(t, client)
					if login.ID != MsgSessionLoginResp {
						t.Fatal("missing login response")
					}
					if _, ok, _ := bapwire.DecodeCapturedSessionLogin(login.Payload, retailBAPTokenKey, retailBAPTokenMACKey); ok {
						t.Fatal("public keys decrypt live login")
					}
					keys, err := store.LoginTokenKeys(ctx, token)
					if err != nil {
						t.Fatal(err)
					}
					plaintext, ok, err := bapwire.DecodeCapturedSessionLogin(login.Payload, keys.Key[:], keys.MACKey[:])
					if err != nil || !ok {
						t.Fatal("bad session crypto", err)
					}
					if string(plaintext[28:]) != "\x04\x04\x04\x04" {
						t.Fatal("invalid PKCS7 padding in session reply")
					}
					if string(plaintext) == string(sessionPlaintext()) {
						t.Fatal("fixed session key reused")
					}
					sessions := server.Registry.Sessions()
					if len(sessions) != 1 {
						t.Fatal("session not registered")
					}
					persisted, err := store.ActivitySession(ctx, sessions[0].ID)
					if err != nil || persisted.AccountID != account {
						t.Fatal("wrong account binding", err)
					}
				}
				client.Close()
				select {
				case <-done:
				case <-time.After(3 * time.Second):
					t.Fatal("session did not close")
				}
			})
		}
	}
}

func TestAuthenticatedTowerStreamsBehindSameNAT(t *testing.T) {
	r := NewRegistry()
	server := &Server{authenticated: true, Registry: r}
	alice := &Session{id: "a", role: "main", remote: "192.0.2.1:1", authenticatedAccountID: "alice", server: server}
	bob := &Session{id: "b", role: "main", remote: "192.0.2.1:2", authenticatedAccountID: "bob", server: server}
	r.register(alice)
	r.register(bob)
	activity := &Session{role: "activity", remote: "192.0.2.1:3", authenticatedAccountID: "bob", server: server}
	if activity.associatedMain() != bob {
		t.Fatal("activity bound by source IP instead of authenticated account")
	}
}

func TestAuthenticatedEmptyAccountCanLoadRoster(t *testing.T) {
	for _, seed := range []string{"none", "tower-solo-gold"} {
		t.Run(seed, func(t *testing.T) {
			ctx := context.Background()
			store, err := dbfixture.Open(ctx, filepath.Join(t.TempDir(), "new.sqlite"), seed)
			if err != nil {
				t.Fatal(err)
			}
			defer store.Close()
			token, err := store.IssueLogin(ctx, "issuer", "42", "NewPlayer", time.Now().Add(time.Hour))
			if err != nil {
				t.Fatal(err)
			}
			account, err := store.AuthenticateLogin(ctx, token)
			if err != nil {
				t.Fatal(err)
			}
			view, err := store.WithAccount(ctx, account)
			if err != nil {
				t.Fatal(err)
			}
			s := &Session{role: "main", server: &Server{Store: view, authenticated: true}, outbound: make(chan outboundBatch, 2)}
			roster, err := s.characterRosterMessage(ctx, 1)
			if err != nil {
				t.Fatal(err)
			}
			assertRosterKeys(t, roster.payload, nil)
			if err = s.enqueue(ctx, roster); err != nil {
				t.Fatal(err)
			}
			owned, err := view.Account(ctx, account)
			if err != nil {
				t.Fatal(err)
			}
			bootstrap, err := fixtureAccountInvestmentResources(ctx, view, owned, 0, 1)
			if err != nil {
				t.Fatal(err)
			}
			if err = s.enqueue(ctx, outboundEncryptedMessage(MsgResourceList, 2, bootstrap)); err != nil {
				t.Fatal(err)
			}

			<-s.outbound
			payload := (<-s.outbound).messages[0].payload
			assertAccountSnapshotRoster(t, payload, nil)
			accounts, err := view.ListAccounts(ctx)
			if err != nil || len(accounts) != 1 || accounts[0].ID != account {
				t.Fatal("new account fell back to seed", err)
			}
		})
	}
}
