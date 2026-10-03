package bap

import (
	"context"
	"fmt"
)

func (s *Session) ownedActivityGlobalVariables(ctx context.Context) (CharacterActivityGlobals, error) {
	if s.server == nil || s.server.Store == nil {
		return CharacterActivityGlobals{}, nil
	}
	_, character, err := s.server.selectedAccount(ctx)
	if err != nil {
		return CharacterActivityGlobals{}, fmt.Errorf("activity globals require selected character: %w", err)
	}
	return CharacterActivityGlobalInputs(ctx, s.server.Store, character.ID)
}
