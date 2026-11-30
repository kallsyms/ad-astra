package bap

import (
	"bytes"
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

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/v2/internal/game"
)

var (
	fistAVIntro       = StorySensorKey{fistCrotaPresentation, 5, 4}
	fistAVBonzo       = StorySensorKey{fistCrotaPresentation, 5, 5}
	fistAVGrottoVoice = StorySensorKey{fistCrotaPresentation, 5, 2}
)

func TestFistOfCrotaAVIndependentSourceOwnsLocalVolumeAndMusic(t *testing.T) {
	raw, err := os.ReadFile("testdata/fist-of-crota-av-source.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Sources []struct {
			Tag, SHA256 string
			Size        int
			RawHex      string `json:"raw_hex"`
		}
		Monitor struct {
			ReferenceOffset int `json:"reference_offset"`
			Volume          struct {
				Offset           int
				Minimum, Maximum [3]float64
			}
		}
		RitualPositions [][3]float64 `json:"ritual_positions"`
		Controllers     []struct{ Name, Key, Resource, Descriptor, Bank string }
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	sources := map[string][]byte{}
	for _, source := range fixture.Sources {
		body, err := hex.DecodeString(source.RawHex)
		sum := sha256.Sum256(body)
		if err != nil || len(body) != source.Size || hex.EncodeToString(sum[:]) != source.SHA256 {
			t.Fatal("source hash/extent changed", source.Tag, err)
		}
		sources[source.Tag] = body
	}
	monitor, volume := sources["80cc0538"], sources["80cc052b"]
	offset := fixture.Monitor.ReferenceOffset
	if binary.BigEndian.Uint32(monitor[offset:]) != fistCrotaRefinery || monitor[offset+4] != 58 ||
		!bytes.Equal(monitor[offset:offset+8], volume[fixture.Monitor.Volume.Offset+8:fixture.Monitor.Volume.Offset+16]) {
		t.Fatal("ritual monitor no longer names the independently retained local volume")
	}
	for _, position := range fixture.RitualPositions {
		for axis := range 3 {
			if position[axis] < fixture.Monitor.Volume.Minimum[axis] || position[axis] > fixture.Monitor.Volume.Maximum[axis] {
				t.Fatal("ritual source placement lies outside local approach volume", position)
			}
		}
	}
	for _, controller := range fixture.Controllers {
		command := primarySequenceCommand(fistCrotaPresentation, controller.Name, 0, 1)
		key, err := command.sensorKey("fist-of-crota")
		if err != nil || fmt.Sprintf("%08x:%d:%d", key.Key, key.Variant, key.Index) != controller.Key || controller.Resource == "" || controller.Descriptor == "" || controller.Bank == "" {
			t.Fatal("production music escaped installed source identity", controller, key, err)
		}
	}
}

// This fixture uses the registered ordinary mission, actual source bindings,
// production effects and selected writer. Combat terminals remain declared
// decoder-boundary inputs; the new occupancy and boss trigger use encoded C06
// and C12. It is not a retail capture or a native gameplay trial.
type fistAVTrial struct {
	t        *testing.T
	trial    *retailPresentationTrial
	serial   int
	commands []game.Command
}

func newFistAVTrial(t *testing.T) *fistAVTrial {
	t.Helper()
	trial := newRetailPresentationTrial(t, retailPresentationOptions{Kind: "fist-of-crota", Selection: fistOfCrotaSelection, Scenes: map[int]int32{1: 16}})
	result := &fistAVTrial{t: t, trial: trial}
	clock := trial.sessions[1].restorationWire().sensorClock()
	admitStrikePresentationSceneForTest(t, trial.sessions[1])
	trial.sessions[1].restorationWire().restoreSensorClock(clock)
	result.send("activity.ready", nil)
	return result
}

func (trial *fistAVTrial) send(kind string, values map[string]any) {
	trial.t.Helper()
	trial.serial++
	data := map[string]any{}
	for key, value := range values {
		data[key] = value
	}
	state := trial.trial.activity.game.Snapshot().State
	for key, field := range map[string]string{"scene": "scene", "epoch": "sceneEpoch", "observationEpoch": "observationEpoch"} {
		if _, provided := data[key]; !provided {
			data[key] = state[field]
		}
	}
	if _, provided := data["sequence"]; !provided {
		data["sequence"] = trial.serial
	}
	activity := trial.trial.activity
	activity.mu.Lock()
	defer activity.mu.Unlock()
	if err := activity.game.Dispatch(trial.trial.ctx, game.Event{ID: fmt.Sprintf("fist-av/%d", trial.serial), Type: kind, Data: data}); err != nil {
		trial.t.Fatal(err)
	}
	snapshot := activity.game.Snapshot().State
	if err := activity.game.Drain(trial.trial.ctx, func(command game.Command) error {
		trial.commands = append(trial.commands, command)
		// Completion transactions have independent mission acceptance tests.
		// Every objective/encounter here uses the actual registered projector.
		if command.Type == "activity.complete" || command.Type == "activity.results" || command.Type == "activity.stats" {
			return nil
		}
		return activity.policy.Adapter.Project(trial.trial.ctx, activity, command, snapshot)
	}); err != nil {
		trial.t.Fatal("real Fist projection", err)
	}
}

func (trial *fistAVTrial) scene(id string, index int32) {
	trial.t.Helper()
	session := trial.trial.sessions[1]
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

func fistAVMonitorRequest(t *testing.T, session *Session, epoch byte, observations ...PlayerMonitorSense) SelectedAccountRequest {
	t.Helper()
	schemas, err := loadSensedSchemas()
	if err != nil {
		t.Fatal(err)
	}
	var writer SchemaBitWriter
	writer.WriteUint(uint64(epoch)<<1, 10)
	firstSequence := max(uint32(100), session.selectedCore.Senses[fistOfCrotaRitualMonitor].Sequence+1)
	for index, sense := range observations {
		writer.WriteBit(true)
		writer.WriteUint(uint64(fistOfCrotaRitualMonitor.Key), 32)
		writer.WriteUint(29, 7)
		writer.WriteUint(uint64(fistOfCrotaRitualMonitor.Index+32768), 16)
		writer.WriteBit(true)
		anyMatched, allMatched := uint64(0), uint64(0)
		if sense.AnyMatched {
			anyMatched = 1
		}
		if sense.AllMatched {
			allMatched = 1
		}
		state := bapwire.SchemaRecord{Schema: bapwire.SchemaID(schemas[28]), Fields: bapwire.SchemaFields{
			0: {Scalar: anyMatched}, 1: {Scalar: allMatched}, 2: {Scalar: uint64(uint32(sense.MatchedCount) ^ 0x80000000)}, 3: {Scalar: uint64(uint32(sense.Unknown08) ^ 0x80000000)},
		}}
		if err := state.WriteTo(&writer); err != nil {
			t.Fatal(err)
		}
		writer.WriteUint(uint64(firstSequence+uint32(index)), 32)
	}
	writer.WriteBit(false)
	return NewSelectedAccountRequest(session.serviceToken, SAKind06, writer.Bytes(), 0)
}

func (trial *fistAVTrial) input(request SelectedAccountRequest, feedback bool) {
	trial.t.Helper()
	session := trial.trial.sessions[1]
	if feedback && request.Kind == SAKind06 {
		if _, err := session.destinationCoreSensorFeedback(request); err != nil {
			trial.t.Fatal("actual occupancy feedback", err)
		}
	}
	activity := trial.trial.activity
	activity.mu.Lock()
	defer activity.mu.Unlock()
	if err := activity.input(trial.trial.ctx, session, request); err != nil {
		trial.t.Fatal("actual ordinary input", err)
	}
}

func (trial *fistAVTrial) monitor() {
	trial.t.Helper()
	session := trial.trial.sessions[1]
	challenge := session.selectedCore.MissionAuthority[fistOfCrotaRitualMonitor].(PlayerMonitorState).Unknown08
	trial.input(fistAVMonitorRequest(trial.t, session, session.restorationWire().sensorEpoch, PlayerMonitorSense{AnyMatched: true, AllMatched: true, MatchedCount: 1, Unknown08: challenge}), true)
}

func (trial *fistAVTrial) actor(name string, sequence uint32, vitality uint64) {
	trial.t.Helper()
	scenes, err := fistOfCrotaSpec().resolve()
	if err != nil {
		trial.t.Fatal(err)
	}
	current := trial.trial.sessions[1].restorationWire().current.Index
	for key, binding := range scenes[current].bindings {
		if binding.ID != name {
			continue
		}
		authority := trial.trial.sessions[1].selectedCore.MissionAuthority[key].(ActorSensorState)
		if authority.Generation == nil {
			trial.t.Fatal("published fixed actor lacks generation", name)
		}
		kind, data, accepted := authoredStrikeSenseData(StorySenseRecord{Sensor: key, Sequence: sequence, NativeFields: map[int]uint64{0: uint64(*authority.Generation), 8: vitality, 9: 0, 10: 0}}, authority)
		if !accepted || kind != "actor" {
			trial.t.Fatal("actual native getter rejected fixed actor", name)
		}
		data["name"] = name
		trial.send("strike.actor", data)
		return
	}
	trial.t.Fatal("missing source actor", name)
}

func (trial *fistAVTrial) kill(name string) {
	trial.t.Helper()
	sequence := uint32(1)
	actors, _ := trial.trial.activity.game.Snapshot().State["actors"].(map[string]any)
	actorState, _ := actors[name].(map[string]any)
	if previous, present := actorState["sequence"].(float64); present {
		sequence = uint32(previous) + 1
	}
	trial.actor(name, sequence, 14)
	scenes, err := fistOfCrotaSpec().resolve()
	if err != nil {
		trial.t.Fatal(err)
	}
	session := trial.trial.sessions[1]
	current := session.restorationWire().current.Index
	for _, binding := range scenes[current].bindings {
		if binding.ID != name {
			continue
		}
		combatant, member := binding.CombatantHash, binding.MemberNameHash
		actor, generation, accepted := authoredStrikeReportedActor(scenes[current], session.selectedCore.MissionAuthority, CombatActor{Identity: CombatActorIdentity{CombatantNameHash: &combatant}, Unknown10: &member})
		if !accepted || !actor.RequireDeathWitness {
			trial.t.Fatal("fixed actor terminal lost source identity/witness", name)
		}
		trial.send("strike.actor.killed", map[string]any{"name": name, "authorityGeneration": generation, "killed": true, "requiresDeathWitness": actor.RequireDeathWitness})
		trial.actor(name, sequence+1, 0)
		return
	}
	trial.t.Fatal("fixed actor absent", name)
}

func (trial *fistAVTrial) sequence(key StorySensorKey, marker uint8, args []uint32) retailPresentationObservation {
	trial.t.Helper()
	mark := trial.trial.Mark()
	trial.trial.Refresh(trial.t, 1)
	for _, row := range trial.trial.Observations()[mark:] {
		if row.Key == key && row.State.Marker == marker && (args == nil || reflect.DeepEqual(row.State.Arguments, args)) {
			return row
		}
	}
	trial.t.Fatal("actual writer omitted expected Fist sequence", key, marker, args)
	return retailPresentationObservation{}
}

func (trial *fistAVTrial) boss() {
	trial.t.Helper()
	trial.scene("blast", 16)
	trial.scene("refinery", 152)
	trial.monitor()
	if trial.trial.activity.game.Snapshot().State["phase"] != "blade" {
		trial.t.Fatal("current encoded local approach did not release Blade")
	}
	trial.kill("blade")
	trial.scene("grotto", 120)
	trial.input(gateLordOptionalTriggerRequest(trial.t, trial.trial.sessions[1], StorySensorKey{fistCrotaGrotto, 29, 44}, 99), false)
	if trial.trial.activity.game.Snapshot().State["phase"] != "boss" {
		trial.t.Fatal("earned encoded approach did not start Sardon")
	}
}

func TestFistOfCrotaAVLegacyAndReturnedScenesCannotInventFinitePresentation(t *testing.T) {
	for _, completed := range []bool{false, true} {
		t.Run(fmt.Sprint(completed), func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				phase := "passage"
				if completed {
					phase = "mission_complete"
				}
				serving := newRetailPresentationTrial(t, retailPresentationOptions{Kind: "fist-of-crota", Selection: fistOfCrotaSelection, Scenes: map[int]int32{1: 152},
					CutoffState: map[string]any{"scene": "refinery", "sceneEpoch": 3, "phase": phase, "ritualCleared": true, "bladeDefeated": true, "completed": completed,
						"musicIntroPending": nil, "musicMode": nil, "presentationGrottoPending": nil},
					CutoffEvidence: []string{"Legacy earned Blade/completion snapshot, predating new finite music and pending tunnel-voice ownership."}})
				trial := &fistAVTrial{t: t, trial: serving}
				mark := serving.Mark()
				trial.send("strike.observation.restarted", nil)
				trial.scene("blast", 16)
				trial.sequence(fistAVIntro, SequenceStoppedMarker, nil)
				trial.scene("grotto", 120)
				trial.sequence(fistAVGrottoVoice, SequenceStoppedMarker, nil)
				if completed {
					trial.sequence(fistAVBonzo, SequenceStoppedMarker, nil)
				}
				for _, row := range serving.Observations()[mark:] {
					if row.State.Marker != SequenceStoppedMarker && (row.Key == fistAVIntro || row.Key == fistAVGrottoVoice || completed && row.Key.Key == fistCrotaPresentation) {
						t.Fatal("legacy snapshot invented historical finite presentation", completed, row)
					}
				}
			})
		})
	}
}

func TestFistOfCrotaAVActualWriterRetainsAgeAndEarnedTravelVoice(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newFistAVTrial(t)
		trial.scene("blast", 16)
		intro := trial.sequence(fistAVIntro, 0, []uint32{1})
		time.Sleep(time.Second)
		trial.send("strike.observation.restarted", nil)
		trial.scene("blast", 16)
		refreshed := trial.sequence(fistAVIntro, 0, []uint32{1})
		assertRetailPresentationRetainedAge(t, intro, refreshed)
		trial.scene("refinery", 152)
		trial.sequence(fistAVIntro, SequenceStoppedMarker, nil)
		trial.monitor()
		if trial.trial.activity.game.Snapshot().State["ritualCleared"] == true {
			t.Fatal("monitor fabricated ritual quota exhaustion")
		}
		trial.kill("blade")
		trial.sequence(fistAVGrottoVoice, SequenceStoppedMarker, nil)
		trial.scene("grotto", 120)
		voice := trial.sequence(fistAVGrottoVoice, 0, nil)
		approach := trial.sequence(fistAVBonzo, 0, []uint32{1})
		time.Sleep(time.Second)
		trial.input(gateLordOptionalTriggerRequest(t, trial.trial.sessions[1], StorySensorKey{fistCrotaGrotto, 29, 44}, 99), false)
		fight := trial.sequence(fistAVBonzo, 0, []uint32{3})
		assertRetailPresentationRetainedAge(t, approach, fight)
		trial.send("strike.observation.restarted", nil)
		trial.scene("grotto", 120)
		retained := trial.sequence(fistAVBonzo, 0, []uint32{3})
		assertRetailPresentationRetainedAge(t, fight, retained)
		voiceRefresh := trial.sequence(fistAVGrottoVoice, 0, nil)
		assertRetailPresentationRetainedAge(t, voice, voiceRefresh)
		// Production same-activity primary replacement transfers durable typed
		// authority; the new constructor must preserve selection and its age.
		old := trial.trial.sessions[1]
		before := old.selectedCore.MissionAuthority[fistAVBonzo].(SequenceSensorState)
		old.closed.Store(true)
		replacement, _ := admitGeneratedMissionForTest(t, trial.trial.main, t.Name()+"/replacement", fistOfCrotaSelection, 5678)
		defer replacement.selectedCore.Publication.stop()
		if replacement.selectedCore == old.selectedCore || !replacement.selectedCore.ResumedMission || replacement.selectedCore.ResumedScene != 120 {
			t.Fatal("did not exercise actual new primary/core replacement")
		}
		body, err := replacement.selectedCore.buildDestinationSensorSnapshot(120, true, true)
		if err != nil {
			t.Fatal(err)
		}
		records, err := readInitialSensorRecords(body)
		if err != nil {
			t.Fatal(err)
		}
		after, err := decodeRetailPresentationSequence(records[fistAVBonzo])
		if err != nil || !equalRetailPresentationState(before, after, true) {
			t.Fatal("new core lost retained Bonzo age/selection", before, after, err)
		}
	})
}

func TestFistOfCrotaAVRitualIngressRejectsStaleUnappliedAndTransientReports(t *testing.T) {
	for _, negative := range []string{"unaccepted", "old-load", "old-challenge", "not-started", "pending-load", "empty", "positive-then-empty"} {
		t.Run(negative, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				trial := newFistAVTrial(t)
				trial.scene("refinery", 152)
				session := trial.trial.sessions[1]
				challenge := session.selectedCore.MissionAuthority[fistOfCrotaRitualMonitor].(PlayerMonitorState).Unknown08
				sense := PlayerMonitorSense{AnyMatched: true, AllMatched: true, MatchedCount: 1, Unknown08: challenge}
				epoch := session.restorationWire().sensorEpoch
				feedback := true
				switch negative {
				case "unaccepted":
					feedback = false
				case "old-load":
					epoch++
				case "old-challenge":
					sense.Unknown08--
				case "not-started":
					session.selectedCore.Story.Started = false
				case "pending-load":
					session.selectedCore.Load.GoalPhase = 2
				case "empty":
					sense.AnyMatched = false
					sense.MatchedCount = 0
				}
				observations := []PlayerMonitorSense{sense}
				if negative == "positive-then-empty" {
					observations = append(observations, PlayerMonitorSense{AllMatched: true, Unknown08: challenge})
				}
				trial.input(fistAVMonitorRequest(t, session, epoch, observations...), feedback)
				if trial.trial.activity.game.Snapshot().State["phase"] != "ritual" {
					t.Fatal("unsafe ritual ingress", negative)
				}
			})
		})
	}
}

func TestFistOfCrotaAVRitualUsesWrittenChallengeWithoutWaitingForUnrelatedVoice(t *testing.T) {
	for _, unrelatedVoice := range []bool{false, true} {
		t.Run(fmt.Sprint(unrelatedVoice), func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				earned := newEarnedCheckpointTrial(t, fistOfCrotaDefinition(), fistOfCrotaSpec())
				earned.send("strike.scene.ready", map[string]any{"id": "refinery"})
				serving := newRetailPresentationTrial(t, retailPresentationOptions{Kind: "fist-of-crota", Selection: fistOfCrotaSelection, Scenes: map[int]int32{1: 152},
					CutoffState: earned.runtime.Snapshot().State, CutoffEvidence: []string{"Registered Refinery admission policy before its encounter effect is delivered; no monitor challenge seeded."}})
				trial := &fistAVTrial{t: t, trial: serving}
				session := serving.sessions[1]
				clock := session.restorationWire().sensorClock()
				admitStrikePresentationSceneForTest(t, session)
				session.restorationWire().restoreSensorClock(clock)
				activity := serving.activity
				state := activity.game.Snapshot().State
				project := func(command game.Command) error {
					return activity.policy.Adapter.Project(serving.ctx, activity, command, state)
				}
				command := game.Command{ID: "fist-av/withheld-ritual", Type: "encounter.activate", Objective: "ritual"}
				if unrelatedVoice {
					if err := project(command); err != nil {
						t.Fatal("publish ritual challenge", err)
					}
					command = game.Command{ID: "fist-av/withheld-voice", Type: "encounter.activate", Objective: "presentation/refinery"}
				}
				serving.connections[1].fail.Store(true)
				if err := project(command); err == nil || len(activity.storyPending) == 0 {
					t.Fatal("control did not withhold a real selected-writer publication", err)
				}
				serving.connections[1].fail.Store(false)
				challenge, err := fistOfCrotaRitualRevision(state)
				if err != nil {
					t.Fatal(err)
				}
				request := fistAVMonitorRequest(t, session, session.restorationWire().sensorEpoch, PlayerMonitorSense{AnyMatched: true, AllMatched: true, MatchedCount: 1, Unknown08: challenge})
				if _, err := session.destinationCoreSensorFeedback(request); err != nil {
					t.Fatal(err)
				}
				update, err := DecodeStorySense(request.Body)
				if err != nil {
					t.Fatal(err)
				}
				event := activity.fistOfCrotaRitualEvent(session, update)
				if (event != nil) != unrelatedVoice {
					t.Logf("publication-control publishing=%v prepared=%+v committed=%+v", session.selectedCore.MissionPublishing, session.selectedCore.MissionAuthority[fistOfCrotaRitualMonitor], activity.publishedStrikeCaptureAuthority(session, session.selectedCore, fistOfCrotaRitualMonitor))
					t.Fatal("prepared monitor authority or unrelated voice changed gameplay eligibility", unrelatedVoice, event)
				}
				// Finish the same immutable pending write, then ordinary encoded
				// ingress must release Blade with no quota exhaustion or audio gate.
				if err := project(command); err != nil {
					t.Fatal("retry exact withheld publication", err)
				}
				trial.monitor()
				if activity.game.Snapshot().State["phase"] != "blade" {
					t.Fatal("written local challenge could not recover after withheld publication")
				}
			})
		})
	}
}

func TestFistOfCrotaAVCancellationRetainsAgeAndCommittedRetryCreatesNewOccurrence(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newFistAVTrial(t)
		trial.boss()
		before := trial.sequence(fistAVBonzo, 0, []uint32{3})
		state := trial.trial.activity.game.Snapshot().State
		trial.send("combat.report", map[string]any{"kind": "death", "solo": true, "checkpointWipe": true})
		trial.send("player.respawned", map[string]any{"checkpointCancelled": true})
		cancelled := trial.sequence(fistAVBonzo, 0, []uint32{3})
		assertRetailPresentationRetainedAge(t, before, cancelled)
		time.Sleep(time.Second)
		trial.send("combat.report", map[string]any{"kind": "death", "solo": true, "checkpointWipe": true})
		mark := trial.trial.Mark()
		trial.send("strike.checkpoint.retry", map[string]any{"epoch": state["sceneEpoch"].(float64) + 1})
		restarted := trial.sequence(fistAVBonzo, 0, []uint32{1})
		if restarted.State.StartTick <= before.State.StartTick {
			t.Fatal("committed retry reused the retired occurrence", before, restarted)
		}
		var stages []uint8
		var headers []uint32
		for _, row := range trial.trial.Observations()[mark:] {
			if row.Key == fistAVBonzo && !row.Refresh {
				stages = append(stages, row.State.Marker)
				headers = append(headers, row.Header)
			}
		}
		if !reflect.DeepEqual(stages, []uint8{SequenceStoppedMarker, 0}) || headers[1] <= headers[0] {
			t.Fatal("retry did not publish stop before new start at separate application boundaries", stages, headers)
		}
		trial.scene("refinery", 152)
		trial.sequence(fistAVBonzo, SequenceStoppedMarker, nil)
		trial.scene("blast", 16)
		trial.sequence(fistAVIntro, SequenceStoppedMarker, nil)
	})
}

func TestFistOfCrotaAVLegacyStoppedCancellationRestoresOnlyCurrentOccurrence(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newFistAVTrial(t)
		trial.boss()
		before := trial.sequence(fistAVBonzo, 0, []uint32{3})
		time.Sleep(time.Second)
		trial.send("combat.report", map[string]any{"kind": "death", "solo": true})
		trial.sequence(fistAVBonzo, SequenceStoppedMarker, nil)
		trial.send("player.respawned", map[string]any{"checkpointCancelled": true, "epoch": -1})
		trial.sequence(fistAVBonzo, SequenceStoppedMarker, nil)
		trial.send("player.respawned", map[string]any{"checkpointCancelled": true})
		restored := trial.sequence(fistAVBonzo, 0, []uint32{3})
		if restored.State.StartTick <= before.State.StartTick {
			t.Fatal("already-stopped occurrence did not resume with a fresh activation age", before, restored)
		}
		mark := trial.trial.Mark()
		trial.send("player.respawned", map[string]any{"checkpointCancelled": true})
		trial.send("player.respawned", nil)
		trial.trial.AssertNone(t, mark, fistAVBonzo)
	})
}

// The driver deliberately has no presentation pass/fail expectations. Running
// this identical driver against intake and removal controls exposes actual
// emitted differences without changing reference audio or synthetic clocks.
func TestFistOfCrotaAVRuntimeDriver(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newFistAVTrial(t)
		var emissions, steps []map[string]any
		previous, step := 0, 0
		record := func(label string) {
			step++
			state := trial.trial.activity.game.Snapshot().State
			steps = append(steps, map[string]any{"id": label, "phase": state["phase"], "ritualAdmitted": state["ritualAdmitted"], "ritualCleared": state["ritualCleared"]})
			rows := trial.trial.Observations()
			for _, row := range rows[previous:] {
				if row.Refresh {
					continue
				}
				emissions = append(emissions, map[string]any{"controller_key": fmt.Sprintf("%08x:%d:%d", row.Key.Key, row.Key.Variant, row.Key.Index),
					"marker": row.State.Marker, "arguments": row.State.Arguments, "start_tick": row.State.StartTick,
					"header": row.Header, "scene": state["scene"], "source": label, "step_index": step, "time_us": step * 1_000_000,
					"clock_kind": "synthetic_contract_step_not_retail_time"})
			}
			previous = len(rows)
		}
		record("ready")
		trial.scene("blast", 16)
		record("blast-admission")
		trial.scene("refinery", 152)
		record("refinery-admission")
		trial.monitor()
		record("local-ritual-approach")
		// Retain the old supported quota route in the same driver, so intake
		// can finish and expose presentation differences independently of the
		// separate early-approach invariant test.
		trial.send("strike.squad", map[string]any{"name": "ritual_spawn_of_crota_prefab.ritual_acolytes_squad", "generation": 4, "authorityGeneration": 4, "quota": []int{1, 1, 1}, "consumedByTemplate": []int{1, 1, 1}})
		record("ritual-quota-fallback")
		trial.kill("blade")
		record("blade-terminal")
		for _, group := range fistOfCrotaEncounters["passage"].Groups {
			trial.send("strike.squad", map[string]any{"name": group.Name, "generation": 4, "authorityGeneration": 4, "quota": group.Counts, "consumedByTemplate": group.Counts})
		}
		record("optional-passage-cohorts")
		trial.scene("grotto", 120)
		record("earned-grotto-admission")
		trial.input(gateLordOptionalTriggerRequest(t, trial.trial.sessions[1], StorySensorKey{fistCrotaGrotto, 29, 44}, 99), false)
		record("earned-boss-approach")
		trial.actor("sardon", 1, 10)
		record("sardon-thrall-stage")
		trial.actor("sardon", 2, 5)
		record("sardon-acolyte-stage")
		// A fresh positive followed by the owned terminal and retirement is
		// required even after the two reconstructed reinforcement thresholds.
		trial.kill("sardon")
		record("sardon-terminal")
		trial.send("mission.countdown.elapsed", nil)
		record("results")
		if trial.trial.activity.game.Snapshot().State["phase"] != "postgame" {
			t.Fatal("ordinary registered route did not reach Results")
		}
		counts := map[string]int{}
		for _, command := range trial.commands {
			counts[command.Type]++
		}
		if counts["activity.complete"] != 1 || counts["activity.results"] != 1 {
			t.Fatal("music/VO changed mission completion contract", counts)
		}
		raw, err := json.Marshal(map[string]any{"runtime_kind": "offline_contract_driver", "presentation_emissions": emissions, "steps": steps,
			"gameplay_checks": map[string]any{"results": true, "completion_once": true, "results_once": true},
			"limits":          []string{"Actual registered script, source adapters, projector and selected writer; combat death reports are admitted decoder-boundary contracts.", "Synthetic driver clocks have no video registration.", "Rewards/native rendering/audible playback require separate evidence."}})
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("D1_AUDIO_RUNTIME_JSON=%s", raw)
	})
}

func TestFistOfCrotaAVRitualBladeResumePreservesSurvivingAcolytesAndAllocatesCold(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newFistAVTrial(t)
		trial.scene("refinery", 152)
		trial.monitor()
		session := trial.trial.sessions[1]
		key := StorySensorKey{fistCrotaRefinery, 1, 8}
		before := session.selectedCore.MissionAuthority[key].(SquadSensorState)
		if before.Generation == nil || before.SpawnSeed == nil {
			t.Fatal("fresh ritual did not allocate a native cohort")
		}
		// Canonical native family1 schema, with one of the three independent
		// categories depleted. This is not personal kill credit or full clear.
		schemas, err := loadSensedSchemas()
		if err != nil {
			t.Fatal(err)
		}
		entries := map[int]bapwire.SchemaFields{}
		for index, count := range []uint32{1, 0, 0} {
			entries[index] = bapwire.SchemaFields{0: {Scalar: uint64(count ^ 0x80000000)}}
		}
		fields := bapwire.SchemaFields{0: {Scalar: uint64(*before.Generation)}, 3: {Scalar: 2}, 6: {}, 7: {}, 8: {}, 9: {}, 10: {Fields: bapwire.SchemaFields{0: {Scalar: 3}, 1: {Array: &bapwire.SchemaArray{Count: 3, Entries: entries}}}}}
		var writer SchemaBitWriter
		writer.WriteUint(uint64(session.restorationWire().sensorEpoch)<<1, 10)
		writer.WriteBit(true)
		writer.WriteUint(uint64(key.Key), 32)
		writer.WriteUint(2, 7)
		writer.WriteUint(uint64(key.Index+32768), 16)
		writer.WriteBit(true)
		if err := (bapwire.SchemaRecord{Schema: bapwire.SchemaID(schemas[1]), Fields: fields}).WriteTo(&writer); err != nil {
			t.Fatal(err)
		}
		writer.WriteUint(1, 32)
		writer.WriteBit(false)
		trial.input(NewSelectedAccountRequest(session.serviceToken, SAKind06, writer.Bytes(), 0), true)
		observed, ok := session.selectedCore.Senses[key].SquadState()
		if !ok || !reflect.DeepEqual(observed.ConsumedByTemplate, []int32{1, 0, 0}) || trial.trial.activity.game.Snapshot().State["ritualCleared"] == true {
			t.Fatal("partial native cohort did not remain live", observed)
		}
		earned := trial.trial.activity.game.Snapshot().State
		trial.send("strike.observation.restarted", nil)
		trial.scene("refinery", 152)
		after := session.selectedCore.MissionAuthority[key].(SquadSensorState)
		if after.Generation != nil {
			t.Logf("ritual cohort generation before=%d after=%d, native partial quota=%v", *before.Generation, *after.Generation, observed.ConsumedByTemplate)
		}
		if after.Generation == nil || *after.Generation != *before.Generation || after.SpawnSeed == nil || *after.SpawnSeed != *before.SpawnSeed || !reflect.DeepEqual(after.DesiredMemberCounts, before.DesiredMemberCounts) {
			t.Fatal("new Blade restoration branch replaced the surviving ritual cohort", before, after)
		}
		retained, ok := session.selectedCore.Senses[key].SquadState()
		if !ok || !reflect.DeepEqual(retained.ConsumedByTemplate, observed.ConsumedByTemplate) {
			t.Fatal("Resume lost native partial quota", observed, retained)
		}
		cold := newRetailPresentationTrial(t, retailPresentationOptions{Kind: "fist-of-crota", Selection: fistOfCrotaSelection, Scenes: map[int]int32{1: 152}, CutoffState: earned,
			CutoffEvidence: []string{"Registered local ritual approach earned Blade while partial native Acolyte quota survives; cold authority is not retained or injected."}})
		coldTrial := &fistAVTrial{t: t, trial: cold}
		coldTrial.send("strike.observation.restarted", nil)
		coldTrial.scene("refinery", 152)
		allocated := cold.sessions[1].selectedCore.MissionAuthority[key].(SquadSensorState)
		if allocated.Generation == nil || *allocated.Generation == 0 || allocated.SpawnSeed == nil || !reflect.DeepEqual(allocated.DesiredMemberCounts, before.DesiredMemberCounts) {
			t.Fatal("cold Blade restoration did not allocate reconstructed live ritual demand", allocated)
		}
	})
}
