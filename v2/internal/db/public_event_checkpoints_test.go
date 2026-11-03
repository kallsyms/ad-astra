package db

import (
	"encoding/json"
	"path/filepath"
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

func TestPublicEventCheckpointAdmissionEpochSurvivesBeforeNextObservation(t *testing.T) {
	path := filepath.Join(t.TempDir(), "public-participants.sqlite")
	_, players := newParticipantTestCharactersAtPath(t, path)
	host, guest, stranger := players[0], players[1], players[2]
	instance := t.Name()
	if err := game.CreateUnscriptedActivityWithHash(t.Context(), instance, host.owner(), "moon-patrol", 123, host.store); err != nil {
		t.Fatal(err)
	}
	state := json.RawMessage(`{"8":{"phase":"defend","occurrence":1,"participation_epoch":0}}`)
	request := PublicEventCheckpointRequest{AccountID: host.account.ID, CharacterID: host.character.ID, InstanceID: instance, State: state}
	if err := host.store.SavePublicEventCheckpoint(t.Context(), request); err != nil {
		t.Fatal(err)
	}
	if err := guest.store.AdmitGameParticipant(t.Context(), instance, guest.account.ID, guest.character.ID); err != nil {
		t.Fatal(err)
	}
	first, err := host.store.LoadGameState(t.Context(), instance)
	if err != nil {
		t.Fatal(err)
	}
	if err := guest.store.AdmitGameParticipant(t.Context(), instance, guest.account.ID, guest.character.ID); err != nil {
		t.Fatal(err)
	}
	duplicate, err := host.store.LoadGameState(t.Context(), instance)
	if err != nil || !reflect.DeepEqual(first, duplicate) {
		t.Fatal("duplicate admission advanced public-event state/epoch", err)
	}
	if err := guest.store.DepartGameParticipant(t.Context(), instance, guest.account.ID, guest.character.ID); err != nil {
		t.Fatal(err)
	}
	reopened, err := openBackendStore(t, t.Context(), path, "none")
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	saved, err := reopened.LoadPublicEventCheckpoint(t.Context(), host.account.ID, host.character.ID, instance)
	if err != nil || saved.ParticipationEpoch != 1 || saved.Revision != 1 || !reflect.DeepEqual(saved.State, state) {
		t.Fatal("unobserved guest join/departure was lost or rewrote event CAS on reopen", saved, err)
	}
	if err := stranger.store.AdmitGameParticipant(t.Context(), instance, guest.account.ID, guest.character.ID); err == nil {
		t.Fatal("foreign account advanced the durable guest epoch")
	}
	if err := guest.store.AdmitGameParticipant(t.Context(), instance, guest.account.ID, guest.character.ID); err != nil {
		t.Fatal(err)
	}
	saved, err = host.store.LoadPublicEventCheckpoint(t.Context(), host.account.ID, host.character.ID, instance)
	if err != nil || saved.ParticipationEpoch != 2 || saved.Revision != 1 {
		t.Fatal("genuine readmission did not advance exactly one epoch", saved, err)
	}
	request.PreviousRevision = saved.Revision
	if err := host.store.SavePublicEventCheckpoint(t.Context(), request); err != nil {
		t.Fatal("participant admission changed the independent checkpoint CAS revision", err)
	}
	saved, err = host.store.LoadPublicEventCheckpoint(t.Context(), host.account.ID, host.character.ID, instance)
	if err != nil || saved.Revision != 2 || saved.ParticipationEpoch != 2 {
		t.Fatal("event checkpoint save reset the durable participant epoch", saved, err)
	}
}

func TestPublicEventCheckpointNonPatrolAdmissionDoesNotRequireScriptMetadata(t *testing.T) {
	_, players := newParticipantTestCharacters(t)
	host, guest := players[0], players[1]
	instance := t.Name()
	// Preserve the participant API's prior non-Patrol snapshot contract. This
	// historical shape does not carry the newer script_hash metadata.
	raw, err := json.Marshal(map[string]any{"id": instance, "revision": 1, "owner": host.owner(),
		"activity": "restoration", "state": map[string]any{"phase": "active"}})
	if err != nil {
		t.Fatal(err)
	}
	if err := host.store.CommitGameState(t.Context(), instance, 0, raw, []byte(`{"type":"created"}`)); err != nil {
		t.Fatal(err)
	}
	if err := guest.store.AdmitGameParticipant(t.Context(), instance, guest.account.ID, guest.character.ID); err != nil {
		t.Fatal("public-event epoch added a metadata requirement to unrelated admission", err)
	}
	after, err := host.store.LoadGameState(t.Context(), instance)
	if err != nil || !reflect.DeepEqual(raw, after) {
		t.Fatal("non-Patrol admission changed its unrelated snapshot", err)
	}
}
