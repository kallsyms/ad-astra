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

func presentationDefinition() game.Definition {
	return game.AuthoredStrikeDefinition(game.Definition{
		Activity: "presentation-test",
		Commands: []game.CommandCapability{{Type: "encounter.activate", Names: []string{"presentation/scan", "presentation/exit"}}},
		Source: game.AuthoredStrikeScript(`(function(ctx) {
            ctx.on("initialize", function() {
                AuthoredStrikeCommon.initialize(ctx.state);
                AuthoredStrikeCommon.enterScene(ctx.state, "room");
            });
            ctx.on("cue", function(event) {
                if (!AuthoredStrikeCommon.accept(ctx.state, event)) return;
                AuthoredStrikeCommon.presentation(ctx, event.name);
            });
            ctx.on("retry", function() { AuthoredStrikeCommon.retry(ctx.state); });
            ctx.on("reconnect", function() { AuthoredStrikeCommon.restartObservations(ctx.state); });
            ctx.on("cross", function() { AuthoredStrikeCommon.enterScene(ctx.state, "exit"); });
        })`),
	})
}

func presentationEvent(instance *game.Instance, id, name string) game.Event {
	state := instance.Snapshot().State
	return game.Event{ID: id, Type: "cue", Data: map[string]any{
		"name": name, "scene": state["scene"], "epoch": state["sceneEpoch"], "observationEpoch": state["observationEpoch"],
	}}
}

func TestAuthoredPresentationKeepsOneDurableIntentAcrossRetryAndReopen(t *testing.T) {
	store := &definitionStore{}
	definition := presentationDefinition()
	instance, err := game.OpenDefinition(t.Context(), t.Name(), "owner", definition, store)
	if err != nil {
		t.Fatal(err)
	}
	if err := instance.Dispatch(t.Context(), game.Event{ID: "initialize", Type: "initialize"}); err != nil {
		t.Fatal(err)
	}
	first := presentationEvent(instance, "scan/first", "scan")
	if err := instance.Dispatch(t.Context(), first); err != nil {
		t.Fatal(err)
	}
	saved := instance.Snapshot()
	if len(saved.Pending) != 1 || saved.Pending[0].Objective != "presentation/scan" {
		t.Fatal("qualified cue did not create one durable command", saved.Pending)
	}
	transportFailure := errors.New("source controller not admitted yet")
	if err := instance.Drain(t.Context(), func(game.Command) error { return transportFailure }); !errors.Is(err, transportFailure) {
		t.Fatal("failed publication lost its error", err)
	}
	if !reflect.DeepEqual(saved, instance.Snapshot()) {
		t.Fatal("failed publication consumed its cue or pending command")
	}
	for _, eventType := range []string{"reconnect", "retry", "cross"} {
		if err := instance.Dispatch(t.Context(), game.Event{ID: eventType, Type: eventType}); err != nil {
			t.Fatal(err)
		}
		instance, err = game.OpenDefinition(t.Context(), t.Name(), "owner", definition, store)
		if err != nil {
			t.Fatal(err)
		}
		// A new accepted event identity, not just the runtime's ID cache, must
		// still leave the original cue command pending with its original ID.
		if err := instance.Dispatch(t.Context(), presentationEvent(instance, "scan/"+eventType, "scan")); err != nil {
			t.Fatal(err)
		}
		if pending := instance.Snapshot().Pending; !reflect.DeepEqual(pending, saved.Pending) {
			t.Fatal("scene/observation retry duplicated or replaced the cue", eventType, pending)
		}
	}
	// A genuinely different qualified narrative event still receives its own
	// intent. Delivering the old command does not change this decision.
	if err := instance.Dispatch(t.Context(), presentationEvent(instance, "exit/first", "exit")); err != nil {
		t.Fatal(err)
	}
	var delivered []string
	if err := instance.Drain(t.Context(), func(command game.Command) error {
		delivered = append(delivered, command.Objective)
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(delivered, []string{"presentation/scan", "presentation/exit"}) {
		t.Fatal("ordered durable cue intents changed", delivered)
	}
	if err := instance.Dispatch(t.Context(), first); err != nil {
		t.Fatal(err)
	}
	if len(instance.Snapshot().Pending) != 0 {
		t.Fatal("an old event replayed delivered presentation")
	}
}

type presentationFailureStore struct {
	definitionStore
	fail bool
}

func (store *presentationFailureStore) CommitGameState(ctx context.Context, id string, revision uint64, state, event []byte, processed ...string) error {
	if store.fail {
		return errors.New("presentation transaction refused")
	}
	return store.definitionStore.CommitGameState(ctx, id, revision, state, event, processed...)
}

func TestAuthoredPresentationDoesNotLatchRejectedOrUncommittedCue(t *testing.T) {
	store := &presentationFailureStore{}
	instance, err := game.OpenDefinition(t.Context(), t.Name(), "owner", presentationDefinition(), store)
	if err != nil {
		t.Fatal(err)
	}
	if err := instance.Dispatch(t.Context(), game.Event{ID: "initialize", Type: "initialize"}); err != nil {
		t.Fatal(err)
	}
	before := instance.Snapshot()
	for index, name := range []any{"not-granted", "", nil, 4} {
		event := presentationEvent(instance, fmt.Sprintf("rejected/%d", index), "scan")
		event.Data["name"] = name
		if err := instance.Dispatch(t.Context(), event); err == nil {
			t.Fatal("invalid or ungranted cue was accepted", name)
		}
		if !reflect.DeepEqual(before, instance.Snapshot()) {
			t.Fatal("rejected cue mutated state, receipts or outbox", name)
		}
	}
	store.fail = true
	event := presentationEvent(instance, "scan/transaction", "scan")
	if err := instance.Dispatch(t.Context(), event); err == nil {
		t.Fatal("failed durable commit succeeded")
	}
	if !reflect.DeepEqual(before, instance.Snapshot()) {
		t.Fatal("failed commit latched a cue without its outbox")
	}
	store.fail = false
	if err := instance.Dispatch(t.Context(), event); err != nil {
		t.Fatal(err)
	}
	if pending := instance.Snapshot().Pending; len(pending) != 1 || pending[0].ID != "scan/transaction/0" {
		t.Fatal("the first committed cue was suppressed", pending)
	}
}

func TestAuthoredPresentationLazyOlderStateAndQualifiedNegativeEvents(t *testing.T) {
	store := &definitionStore{}
	definition := presentationDefinition()
	instance, err := game.OpenDefinition(t.Context(), t.Name(), "owner", definition, store)
	if err != nil {
		t.Fatal(err)
	}
	if err := instance.Dispatch(t.Context(), game.Event{ID: "initialize", Type: "initialize"}); err != nil {
		t.Fatal(err)
	}
	// Simulate a durable pre-feature snapshot, retaining the actual source,
	// capability identity, scene and revision of the opened runtime.
	older := instance.Snapshot()
	delete(older.State, "presentationCues")
	store.state, err = json.Marshal(older)
	if err != nil {
		t.Fatal(err)
	}
	instance, err = game.OpenDefinition(t.Context(), t.Name(), "owner", definition, store)
	if err != nil {
		t.Fatal(err)
	}
	for index, mutation := range []func(map[string]any){
		func(event map[string]any) { event["scene"] = "other" },
		func(event map[string]any) { event["epoch"] = -1 },
		func(event map[string]any) { event["observationEpoch"] = 10 },
	} {
		event := presentationEvent(instance, fmt.Sprintf("stale/%d", index), "scan")
		mutation(event.Data)
		if err := instance.Dispatch(t.Context(), event); err != nil {
			t.Fatal(err)
		}
		if state := instance.Snapshot(); state.State["presentationCues"] != nil || len(state.Pending) != 0 {
			t.Fatal("unqualified event claimed the first cue", state)
		}
	}
	if err := instance.Dispatch(t.Context(), presentationEvent(instance, "scan/current", "scan")); err != nil {
		t.Fatal(err)
	}
	cues, ok := instance.Snapshot().State["presentationCues"].(map[string]any)
	source, scoped := cues["presentation/scan"].(map[string]any)
	if !ok || !scoped || source["owner"] != "scene" || source["scene"] != "room" || source["epoch"] != float64(1) || len(instance.Snapshot().Pending) != 1 {
		t.Fatal("older state could not record its first qualified cue", instance.Snapshot())
	}
}
