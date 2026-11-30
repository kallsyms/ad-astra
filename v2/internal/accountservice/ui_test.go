package accountservice

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"golang.org/x/oauth2"
)

func TestHomeBungieLinkSurvivesExpiredTokenAndProviderFailure(t *testing.T) {
	s, ts := testService(t)
	client, _ := registerBrowser(t, ts, "alice")
	var uid string
	if err := s.Store.row(context.Background(), `SELECT id FROM aa_users WHERE username='alice'`).Scan(&uid); err != nil {
		t.Fatal(err)
	}
	providerFailure := false
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if providerFailure {
			http.Error(w, "provider unavailable", http.StatusServiceUnavailable)
			return
		}
		if r.Header.Get("Authorization") != "Bearer test-bungie-token" {
			t.Error("missing Bungie authorization")
		}
		io.WriteString(w, `{"ErrorCode":1,"Response":{"destinyMemberships":[]}}`)
	}))
	defer provider.Close()
	s.Config.BungieBaseURL = provider.URL
	for _, tc := range []struct {
		name, want               string
		linked, expired, failure bool
	}{
		{name: "unlinked", want: "Connect Bungie.net"},
		{name: "linked", linked: true, want: "✓ Bungie connected"},
		{name: "expired", linked: true, expired: true, want: "Authorize character import"},
		{name: "provider failure", linked: true, failure: true, want: "Could not load Bungie memberships."},
	} {
		t.Run(tc.name, func(t *testing.T) {
			providerFailure = tc.failure
			if tc.linked {
				expiry := time.Now().Add(time.Hour)
				if tc.expired {
					expiry = time.Now().Add(-time.Hour)
				}
				raw, _ := json.Marshal(oauth2.Token{AccessToken: "test-bungie-token", Expiry: expiry})
				if err := s.Store.link(context.Background(), uid, "bungie", "bungie.net", "123", "Alice", s.Store.encrypt(raw)); err != nil {
					t.Fatal(err)
				}
			}
			resp, err := client.Get(ts.URL + "/account")
			if err != nil {
				t.Fatal(err)
			}
			defer resp.Body.Close()
			b, _ := io.ReadAll(resp.Body)
			body := string(b)
			if resp.StatusCode != 200 || !strings.Contains(body, tc.want) || !strings.Contains(body, "</html>") {
				t.Fatalf("incomplete or unexpected page: status=%d, want=%q", resp.StatusCode, tc.want)
			}
			if tc.linked && strings.Contains(body, "Connect Bungie.net") {
				t.Fatal("connected user still sees connect button")
			}
			if strings.Contains(body, "test-bungie-token") {
				t.Fatal("provider token exposed in HTML")
			}
		})
	}
}

func TestPublicAPIDocsProjectOnlyPublicEnvironmentFields(t *testing.T) {
	s, ts := testService(t)
	for _, path := range []string{"/docs/", "/docs/openapi.json"} {
		resp, err := http.Get(ts.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		b, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil || resp.StatusCode != 200 {
			t.Fatalf("%s: status=%d error=%v", path, resp.StatusCode, err)
		}
		for _, c := range s.Config.Consumers {
			if strings.Contains(string(b), c.Secret) || strings.Contains(string(b), c.RedirectURI) {
				t.Fatal("private OAuth consumer fields exposed in docs")
			}
			if !strings.Contains(string(b), c.APIURL) {
				t.Fatal("environment base URL missing from docs")
			}
		}
		if path == "/docs/" {
			if !strings.HasSuffix(strings.TrimSpace(string(b)), "</html>") || !strings.Contains(string(b), "EquipItem") {
				t.Fatal("HTML reference did not render completely")
			}
			continue
		}
		var spec struct {
			OpenAPI string `json:"openapi"`
			Paths   map[string]map[string]struct {
				Security []map[string][]string `json:"security"`
			} `json:"paths"`
		}
		if err := json.Unmarshal(b, &spec); err != nil || spec.OpenAPI != "3.0.3" {
			t.Fatalf("invalid OpenAPI document: %v", err)
		}
		for path, methods := range spec.Paths {
			for method, op := range methods {
				protected := method == "post" || path == "/AdAstra/Import/" || strings.Contains(path, "/GetMembershipsForCurrentUser/") || strings.HasPrefix(path, "/Sandbox/") || strings.Contains(path, "/MyAccount/")
				if protected != (len(op.Security) != 0) {
					t.Errorf("incorrect documented authentication for %s %s", method, path)
				}
			}
		}
	}
}

func TestTicketHelperDownloadNeedsNoAccountOrGitHubAccess(t *testing.T) {
	_, ts := testService(t)
	resp, err := http.Get(ts.URL + "/downloads/rpcn_link_ticket.py")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	if err != nil || resp.StatusCode != 200 || !bytes.Equal(b, rpcnTicketHelper) {
		t.Fatalf("helper download: status=%d error=%v", resp.StatusCode, err)
	}
	if resp.Header.Get("Content-Disposition") != `attachment; filename="rpcn_link_ticket.py"` {
		t.Fatal("helper is not served as a download")
	}
}

func TestImportFeedbackShowsEscapedWarningsWithoutAPIEnvelope(t *testing.T) {
	s, ts := testService(t)
	client, csrf := registerBrowser(t, ts, "import-ui")
	linkMockBungieCharacter(t, s, "import-ui", "member", "character")
	result := ""
	responseStatus := http.StatusOK
	game := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/AdAstra/Import/" || !strings.HasPrefix(r.Header.Get("Authorization"), "Bearer ") {
			t.Error("invalid import request")
		}
		if r.Header.Get(importTimestampHeader) == "" || r.Header.Get(importSignatureHeader) == "" {
			t.Error("missing signed snapshot headers")
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(responseStatus)
		io.WriteString(w, result)
	}))
	defer game.Close()
	s.Config.Consumers[0].APIURL = game.URL
	for _, tc := range []struct {
		name, response, message string
		warnings                bool
		status                  int
	}{
		{"warnings", `{"ErrorCode":1,"ErrorStatus":"Success","Response":{"importedItems":69,"warnings":["Item unavailable in Taken King.","Unsafe <script>alert(1)</script> text."]}}`, "Character imported.", true, http.StatusOK},
		{"clean", `{"ErrorCode":1,"Response":{"warnings":[]}}`, "Character imported.", false, http.StatusOK},
		{"existing", `{"ErrorCode":1,"Response":{"alreadyImported":true}}`, "This character has already been imported.", false, http.StatusOK},
		{"rejected", `{"ErrorCode":400,"Message":"Import unavailable"}`, "Import failed: Import unavailable", false, http.StatusOK},
		{"full roster", `{"ErrorCode":409,"Message":"account already has three characters"}`, "Import failed: account already has three characters", false, http.StatusConflict},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result = tc.response
			responseStatus = tc.status
			resp, err := client.PostForm(ts.URL+"/imports", url.Values{"csrf": {csrf}, "environment": {s.Config.Consumers[0].ID}, "character": {`{"membershipType":1,"membershipId":"member","characterId":"character"}`}, "rpcn": {`{"issuer":"issuer","userId":"user"}`}})
			if err != nil {
				t.Fatal(err)
			}
			resp.Body.Close()
			if resp.StatusCode != http.StatusSeeOther {
				t.Fatal("import did not redirect", resp.StatusCode)
			}
			resp, err = client.Get(ts.URL + "/account")
			if err != nil {
				t.Fatal(err)
			}
			raw, _ := io.ReadAll(resp.Body)
			resp.Body.Close()
			body := string(raw)
			if !strings.Contains(body, tc.message) || strings.Contains(body, "ErrorCode") || strings.Contains(body, "Import result:") {
				t.Fatal("raw or incorrect import feedback")
			}
			if strings.Contains(body, `<section class="import-warnings"`) != tc.warnings {
				t.Fatal("wrong warning panel visibility")
			}
			if tc.warnings && (!strings.Contains(body, "<li>Item unavailable in Taken King.</li>") || !strings.Contains(body, "&lt;script&gt;") || strings.Contains(body, "<script>")) {
				t.Fatal("warnings not listed/escaped")
			}
			resp, err = client.Get(ts.URL + "/account")
			if err != nil {
				t.Fatal(err)
			}
			raw, _ = io.ReadAll(resp.Body)
			resp.Body.Close()
			if strings.Contains(string(raw), `<section class="import-warnings"`) {
				t.Fatal("warnings were not consumed")
			}
		})
	}
}
