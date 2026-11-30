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
type chaliceMusicTrial struct {
	*retailPresentationTrial
	serial int
}

func newChaliceMusicTrial(t *testing.T) *chaliceMusicTrial {
	t.Helper()
	trial := &chaliceMusicTrial{retailPresentationTrial: newRetailPresentationTrial(t, retailPresentationOptions{
		Kind: "blighted-chalice", Selection: installedStrikeActivities[335].Selection, Scenes: map[int]int32{1: 112},
	})}
	trial.activity.selection = installedStrikeActivities[335].Selection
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

func (trial *chaliceMusicTrial) send(t *testing.T, kind string, data map[string]any) {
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

func (trial *chaliceMusicTrial) scene(t *testing.T, index int32, name string) {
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

func (trial *chaliceMusicTrial) clear(t *testing.T, names ...string) {
	t.Helper()
	for _, name := range names {
		trial.send(t, "strike.squad", map[string]any{"name": name, "sequence": 1, "generation": 7, "authorityGeneration": 7, "quota": []int{1}, "consumedByTemplate": []int{1}})
	}
}

var chaliceMusicKey = StorySensorKey{blightedChaliceMusicRegistry, 11, 10}

// Negatives force actual selected-account publication and decode the complete
// F11 vector. There is no sequence marker or server playback age to invent.
func (trial *chaliceMusicTrial) refreshMusic(t *testing.T, mask uint32) {
	t.Helper()
	mark := trial.MusicMark()
	trial.Refresh(t, 1)
	found := false
	for _, row := range trial.MusicObservations()[mark:] {
		if row.Key != chaliceMusicKey {
			continue
		}
		found = true
		if row.Role != 1 || !slices.Equal(row.State.Arguments, []uint32{mask}) {
			t.Fatal("wrong actual F11 music publication", mask, row)
		}
	}
	if !found {
		t.Fatal("refresh omitted complete music authority", mask)
	}
	retained, ok := trial.sessions[1].selectedCore.MissionAuthority[chaliceMusicKey].(MusicSensorState)
	if !ok || !slices.Equal(retained.Arguments, []uint32{mask}) {
		t.Fatal("wrong retained music vector", mask, retained)
	}
}

func (trial *chaliceMusicTrial) reopen(t *testing.T) {
	t.Helper()
	definition, _ := trial.activity.policy.gameDefinition()
	definition.ActivityHash = trial.activity.selection.ActivityHash
	runtime, err := game.OpenDefinition(t.Context(), trial.activity.id, trial.activity.owner, definition, trial.main.server.Store)
	if err != nil {
		t.Fatal(err)
	}
	trial.activity.game = runtime
	trial.send(t, "strike.observation.restarted", nil)
}

func (trial *chaliceMusicTrial) actor(t *testing.T, sequence, vitality int) {
	t.Helper()
	trial.send(t, "strike.actor", map[string]any{"name": "malok", "sequence": sequence,
		"generation": 7, "authorityGeneration": 7, "bodyVitality": vitality, "retired": false})
}

func (trial *chaliceMusicTrial) blight(t *testing.T, dead bool) {
	t.Helper()
	trial.send(t, "strike.object", map[string]any{"name": "entrance-blight", "sequence": trial.serial + 1,
		"generation": 7, "authorityGeneration": 7, "hasLiveEntity": false, "boundDead": dead})
}

func TestBlightedChaliceMusicEarnedProgressAndLifecycleThroughSelectedWriter(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newChaliceMusicTrial(t)
		trial.refreshMusic(t, 0)
		trial.send(t, "activity.ready", nil)
		trial.scene(t, 72, "shrine")
		trial.actor(t, 1, 3)
		trial.refreshMusic(t, 0)
		trial.scene(t, 112, "pits")
		trial.refreshMusic(t, 2)
		trial.send(t, "strike.scene.ready", map[string]any{"id": "wisdom", "epoch": -1})
		trial.send(t, "strike.object", map[string]any{"name": "husk-lock-1", "generation": 7,
			"authorityGeneration": 7, "interactionRevision": 4, "interactionActive": true})
		trial.refreshMusic(t, 2)
		trial.send(t, "strike.observation.restarted", nil)
		trial.reopen(t)
		trial.refreshMusic(t, 2)
		trial.clear(t, "opening-taken-left", "opening-taken-right")
		for wave := 1; wave <= 3; wave++ {
			names := []string{fmt.Sprintf("hive-thrall-%d", wave), fmt.Sprintf("hive-floor-%d", wave)}
			if wave > 1 {
				names = append(names, fmt.Sprintf("hive-upper-%d", wave))
			}
			trial.clear(t, names...)
			trial.send(t, "strike.object", map[string]any{"name": fmt.Sprintf("husk-lock-%d", wave),
				"generation": 7, "authorityGeneration": 7, "sequence": 2,
				"authorityInteractionRevision": 4, "authorityInteractionActive": false,
				"interactionRevision": 3, "interactionActive": true})
			trial.refreshMusic(t, 2)
			trial.send(t, "strike.object", map[string]any{"name": fmt.Sprintf("husk-lock-%d", wave),
				"generation": 7, "authorityGeneration": 7, "sequence": 3,
				"authorityInteractionRevision": 4, "authorityInteractionActive": false,
				"interactionRevision": 4, "interactionActive": true})
			if wave < 3 {
				trial.refreshMusic(t, 2)
			}
		}
		trial.refreshMusic(t, 0)
		trial.scene(t, 40, "wormway")
		trial.scene(t, 104, "wisdom")
		trial.scene(t, 72, "shrine")
		trial.actor(t, 2, 3)
		trial.blight(t, false)
		trial.refreshMusic(t, 0)
		trial.blight(t, true)
		trial.refreshMusic(t, 0)
		trial.clear(t, "shrine-worshipers")
		trial.refreshMusic(t, 8)
		trial.actor(t, 1, 15)
		trial.actor(t, 2, 11)
		trial.send(t, "strike.chalice.sense-complete", nil)
		trial.refreshMusic(t, 8)
		trial.send(t, "strike.actor", map[string]any{"name": "malok", "sequence": 3,
			"generation": 7, "authorityGeneration": 7, "bodyVitality": 3, "epoch": -1})
		trial.refreshMusic(t, 8)
		trial.actor(t, 3, 3)
		trial.send(t, "strike.chalice.sense-complete", nil)
		trial.refreshMusic(t, 16)
		trial.actor(t, 4, 14)
		trial.reopen(t)
		trial.refreshMusic(t, 16)
		wipe := func(epoch float64) {
			trial.send(t, "combat.report", map[string]any{"kind": "death", "checkpointWipe": true,
				"checkpointTarget": map[string]any{"scene": "shrine", "phase": "malok", "index": 72, "epoch": epoch}})
		}
		epoch := trial.activity.game.Snapshot().State["sceneEpoch"].(float64)
		wipe(epoch - 1)
		trial.refreshMusic(t, 16)
		wipe(epoch)
		trial.refreshMusic(t, 16)
		trial.send(t, "player.respawned", map[string]any{"checkpointCancelled": true, "epoch": -1})
		trial.refreshMusic(t, 16)
		trial.send(t, "player.respawned", map[string]any{"checkpointCancelled": true})
		trial.refreshMusic(t, 16)
		wipe(epoch)
		trial.refreshMusic(t, 16)
		trial.send(t, "player.respawned", nil)
		trial.refreshMusic(t, 16)
		wipe(epoch)
		trial.refreshMusic(t, 16)
		trial.send(t, "strike.checkpoint.retry", map[string]any{"epoch": epoch + 1})
		trial.refreshMusic(t, 0)
		trial.blight(t, true)
		trial.clear(t, "shrine-worshipers")
		trial.refreshMusic(t, 8)
		// Leaving a live attempt closes its handle. A return still requires
		// the real blight/worshiper premises before earning boss music again.
		trial.scene(t, 104, "wisdom")
		trial.refreshMusic(t, 0)
		trial.scene(t, 72, "shrine")
		trial.refreshMusic(t, 0)
		trial.blight(t, true)
		trial.clear(t, "shrine-worshipers")
		trial.actor(t, 1, 15)
		trial.actor(t, 2, 3)
		trial.send(t, "strike.chalice.sense-complete", nil)
		trial.refreshMusic(t, 16)
		trial.send(t, "strike.actor.killed", map[string]any{"name": "malok", "authorityGeneration": 7,
			"killed": true, "requiresDeathWitness": true})
		trial.refreshMusic(t, 16)
		trial.actor(t, 3, 0)
		trial.refreshMusic(t, 32)
		trial.reopen(t)
		trial.refreshMusic(t, 32)
		trial.send(t, "mission.countdown.elapsed", nil)
		trial.refreshMusic(t, 0)
		trial.send(t, "mission.countdown.elapsed", nil)
		trial.refreshMusic(t, 0)
		t.Logf("%d actual F11 writer records; gameplay phase %v", len(trial.MusicObservations()), trial.activity.game.Snapshot().State["phase"])
	})
}

func TestBlightedChaliceMusicOrdinaryAliasAndConstructorScope(t *testing.T) {
	scene, err := destinationPackageScene("blighted-chalice", 112)
	if err != nil {
		t.Fatal(err)
	}
	scene, err = blightedChaliceSceneGlobals(scene)
	if err != nil {
		t.Fatal(err)
	}
	for _, node := range []int16{87, 327, 335, 336} {
		definition := activityDefinitions[installedStrikeActivities[node].Selection]
		caps := map[string]bool{}
		for _, capability := range definition.Adapter.Definition().Commands {
			for _, name := range capability.Names {
				if strings.HasPrefix(name, "chalice-music-") {
					caps[name] = true
				}
			}
		}
		if (len(caps) == 5) != (node == 335) || node != 335 && len(caps) != 0 {
			t.Fatal("music producers escaped ordinary335 scope", node, caps)
		}
		spec := blightedChaliceSpec()
		initialize := spec.Initialize
		if node == 335 {
			initialize = blightedChaliceDirectorInitial
		}
		_, commands, err := initialize(scene)
		if err != nil {
			t.Fatal(node, err)
		}
		count := 0
		for _, command := range commands {
			if command.Family != 11 || command.Registry != blightedChaliceMusicRegistry || command.Name != "music" {
				continue
			}
			count++
			state, ok := command.State.(MusicSensorState)
			if !ok || !slices.Equal(state.Arguments, []uint32{0}) {
				t.Fatal("cold constructor did not close explicitly", command)
			}
		}
		want := 0
		if node == 335 {
			want = 1
		}
		if count != want {
			t.Fatal("constructor scope changed", node, count)
		}
	}
}

func TestBlightedChaliceMusicActualPrimaryReplacementRetainsEarnedSelection(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newChaliceMusicTrial(t)
		trial.send(t, "activity.ready", nil)
		trial.scene(t, 112, "pits")
		trial.refreshMusic(t, 2)
		old := trial.sessions[1]
		old.closed.Store(true)
		replacement, _ := admitGeneratedMissionForTest(t, trial.main, t.Name()+"/replacement", installedStrikeActivities[335].Selection, 5678)
		core := replacement.selectedCore
		defer core.Publication.stop()
		if !core.ResumedMission || core == old.selectedCore || core.ResumedScene != 112 {
			t.Fatal("test did not use supported new-primary restoration", core.ResumedScene)
		}
		body, err := core.buildDestinationSensorSnapshot(112, true, true)
		if err != nil {
			t.Fatal(err)
		}
		records, err := readInitialSensorRecords(body)
		if err != nil {
			t.Fatal(err)
		}
		state, err := readMusicSensorRecord(records[chaliceMusicKey])
		if err != nil || !slices.Equal(state.Arguments, []uint32{2}) {
			t.Fatal("replacement lost earned complete music vector", state, err)
		}
	})
}

func TestBlightedChaliceMusicLegacyCompletedSnapshotDoesNotInventEnding(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newChaliceMusicTrial(t)
		// An older completed save has gameplay completion but no evidence that
		// this finite F11 ending was earned. This is a declared migration
		// boundary, not a replay of a current Malok terminal or a seeded cue.
		snapshot := trial.activity.game.Snapshot()
		prior := snapshot.Revision
		snapshot.State["scene"] = "shrine"
		snapshot.State["phase"] = "mission_complete"
		snapshot.State["completed"] = true
		snapshot.State["gateComplete"] = true
		delete(snapshot.State, "musicEndingEarned")
		snapshot.Revision++
		body, err := json.Marshal(snapshot)
		if err != nil {
			t.Fatal(err)
		}
		if err := trial.main.server.Store.CommitGameState(t.Context(), snapshot.ID, prior, body,
			[]byte(`{"type":"test.legacy-completed-save"}`)); err != nil {
			t.Fatal(err)
		}
		trial.reopen(t)
		trial.refreshMusic(t, 0)
		trial.send(t, "strike.observation.restarted", nil)
		trial.refreshMusic(t, 0)
	})
}
