package db

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestPublicEventCheckpointCASPreservesUnrelatedStateAndOwnership(t *testing.T) {
	store, account, cid, _ := freshQuestCharacterStore(t)
	instance := "patrol-public-checkpoint"
	if err := game.CreateUnscriptedActivityWithHash(t.Context(), instance, account+"/"+cid, "moon-patrol", 123, store); err != nil {
		t.Fatal(err)
	}
	state := json.RawMessage(`{"8":{"phase":"success","completed_at":12345,"participated":true,"occurrence":3}}`)
	request := PublicEventCheckpointRequest{AccountID: account, CharacterID: cid, InstanceID: instance, State: state}
	if err := store.SavePublicEventCheckpoint(t.Context(), request); err != nil {
		t.Fatal(err)
	}
	saved, err := store.LoadPublicEventCheckpoint(t.Context(), account, cid, instance)
	if err != nil || saved.Revision != 1 || !reflect.DeepEqual(saved.State, state) {
		t.Fatal(saved, err)
	}
	if err := store.SavePublicEventCheckpoint(t.Context(), request); err == nil {
		t.Fatal("stale event checkpoint overwrote new state")
	}
	raw, err := store.LoadGameState(t.Context(), instance)
	if err != nil {
		t.Fatal(err)
	}
	var snapshot game.Snapshot
	if err := json.Unmarshal(raw, &snapshot); err != nil {
		t.Fatal(err)
	}
	if snapshot.Revision != 2 || snapshot.ActivityHash != 123 || snapshot.State["phase"] != "active" || !snapshot.Seen["created"] {
		t.Fatal("checkpoint clobbered activity state", snapshot)
	}
	request.PreviousRevision = 1
	request.State = json.RawMessage(`{"8":{"phase":"scheduled","occurrence":3}}`)
	if err := store.SavePublicEventCheckpoint(t.Context(), request); err != nil {
		t.Fatal(err)
	}
	request.CharacterID = "someone-else"
	if err := store.SavePublicEventCheckpoint(t.Context(), request); err == nil {
		t.Fatal("foreign checkpoint mutation accepted")
	}
	if _, err := store.LoadPublicEventCheckpoint(t.Context(), account, "someone-else", instance); err == nil {
		t.Fatal("foreign checkpoint loaded")
	}
}
