package bap

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

type tankDestructionFixture struct {
	Frames []struct {
		FrameOrder     int                 `json:"frame_order"`
		Time           float64             `json:"time"`
		RequestKind    SelectedAccountKind `json:"request_kind"`
		RequestBodyHex string              `json:"request_body_hex"`
	} `json:"frames"`
}

func loadTankDestructionFixture(t *testing.T) tankDestructionFixture {
	t.Helper()
	path, err := resolveRepoRelativePath("testdata/research/ps3/analysis/20261009-dreadnaught-trials/shield-tank-terminal-getters-independent.json")
	if err != nil {
		t.Fatal(err)
	}
	blob, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if fmt.Sprintf("%x", sha256.Sum256(blob)) != "1603782d96cf3dd1658bdf1200d47f84d9dff3799db46c9f2a96a59eafe41d08" {
		t.Fatal("independent tank terminal fixture changed")
	}
	var fixture tankDestructionFixture
	if err := json.Unmarshal(blob, &fixture); err != nil || len(fixture.Frames) != 7 {
		t.Fatal("missing independently decoded seven native requests", err)
	}
	return fixture
}

func tankFixtureRequest(t *testing.T, fixture tankDestructionFixture, index int) SelectedAccountRequest {
	t.Helper()
	frame := fixture.Frames[index]
	body, err := hex.DecodeString(frame.RequestBodyHex)
	if err != nil {
		t.Fatal(err)
	}
	return SelectedAccountRequest{Kind: frame.RequestKind, Body: body}
}

func TestAuthoredStrikeVehicleDestructionClassIsNarrow(t *testing.T) {
	fixture := loadTankDestructionFixture(t)
	request := tankFixtureRequest(t, fixture, 5)
	incident, err := DecodeStoryIncident(request.Body)
	if err != nil {
		t.Fatal(err)
	}
	report, err := DecodeCombatIncident(incident)
	if err != nil {
		t.Fatal(err)
	}
	if report.Context.Header.Subject.Key != 0x2000000011f35ec8 ||
		report.Attacker.ownedBy(report.Context.Header.Subject) ||
		*report.Victim.Identity.CombatantNameHash != shieldTankCombatant || *report.Victim.Unknown10 != 0xbf231591 ||
		len(report.CompatibleTails) != 1 || report.CompatibleTails[0].Schema != 0x80803021 {
		t.Fatal("canonical nonplayer tank identity or tail differs", report)
	}
	if kind, _, _ := classifyMissionCombat(incident); kind == "kill" {
		t.Fatal("vehicle destruction acquired player-kill classification")
	}
	for _, trial := range []struct {
		name   string
		change func(*StoryIncident, *CombatIncident)
		want   bool
	}{
		{"native vehicle case", func(*StoryIncident, *CombatIncident) {}, true},
		{"missing contextual event", func(in *StoryIncident, _ *CombatIncident) { in.Events = []uint16{606} }, false},
		{"missing combat event", func(in *StoryIncident, _ *CombatIncident) { in.Events = []uint16{1385} }, false},
		{"extra event", func(in *StoryIncident, _ *CombatIncident) { in.Events = []uint16{606, 1385, 180} }, false},
		{"ordinary victim", func(_ *StoryIncident, out *CombatIncident) { out.Victim.Identity.Unknown01 = false }, false},
		{"untyped victim", func(_ *StoryIncident, out *CombatIncident) { out.Victim.Identity.Unknown00 = false }, false},
		{"adjacent victim class", func(_ *StoryIncident, out *CombatIncident) { out.Victim.Identity.Unknown02 = true }, false},
		{"player victim key", func(_ *StoryIncident, out *CombatIncident) { out.Victim.CharacterKey = resourcePointer(uint64(1)) }, false},
		{"missing victim key", func(_ *StoryIncident, out *CombatIncident) { out.Victim.CharacterKey = nil }, false},
		{"ordinary attacker", func(_ *StoryIncident, out *CombatIncident) { out.Attacker.Identity.Unknown01 = false }, false},
		{"untyped attacker", func(_ *StoryIncident, out *CombatIncident) { out.Attacker.Identity.Unknown00 = false }, false},
		{"adjacent attacker class", func(_ *StoryIncident, out *CombatIncident) { out.Attacker.Identity.Unknown02 = true }, false},
		{"player attacker key", func(_ *StoryIncident, out *CombatIncident) { out.Attacker.CharacterKey = resourcePointer(uint64(1)) }, false},
		{"missing attacker key", func(_ *StoryIncident, out *CombatIncident) { out.Attacker.CharacterKey = nil }, false},
		{"ambiguous tail", func(_ *StoryIncident, out *CombatIncident) {
			out.CompatibleTails = append(out.CompatibleTails, out.CompatibleTails[0])
		}, false},
	} {
		t.Run(trial.name, func(t *testing.T) {
			in, out := incident, report
			out.CompatibleTails = append([]CombatIncidentTail(nil), report.CompatibleTails...)
			trial.change(&in, &out)
			if got := authoredStrikeFixedActorDestructionReport(in, out); got != trial.want {
				t.Fatalf("typed destruction accepted=%t, want%t", got, trial.want)
			}
		})
	}
}

func TestAuthoredStrikeVehicleDestructionNeedsPriorLifetimeAndLaterRetirement(t *testing.T) {
	fixture := loadTankDestructionFixture(t)
	for _, trial := range []struct {
		name       string
		frames     []int
		generation uint32
		foreign    string
		want       float64
	}{
		{"native sequence", []int{0, 1, 2, 3, 4, 5, 6, 5, 6}, 1, "", 1},
		{"duplicate cannot move boundary", []int{0, 1, 2, 5, 3, 5, 4, 5, 6}, 1, "", 1},
		{"later witness cannot upgrade report", []int{0, 5, 1, 2, 3, 4, 5, 6}, 1, "", 0},
		{"missing native generation", []int{1, 2, 3, 4, 5, 6}, 1, "", 0},
		{"missing prior bound witness", []int{0, 2, 3, 4, 5, 6}, 1, "", 0},
		{"retirement before report", []int{0, 1, 2, 3, 4, 6, 5}, 1, "", 0},
		{"missing later retirement", []int{0, 1, 2, 3, 4, 5}, 1, "", 0},
		{"authority witness mismatch", []int{0, 1, 2, 3, 4, 5, 6}, 2, "", 0},
		{"foreign member", []int{0, 1, 2, 3, 4, 5, 6}, 1, "member", 0},
		{"foreign combatant", []int{0, 1, 2, 3, 4, 5, 6}, 1, "combatant", 0},
		{"foreign subject", []int{0, 1, 2, 3, 4, 5, 6}, 1, "subject", 0},
		{"observation reset before report", []int{0, 1, 2, 3, 4, -1, 5, 6}, 1, "", 0},
		{"observation reset after report", []int{0, 1, 2, 3, 4, 5, -1, 6}, 1, "", 0},
		{"scene replacement after report", []int{0, 1, 2, 3, 4, 5, -2, 6}, 1, "", 0},
		{"interrupted before report", []int{0, 1, 2, 3, 4, -3, 5, 6}, 1, "", 0},
		{"completed before report", []int{0, 1, 2, 3, 4, -4, 5, 6}, 1, "", 0},
		{"generic kill cannot supply destruction proof", []int{0, 1, -5, 6}, 1, "", 0},
	} {
		t.Run(trial.name, func(t *testing.T) {
			scenes, err := shieldBrothersSpec().resolve()
			if err != nil {
				t.Fatal(err)
			}
			scene := scenes[96]
			key := StorySensorKey{shieldHold, 2, 29}
			binding := scene.bindings[key]
			if binding.CombatantHash != shieldTankCombatant || binding.MemberNameHash != 0xbf231591 {
				t.Fatal("production tank binding differs from independent fixture", binding)
			}
			if trial.foreign == "member" {
				binding.MemberNameHash ^= 1
			} else if trial.foreign == "combatant" {
				binding.CombatantHash ^= 1
			}
			scene.bindings = map[StorySensorKey]resolvedStrikeBinding{key: binding}
			scenes = map[int32]resolvedStrikeScene{96: scene}
			definition := game.Definition{Activity: "fixed-vehicle-destruction-test", Source: game.AuthoredStrikeScript(`(function(ctx) {
    function finish() {
        if (ctx.state.completed || !AuthoredStrikeCommon.actorDead(ctx.state, "tank")) return;
        ctx.state.completed = true;
        ctx.state.destructions++;
    }
    ctx.on("activity.created", function() {
        AuthoredStrikeCommon.initialize(ctx.state);
        AuthoredStrikeCommon.enterScene(ctx.state, "hold");
        ctx.state.destructions = 0;
    });
    ctx.on("strike.actor", function(event) { AuthoredStrikeCommon.observeActor(ctx.state, event); finish(); });
    ctx.on("strike.actor.destroyed", function(event) { AuthoredStrikeCommon.observeDestruction(ctx.state, event); finish(); });
    ctx.on("strike.actor.killed", function(event) { AuthoredStrikeCommon.observeKill(ctx.state, event); finish(); });
    ctx.on("restart", function() { AuthoredStrikeCommon.restartObservations(ctx.state); });
    ctx.on("replace", function() { AuthoredStrikeCommon.retry(ctx.state); });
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
			character := uint64(0x2000000011f35ec8)
			if trial.foreign == "subject" {
				character++
			}
			session := &Session{restorationSocket: 1, selectedCore: &selectedAccountCore{
				Catalog: "shield-brothers", Role: SelectedAccountPrimaryStream, ClientSceneInitialized: true, Published: true,
				Join: SelectedAccountJoin{Identity: SelectedAccountJoinIdentity{CharacterKey: character}},
				MissionAuthority: map[StorySensorKey]missionSensorState{key: ActorSensorState{
					Enabled: true, Generation: resourcePointer(trial.generation)}},
			}}
			session.towerBubble.current = &bubbleReference{Index: 96}
			session.towerBubble.purgeReceived = true
			activity := &activityInstance{kind: definition.Activity, game: runtime, sockets: [4]*Session{session}}
			retirementSeen := false
			for step, index := range trial.frames {
				if index < 0 {
					kind := map[int]string{-1: "restart", -2: "replace", -3: "interrupt", -4: "complete", -5: "strike.actor.killed"}[index]
					state := runtime.Snapshot().State
					data := map[string]any{"name": "tank", "destroyed": true, "authorityGeneration": trial.generation,
						"scene": state["scene"], "epoch": state["sceneEpoch"], "observationEpoch": state["observationEpoch"]}
					if index == -5 {
						data["killed"], data["requiresDeathWitness"] = true, true
					}
					if err := runtime.Dispatch(t.Context(), game.Event{ID: fmt.Sprintf("control/%d", step), Type: kind, Data: data}); err != nil {
						t.Fatal(err)
					}
					continue
				}
				request := tankFixtureRequest(t, fixture, index)
				commitActorInputForTest(t, session.selectedCore, request)
				if err := activity.authoredStrikeInput(t.Context(), session, request, scenes); err != nil {
					t.Fatal(err)
				}
				retirementSeen = retirementSeen || index == 6
				if !retirementSeen && runtime.Snapshot().State["destructions"] != float64(0) {
					t.Fatal("destruction advanced before the fresh retirement getter", index)
				}
			}
			if trial.name == "generic kill cannot supply destruction proof" {
				// Exercise the accepted ordinary kill path with a subsequent
				// coalesced retiredzero negative control. This derived getter is
				// outside the unchanged native seven-request positive fixture.
				state := runtime.Snapshot().State
				if err := runtime.Dispatch(t.Context(), game.Event{ID: "generic-retired-zero", Type: "strike.actor",
					Data: map[string]any{"name": "tank", "sequence": 120, "generation": 1, "authorityGeneration": 1,
						"bodyVitality": 0, "retired": true, "scene": state["scene"], "epoch": state["sceneEpoch"],
						"observationEpoch": state["observationEpoch"]}}); err != nil {
					t.Fatal(err)
				}
				actor := runtime.Snapshot().State["actors"].(map[string]any)["tank"].(map[string]any)
				if actor["killReported"] != true || actor["destructionReported"] != nil {
					t.Fatal("ordinary kill did not exercise its distinct terminal proof", actor)
				}
			}
			state := runtime.Snapshot().State
			if state["destructions"] != trial.want {
				t.Fatalf("destructions=%v, want%v: %+v", state["destructions"], trial.want, state)
			}
			stats := state["stats"].(map[string]any)
			if stats["kills"] != float64(0) || stats["deaths"] != float64(0) {
				t.Fatal("fixed actor destruction changed player combat statistics", stats)
			}
			if trial.name == "duplicate cannot move boundary" {
				actor := state["actors"].(map[string]any)["tank"].(map[string]any)
				if actor["destructionSequence"] != float64(116) {
					t.Fatal("duplicate terminal moved the original getter boundary", actor)
				}
			}
		})
	}
}
