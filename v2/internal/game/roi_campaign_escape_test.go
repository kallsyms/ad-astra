package game_test

import (
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestROICampaignTimedEscapeRestartsOnlyFinalScan(t *testing.T) {
	definition := game.ROICampaignDefinition("tomb-escape-contract", []game.ROICampaignStage{
		{ID: "defeat-remnants", Scene: "chamber", Conditions: []game.ROICampaignCondition{{Type: "trigger", Name: "prior-earned"}}},
		{ID: "resume-self-destruct", Scene: "chamber", Conditions: []game.ROICampaignCondition{{Type: "ghost-link", Name: "replicator"}}},
		{ID: "escape-explosion", Scene: "chamber", Conditions: []game.ROICampaignCondition{{Type: "monitor", Name: "safe-side"}}, TimeLimitMillis: 60_000},
		{ID: "fade", Scene: "chamber", Cinematic: "ending", Conditions: []game.ROICampaignCondition{{Type: "cinematic-retired", Name: "ending"}}},
	})
	run, send := authoredMissionTrial(t, definition)
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "chamber"})
	send("strike.trigger", map[string]any{"name": "prior-earned"})
	scan := func(at int, sequence int, revision any) {
		send("strike.ghost-link", map[string]any{"name": "replicator", "sequence": sequence,
			"authorityRevision": revision, "restartRevision": revision, "scanning": false, "normalizedProgress": 1, "atUnixMilli": at})
	}
	monitor := func(at int, sequence int, revision any) {
		send("roi.monitor", map[string]any{"name": "safe-side", "sequence": sequence,
			"revision": revision, "trusted": true, "count": 1, "atUnixMilli": at})
	}
	scanRevision := run.Snapshot().State["interactionRevision"]
	scan(100_000, 1, scanRevision)
	first := run.Snapshot().State
	if first["phase"] != "escape-explosion" || first["escapeDeadline"] != float64(160_000) {
		t.Fatalf("final scan did not start the clock: %v", first)
	}
	send("roi.escape.elapsed", map[string]any{"deadline": 160_000, "atUnixMilli": 159_999})
	if run.Snapshot().State["interrupted"] == true {
		t.Fatal("early callback expired a live countdown")
	}
	monitor(160_000, 2, first["interactionRevision"])
	expired := run.Snapshot().State
	if expired["escapeExpired"] != true || expired["checkpointRequired"] != true || expired["completed"] == true {
		t.Fatalf("late native occupancy bypassed detonation: %v", expired)
	}
	send("player.respawned", map[string]any{"checkpointCancelled": true})
	if run.Snapshot().State["interrupted"] != true {
		t.Fatal("individual revive cleared the forced checkpoint")
	}
	send("strike.observation.restarted", nil)
	send("strike.scene.ready", map[string]any{"id": "chamber"})
	state := run.Snapshot().State
	if state["escapeDeadline"] != float64(160_000) || state["interrupted"] != true {
		t.Fatal("restoration lost the expired attempt")
	}
	send("strike.checkpoint.retry", map[string]any{"epoch": state["sceneEpoch"].(float64) + 1})
	state = run.Snapshot().State
	earned := state["earnedStages"].(map[string]any)
	if state["phase"] != "resume-self-destruct" || state["escapeDeadline"] != nil ||
		earned["defeat-remnants"] != true || earned["resume-self-destruct"] != nil {
		t.Fatalf("retry lost earned combat or retained the old scan: %v", state)
	}
	scan(190_000, 3, scanRevision)
	if run.Snapshot().State["phase"] != "resume-self-destruct" {
		t.Fatal("stale scan restarted the timer")
	}
	scan(195_000, 4, state["interactionRevision"])
	second := run.Snapshot().State
	if second["escapeDeadline"] != float64(255_000) {
		t.Fatalf("fresh final scan failed to start its own clock: %v", second)
	}
	send("roi.escape.elapsed", map[string]any{"deadline": 160_000, "atUnixMilli": 250_000})
	before := len(run.Snapshot().Pending)
	monitor(254_999, 5, second["interactionRevision"])
	escaped := run.Snapshot()
	if state := escaped.State; state["phase"] != "fade" || state["escapeDeadline"] != nil || state["completed"] == true {
		t.Fatalf("valid escape did not clear the timer and enter the unpaid cinematic: %v", state)
	}
	closing := escaped.Pending[before:]
	if len(closing) != 2 || closing[0].Type != "encounter.activate" || closing[0].Objective != "finished" ||
		closing[1].Type != "cinematic.activate" || closing[1].Objective != "ending" {
		t.Fatal("native exit closure was not published before the ending", closing)
	}
}
