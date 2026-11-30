package httpcommon

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/kallsyms/ad-astra/internal/manifest"
)

func TestNormalizeHost(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want string
	}{
		{"example.com", "example.com"},
		{"EXAMPLE.COM:8080", "example.com"},
		{"  127.0.0.1:8443  ", "127.0.0.1"},
		{"[::1]:8080", "::1"},
		{"[2001:DB8::1]:8443", "2001:db8::1"},
		{"[::1]", "::1"},
		{"::1", "::1"},
		{"example.com:", "example.com"},
		{"", ""},
	} {
		if got := NormalizeHost(tc.in); got != tc.want {
			t.Errorf("NormalizeHost(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestReadBody(t *testing.T) {
	t.Run("nil body", func(t *testing.T) {
		req := &http.Request{}
		body, truncated, err := ReadBody(req)
		if err != nil || truncated || body != nil {
			t.Fatalf("ReadBody(nil) = (%q, %v, %v)", body, truncated, err)
		}
	})

	t.Run("within limit", func(t *testing.T) {
		payload := []byte("small request payload")
		req := httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(payload))
		body, truncated, err := ReadBody(req)
		if err != nil {
			t.Fatalf("ReadBody error: %v", err)
		}
		if truncated {
			t.Fatal("expected truncated=false")
		}
		if !bytes.Equal(body, payload) {
			t.Fatalf("body = %q, want %q", body, payload)
		}
	})

	t.Run("exact limit is not truncated", func(t *testing.T) {
		payload := bytes.Repeat([]byte("a"), MaxRequestBody)
		req := httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(payload))
		body, truncated, err := ReadBody(req)
		if err != nil {
			t.Fatalf("ReadBody error: %v", err)
		}
		if truncated {
			t.Fatal("expected truncated=false at exact cap")
		}
		if len(body) != MaxRequestBody {
			t.Fatalf("len(body) = %d, want %d", len(body), MaxRequestBody)
		}
	})

	t.Run("exceeds size cap truncates", func(t *testing.T) {
		payload := bytes.Repeat([]byte("b"), MaxRequestBody+256)
		req := httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(payload))
		body, truncated, err := ReadBody(req)
		if err != nil {
			t.Fatalf("ReadBody error: %v", err)
		}
		if !truncated {
			t.Fatal("expected truncated=true when body exceeds MaxRequestBody")
		}
		if len(body) != MaxRequestBody {
			t.Fatalf("len(body) = %d, want %d", len(body), MaxRequestBody)
		}
	})
}

func TestRequestMatchers(t *testing.T) {
	signOnCases := []struct {
		host, path string
		want       bool
	}{
		{"signon.deadorbit.net", "/anything", true},
		{"example.com", "/SignOn", true},
		{"example.com", "/v1/signon", true},
		{"example.com", "/signon/extra", false},
		{"bungie.net", "/Platform/Destiny", false},
	}
	for _, tc := range signOnCases {
		if got := IsSignOnRequest(tc.host, tc.path); got != tc.want {
			t.Errorf("IsSignOnRequest(%q, %q) = %v, want %v", tc.host, tc.path, got, tc.want)
		}
	}

	manifestCases := []struct {
		path string
		want bool
	}{
		{"/m", true},
		{"/M", true},
		{"/retail/v1/manifest.bin", true},
		{"/Manifest", true},
		{"/m/other", false},
		{"/status", false},
	}
	for _, tc := range manifestCases {
		if got := IsContentManifestRequest(tc.path); got != tc.want {
			t.Errorf("IsContentManifestRequest(%q) = %v, want %v", tc.path, got, tc.want)
		}
	}

	dwCases := []struct {
		host, path string
		want       bool
	}{
		{"destiny-auth.demonware.net", "/auth/", true},
		{"lsg.demonware.net", "/v1/AUTH/ticket", true},
		{"destiny-auth.demonware.net", "/lobby", false},
		{"bungie.net", "/auth/", false},
	}
	for _, tc := range dwCases {
		if got := IsDemonwareAuthRequest(tc.host, tc.path); got != tc.want {
			t.Errorf("IsDemonwareAuthRequest(%q, %q) = %v, want %v", tc.host, tc.path, got, tc.want)
		}
	}
}

func TestContentManifest(t *testing.T) {
	t.Run("default embedded manifest succeeds", func(t *testing.T) {
		rec := httptest.NewRecorder()
		ContentManifest(rec, manifest.Options{})

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200", rec.Code)
		}
		if got := rec.Header().Get("Content-Type"); got != "application/octet-stream" {
			t.Fatalf("Content-Type = %q", got)
		}
		if got := rec.Header().Get("Cache-Control"); got != "no-store" {
			t.Fatalf("Cache-Control = %q", got)
		}
		if got := rec.Header().Get("X-D1-Private-Server"); got != "content-manifest" {
			t.Fatalf("X-D1-Private-Server = %q", got)
		}
		if rec.Body.Len() == 0 {
			t.Fatal("expected non-empty manifest body")
		}
		if gotLen := rec.Header().Get("Content-Length"); gotLen != strconv.Itoa(rec.Body.Len()) {
			t.Fatalf("Content-Length = %q, want %d", gotLen, rec.Body.Len())
		}
	})

	t.Run("invalid manifest options return 500", func(t *testing.T) {
		rec := httptest.NewRecorder()
		ContentManifest(rec, manifest.Options{File: "/nonexistent/path/manifest.bin"})

		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("status = %d, want 500", rec.Code)
		}
		if !strings.Contains(rec.Body.String(), "content manifest unavailable") {
			t.Fatalf("unexpected error body: %q", rec.Body.String())
		}
	})
}

func TestFallback(t *testing.T) {
	t.Run("HEAD returns 200 empty", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodHead, "http://bungie.net/anything", nil)
		rec := httptest.NewRecorder()
		Fallback(rec, req, "1.24")
		if rec.Code != http.StatusOK || rec.Body.Len() != 0 {
			t.Fatalf("HEAD got status=%d body=%q", rec.Code, rec.Body.String())
		}
	})

	t.Run("upload routes return 204", func(t *testing.T) {
		for _, p := range []string{"/ticket_drop", "/v1/upload/crash"} {
			req := httptest.NewRequest(http.MethodPost, "http://bungie.net"+p, nil)
			rec := httptest.NewRecorder()
			Fallback(rec, req, "1.24")
			if rec.Code != http.StatusNoContent {
				t.Fatalf("%s status = %d, want 204", p, rec.Code)
			}
		}
	})

	t.Run("motd route returns enabled json", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "http://bungie.net/v1/MOTD", nil)
		rec := httptest.NewRecorder()
		Fallback(rec, req, "1.24")
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200", rec.Code)
		}
		var payload struct {
			MOTD    string `json:"motd"`
			Enabled bool   `json:"enabled"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
			t.Fatalf("decode json: %v", err)
		}
		if !payload.Enabled || payload.MOTD == "" {
			t.Fatalf("unexpected motd payload: %+v", payload)
		}
	})

	t.Run("version route returns content version", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "http://bungie.net/content/info", nil)
		rec := httptest.NewRecorder()
		Fallback(rec, req, "2.3.1.1")
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200", rec.Code)
		}
		var payload struct {
			Version string `json:"version"`
			Status  string `json:"status"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
			t.Fatalf("decode json: %v", err)
		}
		if payload.Version != "2.3.1.1" || payload.Status != "ok" {
			t.Fatalf("unexpected version payload: %+v", payload)
		}
	})

	t.Run("unmatched route echoes normalized host and path", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "http://BUNGIE.NET:8443/custom/path", nil)
		rec := httptest.NewRecorder()
		Fallback(rec, req, "1.24")
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200", rec.Code)
		}
		var payload struct {
			Status string `json:"status"`
			Host   string `json:"host"`
			Path   string `json:"path"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
			t.Fatalf("decode json: %v", err)
		}
		if payload.Status != "ok" || payload.Host != "bungie.net" || payload.Path != "/custom/path" {
			t.Fatalf("unexpected unmatched payload: %+v", payload)
		}
	})
}

func TestStatusRecorder(t *testing.T) {
	rec := httptest.NewRecorder()
	sr := &StatusRecorder{ResponseWriter: rec}
	if _, err := sr.Write([]byte("ok")); err != nil {
		t.Fatal(err)
	}
	if sr.Status != http.StatusOK {
		t.Fatalf("implicit Write status = %d, want 200", sr.Status)
	}

	rec2 := httptest.NewRecorder()
	sr2 := &StatusRecorder{ResponseWriter: rec2}
	sr2.WriteHeader(http.StatusAccepted)
	if sr2.Status != http.StatusAccepted {
		t.Fatalf("explicit WriteHeader status = %d, want 202", sr2.Status)
	}
}
