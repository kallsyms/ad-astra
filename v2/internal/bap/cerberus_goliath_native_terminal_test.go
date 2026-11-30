package bap

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"reflect"
	"slices"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

type cerberusGoliathTerminalFixture struct {
	Frames []struct {
		Time              float64             `json:"time"`
		RequestKind       SelectedAccountKind `json:"request_kind"`
		RequestBodyHex    string              `json:"request_body_hex"`
		RequestBodySHA256 string              `json:"request_body_sha256"`
		ActorRecord       struct {
			Sequence uint32 `json:"sequence"`
		} `json:"actor_record"`
	} `json:"frames"`
}

func loadCerberusGoliathTerminalFixture(t *testing.T) cerberusGoliathTerminalFixture {
	t.Helper()
	path, err := resolveRepoRelativePath("testdata/research/ps3/analysis/20261010-cerberus-goliath-terminal/native-terminal-getters.json")
	if err != nil {
		t.Fatal(err)
	}
	blob, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if fmt.Sprintf("%x", sha256.Sum256(blob)) != "6b744be45077ec45db0a2560c7bf9bb66cf86f99304cf91c7271c122775cb669" {
		t.Fatal("independently decoded Goliath requests changed")
	}
	var fixture cerberusGoliathTerminalFixture
	if err := json.Unmarshal(blob, &fixture); err != nil || len(fixture.Frames) != 9 {
		t.Fatal("missing nine actual native requests", err)
	}
	return fixture
}

func cerberusGoliathFixtureRequest(t *testing.T, fixture cerberusGoliathTerminalFixture, index int) SelectedAccountRequest {
	t.Helper()
	frame := fixture.Frames[index]
	body, err := hex.DecodeString(frame.RequestBodyHex)
	if err != nil || fmt.Sprintf("%x", sha256.Sum256(body)) != frame.RequestBodySHA256 {
		t.Fatal("native schema body differs from retained request", index, err)
	}
	return SelectedAccountRequest{Kind: frame.RequestKind, Body: body}
}

func TestCerberusGoliathNativeTerminalClassAndOrdering(t *testing.T) {
	fixture := loadCerberusGoliathTerminalFixture(t)
	key := StorySensorKey{cerberusTrenchworks, 2, 25}
	for index, frame := range fixture.Frames {
		request := cerberusGoliathFixtureRequest(t, fixture, index)
		if request.Kind == SAIncident {
			incident, err := DecodeStoryIncident(request.Body)
			if err != nil || !slices.Equal(incident.Events, []uint16{606, 2279}) {
				t.Fatal("captured two-tag terminal differs", incident.Events, err)
			}
			report, err := DecodeCombatIncident(incident)
			if err != nil || report.Context.Header.Subject.Key != 0x2000000011f35ec8 ||
				!report.Attacker.ownedBy(report.Context.Header.Subject) ||
				report.Victim.Identity.CombatantNameHash == nil || *report.Victim.Identity.CombatantNameHash != 0xddc332db ||
				report.Victim.Unknown10 == nil || *report.Victim.Unknown10 != 0x0bf213eb ||
				!report.Victim.Identity.Unknown00 || !report.Victim.Identity.Unknown01 || report.Victim.Identity.Unknown02 ||
				report.Victim.CharacterKey == nil || *report.Victim.CharacterKey != 0 ||
				len(report.CompatibleTails) != 1 || report.CompatibleTails[0].Schema != 0x80803021 {
				t.Fatal("canonical owned Goliath identity/tail differs", report, err)
			}
			if kind, _, _ := classifyMissionCombat(incident); kind != "" {
				t.Fatal("vehicle terminal changed ordinary player statistics", kind)
			}
			if !authoredStrikeFixedActorDestructionReport(incident, report) || authoredStrikeFixedActorTerminal(incident, report) {
				t.Fatal("captured Goliath must use destruction with a later retirement getter")
			}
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
			if record.Sequence != frame.ActorRecord.Sequence {
				t.Fatal("retained native sequence differs", record.Sequence)
			}
			if record.Sequence == 2 && record.NativeFields[0] != 1 {
				t.Fatal("missing actual generation seed", record.NativeFields)
			}
			wantBody := map[uint32]uint64{47: 14, 83: 10, 93: 9, 149: 8, 151: 0}
			if body, present := wantBody[record.Sequence]; present && record.NativeFields[8] != body {
				t.Fatal("actual positive body/terminal getter differs", record.Sequence, record.NativeFields)
			}
			wantRetired := uint64(0)
			if record.Sequence == 151 {
				wantRetired = 1
			}
			if record.NativeFields[10] != wantRetired {
				t.Fatal("actual retirement differs", record.Sequence, record.NativeFields)
			}
		}
		if !found {
			t.Fatal("native frame lost Goliath getter", index)
		}
	}
	if delta := fixture.Frames[8].Time - fixture.Frames[7].Time; delta <= 0 || delta > .344 {
		t.Fatal("terminal must precede retired-zero by about343ms", delta)
	}
}

func TestCerberusGoliathDestructionRejectsAdjacentClasses(t *testing.T) {
	request := cerberusGoliathFixtureRequest(t, loadCerberusGoliathTerminalFixture(t), 7)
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
		{"missing contextual tag", func(in *StoryIncident, _ *CombatIncident) { in.Events = []uint16{2279} }},
		{"missing terminal tag", func(in *StoryIncident, _ *CombatIncident) { in.Events = []uint16{606} }},
		{"duplicate tag", func(in *StoryIncident, _ *CombatIncident) { in.Events = []uint16{2279, 2279} }},
		{"foreign companion", func(in *StoryIncident, _ *CombatIncident) { in.Events = []uint16{606, 2279, 951} }},
		{"Cyclops companion", func(in *StoryIncident, _ *CombatIncident) { in.Events = []uint16{606, 2279, 180} }},
		{"foreign attacker", func(_ *StoryIncident, out *CombatIncident) { out.Attacker.CharacterKey = resourcePointer(uint64(1)) }},
		{"ordinary victim", func(_ *StoryIncident, out *CombatIncident) { out.Victim.Identity.Unknown01 = false }},
		{"untyped victim", func(_ *StoryIncident, out *CombatIncident) { out.Victim.Identity.Unknown00 = false }},
		{"adjacent victim class", func(_ *StoryIncident, out *CombatIncident) { out.Victim.Identity.Unknown02 = true }},
		{"player victim", func(_ *StoryIncident, out *CombatIncident) { out.Victim.CharacterKey = resourcePointer(uint64(1)) }},
		{"missing victim key", func(_ *StoryIncident, out *CombatIncident) { out.Victim.CharacterKey = nil }},
		{"foreign tail", func(_ *StoryIncident, out *CombatIncident) { out.CompatibleTails[0].Schema = 0x80803023 }},
		{"ambiguous tail", func(_ *StoryIncident, out *CombatIncident) {
			out.CompatibleTails = append(out.CompatibleTails, out.CompatibleTails[0])
		}},
	} {
		t.Run(trial.name, func(t *testing.T) {
			in, out := incident, report
			out.CompatibleTails = slices.Clone(report.CompatibleTails)
			trial.change(&in, &out)
			if authoredStrikeFixedActorDestructionReport(in, out) {
				t.Fatal("adjacent report gained destruction admission")
			}
		})
	}
}

func TestCerberusGoliathTerminalRequiresExactEnabledMember(t *testing.T) {
	request := cerberusGoliathFixtureRequest(t, loadCerberusGoliathTerminalFixture(t), 7)
	incident, err := DecodeStoryIncident(request.Body)
	if err != nil {
		t.Fatal(err)
	}
	report, err := DecodeCombatIncident(incident)
	if err != nil {
		t.Fatal(err)
	}
	scenes, err := cerberusSpec().resolve()
	if err != nil {
		t.Fatal(err)
	}
	key := StorySensorKey{cerberusTrenchworks, 2, 25}
	for _, name := range []string{"native identity", "foreign member", "foreign combatant", "ambiguous enabled actor"} {
		t.Run(name, func(t *testing.T) {
			scene := scenes[80]
			scene.bindings = maps.Clone(scene.bindings)
			authority := map[StorySensorKey]missionSensorState{key: ActorSensorState{Enabled: true, Generation: resourcePointer(uint32(1))}}
			victim := report.Victim
			switch name {
			case "foreign member":
				victim.Unknown10 = resourcePointer(*victim.Unknown10 ^ 1)
			case "foreign combatant":
				victim.Identity.CombatantNameHash = resourcePointer(*victim.Identity.CombatantNameHash ^ 1)
			case "ambiguous enabled actor":
				other := StorySensorKey{cerberusTrenchworks, 2, 26}
				binding := scene.bindings[key]
				binding.ID, binding.key = "other", other
				scene.bindings[other], authority[other] = binding, authority[key]
			}
			binding, generation, found := authoredStrikeReportedActor(scene, authority, victim)
			if name == "native identity" {
				if !found || binding.ID != "goliath" || generation != 1 {
					t.Fatal("exact native identity did not resolve its current fixed actor", binding, generation)
				}
			} else if found {
				t.Fatal("foreign or ambiguous identity resolved fixed actor", binding)
			}
		})
	}
}

type cerberusGoliathRecordedTrial struct {
	runtime  *game.Instance
	adapter  *activityAdapter
	activity *activityInstance
	session  *Session
	commands []game.Command
	serial   int
}

func (trial *cerberusGoliathRecordedTrial) send(t *testing.T, kind string, fields map[string]any) {
	t.Helper()
	trial.serial++
	state := trial.runtime.Snapshot().State
	data := map[string]any{"scene": state["scene"], "epoch": state["sceneEpoch"], "observationEpoch": state["observationEpoch"]}
	for key, value := range fields {
		data[key] = value
	}
	if err := trial.runtime.Dispatch(t.Context(), game.Event{ID: fmt.Sprintf("setup-control/%d", trial.serial), Type: kind, Data: data}); err != nil {
		t.Fatal(err)
	}
}

func newCerberusGoliathRecordedTrial(t *testing.T) *cerberusGoliathRecordedTrial {
	t.Helper()
	spec := cerberusSpec()
	adapter := spec.adapter()
	runtime, err := game.OpenDefinition(t.Context(), t.Name(), "guardian", adapter.Definition(), nil)
	if err != nil {
		t.Fatal(err)
	}
	trial := &cerberusGoliathRecordedTrial{runtime: runtime, adapter: adapter}
	// Earlier objectives are bounded test setup through the registered script,
	// not new native evidence. The Goliath lifetime below uses only recorded
	// unchanged C06/C12 bodies through the actual production mission adapter.
	trial.send(t, "activity.created", nil)
	trial.send(t, "activity.ready", nil)
	trial.send(t, "strike.scene.ready", map[string]any{"id": "mesa"})
	trial.send(t, "strike.interaction", map[string]any{"name": "garage"})
	trial.send(t, "strike.scene.ready", map[string]any{"id": "trenchworks"})
	trial.send(t, "strike.squad", map[string]any{"name": "guard-1", "sequence": 1, "generation": 7,
		"authorityGeneration": 7, "quota": []int{1}, "consumedByTemplate": []int{1}})
	for _, name := range []string{"guard-2", "guard-3"} {
		trial.send(t, "strike.actor.killed", map[string]any{"name": name, "authorityGeneration": 7,
			"killed": true, "requiresDeathWitness": true})
		trial.send(t, "strike.actor", map[string]any{"name": name, "sequence": 1, "generation": 7,
			"authorityGeneration": 7, "bodyVitality": 0, "retired": false})
	}
	if state := runtime.Snapshot().State; state["phase"] != "goliath" || state["goliathDead"] != false {
		t.Fatal("test setup failed to reach actual Goliath phase", state)
	}
	key := StorySensorKey{cerberusTrenchworks, 2, 25}
	scenes, err := spec.resolve()
	if err != nil {
		t.Fatal(err)
	}
	if binding := scenes[80].bindings[key]; binding.ID != "goliath" || binding.CombatantHash != 0xddc332db ||
		binding.MemberNameHash != 0x0bf213eb || !binding.RequireDeathWitness {
		t.Fatal("installed fixed-member binding differs from native fixture", binding)
	}
	trial.session = &Session{restorationSocket: 1, selectedCore: &selectedAccountCore{
		Catalog: spec.Catalog, Role: SelectedAccountPrimaryStream, ClientSceneInitialized: true, Published: true,
		Join:             SelectedAccountJoin{Identity: SelectedAccountJoinIdentity{CharacterKey: 0x2000000011f35ec8}},
		MissionAuthority: map[StorySensorKey]missionSensorState{key: ActorSensorState{Enabled: true, Generation: resourcePointer(uint32(1))}},
	}}
	trial.session.towerBubble.current = &bubbleReference{Index: 80}
	trial.session.towerBubble.purgeReceived = true
	// Capture normal outbox delivery without opening a network or DB. The
	// production input adapter and registered script are unchanged; transport
	// publication and native continuation are outside this recorded-input test.
	projector := &activityAdapter{Project: func(_ context.Context, _ *activityInstance, command game.Command, _ map[string]any) error {
		trial.commands = append(trial.commands, command)
		return nil
	}}
	trial.activity = &activityInstance{kind: spec.Catalog, game: runtime, sockets: [4]*Session{trial.session},
		policy: &activityDefinition{Kind: spec.Catalog, Adapter: projector}}
	if err := trial.activity.drain(t.Context()); err != nil {
		t.Fatal(err)
	}
	trial.commands = nil
	return trial
}

func TestCerberusGoliathRecordedTerminalProgression(t *testing.T) {
	fixture := loadCerberusGoliathTerminalFixture(t)
	for _, scenario := range []struct {
		name   string
		frames []int
		want   bool
	}{
		{"native sequence and duplicates", []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 7, 8}, true},
		{"duplicate preserves first boundary", []int{0, 1, 2, 3, 4, 5, 7, 6, 7, 8}, true},
		{"retired zero alone", []int{0, 1, 2, 3, 4, 5, 6, 8}, false},
		{"no generation seed", []int{1, 2, 3, 4, 5, 6, 7, 8}, false},
		{"unbound allocation", []int{0, 7, 8}, false},
		{"later witness cannot upgrade", []int{0, 7, 1, 2, 3, 4, 5, 6, 7, 8}, false},
		{"retirement before terminal", []int{0, 1, 2, 3, 4, 5, 6, 8, 7}, false},
		{"no later retirement", []int{0, 1, 2, 3, 4, 5, 6, 7}, false},
		{"wrong authority generation", []int{0, 1, 2, 3, 4, 5, 6, 7, 8}, false},
		{"disabled authority", []int{0, 1, 2, 3, 4, 5, 6, 7, 8}, false},
		{"foreign reporting guardian", []int{0, 1, 2, 3, 4, 5, 6, 7, 8}, false},
		{"malformed terminal", []int{0, 1, 2, 3, 4, 5, 6, 7, 8}, false},
		{"observation reset before terminal", []int{0, 1, 2, 3, 4, 5, 6, -1, 7, 8}, false},
		{"observation reset after terminal", []int{0, 1, 2, 3, 4, 5, 6, 7, -1, 8}, false},
		{"generation replaced after terminal", []int{0, 1, 2, 3, 4, 5, 6, 7, -2, 8}, false},
		{"departed scene", []int{0, 1, 2, 3, 4, 5, 6, 7, -3, 8}, false},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			trial := newCerberusGoliathRecordedTrial(t)
			key := StorySensorKey{cerberusTrenchworks, 2, 25}
			authority := trial.session.selectedCore.MissionAuthority[key].(ActorSensorState)
			switch scenario.name {
			case "wrong authority generation":
				authority.Generation = resourcePointer(uint32(2))
			case "disabled authority":
				authority.Enabled = false
			case "foreign reporting guardian":
				trial.session.selectedCore.Join.Identity.CharacterKey++
			}
			trial.session.selectedCore.MissionAuthority[key] = authority
			retirementSeen := false
			for _, index := range scenario.frames {
				if index == -1 {
					trial.send(t, "strike.observation.restarted", nil)
					continue
				}
				if index == -2 {
					authority.Generation = resourcePointer(uint32(2))
					trial.session.selectedCore.MissionAuthority[key] = authority
					continue
				}
				if index == -3 {
					trial.send(t, "strike.scene.ready", map[string]any{"id": "route-0"})
					continue
				}
				request := cerberusGoliathFixtureRequest(t, fixture, index)
				if scenario.name == "malformed terminal" && index == 7 {
					request.Body = request.Body[:len(request.Body)-1]
				}
				commitActorInputForTest(t, trial.session.selectedCore, request)
				if err := trial.adapter.Input(t.Context(), trial.activity, trial.session, request); err != nil {
					t.Fatal(err)
				}
				retirementSeen = retirementSeen || index == 8
				if !retirementSeen && trial.runtime.Snapshot().State["goliathDead"] == true {
					t.Fatal("terminal advanced before later native retirement")
				}
			}
			state := trial.runtime.Snapshot().State
			if (state["goliathDead"] == true) != scenario.want || state["completed"] != false {
				t.Fatalf("earned Goliath=%v want%t, phase=%v actors=%v", state["goliathDead"], scenario.want, state["phase"], state["actors"])
			}
			if !reflect.DeepEqual(state["stats"], map[string]any{"kills": float64(0), "primary": float64(0), "precision": float64(0), "deaths": float64(0)}) {
				t.Fatal("Goliath terminal manufactured player statistics", state["stats"])
			}
			landTankObjectives := 0
			for _, command := range trial.commands {
				if command.Type == "activity.complete" || command.Type == "activity.results" || command.Type == "strike.quest.credit" {
					t.Fatal("intermediate vehicle granted completion/results/quest credit", command)
				}
				if command.Type == "objective.activate" && command.Objective == "land-tank" {
					landTankObjectives++
				}
			}
			wantObjectives := 0
			if scenario.want {
				wantObjectives = 1
				if state["phase"] != "travel" {
					t.Fatal("recorded actual death did not advance to normal travel", state["phase"])
				}
			}
			if landTankObjectives != wantObjectives {
				t.Fatal("normal next objective count differs", landTankObjectives, wantObjectives)
			}
			if scenario.name == "duplicate preserves first boundary" {
				actor := state["actors"].(map[string]any)["goliath"].(map[string]any)
				if actor["destructionSequence"] != float64(149) {
					t.Fatal("duplicate moved first terminal proof boundary", actor)
				}
			}
		})
	}
}
