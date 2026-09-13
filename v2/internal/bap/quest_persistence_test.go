package bap

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"testing"

	"github.com/kallsyms/d1-server/v2/internal/db"
)

func TestSavedQuestProgressOverridesStaleCaptureAndRestart(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "persist.sqlite")
	store, err := db.Open(ctx, path, "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	_, character, err := store.SelectedAccount(ctx)
	if err != nil {
		t.Fatal(err)
	}
	type spec struct {
		kind   int
		hash   uint32
		target int32
	}
	specs := []spec{{0x9738, 2634200877, 9}, {0x96f3, 34968766, 37}, {0x97c2, 472255096, 50}}
	for i, q := range specs {
		key := fmt.Sprintf("60000019f100000%d", i)
		_, err := store.GrantItem(ctx, db.GrantItemInput{OwnerAccountID: character.AccountID, CharacterID: character.ID, RuntimeKeyHex: key,
			RawBAPKind: q.kind, Bucket: "quest", Container: "inventory", SelectedRef: &db.SelectedItemReferenceInput{Slot: 280 + i, SelectedCount: 300}})
		if err != nil {
			t.Fatal(err)
		}
		objectives := []db.QuestObjectiveChange{{Hash: q.hash, Value: q.target}}
		if i == 0 {
			objectives = append(objectives, db.QuestObjectiveChange{Hash: 2392690548, Value: 500})
		}
		if _, _, err := store.ApplyQuestProgress(ctx, db.QuestProgressMutation{CharacterID: character.ID, RuntimeKeyHex: key, EventID: "baseline", Mode: "set", Objectives: objectives}); err != nil {
			t.Fatal(err)
		}
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	store, err = db.Open(ctx, path, "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	// A stale selected-character refresh, including after an activity launch,
	// must restore the DB quest membership AND its full saved counter vector.
	stale, _ := BuildSelectedReferenceDeltaBody(300, []SelectedReferenceEntry{{Slot: 280, Kind: u16ptr(0x972c), Key: u64ptr(0x60000019d5b18973)}})
	input, _ := (ResourceList{Parents: []ResourceParent{{Type: 4, Key: defaultAccountParentKey, Sequence: 400, Children: []ResourceChild{{Token: selectedCharacterSummaryChildToken, Key: selectedCharacterResourceKey, Body: stale}}}}}).MarshalPayload()
	projected, err := ProjectPersistedQuestProgress(ctx, store, character.ID, input)
	if err != nil {
		t.Fatal(err)
	}
	again, err := ProjectPersistedQuestProgress(ctx, store, character.ID, projected)
	if err != nil || !bytes.Equal(projected, again) {
		t.Fatalf("non-idempotent projection: %v", err)
	}
	assertSavedQuestValues(t, projected, map[uint64][8]int32{0x60000019f1000000: {9, 500}, 0x60000019f1000001: {37}, 0x60000019f1000002: {50}})
	// Persistence must not erase unrelated fields on the same runtime item.
	opaqueFields := []byte{0x08, 0x12, 0x34}
	partial, _ := (ResourceList{Parents: []ResourceParent{{Type: 4, Key: defaultAccountParentKey, Sequence: 401,
		Children: []ResourceChild{{Token: runtimeItemChildToken, Key: 0x60000019f1000000, Body: opaqueFields}}}}}).MarshalPayload()
	partial, err = ProjectPersistedQuestProgress(ctx, store, character.ID, partial)
	if err != nil {
		t.Fatal(err)
	}
	partialList, _ := ParseResourceListPayload(partial)
	if len(partialList.Parents[0].Children) != 2 || !bytes.Equal(partialList.Parents[0].Children[0].Body, opaqueFields) {
		t.Fatal("lost other item fields")
	}
	assertSavedQuestValues(t, partial, map[uint64][8]int32{0x60000019f1000000: {9, 500}})
	for _, useFixture := range []bool{false, true} {
		body, err := ProjectCharacterInventoryWithOptions(ctx, store, character.ID, 500, ProjectionOptions{UseFixture: useFixture})
		if err != nil {
			t.Fatal(err)
		}
		assertSavedQuestValues(t, body, map[uint64][8]int32{0x60000019f1000000: {9, 500}, 0x60000019f1000001: {37}, 0x60000019f1000002: {50}})
	}
	_, err = store.UpsertActivitySession(ctx, db.ActivitySessionInput{ID: "quest-main", AccountID: character.AccountID, CharacterID: character.ID, Kind: "main", NextAppSequence: 100})
	if err != nil {
		t.Fatal(err)
	}
	s := &Session{id: "quest-main", role: "main", server: &Server{Store: store}, outbound: make(chan outboundBatch, 4), nextResourceSequence: 600}
	// All send paths, including directly replayed packets, pass this boundary.
	if err := s.enqueue(ctx, outboundEncryptedMessage(MsgResourceList, 99, input)); err != nil {
		t.Fatal(err)
	}
	assertSavedQuestValues(t, (<-s.outbound).messages[0].payload, map[uint64][8]int32{0x60000019f1000000: {9, 500}})
	data, _ := json.Marshal(map[string]any{"character_id": character.ID})
	if err := s.dispatchDebugEvent(ctx, DebugEvent{Type: "quest_progress_sync", Payload: data}); err != nil {
		t.Fatal(err)
	}
	assertSavedQuestValues(t, (<-s.outbound).messages[0].payload, map[uint64][8]int32{0x60000019f1000000: {9, 500}, 0x60000019f1000001: {37}})
	// A different character/session cannot receive this character's progress.
	data, _ = json.Marshal(map[string]any{"character_id": "other"})
	if err := s.dispatchDebugEvent(ctx, DebugEvent{Type: "quest_progress_sync", Payload: data}); err != nil || len(s.outbound) != 0 {
		t.Fatalf("cross-character send %v", err)
	}
}
func u16ptr(v uint16) *uint16 { return &v }
func u64ptr(v uint64) *uint64 { return &v }
func assertSavedQuestValues(t *testing.T, body []byte, want map[uint64][8]int32) {
	t.Helper()
	list, err := ParseResourceListPayload(body)
	if err != nil {
		t.Fatal(err)
	}
	found := map[uint64][8]int32{}
	for _, p := range list.Parents {
		for _, c := range p.Children {
			if c.Token == runtimeItemChildToken {
				if values, err := DecodeQuestObjectiveDelta(c.Body); err == nil {
					found[c.Key] = values
				}
			}
		}
	}
	for key, values := range want {
		if got, ok := found[key]; !ok || got != values {
			t.Fatalf("quest %x: got %v present=%v want %v", key, got, ok, values)
		}
	}
}
