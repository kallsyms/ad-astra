package accountservice

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	"golang.org/x/net/html"
	"golang.org/x/oauth2"
)

func parseHTMLDoc(t *testing.T, raw string) *html.Node {
	t.Helper()
	doc, err := html.Parse(strings.NewReader(raw))
	if err != nil {
		t.Fatalf("parse HTML: %v", err)
	}
	return doc
}

func htmlAttr(n *html.Node, key string) (string, bool) {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val, true
		}
	}
	return "", false
}

func htmlHasClass(n *html.Node, class string) bool {
	val, ok := htmlAttr(n, "class")
	if !ok {
		return false
	}
	return slices.Contains(strings.Fields(val), class)
}

func htmlText(n *html.Node) string {
	var b strings.Builder
	var walk func(*html.Node)
	walk = func(cur *html.Node) {
		if cur.Type == html.TextNode {
			b.WriteString(cur.Data)
		}
		for c := cur.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(n)
	return b.String()
}

func findHTMLNodes(root *html.Node, match func(*html.Node) bool) []*html.Node {
	var out []*html.Node
	var walk func(*html.Node)
	walk = func(cur *html.Node) {
		if match(cur) {
			out = append(out, cur)
		}
		for c := cur.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(root)
	return out
}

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
		{name: "linked", linked: true, want: "Bungie connected"},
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
			if resp.StatusCode != 200 {
				t.Fatalf("status=%d", resp.StatusCode)
			}
			doc := parseHTMLDoc(t, body)
			pageText := htmlText(doc)
			if !strings.Contains(pageText, tc.want) {
				t.Fatalf("page text missing %q", tc.want)
			}
			if tc.linked {
				for _, btn := range findHTMLNodes(doc, func(n *html.Node) bool { return n.Type == html.ElementNode && n.Data == "button" }) {
					if strings.TrimSpace(htmlText(btn)) == "Connect Bungie.net" {
						t.Fatal("connected user still sees Connect Bungie.net button")
					}
				}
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
			doc := parseHTMLDoc(t, string(b))
			if !strings.Contains(htmlText(doc), "EquipItem") {
				t.Fatal("HTML reference did not render EquipItem documentation")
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
			doc := parseHTMLDoc(t, body)
			pageText := htmlText(doc)
			if !strings.Contains(pageText, tc.message) || strings.Contains(body, "ErrorCode") || strings.Contains(body, "Import result:") {
				t.Fatal("raw or incorrect import feedback")
			}
			warningSections := findHTMLNodes(doc, func(n *html.Node) bool {
				return n.Type == html.ElementNode && n.Data == "section" && htmlHasClass(n, "import-warnings")
			})
			if (len(warningSections) > 0) != tc.warnings {
				t.Fatalf("warning section count = %d, want present=%v", len(warningSections), tc.warnings)
			}
			if tc.warnings {
				items := findHTMLNodes(warningSections[0], func(n *html.Node) bool {
					return n.Type == html.ElementNode && n.Data == "li"
				})
				var texts []string
				for _, li := range items {
					texts = append(texts, strings.TrimSpace(htmlText(li)))
				}
				if !slices.Contains(texts, "Item unavailable in Taken King.") || !slices.Contains(texts, "Unsafe <script>alert(1)</script> text.") {
					t.Fatalf("unexpected warning list items: %q", texts)
				}
				// Ensure the untrusted <script> tag was escaped and never parsed as an active script element.
				if strings.Contains(body, "<script>alert(1)</script>") {
					t.Fatal("unescaped inline script tag in HTML")
				}
				for _, sc := range findHTMLNodes(warningSections[0], func(n *html.Node) bool { return n.Type == html.ElementNode && n.Data == "script" }) {
					t.Fatalf("unexpected executable <script> node inside warnings: %v", sc)
				}
			}
			resp, err = client.Get(ts.URL + "/account")
			if err != nil {
				t.Fatal(err)
			}
			raw, _ = io.ReadAll(resp.Body)
			resp.Body.Close()
			secondDoc := parseHTMLDoc(t, string(raw))
			secondWarnings := findHTMLNodes(secondDoc, func(n *html.Node) bool {
				return n.Type == html.ElementNode && n.Data == "section" && htmlHasClass(n, "import-warnings")
			})
			if len(secondWarnings) != 0 {
				t.Fatal("warnings were not consumed")
			}
		})
	}
}
