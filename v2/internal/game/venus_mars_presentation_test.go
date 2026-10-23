package game_test

import (
	"encoding/json"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func venusMarsCueCount(run *game.Instance, cue string) int {
	count := 0
	for _, command := range run.Snapshot().Pending {
		if command.Type == "encounter.activate" && command.Objective == "presentation/"+cue {
			count++
		}
	}
	return count
}

// Each preparation follows the existing ordinary input contract. Re-entering
// the same earned scene restores gameplay without issuing a second narrative.
func TestVenusMarsPresentationAcceptedEventsSurviveObservationRestart(t *testing.T) {
	trials := []struct {
		name    string
		cue     string
		prepare func(*testing.T) (*game.Instance, func(string, map[string]any))
	}{
		{"stranger", "md_vn01_010_60", func(t *testing.T) (*game.Instance, func(string, map[string]any)) {
			trial := newStrangerTrial(t)
			trial.send("activity.ready", nil)
			trial.send("strike.scene.ready", map[string]any{"id": "coast"})
			trial.send("strike.interaction", map[string]any{"name": "sensor_1"})
			return trial.run, trial.send
		}},
		{"ishtar", "seq_vn02_010_s024", func(t *testing.T) (*game.Instance, func(string, map[string]any)) {
			trial := newIshtarTrial(t)
			trial.send("activity.ready", nil)
			trial.send("strike.scene.ready", map[string]any{"id": "cliffs"})
			trial.clearCyclops()
			trial.send("strike.pickup", map[string]any{"name": "core_pickup", "trusted": true,
				"target": uint32(0x8c52c41d), "mapBubble": 10, "serial": 1})
			return trial.run, trial.send
		}},
		{"archive", "seq_vn05_020_s040", archiveVaultTrial},
		{"scourge", "md_vn06_010_50", scourgeBoardingTrial},
		{"gate-lord", "md_vn07_010_40", gateLordScanTrial},
		{"exclusion", "seq_dialog_checkpoint_console_complete", exclusionCheckpointTrial},
		{"buried-city", "seq_d_downtown_obj_s02", buriedOffice},
		{"gardens-spire", "seq_d_o1_s08", func(t *testing.T) (*game.Instance, func(string, map[string]any)) {
			run, send := spireTower(t)
			send("strike.interaction", map[string]any{"name": "tower"})
			return run, send
		}},
		{"rising-tide", "seq_d_bg_obj_s01", tideScan},
		{"black-garden", "seq_dialog_uppergarden_kill_complete", gardenLower},
		{"kell-rising", "tank_done_dialog", aKellRisingReachDock},
		{"silent-fang", "highway_enter_dialog", silentFangExterior},
		{"ruling-house", "servitor_b_done_dialog", rulingHouseReachBarons},
		{"wolves-gambit", "oracle_1_dialog", wolvesOracleTrial},
		{"queens-ransom", "grav_enter_dialog", queensRansomReachSkolas},
	}
	for _, trial := range trials {
		t.Run(trial.name, func(t *testing.T) {
			run, send := trial.prepare(t)
			if got := venusMarsCueCount(run, trial.cue); got != 1 {
				t.Fatalf("accepted event issued %d narrative commands, want 1", got)
			}
			scene := run.Snapshot().State["scene"]
			send("strike.observation.restarted", nil)
			send("activity.ready", nil)
			send("strike.scene.ready", map[string]any{"id": scene})
			if got := venusMarsCueCount(run, trial.cue); got != 1 {
				t.Fatalf("observation restoration reissued narrative: %d", got)
			}
		})
	}
}

func TestVenusMarsPresentationRejectsFutureAndStaleInteractions(t *testing.T) {
	run, send := exclusionBunkerTrial(t)
	for _, event := range []map[string]any{
		{"name": "control"},
		{"name": "vent", "observationEpoch": -1},
		{"name": "console"},
	} {
		send("strike.interaction", event)
	}
	if venusMarsCueCount(run, "seq_dialog_plains_vent_complete") != 0 ||
		venusMarsCueCount(run, "seq_dialog_plains_control_complete") != 0 ||
		venusMarsCueCount(run, "seq_dialog_checkpoint_console_complete") != 0 {
		t.Fatal("unearned interaction issued narrative")
	}
	send("strike.interaction", map[string]any{"name": "vent"})
	send("strike.interaction", map[string]any{"name": "vent"})
	send("strike.interaction", map[string]any{"name": "control"})
	send("strike.interaction", map[string]any{"name": "control"})
	if venusMarsCueCount(run, "seq_dialog_plains_vent_complete") != 1 ||
		venusMarsCueCount(run, "seq_dialog_plains_control_complete") != 1 {
		t.Fatal("accepted interactions lost or repeated narrative")
	}
}

func TestVenusMarsPresentationKeepsCaptureAndAscentWitnessesDistinct(t *testing.T) {
	run, send := queensRansomReachLift(t)
	queensRansomLiftAck(send, 1)
	// Source C7 waits on the beam atZ97..147. The earned console is a
	// nearby reconstructed anchor; native wait/seek does not guarantee a full
	// clip. The separate top trigger is atZ370 and owns C8 instead.
	if venusMarsCueCount(run, "grav_enter_dialog") != 1 || venusMarsCueCount(run, "jump_enter_dialog") != 0 {
		t.Fatal("earned console lost beam narrative or borrowed top arrival")
	}
	send("strike.scene.ready", map[string]any{"id": "terminus"})
	send("strike.trigger", map[string]any{"name": "ascend", "observationEpoch": -1})
	if venusMarsCueCount(run, "jump_enter_dialog") != 0 {
		t.Fatal("stale ascent issued top narrative")
	}
	send("strike.trigger", map[string]any{"name": "ascend"})
	if venusMarsCueCount(run, "jump_enter_dialog") != 1 || venusMarsCueCount(run, "grav_enter_dialog") != 1 {
		t.Fatal("top arrival lost C8 or replayed historical beam C7")
	}
	if venusMarsCueCount(run, "mission_done_dialog") != 0 {
		t.Fatal("ascent borrowed capture confirmation")
	}
}

func TestVenusMarsPresentationOracleClearNeedsAllSixCurrentObjects(t *testing.T) {
	run, send := wolvesOracleTrial(t)
	for index, name := range wolvesOracleNames {
		if venusMarsCueCount(run, "fallen_kill_dialog") != 0 {
			t.Fatal("narrative claimed Oracle success before the final current object", index)
		}
		wolvesObject(send, name, 1, nil)
	}
	wolvesObject(send, wolvesOracleNames[5], 2, nil)
	if venusMarsCueCount(run, "fallen_kill_dialog") != 1 {
		t.Fatal("six terminals did not issue exactly one clear narrative")
	}
}

func TestVenusMarsPresentationLegacyRestoreCannotInventLanding(t *testing.T) {
	trials := []struct {
		name       string
		startScene string
		definition func() game.Definition
		fresh      func(*testing.T) (*game.Instance, func(string, map[string]any))
		earned     func(*testing.T) (*game.Instance, func(string, map[string]any))
	}{
		{"kell-rising", "coves", game.AKellRisingDefinition, aKellRisingTrial, aKellRisingReachDock},
		{"silent-fang", "divide", game.SilentFangDefinition, silentFangTrial, silentFangExterior},
		{"ruling-house", "grottos", game.RulingHouseDefinition, rulingHouseTrial, rulingHouseReachBarons},
		{"wolves-gambit", "headlands", game.WolvesGambitDefinition, func(t *testing.T) (*game.Instance, func(string, map[string]any)) {
			run, send := authoredMissionTrial(t, game.WolvesGambitDefinition())
			send("activity.ready", nil)
			send("strike.scene.ready", map[string]any{"id": "headlands"})
			return run, send
		}, func(t *testing.T) (*game.Instance, func(string, map[string]any)) {
			run, send := authoredMissionTrial(t, game.WolvesGambitDefinition())
			send("activity.ready", nil)
			// Ordinary220 first admits Headlands. Ruins/Vault progression
			// follows that earned landing rather than inventing one in Ruins.
			send("strike.scene.ready", map[string]any{"id": "headlands"})
			send("strike.scene.ready", map[string]any{"id": "ruins"})
			send("strike.trigger", map[string]any{"name": "ruins-arrival"})
			send("strike.scene.ready", map[string]any{"id": "vault"})
			send("strike.trigger", map[string]any{"name": "vault-arrival"})
			send("strike.trigger", map[string]any{"name": "oracle-arrival"})
			for name, quota := range wolvesOpeningQuotas {
				wolvesClear(send, name, quota, nil)
			}
			if run.Snapshot().State["phase"] != "oracles" {
				t.Fatal("earned Wolves fixture did not reach the Oracle round")
			}
			return run, send
		}},
		{"queens-ransom", "ruins", game.QueensRansomDefinition, queensRansomTrial, queensRansomReachSkolas},
	}
	for _, trial := range trials {
		t.Run(trial.name, func(t *testing.T) {
			for _, stage := range []struct {
				name    string
				prepare func(*testing.T) (*game.Instance, func(string, map[string]any))
			}{{"initial-scene-restore", trial.fresh}, {"earned-return-to-start", trial.earned}} {
				t.Run(stage.name, func(t *testing.T) {
					run, _ := stage.prepare(t)
					if venusMarsCueCount(run, "landing_dialog") != 1 {
						t.Fatal("ordinary initial admission did not issue landing")
					}
					legacy := run.Snapshot()
					// Model an already acknowledged pre-presentation snapshot:
					// earned progression is retained but the new journal is absent.
					delete(legacy.State, "presentationCues")
					legacy.Pending = nil
					blob, err := json.Marshal(legacy)
					if err != nil {
						t.Fatal(err)
					}
					restored, err := game.OpenDefinition(t.Context(), legacy.ID, legacy.Owner, trial.definition(), &definitionStore{state: blob})
					if err != nil {
						t.Fatal(err)
					}
					if err := restored.Dispatch(t.Context(), game.Event{ID: "legacy/restart", Type: "strike.observation.restarted"}); err != nil {
						t.Fatal(err)
					}
					state := restored.Snapshot().State
					if err := restored.Dispatch(t.Context(), game.Event{ID: "legacy/admission", Type: "strike.scene.ready", Data: map[string]any{
						"id": trial.startScene, "epoch": state["sceneEpoch"], "observationEpoch": state["observationEpoch"],
					}}); err != nil {
						t.Fatal(err)
					}
					if venusMarsCueCount(restored, "landing_dialog") != 0 {
						t.Fatal("old restored/advanced state acquired a new landing")
					}
				})
			}
		})
	}
}
