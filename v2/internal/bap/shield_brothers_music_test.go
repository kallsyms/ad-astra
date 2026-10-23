package bap

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// Native-shaped Started feedback uses the real registered input adapter.
// Other gameplay events are explicitly reconstructed admitted contract inputs.
type shieldMusicTrial struct {
	*retailPresentationTrial
	serial int
}

func newShieldMusicTrial(t *testing.T) *shieldMusicTrial {
	t.Helper()
	trial := &shieldMusicTrial{retailPresentationTrial: newRetailPresentationTrial(t, retailPresentationOptions{
		Kind: "shield-brothers", Selection: installedStrikeActivities[291].Selection, Scenes: map[int]int32{1: 152},
	})}
	trial.activity.selection = installedStrikeActivities[291].Selection
	trial.activity.startedAt = time.Now()
	// The generic presentation fixture omits the persisted launch hash because
	// it normally stops before awards. Supply the exact registered launch
	// metadata used by Session.selectMissionInstance for this full traversal.
	snapshot := trial.activity.game.Snapshot()
	prior := snapshot.Revision
	snapshot.ActivityHash = trial.activity.selection.ActivityHash
	definition, _ := trial.activity.policy.gameDefinition()
	definition.ActivityHash = snapshot.ActivityHash
	launch, err := game.OpenDefinition(t.Context(), trial.activity.id, trial.activity.owner, definition, nil)
	if err != nil {
		t.Fatal(err)
	}
	snapshot.DefinitionHash = launch.Snapshot().DefinitionHash
	snapshot.Revision++
	encoded, err := json.Marshal(snapshot)
	if err != nil {
		t.Fatal(err)
	}
	if err := trial.main.server.Store.CommitGameState(t.Context(), trial.activity.id, prior, encoded, []byte(`{"type":"test.normal-director-launch"}`)); err != nil {
		t.Fatal(err)
	}
	trial.activity.game, err = game.OpenDefinition(t.Context(), trial.activity.id, trial.activity.owner, definition, trial.main.server.Store)
	if err != nil {
		t.Fatal(err)
	}
	// The trial declares the normal resource preparation preceding gameplay;
	// completion still runs the registered policy and its real service guard.
	primary := trial.sessions[1]
	trial.main.resourceActivity.prepare(primary.resourceJoinGeneration, primary.selectedCore.Join.ServiceToken)
	account, character, err := trial.main.accountProjectionState(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	publishInitialMissionLevelForTest(t, trial.main, account, character)
	// Full completion also writes the investment stream; the generic music
	// fixture otherwise runs only the selected-account writer.
	trial.main.outbound = make(chan outboundBatch, 8)
	trial.main.crypto = newSessionCryptoFromPlaintext(sessionPlaintext())
	trial.main.cryptoReady = true
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			select {
			case <-ctx.Done():
				return
			case batch := <-trial.main.outbound:
				err := trial.main.writeMessages(batch.messages)
				if batch.done != nil {
					batch.done <- err
				}
			}
		}
	}()
	t.Cleanup(func() { cancel(); <-done })
	return trial
}

func (trial *shieldMusicTrial) send(t *testing.T, kind string, data map[string]any) {
	t.Helper()
	trial.serial++
	if data == nil {
		data = map[string]any{}
	}
	state := trial.activity.game.Snapshot().State
	for _, key := range []string{"scene", "epoch", "observationEpoch"} {
		if _, exists := data[key]; exists {
			continue
		}
		stateKey := key
		if key == "epoch" {
			stateKey = "sceneEpoch"
		}
		data[key] = state[stateKey]
	}
	if _, supplied := data["sequence"]; !supplied {
		data["sequence"] = trial.serial
	}
	trial.Dispatch(t, game.Event{ID: fmt.Sprintf("music/%d", trial.serial), Type: kind, Data: data})
}

func (trial *shieldMusicTrial) scene(t *testing.T, index int32, name string) {
	t.Helper()
	trial.serial++
	session := trial.sessions[1]
	core := session.selectedCore
	session.restorationWire().current = &bubbleReference{Index: index, Ordinal: index, Kind: 1}
	core.PhaseScenes.observeCurrent(*session.restorationWire().current)
	if _, err := core.buildDestinationSensorSnapshot(index, true, true); err != nil {
		t.Fatal(err)
	}
	ready := startupPlayerSensorRequest(t, NewSelectedAccountRequest(session.serviceToken, SAKind06, nil, 0), core.primaryPlayerSensorKey(), index>>3, uint32(10001+trial.serial), true, true)
	if _, err := session.destinationCoreSensorFeedback(ready); err != nil {
		t.Fatal("admitted native-shaped Started", err)
	}
	trial.activity.mu.Lock()
	err := trial.activity.input(trial.ctx, session, ready)
	trial.activity.mu.Unlock()
	if err != nil {
		t.Fatal("real Started scene admission", err)
	}
	if trial.activity.game.Snapshot().State["scene"] != name {
		t.Fatal("native-shaped admission did not commit expected scene", name, trial.activity.game.Snapshot().State)
	}
}

func (trial *shieldMusicTrial) clear(t *testing.T, names ...string) {
	t.Helper()
	for _, name := range names {
		trial.send(t, "strike.squad", map[string]any{"name": name, "sequence": 1, "generation": 7, "authorityGeneration": 7, "quota": []int{1}, "consumedByTemplate": []int{1}})
	}
}

var shieldMusicKey = StorySensorKey{shieldBrothersMusicRegistry, 11, 18}

func (trial *shieldMusicTrial) authority(t *testing.T, mask uint32) MusicSensorState {
	t.Helper()
	state, ok := trial.sessions[1].selectedCore.MissionAuthority[shieldMusicKey].(MusicSensorState)
	if !ok || !slices.Equal(state.Arguments, []uint32{mask}) {
		t.Fatal("wrong retained music selection", mask, state)
	}
	return state
}

func (trial *shieldMusicTrial) retainedRefresh(t *testing.T, mask uint32) {
	t.Helper()
	mark := trial.MusicMark()
	trial.Refresh(t, 1)
	trial.authority(t, mask)
	found := false
	for _, observation := range trial.MusicObservations()[mark:] {
		if observation.Key != shieldMusicKey {
			continue
		}
		found = true
		if !observation.Refresh || !slices.Equal(observation.State.Arguments, []uint32{mask}) {
			t.Fatal("actual selected writer changed retained music arguments", observation, mask)
		}
	}
	if !found {
		t.Fatal("actual selected writer omitted music authority", mask)
	}
}

func (trial *shieldMusicTrial) trigger(t *testing.T, name string) {
	t.Helper()
	trial.send(t, "strike.trigger", map[string]any{"name": name})
}

func (trial *shieldMusicTrial) scan(t *testing.T) {
	t.Helper()
	trial.send(t, "strike.object", map[string]any{"name": "scan", "generation": 4, "authorityGeneration": 4,
		"authorityInteractionRevision": 1, "authorityInteractionActive": false, "interactionRevision": 1, "interactionActive": true})
}

func (trial *shieldMusicTrial) actor(t *testing.T, name string, sequence, vitality int) {
	t.Helper()
	trial.send(t, "strike.actor", map[string]any{"name": name, "sequence": sequence, "generation": 4, "authorityGeneration": 4, "bodyVitality": vitality, "retired": false})
}

func (trial *shieldMusicTrial) death(t *testing.T, name string) {
	t.Helper()
	trial.actor(t, name, 20, 15)
	trial.send(t, "strike.actor.killed", map[string]any{"name": name, "authorityGeneration": 4, "killed": true, "requiresDeathWitness": true})
	trial.actor(t, name, 21, 0)
}

func (trial *shieldMusicTrial) arena(t *testing.T) {
	t.Helper()
	trial.scene(t, 96, "hold")
	trial.trigger(t, "tank-reveal")
	trial.death(t, "tank")
	trial.scene(t, 88, "deck")
	trial.scene(t, 80, "narthex")
}

func (trial *shieldMusicTrial) arenaClear(t *testing.T) {
	t.Helper()
	trial.clear(t, "sq_psions01", "sq_phalanx01", "sq_legionary01")
}

func TestShieldBrothersMusicRegisteredEarnedStagesAndWire(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newShieldMusicTrial(t)
		trial.authority(t, 0)
		trial.send(t, "activity.ready", nil)
		trial.scene(t, 152, "mausoleum")
		trial.retainedRefresh(t, 1)
		trial.scene(t, 80, "narthex")
		trial.scan(t)
		trial.retainedRefresh(t, 0)
		trial.scene(t, 152, "mausoleum")
		trial.retainedRefresh(t, 0)
		trial.scene(t, 96, "hold")
		trial.retainedRefresh(t, 4)
		for _, data := range []map[string]any{{"name": "tank-reveal", "epoch": 0}, {"name": "tank-reveal", "scene": "deck"}, {"name": "tank-reveal", "observationEpoch": 99}} {
			trial.send(t, "strike.trigger", data)
			trial.retainedRefresh(t, 4)
		}
		trial.trigger(t, "hold-entry")
		trial.retainedRefresh(t, 4)
		trial.trigger(t, "tank-reveal")
		trial.retainedRefresh(t, 16)
		time.Sleep(time.Second)
		trial.trigger(t, "tank-reveal")
		trial.send(t, "strike.observation.restarted", nil)
		trial.retainedRefresh(t, 16)
		trial.scan(t)
		trial.retainedRefresh(t, 16)
		trial.death(t, "tank")
		trial.retainedRefresh(t, 32)
		trial.scene(t, 88, "deck")
		trial.trigger(t, "bridge-entry")
		trial.trigger(t, "core-approach")
		trial.retainedRefresh(t, 32)
		trial.scene(t, 80, "narthex")
		trial.trigger(t, "core-entry")
		trial.scan(t)
		trial.retainedRefresh(t, 256)
		trial.arenaClear(t)
		epoch := trial.activity.game.Snapshot().State["sceneEpoch"].(float64)
		trial.send(t, "strike.object", map[string]any{"name": "scan", "epoch": epoch - 1, "generation": 4, "authorityGeneration": 4, "authorityInteractionRevision": 1, "authorityInteractionActive": false, "interactionRevision": 1, "interactionActive": true})
		trial.retainedRefresh(t, 256)
		trial.scan(t)
		trial.retainedRefresh(t, 128)
		trial.scan(t)
		trial.retainedRefresh(t, 128)
		trial.actor(t, "melee", 1, 8)
		trial.actor(t, "melee", 2, 7)
		trial.retainedRefresh(t, 128)
		trial.clear(t, "sq_enforcers_lite01", "sq_legionary02")
		trial.retainedRefresh(t, 512)
		trial.actor(t, "mortar", 1, 8)
		trial.actor(t, "mortar", 2, 7)
		trial.retainedRefresh(t, 512)
		trial.clear(t, "sq_enforcers_heavy01", "sq_centurion01")
		trial.retainedRefresh(t, 2048)
		trial.death(t, "melee")
		trial.retainedRefresh(t, 2048)
		trial.death(t, "mortar")
		trial.retainedRefresh(t, 4096)
		trial.send(t, "strike.observation.restarted", nil)
		trial.retainedRefresh(t, 4096)
		trial.send(t, "mission.countdown.elapsed", nil)
		trial.send(t, "mission.countdown.elapsed", nil)
		if trial.activity.game.Snapshot().State["phase"] != "postgame" {
			t.Fatal("music policy altered normal completion/results")
		}
		var emissions []map[string]any
		for _, observation := range trial.MusicObservations() {
			emissions = append(emissions, map[string]any{
				"controller_key": "d1edbe7a:11:18", "controller_name": "ms_overlord",
				"arguments": observation.State.Arguments, "writer_header_sequence": observation.Header,
				"refresh": observation.Refresh,
			})
		}
		for _, observation := range trial.Observations() {
			if observation.Key.Key == shieldBrothersMusicRegistry && (observation.Key.Index == 16 || observation.Key.Index == 17) && observation.State.Marker != 255 {
				t.Fatal("legacy F5 music also activated", observation)
			}
		}
		body, err := json.Marshal(map[string]any{
			"format_version": 1, "runtime_kind": "offline_registered_selected_writer",
			"presentation_emissions": emissions, "final_phase": "postgame",
			"limits": []string{"Native-shaped Started scene feedback; remaining gameplay inputs are admitted reconstructed events", "Actual typed Family11 writer records, not audible playback", "No recording-clock registration, marker or playback age exists in these records"},
		})
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("D1_MUSIC_RUNTIME_JSON=%s", body)
	})
}

func TestShieldBrothersMusicWipeCancellationReopenAndReplacement(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newShieldMusicTrial(t)
		trial.send(t, "activity.ready", nil)
		trial.arena(t)
		trial.arenaClear(t)
		trial.scan(t)
		trial.authority(t, 128)
		trial.send(t, "combat.report", map[string]any{"kind": "death", "solo": true})
		trial.retainedRefresh(t, 128)
		trial.send(t, "player.respawned", map[string]any{"checkpointCancelled": true})
		trial.retainedRefresh(t, 128)
		trial.send(t, "combat.report", map[string]any{"kind": "death", "solo": true})
		trial.send(t, "player.respawned", nil)
		trial.retainedRefresh(t, 128)
		definition, _ := trial.activity.policy.gameDefinition()
		definition.ActivityHash = trial.activity.selection.ActivityHash
		reopened, err := game.OpenDefinition(t.Context(), trial.activity.id, trial.activity.owner, definition, trial.main.server.Store)
		if err != nil {
			t.Fatal(err)
		}
		trial.activity.game = reopened
		trial.send(t, "strike.observation.restarted", nil)
		trial.retainedRefresh(t, 128)
		trial.send(t, "combat.report", map[string]any{"kind": "death", "solo": true})
		epoch := trial.activity.game.Snapshot().State["sceneEpoch"].(float64)
		retryMark := trial.MusicMark()
		trial.send(t, "strike.checkpoint.retry", map[string]any{"scene": "narthex", "epoch": epoch + 1})
		trial.retainedRefresh(t, 256)
		var released, replayed uint32
		for _, observation := range trial.MusicObservations()[retryMark:] {
			if observation.Key != shieldMusicKey || observation.Refresh {
				continue
			}
			if slices.Equal(observation.State.Arguments, []uint32{0}) {
				released = observation.Header
			}
			if slices.Equal(observation.State.Arguments, []uint32{256}) {
				replayed = observation.Header
			}
		}
		if released == 0 || replayed <= released {
			t.Fatal("committed retry did not publish close before fresh arena selection", released, replayed)
		}
		trial.scan(t)
		trial.retainedRefresh(t, 256)
		trial.arenaClear(t)
		trial.send(t, "strike.object", map[string]any{"name": "scan", "epoch": epoch, "generation": 4, "authorityGeneration": 4, "authorityInteractionRevision": 1, "authorityInteractionActive": false, "interactionRevision": 1, "interactionActive": true})
		trial.retainedRefresh(t, 256)
		trial.scan(t)
		trial.retainedRefresh(t, 128)
		trial.scene(t, 88, "deck")
		trial.retainedRefresh(t, 0)
		trial.scene(t, 80, "narthex")
		retained := trial.authority(t, 128)
		old := trial.sessions[1]
		old.closed.Store(true)
		replacement, _ := admitGeneratedMissionForTest(t, trial.main, t.Name()+"/replacement", installedStrikeActivities[291].Selection, 5678)
		core := replacement.selectedCore
		defer core.Publication.stop()
		if !core.ResumedMission || core.ResumedScene != 80 {
			t.Fatal("replacement did not use real retained mission admission")
		}
		body, err := core.buildDestinationSensorSnapshot(80, true, true)
		if err != nil {
			t.Fatal(err)
		}
		records, err := readInitialSensorRecords(body)
		if err != nil {
			t.Fatal(err)
		}
		actual, err := readMusicSensorRecord(records[shieldMusicKey])
		if err != nil || !slices.Equal(actual.Arguments, retained.Arguments) {
			t.Fatal("replacement lost music arguments", actual, retained, err)
		}
	})
}

func TestShieldBrothersMusicScopeAndSourceControllers(t *testing.T) {
	for node, installed := range installedStrikeActivities {
		definition := activityDefinitions[installed.Selection]
		if definition.Catalog != "shield-brothers" {
			continue
		}
		enabled := false
		for _, capability := range definition.Mission.Definition().Commands {
			for _, name := range capability.Names {
				enabled = enabled || strings.HasPrefix(name, "music/")
			}
		}
		if enabled != (node == 291) {
			t.Fatal("ordinary music changed another alias/Chaperone", node, enabled)
		}
	}
	scene, err := destinationPackageScene("shield-brothers", 152)
	if err != nil {
		t.Fatal(err)
	}
	scene, err = shieldBrothersMusicSceneGlobals(scene)
	if err != nil {
		t.Fatal(err)
	}
	command, err := primaryMusicCommand(shieldBrothersMusicRegistry, "ms_overlord", 0)
	if err != nil {
		t.Fatal(err)
	}
	key, err := command.sensorKey("shield-brothers")
	if err != nil || key != shieldMusicKey {
		t.Fatal("music key differs from package", key, err)
	}
	definition, err := scene.sensorNamed("d1edbe7a", "ms_overlord", 11)
	if err != nil || definition.AuthSchema == nil || *definition.AuthSchema != "80803116" {
		t.Fatal("music lacks source-backed primary schema", err)
	}
	for _, stage := range []string{"intro", "hold", "tank", "tank-defeated", "arena", "melee", "mortar", "joint", "complete", "silent", "restore-melee"} {
		commands, err := shieldBrothersMusicEffects(game.Command{Type: "encounter.activate", Objective: "music/" + stage}, nil)
		if err != nil || len(commands) != 1 || commands[0].Family != 11 || commands[0].Restart {
			t.Fatal("competing or missing music owner", stage, commands, err)
		}
		state := commands[0].State.(MusicSensorState)
		if len(state.Arguments) != 1 {
			t.Fatal("incomplete configured music arguments", stage, state)
		}
		if _, err := state.record(false); err != nil {
			t.Fatal(err)
		}
	}
}

func TestShieldBrothersMusicDoesNotAddHistoricalPassagesToLegacyState(t *testing.T) {
	for _, completed := range []bool{false, true} {
		t.Run(fmt.Sprintf("completed=%t", completed), func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				earned := newEarnedCheckpointTrial(t, shieldBrothersDefinition(), shieldBrothersSpec())
				state := earned.runtime.Snapshot().State
				index := int32(152)
				state["completed"], state["phase"], state["scene"] = false, "approach", "mausoleum"
				if completed {
					index = 80
					state["completed"], state["phase"], state["scene"] = true, "postgame", "narthex"
				}
				delete(state, "musicStage")
				delete(state, "presentationArrivalPending")
				trial := newRetailPresentationTrial(t, retailPresentationOptions{
					Kind: "shield-brothers", Selection: installedStrikeActivities[291].Selection,
					Scenes: map[int]int32{1: index}, CutoffState: state,
					CutoffEvidence: []string{"Legacy already-arrived approach or completed checkpoint, without historical Family11 selection"},
				})
				trial.Dispatch(t, game.Event{ID: "legacy-observation-restart", Type: "strike.observation.restarted"})
				mark := trial.MusicMark()
				trial.Refresh(t, 1)
				found := false
				for _, observation := range trial.MusicObservations()[mark:] {
					if observation.Key != shieldMusicKey {
						continue
					}
					found = true
					if !slices.Equal(observation.State.Arguments, []uint32{0}) {
						t.Fatal("legacy checkpoint gained a historical passage", observation)
					}
				}
				if !found {
					t.Fatal("legacy negative check did not force writer publication")
				}
			})
		})
	}
}
