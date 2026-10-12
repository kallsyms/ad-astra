package bap

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
)

func worldsGraveKranoxFrames(t *testing.T) []actorLifecycleFrame {
	t.Helper()
	blob, err := os.ReadFile("testdata/worlds-grave-kranox-terminal.json")
	if err != nil {
		t.Fatal(err)
	}
	if fmt.Sprintf("%x", sha256.Sum256(blob)) != "ebc3cece606deccd766bfc9c713e9b41860fc3732798eb121e612f648e945cef" {
		t.Fatal("complete native Kranox lifecycle fixture changed")
	}
	var fixture struct{ Frames []actorLifecycleFrame }
	if err := json.Unmarshal(blob, &fixture); err != nil || len(fixture.Frames) != 5 {
		t.Fatal("missing native generation, positive BODY, terminal and retired getter", err)
	}
	return fixture.Frames
}

// Only the two selected-player identities change for the authenticated test
// lease. Every other bit of this complete native report stays unchanged.
func worldsGraveKranoxRequest(t *testing.T, primary *Session, frame actorLifecycleFrame) SelectedAccountRequest {
	t.Helper()
	request := actorLifecycleRequest(t, frame)
	if frame.Kind == SAIncident {
		const nativePlayer uint64 = 0x2000000011f35ec8
		var bits strings.Builder
		for _, value := range request.Body {
			fmt.Fprintf(&bits, "%08b", value)
		}
		original := fmt.Sprintf("%064b", nativePlayer)
		if strings.Count(bits.String(), original) != 2 {
			t.Fatal("native terminal no longer has exactly the subject and attacker keys")
		}
		rebased := strings.ReplaceAll(bits.String(), original, fmt.Sprintf("%064b", primary.selectedCore.Join.Identity.CharacterKey))
		body := make([]byte, len(request.Body))
		for bit, value := range rebased {
			if value == '1' {
				body[bit/8] |= 1 << (7 - bit%8)
			}
		}
		incident, err := DecodeStoryIncident(body)
		if err != nil {
			t.Fatal(err)
		}
		report, err := DecodeCombatIncident(incident)
		if err != nil || !report.Attacker.ownedBy(report.Context.Header.Subject) ||
			report.Context.Header.Subject.Key != primary.selectedCore.Join.Identity.CharacterKey ||
			report.Context.Header.Serial != 0x193eace9 || report.Victim.Unknown10 == nil || *report.Victim.Unknown10 != 0x5cfe4c22 {
			t.Fatal("rebased native terminal lost its selected player or Kranox member", err)
		}
		request.Body = body
	}
	return NewSelectedAccountRequest(primary.serviceToken, request.Kind, request.Body, 0)
}

func TestWorldsGraveActualPrimaryKeyBeforeKranoxDestruction(t *testing.T) {
	activity, primary, pickup := primaryLootPickupContext(t)
	frames := worldsGraveKranoxFrames(t)
	for _, frame := range frames[:3] {
		runTriggerAdmissionRequest(t, primary, worldsGraveKranoxRequest(t, primary, frame))
	}
	request := lootPickupRequest(t, primary, pickup)
	runTriggerAdmissionRequest(t, primary, request)
	before := activity.game.Snapshot()
	if before.State["keyReported"] != true || before.State["keyEarned"] != false || before.State["phase"] != "kranox" {
		t.Fatal("actual primary callback borrowed an unearned boss destruction", before.State)
	}
	runTriggerAdmissionRequest(t, primary, worldsGraveKranoxRequest(t, primary, frames[3]))
	if activity.game.Snapshot().State["keyEarned"] != false {
		t.Fatal("terminal alone bypassed the newer retired BODY-zero getter")
	}
	runTriggerAdmissionRequest(t, primary, worldsGraveKranoxRequest(t, primary, frames[4]))
	after := activity.game.Snapshot()
	if after.State["keyEarned"] != true || after.State["phase"] != "reach-grave" || after.State["completed"] != false {
		t.Fatal("original key-before-terminal order did not earn the incomplete Grave route", after.State)
	}
	runTriggerAdmissionRequest(t, primary, request)
	if activity.game.Snapshot().Revision != after.Revision {
		t.Fatal("duplicate actual key report emitted another route transition")
	}
}
