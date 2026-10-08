package bap

import (
	"fmt"
	"strconv"
	"strings"
)

// Each authored ho_wipe (configs8108e295–298) attaches entity8108e323.
// Target the activity's live players through the recovered native collection;
// damage, death reports and checkpoint recovery remain native behavior.
func crotasEndBridgeTotemWipe(name string) ([]storySensorCommand, bool, error) {
	const prefix = "bridge-totem-wipe-"
	if !strings.HasPrefix(name, prefix) {
		return nil, false, nil
	}
	index, err := strconv.Atoi(strings.TrimPrefix(name, prefix))
	if err != nil || index < 0 || index >= 4 {
		return nil, true, fmt.Errorf("invalid Lens wipe controller %q", name)
	}
	return []storySensorCommand{{Role: 1, Registry: crotasEndBridgeRegistry,
		Name: fmt.Sprintf("specops_bridge_sentinel_%d.ho_wipe", index+1), Family: 24,
		State: HolderSensorState{Filter: nullSensorReference(), Targets: AllPlayerHolderTargets{}},
	}}, true, nil
}
