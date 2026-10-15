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

type actorLifecycleFrame struct {
	Frame  int                 `json:"frame"`
	Kind   SelectedAccountKind `json:"kind"`
	Hex    string              `json:"inner_hex"`
	Bytes  int                 `json:"inner_bytes"`
	SHA256 string              `json:"inner_sha256"`
}

type actorLifecycleCase struct {
	Name              string              `json:"name"`
	Initial           actorLifecycleFrame `json:"initial"`
	Before            actorLifecycleFrame `json:"before"`
	Terminal          actorLifecycleFrame `json:"terminal"`
	After             actorLifecycleFrame `json:"after"`
	LatestSequence    uint32              `json:"latest_sequence"`
	RetiredSequence   uint32              `json:"retired_sequence"`
	PriorIntermediate bool                `json:"prior_intermediate"`
}

type actorLifecycleFixture struct {
	Cases  []actorLifecycleCase `json:"cases"`
	Player actorLifecycleFrame  `json:"admission_player"`
	Birth  struct {
		Frame      int    `json:"frame"`
		Generation uint32 `json:"generation"`
		Bits       int    `json:"bits"`
		Hex        string `json:"payload_hex"`
	} `json:"authority_birth"`
}

func loadActorLifecycleFixture(t *testing.T) actorLifecycleFixture {
	t.Helper()
	blob, err := os.ReadFile("testdata/fixed-actor-terminal-lifecycle.json")
	if err != nil {
		t.Fatal(err)
	}
	if fmt.Sprintf("%x", sha256.Sum256(blob)) != "2346dee7a2474ed9da7a765ff6fbaad7cfc90d4c45a195c4bfc7758f9c10b07e" {
		t.Fatal("independent lifecycle fixture changed")
	}
	var fixture actorLifecycleFixture
	if err := json.Unmarshal(blob, &fixture); err != nil || len(fixture.Cases) != 7 {
		t.Fatal("missing seven complete native terminal triplets", err)
	}
	return fixture
}

func actorLifecycleRequest(t *testing.T, frame actorLifecycleFrame) SelectedAccountRequest {
	t.Helper()
	body, err := hex.DecodeString(frame.Hex)
	if err != nil || len(body) != frame.Bytes || fmt.Sprintf("%x", sha256.Sum256(body)) != frame.SHA256 {
		t.Fatal("captured complete inner request changed", frame.Frame, err)
	}
	return SelectedAccountRequest{Kind: frame.Kind, Body: body}
}

type actorLifecycleTrial struct {
	activity *activityInstance
	session  *Session
	scenes   map[int32]resolvedStrikeScene
	fixture  actorLifecycleFixture
	key      StorySensorKey
}

func newActorLifecycleTrial(t *testing.T, captured actorLifecycleCase) actorLifecycleTrial {
	t.Helper()
	fixture := loadActorLifecycleFixture(t)
	scenes, err := darkBeyondSpec().resolve()
	if err != nil {
		t.Fatal(err)
	}
	scene := scenes[24]
	var key StorySensorKey
	for candidate, binding := range scene.bindings {
		if binding.ID == captured.Name {
			key = candidate
		}
	}
	binding, found := scene.bindings[key]
	if !found || key.Variant != 2 || !binding.RequireDeathWitness {
		t.Fatal("missing exact fixed source binding")
	}
	incident, err := DecodeStoryIncident(actorLifecycleRequest(t, captured.Terminal).Body)
	if err != nil {
		t.Fatal(err)
	}
	report, err := DecodeCombatIncident(incident)
	if err != nil || report.Victim.Identity.CombatantNameHash == nil || report.Victim.Unknown10 == nil ||
		*report.Victim.Identity.CombatantNameHash != binding.CombatantHash || *report.Victim.Unknown10 != binding.MemberNameHash {
		t.Fatal("source fixed combatant/member does not match native terminal", err)
	}
	definition := game.Definition{Activity: "actor-terminal-lifecycle-test", Source: game.AuthoredStrikeScript(`(function(ctx) {
    function check() {
        Object.keys(ctx.state.actors).forEach(function(name) {
            if (AuthoredStrikeCommon.actorDead(ctx.state, name)) ctx.state.cleared[name] = true;
        });
    }
    ctx.on("activity.created", function() {
        AuthoredStrikeCommon.initialize(ctx.state);
        AuthoredStrikeCommon.enterScene(ctx.state, "temple");
        ctx.state.cleared = {};
    });
    ctx.on("strike.actor", function(event) { AuthoredStrikeCommon.observeActor(ctx.state, event); check(); });
    ctx.on("strike.actor.killed", function(event) { AuthoredStrikeCommon.observeKill(ctx.state, event); check(); });
    ctx.on("strike.actor.destroyed", function(event) { AuthoredStrikeCommon.observeDestruction(ctx.state, event); check(); });
    ctx.on("test.restart", function() { AuthoredStrikeCommon.restartObservations(ctx.state); });
    ctx.on("test.reentry", function() { AuthoredStrikeCommon.retry(ctx.state); });
    ctx.on("test.interrupt", function() { ctx.state.interrupted = true; });
    ctx.on("test.complete", function() { ctx.state.completed = true; });
})`)}
	runtime, err := game.OpenDefinition(t.Context(), t.Name(), "guardian", definition, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := runtime.Dispatch(t.Context(), game.Event{ID: "created", Type: "activity.created"}); err != nil {
		t.Fatal(err)
	}
	player, err := DecodeStorySense(actorLifecycleRequest(t, fixture.Player).Body)
	if err != nil || len(player.Records) != 1 {
		t.Fatal("complete native readiness", err)
	}
	observation := player.Records[0]
	if observation.PlayerState == nil || observation.PlayerState.Core.ContentOrdinal != 3 ||
		!observation.PlayerState.Core.Ready() || !observation.PlayerState.Core.Started() ||
		fixture.Player.Frame >= fixture.Birth.Frame || fixture.Birth.Frame >= captured.Before.Frame {
		t.Fatal("current24 Ready/Started and enabled birth did not precede the terminal lifecycle")
	}
	// Verify the normal typed actor authority exactly reproduces the captured
	// enabled-generation1 birth. Transform/route/commands/passengers are absent.
	actor := ActorSensorState{Enabled: true, Generation: resourcePointer(fixture.Birth.Generation)}
	publication, err := actor.record(false)
	if err != nil || publication.Bits != fixture.Birth.Bits || hex.EncodeToString(publication.Data) != fixture.Birth.Hex {
		t.Fatal("normal authority differs from the independent native birth", publication, err)
	}
	core := &selectedAccountCore{Catalog: "moon", Role: SelectedAccountPrimaryStream, Published: true,
		ClientSceneInitialized: true, Story: &storyMissionState{Started: true},
		Admission:        &ActivityAdmissionLayout{Registry: 0x4786c0e0, FirstPlayer: 5, PlayerSlots: 20},
		Join:             SelectedAccountJoin{Identity: SelectedAccountJoinIdentity{CharacterKey: 0x2000000011f35ec8}},
		MissionAuthority: map[StorySensorKey]missionSensorState{key: actor},
		Senses:           map[StorySensorKey]StorySenseRecord{observation.Sensor: observation}}
	session := &Session{selectedCoreOwned: true, selectedCore: core, restorationSocket: 1, resourceJoinGeneration: 1}
	session.restorationWire().current = &bubbleReference{Index: 24, Ordinal: 3}
	session.restorationWire().active = true
	activity := &activityInstance{kind: definition.Activity, game: runtime, sockets: [4]*Session{session}}
	session.activity = activity
	return actorLifecycleTrial{activity, session, scenes, fixture, key}
}

func (trial actorLifecycleTrial) send(t *testing.T, frame actorLifecycleFrame) {
	t.Helper()
	request := actorLifecycleRequest(t, frame)
	commitActorInputForTest(t, trial.session.selectedCore, request)
	if err := trial.activity.authoredStrikeInput(t.Context(), trial.session, request, trial.scenes); err != nil {
		t.Fatal(err)
	}
}

func (trial actorLifecycleTrial) control(t *testing.T, kind string) {
	t.Helper()
	if err := trial.activity.game.Dispatch(t.Context(), game.Event{ID: kind, Type: "test." + kind}); err != nil {
		t.Fatal(err)
	}
}

func (trial actorLifecycleTrial) cleared(name string) bool {
	cleared := trial.activity.game.Snapshot().State["cleared"].(map[string]any)
	return cleared[name] == true
}

func TestAuthoredStrikeActorLifecycleCapturedTerminals(t *testing.T) {
	fixture := loadActorLifecycleFixture(t)
	for _, captured := range fixture.Cases {
		t.Run(captured.Name, func(t *testing.T) {
			trial := newActorLifecycleTrial(t, captured)
			trial.send(t, captured.Initial)
			trial.send(t, captured.Before)
			trial.send(t, captured.Terminal)
			trial.send(t, captured.Terminal)
			if trial.cleared(captured.Name) {
				t.Fatal("terminal cleared before a newer retiredzero getter")
			}
			trial.send(t, captured.After)
			trial.send(t, captured.Terminal)
			trial.send(t, captured.After)
			if !trial.cleared(captured.Name) {
				t.Fatal("captured current-life terminal did not clear")
			}
			state := trial.activity.game.Snapshot().State
			actor := state["actors"].(map[string]any)[captured.Name].(map[string]any)
			if actor["sequence"] != float64(captured.RetiredSequence) {
				t.Fatal("native sequence changed", actor)
			}
			if !captured.PriorIntermediate && actor["boundWitness"] == true {
				t.Fatal("one-shot invented an intermediate vitality witness")
			}
			incident, err := DecodeStoryIncident(actorLifecycleRequest(t, captured.Terminal).Body)
			if err != nil {
				t.Fatal(err)
			}
			kind, _, _ := classifyMissionCombat(incident)
			if captured.Name[:11] == "gate-thrall" {
				if kind != "" || actor["killReported"] == true || actor["destructionReported"] != true ||
					actor["destructionSequence"] != float64(captured.LatestSequence) {
					t.Fatal("NPC destruction acquired personal kill proof", actor)
				}
			} else if kind != "kill" || actor["killReported"] != true {
				t.Fatal("owned terminal lost its kill class")
			}
			stats := state["stats"].(map[string]any)
			if stats["kills"] != float64(0) || stats["deaths"] != float64(0) {
				t.Fatal("encounter bookkeeping changed personal statistics", stats)
			}
		})
	}
}

func TestAuthoredStrikeActorLifecycleRejectsWrongContexts(t *testing.T) {
	fixture := loadActorLifecycleFixture(t)
	for _, captured := range []actorLifecycleCase{fixture.Cases[0], fixture.Cases[3]} {
		t.Run(captured.Name, func(t *testing.T) {
			for _, name := range []string{"no-prior", "zero-first", "missing-native-generation", "retired-before", "no-later", "reset-before", "reset-between", "reentry-between", "disabled", "wrong-generation", "unpublished", "publishing", "pending-load", "not-ready", "not-started", "foreign-subject", "foreign-member", "ambiguous-member", "foreign-socket", "interrupt", "complete", "duplicate-no-upgrade", "duplicate-after-reset", "duplicate-after-reentry", "duplicate-after-disabled"} {
				t.Run(name, func(t *testing.T) {
					trial := newActorLifecycleTrial(t, captured)
					core := trial.session.selectedCore
					if name == "disabled" || name == "duplicate-after-disabled" {
						actor := core.MissionAuthority[trial.key].(ActorSensorState)
						actor.Enabled = false
						core.MissionAuthority[trial.key] = actor
					}
					if name != "no-prior" && name != "zero-first" {
						if name != "missing-native-generation" {
							trial.send(t, captured.Initial)
						}
						trial.send(t, captured.Before)
					}
					switch name {
					case "zero-first", "retired-before":
						trial.send(t, captured.After)
					case "reset-before":
						trial.control(t, "restart")
					case "wrong-generation":
						actor := core.MissionAuthority[trial.key].(ActorSensorState)
						actor.Generation = resourcePointer(uint32(2))
						core.MissionAuthority[trial.key] = actor
					case "unpublished":
						core.Published = false
					case "publishing":
						core.MissionPublishing = true
					case "pending-load":
						core.PendingMissionSceneLoad = &WorldLoadReference{Index: 25}
					case "not-ready", "not-started":
						player := core.Senses[core.primaryPlayerSensorKey()]
						copied := *player.PlayerState
						player.PlayerState = &copied
						if name == "not-ready" {
							copied.Core.Unknown08 = false
						} else {
							copied.Core.Unknown09 = false
						}
						core.Senses[player.Sensor] = player
					case "foreign-subject":
						core.Join.Identity.CharacterKey++
					case "foreign-member":
						scene := trial.scenes[24]
						binding := scene.bindings[trial.key]
						binding.MemberNameHash++
						scene.bindings[trial.key] = binding
					case "ambiguous-member":
						scene := trial.scenes[24]
						binding := scene.bindings[trial.key]
						binding.ID = "another-actor"
						scene.bindings[StorySensorKey{trial.key.Key, 2, 99}] = binding
						core.MissionAuthority[StorySensorKey{trial.key.Key, 2, 99}] = core.MissionAuthority[trial.key]
					case "foreign-socket":
						trial.activity.sockets[0] = &Session{}
					case "interrupt", "complete":
						trial.control(t, name)
					case "duplicate-no-upgrade", "duplicate-after-reset", "duplicate-after-reentry":
						core.MissionPublishing = true
					}
					trial.send(t, captured.Terminal)
					if name == "reset-between" {
						trial.control(t, "restart")
					}
					if name == "reentry-between" {
						trial.control(t, "reentry")
					}
					if name == "duplicate-no-upgrade" {
						core.MissionPublishing = false
						trial.send(t, captured.Terminal)
					}
					if name == "duplicate-after-reset" || name == "duplicate-after-reentry" || name == "duplicate-after-disabled" {
						core.MissionPublishing = false
						if name == "duplicate-after-reset" {
							trial.control(t, "restart")
						} else if name == "duplicate-after-reentry" {
							trial.control(t, "reentry")
						} else {
							actor := core.MissionAuthority[trial.key].(ActorSensorState)
							actor.Enabled = true
							core.MissionAuthority[trial.key] = actor
						}
						trial.send(t, captured.Initial)
						trial.send(t, captured.Before)
						trial.send(t, captured.Terminal)
					}
					if name != "no-later" {
						trial.send(t, captured.After)
					}
					if trial.cleared(captured.Name) {
						t.Fatal("unqualified terminal cleared in", name)
					}
				})
			}
		})
	}
}

func TestAuthoredStrikeOrdinaryDestructionClassIsNarrow(t *testing.T) {
	fixture := loadActorLifecycleFixture(t)
	incident, err := DecodeStoryIncident(actorLifecycleRequest(t, fixture.Cases[0].Terminal).Body)
	if err != nil {
		t.Fatal(err)
	}
	report, err := DecodeCombatIncident(incident)
	if err != nil || !authoredStrikeFixedActorDestructionReport(incident, report) {
		t.Fatal("missing native NPC destruction class", err)
	}
	for _, name := range []string{"nonterminal1165", "extra-event", "vehicle", "player-attacker", "missing-player-key", "missing-member", "zero-member", "zero-serial", "foreign-subject-kind", "ambiguous-tail"} {
		t.Run(name, func(t *testing.T) {
			in, out := incident, report
			switch name {
			case "nonterminal1165":
				in.Events = []uint16{606, 1165}
			case "extra-event":
				in.Events = []uint16{606, 1167, 180}
			case "vehicle":
				out.Victim.Identity.Unknown01 = true
			case "player-attacker":
				out.Attacker.CharacterKey = resourcePointer(report.Context.Header.Subject.Key)
			case "missing-player-key":
				out.Attacker.CharacterKey = nil
			case "missing-member":
				out.Victim.Unknown10 = nil
			case "zero-member":
				out.Victim.Unknown10 = resourcePointer(uint32(0))
			case "zero-serial":
				out.Context.Header.Serial = 0
			case "foreign-subject-kind":
				out.Context.Header.Subject.Kind = 2
			case "ambiguous-tail":
				out.CompatibleTails = append(append([]CombatIncidentTail(nil), out.CompatibleTails...), out.CompatibleTails[0])
			}
			if authoredStrikeFixedActorDestructionReport(in, out) {
				t.Fatal("another report acquired NPC destruction admission")
			}
		})
	}
}
