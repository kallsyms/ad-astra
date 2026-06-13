package debugapi

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/kallsyms/d1-server/v2/internal/bap"
	"github.com/kallsyms/d1-server/v2/internal/db"
)

type fakeDispatcher struct {
	events []bap.DebugEvent
}

func (f *fakeDispatcher) Sessions() []bap.SessionInfo {
	return []bap.SessionInfo{{ID: "main-1", Role: "main"}}
}

func (f *fakeDispatcher) DispatchDebugEvent(ctx context.Context, event bap.DebugEvent) (map[string]any, error) {
	f.events = append(f.events, event)
	return map[string]any{"sessions": 1}, nil
}

func TestDebugAPIGrantItemPersistsAndDispatches(t *testing.T) {
	ctx := context.Background()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "server.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	dispatcher := &fakeDispatcher{}
	server := &Server{Store: store, Dispatcher: dispatcher}

	body := []byte(`{
		"type":"grant_item",
		"payload":{
			"runtime_key_hex":"60000019d4777777",
			"public_hash":287454020,
			"raw_bap_kind":36366,
			"name":"Debug Autorifle",
			"bucket":"primary",
			"container":"backpack",
			"power_level":40,
			"plugs":[{"socket":0,"plug_hash":11259375,"enabled":true}]
		}
	}`)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/debug/events", bytes.NewReader(body))
	server.ServeHTTP(rec, req)
	if rec.Code != http.StatusAccepted {
		t.Fatalf("status = %d body = %s", rec.Code, rec.Body.String())
	}
	if len(dispatcher.events) != 1 || dispatcher.events[0].Type != "grant_item" {
		t.Fatalf("events = %+v", dispatcher.events)
	}
	item, err := store.ItemByRuntimeKey(ctx, "60000019d4777777")
	if err != nil {
		t.Fatal(err)
	}
	if item.Name != "Debug Autorifle" || item.Container != "backpack" || item.PowerLevel != 40 {
		t.Fatalf("debug-granted item = %+v", item)
	}
	var count int
	if err := store.DB().QueryRowContext(ctx, `SELECT count(*) FROM debug_events WHERE type = 'grant_item' AND status = 'sent'`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("sent debug event count = %d, want 1", count)
	}
}

func TestDebugAPISessions(t *testing.T) {
	store, err := db.Open(context.Background(), filepath.Join(t.TempDir(), "server.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	server := &Server{Store: store, Dispatcher: &fakeDispatcher{}}
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/debug/sessions", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	var sessions []bap.SessionInfo
	if err := json.Unmarshal(rec.Body.Bytes(), &sessions); err != nil {
		t.Fatal(err)
	}
	if len(sessions) != 1 || sessions[0].ID != "main-1" {
		t.Fatalf("sessions = %+v", sessions)
	}
}
