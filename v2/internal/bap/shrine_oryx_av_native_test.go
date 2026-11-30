package bap

import (
	"fmt"
	"reflect"
	"slices"
	"testing"
)

// Independent Crota native terminal layout; only source179 identities/serial
// change. Encoded counterfactual input, not a retail Shrine packet claim.
func shrineOryxAVTerminal(t *testing.T, trial *shrineOryxAVTrial, combatant, member, serial uint32) SelectedAccountRequest {
	t.Helper()
	frame := loadFixtureBAPFrameForTest(t, "captures/rpcs3/analysis/20261007-crota-review/crota-terminal-kill-feedback.jsonl", MsgSelectedAccountReq, 2698)
	request, err := ParseSelectedAccountRequest(frame.Payload)
	if err != nil {
		t.Fatal(err)
	}
	incident, err := DecodeStoryIncident(request.Body)
	if err != nil {
		t.Fatal(err)
	}
	incident.Payload = slices.Clone(incident.Payload)
	for _, word := range [][2]uint32{{0x91f04fce, combatant}, {0x5cfe4c22, member}} {
		matches, offset := 0, 0
		for bit := 0; bit+32 <= len(incident.Payload)*8; bit++ {
			if readMSBUintBits(incident.Payload, bit, 32) == uint64(word[0]) {
				matches++
				offset = bit
			}
		}
		if matches != 1 {
			t.Fatal("independent native identity word not unique", fmt.Sprintf("%08x", word[0]), matches)
		}
		writeMSBUintBits(incident.Payload, offset, 32, uint64(word[1]))
	}
	writeMSBUintBits(incident.Payload, 0, 32, uint64(serial))
	report, err := DecodeCombatIncident(incident)
	if err != nil || report.Context.Header.Subject.Key != trial.sessions[1].selectedCore.Join.Identity.CharacterKey || report.Victim.Identity.CombatantNameHash == nil || *report.Victim.Identity.CombatantNameHash != combatant || report.Victim.Unknown10 == nil || *report.Victim.Unknown10 != member {
		t.Fatal("rebound native identities changed", err)
	}
	request.Body, err = incident.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	request.ServiceToken = trial.sessions[1].serviceToken
	return request
}

func (trial *shrineOryxAVTrial) killNative(t *testing.T, id string, sequence uint32) {
	t.Helper()
	actor := shrineOryxFixedActors[id]
	scene, err := destinationPackageScene("shrine-oryx", actor.Map*8)
	if err != nil {
		t.Fatal(err)
	}
	sensor, err := scene.sensorNamed(fmt.Sprintf("%08x", actor.Registry), actor.Actor, 2)
	if err != nil {
		t.Fatal(err)
	}
	key := StorySensorKey{actor.Registry, 2, sensor.Index}
	demand := trial.sessions[1].selectedCore.MissionAuthority[key].(ActorSensorState)
	if demand.Generation == nil || !demand.Enabled {
		t.Fatal("native fixture has no enabled published allocation", id)
	}
	generation := *demand.Generation
	combatant := shrineOryxApproachCombatants[id]
	if id == "frigoris" {
		combatant = 0x7dbd1475
	}
	if id == "sardok" {
		combatant = 0x56f0f92a
	}
	session := trial.sessions[1]
	trial.native(t, NewSelectedAccountRequest(session.serviceToken, SAKind06, aKellRisingActorSense(t, key, generation, sequence, 14, false), 0))
	trial.native(t, shrineOryxAVTerminal(t, trial, combatant, actor.Member, sequence+10000))
	trial.native(t, NewSelectedAccountRequest(session.serviceToken, SAKind06, aKellRisingActorSense(t, key, generation, sequence+1, 0, true), 0))
}

func TestShrineOryxAVNativeFixedOptionalClearDoesNotRecreateOnResume(t *testing.T) {
	trial := newShrineOryxAVTrial(t, 0x2000000011f35ec8)
	trial.start(t)
	trial.enter(t, "gatehouse", 96)
	session := trial.sessions[1]
	trial.native(t, shrineOryxAVTriggerRequest(t, trial, StorySensorKey{shrineOryxGatehouse, 29, 34}, 501, session.selectedCore.Join.Identity.CharacterKey))
	before := trial.population(t)
	trial.killNative(t, "servitor", 600)
	if trial.activity.game.Snapshot().State["clearedActors"].(map[string]any)["servitor"] != true {
		t.Fatal("source current native terminal/getter did not qualify Servitor")
	}
	trial.activity.mu.Lock()
	err := trial.activity.policy.Adapter.Resume(trial.ctx, trial.activity, "shrine-cleared-fixed-resume")
	trial.activity.mu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	trial.enter(t, "gatehouse", 96)
	after := trial.population(t)
	key := StorySensorKey{shrineOryxGatehouse, 2, 12}
	if after[key].ActorEnabled || after[key].Generation != before[key].Generation {
		t.Fatal("Resume recreated an earned optional fixed death", before[key], after[key])
	}
}

func TestShrineOryxAVNativeBossAndCoreIgnoreSurvivingOptionalAdds(t *testing.T) {
	trial := newShrineOryxAVTrial(t, 0x2000000011f35ec8)
	trial.start(t)
	trial.enter(t, "gatehouse", 96)
	trial.killNative(t, "frigoris", 700)
	if trial.activity.game.Snapshot().State["frigorisDefeated"] != true {
		t.Fatal("source Frigoris native boundary did not advance")
	}
	trial.enter(t, "shrine", 72)
	session := trial.sessions[1]
	trial.native(t, shrineOryxAVTriggerRequest(t, trial, StorySensorKey{shrineOryxMission, 29, 34}, 801, session.selectedCore.Join.Identity.CharacterKey))
	trial.clear(t, "sq_chamber_trooper_a", []int{1, 1, 1})
	trial.clear(t, "sq_chamber_trooper_b", []int{1, 1, 1})
	trial.send(t, "strike.interaction", map[string]any{"name": "ghost"}) // Unchanged Ghost decoder boundary, independently accepted nativeOct13.
	requests := shrineOryxRecordedCoreRequests(t, session)
	trial.native(t, requests["birth"])
	key := StorySensorKey{shrineOryxReactor, 2, 27}
	boss := session.selectedCore.MissionAuthority[key].(ActorSensorState)
	trial.native(t, NewSelectedAccountRequest(session.serviceToken, SAKind06, aKellRisingActorSense(t, key, *boss.Generation, 900, 6, false), 0))
	before := trial.population(t)
	wizard := StorySensorKey{shrineOryxReactor, 1, 34}
	knight := StorySensorKey{shrineOryxReactor, 1, 37}
	if before[wizard].Generation == 0 || before[knight].Generation == 0 {
		t.Fatal("current damage did not earn both source reinforcement types")
	}
	trial.killNative(t, "sardok", 901)
	if trial.activity.game.Snapshot().State["phase"] != "destroy-shrine" {
		t.Fatal("surviving optional adds became a boss completion gate")
	}
	afterBoss := trial.population(t)
	for _, key := range []StorySensorKey{wizard, knight} {
		if afterBoss[key].Generation != before[key].Generation || afterBoss[key].Seed != before[key].Seed {
			t.Fatal("boss terminal replaced surviving add lifetime", key, before[key], afterBoss[key])
		}
		for _, count := range afterBoss[key].Counts {
			if count != 0 {
				t.Fatal("boss terminal retained add replenishment", key)
			}
		}
	}
	trial.native(t, requests["terminal"])
	trial.native(t, requests["removal"])
	if trial.activity.game.Snapshot().State["completed"] != true || len(trial.activity.game.Snapshot().Pending) != 0 {
		t.Fatal("actual qualified core did not settle ordinary completion")
	}
	after := trial.population(t)
	for _, key := range []StorySensorKey{wizard, knight} {
		if after[key].Generation != before[key].Generation || after[key].Seed != before[key].Seed {
			t.Fatal("completion replaced surviving cohort", key, before[key], after[key])
		}
	}
}

func TestShrineOryxAVAllApproachStagesUseNativeOwnedVolumesAndWriter(t *testing.T) {
	trial := newShrineOryxAVTrial(t, 0x2000000011f35ec8)
	trial.start(t)
	for _, scene := range []struct {
		name      string
		index     int32
		mapBubble int32
	}{{"gatehouse", 96, 12}, {"wisdom", 104, 13}, {"shrine", 72, 9}} {
		trial.enter(t, scene.name, scene.index)
		for i, route := range shrineOryxRoutes {
			if route.MapBubble != scene.mapBubble {
				continue
			}
			trial.enter(t, scene.name, scene.index) // Refresh reset the player getter; provide fresh real Started again.
			source, err := destinationPackageScene("shrine-oryx", scene.index)
			if err != nil {
				t.Fatal(err)
			}
			sensor, err := source.sensorNamed(fmt.Sprintf("%08x", route.Registry), route.Name, 29)
			if err != nil {
				t.Fatal(err)
			}
			session := trial.sessions[1]
			trial.native(t, shrineOryxAVTriggerRequest(t, trial, StorySensorKey{route.Registry, 29, sensor.Index}, uint32(12000+i), session.selectedCore.Join.Identity.CharacterKey))
			states := trial.population(t)
			for _, stage := range shrineOryxApproachOrder {
				encounter := shrineOryxApproaches[stage]
				if encounter.MapBubble != scene.mapBubble {
					continue
				}
				earned := trial.activity.game.Snapshot().State["approachStages"].(map[string]any)[stage] == true
				for _, group := range encounter.Groups {
					sensor, err := source.sensorNamed(fmt.Sprintf("%08x", encounter.Registry), group.Name, 1)
					if err != nil {
						t.Fatal(err)
					}
					actual := states[StorySensorKey{encounter.Registry, 1, sensor.Index}]
					if earned {
						if actual.Generation == 0 || !reflect.DeepEqual(actual.Counts, group.Counts) {
							t.Fatal("native earned stage omitted its exact published demand", stage, group.Name, actual)
						}
					} else {
						for _, count := range actual.Counts {
							if count > 0 {
								t.Fatal("future source stage allocated before its volume", route.ID, stage, group.Name)
							}
						}
					}
				}
			}
		}
		if scene.name == "gatehouse" {
			trial.killNative(t, "frigoris", 13000)
		}
	}
}
