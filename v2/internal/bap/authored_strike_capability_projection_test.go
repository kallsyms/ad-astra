package bap

import (
	"fmt"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// Common capabilities are added by the shared definition and intercepted by
// adapter.Project. Effects-only catalog tests must exercise that dispatcher
// rather than maintain their own list of commands to skip. An empty scene has
// no native witness or authority to change; positive projection is covered by
// the retirement and carry integration tests.
func projectAuthoredStrikeCommonCapability(t *testing.T, spec authoredStrikeSpec, kind, name string) bool {
	t.Helper()
	for _, capability := range game.AuthoredStrikeDefinition(game.Definition{}).Commands {
		if capability.Type != kind {
			continue
		}
		for _, commonName := range capability.Names {
			if commonName != name {
				continue
			}
			activity := &activityInstance{}
			activity.sockets[0] = &Session{selectedCore: &selectedAccountCore{
				Catalog: spec.Catalog, Role: SelectedAccountPrimaryStream,
			}}
			command := game.Command{ID: "common-capability", Type: kind, Objective: name}
			if err := spec.adapter().Project(t.Context(), activity, command, map[string]any{}); err != nil {
				t.Fatalf("shared projection %s/%s: %v", kind, name, err)
			}
			return true
		}
	}
	return false
}

func TestAuthoredStrikeCommonCapabilitiesUseAdapterProjection(t *testing.T) {
	t.Parallel()
	for _, spec := range authoredStrikeSpecsForBindingTests() {
		t.Run(spec.Catalog, func(t *testing.T) {
			// Any fallback into mission-specific Effects is a dispatch failure,
			// even for an Effects implementation that ignores unknown commands.
			spec.Effects = func(command game.Command, _ map[string]any) ([]storySensorCommand, error) {
				return nil, fmt.Errorf("common command reached mission effects: %s/%s", command.Type, command.Objective)
			}
			for _, capability := range game.AuthoredStrikeDefinition(game.Definition{}).Commands {
				for _, name := range capability.Names {
					if !projectAuthoredStrikeCommonCapability(t, spec, capability.Type, name) {
						t.Fatalf("common capability was not projected: %s/%s", capability.Type, name)
					}
				}
			}
			if projectAuthoredStrikeCommonCapability(t, spec, "objective.activate", "strike.carry.recover") {
				t.Fatal("common command identity ignored its command type")
			}
		})
	}
}
