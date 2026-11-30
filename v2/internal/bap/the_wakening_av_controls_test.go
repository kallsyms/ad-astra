package bap

import (
	"encoding/json"
	"fmt"
	"github.com/kallsyms/ad-astra/v2/internal/game"
	"reflect"
	"testing"
	"testing/synctest"
	"time"
)

type wakeningAVPopulation struct {
	Counts               []int16
	Generation, Seed     uint64
	ActorEnabled         bool
	ActorCommandRevision uint32
}

// Read only successful selected-writer records, including generation/seed and
// all F1 demand. Prepared MissionAuthority is never the publication oracle.
func (trial *wakeningAVTrial) population(t *testing.T) map[StorySensorKey]wakeningAVPopulation {
	t.Helper()
	mark := trial.PopulationMark()
	trial.publish(t)
	out := map[StorySensorKey]wakeningAVPopulation{}
	for _, row := range trial.PopulationObservations()[mark:] {
		if row.Role != 1 || row.Record.Bits <= 2 {
			continue
		}
		state := wakeningAVPopulation{}
		r := newBubbleReader(row.Record.Data)
		r.bit()
		if !r.bit() {
			continue
		}
		if row.Key.Variant == 1 {
			fields, err := scanSelectedSchemaState(r, 0x8080071e, -1, 0, true)
			if err != nil {
				t.Fatal(err)
			}
			state.Counts = feedbackSquadCounts(t, row.Record)
			state.Generation, state.Seed = fields[5].Value, fields[6].Value
		} else if row.Key.Variant == 2 {
			decoded, err := readDevilsLairActorAuthority(row.Record)
			if err != nil {
				t.Fatal(err)
			}
			state.ActorCommandRevision = decoded.Field6Revision
			if r.bit() {
				state.Generation = r.u(31)
			}
			r.u(2)
			r.u(3)
			state.ActorEnabled = r.bit()
		} else {
			continue
		}
		out[row.Key] = state
	}
	return out
}

func (trial *wakeningAVTrial) sequence(t *testing.T, index int) SequenceSensorState {
	t.Helper()
	mark := trial.Mark()
	trial.Refresh(t, 1)
	for _, row := range trial.Observations()[mark:] {
		if row.Role == 1 && row.Key == (StorySensorKey{wakeningNarrative, 5, index}) {
			return row.State
		}
	}
	t.Fatal("successful selected writer omitted sequence", index)
	return SequenceSensorState{}
}

func wakeningAVTriggerRequest(t *testing.T, trial *wakeningAVTrial, key StorySensorKey, serial uint32, owner uint64) SelectedAccountRequest {
	t.Helper()
	var payload SchemaBitWriter
	for _, write := range []func(*SchemaBitWriter) error{
		(SensorIncidentHeader{Serial: serial, Subject: IncidentSubject{Kind: 1, Key: owner}}).write,
		(SensorIncidentPlayer{CharacterKey: owner}).write,
		(SensorReference{key.Key, int8(key.Variant), int16(key.Index)}).write,
	} {
		if err := write(&payload); err != nil {
			t.Fatal(err)
		}
	}
	payload.WriteUint(0, 32)
	body, err := (StoryIncident{Events: []uint16{2665}, Payload: payload.Bytes()}).Marshal()
	if err != nil {
		t.Fatal(err)
	}
	return NewSelectedAccountRequest(trial.sessions[1].serviceToken, SAIncident, body, 0)
}

func (trial *wakeningAVTrial) resume(t *testing.T, id string) {
	t.Helper()
	trial.activity.mu.Lock()
	err := trial.activity.policy.Adapter.Resume(trial.ctx, trial.activity, id)
	trial.activity.mu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
}

func wakeningAVChamber(t *testing.T, phase string) *wakeningAVTrial {
	t.Helper()
	trial := newWakeningAVTrial(t, 0x2000000011f35ec8)
	trial.start(t)
	trial.enter(t, "temple", 24)
	trial.send(t, "strike.trigger", map[string]any{"name": "temple_arrival"})
	trial.enter(t, "grave", 88)
	for i := 1; i <= 3; i++ {
		trial.clear(t, fmt.Sprintf("sq_m7_shrieker%d", i), []int{1})
	}
	trial.enter(t, "chamber", 80)
	if phase == "twist" {
		return trial
	}
	for _, name := range []string{"cave_approach", "hall_approach", "deck_approach"} {
		trial.send(t, "strike.trigger", map[string]any{"name": name})
	}
	if phase == "ogre" {
		return trial
	}
	trial.destroy(t, "ogre")
	if phase == "wakers" {
		return trial
	}
	trial.send(t, "strike.actor.cohort.dead", map[string]any{"id": "wakers", "trusted": true})
	return trial
}

func TestWakeningAVNativeTempleStagesAndRetainedResume(t *testing.T) {
	trial := newWakeningAVTrial(t)
	trial.start(t)
	trial.enter(t, "temple", 24)
	source, _ := destinationPackageScene("the-wakening", 24)
	session := trial.sessions[1]
	var previous map[StorySensorKey]wakeningAVPopulation
	for n, id := range []string{"temple-bowl", "temple-tube", "temple-floor"} {
		route, _ := wakeningAVRouteForTest(id)
		sensor, _ := source.sensorNamed(fmt.Sprintf("%08x", route.Registry), route.Name, 29)
		trial.native(t, wakeningAVTriggerRequest(t, trial, StorySensorKey{route.Registry, 29, sensor.Index}, uint32(501+n), session.selectedCore.Join.Identity.CharacterKey))
		current := trial.population(t)
		for _, stage := range []string{"temple-bowl", "temple-tube", "temple-floor"} {
			earned := trial.activity.game.Snapshot().State["templeStages"].(map[string]any)[stage] == true
			for _, group := range theWakeningEncounters[stage].Groups {
				def, _ := source.sensorNamed(fmt.Sprintf("%08x", wakeningTemple), group.Name, 1)
				key := StorySensorKey{wakeningTemple, 1, def.Index}
				got := current[key]
				if earned {
					if got.Generation == 0 || !reflect.DeepEqual(got.Counts, group.Counts) {
						t.Fatal("earned native stage lacks demand", stage, group.Name, got)
					}
					if old, ok := previous[key]; ok && old.Generation > 0 && (got.Generation != old.Generation || got.Seed != old.Seed) {
						t.Fatal("next stage replaced surviving cohort", key, old, got)
					}
				} else {
					for _, count := range got.Counts {
						if count != 0 {
							t.Fatal("future stage allocated early", stage, got)
						}
					}
				}
			}
		}
		previous = current
	}
	trial.resume(t, "temple-retention")
	trial.enter(t, "temple", 24)
	after := trial.population(t)
	for key, old := range previous {
		if key.Key == wakeningTemple && key.Variant == 1 && old.Generation > 0 && (after[key].Generation != old.Generation || after[key].Seed != old.Seed) {
			t.Fatal("Resume replaced survivors", key, old, after[key])
		}
	}
	// Required route remains independent of all optional clears.
	trial.send(t, "strike.trigger", map[string]any{"name": "temple_arrival"})
	if trial.activity.game.Snapshot().State["templeReached"] != true {
		t.Fatal("optional hidden clear gate")
	}
}

func TestWakeningAVMusicNativeBranchesRetainAgeAndCompletionSurvivors(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := wakeningAVChamber(t, "twist")
		firstObservation := trial.sequenceObservation(t, 3)
		first := firstObservation.State
		if first.Marker != 0 || !reflect.DeepEqual(first.Arguments, []uint32{1}) {
			t.Fatal("missing source selection branch1", first)
		}
		time.Sleep(time.Second)
		for _, name := range []string{"cave_approach", "hall_approach", "deck_approach"} {
			trial.send(t, "strike.trigger", map[string]any{"name": name})
		}
		ogreBefore := trial.population(t)
		trial.resume(t, "live-ogre")
		trial.enter(t, "chamber", 80)
		if after := trial.population(t); after[StorySensorKey{wakeningSelection, 2, 33}].Generation != ogreBefore[StorySensorKey{wakeningSelection, 2, 33}].Generation {
			t.Fatal("healthy Ogre recreated")
		}
		trial.destroy(t, "ogre")
		secondObservation := trial.sequenceObservation(t, 3)
		second := secondObservation.State
		assertRetailPresentationRetainedAge(t, firstObservation, secondObservation)
		if second.Marker != 0 || second.StartTick != first.StartTick || !reflect.DeepEqual(second.Arguments, []uint32{2}) {
			t.Fatal("branch2 restarted earned music", first, second)
		}
		before := trial.population(t)
		time.Sleep(time.Second)
		trial.send(t, "strike.actor.cohort.dead", map[string]any{"id": "wakers", "trusted": true})
		thirdObservation := trial.sequenceObservation(t, 3)
		third := thirdObservation.State
		assertRetailPresentationRetainedAge(t, secondObservation, thirdObservation)
		if third.Marker != 0 || third.StartTick != first.StartTick || !reflect.DeepEqual(third.Arguments, []uint32{4}) {
			t.Fatal("whole Waker boundary lacks supported branch4", third)
		}
		trial.resume(t, "soul-music")
		trial.enter(t, "chamber", 80)
		if got := trial.sequence(t, 3); !equalRetailPresentationState(got, third, true) {
			t.Fatal("same earned phase lost music age", third, got)
		}
		after := trial.population(t)
		for key, old := range before {
			if key.Key == wakeningSelection && key.Variant == 1 && old.Generation > 0 && (after[key].Generation != old.Generation || after[key].Seed != old.Seed) {
				t.Fatal("Soul transition replaced allocated adds", key, old, after[key])
			}
		}
		trial.destroy(t, "soul")
		if got := trial.sequence(t, 3); got.Marker != SequenceStoppedMarker {
			t.Fatal("Soul terminal lacks native secondary", got)
		}
		final := trial.population(t)
		for key, old := range after {
			if key.Key == wakeningSelection && key.Variant == 1 && old.Generation > 0 {
				if final[key].Generation != old.Generation || final[key].Seed != old.Seed {
					t.Fatal("completion disposed cohort", key, old, final[key])
				}
				for _, count := range final[key].Counts {
					if count != 0 {
						t.Fatal("completion retained replenishment", key)
					}
				}
			}
		}
		trial.send(t, "mission.countdown.elapsed", nil)
		if trial.activity.game.Snapshot().State["phase"] != "postgame" {
			t.Fatal("survivors gated Results")
		}
	})
}

func TestWakeningAVRecoveryScopeAndModernCancellation(t *testing.T) {
	for _, phase := range []string{"ogre", "wakers", "soul"} {
		for _, boundary := range []string{"observer", "departure", "legacy-respawn", "cancel"} {
			t.Run(phase+"/"+boundary, func(t *testing.T) {
				trial := wakeningAVChamber(t, phase)
				before := trial.population(t)
				if phase != "wakers" {
					trial.send(t, "strike.actor", map[string]any{"name": phase, "generation": 1, "authorityGeneration": 1, "bodyVitality": 0, "retired": true})
				}
				music := trial.sequence(t, 3)
				switch boundary {
				case "observer":
					trial.resume(t, "partial-"+phase)
					trial.enter(t, "chamber", 80)
				case "departure":
					trial.enter(t, "route-9", 72)
					trial.enter(t, "chamber", 80)
				default:
					state := trial.activity.game.Snapshot().State
					event := map[string]any{"kind": "death", "checkpointWipe": true}
					if boundary == "cancel" {
						event["checkpointTarget"] = map[string]any{"scene": "chamber", "phase": state["phase"], "index": 80, "epoch": state["sceneEpoch"]}
					}
					trial.send(t, "combat.report", event)
					if boundary == "cancel" && !equalRetailPresentationState(trial.sequence(t, 3), music, true) {
						t.Fatal("pending cancellation stopped music")
					}
					trial.send(t, "player.respawned", map[string]any{"checkpointCancelled": boundary == "cancel"})
				}
				after := trial.population(t)
				actors := []string{phase}
				if phase == "wakers" {
					actors = []string{"waker-a", "waker-b", "waker-c", "waker-d"}
				}
				for _, actor := range theWakeningFixedActors {
					for _, id := range actors {
						if actor.ID == id {
							source, _ := destinationPackageScene("the-wakening", 80)
							def, _ := source.sensorNamed(fmt.Sprintf("%08x", wakeningSelection), actor.Name, 2)
							key := StorySensorKey{wakeningSelection, 2, def.Index}
							want := before[key].Generation
							if boundary != "cancel" {
								want++
							}
							if after[key].Generation != want || !after[key].ActorEnabled {
								t.Fatal("lost required proof did not recover exact allocation scope", phase, boundary, key, before[key], after[key])
							}
							parent := StorySensorKey{wakeningSelection, 1, actor.SquadIndex}
							if after[parent].Generation != want {
								t.Fatal("fixed zero-parent missing recovery", parent, after[parent])
							}
						}
					}
				}
				// Repeated same-scene readiness cannot repeat the recovery intent.
				trial.enter(t, "chamber", 80)
				duplicate := trial.population(t)
				for key, got := range after {
					if key.Variant == 2 && duplicate[key].Generation != got.Generation {
						t.Fatal("duplicate restore reallocates", key)
					}
				}
				if trial.activity.game.Snapshot().State["completed"] == true {
					t.Fatal("discarded proof invented earned kill")
				}
			})
		}
	}
}

func TestWakeningAVFreshArrivalFiniteOnceAndMusicLaunchAge(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newWakeningAVTrial(t)
		session := trial.sessions[1]
		join := NewSelectedAccountRequest(session.serviceToken, SAKind06, nil, 0)
		trial.native(t, NewSelectedAccountRequest(session.serviceToken, SASendClientHeartbeat, []byte{0}, 0))
		trial.native(t, movieCurrentRequest(join, 48, EmptyDefinitionHash))
		trial.native(t, startupPlayerSensorRequest(t, join, session.selectedCore.primaryPlayerSensorKey(), 6, 1, true, false))
		if got := trial.sequence(t, 5); got.Marker != SequenceStoppedMarker {
			t.Fatal("Ready-only invented finite arrival", got)
		}
		trial.native(t, startupPlayerSensorRequest(t, join, session.selectedCore.primaryPlayerSensorKey(), 6, 2, true, true))
		landing, intro := trial.sequence(t, 5), trial.sequence(t, 1)
		clock, world := session.selectedCore.publicationGameplayClock()
		if !clock.started || clock.worldID != world || landing.Marker != 0 || intro.Marker != 0 || landing.StartTick < int32(clock.origin) {
			t.Fatal("arrival outran Playing", landing, intro, clock)
		}
		trial.resume(t, "arrival-once")
		trial.enter(t, "route-6", 48)
		if got := trial.sequence(t, 5); got.StartTick != landing.StartTick {
			t.Fatal("arrival replayed on Resume", landing, got)
		}
		trial.enter(t, "temple", 24)
		temple := trial.sequence(t, 7)
		if temple.Marker != 0 {
			t.Fatal("first ordinary Temple admission missing qualified speech", temple)
		}
		trial.send(t, "strike.trigger", map[string]any{"name": "temple-tube", "epoch": -1})
		if got := trial.sequence(t, 2); got.Marker != SequenceStoppedMarker {
			t.Fatal("stale trigger started launch music")
		}
		trial.send(t, "strike.trigger", map[string]any{"name": "temple-tube"})
		first := trial.sequence(t, 2)
		if first.Marker != 0 || !reflect.DeepEqual(first.Arguments, []uint32{1}) {
			t.Fatal("earned tube lacks source launch branch1", first)
		}
		time.Sleep(time.Second)
		trial.send(t, "strike.trigger", map[string]any{"name": "temple-floor"})
		second := trial.sequence(t, 2)
		if second.Marker != 0 || second.StartTick != first.StartTick || !reflect.DeepEqual(second.Arguments, []uint32{2}) {
			t.Fatal("floor changed music activation age", first, second)
		}
		trial.resume(t, "temple-finite-once")
		trial.enter(t, "temple", 24)
		if got := trial.sequence(t, 7); got.StartTick != temple.StartTick {
			t.Fatal("restore replayed finite Temple speech")
		}
		if got := trial.sequence(t, 2); !equalRetailPresentationState(got, second, true) {
			t.Fatal("restore changed earned launch music", second, got)
		}
		for _, index := range []int{6, 8, 15} {
			if got := trial.sequence(t, index); got.Marker != SequenceStoppedMarker {
				t.Fatal("unjoined producer was guessed", index, got)
			}
		}
	})
}

func TestWakeningAVPartialShriekerClearSurvivesObservation(t *testing.T) {
	trial := newWakeningAVTrial(t)
	trial.start(t)
	trial.enter(t, "temple", 24)
	trial.send(t, "strike.trigger", map[string]any{"name": "temple_arrival"})
	trial.enter(t, "grave", 88)
	trial.clear(t, "sq_m7_shrieker1", []int{1})
	trial.resume(t, "partial-shriekers")
	trial.enter(t, "grave", 88)
	trial.clear(t, "sq_m7_shrieker2", []int{1})
	trial.clear(t, "sq_m7_shrieker3", []int{1})
	if trial.activity.game.Snapshot().State["graveCleared"] != true {
		t.Fatal("durable partial required clear lost on observation")
	}
}

func (trial *wakeningAVTrial) legacyState(t *testing.T, mutate func(map[string]any)) {
	t.Helper()
	snapshot := trial.activity.game.Snapshot()
	prior := snapshot.Revision
	mutate(snapshot.State)
	snapshot.Revision++
	body, err := json.Marshal(snapshot)
	if err != nil {
		t.Fatal(err)
	}
	if err = trial.main.server.Store.CommitGameState(t.Context(), trial.activity.id, prior, body, []byte(`{"type":"test.legacy-wakening-journal"}`)); err != nil {
		t.Fatal(err)
	}
	definition, _ := trial.activity.policy.gameDefinition()
	definition.ActivityHash = theWakeningSelection.ActivityHash
	trial.activity.game, err = game.OpenDefinition(t.Context(), trial.activity.id, trial.activity.owner, definition, trial.main.server.Store)
	if err != nil {
		t.Fatal(err)
	}
}

func TestWakeningAVLegacyEarnedTempleMigratesWithoutFiniteSpeech(t *testing.T) {
	trial := newWakeningAVTrial(t)
	trial.start(t)
	trial.enter(t, "temple", 24)
	trial.send(t, "strike.trigger", map[string]any{"name": "temple-bowl"})
	trial.clear(t, "sq_bowl_knight", []int{1})
	trial.legacyState(t, func(state map[string]any) {
		delete(state, "templeStages")
		delete(state, "populationClears")
		delete(state, "travelCues")
		delete(state, "arrivalPresentationPending")
		delete(state, "musicPolicy")
		delete(state, "visitedScenes")
	})
	mark := trial.Mark()
	trial.resume(t, "legacy-temple")
	trial.enter(t, "temple", 24)
	state := trial.activity.game.Snapshot().State
	stages := state["templeStages"].(map[string]any)
	for _, id := range []string{"temple-bowl", "temple-tube", "temple-floor"} {
		if stages[id] != true {
			t.Fatal("legacy allocated Temple lost conservative earned allocation", stages)
		}
	}
	if state["populationClears"].(map[string]any)["sq_bowl_knight"] != true {
		t.Fatal("legacy real clear lost")
	}
	for _, row := range trial.Observations()[mark:] {
		if row.Key.Key == wakeningNarrative && row.Key.Index >= 5 && row.State.Marker == 0 && !row.Refresh {
			t.Fatal("legacy restoration invented finite speech", row)
		}
	}
	trial.send(t, "strike.trigger", map[string]any{"name": "temple_arrival"})
	if trial.activity.game.Snapshot().State["templeReached"] != true {
		t.Fatal("legacy migration trapped earned encounter")
	}
}

func TestWakeningAVNativeSecondaryOnCommittedRetryAndDeparture(t *testing.T) {
	trial := wakeningAVChamber(t, "ogre")
	before := trial.population(t)
	state := trial.activity.game.Snapshot().State
	trial.send(t, "combat.report", map[string]any{"kind": "death", "checkpointWipe": true, "checkpointTarget": map[string]any{"scene": "chamber", "phase": state["phase"], "index": 80, "epoch": state["sceneEpoch"]}})
	trial.send(t, "strike.checkpoint.retry", map[string]any{"epoch": state["sceneEpoch"].(float64) + 1})
	if got := trial.sequence(t, 3); got.Marker != 0 || !reflect.DeepEqual(got.Arguments, []uint32{1}) {
		t.Fatal("committed retry failed owned steady music restoration", got)
	}
	after := trial.population(t)
	key := StorySensorKey{wakeningSelection, 2, 33}
	if after[key].Generation <= before[key].Generation {
		t.Fatal("committed retry did not replace current required actor", before[key], after[key])
	}
	trial.enter(t, "route-9", 72)
	if got := trial.sequence(t, 3); got.Marker != SequenceStoppedMarker {
		t.Fatal("committed departure failed native release", got)
	}
}

func wakeningAVRouteForTest(id string) (wakeningAVRoute, error) {
	for _, route := range theWakeningAVRoutes {
		if route.ID == id {
			return route, nil
		}
	}
	return wakeningAVRoute{}, fmt.Errorf("missing test route %q", id)
}

func TestWakeningAVLateFirstAdmissionOmitsHistoricalFiniteArrival(t *testing.T) {
	trial := &wakeningAVTrial{retailPresentationTrial: newRetailPresentationTrial(t, retailPresentationOptions{Kind: "the-wakening", Selection: theWakeningSelection, Scenes: map[int]int32{1: 24}})}
	trial.send(t, "activity.ready", nil)
	trial.enter(t, "temple", 24)
	for _, index := range []int{1, 5, 6, 7, 8} {
		if got := trial.sequence(t, index); got.Marker != SequenceStoppedMarker {
			t.Fatal("interior first admission invented earlier finite route", index, got)
		}
	}
}

func (trial *wakeningAVTrial) sequenceObservation(t *testing.T, index int) retailPresentationObservation {
	t.Helper()
	mark := trial.Mark()
	trial.Refresh(t, 1)
	for _, row := range trial.Observations()[mark:] {
		if row.Role == 1 && row.Key == (StorySensorKey{wakeningNarrative, 5, index}) {
			return row
		}
	}
	t.Fatal("successful writer omitted sequence clock", index)
	return retailPresentationObservation{}
}
