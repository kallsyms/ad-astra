// Package game owns serial, durable mission state independently of BAP sockets.
package game

import (
	"context"
	"crypto/sha256"
	_ "embed"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"sync"
	"time"

	"github.com/dop251/goja"
)

//go:embed scripts/restoration.js
var restorationSource string

var RestorationScript = AuthoredStrikeScript(restorationSource)

//go:embed scripts/dark_within.js
var darkWithinSource string

var DarkWithinScript = missionCommonScript(darkWithinSource)

//go:embed scripts/guardian.js
var guardianSource string

var GuardianScript = missionCommonScript(guardianSource)

type Event struct {
	ID   string         `json:"event_id"`
	Type string         `json:"type"`
	Data map[string]any `json:"data"`
}
type Command struct {
	ID                string `json:"command_id"`
	Type              string `json:"type"`
	Objective         string `json:"objective"`
	Amount            int32  `json:"amount,omitempty"`
	Participant       string `json:"participant,omitempty"`
	DeadlineUnixMilli int64  `json:"deadline_unix_milli,omitempty"`
	IssuedAtUnixMilli int64  `json:"issued_at_unix_milli,omitempty"`
}

const recentEventCacheSize = 256

type Snapshot struct {
	ID             string          `json:"instance_id"`
	Activity       string          `json:"activity"`
	ActivityHash   uint32          `json:"activity_hash,omitempty"`
	Owner          string          `json:"owner"`
	ScriptHash     string          `json:"script_hash"`
	DefinitionHash string          `json:"definition_hash,omitempty"`
	Revision       uint64          `json:"revision"`
	State          map[string]any  `json:"state"`
	Seen           map[string]bool `json:"seen"`
	Pending        []Command       `json:"pending"`
}

// Commit must atomically compare the revision, save state and append the event.
// Pending commands are an outbox in the same snapshot/transaction. Processed
// event IDs must be recorded atomically with the state; old IDs remain queryable
// after eviction from the snapshot cache.
type Store interface {
	LoadGameState(context.Context, string) ([]byte, error)
	CommitGameState(context.Context, string, uint64, []byte, []byte, ...string) error
	GameEventSeen(context.Context, string, string, uint64) (bool, error)
}

// CreateUnscriptedActivity records launch ownership for world rewards even when
// the destination has no mission script. It uses the same durable identity and
// creation receipt as scripted activities, without creating a JavaScript VM.
func CreateUnscriptedActivity(ctx context.Context, id, owner, activity string, store Store) error {
	return CreateUnscriptedActivityWithHash(ctx, id, owner, activity, 0, store)
}

// CreateUnscriptedActivityWithHash preserves the selected installed activity
// identity for factual quest decisions made by an unscripted destination.
func CreateUnscriptedActivityWithHash(ctx context.Context, id, owner, activity string, activityHash uint32, store Store) error {
	if store == nil {
		return nil
	}
	snapshot := Snapshot{ID: id, Owner: owner, Activity: activity, ActivityHash: activityHash, Revision: 1,
		State: map[string]any{"phase": "active"}, Seen: map[string]bool{"created": true}}
	state, err := json.Marshal(snapshot)
	if err != nil {
		return err
	}
	event, err := json.Marshal(Event{ID: "created", Type: "activity.created"})
	if err != nil {
		return err
	}
	return store.CommitGameState(ctx, id, 0, state, event, "created")
}

type Instance struct {
	mu         sync.Mutex
	drainMu    sync.Mutex
	snapshot   Snapshot
	store      Store
	source     string
	vm         *goja.Runtime
	host       *goja.Object
	handlers   map[string][]goja.Callable
	emitted    []Command
	authority  commandAuthority
	legacySeen []string
	memorySeen map[string]bool
	now        func() time.Time
	// bindErr is the last bind failure. A partially bound VM would commit
	// events that no handler processed, so Dispatch rebinds or refuses them.
	bindErr error
}

// Open preserves the existing activity API using trusted built-in capabilities.
// New adapters should use OpenDefinition to declare their own named operations.
func Open(ctx context.Context, id, owner, activity, source string, store Store) (*Instance, error) {
	d, ok := BuiltinDefinition(activity)
	if !ok {
		return nil, fmt.Errorf("unknown mission definition %q", activity)
	}
	d.Source = source
	return openDefinition(ctx, id, owner, d, store, true, time.Now)
}

// OpenDefinition binds a script to an immutable, per-activity command authority.
// Changing that authority requires an explicit migration or a fresh instance.
func OpenDefinition(ctx context.Context, id, owner string, definition Definition, store Store) (*Instance, error) {
	return OpenDefinitionWithClock(ctx, id, owner, definition, store, time.Now)
}

// OpenDefinitionWithClock supplies the command issue clock. Event timestamps and
// mission timers remain explicit event data; JavaScript's fixed epoch is
// unchanged. Offline replay can therefore retain exact outbox timestamps without
// substituting a different mission implementation.
func OpenDefinitionWithClock(ctx context.Context, id, owner string, definition Definition, store Store, now func() time.Time) (*Instance, error) {
	if now == nil {
		return nil, fmt.Errorf("mission command clock required")
	}
	return openDefinition(ctx, id, owner, definition, store, false, now)
}

func openDefinition(ctx context.Context, id, owner string, definition Definition, store Store, legacy bool, now func() time.Time) (*Instance, error) {
	authority, definitionHash, err := compileDefinition(definition)
	if err != nil {
		return nil, err
	}
	sum := sha256.Sum256([]byte(definition.Source))
	hash := hex.EncodeToString(sum[:])
	i := &Instance{
		store: store, source: definition.Source, authority: authority, now: now,
		snapshot: Snapshot{
			ID: id, Owner: owner, Activity: definition.Activity, ActivityHash: definition.ActivityHash,
			ScriptHash: hash, DefinitionHash: definitionHash,
			State: map[string]any{"phase": "loading"}, Seen: map[string]bool{},
		},
	}
	if store != nil {
		b, err := store.LoadGameState(ctx, id)
		if err != nil {
			return nil, err
		}
		if len(b) > 0 {
			var restored Snapshot
			if err = json.Unmarshal(b, &restored); err != nil {
				return nil, err
			}
			i.snapshot = restored
			if i.snapshot.ID != id || i.snapshot.State == nil || i.snapshot.Seen == nil || i.snapshot.Owner != owner || i.snapshot.Activity != definition.Activity || i.snapshot.ActivityHash != definition.ActivityHash {
				return nil, fmt.Errorf("instance identity or script version mismatch")
			}
			if i.snapshot.DefinitionHash != definitionHash && !(legacy && i.snapshot.DefinitionHash == "") {
				return nil, fmt.Errorf("instance command capability version mismatch")
			}
			for _, command := range i.snapshot.Pending {
				if err := authority.validate(command); err != nil {
					return nil, fmt.Errorf("invalid persisted command: %w", err)
				}
			}
			// Old built-in snapshots are upgraded on their next atomic save.
			i.snapshot.DefinitionHash = definitionHash
		}
	}
	// Old snapshots carry the entire dedupe history. Move it to durable
	// receipts on the next successful commit, without losing it on failure.
	if store != nil {
		for id, seen := range i.snapshot.Seen {
			if seen {
				i.legacySeen = append(i.legacySeen, id)
			}
		}
	} else {
		i.memorySeen = make(map[string]bool)
	}
	if err := i.bind(); err != nil {
		return nil, err
	}
	// With unchanged identity and command capabilities, deploy a new binder
	// atomically while retaining state, pending command IDs and durable receipts.
	// Failed compilation or a competing revision leaves the stored instance intact.
	if i.snapshot.ScriptHash != hash {
		if err := i.Reload(ctx, definition.Source); err != nil {
			return nil, err
		}
	}
	return i, nil
}
func (i *Instance) bind() (err error) {
	defer func() { i.bindErr = err }()
	i.vm = goja.New()
	i.vm.SetMaxCallStackSize(128)
	i.vm.SetTimeSource(func() time.Time { return time.Unix(0, 0) })
	i.vm.SetRandSource(func() float64 { return 0 })
	i.handlers = make(map[string][]goja.Callable)
	i.host = i.vm.NewObject()
	// The immutable launch owner also anchors legacy personal counters when a
	// retained snapshot predates participant accounting. The first reporter may
	// be a guest and must never inherit the original owner's earned statistics.
	if err := i.host.DefineDataProperty("owner", i.vm.ToValue(i.snapshot.Owner), goja.FLAG_FALSE, goja.FLAG_FALSE, goja.FLAG_TRUE); err != nil {
		return err
	}
	// Mission policy can choose a deterministic encounter branch without
	// wall-clock randomness or exposing account identity. The instance ID stays
	// unchanged across script reloads, transport replacement and checkpoint retry.
	seedHash := sha256.Sum256([]byte(i.snapshot.ID))
	seed := binary.BigEndian.Uint32(seedHash[:4])
	if err := i.host.DefineDataProperty("seed", i.vm.ToValue(seed), goja.FLAG_FALSE, goja.FLAG_FALSE, goja.FLAG_TRUE); err != nil {
		return err
	}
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
		kind, ok := call.Argument(0).Export().(string)
		payload, object := call.Argument(1).(*goja.Object)
		if !ok || !object || len(call.Arguments) != 2 || len(i.emitted) >= 16 {
			panic(i.vm.NewTypeError("unsupported command"))
		}
		for _, key := range payload.GetOwnPropertyNames() {
			if key != "id" && !(kind == "activity.xp" && (key == "amount" || key == "participant")) && !(kind == "encounter.activate" && key == "deadlineUnixMilli") {
				panic(i.vm.NewTypeError("unsupported command field"))
			}
		}
		id := payload.Get("id")
		if id == nil {
			panic(i.vm.NewTypeError("command id required"))
		}
		name, ok := id.Export().(string)
		if !ok {
			panic(i.vm.NewTypeError("command id must be a string"))
		}
		command := Command{Type: kind, Objective: name}
		if participant := payload.Get("participant"); participant != nil {
			value, ok := participant.Export().(string)
			if !ok || value == "" || len(value) > 512 {
				panic(i.vm.NewTypeError("command participant must be a bounded identity"))
			}
			command.Participant = value
		}
		if deadline := payload.Get("deadlineUnixMilli"); deadline != nil {
			switch deadline.Export().(type) {
			case int64, float64:
			default:
				panic(i.vm.NewTypeError("command deadline must be an integer"))
			}
			value := deadline.ToFloat()
			if math.IsNaN(value) || math.IsInf(value, 0) || value != math.Trunc(value) || value <= 0 || value > 9007199254740991 {
				panic(i.vm.NewTypeError("command deadline must be a safe positive integer"))
			}
			command.DeadlineUnixMilli = int64(value)
		}
		if kind == "activity.xp" {
			amount := payload.Get("amount")
			if amount == nil {
				panic(i.vm.NewTypeError("command amount required"))
			}
			switch amount.Export().(type) {
			case int64, float64:
			default:
				panic(i.vm.NewTypeError("command amount must be an integer"))
			}
			value := amount.ToFloat()
			if math.IsNaN(value) || math.IsInf(value, 0) || value != math.Trunc(value) || value < 1 || value > 250 {
				panic(i.vm.NewTypeError("command amount must be a bounded integer"))
			}
			command.Amount = int32(value)
		}
		if err := i.authority.validate(command); err != nil {
			panic(i.vm.NewTypeError(err.Error()))
		}
		i.emitted = append(i.emitted, command)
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

// Authorizes reports whether a command is within this instance's declared
// capabilities, including amount bounds. Delivery uses it to recheck durable
// pending commands against the same definition that admitted them. The
// authority is fixed at construction, so this is safe inside Drain's callback.
func (i *Instance) Authorizes(c Command) error {
	return i.authority.validate(c)
}

// EventSeen reads this instance's receipt authority without dispatching an event
// or changing its state. Older receipts remain authoritative after the small
// snapshot cache rolls over, including in instances without a durable store.
func (i *Instance) EventSeen(ctx context.Context, id string) (bool, error) {
	i.mu.Lock()
	defer i.mu.Unlock()
	if id == "" || len(id) > 256 {
		return false, fmt.Errorf("event identity required")
	}
	return i.eventSeenLocked(ctx, id)
}

func (i *Instance) eventSeenLocked(ctx context.Context, id string) (bool, error) {
	if i.snapshot.Seen[id] || i.memorySeen[id] {
		return true, nil
	}
	if i.store != nil {
		return i.store.GameEventSeen(ctx, i.snapshot.ID, id, i.snapshot.Revision)
	}
	return false, nil
}

func (i *Instance) save(ctx context.Context, next Snapshot, event Event, processedIDs ...string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	next.Revision = i.snapshot.Revision + 1
	// Seen is a small diagnostic cache; durable receipts (or the in-memory
	// instance's receipt set) retain older IDs independently of state size.
	if len(next.Seen) > recentEventCacheSize {
		next.Seen = make(map[string]bool)
		for _, id := range processedIDs {
			next.Seen[id] = true
		}
	}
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
		receipts := append([]string(nil), i.legacySeen...)
		receipts = append(receipts, processedIDs...)
		if err = i.store.CommitGameState(ctx, next.ID, i.snapshot.Revision, b, e, receipts...); err != nil {
			return err
		}
	}
	i.legacySeen = nil
	if i.store == nil {
		for _, id := range processedIDs {
			i.memorySeen[id] = true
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
	seen, err := i.eventSeenLocked(ctx, event.ID)
	if err != nil {
		return err
	}
	if seen {
		return nil
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if i.bindErr != nil {
		if err := i.bind(); err != nil {
			return fmt.Errorf("mission script unavailable: %w", err)
		}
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
		// The script exports the whole next state. Decoding into the old map
		// would retain deleted properties, resurrecting canceled deadlines and
		// other retired state on the next event or restart.
		var updatedState map[string]any
		if err := json.Unmarshal(b, &updatedState); err != nil {
			return err
		}
		if updatedState == nil {
			return fmt.Errorf("mission state must be an object")
		}
		next.State = updatedState
		return nil
	})
	if err != nil {
		_ = i.bind()
		return fmt.Errorf("mission handler: %w", err)
	}
	issuedAt := i.now().UnixMilli()
	for n, c := range i.emitted {
		c.IssuedAtUnixMilli = issuedAt
		c.ID = fmt.Sprintf("%s/%d", event.ID, n)
		next.Pending = append(next.Pending, c)
	}
	next.Seen[event.ID] = true
	if err = i.save(ctx, next, event, event.ID); err != nil {
		_ = i.bind()
		return err
	}
	return nil
}

// Drain retains a failed command. Network delivery is at-least-once: protocol
// adapters must project idempotent state, never award inventory from these rows.
// apply runs without holding i.mu so callbacks and concurrent callers may safely
// inspect Snapshot or Dispatch new events while delivery I/O is in flight.
func (i *Instance) Drain(ctx context.Context, apply func(Command) error) error {
	i.drainMu.Lock()
	defer i.drainMu.Unlock()
	for {
		i.mu.Lock()
		if len(i.snapshot.Pending) == 0 {
			i.mu.Unlock()
			return nil
		}
		c := i.snapshot.Pending[0]
		i.mu.Unlock()

		if err := apply(c); err != nil {
			return err
		}

		i.mu.Lock()
		if len(i.snapshot.Pending) == 0 || i.snapshot.Pending[0].ID != c.ID {
			i.mu.Unlock()
			continue
		}
		next := clone(i.snapshot)
		next.Pending = next.Pending[1:]
		err := i.save(ctx, next, Event{ID: c.ID, Type: "command.delivered"})
		i.mu.Unlock()
		if err != nil {
			return err
		}
	}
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
