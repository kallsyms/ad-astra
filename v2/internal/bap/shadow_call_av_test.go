package bap

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"testing"
	"testing/synctest"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

var shadowAVMusic = StorySensorKey{shadowCallMission, 11, 0}
var shadowAVFloor = StorySensorKey{shadowCallSpire, 29, 25}
var shadowAVWizards = StorySensorKey{shadowCallSpire, 1, 15}

func TestShadowCallAVExactSourceControllerAndEmptyDialogue(t *testing.T) {
	raw, err := os.ReadFile("testdata/shadow-call-av-source.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Sources []struct {
			Tag, SHA256 string
			RawHex      string `json:"raw_hex"`
		}
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	var config []byte
	emptyVoices := 0
	for _, source := range fixture.Sources {
		body, err := hex.DecodeString(source.RawHex)
		if err != nil || fmt.Sprintf("%x", sha256.Sum256(body)) != source.SHA256 {
			t.Fatal("independent installed source changed", source.Tag, err)
		}
		if source.Tag == "80cc1f43" {
			config = body
		}
		if source.Tag == "80cc1f52" || source.Tag == "80cc1f53" || source.Tag == "80cc1f54" {
			// These actual57-byte banks have one Event with an empty action list.
			if len(body) != 57 || string(body[:4]) != "BKHD" || binary.BigEndian.Uint32(body[40:]) != 1 || body[44] != 4 || binary.BigEndian.Uint32(body[53:]) != 0 {
				t.Fatal("cut dialogue bank acquired actions", source.Tag)
			}
			emptyVoices++
		}
	}
	if len(config) != 742 || emptyVoices != 3 {
		t.Fatal("source fixture incomplete")
	}
	for index, value := range []uint32{0xb7ef9e4a, 0x9c2ee618, 0xa1ed3a41} {
		choice := config[528+index*12:]
		action := config[592+index*12:]
		if binary.BigEndian.Uint32(choice) != value || binary.BigEndian.Uint32(choice[4:]) != EmptyDefinitionHash ||
			binary.BigEndian.Uint32(choice[8:]) != 0xff00ffff || binary.BigEndian.Uint32(action) != 0x80cc1f4a ||
			binary.BigEndian.Uint32(action[4:]) != 0x4a467c68 {
			t.Fatal("source row/descriptor/predicate changed", index)
		}
	}
	for _, mask := range []uint32{0, 1, 2, 4} {
		commands, err := shadowCallEffects(game.Command{Type: "encounter.activate", Objective: fmt.Sprintf("music/%d", mask)}, nil)
		if err != nil || len(commands) != 1 || !reflect.DeepEqual(commands[0].State, MusicSensorState{Arguments: []uint32{mask}}) {
			t.Fatal("production lost complete F11 vector", mask, commands, err)
		}
	}
	if _, err := primaryMusicCommand(shadowCallMission, "music"); err == nil {
		t.Fatal("empty vector accepted")
	}
	if _, err := primaryMusicCommand(shadowCallMission, "music", 8); err == nil {
		t.Fatal("undeclared row accepted")
	}
}

type shadowAVTrial struct {
	t        *testing.T
	serving  *retailPresentationTrial
	serial   int
	commands []game.Command
}

func newShadowAVTrial(t *testing.T) *shadowAVTrial {
	t.Helper()
	serving := newRetailPresentationTrial(t, retailPresentationOptions{Kind: "shadow-call", Selection: shadowCallSelection, Scenes: map[int]int32{1: 8}, OwnerCharacterKey: 0x2000000011f35ec8})
	trial := &shadowAVTrial{t: t, serving: serving}
	if serving.activity.selection != shadowCallSelection || serving.activity.game.Snapshot().ActivityHash != shadowCallSelection.ActivityHash {
		t.Fatal("registered selection/runtime hash mismatch")
	}
	trial.send("activity.ready", nil)
	trial.scene("spire", 8)
	return trial
}

func (trial *shadowAVTrial) drain() {
	trial.t.Helper()
	a := trial.serving.activity
	state := a.game.Snapshot().State
	if err := a.game.Drain(trial.serving.ctx, func(command game.Command) error {
		trial.commands = append(trial.commands, command)
		if command.Type == "activity.complete" || command.Type == "activity.results" || command.Type == "activity.stats" {
			return nil
		}
		return a.policy.Mission.Project(trial.serving.ctx, a, command, state)
	}); err != nil {
		trial.t.Fatal("registered Shadow projection", err)
	}
}
func (trial *shadowAVTrial) send(kind string, fields map[string]any) {
	trial.t.Helper()
	trial.serial++
	state := trial.serving.activity.game.Snapshot().State
	data := map[string]any{"scene": state["scene"], "epoch": state["sceneEpoch"], "observationEpoch": state["observationEpoch"], "atUnixMilli": time.Now().UnixMilli()}
	for key, value := range fields {
		data[key] = value
	}
	if err := trial.serving.activity.game.Dispatch(trial.serving.ctx, game.Event{ID: fmt.Sprintf("shadow-av/%d", trial.serial), Type: kind, Data: data}); err != nil {
		trial.t.Fatal(err)
	}
	trial.drain()
}
func (trial *shadowAVTrial) scene(id string, index int32) {
	trial.t.Helper()
	session := trial.serving.sessions[1]
	session.restorationWire().current = &bubbleReference{Index: index, Ordinal: index, Kind: 1}
	session.selectedCore.PhaseScenes.observeCurrent(*session.restorationWire().current)
	if _, err := session.selectedCore.buildDestinationSensorSnapshot(index, true, true); err != nil {
		trial.t.Fatal(err)
	}
	clock := session.restorationWire().sensorClock()
	admitStrikePresentationSceneForTest(trial.t, session)
	session.restorationWire().restoreSensorClock(clock)
	trial.send("strike.scene.ready", map[string]any{"id": id})
}
func (trial *shadowAVTrial) music(mask uint32) retailPresentationMusicObservation {
	trial.t.Helper()
	mark := len(trial.serving.MusicObservations())
	trial.serving.Refresh(trial.t, 1)
	for _, row := range trial.serving.MusicObservations()[mark:] {
		if row.Key == shadowAVMusic && reflect.DeepEqual(row.State.Arguments, []uint32{mask}) {
			return row
		}
	}
	trial.t.Fatal("selected writer omitted complete Shadow F11 vector", mask, trial.serving.activity.game.Snapshot().State)
	return retailPresentationMusicObservation{}
}
func (trial *shadowAVTrial) input(request SelectedAccountRequest) {
	trial.t.Helper()
	session := trial.serving.sessions[1]
	if request.Kind == SAKind06 {
		if _, err := session.destinationCoreSensorFeedback(request); err != nil {
			trial.t.Fatal(err)
		}
	}
	a := trial.serving.activity
	a.mu.Lock()
	defer a.mu.Unlock()
	if err := a.input(trial.serving.ctx, session, request); err != nil {
		trial.t.Fatal("actual registered input", err)
	}
	// This driver owns virtual time and declares completion separately; do not
	// leave the ordinary race scheduler running between deterministic stimuli.
	a.cancelMissionDeadline()
}
func (trial *shadowAVTrial) floor(serial uint32) {
	trial.t.Helper()
	trial.input(gateLordOptionalTriggerRequest(trial.t, trial.serving.sessions[1], shadowAVFloor, serial))
}
func (trial *shadowAVTrial) chest() {
	trial.t.Helper()
	trial.send("strike.collectible", map[string]any{"name": "chest"})
}
func (trial *shadowAVTrial) generation() uint32 {
	trial.t.Helper()
	authority, ok := trial.serving.sessions[1].selectedCore.MissionAuthority[shadowAVWizards].(SquadSensorState)
	if !ok || authority.Generation == nil || authority.DesiredMemberCounts == nil || !reflect.DeepEqual(*authority.DesiredMemberCounts, []int16{3}) {
		trial.t.Fatal("driver lacks published three-Wizard allocation", authority)
	}
	return *authority.Generation
}
func (trial *shadowAVTrial) declaredKill(serial string) {
	trial.t.Helper()
	trial.send("strike.quest.kill", map[string]any{"name": "wizards", "serial": serial, "authorityGeneration": trial.generation()})
}
func (trial *shadowAVTrial) declaredQuota() {
	trial.t.Helper()
	generation := trial.generation()
	trial.send("strike.squad", map[string]any{"name": "wizards", "sequence": 1, "generation": generation, "authorityGeneration": generation, "quota": []int{3}, "consumedByTemplate": []int{3}})
}
func TestShadowCallAVNativeFloorPublicationAndAdmission(t *testing.T) {
	for _, name := range []string{"owned", "unpublished", "disabled", "unready", "foreign selection", "wrong Current", "old player load", "pending load", "pre-respawn getter"} {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				trial := newShadowAVTrial(t)
				trial.music(1)
				session := trial.serving.sessions[1]
				switch name {
				case "unpublished":
					session.selectedCore.Published = false
				case "disabled":
					if err := trial.serving.activity.projectStoryCommands(trial.serving.ctx, "shadow-floor-disabled", []storySensorCommand{{Role: 1, Registry: shadowCallSpire, Name: "pt_floor00_start", Family: 29, State: TriggerInitialState{}}}); err != nil {
						t.Fatal(err)
					}
				case "unready":
					session.selectedCore.Story.Started = false
				case "foreign selection":
					session.selectedCore.Selection = firstFirewallSelection
				case "wrong Current":
					session.restorationWire().current.Index = 0
				case "old player load":
					key := session.selectedCore.primaryPlayerSensorKey()
					player := session.selectedCore.Senses[key]
					player.LoadEpoch ^= 1
					session.selectedCore.Senses[key] = player
				case "pending load":
					session.selectedCore.Load.GoalPhase = 2
				case "pre-respawn getter":
					session.selectedCore.respawnRestrictionFloor = session.selectedCore.Senses[session.selectedCore.primaryPlayerSensorKey()].Sequence
					session.selectedCore.respawnRestrictionReady = nil
				}
				trial.floor(400)
				stage := trial.serving.activity.game.Snapshot().State["musicStage"]
				want := float64(1)
				if name == "owned" {
					want = 2
				}
				if stage != want {
					t.Fatal("floor input crossed admission/publication guard", name, stage, want)
				}
				if name == "owned" {
					deadline := trial.serving.activity.game.Snapshot().State["deadline"]
					trial.floor(400)
					trial.floor(401)
					trial.music(2)
					if trial.serving.activity.game.Snapshot().State["deadline"] != deadline {
						t.Fatal("music trigger renewed hard deadline")
					}
				}
			})
		})
	}
}

func TestShadowCallAVThreeDeathsAndQuotaEarnVictoryThroughResults(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newShadowAVTrial(t)
		trial.music(1)
		trial.floor(1)
		trial.music(2)
		deadline := trial.serving.activity.game.Snapshot().State["deadline"]
		trial.chest()
		trial.music(2)
		trial.declaredQuota()
		trial.declaredKill("one")
		trial.declaredKill("two")
		trial.declaredKill("two")
		trial.music(2)
		if trial.serving.activity.game.Snapshot().State["completed"] == true {
			t.Fatal("chest/quota/duplicate earned victory")
		}
		trial.declaredKill("three")
		victory := trial.music(4)
		state := trial.serving.activity.game.Snapshot().State
		if state["completed"] != true || state["deadline"] != float64(0) {
			t.Fatal("qualified terminal did not retire race", state)
		}
		time.Sleep(15 * time.Second)
		retained := trial.music(4)
		if retained.Header <= victory.Header {
			t.Fatal("ending did not remain independently published before Results")
		}
		trial.send("strike.observation.restarted", nil)
		trial.music(4)
		trial.send("mission.countdown.elapsed", nil)
		trial.music(0)
		if trial.serving.activity.game.Snapshot().State["phase"] != "postgame" {
			t.Fatal("Results handler omitted")
		}
		complete, results := 0, 0
		for _, command := range trial.commands {
			if command.Type == "activity.complete" {
				complete++
			}
			if command.Type == "activity.results" {
				results++
			}
		}
		if complete != 1 || results != 1 || deadline.(float64)-float64(trial.serving.origin.UnixMilli()) != 240000 {
			t.Fatal("presentation changed gameplay outputs/deadline", complete, results, deadline)
		}
		for _, row := range trial.serving.Observations() {
			if row.Key.Key == 0xbe7daf71 && row.State.Marker != 255 {
				t.Fatal("empty cut dialogue was started", row)
			}
		}
	})
}

func TestShadowCallAVWipeCancellationLegacyResumeTimeoutAndFreshRetry(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newShadowAVTrial(t)
		trial.floor(10)
		trial.music(2)
		original := trial.serving.activity.game.Snapshot().State["deadline"]
		trial.send("combat.report", map[string]any{"kind": "death", "solo": true, "checkpointWipe": true})
		trial.music(2)
		trial.send("player.respawned", map[string]any{"checkpointCancelled": true})
		trial.music(2)
		trial.send("combat.report", map[string]any{"kind": "death", "solo": true})
		trial.music(0)
		trial.send("player.respawned", map[string]any{"checkpointCancelled": true, "epoch": -1})
		trial.music(0)
		trial.send("player.respawned", map[string]any{"checkpointCancelled": true})
		trial.music(2)
		if trial.serving.activity.game.Snapshot().State["deadline"] != original {
			t.Fatal("revive renewed attempt")
		}
		trial.send("strike.shadow.elapsed", map[string]any{"deadline": original, "atUnixMilli": original})
		trial.music(0)
		trial.send("player.respawned", map[string]any{"checkpointCancelled": true})
		trial.music(0)
		state := trial.serving.activity.game.Snapshot().State
		if state["phase"] != "failed" || state["checkpointRequired"] != true {
			t.Fatal("timeout cancelled by revive")
		}
		trial.send("strike.checkpoint.retry", map[string]any{"epoch": state["sceneEpoch"].(float64) + 1})
		trial.music(0)
		trial.send("strike.shadow.start", map[string]any{"atUnixMilli": original.(float64) + 1000})
		trial.music(1)
		if trial.serving.activity.game.Snapshot().State["deadline"] != original.(float64)+241000 {
			t.Fatal("fresh attempt lost exactly four minutes")
		}
	})
}

func TestShadowCallAVReplacementAndCommittedDepartureDoNotReplayIntro(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newShadowAVTrial(t)
		trial.floor(99)
		trial.music(2)
		old := trial.serving.sessions[1]
		originalDeadline := trial.serving.activity.game.Snapshot().State["deadline"]
		definition, ok := trial.serving.activity.policy.gameDefinition()
		if !ok {
			t.Fatal("registered definition absent")
		}
		definition.ActivityHash = shadowCallSelection.ActivityHash
		prior := trial.serving.activity.game
		reopened, err := game.OpenDefinition(trial.serving.ctx, trial.serving.activity.id, trial.serving.activity.owner, definition, trial.serving.main.server.Store)
		if err != nil || reopened == prior || reopened.Snapshot().State["musicStage"] != float64(2) {
			t.Fatal("persistent VM reopen lost earned music stage", err)
		}
		trial.serving.activity.game = reopened
		trial.send("strike.observation.restarted", nil)
		trial.scene("spire", 8)
		trial.music(2)
		old.closed.Store(true)
		replacement, _ := admitGeneratedMissionForTest(t, trial.serving.main, t.Name()+"/replacement", shadowCallSelection, 5678)
		defer replacement.selectedCore.Publication.stop()
		if replacement.selectedCore == old.selectedCore || !replacement.selectedCore.ResumedMission {
			t.Fatal("replacement did not transfer same-activity authority")
		}
		body, err := replacement.selectedCore.buildDestinationSensorSnapshot(8, true, true)
		if err != nil {
			t.Fatal(err)
		}
		records, err := readInitialSensorRecords(body)
		if err != nil {
			t.Fatal(err)
		}
		music, err := readMusicSensorRecord(records[shadowAVMusic])
		if err != nil || !reflect.DeepEqual(music.Arguments, []uint32{2}) {
			t.Fatal("new-core constructor lost retained music", music, err)
		}
		if trial.serving.activity.game.Snapshot().State["deadline"] != originalDeadline {
			t.Fatal("replacement renewed deadline")
		}
	})
	synctest.Test(t, func(t *testing.T) {
		trial := newShadowAVTrial(t)
		trial.floor(99)
		trial.music(2)
		original := trial.serving.activity.game.Snapshot().State["deadline"]
		trial.scene("route-0", 0)
		trial.music(0)
		trial.send("strike.trigger", map[string]any{"scene": "spire", "name": "floor00"})
		trial.music(0)
		trial.scene("spire", 8)
		trial.music(0)
		if trial.serving.activity.game.Snapshot().State["deadline"] != original {
			t.Fatal("departure renewed deadline")
		}
		trial.floor(100)
		trial.music(2)
	})
}

func TestShadowCallAVLegacyCompletionDoesNotInventFiniteEnding(t *testing.T) {
	for _, phase := range []string{"mission_complete", "postgame"} {
		t.Run(phase, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				serving := newRetailPresentationTrial(t, retailPresentationOptions{Kind: "shadow-call", Selection: shadowCallSelection, Scenes: map[int]int32{1: 8}, CutoffState: map[string]any{"scene": "spire", "phase": phase, "completed": true, "deadline": 0}, CutoffEvidence: []string{"Legacy completed-state negative; no earned new musicStage field is supplied."}})
				trial := &shadowAVTrial{t: t, serving: serving}
				trial.music(0)
				trial.send("strike.observation.restarted", nil)
				trial.scene("spire", 8)
				trial.music(0)
				trial.send("mission.countdown.elapsed", nil)
				trial.music(0)
			})
		})
	}
}

// This unconditional full driver is also run against immutable intake/removal/
// early-victory controls. Its gameplay boundary does not depend on music tests.
func TestShadowCallAVExportFullRegisteredAttempt(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newShadowAVTrial(t)
		var steps []map[string]any
		var emissions []map[string]any
		observed := 0
		capture := func(id string) {
			trial.serving.Refresh(t, 1)
			state := trial.serving.activity.game.Snapshot().State
			steps = append(steps, map[string]any{"id": id, "phase": state["phase"], "completed": state["completed"], "deadline": state["deadline"], "wizard_kills": state["wizardKills"]})
			rows := trial.serving.MusicObservations()
			for _, row := range rows[observed:] {
				if row.Key != shadowAVMusic {
					continue
				}
				if len(emissions) > 0 && reflect.DeepEqual(emissions[len(emissions)-1]["arguments"], row.State.Arguments) {
					continue
				}
				emissions = append(emissions, map[string]any{"controller_key": "683d842a:11:0", "arguments": row.State.Arguments, "header": row.Header, "time_us": len(steps) * 1000000, "scene": "spire", "source": id, "runtime_family": 11, "clock_kind": "synthetic_contract_step_not_retail_time"})
			}
			observed = len(rows)
		}
		capture("owned-race-start")
		trial.floor(1001)
		capture("accepted-source-floor00")
		trial.chest()
		capture("qualified-chest")
		trial.declaredQuota()
		capture("current-generation-quota-alone")
		trial.declaredKill("first")
		trial.declaredKill("second")
		trial.declaredKill("second")
		capture("two-unique-deaths")
		trial.declaredKill("third")
		capture("third-current-death-and-quota")
		// The production countdown is30s. This declared scheduler event exercises
		// the ordinary Results handler after a distinct ending publication stage.
		time.Sleep(30 * time.Second)
		trial.send("mission.countdown.elapsed", nil)
		capture("results")
		complete, results := 0, 0
		for _, command := range trial.commands {
			if command.Type == "activity.complete" {
				complete++
			}
			if command.Type == "activity.results" {
				results++
			}
		}
		state := trial.serving.activity.game.Snapshot().State
		if state["completed"] != true || state["phase"] != "postgame" || complete != 1 || results != 1 {
			t.Fatal("full gameplay driver did not reach one Results", state, complete, results)
		}
		directory := os.Getenv("D1_SHADOW_AV_EXPORT_DIR")
		if directory == "" {
			return
		}
		if err := os.MkdirAll(directory, 0755); err != nil {
			t.Fatal(err)
		}
		runtime := map[string]any{"runtime_kind": "offline_contract_driver", "presentation_emissions": emissions, "steps": steps, "gameplay_checks": map[string]bool{"completion_once": complete == 1, "results_once": results == 1, "results": state["phase"] == "postgame"}, "limits": []string{"Registered mission/adapters/projector/selected writer. Floor uses actual C12 ingress; full export uses declared current published-generation chest/death/quota events, separately covered by representative native continuation.", "F11 is ungraded by the F5 audio evaluator; synthetic event-relative clocks are not video registration. Quest transactions are checked independently."}}
		body, err := json.MarshalIndent(runtime, "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(directory+"/runtime.json", append(body, '\n'), 0644); err != nil {
			t.Fatal(err)
		}
		body, err = json.MarshalIndent(trial.commands, "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(directory+"/commands.json", append(body, '\n'), 0644); err != nil {
			t.Fatal(err)
		}
	})
}
