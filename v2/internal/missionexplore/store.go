package missionexplore

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// memoryStore models the atomic game.Store contract, including receipts that
// have left the snapshot's diagnostic Seen cache. Branches never share storage.
type memoryStore struct {
	state    []byte
	receipts map[string]bool
}

func newMemoryStore() *memoryStore { return &memoryStore{receipts: map[string]bool{}} }

func (s *memoryStore) LoadGameState(ctx context.Context, id string) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return append([]byte(nil), s.state...), nil
}

func (s *memoryStore) CommitGameState(ctx context.Context, id string, revision uint64, state, event []byte, ids ...string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	var previous game.Snapshot
	if len(s.state) > 0 {
		if err := json.Unmarshal(s.state, &previous); err != nil {
			return err
		}
	}
	if previous.Revision != revision {
		return fmt.Errorf("competing revision: have %d, expected %d", previous.Revision, revision)
	}
	var next game.Snapshot
	if err := json.Unmarshal(state, &next); err != nil {
		return err
	}
	if next.ID != id || next.Revision != revision+1 {
		return fmt.Errorf("invalid atomic snapshot identity/revision")
	}
	s.state = append([]byte(nil), state...)
	for _, eventID := range ids {
		s.receipts[eventID] = true
	}
	return nil
}

func (s *memoryStore) GameEventSeen(ctx context.Context, id, eventID string, revision uint64) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, err
	}
	return s.receipts[eventID], nil
}

func (s *memoryStore) copy() *memoryStore {
	return &memoryStore{state: append([]byte(nil), s.state...), receipts: copyJSON(s.receipts)}
}
