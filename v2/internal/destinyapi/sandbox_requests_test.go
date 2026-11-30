package destinyapi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

func TestSandboxTypedIdentityBoundaryBeforeSideEffects(t *testing.T) {
	s, alice, bob := apiSetup(t)
	ctx := context.Background()
	foreign, err := s.Store.ItemsForCharacter(ctx, bob.ID)
	if err != nil || len(foreign) == 0 {
		t.Fatalf("foreign fixture: %v", err)
	}
	before, err := s.Store.ListItems(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, request := range []struct {
		route, body string
		status      int
	}{
		{"events", fmt.Sprintf(`{"type":"quest_objective_probe","payload":{"runtime_key_hex":%q,"materials":1,"arc_kills":0}}`, foreign[0].RuntimeKeyHex), 400},
		{"events", `{"type":"quest_objective_probe","session_id":"chosen-session","payload":{}}`, 403},
		{"events", fmt.Sprintf(`{"type":"grant_item","payload":{"character_id":%q,"selected_reference":{"character_id":%q},"SELECTED_REFERENCE":{"runtime_key_hex":"60000020fffffff1"}}}`, alice.ID, bob.ID), 403},
		{"events", fmt.Sprintf(`{"type":"grant_item","payload":{"character_id":%q,"runtime_key_hex":%q}}`, alice.ID, foreign[0].RuntimeKeyHex), 403},
		{"events", `{"type":"grant_item","payload":{}} {}`, 400},
		{"item_received", fmt.Sprintf(`{"character_id":%q,"dry_run":true}`, bob.ID), 403},
		{"quests", fmt.Sprintf(`{"character_id":%q,"dry_run":true}`, bob.ID), 403},
		{"quest_progression", fmt.Sprintf(`{"character_id":%q,"dry_run":true}`, bob.ID), 403},
		{"last_destination", fmt.Sprintf(`{"character_id":%q,"dry_run":true}`, bob.ID), 403},
		{"character_unlock_flags", fmt.Sprintf(`{"character_id":%q,"dry_run":true}`, bob.ID), 403},
	} {
		w := call(s, "POST", "/Sandbox/"+request.route, "alice", request.body)
		var errEnv apiError
		if w.Code != request.status || json.Unmarshal(w.Body.Bytes(), &errEnv) != nil || errEnv.ErrorCode == 0 {
			t.Fatalf("%s: %d %s", request.route, w.Code, w.Body.String())
		}
	}
	after, err := s.Store.ListItems(ctx)
	if err != nil || !reflect.DeepEqual(before, after) {
		t.Fatalf("rejected requests changed inventory: %v", err)
	}
	var events int
	if err := s.Store.DB().QueryRowContext(ctx, `SELECT count(*) FROM debug_events`).Scan(&events); err != nil || events != 0 {
		t.Fatalf("rejected requests reached event persistence: %d %v", events, err)
	}
}

func TestSandboxDispatchKeepsURLAndConsumesCanonicalTypedPayload(t *testing.T) {
	s, alice, bob := apiSetup(t)
	// The earlier duplicate retains a foreign character, but the final consumed
	// field selects Alice. Unused metadata is not an authorization instruction.
	body := fmt.Sprintf(`{"type":"grant_item","payload":{"character_id":%q,"CHARACTER_ID":%q,"raw_bap_kind":36366,"public_hash":481674904,"bucket":"primary","container":"backpack","metadata":{"character_id":%q}}}`, bob.ID, alice.ID, bob.ID)
	r := httptest.NewRequest("POST", "/Sandbox/events?membershipId=", strings.NewReader(body))
	r.Header.Set("Authorization", "Bearer alice")
	before := *r.URL
	w := httptest.NewRecorder()
	s.ServeHTTP(w, r)
	if w.Code != 202 {
		t.Fatalf("owned canonical request: %d %s", w.Code, w.Body.String())
	}
	if *r.URL != before {
		t.Fatal("operation dispatch changed request URL")
	}
	var payload string
	if err := s.Store.DB().QueryRowContext(context.Background(), `SELECT payload_json FROM debug_events`).Scan(&payload); err != nil {
		t.Fatal(err)
	}
	var decoded map[string]any
	if err := json.Unmarshal([]byte(payload), &decoded); err != nil {
		t.Fatalf("decode persisted payload_json: %v", err)
	}
	if decoded["character_id"] != alice.ID {
		t.Fatalf("persisted character_id = %#v, want %q", decoded["character_id"], alice.ID)
	}
	if _, hasMeta := decoded["metadata"]; hasMeta {
		t.Fatalf("persisted payload retained unused metadata: %+v", decoded)
	}
	if _, hasUpper := decoded["CHARACTER_ID"]; hasUpper {
		t.Fatalf("persisted payload retained raw duplicate key: %+v", decoded)
	}
	for k, v := range decoded {
		if str, ok := v.(string); ok && str == bob.ID {
			t.Fatalf("persisted payload retained foreign character ID under %q: %+v", k, decoded)
		}
	}
}
