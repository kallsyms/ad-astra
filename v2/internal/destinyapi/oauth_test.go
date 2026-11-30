package destinyapi

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/identity"
	"golang.org/x/net/html"
)

func extractHTMLText(t *testing.T, raw string) string {
	t.Helper()
	doc, err := html.Parse(strings.NewReader(raw))
	if err != nil {
		t.Fatalf("parse HTML: %v", err)
	}
	var b strings.Builder
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.TextNode {
			b.WriteString(n.Data)
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)
	return b.String()
}

func TestAuthorizeStartAndCallbackFlow(t *testing.T) {
	t.Run("returns 503 when OAuth is not configured", func(t *testing.T) {
		s, _, _ := apiSetup(t)
		w := call(s, http.MethodGet, "/AdAstra/Authorize/", "", "")
		if w.Code != http.StatusServiceUnavailable {
			t.Fatalf("status = %d, want 503 (body=%s)", w.Code, w.Body.String())
		}
		w = call(s, http.MethodGet, "/AdAstra/Callback/?state=s&code=c", "", "")
		if w.Code != http.StatusServiceUnavailable {
			t.Fatalf("callback status = %d, want 503 (body=%s)", w.Code, w.Body.String())
		}
	})

	t.Run("starts PKCE authorization and exchanges callback code", func(t *testing.T) {
		const (
			clientID     = "destiny-api-client"
			clientSecret = "0123456789abcdef0123456789abcdef"
			issuedToken  = "ad-astra-access-token-xyz"
		)

		var (
			expectedChallenge string
			gotAuthUser       string
			gotAuthPass       string
			gotGrantType      string
			gotCode           string
			gotVerifier       string
			tokenStatus       = http.StatusOK
		)

		tokenServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/oauth/token" {
				http.NotFound(w, r)
				return
			}
			gotAuthUser, gotAuthPass, _ = r.BasicAuth()
			if err := r.ParseForm(); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			gotGrantType = r.FormValue("grant_type")
			gotCode = r.FormValue("code")
			gotVerifier = r.FormValue("code_verifier")

			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(tokenStatus)
			if tokenStatus == http.StatusOK {
				_ = json.NewEncoder(w).Encode(map[string]any{
					"access_token": issuedToken,
					"token_type":   "Bearer",
					"expires_in":   900,
				})
			} else {
				_ = json.NewEncoder(w).Encode(map[string]string{"error": "invalid_grant"})
			}
		}))
		defer tokenServer.Close()

		s, _, _ := apiSetup(t)
		s.APIOrigin = "https://api.example.test"
		s.Identity = identity.Client{
			URL:    tokenServer.URL,
			ID:     clientID,
			Secret: clientSecret,
			HTTP:   tokenServer.Client(),
		}

		// Step 1: GET /AdAstra/Authorize/ sets state cookie and redirects with PKCE S256 challenge.
		startReq := httptest.NewRequest(http.MethodGet, "/AdAstra/Authorize/", nil)
		startRec := httptest.NewRecorder()
		s.ServeHTTP(startRec, startReq)

		if startRec.Code != http.StatusFound {
			t.Fatalf("authorizeStart status = %d, want 302 (body=%s)", startRec.Code, startRec.Body.String())
		}
		loc, err := url.Parse(startRec.Header().Get("Location"))
		if err != nil {
			t.Fatalf("parse redirect Location: %v", err)
		}
		if loc.Path != "/oauth/authorize" {
			t.Fatalf("redirect path = %q, want /oauth/authorize", loc.Path)
		}
		q := loc.Query()
		state := q.Get("state")
		expectedChallenge = q.Get("code_challenge")
		if state == "" || expectedChallenge == "" || q.Get("code_challenge_method") != "S256" {
			t.Fatalf("missing PKCE/state query params: %v", q)
		}
		if q.Get("client_id") != clientID || q.Get("scope") != "destiny" || q.Get("redirect_uri") != "https://api.example.test/AdAstra/Callback/" {
			t.Fatalf("unexpected OAuth authorize params: %v", q)
		}

		var authCookie *http.Cookie
		for _, c := range startRec.Result().Cookies() {
			if c.Name == "ad_astra_authorization" {
				authCookie = c
				break
			}
		}
		if authCookie == nil || authCookie.Value == "" || !authCookie.HttpOnly || !authCookie.Secure || authCookie.SameSite != http.SameSiteLaxMode || authCookie.Path != "/AdAstra/" {
			t.Fatalf("unexpected authorization cookie: %+v", authCookie)
		}

		// Step 2: Callback rejections (missing cookie, wrong state, tampered cookie) before consuming valid session.
		t.Run("rejects missing cookie", func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/AdAstra/Callback/?state="+url.QueryEscape(state)+"&code=abc", nil)
			rec := httptest.NewRecorder()
			s.ServeHTTP(rec, req)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400", rec.Code)
			}
		})

		t.Run("rejects mismatched state", func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/AdAstra/Callback/?state=wrong-state&code=abc", nil)
			req.AddCookie(authCookie)
			rec := httptest.NewRecorder()
			s.ServeHTTP(rec, req)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400", rec.Code)
			}
		})

		t.Run("rejects tampered cookie", func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/AdAstra/Callback/?state="+url.QueryEscape(state)+"&code=abc", nil)
			req.AddCookie(&http.Cookie{Name: authCookie.Name, Value: authCookie.Value + "-tampered"})
			rec := httptest.NewRecorder()
			s.ServeHTTP(rec, req)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400", rec.Code)
			}
		})

		// Step 3: Valid callback exchanges code and renders token HTML.
		cbReq := httptest.NewRequest(http.MethodGet, "/AdAstra/Callback/?state="+url.QueryEscape(state)+"&code=auth-code-123", nil)
		cbReq.AddCookie(authCookie)
		cbRec := httptest.NewRecorder()
		s.ServeHTTP(cbRec, cbReq)

		if cbRec.Code != http.StatusOK {
			t.Fatalf("callback status = %d, want 200 (body=%s)", cbRec.Code, cbRec.Body.String())
		}
		if gotAuthUser != clientID || gotAuthPass != clientSecret {
			t.Fatalf("token endpoint auth = (%q, %q), want (%q, %q)", gotAuthUser, gotAuthPass, clientID, clientSecret)
		}
		if gotGrantType != "authorization_code" || gotCode != "auth-code-123" || gotVerifier == "" {
			t.Fatalf("token exchange form: grant=%q code=%q verifier=%q", gotGrantType, gotCode, gotVerifier)
		}
		sum := sha256.Sum256([]byte(gotVerifier))
		if base64.RawURLEncoding.EncodeToString(sum[:]) != expectedChallenge {
			t.Fatal("sent code_verifier does not match S256 code_challenge from authorizeStart")
		}
		if got := cbRec.Header().Get("Referrer-Policy"); got != "no-referrer" {
			t.Fatalf("Referrer-Policy = %q, want no-referrer", got)
		}
		if !strings.Contains(cbRec.Header().Get("Content-Security-Policy"), "default-src 'none'") {
			t.Fatalf("missing strict CSP header: %q", cbRec.Header().Get("Content-Security-Policy"))
		}
		// Cookie must be cleared after callback.
		cleared := false
		for _, c := range cbRec.Result().Cookies() {
			if c.Name == "ad_astra_authorization" && c.MaxAge < 0 {
				cleared = true
			}
		}
		if !cleared {
			t.Fatal("authorization cookie was not cleared on callback")
		}
		renderedText := extractHTMLText(t, cbRec.Body.String())
		if !strings.Contains(renderedText, issuedToken) {
			t.Fatalf("rendered HTML missing issued access token: %q", renderedText)
		}

		// Step 4: Replaying the consumed state/cookie must fail.
		replayReq := httptest.NewRequest(http.MethodGet, "/AdAstra/Callback/?state="+url.QueryEscape(state)+"&code=auth-code-123", nil)
		replayReq.AddCookie(authCookie)
		replayRec := httptest.NewRecorder()
		s.ServeHTTP(replayRec, replayReq)
		if replayRec.Code != http.StatusBadRequest {
			t.Fatalf("replayed callback status = %d, want 400", replayRec.Code)
		}

		// Step 5: Provider error parameter and failed token exchange both return 400.
		for _, tc := range []struct {
			name        string
			querySuffix string
			tokenCode   int
		}{
			{name: "declined authorization", querySuffix: "&error=access_denied", tokenCode: http.StatusOK},
			{name: "failed code exchange", querySuffix: "&code=bad-code", tokenCode: http.StatusBadRequest},
		} {
			t.Run(tc.name, func(t *testing.T) {
				tokenStatus = tc.tokenCode
				sRec := httptest.NewRecorder()
				s.ServeHTTP(sRec, httptest.NewRequest(http.MethodGet, "/AdAstra/Authorize/", nil))
				l, _ := url.Parse(sRec.Header().Get("Location"))
				st := l.Query().Get("state")
				var ck *http.Cookie
				for _, c := range sRec.Result().Cookies() {
					if c.Name == "ad_astra_authorization" {
						ck = c
					}
				}
				req := httptest.NewRequest(http.MethodGet, "/AdAstra/Callback/?state="+url.QueryEscape(st)+tc.querySuffix, nil)
				req.AddCookie(ck)
				rec := httptest.NewRecorder()
				s.ServeHTTP(rec, req)
				if rec.Code != http.StatusBadRequest {
					t.Fatalf("%s status = %d, want 400", tc.name, rec.Code)
				}
			})
		}
	})
}

func TestTransferItemAndEquipItemsHTTP(t *testing.T) {
	s, alice, bob := apiSetup(t)
	ctx := context.Background()
	scoped, err := s.Store.WithAccount(ctx, alice.AccountID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := scoped.DB().ExecContext(ctx, `UPDATE characters SET level=40 WHERE id=?`, alice.ID); err != nil {
		t.Fatal(err)
	}
	primary, err := scoped.GrantItem(ctx, db.GrantItemInput{
		CharacterID: alice.ID,
		PublicHash:  0x1cba8a98,
		RawBAPKind:  0x8e0e,
		Bucket:      "primary",
		Container:   "backpack",
		StackCount:  1,
	})
	if err != nil {
		t.Fatal(err)
	}
	special, err := scoped.GrantItem(ctx, db.GrantItemInput{
		CharacterID: alice.ID,
		PublicHash:  346443851,
		RawBAPKind:  0x881b,
		Bucket:      "special",
		Container:   "backpack",
		StackCount:  1,
	})
	if err != nil {
		t.Fatal(err)
	}

	t.Run("TransferItem auth, ownership, validation, and round trip", func(t *testing.T) {
		toVaultBody, _ := json.Marshal(map[string]any{
			"membershipType":    2,
			"characterId":       id(alice.RuntimeKeyHex),
			"itemId":            id(primary.RuntimeKeyHex),
			"itemReferenceHash": primary.PublicHash,
			"stackSize":         1,
			"transferToVault":   true,
		})

		if w := call(s, http.MethodPost, "/Platform/Destiny/TransferItem/", "", string(toVaultBody)); w.Code != http.StatusUnauthorized {
			t.Fatalf("unauthenticated TransferItem status = %d, want 401", w.Code)
		}

		foreignBody, _ := json.Marshal(map[string]any{
			"membershipType":  2,
			"characterId":     id(bob.RuntimeKeyHex),
			"itemId":          id(primary.RuntimeKeyHex),
			"stackSize":       1,
			"transferToVault": true,
		})
		if w := call(s, http.MethodPost, "/Platform/Destiny/TransferItem/", "alice", string(foreignBody)); w.Code != http.StatusForbidden {
			t.Fatalf("foreign character TransferItem status = %d, want 403", w.Code)
		}

		badMembership, _ := json.Marshal(map[string]any{
			"membershipType":  1,
			"characterId":     id(alice.RuntimeKeyHex),
			"itemId":          id(primary.RuntimeKeyHex),
			"stackSize":       1,
			"transferToVault": true,
		})
		if w := call(s, http.MethodPost, "/Platform/Destiny/TransferItem/", "alice", string(badMembership)); w.Code != http.StatusBadRequest {
			t.Fatalf("invalid membershipType TransferItem status = %d, want 400", w.Code)
		}

		// Valid transfer to vault.
		w := call(s, http.MethodPost, "/Platform/Destiny/TransferItem/", "alice", string(toVaultBody))
		if w.Code != http.StatusOK {
			t.Fatalf("TransferItem to vault status = %d body=%s", w.Code, w.Body.String())
		}
		var env apiResponse
		if err := json.Unmarshal(w.Body.Bytes(), &env); err != nil || env.ErrorCode != 1 {
			t.Fatalf("TransferItem envelope = %+v err=%v", env, err)
		}
		stored, err := scoped.ItemByRuntimeKey(ctx, primary.RuntimeKeyHex)
		if err != nil || stored.Container != "vault" {
			t.Fatalf("item container after vault transfer = %q (err=%v), want vault", stored.Container, err)
		}

		// Transfer back to character backpack.
		fromVaultBody, _ := json.Marshal(map[string]any{
			"membershipType":    2,
			"characterId":       id(alice.RuntimeKeyHex),
			"itemId":            id(primary.RuntimeKeyHex),
			"itemReferenceHash": primary.PublicHash,
			"stackSize":         1,
			"transferToVault":   false,
		})
		w = call(s, http.MethodPost, "/Platform/Destiny/TransferItem/", "alice", string(fromVaultBody))
		if w.Code != http.StatusOK {
			t.Fatalf("TransferItem from vault status = %d body=%s", w.Code, w.Body.String())
		}
		stored, err = scoped.ItemByRuntimeKey(ctx, primary.RuntimeKeyHex)
		if err != nil || stored.Container != "backpack" {
			t.Fatalf("item container after withdraw = %q (err=%v), want backpack", stored.Container, err)
		}
	})

	t.Run("EquipItems auth, ownership, validation, and multi-item equip", func(t *testing.T) {
		equipBody, _ := json.Marshal(map[string]any{
			"membershipType": 2,
			"characterId":    id(alice.RuntimeKeyHex),
			"itemIds":        []string{id(primary.RuntimeKeyHex), id(special.RuntimeKeyHex)},
		})

		if w := call(s, http.MethodPost, "/Platform/Destiny/EquipItems/", "", string(equipBody)); w.Code != http.StatusUnauthorized {
			t.Fatalf("unauthenticated EquipItems status = %d, want 401", w.Code)
		}

		foreignBody, _ := json.Marshal(map[string]any{
			"membershipType": 2,
			"characterId":    id(bob.RuntimeKeyHex),
			"itemIds":        []string{id(primary.RuntimeKeyHex)},
		})
		if w := call(s, http.MethodPost, "/Platform/Destiny/EquipItems/", "alice", string(foreignBody)); w.Code != http.StatusForbidden {
			t.Fatalf("foreign character EquipItems status = %d, want 403", w.Code)
		}

		emptyBody, _ := json.Marshal(map[string]any{
			"membershipType": 2,
			"characterId":    id(alice.RuntimeKeyHex),
			"itemIds":        []string{},
		})
		if w := call(s, http.MethodPost, "/Platform/Destiny/EquipItems/", "alice", string(emptyBody)); w.Code != http.StatusBadRequest {
			t.Fatalf("empty itemIds EquipItems status = %d, want 400", w.Code)
		}

		badItemBody, _ := json.Marshal(map[string]any{
			"membershipType": 2,
			"characterId":    id(alice.RuntimeKeyHex),
			"itemIds":        []string{"not-a-number"},
		})
		if w := call(s, http.MethodPost, "/Platform/Destiny/EquipItems/", "alice", string(badItemBody)); w.Code != http.StatusBadRequest {
			t.Fatalf("malformed itemId EquipItems status = %d, want 400", w.Code)
		}

		w := call(s, http.MethodPost, "/Platform/Destiny/EquipItems/", "alice", string(equipBody))
		if w.Code != http.StatusOK {
			t.Fatalf("EquipItems status = %d body=%s", w.Code, w.Body.String())
		}
		var resp struct {
			ErrorCode int `json:"ErrorCode"`
			Response  struct {
				EquipResults []struct {
					ItemInstanceID string `json:"itemInstanceId"`
					EquipStatus    int    `json:"equipStatus"`
				} `json:"equipResults"`
			} `json:"Response"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
			t.Fatalf("decode EquipItems response: %v", err)
		}
		if resp.ErrorCode != 1 || len(resp.Response.EquipResults) != 2 {
			t.Fatalf("unexpected EquipItems response: %+v", resp)
		}
		for i, wantID := range []string{id(primary.RuntimeKeyHex), id(special.RuntimeKeyHex)} {
			got := resp.Response.EquipResults[i]
			if got.ItemInstanceID != wantID || got.EquipStatus != 1 {
				t.Fatalf("equipResults[%d] = %+v, want id=%s status=1", i, got, wantID)
			}
		}
		for _, keyHex := range []string{primary.RuntimeKeyHex, special.RuntimeKeyHex} {
			stored, err := scoped.ItemByRuntimeKey(ctx, keyHex)
			if err != nil || stored.Container != "equipped" {
				t.Fatalf("item %s container = %q (err=%v), want equipped", keyHex, stored.Container, err)
			}
		}
	})
}
