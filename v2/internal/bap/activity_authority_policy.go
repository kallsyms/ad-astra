package bap

import (
	"context"
	"fmt"
	"strconv"

	"github.com/kallsyms/ad-astra/v2/internal/db"
)

func (s *Session) ownedActivityGlobalVariables(ctx context.Context, characterKey uint64) (CharacterActivityGlobals, error) {
	if s.server == nil || s.server.Store == nil {
		return CharacterActivityGlobals{}, nil
	}
	character, err := s.activityGlobalCharacter(ctx, characterKey)
	if err != nil {
		return CharacterActivityGlobals{}, fmt.Errorf("activity globals require selected character: %w", err)
	}
	return CharacterActivityGlobalInputs(ctx, s.server.Store, character.ID)
}

// A live activity retains its admitted character even if the account selection
// changes before that stream has drained. The Store is account-scoped by auth.
func (s *Session) activityGlobalCharacter(ctx context.Context, key uint64) (db.Character, error) {
	if key == 0 {
		_, character, err := s.accountProjectionState(ctx)
		return character, err
	}
	characters, err := s.server.Store.ListCharacters(ctx)
	if err != nil {
		return db.Character{}, err
	}
	for _, character := range characters {
		candidate, err := strconv.ParseUint(character.RuntimeKeyHex, 16, 64)
		if err != nil {
			return db.Character{}, err
		}
		if candidate == key {
			return character, nil
		}
	}
	return db.Character{}, fmt.Errorf("activity character %016x is not owned", key)
}
