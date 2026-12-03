package bap

import (
	"fmt"

	"github.com/kallsyms/ad-astra/internal/bapwire"
)

type strikeVariableInitializer uint32

const (
	strikeFirstPlayVariables  strikeVariableInitializer = 0x80a585aa
	strikeRepeatPlayVariables strikeVariableInitializer = 0x80a585cf
)

// All 70 installed nodes select one of these two authored initializer lists.
// Their first_play flag is not inferred from category: playlist and quest nodes
// also select 80a585cf. Generic mission objectives belong to 80a585c5.
// Per-node overlays are applied separately; see strike-reconstruction.md.
func installedStrikeInitialVariables(initializer strikeVariableInitializer, current []ActivityVariable) ([]ActivityVariable, error) {
	if initializer != strikeFirstPlayVariables && initializer != strikeRepeatPlayVariables {
		return nil, fmt.Errorf("unsupported strike variable initializer %08x", initializer)
	}
	variables, err := installedStrikeOverlayVariables([]uint32{uint32(initializer)}, nil)
	if err != nil {
		return nil, err
	}
	for _, variable := range current {
		switch variable.Key {
		case activityVariableFirstPlay, activityVariableObjectiveType, activityVariableObjectiveParameter, activityVariableDarknessRespawnTime:
			// Replace inherited generic defaults with the exact strike initializer.
		default:
			variables = append(variables, variable)
		}
	}
	return variables, nil
}

// Native00e49ab8 replaces an existing hash in place and appends new hashes.
// Copy values as well as the slice so admission cannot mutate the shared catalog.
func installedStrikeOverlayVariables(tags []uint32, current []ActivityVariable) ([]ActivityVariable, error) {
	variables := make([]ActivityVariable, len(current))
	copy(variables, current)
	for i := range variables {
		if variables[i].Value != nil {
			value := *variables[i].Value
			variables[i].Value = &value
		}
	}
	for _, tag := range tags {
		declarations, ok := installedStrikeVariableLists[tag]
		if !ok {
			return nil, fmt.Errorf("unknown strike variable list %08x", tag)
		}
		for _, declaration := range declarations {
			value := *declaration.Value
			variable := ActivityVariable{Key: declaration.Key, Value: &value}
			index := -1
			for i := range variables {
				if variables[i].Key == variable.Key {
					index = i
					break
				}
			}
			if index >= 0 {
				variables[index] = variable
			} else {
				variables = append(variables, variable)
			}
		}
	}
	if len(variables) > 50 {
		return nil, fmt.Errorf("strike variables exceed native capacity: %d", len(variables))
	}
	return variables, nil
}

// Installed identities are separate from supported mission behavior. A node can
// describe a quest, Nightfall or playlist variant without an implemented policy.
type installedStrikeActivity struct {
	Identifier          string
	Scenario            uint32
	Selection           DirectorSelection
	EntryCategory       uint32
	VariableInitializer strikeVariableInitializer
	VariableOverlays    []uint32
}

// Matchmaking is a launch policy, not a consequence of sharing a mission
// script. In particular, Hunger Pangs uses the ordinary Strike category but
// requires a premade fireteam (or solo player). Nightfalls do as well. Exact
// installed identities and quest metadata are documented in strike-reconstruction.md.
func strikeMatchmakingAllowed(selection DirectorSelection) bool {
	return strikeMatchmakingAllowedForBuild(selection, bapwire.ClientBuildPS3)
}

func strikeMatchmakingAllowedForBuild(selection DirectorSelection, build bapwire.ClientBuild) bool {
	definition, err := activityDefinitionForBuild(selection, build)
	if err != nil || definition.Catalog == "" || definition.Adapter == nil {
		return false
	}
	if build == bapwire.ClientBuildOrbis56578 {
		return roiStrikeMatchmakingAllowed(selection, definition)
	}
	installed, found := installedStrikeActivities[definition.Global.ActivityIndex]
	if !found || installed.Selection != selection {
		return false
	}
	return installedStrikeMatchmakingAllowed(definition.Global.ActivityIndex)
}

// Factories also need the installed launch decision before activityDefinitions
// has finished initializing. Registration and mission support remain guards
// in strikeMatchmakingAllowed, which serves live Director requests.
func installedStrikeMatchmakingAllowed(nodeIndex int16) bool {
	installed, found := installedStrikeActivities[nodeIndex]
	if !found {
		return false
	}
	const hungerPangsActivityIndex = 297
	if nodeIndex == hungerPangsActivityIndex {
		return false
	}
	return installed.Selection.ActivityType == directorActivityTypeStrike || installed.Selection.ActivityType == directorActivityTypeStrikePlaylist
}

// Registration is explicit for each implemented variant. Neither a matching
// display name nor the presence of an installed node grants support for it.
// Mission level, modifiers, rewards and checkpoints remain the factory's policy;
// the raw descriptor rank/scalar words are not literal character level/Light.
func registerInstalledStrike(definitions map[DirectorSelection]activityDefinition, nodeIndex int16, definition activityDefinition) error {
	installed, ok := installedStrikeActivities[nodeIndex]
	if !ok {
		return fmt.Errorf("strike node %d is absent from the installed catalog", nodeIndex)
	}
	if _, exists := definitions[installed.Selection]; exists {
		return fmt.Errorf("strike node %d is already registered", nodeIndex)
	}
	if definition.Kind == "" || definition.Catalog == "" || definition.Adapter == nil || definition.Adapter.Definition == nil || !definition.StoryProtocol {
		return fmt.Errorf("strike node %d lacks an implemented mission", nodeIndex)
	}
	if identifier := definition.Global.ActivityIdentifier; identifier != "" && identifier != installed.Identifier {
		return fmt.Errorf("strike node %d belongs to %s, not %s", nodeIndex, installed.Identifier, identifier)
	}
	if definition.EntryUnknown48 != 0 && definition.EntryUnknown48 != installed.EntryCategory {
		return fmt.Errorf("strike node %d has conflicting entry metadata", nodeIndex)
	}
	definition.Global.ActivityIndex = nodeIndex
	definition.Global.ActivityIdentifier = installed.Identifier
	definition.EntryUnknown48 = installed.EntryCategory
	definitions[installed.Selection] = definition
	return nil
}
