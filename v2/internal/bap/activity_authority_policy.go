package bap

import (
	"context"
	"fmt"
)

// Cross-catalog identity overrides were capture-era probes. A generated world
// must use the authored catalog belonging to its actual Director selection.
func (s *Session) applyActivityAuthorityPolicy(state GlobalActivityState, _ CharacterActivityGlobals) (GlobalActivityState, error) {
	if s.server != nil && s.server.ActivityAuthorityOverride != "" {
		return state, fmt.Errorf("activity authority override %q is retired; select an authored destination", s.server.ActivityAuthorityOverride)
	}
	return state, nil
}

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
