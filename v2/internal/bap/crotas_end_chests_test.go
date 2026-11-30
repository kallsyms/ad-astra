package bap

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestCrotaChestUseRequiresOwnedActiveAuthoredPlacement(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		name     string
		modify   func(*Session, *CollectibleIncident)
		accepted bool
	}{
		{"hall_chest_use", nil, true},
		{"foreign_actor", func(_ *Session, r *CollectibleIncident) { r.Actor.CharacterKey++ }, false},
		{"foreign_subject", func(_ *Session, r *CollectibleIncident) { r.Header.Subject.Key++ }, false},
		{"foreign_admission", func(s *Session, _ *CollectibleIncident) { s.selectedCore.Join.Identity.CharacterKey++ }, false},
		{"other_chest_token", func(_ *Session, r *CollectibleIncident) { r.Target = 0x8b4df551 }, false},
		{"wrong_position", func(_ *Session, r *CollectibleIncident) { r.Position[0] += 5 }, false},
		{"wrong_map", func(_ *Session, r *CollectibleIncident) { r.MapBubble = 0 }, false},
		{"loading_scene", func(s *Session, _ *CollectibleIncident) { s.selectedCore.ClientSceneInitialized = false }, false},
		{"disabled_controller", func(s *Session, _ *CollectibleIncident) { s.selectedCore.MissionAuthority = nil }, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			main := newPeerPublicationSession(t, NewRegistry(), nil, "chest")
			account, character, err := main.server.Store.SelectedAccount(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			key, err := parseHexUint64(character.RuntimeKeyHex)
			if err != nil {
				t.Fatal(err)
			}
			definition := game.CrotasEndDefinition(false)
			definition.Source = `(function(ctx) { ` + definition.Source + `(ctx);
                ctx.on("fixture.hall", function() {
                    ctx.state.phase="hall"; ctx.state.sceneEpoch=4;
                    ctx.state.hall={chestSaved:true};
                });
            })`
			g, err := game.OpenDefinition(t.Context(), t.Name(), account.ID+"/"+character.ID, definition, main.server.Store)
			if err != nil {
				t.Fatal(err)
			}
			if err = g.Dispatch(t.Context(), game.Event{ID: "fixture", Type: "fixture.hall"}); err != nil {
				t.Fatal(err)
			}
			main.restorationSocket = 1
			main.selectedCoreOwned = true
			main.selectedCore = &selectedAccountCore{Role: SelectedAccountPrimaryStream, ClientSceneInitialized: true,
				Join:             SelectedAccountJoin{Identity: SelectedAccountJoinIdentity{CharacterKey: key}},
				MissionAuthority: map[StorySensorKey]missionSensorState{{0xd60047f1, 4, 3}: ObjectInitialState{Enabled: true}}}
			main.towerBubble.current = &bubbleReference{Index: 32}
			a := &activityInstance{id: t.Name(), kind: "crotas-end", owner: account.ID + "/" + character.ID, game: g}
			a.sockets[0] = main
			main.activity = a
			// Fail publication explicitly: accepted use must remain in the
			// durable outbox with an earned timestamp despite send failure.
			main.outbound = make(chan outboundBatch, 4)
			go func() {
				for {
					select {
					case batch := <-main.outbound:
						if batch.done != nil {
							batch.done <- errors.New("chest inventory publication failed")
						}
					case <-ctx.Done():
						return
					}
				}
			}()
			report := CollectibleIncident{Header: SensorIncidentHeader{Serial: 1, Subject: IncidentSubject{Kind: 1, Key: key}},
				Actor: CollectibleActorSnapshot{CharacterKey: key}, Target: 0x8b4df550,
				Position: [3]float32{-724.87665, 817.83203, -1123.916}, MapBubble: 4}
			if test.modify != nil {
				test.modify(main, &report)
			}
			// A saved chest door and enabled chest, without a use, award nothing.
			if len(g.Snapshot().Pending) != 0 {
				t.Fatal("door state awarded loot")
			}
			_ = main.handleCrotasEndChest(ctx, a, report)
			pending := g.Snapshot().Pending
			if (len(pending) == 1) != test.accepted {
				t.Fatalf("accepted=%v pending=%v", test.accepted, pending)
			}
			if !test.accepted {
				return
			}
			if pending[0].Objective != "hall-chest" || pending[0].IssuedAtUnixMilli <= 0 {
				t.Fatal("use lost reward identity or earned time")
			}
			receipt, found, err := main.server.Store.ActivityAwardReceipt(ctx, a.id, "encounter-reward/hall-chest", character.ID)
			if err != nil || !found || len(receipt.Stacks) != 1 || len(receipt.Weekly) != 1 || !receipt.Weekly[0].Claimed {
				t.Fatal("accepted chest use did not persist its weekly material award", receipt, err)
			}
			first := pending[0]
			report.Header.Serial++
			_ = main.handleCrotasEndChest(ctx, a, report)
			if got := g.Snapshot().Pending; len(got) != 1 || got[0] != first {
				t.Fatal("repeated use duplicated or retimed reward")
			}
		})
	}
}

func TestCrotaAbyssChestSelectionSurvivesReconnectAndChangesOnlyWithAttempt(t *testing.T) {
	t.Parallel()
	definition := game.CrotasEndDefinition(false)
	definition.Source = `(function(ctx) { ` + definition.Source + `(ctx);
        ctx.on("fixture.abyss", function(event) { ctx.state.phase="abyss"; ctx.state.sceneEpoch=event.epoch; });
    })`
	g, err := game.OpenDefinition(t.Context(), t.Name(), "owner", definition, nil)
	if err != nil {
		t.Fatal(err)
	}
	serial := 0
	send := func(kind string, data map[string]any) {
		t.Helper()
		serial++
		if err := g.Dispatch(t.Context(), game.Event{ID: fmt.Sprint(serial), Type: kind, Data: data}); err != nil {
			t.Fatal(err)
		}
	}
	send("fixture.abyss", map[string]any{"epoch": 2})
	send("raid.chests.prepare", map[string]any{"epoch": 2, "candidate": 5})
	send("raid.chests.prepare", map[string]any{"epoch": 2, "candidate": 1})
	commands := g.Snapshot().Pending
	if len(commands) != 2 || commands[0].Objective != "abyss-chest-5" || commands[1].Objective != "abyss-chest-5" {
		t.Fatal("reconnect rerolled chest", commands)
	}
	send("raid.chest.collected", map[string]any{"epoch": 2, "chest": "abyss-chest", "candidate": 1})
	if len(g.Snapshot().Pending) != 2 {
		t.Fatal("inactive room granted loot")
	}
	send("fixture.abyss", map[string]any{"epoch": 3})
	send("raid.chest.collected", map[string]any{"epoch": 3, "chest": "abyss-chest", "candidate": 5})
	if len(g.Snapshot().Pending) != 2 {
		t.Fatal("previous placement granted before new attempt prepared")
	}
	send("raid.chests.prepare", map[string]any{"epoch": 3, "candidate": 1})
	send("raid.chest.collected", map[string]any{"epoch": 2, "chest": "abyss-chest", "candidate": 1})
	if len(g.Snapshot().Pending) != 3 {
		t.Fatal("old attempt use granted loot")
	}
	send("raid.chest.collected", map[string]any{"epoch": 3, "chest": "abyss-chest", "candidate": 1})
	if last := g.Snapshot().Pending; len(last) != 4 || last[3].Objective != "abyss-chest" {
		t.Fatal("active room use did not grant", last)
	}
	// One selected pair, independently known authored indices: doors9..15 and
	// chests16..22. Enabling every candidate would multiply visible chests.
	updates, ok := crotasEndChestCommands("abyss-chest-1")
	if !ok {
		t.Fatal("missing placement command")
	}
	enabled := map[StorySensorKey]bool{}
	for _, u := range updates {
		key, err := u.sensorKey("crotas-end")
		if err != nil {
			t.Fatal(err)
		}
		if u.State.(ObjectInitialState).Enabled {
			enabled[key] = true
		}
	}
	if len(enabled) != 2 || !enabled[StorySensorKey{0xf72adf7f, 4, 10}] || !enabled[StorySensorKey{0xf72adf7f, 4, 17}] {
		t.Fatal("wrong paired placement", enabled)
	}
}
