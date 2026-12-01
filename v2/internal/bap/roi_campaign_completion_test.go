package bap

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/game"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

// Earlier objectives are explicit reducer scaffolding. The last required
// source-owned squad uses the ordinary encoded F1 input, production adapter,
// delivery/drain and persistent completion. This is an offline serving test.
func TestROICampaignWallsTerminalCommitsOwnedQuestOnce(t *testing.T) {
	chapter := roiWallsChapter()
	prefix, err := game.OpenDefinition(t.Context(), t.Name()+"/prefix", "fixture", chapter.gameDefinition(), nil)
	if err != nil {
		t.Fatal(err)
	}
	prepareROICampaignWallsFinal(t, prefix, chapter)
	trial := newRetailPresentationTrial(t, retailPresentationOptions{
		Kind: chapter.Kind, Selection: chapter.Selection, Scenes: map[int]int32{1: 112}, MainWriter: true,
		OwnerCharacterKey: 0x2000000011f35ec8, CutoffState: prefix.Snapshot().State,
		CutoffEvidence: []string{"explicit offline reducer prerequisites in prepareROICampaignWallsFinal; installed CUSA00219 mission_beagle source receipt"},
	})
	activity, primary := trial.activity, trial.sessions[1]
	activity.startedAt = trial.origin
	defer activity.cancelMissionDeadline()
	playerFeedback := roiCampaignNativePlayerFeedback(t, primary, 14, 1, true)
	if err := primary.handleSelectedAccount(t.Context(), Plaintext{Payload: playerFeedback.Marshal()}); err != nil {
		t.Fatal("native current player", err)
	}
	state := activity.game.Snapshot().State
	for _, command := range []game.Command{{Type: "objective.activate", Objective: "eliminate-fallen"}, {Type: "encounter.activate", Objective: "current"}} {
		if err := activity.activityAdapter().Project(t.Context(), activity, command, state); err != nil {
			t.Fatal("installed final encounter projection", err)
		}
	}
	account, character, err := trial.main.accountProjectionState(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	level, known := investment.ProgressionByHash(investment.ProgressionCharacterLevel)
	if !known || len(level.Steps) < 40 {
		t.Fatal("level40 fixture definition unavailable")
	}
	var priorXP int64
	for _, amount := range level.Steps[:40] {
		priorXP += amount
	}
	if _, err := primary.server.Store.DB().ExecContext(t.Context(), `INSERT INTO reward_progressions(character_id,slot,value0,value1,value2) VALUES(?,?,?,0,0) ON CONFLICT(character_id,slot) DO UPDATE SET value0=excluded.value0`, character.ID, level.Slot, priorXP); err != nil {
		t.Fatal("explicit prior level40 fixture", err)
	}
	// Explicit prior quest fixture: complete the owned King step, causing the
	// ordinary ordered transition to create Walls. No platform offers change.
	king, found := investment.APIItemByHash(3731538857)
	if !found {
		t.Fatal("installed King quest step missing")
	}
	const kingKey = "60000019f99991a1"
	grantKnownBAPQuest(t, primary.server.Store, account, character, king.RawKind, kingKey)
	kingQuest, found := investment.QuestByRawKind(king.RawKind)
	if !found {
		t.Fatal("canonical King quest missing")
	}
	var objectives []db.QuestObjectiveChange
	for _, objective := range kingQuest.Objectives {
		objectives = append(objectives, db.QuestObjectiveChange{Hash: objective.Hash, Value: objective.Target})
	}
	if _, _, err := primary.server.Store.ApplyQuestProgress(t.Context(), db.QuestProgressMutation{
		CharacterID: character.ID, RuntimeKeyHex: kingKey, EventID: "explicit-prior-King-quest-fixture", Mode: "set", Objectives: objectives,
	}); err != nil {
		t.Fatal("prior quest fixture", err)
	}
	if _, _, err := primary.server.Store.ClaimQuestReward(t.Context(), account.ID, character.ID, kingKey, king.RawKind, 0, false); err != nil {
		t.Fatal("explicit prior King claim fixture", err)
	}
	roiCampaignPublishNativeWorld(t, trial)
	last := chapter.Stages[len(chapter.Stages)-1].Witnesses[7]
	scene, err := destinationPackageScene(chapter.Catalog, 112)
	if err != nil {
		t.Fatal(err)
	}
	sensor, err := scene.sensorNamed(fmt.Sprintf("%08x", last.Registry), last.Name, 1)
	if err != nil {
		t.Fatal(err)
	}
	key := StorySensorKey{last.Registry, 1, sensor.Index}
	demand, ok := primary.selectedCore.MissionAuthority[key].(SquadSensorState)
	if !ok || demand.Generation == nil || demand.DesiredMemberCounts == nil || len(*demand.DesiredMemberCounts) == 0 {
		t.Fatal("final source squad has no allocated current quota", demand)
	}
	input := func(generation, sequence uint32, complete bool) {
		t.Helper()
		body := roiCampaignSquadSense(t, key, generation, sequence, *demand.DesiredMemberCounts, complete)
		request := NewSelectedAccountRequest(primary.serviceToken, SAKind06, body, 0)
		if err := primary.handleSelectedAccount(t.Context(), Plaintext{Payload: request.Marshal()}); err != nil {
			t.Fatal("ordinary final squad input", err)
		}
	}
	unawarded := func() {
		t.Helper()
		_, exists, err := primary.server.Store.ActivityAwardReceipt(t.Context(), activity.id, "mission-complete", character.ID)
		if err != nil || exists || activity.game.Snapshot().State["completed"] == true {
			t.Fatal("stale or unexhausted quota granted completion", exists, err)
		}
	}
	input(*demand.Generation+1, 1, true)
	unawarded()
	input(*demand.Generation, 2, false)
	unawarded()
	input(*demand.Generation, 3, true)
	receipt, exists, err := primary.server.Store.ActivityAwardReceipt(t.Context(), activity.id, "mission-complete", character.ID)
	if err != nil || !exists || receipt.ActivityHash != chapter.Selection.ActivityHash || receipt.CompletionCommandID == "" ||
		activity.game.Snapshot().State["completed"] != true || !activity.resultsScheduled || len(activity.game.Snapshot().Pending) != 0 || !trial.main.resourceActivity.Activity.Activated {
		t.Fatal("native completion receipt/results delivery absent", receipt, exists, err)
	}
	claims, err := primary.server.Store.ListQuestRewardClaims(t.Context(), character.ID)
	if err != nil {
		t.Fatal(err)
	}
	wallsClaims := 0
	for _, claim := range claims {
		if claim.StepHash == 581887669 {
			wallsClaims++
		}
	}
	if wallsClaims != 1 {
		t.Fatal("actual activity terminal did not claim owned Walls step once", claims)
	}
	for range 2 {
		input(*demand.Generation, 3, true)
	}
	after, exists, err := primary.server.Store.ActivityAwardReceipt(t.Context(), activity.id, "mission-complete", character.ID)
	if err != nil || !exists || !reflect.DeepEqual(receipt, after) || len(activity.game.Snapshot().Pending) != 0 {
		t.Fatal("duplicate terminal changed completion receipt", after, err)
	}
	afterClaims, err := primary.server.Store.ListQuestRewardClaims(t.Context(), character.ID)
	if err != nil || !reflect.DeepEqual(claims, afterClaims) {
		t.Fatal("duplicate terminal changed owned quest receipts", afterClaims, err)
	}
	activity.cancelMissionResultsTimer()
	if err := activity.game.Dispatch(t.Context(), game.Event{ID: "offline-countdown-boundary", Type: "mission.countdown.elapsed"}); err != nil {
		t.Fatal(err)
	}
	if err := activity.drain(t.Context()); err != nil {
		t.Fatal("native campaign Results delivery", err)
	}
	if activity.game.Snapshot().State["phase"] != "postgame" || len(activity.game.Snapshot().Pending) != 0 {
		t.Fatal("native campaign Results failed to settle")
	}
	if err := trial.main.deliverMissionRewardsOnReturn(t.Context()); err != nil {
		t.Fatal("ordinary campaign return", err)
	}
	for _, claim := range claims {
		if claim.StepHash == 581887669 {
			next, err := primary.server.Store.ItemByRuntimeKey(t.Context(), claim.SuccessorKey)
			if err != nil || next.PublicHash != 2555403513 || next.Bucket != "quest" {
				t.Fatal("actual Walls completion did not retain Saladin hand-in step", next, err)
			}
		}
	}
}

func roiCampaignPublishNativeWorld(t *testing.T, trial *retailPresentationTrial) {
	t.Helper()
	primary := trial.sessions[1]
	account, character, err := trial.main.accountProjectionState(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	trial.main.resourceActivity.prepare(primary.resourceJoinGeneration, primary.selectedCore.Join.ServiceToken)
	world, err := worldCharacterForBuild(t.Context(), primary.server.Store, character.ID, primary.activityBuild())
	if err != nil {
		t.Fatal(err)
	}
	parent, err := parseHexUint64(account.ParentKeyHex)
	if err != nil {
		t.Fatal(err)
	}
	payload, err := (ResourceList{Parents: []ResourceParent{{Type: ResourceParentWorld, Key: parent, Children: []ResourceChild{world}}}}).MarshalPayload()
	if err != nil {
		t.Fatal(err)
	}
	if err := trial.main.enqueueBatchAndWait(t.Context(), []outboundMessage{outboundEncryptedMessage(MsgResourceList, trial.main.nextAppSeq(t.Context()), payload)}); err != nil {
		t.Fatal("native main world publication", err)
	}
}

func roiCampaignSquadSense(t *testing.T, key StorySensorKey, generation, sequence uint32, quota []int16, complete bool) []byte {
	t.Helper()
	schemas, err := loadSensedSchemas()
	if err != nil {
		t.Fatal(err)
	}
	consumed := map[int]bapwire.SchemaFields{}
	for index, count := range quota {
		value := int32(0)
		if complete {
			value = int32(count)
		}
		consumed[index] = bapwire.SchemaFields{0: {Scalar: uint64(uint32(value) ^ 0x80000000)}}
	}
	fields := bapwire.SchemaFields{0: {Scalar: uint64(generation)}, 3: {Scalar: 1}, 6: {}, 7: {}, 8: {}, 9: {},
		10: {Fields: bapwire.SchemaFields{0: {Scalar: 1}, 1: {Array: &bapwire.SchemaArray{Count: len(quota), Entries: consumed}}}}}
	var writer SchemaBitWriter
	writer.WriteUint(0, 10)
	writer.WriteBit(true)
	writer.WriteUint(uint64(key.Key), 32)
	writer.WriteUint(2, 7)
	writer.WriteUint(uint64(key.Index+32768), 16)
	writer.WriteBit(true)
	if err := (bapwire.SchemaRecord{Schema: bapwire.SchemaID(schemas[1]), Fields: fields}).WriteTo(&writer); err != nil {
		t.Fatal(err)
	}
	writer.WriteUint(uint64(sequence), 32)
	writer.WriteBit(false)
	return writer.Bytes()
}

func prepareROICampaignWallsFinal(t *testing.T, runtime *game.Instance, chapter roiCampaignChapter) {
	t.Helper()
	serial := 0
	send := func(kind string, data map[string]any) {
		t.Helper()
		serial++
		if data == nil {
			data = map[string]any{}
		}
		state := runtime.Snapshot().State
		data["scene"], data["epoch"], data["observationEpoch"] = state["scene"], state["sceneEpoch"], state["observationEpoch"]
		data["sequence"] = serial
		if err := runtime.Dispatch(t.Context(), game.Event{ID: fmt.Sprintf("explicit-prior-objective/%d", serial), Type: kind, Data: data}); err != nil {
			t.Fatal(err)
		}
	}
	send("activity.created", nil)
	send("activity.ready", nil)
	for index, stage := range chapter.Stages {
		if runtime.Snapshot().State["scene"] != roiCampaignSceneID(stage.Map*8) {
			send("strike.scene.ready", map[string]any{"id": roiCampaignSceneID(stage.Map * 8)})
		}
		witnesses := stage.Witnesses
		if index == len(chapter.Stages)-1 {
			witnesses = witnesses[:len(witnesses)-1]
		}
		for _, witness := range witnesses {
			data := map[string]any{"name": witness.ID}
			switch witness.Type {
			case "trigger":
				send("strike.trigger", data)
			case "squad":
				data["generation"], data["authorityGeneration"], data["quota"], data["consumedByTemplate"] = 7, 7, []int{1}, []int{1}
				send("strike.squad", data)
			case "ghost-link":
				revision := runtime.Snapshot().State["interactionRevision"]
				data["authorityRevision"], data["restartRevision"], data["scanning"], data["normalizedProgress"] = revision, revision, false, 1
				send("strike.ghost-link", data)
			default:
				t.Fatal("unmodelled explicit prerequisite", witness.Type)
			}
		}
	}
	if state := runtime.Snapshot().State; state["phase"] != "eliminate-fallen" || state["completed"] == true {
		t.Fatal("earlier objective scaffolding failed", state)
	}
}

func roiCampaignNativePlayerFeedback(t *testing.T, primary *Session, ordinal int32, sequence uint32, started bool) SelectedAccountRequest {
	t.Helper()
	key := primary.selectedCore.primaryPlayerSensorKey()
	player := initialPlayerSensorState(0)
	player.Core = PlayerCore{ContentOrdinal: ordinal, DefinitionHash: EmptyDefinitionHash, Unknown08: true, Unknown09: started}
	player.OrbisUnknown28 = -1
	var writer SchemaBitWriter
	writer.WriteUint(0, 10)
	writer.WriteBit(true)
	writer.WriteUint(uint64(key.Key), 32)
	writer.WriteUint(uint64(key.Variant+1), 7)
	writer.WriteUint(uint64(key.Index+32768), 16)
	writer.WriteBit(true)
	if err := player.writeForBuild(&writer, bapwire.ClientBuildOrbis56578); err != nil {
		t.Fatal(err)
	}
	writer.WriteUint(uint64(sequence), 32)
	writer.WriteBit(false)
	return NewSelectedAccountRequest(primary.serviceToken, SAKind06, writer.Bytes(), 0)
}
