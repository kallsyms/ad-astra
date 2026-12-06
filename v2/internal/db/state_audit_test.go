package db

import (
	"bytes"
	"context"
	"encoding/json"
	"path/filepath"
	"testing"
)

func TestPostmasterIsCharacterOwnedAndVaultIsAccountShared(t *testing.T) {
	ctx := context.Background()
	s, err := openBackendStore(t, ctx, filepath.Join(t.TempDir(), "mail.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	a, first, err := s.SelectedAccount(ctx)
	if err != nil {
		t.Fatal(err)
	}
	second, err := s.CreateCharacter(ctx, CreateCharacterInput{AccountID: a.ID, Class: "warlock", Race: "human", Gender: "masculine"})
	if err != nil {
		t.Fatal(err)
	}
	for i, container := range []string{"postmaster", "vault"} {
		key := []string{"600100000001fff1", "600100000001fff2"}[i]
		if _, err := s.GrantItem(ctx, GrantItemInput{OwnerAccountID: a.ID, CharacterID: second.Character.ID, RuntimeKeyHex: key, RawBAPKind: 0x8e0e, Bucket: "primary", Container: container, StackCount: 1}); err != nil {
			t.Fatal(err)
		}
	}
	items, err := s.ItemsForCharacter(ctx, first.ID)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, item := range items {
		if item.RuntimeKeyHex == "600100000001fff1" {
			t.Fatal("another character's mail visible")
		}
		found = found || item.RuntimeKeyHex == "600100000001fff2"
	}
	if !found {
		t.Fatal("account vault missing")
	}
	talents, err := s.ItemTalentsForCharacter(ctx, first.ID)
	if err != nil {
		t.Fatal(err)
	}
	for _, state := range talents {
		if state.RuntimeKeyHex == "600100000001fff1" {
			t.Fatal("another character's mail talents visible")
		}
	}
}

func TestCompletionPersistsHistoryAndLevelWithoutCapturedCounterInitialization(t *testing.T) {
	ctx := context.Background()
	s, err := openBackendStore(t, ctx, filepath.Join(t.TempDir(), "completion.sqlite"), "guardian-intro")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	a, c, err := s.SelectedAccount(ctx)
	if err != nil {
		t.Fatal(err)
	}
	state, _ := json.Marshal(map[string]string{"owner": a.ID + "/" + c.ID})
	if err := s.CommitGameState(ctx, "audit-completion", 0, state, []byte(`{}`)); err != nil {
		t.Fatal(err)
	}
	award := ActivityAward{InstanceID: "audit-completion", EventID: "complete", AccountID: a.ID, CharacterID: c.ID, Progressions: []ActivityProgressionAward{{Slot: 5, Amount: 1000}}, CompletedHistory: []int{43}}
	for i := 0; i < 2; i++ {
		_, applied, err := s.ApplyActivityAward(ctx, award)
		if err != nil || applied != (i == 0) {
			t.Fatal(applied, err)
		}
	}
	c, err = s.Character(ctx, c.ID)
	if err != nil || c.Level != 2 {
		t.Fatal(c.Level, err)
	}
	var p struct {
		History []uint8 `json:"native_history"`
	}
	if err := json.Unmarshal([]byte(c.ProgressionJSON), &p); err != nil {
		t.Fatal(err)
	}
	if len(p.History) != 2048 || p.History[43] != 3 {
		t.Fatal("completion history missing")
	}
	counters, err := s.ListRewardProgressions(ctx, c.ID)
	if err != nil || len(counters) != 1 || counters[0].Values != [3]int32{1000, 1000, 1000} {
		t.Fatal(counters, err)
	}
}

func TestAccountPreferencesSurviveReopenAndRemainAccountScoped(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "preferences.sqlite")
	s, err := openBackendStore(t, ctx, path, "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	a, _, err := s.SelectedAccount(ctx)
	if err != nil {
		t.Fatal(err)
	}
	own, err := s.WithAccount(ctx, a.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = own.UpdateAccountPreferences(ctx, func(previous []byte) ([]byte, error) {
		if len(previous) != 0 {
			t.Fatal("borrowed preferences")
		}
		return []byte{0x80, 0}, nil
	}); err != nil {
		t.Fatal(err)
	}
	other, err := s.ResolveShadNetAccount(ctx, "preferences-test", "second", "second")
	if err != nil {
		t.Fatal(err)
	}
	view, err := s.WithAccount(ctx, other.ID)
	if err != nil {
		t.Fatal(err)
	}
	if b, err := view.AccountPreferences(ctx); err != nil || len(b) != 0 {
		t.Fatal("cross-account preferences", err)
	}
	s.Close()
	s, err = openBackendStore(t, ctx, path, "none")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	own, err = s.WithAccount(ctx, a.ID)
	if err != nil {
		t.Fatal(err)
	}
	if b, err := own.AccountPreferences(ctx); err != nil || !bytes.Equal(b, []byte{0x80, 0}) {
		t.Fatal("preferences lost on reopen", err)
	}
}

func TestHelmetSettingUpdatesOwnedAppearanceAndFutureCharacters(t *testing.T) {
	ctx := context.Background()
	s, err := openBackendStore(t, ctx, filepath.Join(t.TempDir(), "helmet.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	a, c, err := s.SelectedAccount(ctx)
	if err != nil {
		t.Fatal(err)
	}
	view, err := s.WithAccount(ctx, a.ID)
	if err != nil {
		t.Fatal(err)
	}
	for _, mode := range []uint8{1, 2} {
		if _, err = view.UpdateAccountPreferences(ctx, func(b []byte) ([]byte, error) { return []byte{0}, nil }, mode); err != nil {
			t.Fatal(err)
		}
		updated, err := view.Character(ctx, c.ID)
		if err != nil {
			t.Fatal(err)
		}
		if got := CharacterCustomization(updated)["wearHelmet"]; got != (mode == 2) {
			t.Fatal("helmet setting not projected", got)
		}
		before, _ := CharacterAppearance(c.AppearanceJSON)
		after, _ := CharacterAppearance(updated.AppearanceJSON)
		if !bytes.Equal(before[:29], after[:29]) {
			t.Fatal("helmet changed other appearance selectors")
		}
	}
	result, err := view.CreateCharacter(ctx, CreateCharacterInput{Class: "warlock", Race: "awoken", Gender: "feminine", AppearanceJSON: c.AppearanceJSON})
	if err != nil {
		t.Fatal(err)
	}
	if CharacterCustomization(result.Character)["wearHelmet"] != true {
		t.Fatal("new character ignored account helmet setting")
	}
}
