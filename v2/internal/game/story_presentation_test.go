package game_test

import (
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func pendingCueCount(run *game.Instance, objective string) int {
	count := 0
	for _, cmd := range run.Snapshot().Pending {
		if cmd.Type == "encounter.activate" && cmd.Objective == objective {
			count++
		}
	}
	return count
}

func TestEarthMoonStoryPresentationCommands(t *testing.T) {
	t.Run("last-array", func(t *testing.T) {
		trial := newLastArrayPickupTrial(t)
		trial.pickup(1, map[string]any{"trusted": false})
		if pendingCueCount(trial.run, "presentation/pickup-1") != 0 {
			t.Fatal("untrusted pickup emitted presentation")
		}
		trial.pickup(1, nil)
		trial.pickup(1, nil)
		trial.send("strike.observation.restarted", nil)
		trial.send("strike.scene.ready", map[string]any{"id": "skywatch"})
		trial.pickup(2, nil)
		trial.pickup(3, nil)
		if pendingCueCount(trial.run, "presentation/station") != 0 {
			t.Fatal("station cue emitted before array arrival")
		}
		trial.send("strike.scene.ready", map[string]any{"id": "array"})
		for _, cue := range []string{"pickup-1", "pickup-2", "pickup-3", "station"} {
			if got := pendingCueCount(trial.run, "presentation/"+cue); got != 1 {
				t.Fatalf("presentation/%s=%d, want 1", cue, got)
			}
		}
		for _, cue := range []string{"startup-landing", "landing"} {
			if pendingCueCount(trial.run, "presentation/"+cue) != 0 {
				t.Fatal("script duplicated Go-owned startup landing cue", cue)
			}
		}
	})

	t.Run("worlds-grave", func(t *testing.T) {
		run, send := worldsGraveKeyTrial(t)
		worldsGravePickup(send, 17, nil)
		if pendingCueCount(run, "presentation/key") != 0 {
			t.Fatal("key cue emitted before Kranox terminal")
		}
		worldsGraveDestroy(send, "kranox", false)
		worldsGravePickup(send, 17, nil)
		send("strike.scene.ready", map[string]any{"id": "grave"})
		if pendingCueCount(run, "presentation/grave") != 0 {
			t.Fatal("grave cue emitted before objective volume")
		}
		send("strike.trigger", map[string]any{"name": "grave-objective"})
		send("strike.interaction", map[string]any{"name": "console", "epoch": -1})
		if pendingCueCount(run, "presentation/deploy") != 0 {
			t.Fatal("stale deploy emitted presentation")
		}
		send("strike.interaction", map[string]any{"name": "console"})
		send("strike.observation.restarted", nil)
		send("strike.scene.ready", map[string]any{"id": "grave"})
		for _, cue := range []string{"key", "grave", "deploy"} {
			if got := pendingCueCount(run, "presentation/"+cue); got != 1 {
				t.Fatalf("presentation/%s=%d, want 1", cue, got)
			}
		}
	})

	t.Run("chamber-of-night", func(t *testing.T) {
		run, send := chamberNightTrial(t)
		send("strike.interaction", map[string]any{"name": "crack-a", "epoch": -1})
		send("strike.interaction", map[string]any{"name": "crack-a"})
		send("strike.interaction", map[string]any{"name": "crack-a"})
		if pendingCueCount(run, "presentation/first-scan") != 1 || pendingCueCount(run, "presentation/scans-complete") != 0 {
			t.Fatal("first scan emitted wrong cues")
		}
		send("strike.interaction", map[string]any{"name": "crack-b"})
		send("strike.observation.restarted", nil)
		send("strike.scene.ready", map[string]any{"id": "hellmouth"})
		if pendingCueCount(run, "presentation/first-scan") != 1 || pendingCueCount(run, "presentation/scans-complete") != 1 {
			t.Fatal("scan cues missing or duplicated")
		}
	})

	t.Run("wakening", func(t *testing.T) {
		run, send := wakeningEarnWakers(t)
		send("strike.actor.cohort.dead", map[string]any{"id": "wakers", "trusted": false})
		if pendingCueCount(run, "presentation/crystal") != 0 {
			t.Fatal("untrusted wakers emitted crystal cue")
		}
		send("strike.actor.cohort.dead", map[string]any{"id": "wakers", "trusted": true})
		send("strike.observation.restarted", nil)
		send("strike.scene.ready", map[string]any{"id": "chamber"})
		if pendingCueCount(run, "presentation/crystal") != 1 || pendingCueCount(run, "presentation/finished") != 0 {
			t.Fatal("wakers crystal cue missing or duplicated")
		}
	})

	t.Run("siege-of-the-warmind", func(t *testing.T) {
		run, send := siegeWarmindTrial(t)
		siegeWarmindEarnConsole(t, run, send)
		siegeWarmindActor(send, "omnigul", 1, 0, true, nil)
		siegeWarmindActor(send, "omnigul", 2, 14, false, map[string]any{"epoch": -1})
		if pendingCueCount(run, "presentation/omnigul") != 0 {
			t.Fatal("retired or stale omnigul emitted cue")
		}
		siegeWarmindActor(send, "omnigul", 3, 14, false, nil)
		siegeWarmindActor(send, "omnigul", 4, 14, false, nil)
		if pendingCueCount(run, "presentation/omnigul") != 1 || pendingCueCount(run, "presentation/activate") != 1 {
			t.Fatal("omnigul or activate cue missing or duplicated")
		}
	})

	t.Run("fist-of-crota", func(t *testing.T) {
		run, send := fistCrotaTrial(t)
		send("strike.scene.ready", map[string]any{"id": "grotto"})
		send("strike.scene.ready", map[string]any{"id": "refinery"})
		fistCrotaClearRitual(send, nil)
		fistCrotaActor(send, "blade", 1, 14, false, nil)
		fistCrotaKill(send, "blade", 1)
		fistCrotaActor(send, "blade", 2, 0, true, nil)
		if pendingCueCount(run, "presentation/grotto") != 0 {
			t.Fatal("grotto cue emitted before entering grotto")
		}
		send("strike.scene.ready", map[string]any{"id": "grotto"})
		send("strike.observation.restarted", nil)
		send("strike.scene.ready", map[string]any{"id": "grotto"})
		if pendingCueCount(run, "presentation/grotto") != 1 {
			t.Fatal("grotto cue missing or duplicated")
		}

		bossRun, bossSend := fistCrotaBossTrial(t)
		fistCrotaActor(bossSend, "sardon", 1, 0, true, nil)
		if pendingCueCount(bossRun, "presentation/finished") != 0 {
			t.Fatal("unwitnessed sardon cleanup emitted finished")
		}
		fistCrotaActor(bossSend, "sardon", 2, 14, false, nil)
		fistCrotaKill(bossSend, "sardon", 2)
		fistCrotaActor(bossSend, "sardon", 3, 0, true, nil)
		if pendingCueCount(bossRun, "presentation/finished") != 1 {
			t.Fatal("sardon kill did not emit presentation/finished once")
		}
	})
}

func TestVenusMarsStoryPresentationCommands(t *testing.T) {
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
			if got := pendingCueCount(run, "presentation/"+trial.cue); got != 1 {
				t.Fatalf("presentation/%s=%d, want 1", trial.cue, got)
			}
			scene := run.Snapshot().State["scene"]
			send("strike.observation.restarted", nil)
			send("activity.ready", nil)
			send("strike.scene.ready", map[string]any{"id": scene})
			if got := pendingCueCount(run, "presentation/"+trial.cue); got != 1 {
				t.Fatalf("observation restart duplicated presentation/%s: %d", trial.cue, got)
			}
		})
	}

	t.Run("exclusion-rejects-stale-interactions", func(t *testing.T) {
		run, send := exclusionBunkerTrial(t)
		send("strike.interaction", map[string]any{"name": "control"})
		send("strike.interaction", map[string]any{"name": "vent", "observationEpoch": -1})
		if pendingCueCount(run, "presentation/seq_dialog_plains_vent_complete") != 0 ||
			pendingCueCount(run, "presentation/seq_dialog_plains_control_complete") != 0 {
			t.Fatal("stale or out-of-order interaction emitted cue")
		}
		send("strike.interaction", map[string]any{"name": "vent"})
		send("strike.interaction", map[string]any{"name": "control"})
		if pendingCueCount(run, "presentation/seq_dialog_plains_vent_complete") != 1 ||
			pendingCueCount(run, "presentation/seq_dialog_plains_control_complete") != 1 {
			t.Fatal("earned vent/control cues missing")
		}
	})

	t.Run("queens-ransom-lift-and-ascent", func(t *testing.T) {
		run, send := queensRansomReachLift(t)
		queensRansomLiftAck(send, 1)
		if pendingCueCount(run, "presentation/grav_enter_dialog") != 1 || pendingCueCount(run, "presentation/jump_enter_dialog") != 0 {
			t.Fatal("lift ack did not emit grav_enter_dialog alone")
		}
		send("strike.scene.ready", map[string]any{"id": "terminus"})
		send("strike.trigger", map[string]any{"name": "ascend", "observationEpoch": -1})
		send("strike.trigger", map[string]any{"name": "ascend"})
		if pendingCueCount(run, "presentation/jump_enter_dialog") != 1 || pendingCueCount(run, "presentation/mission_done_dialog") != 0 {
			t.Fatal("ascent did not emit jump_enter_dialog alone")
		}
	})

	t.Run("wolves-gambit-six-oracles", func(t *testing.T) {
		run, send := wolvesOracleTrial(t)
		for _, name := range wolvesOracleNames {
			if pendingCueCount(run, "presentation/fallen_kill_dialog") != 0 {
				t.Fatal("clear cue emitted before final oracle")
			}
			wolvesObject(send, name, 1, nil)
		}
		if pendingCueCount(run, "presentation/fallen_kill_dialog") != 1 {
			t.Fatal("sixth oracle did not emit fallen_kill_dialog once")
		}
	})
}

func TestTakenKingStoryAVCommands(t *testing.T) {
	t.Run("coming-war-outro-and-waves", func(t *testing.T) {
		h := openMission(t, game.ComingWarDefinition())
		h.dispatch("activity.created", nil)
		h.dispatch("strike.trigger", map[string]any{"name": "evacuation-bridge"})
		if h.hasCommand("encounter.activate", "presentation/cabal-evacuation") {
			t.Fatal("pre-ready trigger emitted Ghost speech")
		}
		h.dispatch("activity.ready", nil)
		h.dispatch("strike.scene.ready", map[string]any{"id": "impactsite"})
		h.dispatch("strike.trigger", map[string]any{"name": "evacuation-bridge"})
		h.dispatch("strike.trigger", map[string]any{"name": "enter-base"})
		h.dispatch("strike.scene.ready", map[string]any{"id": "base"})
		h.dispatch("strike.trigger", map[string]any{"name": "base-ceiling"})
		if h.hasCommand("encounter.activate", "presentation/louder-whispers") {
			t.Fatal("out-of-order trigger emitted louder-whispers")
		}
		h.dispatch("strike.trigger", map[string]any{"name": "base-elevator"})
		h.dispatch("strike.trigger", map[string]any{"name": "base-ceiling"})
		h.dispatch("strike.trigger", map[string]any{"name": "investigate"})
		h.dispatch("strike.trigger", map[string]any{"name": "reveal"})
		h.dispatch("strike.actor", map[string]any{"name": "syrok", "generation": 7, "authorityGeneration": 7, "bodyVitality": 8, "retired": false})
		h.dispatch("strike.actor.killed", map[string]any{"name": "syrok", "authorityGeneration": 7, "killed": true, "requiresDeathWitness": true})
		h.dispatch("strike.actor", map[string]any{"name": "syrok", "generation": 7, "authorityGeneration": 7, "bodyVitality": 0, "retired": false})
		for _, name := range []string{"arena-psions-left", "arena-psions-right"} {
			h.dispatch("strike.squad", map[string]any{"name": name, "generation": 4, "authorityGeneration": 4, "quota": []int{3}, "consumedByTemplate": []int{3}})
		}
		h.requirePhase("escape")
		h.dispatch("strike.scene.ready", map[string]any{"id": "airfield"})
		h.dispatch("strike.trigger", map[string]any{"name": "airfield"})
		h.dispatch("strike.trigger", map[string]any{"name": "airfield-upper"})
		h.dispatch("strike.trigger", map[string]any{"name": "airfield-upper"})
		if h.commandCount("encounter.activate", "airfield-upper") != 1 {
			t.Fatal("airfield-upper wave missing or duplicated")
		}
		h.drain()
		h.dispatch("strike.trigger", map[string]any{"name": "exfil"})
		outro := h.drain()
		if len(outro) < 2 || outro[len(outro)-1].Type != "cinematic.activate" || outro[len(outro)-2].Objective != "music/silent" {
			t.Fatalf("exfil did not emit music/silent before cinematic.activate: %+v", outro)
		}
	})

	t.Run("cayde-stash-climb-waves-and-ending", func(t *testing.T) {
		h := openMission(t, game.CaydeStashDefinition())
		h.dispatch("activity.created", nil)
		h.dispatch("activity.ready", nil)
		h.dispatch("strike.scene.ready", map[string]any{"id": "blast"})
		if h.commandCount("encounter.activate", "wave/blast-entry") != 1 {
			t.Fatal("blast-entry wave missing")
		}
		h.dispatch("strike.trigger", map[string]any{"name": "goto-ship"})
		h.dispatch("strike.scene.ready", map[string]any{"id": "lair"})
		h.dispatch("strike.trigger", map[string]any{"name": "lair-psions"})
		if h.commandCount("encounter.activate", "wave/lair-psions") != 1 {
			t.Fatal("lair-psions wave missing")
		}
		h.dispatch("strike.scene.ready", map[string]any{"id": "spire"})
		h.dispatch("strike.trigger", map[string]any{"name": "goto-ball"})
		h.dispatch("strike.squad", map[string]any{"name": "optional:elevator_squad", "authorityGeneration": 1, "generation": 1,
			"quota": []int{1, 1, 1, 1, 1, 1, 1}, "consumedByTemplate": []int{1, 1, 1, 1, 1, 1, 1}})
		rev := h.snapshot().State["liftRevision"]
		h.dispatch("cayde.lift.monitor", map[string]any{"name": "a:bottom", "revision": rev, "count": 1})
		h.dispatch("cayde.lift.monitor", map[string]any{"name": "a:top", "revision": rev, "count": 1})
		h.dispatch("strike.trigger", map[string]any{"name": "goto-bridge"})
		h.dispatch("strike.trigger", map[string]any{"name": "climb-ambush"})
		if h.hasCommand("encounter.activate", "wave/climb-ambush") {
			t.Fatal("climb wave emitted before power scan")
		}
		h.dispatch("strike.ghost-link", map[string]any{"name": "gantry-ghost", "authorityRevision": 1, "restartRevision": 1, "scanning": false, "normalizedProgress": 1.05})
		h.dispatch("strike.trigger", map[string]any{"name": "climb-ambush"})
		if h.commandCount("encounter.activate", "wave/climb-ambush") != 1 {
			t.Fatal("climb-ambush wave missing after power scan")
		}
		h.dispatch("strike.trigger", map[string]any{"name": "goto-boss"})
		h.dispatch("strike.actor", map[string]any{"name": "echo", "generation": 7, "authorityGeneration": 7, "bodyVitality": 9, "retired": false})
		h.dispatch("strike.actor.killed", map[string]any{"name": "echo", "authorityGeneration": 7, "killed": true, "requiresDeathWitness": true, "allowsRetiredDeathWitness": true})
		h.dispatch("strike.actor", map[string]any{"name": "echo", "generation": 7, "authorityGeneration": 7, "bodyVitality": 0, "retired": true})
		h.dispatch("strike.interaction", map[string]any{"name": "cache"})
		if h.commandCount("encounter.activate", "presentation/drive-found") != 1 || !h.hasCommand("encounter.activate", "music/stopped") {
			t.Fatal("cache completion did not emit drive-found and music/stopped")
		}
	})

	t.Run("the-dreadnaught-waves-and-arrival", func(t *testing.T) {
		h := openMission(t, game.TheDreadnaughtDefinition())
		h.dispatch("activity.created", nil)
		h.dispatch("activity.ready", nil)
		h.dispatch("strike.scene.ready", map[string]any{"id": "landing"})
		if h.commandCount("encounter.activate", "presentation/landing-briefing") != 1 {
			t.Fatal("landing-briefing missing")
		}
		h.dispatch("strike.observation.restarted", nil)
		h.dispatch("strike.scene.ready", map[string]any{"id": "landing"})
		if h.commandCount("encounter.activate", "presentation/landing-briefing") != 1 {
			t.Fatal("landing-briefing replayed on observation restart")
		}
		h.dispatch("strike.trigger", map[string]any{"name": "cave1", "epoch": 99})
		if h.hasCommand("encounter.activate", "wave/caves") {
			t.Fatal("foreign epoch emitted wave/caves")
		}
		h.dispatch("strike.trigger", map[string]any{"name": "cave1"})
		if h.commandCount("encounter.activate", "wave/caves") != 1 {
			t.Fatal("wave/caves missing")
		}
		h.dispatch("strike.scene.ready", map[string]any{"id": "cores"})
		h.dispatch("strike.trigger", map[string]any{"name": "capture:breech"})
		h.dispatch("strike.object", map[string]any{"name": "breech", "generation": 3, "authorityGeneration": 3, "hasLiveEntity": true, "boundDead": false})
		scanRev := h.snapshot().State["scanRevision"]
		h.dispatch("strike.ghost-link", map[string]any{"name": "scan:breech", "authorityRevision": scanRev, "restartRevision": scanRev, "scanning": false, "normalizedProgress": 1})
		h.dispatch("strike.object", map[string]any{"name": "breech", "generation": 3, "authorityGeneration": 3, "hasLiveEntity": false, "boundDead": true})
		if h.commandCount("encounter.activate", "wave/taken-cores") != 1 || h.commandCount("encounter.activate", "presentation/weapon-shield") != 1 {
			t.Fatal("first core death did not emit wave/taken-cores and presentation/weapon-shield")
		}
	})

	t.Run("lost-to-light-arrival-and-optional-scan", func(t *testing.T) {
		h := openMission(t, game.LostToLightDefinition())
		h.dispatch("activity.created", nil)
		h.dispatch("activity.ready", nil)
		h.dispatch("strike.scene.ready", map[string]any{"id": "circle"})
		if h.commandCount("encounter.activate", "presentation/journal-arrival") != 1 {
			t.Fatal("fresh circle arrival did not emit presentation/journal-arrival")
		}
		h.dispatch("strike.scene.ready", map[string]any{"id": "grave"})
		h.dispatch("strike.scene.ready", map[string]any{"id": "circle"})
		if h.commandCount("encounter.activate", "presentation/journal-arrival") != 1 {
			t.Fatal("return to circle replayed presentation/journal-arrival")
		}

		// Optional door scan never blocks deposit progression.
		run, send := lostLightEarnCrystal(t)
		send("strike.scene.ready", map[string]any{"id": "grave"})
		send("strike.trigger", map[string]any{"name": "door-1"})
		lostLightInteraction(send, "husk-1-0-deposit", 10, nil)
		if run.Snapshot().State["phase"] != "approach-2" {
			t.Fatal("optional scan blocked deposit progression")
		}
	})

	t.Run("enemy-of-my-enemy-waves-and-echo-arrival", func(t *testing.T) {
		h := openMission(t, game.EnemyOfMyEnemyDefinition())
		h.dispatch("activity.created", nil)
		h.dispatch("activity.ready", nil)
		h.dispatch("strike.scene.ready", map[string]any{"id": "hull"})
		if h.hasCommand("encounter.activate", "wave/hull-reinforcements") {
			t.Fatal("reinforcements emitted before Cabal weakening")
		}
		for _, name := range []string{"sq_cabal_initial_center", "sq_cabal_initial_left", "sq_cabal_initial_right"} {
			h.dispatch("strike.squad", map[string]any{"name": name, "generation": 1, "authorityGeneration": 1, "quota": []int{1, 1}, "consumedByTemplate": []int{1, 1}})
		}
		h.requirePhase("enter-hold")
		if h.commandCount("encounter.activate", "wave/hull-reinforcements") != 1 {
			t.Fatal("hull door did not emit wave/hull-reinforcements")
		}
	})
}
