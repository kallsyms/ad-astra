// Package game owns serial, durable mission state independently of BAP sockets.
package game

import (
	"context"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/dop251/goja"
)

//go:embed scripts/restoration.js
var RestorationScript string

//go:embed scripts/dark_within.js
var DarkWithinScript string

//go:embed scripts/guardian.js
var GuardianScript string

type Event struct {
	ID   string         `json:"event_id"`
	Type string         `json:"type"`
	Data map[string]any `json:"data"`
}
type Command struct {
	ID        string `json:"command_id"`
	Type      string `json:"type"`
	Objective string `json:"objective"`
	Amount    int32  `json:"amount,omitempty"`
}
type Snapshot struct {
	ID         string          `json:"instance_id"`
	Activity   string          `json:"activity"`
	Owner      string          `json:"owner"`
	ScriptHash string          `json:"script_hash"`
	Revision   uint64          `json:"revision"`
	State      map[string]any  `json:"state"`
	Seen       map[string]bool `json:"seen"`
	Pending    []Command       `json:"pending"`
}

// Commit must atomically compare the revision, save state and append the event.
// pending commands are an outbox in the same snapshot/transaction.
type Store interface {
	LoadGameState(context.Context, string) ([]byte, error)
	CommitGameState(context.Context, string, uint64, []byte, []byte) error
}
type Instance struct {
	mu       sync.Mutex
	snapshot Snapshot
	store    Store
	source   string
	vm       *goja.Runtime
	host     *goja.Object
	handlers map[string][]goja.Callable
	emitted  []Command
}

func Open(ctx context.Context, id, owner, activity, source string, store Store) (*Instance, error) {
	sum := sha256.Sum256([]byte(source))
	hash := hex.EncodeToString(sum[:])
	i := &Instance{store: store, source: source, snapshot: Snapshot{ID: id, Owner: owner, Activity: activity, ScriptHash: hash, State: map[string]any{"phase": "loading"}, Seen: map[string]bool{}}}
	if store != nil {
		b, err := store.LoadGameState(ctx, id)
		if err != nil {
			return nil, err
		}
		if len(b) > 0 {
			if err = json.Unmarshal(b, &i.snapshot); err != nil {
				return nil, err
			}
			if i.snapshot.ID != id || i.snapshot.State == nil || i.snapshot.Seen == nil || i.snapshot.ScriptHash != hash || i.snapshot.Owner != owner || i.snapshot.Activity != activity {
				return nil, fmt.Errorf("instance identity or script version mismatch")
			}
		}
	}
	if err := i.bind(); err != nil {
		return nil, err
	}
	return i, nil
}
func (i *Instance) bind() error {
	i.vm = goja.New()
	i.vm.SetMaxCallStackSize(128)
	i.vm.SetTimeSource(func() time.Time { return time.Unix(0, 0) })
	i.vm.SetRandSource(func() float64 { return 0 })
	i.handlers = make(map[string][]goja.Callable)
	i.host = i.vm.NewObject()
	if err := i.host.Set("on", func(call goja.FunctionCall) goja.Value {
		name := call.Argument(0).String()
		fn, ok := goja.AssertFunction(call.Argument(1))
		if !ok || len(i.handlers[name]) >= 32 {
			panic(i.vm.NewTypeError("invalid handler"))
		}
		i.handlers[name] = append(i.handlers[name], fn)
		return goja.Undefined()
	}); err != nil {
		return err
	}
	if err := i.host.Set("emit", func(call goja.FunctionCall) goja.Value {
		kind := call.Argument(0).String()
		o := call.Argument(1).ToObject(i.vm).Get("id").String()
		supported := kind == "objective.complete" && o == "crash_site" || kind == "objective.activate" && o == "access_cosmodrome_network" || kind == "activity.stats" && o == "current"
		if i.snapshot.Activity == "dark-within" && kind == "encounter.activate" {
			switch o {
			case "dark_lunar_47", "dark_lunar_48", "dark_lunar_49", "dark_lunar_50", "dark_lunar_51", "dark_lunar_52", "dark_lunar_53", "dark_lunar_54", "dark_lunar_55":
				supported = true
			}
		}
		if i.snapshot.Activity == "dark-within" {
			supported = supported || kind == "objective.activate" && (o == "dark_reach_skywatch" || o == "dark_deploy_ghost" || o == "dark_enter_hive" || o == "dark_clear_hive")
			supported = supported || kind == "objective.complete" && o == "dark_hive"
			supported = supported || (kind == "activity.complete" || kind == "activity.results") && o == "dark_within"
		}
		if i.snapshot.Activity == "guardian-intro" && kind == "guardian.effect" {
			supported = o == "ship-ready" || o == "ship-results"
		}
		amount := int64(0)
		if (i.snapshot.Activity == "dark-within" || i.snapshot.Activity == "guardian-intro") && kind == "activity.xp" && o == "combat" {
			amount = call.Argument(1).ToObject(i.vm).Get("amount").ToInteger()
			supported = amount > 0 && amount <= 200
		}
		if !supported || len(i.emitted) >= 16 {
			panic(i.vm.NewTypeError("unsupported command"))
		}
		i.emitted = append(i.emitted, Command{Type: kind, Objective: o, Amount: int32(amount)})
		return goja.Undefined()
	}); err != nil {
		return err
	}
	return i.bounded(func() error {
		v, err := i.vm.RunString(i.source)
		if err != nil {
			return err
		}
		bind, ok := goja.AssertFunction(v)
		if !ok {
			return fmt.Errorf("script must return a binder")
		}
		_, err = bind(goja.Undefined(), i.host)
		return err
	})
}
func (i *Instance) bounded(run func() error) error {
	done := make(chan struct{})
	timer := time.AfterFunc(100*time.Millisecond, func() { i.vm.Interrupt("mission script deadline"); close(done) })
	err := run()
	if !timer.Stop() {
		<-done
	}
	i.vm.ClearInterrupt()
	return err
}
func clone[T any](v T) T               { b, _ := json.Marshal(v); var out T; _ = json.Unmarshal(b, &out); return out }
func (i *Instance) Snapshot() Snapshot { i.mu.Lock(); defer i.mu.Unlock(); return clone(i.snapshot) }
func (i *Instance) save(ctx context.Context, next Snapshot, event Event) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	next.Revision = i.snapshot.Revision + 1
	b, err := json.Marshal(next)
	if err != nil {
		return err
	}
	if len(b) > 1<<20 {
		return fmt.Errorf("mission state exceeds limit")
	}
	if i.store != nil {
		e, err := json.Marshal(event)
		if err != nil {
			return err
		}
		if err = i.store.CommitGameState(ctx, next.ID, i.snapshot.Revision, b, e); err != nil {
			return err
		}
	}
	i.snapshot = next
	return nil
}
func (i *Instance) Dispatch(ctx context.Context, event Event) error {
	i.mu.Lock()
	defer i.mu.Unlock()
	if event.ID == "" || len(event.ID) > 256 {
		return fmt.Errorf("event identity required")
	}
	if i.snapshot.Seen[event.ID] {
		return nil
	}
	if len(i.snapshot.Seen) >= 8192 {
		return fmt.Errorf("mission event limit reached")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	next := clone(i.snapshot)
	i.emitted = nil
	// JSON copies prevent scripts from retaining references to authoritative Go maps.
	stateJSON, _ := json.Marshal(next.State)
	eventJSON, err := json.Marshal(event.Data)
	if err != nil {
		return err
	}
	err = i.bounded(func() error {
		state, err := i.vm.RunString("(" + string(stateJSON) + ")")
		if err != nil {
			return err
		}
		if err = i.host.Set("state", state); err != nil {
			return err
		}
		data, err := i.vm.RunString("(" + string(eventJSON) + ")")
		if err != nil {
			return err
		}
		for _, fn := range i.handlers[event.Type] {
			if _, err = fn(goja.Undefined(), data); err != nil {
				return err
			}
		}
		value := i.host.Get("state").Export()
		b, err := json.Marshal(value)
		if err != nil {
			return err
		}
		if err := json.Unmarshal(b, &next.State); err != nil {
			return err
		}
		if next.State == nil {
			return fmt.Errorf("mission state must be an object")
		}
		return nil
	})
	if err != nil {
		_ = i.bind()
		return fmt.Errorf("mission handler: %w", err)
	}
	for n, c := range i.emitted {
		c.ID = fmt.Sprintf("%s/%d", event.ID, n)
		next.Pending = append(next.Pending, c)
	}
	next.Seen[event.ID] = true
	if err = i.save(ctx, next, event); err != nil {
		_ = i.bind()
		return err
	}
	return nil
}

// Drain retains a failed command. Network delivery is at-least-once: protocol
// adapters must project idempotent state, never award inventory from these rows.
func (i *Instance) Drain(ctx context.Context, apply func(Command) error) error {
	i.mu.Lock()
	defer i.mu.Unlock()
	for len(i.snapshot.Pending) > 0 {
		c := i.snapshot.Pending[0]
		if err := apply(c); err != nil {
			return err
		}
		next := clone(i.snapshot)
		next.Pending = next.Pending[1:]
		if err := i.save(ctx, next, Event{ID: c.ID, Type: "command.delivered"}); err != nil {
			return err
		}
	}
	return nil
}

// Reload replaces handlers while retaining Go state. API/state schema changes
// require an explicit migration outside this initial API.
func (i *Instance) Reload(ctx context.Context, source string) error {
	i.mu.Lock()
	defer i.mu.Unlock()
	old := i.source
	i.source = source
	if err := i.bind(); err != nil {
		i.source = old
		_ = i.bind()
		return err
	}
	next := clone(i.snapshot)
	sum := sha256.Sum256([]byte(source))
	next.ScriptHash = hex.EncodeToString(sum[:])
	if err := i.save(ctx, next, Event{Type: "script.reloaded"}); err != nil {
		i.source = old
		_ = i.bind()
		return err
	}
	return nil
}
