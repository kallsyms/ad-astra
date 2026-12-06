package bap

import (
	"fmt"
	"strings"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func (s *Session) activityBuild() bapwire.ClientBuild {
	if s.server == nil {
		return bapwire.ClientBuildPS3
	}
	return s.server.clientBuild
}

func activityDefinitionForBuild(selection DirectorSelection, build bapwire.ClientBuild) (activityDefinition, error) {
	definition, ok := activityDefinitions[selection]
	if !ok {
		return activityDefinition{}, fmt.Errorf("unknown activity selection %08x/%08x", selection.ActivityHash, selection.ActivityType)
	}
	if build != bapwire.ClientBuildPS3 && build != bapwire.ClientBuildOrbis56578 {
		return activityDefinition{}, fmt.Errorf("unsupported activity client build %q", build)
	}
	if definition.Build != bapwire.ClientBuildPS3 && definition.Build != build {
		return activityDefinition{}, fmt.Errorf("activity %08x/%08x requires client build %q", selection.ActivityHash, selection.ActivityType, definition.Build)
	}
	if build == bapwire.ClientBuildOrbis56578 {
		if _, installed := investment.OrbisActivityIndex(selection.ActivityHash); !installed {
			return activityDefinition{}, fmt.Errorf("activity %08x is not installed on Orbis", selection.ActivityHash)
		}
	}
	return definition, nil
}

func orbisScenarioForActivity(definition activityDefinition) (investment.OrbisScenario, error) {
	name := definition.Scenario
	if name == "" {
		name = definition.Global.ActivityIdentifier
	}
	scenario, ok := investment.OrbisScenarioByName(name)
	if !ok {
		return investment.OrbisScenario{}, fmt.Errorf("missing Orbis scenario symbol %q", name)
	}
	return scenario, nil
}

// Registration accepts completed adapters, never extraction-only catalogs or
// test reducers. Neither an installed Director row nor a scenario grants access
// to the activity; character and platform authorization remain separate.
func registerOrbisActivityDefinitions(definitions, additions map[DirectorSelection]activityDefinition) error {
	for selection, definition := range additions {
		if _, exists := definitions[selection]; exists {
			return fmt.Errorf("invalid Orbis activity would replace existing selection %+v", selection)
		}
		if err := validateOrbisActivityDefinition(selection, definition); err != nil {
			return err
		}
	}
	// Validate the whole batch before changing the serving registry.
	for selection, definition := range additions {
		definitions[selection] = definition
	}
	return nil
}

func validateOrbisActivityDefinition(selection DirectorSelection, definition activityDefinition) error {
	index, installed := investment.OrbisActivityIndex(selection.ActivityHash)
	if selection.ActivityType == 0 || !installed || index != definition.Global.ActivityIndex {
		return fmt.Errorf("invalid Orbis activity %+v does not match its installed Director index", selection)
	}
	if definition.Build != bapwire.ClientBuildOrbis56578 || definition.Kind == "" || definition.Scenario == "" {
		return fmt.Errorf("invalid Orbis activity %+v lacks a build, kind or scenario symbol", selection)
	}
	if !strings.HasPrefix(definition.Catalog, "orbis56578_") ||
		(definition.WorldCatalog != "" && !strings.HasPrefix(definition.WorldCatalog, "orbis56578_")) {
		return fmt.Errorf("invalid Orbis activity %+v must use its own scene catalogs", selection)
	}
	adapter := definition.Adapter
	if adapter == nil {
		return fmt.Errorf("invalid Orbis activity %+v lacks a complete gameplay adapter", selection)
	}
	if definition.isSocialDestination() {
		if selection.ActivityType != directorActivityTypeSocial || definition.Completes || len(definition.RewardItems) != 0 {
			return fmt.Errorf("invalid Orbis social activity %+v has a mission completion policy", selection)
		}
	} else {
		if adapter.Definition == nil || adapter.Input == nil || adapter.Project == nil {
			return fmt.Errorf("invalid Orbis activity %+v lacks a complete gameplay adapter", selection)
		}
		mission := adapter.Definition()
		if mission.Activity != definition.Kind || mission.Source == "" {
			return fmt.Errorf("invalid Orbis activity %+v has no matching game definition", selection)
		}
	}
	scenario, err := orbisScenarioForActivity(definition)
	if err != nil {
		return err
	}
	if scenario.PrivateChecksum != definition.Global.PrimaryChecksum ||
		scenario.PublicChecksum != definition.Global.WorldChecksum || scenario.BubbleCount != definition.Global.BubbleCount {
		return fmt.Errorf("invalid Orbis activity %+v scenario metadata differs from installed source", selection)
	}
	scene, err := destinationPackageScene(definition.Catalog, definition.Global.InitialInsertion)
	if err != nil {
		return err
	}
	if _, err := destinationAdmissionLayout(scene); err != nil {
		return fmt.Errorf("invalid Orbis activity %+v has no authored admission: %w", selection, err)
	}
	return nil
}
