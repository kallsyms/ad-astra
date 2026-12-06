package destinyapi

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/identity"
)

type panicRoundTripper struct {
	t *testing.T
}

func (p panicRoundTripper) RoundTrip(r *http.Request) (*http.Response, error) {
	p.t.Fatalf("unexpected callback to identity service: %s %s", r.Method, r.URL.String())
	return nil, nil
}

func sampleSignedImportPayload(t *testing.T, sourceType int) ([]byte, identity.Snapshot) {
	t.Helper()
	snap := identity.Snapshot{
		MembershipType: sourceType,
		MembershipID:   "10001",
		Character: identity.Character{
			Base: identity.CharacterBase{
				MembershipID: "10001",
				CharacterID:  "20001",
				ClassType:    0,
				RaceHash:     3887404748,
				GenderType:   0,
				PowerLevel:   100,
			},
			Level: 20,
		},
		Progression: json.RawMessage(`{"levelProgression":{"progressionHash":1716568313,"currentProgress":150000}}`),
	}
	req := importCharacterRequest{
		MembershipType: sourceType,
		MembershipID:   "10001",
		CharacterID:    "20001",
		ShadNetIssuer:  "issuer",
		ShadNetUserID:  "alice",
		Snapshot:       &snap,
	}
	raw, err := json.Marshal(req)
	if err != nil {
		t.Fatal(err)
	}
	return raw, snap
}

func TestImportAcceptsSignedSnapshotWithoutCallback(t *testing.T) {
	for _, sourceType := range []int{1, 2} {
		t.Run(strconv.Itoa(sourceType), func(t *testing.T) {
			s, _, _ := apiSetup(t)
			secret := strings.Repeat("k", 32)
			s.Identity = identity.Client{
				URL:    "http://internal-auth.local:8090",
				ID:     "live",
				Secret: secret,
				HTTP:   &http.Client{Transport: panicRoundTripper{t: t}},
			}
			raw, _ := sampleSignedImportPayload(t, sourceType)
			ts := strconv.FormatInt(time.Now().Unix(), 10)
			sig := hex.EncodeToString(identity.ImportSignature(secret, "live", "aa-alice", ts, raw))

			r := httptest.NewRequest(http.MethodPost, "/AdAstra/Import/", strings.NewReader(string(raw)))
			r.Header.Set("Authorization", "Bearer alice")
			r.Header.Set("Content-Type", "application/json")
			r.Header.Set(importTimestampHeader, ts)
			r.Header.Set(importSignatureHeader, sig)
			w := httptest.NewRecorder()
			s.ServeHTTP(w, r)

			if w.Code != http.StatusOK {
				t.Fatalf("signed snapshot import failed: status=%d body=%s", w.Code, w.Body.String())
			}
			var out struct {
				ErrorCode int             `json:"ErrorCode"`
				Response  db.ImportResult `json:"Response"`
			}
			if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
				t.Fatal(err)
			}
			if out.ErrorCode != 1 || out.Response.CharacterID == "" {
				t.Fatalf("unexpected import result: %+v", out)
			}
		})
	}
}

func TestImportRejectsForgedOrInvalidSnapshotSignature(t *testing.T) {
	secret := strings.Repeat("k", 32)
	raw, _ := sampleSignedImportPayload(t, 2)
	now := time.Now()
	nowTS := strconv.FormatInt(now.Unix(), 10)
	validSig := hex.EncodeToString(identity.ImportSignature(secret, "live", "aa-alice", nowTS, raw))
	oldTS := strconv.FormatInt(now.Add(-10*time.Minute).Unix(), 10)
	oldSig := hex.EncodeToString(identity.ImportSignature(secret, "live", "aa-alice", oldTS, raw))
	futureTS := strconv.FormatInt(now.Add(10*time.Minute).Unix(), 10)
	futureSig := hex.EncodeToString(identity.ImportSignature(secret, "live", "aa-alice", futureTS, raw))
	wrongSecretSig := hex.EncodeToString(identity.ImportSignature(strings.Repeat("x", 32), "live", "aa-alice", nowTS, raw))
	wrongClientSig := hex.EncodeToString(identity.ImportSignature(secret, "sandbox", "aa-alice", nowTS, raw))
	wrongSubjectSig := hex.EncodeToString(identity.ImportSignature(secret, "live", "aa-bob", nowTS, raw))
	tamperedBody := strings.Replace(string(raw), `"characterLevel":20`, `"characterLevel":40`, 1)

	cases := []struct {
		name         string
		serverSecret string
		body         string
		ts           string
		sig          string
	}{
		{name: "missing signature headers", serverSecret: secret, body: string(raw)},
		{name: "malformed hex signature", serverSecret: secret, body: string(raw), ts: nowTS, sig: "not-hex"},
		{name: "wrong secret", serverSecret: secret, body: string(raw), ts: nowTS, sig: wrongSecretSig},
		{name: "wrong client ID", serverSecret: secret, body: string(raw), ts: nowTS, sig: wrongClientSig},
		{name: "wrong subject", serverSecret: secret, body: string(raw), ts: nowTS, sig: wrongSubjectSig},
		{name: "tampered body", serverSecret: secret, body: tamperedBody, ts: nowTS, sig: validSig},
		{name: "expired timestamp", serverSecret: secret, body: string(raw), ts: oldTS, sig: oldSig},
		{name: "future timestamp", serverSecret: secret, body: string(raw), ts: futureTS, sig: futureSig},
		{name: "unconfigured server secret", serverSecret: "", body: string(raw), ts: nowTS, sig: validSig},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s, alice, _ := apiSetup(t)
			s.Identity = identity.Client{
				URL:    "http://internal-auth.local:8090",
				ID:     "live",
				Secret: tc.serverSecret,
				HTTP:   &http.Client{Transport: panicRoundTripper{t: t}},
			}

			r := httptest.NewRequest(http.MethodPost, "/AdAstra/Import/", strings.NewReader(tc.body))
			r.Header.Set("Authorization", "Bearer alice")
			r.Header.Set("Content-Type", "application/json")
			if tc.ts != "" {
				r.Header.Set(importTimestampHeader, tc.ts)
			}
			if tc.sig != "" {
				r.Header.Set(importSignatureHeader, tc.sig)
			}
			w := httptest.NewRecorder()
			s.ServeHTTP(w, r)

			if w.Code != http.StatusForbidden {
				t.Fatalf("status = %d, want 403 (body=%s)", w.Code, w.Body.String())
			}
			var envelope apiError
			if err := json.Unmarshal(w.Body.Bytes(), &envelope); err != nil || envelope.ErrorCode != http.StatusForbidden {
				t.Fatalf("expected JSON 403 envelope, got %s", w.Body.String())
			}
			scoped, err := s.Store.WithAccount(context.Background(), alice.AccountID)
			if err != nil {
				t.Fatal(err)
			}
			chars, err := scoped.ListCharacters(context.Background())
			if err != nil || len(chars) != 1 {
				t.Fatalf("forged snapshot mutated roster: chars=%d err=%v", len(chars), err)
			}
		})
	}
}

func TestImportRejectsSignedSnapshotIdentityMismatch(t *testing.T) {
	s, _, _ := apiSetup(t)
	secret := strings.Repeat("k", 32)
	s.Identity = identity.Client{
		URL:    "http://internal-auth.local:8090",
		ID:     "live",
		Secret: secret,
		HTTP:   &http.Client{Transport: panicRoundTripper{t: t}},
	}
	_, snap := sampleSignedImportPayload(t, 2)
	snap.Character.Base.CharacterID = "different-char"
	raw, err := json.Marshal(importCharacterRequest{
		MembershipType: 2,
		MembershipID:   "10001",
		CharacterID:    "20001",
		ShadNetIssuer:  "issuer",
		ShadNetUserID:  "alice",
		Snapshot:       &snap,
	})
	if err != nil {
		t.Fatal(err)
	}
	ts := strconv.FormatInt(time.Now().Unix(), 10)
	sig := hex.EncodeToString(identity.ImportSignature(secret, "live", "aa-alice", ts, raw))

	r := httptest.NewRequest(http.MethodPost, "/AdAstra/Import/", strings.NewReader(string(raw)))
	r.Header.Set("Authorization", "Bearer alice")
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set(importTimestampHeader, ts)
	r.Header.Set(importSignatureHeader, sig)
	w := httptest.NewRecorder()
	s.ServeHTTP(w, r)

	if w.Code != http.StatusBadGateway {
		t.Fatalf("status = %d, want 502 (body=%s)", w.Code, w.Body.String())
	}
}

type failingRoundTripper struct{}

func (failingRoundTripper) RoundTrip(*http.Request) (*http.Response, error) {
	return nil, errors.New("dial tcp 10.99.0.5:8090: connect: connection refused")
}

func TestImportSanitizesIdentityTransportErrors(t *testing.T) {
	s, _, _ := apiSetup(t)
	s.Identity = identity.Client{
		URL:    "http://internal-auth.local:8090",
		ID:     "live",
		Secret: strings.Repeat("s", 32),
		HTTP:   &http.Client{Transport: failingRoundTripper{}},
	}
	body := `{"membershipType":2,"membershipId":"10001","characterId":"20001","shadnetIssuer":"issuer","shadnetUserId":"alice"}`
	w := call(s, "POST", "/AdAstra/Import/", "alice", body)
	if w.Code != http.StatusBadGateway {
		t.Fatalf("status = %d, want 502 (body=%s)", w.Code, w.Body.String())
	}
	for _, secret := range []string{"internal-auth.local", "10.99.0.5", "8090", "connection refused"} {
		if strings.Contains(w.Body.String(), secret) {
			t.Fatalf("internal identity transport detail %q leaked in response: %s", secret, w.Body.String())
		}
	}
}

func TestImportPullUsesAuthenticatedTargetAndPreservesRetry(t *testing.T) {
	s, alice, _ := apiSetup(t)
	_, snap := sampleSignedImportPayload(t, 2)
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, pass, ok := r.BasicAuth()
		var req internalImportRequest
		if r.Method != http.MethodPost || r.URL.Path != "/internal/import" || !ok || user != "live" || pass != s.Identity.Secret ||
			json.NewDecoder(r.Body).Decode(&req) != nil || req.Token != "alice" || req.MembershipType != 2 ||
			req.MembershipID != snap.MembershipID || req.CharacterID != snap.Character.Base.CharacterID ||
			req.ShadNetIssuer != "issuer" || req.ShadNetUserID != "alice" {
			t.Error("invalid authenticated snapshot request")
			w.WriteHeader(http.StatusForbidden)
			return
		}
		json.NewEncoder(w).Encode(snap)
	}))
	defer upstream.Close()
	s.Identity = identity.Client{URL: upstream.URL, ID: "live", Secret: strings.Repeat("s", 32)}
	body := `{"membershipType":2,"membershipId":"10001","characterId":"20001","shadnetIssuer":"issuer","shadnetUserId":"alice"}`
	var first string
	for i := range 2 {
		resp := call(s, "POST", "/AdAstra/Import/", "alice", body)
		var result struct{ Response db.ImportResult }
		if resp.Code != 200 || json.Unmarshal(resp.Body.Bytes(), &result) != nil || result.Response.CharacterID == "" {
			t.Fatalf("pull response %d: %s", resp.Code, resp.Body.String())
		}
		if i == 0 {
			first = result.Response.CharacterID
		} else if !result.Response.AlreadyImported || result.Response.CharacterID != first {
			t.Fatal("retry allocated a second character")
		}
	}
	created, err := s.Store.Character(t.Context(), first)
	if err != nil || created.AccountID != alice.AccountID {
		t.Fatal("wrong pull destination", err)
	}
}

func TestImportRequiresOwnedShadNetTargetAndSupportedSource(t *testing.T) {
	s, _, _ := apiSetup(t)
	s.Identity.HTTP = &http.Client{Transport: panicRoundTripper{t}}
	body := `{"membershipType":2,"membershipId":"10001","characterId":"20001","shadnetIssuer":"issuer","shadnetUserId":"alice"}`
	for _, tc := range []struct {
		old, replace string
		status       int
	}{
		{`"alice"`, `"bob"`, http.StatusForbidden},
		{`"issuer"`, `"other"`, http.StatusForbidden},
		{`"membershipType":2`, `"membershipType":3`, http.StatusBadRequest},
		{`"20001"`, `""`, http.StatusBadRequest},
	} {
		resp := call(s, "POST", "/AdAstra/Import/", "alice", strings.Replace(body, tc.old, tc.replace, 1))
		if resp.Code != tc.status {
			t.Errorf("wrong response for %s: %s", tc.replace, resp.Body.String())
		}
	}
}
