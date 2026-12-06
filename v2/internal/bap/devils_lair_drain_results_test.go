package bap

import (
	"context"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/game"
	"github.com/kallsyms/ad-astra/v2/internal/testfixture/dbfixture"
)

// Exercise the actual adapter drain, not completeMission/project in isolation:
// game.Drain holds its mutex while the completion/results projector runs.
func TestDevilsLairDrainCompletionAndResults(t *testing.T) {
	t.Parallel()
	for _, stage := range []string{"completion", "results", "missing-marker"} {
		t.Run(stage, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			store, err := dbfixture.Open(ctx, filepath.Join(t.TempDir(), "strike.sqlite"), "tower-solo-gold")
			if err != nil {
				t.Fatal(err)
			}
			defer store.Close()
			account, character, err := store.SelectedAccount(ctx)
			if err != nil {
				t.Fatal(err)
			}
			for _, slot := range []int{3, 5} {
				if err = store.InitializeRewardProgression(ctx, character.ID, db.RewardProgression{EntryCount: 37, Slot: slot, Values: [3]int32{0, 6150, 6150}}); err != nil {
					t.Fatal(err)
				}
			}
			def := game.DevilsLairDefinition()
			seed := `ctx.state.ready=true;ctx.state.scene="lair";ctx.state.sceneEpoch=7;ctx.state.phase="sepiks";ctx.state.squads={sq_bossbattle_boss01:{sequence:10,active:true,cleared:false,state:4}};`
			if stage != "completion" {
				seed = `ctx.state.phase="mission_complete";`
				if stage == "results" {
					seed += `ctx.state.postgameControllerPhase="complete";`
				}
			}
			def.Source = strings.Replace(def.Source, "(function(ctx) {", `(function(ctx) {ctx.on("test.seed",function(){`+seed+`});`, 1)
			g, err := game.OpenDefinition(ctx, "strike-drain", account.ID+"/"+character.ID, def, store)
			if err != nil {
				t.Fatal(err)
			}
			if err = g.Dispatch(ctx, game.Event{ID: "seed", Type: "test.seed"}); err != nil {
				t.Fatal(err)
			}
			server := &Server{Store: store, Registry: NewRegistry()}
			a := &activityInstance{id: "strike-drain", owner: account.ID + "/" + character.ID, kind: "devils-lair", game: g, startedAt: time.Now().Add(-time.Minute)}
			main := &Session{id: "main", role: "main", server: server, activity: a, outbound: make(chan outboundBatch, 4)}
			publishInitialMissionLevelForTest(t, main, account, character)
			primary := &Session{id: "strike", role: "activity", server: server, activity: a, restorationSocket: 1, outbound: make(chan outboundBatch, 4), serviceToken: [8]byte{1, 2, 3, 4, 5, 6, 7, 8}}
			a.sockets[0] = primary
			primary.selectedCore = &selectedAccountCore{Catalog: "devils-lair", Join: SelectedAccountJoin{ServiceToken: 1}, MissionAuthority: map[StorySensorKey]missionSensorState{}}
			prepareMissionResourcesForTest(t, main, primary, "devils-lair")
			if stage == "completion" {
				// This cutoff starts with a living, Started player in Sepiks'
				// admitted scene; its original terminal squad body stays intact.
				core := primary.selectedCore
				core.Role, core.Published, core.ClientSceneInitialized = SelectedAccountPrimaryStream, true, true
				core.Selection, core.Definition = devilsLairActivity, activityDefinitions[devilsLairActivity].Global
				primary.restorationWire().current = &bubbleReference{Index: 168, Ordinal: 168, Hash: EmptyDefinitionHash}
				admitStrikePresentationSceneForTest(t, primary)
			}
			if stage == "results" {
				// This cutoff starts after completion published its countdown.
				// Restore that owned clock alongside the mission-complete state.
				primary.selectedCore.MissionAuthority[missionCountdownKey] = missionTimerState{missionCountdownState(300, 100)}
			}
			server.Registry.register(main)
			server.Registry.register(primary)
			var mu sync.Mutex
			var messages []outboundMessage
			for _, s := range []*Session{main, primary} {
				go func(s *Session) {
					for {
						select {
						case batch := <-s.outbound:
							if s == primary {
								mu.Lock()
								messages = append(messages, batch.messages...)
								mu.Unlock()
							}
							if batch.done != nil {
								batch.done <- nil
							}
						case <-ctx.Done():
							return
						}
					}
				}(s)
			}
			event := game.Event{ID: "results-countdown", Type: "mission.countdown.elapsed"}
			if stage == "completion" {
				event = game.Event{ID: "boss-clear", Type: "strike.squad.state", Data: map[string]any{"scene": "lair", "epoch": 7, "name": "sq_bossbattle_boss01", "sequence": 11, "state": 2}}
			}
			if err = g.Dispatch(ctx, event); err != nil {
				t.Fatal(err)
			}
			// A bounded return assertion also makes the old mutex failure safe to run:
			// cancel the transport workers; the failed goroutine dies with the test process.
			drain := func() error {
				t.Helper()
				done := make(chan error, 1)
				go func() { done <- a.drain(ctx) }()
				select {
				case e := <-done:
					return e
				// Completion includes real SQLite/resource projection. Under race
				// instrumentation that work can exceed two seconds without blocking.
				case <-time.After(10 * time.Second):
					stack := make([]byte, 64<<10)
					stack = stack[:runtime.Stack(stack, true)]
					t.Fatalf("a.drain did not finish within the test deadline:\n%s", stack)
					return nil
				}
			}
			err = drain()
			if stage == "missing-marker" {
				if err == nil || !strings.Contains(err.Error(), "postgame controller policy missing") {
					t.Fatal("invalid marker accepted", err)
				}
				if len(g.Snapshot().Pending) != 1 {
					t.Fatal("failed results lost durable outbox")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if len(g.Snapshot().Pending) != 0 {
				t.Fatal("successful drain retained outbox")
			}
			if stage == "completion" {
				receipt, found, e := store.ActivityAwardReceipt(ctx, a.id, "mission-complete", character.ID)
				if e != nil || !found || len(receipt.Items) != 2 || !receipt.DeferItemsUntilReturn || !a.resultsScheduled {
					t.Fatal("completion not committed/scheduled", receipt, found, e)
				}
				if err = g.Dispatch(ctx, game.Event{ID: "results-countdown", Type: "mission.countdown.elapsed"}); err != nil {
					t.Fatal(err)
				}
				if err = drain(); err != nil {
					t.Fatal(err)
				}
			}
			if g.Snapshot().State["phase"] != "postgame" {
				t.Fatal("results not reached")
			}
			mu.Lock()
			published := append([]outboundMessage(nil), messages...)
			mu.Unlock()
			var states []uint64
			for _, m := range published {
				if m.msgID != MsgSelectedAccountResp {
					continue
				}
				r, e := ParseSelectedAccountResponse(m.payload)
				if e != nil {
					t.Fatal(e)
				}
				if r.RowKind != SASensorAuthUpdate {
					continue
				}
				records, e := readInitialSensorRecords(r.Body)
				if e != nil {
					t.Fatal(e)
				}
				if c, ok := records[StorySensorKey{0x4786c0e0, 16, 3}]; ok {
					states = append(states, readMSBUintBits(c.Data, 2, 4))
					if readMSBUintBits(c.Data, 10, 32) != 0x80000008 {
						t.Fatal("wrong end phase")
					}
				}
			}
			if stage == "completion" {
				if len(states) != 2 || states[0] != 7 || states[1] != 8 {
					t.Fatal("countdown/results controller order", states)
				}
			} else if len(states) != 1 || states[0] != 8 {
				t.Fatal("results controller", states)
			}
			// Repeated delivery/event must not re-award or re-project either controller.
			if err = g.Dispatch(ctx, event); err != nil {
				t.Fatal(err)
			}
			if err = drain(); err != nil {
				t.Fatal(err)
			}
			mu.Lock()
			count := len(messages)
			mu.Unlock()
			if count != len(published) {
				t.Fatal("duplicate event republished results")
			}
			if stage == "completion" {
				progress, e := store.ListRewardProgressions(ctx, character.ID)
				if e != nil {
					t.Fatal(e)
				}
				for _, p := range progress {
					if (p.Slot == 3 || p.Slot == 5) && p.Values != [3]int32{2200, 8350, 8350} {
						t.Fatal("completion XP duplicated", p)
					}
				}
			}
		})
	}
}
