package bap

import (
	"fmt"
	"slices"
)

// primarySequenceCommand addresses one authored sequence on the mission stream.
// The activity owns its event/phase predicate and marker choice. The sequence
// asset owns its internal speech, music, effects and timing; this command is not
// a spoken-line queue or a movie/camera handoff.
//
// A changed marker starts playback, while an identical marker retains playback
// age. Restart on storySensorCommand only resamples the clock; it does not prove
// a native restart. An intentional replay therefore needs an authored marker
// change or a separately published stop before its next start.
func primarySequenceCommand(registry uint32, name string, marker uint8, arguments ...uint32) storySensorCommand {
	return primarySensorCommand(registry, name, 5, SequenceSensorState{
		Marker: marker, Arguments: slices.Clone(arguments), Source: nullSensorReference(),
	})
}

// stopSequenceCommand keeps an omitted argument vector so application can retain
// the controller's arguments. Its final native clock is always -1. Repeating the
// same controller in a command burst creates a separate application stage, so a
// subsequent start is serialized in a later S05 decode/apply boundary. Native
// playback acceptance still requires the authored resource and client readiness.
func stopSequenceCommand(registry uint32, name string) storySensorCommand {
	return primarySequenceCommand(registry, name, SequenceStoppedMarker)
}

// stoppedSequenceInitialCommands opts only the named primary controllers into a
// stopped constructor. The caller chooses the scenes expected to contain them;
// missing registrations and incompatible schemas are errors, not omissions.
// This avoids adopting every controller in a dialogue registry, which can also
// contain independently produced actors, effects and environment state.
func stoppedSequenceInitialCommands(scene packageSceneDefinition, registry uint32, names ...string) ([]storySensorCommand, error) {
	commands := make([]storySensorCommand, 0, len(names))
	seen := make(map[string]bool, len(names))
	for _, name := range names {
		if name == "" || seen[name] {
			return nil, fmt.Errorf("invalid or duplicate stopped sequence %q", name)
		}
		seen[name] = true
		definition, err := scene.sensorNamed(fmt.Sprintf("%08x", registry), name, 5)
		if err != nil {
			return nil, err
		}
		if definition.AuthSchema == nil || *definition.AuthSchema != "808029a1" || definition.SenseSchema != nil ||
			!sensorResourceScopeAllows(definition, SelectedAccountPrimaryStream) {
			return nil, fmt.Errorf("stopped sequence %08x/%s lacks the primary sequence authority", registry, name)
		}
		commands = append(commands, stopSequenceCommand(registry, name))
	}
	return commands, nil
}
