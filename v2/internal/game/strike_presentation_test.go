package game_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func strikeClearSquads(h *missionHarness, generation int, names ...string) {
	h.t.Helper()
	for _, name := range names {
		h.dispatch("strike.squad", map[string]any{
			"name":                name,
			"generation":          generation,
			"authorityGeneration": generation,
			"quota":               []int{1},
			"consumedByTemplate":  []int{1},
		})
	}
}

func TestOrdinaryStrikeArrivalWaitsForSceneAndPersistsOnce(t *testing.T) {
	for _, trial := range []struct {
		definition game.Definition
		scene      string
	}{
		{game.CerberusVaeIIIDefinition(), "mesa"},
		{game.DustPalaceDefinition(), "route-6"},
		{game.EchoChamberDefinition(), "route-28"},
		{game.FallenSaberDefinition(), "route-11"},
		{game.NexusDefinition(), "commons"},
		{game.ShadowThiefDefinition(), "launch-tubes"},
		{game.ShieldBrothersDefinition(), "route-19"},
		{game.SunlessCellDefinition(), "route-19"},
		{game.UndyingMindDefinition(), "lower"},
		{game.WillOfCrotaDefinition(), "route-11"},
		{game.WintersRunDefinition(), "route-20"},
	} {
		t.Run(trial.definition.Activity, func(t *testing.T) {
			h := openMission(t, trial.definition)
			h.dispatch("activity.created", nil)
			h.dispatch("activity.ready", nil)
			if h.commandCount("encounter.activate", "presentation/arrival") != 0 {
				t.Fatal("arrival cue emitted before admitted scene")
			}
			h.dispatch("strike.scene.ready", map[string]any{"id": trial.scene})
			pending := h.snapshot().Pending
			lastObjectives := []string{"presentation/arrival"}
			if trial.definition.Activity == "will-of-crota" {
				lastObjectives = append(lastObjectives, "music-state")
			}
			if len(pending) < len(lastObjectives) {
				t.Fatal("arrival tail is missing", pending)
			}
			assertStrikeCheckpointEffectsAppend(t, pending[:len(pending)-len(lastObjectives)], pending, lastObjectives...)
			if err := h.run.Drain(t.Context(), func(game.Command) error { return errors.New("transport unavailable") }); err == nil {
				t.Fatal("failed drain did not return error")
			}
			h.reopen()
			h.dispatch("activity.ready", nil)
			h.dispatch("strike.scene.ready", map[string]any{"id": trial.scene})
			if got := h.commandCount("encounter.activate", "presentation/arrival"); got != 1 {
				t.Fatalf("arrival cue count=%d, want 1", got)
			}
		})
	}
}

func TestOrdinaryStrikePresentationDoesNotLeakToVariants(t *testing.T) {
	for _, definition := range []game.Definition{
		game.DustPalaceTakenDefinition(),
		game.CerberusVaeIIITakenDefinition(),
		game.UndyingMindTakenDefinition(true),
		game.WintersRunTakenDefinition(),
		game.FallenSaberSleeperQuestDefinition(),
		game.SunlessCellSwordQuestDefinition(),
		game.ShieldBrothersShotgunQuestDefinition(),
	} {
		t.Run(definition.Activity, func(t *testing.T) {
			h := openMission(t, definition)
			h.dispatch("activity.created", nil)
			h.dispatch("activity.ready", nil)
			h.dispatch("strike.scene.ready", map[string]any{"id": "route-19"})
			if h.hasCommand("encounter.activate", "presentation/arrival") {
				t.Fatal("ordinary arrival leaked into variant", definition.Activity)
			}
		})
	}
}

func TestBlightedChaliceDirectorPresentationCommands(t *testing.T) {
	for _, trial := range []struct {
		name     string
		director bool
		skip     bool
	}{
		{"standard", false, false},
		{"director", true, false},
		{"director-skip-approach", true, true},
	} {
		t.Run(trial.name, func(t *testing.T) {
			def := game.BlightedChaliceDefinition()
			if trial.director {
				def = game.BlightedChaliceDirectorDefinition()
			}
			h := openMission(t, def)
			h.dispatch("activity.created", nil)
			h.dispatch("activity.ready", nil)
			h.dispatch("strike.scene.ready", map[string]any{"id": "wisdom"})
			h.dispatch("strike.scene.ready", map[string]any{"id": "shrine"})
			if h.hasCommand("encounter.activate", "presentation/hunt") || h.hasCommand("encounter.activate", "presentation/blight-warning") {
				t.Fatal("future scenes emitted presentation before opening locks")
			}
			h.dispatch("strike.scene.ready", map[string]any{"id": "pits"})
			strikeClearSquads(h, 7, "opening-taken-left", "opening-taken-right")
			for wave := 1; wave <= 3; wave++ {
				strikeClearSquads(h, 7, fmt.Sprintf("hive-thrall-%d", wave), fmt.Sprintf("hive-floor-%d", wave))
				if wave > 1 {
					strikeClearSquads(h, 7, fmt.Sprintf("hive-upper-%d", wave))
				}
				h.dispatch("strike.object", map[string]any{
					"name": fmt.Sprintf("husk-lock-%d", wave), "sequence": 1,
					"generation": 7, "authorityGeneration": 7,
					"authorityInteractionRevision": 4, "authorityInteractionActive": false,
					"interactionRevision": 4, "interactionActive": true,
				})
			}
			if trial.skip {
				h.dispatch("strike.scene.ready", map[string]any{"id": "shrine"})
			}
			h.dispatch("strike.scene.ready", map[string]any{"id": "wormway"})
			if h.hasCommand("encounter.activate", "presentation/hunt") {
				t.Fatal("hunt emitted before wisdom")
			}
			h.dispatch("strike.scene.ready", map[string]any{"id": "wisdom"})
			h.dispatch("strike.observation.restarted", nil)
			h.reopen()
			h.dispatch("strike.scene.ready", map[string]any{"id": "wormway"})
			h.dispatch("strike.scene.ready", map[string]any{"id": "wisdom"})
			h.dispatch("strike.scene.ready", map[string]any{"id": "shrine"})
			// Unqualified blight absence must not emit warning.
			h.dispatch("strike.object", map[string]any{"name": "entrance-blight", "sequence": 1, "generation": 6, "authorityGeneration": 7, "hasLiveEntity": false, "boundDead": true})
			if h.hasCommand("encounter.activate", "presentation/blight-warning") {
				t.Fatal("unqualified blight absence emitted warning")
			}
			h.dispatch("strike.object", map[string]any{"name": "entrance-blight", "sequence": 2, "generation": 7, "authorityGeneration": 7, "hasLiveEntity": false, "boundDead": true})
			h.dispatch("strike.observation.restarted", nil)
			h.reopen()
			h.dispatch("strike.scene.ready", map[string]any{"id": "shrine"})
			wantHunt, wantWarning := 0, 0
			if trial.director {
				wantWarning = 1
				if !trial.skip {
					wantHunt = 1
				}
			}
			if got := h.commandCount("encounter.activate", "presentation/hunt"); got != wantHunt {
				t.Fatalf("hunt=%d, want %d", got, wantHunt)
			}
			if got := h.commandCount("encounter.activate", "presentation/blight-warning"); got != wantWarning {
				t.Fatalf("blight-warning=%d, want %d", got, wantWarning)
			}
		})
	}
}

func TestStrikeAudioAndMusicPresentationCommands(t *testing.T) {
	t.Run("winters-run", func(t *testing.T) {
		h := openMission(t, game.WintersRunDefinition())
		h.dispatch("activity.ready", nil)
		h.dispatch("strike.scene.ready", map[string]any{"id": "ash_coves"})
		h.dispatch("strike.scene.ready", map[string]any{"id": "arena"})
		h.dispatch("strike.trigger", map[string]any{"name": "summon"})
		if h.hasCommand("encounter.activate", "presentation/comms") || h.hasCommand("encounter.activate", "presentation/summon") {
			t.Fatal("unearned travel or trigger emitted presentation")
		}
		h.dispatch("strike.scene.ready", map[string]any{"id": "dock"})
		strikeClearSquads(h, 1, "dock:sq_fallen01", "dock:sq_fallen02", "dock:sq_vex01", "dock:sq_vex02")
		h.requirePhase("terminal")
		if h.commandCount("encounter.activate", "presentation/breach") != 1 {
			t.Fatal("earned dock clear did not emit presentation/breach once")
		}
		h.dispatch("strike.interaction", map[string]any{"name": "ghost_terminal"})
		strikeClearSquads(h, 1,
			"dock:sq_wave01_minotaur", "dock:sq_wave01_goblins01", "dock:sq_wave01_goblins02",
			"dock:sq_wave02_goblins01", "dock:sq_wave02_goblins02", "dock:sq_wave02_hobgoblins", "dock:sq_wave02_snipers",
			"dock:sq_wave03_hydra", "dock:sq_wave03_harpies01", "dock:sq_wave03_harpies02",
		)
		if h.commandCount("encounter.activate", "presentation/open") != 1 {
			t.Fatal("defense completion did not emit presentation/open")
		}
		h.reopen()
		h.dispatch("strike.observation.restarted", nil)
		h.dispatch("strike.scene.ready", map[string]any{"id": "ash_coves"})
		h.dispatch("strike.scene.ready", map[string]any{"id": "dock"})
		h.dispatch("strike.scene.ready", map[string]any{"id": "ash_coves"})
		if h.commandCount("encounter.activate", "presentation/comms") != 1 {
			t.Fatal("ash_coves comms cue missing or duplicated")
		}
		h.dispatch("strike.scene.ready", map[string]any{"id": "arena"})
		strikeClearSquads(h, 1, "arena:sq_vex", "arena:sq_vex_snipers", "arena:sq_fallen_init", "arena:sq_ledge01", "arena:sq_ledge02", "arena:sq_ledge03", "arena:sq_lower01")
		h.dispatch("strike.trigger", map[string]any{"name": "summon"})
		h.requirePhase("aksor")
		h.reopen()
		h.dispatch("combat.report", map[string]any{"kind": "death", "checkpointWipe": true})
		epoch := h.snapshot().State["sceneEpoch"].(float64)
		h.dispatch("strike.checkpoint.retry", map[string]any{"epoch": epoch + 1})
		strikeClearSquads(h, 1, "arena:sq_vex", "arena:sq_vex_snipers", "arena:sq_fallen_init", "arena:sq_ledge01", "arena:sq_ledge02", "arena:sq_ledge03", "arena:sq_lower01")
		h.dispatch("strike.trigger", map[string]any{"name": "summon"})
		if h.commandCount("encounter.activate", "presentation/summon") != 1 || h.commandCount("encounter.activate", "presentation/cell") != 1 {
			t.Fatal("summon/cell presentation duplicated across retry")
		}
	})

	t.Run("nexus", func(t *testing.T) {
		h := openMission(t, game.NexusDefinition())
		h.dispatch("activity.ready", nil)
		h.dispatch("strike.scene.ready", map[string]any{"id": "dig_site"})
		if h.hasCommand("encounter.activate", "presentation/dig-site") {
			t.Fatal("unearned dig_site emitted presentation")
		}
		h.dispatch("strike.scene.ready", map[string]any{"id": "engineering"})
		strikeClearSquads(h, 1, "servitor_1", "servitor_2", "servitor_3")
		h.reopen()
		h.dispatch("strike.observation.restarted", nil)
		h.dispatch("strike.scene.ready", map[string]any{"id": "dig_site"})
		h.dispatch("strike.scene.ready", map[string]any{"id": "ruins"})
		h.dispatch("strike.trigger", map[string]any{"name": "overlook", "epoch": -1})
		if h.hasCommand("encounter.activate", "presentation/overlook") {
			t.Fatal("stale overlook trigger emitted presentation")
		}
		h.dispatch("strike.trigger", map[string]any{"name": "overlook"})
		h.reopen()
		h.dispatch("combat.report", map[string]any{"kind": "death", "checkpointWipe": true})
		epoch := h.snapshot().State["sceneEpoch"].(float64)
		h.dispatch("strike.checkpoint.retry", map[string]any{"epoch": epoch + 1})
		h.dispatch("strike.trigger", map[string]any{"name": "overlook"})
		if h.commandCount("encounter.activate", "presentation/dig-site") != 1 || h.commandCount("encounter.activate", "presentation/overlook") != 1 {
			t.Fatal("dig-site/overlook cue missing or duplicated")
		}
	})

	t.Run("shadow-thief", func(t *testing.T) {
		h := openMission(t, game.ShadowThiefDefinition())
		h.dispatch("activity.created", nil)
		h.dispatch("activity.ready", nil)
		h.dispatch("strike.trigger", map[string]any{"name": "narrative-lift-exit"})
		if h.hasCommand("encounter.activate", "presentation/lift-field") {
			t.Fatal("pre-scene trigger emitted lift-field")
		}
		h.dispatch("strike.scene.ready", map[string]any{"id": "launch-tubes"})
		h.dispatch("strike.trigger", map[string]any{"name": "narrative-lift-exit"})
		h.dispatch("strike.trigger", map[string]any{"name": "narrative-lift-exit"})
		h.dispatch("strike.scene.ready", map[string]any{"id": "warrens"})
		strikeClearSquads(h, 7, "sq_captain", "sq_vandals_right", "sq_sniper_rock", "sq_vandal_sword_left", "sq_vandal_sword_right")
		for seq, vit := range []int{14, 6} {
			h.dispatch("strike.actor", map[string]any{"name": "warrens-taniks", "sequence": seq + 1, "generation": 7, "authorityGeneration": 7, "bodyVitality": vit, "retired": false})
		}
		h.dispatch("strike.trigger", map[string]any{"name": "narrative-upper-lift"})
		h.reopen()
		h.dispatch("strike.observation.restarted", nil)
		h.dispatch("strike.trigger", map[string]any{"name": "narrative-upper-lift"})
		if h.commandCount("encounter.activate", "presentation/lift-field") != 1 || h.commandCount("encounter.activate", "presentation/challenge") != 1 {
			t.Fatal("shadow thief narrative cues missing or duplicated")
		}
	})

	t.Run("summoning-pits", func(t *testing.T) {
		h := openMission(t, game.SummoningPitsDefinition())
		h.dispatch("activity.created", nil)
		h.dispatch("activity.ready", nil)
		h.dispatch("strike.scene.ready", map[string]any{"id": "route-2"})
		h.dispatch("strike.trigger", map[string]any{"name": "narrative-landing"})
		h.dispatch("strike.trigger", map[string]any{"name": "narrative-descent"})
		h.dispatch("strike.scene.ready", map[string]any{"id": "gatehouse"})
		h.dispatch("strike.trigger", map[string]any{"name": "narrative-gate"})
		h.dispatch("strike.trigger", map[string]any{"name": "narrative-closer"})
		if h.hasCommand("encounter.activate", "presentation/closer") {
			t.Fatal("closer emitted before gate cleared")
		}
		h.dispatch("strike.interaction", map[string]any{"name": "gate-ghost"})
		strikeClearSquads(h, 3, "sq_wave_left01", "sq_wave_left_sustain01", "sq_wave_right01", "sq_wave_right_sustain01", "sq_wave_left03", "sq_wave_right03", "sq_wave_rear03", "sq_wave_boss")
		h.dispatch("strike.trigger", map[string]any{"name": "narrative-closer"})
		h.reopen()
		h.dispatch("strike.trigger", map[string]any{"name": "narrative-closer"})
		for _, cue := range []string{"landing", "arrival", "gate", "closer"} {
			if got := h.commandCount("encounter.activate", "presentation/"+cue); got != 1 {
				t.Fatalf("presentation/%s count=%d, want 1", cue, got)
			}
		}
	})

	t.Run("shield-brothers", func(t *testing.T) {
		h := openMission(t, game.ShieldBrothersDirectorMusicDefinition())
		h.dispatch("activity.ready", nil)
		h.dispatch("strike.scene.ready", map[string]any{"id": "hold"})
		h.dispatch("strike.trigger", map[string]any{"name": "hold-entry"})
		h.dispatch("strike.trigger", map[string]any{"name": "tank-reveal", "epoch": 0})
		h.dispatch("strike.trigger", map[string]any{"name": "tank-reveal"})
		if !h.hasCommand("encounter.activate", "presentation/tank") || !h.hasCommand("encounter.activate", "music/tank") {
			t.Fatal("tank reveal did not emit presentation/tank and music/tank commands")
		}
		h.reopen()
		h.dispatch("combat.report", map[string]any{"kind": "death", "solo": true})
		epoch := h.snapshot().State["sceneEpoch"].(float64)
		h.dispatch("strike.checkpoint.retry", map[string]any{"scene": "hold", "epoch": epoch + 1})
		h.dispatch("strike.trigger", map[string]any{"name": "tank-reveal"})
		if h.commandCount("encounter.activate", "presentation/tank") != 1 {
			t.Fatal("checkpoint retry duplicated presentation/tank")
		}
		// Base and quest definitions do not emit director music commands.
		for _, def := range []game.Definition{game.ShieldBrothersDefinition(), game.ShieldBrothersShotgunQuestDefinition()} {
			base := openMission(t, def)
			base.dispatch("activity.ready", nil)
			base.dispatch("strike.scene.ready", map[string]any{"id": "hold"})
			base.dispatch("strike.trigger", map[string]any{"name": "tank-reveal"})
			for _, cmd := range base.emittedCommands() {
				if strings.HasPrefix(cmd.Objective, "music/") {
					t.Fatalf("music command %s leaked into %s", cmd.Objective, def.Activity)
				}
			}
		}
	})

	t.Run("sunless-cell", func(t *testing.T) {
		h := openMission(t, game.SunlessCellDefinition())
		h.dispatch("activity.ready", nil)
		h.dispatch("strike.scene.ready", map[string]any{"id": "founts"})
		strikeClearSquads(h, 4, "sq_wizard1", "sq_wizard2", "sq_anchor_wizard")
		h.dispatch("strike.scene.ready", map[string]any{"id": "asylum"})
		for _, name := range []string{"rune_left", "rune_right"} {
			h.dispatch("strike.object", map[string]any{
				"name": name, "generation": 3, "authorityGeneration": 3,
				"authorityInteractionRevision": 1, "authorityInteractionActive": false,
				"interactionRevision": 1, "interactionActive": true,
			})
		}
		strikeClearSquads(h, 4, "sq_terrace_left", "sq_terrace_right", "sq_suppress_left", "sq_suppress_right", "sq_stormers_weak", "sq_stormers_strong", "sq_door_bouncer", "sq_door_enforcer", "sq_door_guardian")
		h.dispatch("strike.scene.ready", map[string]any{"id": "crypts"})
		h.dispatch("strike.trigger", map[string]any{"name": "crypts-entry"})
		h.dispatch("strike.trigger", map[string]any{"name": "bridge"})
		h.reopen()
		h.dispatch("strike.observation.restarted", nil)
		h.dispatch("combat.report", map[string]any{"kind": "death", "solo": true})
		epoch := h.snapshot().State["sceneEpoch"].(float64)
		h.dispatch("strike.checkpoint.retry", map[string]any{"scene": "crypts", "epoch": epoch + 1})
		h.dispatch("strike.trigger", map[string]any{"name": "crypts-entry"})
		h.dispatch("strike.trigger", map[string]any{"name": "bridge"})
		presCount := 0
		for _, cmd := range h.emittedCommands() {
			if cmd.Type == "encounter.activate" && strings.HasPrefix(cmd.Objective, "presentation/") {
				presCount++
			}
		}
		if presCount != 5 {
			t.Fatalf("sunless cell emitted %d presentation commands, want 5", presCount)
		}
	})

	t.Run("undying-mind", func(t *testing.T) {
		h := openMission(t, game.UndyingMindDefinition())
		h.dispatch("activity.created", nil)
		h.dispatch("activity.ready", nil)
		h.dispatch("strike.scene.ready", map[string]any{"id": "lower"})
		strikeClearSquads(h, 1,
			"sq_harpy_right", "sq_harpy_left", "sq_sniper_right", "sq_sniper_left",
			"wave_1_back._squad[0]", "wave_1_front._squad[0]", "wave_1_front_1._squad[0]",
			"wave_2_front._squad[0]", "wave_2_top._squad[0]", "wave_2_top_1._squad[0]", "wave_2_harpy1._squad[0]", "wave_2_harpy2._squad[0]",
			"wave_3_back._squad[0]", "wave_boss._squad[0]", "wave_3_harpy1._squad[0]", "wave_3_harpy2._squad[0]",
		)
		h.dispatch("strike.scene.ready", map[string]any{"id": "upper"})
		h.drain()
		h.reopen()
		h.dispatch("strike.observation.restarted", nil)
		batch := h.drain()
		refresh := 0
		for _, cmd := range batch {
			if cmd.Type == "encounter.activate" && cmd.Objective == "music-state" {
				refresh++
			}
		}
		if refresh != 1 {
			t.Fatalf("reopened Undying Mind emitted %d music-state refreshes, want 1", refresh)
		}
		if h.commandCount("encounter.activate", "presentation/arrival") != 1 {
			t.Fatal("ordinary Undying Mind arrival duplicated or missing")
		}
	})

	t.Run("dust-palace-music", func(t *testing.T) {
		runtime, send := authoredMissionTrial(t, game.DustPalaceDirectorMusicDefinition())
		send("activity.ready", nil)
		send("strike.scene.ready", map[string]any{"id": "route-6"})
		send("strike.scene.ready", map[string]any{"id": "cortex"})
		send("strike.interaction", map[string]any{"name": "console-4"})
		advanceDustPalaceToFlayers(t, runtime, send)
		var stages []string
		for _, cmd := range runtime.Snapshot().Pending {
			if strings.HasPrefix(cmd.Objective, "music/") {
				stages = append(stages, cmd.Objective)
			}
		}
		if strings.Join(stages, ",") != "music/intro,music/silent,music/palace,music/cortex,music/flayers" {
			t.Fatalf("music command sequence=%v", stages)
		}
		send("combat.report", map[string]any{"kind": "death", "solo": true})
		epoch := runtime.Snapshot().State["sceneEpoch"].(float64)
		send("strike.checkpoint.retry", map[string]any{"epoch": epoch + 1})
		send("strike.observation.restarted", nil)
		pending := runtime.Snapshot().Pending
		hasRestart, hasRestore := false, false
		for _, cmd := range pending {
			hasRestart = hasRestart || cmd.Objective == "music/restart-cortex"
			hasRestore = hasRestore || cmd.Objective == "music/restore-cortex"
		}
		if !hasRestart || !hasRestore {
			t.Fatal("missing restart-cortex or restore-cortex music commands")
		}
		for _, def := range []game.Definition{game.DustPalaceDefinition(), game.DustPalaceTakenDefinition()} {
			other := openMission(t, def)
			other.dispatch("activity.created", nil)
			other.dispatch("activity.ready", nil)
			other.dispatch("strike.scene.ready", map[string]any{"id": "palace"})
			for _, cmd := range other.emittedCommands() {
				if strings.HasPrefix(cmd.Objective, "music/") {
					t.Fatalf("music command leaked into %s", def.Activity)
				}
			}
		}
	})
}
