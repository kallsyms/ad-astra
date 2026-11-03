package missiondoors

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/kallsyms/ad-astra/v2/internal/game"
	"github.com/kallsyms/ad-astra/v2/internal/missionexplore"
)

type SearchResult struct {
	Scope            string   `json:"scope"`
	States           int      `json:"states"`
	ReplayDispatches int      `json:"replay_dispatches"`
	BlockedInputs    int      `json:"blocked_inputs"`
	UnknownInputs    int      `json:"unknown_inputs"`
	RejectedBranches int      `json:"rejected_error_branches"`
	ReleaseWitness   []string `json:"release_witness,omitempty"`
	Status           string   `json:"status"`
	Limits           []string `json:"limits"`
}

type searchNode struct {
	path    []int
	state   map[string]any
	tracker *tracker
}

// SearchRelease reorders a small suffix of the original seed, replaying every
// branch through ReplayBaseline's exact identity/clock/runtime. It excludes
// explicitly blocked or unknown door inputs BEFORE they reach JavaScript.
// Uncontracted inputs retain the original synthetic-domain assumption. The
// suffix is never treated as a closed action set or an exhaustive native route.
func SearchRelease(ctx context.Context, definition game.Definition, activity Activity, seed missionexplore.Seed, finding EventCheck, limits Limits) (SearchResult, error) {
	result := SearchResult{Scope: "bounded original-seed suffix reordering under listed source prerequisites; other input production assumed", Limits: []string{"At most twelve original suffix events, depth four, each occurrence once; lifecycle mutations excluded.", "No release witness is an unresolved continuation search, never proof of a whole-mission circular deadlock."}}
	if finding.EventIndex < 0 || finding.EventIndex >= len(seed.Events) {
		return result, fmt.Errorf("invalid candidate index")
	}
	for _, operation := range seed.Operations {
		if operation.BeforeEvent >= finding.EventIndex {
			result.Status = "unresolved-runtime-operation-reordering"
			result.Limits = append(result.Limits, "A recorded Drain or Reload at/after the branch point has no reviewed position in a reordered suffix; no altered branch was executed.")
			return result, nil
		}
	}
	if finding.EventIndex > limits.SearchDispatches || limits.SearchStates < 1 {
		result.Status = "bounded-search-frontier-unresolved"
		result.Limits = append(result.Limits, "The original prefix alone exceeds the replay budget.")
		return result, nil
	}
	options := []int{}
	for index := finding.EventIndex; index < len(seed.Events) && len(options) < 12; index++ {
		event := seed.Events[index].Event
		if event.Type == "strike.checkpoint.retry" || event.Type == "strike.observation.restarted" || event.Type == "player.respawned" || event.Type == "combat.report" || seed.Events[index].Error != "" {
			continue
		}
		options = append(options, index)
	}
	replay := func(path []int) (searchNode, error) {
		branch := seed
		branch.Definition = definition
		branch.Events = append([]missionexplore.RecordedEvent(nil), seed.Events[:finding.EventIndex]...)
		for _, index := range path {
			recorded := seed.Events[index]
			recorded.StateSHA256 = ""
			recorded.Commands = nil
			branch.Events = append(branch.Events, recorded)
		}
		// Preserve the original issuance time per input even though comparison
		// expectations are removed on reordered inputs.
		for position, index := range path {
			branch.Events[finding.EventIndex+position].Commands = seed.Events[index].Commands
		}
		current := newTracker(activity)
		node := searchNode{path: append([]int(nil), path...), tracker: current, state: seed.Initial.State}
		trial, err := missionexplore.ReplayBaseline(ctx, branch, func(step missionexplore.ReplayStep) { current.apply(activity, step); node.state = step.After.State })
		result.ReplayDispatches += trial.Dispatches
		if err != nil {
			return node, err
		}
		if len(trial.UnexpectedErrors) > 0 {
			return node, fmt.Errorf("reordered synthetic branch rejected: %v", trial.UnexpectedErrors)
		}
		return node, nil
	}
	initial, err := replay(nil)
	if err != nil {
		return result, err
	}
	nodes := []searchNode{initial}
	seen := map[string]bool{}
	for cursor := 0; cursor < len(nodes); cursor++ {
		if err := ctx.Err(); err != nil {
			return result, err
		}
		node := nodes[cursor]
		if node.tracker.gates[finding.GateID].state == "open" && !node.tracker.gates[finding.GateID].resetUnknown {
			for _, index := range node.path {
				result.ReleaseWitness = append(result.ReleaseWitness, seed.Events[index].Event.ID)
			}
			result.Status = "alternative-assumed-release-witness-found"
			result.States = len(nodes)
			return result, nil
		}
		if len(node.path) >= 4 {
			continue
		}
		for _, index := range options {
			if containsIndex(node.path, index) {
				continue
			}
			event := seed.Events[index].Event
			if sourceScope(event, node.state) == "foreign-scene-or-lifetime" {
				result.BlockedInputs++
				continue
			}
			blocked, unknown := false, false
			for _, gate := range activity.Gates {
				for _, rule := range gate.FarSideEvents {
					if !matchesEvent(rule, event, node.state) || !rule.RequiresOpen || rule.AlternateRoute {
						continue
					}
					if !qualifiedSpatial(rule) {
						unknown = true
						continue
					}
					if node.tracker.gates[gate.ID].resetUnknown {
						unknown = true
						continue
					}
					switch node.tracker.gates[gate.ID].state {
					case "closed":
						blocked = true
					case "unknown":
						unknown = true
					}
				}
			}
			if blocked {
				result.BlockedInputs++
				continue
			}
			if unknown {
				result.UnknownInputs++
				continue
			}
			cost := finding.EventIndex + len(node.path) + 1
			if len(nodes) >= limits.SearchStates || result.ReplayDispatches+cost > limits.SearchDispatches {
				result.Status = "bounded-search-frontier-unresolved"
				result.States = len(nodes)
				return result, nil
			}
			path := append(append([]int(nil), node.path...), index)
			next, err := replay(path)
			if err != nil {
				result.RejectedBranches++
				continue
			}
			key, _ := json.Marshal(struct {
				Path  []int
				State map[string]any
			}{path, next.state})
			if !seen[string(key)] {
				seen[string(key)] = true
				nodes = append(nodes, next)
			}
		}
	}
	result.States = len(nodes)
	result.Status = "no-release-in-selected-suffix;other-continuations-unresolved"
	return result, nil
}

func containsIndex(values []int, value int) bool {
	for _, candidate := range values {
		if candidate == value {
			return true
		}
	}
	return false
}
