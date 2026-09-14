package bap

import (
	"bytes"
	"context"
	"path/filepath"
	"testing"

	"github.com/kallsyms/d1-server/v2/internal/db"
)

func TestGuardianBindsNewCharacterAdmissionAndIncidents(t *testing.T) {
	ctx := context.Background()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "intro.sqlite"), "none")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if _, err := store.EnsureDefaultAccount(ctx); err != nil {
		t.Fatal(err)
	}
	created, err := store.CreateCharacter(ctx, db.CreateCharacterInput{Class: "titan", Race: "awoken", Gender: "feminine"})
	if err != nil {
		t.Fatal(err)
	}
	key, _ := parseHexUint64(created.Character.RuntimeKeyHex)
	s := &Session{server: &Server{Store: store}}
	if !s.guardianIntro(ctx) {
		t.Fatal("new character not routed to intro")
	}
	changed := 0
	for _, name := range []string{"guardian-setup", "guardian-heartbeat-2", "guardian-authority-1", "guardian-authority-4"} {
		f, ok, err := LoadSelectedAccountBurstFixture(name)
		if err != nil || !ok {
			t.Fatalf("%s: %v", name, err)
		}
		out, err := s.rewriteGuardianCharacter(ctx, f.Responses)
		if err != nil {
			t.Fatal(err)
		}
		for i, r := range out {
			if bytes.Equal(r.Body, f.Responses[i].Body) {
				continue
			}
			changed++
			restored := append([]byte(nil), r.Body...)
			replaceCharacterKeyBits(restored, key, selectedCharacterResourceKey)
			if !bytes.Equal(restored, f.Responses[i].Body) {
				t.Fatal("unrelated admission data changed")
			}
		}
	}
	if changed < 3 {
		t.Fatalf("did not bind sensor/admission rows: %d", changed)
	}
	f, ok, err := LoadSelectedAccountBurstFixture("guardian-cinematic-1-ended")
	if err != nil || !ok {
		t.Fatal(err)
	}
	schema := append([]byte(nil), f.CapturedRequestPayload[21:]...)
	replaceCharacterKeyBits(schema, selectedCharacterResourceKey, key)
	if got := guardianCinematicIncident(schema, key); got != "guardian-cinematic-1-ended" {
		t.Fatalf("new player's movie completion: %q", got)
	}
	if got := guardianCinematicIncident(schema, selectedCharacterResourceKey); got != "" {
		t.Fatal("accepted another player's incident")
	}
}

func TestAuthenticatedAccountSnapshotAdvancesResourceSequence(t *testing.T) {
	ctx := context.Background()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "sequence.sqlite"), "none")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	account, err := store.ResolveRPCNAccount(ctx, "test-issuer", "test-user", "test")
	if err != nil {
		t.Fatal(err)
	}
	scoped, err := store.WithAccount(ctx, account.ID)
	if err != nil {
		t.Fatal(err)
	}
	key, _ := parseHexUint64(account.ParentKeyHex)
	s := &Session{server: &Server{Store: scoped}, nextResourceSequence: 0x37}
	for _, p := range []ResourceParent{{Type: 4, Key: key, Sequence: 0x3f}, {Type: 4, Key: 0x4000000000000001, Sequence: 0x100}, {Type: 3, Key: key, Sequence: 0x100}} {
		payload, err := (ResourceList{Parents: []ResourceParent{p}}).MarshalPayload()
		if err != nil {
			t.Fatal(err)
		}
		s.observeOutboundResourcePayload(ctx, payload)
	}
	if s.nextResourceSequence != 0x40 {
		t.Fatalf("next account sequence = %x", s.nextResourceSequence)
	}
}
