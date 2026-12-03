package bap

import (
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// The prior route/nodes are explicit offline scaffolding. Only current native
// Walker life and ordinary terminal evidence can earn the actual serving
// completion and its receipt-bound client successor edge.
func TestROICampaignPlagueWalkerTerminalPublishesEarnedSuccessorEdge(t *testing.T) {
	chapter := roiPlaguelandsChapter()
	prefix, err := game.OpenDefinition(t.Context(), t.Name()+"/cutoff", "fixture", chapter.gameDefinition(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := prefix.Dispatch(t.Context(), game.Event{ID: "create", Type: "activity.created"}); err != nil {
		t.Fatal(err)
	}
	cutoff := prefix.Snapshot().State
	last := chapter.Stages[len(chapter.Stages)-1]
	cutoff["stageIndex"], cutoff["phase"], cutoff["scene"] = float64(len(chapter.Stages)-1), last.ID, "slice-160"
	earned := map[string]any{}
	for _, stage := range chapter.Stages[:len(chapter.Stages)-1] {
		earned[stage.ID] = true
	}
	cutoff["earnedStages"] = earned
	trial := newRetailPresentationTrial(t, retailPresentationOptions{
		Kind: chapter.Kind, Selection: chapter.Selection, Scenes: map[int]int32{1: 160}, MainWriter: true,
		OwnerCharacterKey: 0x2000000011f35ec8, CutoffState: cutoff,
		CutoffEvidence: []string{"explicit offline prior Plaguelands route, two generators and three gun nodes cutoff; not native gameplay acceptance"},
	})
	activity, primary := trial.activity, trial.sessions[1]
	activity.startedAt = trial.origin
	defer activity.cancelMissionDeadline()
	input := func(request SelectedAccountRequest) {
		t.Helper()
		if err := primary.handleSelectedAccount(t.Context(), Plaintext{Payload: request.Marshal()}); err != nil {
			t.Fatal("native Walker ingress", err)
		}
	}
	input(roiCampaignNativePlayerFeedback(t, primary, 20, 1, true))
	roiCampaignPublishNativeWorld(t, trial)
	for _, command := range []game.Command{{Type: "objective.activate", Objective: last.ID}, {Type: "encounter.activate", Objective: "current"}} {
		if err := activity.activityAdapter().Project(t.Context(), activity, command, activity.game.Snapshot().State); err != nil {
			t.Fatal(err)
		}
	}
	key := StorySensorKey{roiPlagueTrenches, 2, 37}
	demand := primary.selectedCore.MissionAuthority[key].(ActorSensorState)
	if !demand.Enabled || demand.Generation == nil || *demand.Generation == 0 {
		t.Fatal("source-owned Perfected Walker was not allocated", demand)
	}
	_, character, err := trial.main.accountProjectionState(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	sense := func(sequence, generation uint32, vitality uint64) {
		t.Helper()
		input(NewSelectedAccountRequest(primary.serviceToken, SAKind06,
			aKellRisingActorSense(t, key, generation, sequence, vitality, false), 0))
	}
	terminal := roiCampaignWalkerTerminal(t, primary)
	unawarded := func() {
		t.Helper()
		_, found, err := primary.server.Store.ActivityAwardReceipt(t.Context(), activity.id, "mission-complete", character.ID)
		if err != nil || found || trial.main.resourceActivity.Activity.Activated || activity.game.Snapshot().State["completed"] == true {
			t.Fatal("unqualified Walker state released completion/successor", found, err)
		}
	}
	// Retired zero is the unbound getter default. Nonretired zero, in
	// contrast, is a native bound-damage observation and can be a one-shot.
	input(NewSelectedAccountRequest(primary.serviceToken, SAKind06,
		aKellRisingActorSense(t, key, *demand.Generation, 1, 0, true), 0))
	input(terminal)
	unawarded()
	sense(2, *demand.Generation+1, 14)
	unawarded()
	sense(3, *demand.Generation, 14)
	input(roiCampaignWalkerTerminalWithSerial(t, primary, terminal, 1))
	unawarded()
	sense(4, *demand.Generation, 0)
	receipt, found, err := primary.server.Store.ActivityAwardReceipt(t.Context(), activity.id, "mission-complete", character.ID)
	if err != nil || !found || receipt.ActivityHash != chapter.Selection.ActivityHash || !trial.main.resourceActivity.Activity.Activated ||
		activity.game.Snapshot().State["completed"] != true || len(activity.game.Snapshot().Pending) != 0 {
		t.Fatal("earned native Walker terminal did not publish client successor edge", receipt, found, err)
	}
	input(terminal)
	sense(4, *demand.Generation, 0)
	after, found, err := primary.server.Store.ActivityAwardReceipt(t.Context(), activity.id, "mission-complete", character.ID)
	if err != nil || !found || !reflect.DeepEqual(receipt, after) || !trial.main.resourceActivity.Activity.Activated {
		t.Fatal("duplicate Walker terminal changed completion", after, err)
	}
}

func roiCampaignWalkerTerminal(t *testing.T, primary *Session) SelectedAccountRequest {
	t.Helper()
	request := roiStrikeKovikTerminal(t, primary)
	incident, err := DecodeStoryIncident(request.Body)
	if err != nil {
		t.Fatal(err)
	}
	r := newBubbleReader(incident.Payload)
	readCombatContext(r)
	readCombatActor(r)
	r.u(3)
	if !r.bit() {
		t.Fatal("independent victim combatant identity absent")
	}
	combatant := r.BitOffset()
	r.u(32)
	r.u(13)
	if r.bit() {
		r.u(32)
	}
	if !r.bit() {
		t.Fatal("independent victim member identity absent")
	}
	member := r.BitOffset()
	writeMSBUintBits(incident.Payload, combatant, 32, 0x95e05fbd)
	writeMSBUintBits(incident.Payload, member, 32, 0xbf231591)
	request.Body, err = incident.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	return roiCampaignWalkerTerminalWithSerial(t, primary, request, 0)
}

func roiCampaignWalkerTerminalWithSerial(t *testing.T, primary *Session, request SelectedAccountRequest, delta uint64) SelectedAccountRequest {
	t.Helper()
	// Convert a native fixture back only when incrementing its serial; the
	// initial retargeted canonical body still uses the shared opcode table.
	if delta != 0 {
		var err error
		request.Body, err = fromOrbisIncident.translate(request.Body)
		if err != nil {
			t.Fatal(err)
		}
	}
	incident, err := DecodeStoryIncident(request.Body)
	if err != nil {
		t.Fatal(err)
	}
	writeMSBUintBits(incident.Payload, 0, 32, readMSBUintBits(incident.Payload, 0, 32)+delta)
	canonical, err := incident.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	request.Body, err = toOrbisIncident.translate(canonical)
	if err != nil {
		t.Fatal(err)
	}
	request.ServiceToken = primary.serviceToken
	return request
}
