package bap

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"reflect"
	"testing"
	"testing/synctest"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

var dreadAVMusicKeys = [...]StorySensorKey{{dreadPatrolMission, 11, 1}, {dreadPatrolMission, 11, 39}, {dreadPatrolMission, 11, 46}}

func TestDreadPatrolAVMusicAndArrivalUseIndependentInstalledSource(t *testing.T) {
	body, err := os.ReadFile("testdata/dread-patrol-av-source.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Scenario string
		Sources  []struct {
			Tag, SHA256 string
			RawHex      string `json:"raw_hex"`
		}
	}
	if err := json.Unmarshal(body, &fixture); err != nil || fixture.Scenario != "812700e8" || len(fixture.Sources) != 10 {
		t.Fatal("invalid installed Dread AV fixture", err)
	}
	raw := map[string][]byte{}
	for _, source := range fixture.Sources {
		blob, err := hex.DecodeString(source.RawHex)
		if err != nil || fmt.Sprintf("%x", sha256.Sum256(blob)) != source.SHA256 {
			t.Fatal("installed source changed", source.Tag, err)
		}
		raw[source.Tag] = blob
	}
	for index, source := range []struct {
		tag        string
		choices    uint32
		flags      uint32
		descriptor uint32
	}{{"8127ccb9", 1, 0, 0x8127cccc}, {"8127ccb1", 2, 1, 0x8165744b}, {"8127ccb3", 3, 3, 0x8165744c}} {
		blob := raw[source.tag]
		if len(blob) < 560 || binary.BigEndian.Uint32(blob[464:]) != source.flags ||
			binary.BigEndian.Uint32(blob[468:]) != 0xd72f1b3f || binary.BigEndian.Uint32(blob[472:]) != 0x6277173e ||
			binary.BigEndian.Uint32(blob[496:]) != 0xa91a199e || binary.BigEndian.Uint32(blob[500:]) != source.choices {
			t.Fatal("source arity, choices or active-State classification changed", source.tag)
		}
		// The choice predicates are null. They are not spatial or wave ordinals.
		for choice := uint32(0); choice < source.choices; choice++ {
			if binary.BigEndian.Uint32(blob[532+choice*12:]) != EmptyDefinitionHash || binary.BigEndian.Uint32(blob[536+choice*12:]) != 0xff00ffff {
				t.Fatal("source null choice predicate changed", source.tag, choice)
			}
		}
		if _, err := primaryMusicCommand(dreadPatrolMission, dreadPatrolMusicNames[index]); err == nil {
			t.Fatal("empty native vector accepted")
		}
		if _, err := primaryMusicCommand(dreadPatrolMission, dreadPatrolMusicNames[index], 1<<source.choices); err == nil {
			t.Fatal("undeclared native choice accepted")
		}
		if len(raw[fmt.Sprintf("%08x", source.descriptor)]) == 0 {
			t.Fatal("independent descriptor source missing")
		}
	}
	monitor, volume := raw["8127cbb0"], raw["8127cba6"]
	if binary.BigEndian.Uint32(monitor[388:]) != dreadPatrolHunt || binary.BigEndian.Uint32(monitor[392:]) != 0x1c000028 ||
		binary.BigEndian.Uint32(monitor[420:]) != dreadPatrolHunt || binary.BigEndian.Uint32(monitor[424:]) != 0x3a00002e ||
		binary.BigEndian.Uint32(volume[1816:]) != dreadPatrolHunt || binary.BigEndian.Uint32(volume[1820:]) != 0x3a00002e {
		t.Fatal("source arena monitor/geometry ownership changed")
	}
}

type dreadAVMissionTrial struct {
	t           *testing.T
	serving     *retailPresentationTrial
	serial      int
	commands    []game.Command
	observeOnly bool
}

func newDreadAVMissionTrial(t *testing.T) *dreadAVMissionTrial {
	t.Helper()
	serving := newRetailPresentationTrial(t, retailPresentationOptions{Kind: "dread-patrol", Selection: dreadPatrolSelection, Scenes: map[int]int32{1: 8}})
	trial := &dreadAVMissionTrial{t: t, serving: serving}
	if serving.activity.selection != dreadPatrolSelection || serving.activity.game.Snapshot().ActivityHash != dreadPatrolSelection.ActivityHash {
		t.Fatal("registered activity identity mismatch")
	}
	trial.send("activity.ready", nil)
	trial.scene("hull", 8)
	return trial
}

func (trial *dreadAVMissionTrial) send(kind string, fields map[string]any) {
	trial.t.Helper()
	trial.serial++
	a := trial.serving.activity
	state := a.game.Snapshot().State
	data := map[string]any{"scene": state["scene"], "epoch": state["sceneEpoch"], "observationEpoch": state["observationEpoch"], "atUnixMilli": time.Now().UnixMilli(), "sequence": trial.serial}
	for key, value := range fields {
		data[key] = value
	}
	if err := a.game.Dispatch(trial.serving.ctx, game.Event{ID: fmt.Sprintf("dread-av/%d", trial.serial), Type: kind, Data: data}); err != nil {
		trial.t.Fatal(err)
	}
	state = a.game.Snapshot().State
	if err := a.game.Drain(trial.serving.ctx, func(command game.Command) error {
		trial.commands = append(trial.commands, command)
		// Quest transactions are separately checked by the production DB suite.
		// This explicit driver validates the registered gameplay/presentation flow.
		if command.Type == "activity.complete" || command.Type == "activity.results" || command.Type == "activity.stats" {
			return nil
		}
		return a.policy.Mission.Project(trial.serving.ctx, a, command, state)
	}); err != nil {
		trial.t.Fatal("actual Dread selected writer", err)
	}
}

func (trial *dreadAVMissionTrial) scene(name string, index int32) {
	trial.t.Helper()
	session := trial.serving.sessions[1]
	wire := session.restorationWire()
	wire.current = &bubbleReference{Index: index, Ordinal: index, Hash: EmptyDefinitionHash}
	if _, err := session.selectedCore.buildDestinationSensorSnapshot(index, true, true); err != nil {
		trial.t.Fatal(err)
	}
	clock := wire.sensorClock()
	admitStrikePresentationSceneForTest(trial.t, session)
	wire.restoreSensorClock(clock)
	trial.send("strike.scene.ready", map[string]any{"id": name})
}

func (trial *dreadAVMissionTrial) music(want [3]uint32) {
	trial.t.Helper()
	trial.serving.Refresh(trial.t, 1)
	if trial.observeOnly {
		return
	}
	for index, key := range dreadAVMusicKeys {
		actual, ok := trial.serving.sessions[1].selectedCore.MissionAuthority[key].(MusicSensorState)
		if !ok || !reflect.DeepEqual(actual.Arguments, []uint32{want[index]}) {
			trial.t.Fatal("actual complete F11 authority", key, actual, want)
		}
	}
}

// This fixed export driver deliberately has no presentation expectations. The
// same real gameplay route can therefore finish under intake/removal controls;
// separate tests and the immutable audio ledger assess its observed outputs.
func TestDreadPatrolAVExportWithoutPresentationAssertions(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newDreadAVMissionTrial(t)
		trial.observeOnly = true
		trial.reachHunt()
		trial.huntGroup(0, false)
		trial.huntGroup(1, false)
		trial.huntGroup(2, false)
		if trial.serving.activity.game.Snapshot().State["completed"] == true {
			t.Fatal("quota-only final terminal accepted")
		}
		quota := trial.serving.activity.game.Snapshot().State["bossQuota"].(map[string]any)
		trial.send("strike.quest.kill", map[string]any{"name": dreadPatrolHuntPrefix(2, 0) + "._sq_taken[0]", "authorityGeneration": quota["completedGeneration"]})
		time.Sleep(30 * time.Second)
		trial.send("mission.countdown.elapsed", nil)
		complete, results := 0, 0
		for _, command := range trial.commands {
			if command.Type == "activity.complete" {
				complete++
			}
			if command.Type == "activity.results" {
				results++
			}
		}
		if complete != 1 || results != 1 || trial.serving.activity.game.Snapshot().State["phase"] != "postgame" {
			t.Fatal("unasserted presentation export did not finish gameplay", complete, results)
		}
		directory := os.Getenv("D1_DREAD_AV_EXPORT_DIR")
		if directory == "" {
			return
		}
		if err := os.MkdirAll(directory, 0755); err != nil {
			t.Fatal(err)
		}
		var emissions []map[string]any
		for index, row := range trial.serving.Observations() {
			if !row.Refresh && row.State.Marker != SequenceStoppedMarker {
				emissions = append(emissions, map[string]any{"controller_key": fmt.Sprintf("%08x:5:%d", row.Key.Key, row.Key.Index), "marker": row.State.Marker, "arguments": row.State.Arguments,
					"time_us": index * 1000000, "scene": "declared-contract-route", "header": row.Header})
			}
		}
		for index, row := range trial.serving.MusicObservations() {
			if !row.Refresh {
				emissions = append(emissions, map[string]any{"controller_key": fmt.Sprintf("%08x:11:%d", row.Key.Key, row.Key.Index), "runtime_family": 11,
					"arguments": row.State.Arguments, "time_us": index * 1000000, "scene": "declared-contract-route", "header": row.Header})
			}
		}
		for name, value := range map[string]any{"runtime": map[string]any{"runtime_kind": "offline_contract_driver", "presentation_emissions": emissions,
			"gameplay_checks": map[string]bool{"completion_once": complete == 1, "results_once": results == 1, "quota_without_terminal_rejected": true},
			"limits":          []string{"Actual registered/adapters/projector/selected writer, constructed native F28 and C12 race continuation; remaining whole-flow boundaries use explicitly declared current published-generation events.", "Export expectations do not depend on production presentation. No synthetic clock registration or F11 acoustic score. Quest transactions separately checked."}}, "commands": trial.commands} {
			body, err := json.MarshalIndent(value, "", "  ")
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(directory+"/"+name+".json", append(body, '\n'), 0644); err != nil {
				t.Fatal(err)
			}
		}
	})
}

func (trial *dreadAVMissionTrial) beacon(index int) {
	trial.t.Helper()
	session := trial.serving.sessions[1]
	scene, err := destinationPackageScene("dread-patrol", session.restorationWire().current.Index)
	if err != nil {
		trial.t.Fatal(err)
	}
	sensor, err := scene.sensorNamed("2fe3797f", dreadPatrolBeacons[index].Name, 4)
	if err != nil {
		trial.t.Fatal(err)
	}
	authority := session.selectedCore.MissionAuthority[StorySensorKey{dreadPatrolMission, 4, sensor.Index}].(ObjectInitialState)
	revision := int32(0)
	for _, argument := range authority.Arguments {
		if argument.Filter != nil {
			revision = argument.Filter.Field2
		}
	}
	if revision <= 0 {
		trial.t.Fatal("published beacon has no current intrinsic challenge")
	}
	trial.send("strike.object", map[string]any{"name": fmt.Sprintf("beacon%d", index), "generation": authority.Generation,
		"authorityGeneration": authority.Generation, "hasLiveEntity": true, "authorityInteractionRevision": revision,
		"authorityInteractionActive": false, "interactionRevision": revision, "interactionActive": true})
}

func (trial *dreadAVMissionTrial) reachRace() {
	trial.t.Helper()
	trial.beacon(0)
	if trial.serving.activity.game.Snapshot().State["phase"] != "scout" {
		trial.t.Fatal("published beacon challenge did not earn scout", trial.serving.activity.game.Snapshot().State)
	}
	session := trial.serving.sessions[1]
	revision := session.selectedCore.MissionAuthority[dreadAVScoutKey].(PlayerMonitorState).Unknown08
	dreadAVInput(trial.t, trial.serving, dreadAVMonitorRequest(trial.t, session, session.restorationWire().sensorEpoch,
		PlayerMonitorSense{AnyMatched: true, AllMatched: true, MatchedCount: 1, Unknown08: revision}), true)
	trial.serving.activity.cancelMissionDeadline()
	state := trial.serving.activity.game.Snapshot().State
	if state["scoutDeadline"] == float64(0) {
		trial.t.Fatal("current native monitor did not start scout", state, "authority", session.selectedCore.MissionAuthority[dreadAVScoutKey],
			"accepted", session.selectedCore.Senses[dreadAVScoutKey], "player-ready", missionAdmittedPlayerReady(session.selectedCore, session.restorationWire()))
	}
	trial.send("dread-patrol.timer.elapsed", map[string]any{"revision": state["timerRevision"], "deadline": state["scoutDeadline"], "atUnixMilli": state["scoutDeadline"]})
	if trial.serving.activity.game.Snapshot().State["phase"] != "plant1" {
		trial.t.Fatal("native occupancy did not earn scouting independently of ambient kills")
	}
	trial.scene("mausoleum", 152)
	trial.beacon(1)
	trial.music([3]uint32{0, 1, 0})
}

func (trial *dreadAVMissionTrial) finishRace() {
	trial.t.Helper()
	for index := 0; index < 4; index++ {
		// Native C12 is independently encoded from the actual participant and
		// source family29 identity. No forged strike.trigger bypasses admission.
		session := trial.serving.sessions[1]
		dreadAVInput(trial.t, trial.serving, gateLordOptionalTriggerRequest(trial.t, session,
			StorySensorKey{dreadPatrolMission, 29, 50 + index}, uint32(1000+index)), false)
		trial.serving.activity.cancelMissionDeadline()
	}
	if trial.serving.activity.game.Snapshot().State["raceComplete"] != true {
		trial.t.Fatal("distinct earned charges did not reach100%")
	}
	trial.music([3]uint32{0, 2, 0})
}

func (trial *dreadAVMissionTrial) reachHunt() {
	trial.prepareHunt()
	trial.huntArena()
	trial.music([3]uint32{0, 0, 2})
}

func (trial *dreadAVMissionTrial) prepareHunt() {
	trial.t.Helper()
	trial.reachRace()
	trial.finishRace()
	trial.scene("souls", 72)
	trial.beacon(2)
	trial.music([3]uint32{0, 0, 1})
	trial.scene("trench", 128)
	trial.music([3]uint32{0, 0, 1})
}

func (trial *dreadAVMissionTrial) huntArena() {
	trial.t.Helper()
	session := trial.serving.sessions[1]
	revision := session.selectedCore.MissionAuthority[dreadPatrolHuntMusicMonitorKey].(PlayerMonitorState).Unknown08
	dreadAVInput(trial.t, trial.serving, dreadAVNativeMonitorRequest(trial.t, session, dreadPatrolHuntMusicMonitorKey,
		session.restorationWire().sensorEpoch, PlayerMonitorSense{AnyMatched: true, AllMatched: true, MatchedCount: 1, Unknown08: revision}), true)
	trial.serving.activity.cancelMissionDeadline()
}

func (trial *dreadAVMissionTrial) huntGroup(group int, terminal bool) {
	trial.t.Helper()
	for blight := 0; blight < 3; blight++ {
		prefix := dreadPatrolHuntPrefix(group, blight)
		scene, err := destinationPackageScene("dread-patrol", 128)
		if err != nil {
			trial.t.Fatal(err)
		}
		sensor, err := scene.sensorNamed("9eb9d975", prefix+"._blight", 4)
		if err != nil {
			trial.t.Fatal(err)
		}
		object := trial.serving.sessions[1].selectedCore.MissionAuthority[StorySensorKey{dreadPatrolHunt, 4, sensor.Index}].(ObjectInitialState)
		trial.send("strike.object", map[string]any{"name": prefix + "._blight", "generation": object.Generation,
			"authorityGeneration": object.Generation, "hasLiveEntity": false, "boundDead": true})
		for squad := 0; squad < 2; squad++ {
			if group == 2 && blight == 0 && squad == 1 {
				continue
			}
			name := fmt.Sprintf("%s._sq_taken[%d]", prefix, squad)
			sensor, err := scene.sensorNamed("9eb9d975", name, 1)
			if err != nil {
				trial.t.Fatal(err)
			}
			authority := trial.serving.sessions[1].selectedCore.MissionAuthority[StorySensorKey{dreadPatrolHunt, 1, sensor.Index}].(SquadSensorState)
			if authority.Generation == nil || authority.DesiredMemberCounts == nil {
				trial.t.Fatal("hunt input lacks published cohort", name)
			}
			counts := make([]int32, len(*authority.DesiredMemberCounts))
			for index, count := range *authority.DesiredMemberCounts {
				counts[index] = int32(count)
			}
			trial.send("strike.squad", map[string]any{"name": name, "generation": *authority.Generation,
				"authorityGeneration": *authority.Generation, "quota": counts, "consumedByTemplate": counts})
			if group == 2 && blight == 0 && terminal {
				trial.send("strike.quest.kill", map[string]any{"name": name, "authorityGeneration": *authority.Generation})
			}
		}
	}
}

func TestDreadPatrolAVFullRegisteredFlowAndActualOwnerOrdering(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newDreadAVMissionTrial(t)
		trial.music([3]uint32{1, 0, 0})
		trial.reachHunt()
		trial.huntGroup(0, false)
		trial.music([3]uint32{0, 0, 2})
		trial.huntGroup(1, false)
		trial.music([3]uint32{0, 0, 2})
		trial.huntGroup(2, false)
		if trial.serving.activity.game.Snapshot().State["completed"] == true {
			t.Fatal("quota-only final boss earned ending or quest completion")
		}
		trial.music([3]uint32{0, 0, 2})
		bossName := dreadPatrolHuntPrefix(2, 0) + "._sq_taken[0]"
		quota := trial.serving.activity.game.Snapshot().State["bossQuota"].(map[string]any)
		trial.send("strike.quest.kill", map[string]any{"name": bossName, "authorityGeneration": quota["completedGeneration"]})
		trial.music([3]uint32{0, 0, 4})
		if trial.serving.activity.game.Snapshot().State["completed"] != true {
			t.Fatal("qualified final cohort/terminal did not finish")
		}
		trial.send("strike.observation.restarted", nil)
		trial.scene("trench", 128)
		trial.music([3]uint32{0, 0, 4})
		// A separate effect drain is a native application boundary. Check the
		// actual S05 header, not only the caller's command ordering.
		rows := trial.serving.MusicObservations()
		for index, row := range rows {
			if row.Refresh || row.State.Arguments[0] == 0 {
				continue
			}
			for _, other := range dreadAVMusicKeys {
				if other == row.Key {
					continue
				}
				for prior := index - 1; prior >= 0; prior-- {
					if rows[prior].Key != other || rows[prior].Refresh {
						continue
					}
					if rows[prior].State.Arguments[0] != 0 || rows[prior].Header >= row.Header {
						t.Fatal("new music can be clobbered by another controller's later release", row, rows[prior])
					}
					break
				}
			}
		}
		time.Sleep(30 * time.Second)
		trial.send("mission.countdown.elapsed", nil)
		trial.music([3]uint32{})
		complete, results := 0, 0
		for _, command := range trial.commands {
			if command.Type == "activity.complete" {
				complete++
			}
			if command.Type == "activity.results" {
				results++
			}
		}
		if complete != 1 || results != 1 || trial.serving.activity.game.Snapshot().State["phase"] != "postgame" {
			t.Fatal("full registered flow did not reach one Results", complete, results)
		}
		if directory := os.Getenv("D1_DREAD_AV_EXPORT_DIR"); directory != "" {
			if err := os.MkdirAll(directory, 0755); err != nil {
				t.Fatal(err)
			}
			var emissions []map[string]any
			for index, row := range trial.serving.Observations() {
				if row.Refresh || row.State.Marker == SequenceStoppedMarker {
					continue
				}
				emissions = append(emissions, map[string]any{"controller_key": fmt.Sprintf("%08x:5:%d", row.Key.Key, row.Key.Index), "marker": row.State.Marker, "arguments": row.State.Arguments, "time_us": index * 1000000, "scene": "declared-contract-route", "header": row.Header})
			}
			for index, row := range trial.serving.MusicObservations() {
				if row.Refresh {
					continue
				}
				emissions = append(emissions, map[string]any{"controller_key": fmt.Sprintf("%08x:11:%d", row.Key.Key, row.Key.Index), "runtime_family": 11, "arguments": row.State.Arguments, "time_us": index * 1000000, "scene": "declared-contract-route", "header": row.Header})
			}
			for name, value := range map[string]any{"runtime": map[string]any{"runtime_kind": "offline_contract_driver", "presentation_emissions": emissions,
				"gameplay_checks": map[string]bool{"completion_once": complete == 1, "results_once": results == 1, "quota_without_terminal_rejected": true},
				"limits":          []string{"Actual registered script/projector/selected writer; constructed native F28 occupancy. Other whole-flow events are declared decoder-boundary events using current published generations, not a complete native gameplay trace.", "Synthetic event-relative clocks have no registration to either recording; F11 remains ungraded. Quest transactions are separately tested."}}, "commands": trial.commands} {
				body, err := json.MarshalIndent(value, "", "  ")
				if err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(directory+"/"+name+".json", append(body, '\n'), 0644); err != nil {
					t.Fatal(err)
				}
			}
		}
	})
}

func TestDreadPatrolAVWipeCancellationCommittedRetryAndObserverReplacement(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newDreadAVMissionTrial(t)
		trial.reachHunt()
		core := trial.serving.sessions[1].selectedCore
		allocations := make(map[StorySensorKey]string)
		for key, state := range core.MissionAuthority {
			if key.Variant == 1 || key.Variant == 2 {
				body, err := json.Marshal(state)
				if err != nil {
					t.Fatal(err)
				}
				allocations[key] = string(body)
			}
		}
		musicMark := trial.serving.MusicMark()
		trial.send("combat.report", map[string]any{"kind": "death", "solo": true, "checkpointWipe": true})
		trial.music([3]uint32{0, 0, 2})
		trial.send("player.respawned", map[string]any{"checkpointCancelled": true})
		trial.music([3]uint32{0, 0, 2})
		retained := false
		for _, row := range trial.serving.MusicObservations()[musicMark:] {
			if row.Key == dreadAVMusicKeys[2] {
				if !reflect.DeepEqual(row.State.Arguments, []uint32{2}) {
					t.Fatal("proposed wipe or cancellation released the retained hunt handle", row)
				}
				retained = true
			}
		}
		if !retained || len(allocations) == 0 {
			t.Fatal("cancellation check omitted actual F11 output or active population authority")
		}
		for key, before := range allocations {
			body, err := json.Marshal(core.MissionAuthority[key])
			if err != nil || string(body) != before {
				t.Fatal("proposed wipe or cancellation reset an existing allocation", key, before, string(body), err)
			}
		}
		trial.send("combat.report", map[string]any{"kind": "death", "solo": true})
		trial.music([3]uint32{})
		trial.send("player.respawned", map[string]any{"checkpointCancelled": true, "epoch": -1})
		trial.music([3]uint32{})
		trial.send("player.respawned", map[string]any{"checkpointCancelled": true})
		trial.music([3]uint32{0, 0, 2})
		trial.send("strike.observation.restarted", nil)
		trial.scene("trench", 128)
		trial.music([3]uint32{0, 0, 2})
		old := trial.serving.sessions[1]
		definition, ok := trial.serving.activity.policy.gameDefinition()
		if !ok {
			t.Fatal("registered definition missing")
		}
		definition.ActivityHash = dreadPatrolSelection.ActivityHash
		reopened, err := game.OpenDefinition(trial.serving.ctx, trial.serving.activity.id, trial.serving.activity.owner, definition, trial.serving.main.server.Store)
		if err != nil || reopened.Snapshot().State["musicHuntCombatEarned"] != true {
			t.Fatal("persistent VM lost earned arena admission", err)
		}
		trial.serving.activity.game = reopened
		old.closed.Store(true)
		replacement, _ := admitGeneratedMissionForTest(t, trial.serving.main, t.Name()+"/replacement", dreadPatrolSelection, 5678)
		defer replacement.selectedCore.Publication.stop()
		if replacement.selectedCore == old.selectedCore || !replacement.selectedCore.ResumedMission {
			t.Fatal("new primary core did not transfer same-activity retained authority")
		}
		body, err := replacement.selectedCore.buildDestinationSensorSnapshot(128, true, true)
		if err != nil {
			t.Fatal(err)
		}
		records, err := readInitialSensorRecords(body)
		if err != nil {
			t.Fatal(err)
		}
		music, err := readMusicSensorRecord(records[dreadAVMusicKeys[2]])
		if err != nil || !reflect.DeepEqual(music.Arguments, []uint32{2}) {
			t.Fatal("replacement constructor lost exact native music vector", music, err)
		}
	})
	synctest.Test(t, func(t *testing.T) {
		trial := newDreadAVMissionTrial(t)
		trial.reachHunt()
		trial.send("combat.report", map[string]any{"kind": "death", "solo": true, "checkpointWipe": true})
		trial.send("strike.checkpoint.retry", map[string]any{"epoch": trial.serving.activity.game.Snapshot().State["sceneEpoch"].(float64) + 1})
		trial.music([3]uint32{0, 0, 1})
		trial.huntArena()
		trial.music([3]uint32{0, 0, 2})
		trial.scene("souls", 72)
		trial.music([3]uint32{0, 0, 1})
		trial.scene("trench", 128)
		trial.music([3]uint32{0, 0, 1})
		trial.huntArena()
		trial.music([3]uint32{0, 0, 2})
	})
}

func TestDreadPatrolAVArenaRearmRejectsEarlyStaleAndUnacceptedReports(t *testing.T) {
	for _, negative := range []string{"unwritten", "unaccepted", "old-load", "old-challenge", "foreign-selection", "transient"} {
		t.Run(negative, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				trial := newDreadAVMissionTrial(t)
				trial.prepareHunt()
				if negative == "unwritten" {
					cutoff := trial.serving.activity.game.Snapshot().State
					trial.serving = newRetailPresentationTrial(t, retailPresentationOptions{Kind: "dread-patrol", Selection: dreadPatrolSelection, Scenes: map[int]int32{1: 128},
						CutoffState: cutoff, CutoffEvidence: []string{"Earned beacon2/travel state at arena admission; fresh native constructor has only monitor challenge0."}})
					session := trial.serving.sessions[1]
					clock := session.restorationWire().sensorClock()
					admitStrikePresentationSceneForTest(t, session)
					session.restorationWire().restoreSensorClock(clock)
				}
				session := trial.serving.sessions[1]
				core := session.selectedCore
				epoch := session.restorationWire().sensorEpoch
				revision := int32(trial.serving.activity.game.Snapshot().State["scoutRevision"].(float64))
				sense := PlayerMonitorSense{AnyMatched: true, AllMatched: true, MatchedCount: 1, Unknown08: revision}
				feedback := true
				switch negative {
				case "unwritten":
					// Constructor0 never arms an attempt. Stage the script's actual
					// current challenge behind a failed immutable writer plan.
					state := trial.serving.activity.game.Snapshot().State
					trial.serving.connections[1].fail.Store(true)
					command := game.Command{ID: "dread-av/failed-arena-rearm", Type: "encounter.activate", Objective: "current"}
					if err := trial.serving.activity.policy.Mission.Project(trial.serving.ctx, trial.serving.activity, command, state); err == nil {
						t.Fatal("actual arena rearm write unexpectedly succeeded")
					}
					trial.serving.connections[1].fail.Store(false)
					request := dreadAVNativeMonitorRequest(t, session, dreadPatrolHuntMusicMonitorKey, epoch, sense)
					if _, err := session.destinationCoreSensorFeedback(request); err != nil {
						t.Fatal(err)
					}
					update, err := DecodeStorySense(request.Body)
					if err != nil || trial.serving.activity.dreadPatrolMonitorEvent(session, update) != nil {
						t.Fatal("prepared unwritten arena challenge admitted occupancy", err)
					}
					if err := trial.serving.activity.policy.Mission.Project(trial.serving.ctx, trial.serving.activity, command, state); err != nil {
						t.Fatal("retry same immutable arena write", err)
					}
					trial.huntArena()
					trial.music([3]uint32{0, 0, 2})
					return
				case "unaccepted":
					feedback = false
				case "old-load":
					epoch--
				case "old-challenge":
					sense.Unknown08--
				case "foreign-selection":
					core.Selection = shadowCallSelection
				}
				observations := []PlayerMonitorSense{sense}
				if negative == "transient" {
					observations = append(observations, PlayerMonitorSense{AllMatched: true, Unknown08: revision})
				}
				dreadAVInput(t, trial.serving, dreadAVNativeMonitorRequest(t, session, dreadPatrolHuntMusicMonitorKey, epoch, observations...), feedback)
				if trial.serving.activity.game.Snapshot().State["musicHuntCombatEarned"] == true {
					t.Fatal("unsafe arena input earned combat music", negative)
				}
			})
		})
	}
	synctest.Test(t, func(t *testing.T) {
		trial := newDreadAVMissionTrial(t)
		trial.prepareHunt()
		session := trial.serving.sessions[1]
		revision := session.selectedCore.MissionAuthority[dreadPatrolHuntMusicMonitorKey].(PlayerMonitorState).Unknown08
		// Already-inside occupancy may precede challenge re-arm. A fresh echo
		// of the published challenge suffices; no exit/reentry prerequisite.
		early := dreadAVNativeMonitorRequest(t, session, dreadPatrolHuntMusicMonitorKey, session.restorationWire().sensorEpoch,
			PlayerMonitorSense{AnyMatched: true, AllMatched: true, MatchedCount: 1, Unknown08: 0})
		dreadAVInput(t, trial.serving, early, true)
		trial.music([3]uint32{0, 0, 1})
		trial.serving.connections[1].fail.Store(true)
		if err := trial.serving.activity.projectStoryCommands(trial.serving.ctx, "dread-av/unrelated-hunt-voice-stop",
			[]storySensorCommand{stopSequenceCommand(dreadPatrolMission, "plant2_core_phase.plant_beacon2._completion_sequence")}); err == nil {
			t.Fatal("unrelated voice write did not fail")
		}
		trial.serving.connections[1].fail.Store(false)
		request := dreadAVNativeMonitorRequest(t, session, dreadPatrolHuntMusicMonitorKey, session.restorationWire().sensorEpoch,
			PlayerMonitorSense{AnyMatched: true, AllMatched: true, MatchedCount: 1, Unknown08: revision})
		if _, err := session.destinationCoreSensorFeedback(request); err != nil {
			t.Fatal(err)
		}
		a := trial.serving.activity
		if err := a.input(trial.serving.ctx, session, request); !errors.Is(err, errStoryStreamPending) {
			t.Fatal("unrelated pending publication lost its delivery error", err)
		}
		if a.game.Snapshot().State["musicHuntCombatEarned"] != true {
			t.Fatal("qualified already-inside arena event was not durably dispatched while delivery waits")
		}
		if err := a.projectStoryCommands(trial.serving.ctx, "dread-av/unrelated-hunt-voice-stop", nil); err != nil {
			t.Fatal("retry exact immutable unrelated voice write", err)
		}
		if err := a.drain(trial.serving.ctx); err != nil {
			t.Fatal("deliver durably earned arena music after pending write", err)
		}
		trial.music([3]uint32{0, 0, 2})
	})
}

func TestDreadPatrolAVFreshArrivalAndFiniteEndingDoNotReplayFromLegacy(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newDreadAVMissionTrial(t)
		arrival := StorySensorKey{dreadPatrolMission, 5, 6}
		started := trial.serving.sessions[1].selectedCore.MissionAuthority[arrival].(SequenceSensorState)
		trial.send("strike.observation.restarted", nil)
		trial.scene("hull", 8)
		trial.music([3]uint32{1, 0, 0})
		retained := trial.serving.sessions[1].selectedCore.MissionAuthority[arrival].(SequenceSensorState)
		if started.StartTick != retained.StartTick {
			t.Fatal("observer restoration replayed arrival speech")
		}
		trial.scene("mausoleum", 152)
		trial.music([3]uint32{})
		trial.scene("hull", 8)
		trial.music([3]uint32{})
	})
	for _, completed := range []bool{false, true} {
		t.Run(fmt.Sprint(completed), func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				state := map[string]any{"ready": true, "scene": "", "sceneEpoch": 2, "observationEpoch": 2, "phase": "mission_complete", "completed": completed,
					"beacons": []any{completed, completed, completed}, "huntGroup": float64(3),
					"presentationArrivalPending": nil, "musicIntroActive": nil, "musicRaceEndingEarned": nil, "musicHuntEndingEarned": nil,
					"musicHuntCombatEarned": nil, "musicOwner": nil, "musicMask": nil}
				serving := newRetailPresentationTrial(t, retailPresentationOptions{Kind: "dread-patrol", Selection: dreadPatrolSelection, Scenes: map[int]int32{1: 8},
					CutoffState: state, CutoffEvidence: []string{"Explicit legacy snapshot omits new arrival/ending presentation-earned flags."}})
				trial := &dreadAVMissionTrial{t: t, serving: serving}
				trial.scene("hull", 8)
				trial.music([3]uint32{})
				for _, row := range serving.Observations() {
					if row.Key == (StorySensorKey{dreadPatrolMission, 5, 6}) && row.State.Marker != SequenceStoppedMarker {
						t.Fatal("legacy snapshot earned historical landing dialogue")
					}
				}
			})
		})
	}
}

func TestDreadPatrolAVScoutResumeRetainsSurvivorAndColdAllocatesButCommittedRetryReplaces(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newDreadAVMissionTrial(t)
		trial.beacon(0)
		session := trial.serving.sessions[1]
		if session.restorationWire().sensorEpoch != 0 {
			t.Fatal("independent quota helper below declares packet load0")
		}
		keys := []StorySensorKey{{dreadPatrolHullPopulation, 1, 32}, {dreadPatrolHullPopulation, 1, 59}}
		prior := make([]SquadSensorState, len(keys))
		for index, key := range keys {
			prior[index] = session.selectedCore.MissionAuthority[key].(SquadSensorState)
			if prior[index].Generation == nil || prior[index].SpawnSeed == nil || !dreadPatrolScoutHasDemand(prior[index]) {
				t.Fatal("fresh finite scouting group absent", key)
			}
			consumed := int32(0)
			if index == 0 {
				consumed = 1
			}
			body := queensRansomHydraQuotaRequest(t, key, *prior[index].Generation, uint32(200+index), []int32{consumed})
			dreadAVInput(t, trial.serving, NewSelectedAccountRequest(session.serviceToken, SAKind06, body, 0), true)
		}
		state := trial.serving.activity.game.Snapshot().State
		clears := state["scoutClears"].(map[string]any)
		if clears["scout:sp_enc_ca_plateau_e._squad[0]"] != true || clears["scout:sp_enc_hi_harass_a._squad[0]"] == true {
			t.Fatal("native whole-group exhaustion did not preserve independent clear", clears)
		}
		trial.send("strike.observation.restarted", nil)
		trial.scene("hull", 8)
		after := session.selectedCore.MissionAuthority[keys[1]].(SquadSensorState)
		if after.Generation == nil || *after.Generation != *prior[1].Generation || after.SpawnSeed == nil ||
			*after.SpawnSeed != *prior[1].SpawnSeed || !reflect.DeepEqual(after.DesiredMemberCounts, prior[1].DesiredMemberCounts) {
			t.Fatal("observer restore replaced surviving finite scout allocation", prior[1], after)
		}
		observed, ok := session.selectedCore.Senses[keys[1]].SquadState()
		if !ok || !reflect.DeepEqual(observed.ConsumedByTemplate, []int32{0}) {
			t.Fatal("surviving same-cohort cumulative native proof was discarded", observed)
		}
		retired := session.selectedCore.MissionAuthority[keys[0]].(SquadSensorState)
		if dreadPatrolScoutHasDemand(retired) {
			t.Fatal("completed scouting group replayed during observer restore")
		}
		cold := newRetailPresentationTrial(t, retailPresentationOptions{Kind: "dread-patrol", Selection: dreadPatrolSelection, Scenes: map[int]int32{1: 8},
			CutoffState: state, CutoffEvidence: []string{"One native whole scouting group is cleared; other source group retains positive finite demand. No native allocation is supplied to this cold core."}})
		coldTrial := &dreadAVMissionTrial{t: t, serving: cold}
		coldTrial.send("strike.observation.restarted", nil)
		coldTrial.scene("hull", 8)
		allocated := cold.sessions[1].selectedCore.MissionAuthority[keys[1]].(SquadSensorState)
		if allocated.Generation == nil || *allocated.Generation == 0 || allocated.SpawnSeed == nil || !dreadPatrolScoutHasDemand(allocated) ||
			dreadPatrolScoutHasDemand(cold.sessions[1].selectedCore.MissionAuthority[keys[0]].(SquadSensorState)) {
			t.Fatal("cold restore failed to allocate survivor or replayed completed group", allocated)
		}
		trial.send("combat.report", map[string]any{"kind": "death", "solo": true, "checkpointWipe": true})
		trial.send("strike.checkpoint.retry", map[string]any{"epoch": trial.serving.activity.game.Snapshot().State["sceneEpoch"].(float64) + 1})
		fresh := session.selectedCore.MissionAuthority[keys[1]].(SquadSensorState)
		if fresh.Generation == nil || *fresh.Generation == *after.Generation || fresh.SpawnSeed == nil ||
			*fresh.SpawnSeed == *after.SpawnSeed || !dreadPatrolScoutHasDemand(fresh) ||
			dreadPatrolScoutHasDemand(session.selectedCore.MissionAuthority[keys[0]].(SquadSensorState)) {
			t.Fatal("committed retry did not replace live scout while retaining completed group", after, fresh)
		}
	})
}
