package bap

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"testing/synctest"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

var sunlessMusicKey = StorySensorKey{0x822c64ec, 11, 16}

type sunlessMusicTrial struct {
	t      *testing.T
	trial  *retailPresentationTrial
	serial int
}

// The cutoff earns gameplay in the registered script. Its constructor supplies
// explicit zero music authority, then the actual restoration event reasserts
// the earned phase. No active sensor or recording-clock offset is injected.
func newSunlessMusicTrial(t *testing.T, crypts bool) *sunlessMusicTrial {
	t.Helper()
	earned := newEarnedCheckpointTrial(t, sunlessCellDefinition(), sunlessCellSpec())
	index := int32(136)
	if crypts {
		sunlessAudioEnterCrypts(earned)
		index = 24
	} else {
		earned.send("strike.scene.ready", map[string]any{"id": "founts"})
		earned.clear("sq_wizard1", "sq_wizard2", "sq_anchor_wizard")
		earned.send("strike.scene.ready", map[string]any{"id": "asylum"})
	}
	return newSunlessMusicTrialAt(t, earned.runtime.Snapshot().State, index)
}

func newSunlessMusicTrialAt(t *testing.T, cutoff map[string]any, index int32) *sunlessMusicTrial {
	t.Helper()
	trial := newRetailPresentationTrial(t, retailPresentationOptions{
		Kind: "sunless-cell", Selection: installedStrikeActivities[288].Selection,
		Scenes: map[int]int32{1: index}, CutoffState: cutoff,
		CutoffEvidence: []string{"Admitted registered gameplay contracts; no active music sensor or retail elapsed clock injected"},
	})
	wire := trial.sessions[1].restorationWire()
	clock := wire.sensorClock()
	admitStrikePresentationSceneForTest(t, trial.sessions[1])
	wire.restoreSensorClock(clock)
	result := &sunlessMusicTrial{t: t, trial: trial, serial: 100}
	result.state(0)
	result.send("strike.observation.restarted", nil)
	return result
}

func (trial *sunlessMusicTrial) send(kind string, values map[string]any) {
	trial.t.Helper()
	trial.serial++
	data := map[string]any{}
	for key, value := range values {
		data[key] = value
	}
	state := trial.trial.activity.game.Snapshot().State
	for key, field := range map[string]string{"scene": "scene", "epoch": "sceneEpoch", "observationEpoch": "observationEpoch"} {
		if _, present := data[key]; !present {
			data[key] = state[field]
		}
	}
	data["sequence"] = trial.serial
	trial.trial.Dispatch(trial.t, game.Event{ID: fmt.Sprintf("sunless-music/%d", trial.serial), Type: kind, Data: data})
}

func (trial *sunlessMusicTrial) rune(name string) {
	trial.t.Helper()
	trial.send("strike.object", map[string]any{"name": name, "generation": 3, "authorityGeneration": 3,
		"authorityInteractionRevision": 1, "authorityInteractionActive": false, "interactionRevision": 1, "interactionActive": true})
}

func (trial *sunlessMusicTrial) clear(names ...string) {
	trial.t.Helper()
	for _, name := range names {
		trial.send("strike.squad", map[string]any{"name": name, "generation": 4, "authorityGeneration": 4,
			"quota": []int{1}, "consumedByTemplate": []int{1}})
	}
}

func (trial *sunlessMusicTrial) scene(name string, index int32) {
	trial.t.Helper()
	session := trial.trial.sessions[1]
	wire := session.restorationWire()
	wire.current = &bubbleReference{Index: index, Ordinal: index, Kind: 1}
	session.selectedCore.PhaseScenes.observeCurrent(*wire.current)
	if _, err := session.selectedCore.buildDestinationSensorSnapshot(index, true, true); err != nil {
		trial.t.Fatal(err)
	}
	trial.send("strike.scene.ready", map[string]any{"id": name})
}

func (trial *sunlessMusicTrial) state(mask uint32) {
	trial.t.Helper()
	mark := trial.trial.MusicMark()
	trial.trial.Refresh(trial.t, 1)
	var published *MusicSensorState
	for _, observation := range trial.trial.MusicObservations()[mark:] {
		if observation.Key == sunlessMusicKey {
			state := observation.State
			published = &state
		}
	}
	if published == nil || !slices.Equal(published.Arguments, []uint32{mask}) {
		trial.t.Fatal("actual selected writer omitted the exact complete F11 vector", mask, published)
	}
	// The modern F11 owner must not acquire a simultaneous legacy F5 score.
	for _, observation := range trial.trial.Observations() {
		if observation.Key.Key == 0x822c64ec && (observation.Key.Index == 14 || observation.Key.Index == 15) && observation.State.Marker != SequenceStoppedMarker {
			trial.t.Fatal("legacy F5 music was activated beside the mission F11 owner", observation)
		}
	}
}

func TestSunlessCellMusicRequiresEarnedRunesAndFinalDefenseCohort(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newSunlessMusicTrial(t, false)
		trial.rune("rune_left")
		trial.rune("rune_left")
		for _, invalid := range []map[string]any{
			{"name": "rune_right", "epoch": -1}, {"name": "rune_right", "scene": "crypts"},
			{"name": "rune_right", "observationEpoch": 99},
			{"name": "rune_right", "generation": 2, "authorityGeneration": 3, "authorityInteractionRevision": 1, "authorityInteractionActive": false, "interactionRevision": 1, "interactionActive": true},
			{"name": "rune_right", "generation": 3, "authorityGeneration": 3, "authorityInteractionRevision": 1, "authorityInteractionActive": false, "interactionRevision": 2, "interactionActive": true},
		} {
			trial.send("strike.object", invalid)
			trial.state(0)
		}
		trial.rune("rune_right")
		trial.state(4)
		trial.rune("rune_right")
		trial.send("strike.observation.restarted", nil)
		trial.state(4)
		trial.clear("sq_terrace_left", "sq_terrace_right")
		trial.clear("sq_suppress_left", "sq_suppress_right")
		trial.clear("sq_stormers_weak")
		trial.state(4)
		trial.clear("sq_stormers_strong")
		trial.state(16)
		trial.clear("sq_door_bouncer", "sq_door_enforcer")
		trial.send("strike.squad", map[string]any{"name": "sq_door_guardian", "epoch": -1,
			"generation": 4, "authorityGeneration": 4, "quota": []int{1}, "consumedByTemplate": []int{1}})
		trial.state(16)
		trial.clear("sq_door_guardian")
		if trial.trial.activity.game.Snapshot().State["asylumComplete"] != true {
			t.Fatal("qualified defense did not earn the unchanged exit")
		}
		trial.state(0)
	})
}

func TestSunlessCellMusicDescentRestoreAndPrimaryReplacement(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newSunlessMusicTrial(t, true)
		for _, invalid := range []map[string]any{
			{"name": "descended", "epoch": -1}, {"name": "descended", "scene": "asylum"},
			{"name": "descended", "observationEpoch": 99}, {"name": "crypts-entry"}, {"name": "bridge"},
		} {
			trial.send("strike.trigger", invalid)
			trial.state(4)
		}
		trial.send("strike.trigger", map[string]any{"name": "descended"})
		trial.state(128)
		trial.send("strike.actor", map[string]any{"name": "darkblade", "generation": 4, "authorityGeneration": 4, "bodyVitality": 2, "retired": false})
		trial.state(128)
		trial.send("strike.trigger", map[string]any{"name": "descended"})
		trial.send("strike.observation.restarted", nil)
		trial.state(128)
		snapshot := trial.trial.activity.game.Snapshot()
		definition := game.SunlessCellDefinition()
		definition.ActivityHash = trial.trial.activity.selection.ActivityHash
		reopened, err := game.OpenDefinition(t.Context(), snapshot.ID, snapshot.Owner, definition, trial.trial.main.server.Store)
		if err != nil {
			t.Fatal(err)
		}
		trial.trial.activity.game = reopened
		trial.send("strike.observation.restarted", nil)
		trial.state(128)
		old := trial.trial.sessions[1]
		old.closed.Store(true)
		replacement, _ := admitGeneratedMissionForTest(t, trial.trial.main, t.Name()+"/replacement", installedStrikeActivities[288].Selection, 5678)
		core := replacement.selectedCore
		defer core.Publication.stop()
		if !core.ResumedMission || core == old.selectedCore || core.ResumedScene != 24 {
			t.Fatal("test did not execute ordinary primary replacement")
		}
		body, err := core.buildDestinationSensorSnapshot(24, true, true)
		if err != nil {
			t.Fatal(err)
		}
		records, err := readInitialSensorRecords(body)
		if err != nil {
			t.Fatal(err)
		}
		after, err := readMusicSensorRecord(records[sunlessMusicKey])
		if err != nil || !slices.Equal(after.Arguments, []uint32{128}) {
			t.Fatal("replacement lost the earned complete music vector", after, err)
		}
	})
}

func TestSunlessCellMusicWipeRetryAndDepartureRelease(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newSunlessMusicTrial(t, true)
		trial.send("strike.trigger", map[string]any{"name": "descended"})
		trial.send("combat.report", map[string]any{"kind": "death", "solo": false})
		trial.state(128)
		trial.send("combat.report", map[string]any{"kind": "death", "solo": true})
		trial.state(0)
		state := trial.trial.activity.game.Snapshot().State
		trial.send("strike.checkpoint.retry", map[string]any{"scene": "crypts", "epoch": state["sceneEpoch"].(float64) + 1})
		trial.send("strike.observation.restarted", nil)
		trial.state(4)
		trial.send("strike.trigger", map[string]any{"name": "descended"})
		trial.state(128)
		trial.scene("asylum", 136)
		trial.state(0)
	})
	synctest.Test(t, func(t *testing.T) {
		trial := newSunlessMusicTrial(t, false)
		trial.rune("rune_left")
		trial.rune("rune_right")
		trial.send("combat.report", map[string]any{"kind": "death", "solo": true})
		trial.state(0)
		state := trial.trial.activity.game.Snapshot().State
		trial.send("strike.checkpoint.retry", map[string]any{"scene": "asylum", "epoch": state["sceneEpoch"].(float64) + 1})
		trial.rune("rune_left")
		trial.state(0)
		trial.rune("rune_right")
		trial.state(4)
	})
}

func TestSunlessCellMusicVictoryRequiresTerminalAndPreservesSwordQuest(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newSunlessMusicTrial(t, true)
		trial.send("strike.trigger", map[string]any{"name": "descended"})
		trial.send("strike.actor", map[string]any{"name": "darkblade", "generation": 4, "authorityGeneration": 4, "bodyVitality": 15, "retired": false})
		trial.send("strike.actor.killed", map[string]any{"name": "darkblade", "authorityGeneration": 4, "killed": true, "requiresDeathWitness": true})
		trial.state(128)
		// Isolate actual music projection from independent reward services;
		// the existing native terminal regression covers those transactions.
		before := trial.trial.activity.game.Snapshot()
		if err := trial.trial.activity.game.Dispatch(t.Context(), game.Event{ID: "sunless-terminal-music", Type: "strike.actor", Data: map[string]any{
			"name": "darkblade", "generation": 4, "authorityGeneration": 4, "bodyVitality": 0, "retired": false,
			"scene": before.State["scene"], "epoch": before.State["sceneEpoch"], "observationEpoch": before.State["observationEpoch"], "sequence": 1000,
		}}); err != nil {
			t.Fatal(err)
		}
		after := trial.trial.activity.game.Snapshot()
		if after.State["completed"] != true || after.State["musicVictoryEarned"] != true {
			t.Fatal("registered terminal input did not earn victory")
		}
		published := false
		for _, command := range after.Pending[len(before.Pending):] {
			if command.Type != "encounter.activate" || command.Objective != "music/victory" {
				continue
			}
			commands, err := sunlessCellEffects(command, after.State)
			if err != nil {
				t.Fatal(err)
			}
			if err := trial.trial.activity.projectStoryCommands(t.Context(), command.ID, commands); err != nil {
				t.Fatal(err)
			}
			published = true
		}
		if !published {
			t.Fatal("proven boss death omitted its authored victory selection")
		}
		trial.state(512)
		trial.state(512)
	})
	quest := newEarnedCheckpointTrial(t, sunlessCellSwordQuestDefinition(), sunlessCellVariantSpec(true))
	sunlessAudioEnterCrypts(quest)
	quest.send("strike.trigger", map[string]any{"name": "descended"})
	quest.send("strike.observation.restarted", nil)
	for _, command := range quest.runtime.Snapshot().Pending {
		if strings.HasPrefix(command.Objective, "music/") {
			t.Fatal("ordinary music policy entered Sword289", command)
		}
	}
	for _, index := range []int32{152, 0, 136, 24} {
		scene, err := destinationPackageScene("sunless-cell", index)
		if err != nil {
			t.Fatal(err)
		}
		_, commands, err := quest.spec.Initialize(scene)
		if err != nil {
			t.Fatal(err)
		}
		for _, command := range commands {
			if command.Registry == 0x822c64ec && command.Family == 11 {
				t.Fatal("ordinary constructor adopted Sword music authority", command)
			}
		}
	}
}

func TestSunlessCellMusicIntroAndVictoryCannotReplayFromOldProgress(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		earned := newEarnedCheckpointTrial(t, sunlessCellDefinition(), sunlessCellSpec())
		trial := newSunlessMusicTrialAt(t, earned.runtime.Snapshot().State, 152)
		trial.scene("mausoleum", 152)
		trial.state(1)
		trial.send("strike.observation.restarted", nil)
		trial.scene("founts", 0)
		trial.state(1)
		// Declared admission follows a real constructor; this is a lifecycle
		// contract, not a claim that the still-closed physical door was passed.
		trial.scene("asylum", 136)
		trial.state(0)
		trial.scene("mausoleum", 152)
		trial.send("strike.observation.restarted", nil)
		trial.state(0)
	})
	for _, completed := range []bool{false, true} {
		synctest.Test(t, func(t *testing.T) {
			earned := newEarnedCheckpointTrial(t, sunlessCellDefinition(), sunlessCellSpec())
			state := earned.runtime.Snapshot().State
			delete(state, "musicMode")
			delete(state, "presentationArrivalPending")
			delete(state, "musicVictoryEarned")
			state["scene"], state["phase"], state["completed"] = "founts", "founts", completed
			trial := newSunlessMusicTrialAt(t, state, 0)
			trial.send("strike.observation.restarted", nil)
			trial.state(0)
		})
	}
}
