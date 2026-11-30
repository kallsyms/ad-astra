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

// These are reconstructed admitted gameplay events, not original retail packets.
// They run the registered script, adapter, retained authority and selected writer.
type dustMusicTrial struct {
	*retailPresentationTrial
	serial int
}

func newDustMusicTrial(t *testing.T) *dustMusicTrial {
	return newDustMusicTrialForOwner(t, 0)
}

func newDustMusicTrialForOwner(t *testing.T, characterKey uint64) *dustMusicTrial {
	t.Helper()
	trial := &dustMusicTrial{retailPresentationTrial: newRetailPresentationTrial(t, retailPresentationOptions{
		Kind: "dust-palace", Selection: installedStrikeActivities[301].Selection, Scenes: map[int]int32{1: 48},
		OwnerCharacterKey: characterKey,
	})}
	trial.activity.selection = installedStrikeActivities[301].Selection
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

func (trial *dustMusicTrial) send(t *testing.T, kind string, data map[string]any) {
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
	trial.Dispatch(t, game.Event{ID: fmt.Sprintf("music/%d", trial.serial), Type: kind, Data: data})
}

func (trial *dustMusicTrial) scene(t *testing.T, index int32, name string) {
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

func (trial *dustMusicTrial) clear(t *testing.T, names ...string) {
	t.Helper()
	for _, name := range names {
		trial.send(t, "strike.squad", map[string]any{"name": name, "sequence": 1, "generation": 7, "authorityGeneration": 7, "quota": []int{1}, "consumedByTemplate": []int{1}})
	}
}

func (trial *dustMusicTrial) console(t *testing.T, number int) {
	t.Helper()
	trial.send(t, "strike.interaction", map[string]any{"name": fmt.Sprintf("console-%d", number)})
}

func (trial *dustMusicTrial) authority(t *testing.T, index int, mask ...uint32) SequenceSensorState {
	t.Helper()
	state, ok := trial.sessions[1].selectedCore.MissionAuthority[StorySensorKey{dustPalaceMusicRegistry, 5, index}].(SequenceSensorState)
	if !ok || state.Marker != 0 || !slices.Equal(state.Arguments, mask) {
		t.Fatal("wrong retained music selection", index, state, mask)
	}
	return state
}

func (trial *dustMusicTrial) retainedRefresh(t *testing.T, index int, expected SequenceSensorState) {
	t.Helper()
	mark := trial.Mark()
	trial.Refresh(t, 1)
	found := false
	for _, observation := range trial.Observations()[mark:] {
		if observation.Key != (StorySensorKey{dustPalaceMusicRegistry, 5, index}) {
			continue
		}
		found = true
		if !observation.Refresh || !equalRetailPresentationState(observation.State, expected, true) {
			t.Fatal("actual refresh changed retained music clock/selection", observation.State, expected)
		}
	}
	if !found {
		t.Fatal("real refresh omitted watched music controller", index)
	}
}

func (trial *dustMusicTrial) stopped(t *testing.T, index int) {
	t.Helper()
	state, ok := trial.sessions[1].selectedCore.MissionAuthority[StorySensorKey{dustPalaceMusicRegistry, 5, index}].(SequenceSensorState)
	if !ok || state.Marker != SequenceStoppedMarker || state.StartTick != -1 {
		t.Fatal("old music remained active", index, state)
	}
}

func (trial *dustMusicTrial) toCortex(t *testing.T) {
	t.Helper()
	trial.console(t, 1)
	trial.clear(t, "sq_gate01_cabal01a", "sq_gate01_cabal01b", "sq_gate01_cabal02", "sq_gate01_cabal03a", "sq_gate01_cabal03b", "sq_gate01_miniboss")
	trial.clear(t, "sq_atriumlower_cabal01a", "sq_atriumlower_cabal01b", "sq_atriumlower_cabal02a", "sq_atriumlower_cabal02b", "sq_atriumupper_cabal01", "sq_atriumupper_cabal02")
	trial.console(t, 2)
	trial.clear(t, "sq_gate02_cabal01", "sq_gate02_cabal02a", "sq_gate02_cabal02b", "sq_gate02_cabal03", "sq_gate02_cabal04", "sq_gate02_miniboss")
	trial.scene(t, 136, "overwatch")
	trial.clear(t, "sq_foyer_psion01", "sq_foyer_psion02", "sq_foyer_cabal03", "sq_foyer_cabal04", "sq_foyer_cabal05")
	trial.console(t, 3)
	trial.clear(t, "sq_gate03_cabal01", "sq_gate03_cabal02", "sq_gate03_psion03", "sq_gate03_psion04", "sq_gate03_miniboss")
	trial.scene(t, 40, "cortex")
}

func (trial *dustMusicTrial) cortexClear(t *testing.T) {
	t.Helper()
	trial.clear(t, "sq_courtyard_cabal01a", "sq_courtyard_cabal01b", "sq_courtyard_cabal02")
}

func (trial *dustMusicTrial) death(t *testing.T, name string) {
	t.Helper()
	trial.send(t, "strike.actor", map[string]any{"name": name, "sequence": 1, "generation": 7, "authorityGeneration": 7, "bodyVitality": 15, "retired": false})
	trial.send(t, "strike.actor.killed", map[string]any{"name": name, "authorityGeneration": 7, "killed": true, "requiresDeathWitness": true})
	trial.send(t, "strike.actor", map[string]any{"name": name, "sequence": 2, "generation": 7, "authorityGeneration": 7, "bodyVitality": 0, "retired": false})
}

func TestDustPalaceMusicRegisteredLifecycleAndWriter(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newDustMusicTrial(t)
		for _, index := range []int{0, 1, 2, 3, 19} {
			trial.stopped(t, index)
		}
		trial.send(t, "activity.ready", nil)
		trial.Refresh(t, 1)
		trial.stopped(t, 2) // Ready alone does not stand in for initial scene admission.
		trial.scene(t, 48, "route-6")
		intro := trial.authority(t, 2)
		time.Sleep(time.Second)
		trial.retainedRefresh(t, 2, intro)
		if trial.authority(t, 2).StartTick != intro.StartTick {
			t.Fatal("refresh restarted intro")
		}
		mark := trial.Mark()
		trial.scene(t, 0, "palace")
		palace := trial.authority(t, 0, 3)
		trial.stopped(t, 2)
		// Cross-controller State reset must be applied before the new Play event.
		var stopHeader, startHeader uint32
		for _, observation := range trial.Observations()[mark:] {
			if observation.Key == (StorySensorKey{dustPalaceMusicRegistry, 5, 0}) {
				if observation.State.Marker == SequenceStoppedMarker {
					stopHeader = observation.Header
				} else {
					startHeader = observation.Header
				}
			}
		}
		if stopHeader == 0 || startHeader <= stopHeader {
			t.Fatal("cue change lacked separate stop/start application boundaries", stopHeader, startHeader)
		}
		trial.console(t, 4) // Future console cannot select the boss cue.
		trial.Refresh(t, 1)
		trial.stopped(t, 1)
		time.Sleep(time.Second)
		trial.toCortex(t)
		cortex := trial.authority(t, 1, 1)
		trial.stopped(t, 0)
		if palace.StartTick == cortex.StartTick {
			t.Fatal("new controller inherited the earlier cue clock")
		}
		trial.console(t, 4) // Approach clearance is still withheld.
		trial.Refresh(t, 1)
		trial.authority(t, 1, 1)
		trial.cortexClear(t)
		epoch := trial.activity.game.Snapshot().State["sceneEpoch"].(float64)
		trial.send(t, "strike.interaction", map[string]any{"name": "console-4", "epoch": epoch - 1})
		trial.Refresh(t, 1)
		trial.authority(t, 1, 1)
		mark = trial.Mark()
		time.Sleep(time.Second)
		trial.console(t, 4)
		if trial.authority(t, 1, 7).StartTick != cortex.StartTick {
			t.Fatal("widening allowed choices restarted cue2")
		}
		for _, observation := range trial.Observations()[mark:] {
			if observation.Key == (StorySensorKey{dustPalaceMusicRegistry, 5, 1}) {
				if observation.State.Marker == SequenceStoppedMarker {
					t.Fatal("mask update stopped current music")
				}
				if observation.State.StartTick != cortex.StartTick || !slices.Equal(observation.State.Arguments, []uint32{7}) {
					t.Fatal("wire mask update changed activation age", observation)
				}
			}
		}
		trial.console(t, 4)
		trial.Refresh(t, 1)
		if trial.authority(t, 1, 7).StartTick != cortex.StartTick {
			t.Fatal("duplicate interaction changed music age")
		}
		trial.death(t, "arc-flayer")
		trial.death(t, "arc-flayer")
		trial.death(t, "solar-flayer")
		trial.Refresh(t, 1)
		trial.authority(t, 1, 7)
		trial.death(t, "void-flayer")
		for _, index := range []int{0, 1, 2, 3, 19} {
			trial.stopped(t, index)
		}
		trial.send(t, "strike.observation.restarted", nil)
		trial.Refresh(t, 1)
		for _, index := range []int{0, 1, 2, 3, 19} {
			trial.stopped(t, index)
		}
		if trial.activity.game.Snapshot().State["completed"] != true {
			t.Fatal("music policy altered earned completion")
		}
		trial.send(t, "mission.countdown.elapsed", nil)
		trial.send(t, "mission.countdown.elapsed", nil)
		if trial.activity.game.Snapshot().State["phase"] != "postgame" {
			t.Fatal("results did not finish")
		}
	})
}

func TestDustPalaceMusicWipeReopenAndReplacement(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newDustMusicTrial(t)
		trial.send(t, "activity.ready", nil)
		trial.scene(t, 0, "palace")
		trial.toCortex(t)
		trial.cortexClear(t)
		trial.console(t, 4)
		before := trial.authority(t, 1, 7)
		definition, _ := trial.activity.policy.gameDefinition()
		definition.ActivityHash = trial.activity.selection.ActivityHash
		reopened, err := game.OpenDefinition(t.Context(), trial.activity.id, trial.activity.owner, definition, trial.main.server.Store)
		if err != nil {
			t.Fatal(err)
		}
		trial.activity.game = reopened
		trial.send(t, "strike.observation.restarted", nil)
		trial.Refresh(t, 1)
		if trial.authority(t, 1, 7).StartTick != before.StartTick {
			t.Fatal("VM reopen reset retained music")
		}
		time.Sleep(time.Second)
		trial.send(t, "combat.report", map[string]any{"kind": "death", "solo": true})
		epoch := trial.activity.game.Snapshot().State["sceneEpoch"].(float64)
		mark := trial.Mark()
		trial.send(t, "strike.checkpoint.retry", map[string]any{"scene": "cortex", "epoch": epoch + 1})
		after := trial.authority(t, 1, 1)
		if after.StartTick <= before.StartTick {
			t.Fatal("qualified wipe did not establish new activation age", before, after)
		}
		var stop, start uint32
		for _, observation := range trial.Observations()[mark:] {
			if observation.Key == (StorySensorKey{dustPalaceMusicRegistry, 5, 1}) {
				if observation.State.Marker == 255 {
					stop = observation.Header
				} else {
					start = observation.Header
				}
			}
		}
		if stop == 0 || start <= stop {
			t.Fatal("wipe did not serialize stop before restart", stop, start)
		}
		trial.send(t, "strike.interaction", map[string]any{"name": "console-4", "epoch": epoch})
		trial.Refresh(t, 1)
		trial.authority(t, 1, 1)
		trial.scene(t, 0, "palace")
		trial.Refresh(t, 1)
		trial.stopped(t, 1)
		trial.stopped(t, 0)
		trial.scene(t, 40, "cortex")
		trial.cortexClear(t)
		trial.console(t, 4)
		before = trial.authority(t, 1, 7)
		old := trial.sessions[1]
		old.closed.Store(true)
		replacement, _ := admitGeneratedMissionForTest(t, trial.main, t.Name()+"/replacement", installedStrikeActivities[301].Selection, 5678)
		core := replacement.selectedCore
		defer core.Publication.stop()
		if !core.ResumedMission || core.ResumedScene != 40 {
			t.Fatal("replacement did not resume real authority")
		}
		body, err := core.buildDestinationSensorSnapshot(40, true, true)
		if err != nil {
			t.Fatal(err)
		}
		records, err := readInitialSensorRecords(body)
		if err != nil {
			t.Fatal(err)
		}
		retained, err := decodeRetailPresentationSequence(records[StorySensorKey{dustPalaceMusicRegistry, 5, 1}])
		if err != nil || !equalRetailPresentationState(retained, before, true) {
			t.Fatal("replacement changed music selection/age", retained, before, err)
		}
	})
}

func TestDustPalaceMusicInterruptionCancellationAndDeparture(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newDustMusicTrial(t)
		trial.send(t, "activity.ready", nil)
		trial.scene(t, 0, "palace")
		before := trial.authority(t, 0, 3)
		trial.send(t, "combat.report", map[string]any{"kind": "death", "solo": true})
		if trial.activity.game.Snapshot().State["interrupted"] != true {
			t.Fatal("legacy qualified interruption did not exercise checkpoint guard")
		}
		trial.Refresh(t, 1)
		if trial.authority(t, 0, 3).StartTick != before.StartTick {
			t.Fatal("pending interruption stopped or restarted music")
		}
		trial.send(t, "player.respawned", map[string]any{"checkpointCancelled": true})
		if trial.activity.game.Snapshot().State["interrupted"] == true {
			t.Fatal("checkpoint cancellation did not finish")
		}
		trial.Refresh(t, 1)
		if trial.authority(t, 0, 3).StartTick != before.StartTick {
			t.Fatal("cancellation changed retained activation")
		}
		trial.send(t, "combat.report", map[string]any{"kind": "death", "solo": true})
		trial.send(t, "player.respawned", nil)
		trial.Refresh(t, 1)
		if trial.authority(t, 0, 3).StartTick != before.StartTick {
			t.Fatal("same-epoch individual respawn lost retained music")
		}
		trial.send(t, "strike.observation.restarted", nil)
		trial.Refresh(t, 1)
		if trial.authority(t, 0, 3).StartTick != before.StartTick {
			t.Fatal("observation restoration restarted music")
		}
		trial.scene(t, 48, "route-6")
		trial.Refresh(t, 1)
		trial.stopped(t, 2)
		if trial.authority(t, 0, 3).StartTick != before.StartTick {
			t.Fatal("mid-route return replayed intro or restarted Palace music")
		}
		trial.scene(t, 0, "palace")
		trial.toCortex(t)
		trial.authority(t, 1, 1)
		trial.scene(t, 136, "overwatch")
		trial.Refresh(t, 1)
		for _, index := range []int{0, 1, 2, 3, 19} {
			trial.stopped(t, index)
		}
	})
}

func TestDustPalaceMusicSelectionScopeAndSourceKeys(t *testing.T) {
	for node, installed := range installedStrikeActivities {
		definition := activityDefinitions[installed.Selection]
		if definition.Catalog != "dust-palace" && definition.Catalog != "dust-palace-taken" {
			continue
		}
		enabled := false
		for _, capability := range definition.Adapter.Definition().Commands {
			for _, name := range capability.Names {
				enabled = enabled || strings.HasPrefix(name, "music/")
			}
		}
		if enabled != (node == 301) {
			t.Fatal("music policy escaped ordinary301", node, enabled)
		}
	}
	scene, err := destinationPackageScene("dust-palace", 48)
	if err != nil {
		t.Fatal(err)
	}
	scene, err = dustPalaceMusicSceneGlobals(scene)
	if err != nil {
		t.Fatal(err)
	}
	for name, index := range map[string]int{"cue1": 0, "cue2": 1, "cue_intro": 2, "seq_music_ascent": 3, "mss01_cue1_trigger._dialog_sequence": 19} {
		command := stopSequenceCommand(dustPalaceMusicRegistry, name)
		key, err := command.sensorKey("dust-palace")
		if err != nil || key != (StorySensorKey{0xedfb1e57, 5, index}) {
			t.Fatal("package music key mismatch", name, key, err)
		}
		controller, err := scene.sensorNamed("edfb1e57", name, 5)
		if err != nil || controller.AuthSchema == nil || *controller.AuthSchema != "808029a1" {
			t.Fatal("global music lacks primary F5 schema", name, err)
		}
	}
}
