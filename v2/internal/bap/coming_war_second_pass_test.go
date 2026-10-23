package bap

import (
	"encoding/hex"
	"encoding/json"
	"testing"
	"testing/synctest"
)

// These generated C06 inputs use the independently recovered F2 schema and
// Coming War's actual published actor identity. They are contract stimuli,
// not a recording or a measurement of physical travel/combat time.
func TestComingWarSecondPassEngagementMusicActualIngress(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newComingWarAVServing(t)
		trial.send(t, "activity.ready", nil)
		trial.scene(t, 24, "impactsite")
		trial.trigger(t, StorySensorKey{comingWarMission, 29, 26}, false)
		trial.scene(t, 8, "base")
		// No artificial driver delay separates these valid source inputs.
		// The F5 assets retain their own spatial prerequisites and delays.
		for _, key := range []StorySensorKey{
			{comingWarBase, 29, 55},
			{comingWarBase, 29, 67},
			{comingWarMission, 29, 27},
			{comingWarMission, 29, 28},
		} {
			trial.trigger(t, key, false)
		}
		trial.music(t, 16)
		primary := trial.sessions[1]
		key := StorySensorKey{comingWarBase, 2, 6}
		actor, ok := primary.selectedCore.MissionAuthority[key].(ActorSensorState)
		if !ok || !actor.Enabled || actor.Generation == nil {
			t.Fatal("reveal did not publish the source-bound Syrok allocation", actor)
		}
		var inputs []map[string]any
		input := func(label string, generation uint32, body uint64, retired bool) {
			t.Helper()
			trial.serial++
			data := aKellRisingActorSense(t, key, generation, uint32(trial.serial+30000), body, retired)
			writeMSBUintBits(data, 0, 10, uint64(primary.restorationWire().sensorEpoch)<<1)
			request := NewSelectedAccountRequest(primary.serviceToken, SAKind06, data, 0)
			if _, err := primary.destinationCoreSensorFeedback(request); err != nil {
				t.Fatal(label, "native feedback admission", err)
			}
			trial.activity.mu.Lock()
			err := trial.activity.input(trial.ctx, primary, request)
			trial.activity.mu.Unlock()
			if err != nil {
				t.Fatal(label, "registered activity input", err)
			}
			inputs = append(inputs, map[string]any{"id": label, "body_hex": hex.EncodeToString(data),
				"generation": generation, "body": body, "retired": retired,
				"music_stage": trial.activity.game.Snapshot().State["musicStage"]})
		}
		input("full-unbound-getter", *actor.Generation, 15, false)
		trial.music(t, 16)
		input("foreign-generation-damage", *actor.Generation+1, 8, false)
		trial.music(t, 16)
		input("retired-positive-getter", *actor.Generation, 8, true)
		trial.music(t, 16)
		input("current-live-damage-witness", *actor.Generation, 8, false)
		trial.music(t, 32)
		input("repeat-current-live-damage", *actor.Generation, 8, false)
		trial.music(t, 32)
		starts := 0
		for _, row := range trial.MusicObservations() {
			if !row.Refresh && row.Key == (StorySensorKey{comingWarDialogue, 11, 16}) &&
				len(row.State.Arguments) == 1 && row.State.Arguments[0] == 32 {
				starts++
			}
		}
		if starts != 1 {
			t.Fatal("qualified engagement did not produce exactly one successful music update", starts)
		}
		receipt, err := json.Marshal(map[string]any{
			"runtime_kind": "registered_coming_war_actual_c06_and_selected_writer",
			"inputs":       inputs, "presentation_writer": trial.Observations(), "music_writer": trial.MusicObservations(),
			"limits": []string{"Generated schema inputs are not original retail Coming War packets",
				"No elapsed driver delay establishes physical route or audible sequence overlap",
				"F11 allowed choices and successful writer output do not establish native playlist audibility"},
		})
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("D1_COMING_WAR_SECOND_PASS_JSON=%s", receipt)
	})
}
