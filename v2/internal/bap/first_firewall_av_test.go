package bap

import (
	"fmt"

	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// The registered script, source adapters, projector and selected writer run
// normally. Cohort proofs in the driver are declared decoder-boundary inputs;
// they do not claim a retail First Firewall C06/C12 capture.
type firewallAVTrial struct {
	t        *testing.T
	serving  *retailPresentationTrial
	serial   int
	commands []game.Command
}

func (trial *firewallAVTrial) drain() {
	trial.t.Helper()
	activity := trial.serving.activity
	state := activity.game.Snapshot().State
	if err := activity.game.Drain(trial.serving.ctx, func(command game.Command) error {
		trial.commands = append(trial.commands, command)
		if command.Type == "activity.complete" || command.Type == "activity.results" || command.Type == "activity.stats" {
			return nil
		}
		return activity.policy.Adapter.Project(trial.serving.ctx, activity, command, state)
	}); err != nil {
		trial.t.Fatal("real First Firewall projection", err)
	}
}

func (trial *firewallAVTrial) send(kind string, values map[string]any) {
	trial.t.Helper()
	trial.serial++
	data := map[string]any{}
	for key, value := range values {
		data[key] = value
	}
	activity := trial.serving.activity
	state := activity.game.Snapshot().State
	for _, key := range []string{"scene", "epoch", "observationEpoch"} {
		field := key
		if key == "epoch" {
			field = "sceneEpoch"
		}
		if _, exists := data[key]; !exists {
			data[key] = state[field]
		}
	}
	if err := activity.game.Dispatch(trial.serving.ctx, game.Event{ID: fmt.Sprintf("firewall-av/%d", trial.serial), Type: kind, Data: data}); err != nil {
		trial.t.Fatal(err)
	}
	trial.drain()
}

func (trial *firewallAVTrial) scene(id string, index int32) {
	trial.t.Helper()
	session := trial.serving.sessions[1]
	session.restorationWire().current = &bubbleReference{Index: index, Ordinal: index, Kind: 1}
	session.selectedCore.PhaseScenes.observeCurrent(*session.restorationWire().current)
	if _, err := session.selectedCore.buildDestinationSensorSnapshot(index, true, true); err != nil {
		trial.t.Fatal(err)
	}
	clock := session.restorationWire().sensorClock()
	admitStrikePresentationSceneForTest(trial.t, session)
	session.restorationWire().restoreSensorClock(clock)
	trial.send("strike.scene.ready", map[string]any{"id": id})
}

func (trial *firewallAVTrial) trigger(name string) {
	trial.t.Helper()
	scenes, err := firstFirewallSpec().resolve()
	if err != nil {
		trial.t.Fatal(err)
	}
	session := trial.serving.sessions[1]
	for key, binding := range scenes[session.restorationWire().current.Index].bindings {
		if binding.ID != name {
			continue
		}
		request := gateLordOptionalTriggerRequest(trial.t, session, key, uint32(trial.serial+100))
		activity := trial.serving.activity
		activity.mu.Lock()
		err := activity.input(trial.serving.ctx, session, request)
		activity.mu.Unlock()
		if err != nil {
			trial.t.Fatal("actual source F29 ingress", err)
		}
		return
	}
	trial.t.Fatal("source trigger not found", name)
}

func (trial *firewallAVTrial) defend() {
	trial.t.Helper()
	trial.trigger("bunker")
	trial.scene("vault", 136)
	trial.trigger("console")
	if trial.serving.activity.game.Snapshot().State["phase"] != "waves" {
		trial.t.Fatal("earned source triggers did not begin the puzzle")
	}
}

func (trial *firewallAVTrial) cohort(wave, kind int) {
	trial.t.Helper()
	group := game.FirstFirewallWaveCohorts()[wave][kind]
	actors := map[string]any{}
	serials := make([]int, len(group.Actors))
	scenes, err := firstFirewallSpec().resolve()
	if err != nil {
		trial.t.Fatal(err)
	}
	var generation uint32
	for index, name := range group.Actors {
		var actor ActorSensorState
		for key, binding := range scenes[136].bindings {
			if binding.ID == name {
				actor = trial.serving.sessions[1].selectedCore.MissionAuthority[key].(ActorSensorState)
			}
		}
		if !actor.Enabled || actor.Generation == nil || *actor.Generation == 0 || generation != 0 && generation != *actor.Generation {
			trial.t.Fatal("declared cohort proof lacks one current published actor generation", name, actor, generation)
		}
		generation = *actor.Generation
		actors[name] = map[string]any{"generation": generation, "liveSequence": 1, "retiredZeroSequence": 2}
		serials[index] = 1 + wave*16 + kind*8 + index
	}
	trial.send("strike.actor.cohort.dead", map[string]any{"id": group.ID, "trusted": true, "authorityGeneration": generation,
		"actors": actors, "terminalSerials": serials})
}

func (trial *firewallAVTrial) boss() {
	trial.t.Helper()
	trial.defend()
	for wave := range game.FirstFirewallWaveCohorts() {
		trial.cohort(wave, 0)
		trial.cohort(wave, 1)
	}
	if trial.serving.activity.game.Snapshot().State["phase"] != "boss" {
		trial.t.Fatal("four exact finite formations did not release Kandorak")
	}
}

func (trial *firewallAVTrial) sequence(key StorySensorKey, marker uint8, arguments []uint32) retailPresentationObservation {
	trial.t.Helper()
	mark := trial.serving.Mark()
	trial.serving.Refresh(trial.t, 1)
	for _, row := range trial.serving.Observations()[mark:] {
		if row.Key == key && row.State.Marker == marker && (arguments == nil || reflect.DeepEqual(row.State.Arguments, arguments)) {
			return row
		}
	}
	trial.t.Fatal("selected writer omitted expected Firewall sequence", key, marker, arguments)
	return retailPresentationObservation{}
}
