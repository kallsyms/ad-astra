package bap

import (
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"testing"
	"testing/synctest"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func (trial *silentFangAVTrial) exterior() {
	trial.t.Helper()
	trial.scene("breach", 24)
	trial.trigger("breach")
	trial.scene("highway", 112)
	trial.trigger("highway")
}

func (trial *silentFangAVTrial) music(marker uint8, prior *SequenceSensorState) SequenceSensorState {
	trial.t.Helper()
	mark := trial.serving.Mark()
	trial.serving.Refresh(trial.t, 1)
	for _, row := range trial.serving.Observations()[mark:] {
		if row.Key != (StorySensorKey{silentFangMission, 5, 8}) {
			continue
		}
		if row.State.Marker != marker || len(row.State.Arguments) != 0 ||
			marker == SequenceStoppedMarker && row.State.StartTick != -1 || marker == 0 && row.State.StartTick < 0 {
			trial.t.Fatal("actual writer changed fixed music command/clock", row.State, marker)
		}
		if prior != nil && !equalRetailPresentationState(*prior, row.State, true) {
			trial.t.Fatal("refresh changed retained music age", *prior, row.State)
		}
		return row.State
	}
	trial.t.Fatal("actual refresh omitted exact source music controller")
	return SequenceSensorState{}
}

func (trial *silentFangAVTrial) squad(registry uint32, name string) (StorySensorKey, SquadSensorState) {
	trial.t.Helper()
	session := trial.serving.sessions[1]
	scene, err := destinationPackageScene("the-silent-fang", session.restorationWire().current.Index)
	if err != nil {
		trial.t.Fatal(err)
	}
	sensor, err := scene.sensorNamed(fmt.Sprintf("%08x", registry), name, 1)
	if err != nil {
		trial.t.Fatal(err)
	}
	key := StorySensorKey{registry, 1, sensor.Index}
	state, ok := session.selectedCore.MissionAuthority[key].(SquadSensorState)
	if !ok {
		trial.t.Fatal("missing squad authority", key)
	}
	mark := len(trial.serving.PopulationObservations())
	trial.serving.Refresh(trial.t, 1)
	for _, row := range trial.serving.PopulationObservations()[mark:] {
		if row.Key != key {
			continue
		}
		generation, seed, counts := wolvesGambitSquadWireIdentity(trial.t, row.Record)
		if !reflect.DeepEqual(generation, state.Generation) || !reflect.DeepEqual(seed, state.SpawnSeed) ||
			state.DesiredMemberCounts == nil || !reflect.DeepEqual(counts, *state.DesiredMemberCounts) {
			trial.t.Fatal("actual squad wire differs from authority", key, state)
		}
		return key, state
	}
	trial.t.Fatal("selected writer omitted squad", key)
	return key, state
}

func (trial *silentFangAVTrial) quota(key StorySensorKey, generation, serial uint32, counts []int32) {
	trial.t.Helper()
	session := trial.serving.sessions[1]
	body := queensRansomHydraQuotaRequest(trial.t, key, generation, serial, counts)
	writeMSBUintBits(body, 0, 10, uint64(session.restorationWire().sensorEpoch)<<1)
	trial.input(NewSelectedAccountRequest(session.serviceToken, SAKind06, body, 0))
}

func silentFangAVHasDemand(state SquadSensorState) bool {
	if state.DesiredMemberCounts != nil {
		for _, count := range *state.DesiredMemberCounts {
			if count > 0 {
				return true
			}
		}
	}
	return false
}

func TestSilentFangAVIndependentSourceAndSpatialPrerequisites(t *testing.T) {
	body, err := os.ReadFile("testdata/the-silent-fang-av-source.json")
	if err != nil {
		t.Fatal(err)
	}
	var source struct {
		Optional []struct {
			Key, Name     string
			Index, Family int
			ConfigSHA     string `json:"config_sha256"`
		} `json:"optional_groups"`
		Sequences []struct {
			Key           string
			Prerequisites []struct{ Registry, Packed string }
		}
	}
	if err := json.Unmarshal(body, &source); err != nil {
		t.Fatal(err)
	}
	for _, group := range source.Optional {
		key, err := primarySensorCommand(silentFangBreach, group.Name, 1, SquadSensorState{}).sensorKey("the-silent-fang")
		if err != nil || group.Key != "bf1d6e1a" || group.Family != 1 || key.Index != group.Index || len(group.ConfigSHA) != 64 {
			t.Fatal("optional bridge identity borrowed another scope", group, key, err)
		}
	}
	if len(source.Optional) != 4 {
		t.Fatal("approved bridge groups missing", len(source.Optional))
	}
	prerequisites := map[string]string{}
	for _, sequence := range source.Sequences {
		if len(sequence.Prerequisites) == 1 {
			p := sequence.Prerequisites[0]
			prerequisites[sequence.Key] = p.Registry + ":" + p.Packed
		}
	}
	for key, packed := range map[string]string{"a1506a45:5:1": "3a00002a", "a1506a45:5:2": "3a00001c",
		"a1506a45:5:3": "3a00001e", "a1506a45:5:5": "3700002c", "a1506a45:5:8": "3a000026"} {
		if prerequisites[key] != "a1506a45:"+packed {
			t.Fatal("native volume/bubble prerequisites flattened", key, prerequisites[key])
		}
	}
}

func TestSilentFangAVVoicesAndEarnedMusicUseActualWriter(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newSilentFangAVTrial(t)
		trial.music(SequenceStoppedMarker, nil)
		trial.scene("breach", 24)
		trial.cohort("breach")
		trial.trigger("breach")
		trial.trigger("breach")
		trial.scene("highway", 112)
		trial.music(SequenceStoppedMarker, nil) // Scene admission alone is insufficient.
		trial.trigger("highway")
		started := trial.music(0, nil)
		trial.send("strike.squad", map[string]any{"name": "enc_fa_drop_c._squad[2]", "generation": 1,
			"authorityGeneration": 1, "quota": []int{1}, "consumedByTemplate": []int{1}})
		trial.serving.AssertNone(t, 0, StorySensorKey{silentFangMission, 5, 5})
		trial.cohort("captain")
		trial.cohort("wave-1")
		trial.music(0, &started)
		trial.cohort("wave-2")
		trial.music(0, &started)
		trial.cohort("wave-3")
		trial.music(SequenceStoppedMarker, nil)
		counts := map[int]int{}
		var released, ending uint32
		for _, row := range trial.serving.Observations() {
			if row.Refresh || row.Key.Key != silentFangMission {
				continue
			}
			if row.State.Marker == 0 {
				counts[row.Key.Index]++
				if row.Key.Index == 6 {
					ending = row.Header
				}
			} else if row.Key.Index == 8 {
				released = row.Header
			}
		}
		for _, index := range []int{0, 3, 4, 5, 6} {
			if counts[index] != 1 {
				t.Fatal("missing/repeated earned narrative", index, counts)
			}
		}
		if counts[1] != 0 || counts[2] != 0 || counts[7] != 0 || counts[9] != 0 || counts[8] != 1 || released == 0 || ending <= released {
			t.Fatal("unresolved speech/intro/outro or native release ordering changed", counts, released, ending)
		}
		if trial.serving.activity.game.Snapshot().State["completed"] != true {
			t.Fatal("optional bridge presentation gated completion")
		}
	})
}

func TestSilentFangAVMusicCancellationRetryDepartureAndReplacement(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newSilentFangAVTrial(t)
		trial.exterior()
		started := trial.music(0, nil)
		core := trial.serving.sessions[1].selectedCore
		allocations := map[StorySensorKey]string{}
		for key, state := range core.MissionAuthority {
			if key.Variant == 1 || key.Variant == 2 {
				body, _ := json.Marshal(state)
				allocations[key] = string(body)
			}
		}
		state := trial.serving.activity.game.Snapshot().State
		modern := map[string]any{"kind": "death", "solo": true, "checkpointWipe": true,
			"checkpointTarget": map[string]any{"scene": "highway", "phase": state["phase"], "index": 112, "epoch": state["sceneEpoch"]}}
		mark := trial.serving.Mark()
		trial.send("combat.report", modern)
		trial.send("player.respawned", map[string]any{"checkpointCancelled": true})
		trial.music(0, &started)
		for _, row := range trial.serving.Observations()[mark:] {
			if row.Key == (StorySensorKey{silentFangMission, 5, 8}) && row.State.Marker != 0 {
				t.Fatal("cancel released music", row)
			}
		}
		for key, before := range allocations {
			body, _ := json.Marshal(core.MissionAuthority[key])
			if string(body) != before {
				t.Fatal("cancel changed allocation", key)
			}
		}
		trial.send("combat.report", map[string]any{"kind": "death", "solo": true, "checkpointWipe": true})
		trial.music(SequenceStoppedMarker, nil)
		trial.send("player.respawned", map[string]any{"checkpointCancelled": true, "epoch": -1})
		trial.music(SequenceStoppedMarker, nil)
		trial.send("player.respawned", map[string]any{"checkpointCancelled": true})
		retained := trial.music(0, nil)
		trial.send("strike.observation.restarted", nil)
		trial.scene("highway", 112)
		trial.music(0, &retained)
		definition, ok := trial.serving.activity.policy.gameDefinition()
		if !ok {
			t.Fatal("missing game definition")
		}
		definition.ActivityHash = silentFangSelection.ActivityHash
		reopened, err := game.OpenDefinition(trial.serving.ctx, trial.serving.activity.id, trial.serving.activity.owner, definition, trial.serving.main.server.Store)
		if err != nil {
			t.Fatal(err)
		}
		trial.serving.activity.game = reopened
		old := trial.serving.sessions[1]
		old.closed.Store(true)
		replacement, _ := admitGeneratedMissionForTest(t, trial.serving.main, t.Name()+"/replacement", silentFangSelection, 5678)
		defer replacement.selectedCore.Publication.stop()
		if replacement.selectedCore == old.selectedCore || !replacement.selectedCore.ResumedMission {
			t.Fatal("no retained primary transfer")
		}
		body, err := replacement.selectedCore.buildDestinationSensorSnapshot(112, true, true)
		if err != nil {
			t.Fatal(err)
		}
		records, err := readInitialSensorRecords(body)
		if err != nil {
			t.Fatal(err)
		}
		actual, err := decodeRetailPresentationSequence(records[StorySensorKey{silentFangMission, 5, 8}])
		if err != nil || !equalRetailPresentationState(retained, actual, true) {
			t.Fatal("replacement lost retained age", actual, err)
		}
	})
	synctest.Test(t, func(t *testing.T) {
		trial := newSilentFangAVTrial(t)
		trial.exterior()
		state := trial.serving.activity.game.Snapshot().State
		trial.send("combat.report", map[string]any{"kind": "death", "solo": true, "checkpointWipe": true, "checkpointTarget": map[string]any{"scene": "highway", "phase": state["phase"], "index": 112, "epoch": state["sceneEpoch"]}})
		mark := trial.serving.Mark()
		trial.send("strike.checkpoint.retry", map[string]any{"epoch": state["sceneEpoch"].(float64) + 1})
		trial.music(0, nil)
		var stop, start uint32
		for _, row := range trial.serving.Observations()[mark:] {
			if row.Refresh || row.Key != (StorySensorKey{silentFangMission, 5, 8}) {
				continue
			}
			if row.State.Marker == SequenceStoppedMarker {
				stop = row.Header
			} else if row.State.Marker == 0 {
				start = row.Header
			}
		}
		if stop == 0 || start <= stop {
			t.Fatal("retry lacked separate native stop/start publications", stop, start)
		}
		oldEpoch := trial.serving.activity.game.Snapshot().State["sceneEpoch"]
		trial.scene("route-2", 16)
		trial.music(SequenceStoppedMarker, nil)
		trial.send("strike.squad", map[string]any{"scene": "highway", "epoch": oldEpoch, "name": "captain_squad", "generation": 1, "authorityGeneration": 1, "quota": []int{1}, "consumedByTemplate": []int{1}})
		trial.music(SequenceStoppedMarker, nil)
	})
}

func TestSilentFangAVOptionalAndMandatorySurvivorsResumeColdAndRetry(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newSilentFangAVTrial(t)
		trial.scene("breach", 24)
		key, first := trial.squad(silentFangBreach, "sq_intro_bridge")
		_, survivor := trial.squad(silentFangBreach, "sq_bridge_snipe_a")
		if !silentFangAVHasDemand(first) || first.Generation == nil || first.SpawnSeed == nil {
			t.Fatal("optional bridge never allocated")
		}
		trial.quota(key, *first.Generation+1, 900, []int32{1})
		if trial.serving.activity.game.Snapshot().State["clearedGroups"].(map[string]any)["sq_intro_bridge"] == true {
			t.Fatal("wrong generation cleared optional group")
		}
		trial.quota(key, *first.Generation, 901, []int32{1})
		trial.send("strike.observation.restarted", nil)
		trial.scene("breach", 24)
		_, after := trial.squad(silentFangBreach, "sq_bridge_snipe_a")
		_, retired := trial.squad(silentFangBreach, "sq_intro_bridge")
		if !reflect.DeepEqual(after.Generation, survivor.Generation) || !reflect.DeepEqual(after.SpawnSeed, survivor.SpawnSeed) || silentFangAVHasDemand(retired) {
			t.Fatal("optional Resume refilled survivor/earned clear", survivor, after, retired)
		}
		for range 3 {
			trial.send("strike.scene.ready", map[string]any{"id": "breach"})
		}
		_, repeat := trial.squad(silentFangBreach, "sq_bridge_snipe_a")
		if !reflect.DeepEqual(after, repeat) {
			t.Fatal("duplicate scene grew group")
		}
		trial.trigger("breach")
		trial.scene("highway", 112)
		trial.trigger("highway")
		key, first = trial.squad(silentFangHighway, "captain_squad")
		_, survivor = trial.squad(silentFangHighway, "dreg_squads[0]")
		trial.quota(key, *first.Generation, 1000, []int32{1})
		trial.send("strike.observation.restarted", nil)
		trial.scene("highway", 112)
		_, after = trial.squad(silentFangHighway, "dreg_squads[0]")
		_, retired = trial.squad(silentFangHighway, "captain_squad")
		if !reflect.DeepEqual(after.Generation, survivor.Generation) || !reflect.DeepEqual(after.SpawnSeed, survivor.SpawnSeed) || silentFangAVHasDemand(retired) {
			t.Fatal("mandatory Resume replaced survivor", survivor, after, retired)
		}
		state := trial.serving.activity.game.Snapshot().State
		cold := newRetailPresentationTrial(t, retailPresentationOptions{Kind: "the-silent-fang", Selection: silentFangSelection, Scenes: map[int]int32{1: 112}, CutoffState: state, CutoffEvidence: []string{"Actual native C06 earned captain whole-group clear; no native allocation injected into cold core. Durable individual clearedGroups remain meaningful."}})
		coldTrial := &silentFangAVTrial{t: t, serving: cold}
		coldTrial.send("strike.observation.restarted", nil)
		coldTrial.scene("highway", 112)
		_, allocated := coldTrial.squad(silentFangHighway, "dreg_squads[0]")
		_, retired = coldTrial.squad(silentFangHighway, "captain_squad")
		if allocated.Generation == nil || *allocated.Generation == 0 || allocated.SpawnSeed == nil || !silentFangAVHasDemand(allocated) || silentFangAVHasDemand(retired) {
			t.Fatal("cold restore lost finite survivors/earned clears", allocated, retired)
		}
		trial.send("combat.report", map[string]any{"kind": "death", "solo": true, "checkpointWipe": true})
		trial.send("strike.checkpoint.retry", map[string]any{"epoch": state["sceneEpoch"].(float64) + 1})
		_, fresh := trial.squad(silentFangHighway, "dreg_squads[0]")
		if reflect.DeepEqual(fresh.Generation, after.Generation) || reflect.DeepEqual(fresh.SpawnSeed, after.SpawnSeed) {
			t.Fatal("explicit retry did not allocate a new life", after, fresh)
		}
	})
}

// The retained-age check crosses a nonzero clock interval independently of
// zero-time event batching.
func TestSilentFangAVRefreshAfterElapsedClock(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newSilentFangAVTrial(t)
		trial.exterior()
		started := trial.music(0, nil)
		time.Sleep(5 * time.Second)
		trial.music(0, &started)
	})
}
