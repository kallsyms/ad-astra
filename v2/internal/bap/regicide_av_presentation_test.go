package bap

import (
	"errors"
	"io"
	"reflect"
	"slices"
	"testing"
	"testing/synctest"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

var regicideAVMusic = StorySensorKey{regicideSpawn, 11, 47}

func (trial *regicideAVTrial) music(mask uint32) {
	trial.t.Helper()
	rows := trial.serving.MusicObservations()
	for i := len(rows) - 1; i >= 0; i-- {
		if rows[i].Key == regicideAVMusic {
			if !slices.Equal(rows[i].State.Arguments, []uint32{mask}) {
				trial.t.Fatal("actual selected writer music differs", rows[i], mask)
			}
			return
		}
	}
	trial.t.Fatal("actual writer omitted complete Regicide F11 vector", mask)
}

func (trial *regicideAVTrial) boss(id string) ActorSensorState {
	trial.t.Helper()
	for _, actor := range regicideActors {
		if actor.ID == id {
			state, ok := trial.serving.sessions[1].selectedCore.MissionAuthority[StorySensorKey{actor.Registry, 2, actor.SquadIndex + 1}].(ActorSensorState)
			if !ok || state.Generation == nil {
				trial.t.Fatal("missing source actor authority", id)
			}
			return state
		}
	}
	trial.t.Fatal("unknown Regicide source actor", id)
	return ActorSensorState{}
}

func (trial *regicideAVTrial) oryx() {
	trial.t.Helper()
	trial.henchmen()
	trial.kill("taaun")
	trial.kill("baxx")
	trial.trigger("tower-enter")
	trial.scene("trenchway", 128)
	trial.trigger("bridge")
	trial.trigger("orb-arrival")
	trial.scene("altar", 104)
	trial.trigger("oryx-line")
}

func TestRegicideAVSourceRouteDialogueAndStagedNativeBaxx(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newRegicideAVTrial(t)
		trial.music(1)
		trial.henchmen()
		trial.music(256)
		before := trial.boss("taaun")
		if !before.Enabled || trial.boss("baxx").Enabled {
			t.Fatal("the source reinforcement was allocated before Ta'aun damage")
		}
		// An unreleased actor cannot bank a terminal for a future allocation.
		request := firewallAVNativeTerminal(t, trial.terminal, 0x418cb112, 0xce573cc0, 11001)
		request.ServiceToken = trial.serving.sessions[1].serviceToken
		trial.input(request)
		trial.actor("taaun", 14, false)
		trial.actor("taaun", 10, false)
		trial.music(256)
		if trial.boss("baxx").Enabled {
			t.Fatal("above-threshold current damage released Baxx")
		}
		trial.actor("taaun", 9, false)
		trial.music(512)
		after := trial.boss("taaun")
		if !trial.boss("baxx").Enabled || *after.Generation != *before.Generation {
			t.Fatal("Baxx release restarted the surviving Ta'aun allocation", before, after)
		}
		if dead, _ := trial.serving.activity.game.Snapshot().State["henchmenDead"].(map[string]any); dead["baxx"] == true {
			t.Fatal("an earlier unreleased Baxx terminal was borrowed")
		}
		var voices []int
		starts := map[StorySensorKey]int32{}
		for _, row := range trial.serving.Observations() {
			if row.Key.Key == regicideSpawn && row.Key.Variant == 5 && row.State.Marker == 0 && !row.Refresh {
				if start, seen := starts[row.Key]; seen {
					if row.State.StartTick != start {
						t.Fatal("natural portal constructor restarted finite speech", row)
					}
					continue
				}
				starts[row.Key] = row.State.StartTick
				voices = append(voices, row.Key.Index)
			}
		}
		if !slices.Equal(voices, []int{0, 1, 2, 3, 6, 8}) {
			t.Fatal("route-specific source voices differ or duplicate", voices)
		}
	})
}

func TestRegicideAVAsylumAttentionPrecedesAnyDoorCohortClear(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newRegicideAVTrial(t)
		trial.scene("mausoleum", 152)
		trial.trigger("wall-arrival")
		trial.trigger("wall-enter")
		trial.scene("founts", 0)
		trial.scene("asylum", 136)
		mark := trial.serving.Mark()
		trial.trigger("tower-arrival")
		if trial.serving.activity.game.Snapshot().State["phase"] != "asylum" || trial.serving.activity.game.Snapshot().State["asylumCleared"] == true {
			t.Fatal("Asylum arrival requires its own current event, not the later clear")
		}
		found := false
		for _, row := range trial.serving.Observations()[mark:] {
			if row.Key == (StorySensorKey{regicideSpawn, 5, 6}) && row.State.Marker == 0 {
				found = true
			}
		}
		if !found {
			t.Fatal("source attention line was withheld until the wrong later door-clear event")
		}
	})
}

func TestRegicideAVDamageNeedsPublishedCurrentPositiveLifetime(t *testing.T) {
	for _, invalid := range []string{"old-generation", "zero-generation", "retired-zero", "unpublished"} {
		t.Run(invalid, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				trial := newRegicideAVTrial(t)
				trial.henchmen()
				session := trial.serving.sessions[1]
				core := session.selectedCore
				state := trial.boss("taaun")
				generation, body, retired := *state.Generation, uint64(9), false
				switch invalid {
				case "old-generation":
					generation++
				case "zero-generation":
					generation = 0
				case "retired-zero":
					body, retired = 0, true
				case "unpublished":
					core.Published = false
				}
				payload := aKellRisingActorSense(t, StorySensorKey{regicideTower, 2, 15}, generation, 8001, body, retired)
				if invalid == "unpublished" {
					writeMSBUintBits(payload, 0, 10, uint64(session.restorationWire().sensorEpoch)<<1)
					if _, err := session.destinationCoreSensorFeedback(NewSelectedAccountRequest(session.serviceToken, SAKind06, payload, 0)); err == nil {
						t.Fatal("unpublished selected receiver accepted vitality")
					}
				} else {
					trial.c06(payload)
				}
				if trial.serving.activity.game.Snapshot().State["baxxReleased"] == true || trial.boss("baxx").Enabled {
					t.Fatal("invalid damage released a future boss", invalid)
				}
			})
		})
	}
}

func TestRegicideAVFailedBaxxPublicationRetriesFrozenAllocation(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newRegicideAVTrial(t)
		trial.henchmen()
		trial.actor("taaun", 14, false)
		session := trial.serving.sessions[1]
		activity := trial.serving.activity
		key := StorySensorKey{regicideTower, 2, 17}
		taaun := trial.boss("taaun")
		body := aKellRisingActorSense(t, StorySensorKey{regicideTower, 2, 15}, *taaun.Generation, 9001, 9, false)
		writeMSBUintBits(body, 0, 10, uint64(session.restorationWire().sensorEpoch)<<1)
		request := NewSelectedAccountRequest(session.serviceToken, SAKind06, body, 0)
		if _, err := session.destinationCoreSensorFeedback(request); err != nil {
			t.Fatal(err)
		}
		trial.serving.connections[1].fail.Store(true)
		activity.mu.Lock()
		err := activity.input(trial.serving.ctx, session, request)
		activity.mu.Unlock()
		if !errors.Is(err, io.ErrClosedPipe) || len(activity.storyPending) == 0 || activity.game.Snapshot().State["baxxReleased"] != true {
			t.Fatal("failed actual write lost durable release or frozen plan", err)
		}
		published, ok := activity.publishedStrikeCaptureAuthority(session, session.selectedCore, key).(ActorSensorState)
		if !ok || published.Enabled {
			t.Fatal("prepared reinforcement was reported as published", published)
		}
		prepared := trial.boss("baxx")
		trial.serving.connections[1].fail.Store(false)
		trial.drain()
		trial.music(512)
		delivered := trial.boss("baxx")
		if !delivered.Enabled || *delivered.Generation != *prepared.Generation ||
			*trial.boss("taaun").Generation != *taaun.Generation {
			t.Fatal("frozen retry reallocated the pair", prepared, delivered)
		}
		trial.input(request)
		if *trial.boss("baxx").Generation != *delivered.Generation {
			t.Fatal("duplicate accepted damage allocated another reinforcement")
		}
	})
}

func TestRegicideAVLowQuarterMusicRequiresPositiveDamageAndKeepsGameplayGate(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newRegicideAVTrial(t)
		trial.oryx()
		trial.music(8192)
		trial.actor("oryx", 14, false)
		trial.actor("oryx", 0, true)
		trial.music(8192)
		if trial.serving.activity.game.Snapshot().State["musicMistEarned"] == true {
			t.Fatal("terminal/default zero invented the late music branch")
		}
		trial.actor("oryx", 4, false)
		trial.music(65536)
		if trial.serving.activity.game.Snapshot().State["phase"] != "oryx" || trial.serving.activity.game.Snapshot().State["completed"] == true {
			t.Fatal("presentation threshold became a mist/kill completion gate")
		}
		trial.serving.Refresh(t, 1)
		trial.music(65536)
	})
}

func TestRegicideAVMusicCancellationLegacyResumeAndCommittedRetry(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newRegicideAVTrial(t)
		trial.henchmen()
		trial.actor("taaun", 9, false)
		trial.music(512)
		beforeTaaun, beforeBaxx := trial.boss("taaun"), trial.boss("baxx")
		state := trial.serving.activity.game.Snapshot().State
		modern := map[string]any{"kind": "death", "solo": true, "checkpointWipe": true,
			"checkpointTarget": map[string]any{"scene": "asylum", "phase": "henchmen", "index": 136, "epoch": state["sceneEpoch"]}}
		mark := len(trial.serving.MusicObservations())
		trial.send("combat.report", modern)
		trial.send("player.respawned", map[string]any{"checkpointCancelled": true})
		trial.music(512)
		for _, row := range trial.serving.MusicObservations()[mark:] {
			if row.Key == regicideAVMusic && slices.Equal(row.State.Arguments, []uint32{0}) {
				t.Fatal("proposed/cancelled wipe released the current native handle")
			}
		}
		if !reflect.DeepEqual(beforeTaaun, trial.boss("taaun")) || !reflect.DeepEqual(beforeBaxx, trial.boss("baxx")) {
			t.Fatal("cancellation reset surviving allocations")
		}
		trial.send("combat.report", map[string]any{"kind": "death", "solo": true})
		trial.music(0)
		trial.send("player.respawned", map[string]any{"checkpointCancelled": true, "epoch": -1})
		trial.music(0)
		trial.send("player.respawned", map[string]any{"checkpointCancelled": true})
		trial.music(512)
		trial.send("combat.report", modern)
		state = trial.serving.activity.game.Snapshot().State
		mark = len(trial.serving.MusicObservations())
		trial.send("strike.checkpoint.retry", map[string]any{"epoch": state["sceneEpoch"].(float64) + 1})
		var masks []uint32
		var headers []uint32
		for _, row := range trial.serving.MusicObservations()[mark:] {
			if row.Key == regicideAVMusic && !row.Refresh {
				masks = append(masks, row.State.Arguments[0])
				headers = append(headers, row.Header)
			}
		}
		if !slices.Equal(masks, []uint32{0, 256}) || len(headers) != 2 || headers[1] <= headers[0] || trial.boss("baxx").Enabled {
			t.Fatal("committed retry did not publish release before fresh Ta'aun-only encounter", masks, headers)
		}
		trial.actor("taaun", 9, false)
		trial.music(512)
	})
}

func TestRegicideAVReplacementRetainsVectorAndFiniteArrivalCannotReplay(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newRegicideAVTrial(t)
		trial.oryx()
		trial.actor("oryx", 4, false)
		trial.music(65536)
		old := trial.serving.sessions[1]
		definition, ok := trial.serving.activity.policy.gameDefinition()
		if !ok {
			t.Fatal("registered definition absent")
		}
		definition.ActivityHash = regicideSelection.ActivityHash
		reopened, err := game.OpenDefinition(trial.serving.ctx, trial.serving.activity.id, trial.serving.activity.owner, definition, trial.serving.main.server.Store)
		if err != nil || reopened.Snapshot().State["musicMistEarned"] != true {
			t.Fatal("earned presentation state did not persist", err)
		}
		trial.serving.activity.game = reopened
		old.closed.Store(true)
		replacement, _ := admitGeneratedMissionForTest(t, trial.serving.main, t.Name()+"/replacement", regicideSelection, 5678)
		defer replacement.selectedCore.Publication.stop()
		if replacement.selectedCore == old.selectedCore || !replacement.selectedCore.ResumedMission {
			t.Fatal("did not exercise real same-activity new-core restoration")
		}
		body, err := replacement.selectedCore.buildDestinationSensorSnapshot(104, true, true)
		if err != nil {
			t.Fatal(err)
		}
		records, err := readInitialSensorRecords(body)
		if err != nil {
			t.Fatal(err)
		}
		music, err := readMusicSensorRecord(records[regicideAVMusic])
		if err != nil || !slices.Equal(music.Arguments, []uint32{65536}) {
			t.Fatal("new core lost complete earned music vector", music, err)
		}
	})
	synctest.Test(t, func(t *testing.T) {
		trial := newRegicideAVTrial(t)
		trial.music(1)
		trial.scene("route-2", 16)
		trial.music(0)
		mark := trial.serving.Mark()
		trial.scene("hull", 8)
		trial.music(0)
		trial.serving.AssertNone(t, mark, StorySensorKey{regicideSpawn, 5, 0})
	})
}
