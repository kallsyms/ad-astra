package bap

import (
	"testing"
)

func TestRetiredAuthorityOverridesRejectGeneratedWorlds(t *testing.T) {
	for _, mode := range []string{
		"dreadnaught-touchdown", "dreadnaught-patrol",
		"patrol-plains-oasis", "patrol-plains-oasis-staged",
		"patrol-plains-oasis-mars-prep", "patrol-plains-oasis-mars-activation",
		"patrol-plains-oasis-forced-destination", "patrol-plains-oasis-cosmo-access",
		"patrol-plains-oasis-split-index", "venus-ishtar-portable",
	} {
		s := &Session{server: &Server{ActivityAuthorityOverride: mode}}
		if IsKnownActivityAuthorityOverride(mode) {
			t.Fatalf("retired mode %s accepted", mode)
		}
		if _, err := s.applyActivityAuthorityPolicy(GlobalActivityState{}, CharacterActivityGlobals{}); err == nil {
			t.Fatalf("retired mode %s changed a generated world", mode)
		}
	}
}
