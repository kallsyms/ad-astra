package game

import (
	"fmt"
	"testing"
)

type lastRitesTrial struct {
	t       *testing.T
	runtime *Instance
	serial  int
}

func newLastRitesTrial(t *testing.T) *lastRitesTrial {
	t.Helper()
	runtime, err := OpenDefinition(t.Context(), t.Name(), "owner", LastRitesDefinition(), nil)
	if err != nil {
		t.Fatal(err)
	}
	trial := &lastRitesTrial{t: t, runtime: runtime}
	trial.send("activity.created", nil)
	trial.send("activity.ready", nil)
	trial.send("strike.scene.ready", map[string]any{"id": "abyss"})
	return trial
}

func (trial *lastRitesTrial) send(kind string, extra map[string]any) {
	trial.t.Helper()
	trial.serial++
	state := trial.runtime.Snapshot().State
	data := map[string]any{"scene": state["scene"], "epoch": state["sceneEpoch"], "observationEpoch": state["observationEpoch"],
		"sequence": trial.serial, "atUnixMilli": int64(1700000000000 + trial.serial*10)}
	for key, value := range extra {
		data[key] = value
	}
	if err := trial.runtime.Dispatch(trial.t.Context(), Event{ID: fmt.Sprint(trial.serial), Type: kind, Data: data}); err != nil {
		trial.t.Fatal(err)
	}
}

func (trial *lastRitesTrial) phase(want string) {
	trial.t.Helper()
	if got := trial.runtime.Snapshot().State["phase"]; got != want {
		trial.t.Fatalf("phase=%v, want %s", got, want)
	}
}

func (trial *lastRitesTrial) enterLens() {
	trial.t.Helper()
	trial.send("strike.trigger", map[string]any{"name": "abyss-exit"})
	trial.send("strike.scene.ready", map[string]any{"id": "lens"})
	trial.phase("key")
}

func (trial *lastRitesTrial) pickup(extra map[string]any) {
	trial.t.Helper()
	data := map[string]any{"name": "husk", "generation": 2, "authorityGeneration": 2,
		"hasLiveEntity": true, "hasParent": true, "parentIsSelectedCharacter": true,
		"parentCharacterKey": "200000000ef35ec8", "parentPlayerSensor": map[string]any{"registry": uint32(0x4786c0e0), "family": 12, "index": 5}}
	for key, value := range extra {
		data[key] = value
	}
	trial.send("strike.object", data)
}

func (trial *lastRitesTrial) deposit() {
	trial.t.Helper()
	trial.pickup(nil)
	trial.phase("deposit")
	trial.send("strike.object", map[string]any{"name": "deposit", "generation": 3, "authorityGeneration": 3,
		"hasLiveEntity": true, "interactionActive": true, "interactionRevision": 4,
		"authorityInteractionRevision": 4, "authorityInteractionActive": false})
	trial.phase("bridge")
}

func (trial *lastRitesTrial) funeral() {
	trial.t.Helper()
	trial.enterLens()
	trial.deposit()
	trial.send("strike.trigger", map[string]any{"name": "bridge-end"})
	trial.phase("hallway")
	trial.send("strike.trigger", map[string]any{"name": "hallway-end"})
	trial.phase("funeral")
}

func (trial *lastRitesTrial) scan(extra map[string]any) {
	trial.t.Helper()
	revision := trial.runtime.Snapshot().State["scanRevision"]
	data := map[string]any{"name": "coffin", "authorityRevision": revision, "restartRevision": revision,
		"scanning": false, "normalizedProgress": 1}
	for key, value := range extra {
		data[key] = value
	}
	trial.send("strike.ghost-link", data)
}

func (trial *lastRitesTrial) survive() {
	trial.t.Helper()
	trial.funeral()
	trial.scan(nil)
	trial.phase("survive")
	state := trial.runtime.Snapshot().State
	trial.send("last-rites.survival.elapsed", map[string]any{
		"revision": state["survivalRevision"], "atUnixMilli": state["survivalDeadline"],
	})
	trial.phase("extract")
}

func (trial *lastRitesTrial) extraction(extra map[string]any) {
	trial.t.Helper()
	data := map[string]any{"eligible": true, "revision": trial.runtime.Snapshot().State["extractionRevision"], "count": 1}
	for key, value := range extra {
		data[key] = value
	}
	trial.send("last-rites.extraction", data)
}

func TestLastRitesRequiresCarryScanAndActualExtractionOnce(t *testing.T) {
	trial := newLastRitesTrial(t)
	trial.survive()
	if trial.runtime.Snapshot().State["completed"] == true {
		t.Fatal("elapsed survival time manufactured native extraction")
	}
	trial.extraction(nil)
	trial.phase("mission_complete")
	trial.extraction(nil)
	trial.send("mission.countdown.elapsed", nil)
	trial.send("mission.countdown.elapsed", nil)
	counts := map[string]int{}
	for _, command := range trial.runtime.Snapshot().Pending {
		counts[command.Type]++
	}
	if counts["activity.complete"] != 1 || counts["strike.quest.credit"] != 1 || counts["activity.results"] != 1 || counts["activity.xp"] != 0 {
		t.Fatal("completion duplicated or inferred rewards", counts)
	}
}

func TestLastRitesEarnedExitReentryRestoresTravelWithoutLensCredit(t *testing.T) {
	trial := newLastRitesTrial(t)
	if err := trial.runtime.Drain(t.Context(), func(Command) error { return nil }); err != nil {
		t.Fatal(err)
	}
	trial.send("strike.trigger", map[string]any{"name": "abyss-exit"})
	state := trial.runtime.Snapshot()
	if state.State["abyssExited"] != true || len(state.Pending) != 1 ||
		state.Pending[0].Type != "encounter.activate" || state.Pending[0].Objective != "restore" {
		t.Fatal("earned exit did not emit its existing restoration operation", state)
	}
	if err := trial.runtime.Drain(t.Context(), func(Command) error { return nil }); err != nil {
		t.Fatal(err)
	}
	trial.send("strike.trigger", map[string]any{"name": "abyss-exit"})
	if len(trial.runtime.Snapshot().Pending) != 0 {
		t.Fatal("later exit occurrence repeated successful travel")
	}
	trial.send("strike.observation.restarted", nil)
	trial.send("strike.scene.ready", map[string]any{"id": "abyss"})
	state = trial.runtime.Snapshot()
	if state.State["scene"] != "abyss" || state.State["phase"] != "abyss" || state.State["abyssExited"] != true ||
		state.State["lensEntered"] == true || state.State["huskDelivered"] == true || state.State["coffinScanned"] == true {
		t.Fatal("earned exit restoration manufactured future Lens credit", state)
	}
	count := 0
	for _, command := range state.Pending {
		if command.Type == "encounter.activate" && command.Objective == "restore" {
			count++
		}
	}
	if count != 1 {
		t.Fatal("fresh Abyss reentry omitted or duplicated its retained travel restoration", count)
	}
}

func TestLastRitesHuskNeedsCurrentOwnedAttachment(t *testing.T) {
	for _, test := range []struct {
		name  string
		extra map[string]any
	}{
		{"old generation", map[string]any{"generation": 1}},
		{"missing live entity", map[string]any{"hasLiveEntity": false}},
		{"missing parent", map[string]any{"hasParent": false}},
		{"foreign parent", map[string]any{"parentIsSelectedCharacter": false}},
		{"old observation", map[string]any{"observationEpoch": -1}},
		{"foreign scene", map[string]any{"scene": "abyss"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			trial := newLastRitesTrial(t)
			trial.enterLens()
			trial.pickup(test.extra)
			trial.phase("key")
		})
	}
}

func TestLastRitesFutureTriggerAndScanCannotGrantHusk(t *testing.T) {
	trial := newLastRitesTrial(t)
	trial.enterLens()
	trial.send("strike.trigger", map[string]any{"name": "bridge-end"})
	trial.send("strike.trigger", map[string]any{"name": "hallway-end"})
	trial.scan(map[string]any{"authorityRevision": 1, "restartRevision": 1})
	trial.extraction(map[string]any{"revision": 1})
	trial.phase("key")
	if state := trial.runtime.Snapshot().State; state["huskDelivered"] == true || state["coffinScanned"] == true || state["completed"] == true {
		t.Fatal("future source controller granted independent gameplay", state)
	}
}

func TestLastRitesCoffinRejectsWrongScopeRevisionAndProgress(t *testing.T) {
	for _, test := range []struct {
		name  string
		extra map[string]any
	}{
		{"old authority", map[string]any{"authorityRevision": 0}},
		{"missing acknowledgement", map[string]any{"restartRevision": 0}},
		{"old scene", map[string]any{"scene": "abyss"}},
		{"old observation", map[string]any{"observationEpoch": -1}},
		{"zero sequence", map[string]any{"sequence": 0}},
		{"partial", map[string]any{"normalizedProgress": 0.95}},
		{"negative progress", map[string]any{"normalizedProgress": -1}},
		{"other scanner", map[string]any{"name": "not-coffin"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			trial := newLastRitesTrial(t)
			trial.funeral()
			trial.scan(test.extra)
			trial.phase("funeral")
		})
	}
}

func TestLastRitesExtractionRejectsGenericMonitorAndStaleChallenge(t *testing.T) {
	for _, test := range []struct {
		name  string
		extra map[string]any
	}{
		{"unqualified native sample", map[string]any{"eligible": false}},
		{"old challenge", map[string]any{"revision": 0}},
		{"empty volume", map[string]any{"count": 0}},
		{"negative count", map[string]any{"count": -1}},
		{"old scene", map[string]any{"scene": "abyss"}},
		{"old epoch", map[string]any{"epoch": -1}},
		{"old observation", map[string]any{"observationEpoch": -1}},
	} {
		t.Run(test.name, func(t *testing.T) {
			trial := newLastRitesTrial(t)
			trial.survive()
			trial.send("strike.monitor", map[string]any{"name": "teleport", "count": 1})
			trial.extraction(test.extra)
			trial.phase("extract")
		})
	}
}

func TestLastRitesReconnectPreservesEarnedHuskAndScanInvalidatesExtraction(t *testing.T) {
	trial := newLastRitesTrial(t)
	trial.survive()
	old := trial.runtime.Snapshot().State["extractionRevision"]
	trial.send("strike.observation.restarted", nil)
	trial.send("strike.scene.ready", map[string]any{"id": "lens"})
	trial.phase("extract")
	state := trial.runtime.Snapshot().State
	if state["huskDelivered"] != true || state["coffinScanned"] != true || state["survivalElapsed"] != true || state["extractionRevision"] == old {
		t.Fatal("readmission replayed gameplay or retained an old monitor challenge", state)
	}
	trial.extraction(map[string]any{"revision": old})
	trial.phase("extract")
	trial.extraction(nil)
	trial.phase("mission_complete")
}

func TestLastRitesDeathRearmsSurvivalWithoutLosingCoffin(t *testing.T) {
	trial := newLastRitesTrial(t)
	trial.funeral()
	trial.scan(nil)
	old := trial.runtime.Snapshot().State["survivalRevision"]
	trial.send("combat.report", map[string]any{"kind": "death", "solo": true})
	trial.send("player.respawned", nil)
	state := trial.runtime.Snapshot().State
	if state["coffinScanned"] != true || state["survivalRevision"] == old || state["stats"].(map[string]any)["deaths"] != float64(1) {
		t.Fatal("death lost actual scan or replayed survival", state)
	}
	trial.send("last-rites.survival.elapsed", map[string]any{"revision": old, "atUnixMilli": state["survivalDeadline"]})
	trial.phase("survive")
}

func TestLastRitesEarlyDeadlineAndNeutralKillsNeverExtract(t *testing.T) {
	trial := newLastRitesTrial(t)
	trial.funeral()
	trial.scan(nil)
	state := trial.runtime.Snapshot().State
	trial.send("last-rites.survival.elapsed", map[string]any{"revision": state["survivalRevision"],
		"atUnixMilli": state["survivalDeadline"].(float64) - 1})
	trial.send("combat.report", map[string]any{"kind": "kill", "weapon": "primary"})
	trial.send("strike.monitor", map[string]any{"name": "teleport", "count": 1})
	trial.phase("survive")
}

func TestLastRitesSurvivalHeadingRestoresOnceAfterReadmission(t *testing.T) {
	trial := newLastRitesTrial(t)
	trial.funeral()
	if err := trial.runtime.Drain(t.Context(), func(Command) error { return nil }); err != nil {
		t.Fatal(err)
	}
	trial.scan(nil)
	assertHeading := func() {
		t.Helper()
		headings := 0
		for _, command := range trial.runtime.Snapshot().Pending {
			if command.Type == "objective.activate" {
				headings++
				if command.Objective != "survive" {
					t.Fatal("survival selected another objective", command)
				}
			}
		}
		if headings != 1 {
			t.Fatal("entry must restore its heading once", headings)
		}
	}
	assertHeading()
	if err := trial.runtime.Drain(t.Context(), func(Command) error { return nil }); err != nil {
		t.Fatal(err)
	}
	trial.scan(nil)
	trial.send("last-rites.clock", nil)
	if len(trial.runtime.Snapshot().Pending) != 0 {
		t.Fatal("duplicate extraction or clock tick repeated the entry heading")
	}
	trial.send("strike.observation.restarted", nil)
	trial.send("strike.scene.ready", map[string]any{"id": "lens"})
	assertHeading()
	if err := trial.runtime.Drain(t.Context(), func(Command) error { return nil }); err != nil {
		t.Fatal(err)
	}
	trial.send("strike.scene.ready", map[string]any{"id": "lens"})
	if len(trial.runtime.Snapshot().Pending) != 0 {
		t.Fatal("duplicate scene readiness repeated the restored heading")
	}
}

func TestLastRitesDestroyedHuskRequestsOneRecovery(t *testing.T) {
	trial := newLastRitesTrial(t)
	trial.enterLens()
	trial.pickup(map[string]any{"sequence": 40})
	trial.phase("deposit")
	trial.send("strike.object", map[string]any{"name": "husk", "generation": 2, "authorityGeneration": 2,
		"sequence": 41, "hasLiveEntity": false, "boundDead": true})
	batch := map[string]any{"resourceJoin": "0000000000000001", "boundDeaths": []map[string]any{{
		"name": "husk", "authorityGeneration": 2, "sequence": 41}}}
	trial.send("strike.carry.batch-complete", batch)
	trial.send("strike.carry.batch-complete", batch)
	count := 0
	for _, cmd := range trial.runtime.Snapshot().Pending {
		if cmd.Type == "encounter.activate" && cmd.Objective == "strike.carry.recover" {
			count++
		}
	}
	if count != 1 {
		t.Fatalf("destroyed required husk produced %d recovery requests, want 1", count)
	}
}
