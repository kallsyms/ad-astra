package app

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/bap"
	"github.com/kallsyms/ad-astra/v2/internal/game"
	"github.com/kallsyms/ad-astra/v2/internal/observability"
)

func TestRetailContentBaseURLDefaultsToHTTPListener(t *testing.T) {
	got := retailContentBaseURL(Config{
		HTTPAddr:  "127.0.0.1:8080",
		HTTPSAddr: "127.0.0.1:8443",
	})
	const want = "http://127.0.0.1:8080"
	if got != want {
		t.Fatalf("retailContentBaseURL = %q, want %q", got, want)
	}
}

func TestRetailContentBaseURLOverride(t *testing.T) {
	got := retailContentBaseURL(Config{
		HTTPAddr:       "127.0.0.1:8080",
		ContentBaseURL: " http://127.0.0.1:9090/custom ",
	})
	const want = "http://127.0.0.1:9090/custom"
	if got != want {
		t.Fatalf("retailContentBaseURL = %q, want %q", got, want)
	}
}

func TestAuthenticationConfigurationFailsClosed(t *testing.T) {
	for _, cfg := range []Config{
		{},
		{ShadNetWebAPI: "https://provider"},
		{OrbisManifest: "signed.catalog", OrbisManifestPublicKey: "public.pem"},
	} {
		if err := Run(context.Background(), cfg); err == nil {
			t.Fatal("unsafe authentication configuration accepted")
		}
	}
}

type stubScriptReloader struct {
	ch chan struct{}
}

func (s *stubScriptReloader) ReloadMissionScripts(context.Context) (bap.ScriptReloadReport, error) {
	select {
	case s.ch <- struct{}{}:
	default:
	}
	return bap.ScriptReloadReport{Checked: 1, Reloaded: 1}, nil
}

func waitForSignal(t *testing.T, ch <-chan struct{}, label string) {
	t.Helper()
	select {
	case <-ch:
	case <-time.After(2 * time.Second):
		t.Fatalf("timed out waiting for %s", label)
	}
}

func TestWatchScriptsDirTriggersReloadOnJSChanges(t *testing.T) {
	dir := t.TempDir()
	initialFile := filepath.Join(dir, "dark_within.js")
	if err := os.WriteFile(initialFile, []byte("(function(ctx){})"), 0o644); err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	reloader := &stubScriptReloader{ch: make(chan struct{}, 8)}

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		watchScriptsDir(ctx, dir, 15*time.Millisecond, reloader)
	}()
	defer func() {
		cancel()
		wg.Wait()
	}()

	// Non-.js files and unchanged baseline must not trigger a reload.
	if err := os.WriteFile(filepath.Join(dir, "README.txt"), []byte("ignore me"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, "subdir.js"), 0o755); err != nil {
		t.Fatal(err)
	}
	select {
	case <-reloader.ch:
		t.Fatal("unexpected reload triggered without .js file changes")
	case <-time.After(80 * time.Millisecond):
	}

	// Modifying an existing .js file triggers reload.
	if err := os.WriteFile(initialFile, []byte("(function(ctx){ /* v2 updated content */ })"), 0o644); err != nil {
		t.Fatal(err)
	}
	waitForSignal(t, reloader.ch, "reload on .js modification")

	// Creating a new .js file triggers reload.
	addedFile := filepath.Join(dir, "warmind.js")
	if err := os.WriteFile(addedFile, []byte("(function(ctx){ /* added */ })"), 0o644); err != nil {
		t.Fatal(err)
	}
	waitForSignal(t, reloader.ch, "reload on .js creation")

	// Removing a .js file triggers reload.
	if err := os.Remove(addedFile); err != nil {
		t.Fatal(err)
	}
	waitForSignal(t, reloader.ch, "reload on .js removal")
}

func TestGameHTTPSHandlerIsolatesModernAPIs(t *testing.T) {
	metrics := observability.New("d1-test", nil)
	apiStub := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("api"))
	})
	gameStub := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("game"))
	})

	httpHandler, gameHTTPSHandler := newHTTPHandlers(metrics, apiStub, gameStub)

	apiPaths := []string{
		"/D1/Platform/Destiny/2/MyAccount/Vault/",
		"/Platform/Destiny/2/MyAccount/Vault/",
		"/D1/Platform/User/GetMembershipsForCurrentUser/",
		"/Platform/User/GetMembershipsForCurrentUser/",
		"/Sandbox/reload_scripts",
		"/AdAstra/Authorize",
	}
	for _, path := range apiPaths {
		httpRec := httptest.NewRecorder()
		httpHandler.ServeHTTP(httpRec, httptest.NewRequest(http.MethodGet, path, nil))
		if httpRec.Code != http.StatusOK || httpRec.Body.String() != "api" {
			t.Fatalf("HTTP %s: got status=%d body=%q, want 200 \"api\"", path, httpRec.Code, httpRec.Body.String())
		}

		httpsRec := httptest.NewRecorder()
		gameHTTPSHandler.ServeHTTP(httpsRec, httptest.NewRequest(http.MethodGet, path, nil))
		if httpsRec.Body.String() == "api" {
			t.Fatalf("game HTTPS %s unexpectedly routed to modern API handler", path)
		}
		if httpsRec.Code != http.StatusOK || httpsRec.Body.String() != "game" {
			t.Fatalf("game HTTPS %s: got status=%d body=%q, want 200 \"game\"", path, httpsRec.Code, httpsRec.Body.String())
		}
	}

	// /debug/ returns 404 on both listeners.
	for name, h := range map[string]http.Handler{"http": httpHandler, "https": gameHTTPSHandler} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/debug/pprof/", nil))
		if rec.Code != http.StatusNotFound {
			t.Fatalf("%s /debug/pprof/: got status %d, want 404", name, rec.Code)
		}
	}

	// Game endpoints still work on both listeners.
	for name, h := range map[string]http.Handler{"http": httpHandler, "https": gameHTTPSHandler} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/retail/content", nil))
		if rec.Code != http.StatusOK || rec.Body.String() != "game" {
			t.Fatalf("%s /retail/content: got status=%d body=%q, want 200 \"game\"", name, rec.Code, rec.Body.String())
		}
	}
}

func TestInvalidScriptsDirFailsClosed(t *testing.T) {
	cfg := Config{
		ShadNetWebAPI: "https://provider", OrbisManifest: "signed.catalog", OrbisManifestPublicKey: "public.pem",
		ScriptsDir: filepath.Join(t.TempDir(), "does-not-exist"),
	}
	if err := Run(context.Background(), cfg); err == nil {
		t.Fatal("expected error for missing scripts directory")
	}
	if got := game.ScriptsDir(); got != "" {
		t.Fatalf("game.ScriptsDir() leaked %q after failed startup", got)
	}
}
