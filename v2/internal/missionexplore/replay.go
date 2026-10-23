package missionexplore

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// Replay hosts the real mission VM with a deterministic clock and isolated
// durable receipts. It supplies no client, navigation, or scheduling simulation.
type Replay struct {
	Instance   *game.Instance
	clock      int64
	store      *memoryStore
	definition game.Definition
}

// NewReplay overlays an explicitly documented cutoff onto activity.created.
// A cutoff is an experiment premise, not evidence that prior gameplay passed.
func NewReplay(ctx context.Context, definition game.Definition, startMillis int64, cutoff map[string]any, evidence string) (*Replay, error) {
	if startMillis <= 0 || (len(cutoff) > 0 && evidence == "") {
		return nil, fmt.Errorf("positive clock and cutoff evidence required")
	}
	r := &Replay{clock: startMillis, store: newMemoryStore(), definition: definition}
	if err := r.Reopen(ctx); err != nil {
		return nil, err
	}
	if err := r.Instance.Dispatch(ctx, game.Event{ID: "replay-created", Type: "activity.created"}); err != nil {
		return nil, err
	}
	snapshot := r.Instance.Snapshot()
	if len(snapshot.Pending) != 0 {
		return nil, fmt.Errorf("cutoff cannot discard pending creation commands")
	}
	for key, value := range cutoff {
		snapshot.State[key] = value
	}
	previous := snapshot.Revision
	snapshot.Revision++
	encoded, err := json.Marshal(snapshot)
	if err != nil {
		return nil, err
	}
	if err := r.store.CommitGameState(ctx, snapshot.ID, previous, encoded, nil); err != nil {
		return nil, err
	}
	return r, r.Reopen(ctx)
}

func (r *Replay) Reopen(ctx context.Context) error {
	instance, err := game.OpenDefinitionWithClock(ctx, "offline-replay", "offline-owner", r.definition, r.store,
		func() time.Time { return time.UnixMilli(r.clock) })
	if err == nil {
		r.Instance = instance
	}
	return err
}

func (r *Replay) Dispatch(ctx context.Context, atMillis int64, event game.Event) error {
	if atMillis < r.clock {
		return fmt.Errorf("replay clock moved backwards")
	}
	r.clock = atMillis
	return r.Instance.Dispatch(ctx, event)
}
