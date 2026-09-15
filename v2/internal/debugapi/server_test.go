package debugapi

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/bap"
	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func TestDebugAPIUnlockFlagsListsInvestmentDefinitions(t *testing.T) {
	server := &Server{}
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/debug/unlock_flags?source_slot=879", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d body = %s", rec.Code, rec.Body.String())
	}
	var got struct {
		Scope          string                     `json:"scope"`
		Count          int                        `json:"count"`
		TotalCount     int                        `json:"total_count"`
		NamedCount     int                        `json:"named_count"`
		Source         map[string]any             `json:"source"`
		ValueSemantics map[string]any             `json:"value_semantics"`
		Flags          []unlockFlagDefinitionView `json:"flags"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.Scope != "selected_character" || got.Count != 1 || got.TotalCount != investment.UnlockFlagCount ||
		got.NamedCount != investment.NamedDefinitionCount() {
		t.Fatalf("unlock-flag summary = %+v", got)
	}
	if got.Source["package"] != investment.UnlockFlagPackageName || got.Source["package_has_names"] != false {
		t.Fatalf("unlock-flag source = %#v", got.Source)
	}
	if got.ValueSemantics["minimum"] != float64(0) || got.ValueSemantics["maximum"] != float64(7) || got.ValueSemantics["boolean_coercion"] != false {
		t.Fatalf("unlock-flag value semantics = %#v", got.ValueSemantics)
	}
	flag := got.Flags[0]
	if flag.SourceSlot != 879 || flag.PublicHash != 0x7fce2e45 || flag.PublicHashHex != "0x7fce2e45" ||
		flag.RuntimeID != 0x0ecf || flag.RuntimeIDHex != "0x0ecf" || flag.Annotation == "" ||
		flag.Name == nil || !strings.Contains(*flag.Name, "The Dreadnaught") ||
		flag.UsageCount != len(flag.Usages) || flag.UsageCount == 0 {
		t.Fatalf("unlock flag = %+v", flag)
	}
}

func TestDebugAPIUnlockFlagsFiltersDerivedConsumers(t *testing.T) {
	server := &Server{}
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/debug/unlock_flags?used_only=true&q=regicide", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d body = %s", rec.Code, rec.Body.String())
	}
	var got struct {
		Count int                        `json:"count"`
		Flags []unlockFlagDefinitionView `json:"flags"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.Count != 3 || len(got.Flags) != 3 || got.Flags[0].SourceSlot != 469 ||
		got.Flags[1].SourceSlot != 470 || got.Flags[2].SourceSlot != 935 {
		t.Fatalf("Regicide unlock flags = %+v", got)
	}
}

func TestDebugAPICharacterUnlockFlagsSetGetAndClear(t *testing.T) {
	ctx := context.Background()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "server.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	server := &Server{Store: store}

	setBody := bytes.NewBufferString(`{
		"source_slot":70,
		"public_hash":"0xc08af40b",
		"runtime_id":"0x00b9",
		"value":5
	}`)
	setRec := httptest.NewRecorder()
	server.ServeHTTP(setRec, httptest.NewRequest(http.MethodPost, "/debug/character_unlock_flags", setBody))
	if setRec.Code != http.StatusAccepted {
		t.Fatalf("set status = %d body = %s", setRec.Code, setRec.Body.String())
	}
	character, err := store.Character(ctx, "titan-light8")
	if err != nil {
		t.Fatal(err)
	}
	overrides, err := investment.CharacterUnlockFlags(character.ProgressionJSON)
	if err != nil {
		t.Fatal(err)
	}
	if overrides[70] != 5 {
		t.Fatalf("persisted overrides = %#v", overrides)
	}

	getRec := httptest.NewRecorder()
	server.ServeHTTP(getRec, httptest.NewRequest(http.MethodGet, "/debug/character_unlock_flags?public_hash=0xc08af40b", nil))
	if getRec.Code != http.StatusOK {
		t.Fatalf("get status = %d body = %s", getRec.Code, getRec.Body.String())
	}
	var got struct {
		CharacterID           string                    `json:"character_id"`
		ExplicitOverrideCount int                       `json:"explicit_override_count"`
		ValueSemantics        map[string]any            `json:"value_semantics"`
		Flags                 []characterUnlockFlagView `json:"flags"`
	}
	if err := json.Unmarshal(getRec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.CharacterID != "titan-light8" || got.ExplicitOverrideCount != 1 || len(got.Flags) != 1 {
		t.Fatalf("character unlock flags = %+v", got)
	}
	flag := got.Flags[0]
	if flag.SourceSlot != 70 || flag.Effective != 5 || !flag.HasOverride || flag.Override == nil || *flag.Override != 5 ||
		flag.Name == nil || !strings.Contains(*flag.Name, "Meridian Bay, Mars") || flag.UsageCount == 0 {
		t.Fatalf("character unlock flag = %+v", flag)
	}
	if got.ValueSemantics["boolean_coercion"] != false {
		t.Fatalf("unlock-flag value semantics = %#v", got.ValueSemantics)
	}

	clearBody := bytes.NewBufferString(`{"action":"clear","runtime_id":"0x00b9"}`)
	clearRec := httptest.NewRecorder()
	server.ServeHTTP(clearRec, httptest.NewRequest(http.MethodPost, "/debug/character_unlock_flags", clearBody))
	if clearRec.Code != http.StatusAccepted {
		t.Fatalf("clear status = %d body = %s", clearRec.Code, clearRec.Body.String())
	}
	character, err = store.Character(ctx, "titan-light8")
	if err != nil {
		t.Fatal(err)
	}
	overrides, err = investment.CharacterUnlockFlags(character.ProgressionJSON)
	if err != nil {
		t.Fatal(err)
	}
	if len(overrides) != 0 {
		t.Fatalf("overrides after clear = %#v", overrides)
	}
}

func TestDebugAPICharacterUnlockFlagsValidatesSelectorsAndRawValues(t *testing.T) {
	ctx := context.Background()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "server.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	server := &Server{Store: store}
	tests := []string{
		`{"source_slot":70,"public_hash":"0x7fce2e45","value":7}`,
		`{"source_slot":70,"value":8}`,
		`{"source_slot":70,"enabled":true}`,
		`{"source_slot":70}`,
		`{"source_slot":1628,"value":7}`,
	}
	for _, body := range tests {
		rec := httptest.NewRecorder()
		server.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/debug/character_unlock_flags", strings.NewReader(body)))
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("body %s status = %d response = %s", body, rec.Code, rec.Body.String())
		}
	}
}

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

func TestDebugAPICutscenePlayUnsupported(t *testing.T) {
	store, err := db.Open(context.Background(), filepath.Join(t.TempDir(), "server.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	server := &Server{Store: store, Dispatcher: &fakeDispatcher{}}
	rec := httptest.NewRecorder()
	body := bytes.NewBufferString(`{"cutscene":"moon_fly_in","dry_run":true}`)
	server.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/debug/cutscene_play", body))
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d body = %s", rec.Code, rec.Body.String())
	}
	var got map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got["status"] != "unsupported" || got["supported"] != false || got["cutscene"] != "moon_fly_in" {
		t.Fatalf("cutscene response = %#v", got)
	}
	required, ok := got["required_state"].([]any)
	if !ok || len(required) == 0 {
		t.Fatalf("required_state = %#v", got["required_state"])
	}
	if len(server.Dispatcher.(*fakeDispatcher).events) != 0 {
		t.Fatalf("cutscene endpoint dispatched events = %+v", server.Dispatcher.(*fakeDispatcher).events)
	}
}

func TestDebugAPIItemReceivedDryRunDoesNotPersist(t *testing.T) {
	ctx := context.Background()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "server.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	dispatcher := &fakeDispatcher{}
	server := &Server{Store: store, Dispatcher: dispatcher}

	body := bytes.NewBufferString(`{
		"character_id":"titan-light8",
		"runtime_key_hex":"60000019d5b18807",
		"compact_item_kind":"0x954b",
		"name":"YELLOW CHROMA",
		"bucket":"materials",
		"container":"backpack",
		"quantity":1,
		"dry_run":true
	}`)
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/debug/item_received", body))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d body = %s", rec.Code, rec.Body.String())
	}
	var got map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got["status"] != "dry_run" {
		t.Fatalf("status = %#v", got["status"])
	}
	plan, ok := got["packet_plan"].(map[string]any)
	if !ok {
		t.Fatalf("packet_plan = %#v", got["packet_plan"])
	}
	if plan["packet_id"] != "0x7b" || plan["uses_runtime_capture_file"] != false || plan["embedded_fixture"] != true || plan["child_count"] != float64(2) {
		t.Fatalf("packet_plan = %#v", plan)
	}
	if plan["payload_sha256"] != "e11d5e3b0da40f33dde84387a13133661b34e6324351c5465f437c0fdf86d263" {
		t.Fatalf("payload_sha256 = %#v", plan["payload_sha256"])
	}
	mutations := got["state_mutations"].([]any)
	if len(mutations) != 2 || mutations[1].(map[string]any)["action"] != "upsert_selected_item_reference" {
		t.Fatalf("state_mutations = %#v", got["state_mutations"])
	}
	if _, err := store.ItemByRuntimeKey(ctx, "60000019d5b18807"); err == nil {
		t.Fatal("dry-run item was persisted")
	}
	if len(dispatcher.events) != 0 {
		t.Fatalf("dry-run dispatched events = %+v", dispatcher.events)
	}
}

func TestDebugAPIItemReceivedTypedSelectedReferenceDryRun(t *testing.T) {
	ctx := context.Background()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "server.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	server := &Server{Store: store, Dispatcher: &fakeDispatcher{}}

	body := bytes.NewBufferString(`{
		"character_id":"titan-light8",
		"runtime_key_hex":"60000019d5b18807",
		"compact_item_kind":"0x954b",
		"name":"YELLOW CHROMA",
		"selected_reference_mode":"typed_sparse",
		"selected_reference_count":112,
		"selected_slot":59,
		"dry_run":true
	}`)
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/debug/item_received", body))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d body = %s", rec.Code, rec.Body.String())
	}
	var got map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	plan, ok := got["packet_plan"].(map[string]any)
	if !ok {
		t.Fatalf("packet_plan = %#v", got["packet_plan"])
	}
	if plan["selected_reference_mode"] != "typed_sparse" || plan["child_count"] != float64(2) {
		t.Fatalf("packet_plan = %#v", plan)
	}
	if plan["payload_sha256"] == "e11d5e3b0da40f33dde84387a13133661b34e6324351c5465f437c0fdf86d263" {
		t.Fatalf("typed sparse payload reused embedded hash: %#v", plan["payload_sha256"])
	}
	parents := plan["parents"].([]any)
	children := parents[0].(map[string]any)["children"].([]any)
	selected := children[0].(map[string]any)
	if selected["selected_slot"] != float64(59) || selected["selected_count"] != float64(112) {
		t.Fatalf("selected child plan = %#v", selected)
	}
}

func TestDebugAPIItemReceivedPersistsAndDispatchesItemBundle(t *testing.T) {
	ctx := context.Background()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "server.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	expectedKey, err := store.NextItemRuntimeKey(ctx)
	if err != nil {
		t.Fatal(err)
	}
	dispatcher := &fakeDispatcher{}
	server := &Server{Store: store, Dispatcher: dispatcher}

	body := bytes.NewBufferString(`{
		"compact_item_kind":38219,
		"name":"YELLOW CHROMA",
		"bucket":"materials",
		"container":"backpack",
		"stack_count":2,
		"dispatch_constructed_inventory":true,
		"dispatch_generated_completion":true,
		"generated_context":1161
	}`)
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/debug/item_received", body))
	if rec.Code != http.StatusAccepted {
		t.Fatalf("status = %d body = %s", rec.Code, rec.Body.String())
	}
	var got map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got["status"] != "persisted" {
		t.Fatalf("status = %#v body = %s", got["status"], rec.Body.String())
	}
	item, err := store.ItemByRuntimeKey(ctx, expectedKey)
	if err != nil {
		t.Fatal(err)
	}
	if item.Name != "YELLOW CHROMA" || item.RawBAPKind != 0x954b || item.StackCount != 2 || item.Bucket != "materials" {
		t.Fatalf("persisted item = %+v", item)
	}
	ref, err := store.SelectedItemReference(ctx, "titan-light8", item.RuntimeKeyHex)
	if err != nil {
		t.Fatal(err)
	}
	if ref.Slot != 0 || ref.SelectedCount != 320 || ref.RawBAPKind != 0x954b || ref.Source != "sterling_0x0192_954b" {
		t.Fatalf("selected reference = %+v", ref)
	}
	responseRef, ok := got["selected_reference"].(map[string]any)
	if !ok || responseRef["runtime_key_hex"] != item.RuntimeKeyHex || responseRef["slot"] != float64(0) {
		t.Fatalf("response selected_reference = %#v", got["selected_reference"])
	}
	if got["sequence"] != "live_next_resource_sequence" {
		t.Fatalf("response sequence = %#v", got["sequence"])
	}
	plan, ok := got["packet_plan"].(map[string]any)
	if !ok {
		t.Fatalf("packet_plan = %#v", got["packet_plan"])
	}
	if plan["sequence"] != "live_next_resource_sequence" ||
		plan["payload_sha256"] != "depends_on_live_resource_sequence" ||
		plan["template_sequence"] != "0x18b" {
		t.Fatalf("live packet_plan sequence/hash = %#v", plan)
	}
	if len(dispatcher.events) != 1 || dispatcher.events[0].Type != "item_received_bundle" {
		t.Fatalf("events = %+v", dispatcher.events)
	}
	var payload map[string]any
	if err := json.Unmarshal(dispatcher.events[0].Payload, &payload); err != nil {
		t.Fatal(err)
	}
	if payload["parent_key_hex"] != "4000000007bad13f" ||
		payload["runtime_key_hex"] != expectedKey ||
		payload["raw_bap_kind"] != float64(0x954b) ||
		payload["marker"] != "sterling_0x0192_954b" ||
		payload["sequence"] != float64(0) ||
		payload["generated_completion"] != true ||
		payload["generated_context"] != float64(1161) {
		t.Fatalf("dispatch payload = %#v", payload)
	}
	var count int
	if err := store.DB().QueryRowContext(ctx, `SELECT count(*) FROM debug_events WHERE type = 'item_received_bundle' AND status = 'sent'`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("sent item received bundle event count = %d, want 1", count)
	}
}

func TestDebugAPIQuestsAddByPublicHashPersistsAndDispatches(t *testing.T) {
	ctx := context.Background()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "server.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	expectedKey, err := store.NextItemRuntimeKey(ctx)
	if err != nil {
		t.Fatal(err)
	}
	dispatcher := &fakeDispatcher{}
	server := &Server{Store: store, Dispatcher: dispatcher}

	body := bytes.NewBufferString(`{
		"action":"add",
		"public_hash":"0x311c2f0e",
		"selected_reference_count":101,
		"meta2":0
	}`)
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/debug/quests", body))
	if rec.Code != http.StatusAccepted {
		t.Fatalf("status = %d body = %s", rec.Code, rec.Body.String())
	}
	var got map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got["status"] != "persisted_dispatched" || got["action"] != "add" {
		t.Fatalf("quest add response = %#v", got)
	}
	item, err := store.ItemByRuntimeKey(ctx, expectedKey)
	if err != nil {
		t.Fatal(err)
	}
	if item.RawBAPKind != 0x98ba || item.PublicHash != 0x311c2f0e || item.Bucket != "quest" || item.Container != "inventory" {
		t.Fatalf("persisted quest item = %+v", item)
	}
	ref, err := store.SelectedItemReference(ctx, "titan-light8", item.RuntimeKeyHex)
	if err != nil {
		t.Fatal(err)
	}
	if ref.Slot != 278 || ref.SelectedCount != 320 || ref.RawBAPKind != 0x98ba || ref.Meta1 == nil || *ref.Meta1 != 100 || ref.Meta2 == nil || *ref.Meta2 != 0 {
		t.Fatalf("selected quest ref = %+v", ref)
	}
	if len(dispatcher.events) != 1 || dispatcher.events[0].Type != "quest_update_bundle" {
		t.Fatalf("events = %+v", dispatcher.events)
	}
	var payload map[string]any
	if err := json.Unmarshal(dispatcher.events[0].Payload, &payload); err != nil {
		t.Fatal(err)
	}
	if payload["runtime_key_hex"] != expectedKey ||
		payload["raw_bap_kind"] != float64(0x98ba) ||
		payload["tail_selector"] != float64(0x1b6b) ||
		payload["selected_slot"] != float64(278) ||
		payload["selected_reference_count"] != float64(101) ||
		payload["include_selected_reference"] != true {
		t.Fatalf("dispatch payload = %#v", payload)
	}
}

func TestDebugAPIQuestsNextStepReplacesWireIDPlusOne(t *testing.T) {
	ctx := context.Background()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "server.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	meta1 := 97
	meta2 := 0
	if _, err := store.GrantItem(ctx, db.GrantItemInput{
		OwnerAccountID: "local-account",
		CharacterID:    "titan-light8",
		RuntimeKeyHex:  "60000019d5aaacaf",
		PublicHash:     0x05965e79,
		RawBAPKind:     0x98b9,
		Name:           "Nothing Left but the Fall transient",
		Bucket:         "quest",
		Container:      "inventory",
		StackCount:     1,
		SelectedRef: &db.SelectedItemReferenceInput{
			CharacterID:   "titan-light8",
			RuntimeKeyHex: "60000019d5aaacaf",
			RawBAPKind:    0x98b9,
			Slot:          278,
			SelectedCount: 99,
			Meta1:         &meta1,
			Meta2:         &meta2,
			Source:        "test",
		},
	}); err != nil {
		t.Fatal(err)
	}
	dispatcher := &fakeDispatcher{}
	server := &Server{Store: store, Dispatcher: dispatcher}

	body := bytes.NewBufferString(`{
		"action":"next_step",
		"runtime_key_hex":"60000019d5aaacaf",
		"new_runtime_key_hex":"60000019d5b19243",
		"selected_reference_count":101
	}`)
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/debug/quests", body))
	if rec.Code != http.StatusAccepted {
		t.Fatalf("status = %d body = %s", rec.Code, rec.Body.String())
	}
	if _, err := store.ItemByRuntimeKey(ctx, "60000019d5aaacaf"); err == nil {
		t.Fatal("old quest row still persisted")
	}
	item, err := store.ItemByRuntimeKey(ctx, "60000019d5b19243")
	if err != nil {
		t.Fatal(err)
	}
	if item.RawBAPKind != 0x98ba || item.PublicHash != 0x311c2f0e {
		t.Fatalf("next-step item = %+v", item)
	}
	ref, err := store.SelectedItemReference(ctx, "titan-light8", "60000019d5b19243")
	if err != nil {
		t.Fatal(err)
	}
	if ref.Slot != 278 || ref.SelectedCount != 320 || ref.Meta1 == nil || *ref.Meta1 != 100 || ref.Meta2 == nil || *ref.Meta2 != 0 {
		t.Fatalf("next-step selected ref = %+v", ref)
	}
	if len(dispatcher.events) != 1 || dispatcher.events[0].Type != "quest_update_bundle" {
		t.Fatalf("events = %+v", dispatcher.events)
	}
	var payload map[string]any
	if err := json.Unmarshal(dispatcher.events[0].Payload, &payload); err != nil {
		t.Fatal(err)
	}
	if payload["old_runtime_key_hex"] != "60000019d5aaacaf" ||
		payload["runtime_key_hex"] != "60000019d5b19243" ||
		payload["raw_bap_kind"] != float64(0x98ba) {
		t.Fatalf("dispatch payload = %#v", payload)
	}
}

func TestDebugAPIQuestsDeleteRemovesPersistedQuest(t *testing.T) {
	ctx := context.Background()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "server.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	meta0 := 1
	meta1 := 92
	if _, err := store.GrantItem(ctx, db.GrantItemInput{
		OwnerAccountID: "local-account",
		CharacterID:    "titan-light8",
		RuntimeKeyHex:  "60000019d5b18973",
		PublicHash:     0x62c1fca6,
		RawBAPKind:     0x972c,
		Name:           "Bounty Hunter / Complete a Bounty",
		Bucket:         "quest",
		Container:      "inventory",
		StackCount:     1,
		SelectedRef: &db.SelectedItemReferenceInput{
			CharacterID:   "titan-light8",
			RuntimeKeyHex: "60000019d5b18973",
			RawBAPKind:    0x972c,
			Slot:          282,
			SelectedCount: 93,
			Meta0:         &meta0,
			Meta1:         &meta1,
			Source:        "test",
		},
	}); err != nil {
		t.Fatal(err)
	}
	server := &Server{Store: store, Dispatcher: &fakeDispatcher{}}

	body := bytes.NewBufferString(`{"action":"delete","selected_slot":282,"dispatch":false}`)
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/debug/quests", body))
	if rec.Code != http.StatusAccepted {
		t.Fatalf("status = %d body = %s", rec.Code, rec.Body.String())
	}
	var got map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got["status"] != "persisted" || got["old_runtime_removed"] != true {
		t.Fatalf("delete response = %#v", got)
	}
	if _, err := store.ItemByRuntimeKey(ctx, "60000019d5b18973"); err == nil {
		t.Fatal("deleted quest item still exists")
	}
	if _, err := store.SelectedItemReference(ctx, "titan-light8", "60000019d5b18973"); err == nil {
		t.Fatal("deleted quest selected ref still exists")
	}
	plan := got["packet_plan"].(map[string]any)
	if plan["child_count"] != float64(1) {
		t.Fatalf("delete packet plan = %#v", plan)
	}
}

func TestDebugAPILastDestinationDryRunDoesNotPersist(t *testing.T) {
	ctx := context.Background()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "server.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	server := &Server{Store: store, Dispatcher: &fakeDispatcher{}}

	body := bytes.NewBufferString(`{"character_id":"titan-light8","destination":"moon","dry_run":true}`)
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/debug/last_destination", body))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d body = %s", rec.Code, rec.Body.String())
	}
	var got map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got["status"] != "dry_run" || got["destination"] != "moon" || got["live_orbit_background_proven"] != true {
		t.Fatalf("last_destination response = %#v", got)
	}
	projection := got["projection"].(map[string]any)
	if projection["fixture"] != bap.ResourceFixtureMoonUnlockedInventory || projection["live_verified"] != true {
		t.Fatalf("projection = %#v", projection)
	}
	character, err := store.Character(ctx, "titan-light8")
	if err != nil {
		t.Fatal(err)
	}
	var progression map[string]any
	if err := json.Unmarshal([]byte(character.ProgressionJSON), &progression); err != nil {
		t.Fatal(err)
	}
	if _, ok := progression["last_destination"]; ok {
		t.Fatalf("dry-run progression mutated: %s", character.ProgressionJSON)
	}
}

func TestDebugAPILastDestinationPersistsProgressionPatch(t *testing.T) {
	ctx := context.Background()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "server.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	server := &Server{Store: store, Dispatcher: &fakeDispatcher{}}

	body := bytes.NewBufferString(`{"destination":"the moon"}`)
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/debug/last_destination", body))
	if rec.Code != http.StatusAccepted {
		t.Fatalf("status = %d body = %s", rec.Code, rec.Body.String())
	}
	var got map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got["status"] != "persisted_projected_live_verified" || got["destination"] != "moon" {
		t.Fatalf("last_destination response = %#v", got)
	}
	character, err := store.Character(ctx, "titan-light8")
	if err != nil {
		t.Fatal(err)
	}
	var progression map[string]any
	if err := json.Unmarshal([]byte(character.ProgressionJSON), &progression); err != nil {
		t.Fatal(err)
	}
	if progression["last_destination"] != "moon" || progression["orbit_background"] != "moon" || progression["last_destination_debug_set"] != true {
		t.Fatalf("progression = %#v json=%s", progression, character.ProgressionJSON)
	}
}

func TestDebugAPILastDestinationPersistsProjectionMode(t *testing.T) {
	ctx := context.Background()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "server.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	server := &Server{Store: store, Dispatcher: &fakeDispatcher{}}

	body := bytes.NewBufferString(`{"destination":"moon","projection_mode":"moon_p0_p2_p4"}`)
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/debug/last_destination", body))
	if rec.Code != http.StatusAccepted {
		t.Fatalf("status = %d body = %s", rec.Code, rec.Body.String())
	}
	var got map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got["projection_mode"] != bap.DestinationProjectionModeMoonP0P2P4 {
		t.Fatalf("projection_mode = %#v", got["projection_mode"])
	}
	projection := got["projection"].(map[string]any)
	if projection["mode"] != bap.DestinationProjectionModeMoonP0P2P4 {
		t.Fatalf("projection = %#v", projection)
	}
	character, err := store.Character(ctx, "titan-light8")
	if err != nil {
		t.Fatal(err)
	}
	var progression map[string]any
	if err := json.Unmarshal([]byte(character.ProgressionJSON), &progression); err != nil {
		t.Fatal(err)
	}
	if progression["destination_projection_mode"] != bap.DestinationProjectionModeMoonP0P2P4 {
		t.Fatalf("progression = %#v json=%s", progression, character.ProgressionJSON)
	}
}

func TestDebugAPILastDestinationPersistsReefProjectionMode(t *testing.T) {
	ctx := context.Background()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "server.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	server := &Server{Store: store, Dispatcher: &fakeDispatcher{}}

	body := bytes.NewBufferString(`{"destination":"reef","projection_mode":"reef_quest_98e6"}`)
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/debug/last_destination", body))
	if rec.Code != http.StatusAccepted {
		t.Fatalf("status = %d body = %s", rec.Code, rec.Body.String())
	}
	var got map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got["projection_mode"] != bap.DestinationProjectionModeReefQuest98E6 {
		t.Fatalf("projection_mode = %#v", got["projection_mode"])
	}
	projection := got["projection"].(map[string]any)
	if projection["mode"] != bap.DestinationProjectionModeReefQuest98E6 ||
		projection["fixture"] != bap.ResourceFixtureReefUnlockedInventory {
		t.Fatalf("projection = %#v", projection)
	}
	character, err := store.Character(ctx, "titan-light8")
	if err != nil {
		t.Fatal(err)
	}
	var progression map[string]any
	if err := json.Unmarshal([]byte(character.ProgressionJSON), &progression); err != nil {
		t.Fatal(err)
	}
	if progression["last_destination"] != "reef" ||
		progression["destination_projection_mode"] != bap.DestinationProjectionModeReefQuest98E6 {
		t.Fatalf("progression = %#v json=%s", progression, character.ProgressionJSON)
	}
}

func TestDebugAPILastDestination98C1ReportsUnlockVerified(t *testing.T) {
	ctx := context.Background()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "server.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	server := &Server{Store: store, Dispatcher: &fakeDispatcher{}}

	body := bytes.NewBufferString(`{"destination":"moon","projection_mode":"moon_selected_98c1","dry_run":true}`)
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/debug/last_destination", body))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d body = %s", rec.Code, rec.Body.String())
	}
	var got map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got["live_orbit_background_proven"] != false || got["live_destination_unlock_proven"] != true {
		t.Fatalf("last_destination response = %#v", got)
	}
	projection := got["projection"].(map[string]any)
	if projection["mode"] != bap.DestinationProjectionModeMoonSelected98C1 ||
		projection["live_verified"] != true ||
		projection["live_orbit_background"] != false ||
		projection["live_destination_unlock"] != true {
		t.Fatalf("projection = %#v", projection)
	}
}

func TestLastDestinationReefProjectionVerification(t *testing.T) {
	tests := []struct {
		mode         string
		payloadLen   int
		liveVerified bool
		unlocked     bool
	}{
		{bap.DestinationProjectionModeReefInventory, 30407, true, true},
		{bap.DestinationProjectionModeReefPreUnlock, 31868, true, true},
		{bap.DestinationProjectionModeReefQuest98E6, 23905, true, false},
		{bap.DestinationProjectionModeReefQuestBlock, 24760, true, false},
		{bap.DestinationProjectionModeReefWithoutLateQuest, 30407, true, true},
		{bap.DestinationProjectionModeReefTowerSelectedEntry57, 23905, true, true},
		{bap.DestinationProjectionModeReefRevertSelectedEntry57, 30407, true, false},
		{bap.DestinationProjectionModeReefTowerAddRefsSelectedEntry59, 30407, false, false},
		{bap.DestinationProjectionModeReefTowerSelectedAllEntries7, 23905, true, true},
		{bap.DestinationProjectionModeReefTowerSelectedAll2048Entries7, 23905, true, false},
		{bap.DestinationProjectionModeReefTowerSelectedDreadnaughtEntry879, 23905, true, false},
		{bap.DestinationProjectionModeReefTowerSelectedTakenKingCampaign7, 23905, true, false},
	}
	for _, test := range tests {
		t.Run(test.mode, func(t *testing.T) {
			if got := lastDestinationUnlockVerified("reef", test.mode); got != test.unlocked {
				t.Fatalf("lastDestinationUnlockVerified(reef, %q) = %t, want %t", test.mode, got, test.unlocked)
			}
			projection := lastDestinationProjection("reef", test.mode)
			if projection["payload_len"] != test.payloadLen ||
				projection["live_verified"] != test.liveVerified ||
				projection["live_destination_unlock"] != test.unlocked {
				t.Fatalf("projection = %#v", projection)
			}
		})
	}
}

func TestDebugAPIQuestProgressionDryRunDoesNotPersist(t *testing.T) {
	ctx := context.Background()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "server.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	server := &Server{Store: store, Dispatcher: &fakeDispatcher{}}

	body := bytes.NewBufferString(`{"marker":"initial_975b_to_98b4","dry_run":true}`)
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/debug/quest_progression", body))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d body = %s", rec.Code, rec.Body.String())
	}
	var got map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got["status"] != "dry_run" || got["marker"] != "initial_975b_to_98b4" || got["sequence"] != float64(0x107) {
		t.Fatalf("quest_progression response = %#v", got)
	}
	plan, ok := got["packet_plan"].(map[string]any)
	if !ok || plan["packet_id"] != "0x7b" || plan["embedded_fixture"] != true || plan["supported_for_dispatch"] != true {
		t.Fatalf("packet_plan = %#v", got["packet_plan"])
	}
	companions, ok := plan["companion_packets"].([]any)
	if !ok || len(companions) != 1 {
		t.Fatalf("companion_packets = %#v", plan["companion_packets"])
	}
	companion, ok := companions[0].(map[string]any)
	if !ok || companion["parent_type"] != "p0" || companion["sequence"] != "0x3" || companion["payload_len"] != float64(87) {
		t.Fatalf("quest companion packet = %#v", companions[0])
	}
	character, err := store.Character(ctx, "titan-light8")
	if err != nil {
		t.Fatal(err)
	}
	var progression map[string]any
	if err := json.Unmarshal([]byte(character.ProgressionJSON), &progression); err != nil {
		t.Fatal(err)
	}
	if _, ok := progression["quest_progression_debug"]; ok {
		t.Fatalf("dry-run progression mutated: %s", character.ProgressionJSON)
	}
}

func TestDebugAPIQuestProgressionDryRunCanPlanP4OnlyLiveSequence(t *testing.T) {
	ctx := context.Background()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "server.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	server := &Server{Store: store, Dispatcher: &fakeDispatcher{}}

	body := bytes.NewBufferString(`{"marker":"initial_975b_to_98b4","skip_companion_state":true,"dry_run":true}`)
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/debug/quest_progression", body))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d body = %s", rec.Code, rec.Body.String())
	}
	var got map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	plan, ok := got["packet_plan"].(map[string]any)
	if !ok {
		t.Fatalf("packet_plan = %#v", got["packet_plan"])
	}
	if plan["companion_state_included"] != false {
		t.Fatalf("companion_state_included = %#v", plan["companion_state_included"])
	}
	companions, ok := plan["companion_packets"].([]any)
	if !ok || len(companions) != 0 {
		t.Fatalf("companion_packets = %#v", plan["companion_packets"])
	}
	dispatch := got["dispatch"].(map[string]any)
	if dispatch["sequence"] != "live_next_resource_sequence" {
		t.Fatalf("dispatch response = %#v", dispatch)
	}
}

func TestDebugAPIQuestProgressionPersistsMarker(t *testing.T) {
	ctx := context.Background()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "server.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	server := &Server{Store: store, Dispatcher: &fakeDispatcher{}}

	body := bytes.NewBufferString(`{
		"quest":"A Titan Rises",
		"step":"975b to 98b4",
		"dispatch_generated_completion":true,
		"generated_context":85
	}`)
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/debug/quest_progression", body))
	if rec.Code != http.StatusAccepted {
		t.Fatalf("status = %d body = %s", rec.Code, rec.Body.String())
	}
	var got map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got["status"] != "persisted_dispatched" || got["marker"] != "initial_975b_to_98b4" {
		t.Fatalf("quest_progression response = %#v", got)
	}
	character, err := store.Character(ctx, "titan-light8")
	if err != nil {
		t.Fatal(err)
	}
	var progression map[string]any
	if err := json.Unmarshal([]byte(character.ProgressionJSON), &progression); err != nil {
		t.Fatal(err)
	}
	debugState, ok := progression["quest_progression_debug"].(map[string]any)
	if !ok {
		t.Fatalf("quest_progression_debug missing: %#v", progression)
	}
	if debugState["marker"] != "initial_975b_to_98b4" || debugState["to_kind"] != "0x98b4" || debugState["selected_slot"] != float64(278) {
		t.Fatalf("quest_progression_debug = %#v", debugState)
	}
	if len(server.Dispatcher.(*fakeDispatcher).events) != 1 || server.Dispatcher.(*fakeDispatcher).events[0].Type != "quest_progression_bundle" {
		t.Fatalf("events = %+v", server.Dispatcher.(*fakeDispatcher).events)
	}
	var payload map[string]any
	if err := json.Unmarshal(server.Dispatcher.(*fakeDispatcher).events[0].Payload, &payload); err != nil {
		t.Fatal(err)
	}
	if payload["marker"] != "initial_975b_to_98b4" ||
		payload["sequence"] != float64(0) ||
		payload["skip_companion_state"] != false ||
		payload["generated_completion"] != true ||
		payload["generated_context"] != float64(85) {
		t.Fatalf("dispatch payload = %#v", payload)
	}
	dispatch := got["dispatch"].(map[string]any)
	if dispatch["generated_completion"] != true || dispatch["generated_context"] != float64(85) {
		t.Fatalf("dispatch response = %#v", dispatch)
	}
}

func TestDebugAPIQuestProgressionPersistsP4OnlyLiveSequencePayload(t *testing.T) {
	ctx := context.Background()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "server.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	server := &Server{Store: store, Dispatcher: &fakeDispatcher{}}

	body := bytes.NewBufferString(`{"marker":"initial_975b_to_98b4","skip_companion_state":true}`)
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/debug/quest_progression", body))
	if rec.Code != http.StatusAccepted {
		t.Fatalf("status = %d body = %s", rec.Code, rec.Body.String())
	}
	if len(server.Dispatcher.(*fakeDispatcher).events) != 1 {
		t.Fatalf("events = %+v", server.Dispatcher.(*fakeDispatcher).events)
	}
	var payload map[string]any
	if err := json.Unmarshal(server.Dispatcher.(*fakeDispatcher).events[0].Payload, &payload); err != nil {
		t.Fatal(err)
	}
	if payload["marker"] != "initial_975b_to_98b4" ||
		payload["sequence"] != float64(0) ||
		payload["skip_companion_state"] != true ||
		payload["generated_completion"] != false {
		t.Fatalf("dispatch payload = %#v", payload)
	}
	var got map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	dispatch := got["dispatch"].(map[string]any)
	if dispatch["sequence"] != "live_next_resource_sequence" {
		t.Fatalf("dispatch response = %#v", dispatch)
	}
	companion := dispatch["companion_state"].(map[string]any)
	if companion["included"] != false {
		t.Fatalf("companion_state = %#v", companion)
	}
}

func TestDebugAPIRahoolDecryptDryRunDoesNotPersist(t *testing.T) {
	ctx := context.Background()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "server.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	dispatcher := &fakeDispatcher{}
	server := &Server{Store: store, Dispatcher: dispatcher}

	body := bytes.NewBufferString(`{"dry_run":true}`)
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/debug/rahool_decrypt", body))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d body = %s", rec.Code, rec.Body.String())
	}
	var got map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got["status"] != "dry_run" || got["marker"] != "rahool_0x0385_engram_to_8149" || got["sequence"] != float64(0x15f) {
		t.Fatalf("rahool_decrypt response = %#v", got)
	}
	plan, ok := got["packet_plan"].(map[string]any)
	if !ok || plan["packet_id"] != "0x7b" || plan["embedded_fixture"] != true || plan["supported_for_dispatch"] != true {
		t.Fatalf("packet_plan = %#v", got["packet_plan"])
	}
	if _, err := store.ItemByRuntimeKey(ctx, "60000019d5b179f9"); err == nil {
		t.Fatal("dry-run decoded item was persisted")
	}
	if len(dispatcher.events) != 0 {
		t.Fatalf("dry-run dispatched events = %+v", dispatcher.events)
	}
}

func TestDebugAPIRahoolDecryptPersistsStateAndDispatches(t *testing.T) {
	ctx := context.Background()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "server.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if _, err := store.GrantItem(ctx, db.GrantItemInput{
		OwnerAccountID: "local-account",
		CharacterID:    "titan-light8",
		RuntimeKeyHex:  "60000019d5b19ad0",
		RawBAPKind:     0x8001,
		Name:           "Encrypted Engram",
		Bucket:         "engram",
		Container:      "backpack",
		StackCount:     1,
	}); err != nil {
		t.Fatal(err)
	}
	dispatcher := &fakeDispatcher{}
	server := &Server{Store: store, Dispatcher: dispatcher}

	body := bytes.NewBufferString(`{"sequence":"0x222"}`)
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/debug/rahool_decrypt", body))
	if rec.Code != http.StatusAccepted {
		t.Fatalf("status = %d body = %s", rec.Code, rec.Body.String())
	}
	var got map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got["status"] != "persisted_dispatched" || got["engram_removed"] != true || got["sequence"] != float64(0x222) {
		t.Fatalf("rahool_decrypt response = %#v", got)
	}
	if _, err := store.ItemByRuntimeKey(ctx, "60000019d5b19ad0"); err == nil {
		t.Fatal("engram item still exists")
	}
	decoded, err := store.ItemByRuntimeKey(ctx, "60000019d5b179f9")
	if err != nil {
		t.Fatal(err)
	}
	if decoded.RawBAPKind != 0x8149 || decoded.Container != "backpack" {
		t.Fatalf("decoded item = %+v", decoded)
	}
	character, err := store.Character(ctx, "titan-light8")
	if err != nil {
		t.Fatal(err)
	}
	var progression map[string]any
	if err := json.Unmarshal([]byte(character.ProgressionJSON), &progression); err != nil {
		t.Fatal(err)
	}
	debugState, ok := progression["rahool_decryption_debug"].(map[string]any)
	if !ok {
		t.Fatalf("rahool_decryption_debug missing: %#v", progression)
	}
	if debugState["generated_token"] != "0x0385" || debugState["decoded_raw_bap_kind"] != "0x8149" || debugState["p4_sequence"] != "0x222" {
		t.Fatalf("rahool_decryption_debug = %#v", debugState)
	}
	if len(dispatcher.events) != 1 || dispatcher.events[0].Type != "rahool_decryption_bundle" {
		t.Fatalf("events = %+v", dispatcher.events)
	}
	var payload map[string]any
	if err := json.Unmarshal(dispatcher.events[0].Payload, &payload); err != nil {
		t.Fatal(err)
	}
	if payload["marker"] != "rahool_0x0385_engram_to_8149" || payload["sequence"] != float64(0x222) {
		t.Fatalf("dispatch payload = %#v", payload)
	}
}
