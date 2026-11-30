package bap

import (
	"bufio"
	"os"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestCrotasCouncilNativeBossKillAttribution(t *testing.T) {
	t.Parallel()
	path, err := resolveRepoRelativePath("captures/rpcs3/analysis/20261007-crota-review/ir-yut-kill-feedback.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	reports := map[int]SelectedAccountRequest{}
	scan := bufio.NewScanner(f)
	scan.Buffer(make([]byte, 4096), 4<<20)
	for scan.Scan() {
		row, err := parseFixtureFrame(scan.Bytes())
		if err != nil {
			t.Fatal(err)
		}
		if row.ID != int(MsgSelectedAccountReq) {
			continue
		}
		req, err := ParseSelectedAccountRequest(row.Payload)
		if err != nil {
			t.Fatal(err)
		}
		reports[row.FrameOrder] = req
	}
	if err := scan.Err(); err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		name     string
		frame    int
		modify   func(*Session, *game.Instance)
		accepted bool
	}{
		{"native_boss_death", 6745, nil, true},
		{"nearby_knight_kill", 6694, nil, false},
		{"actor_retirement", 6748, nil, false},
		{"foreign_reporter", 6745, func(s *Session, _ *game.Instance) { s.selectedCore.Join.Identity.CharacterKey++ }, false},
		{"uninitialized_scene", 6745, func(s *Session, _ *game.Instance) { s.selectedCore.ClientSceneInitialized = false }, false},
		{"other_bubble", 6745, func(s *Session, _ *game.Instance) { s.towerBubble.current.Index = 0 }, false},
		{"disabled_actor", 6745, func(s *Session, _ *game.Instance) { s.selectedCore.MissionAuthority = nil }, false},
		{"locked_boss", 6745, func(_ *Session, g *game.Instance) {
			if err := g.Dispatch(t.Context(), game.Event{ID: "lock", Type: "fixture.lock"}); err != nil {
				t.Fatal(err)
			}
		}, false},
		{"interrupted_attempt", 6745, func(_ *Session, g *game.Instance) {
			if err := g.Dispatch(t.Context(), game.Event{ID: "interrupt", Type: "fixture.interrupt"}); err != nil {
				t.Fatal(err)
			}
		}, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			// Begin with both independently earned gates. The production handler must
			// identify the actual captured kill and enter cleanup, despite an offline
			// transport; publication remains in the durable outbox.
			definition := game.CrotasEndDefinition(false)
			definition.Source = `(function(ctx) {
                ` + definition.Source + `(ctx);
                ctx.on("fixture.council", function() {
                    ctx.state.phase = "council";
                    ctx.state.scene = "council";
                    ctx.state.sceneEpoch = 10;
                    ctx.state.interrupted = false;
                    ctx.state.observationEpoch = 0;
                    ctx.state.council = {
                        started: true, unlocked: true, boss: {},
                        guards: {11: {defeated: false}}, songActive: true
                    };
                });
                ctx.on("fixture.lock", function() {
                    ctx.state.council.unlocked = false;
                });
                ctx.on("fixture.interrupt", function() {
                    ctx.state.interrupted = true;
                });
            })`
			g, err := game.OpenDefinition(t.Context(), t.Name(), "owner", definition, nil)
			if err != nil {
				t.Fatal(err)
			}
			if err := g.Dispatch(t.Context(), game.Event{ID: "fixture", Type: "fixture.council"}); err != nil {
				t.Fatal(err)
			}
			core := &selectedAccountCore{Role: SelectedAccountPrimaryStream, ClientSceneInitialized: true,
				Join:             SelectedAccountJoin{Identity: SelectedAccountJoinIdentity{CharacterKey: 2305843009514856136}},
				MissionAuthority: map[StorySensorKey]missionSensorState{{crotasEndCouncilRegistry, 2, 37}: ActorSensorState{Enabled: true}},
			}
			s := &Session{restorationSocket: 1, selectedCore: core}
			s.towerBubble.current = &bubbleReference{Index: 32}
			a := &activityInstance{kind: "crotas-end", game: g}
			a.sockets[0] = s
			if test.modify != nil {
				test.modify(s, g)
			}
			req, ok := reports[test.frame]
			if !ok {
				t.Fatal("missing independent native fixture")
			}
			_ = a.crotasEndInput(t.Context(), s, req)
			council := g.Snapshot().State["council"].(map[string]any)
			defeated := council["boss"].(map[string]any)["defeated"] == true
			if defeated != test.accepted {
				t.Fatalf("boss defeat=%v, want %v", defeated, test.accepted)
			}
			if test.accepted {
				deadline := council["deadline"]
				_ = a.crotasEndInput(t.Context(), s, req)
				council = g.Snapshot().State["council"].(map[string]any)
				if council["songActive"] != false || council["deadlineStage"] != "cleanup" || council["deadline"] != deadline {
					t.Fatal("kill replay restarted cleanup or left song active")
				}
			}
		})
	}
}
