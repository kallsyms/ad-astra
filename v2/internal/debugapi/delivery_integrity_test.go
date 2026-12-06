package debugapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/testfixture/dbfixture"
)

func TestCommittedEventReturnsItemWhenLiveDeliveryFails(t *testing.T) {
	ctx := context.Background()
	store, err := dbfixture.Open(ctx, filepath.Join(t.TempDir(), "delivery.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	s := sandboxServer(t, store, failedQuestDispatcher{})
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPost, "/Sandbox/events", strings.NewReader(`{"type":"grant_item","payload":{"character_id":"titan-light8","raw_bap_kind":36366,"bucket":"primary","container":"backpack"}}`))
	serveSandbox(s, w, r)
	var response struct {
		ID     int64  `json:"id"`
		Status string `json:"status"`
		Result struct {
			Item      db.Item `json:"item"`
			Persisted bool    `json:"persisted"`
			Error     string  `json:"error"`
		} `json:"result"`
	}
	if err = json.Unmarshal(w.Body.Bytes(), &response); err != nil || w.Code != http.StatusAccepted || response.Status != "persisted_dispatch_failed" || !response.Result.Persisted || response.Result.Error == "" || response.ID == 0 {
		t.Fatalf("committed grant reported as rejection: %d %s %v", w.Code, w.Body.String(), err)
	}
	item, err := store.ItemByRuntimeKey(ctx, response.Result.Item.RuntimeKeyHex)
	if err != nil || item.ID != response.Result.Item.ID {
		t.Fatal("response lost committed identity", item, err)
	}
	var status, raw string
	if err = store.DB().QueryRowContext(ctx, `SELECT status,result_json FROM debug_events WHERE id=?`, response.ID).Scan(&status, &raw); err != nil {
		t.Fatalf("query debug_events: %v", err)
	}
	var recorded struct {
		Persisted bool   `json:"persisted"`
		Status    string `json:"status"`
	}
	if err = json.Unmarshal([]byte(raw), &recorded); err != nil {
		t.Fatalf("decode recorded result_json: %v", err)
	}
	if status != "failed" || !recorded.Persisted || recorded.Status != "persisted_dispatch_failed" {
		t.Fatalf("recorded outcome differs: status=%q recorded=%+v", status, recorded)
	}
}

func TestCommittedItemSurvivesEventRecordingFailureWithUsefulResponse(t *testing.T) {
	ctx := context.Background()
	store, err := dbfixture.Open(ctx, filepath.Join(t.TempDir(), "recording.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if _, err = store.DB().ExecContext(ctx, `CREATE TRIGGER reject_debug_record BEFORE INSERT ON debug_events BEGIN SELECT RAISE(FAIL, 'event recording unavailable'); END`); err != nil {
		t.Fatal(err)
	}
	s := sandboxServer(t, store, nil)
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPost, "/Sandbox/item_received", strings.NewReader(`{"compact_item_kind":34372,"name":"Weapon Parts","bucket":"materials","container":"backpack","stack_count":2,"dispatch_constructed_inventory":true}`))
	serveSandbox(s, w, r)
	var response struct {
		Status   string         `json:"status"`
		Item     db.Item        `json:"item"`
		Dispatch map[string]any `json:"dispatch"`
	}
	if err = json.Unmarshal(w.Body.Bytes(), &response); err != nil || w.Code != http.StatusAccepted || response.Status != "persisted_dispatch_failed" || response.Dispatch["sent"] != false || response.Dispatch["error"] == nil {
		t.Fatalf("post-commit failure lost response: %d %s %v", w.Code, w.Body.String(), err)
	}
	item, err := store.ItemByRuntimeKey(ctx, response.Item.RuntimeKeyHex)
	if err != nil || item.StackCount != 2 {
		t.Fatal("successful item mutation lost", item, err)
	}
}
