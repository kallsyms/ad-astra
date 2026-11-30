package debugapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/bap"
)

type stubScriptReloader struct {
	report bap.ScriptReloadReport
	err    error
	calls  int
}

func (s *stubScriptReloader) ReloadMissionScripts(context.Context) (bap.ScriptReloadReport, error) {
	s.calls++
	return s.report, s.err
}

type reloadCapableDispatcher struct {
	stubScriptReloader
}

func (d *reloadCapableDispatcher) DispatchDebugEvent(context.Context, bap.DebugEvent) (map[string]any, error) {
	return map[string]any{"sessions": 0}, nil
}

type plainDispatcher struct{}

func (plainDispatcher) DispatchDebugEvent(context.Context, bap.DebugEvent) (map[string]any, error) {
	return map[string]any{"sessions": 0}, nil
}

func TestReloadScriptsUsesExplicitReloader(t *testing.T) {
	reloader := &stubScriptReloader{
		report: bap.ScriptReloadReport{
			Checked:   2,
			Reloaded:  1,
			Unchanged: 1,
			Results: []bap.ScriptReloadInstanceResult{
				{
					InstanceID:   "inst-1",
					Activity:     "story-restoration",
					Status:       bap.ScriptReloadStatusReloaded,
					ScriptHash:   "abc123",
					StateVersion: 2,
				},
				{
					InstanceID:   "inst-2",
					Activity:     "cosmodrome-patrol",
					Status:       bap.ScriptReloadStatusUnchanged,
					ScriptHash:   "def456",
					StateVersion: 1,
				},
			},
		},
	}
	fallback := &reloadCapableDispatcher{}
	srv := &Server{
		Reloader:   reloader,
		Dispatcher: fallback,
	}

	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/reload_scripts", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	if reloader.calls != 1 {
		t.Fatalf("reloader calls=%d, want 1", reloader.calls)
	}
	if fallback.calls != 0 {
		t.Fatalf("fallback dispatcher reloader calls=%d, want 0", fallback.calls)
	}
	var got bap.ScriptReloadReport
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode report: %v", err)
	}
	if got.Checked != 2 || got.Reloaded != 1 || got.Unchanged != 1 || len(got.Results) != 2 {
		t.Fatalf("unexpected report: %+v", got)
	}
	if got.Results[0].InstanceID != "inst-1" || got.Results[0].Status != bap.ScriptReloadStatusReloaded {
		t.Fatalf("unexpected first result: %+v", got.Results[0])
	}
}

func TestReloadScriptsFallsBackToDispatcherReloader(t *testing.T) {
	dispatcher := &reloadCapableDispatcher{
		stubScriptReloader: stubScriptReloader{
			report: bap.ScriptReloadReport{
				Checked:  1,
				Reloaded: 1,
				Results: []bap.ScriptReloadInstanceResult{
					{InstanceID: "inst-fb", Activity: "devils-lair", Status: bap.ScriptReloadStatusReloaded},
				},
			},
		},
	}
	srv := &Server{Dispatcher: dispatcher}

	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/reload_scripts", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	if dispatcher.calls != 1 {
		t.Fatalf("dispatcher reloader calls=%d, want 1", dispatcher.calls)
	}
	var got bap.ScriptReloadReport
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode report: %v", err)
	}
	if got.Checked != 1 || got.Reloaded != 1 || len(got.Results) != 1 || got.Results[0].InstanceID != "inst-fb" {
		t.Fatalf("unexpected report: %+v", got)
	}
}

func TestReloadScriptsUnavailableReturnsNotImplemented(t *testing.T) {
	for _, tc := range []struct {
		name string
		srv  *Server
	}{
		{name: "nil_reloader_and_dispatcher", srv: &Server{}},
		{name: "plain_dispatcher", srv: &Server{Dispatcher: plainDispatcher{}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			tc.srv.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/reload_scripts", nil))
			if rec.Code != http.StatusNotImplemented {
				t.Fatalf("status=%d, want %d (body=%s)", rec.Code, http.StatusNotImplemented, rec.Body.String())
			}
			var body map[string]any
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatalf("decode error JSON: %v", err)
			}
			if _, ok := body["error"].(string); !ok {
				t.Fatalf("missing error field: %v", body)
			}
		})
	}
}

func TestReloadScriptsPropagatesReloaderErrorAsInternalError(t *testing.T) {
	srv := &Server{
		Reloader: &stubScriptReloader{err: errors.New("lock timeout")},
	}
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/reload_scripts", nil))
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status=%d, want %d (body=%s)", rec.Code, http.StatusInternalServerError, rec.Body.String())
	}
}

func TestReloadScriptsRejectsNonPostAndRespectsServeOperationBoundary(t *testing.T) {
	if !IsSandboxOperation("reload_scripts") {
		t.Fatal("IsSandboxOperation(reload_scripts) = false, want true")
	}

	reloader := &stubScriptReloader{
		report: bap.ScriptReloadReport{Checked: 1, Unchanged: 1, Results: []bap.ScriptReloadInstanceResult{}},
	}
	srv := &Server{Reloader: reloader}

	getRec := httptest.NewRecorder()
	srv.ServeHTTP(getRec, httptest.NewRequest(http.MethodGet, "/reload_scripts", nil))
	if getRec.Code != http.StatusNotFound {
		t.Fatalf("GET /reload_scripts: status=%d, want 404", getRec.Code)
	}

	// ServeOperation always requires AccountAccess.
	unscopedRec := httptest.NewRecorder()
	srv.ServeOperation(unscopedRec, httptest.NewRequest(http.MethodPost, "/Sandbox/reload_scripts", nil), "reload_scripts")
	if unscopedRec.Code != http.StatusNotFound {
		t.Fatalf("ServeOperation without AccountAccess: status=%d, want 404", unscopedRec.Code)
	}

	// With AccountAccess configured, ServeOperation routes POST /Sandbox/reload_scripts cleanly.
	srv.AccountAccess = &AccountAccess{
		AccountID: "acct-1",
		WriteError: func(w http.ResponseWriter, status int, msg string) {
			w.WriteHeader(status)
		},
	}
	req := httptest.NewRequest(http.MethodPost, "/Sandbox/reload_scripts", nil)
	beforeURL := *req.URL
	scopedRec := httptest.NewRecorder()
	srv.ServeOperation(scopedRec, req, "reload_scripts")
	if scopedRec.Code != http.StatusOK {
		t.Fatalf("ServeOperation with AccountAccess: status=%d body=%s", scopedRec.Code, scopedRec.Body.String())
	}
	if *req.URL != beforeURL {
		t.Fatalf("ServeOperation mutated caller request URL: got %v, want %v", *req.URL, beforeURL)
	}
	if reloader.calls != 1 {
		t.Fatalf("reloader calls=%d, want 1", reloader.calls)
	}
}
