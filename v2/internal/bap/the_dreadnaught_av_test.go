package bap

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"testing"
	"testing/synctest"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

type dreadnaughtAVServing struct {
	*retailPresentationTrial
	serial int
}

func newDreadnaughtAVServing(t *testing.T, state map[string]any, scene int32) *dreadnaughtAVServing {
	t.Helper()
	options := retailPresentationOptions{Kind: "the-dreadnaught", Selection: theDreadnaughtSelection, Scenes: map[int]int32{1: scene}}
	if state != nil {
		options.CutoffState = state
		options.CutoffEvidence = []string{"Earned registered Dreadnaught source route/scan/actor controls; no controller authority injected"}
	}
	trial := &dreadnaughtAVServing{retailPresentationTrial: newRetailPresentationTrial(t, options)}
	trial.activity.selection = theDreadnaughtSelection
	trial.activity.startedAt = trial.origin // Registered launch clock, unrelated to either video's timing.
	if trial.activity.game.Snapshot().ActivityHash != theDreadnaughtSelection.ActivityHash {
		t.Fatal("writer fixture lost the ordinary272 runtime identity")
	}
	return trial
}

func (trial *dreadnaughtAVServing) send(t *testing.T, kind string, values map[string]any) {
	t.Helper()
	trial.serial++
	state := trial.activity.game.Snapshot().State
	data := map[string]any{"scene": state["scene"], "epoch": state["sceneEpoch"], "observationEpoch": state["observationEpoch"], "sequence": trial.serial}
	for key, value := range values {
		data[key] = value
	}
	trial.Dispatch(t, game.Event{ID: fmt.Sprintf("dread-av/%d", trial.serial), Type: kind, Data: data})
}

func (trial *dreadnaughtAVServing) scene(t *testing.T, index int32, name string) {
	t.Helper()
	trial.serial++
	session := trial.sessions[1]
	core := session.selectedCore
	session.restorationWire().current = &bubbleReference{Index: index, Ordinal: index, Kind: 1}
	core.PhaseScenes.observeCurrent(*session.restorationWire().current)
	if _, err := core.buildDestinationSensorSnapshot(index, true, true); err != nil {
		t.Fatal(err)
	}
	ready := startupPlayerSensorRequest(t, NewSelectedAccountRequest(session.serviceToken, SAKind06, nil, 0), core.primaryPlayerSensorKey(), index>>3, uint32(10001+trial.serial), true, true)
	if _, err := session.destinationCoreSensorFeedback(ready); err != nil {
		t.Fatal(err)
	}
	trial.activity.mu.Lock()
	err := trial.activity.input(trial.ctx, session, ready)
	trial.activity.mu.Unlock()
	if err != nil || trial.activity.game.Snapshot().State["scene"] != name {
		t.Fatal("actual Current/Started admission", name, err, trial.activity.game.Snapshot().State)
	}
}

func (trial *dreadnaughtAVServing) music(t *testing.T, mask uint32) {
	t.Helper()
	mark := trial.MusicMark()
	trial.Refresh(t, 1)
	found := false
	for _, row := range trial.MusicObservations()[mark:] {
		if row.Key == (StorySensorKey{theDreadnaughtDialogue, 11, 30}) {
			found = true
			if !row.Refresh || !slices.Equal(row.State.Arguments, []uint32{mask}) {
				t.Fatal("selected writer changed complete F11 vector", row, mask)
			}
		}
	}
	if !found {
		t.Fatal("selected writer omitted F11", mask)
	}
}

// Captured generic C12 framing with an explicitly substituted source key and
// owned player; this is a generated contract input, not a Dreadnaught retail packet.
func (trial *dreadnaughtAVServing) trigger(t *testing.T, key StorySensorKey, foreign bool) {
	t.Helper()
	_, body, _ := loadAuthoredTriggerReportFixture(t)
	incident, err := DecodeStoryIncident(body)
	if err != nil {
		t.Fatal(err)
	}
	trigger, err := DecodeTriggerIncident(incident)
	if err != nil {
		t.Fatal(err)
	}
	trial.serial++
	character := trial.sessions[1].selectedCore.Join.Identity.CharacterKey
	trigger.Header.Serial = uint32(1000 + trial.serial)
	trigger.Header.Subject = IncidentSubject{Kind: 1, Key: character}
	trigger.Player.CharacterKey = character
	if foreign {
		trigger.Player.CharacterKey++
	}
	trigger.Sensor = SensorReference{Registry: key.Key, Family: int8(key.Variant), Index: int16(key.Index)}
	var writer SchemaBitWriter
	for _, write := range []func(*SchemaBitWriter) error{trigger.Header.write, trigger.Player.write, trigger.Sensor.write} {
		if err := write(&writer); err != nil {
			t.Fatal(err)
		}
	}
	writer.WriteUint(uint64(trigger.Unknown48), 32)
	incident.Payload = writer.Bytes()
	body, err = incident.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	trial.activity.mu.Lock()
	err = trial.activity.input(trial.ctx, trial.sessions[1], NewSelectedAccountRequest(trial.sessions[1].serviceToken, SAIncident, body, 0))
	trial.activity.mu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
}

func TestTheDreadnaughtAVActualWriterFreshArrivalInputsAndRecovery(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newDreadnaughtAVServing(t, nil, 128)
		trial.music(t, 0)
		trial.send(t, "activity.ready", nil)
		trial.scene(t, 128, "landing")
		trial.music(t, 1)
		mark := trial.Mark()
		near := StorySensorKey{theDreadnaughtMission, 29, 61}
		trial.trigger(t, near, true)
		trial.music(t, 1)
		trial.trigger(t, near, false)
		trial.music(t, 2)
		trial.trigger(t, StorySensorKey{theDreadnaughtLanding, 29, 24}, false)
		trial.trigger(t, StorySensorKey{theDreadnaughtMission, 29, 65}, false)
		core := trial.sessions[1].selectedCore
		cave := StorySensorKey{theDreadnaughtLanding, 1, 3}
		first := core.MissionAuthority[cave].(SquadSensorState)
		if first.Generation == nil || *first.Generation != 1 || first.DesiredMemberCounts == nil || !slices.Equal(*first.DesiredMemberCounts, []int16{3}) {
			t.Fatal("actual cave F29 omitted finite cohort", first)
		}
		trial.trigger(t, StorySensorKey{theDreadnaughtMission, 29, 65}, false)
		trial.activity.mu.Lock()
		err := trial.activity.activityAdapter().Resume(t.Context(), trial.activity, "dread-av-retained")
		trial.activity.mu.Unlock()
		if err != nil {
			t.Fatal(err)
		}
		trial.scene(t, 128, "landing")
		again := core.MissionAuthority[cave].(SquadSensorState)
		if again.Generation == nil || *again.Generation != *first.Generation {
			t.Fatal("retained observer recovery respawned survivors", first, again)
		}
		trial.music(t, 2)
		trial.scene(t, 0, "route-0")
		trial.music(t, 0)
		trial.scene(t, 128, "landing")
		trial.music(t, 2)
		trial.assertCueCount(t, mark, StorySensorKey{theDreadnaughtDialogue, 5, 2}, 1)
		trial.assertCueCount(t, mark, StorySensorKey{theDreadnaughtDialogue, 5, 3}, 1)
		trial.AssertNone(t, mark, StorySensorKey{theDreadnaughtDialogue, 5, 0})
	})
}

func TestTheDreadnaughtAVColdEarnedPopulationRecoveryDoesNotInventNewWaves(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		earned := newEarnedCheckpointTrial(t, theDreadnaughtDefinition(), theDreadnaughtSpec())
		earned.send("strike.scene.ready", map[string]any{"id": "landing"})
		earned.send("strike.trigger", map[string]any{"name": "cave1"})
		state := earned.runtime.Snapshot().State
		state["optionalClears"] = map[string]any{"optional:cave2_h1_squad": true}
		trial := newDreadnaughtAVServing(t, state, 128)
		mark := trial.Mark()
		for attempt := range 2 {
			trial.activity.mu.Lock()
			err := trial.activity.activityAdapter().Resume(t.Context(), trial.activity, fmt.Sprintf("dread-av-cold/%d", attempt))
			trial.activity.mu.Unlock()
			if err != nil {
				t.Fatal(err)
			}
			trial.scene(t, 128, "landing")
			core := trial.sessions[1].selectedCore
			for _, index := range []int{3, 5} {
				squad := core.MissionAuthority[StorySensorKey{theDreadnaughtLanding, 1, index}].(SquadSensorState)
				if squad.Generation == nil || *squad.Generation != 1 {
					t.Fatal("cold/retained recovery omitted first allocation or respawned survivor", index, squad)
				}
			}
			cleared, _ := core.MissionAuthority[StorySensorKey{theDreadnaughtLanding, 1, 4}].(SquadSensorState)
			if cleared.Generation != nil && *cleared.Generation != 0 {
				t.Fatal("durable clear reallocated", cleared)
			}
		}
		trial.AssertNone(t, mark, StorySensorKey{theDreadnaughtDialogue, 5, 0}, StorySensorKey{theDreadnaughtDialogue, 5, 2}, StorySensorKey{theDreadnaughtDialogue, 5, 3})
	})
}

func (trial *dreadnaughtAVServing) assertCueCount(t *testing.T, mark int, key StorySensorKey, want int) {
	t.Helper()
	starts := make(map[[2]int32]bool)
	for _, row := range trial.Observations()[mark:] {
		if row.Key == key && !row.Refresh && row.State.Marker != SequenceStoppedMarker {
			starts[[2]int32{row.State.StartTick, int32(row.State.Marker)}] = true
		}
	}
	if len(starts) != want {
		t.Fatal("selected writer activation count", key, starts, want)
	}
}

func TestTheDreadnaughtAVSourceMusicAndTriggerReferences(t *testing.T) {
	blob, err := os.ReadFile("testdata/the-dreadnaught-av-source.json")
	if err != nil {
		t.Fatal(err)
	}
	var source struct {
		Raw   string `json:"raw_music_config_hex"`
		Music struct {
			SHA        string `json:"config_sha256"`
			Parameters []struct {
				Choices []struct {
					ChoiceOffset int `json:"choice_offset"`
					ActionOffset int `json:"action_offset"`
				} `json:"choices"`
			} `json:"parameters"`
		} `json:"music"`
		Triggers []struct {
			Registry       string `json:"registry"`
			Index          int    `json:"index"`
			Name           string `json:"name"`
			SHA            string `json:"sha256"`
			Raw            string `json:"raw_hex"`
			Offset         int    `json:"volume_reference_offset"`
			VolumeRegistry string `json:"volume_registry"`
			VolumePacked   string `json:"volume_packed"`
		} `json:"triggers"`
	}
	if err := json.Unmarshal(blob, &source); err != nil {
		t.Fatal(err)
	}
	raw, err := hex.DecodeString(source.Raw)
	if err != nil {
		t.Fatal(err)
	}
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != source.Music.SHA || len(source.Music.Parameters) != 1 || len(source.Music.Parameters[0].Choices) != 10 {
		t.Fatal("independent source music arity/hash changed")
	}
	if binary.BigEndian.Uint32(raw[464:]) != 1007 || binary.BigEndian.Uint32(raw[468:]) != 0xd72f1b3f || binary.BigEndian.Uint32(raw[472:]) != 0x6277173e {
		t.Fatal("State-classification mask was confused with declared choices")
	}
	for index, choice := range source.Music.Parameters[0].Choices {
		registry, packed := binary.BigEndian.Uint32(raw[choice.ChoiceOffset+4:]), binary.BigEndian.Uint32(raw[choice.ChoiceOffset+8:])
		if index == 5 || index == 6 {
			volume := uint32(32)
			if index == 6 {
				volume = 31
			}
			if registry != theDreadnaughtDialogue || packed != 58<<24|volume {
				t.Fatal("source travel/reveal predicates discarded", index)
			}
		} else if registry != 0x811c9dc5 || packed != 0xff00ffff {
			t.Fatal("source null predicate changed", index)
		}
		if binary.BigEndian.Uint32(raw[choice.ActionOffset:]) != 0x8127115f {
			t.Fatal("same-descriptor continuity changed")
		}
	}
	for _, arguments := range [][]uint32{nil, {0, 0}, {1024}} {
		if _, err := primaryMusicCommand(theDreadnaughtDialogue, "music", arguments...); err == nil {
			t.Fatal("unsafe music vector accepted", arguments)
		}
	}
	if _, err := primaryMusicCommand(theDreadnaughtDialogue, "music", 112); err != nil {
		t.Fatal("eligible inactive-State row incorrectly disabled", err)
	}
	scenes, err := theDreadnaughtSpec().resolve()
	if err != nil {
		t.Fatal(err)
	}
	if len(source.Triggers) != 11 {
		t.Fatal("independent trigger source set incomplete")
	}
	for _, row := range source.Triggers {
		raw, err := hex.DecodeString(row.Raw)
		if err != nil {
			t.Fatal(err)
		}
		if fmt.Sprintf("%x", sha256.Sum256(raw)) != row.SHA || fmt.Sprintf("%08x", binary.BigEndian.Uint32(raw[row.Offset:])) != row.VolumeRegistry || fmt.Sprintf("%08x", binary.BigEndian.Uint32(raw[row.Offset+4:])) != row.VolumePacked || binary.BigEndian.Uint32(raw[row.Offset+4:])>>24 != 58 {
			t.Fatal("source F29-to-volume bytes differ", row.Name)
		}
		found := false
		for _, scene := range scenes {
			for key, binding := range scene.bindings {
				if fmt.Sprintf("%08x", key.Key) == row.Registry && key.Variant == 29 && key.Index == row.Index && binding.Name == row.Name {
					found = true
				}
			}
		}
		if !found {
			t.Fatal("source-owned producer lacks registered binding", row.Name)
		}
	}
}
func (trial *dreadnaughtAVServing) input(t *testing.T, request SelectedAccountRequest) {
	t.Helper()
	session := trial.sessions[1]
	request.ServiceToken = session.serviceToken
	if request.Kind == SAKind06 {
		if _, err := session.destinationCoreSensorFeedback(request); err != nil {
			t.Fatal(err)
		}
	}
	if request.Kind == SAClientAuthoritativeDataUpdate {
		if handled, err := session.handleSelectedAccountCore(trial.ctx, request); !handled || err != nil {
			t.Fatal("owned load feedback", err)
		}
		if err := session.flushSelectedAccountPublication(trial.ctx, session.selectedCore); err != nil {
			t.Fatal(err)
		}
	}
	trial.activity.mu.Lock()
	err := trial.activity.observeMissionCinematic(trial.ctx, session, request)
	if err == nil {
		err = trial.activity.advanceMissionCinematic(trial.ctx, session)
	}
	if err == nil && (trial.activity.cinematic == nil || trial.activity.cinematic.completed) {
		err = trial.activity.input(trial.ctx, session, request)
	}
	if err == nil {
		err = trial.activity.drain(trial.ctx)
	}
	trial.activity.mu.Unlock()
	if err != nil && err != errStoryStreamPending {
		t.Fatal("registered native input", err)
	}
}

func TestTheDreadnaughtAVFullRegisteredWriterPreservesPhysicalGates(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newDreadnaughtAVServing(t, nil, 128)
		mark := trial.Mark()
		trial.send(t, "activity.ready", nil)
		trial.scene(t, 128, "landing")
		for _, key := range []StorySensorKey{{theDreadnaughtMission, 29, 61}, {theDreadnaughtLanding, 29, 24}, {theDreadnaughtMission, 29, 65}} {
			trial.trigger(t, key, false)
		}
		trial.scene(t, 72, "cores")
		trial.trigger(t, StorySensorKey{theDreadnaughtMission, 29, 68}, false)
		trial.trigger(t, StorySensorKey{theDreadnaughtCores, 29, 89}, false)
		core := trial.sessions[1].selectedCore
		taken := StorySensorKey{theDreadnaughtCores, 1, 6}
		if squad, ok := core.MissionAuthority[taken].(SquadSensorState); ok && squad.Generation != nil && *squad.Generation != 0 {
			t.Fatal("actual Hall admission allocated post-core Taken")
		}
		for index, name := range theDreadnaughtCoreNames {
			trial.trigger(t, StorySensorKey{theDreadnaughtMission, 29, 74 + index}, false)
			key := StorySensorKey{theDreadnaughtMission, 4, 10 + index}
			generation := core.MissionAuthority[key].(ObjectInitialState).Generation
			if generation <= 0 {
				t.Fatal("current core never allocated")
			}
			live := carryRecoverySenseBatch(StorySenseRecord{Sensor: key, State: generation, Enabled: true, Sequence: uint32(100 + index*3)})
			trial.input(t, NewSelectedAccountRequest([8]byte{}, SAKind06, live, 0))
			// Resolve the authored scan rather than assuming its adjacent index.
			scan := earnedCheckpointSensor(t, "the-dreadnaught", theDreadnaughtMission, "phase_touchdown_disable_core."+name+"_node_ghost_link", 63)
			revision := core.MissionAuthority[scan].(GhostLinkState).RestartRevision
			trial.input(t, NewSelectedAccountRequest([8]byte{}, SAKind06, saberShoreSenseBody(scan, uint32(100+index*3), revision, 1.05), 0))
			dead := carryRecoverySenseBatch(StorySenseRecord{Sensor: key, State: generation, Enabled: false, Sequence: uint32(101 + index*3), Values: []StoryValue{{Schema: 0x80800478, BoundEntity: &ObjectBoundEntitySenseState{}}}})
			trial.input(t, NewSelectedAccountRequest([8]byte{}, SAKind06, dead, 0))
			trial.music(t, []uint32{4, 8, 112}[index])
		}
		if trial.activity.game.Snapshot().State["phase"] != "beacon" {
			t.Fatal("actual scanned current core getters did not earn beacon", trial.activity.game.Snapshot().State)
		}
		trial.trigger(t, StorySensorKey{theDreadnaughtMission, 29, 70}, false)
		trial.scene(t, 8, "hull")
		trial.trigger(t, StorySensorKey{theDreadnaughtMission, 29, 84}, false)
		trial.trigger(t, StorySensorKey{theDreadnaughtMission, 29, 81}, false)
		trial.send(t, "strike.interaction", map[string]any{"name": "beacon"})
		trial.music(t, 128)
		// Fixed Goliath terminal contract: native getter decoding and exact
		// source member matching are separate from a new retail terminal capture.
		actorKey := StorySensorKey{theDreadnaughtHull, 2, 8}
		actor := core.MissionAuthority[actorKey].(ActorSensorState)
		if actor.Generation == nil || !actor.Enabled {
			t.Fatal("earned beacon omitted fixed Goliath")
		}
		generation := *actor.Generation
		trial.input(t, NewSelectedAccountRequest([8]byte{}, SAKind06, aKellRisingActorSense(t, actorKey, generation, 900, 8, false), 0))
		trial.music(t, 256)
		trial.send(t, "combat.report", map[string]any{"kind": "death", "checkpointWipe": true})
		trial.music(t, 256)
		trial.send(t, "player.respawned", map[string]any{"checkpointCancelled": true})
		trial.music(t, 256)
		trial.prepareCompletion(t)
		trial.send(t, "strike.actor.killed", map[string]any{"name": "goliath", "authorityGeneration": generation, "killed": true, "requiresDeathWitness": true})
		trial.input(t, NewSelectedAccountRequest([8]byte{}, SAKind06, aKellRisingActorSense(t, actorKey, generation, 901, 0, false), 0))
		if trial.activity.game.Snapshot().State["phase"] != "outro" || trial.activity.cinematic == nil {
			t.Fatal("current Goliath did not request owned dustoff")
		}
		movie := trial.activity.cinematic
		join := NewSelectedAccountRequest(trial.sessions[1].serviceToken, SAIncident, nil, 0)
		trial.input(t, movieCurrentRequest(join, movie.definition.Scene.Index, movie.definition.Scene.Hash))
		trial.input(t, startupLoadRequest(join, 3, movie.definition.Scene))
		trial.input(t, startupLoadRequest(join, 0, movie.definition.Scene))
		trial.input(t, startupPlayerSensorRequest(t, join, core.primaryPlayerSensorKey(), 1, 20001, true, true))
		trial.input(t, NewSelectedAccountRequest(join.ServiceToken, SAActivityClientKeepaliveRequest, nil, 0))
		trial.music(t, 512)
		trial.input(t, cinematicRequest(t, join, IncidentCinematicRetired, 3001, movie.owner+1, movie.key))
		if trial.activity.game.Snapshot().State["phase"] != "outro" {
			t.Fatal("foreign dustoff retirement completed mission")
		}
		trial.input(t, cinematicRequest(t, join, IncidentCinematicStarted, 3002, movie.owner, movie.key))
		trial.input(t, cinematicRequest(t, join, IncidentCinematicRetired, 3003, movie.owner, movie.key))
		trial.music(t, 0)
		trial.input(t, cinematicRequest(t, join, IncidentCinematicRetired, 3004, movie.owner, movie.key))
		endingKey := StorySensorKey{theDreadnaughtDialogue, 5, 28}
		ending := core.MissionAuthority[endingKey].(SequenceSensorState)
		if ending.Marker != 0 || ending.StartTick < 0 {
			t.Fatal("retirement lost ending VO", ending)
		}
		trial.send(t, "mission.countdown.elapsed", nil)
		trial.Refresh(t, 1)
		retained := core.MissionAuthority[endingKey].(SequenceSensorState)
		if retained.StartTick != ending.StartTick || retained.Marker != 0 {
			t.Fatal("Results stopped/restarted ending VO", ending, retained)
		}
		trial.assertCueCount(t, mark, StorySensorKey{theDreadnaughtCores, 5, 61}, 3)
		trial.assertCueCount(t, mark, StorySensorKey{theDreadnaughtHull, 5, 40}, 1)
		if trial.activity.game.Snapshot().State["phase"] != "postgame" {
			t.Fatal("actual owned dustoff retirement failed completion drain", trial.activity.game.Snapshot().State)
		}
		for _, index := range []int{0, 1, 2, 3, 8, 12, 13, 17, 18, 19, 22, 27, 28} {
			trial.assertCueCount(t, mark, StorySensorKey{theDreadnaughtDialogue, 5, index}, 1)
		}
	})
}

func (trial *dreadnaughtAVServing) prepareCompletion(t *testing.T) {
	t.Helper()
	if _, err := trial.main.resourceActivity.selectActivity(theDreadnaughtSelection); err != nil {
		t.Fatal(err)
	}
	primary := trial.sessions[1]
	primary.resourceJoinGeneration = trial.main.resourceActivity.Generation
	trial.main.resourceActivity.admit(primary.resourceJoinGeneration, trial.sessions[1].selectedCore.Join.ServiceToken, trial.sessions[1].selectedCore.Join.Identity.ConnectionIdentity)
	trial.main.resourceActivity.prepare(primary.resourceJoinGeneration, trial.sessions[1].selectedCore.Join.ServiceToken)
	account, character, err := trial.main.accountProjectionState(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	publishInitialMissionLevelForTest(t, trial.main, account, character)
	trial.main.outbound = make(chan outboundBatch, 8)
	trial.main.crypto, trial.main.cryptoReady = newSessionCryptoFromPlaintext(sessionPlaintext()), true
	writerContext, cancelWriter := context.WithCancel(trial.ctx)
	writerDone := make(chan struct{})
	go func() {
		defer close(writerDone)
		for {
			select {
			case <-writerContext.Done():
				return
			case batch := <-trial.main.outbound:
				err := trial.main.writeMessages(batch.messages)
				if batch.done != nil {
					batch.done <- err
				}
			}
		}
	}()
	t.Cleanup(func() { cancelWriter(); <-writerDone })

}
func TestTheDreadnaughtAVColdTankAndCommittedRetryPreserveOwnership(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		earned := newEarnedCheckpointTrial(t, theDreadnaughtDefinition(), theDreadnaughtSpec())
		earned.send("strike.scene.ready", map[string]any{"id": "cores"})
		for _, name := range theDreadnaughtCoreNames {
			earned.send("strike.object", map[string]any{"name": name, "generation": 3, "authorityGeneration": 3, "hasLiveEntity": true})
			revision := earned.runtime.Snapshot().State["scanRevision"]
			earned.send("strike.ghost-link", map[string]any{"name": "scan:" + name, "authorityRevision": revision, "restartRevision": revision, "scanning": false, "normalizedProgress": 1})
			earned.send("strike.object", map[string]any{"name": name, "generation": 3, "authorityGeneration": 3, "boundDead": true})
		}
		earned.send("strike.scene.ready", map[string]any{"id": "hull"})
		earned.send("strike.interaction", map[string]any{"name": "beacon"})
		earned.send("strike.actor", map[string]any{"name": "goliath", "authorityGeneration": 4, "generation": 4, "bodyVitality": 8, "retired": false})
		trial := newDreadnaughtAVServing(t, earned.runtime.Snapshot().State, 8)
		mark := trial.Mark()
		for attempt := range 2 {
			trial.activity.mu.Lock()
			err := trial.activity.activityAdapter().Resume(t.Context(), trial.activity, fmt.Sprintf("dread-cold-tank/%d", attempt))
			trial.activity.mu.Unlock()
			if err != nil {
				t.Fatal(err)
			}
			trial.scene(t, 8, "hull")
			trial.music(t, 256)
			core := trial.sessions[1].selectedCore
			actor := core.MissionAuthority[StorySensorKey{theDreadnaughtHull, 2, 8}].(ActorSensorState)
			parent := core.MissionAuthority[StorySensorKey{theDreadnaughtHull, 1, 7}].(SquadSensorState)
			if actor.Generation == nil || *actor.Generation != 1 || !actor.Enabled || parent.Generation == nil || *parent.Generation != 1 || parent.DesiredMemberCounts == nil || !slices.Equal(*parent.DesiredMemberCounts, []int16{0}) {
				t.Fatal("cold/retained tank duplicated or omitted fixed actor/zero-demand parent", actor, parent)
			}
		}
		trial.AssertNone(t, mark, StorySensorKey{theDreadnaughtDialogue, 5, 22}, StorySensorKey{theDreadnaughtDialogue, 5, 27}, StorySensorKey{theDreadnaughtDialogue, 5, 28})
		trial.send(t, "combat.report", map[string]any{"kind": "death", "checkpointWipe": true})
		trial.music(t, 256)
		musicMark := trial.MusicMark()
		epoch := trial.activity.game.Snapshot().State["sceneEpoch"].(float64)
		trial.send(t, "strike.checkpoint.retry", map[string]any{"epoch": epoch + 1})
		var masks []uint32
		for _, row := range trial.MusicObservations()[musicMark:] {
			if !row.Refresh && row.Key == (StorySensorKey{theDreadnaughtDialogue, 11, 30}) {
				masks = append(masks, row.State.Arguments...)
			}
		}
		if !slices.Equal(masks, []uint32{0, 256}) {
			t.Fatal("committed retry lost ordered explicit release/earned restore", masks)
		}
	})
}

func TestTheDreadnaughtAVEnvironmentalControllersMatchRawSource(t *testing.T) {
	blob, err := os.ReadFile("testdata/the-dreadnaught-av-source.json")
	if err != nil {
		t.Fatal(err)
	}
	var source struct {
		Sounds []struct {
			Registry string `json:"registry"`
			Index    int    `json:"index"`
			Name     string `json:"name"`
			SHA      string `json:"sha256"`
			Raw      string `json:"raw_hex"`
			Offset   int    `json:"sequence_field_offset"`
			Sequence string `json:"sequence_resource"`
		} `json:"environmental_sounds"`
	}
	if err := json.Unmarshal(blob, &source); err != nil {
		t.Fatal(err)
	}
	if len(source.Sounds) != 2 {
		t.Fatal("source environmental cohort changed")
	}
	for _, row := range source.Sounds {
		raw, err := hex.DecodeString(row.Raw)
		if err != nil {
			t.Fatal(err)
		}
		if fmt.Sprintf("%x", sha256.Sum256(raw)) != row.SHA || fmt.Sprintf("%08x", binary.BigEndian.Uint32(raw[row.Offset:])) != row.Sequence {
			t.Fatal("raw environmental controller/root identity differs", row.Name)
		}
		commands, handled, err := theDreadnaughtSoundEffect(map[int]string{61: "sound/core-destroyed", 40: "sound/beacon-alarm"}[row.Index], map[string]any{"scene": map[int]string{61: "cores", 40: "hull"}[row.Index], "phase": "tank", "beaconPlaced": true, "coreDead": map[string]any{"breech": true, "passage": true, "wall": true}})
		if err != nil || !handled || len(commands) != 1 {
			t.Fatal("qualified environmental source rejected", err)
		}
		key, err := commands[0].sensorKey("the-dreadnaught")
		if err != nil || fmt.Sprintf("%08x", key.Key) != row.Registry || key.Variant != 5 || key.Index != row.Index || commands[0].Name != row.Name {
			t.Fatal("environmental command substituted source controller", commands, err)
		}
	}
}
func TestTheDreadnaughtAVNewTriggersRequireCurrentPublishedAdmission(t *testing.T) {
	for _, name := range []string{"unpublished", "unstarted", "foreign-selection", "old-player-load", "pending-load"} {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				trial := newDreadnaughtAVServing(t, nil, 128)
				trial.send(t, "activity.ready", nil)
				trial.scene(t, 128, "landing")
				core := trial.sessions[1].selectedCore
				published, started, selection, load := core.Published, core.Story.Started, core.Selection, core.Load
				playerKey := core.primaryPlayerSensorKey()
				player := core.Senses[playerKey]
				switch name {
				case "unpublished":
					core.Published = false
				case "unstarted":
					core.Story.Started = false
				case "foreign-selection":
					core.Selection.ActivityHash ^= 1
				case "old-player-load":
					old := player
					old.LoadEpoch ^= 1
					core.Senses[playerKey] = old
				case "pending-load":
					core.Load.GoalPhase = 2
				}
				mark := trial.Mark()
				trial.trigger(t, StorySensorKey{theDreadnaughtMission, 29, 61}, false)
				if trial.activity.game.Snapshot().State["musicStage"] != "arrival" {
					t.Fatal("unadmitted native source input changed music", name)
				}
				trial.AssertNone(t, mark, StorySensorKey{theDreadnaughtDialogue, 5, 2})
				core.Published, core.Story.Started, core.Selection, core.Load = published, started, selection, load
				core.Senses[playerKey] = player
				trial.trigger(t, StorySensorKey{theDreadnaughtMission, 29, 61}, false)
				trial.music(t, 2)
			})
		})
	}
}

func TestTheDreadnaughtAVPreparedTriggerCannotBorrowFailedWrite(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newDreadnaughtAVServing(t, nil, 128)
		trial.send(t, "activity.ready", nil)
		trial.scene(t, 128, "landing")
		activity, session := trial.activity, trial.sessions[1]
		commands := func(enabled bool) []storySensorCommand {
			return []storySensorCommand{{Role: 1, Registry: theDreadnaughtMission, Family: 29, Name: "phase_touchdown_infiltrate_shroud.near_platform_trigger", State: TriggerInitialState{Enabled: enabled}}}
		}
		if err := activity.projectStoryCommands(trial.ctx, "dread-near-disabled", commands(false)); err != nil {
			t.Fatal(err)
		}
		trial.connections[1].fail.Store(true)
		if err := activity.projectStoryCommands(trial.ctx, "dread-near-unwritten", commands(true)); err == nil {
			t.Fatal("negative control did not fail selected write")
		}
		scenes, err := theDreadnaughtSpec().resolve()
		if err != nil {
			t.Fatal(err)
		}
		request := gateLordOptionalTriggerRequest(t, session, StorySensorKey{theDreadnaughtMission, 29, 61}, 700)
		activity.mu.Lock()
		inputErr := activity.authoredStrikeInput(trial.ctx, session, request, scenes)
		activity.cancelMissionDeadline()
		activity.mu.Unlock()
		if inputErr != nil || activity.game.Snapshot().State["musicStage"] != "arrival" {
			t.Fatal("prepared enable acquired uncommitted authority", inputErr)
		}
		trial.connections[1].fail.Store(false)
		if err := activity.projectStoryCommands(trial.ctx, "dread-near-unwritten", commands(true)); err != nil {
			t.Fatal(err)
		}
		if err := activity.drain(trial.ctx); err != nil {
			t.Fatal(err)
		}
		activity.cancelMissionDeadline()
		trial.trigger(t, StorySensorKey{theDreadnaughtMission, 29, 61}, false)
		trial.music(t, 2)
	})
}
