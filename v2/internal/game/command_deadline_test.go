package game_test

import (
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestEncounterCommandRetainsDeadlineAcrossDelayedDelivery(t *testing.T) {
	definition := game.Definition{Activity: "deadline", Source: `(function(ctx) {
        ctx.on("start", function(event) {
            ctx.emit("encounter.activate", {id: "attack", deadlineUnixMilli: event.deadline});
        });
        ctx.on("reset", function() { ctx.state.deadline = 0; });
    })`, Commands: []game.CommandCapability{{Type: "encounter.activate", Names: []string{"attack"}}}}
	store := &definitionStore{}
	open := func() *game.Instance {
		t.Helper()
		g, err := game.OpenDefinition(t.Context(), "delayed", "owner", definition, store)
		if err != nil {
			t.Fatal(err)
		}
		return g
	}
	g := open()
	for _, event := range []game.Event{
		{ID: "start", Type: "start", Data: map[string]any{"deadline": int64(1700000010000)}},
		{ID: "reset", Type: "reset"},
	} {
		if err := g.Dispatch(t.Context(), event); err != nil {
			t.Fatal(err)
		}
	}
	g = open()
	if err := g.Drain(t.Context(), func(command game.Command) error {
		if command.DeadlineUnixMilli != 1700000010000 {
			t.Fatal("queued timer borrowed newer state deadline", command)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

func TestEncounterCommandRejectsInvalidDeadline(t *testing.T) {
	for _, deadline := range []any{-1, 0, 1.5, float64(9007199254740992), "1700000010000", true} {
		definition := game.Definition{Activity: "deadline", Source: `(function(ctx) {
            ctx.on("start", function(event) { ctx.emit("encounter.activate", {id: "attack", deadlineUnixMilli: event.deadline}); });
        })`, Commands: []game.CommandCapability{{Type: "encounter.activate", Names: []string{"attack"}}}}
		g, err := game.OpenDefinition(t.Context(), "invalid", "owner", definition, nil)
		if err != nil {
			t.Fatal(err)
		}
		if err := g.Dispatch(t.Context(), game.Event{ID: "start", Type: "start", Data: map[string]any{"deadline": deadline}}); err == nil {
			t.Fatalf("accepted invalid deadline %v", deadline)
		}
		if len(g.Snapshot().Pending) != 0 {
			t.Fatal("invalid timer escaped transaction")
		}
	}
}
