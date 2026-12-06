package bap

import (
	"bytes"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/internal/manifest"
	"github.com/kallsyms/ad-astra/internal/signon"
	"github.com/kallsyms/ad-astra/internal/wire"
	"github.com/kallsyms/ad-astra/v2/internal/db"
	d1http "github.com/kallsyms/ad-astra/v2/internal/http"
	"github.com/kallsyms/ad-astra/v2/internal/shadnet"
)

func TestOrbisSignOnResumesSameGuardianAfterRestart(t *testing.T) {
	ctx := t.Context()
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != shadnet.TokenPath+"/native-test" {
			http.NotFound(w, r)
			return
		}
		_ = json.NewEncoder(w).Encode(shadnet.Identity{UserID: "42", OnlineID: "Guardian", Audience: shadnet.ClientID, Expiry: time.Now().Add(time.Hour)})
	}))
	defer provider.Close()
	shad, err := shadnet.New(provider.URL)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "orbis.sqlite")
	var previousToken []byte
	var guardian string
	for pass := range 2 {
		store, err := db.Open(ctx, path)
		if err != nil {
			t.Fatal(err)
		}
		func() {
			defer store.Close()
			server := d1http.New(d1http.Config{
				ShadNet: shad, SignOn: signon.Options{RetailRoot: true},
				OrbisManifest: &manifest.OrbisCatalog{GUID: "fixture"},
				IssueLogin:    store.IssueLogin, LoginTokenKeys: store.LoginTokenKeys,
			})
			body := wire.NewEncoder()
			body.Bytes(2, []byte(`{"access_token":"native-test"}`))
			rec := httptest.NewRecorder()
			server.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "https://signon.test/SignOn?platform=orbis&build=56578.17.04.12.1251.evil", bytes.NewReader(body.BytesValue())))
			if rec.Code != http.StatusOK {
				t.Fatalf("SignOn returned %d: %s", rec.Code, rec.Body.String())
			}
			token := signOnField(t, signOnField(t, rec.Body.Bytes(), 2), 4)
			if len(token) != 32 || bytes.Equal(token, previousToken) {
				t.Fatal("expected fresh C19 credential")
			}
			previousToken = token
			login := wire.NewEncoder()
			login.Bytes(1, token)
			client, conn := net.Pipe()
			defer client.Close()
			defer conn.Close()
			go func() {
				_, _ = client.Write(BuildClearBAPMessage(MsgSessionLoginReq, 4, login.BytesValue()))
			}()
			_, identity, err := (&Server{Store: store}).authenticateConnection(ctx, conn)
			if err != nil || identity.Build != bapwire.ClientBuildOrbis56578 {
				t.Fatalf("C19 login = %+v, %v", identity, err)
			}
			view, err := store.WithAccount(ctx, identity.AccountID)
			if err != nil {
				t.Fatal(err)
			}
			roster, err := view.ListCharacters(ctx)
			if err != nil {
				t.Fatal(err)
			}
			if pass == 0 {
				if len(roster) != 0 {
					t.Fatal("new account already has guardians")
				}
				created, err := view.CreateCharacter(ctx, db.CreateCharacterInput{Class: "titan", Race: "human", Gender: "male"})
				if err != nil || len(created.Items) == 0 {
					t.Fatalf("create native guardian: %v, items %d", err, len(created.Items))
				}
				guardian = created.Character.ID
			} else if len(roster) != 1 || roster[0].ID != guardian {
				t.Fatalf("guardian missing after restart: %+v", roster)
			}
		}()
	}
}

func signOnField(t *testing.T, payload []byte, number int) []byte {
	t.Helper()
	fields, err := wire.Parse(payload)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range fields {
		if f.Number == number && f.Type == wire.TypeBytes {
			return f.Bytes
		}
	}
	t.Fatalf("missing SignOn field %d", number)
	return nil
}
