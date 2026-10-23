package bap

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"slices"
	"strconv"
	"testing"
	"testing/synctest"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func gardensSpireAVSource(t *testing.T) map[string][]int {
	t.Helper()
	raw, err := os.ReadFile("testdata/gardens-spire-av.json")
	if err != nil {
		t.Fatal(err)
	}
	var source struct {
		Cohorts     map[string]struct{ Counts []int }
		Controllers []struct {
			Registry, Name   string
			SequenceResource string `json:"sequence_resource"`
			Index            int
		}
	}
	if err := json.Unmarshal(raw, &source); err != nil {
		t.Fatal(err)
	}
	for _, controller := range source.Controllers {
		registry, err := strconv.ParseUint(controller.Registry, 16, 32)
		if err != nil || controller.SequenceResource == "" {
			t.Fatal("independent source identity is incomplete", controller, err)
		}
		sceneIndex := int32(72)
		if uint32(registry) == gardensSpireWarbase {
			sceneIndex = 224
		}
		scene, err := destinationPackageScene("gardens-spire", sceneIndex)
		if err != nil {
			t.Fatal(err)
		}
		definition, err := scene.sensorNamed(controller.Registry, controller.Name, 5)
		if err != nil || definition.Key != fmt.Sprintf("%08x", registry) || definition.Index != controller.Index {
			t.Fatal("installed sequence differs from the independent source", controller, err)
		}
	}
	quotas := make(map[string][]int)
	for name, row := range source.Cohorts {
		quotas[name] = row.Counts
	}
	return quotas
}

// The fixture supplies independent original demand. Native actor/interaction
// observations here are declared admitted contracts; this is not physics or a
// retail full-mission input replay. The separate545-input suite retains those
// original bytes and the real gate incident decoder.
type gardensSpireAVTrial struct {
	t      *testing.T
	trial  *retailPresentationTrial
	serial int
	quotas map[string][]int
}

func newGardensSpireAVTrial(t *testing.T) *gardensSpireAVTrial {
	t.Helper()
	segment := loadRetailPresentationSegment(t, "gardens-spire-av-startup.json", "spire-startup")
	var ready, started retailPresentationInput
	for _, input := range segment.OriginalInputs {
		if input.Kind != SAKind06 {
			continue
		}
		body := retailPresentationBytes(t, input.InnerHex, input.InnerSHA256, input.ID)
		update, err := DecodeStorySense(body[4:])
		if err != nil {
			t.Fatal("original startup feedback", input.ID, err)
		}
		for _, record := range update.Records {
			if record.PlayerState == nil || record.PlayerState.Core.ContentOrdinal != 18 || !record.PlayerState.Core.Ready() {
				continue
			}
			if record.PlayerState.Core.Started() && started.ID == "" {
				started = input
			}
			if !record.PlayerState.Core.Started() && ready.ID == "" {
				ready = input
			}
		}
	}
	if ready.ID == "" || started.ID == "" {
		t.Fatal("original startup bracket lacks Ready-only and Started")
	}
	trial := newRetailPresentationTrial(t, retailPresentationOptions{
		Kind: "gardens-spire", Selection: marsGardensSpireActivity,
		Scenes: map[int]int32{1: 144, 2: 112}, Startup: true,
		OwnerCharacterKey: 0x200000000ef35ec8, OriginUS: ready.TimestampUS,
	})
	result := &gardensSpireAVTrial{t: t, trial: trial, quotas: gardensSpireAVSource(t)}
	mark := trial.Mark()
	trial.Input(t, 1, ready)
	trial.AssertNone(t, mark, StorySensorKey{gardensSpireNarrative, 5, 0}, StorySensorKey{gardensSpireNarrative, 5, 4}, StorySensorKey{gardensSpireNarrative, 5, 6})
	trial.Input(t, 1, started)
	if trial.activity.policy.Mission.StartupPresentation != nil {
		deadline := startupPresentationDeadline(t, trial)
		time.Sleep(time.Until(deadline))
		synctest.Wait()
	}
	return result
}

func (trial *gardensSpireAVTrial) send(kind string, values map[string]any) {
	trial.t.Helper()
	trial.serial++
	data := map[string]any{}
	for key, value := range values {
		data[key] = value
	}
	state := trial.trial.activity.game.Snapshot().State
	for key, field := range map[string]string{"scene": "scene", "epoch": "sceneEpoch", "observationEpoch": "observationEpoch"} {
		if _, supplied := data[key]; !supplied {
			data[key] = state[field]
		}
	}
	if _, supplied := data["sequence"]; !supplied {
		data["sequence"] = trial.serial
	}
	activity := trial.trial.activity
	activity.mu.Lock()
	defer activity.mu.Unlock()
	if err := activity.game.Dispatch(trial.trial.ctx, game.Event{ID: fmt.Sprintf("spire-av/%d", trial.serial), Type: kind, Data: data}); err != nil {
		trial.t.Fatal(err)
	}
	snapshot := activity.game.Snapshot().State
	if err := activity.game.Drain(trial.trial.ctx, func(command game.Command) error {
		// Transactions/results serving have their independent acceptance tests.
		// Every objective/encounter uses the registered production projector.
		if command.Type == "activity.complete" || command.Type == "activity.results" || command.Type == "activity.stats" {
			return nil
		}
		return activity.policy.Mission.Project(trial.trial.ctx, activity, command, snapshot)
	}); err != nil {
		trial.t.Fatal("actual Spire projection", err)
	}
}

func (trial *gardensSpireAVTrial) scene(name string, index int32) {
	trial.t.Helper()
	session := trial.trial.sessions[1]
	session.mu.Lock()
	session.restorationWire().current = &bubbleReference{Index: index, Ordinal: index, Kind: 1}
	session.selectedCore.PhaseScenes.observeCurrent(*session.restorationWire().current)
	_, err := session.selectedCore.buildDestinationSensorSnapshot(index, true, true)
	session.mu.Unlock()
	if err != nil {
		trial.t.Fatal(err)
	}
	clock := session.restorationWire().sensorClock()
	admitStrikePresentationSceneForTest(trial.t, session)
	session.restorationWire().restoreSensorClock(clock)
	trial.send("strike.scene.ready", map[string]any{"id": name})
}

func (trial *gardensSpireAVTrial) sequence(key StorySensorKey, marker uint8, args []uint32) retailPresentationObservation {
	trial.t.Helper()
	mark := trial.trial.Mark()
	trial.trial.Refresh(trial.t, 1)
	for _, row := range trial.trial.Observations()[mark:] {
		if row.Key == key && row.State.Marker == marker && slices.Equal(row.State.Arguments, args) {
			return row
		}
	}
	trial.t.Fatal("forced selected publication lacks expected sequence", key, marker, args)
	return retailPresentationObservation{}
}

func (trial *gardensSpireAVTrial) localCue(index int) {
	trial.t.Helper()
	raw, err := os.ReadFile("testdata/gardens-spire-av.json")
	if err != nil {
		trial.t.Fatal(err)
	}
	var source struct {
		Rows []struct {
			Key   string
			State struct {
				Source struct {
					Registry string
					Family   int8
					Index    int16
				}
			}
		} `json:"source_local_sequences"`
	}
	if err := json.Unmarshal(raw, &source); err != nil {
		trial.t.Fatal(err)
	}
	key := StorySensorKey{gardensSpireWarbase, 5, index}
	for _, row := range source.Rows {
		if row.Key != fmt.Sprintf("f305afe6:5:%d", index) {
			continue
		}
		actual := trial.sequence(key, 0, nil)
		expected := SensorReference{gardensSpireHex(trial.t, row.State.Source.Registry), row.State.Source.Family, row.State.Source.Index}
		if actual.State.Source != expected {
			trial.t.Fatal("warbase cue lost independently captured context", key, actual.State.Source, expected)
		}
		return
	}
	trial.t.Fatal("independent local sequence source missing", index)
}

func (trial *gardensSpireAVTrial) clear(names ...string) {
	trial.t.Helper()
	for _, name := range names {
		quota := trial.quotas[name]
		if quota == nil {
			for _, group := range gardensSpireCohorts["preboss"].Groups {
				if group.Name == name {
					for _, count := range group.Counts {
						quota = append(quota, int(count))
					}
				}
			}
		}
		if len(quota) == 0 {
			trial.t.Fatal("undeclared synthetic cohort", name)
		}
		trial.send("strike.squad", map[string]any{"name": name, "generation": 4, "authorityGeneration": 4, "quota": quota, "consumedByTemplate": quota})
	}
}

func (trial *gardensSpireAVTrial) kill(name string) {
	trial.t.Helper()
	trial.send("strike.actor", map[string]any{"name": name, "generation": 4, "authorityGeneration": 4, "bodyVitality": 15, "retired": false})
	live := trial.serial
	trial.send("strike.actor.killed", map[string]any{"name": name, "authorityGeneration": 4, "killed": true, "requiresDeathWitness": true,
		"allowsRetiredDeathWitness": true, "terminalSerial": 1000 + live, "currentLifetimeSequence": live})
	trial.send("strike.actor", map[string]any{"name": name, "generation": 4, "authorityGeneration": 4, "bodyVitality": 0, "retired": true})
}

func (trial *gardensSpireAVTrial) toGate() {
	trial.scene("rubicon", 160)
	trial.send("strike.trigger", map[string]any{"name": "rubicon"})
	trial.scene("mesa", 112)
	trial.send("strike.trigger", map[string]any{"name": "mesa"})
	trial.send("strike.interaction", map[string]any{"name": "tower"})
	trial.scene("gatehouse", 72)
	trial.send("strike.trigger", map[string]any{"name": "gatehouse"})
	trial.send("strike.trigger", map[string]any{"name": "wall"})
	for _, name := range []string{"wave1-psion1", "wave1-psion2", "wave1-leg1", "wave1-leg2"} {
		trial.kill(name)
	}
	trial.clear("sq_wave_1_b")
	trial.clear("sq_wave_2_a", "sq_wave_2_b")
	trial.clear("sq_wave_3_a", "sq_wave_3_b")
}

func (trial *gardensSpireAVTrial) toWake() {
	trial.toGate()
	trial.send("strike.interaction", map[string]any{"name": "gate"})
	if trial.trial.activity.game.Snapshot().State["gateScanned"] != true {
		trial.t.Fatal("earned gate action rejected")
	}
	trial.scene("warbase", 224)
	trial.send("strike.trigger", map[string]any{"name": "warbase"})
	for _, name := range []string{"bridge-close", "bridge-spawn", "bridge-second", "preboss", "ascend"} {
		trial.send("strike.trigger", map[string]any{"name": name})
	}
	trial.clear("sq_preboss1", "sq_preboss2")
}

func (trial *gardensSpireAVTrial) population(name string, expected []int16) {
	trial.populationIn(72, gardensSpireGatehouse, name, expected)
}

func (trial *gardensSpireAVTrial) populationIn(index int32, registry uint32, name string, expected []int16) {
	trial.t.Helper()
	trial.trial.Refresh(trial.t, 1)
	core := trial.trial.sessions[1].selectedCore
	body, err := core.buildDestinationSensorSnapshot(index, true, true)
	if err != nil {
		trial.t.Fatal(err)
	}
	records, err := readInitialSensorRecords(body)
	if err != nil {
		trial.t.Fatal(err)
	}
	scene, err := destinationPackageScene("gardens-spire", index)
	if err != nil {
		trial.t.Fatal(err)
	}
	definition, err := scene.sensorNamed(fmt.Sprintf("%08x", registry), name, 1)
	if err != nil {
		trial.t.Fatal(err)
	}
	actual := feedbackSquadCounts(trial.t, records[StorySensorKey{registry, 1, definition.Index}])
	if !slices.Equal(actual, expected) {
		trial.t.Fatal("actual serialized cohort differs from independent capture/retirement", name, actual, expected)
	}
}

func TestGardensSpireAVWarbaseOriginalVolumesStageActualDemand(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newGardensSpireAVTrial(t)
		trial.toGate()
		trial.send("strike.interaction", map[string]any{"name": "gate"})
		// A source-correct later-scene sensor cannot advance the current gate.
		session := trial.trial.sessions[1]
		future := NewSelectedAccountRequest(session.serviceToken, SAIncident,
			triggerIncidentBody(t, 0x200000000ef35ec8, StorySensorKey{gardensSpireWarbase, 29, 49}), 0)
		trial.trial.activity.mu.Lock()
		err := trial.trial.activity.input(trial.trial.ctx, session, future)
		trial.trial.activity.mu.Unlock()
		if err != nil || trial.trial.activity.game.Snapshot().State["bridgeCloseReached"] == true {
			t.Fatal("foreign scene advanced bridge", err)
		}
		trial.scene("warbase", 224)
		trial.send("strike.trigger", map[string]any{"name": "warbase"})
		trial.clear("sq_preboss1", "sq_preboss2")
		if trial.trial.activity.game.Snapshot().State["prebossCleared"] == true {
			t.Fatal("unissued preboss quota earned a clear")
		}
		for _, name := range []string{"sq_bridge_b_a", "sq_bridge_b_b", "sq_preboss1"} {
			scene, err := destinationPackageScene("gardens-spire", 224)
			if err != nil {
				t.Fatal(err)
			}
			sensor, err := scene.sensorNamed("f305afe6", name, 1)
			if err != nil {
				t.Fatal(err)
			}
			if _, issued := trial.trial.sessions[1].selectedCore.MissionAuthority[StorySensorKey{gardensSpireWarbase, 1, sensor.Index}]; issued {
				t.Fatal("warbase arrival prematurely issued staged cohort", name)
			}
		}
		raw, err := os.ReadFile("testdata/gardens-spire-av.json")
		if err != nil {
			t.Fatal(err)
		}
		var source struct {
			Triggers []struct {
				Frame    int             `json:"frame"`
				Trigger  TriggerIncident `json:"trigger"`
				Original []struct {
					Schema string `json:"schema_hex"`
					Inner  string `json:"inner_hex"`
					SHA    string `json:"inner_sha256"`
				} `json:"original_inputs"`
			} `json:"trigger_inputs"`
		}
		if err := json.Unmarshal(raw, &source); err != nil {
			t.Fatal(err)
		}
		for _, stage := range []struct {
			Index       int16
			Flag, Squad string
			Counts      []int16
		}{
			{49, "bridgeCloseReached", "sq_bridge_b_a", []int16{3}},
			{48, "bridgeSpawnReached", "sq_lastline_top_a", []int16{1}},
			{53, "bridgeSecondReached", "sq_bridge_b_b", []int16{3}},
			{50, "prebossReached", "sq_preboss1", []int16{3}},
		} {
			foreign := NewSelectedAccountRequest(session.serviceToken, SAIncident,
				triggerIncidentBody(t, 0x200000000ef35ec9, StorySensorKey{gardensSpireWarbase, 29, int(stage.Index)}), 0)
			trial.trial.activity.mu.Lock()
			err := trial.trial.activity.input(trial.trial.ctx, session, foreign)
			trial.trial.activity.mu.Unlock()
			if err != nil || trial.trial.activity.game.Snapshot().State[stage.Flag] == true {
				t.Fatal("foreign subject advanced stage", stage, err)
			}
			found := false
			for _, row := range source.Triggers {
				if row.Trigger.Sensor.Registry != gardensSpireWarbase || row.Trigger.Sensor.Index != stage.Index {
					continue
				}
				for _, input := range row.Original {
					body, err := hex.DecodeString(input.Schema)
					if err != nil {
						t.Fatal(err)
					}
					incident, err := DecodeStoryIncident(body)
					if err != nil {
						t.Fatal(err)
					}
					trigger, err := DecodeTriggerIncident(incident)
					if err != nil || trigger.Sensor != row.Trigger.Sensor {
						continue
					}
					// Original schema/selector bytes are reused, but the contract
					// drive has its own clock. No frame-to-runtime timing claim.
					native := retailPresentationInput{ID: fmt.Sprintf("c24:f%d:F29:%d", row.Frame, stage.Index), Kind: SAIncident,
						InnerHex: input.Inner, InnerSHA256: input.SHA, SchemaHex: input.Schema}
					trial.trial.Input(t, 1, native)
					if trial.trial.activity.game.Snapshot().State[stage.Flag] != true {
						t.Fatal("actual original owned trigger failed", stage)
					}
					trial.populationIn(224, gardensSpireWarbase, stage.Squad, stage.Counts)
					// Population inspection performs a real refresh/constructor,
					// which resets the player getter to sequence zero. Supply the
					// omitted fresh player feedback before the next real incident.
					clock := session.restorationWire().sensorClock()
					admitStrikePresentationSceneForTest(t, session)
					session.restorationWire().restoreSensorClock(clock)
					before := trial.trial.activity.game.Snapshot()
					trial.trial.Input(t, 1, native)
					if !reflect.DeepEqual(before.State, trial.trial.activity.game.Snapshot().State) {
						t.Fatal("duplicate original trigger mutated earned state", stage)
					}
					found = true
				}
			}
			if !found {
				t.Fatal("independent original trigger missing", stage)
			}
			if stage.Index == 49 {
				trial.localCue(37)
			}
		}
		trial.populationIn(224, gardensSpireWarbase, "sq_lastline", []int16{2, 2})
		trial.populationIn(224, gardensSpireWarbase, "sq_preboss2", []int16{1, 1, 2})
		trial.populationIn(224, gardensSpireWarbase, "sq_bridge_b_c", []int16{1, 1, 1, 1})
		trial.clear("sq_preboss1", "sq_preboss2")
		trial.send("strike.trigger", map[string]any{"name": "ascend"})
		if trial.trial.activity.game.Snapshot().State["phase"] != "wake" {
			t.Fatal("unobserved variant cohorts still gate ordinary Eye")
		}
		trial.send("strike.interaction", map[string]any{"name": "wake"})
		trial.sequence(StorySensorKey{gardensSpireWarbase, 5, 38}, 255, nil)
		trial.send("strike.actor", map[string]any{"name": "primus", "authorityGeneration": 4, "bodyVitality": 15, "retired": false})
		trial.sequence(StorySensorKey{gardensSpireWarbase, 5, 38}, 255, nil)
		trial.send("strike.actor", map[string]any{"name": "primus", "generation": 0, "authorityGeneration": 4, "bodyVitality": 15, "retired": false})
		trial.sequence(StorySensorKey{gardensSpireWarbase, 5, 38}, 255, nil)
		trial.send("strike.actor", map[string]any{"name": "primus", "generation": 4, "authorityGeneration": 4, "bodyVitality": 15, "retired": false})
		trial.localCue(38)
		roar := StorySensorKey{gardensSpireWarbase, 5, 38}
		priorRoar := trial.sequence(roar, 0, nil)
		mark := trial.trial.Mark()
		actor := trial.trial.activity.game.Snapshot().State["actors"].(map[string]any)["primus"].(map[string]any)
		trial.send("strike.actor", map[string]any{"name": "primus", "generation": 4, "authorityGeneration": 4,
			"sequence": actor["sequence"], "bodyVitality": 15, "retired": false})
		trial.trial.AssertNone(t, mark, roar)
		assertRetailPresentationRetainedAge(t, priorRoar, trial.sequence(roar, 0, nil))
		trial.populationIn(224, gardensSpireWarbase, "sq_boss_intro", []int16{2, 2})
		trial.send("strike.actor", map[string]any{"name": "primus", "generation": 4, "authorityGeneration": 4, "bodyVitality": 11, "retired": false})
		trial.populationIn(224, gardensSpireWarbase, "sq_boss_wave_a", []int16{3, 1})
		trial.localCue(39)
		trial.send("strike.actor", map[string]any{"name": "primus", "generation": 4, "authorityGeneration": 4, "bodyVitality": 6, "retired": false})
		trial.populationIn(224, gardensSpireWarbase, "sq_boss_wave_b", []int16{3, 1})
		trial.localCue(40)
		if trial.trial.activity.game.Snapshot().State["bossReinforced"] == true {
			t.Fatal("reinforcement released with initial/wave demand")
		}
		trial.send("strike.actor", map[string]any{"name": "primus", "generation": 4, "authorityGeneration": 4, "bodyVitality": 4, "retired": false})
		trial.populationIn(224, gardensSpireWarbase, "sq_boss_reinforce", []int16{2})
	})
}

func TestGardensSpireAVStartupUsesOriginalPlayingClockAndCannotReplay(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		segment := loadRetailPresentationSegment(t, "gardens-spire-av-startup.json", "spire-startup")
		interval := earthMoonRetailTickInterval(t, segment)
		intro := venusMarsRetailAnchor(t, segment, 54082, StorySensorKey{gardensSpireNarrative, 5, 0})
		locate := venusMarsRetailAnchor(t, segment, 54082, StorySensorKey{gardensSpireNarrative, 5, 6})
		landing := venusMarsRetailAnchor(t, segment, 54099, StorySensorKey{gardensSpireNarrative, 5, 4})
		trial := newGardensSpireAVTrial(t)
		if interval != sensorClockTick || !trial.trial.sessions[1].selectedCore.Story.Started {
			t.Fatal("startup lacks actual original Ready/Started and native clock")
		}
		actualIntro := trial.sequence(intro.Resource.key(t), 0, nil)
		actualLocate := trial.sequence(locate.Resource.key(t), 0, nil)
		actualLanding := trial.sequence(landing.Resource.key(t), 0, nil)
		if actualLocate.State.StartTick != actualIntro.State.StartTick ||
			actualLanding.State.StartTick-actualIntro.State.StartTick != landing.Authority.StartTick-intro.Authority.StartTick {
			t.Fatal("startup lost independent native activation spacing", actualIntro, actualLocate, actualLanding)
		}
		mark := trial.trial.Mark()
		for _, input := range segment.OriginalInputs {
			if input.Kind == SAKind06 {
				trial.trial.Input(t, 1, input)
			}
		}
		trial.trial.AssertNone(t, mark, intro.Resource.key(t), locate.Resource.key(t), landing.Resource.key(t))
		refreshed := trial.sequence(landing.Resource.key(t), 0, nil)
		assertRetailPresentationRetainedAge(t, actualLanding, refreshed)
	})
}

func TestGardensSpireAVGateUsesCapturedCohortsWithoutCircularMiniboss(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newGardensSpireAVTrial(t)
		trial.toGate()
		if trial.trial.activity.game.Snapshot().State["phase"] != "gate" {
			t.Fatal("later optional enemies still gate the door")
		}
		trial.sequence(StorySensorKey{gardensSpireNarrative, 5, 20}, 0, nil)
		for _, index := range []int{17, 18} {
			key := StorySensorKey{gardensSpireGatehouse, 1, index}
			if _, present := trial.trial.sessions[1].selectedCore.MissionAuthority[key]; present {
				t.Fatal("post-gate cohort issued before owned action", key)
			}
		}
		trial.send("strike.interaction", map[string]any{"name": "gate", "epoch": -1})
		if trial.trial.activity.game.Snapshot().State["gateScanned"] == true {
			t.Fatal("stale gate accepted")
		}
		trial.send("strike.interaction", map[string]any{"name": "gate"})
		trial.population("sq_miniboss", []int16{1})
		trial.population("sq_miniboss_backup", []int16{1, 1})
		before := trial.trial.activity.game.Snapshot()
		trial.send("strike.interaction", map[string]any{"name": "gate"})
		if !reflect.DeepEqual(before.State, trial.trial.activity.game.Snapshot().State) {
			t.Fatal("duplicate gate changed earned state")
		}
		trial.clear("sq_miniboss", "sq_miniboss_backup")
		trial.send("strike.observation.restarted", nil)
		trial.scene("gatehouse", 72)
		if trial.trial.activity.game.Snapshot().State["phase"] != "reach-warbase" {
			t.Fatal("optional retirement blocked restored travel")
		}
		trial.trial.Refresh(t, 1)
		trial.population("sq_miniboss", []int16{0})
		trial.population("sq_miniboss_backup", []int16{0, 0})
	})
}

func TestGardensSpireAVMusicAgeVoiceOrderAndFullCompletion(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newGardensSpireAVTrial(t)
		trial.sequence(StorySensorKey{gardensSpireNarrative, 5, 0}, 0, nil)
		trial.sequence(StorySensorKey{gardensSpireNarrative, 5, 4}, 0, nil)
		trial.toWake()
		music := StorySensorKey{gardensSpireNarrative, 5, 1}
		prior := trial.sequence(music, 0, []uint32{1})
		trial.sequence(StorySensorKey{gardensSpireNarrative, 5, 29}, 0, nil)
		mark := trial.trial.Mark()
		trial.send("strike.interaction", map[string]any{"name": "wake"})
		updated := trial.sequence(music, 0, []uint32{3})
		assertRetailPresentationRetainedAge(t, prior, updated)
		musicOrder, voiceOrder := -1, -1
		for i, row := range trial.trial.Observations()[mark:] {
			if row.Refresh {
				continue
			}
			if row.Key == music && row.State.Marker == 0 && slices.Equal(row.State.Arguments, []uint32{3}) {
				musicOrder = i
			}
			if row.Key == (StorySensorKey{gardensSpireNarrative, 5, 30}) && row.State.Marker == 0 {
				voiceOrder = i
			}
		}
		if musicOrder < 0 || voiceOrder <= musicOrder {
			t.Fatal("actual wake writer lost music-before-voice order", musicOrder, voiceOrder)
		}
		trial.send("strike.actor", map[string]any{"name": "primus", "generation": 4, "authorityGeneration": 4, "bodyVitality": 0, "retired": true})
		trial.sequence(music, 0, []uint32{3})
		trial.kill("primus")
		trial.sequence(music, 255, []uint32{7})
		trial.send("strike.interaction", map[string]any{"name": "claim"})
		trial.sequence(StorySensorKey{gardensSpireNarrative, 5, 34}, 0, nil)
		trial.sequence(StorySensorKey{gardensSpireNarrative, 5, 2}, 0, nil)
		trial.send("mission.countdown.elapsed", nil)
		if trial.trial.activity.game.Snapshot().State["phase"] != "postgame" {
			t.Fatal("full registered route failed Results")
		}
		var published []retailPresentationObservation
		for _, row := range trial.trial.Observations() {
			if !row.Refresh && (row.Key.Key == gardensSpireNarrative || row.Key.Key == gardensSpireGatehouse || row.Key.Key == gardensSpireWarbase) {
				published = append(published, row)
			}
		}
		data, err := json.Marshal(published)
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("SPIRE_AV_WRITER_JSON %s", data)
	})
}

func TestGardensSpireAVPostGatePartialRetirementSurvivesNewPrimary(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newGardensSpireAVTrial(t)
		trial.toGate()
		trial.send("strike.interaction", map[string]any{"name": "gate"})
		trial.clear("sq_miniboss")
		trial.send("strike.observation.restarted", nil)
		trial.scene("gatehouse", 72)
		trial.population("sq_miniboss", []int16{0})
		trial.population("sq_miniboss_backup", []int16{1, 1})
		old := trial.trial.sessions[1]
		old.closed.Store(true)
		replacement, _ := admitGeneratedMissionForTest(t, trial.trial.main, t.Name()+"/replacement", marsGardensSpireActivity, 5679)
		core := replacement.selectedCore
		defer core.Publication.stop()
		if !core.ResumedMission || core == old.selectedCore || core.ResumedScene != 72 {
			t.Fatal("not supported new-primary restoration", core.ResumedScene)
		}
		body, err := core.buildDestinationSensorSnapshot(72, true, true)
		if err != nil {
			t.Fatal(err)
		}
		records, err := readInitialSensorRecords(body)
		if err != nil {
			t.Fatal(err)
		}
		for index, expected := range map[int][]int16{17: {0}, 18: {1, 1}} {
			actual := feedbackSquadCounts(t, records[StorySensorKey{gardensSpireGatehouse, 1, index}])
			if !slices.Equal(actual, expected) {
				t.Fatal("replacement lost surviving/retired optional demand", index, actual, expected)
			}
		}
	})
}

func TestGardensSpireAVEarnedMusicSurvivesReopenWipeAndReplacement(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newGardensSpireAVTrial(t)
		trial.toWake()
		trial.send("strike.interaction", map[string]any{"name": "wake"})
		key := StorySensorKey{gardensSpireNarrative, 5, 1}
		prior := trial.sequence(key, 0, []uint32{3})
		snapshot := trial.trial.activity.game.Snapshot()
		definition := game.GardensSpireDefinition()
		definition.ActivityHash = trial.trial.activity.selection.ActivityHash
		reopened, err := game.OpenDefinition(t.Context(), snapshot.ID, snapshot.Owner, definition, trial.trial.main.server.Store)
		if err != nil {
			t.Fatal(err)
		}
		trial.trial.activity.game = reopened
		trial.send("strike.observation.restarted", nil)
		trial.sequence(key, 0, []uint32{3})
		trial.scene("warbase", 224)
		after := trial.sequence(key, 0, []uint32{3})
		assertRetailPresentationRetainedAge(t, prior, after)
		trial.send("combat.report", map[string]any{"kind": "death", "solo": true})
		trial.sequence(key, 255, []uint32{3})
		trial.send("player.respawned", map[string]any{"checkpointCancelled": true, "epoch": -1})
		trial.sequence(key, 255, []uint32{3})
		trial.send("player.respawned", map[string]any{"checkpointCancelled": true})
		trial.sequence(key, 0, []uint32{3})
		trial.send("combat.report", map[string]any{"kind": "death", "solo": true})
		trial.sequence(key, 255, []uint32{3})
		trial.send("player.respawned", map[string]any{"scene": "gatehouse"})
		trial.sequence(key, 255, []uint32{3})
		trial.send("player.respawned", nil)
		trial.sequence(key, 0, []uint32{3})
		trial.send("combat.report", map[string]any{"kind": "death", "solo": true})
		trial.sequence(key, 255, []uint32{3})
		mark := trial.trial.Mark()
		epoch := trial.trial.activity.game.Snapshot().State["sceneEpoch"].(float64)
		trial.send("strike.checkpoint.retry", map[string]any{"scene": "warbase", "epoch": epoch + 1})
		trial.sequence(key, 0, []uint32{3})
		for _, row := range trial.trial.Observations()[mark:] {
			if !row.Refresh && row.Key.Key == gardensSpireNarrative && (row.Key.Index == 0 || row.Key.Index == 4 || row.Key.Index == 6) && row.State.Marker != 255 {
				t.Fatal("checkpoint retry replayed finite startup", row)
			}
		}
		if trial.trial.activity.game.Snapshot().State["phase"] != "primus" {
			t.Fatal("retry lost earned wake policy")
		}
		trial.scene("gatehouse", 72)
		trial.sequence(key, 255, []uint32{3})
		trial.send("strike.scene.ready", map[string]any{"id": "warbase", "epoch": -1})
		trial.sequence(key, 255, []uint32{3})
		trial.scene("warbase", 224)
		trial.sequence(key, 0, []uint32{3})
		old := trial.trial.sessions[1]
		old.closed.Store(true)
		replacement, _ := admitGeneratedMissionForTest(t, trial.trial.main, t.Name()+"/replacement", marsGardensSpireActivity, 5678)
		core := replacement.selectedCore
		defer core.Publication.stop()
		if !core.ResumedMission || core == old.selectedCore || core.ResumedScene != 224 {
			t.Fatal("not a supported new-primary restoration", core.ResumedScene)
		}
		body, err := core.buildDestinationSensorSnapshot(224, true, true)
		if err != nil {
			t.Fatal(err)
		}
		records, err := readInitialSensorRecords(body)
		if err != nil {
			t.Fatal(err)
		}
		retained, err := decodeRetailPresentationSequence(records[key])
		if err != nil || retained.Marker != 0 || !slices.Equal(retained.Arguments, []uint32{3}) {
			t.Fatal("replacement lost earned music", retained, err)
		}
	})
}

func TestGardensSpireAVLegacyPrimusCannotInferHistoricalRoar(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newGardensSpireAVTrial(t)
		trial.toWake()
		trial.send("strike.interaction", map[string]any{"name": "wake"})
		key := StorySensorKey{gardensSpireWarbase, 5, 38}
		trial.sequence(key, 255, nil)
		snapshot := trial.trial.activity.game.Snapshot()
		if snapshot.State["primusRoarPending"] != true || snapshot.State["presentationCues"].(map[string]any)["presentation/warbase/seq_ogreroar_close"] != nil {
			t.Fatal("legacy fixture already contains a roar receipt")
		}
		// Explicit historical fixture: earned gameplay predates this finite cue's
		// arming field. Preserve all other durable phase and observation data.
		delete(snapshot.State, "primusRoarPending")
		prior := snapshot.Revision
		snapshot.Revision++
		body, err := json.Marshal(snapshot)
		if err != nil {
			t.Fatal(err)
		}
		store := trial.trial.main.server.Store
		if err := store.CommitGameState(t.Context(), snapshot.ID, prior, body, []byte(`{"type":"test.legacy-primus-presentation"}`)); err != nil {
			t.Fatal(err)
		}
		definition := game.GardensSpireDefinition()
		definition.ActivityHash = trial.trial.activity.selection.ActivityHash
		reopened, err := game.OpenDefinition(t.Context(), snapshot.ID, snapshot.Owner, definition, store)
		if err != nil {
			t.Fatal(err)
		}
		trial.trial.activity.game = reopened
		trial.send("strike.observation.restarted", nil)
		trial.scene("warbase", 224)
		mark := trial.trial.Mark()
		trial.send("strike.actor", map[string]any{"name": "primus", "generation": 4, "authorityGeneration": 4, "bodyVitality": 15, "retired": false})
		state := trial.trial.activity.game.Snapshot().State
		actor := state["actors"].(map[string]any)["primus"].(map[string]any)
		if state["phase"] != "primus" || actor["generation"] != float64(4) || actor["retired"] != false {
			t.Fatal("legacy negative did not accept current live boss observation", state)
		}
		trial.trial.AssertNone(t, mark, key)
		trial.sequence(key, 255, nil)
	})
}

func TestGardensSpireAVPendingWipeCancellationRetainsAgeAndCommitRestarts(t *testing.T) {
	for _, mode := range []string{"gatehouse-intro", "before-wake", "after-wake"} {
		t.Run(mode, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				trial := newGardensSpireAVTrial(t)
				key := StorySensorKey{gardensSpireNarrative, 5, 0}
				var args []uint32
				index := int32(72)
				if mode == "gatehouse-intro" {
					trial.toGate()
				} else {
					trial.toWake()
					key.Index, index, args = 1, 224, []uint32{1}
					if mode == "after-wake" {
						trial.send("strike.interaction", map[string]any{"name": "wake"})
						args = []uint32{3}
					}
				}
				before := trial.sequence(key, 0, args)
				state := trial.trial.activity.game.Snapshot().State
				introRetired := state["musicIntroRetired"]
				target := map[string]any{"scene": state["scene"], "index": index, "phase": state["phase"], "epoch": state["sceneEpoch"]}
				stale := map[string]any{"scene": state["scene"], "index": index, "phase": state["phase"], "epoch": state["sceneEpoch"].(float64) - 1}
				trial.send("combat.report", map[string]any{"kind": "death", "checkpointWipe": true, "checkpointTarget": stale})
				if trial.trial.activity.game.Snapshot().State["interrupted"] == true {
					t.Fatal("stale checkpoint proposal interrupted mission")
				}
				assertRetailPresentationRetainedAge(t, before, trial.sequence(key, 0, args))
				trial.send("combat.report", map[string]any{"kind": "death", "checkpointWipe": true, "checkpointTarget": target})
				if trial.trial.activity.game.Snapshot().State["interrupted"] != true {
					t.Fatal("qualified pending wipe was not exercised")
				}
				assertRetailPresentationRetainedAge(t, before, trial.sequence(key, 0, args))
				if mode == "after-wake" {
					trial.send("strike.observation.restarted", nil)
					trial.scene("warbase", 224)
					assertRetailPresentationRetainedAge(t, before, trial.sequence(key, 0, args))
					// Shared observation restart retires the old pending target.
					// Re-propose under the still-current scene before testing cancel.
					if trial.trial.activity.game.Snapshot().State["interrupted"] == true {
						t.Fatal("retired observation target still owns interruption")
					}
					trial.send("combat.report", map[string]any{"kind": "death", "checkpointWipe": true, "checkpointTarget": target})
				}
				trial.send("player.respawned", map[string]any{"checkpointCancelled": true, "epoch": state["sceneEpoch"].(float64) - 1})
				if trial.trial.activity.game.Snapshot().State["interrupted"] != true {
					t.Fatal("stale cancellation consumed pending wipe")
				}
				assertRetailPresentationRetainedAge(t, before, trial.sequence(key, 0, args))
				trial.send("player.respawned", map[string]any{"checkpointCancelled": true})
				cancelled := trial.trial.activity.game.Snapshot().State
				if cancelled["interrupted"] == true || cancelled["musicIntroRetired"] != introRetired {
					t.Fatal("cancelled proposal retired playing intro", cancelled)
				}
				assertRetailPresentationRetainedAge(t, before, trial.sequence(key, 0, args))
				if mode == "gatehouse-intro" {
					return
				}
				time.Sleep(time.Second)
				trial.send("combat.report", map[string]any{"kind": "death", "checkpointWipe": true, "checkpointTarget": target})
				mark := trial.trial.Mark()
				trial.send("strike.checkpoint.retry", map[string]any{"scene": "warbase", "epoch": state["sceneEpoch"].(float64) + 1})
				restarted := trial.sequence(key, 0, args)
				if restarted.State.StartTick <= before.State.StartTick {
					t.Fatal("committed retry retained retired occurrence", before, restarted)
				}
				var stages []uint8
				var headers []uint32
				for _, row := range trial.trial.Observations()[mark:] {
					if row.Key == key && !row.Refresh {
						stages = append(stages, row.State.Marker)
						headers = append(headers, row.Header)
					}
				}
				if !reflect.DeepEqual(stages, []uint8{255, 0}) || headers[1] <= headers[0] {
					t.Fatal("retry lost ordered stop then fresh start", stages, headers)
				}
			})
		})
	}
}
