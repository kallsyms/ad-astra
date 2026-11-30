package bap

import (
	"bytes"
	"fmt"
	"reflect"
	"slices"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func echoCheckpointDeposit(trial *earnedCheckpointTrial, name string) {
	trial.t.Helper()
	trial.send("strike.object", map[string]any{
		"name": name, "generation": 4, "authorityGeneration": 4,
		"hasLiveEntity": true, "authorityInteractionRevision": 3, "authorityInteractionActive": false,
		"interactionRevision": 3, "interactionActive": true, "atUnixMilli": 1700000000000,
	})
}

func echoCheckpointTrial(t *testing.T, stage string) (*earnedCheckpointTrial, int32) {
	t.Helper()
	trial := newEarnedCheckpointTrial(t, echoChamberDefinition(), echoChamberSpec())
	trial.send("strike.scene.ready", map[string]any{"id": "campus"})
	if stage == "guards" {
		return trial, 168
	}
	trial.clear("sq_charge_guard[0]", "sq_charge_guard[1]")
	for index, partial := range []string{"southern_empty", "southern_one", "southern_two"} {
		if stage == partial {
			for gate := range index {
				echoCheckpointDeposit(trial, fmt.Sprintf("southern_deposit_%d", gate))
			}
			return trial, 168
		}
	}
	for gate := range 3 {
		echoCheckpointDeposit(trial, fmt.Sprintf("southern_deposit_%d", gate))
	}
	if stage == "southern_travel" {
		return trial, 168
	}
	trial.send("strike.scene.ready", map[string]any{"id": "steps"})
	if stage == "north_charge" {
		return trial, 104
	}
	echoCheckpointDeposit(trial, "north_deposit")
	if stage == "northern_travel" {
		return trial, 104
	}
	trial.send("strike.scene.ready", map[string]any{"id": "tracker"})
	if stage == "arena" {
		return trial, 200
	}
	trial.clear("sq_initial_harpies[0]", "sq_initial_harpies[1]")
	if stage == "initial_charge" {
		return trial, 200
	}
	if stage != "boss" {
		t.Fatal("unknown Echo checkpoint stage", stage)
	}
	echoCheckpointDeposit(trial, "initial_deposit")
	return trial, 200
}

func armEchoCheckpoint(t *testing.T, trial *earnedCheckpointTrial, current int32) {
	t.Helper()
	// Start after already-served mission effects. Actual arming below publishes
	// and acknowledges the countdown through the production delivery path.
	var objective game.Command
	if err := trial.runtime.Drain(t.Context(), func(command game.Command) error {
		if command.Type == "objective.activate" {
			objective = command
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	effects, err := echoChamberEffects(objective, trial.runtime.Snapshot().State)
	if err != nil {
		t.Fatal(err)
	}
	var playing []storySensorCommand
	for _, effect := range effects {
		if effect.Family == 16 {
			playing = append(playing, effect)
		}
	}
	if len(playing) != 1 {
		t.Fatal("earned Echo stage has no unique lifetime", objective)
	}
	selection := installedStrikeActivities[294].Selection
	main := newPeerPublicationSession(t, NewRegistry(), nil, "echo-checkpoint")
	if _, err := main.resourceActivity.selectActivity(selection); err != nil {
		t.Fatal(err)
	}
	account, character, err := main.accountProjectionState(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	a := &activityInstance{selection: selection, kind: trial.activity.Kind,
		owner: account.ID + "/" + character.ID, game: trial.runtime}
	main.activity = a
	primary, _ := admitGeneratedMissionForTest(t, main, "primary", selection)
	primary.activity, primary.restorationSocket = a, 1
	a.sockets[0] = primary
	// Explicit already-delivered source boundary; these flags do not claim a
	// native Echo recovery. Solo ownership still uses real admitted membership.
	primary.selectedCore.Published, primary.selectedCore.ClientSceneInitialized = true, true
	primary.towerBubble.current = &bubbleReference{Index: current, Ordinal: current, Hash: EmptyDefinitionHash}
	primary.towerBubble.sensorOwners[current>>3] = bubbleSensorOwner{enabled: true, owner: 17, generation: 1}
	primary.outbound = make(chan outboundBatch, 8)
	primary.lifetime = t.Context()
	primary.cryptoReady, primary.crypto = true, newSessionCryptoFromPlaintext(sessionPlaintext())
	conn := &missionMembershipCaptureConn{key: bytes.Clone(primary.crypto.key), nonce: bytes.Clone(primary.crypto.txNonce)}
	primary.conn = conn
	core, wire := primary.selectedCore, primary.restorationWire()
	core.Publication.stop()
	core.Load.GoalPhase, core.PendingMissionSceneLoad = 0, nil
	wire.active, wire.handoff, wire.pendingScene = true, false, nil
	if _, err := core.buildDestinationSensorSnapshot(current, true, true); err != nil {
		t.Fatal(err)
	}
	core.Story.Ready, core.Story.Started = true, true
	runPostResetCheckpointAction(t, primary, func() error {
		return a.projectStoryCommands(t.Context(), "echo-earned-playing", playing)
	})
	feedback := startupPlayerSensorRequest(t, NewSelectedAccountRequest(primary.serviceToken, SAKind06, nil, 0),
		core.primaryPlayerSensorKey(), current>>3, 100, true, true)
	writeMSBUintBits(feedback.Body, 1, 8, uint64(wire.sensorEpoch))
	if _, err := primary.destinationCoreSensorFeedback(feedback); err != nil {
		t.Fatal(err)
	}
	reconcile := func() error {
		a.mu.Lock()
		defer a.mu.Unlock()
		return a.reconcileRespawnRestriction(t.Context(), trial.runtime.Snapshot().State, true)
	}
	runPostResetCheckpointAction(t, primary, reconcile)
	if !a.checkpointSolo(primary) {
		t.Fatal("admitted primary failed solo ownership")
	}
	arm := func() error {
		a.mu.Lock()
		defer a.mu.Unlock()
		return a.armMissionCheckpoint(t.Context(), primary, "echo-native-classified-death")
	}
	// Current must independently match the script's checkpoint scene.
	primary.towerBubble.current.Index = 224
	primary.towerBubble.current.Ordinal = 224
	primary.towerBubble.sensorOwners[28] = bubbleSensorOwner{enabled: true, owner: 17, generation: 1}
	runPostResetCheckpointAction(t, primary, reconcile)
	if err := arm(); err != nil || a.checkpoint.state != nil || a.checkpoint.timer != nil {
		t.Fatal("foreign Current armed a checkpoint", err)
	}
	// A managed off publication is required when a formerly restricted
	// primary reports a foreign Current. Decode its actual delivered S05;
	// absence of output is not the safety contract.
	var lastWipe *HardWipeState
	for _, row := range conn.responses {
		if row.RowKind != SASensorAuthUpdate || len(row.Body) < 2 || row.Body[1]&0x80 != 0 {
			continue
		}
		parsed, err := parseSensorInitializationRecords(row.Body)
		if err != nil {
			t.Fatal(err)
		}
		for _, record := range parsed.Records {
			if record.Key.Variant != 34 {
				continue
			}
			wipe, err := readHardWipeRecord(record.initialSensorRecord)
			if err != nil {
				t.Fatal(err)
			}
			lastWipe = &wipe
		}
	}
	if lastWipe != nil && lastWipe.RespawnRestricted {
		t.Fatal("foreign Current retained native restriction")
	}
	primary.towerBubble.current.Index, primary.towerBubble.current.Ordinal = current, current
	runPostResetCheckpointAction(t, primary, reconcile)
	if !a.effectiveRespawnRestriction(primary) {
		// Retail travel may explicitly clear restriction while recovery
		// capability remains available. A next-map lifetime also cannot
		// authorize a native wipe in the old scene.
		life := core.MissionAuthority[core.lifetimeSensorKey()].(ActivityLifetimeState)
		_, declaredOn := trial.activity.RespawnRestriction.Evaluate(missionRespawnRestrictionContext{State: trial.runtime.Snapshot().State, SceneIndex: current})
		if declaredOn && life.MapBubble == current>>3 {
			t.Fatal("matching earned scene did not publish restriction", life)
		}
		runPostResetCheckpointAction(t, primary, arm)
		if a.checkpoint.state != nil {
			t.Fatal("future-map travel armed a native checkpoint")
		}
		return
	}
	runPostResetCheckpointAction(t, primary, arm)
	if a.checkpoint.state == nil || !a.checkpoint.countdownPublished || a.checkpoint.timer == nil {
		t.Fatal("classified solo death did not publish and arm the checkpoint")
	}
	a.checkpoint.timer.Stop()
	a.checkpoint.timer = nil
	defer a.checkpoint.cancel()
	armed, serial := a.checkpoint.state, a.checkpoint.serial
	runPostResetCheckpointAction(t, primary, arm)
	if a.checkpoint.state != armed || a.checkpoint.serial != serial || len(primary.outbound) != 0 {
		t.Fatal("duplicate classified death restarted or republished the checkpoint")
	}
}

func TestEchoCheckpointClassifiedDeathArmsAndRestoresCurrentScene(t *testing.T) {
	t.Parallel()
	stages := []string{"guards", "southern_empty", "southern_one", "southern_two", "southern_travel",
		"north_charge", "northern_travel", "arena", "initial_charge", "boss"}
	for _, stage := range stages {
		t.Run(stage, func(t *testing.T) {
			trial, current := echoCheckpointTrial(t, stage)
			trial.death() // Independently decoded native death, production script.
			state := trial.runtime.Snapshot().State
			if state["interrupted"] != true || state["stats"].(map[string]any)["deaths"] != float64(1) {
				t.Fatal("declared private checkpoint death did not interrupt", state)
			}
			pendingDeath := len(trial.runtime.Snapshot().Pending)
			if err := trial.runtime.Dispatch(t.Context(), game.Event{ID: fmt.Sprint(trial.serial), Type: "combat.report",
				Data: map[string]any{"kind": "death", "solo": true}}); err != nil {
				t.Fatal(err)
			}
			if next := trial.runtime.Snapshot(); !reflect.DeepEqual(next.State, state) || len(next.Pending) != pendingDeath {
				t.Fatal("duplicate classified death changed progress or statistics")
			}
			// An incoming scene cannot take ownership while the wipe is pending.
			trial.send("strike.scene.ready", map[string]any{"id": "waking_ruins"})
			if !reflect.DeepEqual(trial.runtime.Snapshot().State, state) {
				t.Fatal("scene readiness bypassed the pending checkpoint")
			}
			armEchoCheckpoint(t, trial, current)
			core, commands := trial.resetRetry(current)
			state = trial.runtime.Snapshot().State
			if state["stats"].(map[string]any)["deaths"] != float64(1) {
				t.Fatal("retry lost earned death statistics")
			}
			switch current {
			case 168:
				gate := int(state["southernGate"].(float64))
				if stage == "guards" {
					if state["guardsCleared"] != false || state["phase"] != "guards" {
						t.Fatal("incomplete guards bypassed their checkpoint", state)
					}
				} else {
					phase, objective := "southern_charge", "bring_charge"
					if gate == 3 {
						phase, objective = "travel", "steps"
					}
					if state["guardsCleared"] != true || state["phase"] != phase ||
						!slices.Contains(earnedCheckpointObjectives(commands), "objective.activate/"+objective) {
						t.Fatal("retry lost earned Campus progress", state, commands)
					}
				}
				for index := range 3 {
					door := earnedCheckpointSensor(t, trial.activity.Catalog, echoSouthern, fmt.Sprintf("d_door[%d]", index), 22)
					if open := core.MissionAuthority[door].(DeviceControllerState).Channels[0].Target == 1; open != (index < gate) {
						t.Fatal("retry changed an earned Campus gate", index, gate)
					}
					charge := echoChamberCharges[index]
					pickup := earnedCheckpointSensor(t, trial.activity.Catalog, charge.Registry, charge.Name+".carry_object", 4)
					if enabled := core.MissionAuthority[pickup].(ObjectInitialState).Enabled; enabled != (state["phase"] == "southern_charge" && index == gate) {
						t.Fatal("retry rearmed a completed or unrelated charge", index, gate)
					}
				}
			case 104:
				earned := stage == "northern_travel"
				phase := "north_charge"
				if earned {
					phase = "travel"
				}
				if state["southernGate"] != float64(3) || state["northernGate"] != earned || state["phase"] != phase {
					t.Fatal("retry lost earned Steps progress", state)
				}
				door := earnedCheckpointSensor(t, trial.activity.Catalog, echoTrackerDoor, "d_tracker_door", 22)
				if open := core.MissionAuthority[door].(DeviceControllerState).Channels[0].Target == 1; open != earned {
					t.Fatal("retry changed the earned tracker passage")
				}
				charge := echoChamberCharges[3]
				pickup := earnedCheckpointSensor(t, trial.activity.Catalog, charge.Registry, charge.Name+".carry_object", 4)
				if core.MissionAuthority[pickup].(ObjectInitialState).Enabled == earned {
					t.Fatal("retry lost the pending charge or rearmed its earned delivery")
				}
			case 200:
				if state["southernGate"] != float64(3) || state["northernGate"] != true ||
					state["phase"] != "arena" || state["arenaCleared"] != false || state["bossAdmitted"] != false ||
					state["bossRoute"] != float64(0) || state["bossCycle"] != float64(0) || state["bossWindowOpen"] != false ||
					state["bossWindowDeadline"] != nil {
					t.Fatal("tracker retry changed its established arena reset", state)
				}
				for _, name := range []string{"sq_initial_harpies[0]", "sq_initial_harpies[1]"} {
					if state["cleared"].(map[string]any)[name] != nil {
						t.Fatal("tracker retry retained an old arena clear", name)
					}
				}
			}
			// The handshake carries no observation epoch. Neither replaying it
			// with a new ID nor sending stale scene-ready fields may advance again.
			pending := len(trial.runtime.Snapshot().Pending)
			trial.send("strike.checkpoint.retry", map[string]any{"epoch": state["sceneEpoch"]})
			trial.send("strike.scene.ready", map[string]any{"id": "waking_ruins", "epoch": state["sceneEpoch"].(float64) - 1})
			trial.send("strike.scene.ready", map[string]any{"id": "waking_ruins", "observationEpoch": state["observationEpoch"].(float64) + 1})
			if next := trial.runtime.Snapshot(); !reflect.DeepEqual(next.State, state) || len(next.Pending) != pending {
				t.Fatal("duplicate retry or stale readiness changed the restored checkpoint")
			}
		})
	}
}

func TestEchoRegisteredCheckpointAliasesRetainEarnedTravel(t *testing.T) {
	t.Parallel()
	for _, node := range []int16{89, 283, 294, 322} {
		activity := activityDefinitions[installedStrikeActivities[node].Selection]
		for _, scene := range []struct {
			id      string
			current int32
		}{{"campus", 168}, {"steps", 104}} {
			t.Run(fmt.Sprintf("node%d/%s", node, scene.id), func(t *testing.T) {
				definition, err := checkpointDefinitionFor(activity, scene.id, "travel")
				if err != nil || definition.Scene.Index != scene.current || definition.Scene.Registry != storyCommonRegistry {
					t.Fatal("registered alias lost its earned source checkpoint", node, scene.id, err)
				}
			})
		}
	}
}

func TestEchoPartialGuardRetryRetainsOnlyCompletedCohort(t *testing.T) {
	t.Parallel()
	trial, current := echoCheckpointTrial(t, "guards")
	trial.clear("sq_charge_guard[0]")
	trial.death()
	armEchoCheckpoint(t, trial, current)
	core, _ := trial.resetRetry(current)
	first := earnedCheckpointSensor(t, trial.activity.Catalog, echoSouthern, "sq_charge_guard[0]", 1)
	remaining := earnedCheckpointSensor(t, trial.activity.Catalog, echoSouthern, "sq_charge_guard[1]", 1)
	state := trial.runtime.Snapshot().State
	if state["phase"] != "guards" || state["guardsCleared"] != false ||
		state["cleared"].(map[string]any)["sq_charge_guard[0]"] != true {
		t.Fatal("partial retry lost the completed guard cohort", state)
	}
	if _, requested := core.MissionAuthority[first]; requested {
		t.Fatal("retry respawned a cohort whose clear was retained")
	}
	demand, requested := core.MissionAuthority[remaining].(SquadSensorState)
	if !requested || demand.DesiredMemberCounts == nil || !slices.Equal(*demand.DesiredMemberCounts, []int16{1}) {
		t.Fatal("partial retry did not request the remaining cohort")
	}
	// Reset removes the prior positive authority. The generated reset record
	// for the completed cohort has no population demand; only the remaining
	// cohort receives a positive command after retry.
	retained := &selectedAccountCore{Catalog: trial.activity.Catalog, Role: SelectedAccountPrimaryStream,
		MissionAuthority: map[StorySensorKey]missionSensorState{first: demand}}
	if err := trial.activity.Checkpoints.Reset(retained, "campus"); err != nil {
		t.Fatal(err)
	}
	if _, present := retained.MissionAuthority[first]; present {
		t.Fatal("reset retained the completed cohort's old positive demand")
	}
	body, err := trial.activity.Checkpoints.Generate("campus")
	if err != nil {
		t.Fatal(err)
	}
	records, err := readInitialSensorRecords(body)
	if err != nil {
		t.Fatal(err)
	}
	r := newBubbleReader(records[first].Data)
	reset, authority, sensed := r.bit(), r.bit(), r.bit()
	if !reset || authority || sensed || r.err != nil || records[first].Bits != 3 {
		t.Fatal("completed cohort did not receive an empty constructor reset")
	}
	trial.clear("sq_charge_guard[1]")
	if next := trial.runtime.Snapshot().State; next["phase"] != "southern_charge" || next["guardsCleared"] != true {
		t.Fatal("remaining current cohort did not release the pending charge", next)
	}
}

func TestEchoEarnedTravelTransfersCheckpointOwnershipToNextScene(t *testing.T) {
	t.Parallel()
	for _, stage := range []string{"southern_travel", "northern_travel"} {
		t.Run(stage, func(t *testing.T) {
			trial, current := echoCheckpointTrial(t, stage)
			trial.death()
			trial.resetRetry(current)
			old := trial.runtime.Snapshot().State
			nextScene, nextCurrent := "steps", int32(104)
			if stage == "northern_travel" {
				nextScene, nextCurrent = "tracker", 200
			}
			trial.send("strike.scene.ready", map[string]any{"id": nextScene})
			trial.death()
			state := trial.runtime.Snapshot().State
			definition, err := checkpointDefinitionFor(trial.activity, state["scene"].(string), state["phase"].(string))
			if err != nil || definition.Scene.Index != nextCurrent || state["interrupted"] != true {
				t.Fatal("next scene did not acquire its own checkpoint", nextScene, err, state)
			}
			trial.send("strike.checkpoint.retry", map[string]any{"scene": old["scene"], "epoch": state["sceneEpoch"].(float64) + 1})
			if !reflect.DeepEqual(trial.runtime.Snapshot().State, state) {
				t.Fatal("old source retry rewound the next encounter")
			}
		})
	}
}

func TestEchoPublicApproachAndPartyDeathDoNotArmPrivateCheckpoint(t *testing.T) {
	t.Parallel()
	for _, scene := range []string{"waking_ruins", "campus", "steps", "tracker"} {
		t.Run(scene, func(t *testing.T) {
			trial := newEarnedCheckpointTrial(t, echoChamberDefinition(), echoChamberSpec())
			trial.send("strike.scene.ready", map[string]any{"id": scene})
			trial.send("combat.report", map[string]any{"kind": "death", "solo": false})
			if trial.runtime.Snapshot().State["interrupted"] != false {
				t.Fatal("one party death authorized a solo wipe")
			}
			if scene == "waking_ruins" {
				trial.death()
				state := trial.runtime.Snapshot().State
				if state["interrupted"] != false || trial.activity.Checkpoints.supports(scene, state["phase"].(string)) {
					t.Fatal("public approach acquired an invented private checkpoint")
				}
				trial.send("strike.checkpoint.retry", map[string]any{"epoch": state["sceneEpoch"].(float64) + 1})
				if !reflect.DeepEqual(trial.runtime.Snapshot().State, state) {
					t.Fatal("unsupported public retry advanced the scene epoch")
				}
			}
		})
	}
}
