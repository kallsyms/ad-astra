package bap

import (
	"testing"
)

func TestRetiredAuthorityOverridesRejectGeneratedWorlds(t *testing.T) {
	for _, mode := range []string{ActivityAuthorityOverrideDreadnaughtTouchdown, ActivityAuthorityOverrideDreadnaughtPatrol, ActivityAuthorityOverridePatrolPlainsOasis, ActivityAuthorityOverridePatrolPlainsOasisStaged, ActivityAuthorityOverridePatrolPlainsOasisMarsPrep, ActivityAuthorityOverridePatrolPlainsOasisMarsActivation, ActivityAuthorityOverridePatrolPlainsOasisForced, ActivityAuthorityOverridePatrolPlainsOasisCosmoAccess, ActivityAuthorityOverridePatrolPlainsOasisSplitIndex, ActivityAuthorityOverrideVenusIshtarPortable} {
		s := &Session{server: &Server{ActivityAuthorityOverride: mode}}
		if IsKnownActivityAuthorityOverride(mode) {
			t.Fatalf("retired mode %s accepted", mode)
		}
		if _, err := s.applyActivityAuthorityPolicy(GlobalActivityState{}, CharacterActivityGlobals{}); err == nil {
			t.Fatalf("retired mode %s changed a generated world", mode)
		}
	}
}
