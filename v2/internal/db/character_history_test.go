package db

import (
	"context"
	"encoding/json"
	"path/filepath"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func TestCreatedHistoryBaselineStartsAtRestoration(t *testing.T) {
	ctx := context.Background()
	s, err := openBackendStore(t, ctx, filepath.Join(t.TempDir(), "history.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	a, _, err := s.SelectedAccount(ctx)
	if err != nil {
		t.Fatal(err)
	}
	created, err := s.CreateCharacter(ctx, CreateCharacterInput{AccountID: a.ID, Class: "warlock", Race: "awoken", Gender: "feminine"})
	if err != nil {
		t.Fatal(err)
	}
	persisted, err := s.Character(ctx, created.Character.ID)
	if err != nil {
		t.Fatal(err)
	}
	var profile struct {
		History []uint8 `json:"native_history"`
	}
	if err := json.Unmarshal([]byte(persisted.ProgressionJSON), &profile); err != nil {
		t.Fatal(err)
	}
	initial := profile.History
	if len(initial) != 2048 {
		t.Fatal("missing persisted initial history")
	}
	for slot, value := range initial {
		expected := investment.HistoryFalse
		if slot == investment.HistoryInitialRestoration {
			expected = investment.HistoryTrue
		}
		if value != expected {
			t.Fatalf("foreign initial completion at slot%d", slot)
		}
	}
}
