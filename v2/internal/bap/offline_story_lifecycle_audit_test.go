//go:build offlineaudit

package bap

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"os"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// Exercise a complete adapter lifecycle, its durable outbox and actual queued
// resource/sensor publications. Inputs are explicit domain events, not claimed
// to be a complete historical wire replay or client simulation.
func TestOfflineDarkWithinLifecycleAudit(t *testing.T) {
	synctest.Test(t, runOfflineDarkWithinLifecycleAudit)
}

func runOfflineDarkWithinLifecycleAudit(t *testing.T) {
	path := os.Getenv("D1_AUDIT_OUTPUT")
	if path == "" {
		t.Skip("set D1_AUDIT_OUTPUT")
	}
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var mu sync.Mutex
	label := "setup"
	output := json.NewEncoder(file)
	write := func(row map[string]any) {
		mu.Lock()
		defer mu.Unlock()
		row["stage"] = label
		if err := output.Encode(row); err != nil {
			panic(err)
		}
	}
	main := newPeerPublicationSession(t, NewRegistry(), nil, "offline-dark-lifecycle")
	_, _ = main.resourceActivity.selectActivity(darkWithinActivity)
	account, character, err := main.accountProjectionState(ctx)
	if err != nil {
		t.Fatal(err)
	}
	store := main.server.Store
	for _, slot := range []int{3, 5} {
		if err := store.InitializeRewardProgression(ctx, character.ID, db.RewardProgression{EntryCount: 37, Slot: slot}); err != nil {
			t.Fatal(err)
		}
	}
	owner := account.ID + "/" + character.ID
	open := func() *game.Instance {
		runtime, err := game.Open(ctx, "offline-dark-lifecycle", owner, "dark-within", game.DarkWithinScript, store)
		if err != nil {
			t.Fatal(err)
		}
		return runtime
	}
	mission := &activityInstance{id: "offline-dark-lifecycle", owner: owner, kind: "dark-within", game: open(), startedAt: time.Now()}
	main.activity = mission
	primary, _ := admitGeneratedMissionForTest(t, main, "primary", darkWithinActivity)
	if err := primary.attachGeneratedMission("dark-within"); err != nil {
		t.Fatal(err)
	}
	prepareMissionResourcesForTest(t, main, primary, "dark-within")
	primary.selectedCore.MissionSeed = 0x8123456789abcdef
	publishInitialMissionLevelForTest(t, main, account, character)
	var workers sync.WaitGroup
	for _, session := range []*Session{main, primary} {
		session.outbound = make(chan outboundBatch, 4)
		workers.Add(1)
		go func(session *Session) {
			defer workers.Done()
			for {
				select {
				case batch := <-session.outbound:
					var messages []map[string]any
					for _, message := range batch.messages {
						messages = append(messages, map[string]any{"id": message.msgID, "context": message.context, "payload_hex": hex.EncodeToString(message.payload)})
					}
					write(map[string]any{"kind": "output", "stream": session.role, "messages": messages})
					if batch.done != nil {
						batch.done <- nil
					}
				case <-ctx.Done():
					return
				}
			}
		}(session)
	}
	defer func() { cancel(); workers.Wait() }()
	write(map[string]any{"kind": "setup", "account_key": account.ParentKeyHex, "character_key": character.RuntimeKeyHex, "mission_seed": primary.selectedCore.MissionSeed})
	snapshot := func() {
		body, err := primary.selectedCore.buildDestinationSensorSnapshot(64, true, true)
		if err != nil {
			t.Fatal(err)
		}
		receipt, found, err := store.ActivityAwardReceipt(ctx, mission.id, "mission-complete", character.ID)
		if err != nil {
			t.Fatal(err)
		}
		progressions, err := store.ListRewardProgressions(ctx, character.ID)
		if err != nil {
			t.Fatal(err)
		}
		write(map[string]any{"kind": "snapshot", "state": mission.game.Snapshot(), "reentry_hex": hex.EncodeToString(body), "award_found": found, "award": receipt, "progressions": progressions})
	}
	snapshot()
	for _, event := range []game.Event{
		{ID: "ready", Type: "activity.ready"},
		{ID: "arrive", Type: "sensor.signal", Data: map[string]any{"sensor": "ff4a0c1a:29:13"}},
		{ID: "ghost-start", Type: "interaction.evidence", Data: map[string]any{"incident": 2934}},
		{ID: "ghost-activate", Type: "interaction.evidence", Data: map[string]any{"incident": 2805}},
		{ID: "ghost-sense", Type: "interaction.evidence", Data: map[string]any{"sensor": true}},
		{ID: "hive", Type: "sensor.signal", Data: map[string]any{"sensor": "ff4a0c1a:29:14"}},
		{ID: "wizard", Type: "combat.report", Data: map[string]any{"kind": "kill", "encounter": "dark_wizard", "precision": true}},
		{ID: "countdown", Type: "mission.countdown.elapsed"},
	} {
		mu.Lock()
		label = event.ID
		mu.Unlock()
		write(map[string]any{"kind": "input", "event": event})
		if event.ID == "ready" {
			for _, stage := range []string{"player-ready", "opening-objective"} {
				if err := mission.project(ctx, game.Command{Type: "activity." + stage, Objective: mission.kind}); err != nil {
					t.Fatal(err)
				}
			}
		}
		if event.Type == "mission.countdown.elapsed" {
			// Run the production completion timer without a wall-clock wait.
			time.Sleep(31 * time.Second)
			synctest.Wait()
			snapshot()
			continue
		}
		if err := mission.game.Dispatch(ctx, event); err != nil {
			t.Fatal(err)
		}
		if err := mission.drain(ctx); err != nil {
			t.Fatal(err)
		}
		snapshot()
		// Reopen the actual persisted runtime and retry the same accepted event.
		// This leaves current authority owned by the admitted live stream.
		before := mission.game.Snapshot().Revision
		mission.game = open()
		if err := mission.game.Dispatch(ctx, event); err != nil {
			t.Fatal(err)
		}
		if mission.game.Snapshot().Revision != before {
			t.Fatal("reopened event was applied again")
		}
		if err := mission.drain(ctx); err != nil {
			t.Fatal(err)
		}
	}
	if mission.game.Snapshot().State["phase"] != "postgame" {
		t.Fatal("adapter did not reach postgame")
	}
	mu.Lock()
	label = "completion-retry"
	mu.Unlock()
	if err := mission.completeMission(ctx); err != nil {
		t.Fatal(err)
	}
	snapshot()
}
