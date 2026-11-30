package bap

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"testing/synctest"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func dustSecondTryInput(t *testing.T, trial *dustMusicTrial, request SelectedAccountRequest) error {
	t.Helper()
	session := trial.sessions[1]
	if request.Kind == SAKind06 {
		if _, err := session.destinationCoreSensorFeedback(request); err != nil {
			return fmt.Errorf("native-schema feedback admission: %w", err)
		}
	}
	trial.activity.mu.Lock()
	err := trial.activity.input(trial.ctx, session, request)
	trial.activity.mu.Unlock()
	return err
}

func dustSecondInput(t *testing.T, trial *dustMusicTrial, request SelectedAccountRequest) {
	t.Helper()
	if err := dustSecondTryInput(t, trial, request); err != nil {
		t.Fatal("registered Dust input", err)
	}
}

func dustSecondFlayerTrial(t *testing.T) *dustMusicTrial {
	t.Helper()
	trial := newDustMusicTrialForOwner(t, 0x2000000011f35ec8)
	trial.send(t, "activity.ready", nil)
	trial.scene(t, 0, "palace")
	trial.toCortex(t)
	trial.cortexClear(t)
	trial.console(t, 4)
	return trial
}

func dustSecondActorRequest(t *testing.T, trial *dustMusicTrial, number int, body uint64, retired bool) SelectedAccountRequest {
	t.Helper()
	actor := dustPalaceFlayers[number]
	key, err := (storySensorCommand{Registry: dustPalaceCortex, Family: 2, Name: actor.Actor}).sensorKey("dust-palace")
	if err != nil {
		t.Fatal(err)
	}
	session := trial.sessions[1]
	state := session.selectedCore.MissionAuthority[key].(ActorSensorState)
	trial.serial++
	data := aKellRisingActorSense(t, key, *state.Generation, uint32(trial.serial+30000), body, retired)
	writeMSBUintBits(data, 0, 10, uint64(session.restorationWire().sensorEpoch)<<1)
	return NewSelectedAccountRequest(session.serviceToken, SAKind06, data, 0)
}

func dustSecondActor(t *testing.T, trial *dustMusicTrial, number int, body uint64, retired bool) {
	t.Helper()
	dustSecondInput(t, trial, dustSecondActorRequest(t, trial, number, body, retired))
}

// Rebind the independent ordinary terminal schema to the source-qualified
// Flayer member/combatant and map. This is a generated stimulus, not retail Dust.
func dustSecondTerminal(t *testing.T, trial *dustMusicTrial, number int) SelectedAccountRequest {
	t.Helper()
	fixture := loadDarkbladeTerminalFixture(t)
	raw, err := hex.DecodeString(fixture.Frames[5].RequestBodyHex)
	if err != nil {
		t.Fatal(err)
	}
	actor := dustPalaceFlayers[number]
	trial.serial++
	request := gateLordAVNativeTerminal(t, raw, gateLordFixedActor{Member: actor.Member, Combatant: actor.Combatant, Map: 5}, uint32(trial.serial+40000))
	request.ServiceToken = trial.sessions[1].serviceToken
	incident, err := DecodeStoryIncident(request.Body)
	if err != nil {
		t.Fatal(err)
	}
	report, err := DecodeCombatIncident(incident)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("DUST_SECOND_TERMINAL subject=%x owner=%x member=%x", report.Context.Header.Subject.Key, trial.sessions[1].selectedCore.Join.Identity.CharacterKey, actor.Member)
	dustSecondInput(t, trial, request)
	return request
}

func TestDustPalaceSecondPassRequiredFlayerRecoveryActualIngress(t *testing.T) {
	for _, retired := range []bool{false, true} {
		t.Run(fmt.Sprint("retired-", retired), func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				trial := newDustMusicTrialForOwner(t, 0x2000000011f35ec8)
				trial.send(t, "activity.ready", nil)
				trial.scene(t, 0, "palace")
				trial.toCortex(t)
				trial.cortexClear(t)
				trial.console(t, 4)
				core := trial.sessions[1].selectedCore
				key := StorySensorKey{dustPalaceCortex, 2, 25}
				before := core.MissionAuthority[key].(ActorSensorState)
				// One independently named Flayer is actually earned before the
				// observer changes; another survives, and a third may be unavailable.
				dustSecondActor(t, trial, 0, 13, false)
				dustSecondTerminal(t, trial, 0)
				dustSecondActor(t, trial, 0, 0, true)
				deaths := trial.activity.game.Snapshot().State["deadFlayers"].(map[string]any)
				if deaths["arc-flayer"] != true || deaths["solar-flayer"] == true {
					t.Fatal("distinct native terminal did not earn only Arc Flayer", deaths, trial.activity.game.Snapshot().State["actors"])
				}
				dustSecondActor(t, trial, 1, 13, false)
				dustSecondActor(t, trial, 2, 13, false)
				if retired {
					dustSecondActor(t, trial, 1, 0, true)
				}
				parent := core.MissionAuthority[StorySensorKey{dustPalaceCortex, 1, 24}]
				living := core.MissionAuthority[StorySensorKey{dustPalaceCortex, 2, 27}]
				music := core.MissionAuthority[StorySensorKey{dustPalaceMusicRegistry, 5, 1}]
				if err := trial.activity.policy.Adapter.Resume(trial.ctx, trial.activity, "dust-observer-first"); err != nil {
					t.Fatal(err)
				}
				trial.scene(t, 40, "cortex")
				after := core.MissionAuthority[key].(ActorSensorState)
				if retired && *after.Generation <= *before.Generation || !retired && *after.Generation != *before.Generation {
					t.Fatalf("required Flayer unavailable or living survivor recreated: retired=%t before=%d after=%d", retired, *before.Generation, *after.Generation)
				}
				if !reflect.DeepEqual(parent, core.MissionAuthority[StorySensorKey{dustPalaceCortex, 1, 24}]) ||
					!reflect.DeepEqual(living, core.MissionAuthority[StorySensorKey{dustPalaceCortex, 2, 27}]) ||
					!reflect.DeepEqual(music, core.MissionAuthority[StorySensorKey{dustPalaceMusicRegistry, 5, 1}]) {
					t.Fatal("individual recovery changed parent, living peer or retained music")
				}
				for _, id := range []string{"dust-observer-second", "dust-observer-third"} {
					if err := trial.activity.policy.Adapter.Resume(trial.ctx, trial.activity, id); err != nil {
						t.Fatal(err)
					}
					trial.scene(t, 40, "cortex")
					if !reflect.DeepEqual(after, core.MissionAuthority[key]) {
						t.Fatal("repeat reset reused stale retirement")
					}
				}
				deaths = trial.activity.game.Snapshot().State["deadFlayers"].(map[string]any)
				if deaths["arc-flayer"] != true || deaths["solar-flayer"] == true || deaths["void-flayer"] == true {
					t.Fatal("observer changed independently earned deaths", deaths)
				}
				dustSecondActor(t, trial, 1, 13, false)
				dustSecondTerminal(t, trial, 1)
				dustSecondActor(t, trial, 1, 0, true)
				dustSecondActor(t, trial, 2, 13, false)
				dustSecondTerminal(t, trial, 2)
				dustSecondActor(t, trial, 2, 0, true)
				if trial.activity.game.Snapshot().State["completed"] != true {
					t.Fatal("new native terminals did not finish all three Flayers")
				}
				trial.send(t, "mission.countdown.elapsed", nil)
				data, err := json.Marshal(map[string]any{"retired": retired, "before_generation": *before.Generation,
					"after_generation": *after.Generation, "populations": trial.PopulationObservations(),
					"presentation": trial.Observations(), "state": trial.activity.game.Snapshot().State})
				if err != nil {
					t.Fatal(err)
				}
				t.Logf("DUST_SECOND_RECOVERY_WRITER %s", data)
			})
		})
	}
}

func TestDustPalaceSecondPassRecoveryWaitsAndFrozenRetry(t *testing.T) {
	for _, failure := range []string{"unstarted", "unknown Current", "failed write"} {
		t.Run(failure, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				trial := dustSecondFlayerTrial(t)
				activity, session := trial.activity, trial.sessions[1]
				core := session.selectedCore
				key := StorySensorKey{dustPalaceCortex, 2, 25}
				dustSecondActor(t, trial, 1, 13, false)
				dustSecondActor(t, trial, 1, 0, true)
				before := core.MissionAuthority[key].(ActorSensorState)
				musicKey := StorySensorKey{dustPalaceMusicRegistry, 5, 1}
				music := core.MissionAuthority[musicKey]
				project := activity.policy.Adapter.Project
				injected := false
				activity.policy.Adapter.Project = func(ctx context.Context, a *activityInstance, command game.Command, state map[string]any) error {
					if command.Objective == "flayer-recover/solar-flayer" && !injected {
						injected = true
						switch failure {
						case "unstarted":
							core.Story.Started = false
						case "unknown Current":
							session.restorationWire().current = &bubbleReference{Index: -1, Ordinal: -1}
						case "failed write":
							trial.connections[1].fail.Store(true)
						}
					}
					return project(ctx, a, command, state)
				}
				if err := activity.policy.Adapter.Resume(trial.ctx, activity, failure); err != nil {
					t.Fatal(err)
				}
				err := activity.drain(trial.ctx)
				if err == nil || !injected || failure != "failed write" && !errors.Is(err, errStoryStreamPending) {
					t.Fatal("recovery did not wait for readiness/delivery", err, injected)
				}
				published := activity.publishedStrikeCaptureAuthority(session, core, key).(ActorSensorState)
				if *published.Generation != *before.Generation || len(activity.game.Snapshot().Pending) == 0 {
					t.Fatal("failed delivery gained publication or consumed durable intent", published)
				}
				// Observer reset may append valid idempotent music restores. Freeze
				// the required-life commands and verify the retained music age.
				recoveryCommands := func() []game.Command {
					var commands []game.Command
					for _, command := range activity.game.Snapshot().Pending {
						if strings.HasPrefix(command.Objective, "flayer-recover/") {
							commands = append(commands, command)
						}
					}
					return commands
				}
				frozen := recoveryCommands()
				for _, id := range []string{"repeat-reset-one", "repeat-reset-two"} {
					if err := activity.policy.Adapter.Resume(trial.ctx, activity, id); err != nil {
						t.Fatal(err)
					}
					if !reflect.DeepEqual(frozen, recoveryCommands()) {
						t.Fatal("reset duplicated the frozen recovery request", frozen, recoveryCommands())
					}
				}
				core.Story.Started = true
				session.restorationWire().current = &bubbleReference{Index: 40, Ordinal: 40, Kind: 1}
				trial.connections[1].fail.Store(false)
				if err := activity.drain(trial.ctx); err != nil {
					t.Fatal("retry", err)
				}
				after := core.MissionAuthority[key].(ActorSensorState)
				if *after.Generation != *before.Generation+1 || activity.game.Snapshot().State["completed"] == true {
					t.Fatal("retry did not renew exactly one unearned life", before, after)
				}
				if !reflect.DeepEqual(music, core.MissionAuthority[musicKey]) {
					t.Fatal("retry changed retained music lifetime/age", music, core.MissionAuthority[musicKey])
				}
				t.Logf("DUST_SECOND_HELD_RECOVERY failure=%q before=%d after=%d frozen=%v", failure, *before.Generation, *after.Generation, frozen)
			})
		})
	}
}

func dustSecondReplace(t *testing.T, trial *dustMusicTrial, number int, before ActorSensorState) {
	t.Helper()
	old := trial.sessions[1]
	old.closed.Store(true)
	next, request := admitGeneratedMissionForTest(t, trial.main, fmt.Sprintf("dust-replacement-%d", number), trial.activity.selection, old.selectedCore.Join.Identity.ConnectionIdentity+1)
	if err := next.attachGeneratedMission("dust-palace"); err != nil {
		t.Fatal(err)
	}
	next.lifetime = trial.ctx
	connection := &retailPresentationConn{}
	next.conn, next.outbound = connection, make(chan outboundBatch, 8)
	next.crypto, next.cryptoReady = newSessionCryptoFromPlaintext(sessionPlaintext()), true
	writerCtx, cancel := context.WithCancel(trial.ctx)
	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			select {
			case <-writerCtx.Done():
				return
			case batch := <-next.outbound:
				err := next.writeMessages(batch.messages)
				if err == nil {
					err = trial.record(1, batch.messages)
				}
				if batch.done != nil {
					batch.done <- err
				}
			}
		}
	}()
	t.Cleanup(func() { cancel(); <-done })
	trial.sessions[1], trial.connections[1] = next, connection
	// A replacement has its own real resource join. Declare the same normal
	// preparation used by the original full-walkthrough fixture for rewards.
	trial.main.resourceActivity.prepare(next.resourceJoinGeneration, next.selectedCore.Join.ServiceToken)
	rows, err := next.publishSelectedAccountCore(request)
	if err != nil {
		t.Fatal(err)
	}
	if err := next.writeMessages(selectedAccountResponseBatch(rows)); err != nil {
		t.Fatal(err)
	}
	core := next.selectedCore
	key := StorySensorKey{dustPalaceCortex, 2, 25}
	unchanged := func(stage string) {
		t.Helper()
		state := core.MissionAuthority[key].(ActorSensorState)
		if *state.Generation != *before.Generation {
			t.Fatal(stage, "renewed required life before Started", before, state)
		}
	}
	unchanged("published baseline")
	current := movieCurrentRequest(request, 40, core.Load.Goal.Hash)
	if err := next.handleSelectedAccount(trial.ctx, Plaintext{Payload: current.Marshal()}); err != nil {
		t.Fatal("Current constructor", err)
	}
	startupLoad(t, next, request, trial.ctx, 3, core.Load.Goal)
	if _, err := next.handleSelectedAccountCore(trial.ctx, startupLoadRequest(request, 0, core.Load.Goal)); err != nil {
		t.Fatal(err)
	}
	if err := next.flushSelectedAccountPublication(trial.ctx, core); err != nil {
		t.Fatal(err)
	}
	for _, started := range []bool{false, true} {
		player := core.primaryPlayerSensorKey()
		ready := startupPlayerSensorRequest(t, request, player, 5, core.Senses[player].Sequence+1, true, started)
		writeMSBUintBits(ready.Body, 0, 10, uint64(next.restorationWire().sensorEpoch)<<1)
		if err := next.handleSelectedAccount(trial.ctx, Plaintext{Payload: ready.Marshal()}); err != nil {
			t.Fatal("actual replacement player C06", started, err)
		}
		if !started {
			unchanged("Ready only")
		}
	}
	after := core.MissionAuthority[key].(ActorSensorState)
	if *after.Generation != *before.Generation+1 {
		t.Fatal("fresh Started did not renew required Solar exactly once", before, after, trial.activity.game.Snapshot().State)
	}
}

func TestDustPalaceSecondPassTwicePrimaryReplacementAndFreshTerminal(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := dustSecondFlayerTrial(t)
		dustSecondActor(t, trial, 0, 13, false)
		dustSecondTerminal(t, trial, 0)
		dustSecondActor(t, trial, 0, 0, true)
		dustSecondActor(t, trial, 2, 13, false)
		var late SelectedAccountRequest
		for replacement := 1; replacement <= 2; replacement++ {
			dustSecondActor(t, trial, 1, 13, false)
			dustSecondActor(t, trial, 1, 0, true)
			late = dustSecondTerminal(t, trial, 1)
			before := trial.sessions[1].selectedCore.MissionAuthority[StorySensorKey{dustPalaceCortex, 2, 25}].(ActorSensorState)
			living := trial.sessions[1].selectedCore.MissionAuthority[StorySensorKey{dustPalaceCortex, 2, 27}]
			dustSecondReplace(t, trial, replacement, before)
			if !reflect.DeepEqual(living, trial.sessions[1].selectedCore.MissionAuthority[StorySensorKey{dustPalaceCortex, 2, 27}]) {
				t.Fatal("replacement renewed living Void peer")
			}
			deaths := trial.activity.game.Snapshot().State["deadFlayers"].(map[string]any)
			if deaths["arc-flayer"] != true || deaths["solar-flayer"] == true {
				t.Fatal("replacement lost earned Arc or granted late Solar", deaths)
			}
		}
		dustSecondActor(t, trial, 1, 13, false)
		late.ServiceToken = trial.sessions[1].serviceToken
		dustSecondInput(t, trial, late)
		if trial.activity.game.Snapshot().State["deadFlayers"].(map[string]any)["solar-flayer"] == true {
			t.Fatal("old terminal occurrence earned renewed life")
		}
		dustSecondTerminal(t, trial, 1)
		dustSecondActor(t, trial, 1, 0, true)
		dustSecondActor(t, trial, 2, 13, false)
		dustSecondTerminal(t, trial, 2)
		dustSecondActor(t, trial, 2, 0, true)
		if trial.activity.game.Snapshot().State["completed"] != true {
			t.Fatal("fresh native terminals did not complete after two replacements")
		}
		t.Logf("DUST_SECOND_TWICE_C03_WRITER populations=%v", trial.PopulationObservations())
	})
}

func TestDustPalaceSecondPassUnqualifiedRetirementCannotRecover(t *testing.T) {
	for _, admission := range []string{"unpublished", "unstarted", "foreign selection", "foreign Current"} {
		t.Run(admission, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				trial := dustSecondFlayerTrial(t)
				session := trial.sessions[1]
				core, wire := session.selectedCore, session.restorationWire()
				key := StorySensorKey{dustPalaceCortex, 2, 25}
				dustSecondActor(t, trial, 1, 13, false)
				before := core.MissionAuthority[key].(ActorSensorState)
				request := dustSecondActorRequest(t, trial, 1, 0, true)
				switch admission {
				case "unpublished":
					core.Published = false
				case "unstarted":
					core.Story.Started = false
				case "foreign selection":
					core.Selection.ActivityHash ^= 1
				case "foreign Current":
					wire.current = &bubbleReference{Index: 17, Ordinal: 17, Kind: 1}
				}
				inputErr := dustSecondTryInput(t, trial, request)
				switch admission {
				case "unpublished":
					if inputErr == nil || !strings.Contains(inputErr.Error(), "observation before publication") {
						t.Fatal("unpublished feedback admission control", inputErr)
					}
				case "foreign Current":
					if inputErr == nil || !strings.Contains(inputErr.Error(), "no dust-palace authored scene") {
						t.Fatal("foreign Current feedback admission control", inputErr)
					}
				default:
					if inputErr != nil && !errors.Is(inputErr, errStoryStreamPending) {
						t.Fatal(inputErr)
					}
				}
				core.Published, core.Story.Started = true, true
				core.Selection = trial.activity.selection
				wire.current = &bubbleReference{Index: 40, Ordinal: 40, Kind: 1}
				if err := trial.activity.policy.Adapter.Resume(trial.ctx, trial.activity, admission); err != nil {
					t.Fatal(err)
				}
				if err := trial.activity.drain(trial.ctx); err != nil {
					t.Fatal(err)
				}
				if after := core.MissionAuthority[key].(ActorSensorState); *after.Generation != *before.Generation {
					t.Fatal("unqualified source feedback renewed a required life", admission, before, after)
				}
			})
		})
	}
}

func TestDustPalaceSecondPassCheckpointAndFreshArenaBoundaries(t *testing.T) {
	for _, boundary := range []string{"pending cancel", "legacy respawn", "committed retry", "fresh arena"} {
		t.Run(boundary, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				trial := dustSecondFlayerTrial(t)
				dustSecondActor(t, trial, 0, 13, false)
				dustSecondTerminal(t, trial, 0)
				dustSecondActor(t, trial, 0, 0, true)
				dustSecondActor(t, trial, 1, 13, false)
				dustSecondActor(t, trial, 1, 0, true)
				core := trial.sessions[1].selectedCore
				key := StorySensorKey{dustPalaceCortex, 2, 25}
				before := core.MissionAuthority[key].(ActorSensorState)
				state := trial.activity.game.Snapshot().State
				epoch, observation := state["sceneEpoch"].(float64), state["observationEpoch"]
				if boundary == "fresh arena" {
					trial.scene(t, 136, "overwatch")
					trial.scene(t, 40, "cortex")
				} else {
					death := map[string]any{"kind": "death", "solo": true, "checkpointWipe": true}
					if boundary != "legacy respawn" {
						death["checkpointTarget"] = map[string]any{"scene": "cortex", "phase": "flayers", "index": 40, "epoch": epoch}
					}
					trial.send(t, "combat.report", death)
					if trial.activity.game.Snapshot().State["interrupted"] != true {
						t.Fatal("fixture did not qualify interruption")
					}
					switch boundary {
					case "pending cancel":
						trial.send(t, "player.respawned", map[string]any{"checkpointCancelled": true})
					case "legacy respawn":
						trial.send(t, "player.respawned", nil)
					case "committed retry":
						trial.send(t, "strike.checkpoint.retry", map[string]any{"epoch": epoch + 1})
					}
				}
				state = trial.activity.game.Snapshot().State
				after := core.MissionAuthority[key].(ActorSensorState)
				deaths := state["deadFlayers"].(map[string]any)
				switch boundary {
				case "pending cancel":
					if !reflect.DeepEqual(before, after) || observation != state["observationEpoch"] || deaths["arc-flayer"] != true {
						t.Fatal("pending cancellation changed life, observation or earned peer", before, after, state)
					}
				case "legacy respawn":
					if *after.Generation != *before.Generation+1 || deaths["arc-flayer"] != true || deaths["solar-flayer"] == true {
						t.Fatal("legacy proof reset stranded required life or changed earned peers", before, after, state)
					}
					trial.send(t, "player.respawned", nil)
					if !reflect.DeepEqual(after, core.MissionAuthority[key]) {
						t.Fatal("duplicate legacy respawn repeated recovery")
					}
				default:
					requests, _ := state["flayerRecoveries"].(map[string]any)
					proofs, _ := state["flayerRetirements"].(map[string]any)
					if state["phase"] != "clear-approach" || len(deaths) != 0 || len(requests) != 0 || len(proofs) != 0 || state["doorsOpened"] != float64(3) {
						t.Fatal("new attempt retained old Flayer credit/proof or lost earned doors", state)
					}
				}
			})
		})
	}
}
