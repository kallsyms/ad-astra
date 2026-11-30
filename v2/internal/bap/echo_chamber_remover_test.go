package bap

import (
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"math"
	"os"
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func echoRemoverWindowEffect(t *testing.T, trial *earnedCheckpointTrial, count int) game.Command {
	t.Helper()
	var found []game.Command
	for _, command := range trial.runtime.Snapshot().Pending {
		if command.Type == "encounter.activate" && command.Objective == "boss_window" {
			found = append(found, command)
		}
	}
	if len(found) != count {
		t.Fatalf("expected %d existing window effects, found %d", count, len(found))
	}
	if len(found) == 0 {
		return game.Command{}
	}
	return found[0]
}

func echoRemoverActor(t *testing.T, activity *activityInstance, revision uint32) ActorSensorState {
	t.Helper()
	actor := activity.sockets[0].selectedCore.MissionAuthority[StorySensorKey{echoTracker, 2, 7}].(ActorSensorState)
	if !actor.Enabled || actor.Generation == nil || *actor.Generation != 1 {
		t.Fatal("window projection replaced the admitted boss lifetime", actor)
	}
	if revision == 0 {
		if actor.Commands != nil {
			t.Fatal("summon or fresh retry issued an intrinsic removal command", actor.Commands)
		}
		return actor
	}
	commands := actor.Commands
	if commands == nil || commands.Revision != revision || commands.StartingCursor != 0 || len(commands.Entries) != 1 {
		t.Fatal("earned delivery did not retain exactly one new command revision", commands)
	}
	want := &ActorCommand{Key: ActorHashCommand{Unknown00: 0x9d6e81b6}, Value: ActorQuantizedValue{Code: 80}}
	if !reflect.DeepEqual(commands.Entries[0], want) {
		t.Fatal("published command differs from the finite shared window policy", commands.Entries[0])
	}
	return actor
}

func projectEchoRemoverMission(t *testing.T, trial *earnedCheckpointTrial, activity *activityInstance) {
	t.Helper()
	state := trial.runtime.Snapshot().State
	if err := trial.runtime.Drain(t.Context(), func(command game.Command) error {
		// The outer drain separately owns statistics, completion and rewards.
		if command.Type != "encounter.activate" && command.Type != "objective.activate" {
			return nil
		}
		return trial.spec.adapter().Project(t.Context(), activity, command, state)
	}); err != nil {
		t.Fatal(err)
	}
}

func TestEchoEarnedWindowPublishesFiniteRemoverOncePerDelivery(t *testing.T) {
	t.Parallel()
	trial, activity, _ := newEchoBossProjectionTrial(t)
	project := func() { projectEchoRemoverMission(t, trial, activity) }
	echoCheckpointDeposit(trial, "initial_deposit")
	echoRemoverWindowEffect(t, trial, 0)
	project()
	echoRemoverActor(t, activity, 0)
	echoCheckpointDeposit(trial, "initial_deposit")
	trial.send("strike.object", map[string]any{
		"name": "boss_deposit_0", "generation": 4, "authorityGeneration": 4,
		"hasLiveEntity": true, "authorityInteractionRevision": 3, "authorityInteractionActive": false,
		"interactionRevision": 3, "interactionActive": true, "atUnixMilli": 1700000000000,
		"epoch": trial.runtime.Snapshot().State["sceneEpoch"].(float64) - 1,
	})
	echoRemoverWindowEffect(t, trial, 0)
	project()
	echoRemoverActor(t, activity, 0)

	echoCheckpointDeposit(trial, "boss_deposit_0")
	first := echoRemoverWindowEffect(t, trial, 1)
	firstState := trial.runtime.Snapshot().State
	project()
	echoRemoverActor(t, activity, 1)
	if err := trial.spec.adapter().Project(t.Context(), activity, first, firstState); err != nil {
		t.Fatal(err)
	}
	echoRemoverActor(t, activity, 1)
	echoCheckpointDeposit(trial, "boss_deposit_0")
	echoRemoverWindowEffect(t, trial, 0)
	project()
	echoRemoverActor(t, activity, 1)

	window := trial.runtime.Snapshot().State
	trial.send("strike.boss.window.elapsed", map[string]any{
		"revision": window["bossWindowRevision"], "deadline": window["bossWindowDeadline"],
		"atUnixMilli": window["bossWindowDeadline"],
	})
	project()
	echoRemoverActor(t, activity, 1)
	trial.send("strike.observation.restarted", nil)
	project()
	echoRemoverActor(t, activity, 1)
	trial.send("strike.scene.ready", map[string]any{"id": "steps"})
	trial.send("strike.scene.ready", map[string]any{"id": "tracker"})
	project()
	echoRemoverActor(t, activity, 1)

	echoCheckpointDeposit(trial, "boss_deposit_1")
	echoRemoverWindowEffect(t, trial, 1)
	project()
	echoRemoverActor(t, activity, 2)
	oldEpoch := trial.runtime.Snapshot().State["sceneEpoch"].(float64)
	trial.death()
	project()
	if err := trial.activity.Checkpoints.Reset(activity.sockets[0].selectedCore, "tracker"); err != nil {
		t.Fatal(err)
	}
	trial.send("strike.checkpoint.retry", map[string]any{"scene": "tracker", "epoch": oldEpoch + 1})
	project()
	trial.clear("sq_initial_harpies[0]", "sq_initial_harpies[1]")
	project()
	echoCheckpointDeposit(trial, "initial_deposit")
	project()
	echoRemoverActor(t, activity, 0)
}

func TestEchoPendingWindowCannotRemoveShieldAfterBossCompletion(t *testing.T) {
	t.Parallel()
	trial, activity, _ := newEchoBossProjectionTrial(t)
	project := func() { projectEchoRemoverMission(t, trial, activity) }
	echoCheckpointDeposit(trial, "initial_deposit")
	project()
	actor := echoRemoverActor(t, activity, 0)
	echoCheckpointDeposit(trial, "boss_deposit_0")
	echoRemoverWindowEffect(t, trial, 1)
	key := StorySensorKey{echoTracker, 2, 7}
	binding := trial.scenes[200].bindings[key]
	combatant, member := binding.CombatantHash, binding.MemberNameHash
	admitted, generation, found := authoredStrikeReportedActor(trial.scenes[200],
		activity.sockets[0].selectedCore.MissionAuthority,
		CombatActor{Identity: CombatActorIdentity{CombatantNameHash: &combatant}, Unknown10: &member})
	if !found || !admitted.RequireDeathWitness {
		t.Fatal("actual boss authority rejected its terminal identity")
	}
	for _, body := range []uint64{14, 0} {
		kind, data, accepted := authoredStrikeSenseData(StorySenseRecord{Sensor: key,
			Sequence: uint32(trial.serial + 1), NativeFields: map[int]uint64{0: uint64(generation), 8: body, 9: 0, 10: 0}}, actor)
		if !accepted || kind != "actor" {
			t.Fatal("admitted boss getter was rejected")
		}
		data["name"] = "restorative_mind"
		trial.send("strike.actor", data)
		if body != 0 {
			trial.send("strike.actor.killed", map[string]any{"name": "restorative_mind",
				"authorityGeneration": generation, "killed": true, "requiresDeathWitness": admitted.RequireDeathWitness})
		}
	}
	if trial.runtime.Snapshot().State["completed"] != true {
		t.Fatal("matching terminal and zero witness did not complete the boss")
	}
	project()
	echoRemoverActor(t, activity, 0)
}

func TestEchoRemoverRejectsUnownedOrUnfinishedWindow(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		name  string
		field string
		value any
	}{
		{"zero_cycle", "bossCycle", float64(0)},
		{"fractional_cycle", "bossCycle", 0.5},
		{"missing_cycle", "bossCycle", nil},
		{"closed", "bossWindowOpen", false},
		{"completed", "completed", true},
		{"interrupted", "interrupted", true},
		{"wrong_scene", "scene", "steps"},
		{"unadmitted", "bossAdmitted", false},
		{"wrong_phase", "phase", "initial_charge"},
	} {
		t.Run(test.name, func(t *testing.T) {
			state := map[string]any{"phase": "boss", "scene": "tracker", "bossWindowOpen": true,
				"bossAdmitted": true, "bossCycle": float64(1)}
			state[test.field] = test.value
			commands, err := echoChamberPopulation("boss_window", state)
			if test.field == "bossCycle" && err == nil {
				t.Fatal("invalid earned cycle was accepted")
			}
			for _, command := range commands {
				if _, actor := command.State.(ActorSensorState); actor {
					t.Fatal("unqualified window produced an actor command")
				}
			}
		})
	}
}

func TestEchoRemoverDurationDerivesFromSharedWindowPolicy(t *testing.T) {
	t.Parallel()
	raw, err := os.ReadFile("../../../testdata/research/rpcs3/analysis/20261010-echo-finite-remover-diagnostic/finite-command-contract.json")
	if err != nil {
		t.Fatal(err)
	}
	var contract struct {
		Descriptor struct{ Raw string }
	}
	if err := json.Unmarshal(raw, &contract); err != nil {
		t.Fatal(err)
	}
	descriptor, err := hex.DecodeString(contract.Descriptor.Raw)
	if err != nil || len(descriptor) != 0x3c || binary.BigEndian.Uint32(descriptor) != 0x8080046b {
		t.Fatal("independent native fixture is not the duration descriptor", err)
	}
	lower := math.Float32frombits(binary.BigEndian.Uint32(descriptor[0x2c:]))
	upper := math.Float32frombits(binary.BigEndian.Uint32(descriptor[0x30:]))
	width := binary.BigEndian.Uint32(descriptor[0x34:])
	if lower != 0 || upper != 511.75 || width != 11 {
		t.Fatal("native duration bounds or quantizer width changed")
	}
	command, err := echoChamberBossRemover()
	if err != nil {
		t.Fatal(err)
	}
	actor := command.State.(ActorSensorState)
	value := actor.Commands.Entries[0].Value.(ActorQuantizedValue)
	count := uint16(1 << width)
	step := float32((upper - lower) / float32(count-2))
	middle := float32(math.FMA(float64(step), 0.5, float64(lower)))
	seconds := float32(math.FMA(float64(step), float64(value.Code-1), float64(middle)))
	policy := float64(game.EchoChamberBossWindowDurationMillis) / 1000
	if value.Code != 80 || math.Abs(float64(seconds)-policy) > float64(step)/2 {
		t.Fatal("finite command is not the closest quantization of the shared policy", value.Code, seconds, policy)
	}
	// At the owner-qualified30Hz rate this value expires at597ticks. The
	// server deadline is600ticks; one quantization half-step plus one native
	// tick bounds this difference, not delivery latency or clock pause.
	if ticks := int(math.Round(float64(float32(seconds * 30)))); ticks != 597 ||
		math.Abs(float64(ticks)/30-policy) > float64(step)/2+1.0/30 {
		t.Fatal("finite normal timeout differs from its quantized policy", ticks)
	}
	var writer SchemaBitWriter
	if err := actor.Commands.Entries[0].write(&writer); err != nil {
		t.Fatal(err)
	}
	if writer.BitLen() != 49 || hex.EncodeToString(writer.Bytes()) != "2e75ba06d82800" {
		t.Fatal("finite production command differs from independent selector/hash/code encoding", writer.BitLen(), hex.EncodeToString(writer.Bytes()))
	}
}
