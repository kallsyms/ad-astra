package game_test

import (
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func roiCampaignTrial(t *testing.T) (*game.Instance, func(string, map[string]any)) {
	t.Helper()
	definition := game.ROICampaignDefinition("roi-contract", []game.ROICampaignStage{
		{ID: "defense", Scene: "mountain", Conditions: []game.ROICampaignCondition{{Type: "squad", Name: "defenders"}}},
		{ID: "power", Scene: "mountain", Conditions: []game.ROICampaignCondition{{Type: "ghost-link", Name: "power-box"}}},
		{ID: "boss", Scene: "mountain", Actors: []string{"sepiks"}, Conditions: []game.ROICampaignCondition{{Type: "actor", Name: "sepiks"}}},
		{ID: "ending", Scene: "temple", Cinematic: "outro", Conditions: []game.ROICampaignCondition{{Type: "cinematic-retired", Name: "outro"}}},
	})
	run, send := authoredMissionTrial(t, definition)
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "mountain"})
	return run, send
}

func TestROICampaignRejectsFutureScansStaleEpochsAndZeroQuota(t *testing.T) {
	run, send := roiCampaignTrial(t)
	send("strike.ghost-link", map[string]any{"name": "power-box", "sequence": 1, "authorityRevision": 2,
		"restartRevision": 2, "scanning": false, "normalizedProgress": 1})
	send("strike.squad", map[string]any{"name": "defenders", "generation": 1, "authorityGeneration": 1,
		"sequence": 1, "quota": []int{0}, "consumedByTemplate": []int{0}})
	chamberNightQuota(send, "defenders", 1, 2, []int{1})
	if run.Snapshot().State["phase"] != "power" {
		t.Fatal("current positive quota did not advance independently", run.Snapshot().State)
	}
	send("strike.ghost-link", map[string]any{"name": "power-box", "sequence": 2, "authorityRevision": 2,
		"restartRevision": 2, "scanning": false, "normalizedProgress": 1})
	send("strike.ghost-link", map[string]any{"name": "power-box", "sequence": 3, "authorityRevision": 3,
		"restartRevision": 3, "scanning": false, "normalizedProgress": 1, "observationEpoch": -1})
	if run.Snapshot().State["phase"] != "power" {
		t.Fatal("old authority or epoch earned the scanner", run.Snapshot().State)
	}
	send("strike.ghost-link", map[string]any{"name": "power-box", "sequence": 4, "authorityRevision": 3,
		"restartRevision": 3, "scanning": false, "normalizedProgress": 1})
	if run.Snapshot().State["phase"] != "boss" {
		t.Fatal("current physical scan did not advance", run.Snapshot().State)
	}
}

func TestROICampaignRepeatedTransportResetsRetainRestoreScene(t *testing.T) {
	run, send := roiCampaignTrial(t)
	chamberNightQuota(send, "defenders", 1, 1, []int{1})
	before := run.Snapshot().State
	if before["phase"] != "power" {
		t.Fatal("fixture did not earn its prior defense")
	}
	for range 4 {
		send("strike.observation.restarted", nil)
	}
	state := run.Snapshot().State
	if state["scene"] != "" || state["sceneToRestore"] != "mountain" || state["needsRestore"] != true ||
		state["phase"] != "power" || state["stageIndex"] != before["stageIndex"] || state["sceneEpoch"] != before["sceneEpoch"] {
		t.Fatal("repeated transport reset lost its retained scene or earned objective", state)
	}
	send("strike.scene.ready", map[string]any{"id": "mountain"})
	state = run.Snapshot().State
	if state["scene"] != "mountain" || state["needsRestore"] != false || state["sceneEpoch"] != before["sceneEpoch"] ||
		state["phase"] != "power" || state["stageIndex"] != before["stageIndex"] || state["completed"] == true {
		t.Fatal("restored scene replayed earlier progress or advanced without its new witness", state)
	}
}

func TestROICampaignCompletionWaitsForCurrentBossAndNativeMovieRetirement(t *testing.T) {
	run, send := roiCampaignTrial(t)
	chamberNightQuota(send, "defenders", 1, 1, []int{1})
	send("strike.ghost-link", map[string]any{"name": "power-box", "sequence": 1, "authorityRevision": 3,
		"restartRevision": 3, "scanning": false, "normalizedProgress": 1})
	send("strike.actor", map[string]any{"name": "sepiks", "sequence": 1, "generation": 4,
		"authorityGeneration": 4, "retired": true, "bodyVitality": 0})
	if run.Snapshot().State["phase"] != "boss" {
		t.Fatal("unbound retired zero completed boss")
	}
	send("strike.actor", map[string]any{"name": "sepiks", "sequence": 2, "generation": 5,
		"authorityGeneration": 5, "retired": false, "bodyVitality": 7})
	send("strike.actor.killed", map[string]any{"name": "sepiks", "authorityGeneration": 5, "killed": true,
		"requiresDeathWitness": true})
	send("strike.actor", map[string]any{"name": "sepiks", "sequence": 3, "generation": 5,
		"authorityGeneration": 5, "retired": false, "bodyVitality": 0})
	if run.Snapshot().State["phase"] != "ending" || run.Snapshot().State["completed"] == true {
		t.Fatal("boss failed to enter unpaid ending", run.Snapshot().State)
	}
	send("roi.cinematic.retired", map[string]any{"id": "different-film", "serial": 1})
	if run.Snapshot().State["completed"] == true {
		t.Fatal("foreign film granted completion")
	}
	send("roi.cinematic.retired", map[string]any{"id": "outro", "serial": 2})
	before := len(run.Snapshot().Pending)
	send("roi.cinematic.retired", map[string]any{"id": "outro", "serial": 2})
	if run.Snapshot().State["completed"] != true || len(run.Snapshot().Pending) != before {
		t.Fatal("movie completion was missing or repeated", run.Snapshot().State)
	}
}

func TestROICampaignBoundObjectRequiresLivingSameLifeAndRequestedBoundDeath(t *testing.T) {
	definition := game.ROICampaignDefinition("roi-destructible-contract", []game.ROICampaignStage{{
		ID: "generators", Scene: "bunker", Conditions: []game.ROICampaignCondition{
			{Type: "bound-object-dead", Name: "left"}, {Type: "bound-object-dead", Name: "right"},
		},
	}})
	run, send := authoredMissionTrial(t, definition)
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "bunker"})
	send("strike.object", map[string]any{"name": "left", "sequence": 1, "generation": 5, "authorityGeneration": 5,
		"hasLiveEntity": false, "boundDead": true})
	if len(run.Snapshot().State["stageProofs"].(map[string]any)) != 0 {
		t.Fatal("cold bound-dead default acquired a prior living witness")
	}
	send("strike.object", map[string]any{"name": "left", "sequence": 2, "generation": 5, "authorityGeneration": 5,
		"hasLiveEntity": true, "boundDead": false})
	send("strike.object", map[string]any{"name": "left", "sequence": 3, "generation": 5, "authorityGeneration": 5,
		"hasLiveEntity": false, "boundDead": false})
	if len(run.Snapshot().State["stageProofs"].(map[string]any)) != 0 {
		t.Fatal("ordinary disappearance without a valid bound entity counted as destruction")
	}
	send("strike.object", map[string]any{"name": "left", "sequence": 4, "generation": 4, "authorityGeneration": 5,
		"hasLiveEntity": false, "boundDead": true})
	send("strike.object", map[string]any{"name": "left", "sequence": 5, "generation": 5, "authorityGeneration": 5,
		"hasLiveEntity": false, "boundDead": true})
	if run.Snapshot().State["stageProofs"].(map[string]any)["bound-object-dead/left"] != true || run.Snapshot().State["completed"] == true {
		t.Fatal("exact current-life death did not independently earn only the left generator")
	}
	send("strike.object", map[string]any{"name": "right", "sequence": 1, "generation": 8, "authorityGeneration": 8,
		"hasLiveEntity": true, "boundDead": false})
	send("strike.observation.restarted", nil)
	send("strike.scene.ready", map[string]any{"id": "bunker"})
	send("strike.object", map[string]any{"name": "right", "sequence": 2, "generation": 8, "authorityGeneration": 8,
		"hasLiveEntity": false, "boundDead": true})
	if run.Snapshot().State["completed"] == true {
		t.Fatal("new observation epoch borrowed the previous connection's living witness")
	}
	send("strike.object", map[string]any{"name": "right", "sequence": 3, "generation": 9, "authorityGeneration": 9,
		"hasLiveEntity": true, "boundDead": false})
	send("strike.object", map[string]any{"name": "right", "sequence": 4, "generation": 9, "authorityGeneration": 9,
		"hasLiveEntity": false, "boundDead": true})
	if run.Snapshot().State["completed"] != true {
		t.Fatal("two separately earned current-life generators did not complete")
	}
}

func TestROICampaignAxeRequiresCurrentOwnedParentAndEscapeBeforeEnding(t *testing.T) {
	definition := game.ROICampaignDefinition("roi-tomb-contract", []game.ROICampaignStage{
		{ID: "take-axe", Scene: "tomb", Conditions: []game.ROICampaignCondition{{Type: "carried", Name: "axe"}}},
		{ID: "escape", Scene: "tomb", Conditions: []game.ROICampaignCondition{{Type: "monitor", Name: "exit"}}},
		{ID: "ending", Scene: "tomb", Cinematic: "fade", Conditions: []game.ROICampaignCondition{{Type: "cinematic-retired", Name: "fade"}}},
	})
	run, send := authoredMissionTrial(t, definition)
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "tomb"})
	object := func(sequence int, live, owner bool) {
		send("strike.object", map[string]any{"name": "axe", "sequence": sequence, "generation": 3, "authorityGeneration": 3,
			"hasLiveEntity": live, "hasParent": true, "parentCharacterKey": "0000000000001234", "parentIsSelectedCharacter": owner,
			"parentPlayerSensor": map[string]any{"registry": 0x4786c0e0, "family": 12, "index": 5}})
	}
	object(1, true, false)
	object(2, false, true)
	if run.Snapshot().State["phase"] != "take-axe" {
		t.Fatal("unowned or nonliving axe counted as pickup")
	}
	object(3, true, true)
	if run.Snapshot().State["phase"] != "escape" {
		t.Fatal("owned native axe attachment did not advance", run.Snapshot().State)
	}
	send("roi.cinematic.retired", map[string]any{"id": "fade", "serial": 1})
	send("strike.monitor", map[string]any{"name": "exit", "count": 1})
	send("roi.monitor", map[string]any{"name": "exit", "count": 1, "sequence": 1, "revision": 3})
	send("roi.monitor", map[string]any{"name": "exit", "count": 1, "sequence": 2, "revision": 2, "trusted": true})
	if run.Snapshot().State["phase"] != "escape" || run.Snapshot().State["completed"] == true {
		t.Fatal("unqualified escape or future movie earned completion")
	}
	send("roi.monitor", map[string]any{"name": "exit", "count": 1, "sequence": 3, "revision": 3, "trusted": true})
	if run.Snapshot().State["phase"] != "ending" || run.Snapshot().State["completed"] == true {
		t.Fatal("native escape did not wait for ending retirement", run.Snapshot().State)
	}
	send("roi.cinematic.retired", map[string]any{"id": "fade", "serial": 2})
	if run.Snapshot().State["completed"] != true {
		t.Fatal("actual escape and ending retirement did not complete")
	}
}
