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

func TestCaydeStashAVBindingsAndMusicMatchIndependentRawSource(t *testing.T) {
	blob, err := os.ReadFile("testdata/cayde-stash-av-source.json")
	if err != nil {
		t.Fatal(err)
	}
	var source struct {
		MusicRaw string `json:"raw_music_config_hex"`
		Music    struct {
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
	raw, err := hex.DecodeString(source.MusicRaw)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(raw)
	if hex.EncodeToString(sum[:]) != source.Music.SHA || len(source.Music.Parameters) != 1 || len(source.Music.Parameters[0].Choices) != 9 {
		t.Fatal("source F11 config/hash/arity differs")
	}
	volumes := []uint32{0, 32, 39, 34, 35, 36, 37, 38, 38}
	for index, row := range source.Music.Parameters[0].Choices {
		registry := binary.BigEndian.Uint32(raw[row.ChoiceOffset+4:])
		packed := binary.BigEndian.Uint32(raw[row.ChoiceOffset+8:])
		if index == 0 {
			if registry != 0x811c9dc5 || packed != 0xff00ffff {
				t.Fatal("source null choice changed")
			}
		} else if registry != caydeStashDialogue || packed != 58<<24|volumes[index] {
			t.Fatal("valid source predicate discarded", index)
		}
		if binary.BigEndian.Uint32(raw[row.ActionOffset:]) != 0x80cc12e0 {
			t.Fatal("source descriptor continuity changed", index)
		}
	}
	for _, invalid := range [][]uint32{nil, {0, 0}, {512}} {
		if _, err := primaryMusicCommand(caydeStashDialogue, "music", invalid...); err == nil {
			t.Fatal("unsafe or undeclared F11 vector admitted", invalid)
		}
	}
	if _, err := primaryMusicCommand(caydeStashDialogue, "music", 0); err != nil {
		t.Fatal(err)
	}
	scenes, err := caydeStashSpec().resolve()
	if err != nil {
		t.Fatal(err)
	}
	if len(source.Triggers) != 6 {
		t.Fatal("source trigger cohort incomplete")
	}
	for _, row := range source.Triggers {
		raw, err := hex.DecodeString(row.Raw)
		if err != nil {
			t.Fatal(err)
		}
		sum := sha256.Sum256(raw)
		if hex.EncodeToString(sum[:]) != row.SHA || fmt.Sprintf("%08x", binary.BigEndian.Uint32(raw[row.Offset:])) != row.VolumeRegistry || fmt.Sprintf("%08x", binary.BigEndian.Uint32(raw[row.Offset+4:])) != row.VolumePacked {
			t.Fatal("source F29/volume bytes differ", row.Name)
		}
		if binary.BigEndian.Uint32(raw[row.Offset+4:])>>24 != 58 {
			t.Fatal("source predicate is not a volume reference", row.Name)
		}
		index := int32(8)
		if row.Registry == "73410941" {
			index = 168
		}
		found := false
		for key, binding := range scenes[index].bindings {
			if fmt.Sprintf("%08x", key.Key) == row.Registry && key.Variant == 29 && key.Index == row.Index && binding.Name == row.Name {
				found = true
			}
		}
		if !found {
			t.Fatal("source producer not reachable in its owned resident", row.Name)
		}
	}
}

type caydeStashAVServing struct {
	*retailPresentationTrial
	serial int
}

func newCaydeStashAVServing(t *testing.T, state map[string]any, scene int32) *caydeStashAVServing {
	t.Helper()
	options := retailPresentationOptions{Kind: "cayde-stash", Selection: caydeStashSelection, Scenes: map[int]int32{1: scene}}
	if state != nil {
		options.CutoffState = state
		options.CutoffEvidence = []string{"Earned registered Cayde source route/scan/actor controls; no controller authority injected"}
	}
	trial := &caydeStashAVServing{retailPresentationTrial: newRetailPresentationTrial(t, options)}
	trial.activity.selection = caydeStashSelection
	trial.activity.startedAt = trial.origin // Registered launch clock, unrelated to either video's timing.
	if trial.activity.game.Snapshot().ActivityHash != caydeStashSelection.ActivityHash {
		t.Fatal("writer fixture lost the ordinary238 runtime identity")
	}
	return trial
}

func (trial *caydeStashAVServing) send(t *testing.T, kind string, values map[string]any) {
	t.Helper()
	trial.serial++
	state := trial.activity.game.Snapshot().State
	data := map[string]any{"scene": state["scene"], "epoch": state["sceneEpoch"], "observationEpoch": state["observationEpoch"], "sequence": trial.serial}
	for key, value := range values {
		data[key] = value
	}
	trial.Dispatch(t, game.Event{ID: fmt.Sprintf("cayde-av/%d", trial.serial), Type: kind, Data: data})
}

func (trial *caydeStashAVServing) scene(t *testing.T, index int32, name string) {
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

func (trial *caydeStashAVServing) music(t *testing.T, mask uint32) {
	t.Helper()
	mark := trial.MusicMark()
	trial.Refresh(t, 1)
	found := false
	for _, row := range trial.MusicObservations()[mark:] {
		if row.Key == (StorySensorKey{caydeStashDialogue, 11, 31}) {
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
// owned player; this is a generated contract input, not a Cayde retail packet.
func (trial *caydeStashAVServing) trigger(t *testing.T, key StorySensorKey, foreign bool) {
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

func TestCaydeStashAVActualMiddleResidentWriterAndDeparture(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newCaydeStashAVServing(t, nil, 16)
		trial.music(t, 0)
		// Before Ready/Started and the registered startup event, a source
		// trigger cannot earn approach/travel intent. The later joined cutoff
		// is explicit; this does not replay native startup packet timing.
		trial.sessions[1].selectedCore.Story.Ready = false
		trial.sessions[1].selectedCore.Story.Started = false
		before := trial.Mark()
		trial.trigger(t, StorySensorKey{caydeStashMission, 29, 34}, false)
		trial.music(t, 0)
		trial.AssertNone(t, before, StorySensorKey{caydeStashDialogue, 5, 1}, StorySensorKey{caydeStashDialogue, 5, 2})
		trial.sessions[1].selectedCore.Story.Ready = true
		trial.sessions[1].selectedCore.Story.Started = true
		trial.send(t, "activity.ready", nil)
		trial.scene(t, 16, "blast")
		trial.music(t, 3)
		trial.trigger(t, StorySensorKey{caydeStashMission, 29, 34}, true)
		if trial.activity.game.Snapshot().State["phase"] != "approach" {
			t.Fatal("foreign player advanced route")
		}
		trial.trigger(t, StorySensorKey{caydeStashMission, 29, 34}, false)
		trial.music(t, 2)
		trial.scene(t, 168, "lair")
		trial.trigger(t, StorySensorKey{0x73410941, 29, 10}, false)
		core := trial.sessions[1].selectedCore
		key := StorySensorKey{0x73410941, 1, 4}
		state := core.MissionAuthority[key].(SquadSensorState)
		if state.Generation == nil || *state.Generation != 1 || state.DesiredMemberCounts == nil || !slices.Equal(*state.DesiredMemberCounts, []int16{2}) {
			t.Fatal("actual Lair source input omitted ground demand", state)
		}
		trial.trigger(t, StorySensorKey{0x73410941, 29, 10}, false)
		again := core.MissionAuthority[key].(SquadSensorState)
		if *again.Generation != *state.Generation {
			t.Fatal("duplicate input restarted Lair cohort")
		}
		mark := trial.Mark()
		trial.activity.mu.Lock()
		err := trial.activity.activityAdapter().Resume(t.Context(), trial.activity, "cayde-av-middle-resume")
		trial.activity.mu.Unlock()
		if err != nil {
			t.Fatal(err)
		}
		trial.scene(t, 168, "lair")
		again = core.MissionAuthority[key].(SquadSensorState)
		if *again.Generation != 1 {
			t.Fatal("actual middle-resident Resume restarted survivor")
		}
		trial.music(t, 2)
		trial.AssertNone(t, mark, StorySensorKey{caydeStashDialogue, 5, 1}, StorySensorKey{caydeStashDialogue, 5, 2})
		trial.scene(t, 0, "route-0")
		trial.music(t, 0)
		trial.scene(t, 168, "lair")
		trial.music(t, 2)
		trial.scene(t, 8, "spire")
		trial.music(t, 4)
	})
}

func TestCaydeStashAVColdMiddleRecoveryAllocatesOnlyEarnedGroups(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		earned := newEarnedCheckpointTrial(t, caydeStashDefinition(), caydeStashSpec())
		earned.send("strike.scene.ready", map[string]any{"id": "blast"})
		earned.send("strike.trigger", map[string]any{"name": "goto-ship"})
		earned.send("strike.scene.ready", map[string]any{"id": "lair"})
		earned.send("strike.trigger", map[string]any{"name": "lair-psions"})
		earned.clear("optional:psion_left_squad")
		trial := newCaydeStashAVServing(t, earned.runtime.Snapshot().State, 168)
		mark := trial.Mark()
		trial.activity.mu.Lock()
		err := trial.activity.activityAdapter().Resume(t.Context(), trial.activity, "cayde-av-cold-middle")
		trial.activity.mu.Unlock()
		if err != nil {
			t.Fatal(err)
		}
		trial.scene(t, 168, "lair")
		core := trial.sessions[1].selectedCore
		for _, index := range []int{2, 3, 4, 6, 7} {
			state := core.MissionAuthority[StorySensorKey{0x73410941, 1, index}].(SquadSensorState)
			if state.Generation == nil || *state.Generation != 1 {
				t.Fatal("cold earned group not first-allocated", index, state)
			}
		}
		clear := core.MissionAuthority[StorySensorKey{0x73410941, 1, 5}].(SquadSensorState)
		if clear.DesiredMemberCounts == nil || !slices.Equal(*clear.DesiredMemberCounts, []int16{0}) || clear.Generation != nil && *clear.Generation != 0 {
			t.Fatal("durable clear reallocated", clear)
		}
		trial.music(t, 2)
		trial.AssertNone(t, mark, StorySensorKey{caydeStashDialogue, 5, 1}, StorySensorKey{caydeStashDialogue, 5, 2})
	})
}

func TestCaydeStashAVFullRegisteredWriterKeepsEarnedCuesAndMusic(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newCaydeStashAVServing(t, nil, 16)
		mark := trial.Mark()
		trial.send(t, "activity.ready", nil)
		trial.scene(t, 16, "blast")
		trial.trigger(t, StorySensorKey{caydeStashMission, 29, 34}, false)
		trial.scene(t, 168, "lair")
		trial.scene(t, 8, "spire")
		key := func(registry uint32, family int, name string) StorySensorKey {
			return earnedCheckpointSensor(t, "cayde-stash", registry, name, family)
		}
		trial.trigger(t, key(caydeStashMission, 29, "gantry_ball_phase.goto_ball._player_trigger"), false)
		trial.send(t, "strike.squad", map[string]any{"name": "optional:elevator_squad", "authorityGeneration": 1, "generation": 1,
			"quota": []int{1, 1, 1, 1, 1, 1, 1}, "consumedByTemplate": []int{1, 1, 1, 1, 1, 1, 1}})
		revision := trial.activity.game.Snapshot().State["liftRevision"]
		trial.send(t, "cayde.lift.monitor", map[string]any{"name": "b:bottom", "revision": revision, "count": 1})
		trial.music(t, 8)
		trial.send(t, "cayde.lift.monitor", map[string]any{"name": "a:top", "revision": revision, "count": 1})
		if trial.activity.game.Snapshot().State["phase"] != "elevator" {
			t.Fatal("another car's top report completed the selected car")
		}
		trial.send(t, "cayde.lift.monitor", map[string]any{"name": "b:top", "revision": revision, "count": 1})
		trial.trigger(t, key(caydeStashMission, 29, "gantry_ball_phase.goto_bridge._player_trigger"), false)
		scan := trial.activity.game.Snapshot().State["scanRevision"]
		trial.send(t, "strike.ghost-link", map[string]any{"name": "gantry-ghost", "authorityRevision": scan,
			"restartRevision": scan, "scanning": false, "normalizedProgress": 1})
		trial.music(t, 112)
		core := trial.sessions[1].selectedCore
		mid := key(caydeStashBall, 1, "taken_mid_squad01")
		if state, exists := core.MissionAuthority[mid].(SquadSensorState); exists && state.Generation != nil && *state.Generation != 0 {
			t.Fatal("physical scan allocated a later midsection cohort", state)
		}
		for _, index := range []int{67, 68, 69, 72, 70} {
			trial.trigger(t, StorySensorKey{caydeStashBall, 29, index}, false)
		}
		if state := core.MissionAuthority[mid].(SquadSensorState); state.Generation == nil || *state.Generation != 1 {
			t.Fatal("owned midsection source input failed to allocate its cohort", state)
		}
		trial.trigger(t, key(caydeStashMission, 29, "climb_ball_phase.checkpoint_trigger_volume_objective._player_trigger"), false)
		trial.trigger(t, key(caydeStashMission, 29, "climb_ball_phase.goto_boss_trigger_volume_objective._player_trigger"), false)
		trial.music(t, 128)
		trial.send(t, "combat.report", map[string]any{"kind": "death", "checkpointWipe": true})
		trial.music(t, 128)
		trial.send(t, "player.respawned", map[string]any{"checkpointCancelled": true})
		trial.music(t, 128)
		trial.send(t, "combat.report", map[string]any{"kind": "death", "checkpointWipe": true})
		musicMark := trial.MusicMark()
		epoch := trial.activity.game.Snapshot().State["sceneEpoch"].(float64)
		// This is the accepted registered retry contract. Separate checkpoint
		// tests cover its native reset/admission path and stale terminals.
		trial.send(t, "strike.checkpoint.retry", map[string]any{"epoch": epoch + 1})
		var retryMasks []uint32
		for _, row := range trial.MusicObservations()[musicMark:] {
			if !row.Refresh && row.Key == (StorySensorKey{caydeStashDialogue, 11, 31}) && len(row.State.Arguments) == 1 {
				retryMasks = append(retryMasks, row.State.Arguments[0])
			}
		}
		if !slices.Equal(retryMasks, []uint32{0, 128}) {
			t.Fatal("actual selected writer lost ordered release/current-stage retry", retryMasks)
		}
		actor := core.MissionAuthority[key(caydeStashBall, 2, "boss_squad__boss")].(ActorSensorState)
		if actor.Generation == nil || !actor.Enabled {
			t.Fatal("boss was not allocated by the earned entry")
		}
		generation := *actor.Generation
		trial.send(t, "strike.actor", map[string]any{"name": "echo", "generation": generation, "authorityGeneration": generation, "bodyVitality": 8, "retired": false})
		trial.send(t, "strike.actor.killed", map[string]any{"name": "echo", "authorityGeneration": generation, "killed": true, "requiresDeathWitness": true})
		trial.send(t, "strike.actor", map[string]any{"name": "echo", "generation": generation, "authorityGeneration": generation, "bodyVitality": 0, "retired": false})
		trial.music(t, 256)
		// Declare the preceding selected-service preparation, as the shared
		// completion fixtures do. This is not a replay of a retail C03 packet.
		if _, err := trial.main.resourceActivity.selectActivity(caydeStashSelection); err != nil {
			t.Fatal(err)
		}
		primary := trial.sessions[1]
		primary.resourceJoinGeneration = trial.main.resourceActivity.Generation
		trial.main.resourceActivity.admit(primary.resourceJoinGeneration, core.Join.ServiceToken, core.Join.Identity.ConnectionIdentity)
		trial.main.resourceActivity.prepare(primary.resourceJoinGeneration, core.Join.ServiceToken)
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
		trial.send(t, "strike.interaction", map[string]any{"name": "cache"})
		trial.music(t, 0)
		counts := make(map[int]int)
		for _, row := range trial.Observations()[mark:] {
			if row.Key.Key == caydeStashDialogue && row.Key.Variant == 5 && !row.Refresh && row.State.Marker == 0 {
				counts[row.Key.Index]++
			}
		}
		for _, index := range []int{1, 2, 5, 7, 8, 9, 17, 21, 22, 23, 25, 27} {
			if counts[index] != 1 {
				t.Fatal("successful selected writer omitted or repeated an earned cue", index, counts)
			}
		}
		if trial.activity.game.Snapshot().State["phase"] != "mission_complete" {
			t.Fatal("added presentation changed the owned cache completion")
		}
	})
}

func TestCaydeStashAVLegacyCacheDoesNotGainEndingOrHistoricalSpeech(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		earned := caydeStashBossCheckpointTrial(t)
		earned.killFixed(8, "echo")
		state := earned.runtime.Snapshot().State
		delete(state, "musicStage")
		delete(state, "presentationAdmissions")
		delete(state, "populationWaves")
		trial := newCaydeStashAVServing(t, state, 8)
		mark := trial.Mark()
		trial.activity.mu.Lock()
		err := trial.activity.activityAdapter().Resume(t.Context(), trial.activity, "cayde-av-legacy-cache")
		trial.activity.mu.Unlock()
		if err != nil {
			t.Fatal(err)
		}
		trial.scene(t, 8, "spire")
		trial.music(t, 0)
		var keys []StorySensorKey
		for _, index := range []int{1, 2, 5, 7, 9, 17, 21, 22, 27} {
			keys = append(keys, StorySensorKey{caydeStashDialogue, 5, index})
		}
		trial.AssertNone(t, mark, keys...)
	})
}

func TestCaydeStashAVColdBossResumeRetainsAllocatedActorAndParent(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		earned := caydeStashBossCheckpointTrial(t)
		trial := newCaydeStashAVServing(t, earned.runtime.Snapshot().State, 8)
		mark := trial.Mark()
		for attempt := range 2 {
			trial.activity.mu.Lock()
			err := trial.activity.activityAdapter().Resume(t.Context(), trial.activity, fmt.Sprintf("cayde-av-boss-resume/%d", attempt))
			trial.activity.mu.Unlock()
			if err != nil {
				t.Fatal(err)
			}
			trial.scene(t, 8, "spire")
			core := trial.sessions[1].selectedCore
			actor := core.MissionAuthority[StorySensorKey{caydeStashBall, 2, 24}].(ActorSensorState)
			parent := core.MissionAuthority[StorySensorKey{caydeStashBall, 1, 23}].(SquadSensorState)
			if !actor.Enabled || actor.Generation == nil || *actor.Generation != 1 || parent.Generation == nil || *parent.Generation != 1 ||
				parent.DesiredMemberCounts == nil || !slices.Equal(*parent.DesiredMemberCounts, []int16{0}) {
				t.Fatal("cold/retained recovery duplicated or omitted fixed Echo allocation", actor, parent)
			}
			cache := earnedCheckpointSensor(t, "cayde-stash", caydeStashMission, "get_item_ball_phase.pf_placement_button_loot._object", 4)
			if core.MissionAuthority[cache].(ObjectInitialState).Enabled {
				t.Fatal("recovery authorized cache before the current Echo terminal")
			}
			trial.music(t, 128)
		}
		trial.AssertNone(t, mark, StorySensorKey{caydeStashDialogue, 5, 25}, StorySensorKey{caydeStashDialogue, 5, 27})
	})
}
