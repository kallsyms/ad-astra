package game

import "testing"

func (trial *caydeStashTrial) elevator() {
	trial.send("activity.ready", nil)
	trial.send("strike.scene.ready", map[string]any{"id": "blast"})
	trial.send("strike.trigger", map[string]any{"name": "goto-ship"})
	trial.send("strike.scene.ready", map[string]any{"id": "spire"})
	trial.send("strike.trigger", map[string]any{"name": "goto-ball"})
}

func (trial *caydeStashTrial) clearElevator() {
	trial.send("strike.squad", map[string]any{"name": "optional:elevator_squad", "authorityGeneration": 1, "generation": 1,
		"quota": []int{1, 1, 1, 1, 1, 1, 1}, "consumedByTemplate": []int{1, 1, 1, 1, 1, 1, 1}})
}

func (trial *caydeStashTrial) lift(name string, count int, fields map[string]any) {
	data := map[string]any{"name": name, "count": count, "revision": trial.runtime.Snapshot().State["liftRevision"]}
	for key, value := range fields {
		data[key] = value
	}
	trial.send("cayde.lift.monitor", data)
}

func TestCaydeStashLiftRequiresQuotaFreshBoardingSelectedTopAndOrdinaryExit(t *testing.T) {
	trial := newCaydeStashTrial(t)
	trial.elevator()
	trial.lift("a:top", 1, nil)
	trial.lift("a:bottom", 1, nil)
	trial.send("strike.trigger", map[string]any{"name": "goto-bridge"})
	trial.phase("elevator")
	if trial.runtime.Snapshot().State["selectedLift"] != "" {
		t.Fatal("car moved before earned quota")
	}
	trial.clearElevator()
	revision := trial.runtime.Snapshot().State["liftRevision"]
	trial.lift("b:bottom", 1, map[string]any{"revision": 1})
	trial.lift("b:bottom", 1, map[string]any{"observationEpoch": 99})
	trial.lift("b:bottom", 0, nil)
	trial.lift("b:top", 1, nil)
	if trial.runtime.Snapshot().State["selectedLift"] != "" {
		t.Fatal("old, empty or top sample selected a car")
	}
	trial.lift("b:bottom", 1, nil)
	trial.lift("a:top", 1, nil)
	trial.lift("b:top", 1, map[string]any{"sequence": 1})
	trial.send("strike.trigger", map[string]any{"name": "goto-bridge"})
	trial.phase("elevator")
	trial.lift("b:top", 1, nil)
	trial.phase("bridge")
	if trial.runtime.Snapshot().State["liftRevision"] != revision || trial.runtime.Snapshot().State["liftMode"] != "arrived" {
		t.Fatal("selected top did not retain earned arrival")
	}
	trial.send("strike.trigger", map[string]any{"name": "goto-bridge"})
	trial.phase("scan")
}

func TestCaydeStashLiftReconnectPreservesClearButRequiresNewAppliedBoarding(t *testing.T) {
	trial := newCaydeStashTrial(t)
	trial.elevator()
	trial.clearElevator()
	trial.lift("c:bottom", 1, nil)
	before := trial.runtime.Snapshot()
	trial.send("strike.observation.restarted", nil)
	trial.lift("c:top", 1, nil)
	if len(trial.runtime.Snapshot().Pending) != len(before.Pending) || trial.runtime.Snapshot().State["scene"] != "" {
		t.Fatal("replacement projected or arrived before fresh admission")
	}
	trial.send("strike.scene.ready", map[string]any{"id": "spire"})
	state := trial.runtime.Snapshot().State
	if state["elevatorCleared"] != true || state["selectedLift"] != "" || state["liftMode"] != "bottom" {
		t.Fatal("reconnect lost earned quota or retained a stale moving car", state)
	}
	trial.lift("c:bottom", 1, map[string]any{"revision": before.State["liftRevision"]})
	trial.phase("elevator")
	if trial.runtime.Snapshot().State["selectedLift"] != "" {
		t.Fatal("old applied monitor selected the replacement car")
	}
	trial.lift("a:bottom", 1, nil)
	trial.lift("a:top", 1, nil)
	trial.phase("bridge")
}

func TestCaydeStashLiftArrivalReconnectRestoresBridgeBeforeOrdinaryExit(t *testing.T) {
	trial := newCaydeStashTrial(t)
	trial.elevator()
	trial.clearElevator()
	trial.lift("b:bottom", 1, nil)
	trial.lift("b:top", 1, nil)
	trial.phase("bridge")
	before := trial.runtime.Snapshot()
	oldCommands := make(map[string]bool, len(before.Pending))
	for _, command := range before.Pending {
		oldCommands[command.ID] = true
	}
	trial.send("strike.observation.restarted", nil)
	trial.send("strike.scene.ready", map[string]any{"id": "spire"})
	state := trial.runtime.Snapshot().State
	if state["phase"] != "bridge" || state["liftArrived"] != true ||
		state["elevatorCleared"] != true || state["selectedLift"] != "b" ||
		state["liftMode"] != "arrived" || state["liftRevision"] == before.State["liftRevision"] {
		t.Fatal("fresh scene lost earned arrival or reused its monitor challenge", state)
	}
	bridge := false
	for _, command := range trial.runtime.Snapshot().Pending {
		if !oldCommands[command.ID] &&
			command.Type == "objective.activate" && command.Objective == "bridge" {
			bridge = true
		}
	}
	if !bridge {
		t.Fatal("earned arrival reentry omitted the bridge objective")
	}
	trial.lift("a:bottom", 1, map[string]any{"revision": before.State["liftRevision"]})
	trial.lift("a:top", 1, map[string]any{"revision": before.State["liftRevision"]})
	trial.phase("bridge")
	if trial.runtime.Snapshot().State["selectedLift"] != "b" {
		t.Fatal("old monitor changed the earned car after reentry")
	}
	trial.send("strike.trigger", map[string]any{"name": "goto-bridge"})
	trial.phase("scan")
}
