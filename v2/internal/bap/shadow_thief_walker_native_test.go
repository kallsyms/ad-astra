package bap

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"slices"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

type shadowWalkerTerminalFixture struct {
	Frames []struct {
		FrameOrder     int                 `json:"frame_order"`
		Time           float64             `json:"time"`
		RequestKind    SelectedAccountKind `json:"request_kind"`
		RequestBodyHex string              `json:"request_body_hex"`
		ActorSequence  uint32              `json:"actor_sequence"`
	} `json:"frames"`
}

func loadShadowWalkerTerminalFixture(t *testing.T) shadowWalkerTerminalFixture {
	t.Helper()
	path, err := resolveRepoRelativePath("testdata/research/rpcs3/analysis/20261009-shadow-replay/walker-terminal-getters.json")
	if err != nil {
		t.Fatal(err)
	}
	blob, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if fmt.Sprintf("%x", sha256.Sum256(blob)) != "0c06e70c19a05d87ace54565713df193fc1923437c4f8ebd7f6d23cff0380252" {
		t.Fatal("independently decoded native Walker window changed")
	}
	var fixture shadowWalkerTerminalFixture
	if err := json.Unmarshal(blob, &fixture); err != nil || len(fixture.Frames) != 10 {
		t.Fatal("missing ten unchanged native requests", err)
	}
	return fixture
}

func shadowWalkerFixtureRequest(t *testing.T, fixture shadowWalkerTerminalFixture, index int) SelectedAccountRequest {
	t.Helper()
	frame := fixture.Frames[index]
	body, err := hex.DecodeString(frame.RequestBodyHex)
	if err != nil {
		t.Fatal(err)
	}
	return SelectedAccountRequest{Kind: frame.RequestKind, Body: body}
}

func TestShadowWalkerNativeTerminalClassAndOrdering(t *testing.T) {
	fixture := loadShadowWalkerTerminalFixture(t)
	key := StorySensorKey{shadowKetch, 2, 98}
	var terminalTime, retiredTime float64
	for index, frame := range fixture.Frames {
		request := shadowWalkerFixtureRequest(t, fixture, index)
		if request.Kind == SAIncident {
			incident, err := DecodeStoryIncident(request.Body)
			if err != nil || !slices.Equal(incident.Events, []uint16{606, 2279, 950}) {
				t.Fatal("captured terminal tags differ", incident.Events, err)
			}
			report, err := DecodeCombatIncident(incident)
			if err != nil || !report.Attacker.ownedBy(report.Context.Header.Subject) ||
				report.Context.Header.Subject.Key != 0x2000000011f35ec8 ||
				report.Victim.Identity.CombatantNameHash == nil || *report.Victim.Identity.CombatantNameHash != 0x9c15d791 ||
				report.Victim.Unknown10 == nil || *report.Victim.Unknown10 != 0x6dcfb1b9 ||
				!report.Victim.Identity.Unknown00 || !report.Victim.Identity.Unknown01 || report.Victim.Identity.Unknown02 ||
				report.Victim.CharacterKey == nil || *report.Victim.CharacterKey != 0 ||
				len(report.CompatibleTails) != 1 || report.CompatibleTails[0].Schema != 0x80803021 {
				t.Fatal("canonical owned Walker identity/tail differs", report, err)
			}
			if kind, _, _ := classifyMissionCombat(incident); kind != "" {
				t.Fatal("special Walker report changed player kill classification", kind)
			}
			if !authoredStrikeFixedActorDestructionReport(incident, report) || authoredStrikeFixedActorTerminal(incident, report) {
				t.Fatal("Walker must use the separate destruction/later-getter policy")
			}
			terminalTime = frame.Time
			continue
		}
		update, err := DecodeStorySense(request.Body)
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, record := range update.Records {
			if record.Sensor != key {
				continue
			}
			found = true
			if record.Sequence != frame.ActorSequence {
				t.Fatal("retained sequence differs", record.Sequence, frame.ActorSequence)
			}
			if record.Sequence == 2 && record.NativeFields[0] != 1 {
				t.Fatal("native generation seed is missing", record.NativeFields)
			}
			wanted := map[uint32]uint64{189: 13, 374: 11, 375: 9, 376: 7, 386: 1, 388: 0}
			if body, present := wanted[record.Sequence]; present && record.NativeFields[8] != body {
				t.Fatal("real damage/death getter differs", record.Sequence, record.NativeFields)
			}
			retired := uint64(0)
			if record.Sequence == 388 {
				retired, retiredTime = 1, frame.Time
			}
			if record.NativeFields[10] != retired {
				t.Fatal("native retirement differs", record.Sequence, record.NativeFields)
			}
		}
		if !found {
			t.Fatal("compact frame lost its actual Walker getter", frame.FrameOrder)
		}
	}
	if terminalTime == 0 || retiredTime <= terminalTime || retiredTime-terminalTime > .561 {
		t.Fatal("native terminal must precede final retirement by about560ms", terminalTime, retiredTime)
	}
}

func TestShadowWalkerDestructionClassRejectsAdjacentReports(t *testing.T) {
	request := shadowWalkerFixtureRequest(t, loadShadowWalkerTerminalFixture(t), 8)
	incident, err := DecodeStoryIncident(request.Body)
	if err != nil {
		t.Fatal(err)
	}
	report, err := DecodeCombatIncident(incident)
	if err != nil {
		t.Fatal(err)
	}
	for _, trial := range []struct {
		name   string
		change func(*StoryIncident, *CombatIncident)
	}{
		{"foreign companion", func(in *StoryIncident, _ *CombatIncident) { in.Events = []uint16{606, 2279, 951} }},
		{"extra tag", func(in *StoryIncident, _ *CombatIncident) { in.Events = []uint16{606, 2279, 950, 180} }},
		{"missing lethal class", func(in *StoryIncident, _ *CombatIncident) { in.Events = []uint16{606, 950} }},
		{"Cyclops companion", func(in *StoryIncident, _ *CombatIncident) { in.Events = []uint16{606, 2279, 180} }},
		{"foreign attacker", func(_ *StoryIncident, out *CombatIncident) { out.Attacker.CharacterKey = resourcePointer(uint64(1)) }},
		{"ordinary victim", func(_ *StoryIncident, out *CombatIncident) { out.Victim.Identity.Unknown01 = false }},
		{"non-AI victim", func(_ *StoryIncident, out *CombatIncident) { out.Victim.Identity.Unknown00 = false }},
		{"adjacent victim kind", func(_ *StoryIncident, out *CombatIncident) { out.Victim.Identity.Unknown02 = true }},
		{"player victim", func(_ *StoryIncident, out *CombatIncident) { out.Victim.CharacterKey = resourcePointer(uint64(1)) }},
		{"absent victim key", func(_ *StoryIncident, out *CombatIncident) { out.Victim.CharacterKey = nil }},
		{"ambiguous schema", func(_ *StoryIncident, out *CombatIncident) {
			out.CompatibleTails = append(out.CompatibleTails, out.CompatibleTails[0])
		}},
	} {
		t.Run(trial.name, func(t *testing.T) {
			in, out := incident, report
			out.CompatibleTails = append([]CombatIncidentTail(nil), report.CompatibleTails...)
			trial.change(&in, &out)
			if authoredStrikeFixedActorDestructionReport(in, out) {
				t.Fatal("adjacent report gained Walker destruction admission")
			}
		})
	}
}

func TestShadowWalkerNativeDestructionLifetimeGuards(t *testing.T) {
	fixture := loadShadowWalkerTerminalFixture(t)
	for _, trial := range []struct {
		name       string
		frames     []int
		generation uint32
		foreign    string
		want       float64
	}{
		{"native sequence", []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 8, 9}, 1, "", 1},
		{"zero alone", []int{0, 1, 6, 7, 9}, 1, "", 0},
		{"missing generation", []int{1, 6, 7, 8, 9}, 1, "", 0},
		{"unbound allocation", []int{0, 8, 9}, 1, "", 0},
		{"full health only", []int{0, -6, 8, 9}, 1, "", 0},
		{"later witness cannot upgrade", []int{0, 8, 1, 6, 7, 8, 9}, 1, "", 0},
		{"retired first", []int{0, 1, 6, 7, 9, 8}, 1, "", 0},
		{"missing later retirement", []int{0, 1, 6, 7, 8}, 1, "", 0},
		{"stale generation", []int{0, 1, 6, 7, 8, 9}, 2, "", 0},
		{"foreign AI", []int{0, 1, 6, 7, 8, 9}, 1, "combatant", 0},
		{"foreign member", []int{0, 1, 6, 7, 8, 9}, 1, "member", 0},
		{"foreign selected subject", []int{0, 1, 6, 7, 8, 9}, 1, "subject", 0},
		{"observation reset before terminal", []int{0, 1, 6, 7, -1, 8, 9}, 1, "", 0},
		{"observation reset after terminal", []int{0, 1, 6, 7, 8, -1, 9}, 1, "", 0},
		{"scene replacement", []int{0, 1, 6, 7, 8, -2, 9}, 1, "", 0},
		{"interrupted", []int{0, 1, 6, 7, -3, 8, 9}, 1, "", 0},
		{"generic JS kill", []int{0, 1, 6, 7, -5, 9}, 1, "", 0},
	} {
		t.Run(trial.name, func(t *testing.T) {
			scenes, err := shadowThiefSpec().resolve()
			if err != nil {
				t.Fatal(err)
			}
			key := StorySensorKey{shadowKetch, 2, 98}
			scene := scenes[56]
			binding := scene.bindings[key]
			if binding.CombatantHash != 0x9c15d791 || binding.MemberNameHash != 0x6dcfb1b9 {
				t.Fatal("production binding differs from actual native identity", binding)
			}
			if trial.foreign == "combatant" {
				binding.CombatantHash ^= 1
			} else if trial.foreign == "member" {
				binding.MemberNameHash ^= 1
			}
			scene.bindings = map[StorySensorKey]resolvedStrikeBinding{key: binding}
			scenes = map[int32]resolvedStrikeScene{56: scene}
			definition := game.Definition{Activity: "walker-lifetime-test", Source: game.AuthoredStrikeScript(`(function(ctx) {
    function finish() {
        if (ctx.state.completed || !AuthoredStrikeCommon.actorDead(ctx.state, "walker")) return;
        ctx.state.completed = true;
        ctx.state.destructions++;
    }
    ctx.on("activity.created", function() {
        AuthoredStrikeCommon.initialize(ctx.state);
        AuthoredStrikeCommon.enterScene(ctx.state, "ketch");
        ctx.state.destructions = 0;
    });
    ctx.on("strike.actor", function(event) { AuthoredStrikeCommon.observeActor(ctx.state, event); finish(); });
    ctx.on("strike.actor.destroyed", function(event) { AuthoredStrikeCommon.observeDestruction(ctx.state, event); finish(); });
    ctx.on("strike.actor.killed", function(event) { AuthoredStrikeCommon.observeKill(ctx.state, event); finish(); });
    ctx.on("restart", function() { AuthoredStrikeCommon.restartObservations(ctx.state); });
    ctx.on("replace", function() { AuthoredStrikeCommon.retry(ctx.state); });
    ctx.on("interrupt", function() { ctx.state.interrupted = true; });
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
				Catalog: "shadow-thief", Role: SelectedAccountPrimaryStream, ClientSceneInitialized: true, Published: true,
				Join:             SelectedAccountJoin{Identity: SelectedAccountJoinIdentity{CharacterKey: character}},
				MissionAuthority: map[StorySensorKey]missionSensorState{key: ActorSensorState{Enabled: true, Generation: resourcePointer(trial.generation)}},
			}}
			session.towerBubble.current = &bubbleReference{Index: 56}
			session.towerBubble.purgeReceived = true
			activity := &activityInstance{kind: definition.Activity, game: runtime, sockets: [4]*Session{session}}
			for step, index := range trial.frames {
				if index < 0 {
					kind := map[int]string{-1: "restart", -2: "replace", -3: "interrupt", -5: "strike.actor.killed", -6: "strike.actor"}[index]
					state := runtime.Snapshot().State
					data := map[string]any{"name": "walker", "authorityGeneration": trial.generation,
						"scene": state["scene"], "epoch": state["sceneEpoch"], "observationEpoch": state["observationEpoch"]}
					if index == -5 {
						data["killed"], data["requiresDeathWitness"] = true, true
					} else if index == -6 {
						data["generation"], data["sequence"], data["bodyVitality"], data["retired"] = 1, 77, 15, false
					}
					if err := runtime.Dispatch(t.Context(), game.Event{ID: fmt.Sprintf("control/%d", step), Type: kind, Data: data}); err != nil {
						t.Fatal(err)
					}
					continue
				}
				request := shadowWalkerFixtureRequest(t, fixture, index)
				commitActorInputForTest(t, session.selectedCore, request)
				if err := activity.authoredStrikeInput(t.Context(), session, request, scenes); err != nil {
					t.Fatal(err)
				}
				if index != 9 && runtime.Snapshot().State["destructions"] != float64(0) && step < len(trial.frames)-2 {
					t.Fatal("destruction advanced before its later getter", index)
				}
			}
			state := runtime.Snapshot().State
			if state["destructions"] != trial.want {
				t.Fatalf("destructions=%v want%v, actors=%v", state["destructions"], trial.want, state["actors"])
			}
			if !reflect.DeepEqual(state["stats"], map[string]any{"kills": float64(0), "deaths": float64(0), "precision": float64(0), "primary": float64(0)}) {
				t.Fatal("Walker destruction manufactured player combat credit", state["stats"])
			}
		})
	}
}
