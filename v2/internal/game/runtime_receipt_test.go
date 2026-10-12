package game_test

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestEventSeenRetainsReceiptAfterCacheRollover(t *testing.T) {
	for _, durable := range []bool{false, true} {
		t.Run(fmt.Sprintf("durable=%t", durable), func(t *testing.T) {
			var store game.Store
			if durable {
				store = &definitionStore{}
			}
			definition := game.Definition{Activity: "receipt-lookup", Source: `(function(ctx) {
				ctx.on("advance", function() { ctx.state.advances = (ctx.state.advances || 0) + 1; });
			})`}
			instance, err := game.OpenDefinition(t.Context(), t.Name(), "owner", definition, store)
			if err != nil {
				t.Fatal(err)
			}
			if seen, err := instance.EventSeen(t.Context(), "original"); err != nil || seen {
				t.Fatal("unseen event acquired a receipt", seen, err)
			}
			if err := instance.Dispatch(t.Context(), game.Event{ID: "original", Type: "advance"}); err != nil {
				t.Fatal(err)
			}
			for index := range 300 {
				if err := instance.Dispatch(t.Context(), game.Event{ID: fmt.Sprintf("other/%d", index), Type: "ignored"}); err != nil {
					t.Fatal(err)
				}
			}
			if instance.Snapshot().Seen["original"] {
				t.Fatal("fixture did not reach snapshot-cache rollover")
			}
			if durable {
				instance, err = game.OpenDefinition(t.Context(), t.Name(), "owner", definition, store)
				if err != nil {
					t.Fatal(err)
				}
			}
			before := instance.Snapshot()
			for id, want := range map[string]bool{"original": true, "missing": false} {
				if seen, err := instance.EventSeen(t.Context(), id); err != nil || seen != want {
					t.Fatal("receipt lookup lost its authority", id, seen, err)
				}
			}
			if err := instance.Dispatch(t.Context(), game.Event{ID: "original", Type: "advance"}); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(before, instance.Snapshot()) || before.State["advances"] != float64(1) {
				t.Fatal("read-only receipt lookup or duplicate dispatch changed progress")
			}
		})
	}
}

type receiptFailureStore struct {
	definitionStore
	err error
}

func (s *receiptFailureStore) GameEventSeen(ctx context.Context, id, eventID string, revision uint64) (bool, error) {
	if s.err != nil {
		return false, s.err
	}
	return s.definitionStore.GameEventSeen(ctx, id, eventID, revision)
}

func TestEventSeenRefusesLookupFailureWithoutMutation(t *testing.T) {
	store := &receiptFailureStore{}
	instance, err := game.OpenDefinition(t.Context(), t.Name(), "owner", sampleDefinition(""), store)
	if err != nil {
		t.Fatal(err)
	}
	before := instance.Snapshot()
	store.err = errors.New("receipt storage unavailable")
	if seen, err := instance.EventSeen(t.Context(), "missing"); seen || !errors.Is(err, store.err) {
		t.Fatal("failed receipt lookup was accepted", seen, err)
	}
	for _, id := range []string{"", strings.Repeat("x", 257)} {
		if seen, err := instance.EventSeen(t.Context(), id); seen || err == nil {
			t.Fatal("invalid event identity was accepted", seen, err)
		}
	}
	if !reflect.DeepEqual(before, instance.Snapshot()) || len(store.receipts) != 0 || len(store.state) != 0 {
		t.Fatal("failed receipt read created state or a receipt")
	}
}
