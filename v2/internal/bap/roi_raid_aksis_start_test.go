package bap

import (
	"fmt"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// This is an explicit policy precondition, not a native carry/impact fixture.
// Only the later encoded chest observation crosses the real native input path.
func roiRaidAksisClearContainmentFixture(t *testing.T, activity *activityInstance) {
	t.Helper()
	sequence := 100
	send := func(kind string, values map[string]any) {
		t.Helper()
		sequence++
		values["epoch"], values["source"], values["generation"] = 1, kind, 1
		values["sequence"], values["atUnixMilli"] = sequence, time.Now().UnixMilli()
		if err := activity.game.Dispatch(t.Context(), game.Event{ID: fmt.Sprint(sequence), Type: "roi." + kind, Data: values}); err != nil {
			t.Fatal(err)
		}
	}
	send("player.present", map[string]any{"player": "0", "playerLife": 1})
	send("player.present", map[string]any{"player": "1", "playerLife": 1})
	for round, count := range []int{2, 3, 7} {
		nodes := make([]int, count)
		for node := range nodes {
			nodes[node] = node
		}
		send("containment.targets", map[string]any{"round": round, "nodes": nodes})
		for node := range count {
			name := fmt.Sprintf("%d/%d", round, node)
			captain, servitor := "captain/"+name, "servitor/"+name
			cannon, charge := "cannon/"+name, "charge/"+name
			send("actor.spawned", map[string]any{"actor": captain, "actorGeneration": 1, "kind": "cannon-captain", "element": "arc"})
			send("actor.terminal", map[string]any{"actor": captain, "actorGeneration": 1, "nativeTerminal": true})
			send("pickup.created", map[string]any{"actor": captain, "actorGeneration": 1, "pickup": cannon, "pickupGeneration": 1, "kind": "cannon", "element": "arc"})
			send("pickup.taken", map[string]any{"player": "0", "playerLife": 1, "pickup": cannon, "pickupGeneration": 1})
			send("actor.spawned", map[string]any{"actor": servitor, "actorGeneration": 1, "kind": "servitor", "element": "arc"})
			send("actor.terminal", map[string]any{"actor": servitor, "actorGeneration": 1, "nativeTerminal": true,
				"player": "0", "playerLife": 1, "pickup": cannon, "pickupGeneration": 1, "weaponPickup": cannon, "weaponElement": "arc"})
			send("pickup.released", map[string]any{"player": "0", "playerLife": 1, "pickup": cannon, "pickupGeneration": 1})
			send("pickup.created", map[string]any{"actor": servitor, "actorGeneration": 1, "pickup": charge, "pickupGeneration": 1, "kind": "charge"})
			send("pickup.taken", map[string]any{"player": "1", "playerLife": 1, "pickup": charge, "pickupGeneration": 1})
			send("containment.node", map[string]any{"player": "1", "playerLife": 1, "pickup": charge, "pickupGeneration": 1,
				"round": round, "node": node, "nativeImpact": true})
		}
	}
	state := activity.game.Snapshot().State
	if state["phaseCleared"] != true || state["containment"].(map[string]any)["stage"] != "cleared" {
		t.Fatal("trusted containment prerequisites did not clear the seven authored nodes")
	}
}

func TestROIRaidAksisChestNeedsPublishedCurrentPositiveThenBoundDead(t *testing.T) {
	for _, trial := range []struct {
		name               string
		live, bound, allow bool
		pendingArm, early  bool
		mutate             func(*Session, *StorySenseRecord)
	}{
		{name: "qualified", live: true, bound: true, allow: true},
		{name: "cold-zero", bound: true},
		{name: "missing-getter", live: true},
		{name: "before-containment-clear", live: true, bound: true, early: true},
		{name: "pending-arm-write", live: true, bound: true, pendingArm: true},
		{name: "wrong-object", live: true, bound: true, mutate: func(_ *Session, r *StorySenseRecord) { r.Sensor.Index = 0 }},
		{name: "wrong-generation", live: true, bound: true, mutate: func(_ *Session, r *StorySenseRecord) { r.State++ }},
		{name: "wrong-native-epoch", live: true, bound: true, mutate: func(_ *Session, r *StorySenseRecord) { r.LoadEpoch++ }},
		{name: "replacement-join", live: true, bound: true, mutate: func(s *Session, _ *StorySenseRecord) { s.resourceJoinGeneration++ }},
		{name: "unrequested", live: true, bound: true, mutate: func(s *Session, r *StorySenseRecord) {
			demand := s.selectedCore.MissionAuthority[r.Sensor].(ObjectInitialState)
			demand.Arguments = nil
			s.selectedCore.MissionAuthority[r.Sensor] = demand
		}},
		{name: "forged-committed-payload", live: true, bound: true, mutate: func(s *Session, r *StorySenseRecord) {
			committed := s.selectedCore.Senses[r.Sensor]
			committed.Enabled = true
			s.selectedCore.Senses[r.Sensor] = committed
		}},
	} {
		t.Run(trial.name, func(t *testing.T) {
			activity, session := roiRaidInputFixture(t, "guard")
			roiRaidAdmitPlayerFixture(activity, session)
			if !trial.early {
				roiRaidAksisClearContainmentFixture(t, activity)
			}
			if !trial.pendingArm {
				if err := activity.game.Drain(t.Context(), func(game.Command) error { return nil }); err != nil {
					t.Fatal(err)
				}
			}
			key := StorySensorKey{roiRaidGuardRegistry, 4, 1}
			session.selectedCore.MissionAuthority[key] = ObjectInitialState{Enabled: true, Generation: 7,
				Arguments: []ObjectInitialArgument{{ReportBoundEntity: true}}}
			input := func(sequence uint32, living, bound, mutate bool) {
				t.Helper()
				record := StorySenseRecord{Sensor: key, State: 7, Sequence: sequence, Enabled: living}
				if bound {
					record.Values = []StoryValue{{Schema: 0x80800478, BoundEntity: &ObjectBoundEntitySenseState{}}}
				}
				body := carryRecoverySenseBatch(record)
				writeMSBUintBits(body, 0, 10, 6)
				decoded, err := decodeStorySenseForBuild(body, bapwire.ClientBuildOrbis56578)
				if err != nil {
					t.Fatal(err)
				}
				record = decoded.Records[0]
				session.selectedCore.Senses[key] = record
				if mutate && trial.mutate != nil {
					trial.mutate(session, &record)
					if trial.name != "forged-committed-payload" {
						body = carryRecoverySenseBatch(record)
						writeMSBUintBits(body, 0, 10, uint64(record.LoadEpoch)<<1)
						decoded, err = decodeStorySenseForBuild(body, bapwire.ClientBuildOrbis56578)
						if err != nil {
							t.Fatal(err)
						}
						session.selectedCore.Senses[record.Sensor] = decoded.Records[0]
					}
				}
				roiRaidDispatchInput(t, activity, session, NewSelectedAccountRequest(session.serviceToken, SAKind06, body, 0))
			}
			if trial.live {
				input(10, true, true, false)
			}
			input(11, false, trial.bound, true)
			state := activity.game.Snapshot().State
			if advanced := state["phase"] == "guard-boss"; advanced != trial.allow {
				t.Fatalf("native chest advanced=%v, want %v; state=%v", advanced, trial.allow, state["containment"])
			}
			if state["completed"] == true {
				t.Fatal("the phase-one chest terminal completed the raid")
			}
			if trial.allow {
				epoch := state["sceneEpoch"]
				input(12, false, true, false)
				if activity.game.Snapshot().State["sceneEpoch"] != epoch {
					t.Fatal("duplicate chest advanced another scene")
				}
			}
		})
	}
}
