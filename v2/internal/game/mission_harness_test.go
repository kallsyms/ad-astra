package game_test

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"sync"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

type missionMemStore struct {
	mu       sync.Mutex
	states   map[string][]byte
	revision map[string]uint64
	seen     map[string]map[string]bool
}

func newMissionMemStore() *missionMemStore {
	return &missionMemStore{
		states:   map[string][]byte{},
		revision: map[string]uint64{},
		seen:     map[string]map[string]bool{},
	}
}

func (s *missionMemStore) LoadGameState(_ context.Context, id string) ([]byte, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	raw := s.states[id]
	if raw == nil {
		return nil, nil
	}
	return append([]byte(nil), raw...), nil
}

func (s *missionMemStore) CommitGameState(_ context.Context, id string, expected uint64, state []byte, _ []byte, processedIDs ...string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.revision[id] != expected {
		return errors.New("revision conflict")
	}
	s.states[id] = append([]byte(nil), state...)
	s.revision[id] = expected + 1
	if s.seen[id] == nil {
		s.seen[id] = map[string]bool{}
	}
	for _, eid := range processedIDs {
		s.seen[id][eid] = true
	}
	return nil
}

func (s *missionMemStore) GameEventSeen(_ context.Context, id, eventID string, _ uint64) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.seen[id][eventID], nil
}

// missionHarness wraps a scripted game.Instance for concise behavioral tests.
type missionHarness struct {
	t        *testing.T
	id       string
	owner    string
	def      game.Definition
	store    game.Store
	now      func() time.Time
	run      *game.Instance
	sequence int
	emitted  []game.Command
}

func openMission(t *testing.T, def game.Definition) *missionHarness {
	t.Helper()
	return openMissionWithStore(t, def, newMissionMemStore())
}

func openMissionWithStore(t *testing.T, def game.Definition, store game.Store) *missionHarness {
	t.Helper()
	return openMissionWithClock(t, def, store, nil)
}

func openMissionWithClock(t *testing.T, def game.Definition, store game.Store, now func() time.Time) *missionHarness {
	t.Helper()
	if store == nil {
		store = newMissionMemStore()
	}
	h := &missionHarness{
		t:     t,
		id:    t.Name(),
		owner: "guardian",
		def:   def,
		store: store,
		now:   now,
	}
	h.open()
	return h
}

func (h *missionHarness) open() {
	h.t.Helper()
	var (
		run *game.Instance
		err error
	)
	if h.now != nil {
		run, err = game.OpenDefinitionWithClock(h.t.Context(), h.id, h.owner, h.def, h.store, h.now)
	} else {
		run, err = game.OpenDefinition(h.t.Context(), h.id, h.owner, h.def, h.store)
	}
	if err != nil {
		h.t.Fatalf("open %s: %v", h.def.Activity, err)
	}
	h.run = run
}

func (h *missionHarness) reopen() {
	h.t.Helper()
	h.open()
}

func (h *missionHarness) dispatch(kind string, data map[string]any) {
	h.t.Helper()
	h.sequence++
	payload := map[string]any{}
	if data != nil {
		maps.Copy(payload, data)
	}
	state := h.run.Snapshot().State
	for _, pair := range []struct{ eventKey, stateKey string }{
		{"scene", "scene"},
		{"epoch", "sceneEpoch"},
		{"observationEpoch", "observationEpoch"},
	} {
		if _, ok := payload[pair.eventKey]; !ok {
			if v, has := state[pair.stateKey]; has {
				payload[pair.eventKey] = v
			}
		}
	}
	if _, ok := payload["sequence"]; !ok {
		payload["sequence"] = h.sequence
	}
	h.dispatchRaw(game.Event{
		ID:   fmt.Sprintf("ev-%d", h.sequence),
		Type: kind,
		Data: payload,
	})
}

func (h *missionHarness) dispatchRaw(event game.Event) {
	h.t.Helper()
	if err := h.run.Dispatch(h.t.Context(), event); err != nil {
		h.t.Fatalf("dispatch %s (%s): %v", event.Type, event.ID, err)
	}
}

func (h *missionHarness) drain() []game.Command {
	h.t.Helper()
	var batch []game.Command
	if err := h.run.Drain(h.t.Context(), func(cmd game.Command) error {
		batch = append(batch, cmd)
		return nil
	}); err != nil {
		h.t.Fatalf("drain commands: %v", err)
	}
	h.emitted = append(h.emitted, batch...)
	return batch
}

func (h *missionHarness) emittedCommands() []game.Command {
	h.t.Helper()
	h.drain()
	return h.emitted
}

func (h *missionHarness) commandCount(cmdType, objective string) int {
	h.t.Helper()
	count := 0
	for _, cmd := range h.emittedCommands() {
		if cmd.Type != cmdType {
			continue
		}
		if objective != "" && cmd.Objective != objective {
			continue
		}
		count++
	}
	return count
}

func (h *missionHarness) hasCommand(cmdType, objective string) bool {
	h.t.Helper()
	return h.commandCount(cmdType, objective) > 0
}

func (h *missionHarness) snapshot() game.Snapshot {
	h.t.Helper()
	return h.run.Snapshot()
}

func (h *missionHarness) phase() string {
	h.t.Helper()
	phase, _ := h.run.Snapshot().State["phase"].(string)
	return phase
}

func (h *missionHarness) requirePhase(want string) {
	h.t.Helper()
	if got := h.phase(); got != want {
		h.t.Fatalf("phase=%q, want %q", got, want)
	}
}

func (h *missionHarness) completed() bool {
	h.t.Helper()
	done, _ := h.run.Snapshot().State["completed"].(bool)
	return done
}
