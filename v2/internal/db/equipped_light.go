package db

import (
	"fmt"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

// WithClientBuild binds equipment calculations to one authenticated connection
// or explicit offline caller. It neither changes the shared Store nor marks a
// character or item as belonging to that build. Account views preserve it.
func (s *Store) WithClientBuild(build bapwire.ClientBuild) (*Store, error) {
	if build != bapwire.ClientBuildPS3 && build != bapwire.ClientBuildOrbis56578 {
		return nil, fmt.Errorf("unsupported equipment client build %q", build)
	}
	view := *s
	view.clientBuild, view.clientBuildBound = build, true
	return &view, nil
}

// EquippedLight derives the selected consumer's Light from its equipped powers.
// The shared companion API has no generation in PlayStation membership2, so an
// unbound view uses an already qualified per-character native vector. Absence
// remains legacy; malformed vectors fail rather than adopting native defaults.
func (s *Store) EquippedLight(character Character, powers map[string]int) (int, error) {
	build := s.clientBuild
	if !s.clientBuildBound {
		values, err := investment.OrbisCharacterNativeValues(character.ProgressionJSON)
		if err != nil {
			return 0, err
		}
		if values != nil {
			build = bapwire.ClientBuildOrbis56578
		}
	}
	return investment.EquippedLightForBuild(powers, build), nil
}
