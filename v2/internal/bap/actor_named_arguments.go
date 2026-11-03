package bap

import (
	"fmt"
	"math"
	"slices"
)

// actorNamedArgumentState updates retained actor configuration without changing
// allocation, AI routing, passenger cohorts or the command execution cursor.
// Native0025697c applies each route argument to both writable expression inputs
// (001fe454) and scalar-variable components (001fe500). ActorArgumentCommand
// reaches only the former, so it cannot set getter-backed boss_phase variables.
func (core *selectedAccountCore) actorNamedArgumentState(key StorySensorKey, arguments []ActorRouteArgument) (ActorSensorState, error) {
	old, ok := core.MissionAuthority[key].(ActorSensorState)
	if key.Variant != 2 || !ok || !old.Enabled || old.Generation == nil {
		return ActorSensorState{}, fmt.Errorf("named arguments require an allocated actor authority")
	}
	route := ActorRouteState{Reference: nullSensorReference(), ParameterIndex: -1}
	if old.Route != nil {
		route = *old.Route
	}
	route.Unknown08 = slices.Clone(route.Unknown08)
	route.Arguments = slices.Clone(route.Arguments)
	seen := make(map[uint32]bool)
	for _, argument := range arguments {
		if argument.Name == EmptyDefinitionHash || seen[argument.Name] {
			return ActorSensorState{}, fmt.Errorf("invalid or duplicate actor argument name")
		}
		seen[argument.Name] = true
		for _, value := range argument.Values {
			if math.IsNaN(float64(value)) || math.IsInf(float64(value), 0) {
				return ActorSensorState{}, fmt.Errorf("nonfinite actor argument")
			}
		}
		index := slices.IndexFunc(route.Arguments, func(prior ActorRouteArgument) bool {
			return prior.Name == argument.Name
		})
		if index >= 0 {
			route.Arguments[index] = argument
		} else {
			route.Arguments = append(route.Arguments, argument)
		}
	}
	if len(route.Arguments) > 4 {
		return ActorSensorState{}, fmt.Errorf("actor arguments exceed native capacity")
	}
	return ActorSensorState{Enabled: old.Enabled, Unknown04: old.Unknown04, Unknown05: old.Unknown05, Route: &route}, nil
}
