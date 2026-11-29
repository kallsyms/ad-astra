package debugapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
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
	server := &Server{AccountAccess: &AccountAccess{}}
	rec := httptest.NewRecorder()
	serveSandbox(server, rec, httptest.NewRequest(http.MethodGet, "/Sandbox/unlock_flags?source_slot=879", nil))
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
	server := &Server{AccountAccess: &AccountAccess{}}
	rec := httptest.NewRecorder()
	serveSandbox(server, rec, httptest.NewRequest(http.MethodGet, "/Sandbox/unlock_flags?used_only=true&q=regicide", nil))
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
	server := sandboxServer(t, store, nil)

	setBody := bytes.NewBufferString(`{
		"source_slot":70,
		"public_hash":"0xc08af40b",
		"runtime_id":"0x00b9",
		"value":5
	}`)
	setRec := httptest.NewRecorder()
	serveSandbox(server, setRec, httptest.NewRequest(http.MethodPost, "/Sandbox/character_unlock_flags", setBody))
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
	serveSandbox(server, getRec, httptest.NewRequest(http.MethodGet, "/Sandbox/character_unlock_flags?public_hash=0xc08af40b", nil))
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
	serveSandbox(server, clearRec, httptest.NewRequest(http.MethodPost, "/Sandbox/character_unlock_flags", clearBody))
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
	server := sandboxServer(t, store, nil)
	tests := []string{
		`{"source_slot":70,"public_hash":"0x7fce2e45","value":7}`,
		`{"source_slot":70,"value":8}`,
		`{"source_slot":70,"enabled":true}`,
		`{"source_slot":70}`,
		`{"source_slot":1628,"value":7}`,
	}
	for _, body := range tests {
		rec := httptest.NewRecorder()
		serveSandbox(server, rec, httptest.NewRequest(http.MethodPost, "/Sandbox/character_unlock_flags", strings.NewReader(body)))
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("body %s status = %d response = %s", body, rec.Code, rec.Body.String())
		}
	}
}

type fakeDispatcher struct {
	events []bap.DebugEvent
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
	expectedKey, err := store.NextItemRuntimeKey(ctx)
	if err != nil {
		t.Fatal(err)
	}
	dispatcher := &fakeDispatcher{}
	server := sandboxServer(t, store, dispatcher)

	body := []byte(`{
		"type":"grant_item",
		"payload":{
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
	req := httptest.NewRequest(http.MethodPost, "/Sandbox/events", bytes.NewReader(body))
	serveSandbox(server, rec, req)
	if rec.Code != http.StatusAccepted {
		t.Fatalf("status = %d body = %s", rec.Code, rec.Body.String())
	}
	if len(dispatcher.events) != 1 || dispatcher.events[0].Type != "grant_item" {
		t.Fatalf("events = %+v", dispatcher.events)
	}
	item, err := store.ItemByRuntimeKey(ctx, expectedKey)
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

func TestDebugAPIItemReceivedDryRunDoesNotPersist(t *testing.T) {
	ctx := context.Background()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "server.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	dispatcher := &fakeDispatcher{}
	server := sandboxServer(t, store, dispatcher)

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
	serveSandbox(server, rec, httptest.NewRequest(http.MethodPost, "/Sandbox/item_received", body))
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
	if plan["packet_id"] != "0x7b" || plan["uses_runtime_capture_file"] != false || plan["embedded_fixture"] != false {
		t.Fatalf("packet_plan = %#v", plan)
	}
	if plan["payload_sha256"] != nil {
		t.Fatalf("payload_sha256 = %#v", plan["payload_sha256"])
	}
	mutations := got["state_mutations"].([]any)
	if len(mutations) != 1 || mutations[0].(map[string]any)["action"] != "grant_item" {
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
	server := sandboxServer(t, store, &fakeDispatcher{})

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
	serveSandbox(server, rec, httptest.NewRequest(http.MethodPost, "/Sandbox/item_received", body))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("retired mode accepted: %d %s", rec.Code, rec.Body.String())
	}
	if _, err := store.ItemByRuntimeKey(ctx, "60000019d5b18807"); err == nil {
		t.Fatal("retired mode mutated inventory")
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
	server := sandboxServer(t, store, dispatcher)

	body := bytes.NewBufferString(`{
		"compact_item_kind":38219,
		"name":"YELLOW CHROMA",
		"bucket":"materials",
		"container":"backpack",
		"stack_count":2,
		"dispatch_constructed_inventory":true
	}`)
	rec := httptest.NewRecorder()
	serveSandbox(server, rec, httptest.NewRequest(http.MethodPost, "/Sandbox/item_received", body))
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
	if ref.Slot != 0 || ref.ItemOrder == nil || ref.NextItemOrder <= *ref.ItemOrder || ref.RawBAPKind != 0x954b || ref.Source != "stored-inventory" {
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
		plan["payload_sha256"] != nil {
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
		payload["sequence"] != float64(0) {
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
	nextOrder, err := store.NextItemOrder(ctx, "titan-light8")
	if err != nil {
		t.Fatal(err)
	}
	wantOrder := max(nextOrder, 101)
	dispatcher := &fakeDispatcher{}
	server := sandboxServer(t, store, dispatcher)

	body := bytes.NewBufferString(`{
		"action":"add",
		"public_hash":"0x311c2f0e",
		"selected_reference_count":101,
		"meta2":0
	}`)
	rec := httptest.NewRecorder()
	serveSandbox(server, rec, httptest.NewRequest(http.MethodPost, "/Sandbox/quests", body))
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
	if ref.Slot != 278 || ref.ItemOrder == nil || ref.NextItemOrder != wantOrder+1 || ref.RawBAPKind != 0x98ba || *ref.ItemOrder != wantOrder || ref.Meta2 == nil || *ref.Meta2 != 0 {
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

func TestDebugAPIQuestsNextStepUsesDeclaredSuccessor(t *testing.T) {
	ctx := context.Background()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "server.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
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
	}); err != nil {
		t.Fatal(err)
	}
	priorRef, err := store.SelectedItemReference(ctx, "titan-light8", "60000019d5aaacaf")
	if err != nil {
		t.Fatal(err)
	}
	nextOrder, err := store.NextItemOrder(ctx, "titan-light8")
	if err != nil {
		t.Fatal(err)
	}
	wantOrder := max(nextOrder, 101)
	expectedKey, err := store.NextItemRuntimeKey(ctx)
	if err != nil {
		t.Fatal(err)
	}
	dispatcher := &fakeDispatcher{}
	server := sandboxServer(t, store, dispatcher)

	body := bytes.NewBufferString(`{
		"action":"next_step",
		"runtime_key_hex":"60000019d5aaacaf",
		"selected_reference_count":101
	}`)
	rec := httptest.NewRecorder()
	serveSandbox(server, rec, httptest.NewRequest(http.MethodPost, "/Sandbox/quests", body))
	if rec.Code != http.StatusAccepted {
		t.Fatalf("status = %d body = %s", rec.Code, rec.Body.String())
	}
	if _, err := store.ItemByRuntimeKey(ctx, "60000019d5aaacaf"); err == nil {
		t.Fatal("old quest row still persisted")
	}
	item, err := store.ItemByRuntimeKey(ctx, expectedKey)
	if err != nil {
		t.Fatal(err)
	}
	if item.RawBAPKind != 0x98ba || item.PublicHash != 0x311c2f0e {
		t.Fatalf("next-step item = %+v", item)
	}
	ref, err := store.SelectedItemReference(ctx, "titan-light8", expectedKey)
	if err != nil {
		t.Fatal(err)
	}
	if ref.Slot != priorRef.Slot || ref.ItemOrder == nil || ref.NextItemOrder != wantOrder+1 || *ref.ItemOrder != wantOrder || ref.Meta2 == nil || *ref.Meta2 != 0 {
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
		payload["runtime_key_hex"] != expectedKey ||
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
	itemOrder := 92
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
			NextItemOrder: 93,
			Meta0:         &meta0,
			ItemOrder:     &itemOrder,
			Source:        "test",
		},
	}); err != nil {
		t.Fatal(err)
	}
	server := sandboxServer(t, store, &fakeDispatcher{})

	body := bytes.NewBufferString(`{"action":"delete","selected_slot":282,"dispatch":false}`)
	rec := httptest.NewRecorder()
	serveSandbox(server, rec, httptest.NewRequest(http.MethodPost, "/Sandbox/quests", body))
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
	if plan["removed_runtime_key_hex"] != "60000019d5b18973" {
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
	server := sandboxServer(t, store, &fakeDispatcher{})

	body := bytes.NewBufferString(`{"character_id":"titan-light8","destination":"moon","dry_run":true}`)
	rec := httptest.NewRecorder()
	serveSandbox(server, rec, httptest.NewRequest(http.MethodPost, "/Sandbox/last_destination", body))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d body = %s", rec.Code, rec.Body.String())
	}
	var got map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got["status"] != "dry_run" || got["destination"] != "moon" || got["live_orbit_background_proven"] != false {
		t.Fatalf("last_destination response = %#v", got)
	}
	projection := got["projection"].(map[string]any)
	if projection["source"] != "current account and character database state" || projection["live_verified"] != false {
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
	server := sandboxServer(t, store, &fakeDispatcher{})

	body := bytes.NewBufferString(`{"destination":"the moon"}`)
	rec := httptest.NewRecorder()
	serveSandbox(server, rec, httptest.NewRequest(http.MethodPost, "/Sandbox/last_destination", body))
	if rec.Code != http.StatusAccepted {
		t.Fatalf("status = %d body = %s", rec.Code, rec.Body.String())
	}
	var got map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got["status"] != "persisted_unverified_live_effect" || got["destination"] != "moon" {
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
	server := sandboxServer(t, store, &fakeDispatcher{})

	body := bytes.NewBufferString(`{"destination":"moon","projection_mode":"moon_p0_p2_p4"}`)
	rec := httptest.NewRecorder()
	serveSandbox(server, rec, httptest.NewRequest(http.MethodPost, "/Sandbox/last_destination", body))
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

func TestDebugAPIRetiredInventoryBisectionDoesNotPersist(t *testing.T) {
	ctx := context.Background()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "server.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	before, err := store.Character(ctx, "titan-light8")
	if err != nil {
		t.Fatal(err)
	}
	server := sandboxServer(t, store, &fakeDispatcher{})
	body := bytes.NewBufferString(`{"destination":"reef","projection_mode":"reef_tower_add_refs_selected_byte_3834"}`)
	rec := httptest.NewRecorder()
	serveSandbox(server, rec, httptest.NewRequest(http.MethodPost, "/Sandbox/last_destination", body))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d body = %s", rec.Code, rec.Body.String())
	}
	after, err := store.Character(ctx, "titan-light8")
	if err != nil {
		t.Fatal(err)
	}
	if after.ProgressionJSON != before.ProgressionJSON {
		t.Fatal("rejected diagnostic changed progression")
	}
}

func TestDebugAPIQuestProgressionDryRunDoesNotPersist(t *testing.T) {
	ctx := context.Background()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "server.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	server := sandboxServer(t, store, &fakeDispatcher{})

	body := bytes.NewBufferString(`{"marker":"initial_975b_to_98b4","dry_run":true}`)
	rec := httptest.NewRecorder()
	serveSandbox(server, rec, httptest.NewRequest(http.MethodPost, "/Sandbox/quest_progression", body))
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
	if !ok || plan["packet_id"] != "0x7b" || plan["embedded_fixture"] != false || plan["supported_for_dispatch"] != true {
		t.Fatalf("packet_plan = %#v", got["packet_plan"])
	}
	if plan["parent_count"] != float64(2) || plan["companion_state_included"] != true {
		t.Fatal("missing persisted world refresh", plan)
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
	server := sandboxServer(t, store, &fakeDispatcher{})

	body := bytes.NewBufferString(`{"marker":"initial_975b_to_98b4","skip_companion_state":true,"dry_run":true}`)
	rec := httptest.NewRecorder()
	serveSandbox(server, rec, httptest.NewRequest(http.MethodPost, "/Sandbox/quest_progression", body))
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
	if plan["parent_count"] != float64(1) {
		t.Fatal("unexpected companion page", plan)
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
	server := sandboxServer(t, store, &fakeDispatcher{})

	body := bytes.NewBufferString(`{
		"quest":"A Titan Rises",
		"step":"975b to 98b4"
	}`)
	rec := httptest.NewRecorder()
	serveSandbox(server, rec, httptest.NewRequest(http.MethodPost, "/Sandbox/quest_progression", body))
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
	if debugState["marker"] != "initial_975b_to_98b4" || debugState["action"] != "refresh_persisted_state" {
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
		payload["skip_companion_state"] != false {
		t.Fatalf("dispatch payload = %#v", payload)
	}

}

func TestDebugAPIQuestProgressionPersistsP4OnlyLiveSequencePayload(t *testing.T) {
	ctx := context.Background()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "server.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	server := sandboxServer(t, store, &fakeDispatcher{})

	body := bytes.NewBufferString(`{"marker":"initial_975b_to_98b4","skip_companion_state":true}`)
	rec := httptest.NewRecorder()
	serveSandbox(server, rec, httptest.NewRequest(http.MethodPost, "/Sandbox/quest_progression", body))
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
		payload["skip_companion_state"] != true {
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

func TestSandboxRejectsArbitraryNewRuntimeKeyAndProtectsHighWater(t *testing.T) {
	ctx := context.Background()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "server.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	// Seed an existing quest so next_step can also be tested against high-water exhaustion.
	existingQuest, err := store.GrantItem(ctx, db.GrantItemInput{
		OwnerAccountID: "local-account",
		CharacterID:    "titan-light8",
		PublicHash:     0x05965e79,
		RawBAPKind:     0x98b9,
		Name:           "Existing Quest",
		Bucket:         "quest",
		Container:      "inventory",
		StackCount:     1,
	})
	if err != nil {
		t.Fatal(err)
	}

	beforeNext, err := store.NextItemRuntimeKey(ctx)
	if err != nil {
		t.Fatal(err)
	}
	server := sandboxServer(t, store, &fakeDispatcher{})

	for _, tc := range []struct {
		name string
		path string
		body string
	}{
		{"grant_item", "/Sandbox/events", `{"type":"grant_item","payload":{"runtime_key_hex":"6fffffffffffffff","public_hash":287454020,"raw_bap_kind":36366,"bucket":"primary","container":"backpack"}}`},
		{"grant_item_selected_ref", "/Sandbox/events", `{"type":"grant_item","payload":{"public_hash":287454020,"raw_bap_kind":36366,"bucket":"primary","container":"backpack","selected_reference":{"runtime_key_hex":"6fffffffffffffff"}}}`},
		{"item_received", "/Sandbox/item_received", `{"runtime_key_hex":"6fffffffffffffff","compact_item_kind":"0x954b","bucket":"materials","container":"backpack"}`},
		{"quests_add", "/Sandbox/quests", `{"action":"add","runtime_key_hex":"6fffffffffffffff","public_hash":"0x311c2f0e"}`},
		{"quests_next_step", "/Sandbox/quests", `{"action":"next_step","runtime_key_hex":"` + existingQuest.RuntimeKeyHex + `","new_runtime_key_hex":"6fffffffffffffff"}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			serveSandbox(server, rec, httptest.NewRequest(http.MethodPost, tc.path, strings.NewReader(tc.body)))
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400 (body=%s)", rec.Code, rec.Body.String())
			}
		})
	}

	afterNext, err := store.NextItemRuntimeKey(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if afterNext != beforeNext {
		t.Fatalf("runtime key high water moved from %s to %s after rejected requests", beforeNext, afterNext)
	}

	// Normal server-allocated grant still succeeds after blocked exhaustion attempts.
	rec := httptest.NewRecorder()
	serveSandbox(server, rec, httptest.NewRequest(http.MethodPost, "/Sandbox/events", strings.NewReader(`{"type":"grant_item","payload":{"public_hash":287454020,"raw_bap_kind":36366,"bucket":"primary","container":"backpack"}}`)))
	if rec.Code != http.StatusAccepted {
		t.Fatalf("legitimate grant after blocked exhaustion failed: %d %s", rec.Code, rec.Body.String())
	}
}

func TestDebugAPINormalizesRuntimeKeysAndValidatesStackCountAndErrors(t *testing.T) {
	ctx := context.Background()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "server.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	server := sandboxServer(t, store, &fakeDispatcher{})

	// Negative stack_count / quantity rejected in item_received.
	for _, body := range []string{
		`{"compact_item_kind":"0x954b","stack_count":-1,"dry_run":true}`,
		`{"compact_item_kind":"0x954b","quantity":-5,"dry_run":true}`,
	} {
		rec := httptest.NewRecorder()
		serveSandbox(server, rec, httptest.NewRequest(http.MethodPost, "/Sandbox/item_received", strings.NewReader(body)))
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("negative stack accepted for %s: %d %s", body, rec.Code, rec.Body.String())
		}
	}

	// Uppercase / 0x-prefixed runtime_key_hex normalized in move_item, equip_item, and bounties removal.
	weapon, err := store.GrantItem(ctx, db.GrantItemInput{
		OwnerAccountID: "local-account",
		CharacterID:    "titan-light8",
		PublicHash:     0x1cba8a98,
		RawBAPKind:     0x8e0e,
		Bucket:         "primary",
		Container:      "backpack",
		StackCount:     1,
	})
	if err != nil {
		t.Fatal(err)
	}
	upperWeaponKey := "0x" + strings.ToUpper(weapon.RuntimeKeyHex)
	rec := httptest.NewRecorder()
	serveSandbox(server, rec, httptest.NewRequest(http.MethodPost, "/Sandbox/events", strings.NewReader(`{"type":"move_item","payload":{"runtime_key_hex":"`+upperWeaponKey+`","container":"vault"}}`)))
	if rec.Code != http.StatusAccepted {
		t.Fatalf("move_item with normalized hex failed: %d %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	serveSandbox(server, rec, httptest.NewRequest(http.MethodPost, "/Sandbox/events", strings.NewReader(`{"type":"move_item","payload":{"runtime_key_hex":"`+upperWeaponKey+`","container":"backpack"}}`)))
	if rec.Code != http.StatusAccepted {
		t.Fatalf("move_item back to backpack failed: %d %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	serveSandbox(server, rec, httptest.NewRequest(http.MethodPost, "/Sandbox/events", strings.NewReader(`{"type":"equip_item","payload":{"character_id":"titan-light8","runtime_key_hex":"`+upperWeaponKey+`"}}`)))
	if rec.Code != http.StatusAccepted {
		t.Fatalf("equip_item with normalized hex failed: %d %s", rec.Code, rec.Body.String())
	}

	bounty, err := store.GrantItem(ctx, db.GrantItemInput{
		OwnerAccountID: "local-account",
		CharacterID:    "titan-light8",
		RawBAPKind:     0x96f3,
		Bucket:         "bounty",
		Container:      "inventory",
		StackCount:     1,
	})
	if err != nil {
		t.Fatal(err)
	}
	upperBountyKey := "0x" + strings.ToUpper(bounty.RuntimeKeyHex)
	rec = httptest.NewRecorder()
	serveSandbox(server, rec, httptest.NewRequest(http.MethodPost, "/Sandbox/bounties", strings.NewReader(`{"action":"remove","character_id":"titan-light8","runtime_key_hex":"`+upperBountyKey+`"}`)))
	if rec.Code != http.StatusOK {
		t.Fatalf("bounty remove with normalized hex failed: %d %s", rec.Code, rec.Body.String())
	}

	// Internal DB errors must not leak raw SQLite diagnostics to API clients.
	rec = httptest.NewRecorder()
	server.writeError(rec, http.StatusInternalServerError, errRawSQLiteForTest)
	if rec.Code != http.StatusInternalServerError || strings.Contains(rec.Body.String(), "SQLITE_") || strings.Contains(rec.Body.String(), "items") {
		t.Fatalf("raw DB error leaked: %d %s", rec.Code, rec.Body.String())
	}
}

var errRawSQLiteForTest = errors.New("SQLITE_CORRUPT: table items malformed")
