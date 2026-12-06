package db

import (
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func TestFreshCharacterStartsWithNativeScalarDefaults(t *testing.T) {
	store, _, id, _ := freshQuestCharacterStore(t)
	character, err := store.Character(t.Context(), id)
	if err != nil {
		t.Fatal(err)
	}
	values, err := investment.OrbisCharacterNativeValues(character.ProgressionJSON)
	if err != nil || len(values) != 1024 {
		t.Fatal("native creation omitted its source-qualified complete baseline", err)
	}
	for slot, value := range values {
		if value != 0 {
			t.Fatal("fresh constructor invented a nonzero scalar", slot, value)
		}
	}
}
