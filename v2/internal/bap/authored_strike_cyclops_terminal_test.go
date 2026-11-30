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

type cyclopsTerminalFixture struct {
	SourceWindowSHA256 string `json:"source_window_sha256"`
	Frames             []struct {
		FrameOrder     int                 `json:"frame_order"`
		Time           float64             `json:"time"`
		RequestKind    SelectedAccountKind `json:"request_kind"`
		RequestBodyHex string              `json:"request_body_hex"`
		ActorSequence  uint32              `json:"actor_sequence"`
	} `json:"frames"`
}

func loadCyclopsTerminalFixture(t *testing.T) cyclopsTerminalFixture {
	t.Helper()
	path, err := resolveRepoRelativePath("testdata/research/rpcs3/analysis/20261008-strike-trials/undying-cyclops-terminal-getters.json")
	if err != nil {
		t.Fatal(err)
	}
	blob, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var fixture cyclopsTerminalFixture
	if err := json.Unmarshal(blob, &fixture); err != nil {
		t.Fatal(err)
	}
	if fixture.SourceWindowSHA256 != "7f620724b3f2dee59a3b74610202678f645ec7d8dd4ca8ef621638247e15c6c0" || len(fixture.Frames) != 6 {
		t.Fatal("fixture differs from the independently decoded native window")
	}
	return fixture
}

// This real native lifetime has no nonretired zero publication. Keep the
// sparse generation seed and event/getter ordering independent of the policy
// that subsequently decides whether the terminal can advance a fixed actor.
func TestAuthoredStrikeCyclopsNativeTerminalGetterOrdering(t *testing.T) {
	t.Parallel()
	fixture := loadCyclopsTerminalFixture(t)
	key := StorySensorKey{0x66dc83e1, 2, 9}
	wanted := map[uint32]struct {
		body    uint64
		retired uint64
	}{8: {14, 0}, 9: {9, 0}, 10: {8, 0}, 11: {0, 1}}
	var terminalTime, zeroTime float64
	for _, frame := range fixture.Frames {
		body, err := hex.DecodeString(frame.RequestBodyHex)
		if err != nil {
			t.Fatal(err)
		}
		if frame.RequestKind == SAIncident {
			incident, err := DecodeStoryIncident(body)
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(incident.Events, []uint16{606, 2279, 180}) {
				t.Fatal("captured terminal class changed", incident.Events)
			}
			report, err := DecodeCombatIncident(incident)
			if err != nil {
				t.Fatal(err)
			}
			if report.Context.Header.Subject.Key != 0x2000000011f35ec8 || !report.Attacker.ownedBy(report.Context.Header.Subject) ||
				report.Victim.Identity.CombatantNameHash == nil || *report.Victim.Identity.CombatantNameHash != 0x4a7bc317 ||
				!report.Victim.Identity.Unknown01 || report.Victim.Unknown0C == nil || *report.Victim.Unknown0C != 0x2effdae2 ||
				report.Victim.Unknown10 == nil || *report.Victim.Unknown10 != 0xbffbe674 {
				t.Fatal("native ownership or fixed-actor identity differs from the independent decode", report)
			}
			// Fixed-actor terminal admission and player kill statistics are
			// separate policies. This special class is not an ordinary kill.
			if kind, _, _ := classifyMissionCombat(incident); kind != "" {
				t.Fatal("special unit report changed ordinary kill statistics", kind)
			}
			terminalTime = frame.Time
			continue
		}
		if frame.RequestKind != SAKind06 {
			t.Fatal("fixture contains an unexpected selected-account request", frame.RequestKind)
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
			if record.Sequence != frame.ActorSequence {
				t.Fatal("actor sequence differs from native decode", record.Sequence, frame.ActorSequence)
			}
			if record.Sequence == 2 {
				if record.NativeFields[0] != 1 {
					t.Fatal("native generation seed is missing", record.NativeFields)
				}
				continue
			}
			want, present := wanted[record.Sequence]
			if !present || record.NativeFields[8] != want.body || record.NativeFields[10] != want.retired {
				t.Fatal("native body/retirement differs from independent decode", record.Sequence, record.NativeFields)
			}
			if _, present := record.NativeFields[0]; present {
				t.Fatal("sparse final getter unexpectedly publishes a generation", record.Sequence)
			}
			if record.Sequence == 11 {
				zeroTime = frame.Time
			}
		}
		if !found {
			t.Fatal("captured request lost the actual Cyclops sensor", frame.FrameOrder)
		}
	}
	if terminalTime == 0 || zeroTime <= terminalTime {
		t.Fatal("native terminal must precede the coalesced final zero", terminalTime, zeroTime)
	}
}

func TestAuthoredStrikeCyclopsTerminalRequiresCurrentLifetime(t *testing.T) {
	t.Parallel()
	fixture := loadCyclopsTerminalFixture(t)
	for _, trial := range []struct {
		name          string
		frames        []int // -1 reconnects; -2 replaces authority with generation2.
		wantCompleted bool
	}{
		{"terminal before coalesced zero", []int{0, 1, 2, 3, 4, 5}, true},
		{"coalesced zero before terminal", []int{0, 1, 2, 3, 5, 4}, true},
		{"retired zero alone", []int{0, 1, 2, 3, 5}, false},
		{"healthy terminal alone", []int{0, 1, 4}, false},
		{"unbound retired zero", []int{0, 4, 5}, false},
		{"full unbound default", []int{0, 1, 4, 5}, false},
		{"missing native generation seed", []int{1, 4, 5}, false},
		{"stale native generation", []int{0, 1, 4, 5}, false},
		{"stale getter sequence", []int{0, 1, 2, 3, 4, 5}, false},
		{"foreign member", []int{0, 1, 4, 5}, false},
		{"foreign combatant", []int{0, 1, 4, 5}, false},
		{"foreign reporting character", []int{0, 1, 4, 5}, false},
		{"disabled actor authority", []int{0, 1, 4, 5}, false},
		{"ambiguous enabled actor", []int{0, 1, 4, 5}, false},
		{"old terminal after reconnect", []int{0, 1, 4, -1, 0, 5}, false},
		{"special proof cannot cross reconnect into ordinary terminal", []int{0, 1, 4, -1, 0, 1, 4, 5}, false},
		{"old terminal after generation change", []int{0, 1, 4, -2, 0, 1, 5}, false},
		{"special proof cannot cross generation into ordinary terminal", []int{0, 1, 4, -2, 0, 1, 4, 5}, false},
		{"new generation needs its own terminal", []int{0, 1, 4, -2, 0, 1, 4, 5}, true},
	} {
		t.Run(trial.name, func(t *testing.T) {
			spec := ordinaryUndyingMindPolicy().spec()
			scenes, err := spec.resolve()
			if err != nil {
				t.Fatal(err)
			}
			scene := scenes[200]
			key := StorySensorKey{0x66dc83e1, 2, 9}
			binding := scene.bindings[key]
			if binding.CombatantHash != 0x4a7bc317 || binding.MemberNameHash != 0xbffbe674 || !binding.RequireDeathWitness {
				t.Fatal("resolved actor does not match the independent native identity", binding)
			}
			definition := game.Definition{Activity: "cyclops-terminal-test", Source: game.AuthoredStrikeScript(`(function(ctx) {
                function finish() {
                    if (!AuthoredStrikeCommon.actorDead(ctx.state, "cyclops")) return;
                    ctx.state.completed = true;
                    ctx.state.phase = "upper-clear";
                }
                ctx.on("activity.created", function() {
                    AuthoredStrikeCommon.initialize(ctx.state);
                    AuthoredStrikeCommon.enterScene(ctx.state, "upper");
                    ctx.state.phase = "cyclops";
                });
                ctx.on("strike.actor", function(event) {
                    AuthoredStrikeCommon.observeActor(ctx.state, event);
                    finish();
                });
                ctx.on("strike.actor.killed", function(event) {
                    AuthoredStrikeCommon.observeKill(ctx.state, event);
                    finish();
                });
                ctx.on("reconnect", function() {
                    AuthoredStrikeCommon.restartObservations(ctx.state);
                });
            })`)}
			runtime, err := game.OpenDefinition(t.Context(), t.Name(), "guardian", definition, nil)
			if err != nil {
				t.Fatal(err)
			}
			if err := runtime.Dispatch(t.Context(), game.Event{ID: "created", Type: "activity.created"}); err != nil {
				t.Fatal(err)
			}
			generation := uint32(1)
			authority := ActorSensorState{Enabled: true, Generation: &generation}
			session := &Session{restorationSocket: 1, selectedCore: &selectedAccountCore{
				Catalog: spec.Catalog, Role: SelectedAccountPrimaryStream, ClientSceneInitialized: true,
				Join:             SelectedAccountJoin{Identity: SelectedAccountJoinIdentity{CharacterKey: 0x2000000011f35ec8}},
				MissionAuthority: map[StorySensorKey]missionSensorState{key: authority},
			}}
			session.towerBubble.current = &bubbleReference{Index: scene.Index, Hash: 0x811c9dc5}
			session.towerBubble.purgeReceived = true
			activity := &activityInstance{kind: definition.Activity, game: runtime, sockets: [4]*Session{session}}
			switch trial.name {
			case "foreign member":
				binding.MemberNameHash++
				scene.bindings[key] = binding
			case "foreign combatant":
				binding.CombatantHash++
				scene.bindings[key] = binding
			case "foreign reporting character":
				session.selectedCore.Join.Identity.CharacterKey++
			case "disabled actor authority":
				authority.Enabled = false
				session.selectedCore.MissionAuthority[key] = authority
			case "ambiguous enabled actor":
				other := StorySensorKey{key.Key, 2, 10}
				duplicate := binding
				duplicate.ID, duplicate.key = "other", other
				scene.bindings[other] = duplicate
				session.selectedCore.MissionAuthority[other] = authority
			}
			scenes[200] = scene
			for step, frameIndex := range trial.frames {
				if frameIndex == -1 {
					if err := runtime.Dispatch(t.Context(), game.Event{ID: "reconnect", Type: "reconnect"}); err != nil {
						t.Fatal(err)
					}
					continue
				}
				if frameIndex == -2 {
					generation = 2
					authority.Generation = &generation
					session.selectedCore.MissionAuthority[key] = authority
					continue
				}
				frame := fixture.Frames[frameIndex]
				body, err := hex.DecodeString(frame.RequestBodyHex)
				if err != nil {
					t.Fatal(err)
				}
				if frame.RequestKind == SAIncident {
					// Use an independently captured ordinary terminal class;
					// changing tags on the special payload would violate its
					// native schema. Route that producer's policy decision to
					// this shared lifetime harness after the epoch/generation
					// change. The full ordinary adapter path is covered by
					// TestAuthoredStrikeInputRequiresCurrentBoundDeath.
					if (trial.name == "special proof cannot cross reconnect into ordinary terminal" && step == 6) ||
						(trial.name == "special proof cannot cross generation into ordinary terminal" && step == 6) {
						ordinaryFrame := loadFixtureBAPFrameForTest(t, "captures/rpcs3/analysis/20261007-crota-review/crota-terminal-kill-feedback.jsonl", MsgSelectedAccountReq, 2698)
						ordinaryRequest, err := ParseSelectedAccountRequest(ordinaryFrame.Payload)
						if err != nil {
							t.Fatal(err)
						}
						incident, err := DecodeStoryIncident(ordinaryRequest.Body)
						if err != nil {
							t.Fatal(err)
						}
						report, err := DecodeCombatIncident(incident)
						if err != nil {
							t.Fatal(err)
						}
						if !authoredStrikeFixedActorTerminal(incident, report) || authoredStrikeFixedActorCoalescedTerminal(incident, report) {
							t.Fatal("ordinary terminal acquired special retirement proof")
						}
						state := runtime.Snapshot().State
						if err := runtime.Dispatch(t.Context(), game.Event{ID: fmt.Sprintf("ordinary/%d", step), Type: "strike.actor.killed", Data: map[string]any{
							"name": binding.ID, "scene": state["scene"], "epoch": state["sceneEpoch"], "observationEpoch": state["observationEpoch"],
							"authorityGeneration": generation, "killed": true, "requiresDeathWitness": binding.RequireDeathWitness,
							"allowsRetiredDeathWitness": authoredStrikeFixedActorCoalescedTerminal(incident, report),
						}}); err != nil {
							t.Fatal(err)
						}
						continue
					}
					if err := activity.authoredStrikeInput(t.Context(), session, SelectedAccountRequest{Kind: SAIncident, Body: body}, scenes); err != nil {
						t.Fatal(err)
					}
				} else {
					update, err := DecodeStorySense(body)
					if err != nil {
						t.Fatal(err)
					}
					for _, record := range update.Records {
						if record.Sensor != key {
							continue
						}
						if generation == 2 && frameIndex == 0 {
							record.NativeFields[0] = 2
						}
						if trial.name == "full unbound default" && frameIndex == 1 {
							record.NativeFields[8] = 15
						}
						if trial.name == "stale native generation" && frameIndex == 5 {
							record.NativeFields[0] = 2
						}
						if trial.name == "stale getter sequence" && frameIndex == 5 {
							record.Sequence = 7
						}
						kind, data, accepted := authoredStrikeSenseData(record, authority)
						if !accepted {
							if authority.Enabled {
								t.Fatal("actual native getter was rejected before shared script policy")
							}
							continue
						}
						state := runtime.Snapshot().State
						data["name"], data["scene"], data["epoch"], data["observationEpoch"] = "cyclops", state["scene"], state["sceneEpoch"], state["observationEpoch"]
						if err := runtime.Dispatch(t.Context(), game.Event{ID: fmt.Sprintf("sense/%d", step), Type: "strike." + kind, Data: data}); err != nil {
							t.Fatal(err)
						}
					}
				}
				if step < len(trial.frames)-1 && runtime.Snapshot().State["completed"] == true {
					t.Fatal("terminal input completed before its final corroborating witness", step)
				}
			}
			state := runtime.Snapshot().State
			if got := state["completed"]; got != trial.wantCompleted {
				t.Fatalf("completed=%v want %v: %+v", got, trial.wantCompleted, state["actors"])
			}
			if !trial.wantCompleted && state["phase"] != "cyclops" {
				t.Fatal("rejected proof changed the durable mission phase", state["phase"])
			}
		})
	}
}

func TestAuthoredStrikeCyclopsTerminalClassIsContextual(t *testing.T) {
	t.Parallel()
	fixture := loadCyclopsTerminalFixture(t)
	body, err := hex.DecodeString(fixture.Frames[4].RequestBodyHex)
	if err != nil {
		t.Fatal(err)
	}
	incident, err := DecodeStoryIncident(body)
	if err != nil {
		t.Fatal(err)
	}
	report, err := DecodeCombatIncident(incident)
	if err != nil {
		t.Fatal(err)
	}
	if !authoredStrikeFixedActorTerminal(incident, report) {
		t.Fatal("actual typed special terminal was rejected")
	}
	for _, trial := range []struct {
		name   string
		mutate func(*StoryIncident, *CombatIncident)
	}{
		{"missing companion", func(in *StoryIncident, _ *CombatIncident) { in.Events = []uint16{606, 2279} }},
		{"different applied report", func(in *StoryIncident, _ *CombatIncident) { in.Events = []uint16{606, 1167, 180} }},
		{"unproved extra event", func(in *StoryIncident, _ *CombatIncident) { in.Events = []uint16{606, 2279, 180, 2396} }},
		{"ordinary unit kind", func(_ *StoryIncident, report *CombatIncident) { report.Victim.Identity.Unknown01 = false }},
		{"foreign attacker", func(_ *StoryIncident, report *CombatIncident) {
			report.Attacker.CharacterKey = resourcePointer(uint64(1))
		}},
		{"player victim", func(_ *StoryIncident, report *CombatIncident) {
			report.Victim.CharacterKey = &report.Context.Header.Subject.Key
		}},
		{"missing victim context", func(_ *StoryIncident, report *CombatIncident) { report.Victim.CharacterKey = nil }},
	} {
		t.Run(trial.name, func(t *testing.T) {
			in, changed := incident, report
			trial.mutate(&in, &changed)
			if authoredStrikeFixedActorTerminal(in, changed) {
				t.Fatal("unproved terminal context was accepted")
			}
		})
	}
}
