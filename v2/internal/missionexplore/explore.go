// Package missionexplore runs bounded offline searches through the actual game
// JavaScript host. Its facts are mission state and delivered command intent;
// they do not establish that a client can reach a room or damage an actor.
package missionexplore

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

type Disposition string

const (
	Allowed Disposition = "allowed"
	Blocked Disposition = "blocked"
	Unknown Disposition = "unknown"
)

type Decision struct {
	Disposition Disposition `json:"disposition"`
	Reasons     []string    `json:"reasons,omitempty"`
}

// Action is an event, a durable reopen, an outbox delivery, or a logical-clock
// advance. Bind copies fields from the current mission state into event data.
// A duplicate resends the exact previous event, including its original ID/data.
type Action struct {
	ID            string            `json:"id"`
	Kind          string            `json:"kind"`
	Event         game.Event        `json:"event,omitempty"`
	Bind          map[string]string `json:"bind,omitempty"`
	DuplicateOf   string            `json:"duplicate_of,omitempty"`
	AdvanceMillis int64             `json:"advance_millis,omitempty"`
	MaxUses       int               `json:"max_uses,omitempty"`
	Finite        bool              `json:"finite,omitempty"`
	Evidence      []string          `json:"evidence,omitempty"`
	Observe       map[string]any    `json:"observe,omitempty"`
}

type View struct {
	Snapshot      game.Snapshot           `json:"snapshot"`
	NowUnixMilli  int64                   `json:"now_unix_milli"`
	Commands      map[string]game.Command `json:"commands"`
	CommandCounts map[string]int          `json:"command_counts"`
	Uses          map[string]int          `json:"uses"`
	Observations  map[string]any          `json:"observations"`
}

type Model struct {
	ID   string
	Goal string
	// ClosedActionSet applies only to the declared finite model, never to all
	// possible client actions. Without it, missing continuations are frontiers.
	ClosedActionSet bool
	Scope           string
	Definition      game.Definition
	Initial         []game.Event
	Actions         []Action
	Evaluate        func(View, Action) Decision
	Terminal        func(View) bool
	Invariant       func(View) error
}

type Limits struct {
	States           int `json:"states"`
	Transitions      int `json:"transitions"`
	Depth            int `json:"depth"`
	ReplayDispatches int `json:"replay_dispatches"`
}

type Witness struct {
	State string   `json:"state"`
	Path  []string `json:"path"`
	Phase any      `json:"phase,omitempty"`
}

type Result struct {
	Model              string         `json:"model"`
	Goal               string         `json:"goal"`
	Limits             Limits         `json:"limits"`
	States             int            `json:"states"`
	Transitions        int            `json:"transitions"`
	ReplayDispatches   int            `json:"replay_dispatches"`
	VMOpens            int            `json:"vm_opens"`
	SelfLoops          int            `json:"self_loops"`
	Blocked            map[string]int `json:"blocked"`
	Unknown            map[string]int `json:"unknown"`
	Frontiers          map[string]int `json:"frontiers"`
	TerminalStates     int            `json:"terminal_states"`
	Completion         *Witness       `json:"goal_witness,omitempty"`
	Trapped            []Witness      `json:"trapped_nonterminal,omitempty"`
	Unresolved         int            `json:"unresolved_nonterminal"`
	InvariantFailures  []string       `json:"invariant_failures,omitempty"`
	CompleteModelGraph bool           `json:"complete_model_graph"`
	Scope              string         `json:"scope"`
}

type node struct {
	store    *memoryStore
	view     View
	last     map[string]game.Event
	path     []string
	key      string
	out      []int
	open     bool
	terminal bool
	history  []Action
}

// Explore refuses unknown actions. A state is reported trapped only if it
// cannot reach either the goal or an unknown/bounded frontier. This prevents
// an exhausted search budget from masquerading as a proved soft lock.
func Explore(ctx context.Context, model Model, limits Limits) (Result, error) {
	if model.ID == "" || model.Terminal == nil || model.Evaluate == nil || limits.States < 1 || limits.Transitions < 1 || limits.Depth < 1 {
		return Result{}, fmt.Errorf("model identity, goal, feasibility evaluator and positive limits required")
	}
	if limits.ReplayDispatches == 0 {
		limits.ReplayDispatches = 100000
	}
	if limits.ReplayDispatches < len(model.Initial) {
		return Result{}, fmt.Errorf("initial prefix exceeds replay dispatch budget")
	}
	result := Result{Model: model.ID, Goal: model.Goal, Limits: limits,
		Blocked: map[string]int{}, Unknown: map[string]int{}, Frontiers: map[string]int{},
		Scope: "mission domain under declared action constraints; delivered commands are intent, not native effects"}
	if model.Scope != "" {
		result.Scope = model.Scope
	}
	initial, err := initialNode(ctx, model)
	if err != nil {
		return result, err
	}
	result.ReplayDispatches = len(model.Initial)
	result.VMOpens = 1
	nodes := []*node{initial}
	index := map[string]int{initial.key: 0}
	for cursor := 0; cursor < len(nodes); cursor++ {
		if err := ctx.Err(); err != nil {
			return result, err
		}
		n := nodes[cursor]
		n.terminal = model.Terminal(n.view)
		if model.Invariant != nil {
			if err := model.Invariant(n.view); err != nil {
				result.InvariantFailures = append(result.InvariantFailures, fmt.Sprintf("%s via %v: %v", n.key, n.path, err))
			}
		}
		if n.terminal {
			result.TerminalStates++
			if result.Completion == nil {
				w := witness(n)
				result.Completion = &w
			}
			continue
		}
		if !model.ClosedActionSet {
			n.open = true
			result.Frontiers["unmodeled_actions"]++
		}
		for _, action := range model.Actions {
			decision := model.Evaluate(n.view, action)
			switch decision.Disposition {
			case Blocked:
				result.Blocked[action.ID]++
				continue
			case Unknown:
				result.Unknown[action.ID]++
				n.open = true
				continue
			case Allowed:
			default:
				return result, fmt.Errorf("action %s has invalid disposition %q", action.ID, decision.Disposition)
			}
			if action.DuplicateOf != "" {
				if _, ok := n.last[action.DuplicateOf]; !ok {
					result.Blocked[action.ID]++
					continue
				}
			} else if action.MaxUses > 0 && n.view.Uses[action.ID] >= action.MaxUses {
				if !action.Finite {
					n.open = true
					result.Frontiers["action_repetition"]++
				}
				continue
			}
			if len(n.path) >= limits.Depth || result.Transitions >= limits.Transitions {
				n.open = true
				result.Frontiers["depth_or_transitions"]++
				continue
			}
			dispatchCost, openCost := replayCost(model, n, action)
			if result.ReplayDispatches+dispatchCost > limits.ReplayDispatches {
				n.open = true
				result.Frontiers["replay_dispatches"]++
				continue
			}
			next, err := apply(ctx, model, n, action)
			if err != nil {
				return result, fmt.Errorf("%s via %v: %w", action.ID, n.path, err)
			}
			result.Transitions++
			result.ReplayDispatches += dispatchCost
			result.VMOpens += openCost
			if prior, ok := index[next.key]; ok {
				n.out = append(n.out, prior)
				if prior == cursor {
					result.SelfLoops++
				}
				continue
			}
			if len(nodes) >= limits.States {
				n.open = true
				result.Frontiers["states"]++
				continue
			}
			n.out = append(n.out, len(nodes))
			index[next.key] = len(nodes)
			nodes = append(nodes, next)
		}
	}
	result.States = len(nodes)
	goalReachable, frontierReachable := reverseReachability(nodes)
	for id, n := range nodes {
		if n.terminal || goalReachable[id] {
			continue
		}
		if frontierReachable[id] {
			result.Unresolved++
		} else {
			result.Trapped = append(result.Trapped, witness(n))
		}
	}
	result.CompleteModelGraph = len(result.Unknown) == 0 && len(result.Frontiers) == 0
	return result, nil
}

func replayCost(model Model, n *node, action Action) (dispatches, opens int) {
	dispatches, opens = len(model.Initial), 1
	for _, step := range append(append([]Action(nil), n.history...), action) {
		if step.Kind == "event" || step.DuplicateOf != "" {
			dispatches++
		}
		if step.Kind == "reopen" {
			opens++
		}
	}
	return dispatches, opens
}

func reverseReachability(nodes []*node) ([]bool, []bool) {
	parents := make([][]int, len(nodes))
	var goals, frontiers []int
	for id, n := range nodes {
		for _, child := range n.out {
			parents[child] = append(parents[child], id)
		}
		if n.terminal {
			goals = append(goals, id)
		}
		if n.open {
			frontiers = append(frontiers, id)
		}
	}
	walk := func(queue []int) []bool {
		seen := make([]bool, len(nodes))
		for _, id := range queue {
			seen[id] = true
		}
		for cursor := 0; cursor < len(queue); cursor++ {
			for _, parent := range parents[queue[cursor]] {
				if !seen[parent] {
					seen[parent] = true
					queue = append(queue, parent)
				}
			}
		}
		return seen
	}
	return walk(goals), walk(frontiers)
}

func initialNode(ctx context.Context, model Model) (*node, error) {
	n, _, err := initialize(ctx, model)
	return n, err
}

func initialize(ctx context.Context, model Model) (*node, *game.Instance, error) {
	n := &node{store: newMemoryStore(), last: map[string]game.Event{}, view: View{
		NowUnixMilli: 1700000000000, Commands: map[string]game.Command{}, CommandCounts: map[string]int{}, Uses: map[string]int{}, Observations: map[string]any{}}}
	run, err := open(ctx, model.Definition, n)
	if err != nil {
		return nil, nil, err
	}
	for _, event := range model.Initial {
		if err := run.Dispatch(ctx, event); err != nil {
			return nil, nil, err
		}
	}
	n.view.Snapshot = run.Snapshot()
	n.key, err = nodeKey(n)
	return n, run, err
}

func open(ctx context.Context, definition game.Definition, n *node) (*game.Instance, error) {
	return game.OpenDefinitionWithClock(ctx, "offline-exploration", "guardian", definition, n.store,
		func() time.Time { return time.UnixMilli(n.view.NowUnixMilli) })
}

func apply(ctx context.Context, model Model, prior *node, action Action) (*node, error) {
	// A fresh VM replays the whole branch continuously. Cloning only a durable
	// snapshot before every edge would silently reset closure-local JavaScript
	// state and make every transition an unrequested reconnect.
	n, run, err := initialize(ctx, model)
	if err != nil {
		return nil, err
	}
	for _, previous := range prior.history {
		run, err = execute(ctx, model.Definition, n, run, previous)
		if err != nil {
			return nil, err
		}
	}
	run, err = execute(ctx, model.Definition, n, run, action)
	if err != nil {
		return nil, err
	}
	n.view.Snapshot = run.Snapshot()
	n.key, err = nodeKey(n)
	return n, err
}

func execute(ctx context.Context, definition game.Definition, n *node, run *game.Instance, action Action) (*game.Instance, error) {
	priorView := copyJSON(n.view)
	var err error
	if action.DuplicateOf != "" {
		event, exists := n.last[action.DuplicateOf]
		if !exists {
			return nil, fmt.Errorf("duplicate source %s has no prior event", action.DuplicateOf)
		}
		seen, lookupErr := run.EventSeen(ctx, event.ID)
		if lookupErr != nil {
			return nil, lookupErr
		}
		if !seen {
			return nil, fmt.Errorf("duplicate source has no durable receipt")
		}
		err = run.Dispatch(ctx, event)
		// The receipt guard returns before a handler runs, so the replay history
		// may omit this edge without conflating distinct closure state.
	} else {
		n.view.Uses[action.ID]++
		switch action.Kind {
		case "event":
			event := copyJSON(action.Event)
			event.ID = fmt.Sprintf("%s/%d", action.ID, n.view.Uses[action.ID])
			if event.Data == nil {
				event.Data = map[string]any{}
			}
			for field, binding := range action.Bind {
				value, ok := bindingValue(priorView, binding)
				if !ok {
					return nil, fmt.Errorf("missing binding %s", binding)
				}
				event.Data[field] = value
			}
			n.last[action.ID] = event
			err = run.Dispatch(ctx, event)
		case "reopen":
			run, err = open(ctx, definition, n)
		case "deliver":
			err = run.Drain(ctx, func(command game.Command) error {
				key := command.Type + "/" + command.Objective
				n.view.Commands[key] = command
				n.view.CommandCounts[key]++
				return nil
			})
		case "advance":
			if action.AdvanceMillis <= 0 {
				return nil, fmt.Errorf("positive clock advance required")
			}
			n.view.NowUnixMilli += action.AdvanceMillis
		case "observe":
			if len(action.Evidence) == 0 {
				return nil, fmt.Errorf("observation requires a declared fixture witness")
			}
			for key, value := range action.Observe {
				n.view.Observations[key] = value
			}
		default:
			return nil, fmt.Errorf("unknown action kind %q", action.Kind)
		}
		n.history = append(n.history, action)
	}
	if err != nil {
		return nil, err
	}
	n.view.Snapshot = run.Snapshot()
	n.path = append(n.path, action.ID)
	return run, nil
}

func bindingValue(view View, binding string) (any, bool) {
	switch binding {
	case "$now":
		return view.NowUnixMilli, true
	case "$sequence":
		return view.Snapshot.Revision + 1, true
	case "$nextEpoch":
		v, ok := view.Snapshot.State["sceneEpoch"].(float64)
		return v + 1, ok
	default:
		v, ok := view.Snapshot.State[binding]
		return v, ok
	}
}

func nodeKey(n *node) (string, error) {
	// The small Seen cache is incidental. Durable receipts, exact
	// pending order/IDs/times, generations, deadlines, logical time and remaining
	// action budgets are retained. No mission-specific state key is discarded.
	var receipts []string
	for id := range n.store.receipts {
		receipts = append(receipts, id)
	}
	sort.Strings(receipts)
	payload := struct {
		State         map[string]any
		Pending       []game.Command
		Receipts      []string
		Now           int64
		Commands      map[string]game.Command
		CommandCounts map[string]int
		Uses          map[string]int
		Last          map[string]game.Event
		Revision      uint64
		History       []Action
		Observations  map[string]any
	}{n.view.Snapshot.State, n.view.Snapshot.Pending, receipts, n.view.NowUnixMilli,
		n.view.Commands, n.view.CommandCounts, n.view.Uses, n.last, n.view.Snapshot.Revision, n.history, n.view.Observations}
	b, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:]), nil
}

func witness(n *node) Witness {
	return Witness{State: n.key, Path: append([]string(nil), n.path...), Phase: n.view.Snapshot.State["phase"]}
}

func copyJSON[T any](value T) T {
	b, err := json.Marshal(value)
	if err != nil {
		panic(err)
	}
	var copied T
	if err := json.Unmarshal(b, &copied); err != nil {
		panic(err)
	}
	return copied
}
