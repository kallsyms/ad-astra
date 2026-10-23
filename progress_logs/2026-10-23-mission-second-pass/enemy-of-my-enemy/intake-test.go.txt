package bap

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"reflect"
	"testing"
	"testing/synctest"
)

// The prefix is an earned registered-script cutoff, not a retail capture.
// All three statue scans below use native F63 ingress and successful writers.
func enemySecondPassStatueCutoff(t *testing.T) map[string]any {
	t.Helper()
	trial := newEarnedCheckpointTrial(t, enemyOfMyEnemyDefinition(), enemyOfMyEnemySpec())
	trial.send("strike.scene.ready", map[string]any{"id": "hull"})
	for _, name := range []string{"sq_cabal_initial_center", "sq_cabal_initial_left", "sq_cabal_initial_right"} {
		trial.send("strike.squad", map[string]any{"name": name, "generation": 4,
			"authorityGeneration": 4, "quota": []int{1, 1}, "consumedByTemplate": []int{1, 1}})
	}
	trial.send("strike.scene.ready", map[string]any{"id": "hold"})
	trial.send("strike.squad", map[string]any{"name": "_sq_front_room_floor_fodder", "generation": 4,
		"authorityGeneration": 4, "quota": []int{1}, "consumedByTemplate": []int{1}})
	trial.send("strike.trigger", map[string]any{"name": "terminal-fight"})
	trial.send("strike.squad", map[string]any{"name": "_sq_final_room_terminal_core", "generation": 4,
		"authorityGeneration": 4, "quota": []int{1, 1}, "consumedByTemplate": []int{1, 1}})
	revision := trial.runtime.Snapshot().State["scanRevision"]
	trial.send("strike.ghost-link", map[string]any{"name": "terminal", "authorityRevision": revision,
		"restartRevision": revision, "scanning": false, "normalizedProgress": 1})
	trial.send("strike.scene.ready", map[string]any{"id": "mausoleum"})
	trial.send("strike.trigger", map[string]any{"name": "wall"})
	trial.send("strike.trigger", map[string]any{"name": "gate"})
	state := trial.runtime.Snapshot().State
	if state["phase"] != "first-statue" || state["terminalScanned"] != true {
		t.Fatal("registered prefix did not earn the statue cutoff", state)
	}
	return state
}

func TestEnemyOfMyEnemySecondPassFinalStatueResponse(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newEnemyOfMyEnemyAVServing(t, enemySecondPassStatueCutoff(t), 152)
		trial.resume(t, 152, "mausoleum")
		core := trial.sessions[1].selectedCore
		musicKey := StorySensorKey{enemyOfMyEnemyMission, 11, 4}
		music := core.MissionAuthority[musicKey]
		finalKey := StorySensorKey{enemyOfMyEnemyNarrative, 5, 16}
		oldKey := StorySensorKey{enemyOfMyEnemyNarrative, 5, 15}
		starts := func(key StorySensorKey) int {
			n := 0
			for _, row := range trial.Observations() {
				if row.Key == key && !row.Refresh && row.State.Marker == 0 {
					n++
				}
			}
			return n
		}
		var inputs []map[string]any
		scan := func(label string, key StorySensorKey, revision int32, progress float32) {
			t.Helper()
			trial.serial++
			body := saberShoreSenseBody(key, uint32(40000+trial.serial), revision, progress)
			inputs = append(inputs, map[string]any{"id": label, "key": fmt.Sprint(key), "body_hex": hex.EncodeToString(body)})
			trial.input(t, NewSelectedAccountRequest([8]byte{}, SAKind06, body, 0))
		}
		key := func(name string) StorySensorKey {
			return earnedCheckpointSensor(t, "enemy-of-my-enemy", enemyOfMyEnemyWall, name, 63)
		}
		revision := func(k StorySensorKey) int32 {
			return core.MissionAuthority[k].(GhostLinkState).RestartRevision
		}
		first, second, third := key("gl_first_statue"), key("gl_statues[0]"), key("gl_statues[1]")
		scan("first", first, revision(first), 1.05)
		scan("second", second, revision(second), 1.05)
		if starts(finalKey) != 0 || trial.activity.game.Snapshot().State["phase"] != "other-statues" {
			t.Fatal("final response preceded three earned distinct scans")
		}
		scan("duplicate-second", second, revision(second), 1.05)
		scan("partial-third", third, revision(third), 0.5)
		scan("foreign-revision-third", third, revision(third)+1, 1.05)
		state := trial.activity.game.Snapshot().State
		if state["phase"] != "other-statues" || len(state["otherStatuesScanned"].(map[string]any)) != 1 || starts(finalKey) != 0 {
			t.Fatal("duplicate, partial or foreign-revision scan earned final response", state)
		}
		scan("third", third, revision(third), 1.05)
		after := trial.activity.game.Snapshot().State
		if after["phase"] != "approach" || after["firstStatueScanned"] != true || len(after["otherStatuesScanned"].(map[string]any)) != 2 ||
			after["terminalScanned"] != true || after["containmentCleared"] == true || after["echoDead"] == true {
			t.Fatal("final response changed earned scan/rupture/Echo progression", after)
		}
		if !reflect.DeepEqual(music, core.MissionAuthority[musicKey]) {
			t.Fatal("final statue response changed native music intent")
		}
		finalStarts, oldStarts := starts(finalKey), starts(oldKey)
		if finalStarts != 1 || oldStarts != 0 {
			t.Errorf("ordinary final scan selected wrong source response: final16=%d old15=%d", finalStarts, oldStarts)
		}
		scan("duplicate-third", third, revision(third), 1.05)
		trial.resume(t, 152, "mausoleum")
		if starts(finalKey) != finalStarts || starts(oldKey) != oldStarts {
			t.Fatal("duplicate scan or observer restoration replayed finite scan response")
		}
		cold := newEnemyOfMyEnemyAVServing(t, after, 152)
		cold.resume(t, 152, "mausoleum")
		for _, row := range cold.Observations() {
			if !row.Refresh && (row.Key == finalKey || row.Key == oldKey) && row.State.Marker == 0 {
				t.Fatal("saved approach checkpoint manufactured historical scan speech")
			}
		}
		body, err := json.Marshal(map[string]any{"inputs": inputs, "after_final_scan": after,
			"final16_starts": finalStarts, "old15_starts": oldStarts,
			"writer": trial.Observations(), "music_writer": trial.MusicObservations()})
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("D1_ENEMY_SECOND_STATUE_JSON=%s", body)
	})
}
