package bap

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

type darkbladeTerminalFixture struct {
	SourceSupplementSHA256 string `json:"source_supplement_sha256"`
	DecoderELFSHA256       string `json:"decoder_elf_sha256"`
	TrialELFSHA256         string `json:"trial_elf_sha256"`
	Frames                 []struct {
		FrameOrder     int                 `json:"frame_order"`
		Time           float64             `json:"time"`
		RequestKind    SelectedAccountKind `json:"request_kind"`
		RequestBodyHex string              `json:"request_body_hex"`
	} `json:"frames"`
}

func loadDarkbladeTerminalFixture(t *testing.T) darkbladeTerminalFixture {
	t.Helper()
	path, err := resolveRepoRelativePath("testdata/research/ps3/analysis/20261009-dreadnaught-trials/sunless-darkblade-terminal-getters.json")
	if err != nil {
		t.Fatal(err)
	}
	blob, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var fixture darkbladeTerminalFixture
	if err := json.Unmarshal(blob, &fixture); err != nil {
		t.Fatal(err)
	}
	if len(fixture.Frames) != 7 || fixture.SourceSupplementSHA256 != "6adc5cde23c34ad7a4414b02998d594a12f5c906b943ed3dfa63050e4594f6f7" ||
		fixture.DecoderELFSHA256 != "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8" ||
		fixture.TrialELFSHA256 != "81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c" {
		t.Fatal("fixture differs from the independent native decode/provenance")
	}
	return fixture
}

func TestAuthoredStrikeDarkbladeNativeTerminalGetterOrdering(t *testing.T) {
	t.Parallel()
	fixture := loadDarkbladeTerminalFixture(t)
	key := StorySensorKey{sunlessCrypts, 2, 7}
	wantedBody := map[uint32]uint64{99: 14, 122: 2, 172: 1, 300: 0}
	var terminalTime, zeroTime float64
	for _, frame := range fixture.Frames {
		body, err := hex.DecodeString(frame.RequestBodyHex)
		if err != nil {
			t.Fatal(err)
		}
		if frame.RequestKind == SAIncident {
			incident, err := DecodeStoryIncident(body)
			if err != nil || !slices.Equal(incident.Events, []uint16{606, 1484, 1893, 1073, 1411, 1910, 402, 942, 2886, 787}) {
				t.Fatal("native terminal class differs", incident.Events, err)
			}
			report, err := DecodeCombatIncident(incident)
			if err != nil {
				t.Fatal(err)
			}
			if report.Context.Header.Subject.Key != 0x2000000011f35ec8 || !report.Attacker.ownedBy(report.Context.Header.Subject) ||
				!report.Victim.Identity.Unknown00 || report.Victim.Identity.Unknown01 ||
				report.Victim.Identity.CombatantNameHash == nil || *report.Victim.Identity.CombatantNameHash != 0xca071555 ||
				report.Victim.Unknown10 == nil || *report.Victim.Unknown10 != 0x5cfe4c22 ||
				report.Victim.CharacterKey == nil || *report.Victim.CharacterKey != 0 ||
				len(report.CompatibleTails) != 1 || report.CompatibleTails[0].Schema != 0x80803021 {
				t.Fatal("typed ordinary ownership/member/tail differs from the independent decode", report)
			}
			terminalTime = frame.Time
			continue
		}
		update, err := DecodeStorySense(body)
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, record := range update.Records {
			if record.Sensor != key {
				continue
			}
			found = true
			if record.Sequence == 2 {
				if record.NativeFields[0] != 1 || record.NativeFields[10] != 0 {
					t.Fatal("native gen1 seed/retirement differs", record)
				}
				continue
			}
			if _, present := record.NativeFields[0]; present {
				t.Fatal("sparse final lifetime unexpectedly contains a generation", record)
			}
			if want, present := wantedBody[record.Sequence]; present && record.NativeFields[8] != want {
				t.Fatal("body differs from the independent raw getter", record.Sequence, record.NativeFields)
			}
			retired := uint64(0)
			if record.Sequence == 300 {
				retired, zeroTime = 1, frame.Time
			}
			if record.NativeFields[10] != retired {
				t.Fatal("native retirement differs", record.Sequence, record.NativeFields)
			}
			if record.Sequence == 299 && record.NativeFields[1] != 1 {
				t.Fatal("fresh allocated scalar differs from native seq299", record.NativeFields)
			}
		}
		if !found {
			t.Fatal("compact frame lost its independently selected Darkblade getter", frame.FrameOrder)
		}
	}
	if terminalTime == 0 || zeroTime <= terminalTime || zeroTime-terminalTime > 0.017 {
		t.Fatal("native terminal must precede its coalesced zero by16.252ms", terminalTime, zeroTime)
	}
}

func TestAuthoredStrikeOrdinaryCoalescedTerminalNeedsPriorCurrentWitness(t *testing.T) {
	t.Parallel()
	fixture := loadDarkbladeTerminalFixture(t)
	for _, trial := range []struct {
		name        string
		frames      []int
		generation  uint32
		foreign     bool
		generic     bool
		completed   bool
		completions float64
	}{
		{name: "native prior witness", frames: []int{0, 1, 2, 3, 4, 5, 6, 5, 6}, generation: 1, completed: true, completions: 1},
		{name: "terminal before bound witness", frames: []int{0, 5, 1, 2, 3, 4, 6, 5}, generation: 1},
		{name: "no intermediate witness", frames: []int{0, 5, 6}, generation: 1},
		{name: "retired zero before terminal", frames: []int{0, 1, 3, 6, 5}, generation: 1},
		{name: "foreign member", frames: []int{0, 1, 3, 5, 6}, generation: 1, foreign: true},
		{name: "stale native generation", frames: []int{0, 1, 3, 5, 6}, generation: 2},
		{name: "observation reset before terminal", frames: []int{0, 1, 3, -1, 5, 6}, generation: 1},
		{name: "observation reset after terminal", frames: []int{0, 1, 3, 5, -1, 6}, generation: 1},
		{name: "scene retry before terminal", frames: []int{0, 1, 3, -2, 5, 6}, generation: 1},
		{name: "interrupted before terminal", frames: []int{0, 1, 3, -3, 5, 6}, generation: 1},
		{name: "completed before terminal", frames: []int{0, 1, 3, -4, 5, 6}, generation: 1, completed: true},
		{name: "generic JS terminal", frames: []int{0, 1, 3, 5, 6}, generation: 1, generic: true},
	} {
		t.Run(trial.name, func(t *testing.T) {
			scenes, err := sunlessCellSpec().resolve()
			if err != nil {
				t.Fatal(err)
			}
			scene := scenes[24]
			key := StorySensorKey{sunlessCrypts, 2, 7}
			binding := scene.bindings[key]
			if binding.ID != "darkblade" || binding.MemberNameHash != 0x5cfe4c22 || binding.CombatantHash != 0xca071555 {
				t.Fatal("actual fixed actor binding differs from its independent identity")
			}
			if trial.foreign {
				binding.MemberNameHash ^= 1
			}
			scene.bindings = map[StorySensorKey]resolvedStrikeBinding{key: binding}
			scenes = map[int32]resolvedStrikeScene{24: scene}
			definition := game.Definition{Activity: "ordinary-coalesced-terminal-test", Source: game.AuthoredStrikeScript(`(function(ctx) {
    function finish() {
        if (!ctx.state.completed && AuthoredStrikeCommon.actorDead(ctx.state, "darkblade")) {
            ctx.state.completed = true;
            ctx.state.completions++;
        }
    }
    ctx.on("activity.created", function() {
        AuthoredStrikeCommon.initialize(ctx.state);
        AuthoredStrikeCommon.enterScene(ctx.state, "crypts");
        ctx.state.completions = 0;
    });
    ctx.on("strike.actor", function(event) { AuthoredStrikeCommon.observeActor(ctx.state, event); finish(); });
    ctx.on("strike.actor.killed", function(event) { AuthoredStrikeCommon.observeKill(ctx.state, event); finish(); });
    ctx.on("restart-observations", function() { AuthoredStrikeCommon.restartObservations(ctx.state); });
    ctx.on("retry-scene", function() { AuthoredStrikeCommon.retry(ctx.state); });
    ctx.on("interrupt", function() { ctx.state.interrupted = true; });
    ctx.on("complete", function() { ctx.state.completed = true; });
})`)}
			runtime, err := game.OpenDefinition(t.Context(), t.Name(), "guardian", definition, nil)
			if err != nil {
				t.Fatal(err)
			}
			if err := runtime.Dispatch(t.Context(), game.Event{ID: "created", Type: "activity.created"}); err != nil {
				t.Fatal(err)
			}
			demand := ActorSensorState{Enabled: true, Generation: resourcePointer(trial.generation)}
			session := &Session{restorationSocket: 1, selectedCore: &selectedAccountCore{
				Catalog: "sunless-cell", Role: SelectedAccountPrimaryStream, ClientSceneInitialized: true, Published: true,
				Join:             SelectedAccountJoin{Identity: SelectedAccountJoinIdentity{CharacterKey: 0x2000000011f35ec8}},
				MissionAuthority: map[StorySensorKey]missionSensorState{key: demand},
			}}
			session.towerBubble.current = &bubbleReference{Index: 24}
			session.towerBubble.purgeReceived = true
			activity := &activityInstance{kind: definition.Activity, game: runtime, sockets: [4]*Session{session}}
			for step, index := range trial.frames {
				if index < 0 {
					kind := "restart-observations"
					if index == -2 {
						kind = "retry-scene"
					} else if index == -3 {
						kind = "interrupt"
					} else if index == -4 {
						kind = "complete"
					}
					if err := runtime.Dispatch(t.Context(), game.Event{ID: fmt.Sprintf("reset/%d", step), Type: kind}); err != nil {
						t.Fatal(err)
					}
					continue
				}
				frame := fixture.Frames[index]
				body, err := hex.DecodeString(frame.RequestBodyHex)
				if err != nil {
					t.Fatal(err)
				}
				if trial.generic && frame.RequestKind == SAIncident {
					state := runtime.Snapshot().State
					if err := runtime.Dispatch(t.Context(), game.Event{ID: "generic-terminal", Type: "strike.actor.killed", Data: map[string]any{
						"name": "darkblade", "killed": true, "requiresDeathWitness": true, "authorityGeneration": trial.generation,
						"scene": state["scene"], "epoch": state["sceneEpoch"], "observationEpoch": state["observationEpoch"],
					}}); err != nil {
						t.Fatal(err)
					}
					continue
				}
				request := SelectedAccountRequest{Kind: frame.RequestKind, Body: body}
				commitActorInputForTest(t, session.selectedCore, request)
				if err := activity.authoredStrikeInput(t.Context(), session, request, scenes); err != nil {
					t.Fatal(err)
				}
			}
			state := runtime.Snapshot().State
			if state["completed"] != trial.completed {
				t.Fatalf("native ordered admission completed=%v, want%v: %+v", state["completed"], trial.completed, state)
			}
			if state["completions"] != trial.completions {
				t.Fatal("duplicate native terminal/getter changed completion count", state)
			}
		})
	}
}
