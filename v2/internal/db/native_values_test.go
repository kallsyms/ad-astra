package db

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func TestNativeValuesStayOwnedDurableAndAbsentAfterClear(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "values.sqlite")
	s, err := openBackendStore(t, ctx, path, "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	own, err := s.WithAccount(ctx, "local-account")
	if err != nil {
		t.Fatal(err)
	}
	c, err := own.Character(ctx, "titan-light8")
	if err != nil {
		t.Fatal(err)
	}
	values, err := investment.CharacterNativeValues(c.ProgressionJSON)
	if err != nil || len(values) != 1024 || values[32] != 700 || values[36] != 100 {
		t.Fatal("seed", err)
	}
	other, err := s.ResolveShadNetAccount(ctx, "native-value-test", "other", "other")
	if err != nil {
		t.Fatal(err)
	}
	view, err := s.WithAccount(ctx, other.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := view.UpdateCharacterProgression(ctx, c.ID, map[string]any{"native_values": values}); err == nil {
		t.Fatal("cross-account scalar write")
	}
	if _, err := own.UpdateCharacterProgression(ctx, c.ID, map[string]any{"native_values": []int32{1}}); err == nil {
		t.Fatal("short baseline accepted")
	}
	values[32], values[83] = -1, 200
	if _, err := own.UpdateCharacterProgression(ctx, c.ID, map[string]any{"native_values": values}); err != nil {
		t.Fatal(err)
	}
	s.Close()
	s, err = openBackendStore(t, ctx, path, "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	c, err = s.Character(ctx, c.ID)
	if err != nil {
		t.Fatal(err)
	}
	values, err = investment.CharacterNativeValues(c.ProgressionJSON)
	if err != nil || values[32] != -1 || values[83] != 200 {
		t.Fatal("reseeded values", err)
	}
	if _, err := s.UpdateCharacterProgression(ctx, c.ID, map[string]any{"native_values": nil}); err != nil {
		t.Fatal(err)
	}
	s.Close()
	s, err = openBackendStore(t, ctx, path, "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	c, err = s.Character(ctx, c.ID)
	if err != nil {
		t.Fatal(err)
	}
	values, err = investment.CharacterNativeValues(c.ProgressionJSON)
	if err != nil || values != nil {
		t.Fatal("absent baseline repaired from fixture", err)
	}
}
