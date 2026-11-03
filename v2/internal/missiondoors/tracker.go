package missiondoors

import (
	"math"
	"reflect"

	"github.com/kallsyms/ad-astra/v2/internal/game"
	"github.com/kallsyms/ad-astra/v2/internal/missionexplore"
)

type Transition struct {
	EventIndex int    `json:"event_index"`
	EventID    string `json:"event_id"`
	EventType  string `json:"event_type"`
	CommandID  string `json:"command_id,omitempty"`
	Command    string `json:"command,omitempty"`
	Objective  string `json:"objective,omitempty"`
	Before     string `json:"before"`
	After      string `json:"after"`
	Basis      string `json:"basis"`
}

type trackedGate struct {
	state        string
	transitions  []Transition
	resetGap     bool
	resetUnknown bool
}

type tracker struct{ gates map[string]*trackedGate }

func newTracker(activity Activity) *tracker {
	t := &tracker{gates: map[string]*trackedGate{}}
	for _, gate := range activity.Gates {
		t.gates[gate.ID] = &trackedGate{state: gate.InitialState}
	}
	return t
}

func (t *tracker) apply(activity Activity, step missionexplore.ReplayStep) {
	for _, gate := range activity.Gates {
		current := t.gates[gate.ID]
		set := func(state, basis string, command *game.Command) {
			transition := Transition{EventIndex: step.Index, EventID: step.Event.ID, EventType: step.Event.Type, Before: current.state, After: state, Basis: basis}
			if command != nil {
				transition.CommandID = command.ID
				transition.Command = command.Type
				transition.Objective = command.Objective
			}
			current.state = state
			current.resetUnknown = state == "unknown"
			current.transitions = append(current.transitions, transition)
		}
		// Transport replacement and ordinary scene reentry retain serving
		// authority. Only an effective, explicitly scene-bound checkpoint reset
		// changes this gate's assumed current state.
		if step.Event.Type == "strike.checkpoint.retry" && !reflect.DeepEqual(step.Before.State, step.After.State) {
			scene, _ := step.Before.State["scene"].(string)
			if contains(gate.ResetScenes, scene) && subset(step.Before.State, gate.ResetWhenState) && conditionsMatch(step.Before.State, gate.ResetConditions) {
				switch gate.ResetPolicy {
				case "initial":
					set(gate.InitialState, "reviewed scene-scoped checkpoint constructor", nil)
				case "preserve":
				default:
					current.resetGap = true
					current.resetUnknown = true
					set("unknown", "scene-scoped checkpoint authority requires reviewed restoration", nil)
				}
			} else if contains(gate.ResetScenes, scene) || len(gate.ResetScenes) == 0 {
				current.resetGap = true
				set("unknown", "effective checkpoint lies outside reviewed constructor conditions", nil)
			}
		}
		for _, command := range step.Commands {
			matched := false
			for _, rule := range gate.Commands {
				if matchesCommand(rule, command, step.After.State) {
					matched = true
					set(rule.State, "reviewed command-to-controller mapping; endpoint assumed", &command)
				}
			}
			// Rules refine an actual projector opportunity. An earned state flag
			// alone cannot open a door when its command was withheld.
			if matched {
				for _, rule := range gate.StateRules {
					if subset(step.After.State, rule.WhenState) && conditionsMatch(step.After.State, rule.Conditions) {
						set(rule.State, "reviewed snapshot-dependent projector mapping; endpoint assumed", &command)
					}
				}
			}
		}
	}
}

func contains(values []string, value string) bool {
	for _, candidate := range values {
		if candidate == value {
			return true
		}
	}
	return false
}

// sourceScope rejects known foreign-lifetime reports without claiming complete
// native producer extraction. A destination Ready is not a current-scene report.
func sourceScope(event game.Event, state map[string]any) string {
	if event.Type == "strike.route.arrived" {
		// devils_lair_objectives.go proves settled destination Current and a
		// local sensed squad before dispatching arrival at the next epoch.
		// This is a transition input, unlike ordinary same-epoch sensors.
		phase, _ := state["phase"].(string)
		expected := map[string]string{"reach_refinery": "refinery", "reach_blast": "blast", "reach_lair": "lair"}[phase]
		epoch, epochOK := numeric(event.Data["epoch"])
		current, currentOK := numeric(state["sceneEpoch"])
		if expected == "" || event.Data["id"] != expected || !epochOK || !currentOK || epoch != math.Trunc(epoch) || current != math.Trunc(current) || epoch != current+1 {
			return "foreign-scene-or-lifetime"
		}
		return "declared-route-transition-next-lifetime;native-admission-unresolved"
	}
	if event.Type == "strike.scene.ready" || event.Type == "activity.created" || event.Type == "strike.checkpoint.retry" {
		return "declared-domain-input"
	}
	for field, path := range map[string]string{"scene": "scene", "epoch": "sceneEpoch", "observationEpoch": "observationEpoch"} {
		value, exists := event.Data[field]
		current, present := state[path]
		if exists && present && value != nil && !same(value, current) {
			return "foreign-scene-or-lifetime"
		}
	}
	return "no-known-scope-violation; other producer prerequisites unextracted"
}
