package bap

import (
	"bytes"
	"context"
	"net"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/internal/signon"
	"github.com/kallsyms/ad-astra/internal/wire"
	"github.com/kallsyms/ad-astra/v2/internal/db"
	d1http "github.com/kallsyms/ad-astra/v2/internal/http"
)

func TestLocalSignOnIssuesFreshCredentialAcceptedByC19(t *testing.T) {
	ctx := context.Background()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "local.sqlite"), "none")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	handler := d1http.New(d1http.Config{
		IssueLocalLogin: func(ctx context.Context, _ net.IP, expires time.Time) ([]byte, error) {
			return store.IssueLocalLogin(ctx, expires)
		},
		SignOn: signon.Options{RetailContent: true},
	})
	var previous []byte
	for range 2 {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest("POST", "https://www1.signon.deadorbit.net/SignOn", nil))
		if rec.Code != 200 {
			t.Fatalf("SignOn: %d %s", rec.Code, rec.Body.String())
		}
		root, err := wire.Parse(rec.Body.Bytes())
		if err != nil {
			t.Fatal(err)
		}
		var token []byte
		for _, f := range root {
			if f.Number == 2 {
				success, err := wire.Parse(f.Bytes)
				if err != nil {
					t.Fatal(err)
				}
				for _, sf := range success {
					if sf.Number == 4 {
						token = sf.Bytes
					}
				}
			}
		}
		if len(token) != 32 || bytes.Equal(previous, token) {
			t.Fatal("SignOn did not issue a fresh raw bearer")
		}
		previous = append([]byte(nil), token...)
		remote, client := net.Pipe()
		result := make(chan error, 1)
		go func() {
			defer remote.Close()
			_, account, err := (&Server{Store: store, MaxFrameBody: 4096}).authenticateConnection(ctx, remote)
			if err == nil && account.AccountID != "local-account" {
				t.Errorf("account %s", account.AccountID)
			}
			result <- err
		}()
		client.SetDeadline(time.Now().Add(5 * time.Second))
		writeClear(t, client, MsgRetailPrefaceReq, 3, NewRetailPrefaceRequest(nil).Marshal())
		response := readClear(t, client)
		if response.ID != MsgRetailPrefaceResp || response.Context != 3 {
			t.Fatal("preface routing")
		}
		if _, err := ParseRetailPrefaceResponse(response.Payload); err != nil {
			t.Fatal(err)
		}
		login := wire.NewEncoder()
		login.Bytes(1, token)
		writeClear(t, client, MsgSessionLoginReq, 4, login.BytesValue())
		if err := <-result; err != nil {
			t.Fatal(err)
		}
		client.Close()
	}
	chars, err := store.ListCharacters(ctx)
	if err != nil || len(chars) != 0 {
		t.Fatal("local SignOn seeded characters", err)
	}
}

func TestRetailPrefaceUsesFreshTypedPadding(t *testing.T) {
	request := NewRetailPrefaceRequest(nil).Marshal()
	first, err := generateRetailPrefaceResponse(request)
	if err != nil {
		t.Fatal(err)
	}
	second, err := generateRetailPrefaceResponse(request)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(first, second) {
		t.Fatal("preface padding reused")
	}
	parsed, err := ParseRetailPrefaceResponse(first)
	if err != nil || parsed.RandomPadding == [60]uint16{} {
		t.Fatal("invalid padding", err)
	}
	if _, err := generateRetailPrefaceResponse(make([]byte, 128)); err == nil {
		t.Fatal("accepted invalid marker")
	}
}
