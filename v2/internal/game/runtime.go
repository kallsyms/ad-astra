// Package game owns serial, durable mission state independently of BAP sockets.
package game

import (
	"context"
	"crypto/sha256"
	_ "embed"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"
	"sync"
	"sync/atomic"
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

const (
	recentEventCacheSize = 256
	maxCompiledPrograms  = 512
	maxSafeJSInteger     = 9007199254740991
	maxMigrations        = 256
	maxRequiredModules   = 64
	maxRequireDepth      = 16
)

type programCacheKey struct {
	name string
	hash [32]byte
}

var compiledPrograms = struct {
	mu       sync.RWMutex
	programs map[programCacheKey]*goja.Program
	order    []programCacheKey
}{
	programs: make(map[programCacheKey]*goja.Program),
}

func compileScriptProgram(source string) (*goja.Program, error) {
	return compileNamedScriptProgram("mission.js", source)
}

func compileNamedScriptProgram(name, source string) (*goja.Program, error) {
	key := programCacheKey{name: name, hash: sha256.Sum256([]byte(source))}
	compiledPrograms.mu.RLock()
	prog, ok := compiledPrograms.programs[key]
	compiledPrograms.mu.RUnlock()
	if ok {
		return prog, nil
	}
	prog, err := goja.Compile(name, source, false)
	if err != nil {
		return nil, err
	}
	compiledPrograms.mu.Lock()
	defer compiledPrograms.mu.Unlock()
	if existing, ok := compiledPrograms.programs[key]; ok {
		return existing, nil
	}
	if len(compiledPrograms.order) >= maxCompiledPrograms {
		oldest := compiledPrograms.order[0]
		compiledPrograms.order = compiledPrograms.order[1:]
		delete(compiledPrograms.programs, oldest)
	}
	compiledPrograms.programs[key] = prog
	compiledPrograms.order = append(compiledPrograms.order, key)
	return prog, nil
}

type Snapshot struct {
	ID             string          `json:"instance_id"`
	Activity       string          `json:"activity"`
	ActivityHash   uint32          `json:"activity_hash,omitempty"`
	Owner          string          `json:"owner"`
	ScriptHash     string          `json:"script_hash"`
	DefinitionHash string          `json:"definition_hash,omitempty"`
	StateVersion   int             `json:"state_version,omitempty"`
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

// boundRuntime holds a self-contained Goja VM and its bound callbacks so
// reloads can compile, bind, and migrate state on a scratch VM before swapping.
type boundRuntime struct {
	vm            *goja.Runtime
	host          *goja.Object
	handlers      map[string][]goja.Callable
	emitted       []Command
	jsonParse     goja.Callable
	targetVersion int
	versionSet    bool
	migrations    map[int]goja.Callable
	migrating     bool
	moduleCache   map[string]goja.Value
	moduleStack   map[string]bool
}

type Instance struct {
	mu      sync.Mutex
	drainMu sync.Mutex
	*boundRuntime
	snapshot   Snapshot
	store      Store
	source     string
	authority  atomic.Pointer[commandAuthority]
	legacySeen []string
	memorySeen map[string]bool
	now        func() time.Time
	// bindErr is the last bind failure. A partially bound VM would commit
	// events that no handler processed, so Dispatch rebinds or refuses them.
	bindErr error
}

func (i *Instance) setAuthority(a commandAuthority) {
	copyAuth := a
	i.authority.Store(&copyAuth)
}

func (i *Instance) currentAuthority() commandAuthority {
	if p := i.authority.Load(); p != nil {
		return *p
	}
	return nil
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
		store: store, source: definition.Source, now: now,
		snapshot: Snapshot{
			ID: id, Owner: owner, Activity: definition.Activity, ActivityHash: definition.ActivityHash,
			ScriptHash: hash, DefinitionHash: definitionHash,
			State: map[string]any{"phase": "loading"}, Seen: map[string]bool{},
		},
	}
	i.setAuthority(authority)
	restoredFromStore := false
	if store != nil {
		b, err := store.LoadGameState(ctx, id)
		if err != nil {
			return nil, err
		}
		if len(b) > 0 {
			restoredFromStore = true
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
	scratch, err := compileAndBind(definition.Source, i.snapshot, authority)
	if err != nil {
		return nil, err
	}
	if !restoredFromStore {
		i.snapshot.StateVersion = scratch.targetVersion
		i.boundRuntime = scratch
		return i, nil
	}
	if scratch.targetVersion < i.snapshot.StateVersion {
		return nil, fmt.Errorf("cannot downgrade mission state from version %d to %d", i.snapshot.StateVersion, scratch.targetVersion)
	}
	// With unchanged identity and command capabilities, deploy a new binder
	// (and run any required state migrations) atomically while retaining state,
	// pending command IDs and durable receipts. Failed compilation, migration,
	// or a competing revision leaves the stored instance intact.
	if i.snapshot.ScriptHash != hash || scratch.targetVersion > i.snapshot.StateVersion {
		next := clone(i.snapshot)
		if scratch.targetVersion > next.StateVersion {
			migrated, err := runMigrations(scratch, next.State, next.StateVersion)
			if err != nil {
				return nil, err
			}
			next.State = migrated
			next.StateVersion = scratch.targetVersion
		}
		next.ScriptHash = hash
		next.DefinitionHash = definitionHash
		event := Event{
			ID:   fmt.Sprintf("script.reload/%d/%s", i.snapshot.Revision+1, hash[:12]),
			Type: "script.reloaded",
		}
		if err := i.save(ctx, next, event); err != nil {
			return nil, err
		}
	}
	i.boundRuntime = scratch
	return i, nil
}

func parseSafeNonNegativeInt(v goja.Value, label string) (int, error) {
	if v == nil || goja.IsUndefined(v) || goja.IsNull(v) {
		return 0, fmt.Errorf("%s must be a non-negative integer", label)
	}
	switch v.Export().(type) {
	case int64, float64:
	default:
		return 0, fmt.Errorf("%s must be a non-negative integer", label)
	}
	f := v.ToFloat()
	if math.IsNaN(f) || math.IsInf(f, 0) || f != math.Trunc(f) || f < 0 || f > maxSafeJSInteger || f > float64(math.MaxInt32) {
		return 0, fmt.Errorf("%s must be a safe non-negative integer", label)
	}
	return int(f), nil
}

func rethrowGojaError(vm *goja.Runtime, err error) {
	var interrupted *goja.InterruptedError
	if errors.As(err, &interrupted) {
		panic(interrupted)
	}
	var exception *goja.Exception
	if errors.As(err, &exception) {
		panic(exception)
	}
	panic(vm.NewTypeError(err.Error()))
}

// compileAndBind builds an isolated scratch boundRuntime without mutating any
// live Instance fields.
func compileAndBind(source string, snapshot Snapshot, authority commandAuthority) (*boundRuntime, error) {
	prog, err := compileScriptProgram(source)
	if err != nil {
		return nil, err
	}
	rt := &boundRuntime{
		vm:          goja.New(),
		handlers:    make(map[string][]goja.Callable),
		migrations:  make(map[int]goja.Callable),
		moduleCache: make(map[string]goja.Value),
		moduleStack: make(map[string]bool),
	}
	rt.vm.SetMaxCallStackSize(128)
	rt.vm.SetTimeSource(func() time.Time { return time.Unix(0, 0) })
	rt.vm.SetRandSource(func() float64 { return 0 })

	jsonVal := rt.vm.Get("JSON")
	if jsonVal == nil || goja.IsUndefined(jsonVal) || goja.IsNull(jsonVal) {
		return nil, fmt.Errorf("JSON global unavailable")
	}
	jsonObj := jsonVal.ToObject(rt.vm)
	jsonParse, ok := goja.AssertFunction(jsonObj.Get("parse"))
	if !ok {
		return nil, fmt.Errorf("JSON.parse unavailable")
	}
	rt.jsonParse = jsonParse

	rt.host = rt.vm.NewObject()
	// The immutable launch owner also anchors legacy personal counters when a
	// retained snapshot predates participant accounting. The first reporter may
	// be a guest and must never inherit the original owner's earned statistics.
	if err := rt.host.DefineDataProperty("owner", rt.vm.ToValue(snapshot.Owner), goja.FLAG_FALSE, goja.FLAG_FALSE, goja.FLAG_TRUE); err != nil {
		return nil, err
	}
	// Mission policy can choose a deterministic encounter branch without
	// wall-clock randomness or exposing account identity. The instance ID stays
	// unchanged across script reloads, transport replacement and checkpoint retry.
	seedHash := sha256.Sum256([]byte(snapshot.ID))
	seed := binary.BigEndian.Uint32(seedHash[:4])
	if err := rt.host.DefineDataProperty("seed", rt.vm.ToValue(seed), goja.FLAG_FALSE, goja.FLAG_FALSE, goja.FLAG_TRUE); err != nil {
		return nil, err
	}
	if err := rt.host.Set("on", func(call goja.FunctionCall) goja.Value {
		name := call.Argument(0).String()
		fn, ok := goja.AssertFunction(call.Argument(1))
		if !ok || len(rt.handlers[name]) >= 32 {
			panic(rt.vm.NewTypeError("invalid handler"))
		}
		rt.handlers[name] = append(rt.handlers[name], fn)
		return goja.Undefined()
	}); err != nil {
		return nil, err
	}
	if err := rt.host.Set("version", func(call goja.FunctionCall) goja.Value {
		if len(call.Arguments) != 1 {
			panic(rt.vm.NewTypeError("version requires one integer argument"))
		}
		v, err := parseSafeNonNegativeInt(call.Argument(0), "state version")
		if err != nil {
			panic(rt.vm.NewTypeError(err.Error()))
		}
		if rt.versionSet && rt.targetVersion != v {
			panic(rt.vm.NewTypeError("state version already declared"))
		}
		rt.targetVersion = v
		rt.versionSet = true
		return goja.Undefined()
	}); err != nil {
		return nil, err
	}
	if err := rt.host.Set("migrate", func(call goja.FunctionCall) goja.Value {
		if len(call.Arguments) != 2 {
			panic(rt.vm.NewTypeError("migrate requires (fromVersion, fn)"))
		}
		from, err := parseSafeNonNegativeInt(call.Argument(0), "migration fromVersion")
		if err != nil {
			panic(rt.vm.NewTypeError(err.Error()))
		}
		fn, ok := goja.AssertFunction(call.Argument(1))
		if !ok {
			panic(rt.vm.NewTypeError("migrate handler must be a function"))
		}
		if _, exists := rt.migrations[from]; exists {
			panic(rt.vm.NewTypeError(fmt.Sprintf("duplicate migration for version %d", from)))
		}
		if len(rt.migrations) >= maxMigrations {
			panic(rt.vm.NewTypeError("migration limit exceeded"))
		}
		rt.migrations[from] = fn
		return goja.Undefined()
	}); err != nil {
		return nil, err
	}
	if err := rt.host.Set("require", func(call goja.FunctionCall) goja.Value {
		if len(call.Arguments) != 1 {
			panic(rt.vm.NewTypeError("require expects one module filename"))
		}
		raw, ok := call.Argument(0).Export().(string)
		if !ok || raw == "" {
			panic(rt.vm.NewTypeError("require expects a non-empty string filename"))
		}
		if err := validateScriptFilename(raw); err != nil {
			panic(rt.vm.NewTypeError(err.Error()))
		}
		filename := raw
		if !strings.HasSuffix(filename, ".js") {
			filename += ".js"
			if err := validateScriptFilename(filename); err != nil {
				panic(rt.vm.NewTypeError(err.Error()))
			}
		}
		if cached, ok := rt.moduleCache[filename]; ok {
			return cached
		}
		if rt.moduleStack[filename] {
			panic(rt.vm.NewTypeError(fmt.Sprintf("cyclic require %q", filename)))
		}
		if len(rt.moduleStack) >= maxRequireDepth {
			panic(rt.vm.NewTypeError("require depth limit exceeded"))
		}
		if len(rt.moduleCache) >= maxRequiredModules {
			panic(rt.vm.NewTypeError("require module limit exceeded"))
		}
		src, err := LoadScript(filename)
		if err != nil {
			panic(rt.vm.NewTypeError(fmt.Sprintf("require %q: %v", filename, err)))
		}
		wrapped := "(function(exports, module, require, ctx) {\n" + src + "\n})"
		modProg, err := compileNamedScriptProgram("require:"+filename, wrapped)
		if err != nil {
			panic(rt.vm.NewTypeError(fmt.Sprintf("require %q: %v", filename, err)))
		}
		rt.moduleStack[filename] = true
		defer delete(rt.moduleStack, filename)

		val, err := rt.vm.RunProgram(modProg)
		if err != nil {
			rethrowGojaError(rt.vm, err)
		}
		fn, ok := goja.AssertFunction(val)
		if !ok {
			panic(rt.vm.NewTypeError(fmt.Sprintf("require %q: invalid module wrapper", filename)))
		}
		exportsObj := rt.vm.NewObject()
		moduleObj := rt.vm.NewObject()
		if err := moduleObj.Set("exports", exportsObj); err != nil {
			panic(rt.vm.NewTypeError(err.Error()))
		}
		ret, err := fn(exportsObj, exportsObj, moduleObj, rt.host.Get("require"), rt.host)
		if err != nil {
			rethrowGojaError(rt.vm, err)
		}
		exported := moduleObj.Get("exports")
		if ret != nil && !goja.IsUndefined(ret) {
			exported = ret
		}
		rt.moduleCache[filename] = exported
		return exported
	}); err != nil {
		return nil, err
	}
	if err := rt.host.Set("emit", func(call goja.FunctionCall) goja.Value {
		if rt.migrating {
			panic(rt.vm.NewTypeError("cannot emit commands during state migration"))
		}
		kind, ok := call.Argument(0).Export().(string)
		payload, object := call.Argument(1).(*goja.Object)
		if !ok || !object || len(call.Arguments) != 2 || len(rt.emitted) >= 16 {
			panic(rt.vm.NewTypeError("unsupported command"))
		}
		for _, key := range payload.GetOwnPropertyNames() {
			if key != "id" && !(kind == "activity.xp" && (key == "amount" || key == "participant")) && !(kind == "encounter.activate" && key == "deadlineUnixMilli") {
				panic(rt.vm.NewTypeError("unsupported command field"))
			}
		}
		id := payload.Get("id")
		if id == nil {
			panic(rt.vm.NewTypeError("command id required"))
		}
		name, ok := id.Export().(string)
		if !ok {
			panic(rt.vm.NewTypeError("command id must be a string"))
		}
		command := Command{Type: kind, Objective: name}
		if participant := payload.Get("participant"); participant != nil {
			value, ok := participant.Export().(string)
			if !ok || value == "" || len(value) > 512 {
				panic(rt.vm.NewTypeError("command participant must be a bounded identity"))
			}
			command.Participant = value
		}
		if deadline := payload.Get("deadlineUnixMilli"); deadline != nil {
			switch deadline.Export().(type) {
			case int64, float64:
			default:
				panic(rt.vm.NewTypeError("command deadline must be an integer"))
			}
			value := deadline.ToFloat()
			if math.IsNaN(value) || math.IsInf(value, 0) || value != math.Trunc(value) || value <= 0 || value > maxSafeJSInteger {
				panic(rt.vm.NewTypeError("command deadline must be a safe positive integer"))
			}
			command.DeadlineUnixMilli = int64(value)
		}
		if kind == "activity.xp" {
			amount := payload.Get("amount")
			if amount == nil {
				panic(rt.vm.NewTypeError("command amount required"))
			}
			switch amount.Export().(type) {
			case int64, float64:
			default:
				panic(rt.vm.NewTypeError("command amount must be an integer"))
			}
			value := amount.ToFloat()
			if math.IsNaN(value) || math.IsInf(value, 0) || value != math.Trunc(value) || value < 1 || value > 250 {
				panic(rt.vm.NewTypeError("command amount must be a bounded integer"))
			}
			command.Amount = int32(value)
		}
		if err := authority.validate(command); err != nil {
			panic(rt.vm.NewTypeError(err.Error()))
		}
		rt.emitted = append(rt.emitted, command)
		return goja.Undefined()
	}); err != nil {
		return nil, err
	}
	err = boundedVM(rt.vm, func() error {
		v, err := rt.vm.RunProgram(prog)
		if err != nil {
			return err
		}
		bind, ok := goja.AssertFunction(v)
		if !ok {
			return fmt.Errorf("script must return a binder")
		}
		_, err = bind(goja.Undefined(), rt.host)
		return err
	})
	if err != nil {
		return nil, err
	}
	rt.emitted = nil
	return rt, nil
}

func runMigrations(rt *boundRuntime, state map[string]any, fromVersion int) (map[string]any, error) {
	if rt.targetVersion < fromVersion {
		return nil, fmt.Errorf("cannot downgrade mission state from version %d to %d", fromVersion, rt.targetVersion)
	}
	if rt.targetVersion == fromVersion {
		return state, nil
	}
	for v := fromVersion; v < rt.targetVersion; v++ {
		if _, ok := rt.migrations[v]; !ok {
			return nil, fmt.Errorf("missing state migration from version %d to %d", v, v+1)
		}
	}
	current := state
	if current == nil {
		current = map[string]any{}
	}
	rt.migrating = true
	defer func() { rt.migrating = false }()
	err := boundedVM(rt.vm, func() error {
		for v := fromVersion; v < rt.targetVersion; v++ {
			fn := rt.migrations[v]
			stateJSON, err := json.Marshal(current)
			if err != nil {
				return fmt.Errorf("marshal state for migration v%d->v%d: %w", v, v+1, err)
			}
			stateVal, err := rt.jsonParse(goja.Undefined(), rt.vm.ToValue(string(stateJSON)))
			if err != nil {
				return fmt.Errorf("parse state for migration v%d->v%d: %w", v, v+1, err)
			}
			ret, err := fn(goja.Undefined(), stateVal)
			if err != nil {
				return fmt.Errorf("migration v%d->v%d: %w", v, v+1, err)
			}
			outVal := stateVal
			if ret != nil && !goja.IsUndefined(ret) {
				outVal = ret
			}
			b, err := json.Marshal(outVal.Export())
			if err != nil {
				return fmt.Errorf("export state from migration v%d->v%d: %w", v, v+1, err)
			}
			var updated map[string]any
			if err := json.Unmarshal(b, &updated); err != nil {
				return fmt.Errorf("decode state from migration v%d->v%d: %w", v, v+1, err)
			}
			if updated == nil {
				return fmt.Errorf("migration v%d->v%d: mission state must be an object", v, v+1)
			}
			current = updated
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return current, nil
}

func (i *Instance) bind() (err error) {
	defer func() { i.bindErr = err }()
	rt, err := compileAndBind(i.source, i.snapshot, i.currentAuthority())
	if err != nil {
		return err
	}
	i.boundRuntime = rt
	return nil
}

func boundedVM(vm *goja.Runtime, run func() error) error {
	done := make(chan struct{})
	timer := time.AfterFunc(100*time.Millisecond, func() { vm.Interrupt("mission script deadline"); close(done) })
	err := run()
	if !timer.Stop() {
		<-done
	}
	vm.ClearInterrupt()
	return err
}

func (i *Instance) bounded(run func() error) error {
	return boundedVM(i.vm, run)
}

func clone[T any](v T) T               { b, _ := json.Marshal(v); var out T; _ = json.Unmarshal(b, &out); return out }
func (i *Instance) Snapshot() Snapshot { i.mu.Lock(); defer i.mu.Unlock(); return clone(i.snapshot) }

// Authorizes reports whether a command is within this instance's declared
// capabilities, including amount bounds. Delivery uses it to recheck durable
// pending commands against the same definition that admitted them. Reading the
// current authority is lock-free, so this is safe inside Drain's callback.
func (i *Instance) Authorizes(c Command) error {
	return i.currentAuthority().validate(c)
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
	stateJSON, err := json.Marshal(next.State)
	if err != nil {
		return err
	}
	eventJSON, err := json.Marshal(event.Data)
	if err != nil {
		return err
	}
	err = i.bounded(func() error {
		state, err := i.jsonParse(goja.Undefined(), i.vm.ToValue(string(stateJSON)))
		if err != nil {
			return err
		}
		if err = i.host.Set("state", state); err != nil {
			return err
		}
		data, err := i.jsonParse(goja.Undefined(), i.vm.ToValue(string(eventJSON)))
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

// ReloadDefinition atomically compiles, binds, migrates state, validates pending
// commands, persists, and swaps a live mission instance to a new Definition.
// On any failure, the live VM, authority, and persisted snapshot remain untouched.
func (i *Instance) ReloadDefinition(ctx context.Context, definition Definition) error {
	i.mu.Lock()
	defer i.mu.Unlock()
	if definition.Activity != i.snapshot.Activity || definition.ActivityHash != i.snapshot.ActivityHash {
		return fmt.Errorf("instance identity mismatch: have %q (%#x), got %q (%#x)",
			i.snapshot.Activity, i.snapshot.ActivityHash, definition.Activity, definition.ActivityHash)
	}
	authority, definitionHash, err := compileDefinition(definition)
	if err != nil {
		return err
	}
	return i.reloadLocked(ctx, definition.Source, authority, definitionHash, false)
}

// Reload replaces handlers while retaining Go state and existing command
// authority. Scripts may declare ctx.version(n) and ctx.migrate(v, fn) to
// migrate live state forward atomically.
func (i *Instance) Reload(ctx context.Context, source string) error {
	i.mu.Lock()
	defer i.mu.Unlock()
	if source == "" {
		return fmt.Errorf("invalid mission source")
	}
	return i.reloadLocked(ctx, source, i.currentAuthority(), i.snapshot.DefinitionHash, true)
}

func (i *Instance) reloadLocked(ctx context.Context, source string, newAuthority commandAuthority, newDefinitionHash string, forceSave bool) error {
	scratch, err := compileAndBind(source, i.snapshot, newAuthority)
	if err != nil {
		return err
	}
	next := clone(i.snapshot)
	if scratch.targetVersion < next.StateVersion {
		return fmt.Errorf("cannot downgrade mission state from version %d to %d", next.StateVersion, scratch.targetVersion)
	}
	if scratch.targetVersion > next.StateVersion {
		migrated, err := runMigrations(scratch, next.State, next.StateVersion)
		if err != nil {
			return err
		}
		next.State = migrated
		next.StateVersion = scratch.targetVersion
	}
	for _, command := range next.Pending {
		if err := newAuthority.validate(command); err != nil {
			return fmt.Errorf("pending command incompatible with reloaded definition: %w", err)
		}
	}
	sum := sha256.Sum256([]byte(source))
	newHash := hex.EncodeToString(sum[:])
	next.ScriptHash = newHash
	next.DefinitionHash = newDefinitionHash

	changed := next.ScriptHash != i.snapshot.ScriptHash ||
		next.DefinitionHash != i.snapshot.DefinitionHash ||
		next.StateVersion != i.snapshot.StateVersion
	if changed || forceSave {
		event := Event{
			ID:   fmt.Sprintf("script.reload/%d/%s", i.snapshot.Revision+1, newHash[:12]),
			Type: "script.reloaded",
		}
		if err := i.save(ctx, next, event); err != nil {
			return err
		}
	}
	i.source = source
	i.setAuthority(newAuthority)
	i.boundRuntime = scratch
	i.bindErr = nil
	return nil
}
