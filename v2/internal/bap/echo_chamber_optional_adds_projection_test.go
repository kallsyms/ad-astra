package bap

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"reflect"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func echoOptionalPublicationTrial(t *testing.T) (*earnedCheckpointTrial, *activityInstance, *Session) {
	t.Helper()
	trial, current := echoCheckpointTrial(t, "initial_charge")
	if err := trial.runtime.Drain(t.Context(), func(game.Command) error { return nil }); err != nil {
		t.Fatal(err)
	}
	scene, err := destinationPackageScene(trial.activity.Catalog, current)
	if err != nil {
		t.Fatal(err)
	}
	core := &selectedAccountCore{Catalog: trial.activity.Catalog, Role: SelectedAccountPrimaryStream,
		Join:      SelectedAccountJoin{ServiceToken: uint64(1) << 56},
		Published: true, ClientSceneInitialized: true}
	if err := trial.spec.adapter().InitializeScene(core, scene); err != nil {
		t.Fatal(err)
	}
	activity := &activityInstance{kind: trial.activity.Kind, policy: &trial.activity, game: trial.runtime}
	session := &Session{selectedCore: core, selectedCoreOwned: true, restorationSocket: 1,
		resourceJoinGeneration: 1, serviceToken: [8]byte{1}, activity: activity,
		outbound: make(chan outboundBatch, 8), conn: &storyPartialWriteConn{},
		cryptoReady: true, crypto: newSessionCryptoFromPlaintext(sessionPlaintext())}
	session.towerBubble.current = &bubbleReference{Index: current}
	admitStrikePresentationSceneForTest(t, session)
	activity.sockets[0] = session
	return trial, activity, session
}

func runEchoOptionalPublication(t *testing.T, session *Session, run func(context.Context) error) ([]orderedInitialSensorRecord, error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- run(ctx) }()
	var records []orderedInitialSensorRecord
	for {
		select {
		case err := <-done:
			return records, err
		case batch := <-session.outbound:
			for _, message := range batch.messages {
				row, err := ParseSelectedAccountResponse(message.payload)
				if err != nil {
					t.Fatal(err)
				}
				if row.RowKind != SASensorAuthUpdate {
					continue
				}
				stream, err := parseSensorInitializationRecords(row.Body)
				if err != nil {
					t.Fatal(err)
				}
				records = append(records, stream.Records...)
			}
			// A failed write is deliberately returned to the projector; the
			// retained frozen batch may be retried by the existing delivery path.
			_ = finishStoryBatch(session, batch)
		case <-ctx.Done():
			t.Fatal("optional Echo publication did not finish", ctx.Err())
		}
	}
}

// The fixture drives time and events explicitly and only runs its writer for
// one publication. Match the real input serializer, then cancel wall-clock
// wakeups before releasing it: otherwise a callback can hold the game lock
// waiting for a writer that has already stopped between test steps.
func echoOptionalInput(t *testing.T, trial *earnedCheckpointTrial, activity *activityInstance, session *Session, request SelectedAccountRequest) ([]orderedInitialSensorRecord, error) {
	t.Helper()
	return runEchoOptionalPublication(t, session, func(ctx context.Context) error {
		activity.mu.Lock()
		defer activity.mu.Unlock()
		defer activity.cancelMissionDeadline()
		return activity.authoredStrikeInput(ctx, session, request, trial.scenes)
	})
}

func echoOptionalProject(t *testing.T, trial *earnedCheckpointTrial, activity *activityInstance, session *Session) {
	t.Helper()
	state := trial.runtime.Snapshot().State
	_, err := runEchoOptionalPublication(t, session, func(ctx context.Context) error {
		return trial.runtime.Drain(ctx, func(command game.Command) error {
			if command.Type != "encounter.activate" && command.Type != "objective.activate" {
				return nil
			}
			return trial.spec.adapter().Project(ctx, activity, command, state)
		})
	})
	if err != nil {
		t.Fatal(err)
	}
}

func echoOptionalAuthority(t *testing.T, session *Session, index int, count int16, generation uint32) SquadSensorState {
	t.Helper()
	authority := session.selectedCore.MissionAuthority[StorySensorKey{echoTracker, 1, index}].(SquadSensorState)
	if authority.Generation == nil || *authority.Generation != generation || authority.DesiredMemberCounts == nil ||
		!reflect.DeepEqual(*authority.DesiredMemberCounts, []int16{count}) {
		t.Fatal("optional authority lost its demand or admitted generation", index, authority)
	}
	return authority
}

func TestEchoOptionalNativeRoutesMatchIndependentAuthoredCandidates(t *testing.T) {
	t.Parallel()
	raw, err := os.ReadFile("../../../testdata/research/ps3/analysis/20261010-echo-optional-adds/authored-adds-contract.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Squads []struct {
			Index   int
			Name    string
			Members []struct {
				NameHash     string `json:"name_hash"`
				Alternatives [][]string
			}
		}
		Objective struct {
			Decoded struct {
				Policies []struct {
					Selector       int
					FiringAreaSets []string `json:"firing_area_sets"`
				}
			}
		}
	}
	if err := json.Unmarshal(raw, &fixture); err != nil || len(fixture.Squads) != 7 {
		t.Fatal("independent installed fixture is missing", err)
	}
	if fixture.Objective.Decoded.Policies[0].Selector != 2 || fixture.Objective.Decoded.Policies[1].Selector != 3 ||
		!reflect.DeepEqual(fixture.Objective.Decoded.Policies[0].FiringAreaSets, []string{"9a907e17:42:212"}) ||
		!reflect.DeepEqual(fixture.Objective.Decoded.Policies[1].FiringAreaSets, []string{"9a907e17:42:213"}) {
		t.Fatal("chosen routing is not the independently decoded authored route")
	}
	scene, err := destinationPackageScene("echo-chamber", 200)
	if err != nil {
		t.Fatal(err)
	}
	for _, squad := range fixture.Squads {
		members, err := missionSquadMembers("echo-chamber", scene, echoTracker, squad.Name)
		if err != nil || len(members) != 1 || len(squad.Members) != 1 || squad.Members[0].NameHash != "dfad9f51" {
			t.Fatal("optional squad differs from installed member categories", squad.Name, members, err)
		}
		for _, alternatives := range squad.Members[0].Alternatives {
			if !reflect.DeepEqual(alternatives, []string{"80ffa0a3"}) {
				t.Fatal("fixture is not the expected authored Goblin category", squad.Name, alternatives)
			}
		}
		found := false
		for _, id := range echoChamberBossAddEffects {
			encounter := echoChamberEncounters[id]
			if encounter.Groups[0].Name != squad.Name {
				continue
			}
			commands, err := missionEncounterCommands("echo-chamber", encounter, false)
			if err != nil {
				t.Fatal(err)
			}
			for _, command := range commands {
				key, err := command.sensorKey("echo-chamber")
				if err != nil {
					t.Fatal(err)
				}
				if key != (StorySensorKey{echoTracker, 1, squad.Index}) {
					continue
				}
				state := command.State.(SquadSensorState)
				if state.AIObjective == nil || *state.AIObjective != (SensorReference{echoTracker, 3, 5}) ||
					state.Unknown68 == nil || *state.Unknown68 != encounter.Groups[0].Selector ||
					state.ObjectiveAttachment == nil || *state.ObjectiveAttachment != encounter.Groups[0].Attachment || !command.Restart {
					t.Fatal("first optional admission did not use the authored objective route", command)
				}
				found = true
			}
		}
		if !found {
			t.Fatal("fixture has no current optional command", squad.Name)
		}
	}
}

func TestEchoOptionalProjectionKeepsSeededGenerationAndRetiresClearedDemand(t *testing.T) {
	t.Parallel()
	trial, activity, session := echoOptionalPublicationTrial(t)
	echoCheckpointDeposit(trial, "initial_deposit")
	echoOptionalProject(t, trial, activity, session)
	echoOptionalAuthority(t, session, 10, 3, 1)
	// Continuation cannot manufacture a seed for a never-observed first wave.
	commands, err := echoChamberPopulation("boss_adds_resume", trial.runtime.Snapshot().State)
	if err != nil || len(commands) != 0 {
		t.Fatal("unobserved wave became a continuation", commands, err)
	}
	seed := func(consumed int, generation bool) {
		data := map[string]any{"name": "sq_initial_pickup_adds", "authorityGeneration": 1,
			"quota": []int{3}, "consumedByTemplate": []int{consumed}}
		if generation {
			data["generation"] = 1
		}
		trial.send("strike.squad", data)
	}
	seed(0, true)
	trial.send("strike.observation.restarted", nil)
	echoOptionalProject(t, trial, activity, session)
	echoOptionalAuthority(t, session, 10, 3, 1)
	seed(3, false)
	if wave := trial.runtime.Snapshot().State["bossAddWaves"].(map[string]any)["sq_initial_pickup_adds"].(map[string]any); wave["cleared"] == true {
		t.Fatal("sparse feedback after observation restart borrowed an old seed")
	}
	seed(3, true)
	echoOptionalProject(t, trial, activity, session)
	retired := session.selectedCore.MissionAuthority[StorySensorKey{echoTracker, 1, 10}].(SquadSensorState)
	if retired.DesiredMemberCounts == nil || !reflect.DeepEqual(*retired.DesiredMemberCounts, []int16{0}) {
		t.Fatal("native quota clear retained optional spawn demand", retired)
	}
	trial.send("strike.scene.ready", map[string]any{"id": "steps"})
	trial.send("strike.scene.ready", map[string]any{"id": "tracker"})
	echoOptionalProject(t, trial, activity, session)
	if got := session.selectedCore.MissionAuthority[StorySensorKey{echoTracker, 1, 10}]; !reflect.DeepEqual(got, retired) {
		t.Fatal("ordinary reentry recreated cleared optional demand", got, retired)
	}
	trial.send("strike.object", map[string]any{"name": "boss_deposit_0_carry", "generation": 4, "authorityGeneration": 4,
		"hasLiveEntity": true, "hasParent": true, "parentCharacterKey": "2000000011f35ec8", "parentIsSelectedCharacter": true,
		"parentPlayerSensor": map[string]any{"registry": 0x4786c0e0, "family": 12, "index": 5}})
	echoOptionalProject(t, trial, activity, session)
	echoOptionalAuthority(t, session, 14, 1, 1)
	echoCheckpointDeposit(trial, "boss_deposit_0")
	echoOptionalProject(t, trial, activity, session)
	echoOptionalAuthority(t, session, 31, 1, 1)
	if state := trial.runtime.Snapshot().State; state["bossRoute"] != float64(1) || state["completed"] == true {
		t.Fatal("optional projection blocked the next charge", state)
	}
}

func TestEchoOptionalFailedFirstWriteRetriesSameGenerationAndBytes(t *testing.T) {
	t.Parallel()
	trial, activity, session := echoOptionalPublicationTrial(t)
	echoCheckpointDeposit(trial, "initial_deposit")
	var command game.Command
	for _, row := range trial.runtime.Snapshot().Pending {
		if row.Type == "encounter.activate" && row.Objective == "boss_initial_adds" {
			command = row
		}
	}
	if command.ID == "" {
		t.Fatal("earned initial wave effect missing")
	}
	state := trial.runtime.Snapshot().State
	conn := session.conn.(*storyPartialWriteConn)
	conn.fail = true
	first, err := runEchoOptionalPublication(t, session, func(ctx context.Context) error {
		return trial.spec.adapter().Project(ctx, activity, command, state)
	})
	if !errors.Is(err, io.ErrClosedPipe) || len(first) == 0 || len(activity.storyPending) != 1 {
		t.Fatal("failed first add admission lost its frozen publication", first, err)
	}
	echoOptionalAuthority(t, session, 10, 3, 1)
	conn.fail = false
	retry, err := runEchoOptionalPublication(t, session, session.resumePendingMissionPublications)
	if err != nil || len(first) != len(retry) || len(activity.storyPending) != 0 {
		t.Fatal("first add retry failed", err)
	}
	for index := range first {
		if first[index].Key != retry[index].Key || first[index].Bits != retry[index].Bits || !bytes.Equal(first[index].Data, retry[index].Data) {
			t.Fatal("retry changed first add authority", index)
		}
	}
	_, err = runEchoOptionalPublication(t, session, func(ctx context.Context) error {
		return trial.spec.adapter().Project(ctx, activity, command, state)
	})
	if err != nil {
		t.Fatal(err)
	}
	echoOptionalAuthority(t, session, 10, 3, 1)
}
