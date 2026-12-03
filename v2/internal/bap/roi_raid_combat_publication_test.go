package bap

import (
	"fmt"
	"testing"
)

func TestROIRaidActualTerminalWitnessSurvivesFailedCombatStatisticsPublication(t *testing.T) {
	var source []byte
	for _, candidate := range loadActorLifecycleFixture(t).Cases {
		request := actorLifecycleRequest(t, candidate.Terminal)
		incident, err := DecodeStoryIncident(request.Body)
		if err != nil {
			continue
		}
		report, err := DecodeCombatIncident(incident)
		if err == nil && authoredStrikeOrdinaryActorKillReport(incident, report) {
			source = request.Body
			break
		}
	}
	if source == nil {
		t.Fatal("independent ordinary kill source is unavailable")
	}
	request := firewallAVNativeTerminal(t, source, 0x31ef8182, 0x5cfe4c22, 77)
	request = risingTideEncodeTerminalContext(t, request.Body, 24, 77)
	incident, err := DecodeStoryIncident(request.Body)
	if err != nil {
		t.Fatal(err)
	}
	report, err := DecodeCombatIncident(incident)
	if err != nil {
		t.Fatal(err)
	}
	storeSession := newPeerPublicationSession(t, NewRegistry(), nil, t.Name())
	account, character, err := storeSession.accountProjectionState(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := storeSession.server.Store.DB().ExecContext(t.Context(), "UPDATE characters SET runtime_key_hex=? WHERE id=?",
		fmt.Sprintf("%016x", report.Context.Header.Subject.Key), character.ID); err != nil {
		t.Fatal(err)
	}
	activity, session := roiRaidInputFixture(t, "nest-boss")
	activity.owner = account.ID + "/" + character.ID
	session.server = storeSession.server
	core := session.selectedCore
	core.Join.Identity.AccountKey, core.Join.Identity.CharacterKey = 1, report.Context.Header.Subject.Key
	core.combatAdmissionIdentity = missionCombatAdmissionIdentity(core.Join)
	key := StorySensorKey{roiRaidVosikRegistry, 2, 10}
	core.MissionAuthority[key] = ActorSensorState{Enabled: true, Generation: resourcePointer(uint32(1))}
	record := StorySenseRecord{Sensor: key, Sequence: 10, NativeFields: map[int]uint64{0: 1, 6: 0, 8: 14, 9: 0, 10: 0, 11: 0}}
	body := aKellRisingNativeActorBatch(t, record)
	writeMSBUintBits(body, 0, 10, 6)
	observation := NewSelectedAccountRequest(session.serviceToken, SAKind06, body, 0)
	commitActorInputForTest(t, core, observation)
	roiRaidDispatchInput(t, activity, session, observation)
	request.ServiceToken = session.serviceToken
	roiRaidDispatchInput(t, activity, session, request)
	state := activity.game.Snapshot().State
	actors := state["actors"].(map[string]any)
	boss := actors[fmt.Sprintf("id:%08x:2:10", roiRaidVosikRegistry)].(map[string]any)
	if boss["terminalWitness"] == nil || boss["terminal"] == true || state["phaseCleared"] == true {
		t.Fatal("failed statistics publication lost the actual C12 witness or manufactured a terminal", boss)
	}
	if len(activity.game.Snapshot().Pending) == 0 {
		t.Fatal("failed writer consumed the pending publication")
	}
	if state["stats"].(map[string]any)["kills"] != float64(1) {
		t.Fatal("control did not execute generic combat accounting after the physical witness")
	}
	roiRaidDispatchInput(t, activity, session, request)
	if activity.game.Snapshot().State["stats"].(map[string]any)["kills"] != float64(1) {
		t.Fatal("failed delivery retry duplicated the original combat statistic")
	}
}
