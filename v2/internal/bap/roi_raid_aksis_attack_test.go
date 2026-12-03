package bap

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func roiRaidNativeAttackIncidentFixture(t *testing.T) StoryIncident {
	t.Helper()
	raw, err := os.ReadFile("testdata/roi-native-combat-incidents.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Incidents []struct {
			Events  []uint16 `json:"native_events"`
			Payload string   `json:"payload_hex"`
		} `json:"incidents"`
	}
	if err := json.Unmarshal(raw, &fixture); err != nil || len(fixture.Incidents) != 2 {
		t.Fatal("missing actual native King terminal reports", err)
	}
	payload, err := hex.DecodeString(fixture.Incidents[0].Payload)
	if err != nil {
		t.Fatal(err)
	}
	body, err := (StoryIncident{Events: fixture.Incidents[0].Events, Payload: payload}).Marshal()
	if err != nil {
		t.Fatal(err)
	}
	canonical, err := fromOrbisIncident.translate(body)
	if err != nil {
		t.Fatal(err)
	}
	incident, err := DecodeStoryIncident(canonical)
	if err != nil {
		t.Fatal(err)
	}
	return incident
}

func roiRaidNativeAttackReportFixture(t *testing.T) CombatIncident {
	t.Helper()
	report, err := DecodeCombatIncident(roiRaidNativeAttackIncidentFixture(t))
	if err != nil {
		t.Fatal(err)
	}
	return report
}

func roiRaidAttackEvidenceFixture(t *testing.T) (*activityInstance, *Session, CombatIncident, map[string]any, string) {
	t.Helper()
	activity, session := roiRaidInputFixture(t, "guard")
	report := roiRaidNativeAttackReportFixture(t)
	core := session.selectedCore
	core.Join.Identity.CharacterKey = report.Context.Header.Subject.Key
	core.MissionAuthority[core.primaryPlayerSensorKey()] = missionPlayerState{initialPlayerSensorState(core.Join.Identity.CharacterKey)}
	roiRaidAdmitPlayerFixture(activity, session)
	session.resourceJoinGeneration = 3
	roiRaidDispatchInput(t, activity, session, NewSelectedAccountRequest(session.serviceToken, SAKind06, nil, 0))
	state := activity.game.Snapshot().State
	actor := roiRaidAksisActors()[0]
	source := fmt.Sprintf("%08x:2:%d", actor.Key.Key, actor.Key.Index)
	state["actors"].(map[string]any)["id:"+source] = map[string]any{
		"generation": float64(1), "containmentRound": float64(0),
	}
	return activity, session, report, state, source
}

// The input bytes are an actual King report; the Aksis actor/life fixture only
// exercises diagnostic extraction. It is not an observed Aksis cannon hit.
func TestROIRaidAksisNativeAttackRetainsActualBytesAndFrozenCurrentLife(t *testing.T) {
	activity, session, report, state, source := roiRaidAttackEvidenceFixture(t)
	evidence := activity.roiRaidAksisNativeAttack(session, report, state, source, 1, 1000)
	if evidence == nil || evidence["compactAppliedHitTags"] != "0020001c220208" || evidence["context40"] != int8(1) ||
		evidence["compactValid"] != true || evidence["dictionary"] != "80aacb82" || evidence["version"] != 1 ||
		evidence["source"] != source || evidence["serial"] != report.Context.Header.Serial ||
		evidence["actorGeneration"] != uint32(1) || evidence["containmentRound"] != float64(0) ||
		evidence["sourceJoin"] != "0000000000000003" || len(evidence["sourceAdmission"].(string)) != 64 {
		t.Fatal("actual native attack bytes/source tuple changed", evidence)
	}
	attacker := fmt.Sprintf("%016x", *report.Attacker.CharacterKey)
	current, _ := evidence["attackerCurrent"].(map[string]any)
	if evidence["attackerCharacter"] != attacker || current["player"] != attacker || current["life"] != float64(1) ||
		current["participant"] != activity.owner {
		t.Fatal("actual attacker did not resolve to its own current admission", evidence)
	}
	person := state["players"].(map[string]any)["id:"+attacker].(map[string]any)
	person["life"] = float64(2)
	person["admission"] = strings.Repeat("f", 64)
	if current["life"] != float64(1) || current["admission"] == person["admission"] {
		t.Fatal("later player state retargeted original attack evidence")
	}
	actors := state["actors"].(map[string]any)
	actors["id:"+source].(map[string]any)["containmentRound"] = float64(1)
	if evidence["containmentRound"] != float64(0) {
		t.Fatal("later round relabeled the producing actor")
	}
}

func TestROIRaidAksisNativeAttackNeverBorrowsReporterForUnresolvedAttacker(t *testing.T) {
	for _, trial := range []struct {
		name string
		key  *uint64
	}{
		{"missing", nil},
		{"NPC", resourcePointer(uint64(0))},
		{"foreign-unresolved", resourcePointer(uint64(0x1112131415161718))},
	} {
		t.Run(trial.name, func(t *testing.T) {
			activity, session, report, state, source := roiRaidAttackEvidenceFixture(t)
			report.Attacker.CharacterKey = trial.key
			evidence := activity.roiRaidAksisNativeAttack(session, report, state, source, 1, 1000)
			if evidence == nil || evidence["attackerCurrent"] != nil {
				t.Fatal("unresolved attacker borrowed the authenticated reporter", evidence)
			}
			if trial.key == nil && evidence["attackerCharacter"] != nil ||
				trial.key != nil && evidence["attackerCharacter"] != fmt.Sprintf("%016x", *trial.key) {
				t.Fatal("original attacker identity was replaced", evidence)
			}
		})
	}
}

func TestROIRaidAksisNativeAttackKeepsMalformedRawSetWithoutPermission(t *testing.T) {
	activity, session, report, state, source := roiRaidAttackEvidenceFixture(t)
	report.Context.AppliedHitTags = [7]byte{255, 255, 255, 255, 255, 255, 255}
	evidence := activity.roiRaidAksisNativeAttack(session, report, state, source, 1, 1000)
	if evidence == nil || evidence["compactValid"] != false || evidence["compactAppliedHitTags"] != "ffffffffffffff" {
		t.Fatal("malformed source bytes were discarded or classified", evidence)
	}
	for _, forbidden := range []string{"cannonTerminal", "weaponElement", "weaponPickup", "charged", "pickup", "nativeImpact"} {
		if _, present := evidence[forbidden]; present {
			t.Fatal("diagnostic evidence manufactured gameplay permission", forbidden)
		}
	}
	if state["phaseCleared"] == true || len(state["pickups"].(map[string]any)) != 0 {
		t.Fatal("diagnostic extraction mutated gameplay")
	}
}

func TestROIRaidAksisNativeAttackRequiresQualifiedOriginalSource(t *testing.T) {
	for _, trial := range []struct {
		name   string
		mutate func(*Session, *CombatIncident, map[string]any, string)
	}{
		{"no-C03", func(s *Session, _ *CombatIncident, _ map[string]any, _ string) {
			s.selectedCore.combatAdmissionIdentity = [32]byte{}
		}},
		{"no-join", func(s *Session, _ *CombatIncident, _ map[string]any, _ string) { s.resourceJoinGeneration = 0 }},
		{"foreign-subject", func(_ *Session, r *CombatIncident, _ map[string]any, _ string) { r.Context.Header.Subject.Key++ }},
		{"unknown-actor-round", func(_ *Session, _ *CombatIncident, state map[string]any, source string) {
			delete(state["actors"].(map[string]any)["id:"+source].(map[string]any), "containmentRound")
		}},
		{"wrong-generation", func(_ *Session, _ *CombatIncident, state map[string]any, source string) {
			state["actors"].(map[string]any)["id:"+source].(map[string]any)["generation"] = float64(2)
		}},
	} {
		t.Run(trial.name, func(t *testing.T) {
			activity, session, report, state, source := roiRaidAttackEvidenceFixture(t)
			trial.mutate(session, &report, state, source)
			if evidence := activity.roiRaidAksisNativeAttack(session, report, state, source, 1, 1000); evidence != nil {
				t.Fatal("unqualified source acquired a diagnostic binding", evidence)
			}
		})
	}
}

func TestROIRaidAksisNativeAttackDoesNotBorrowExpiredPlayerLife(t *testing.T) {
	activity, session, report, _, source := roiRaidAttackEvidenceFixture(t)
	if err := activity.game.Dispatch(t.Context(), game.Event{ID: "current-life-loss-fixture", Type: "combat.report",
		Data: map[string]any{"kind": "death", "participant": activity.owner}}); err != nil {
		t.Fatal(err)
	}
	state := activity.game.Snapshot().State
	// The fixture actor is diagnostic scaffolding, independent of the lost life.
	state["actors"].(map[string]any)["id:"+source] = map[string]any{"generation": float64(1), "containmentRound": float64(0)}
	activity.checkpointLife.dead = true
	evidence := activity.roiRaidAksisNativeAttack(session, report, state, source, 1, 1000)
	if evidence == nil || evidence["attackerCurrent"] != nil {
		t.Fatal("expired player life was supplied as a current attacker", evidence)
	}
}

func TestROIRaidAksisServingTerminalKeepsOriginalAttackWithoutCannonCredit(t *testing.T) {
	activity, session, _, _, source := roiRaidAttackEvidenceFixture(t)
	actor := roiRaidAksisActors()[0]
	session.selectedCore.MissionAuthority[actor.Key] = ActorSensorState{Enabled: true, Generation: resourcePointer(uint32(1))}
	input := func(sequence uint32, body, retired uint64) {
		t.Helper()
		record := StorySenseRecord{Sensor: actor.Key, Sequence: sequence,
			NativeFields: map[int]uint64{0: 1, 6: 0, 8: body, 9: 0, 10: retired, 11: 0}}
		batch := aKellRisingNativeActorBatch(t, record)
		writeMSBUintBits(batch, 0, 10, 6)
		request := NewSelectedAccountRequest(session.serviceToken, SAKind06, batch, 0)
		commitActorInputForTest(t, session.selectedCore, request)
		roiRaidDispatchInput(t, activity, session, request)
	}
	input(10, 14, 0)
	incident := roiRaidNativeAttackIncidentFixture(t)
	body, err := incident.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	// Only the actor identity, map and serial adapt this captured King report to
	// the declared serving fixture. Its native attack bytes remain unchanged.
	request := firewallAVNativeTerminal(t, body, actor.Combatant, actor.Member, 77)
	request = risingTideEncodeTerminalContext(t, request.Body, 9, 77)
	request.ServiceToken = session.serviceToken
	roiRaidDispatchInput(t, activity, session, request)
	read := func() map[string]any {
		t.Helper()
		actors := activity.game.Snapshot().State["actors"].(map[string]any)
		return actors["id:"+source].(map[string]any)
	}
	value := read()
	witness, _ := value["terminalWitness"].(map[string]any)
	attack, _ := witness["nativeAttack"].(map[string]any)
	if attack["compactAppliedHitTags"] != "0020001c220208" || attack["context40"] != float64(1) ||
		attack["serial"] != float64(77) || attack["source"] != source || attack["compactValid"] != true ||
		attack["attackerCurrent"] == nil {
		t.Fatal("ordinary input discarded or retargeted the original native attack", witness)
	}
	input(11, 0, 1)
	input(12, 0, 1)
	value = read()
	if value["terminal"] != true || value["cannonTerminal"] == true ||
		len(activity.game.Snapshot().State["pickups"].(map[string]any)) != 0 {
		t.Fatal("raw attack evidence supplied cannon or pickup permission", value)
	}
	kept := value["terminalWitness"].(map[string]any)["nativeAttack"].(map[string]any)
	if kept["compactAppliedHitTags"] != attack["compactAppliedHitTags"] || kept["serial"] != attack["serial"] {
		t.Fatal("later F2 retirement replaced the original C12 evidence")
	}
}
