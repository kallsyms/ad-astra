package bap

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func saberMusicState(t *testing.T, trial *earnedCheckpointTrial, want uint32) []storySensorCommand {
	t.Helper()
	commands, err := trial.spec.Effects(game.Command{Type: "objective.activate", Objective: "carry"}, trial.runtime.Snapshot().State)
	if err != nil || len(commands) == 0 {
		t.Fatal("real objective projection missing", err)
	}
	var music []storySensorCommand
	for _, command := range commands {
		if command.Family == 5 && (command.Name == "cue1" || command.Name == "cue2") {
			t.Fatal("legacy music duplicates the F11 owner", command)
		}
		if command.Family != 11 {
			continue
		}
		if command.Name != "music" || !reflect.DeepEqual(command.State, MusicSensorState{Arguments: []uint32{want}}) {
			t.Fatal("earned F11 choice mismatch", trial.runtime.Snapshot().State, want, command)
		}
		music = append(music, command)
	}
	if len(music) != 1 {
		t.Fatal("music owner was omitted or duplicated", commands)
	}
	return music
}

func saberMusicCarry(trial *earnedCheckpointTrial, generation int, parent bool) {
	trial.t.Helper()
	data := map[string]any{"name": "seraph_carry", "generation": generation, "authorityGeneration": 4,
		"hasLiveEntity": true, "hasParent": parent, "parentIsSelectedCharacter": parent, "parentCharacterKey": "2000000011f35ec8",
		"parentPlayerSensor": map[string]any{"registry": 0x4786c0e0, "family": 12, "index": 5}}
	if !parent {
		data["parentCharacterKey"] = "0000000000000000"
		delete(data, "parentPlayerSensor")
	}
	trial.send("strike.object", data)
}

func runSaberMusicMission(t *testing.T, verify bool) {
	t.Helper()
	trial := newEarnedCheckpointTrial(t, fallenSaberDefinition(), fallenSaberSpec())
	last := 0
	var emissions []map[string]any
	observe := func(label string, want uint32) {
		t.Helper()
		if verify {
			saberMusicState(t, trial, want)
		}
		snapshot := trial.runtime.Snapshot()
		for _, pending := range snapshot.Pending[last:] {
			if pending.Type != "objective.activate" && pending.Type != "objective.complete" && pending.Type != "encounter.activate" ||
				len(pending.Objective) >= 7 && pending.Objective[:7] == "strike." {
				continue
			}
			commands, err := trial.spec.Effects(pending, snapshot.State)
			if err != nil {
				t.Fatal(err)
			}
			for _, command := range commands {
				if command.Family != 5 && command.Family != 11 {
					continue
				}
				key, err := command.sensorKey("fallen-saber")
				if err != nil {
					t.Fatal(err)
				}
				emission := map[string]any{"controller_key": fmt.Sprintf("%08x:%d:%d", key.Key, key.Variant, key.Index), "controller_name": command.Name, "scene": snapshot.State["scene"], "source": label}
				switch state := command.State.(type) {
				case SequenceSensorState:
					emission["marker"], emission["arguments"] = state.Marker, state.Arguments
				case MusicSensorState:
					emission["arguments"] = state.Arguments
				default:
					t.Fatal("unexpected presentation state", command)
				}
				emissions = append(emissions, emission)
			}
		}
		last = len(snapshot.Pending)
	}
	// The evidence export remains diagnostic on the old-source control. The
	// second test below makes missing production music an executable failure.
	trial.send("strike.scene.ready", map[string]any{"id": "warsat"})
	observe("await-ghost", 1)
	trial.send("strike.object", map[string]any{"name": "warsat_ghost", "atUnixMilli": 1000, "generation": 4, "authorityGeneration": 4,
		"authorityInteractionRevision": 1, "authorityInteractionActive": false, "interactionRevision": 1, "interactionActive": true})
	trial.send("strike.monitor", map[string]any{"name": "warsat_ring", "count": 1, "atUnixMilli": 1000})
	observe("earned-warsat-defense", 4)
	earnSaberCheckpointCapture(trial)
	observe("capture-complete", 0)
	trial.send("strike.ghost-link", map[string]any{"name": "shore_ghost", "restartRevision": 1, "authorityRevision": 1, "scanning": false, "normalizedProgress": 1.05})
	trial.send("strike.scene.ready", map[string]any{"id": "bunker"})
	observe("earned-bunker-defense", 32)
	trial.clear("sq_mind_a_fodder", "sq_mind_a_fallen", "sq_mind_a_fallen_1", "sq_mind_a_fallen_anchor")
	trial.send("strike.object", map[string]any{"name": "coolant", "generation": 4, "authorityGeneration": 4, "hasLiveEntity": false, "boundDead": true})
	observe("carry-without-parent", 32)
	saberMusicCarry(trial, 3, true)
	observe("stale-parent", 32)
	saberMusicCarry(trial, 4, true)
	observe("carried-arc-hall", 32)
	trial.send("strike.observation.restarted", nil)
	observe("observer-restart-retains-carry-music", 32)
	saberMusicCarry(trial, 4, false)
	observe("accepted-drop", 32)
	saberMusicCarry(trial, 4, true)
	observe("accepted-pickup", 32)
	trial.send("strike.object", map[string]any{"name": "deposit", "generation": 4, "authorityGeneration": 4,
		"authorityInteractionRevision": 2, "authorityInteractionActive": false, "interactionRevision": 2, "interactionActive": true})
	trial.send("strike.scene.ready", map[string]any{"id": "arena"})
	observe("arena-guards", 0)
	trial.clear("sq_intro_servitor_1", "sq_intro_servitor_2")
	observe("earned-boss", 128)
	trial.killFixed(40, "saber")
	observe("boss-death", 512)
	trial.send("mission.countdown.elapsed", nil)
	if trial.runtime.Snapshot().State["phase"] != "postgame" {
		t.Fatal("music diagnostic changed the real mission route", trial.runtime.Snapshot().State)
	}
	data, err := json.Marshal(map[string]any{"runtime_kind": "offline_contract_driver", "presentation_emissions": emissions,
		"limits": []string{"Real registered script and production effects with synthetic earned inputs", "Source-linked F11 music; no retail/native audio execution or clock registration"}})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("SABER_MUSIC_RUNTIME %s", data)
}

func TestFallenSaberMusicFullRuntimeEvidence(t *testing.T) {
	runSaberMusicMission(t, false)
}

func TestFallenSaberMusicEarnedWarsatCarryBossAndCleanup(t *testing.T) {
	runSaberMusicMission(t, true)
}

func TestFallenSaberMusicFreshIntroRetiresOnDepartureCombatAndWipe(t *testing.T) {
	trial := newEarnedCheckpointTrial(t, fallenSaberDefinition(), fallenSaberSpec())
	trial.send("strike.scene.ready", map[string]any{"id": "route-11"})
	saberMusicState(t, trial, 1)
	trial.send("strike.observation.restarted", nil)
	saberMusicState(t, trial, 1)
	trial.send("strike.scene.ready", map[string]any{"id": "route-12", "epoch": -1})
	saberMusicState(t, trial, 1)
	trial.send("strike.scene.ready", map[string]any{"id": "route-12"})
	saberMusicState(t, trial, 0)
	trial.send("strike.scene.ready", map[string]any{"id": "route-11"})
	trial.send("activity.ready", nil)
	saberMusicState(t, trial, 0)
	// A legacy already-arrived state lacks the newly earned intro flag. Force a
	// real objective projection rather than passing a vacuous no-command check.
	commands, err := fallenSaberEffects(game.Command{Type: "objective.activate", Objective: "carry"}, map[string]any{"phase": "reach_warsat", "scene": "route-11"})
	if err != nil || len(commands) == 0 {
		t.Fatal(err)
	}
	for _, command := range commands {
		if command.Family == 11 && !reflect.DeepEqual(command.State, MusicSensorState{Arguments: []uint32{0}}) {
			t.Fatal("legacy state replayed opening music", command)
		}
	}
	legacyCompleted, err := fallenSaberEffects(game.Command{Type: "objective.activate", Objective: "carry"}, map[string]any{"scene": "arena", "phase": "postgame", "completed": true})
	if err != nil || len(legacyCompleted) == 0 {
		t.Fatal(err)
	}
	for _, command := range legacyCompleted {
		if command.Family == 11 && !reflect.DeepEqual(command.State, MusicSensorState{Arguments: []uint32{0}}) {
			t.Fatal("legacy completion gained a new finite ending", command)
		}
	}
	for _, combat := range []bool{false, true} {
		t.Run(fmt.Sprint("wipe-after-combat-", combat), func(t *testing.T) {
			fresh := newEarnedCheckpointTrial(t, fallenSaberDefinition(), fallenSaberSpec())
			fresh.send("strike.scene.ready", map[string]any{"id": "warsat"})
			saberMusicState(t, fresh, 1)
			if combat {
				fresh.send("strike.object", map[string]any{"name": "warsat_ghost", "atUnixMilli": 1000, "generation": 4, "authorityGeneration": 4, "authorityInteractionRevision": 1, "authorityInteractionActive": false, "interactionRevision": 1, "interactionActive": true})
				saberMusicState(t, fresh, 4)
			}
			fresh.death()
			saberMusicState(t, fresh, 0)
			fresh.send("player.respawned", map[string]any{"checkpointCancelled": true})
			if combat {
				saberMusicState(t, fresh, 4)
			} else {
				saberMusicState(t, fresh, 0)
			}
			fresh.death()
			fresh.resetRetry(120)
			saberMusicState(t, fresh, 0)
		})
	}
}

func TestFallenSaberMusicRetainsArgumentsAcrossActualReplacementAndResume(t *testing.T) {
	trial, store := saberAudioArenaTrial(t, false)
	saberMusicState(t, trial, 0)
	trial.clear("sq_intro_servitor_1")
	saberMusicState(t, trial, 0)
	trial.clear("sq_intro_servitor_2")
	saberMusicState(t, trial, 128)
	trial.send("strike.actor", map[string]any{"name": "saber", "generation": 4, "authorityGeneration": 4, "bodyVitality": 5, "retired": false})
	music := saberMusicState(t, trial, 256)
	saved := trial.runtime.Snapshot()
	reopened, err := game.OpenDefinition(t.Context(), saved.ID, saved.Owner, trial.spec.Definition(), store)
	if err != nil {
		t.Fatal(err)
	}
	trial.runtime = reopened
	trial.send("strike.observation.restarted", nil)
	saberMusicState(t, trial, 256)
	selection := installedStrikeActivities[285].Selection
	main := newPeerPublicationSession(t, NewRegistry(), nil, t.Name())
	_, _ = main.resourceActivity.selectActivity(selection)
	activity := &activityInstance{kind: "fallen-saber", id: t.Name(), game: trial.runtime, policy: &trial.activity}
	main.activity = activity
	primary, _ := admitGeneratedMissionForTest(t, main, "saber-f11-primary", selection)
	if err := primary.attachGeneratedMission("fallen-saber"); err != nil {
		t.Fatal(err)
	}
	key := StorySensorKey{0x43d0e587, 11, 45}
	prepare := func(session *Session) {
		t.Helper()
		scene, err := destinationPackageScene("fallen-saber", 40)
		if err != nil {
			t.Fatal(err)
		}
		if err := fallenSaberDefinition().Adapter.InitializeScene(session.selectedCore, scene); err != nil {
			t.Fatal(err)
		}
		session.selectedCore.Published, session.selectedCore.ClientSceneInitialized = true, true
		session.towerBubble.current = &bubbleReference{Index: 40}
		admitStrikePresentationSceneForTest(t, session)
		session.outbound = make(chan outboundBatch, 8)
		session.conn = &storyPartialWriteConn{}
		session.cryptoReady, session.crypto = true, newSessionCryptoFromPlaintext(sessionPlaintext())
	}
	publication := 0
	project := func(session *Session, label string, commands []storySensorCommand, want uint32) {
		t.Helper()
		publication++
		records, err := runEchoOptionalPublication(t, session, func(ctx context.Context) error {
			return activity.projectStoryCommands(ctx, fmt.Sprintf("%s-%d", label, publication), commands)
		})
		if err != nil {
			t.Fatal(err)
		}
		found := 0
		for _, record := range records {
			if record.Key.Key == 0x43d0e587 && record.Key.Variant == 5 && (record.Key.Index == 0 || record.Key.Index == 1) {
				t.Fatal("legacy F5 music still emitted", record)
			}
			if record.Key != key {
				continue
			}
			state, err := readMusicSensorRecord(record.initialSensorRecord)
			if err != nil || !reflect.DeepEqual(state.Arguments, []uint32{want}) {
				t.Fatal("actual writer omitted retained full music argument", label, state, err)
			}
			found++
		}
		if found != 1 {
			t.Fatal("missing or duplicate F11 writer record", label, records)
		}
	}
	prepare(primary)
	if !reflect.DeepEqual(primary.selectedCore.MissionAuthority[key], MusicSensorState{Arguments: []uint32{0}}) {
		t.Fatal("cold constructor did not stop F11")
	}
	project(primary, "boss", music, 256)
	primary.closed.Store(true)
	replacement, _ := admitGeneratedMissionForTest(t, main, "saber-f11-replacement", selection)
	if err := replacement.attachGeneratedMission("fallen-saber"); err != nil {
		t.Fatal(err)
	}
	if replacement.selectedCore == primary.selectedCore || !replacement.selectedCore.ResumedMission {
		t.Fatal("test did not replace the actual primary core")
	}
	prepare(replacement)
	if !reflect.DeepEqual(replacement.selectedCore.MissionAuthority[key], MusicSensorState{Arguments: []uint32{256}}) {
		t.Fatal("replacement constructor replayed early music", replacement.selectedCore.MissionAuthority[key])
	}
	project(replacement, "restore", saberMusicState(t, trial, 256), 256)
	resume := func(cancelled bool) {
		t.Helper()
		pending := len(trial.runtime.Snapshot().Pending)
		trial.send("player.respawned", map[string]any{"checkpointCancelled": cancelled})
		snapshot := trial.runtime.Snapshot()
		var commands []storySensorCommand
		for _, command := range snapshot.Pending[pending:] {
			if command.Type == "encounter.activate" && command.Objective == "music-state" {
				out, err := trial.spec.Effects(command, snapshot.State)
				if err != nil {
					t.Fatal(err)
				}
				commands = append(commands, out...)
			}
		}
		if len(commands) == 0 {
			t.Fatal("resume omitted its music producer")
		}
		project(replacement, "resume", commands, 256)
	}
	trial.death()
	resume(true) // An undelivered stop must not invent an empty vector.
	for _, cancelled := range []bool{true, false} {
		trial.death()
		project(replacement, "interruption", saberMusicState(t, trial, 0), 0)
		trial.send("player.respawned", map[string]any{"checkpointCancelled": cancelled, "epoch": -1})
		saberMusicState(t, trial, 0)
		trial.send("player.respawned", map[string]any{"checkpointCancelled": cancelled, "scene": "bunker"})
		saberMusicState(t, trial, 0)
		resume(cancelled)
	}
	trial.send("strike.scene.ready", map[string]any{"id": "route-12"})
	project(replacement, "owned-departure", saberMusicState(t, trial, 0), 0)
	trial.send("strike.scene.ready", map[string]any{"id": "arena"})
	project(replacement, "return", saberMusicState(t, trial, 256), 256)
	trial.death()
	project(replacement, "wipe", saberMusicState(t, trial, 0), 0)
	trial.resetRetry(40)
	project(replacement, "retry-guards", saberMusicState(t, trial, 0), 0)
	trial.clear("sq_intro_servitor_1", "sq_intro_servitor_2")
	project(replacement, "earned-retry", saberMusicState(t, trial, 128), 128)
	quest := fallenSaberSleeperQuestDefinition()
	commands, err := quest.Adapter.inventorySpec.Effects(game.Command{Type: "objective.activate", Objective: "saber"}, trial.runtime.Snapshot().State)
	if err != nil || len(commands) == 0 {
		t.Fatal(err)
	}
	for _, command := range commands {
		if command.Family == 11 || command.Family == 5 && (command.Name == "cue1" || command.Name == "cue2") {
			t.Fatal("ordinary music leaked to Sleeper286", command)
		}
	}
}
