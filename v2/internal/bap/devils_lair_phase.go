package bap

import (
	"fmt"
	"strconv"
	"strings"
)

// A committed private Current selects the strike's entry phase before its
// local controllers can report. The same authored phase is used by checkpoint
// reconstruction. Preloads and refreshes must not rewind later encounter state.
// AC Current152 -> phase01/map19 -> first local C06 establishes this boundary;
// native Y retained phase00/map20 and never produced the local arrival witness.
func (core *selectedAccountCore) prepareDevilsLairEntryLifetime(index int32) error {
	if core.Catalog != "devils-lair" || core.Role != SelectedAccountPrimaryStream {
		return nil
	}
	key := StorySensorKey{storyCommonRegistry, 16, 3}
	life, ok := core.MissionAuthority[key].(ActivityLifetimeState)
	if !ok || life.Phase != ActivityLifetimePlaying {
		return nil
	}
	scene, err := destinationPackageScene(core.Catalog, index)
	if err != nil {
		return err
	}
	entry, supported, err := devilsLairSceneEntryLifetime(scene, life)
	if err != nil {
		return err
	}
	if supported && life.PhaseIndex < entry.PhaseIndex {
		core.MissionAuthority[key] = entry
	}
	return nil
}

// Share phase placement between normal Current publication and fresh checkpoint
// construction. The authored objective supplies its phase name/hash; the scene
// supplies the map. The policy selects which phase begins that scene's lifetime.
func devilsLairSceneEntryLifetime(scene packageSceneDefinition, life ActivityLifetimeState) (ActivityLifetimeState, bool, error) {
	bindings, err := devilsBindings()
	if err != nil {
		return life, false, err
	}
	index := scene.MapBubble*8 + scene.StateIndex
	for name, binding := range bindings {
		if binding.index != index {
			continue
		}
		policy, supported := missionCheckpointScene("devils-lair", name)
		if !supported {
			return life, false, nil
		}
		phase := fmt.Sprintf("phase%02d", policy.EntryPhaseIndex)
		for _, sensor := range scene.Sensors {
			if sensor.Key != "3c3ec728" || sensor.Variant != 32 || !strings.HasPrefix(sensor.Name, phase+".") {
				continue
			}
			life.PhaseIndex = policy.EntryPhaseIndex
			life.PhaseHash = authoredPhaseHash(sensor.Name)
			life.MapBubble = scene.MapBubble
			return life, true, nil
		}
		return life, false, fmt.Errorf("strike entry phase %s is absent from authored scene", phase)
	}
	return life, false, nil
}

// devilsLairPostgamePhaseIndex follows the completed-story pattern: the end
// controller has the number of authored phases and an empty phase hash. The
// strike's phase00..phase07 are package-backed; their ending is reconstructed,
// because no complete native Sepiks recording is available.
func devilsLairPostgamePhaseIndex() (int32, error) {
	scene, err := devilsLairSepiksSceneDefinition()
	if err != nil {
		return 0, err
	}
	return devilsLairPhaseCount(scene)
}

func devilsLairPhaseCount(scene packageSceneDefinition) (int32, error) {
	phases := make(map[int]bool)
	for _, sensor := range scene.Sensors {
		if sensor.Key != "3c3ec728" || sensor.Variant != 32 {
			continue
		}
		// These objective names preserve the owning authored family60 phase.
		name, _, ok := strings.Cut(sensor.Name, ".")
		if !ok || len(name) != 7 || !strings.HasPrefix(name, "phase") || name[5] < '0' || name[5] > '9' || name[6] < '0' || name[6] > '9' {
			return 0, fmt.Errorf("unsupported strike objective phase name %q", sensor.Name)
		}
		if !sensor.Global || sensor.AuthSchema == nil || *sensor.AuthSchema != "80802a1b" || sensor.SenseSchema != nil {
			return 0, fmt.Errorf("unsupported strike phase objective binding")
		}
		index, err := strconv.Atoi(name[5:])
		if err != nil {
			return 0, err
		}
		phases[index] = true
	}
	if len(phases) == 0 {
		return 0, fmt.Errorf("strike authored phase list unavailable")
	}
	for index := 0; index < len(phases); index++ {
		if !phases[index] {
			return 0, fmt.Errorf("strike authored phase list is not contiguous at %d", index)
		}
	}
	return int32(len(phases)), nil
}
