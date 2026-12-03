package bap

import (
	"errors"
	"io"
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/game"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func TestROIRaidNormalCompletionRetriesAndPresentsResultsAfterPayout(t *testing.T) {
	// This admits only the same test candidate used by the isolated PS4
	// trial. Prior encounter/stun state is explicit offline scaffolding.
	previous, existed := activityDefinitions[roiRaidNormalSelection]
	activityDefinitions[roiRaidNormalSelection] = roiRaidCandidateDefinition()
	t.Cleanup(func() {
		if existed {
			activityDefinitions[roiRaidNormalSelection] = previous
		} else {
			delete(activityDefinitions, roiRaidNormalSelection)
		}
	})
	kill := firewallAVNativeTerminal(t, roiRaidOrdinaryKillFixture(t), 0xfd294e14, 0x5cfe4c22, 77)
	kill = risingTideEncodeTerminalContext(t, kill.Body, 9, 77)
	incident, err := DecodeStoryIncident(kill.Body)
	if err != nil {
		t.Fatal(err)
	}
	report, err := DecodeCombatIncident(incident)
	if err != nil {
		t.Fatal(err)
	}
	kill.Body, err = toOrbisIncident.translate(kill.Body)
	if err != nil {
		t.Fatal(err)
	}
	trial := newRetailPresentationTrial(t, retailPresentationOptions{
		Kind: "wrath-of-the-machine", Selection: roiRaidNormalSelection, Scenes: map[int]int32{1: 9 << 3},
		OwnerCharacterKey: report.Context.Header.Subject.Key, MainWriter: true,
		CutoffState: map[string]any{"started": true, "phase": "guard-boss", "scene": "guard-boss", "sceneEpoch": 1,
			"aksis": map[string]any{"stage": "damage", "stun": 3, "cycle": 0, "usedPillars": []int{}}},
		CutoffEvidence: []string{"explicit prior stage scaffold; terminal must have ordinary C12 and later committed same-generation F2"},
	})
	activity, primary := trial.activity, trial.sessions[1]
	activity.startedAt = trial.origin
	defer activity.cancelMissionResultsTimer()
	send := func(request SelectedAccountRequest) error {
		request.ServiceToken = primary.serviceToken
		if request.Kind == SAKind06 {
			writeMSBUintBits(request.Body, 0, 10, uint64(primary.restorationWire().sensorEpoch)<<1)
		}
		return primary.handleSelectedAccount(t.Context(), Plaintext{Payload: request.Marshal()})
	}
	if err := send(roiCampaignNativePlayerFeedback(t, primary, 9, 1, true)); err != nil {
		t.Fatal(err)
	}
	roiCampaignPublishNativeWorld(t, trial)
	bossPlan, err := roiRaidAksisBoss(true, true)
	if err != nil {
		t.Fatal(err)
	}
	if err := activity.projectStoryCommands(t.Context(), "test-prior-boss", bossPlan); err != nil {
		t.Fatal(err)
	}
	key := StorySensorKey{roiRaidAksisRegistry, 2, 93}
	boss, present := primary.selectedCore.MissionAuthority[key].(ActorSensorState)
	if !present || boss.Generation == nil {
		t.Fatal("authored boss lifetime missing", boss)
	}
	vitality := func(sequence uint32, body, retired uint64) error {
		record := StorySenseRecord{Sensor: key, Sequence: sequence,
			NativeFields: map[int]uint64{0: uint64(*boss.Generation), 6: 0, 8: body, 9: 0, 10: retired, 11: 0}}
		message := aKellRisingNativeActorBatch(t, record)
		return send(NewSelectedAccountRequest(primary.serviceToken, SAKind06, message, 0))
	}
	if err := vitality(10, 1, 0); err != nil {
		t.Fatal("authentic low positive health fixture", err)
	}
	if state := activity.game.Snapshot().State; state["aksis"].(map[string]any)["stage"] != "final-stand" {
		t.Fatalf("native damage stage=%v, actors=%v", state["aksis"], state["actors"])
	}
	if err := send(kill); err != nil {
		t.Fatal("ordinary terminal incident", err)
	}
	if state := activity.game.Snapshot().State; state["actors"].(map[string]any)["id:3b251237:2:93"].(map[string]any)["terminalWitness"] == nil {
		t.Fatalf("native C12 did not bind: actors=%v", state["actors"])
	}
	_, character, err := trial.main.accountProjectionState(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	store := trial.main.server.Store
	checkAward := func() db.ActivityAward {
		t.Helper()
		award, known, err := store.ActivityAwardReceipt(t.Context(), activity.id, "mission-complete", character.ID)
		if err != nil || !known || award.ActivityHash != roiRaidNormalSelection.ActivityHash || award.CompletionCommandID == "" ||
			!reflect.DeepEqual(award.Stacks, []db.StackAward{{ItemHash: investment.ROIRaidFragmentHash, Quantity: 3}}) {
			t.Fatalf("completion receipt missing: %+v %v", award, err)
		}
		return award
	}

	// The last physical observation commits the clear before the failed main
	// stream write. The next drain opens the persisted reducer and receipt.
	trial.connections[0].fail.Store(true)
	if err := vitality(11, 0, 1); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal("expected completed main publication to fail", err)
	}
	earned := checkAward()
	if activity.resultsScheduled || activity.game.Snapshot().State["phase"] == "postgame" {
		t.Fatal("failed completion publication exposed Results")
	}
	trial.connections[0].fail.Store(false)
	activity.game, err = game.OpenDefinition(t.Context(), activity.id, activity.owner, game.ROIRaidDefinition(), store)
	if err != nil {
		t.Fatal(err)
	}
	if err := activity.drain(t.Context()); err != nil {
		t.Fatal("restart completion retry", err)
	}
	lifetime := func(phase ActivityLifetimePhase) {
		t.Helper()
		core := primary.selectedCore
		life, ok := activity.publishedStrikeCaptureAuthority(primary, core, core.lifetimeSensorKey()).(ActivityLifetimeState)
		if !ok || life.Phase != phase || life.PhaseIndex != 9 || life.PhaseHash != 0xecd98d98 || life.MapBubble != 9 {
			t.Fatalf("boss phase native lifetime %v, want %v", life, phase)
		}
	}
	lifetime(ActivityLifetimeCountdown)
	activity.cancelMissionResultsTimer()
	for range 2 {
		if err := activity.game.Dispatch(t.Context(), game.Event{ID: "results-countdown", Type: "mission.countdown.elapsed"}); err != nil {
			t.Fatal(err)
		}
	}
	trial.connections[1].fail.Store(true)
	if err := activity.drain(t.Context()); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal("expected failed Results whole write", err)
	}
	lifetime(ActivityLifetimeCountdown)
	trial.connections[1].fail.Store(false)
	if err := activity.drain(t.Context()); err != nil {
		t.Fatal("retry Results whole write", err)
	}
	lifetime(ActivityLifetimeResults)
	for i := uint32(0); i < 2; i++ {
		if err := trial.main.handleGenerated(t.Context(), Plaintext{ID: MsgGeneratedRequest, Context: 501 + i, Payload: []byte{0, 0x68, 0}}); err != nil {
			t.Fatal("normal return delivery", err)
		}
	}
	if award := checkAward(); !reflect.DeepEqual(award, earned) || len(activity.game.Snapshot().Pending) != 0 {
		t.Fatal("Results/return modified the earned payout")
	}
	if history := templeHistoryFromRows(t, store, character); history[1363] != investment.HistoryTrue {
		t.Fatal("56478 Normal Wrath history not published at installed slot", history[1363])
	}
	items, err := store.ItemsForCharacter(t.Context(), character.ID)
	if err != nil {
		t.Fatal(err)
	}
	quantity := 0
	var fragmentKey uint64
	for _, item := range items {
		if item.PublicHash == int64(investment.ROIRaidFragmentHash) {
			quantity += item.StackCount
			fragmentKey, err = parseHexUint64(item.RuntimeKeyHex)
			if err != nil {
				t.Fatal(err)
			}
		}
	}
	if quantity != 3 || fragmentKey == 0 {
		t.Fatalf("completion/Results/return granted %d fragments, want 3", quantity)
	}
	profileKey, err := parseHexUint64(character.RuntimeKeyHex)
	if err != nil {
		t.Fatal(err)
	}
	rows, err := orbisCharacterRows(t.Context(), store, profileKey)
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range rows {
		if row.Token == orbisItemChecksum && row.Key == fragmentKey {
			if index := orbisInvestmentSpans(t, row.Body, 0x80801732)[3].Value; index != 0x8000+6185 {
				t.Fatal("fragment row does not use installed compact index", index)
			}
			return
		}
	}
	t.Fatal("reward absent from the native owned inventory")
}
