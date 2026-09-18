package bap

import (
	"fmt"
	"strconv"
	"strings"
)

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
