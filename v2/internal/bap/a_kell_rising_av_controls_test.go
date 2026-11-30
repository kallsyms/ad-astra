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

func (trial *aKellAVTrial) reachDeck() {
	trial.t.Helper()
	trial.trigger("pool")
	trial.actor(aKellRisingWalkerKey, 14, false, 100)
	trial.input(aKellRisingRecordedWalkerRequest(trial.t, trial.serving.sessions[1]))
	trial.actor(aKellRisingWalkerKey, 0, true, 101)
	if trial.serving.activity.game.Snapshot().State["walkerDestroyed"] != true {
		trial.t.Fatal("qualified original native-class report and retirement did not earn Deck")
	}
}

func (trial *aKellAVTrial) reachDen() {
	trial.t.Helper()
	trial.reachDeck()
	trial.cohort("deck")
	trial.scene("dock", 48)
	trial.trigger("skolas-approach")
	trial.actor(StorySensorKey{aKellRisingDock, 2, 11}, 14, false, 200)
	trial.actor(StorySensorKey{aKellRisingDock, 2, 11}, 0, true, 201)
	trial.cohort("pursuit")
	trial.trigger("summit")
	trial.cohort("summit-clear")
	trial.scene("den", 184)
}

func (trial *aKellAVTrial) reachDefense() {
	trial.t.Helper()
	trial.reachDen()
	trial.trigger("ledge")
	trial.trigger("den-flee")
	trial.cohort("den-captains")
}

func (trial *aKellAVTrial) music(markers [3]uint8, masks [3]uint32, prior *[3]SequenceSensorState) [3]SequenceSensorState {
	trial.t.Helper()
	mark := trial.serving.Mark()
	trial.serving.Refresh(trial.t, 1)
	var found [3]bool
	var states [3]SequenceSensorState
	for _, row := range trial.serving.Observations()[mark:] {
		if row.Key.Key != aKellRisingMission || row.Key.Index < 15 || row.Key.Index > 17 {
			continue
		}
		index := row.Key.Index - 15
		states[index], found[index] = row.State, true
	}
	for index, state := range states {
		if !found[index] || state.Marker != markers[index] || state.Marker == SequenceStoppedMarker && state.StartTick != -1 ||
			state.Marker == 0 && (state.StartTick < 0 || !reflect.DeepEqual(state.Arguments, []uint32{masks[index]})) {
			trial.t.Fatal("actual writer lost exact music ownership/allowed choices", index, state, markers, masks)
		}
		if prior != nil && !equalRetailPresentationState(prior[index], state, true) {
			trial.t.Fatal("refresh/replacement changed retained activation age or arguments", index, prior[index], state)
		}
	}
	return states
}

func aKellAVOnly(index int) [3]uint8 {
	markers := [3]uint8{SequenceStoppedMarker, SequenceStoppedMarker, SequenceStoppedMarker}
	if index >= 0 {
		markers[index] = 0
	}
	return markers
}

func aKellAVAssertOwnerOrder(t *testing.T, rows []retailPresentationObservation) {
	t.Helper()
	last := map[StorySensorKey]retailPresentationObservation{}
	for _, row := range rows {
		if row.Refresh || row.Key.Key != aKellRisingMission || row.Key.Index < 15 || row.Key.Index > 17 {
			continue
		}
		if row.State.Marker == 0 {
			for key, previous := range last {
				if key == row.Key {
					continue
				}
				if previous.State.Marker != SequenceStoppedMarker || previous.Header >= row.Header {
					t.Fatal("old shared-State music release can clobber a new owner", previous, row)
				}
			}
		}
		last[row.Key] = row
	}
}

func TestAKellRisingAVSourceQualification(t *testing.T) {
	body, err := os.ReadFile("testdata/a-kell-rising-av-source.json")
	if err != nil {
		t.Fatal(err)
	}
	var source struct {
		Optional []struct {
			Key, Name      string
			Variant, Index int
			ConfigSHA      string `json:"config_sha256"`
		} `json:"optional_groups"`
		Music []struct {
			Controller   string
			Bit          uint32                  `json:"allowed_mask_bit"`
			BankEvidence struct{ Status string } `json:"source_bank_evidence"`
			Media        []struct {
				ID string `json:"media_id"`
			} `json:"reached_media"`
		} `json:"music"`
	}
	if err := json.Unmarshal(body, &source); err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, row := range source.Optional {
		if row.Key != "6d57825c" || row.Variant != 1 || len(row.ConfigSHA) != 64 {
			t.Fatal("optional group lacks normal private source ownership", row)
		}
		seen[row.Name] = true
		key, err := primarySensorCommand(aKellRisingCoves, row.Name, 1, SquadSensorState{}).sensorKey("a-kell-rising")
		if err != nil || key.Index != row.Index {
			t.Fatal("optional group changed source family/index", row, key, err)
		}
	}
	if len(seen) != 11 {
		t.Fatal("full approved optional source cohort was not preserved", len(seen))
	}
	branches := map[string][]string{}
	for _, row := range source.Music {
		if row.BankEvidence.Status != "direct_descriptor_bank" {
			t.Fatal("music borrowed another bank's shared Switch", row)
		}
		for _, media := range row.Media {
			branches[fmt.Sprintf("%s/%d", row.Controller, row.Bit)] = append(branches[fmt.Sprintf("%s/%d", row.Controller, row.Bit)], media.ID)
		}
	}
	for key, expected := range map[string]string{"77151182:5:15/2": "25877016", "77151182:5:17/2": "704281009", "77151182:5:17/4": "547999575"} {
		found := false
		for _, actual := range branches[key] {
			found = found || actual == expected
		}
		if !found {
			t.Fatal("source branch/media join changed", key, expected, branches[key])
		}
	}
	if len(branches["77151182:5:16/1"]) != 0 || len(branches["77151182:5:17/8"]) != 0 {
		t.Fatal("null/unmapped leaf was assigned invented media")
	}
}

func TestAKellRisingAVFullFlowMusicMasksAndFiveEarnedVoiceCues(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newAKellAVTrial(t)
		first := trial.music(aKellAVOnly(0), [3]uint32{3}, nil)
		trial.trigger("pikes")
		trial.music(aKellAVOnly(0), [3]uint32{3}, &first)
		trial.reachDeck()
		trial.music(aKellAVOnly(1), [3]uint32{0, 1}, nil)
		trial.cohort("deck")
		trial.scene("dock", 48)
		trial.trigger("skolas-approach")
		trial.actor(StorySensorKey{aKellRisingDock, 2, 11}, 14, false, 200)
		trial.actor(StorySensorKey{aKellRisingDock, 2, 11}, 0, true, 201)
		trial.cohort("pursuit")
		trial.trigger("summit")
		trial.cohort("summit-clear")
		trial.scene("den", 184)
		den := trial.music(aKellAVOnly(2), [3]uint32{0, 0, 3}, nil)
		trial.trigger("ledge")
		trial.trigger("den-flee")
		trial.music(aKellAVOnly(2), [3]uint32{0, 0, 3}, &den)
		time.Sleep(2 * time.Second)
		trial.cohort("den-captains")
		defense := trial.music(aKellAVOnly(2), [3]uint32{0, 0, 7}, nil)
		if den[2].StartTick != defense[2].StartTick {
			t.Fatal("same-descriptor allowed-row change restarted music age", den[2], defense[2])
		}
		for _, id := range []string{"defense-1", "defense-2", "defense-3"} {
			trial.cohort(id)
		}
		trial.music(aKellAVOnly(-1), [3]uint32{}, nil)
		for _, index := range []int{6, 8, 9, 10, 12} {
			count := 0
			for _, row := range trial.serving.Observations() {
				if !row.Refresh && row.Key == (StorySensorKey{aKellRisingMission, 5, index}) && row.State.Marker == 0 {
					count++
				}
			}
			if count != 1 {
				t.Fatal("earned voice was missing or repeated", index, count)
			}
		}
		aKellAVAssertOwnerOrder(t, trial.serving.Observations())
		if trial.serving.activity.game.Snapshot().State["completed"] != true {
			t.Fatal("optional cohorts blocked mandatory completion")
		}
	})
}

func TestAKellRisingAVMusicWipeCancellationReplacementAndDeparture(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newAKellAVTrial(t)
		trial.reachDefense()
		started := trial.music(aKellAVOnly(2), [3]uint32{0, 0, 7}, nil)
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
			"checkpointTarget": map[string]any{"scene": "den", "phase": state["phase"], "index": 184, "epoch": state["sceneEpoch"]}}
		mark := trial.serving.Mark()
		trial.send("combat.report", modern)
		trial.music(aKellAVOnly(2), [3]uint32{0, 0, 7}, &started)
		trial.send("player.respawned", map[string]any{"checkpointCancelled": true})
		trial.music(aKellAVOnly(2), [3]uint32{0, 0, 7}, &started)
		for _, row := range trial.serving.Observations()[mark:] {
			if row.Key == (StorySensorKey{aKellRisingMission, 5, 17}) && row.State.Marker != 0 {
				t.Fatal("proposed wipe/cancellation released retained music", row)
			}
		}
		for key, before := range allocations {
			body, _ := json.Marshal(core.MissionAuthority[key])
			if string(body) != before {
				t.Fatal("cancellation changed allocation", key)
			}
		}
		// The legacy committed interruption already releases audio; cancellation
		// must restore it, while a stale cancellation cannot do so.
		trial.send("combat.report", map[string]any{"kind": "death", "solo": true, "checkpointWipe": true})
		trial.music(aKellAVOnly(-1), [3]uint32{}, nil)
		trial.send("player.respawned", map[string]any{"checkpointCancelled": true, "epoch": -1})
		trial.music(aKellAVOnly(-1), [3]uint32{}, nil)
		trial.send("player.respawned", map[string]any{"checkpointCancelled": true})
		retained := trial.music(aKellAVOnly(2), [3]uint32{0, 0, 7}, nil)
		mark = trial.serving.Mark()
		trial.send("strike.observation.restarted", nil)
		trial.scene("den", 184)
		trial.music(aKellAVOnly(2), [3]uint32{0, 0, 7}, &retained)
		for _, index := range []int{6, 8, 9, 10, 12} {
			trial.serving.AssertNone(t, mark, StorySensorKey{aKellRisingMission, 5, index})
		}
		// Same-activity replacement transfers published authority independently
		// of the script VM; a cold server with lost native authority has no age.
		definition, ok := trial.serving.activity.policy.gameDefinition()
		if !ok {
			t.Fatal("registered game missing")
		}
		definition.ActivityHash = aKellRisingSelection.ActivityHash
		reopened, err := game.OpenDefinition(trial.serving.ctx, trial.serving.activity.id, trial.serving.activity.owner, definition, trial.serving.main.server.Store)
		if err != nil {
			t.Fatal(err)
		}
		trial.serving.activity.game = reopened
		old := trial.serving.sessions[1]
		old.closed.Store(true)
		replacement, _ := admitGeneratedMissionForTest(t, trial.serving.main, t.Name()+"/replacement", aKellRisingSelection, 5678)
		defer replacement.selectedCore.Publication.stop()
		if replacement.selectedCore == old.selectedCore || !replacement.selectedCore.ResumedMission {
			t.Fatal("primary did not transfer retained activity")
		}
		body, err := replacement.selectedCore.buildDestinationSensorSnapshot(184, true, true)
		if err != nil {
			t.Fatal(err)
		}
		records, err := readInitialSensorRecords(body)
		if err != nil {
			t.Fatal(err)
		}
		actual, err := decodeRetailPresentationSequence(records[StorySensorKey{aKellRisingMission, 5, 17}])
		if err != nil || !equalRetailPresentationState(retained[2], actual, true) {
			t.Fatal("replacement lost retained age/vector", actual, err)
		}
	})
	synctest.Test(t, func(t *testing.T) {
		trial := newAKellAVTrial(t)
		trial.reachDefense()
		state := trial.serving.activity.game.Snapshot().State
		trial.send("combat.report", map[string]any{"kind": "death", "solo": true, "checkpointWipe": true,
			"checkpointTarget": map[string]any{"scene": "den", "phase": state["phase"], "index": 184, "epoch": state["sceneEpoch"]}})
		mark := trial.serving.Mark()
		trial.send("strike.checkpoint.retry", map[string]any{"scene": "den", "epoch": state["sceneEpoch"].(float64) + 1})
		trial.music(aKellAVOnly(2), [3]uint32{0, 0, 7}, nil)
		var stop, start uint32
		for _, row := range trial.serving.Observations()[mark:] {
			if !row.Refresh && row.Key == (StorySensorKey{aKellRisingMission, 5, 17}) {
				if row.State.Marker == SequenceStoppedMarker {
					stop = row.Header
				} else if row.State.Marker == 0 {
					start = row.Header
				}
			}
		}
		if stop == 0 || start <= stop {
			t.Fatal("committed retry lacked separate stop/start boundaries", stop, start)
		}
		trial.scene("dock", 48)
		trial.music(aKellAVOnly(1), [3]uint32{0, 1}, nil)
		trial.scene("den", 184)
		trial.music(aKellAVOnly(2), [3]uint32{0, 0, 7}, nil)
		trial.scene("route-5", 40)
		trial.music(aKellAVOnly(-1), [3]uint32{}, nil)
		aKellAVAssertOwnerOrder(t, trial.serving.Observations())
	})
}

func aKellAVSquad(t *testing.T, trial *aKellAVTrial, registry uint32, name string) (StorySensorKey, SquadSensorState) {
	t.Helper()
	scene, err := destinationPackageScene("a-kell-rising", trial.serving.sessions[1].restorationWire().current.Index)
	if err != nil {
		t.Fatal(err)
	}
	sensor, err := scene.sensorNamed(fmt.Sprintf("%08x", registry), name, 1)
	if err != nil {
		t.Fatal(err)
	}
	key := StorySensorKey{registry, 1, sensor.Index}
	state, ok := trial.serving.sessions[1].selectedCore.MissionAuthority[key].(SquadSensorState)
	if !ok {
		t.Fatal("missing squad authority", key)
	}
	mark := len(trial.serving.PopulationObservations())
	trial.serving.Refresh(t, 1)
	found := false
	for _, row := range trial.serving.PopulationObservations()[mark:] {
		if row.Key != key {
			continue
		}
		generation, seed, counts := wolvesGambitSquadWireIdentity(t, row.Record)
		if !reflect.DeepEqual(generation, state.Generation) || !reflect.DeepEqual(seed, state.SpawnSeed) ||
			state.DesiredMemberCounts == nil || !reflect.DeepEqual(counts, *state.DesiredMemberCounts) {
			t.Fatal("actual writer population differs from owned generation/seed/quota", key, generation, seed, counts, state)
		}
		found = true
	}
	if !found {
		t.Fatal("actual selected writer omitted squad", key)
	}
	return key, state
}

func aKellAVQuota(trial *aKellAVTrial, key StorySensorKey, generation uint32, serial uint32, consumed []int32) {
	trial.t.Helper()
	session := trial.serving.sessions[1]
	body := queensRansomHydraQuotaRequest(trial.t, key, generation, serial, consumed)
	epoch := session.restorationWire().sensorEpoch
	body[0] = epoch >> 1
	body[1] = body[1]&0x3f | (epoch&1)<<7
	trial.input(NewSelectedAccountRequest(session.serviceToken, SAKind06, body, 0))
}

func TestAKellRisingAVOptionalAndMandatorySurvivorsResumeColdAndRetry(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newAKellAVTrial(t)
		key, first := aKellAVSquad(t, trial, aKellRisingCoves, "tunnel_dreg_squads[0]")
		_, survivor := aKellAVSquad(t, trial, aKellRisingCoves, "tunnel_dreg_squads[1]")
		if first.Generation == nil || first.SpawnSeed == nil || !aKellAVHasDemand(first) {
			t.Fatal("fresh optional source allocation absent")
		}
		aKellAVQuota(trial, key, *first.Generation, 400, []int32{1})
		state := trial.serving.activity.game.Snapshot().State
		if state["clearedGroups"].(map[string]any)["tunnel_dreg_squads[0]"] != true {
			t.Fatal("actual C06 did not earn optional whole-group proof", state["clearedGroups"])
		}
		trial.send("strike.observation.restarted", nil)
		trial.scene("coves", 8)
		_, after := aKellAVSquad(t, trial, aKellRisingCoves, "tunnel_dreg_squads[1]")
		_, retired := aKellAVSquad(t, trial, aKellRisingCoves, "tunnel_dreg_squads[0]")
		if !reflect.DeepEqual(after.Generation, survivor.Generation) || !reflect.DeepEqual(after.SpawnSeed, survivor.SpawnSeed) || aKellAVHasDemand(retired) {
			t.Fatal("optional observer recovery refilled/replaced finite group", survivor, after, retired)
		}
		for i := 0; i < 3; i++ {
			trial.send("strike.scene.ready", map[string]any{"id": "coves"})
			trial.trigger("pikes")
		}
		_, repeat := aKellAVSquad(t, trial, aKellRisingCoves, "tunnel_dreg_squads[1]")
		if !reflect.DeepEqual(after, repeat) {
			t.Fatal("duplicate approach grew optional population")
		}
		trial.reachDen()
		trial.trigger("ledge")
		trial.trigger("den-flee")
		key, first = aKellAVSquad(t, trial, aKellRisingDen, "mesa_captain_spear_squad")
		_, survivor = aKellAVSquad(t, trial, aKellRisingDen, "mesa_dreg_squads[0]")
		aKellAVQuota(trial, key, *first.Generation, 500, []int32{1})
		trial.send("strike.observation.restarted", nil)
		trial.scene("den", 184)
		_, after = aKellAVSquad(t, trial, aKellRisingDen, "mesa_dreg_squads[0]")
		_, retired = aKellAVSquad(t, trial, aKellRisingDen, "mesa_captain_spear_squad")
		if !reflect.DeepEqual(after.Generation, survivor.Generation) || !reflect.DeepEqual(after.SpawnSeed, survivor.SpawnSeed) || aKellAVHasDemand(retired) {
			t.Fatal("mandatory survivor recovery replaced current life", survivor, after, retired)
		}
		state = trial.serving.activity.game.Snapshot().State
		cold := newRetailPresentationTrial(t, retailPresentationOptions{Kind: "a-kell-rising", Selection: aKellRisingSelection, Scenes: map[int]int32{1: 184}, CutoffState: state, CutoffEvidence: []string{"Actual native C06 completed captain group while individually durable dreg whole-group proof remains incomplete; no native allocation injected into cold core."}})
		coldTrial := &aKellAVTrial{t: t, serving: cold}
		coldTrial.send("strike.observation.restarted", nil)
		coldTrial.scene("den", 184)
		_, allocated := aKellAVSquad(t, coldTrial, aKellRisingDen, "mesa_dreg_squads[0]")
		_, retired = aKellAVSquad(t, coldTrial, aKellRisingDen, "mesa_captain_spear_squad")
		if allocated.Generation == nil || *allocated.Generation <= 0 || allocated.SpawnSeed == nil || !aKellAVHasDemand(allocated) || aKellAVHasDemand(retired) {
			t.Fatal("cold restore failed to allocate survivor or refilled completed group", allocated, retired)
		}
		trial.send("combat.report", map[string]any{"kind": "death", "solo": true, "checkpointWipe": true})
		trial.send("strike.checkpoint.retry", map[string]any{"epoch": state["sceneEpoch"].(float64) + 1})
		_, fresh := aKellAVSquad(t, trial, aKellRisingDen, "mesa_dreg_squads[0]")
		if reflect.DeepEqual(fresh.Generation, after.Generation) || reflect.DeepEqual(fresh.SpawnSeed, after.SpawnSeed) {
			t.Fatal("committed retry failed to allocate new survivor life", after, fresh)
		}
	})
}

func aKellAVHasDemand(state SquadSensorState) bool {
	if state.DesiredMemberCounts != nil {
		for _, count := range *state.DesiredMemberCounts {
			if count > 0 {
				return true
			}
		}
	}
	return false
}

func TestAKellRisingAVNativeTriggersCannotBypassNewVoicePrerequisites(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newAKellAVTrial(t)
		mark := trial.serving.Mark()
		trial.trigger("pool")
		for _, name := range []string{"pool_wave3_captain_squads[0]", "pool_wave3_vandal_squads[0]"} {
			scene, err := destinationPackageScene("a-kell-rising", 8)
			if err != nil {
				t.Fatal(err)
			}
			sensor, err := scene.sensorNamed("6d57825c", name, 1)
			if err != nil {
				t.Fatal(err)
			}
			state, _ := trial.serving.sessions[1].selectedCore.MissionAuthority[StorySensorKey{aKellRisingCoves, 1, sensor.Index}].(SquadSensorState)
			if aKellAVHasDemand(state) {
				t.Fatal("after-Walker optional group appeared before current-life terminal", name, state)
			}
		}
		trial.serving.AssertNone(t, mark, StorySensorKey{aKellRisingMission, 5, 6}, StorySensorKey{aKellRisingMission, 5, 12})
		trial.actor(aKellRisingWalkerKey, 14, false, 100)
		trial.input(aKellRisingRecordedWalkerRequest(t, trial.serving.sessions[1]))
		trial.actor(aKellRisingWalkerKey, 0, true, 101)
		trial.cohort("deck")
		trial.scene("dock", 48)
		trial.trigger("skolas-approach")
		trial.actor(StorySensorKey{aKellRisingDock, 2, 11}, 14, false, 200)
		trial.actor(StorySensorKey{aKellRisingDock, 2, 11}, 0, true, 201)
		trial.cohort("pursuit")
		trial.trigger("summit")
		trial.cohort("summit-clear")
		trial.scene("den", 184)
		mark = trial.serving.Mark()
		trial.trigger("den-flee") // Published disabled until the actual ledge.
		trial.send("strike.trigger", map[string]any{"name": "ledge", "epoch": -1})
		trial.serving.AssertNone(t, mark, StorySensorKey{aKellRisingMission, 5, 9}, StorySensorKey{aKellRisingMission, 5, 10}, StorySensorKey{aKellRisingMission, 5, 12})
		trial.trigger("ledge")
		trial.serving.AssertNone(t, mark, StorySensorKey{aKellRisingMission, 5, 10}, StorySensorKey{aKellRisingMission, 5, 12})
		trial.trigger("den-flee")
		if trial.serving.activity.game.Snapshot().State["denFleeTriggered"] != true {
			t.Fatal("admitted source F29 failed to earn native escape/voice")
		}
		mark = trial.serving.Mark()
		trial.trigger("den-flee")
		trial.send("strike.trigger", map[string]any{"name": "den-flee", "epoch": -1})
		trial.serving.AssertNone(t, mark, StorySensorKey{aKellRisingMission, 5, 10}, StorySensorKey{aKellRisingMission, 5, 12})
	})
}

func TestAKellRisingAVColdAndLegacyStatesDoNotReplayArrivalOrEnding(t *testing.T) {
	for _, index := range []int32{8, 48, 184} {
		scene, err := destinationPackageScene("a-kell-rising", index)
		if err != nil {
			t.Fatal(err)
		}
		core := &selectedAccountCore{Catalog: "a-kell-rising", Selection: aKellRisingSelection, Role: SelectedAccountPrimaryStream}
		if err := aKellRisingDefinition().Adapter.InitializeScene(core, scene); err != nil {
			t.Fatal(err)
		}
		for _, cue := range []int{15, 16, 17} {
			state, ok := core.MissionAuthority[StorySensorKey{aKellRisingMission, 5, cue}].(SequenceSensorState)
			if !ok || state.Marker != SequenceStoppedMarker || state.StartTick != -1 {
				t.Fatal("cold constructor invented music", index, cue, state)
			}
		}
	}
	for _, completed := range []bool{false, true} {
		t.Run(fmt.Sprintf("legacy-completed-%v", completed), func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				state := map[string]any{"scene": "coves", "sceneEpoch": 1, "observationEpoch": 0, "phase": "reach-walker", "completed": completed, "pikesReached": true, "poolReached": false, "clearedGroups": map[string]any{}, "presentationCues": map[string]any{}}
				serving := newRetailPresentationTrial(t, retailPresentationOptions{Kind: "a-kell-rising", Selection: aKellRisingSelection, Scenes: map[int]int32{1: 8}, CutoffState: state, CutoffEvidence: []string{"Legacy already-admitted or completed snapshot lacks new fresh Coves presentation ownership; no native music authority supplied."}})
				trial := &aKellAVTrial{t: t, serving: serving}
				mark := serving.Mark()
				trial.send("strike.observation.restarted", nil)
				trial.scene("coves", 8)
				trial.music(aKellAVOnly(-1), [3]uint32{}, nil)
				for _, cue := range []int{0, 6, 8, 9, 10, 12, 14} {
					serving.AssertNone(t, mark, StorySensorKey{aKellRisingMission, 5, cue})
				}
			})
		})
	}
}

func TestAKellRisingAVFailedWriterRetainsOneEarnedMusicAndVoiceIntent(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newAKellAVTrial(t)
		trial.reachDen()
		trial.trigger("ledge")
		trial.trigger("den-flee")
		before := trial.music(aKellAVOnly(2), [3]uint32{0, 0, 3}, nil)
		key, first := aKellAVSquad(t, trial, aKellRisingDen, "mesa_captain_spear_squad")
		aKellAVQuota(trial, key, *first.Generation, 600, []int32{1})
		_, last := aKellAVSquad(t, trial, aKellRisingDen, "mesa_dreg_squads[0]")
		state := trial.serving.activity.game.Snapshot().State
		data := map[string]any{"scene": state["scene"], "epoch": state["sceneEpoch"], "observationEpoch": state["observationEpoch"], "sequence": 1000,
			"name": "mesa_dreg_squads[0]", "generation": *last.Generation, "authorityGeneration": *last.Generation, "quota": []int{2}, "consumedByTemplate": []int{2}}
		if err := trial.serving.activity.game.Dispatch(trial.serving.ctx, game.Event{ID: "kell-av/failed-writer", Type: "strike.squad", Data: data}); err != nil {
			t.Fatal(err)
		}
		mark := trial.serving.Mark()
		trial.serving.connections[1].fail.Store(true)
		projectedState := trial.serving.activity.game.Snapshot().State
		err := trial.serving.activity.game.Drain(trial.serving.ctx, func(command game.Command) error {
			return trial.serving.activity.policy.Adapter.Project(trial.serving.ctx, trial.serving.activity, command, projectedState)
		})
		trial.serving.connections[1].fail.Store(false)
		if err == nil || trial.serving.activity.game.Snapshot().State["captainsCleared"] != true {
			t.Fatal("failed actual selected writer did not retain durable earned intent", err)
		}
		for _, row := range trial.serving.Observations()[mark:] {
			if row.Key == (StorySensorKey{aKellRisingMission, 5, 17}) && reflect.DeepEqual(row.State.Arguments, []uint32{7}) {
				t.Fatal("failed write was recorded as published", row)
			}
		}
		trial.drain()
		after := trial.music(aKellAVOnly(2), [3]uint32{0, 0, 7}, nil)
		if after[2].StartTick != before[2].StartTick {
			t.Fatal("retry changed same-descriptor activation age", before[2], after[2])
		}
		trial.drain()
		count := 0
		for _, row := range trial.serving.Observations()[mark:] {
			if !row.Refresh && row.Key == (StorySensorKey{aKellRisingMission, 5, 12}) && row.State.Marker == 0 {
				count++
			}
		}
		if count != 1 {
			t.Fatal("failed-delivery retry lost or duplicated one-shot weapon-availability VO", count)
		}
	})
}

func TestAKellRisingAVColdPursuitRestorePreservesEarnedDoor(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newAKellAVTrial(t)
		trial.reachDeck()
		trial.cohort("deck")
		trial.scene("dock", 48)
		trial.trigger("skolas-approach")
		trial.actor(StorySensorKey{aKellRisingDock, 2, 11}, 14, false, 200)
		trial.actor(StorySensorKey{aKellRisingDock, 2, 11}, 0, true, 201)
		state := trial.serving.activity.game.Snapshot().State
		if state["phase"] != "pursuit" {
			t.Fatal("qualified current-life escape did not earn restored phase")
		}
		cold := newRetailPresentationTrial(t, retailPresentationOptions{Kind: "a-kell-rising", Selection: aKellRisingSelection, Scenes: map[int]int32{1: 48}, CutoffState: state, CutoffEvidence: []string{"Registered native-witness/retirement route earned Deck and Dock escape; no prior door/native allocation authority transferred to this cold core."}})
		coldTrial := &aKellAVTrial{t: t, serving: cold}
		coldTrial.send("strike.observation.restarted", nil)
		coldTrial.scene("dock", 48)
		scene, err := destinationPackageScene("a-kell-rising", 48)
		if err != nil {
			t.Fatal(err)
		}
		sensor, err := scene.sensorNamed("77151182", "phase_dock_main.fallen_door_object", 4)
		if err != nil {
			t.Fatal(err)
		}
		key := StorySensorKey{aKellRisingMission, 4, sensor.Index}
		published := cold.activity.publishedStrikeCaptureAuthority(cold.sessions[1], cold.sessions[1].selectedCore, key)
		object, typed := published.(ObjectInitialState)
		opened := false
		for _, argument := range object.Arguments {
			if argument.Fields != nil && argument.Fields.Channel2Target == 1 && argument.Fields.Channel2Revision > 0 {
				opened = true
			}
		}
		if !typed || !opened {
			t.Fatal("successful actual writer omitted earned restored Dock door motion", published)
		}
	})
}
