package bap

import (
	"fmt"
	"testing"
)

func TestROIRaidAksisActualFixedActorInputNeedsUniqueCurrentNativeLifetime(t *testing.T) {
	var terminal []byte
	for _, candidate := range loadActorLifecycleFixture(t).Cases {
		request := actorLifecycleRequest(t, candidate.Terminal)
		incident, err := DecodeStoryIncident(request.Body)
		if err != nil {
			continue
		}
		report, err := DecodeCombatIncident(incident)
		if err == nil && authoredStrikeOrdinaryActorKillReport(incident, report) {
			terminal = request.Body
			break
		}
	}
	if terminal == nil {
		t.Fatal("independent ordinary NPC report is unavailable")
	}
	for _, actor := range []roiRaidAksisActor{roiRaidAksisActors()[0], roiRaidAksisActors()[3]} {
		for _, trial := range []struct {
			name          string
			report        bool
			mapBubble     int32
			combatant     uint32
			body          uint64
			generation    uint64
			ambiguousLane bool
			allow         bool
		}{
			{"earned", true, 9, actor.Combatant, 14, 1, false, true},
			{"no-report", false, 9, actor.Combatant, 14, 1, false, false},
			{"unbound", true, 9, actor.Combatant, 15, 1, false, false},
			{"wrong-combatant", true, 9, actor.Combatant ^ 1, 14, 1, false, false},
			{"wrong-map", true, 23, actor.Combatant, 14, 1, false, false},
			{"old-life", true, 9, actor.Combatant, 14, 2, false, false},
			{"ambiguous-lane", true, 9, actor.Combatant, 14, 1, true, false},
		} {
			t.Run(actor.Kind+"/"+trial.name, func(t *testing.T) {
				activity, session := roiRaidInputFixture(t, "guard")
				request := firewallAVNativeTerminal(t, terminal, trial.combatant, actor.Member, 77)
				request = risingTideEncodeTerminalContext(t, request.Body, trial.mapBubble, 77)
				incident, err := DecodeStoryIncident(request.Body)
				if err != nil {
					t.Fatal(err)
				}
				report, err := DecodeCombatIncident(incident)
				if err != nil {
					t.Fatal(err)
				}
				session.selectedCore.Join.Identity.CharacterKey = report.Context.Header.Subject.Key
				session.selectedCore.MissionAuthority[actor.Key] = ActorSensorState{Enabled: true, Generation: resourcePointer(uint32(1))}
				if trial.ambiguousLane {
					other := actor.Key
					other.Index += 6
					session.selectedCore.MissionAuthority[other] = ActorSensorState{Enabled: true, Generation: resourcePointer(uint32(1))}
				}
				input := func(sequence uint32, body, retired, generation uint64) {
					t.Helper()
					record := StorySenseRecord{Sensor: actor.Key, Sequence: sequence,
						NativeFields: map[int]uint64{0: generation, 6: 0, 8: body, 9: 0, 10: retired, 11: 0}}
					batch := aKellRisingNativeActorBatch(t, record)
					writeMSBUintBits(batch, 0, 10, 6)
					update := NewSelectedAccountRequest(session.serviceToken, SAKind06, batch, 0)
					commitActorInputForTest(t, session.selectedCore, update)
					roiRaidDispatchInput(t, activity, session, update)
				}
				input(10, trial.body, 0, 1)
				if trial.report {
					request.ServiceToken = session.serviceToken
					roiRaidDispatchInput(t, activity, session, request)
				}
				input(11, 0, 1, trial.generation)
				input(12, 0, 1, trial.generation)
				state := activity.game.Snapshot().State
				actors := state["actors"].(map[string]any)
				value, _ := actors[fmt.Sprintf("id:%08x:2:%d", actor.Key.Key, actor.Key.Index)].(map[string]any)
				if earned := value["terminal"] == true; earned != trial.allow {
					t.Fatal("fixed actor terminal admission differs", value, trial.allow)
				}
				if len(state["pickups"].(map[string]any)) != 0 || state["phaseCleared"] == true || state["completed"] == true {
					t.Fatal("a fixed actor kill manufactured carry, containment or final completion")
				}
				if actor.Kind == "servitor" && value["cannonTerminal"] == true {
					t.Fatal("actor lifetime evidence manufactured a cannon/weapon witness")
				}
			})
		}
	}
}
