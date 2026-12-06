package db

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"path/filepath"
	"testing"
)

func TestCreatedAppearancePersistsAcrossReopen(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "characters.sqlite")
	s, err := openFixture(ctx, path, "account")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.CurrentAccount(ctx); err != nil {
		t.Fatal(err)
	}
	body, _ := hex.DecodeString("c0e0701044f0501050cd10d050ce30d570d590d5afffeffff0d190caf02393b8ae96861e9d9efdbe5e1e5586ae4eaf1eac00")
	profile := AppearanceJSONFromRawCreatePayload("titan", "awoken", "feminine", body)
	created, err := s.CreateCharacter(ctx, CreateCharacterInput{Class: "titan", Race: "awoken", Gender: "feminine", AppearanceJSON: profile})
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = openFixture(ctx, path, "none")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	c, err := s.Character(ctx, created.Character.ID)
	if err != nil {
		t.Fatal(err)
	}
	if c.Class != "titan" || c.Race != "awoken" || c.Gender != "feminine" || c.AppearanceJSON != profile {
		t.Fatalf("reopened character: %+v", c)
	}
	var progress map[string]any
	if err := json.Unmarshal([]byte(c.ProgressionJSON), &progress); err != nil {
		t.Fatal(err)
	}
	if progress["guardian_intro"] != true || progress["first_run_cinematics_played"] != false {
		t.Fatalf("fresh intro: %v", progress)
	}
	appearance, err := CharacterAppearance(c.AppearanceJSON)
	if err != nil {
		t.Fatal(err)
	}
	legacy, _ := json.Marshal(map[string]string{"source": "bap-0x01f5", "payload_hex": hex.EncodeToString(body)})
	oldAppearance, err := CharacterAppearance(string(legacy))
	if err != nil || !bytes.Equal(oldAppearance, appearance) {
		t.Fatalf("legacy appearance differs: %v", err)
	}
	for _, bad := range []string{`{"schema_8080181a_hex":"00"}`, `{"source":"bap-0x01f5","payload_hex":"c06030"}`} {
		if _, err := CharacterAppearance(bad); err == nil {
			t.Fatalf("accepted malformed appearance %s", bad)
		}
	}
}
