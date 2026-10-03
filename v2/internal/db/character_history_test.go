package db

import (
	"context"
	"encoding/json"
	"path/filepath"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func TestCreatedHistoryBaselineDoesNotCopyOrResetCompletion(t *testing.T) {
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
	read := func() []uint8 {
		c, e := s.Character(ctx, created.Character.ID)
		if e != nil {
			t.Fatal(e)
		}
		var p struct {
			History []uint8 `json:"native_history"`
		}
		if e = json.Unmarshal([]byte(c.ProgressionJSON), &p); e != nil {
			t.Fatal(e)
		}
		return p.History
	}
	initial := read()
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
	if _, err = s.UpdateCharacterProgression(ctx, created.Character.ID, map[string]any{"native_history": nil}); err != nil {
		t.Fatal(err)
	}
	if err = s.initializeMissingCharacterHistory(ctx); err != nil {
		t.Fatal(err)
	}
	if len(read()) != 2048 {
		t.Fatal("legacy created character did not receive missing baseline")
	}
	earned := read()
	earned[43] = investment.HistoryTrue
	if _, err = s.UpdateCharacterProgression(ctx, created.Character.ID, map[string]any{"native_history": earned}); err != nil {
		t.Fatal(err)
	}
	if err = s.initializeMissingCharacterHistory(ctx); err != nil {
		t.Fatal(err)
	}
	if read()[43] != investment.HistoryTrue {
		t.Fatal("existing earned history was reset")
	}
}

// Exercise the repair independently; production runs it only as a migration.
func (s *Store) initializeMissingCharacterHistory(ctx context.Context) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err = initializeMissingCharacterHistoryTx(ctx, tx); err != nil {
		return err
	}
	return tx.Commit()
}
