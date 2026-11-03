package bap

import (
	"fmt"
	"math"
	"slices"
)

// normalizeActorRoute preserves the native update marker on an unchanged
// configuration. Native00257c88 compares authority+2c with controller+a00
// before0025697c copies the flags/list and applies named arguments. Actor
// generation changes reset that cache to zero, so configured inputs need a
// nonzero marker even on their first allocation. Reference/ParameterIndex
// have separate consumers and do not invalidate these inputs.
func normalizeActorRoute(old *ActorRouteState, next ActorRouteState) (ActorRouteState, error) {
	if next.Unknown00 > math.MaxInt32 || old != nil && old.Unknown00 > math.MaxInt32 {
		return ActorRouteState{}, fmt.Errorf("actor route update marker outside bounds")
	}
	if old != nil {
		next.Unknown00 = old.Unknown00
		if next.Unknown04 != old.Unknown04 || next.Unknown05 != old.Unknown05 ||
			!slices.Equal(next.Unknown08, old.Unknown08) || !slices.Equal(next.Arguments, old.Arguments) {
			// The consumer tests inequality, not ordering. Keep zero reserved
			// for the reset cache, including when a change also restarts actors.
			next.Unknown00++
			if next.Unknown00 > math.MaxInt32 {
				next.Unknown00 = 1
			}
		}
	}
	if next.Unknown00 == 0 && actorRouteHasInputs(next) {
		next.Unknown00 = 1
	}
	return next, nil
}

func actorRouteHasInputs(route ActorRouteState) bool {
	return route.Unknown04 != 0 || route.Unknown05 != 0 ||
		len(route.Unknown08) != 0 || len(route.Arguments) != 0
}
