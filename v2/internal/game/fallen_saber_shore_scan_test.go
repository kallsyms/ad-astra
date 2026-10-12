package game_test

import (
	"maps"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func saberShoreScanTrial(t *testing.T) (*game.Instance, func(string, map[string]any)) {
	t.Helper()
	runtime, send := authoredMissionTrial(t, game.FallenSaberDefinition())
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "warsat"})
	send("strike.object", map[string]any{"name": "warsat_ghost", "sequence": 1,
		"generation": 2, "authorityGeneration": 2, "authorityInteractionRevision": 1,
		"authorityInteractionActive": false, "interactionRevision": 1, "interactionActive": true})
	send("strike.monitor", map[string]any{"name": "warsat_ring", "sequence": 1, "count": 1, "atUnixMilli": 1000})
	send("strike.download.elapsed", map[string]any{"deadline": 2000, "atUnixMilli": 206000})
	if state := runtime.Snapshot().State; state["phase"] != "shore_scan" || state["warsatComplete"] != true ||
		state["shoreScanComplete"] != false || state["shoreScanRevision"] != float64(1) {
		t.Fatal("earned Warsat did not arm the distinct shore scan", state)
	}
	return runtime, send
}

func saberShoreReport(sequence, revision int, scanning bool, progress float64) map[string]any {
	return map[string]any{"name": "shore_ghost", "sequence": sequence,
		"restartRevision": revision, "authorityRevision": revision,
		"scanning": scanning, "normalizedProgress": progress}
}

func TestFallenSaberShoreScanRequiresCurrentRevisionProgress(t *testing.T) {
	for _, test := range []struct {
		name  string
		patch map[string]any
		omit  string
	}{
		{"scanning-alone", map[string]any{"normalizedProgress": 0.5}, ""},
		{"unarmed", map[string]any{"restartRevision": 0, "authorityRevision": 0}, ""},
		{"old-ack", map[string]any{"restartRevision": 0}, ""},
		{"future-ack", map[string]any{"restartRevision": 2}, ""},
		{"wrong-authority", map[string]any{"restartRevision": 2, "authorityRevision": 2}, ""},
		{"other-door", map[string]any{"name": "shore_ghost_left"}, ""},
		{"foreign-scene", map[string]any{"scene": "bunker"}, ""},
		{"old-scene-epoch", map[string]any{"epoch": 0}, ""},
		{"old-observation", map[string]any{"observationEpoch": -1}, ""},
		{"unsequenced", map[string]any{"sequence": 0}, ""},
		{"negative-progress", map[string]any{"normalizedProgress": -0.1}, ""},
		{"nonfinite-text", map[string]any{"normalizedProgress": "NaN"}, ""},
		{"absent-progress", nil, "normalizedProgress"},
		{"absent-scanning", nil, "scanning"},
		{"absent-revision", nil, "restartRevision"},
	} {
		t.Run(test.name, func(t *testing.T) {
			runtime, send := saberShoreScanTrial(t)
			report := saberShoreReport(1, 1, false, 1.05)
			maps.Copy(report, test.patch)
			delete(report, test.omit)
			send("strike.ghost-link", report)
			send("strike.scene.ready", map[string]any{"id": "bunker"})
			if state := runtime.Snapshot().State; state["phase"] != "shore_scan" || state["scene"] != "warsat" || state["shoreScanComplete"] != false {
				t.Fatal("unearned scan or bunker admission", state)
			}
		})
	}
}

func TestFallenSaberShoreScanCompletionDoesNotRequireScanningTrue(t *testing.T) {
	runtime, send := saberShoreScanTrial(t)
	send("strike.ghost-link", saberShoreReport(7, 1, true, 0.8))
	send("strike.ghost-link", saberShoreReport(7, 1, false, 1.1))
	if runtime.Snapshot().State["shoreScanComplete"] != false {
		t.Fatal("duplicate sequence changed scan completion")
	}
	send("strike.ghost-link", saberShoreReport(8, 1, false, 1.1))
	send("strike.ghost-link", saberShoreReport(9, 1, false, 1.1))
	state := runtime.Snapshot().State
	if state["phase"] != "reach_bunker" || state["shoreScanComplete"] != true || state["shoreScanProgress"] != 1.1 {
		t.Fatal("matching native overshoot did not earn the scan", state)
	}
	completed := 0
	for _, command := range runtime.Snapshot().Pending {
		if command.Type == "objective.complete" && command.Objective == "shore_scan" {
			completed++
		}
		if command.Type == "activity.complete" || command.Type == "strike.quest.credit" {
			t.Fatal("entrance scan granted final completion or quest credit")
		}
	}
	if completed != 1 {
		t.Fatal("scan completion repeated", completed)
	}
}

func TestFallenSaberShoreScanRetryAndObservationRetireOldProgress(t *testing.T) {
	for _, retry := range []bool{false, true} {
		t.Run(map[bool]string{false: "reconnect", true: "checkpoint"}[retry], func(t *testing.T) {
			runtime, send := saberShoreScanTrial(t)
			send("strike.ghost-link", saberShoreReport(1, 1, true, 0.8))
			old := maps.Clone(runtime.Snapshot().State)
			if retry {
				send("combat.report", map[string]any{"kind": "death", "solo": true})
				send("strike.ghost-link", saberShoreReport(2, 1, false, 1))
				if runtime.Snapshot().State["shoreScanComplete"] != false {
					t.Fatal("interrupted scan completed")
				}
				send("strike.checkpoint.retry", map[string]any{"scene": "warsat", "epoch": 2})
			} else {
				send("strike.observation.restarted", nil)
			}
			state := runtime.Snapshot().State
			if state["phase"] != "shore_scan" || state["shoreScanRevision"] != float64(2) ||
				state["shoreScanProgress"] != nil || state["downloadMilliseconds"] != float64(205000) {
				t.Fatal("fresh scanner lifetime lost earned download or kept old progress", state)
			}
			stale := saberShoreReport(2, 1, false, 1.05)
			stale["scene"], stale["epoch"], stale["observationEpoch"] = old["scene"], old["sceneEpoch"], old["observationEpoch"]
			send("strike.ghost-link", stale)
			send("strike.ghost-link", saberShoreReport(2, 1, false, 1.05))
			if runtime.Snapshot().State["shoreScanComplete"] != false {
				t.Fatal("old progress/revision crossed the scanner lifetime")
			}
			send("strike.ghost-link", saberShoreReport(1, 2, false, 1.05))
			if runtime.Snapshot().State["phase"] != "reach_bunker" {
				t.Fatal("fresh acknowledged scan did not finish")
			}
		})
	}
}

func TestFallenSaberShoreScanRetainsEarnedCompletion(t *testing.T) {
	runtime, send := saberShoreScanTrial(t)
	send("strike.ghost-link", saberShoreReport(1, 1, false, 1))
	send("strike.observation.restarted", nil)
	send("combat.report", map[string]any{"kind": "death", "solo": true})
	send("strike.checkpoint.retry", map[string]any{"scene": "warsat", "epoch": 2})
	if state := runtime.Snapshot().State; state["phase"] != "reach_bunker" || state["shoreScanComplete"] != true ||
		state["shoreScanRevision"] != float64(1) || state["downloadMilliseconds"] != float64(205000) {
		t.Fatal("earned scan or Warsat replayed after retry", state)
	}
	send("strike.scene.ready", map[string]any{"id": "bunker"})
	if runtime.Snapshot().State["phase"] != "bunker_defense" {
		t.Fatal("earned entrance did not permit the actual next scene")
	}
}

func TestFallenSaberShoreScanReentryStartsFreshRightLink(t *testing.T) {
	runtime, send := saberShoreScanTrial(t)
	send("strike.ghost-link", saberShoreReport(70, 1, true, 0.8))
	old := maps.Clone(runtime.Snapshot().State)
	send("strike.scene.ready", map[string]any{"id": "route-11"})
	send("strike.scene.ready", map[string]any{"id": "warsat"})
	state := runtime.Snapshot().State
	if state["scene"] != "warsat" || state["phase"] != "shore_scan" || state["shoreScanRevision"] != float64(2) ||
		state["shoreScanSequence"] != nil || state["shoreScanProgress"] != nil || state["downloadMilliseconds"] != float64(205000) {
		t.Fatal("scene re-entry retained old scan sequence or replayed download", state)
	}
	stale := saberShoreReport(71, 1, false, 1.05)
	stale["scene"], stale["epoch"], stale["observationEpoch"] = old["scene"], old["sceneEpoch"], old["observationEpoch"]
	send("strike.ghost-link", stale)
	if runtime.Snapshot().State["shoreScanComplete"] != false {
		t.Fatal("departed scene scan completed the fresh one")
	}
	send("strike.ghost-link", saberShoreReport(1, 2, false, 1.05))
	if runtime.Snapshot().State["phase"] != "reach_bunker" {
		t.Fatal("fresh sequence1 was stranded under the departed scene's high-water")
	}
}
