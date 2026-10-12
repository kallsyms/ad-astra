package game_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

type definitionStore struct {
	state    []byte
	receipts map[string]uint64
}

func (s *definitionStore) LoadGameState(context.Context, string) ([]byte, error) {
	return append([]byte(nil), s.state...), nil
}
func (s *definitionStore) CommitGameState(_ context.Context, _ string, revision uint64, state, _ []byte, processedIDs ...string) error {
	var current game.Snapshot
	if len(s.state) > 0 {
		if err := json.Unmarshal(s.state, &current); err != nil {
			return err
		}
	}
	if current.Revision != revision {
		return errors.New("revision conflict")
	}
	if s.receipts == nil {
		s.receipts = make(map[string]uint64)
	}
	for _, id := range processedIDs {
		if s.receipts[id] == 0 {
			s.receipts[id] = revision + 1
		}
	}
	s.state = append([]byte(nil), state...)
	return nil
}

func sampleDefinition(body string) game.Definition {
	return game.Definition{
		Activity: "test-mission",
		Source:   `(function(ctx){ctx.on("advance",function(){ctx.state.phase="advanced";` + body + `});})`,
		Commands: []game.CommandCapability{
			{Type: "objective.activate", Names: []string{"network", "array"}},
			{Type: "activity.xp", Names: []string{"combat"}, MinAmount: 1, MaxAmount: 55},
		},
	}
}

func TestCancelledDeadlineStaysCancelledAfterRestore(t *testing.T) {
	store := &definitionStore{}
	definition := game.Definition{Activity: "timer-test", Source: `(function(ctx) {
        ctx.on("arm", function(event) {
            ctx.state.phase = "playing";
            ctx.state.fired = ctx.state.fired || 0;
            ctx.state.deadline = event.deadline;
        });
        ctx.on("cancel", function() { delete ctx.state.deadline; });
        ctx.on("tick", function(event) {
            if (ctx.state.deadline !== undefined && event.now >= ctx.state.deadline) {
                ctx.state.fired++;
                delete ctx.state.deadline;
            }
        });
    })`}
	open := func() *game.Instance {
		t.Helper()
		instance, err := game.OpenDefinition(t.Context(), "timer", "owner", definition, store)
		if err != nil {
			t.Fatal(err)
		}
		return instance
	}
	instance := open()
	dispatch := func(id, kind string, data map[string]any) {
		t.Helper()
		if err := instance.Dispatch(t.Context(), game.Event{ID: id, Type: kind, Data: data}); err != nil {
			t.Fatal(err)
		}
	}
	dispatch("arm-first", "arm", map[string]any{"deadline": 100})
	dispatch("cancel-first", "cancel", nil)
	instance = open()
	dispatch("late-tick", "tick", map[string]any{"now": 200})
	state := instance.Snapshot().State
	if state["fired"] != float64(0) || state["phase"] != "playing" {
		t.Fatalf("canceled timer fired or unrelated progress was lost: %+v", state)
	}
	dispatch("arm-second", "arm", map[string]any{"deadline": 300})
	dispatch("due-tick", "tick", map[string]any{"now": 300})
	instance = open()
	dispatch("later-tick", "tick", map[string]any{"now": 400})
	if got := instance.Snapshot().State["fired"]; got != float64(1) {
		t.Fatalf("rearmed timer did not fire exactly once: %v", got)
	}
}

func TestDefinitionDurableNamedCommands(t *testing.T) {
	ctx := context.Background()
	store := &definitionStore{}
	d := sampleDefinition(`ctx.emit("objective.activate",{id:"network"});ctx.emit("activity.xp",{id:"combat",amount:35});`)
	open := func(def game.Definition) *game.Instance {
		t.Helper()
		i, err := game.OpenDefinition(ctx, "one", "owner", def, store)
		if err != nil {
			t.Fatal(err)
		}
		return i
	}
	i := open(d)
	event := game.Event{ID: "advance/1", Type: "advance"}
	if err := i.Dispatch(ctx, event); err != nil {
		t.Fatal(err)
	}
	if err := i.Drain(ctx, func(game.Command) error { return errors.New("offline") }); err == nil {
		t.Fatal("failed delivery not retained")
	}
	i = open(d)
	before := i.Snapshot()
	if before.DefinitionHash == "" || len(before.Pending) != 2 || before.Pending[1].Amount != 35 {
		t.Fatal(before)
	}
	if err := i.Dispatch(ctx, event); err != nil || !reflect.DeepEqual(before, i.Snapshot()) {
		t.Fatal("retry changed durable state", err)
	}
	var commands []game.Command
	if err := i.Drain(ctx, func(c game.Command) error { commands = append(commands, c); return nil }); err != nil {
		t.Fatal(err)
	}
	if commands[0].ID != "advance/1/0" || commands[1].ID != "advance/1/1" || len(open(d).Snapshot().Pending) != 0 {
		t.Fatal(commands)
	}
	// Declaration order/grouping is not a change in authority.
	d.Commands = []game.CommandCapability{d.Commands[1], {Type: "objective.activate", Names: []string{"array"}}, {Type: "objective.activate", Names: []string{"network"}}}
	if open(d).Snapshot().DefinitionHash != before.DefinitionHash {
		t.Fatal("equivalent declarations changed identity")
	}
	d.Commands[0].MaxAmount = 200
	if _, err := game.OpenDefinition(ctx, "one", "owner", d, store); err == nil {
		t.Fatal("changed authority reopened existing instance")
	}
}

func TestDefinitionRejectsCommandsAtomically(t *testing.T) {
	for _, expression := range []string{
		`ctx.emit("wire.send",{id:"network"})`,
		`ctx.emit("objective.activate",{id:"unknown"})`,
		`ctx.emit("objective.complete",{id:"network"})`,
		`ctx.emit("objective.activate",{id:"network",payload:"arbitrary bytes"})`,
		`ctx.emit("objective.activate",{id:"network",amount:0})`,
		`ctx.emit("objective.activate",{id:12})`,
		`ctx.emit("objective.activate",{})`,
		`ctx.emit("objective.activate",null)`,
		`ctx.emit("objective.activate",{id:"network"},"extra")`,
		`ctx.emit("activity.xp",{id:"combat",amount:56})`,
		`ctx.emit("activity.xp",{id:"combat",amount:0})`,
		`ctx.emit("activity.xp",{id:"combat",amount:-1})`,
		`ctx.emit("activity.xp",{id:"combat",amount:1.5})`,
		`ctx.emit("activity.xp",{id:"combat",amount:"35"})`,
		`ctx.emit("activity.xp",{id:"combat",amount:true})`,
		`ctx.emit("activity.xp",{id:"combat",amount:NaN})`,
		`ctx.emit("activity.xp",{id:"combat",amount:Infinity})`,
		`ctx.emit("activity.xp",{id:"combat"})`,
		`for(var n=0;n<16;n++)ctx.emit("objective.activate",{id:"network"})`,
	} {
		t.Run(expression, func(t *testing.T) {
			ctx := context.Background()
			// One valid command precedes each failure. Neither it nor the
			// script's state mutation may escape the failed transaction.
			d := sampleDefinition(`ctx.emit("objective.activate",{id:"network"});` + expression)
			i, err := game.OpenDefinition(ctx, "one", "owner", d, nil)
			if err != nil {
				t.Fatal(err)
			}
			before := i.Snapshot()
			if err := i.Dispatch(ctx, game.Event{ID: "bad", Type: "advance"}); err == nil {
				t.Fatal("invalid command accepted")
			}
			if !reflect.DeepEqual(before, i.Snapshot()) {
				t.Fatal("failed handler committed partial state or outbox")
			}
		})
	}
}

func TestDefinitionValidation(t *testing.T) {
	for name, capability := range map[string]game.CommandCapability{
		"unknown operation": {Type: "wire.send", Names: []string{"network"}},
		"wildcard":          {Type: "objective.activate", Names: []string{"*"}},
		"empty name":        {Type: "objective.activate", Names: []string{""}},
		"no names":          {Type: "objective.activate"},
		"duplicate":         {Type: "objective.activate", Names: []string{"network", "network"}},
		"non XP amount":     {Type: "objective.activate", Names: []string{"network"}, MaxAmount: 5},
		"unbounded XP":      {Type: "activity.xp", Names: []string{"combat"}},
		"large XP":          {Type: "activity.xp", Names: []string{"combat"}, MinAmount: 1, MaxAmount: 251},
		"inverted XP":       {Type: "activity.xp", Names: []string{"combat"}, MinAmount: 10, MaxAmount: 5},
	} {
		t.Run(name, func(t *testing.T) {
			d := sampleDefinition("")
			d.Commands = []game.CommandCapability{capability}
			if _, err := game.OpenDefinition(context.Background(), "one", "owner", d, nil); err == nil {
				t.Fatal("invalid definition accepted")
			}
		})
	}
}

func TestDefinitionBossXPRequiresExplicitBound(t *testing.T) {
	for _, limit := range []int32{55, 200, 250} {
		for _, amount := range []int32{250, 251} {
			t.Run(fmt.Sprintf("limit%d/amount%d", limit, amount), func(t *testing.T) {
				d := sampleDefinition(fmt.Sprintf(`ctx.emit("activity.xp",{id:"combat",amount:%d});`, amount))
				d.Commands[1].MaxAmount = limit
				i, err := game.OpenDefinition(context.Background(), "one", "owner", d, nil)
				if err != nil {
					t.Fatal(err)
				}
				before := i.Snapshot()
				err = i.Dispatch(context.Background(), game.Event{ID: "boss", Type: "advance"})
				if amount <= limit {
					if err != nil || len(i.Snapshot().Pending) != 1 || i.Snapshot().Pending[0].Amount != amount {
						t.Fatal("explicit boss bound rejected", err)
					}
				} else if err == nil || !reflect.DeepEqual(before, i.Snapshot()) {
					t.Fatal("XP escaped declared bound or committed partial state", err)
				}
			})
		}
	}
}

func TestDefinitionAuthorityIsImmutableAndActivityScoped(t *testing.T) {
	ctx := context.Background()
	d := sampleDefinition(`ctx.emit("objective.activate",{id:"network"});`)
	i, err := game.OpenDefinition(ctx, "one", "owner", d, nil)
	if err != nil {
		t.Fatal(err)
	}
	d.Commands[0].Names[0] = "intruder"
	if err := i.Dispatch(ctx, game.Event{ID: "advance", Type: "advance"}); err != nil {
		t.Fatal("caller mutation changed running authority", err)
	}
	d.Activity = "other-mission"
	other, err := game.OpenDefinition(ctx, "two", "owner", d, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := other.Dispatch(ctx, game.Event{ID: "advance", Type: "advance"}); err == nil {
		t.Fatal("operation leaked between mission definitions")
	}
	if err := i.Reload(ctx, sampleDefinition(`ctx.emit("objective.activate",{id:"intruder"});`).Source); err != nil {
		t.Fatal(err)
	}
	if err := i.Dispatch(ctx, game.Event{ID: "after-reload", Type: "advance"}); err == nil {
		t.Fatal("reload expanded authority")
	}
}

func TestDefinitionRevalidatesPersistedOutbox(t *testing.T) {
	ctx := context.Background()
	d := sampleDefinition(`ctx.emit("objective.activate",{id:"network"});`)
	store := &definitionStore{}
	i, err := game.OpenDefinition(ctx, "one", "owner", d, store)
	if err != nil {
		t.Fatal(err)
	}
	if err := i.Dispatch(ctx, game.Event{ID: "advance", Type: "advance"}); err != nil {
		t.Fatal(err)
	}
	snapshot := i.Snapshot()
	snapshot.Pending[0].Objective = "undeclared"
	store.state, _ = json.Marshal(snapshot)
	if _, err := game.OpenDefinition(ctx, "one", "owner", d, store); err == nil {
		t.Fatal("unvalidated persisted command accepted")
	}
}

func TestDefinitionRestoresOnlyAdmittedActivityVariant(t *testing.T) {
	ctx := context.Background()
	store := &definitionStore{}
	definition := sampleDefinition(`ctx.emit("objective.activate",{id:"network"});`)
	definition.ActivityHash = 0x10203040
	instance, err := game.OpenDefinition(ctx, "variant", "owner", definition, store)
	if err != nil {
		t.Fatal(err)
	}
	if err := instance.Dispatch(ctx, game.Event{ID: "advance", Type: "advance"}); err != nil {
		t.Fatal(err)
	}
	before := instance.Snapshot()
	for _, wrongHash := range []uint32{0, 0x10203041} {
		other := definition
		other.ActivityHash = wrongHash
		if _, err := game.OpenDefinition(ctx, "variant", "owner", other, store); err == nil {
			t.Fatalf("reopened as different activity %08x", wrongHash)
		}
	}
	restored, err := game.OpenDefinition(ctx, "variant", "owner", definition, store)
	if err != nil || !reflect.DeepEqual(before, restored.Snapshot()) {
		t.Fatal("variant or outbox changed across restore", err)
	}
}

func TestBuiltinLegacySnapshotUpgrade(t *testing.T) {
	ctx := context.Background()
	store := &definitionStore{}
	i, err := game.Open(ctx, "one", "owner", "restoration", game.RestorationScript, store)
	if err != nil {
		t.Fatal(err)
	}
	snapshot := i.Snapshot()
	snapshot.DefinitionHash = ""
	store.state, _ = json.Marshal(snapshot)
	d, _ := game.BuiltinDefinition("restoration")
	if _, err := game.OpenDefinition(ctx, "one", "owner", d, store); err == nil {
		t.Fatal("explicit definition silently adopted legacy authority")
	}
	i, err = game.Open(ctx, "one", "owner", "restoration", game.RestorationScript, store)
	if err != nil {
		t.Fatal(err)
	}
	if err := i.Dispatch(ctx, game.Event{ID: "ready", Type: "activity.ready"}); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(store.state, &snapshot); err != nil || snapshot.DefinitionHash == "" {
		t.Fatal("legacy snapshot did not upgrade", err)
	}
	// The old common allowance no longer lets unrelated missions invoke
	// Restoration's crash-site effects.
	for _, activity := range []string{"dark-within", "guardian-intro", "city-arrival"} {
		source := sampleDefinition(`ctx.emit("objective.complete",{id:"crash_site"});`).Source
		i, err := game.Open(ctx, fmt.Sprintf("other/%s", activity), "owner", activity, source, nil)
		if err != nil {
			t.Fatal(err)
		}
		if err := i.Dispatch(ctx, game.Event{ID: "advance", Type: "advance"}); err == nil {
			t.Fatalf("%s inherited Restoration authority", activity)
		}
	}
}

func (s *definitionStore) GameEventSeen(_ context.Context, _, eventID string, revision uint64) (bool, error) {
	seen := s.receipts[eventID]
	return seen != 0 && seen <= revision, nil
}
