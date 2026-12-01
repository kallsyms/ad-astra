package bap

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/v2/internal/game"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

// Earlier encounters are explicit reducer scaffolding. The final report uses
// the independent ordinary-actor C12 layout, retargeted only to the installed
// Kovik identity and this disposable account. This is an offline serving test,
// not an Orbis gameplay capture or a physical traversal acceptance claim.
func TestROIStrikeKovikTerminalCommitsOrdinaryRewardsOnce(t *testing.T) {
	prefix, err := game.OpenDefinition(t.Context(), t.Name()+"/prefix", "fixture", game.WretchedEyeDefinition(), nil)
	if err != nil {
		t.Fatal(err)
	}
	prepareROIStrikePrefix(t, prefix, "kovik")
	trial := newRetailPresentationTrial(t, retailPresentationOptions{
		Kind: "wretched-eye", Selection: roiWretchedEyeSelection, Scenes: map[int]int32{1: 128}, MainWriter: true,
		OwnerCharacterKey: 0x2000000011f35ec8,
		CutoffState:       prefix.Snapshot().State,
		CutoffEvidence:    []string{"offline reducer prerequisite sequence in prepareROIStrikeBoss; installed source roi-strike-source.json.gz"},
	})
	activity, primary := trial.activity, trial.sessions[1]
	activity.startedAt = trial.origin // Disclosed offline launch time for the terminal fixture.
	defer activity.cancelMissionDeadline()
	if err := primary.handleGeneratedStory(t.Context(), roiStrikeNativePlayerFeedback(t, primary, 1)); err != nil {
		t.Fatal("native admitted player feedback", err)
	}
	state := activity.game.Snapshot().State
	for _, command := range []game.Command{{Type: "objective.activate", Objective: "kovik"}, {Type: "encounter.activate", Objective: "boss"}} {
		if err := activity.activityAdapter().Project(t.Context(), activity, command, state); err != nil {
			t.Fatal("actual installed boss projection", err)
		}
	}
	key := StorySensorKey{roiStrikeSilos, 2, 72}
	authority := primary.selectedCore.MissionAuthority[key].(ActorSensorState)
	if !authority.Enabled || authority.Generation == nil || *authority.Generation == 0 {
		t.Fatal("installed Kovik allocation absent", authority)
	}
	terminal := roiStrikeKovikTerminal(t, primary)
	input := func(request SelectedAccountRequest) {
		t.Helper()
		if err := primary.handleGeneratedStory(t.Context(), request); err != nil {
			t.Fatal("serving input", request.Kind, err)
		}
	}
	sense := func(sequence, generation uint32, vitality uint64) SelectedAccountRequest {
		return NewSelectedAccountRequest(primary.serviceToken, SAKind06,
			aKellRisingActorSense(t, key, generation, sequence, vitality, false), 0)
	}
	account, character, err := trial.main.accountProjectionState(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	trial.main.resourceActivity.prepare(primary.resourceJoinGeneration, primary.selectedCore.Join.ServiceToken)
	world, err := worldCharacterForBuild(t.Context(), primary.server.Store, character.ID, primary.activityBuild())
	if err != nil {
		t.Fatal("native login world baseline", err)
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
		t.Fatal("successful native baseline publication", err)
	}
	assertUnawarded := func() {
		t.Helper()
		_, found, err := primary.server.Store.ActivityAwardReceipt(t.Context(), activity.id, "mission-complete", character.ID)
		if err != nil || found || activity.game.Snapshot().State["completed"] == true {
			t.Fatal("uncorroborated report awarded completion", found, err)
		}
	}
	// Neither an initial zero nor a terminal without a current live witness
	// establishes death. A stale allocation cannot supply the live witness.
	input(NewSelectedAccountRequest(primary.serviceToken, SAKind06,
		aKellRisingActorSense(t, key, *authority.Generation, 1, 0, true), 0))
	input(terminal)
	assertUnawarded()
	input(sense(2, *authority.Generation+1, 14))
	assertUnawarded()
	input(sense(3, *authority.Generation, 14))
	input(terminal)
	assertUnawarded()
	fresh, err := DecodeStoryIncident(terminal.Body)
	if err != nil {
		t.Fatal(err)
	}
	writeMSBUintBits(fresh.Payload, 0, 32, readMSBUintBits(fresh.Payload, 0, 32)+1)
	terminal.Body, err = fresh.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	input(terminal)
	assertUnawarded()
	input(sense(4, *authority.Generation, 0))
	state = activity.game.Snapshot().State
	if state["completed"] != true || state["phase"] != "mission_complete" {
		t.Fatal("Kovik life/terminal did not complete strike", state["actors"])
	}
	receipt, found, err := primary.server.Store.ActivityAwardReceipt(t.Context(), activity.id, "mission-complete", character.ID)
	if err != nil || !found || receipt.AccountID != account.ID || receipt.ActivityHash != roiWretchedEyeSelection.ActivityHash ||
		receipt.CompletionCommandID == "" || len(receipt.Items) != 2 || !receipt.DeferItemsUntilReturn ||
		len(receipt.CompletedHistory) != 0 || !activity.resultsScheduled || len(activity.game.Snapshot().Pending) != 0 {
		t.Fatal("ordinary native completion receipt/results missing", receipt, found, err)
	}
	chest := primary.selectedCore.MissionAuthority[StorySensorKey{roiStrikeChest, 4, 0}].(ObjectInitialState)
	if !chest.Enabled || chest.Generation == 0 {
		t.Fatal("committed completion did not allocate native Hoard", chest)
	}
	for range 2 {
		input(terminal)
		input(sense(4, *authority.Generation, 0))
	}
	latest, found, err := primary.server.Store.ActivityAwardReceipt(t.Context(), activity.id, "mission-complete", character.ID)
	if err != nil || !found || !reflect.DeepEqual(receipt, latest) || len(activity.game.Snapshot().Pending) != 0 {
		t.Fatal("duplicate terminal changed rewards or left undelivered commands", latest, err)
	}
	testROIStrikeHoardAfterCompletion(t, trial)
	if err := trial.main.deliverMissionRewardsOnReturn(t.Context()); err != nil {
		t.Fatal(err)
	}
	pending, err := primary.server.Store.PendingActivityAwards(t.Context(), character.ID)
	if err != nil || len(pending) != 1 {
		t.Fatal("countdown exposed deferred items early", pending, err)
	}
	activity.cancelMissionResultsTimer()
	if err := activity.game.Dispatch(t.Context(), game.Event{ID: "offline-countdown-boundary", Type: "mission.countdown.elapsed"}); err != nil {
		t.Fatal(err)
	}
	if err := activity.drain(t.Context()); err != nil {
		t.Fatal("native Results projection", err)
	}
	if activity.game.Snapshot().State["phase"] != "postgame" || len(activity.game.Snapshot().Pending) != 0 {
		t.Fatal("Results did not settle")
	}
	trial.connections[0].fail.Store(true)
	if err := trial.main.deliverMissionRewardsOnReturn(t.Context()); err == nil {
		t.Fatal("partial return inventory write unexpectedly succeeded")
	}
	refs, err := primary.server.Store.ListSelectedItemReferences(t.Context(), character.ID)
	if err != nil {
		t.Fatal(err)
	}
	pending, err = primary.server.Store.PendingActivityAwards(t.Context(), character.ID)
	if err != nil || len(pending) != 0 || !trial.main.missionRewardDelivery[character.ID] {
		t.Fatal("committed return transfer lost its pending publication", pending, err)
	}
	// The transfer already committed, so PendingActivityAwards is empty. A
	// second failed write proves the same-session recovery really resends it.
	if err := trial.main.deliverMissionRewardsOnReturn(t.Context()); err == nil {
		t.Fatal("return retry skipped the failed native inventory publication")
	}
	trial.connections[0].fail.Store(false)
	if err := trial.main.deliverMissionRewardsOnReturn(t.Context()); err != nil || trial.main.missionRewardDelivery[character.ID] {
		t.Fatal("native reward transfer publication did not recover", err)
	}
	if err := trial.main.deliverMissionRewardsOnReturn(t.Context()); err != nil {
		t.Fatal("duplicate return", err)
	}
	afterRefs, err := primary.server.Store.ListSelectedItemReferences(t.Context(), character.ID)
	if err != nil || !reflect.DeepEqual(refs, afterRefs) {
		t.Fatal("duplicate return moved inventory references", err)
	}
	pending, err = primary.server.Store.PendingActivityAwards(t.Context(), character.ID)
	if err != nil || len(pending) != 0 {
		t.Fatal("returned rewards remain deferred", pending, err)
	}
	for _, item := range receipt.Items {
		owned, err := primary.server.Store.ItemByRuntimeKey(t.Context(), item.RuntimeKeyHex)
		if err != nil || owned.Container != "backpack" {
			t.Fatal("completed reward missing from backpack", owned, err)
		}
		ref, err := primary.server.Store.SelectedItemReference(t.Context(), character.ID, item.RuntimeKeyHex)
		layout, known := investment.InventoryLayout(investment.BucketHash(item.Bucket))
		if err != nil || !known || ref.Slot < layout.Start || ref.Slot >= layout.Start+layout.Capacity || ref.Slot >= 163 {
			t.Fatal("completed reward has no ordinary inventory reference", ref, err)
		}
	}
}

func roiStrikeNativePlayerFeedback(t *testing.T, primary *Session, sequence uint32) SelectedAccountRequest {
	t.Helper()
	key := primary.selectedCore.primaryPlayerSensorKey()
	player := initialPlayerSensorState(0)
	player.Core = PlayerCore{ContentOrdinal: 16, DefinitionHash: EmptyDefinitionHash, Unknown08: true, Unknown09: true}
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
	body, err := orbisSenseForMission(writer.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	return NewSelectedAccountRequest(primary.serviceToken, SAKind06, body, 0)
}

func roiStrikeKovikTerminal(t *testing.T, primary *Session) SelectedAccountRequest {
	t.Helper()
	request := actorLifecycleRequest(t, loadActorLifecycleFixture(t).Cases[3].Terminal)
	incident, err := DecodeStoryIncident(request.Body)
	if err != nil {
		t.Fatal(err)
	}
	report, err := DecodeCombatIncident(incident)
	if err != nil || !authoredStrikeOrdinaryActorKillReport(incident, report) || report.Attacker.CharacterKey == nil ||
		report.Context.Header.Subject.Key != primary.selectedCore.Join.Identity.CharacterKey ||
		report.Victim.Identity.CombatantNameHash == nil || report.Victim.Unknown10 == nil {
		t.Fatal("independent ordinary terminal layout", err)
	}
	// Locate the victim's two declared optional identities; identical base AI
	// names can also occur in the attacker's snapshot or contributors.
	r := newBubbleReader(incident.Payload)
	readCombatContext(r)
	readCombatActor(r)
	r.u(3)
	if !r.bit() {
		t.Fatal("captured victim combatant is absent")
	}
	combatantOffset := r.BitOffset()
	r.u(32)
	r.u(13) // Three identity enums and the actor enum.
	if r.bit() {
		r.u(32) // Optional native+0c.
	}
	if !r.bit() {
		t.Fatal("captured victim member is absent")
	}
	memberOffset := r.BitOffset()
	if readMSBUintBits(incident.Payload, combatantOffset, 32) != uint64(*report.Victim.Identity.CombatantNameHash) ||
		readMSBUintBits(incident.Payload, memberOffset, 32) != uint64(*report.Victim.Unknown10) {
		t.Fatal("independent victim field positions changed")
	}
	writeMSBUintBits(incident.Payload, combatantOffset, 32, 0xc3cffdaf)
	writeMSBUintBits(incident.Payload, memberOffset, 32, 0xe24ce7ff)
	request.Body, err = incident.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	retargeted, err := DecodeStoryIncident(request.Body)
	if err != nil {
		t.Fatal(err)
	}
	confirmed, err := DecodeCombatIncident(retargeted)
	if err != nil || !authoredStrikeOrdinaryActorKillReport(retargeted, confirmed) ||
		!reflect.DeepEqual(incident.Events, retargeted.Events) || confirmed.Context.Header.Serial != report.Context.Header.Serial ||
		!reflect.DeepEqual(confirmed.CompatibleTails, report.CompatibleTails) ||
		*confirmed.Victim.Identity.CombatantNameHash != 0xc3cffdaf || *confirmed.Victim.Unknown10 != 0xe24ce7ff {
		t.Fatal("terminal retarget changed framing or class", err)
	}
	request.ServiceToken = primary.serviceToken
	return request
}

func prepareROIStrikePrefix(t *testing.T, runtime *game.Instance, stopPhase string) {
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
		if err := runtime.Dispatch(t.Context(), game.Event{ID: fmt.Sprintf("offline-prefix/%d", serial), Type: kind, Data: data}); err != nil {
			t.Fatal(err)
		}
	}
	clear := func(names ...string) {
		for _, name := range names {
			send("strike.squad", map[string]any{"name": name, "generation": 7, "authorityGeneration": 7,
				"quota": []int{1}, "consumedByTemplate": []int{1}})
		}
	}
	node := func(letter string) {
		for _, live := range []bool{true, false} {
			send("strike.object", map[string]any{"name": "node-" + letter, "generation": 7, "authorityGeneration": 7,
				"hasLiveEntity": live, "boundDead": !live})
		}
	}
	send("activity.created", nil)
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "bunker"})
	node("a")
	clear("sq_oath_outside", "sq_oath_outside_2", "sq_oath_outside_b_3")
	node("b")
	node("c")
	for _, vitality := range []int{14, 0} {
		send("strike.actor", map[string]any{"name": "midboss", "generation": 7, "authorityGeneration": 7, "bodyVitality": vitality, "retired": false})
	}
	send("strike.actor.killed", map[string]any{"name": "midboss", "authorityGeneration": 7, "killed": true, "requiresDeathWitness": true})
	send("strike.scene.ready", map[string]any{"id": "silos"})
	if stopPhase == "silo-nodes" {
		if runtime.Snapshot().State["phase"] != stopPhase {
			t.Fatal("offline silo prefix did not reach requested boundary")
		}
		return
	}
	for _, letter := range []string{"d", "e", "f"} {
		node(letter)
	}
	send("strike.monitor", map[string]any{"name": "boss-room", "count": 1})
	clear("sq_oath_room5", "sq_oath_room5_1", "sq_oath_room5_2")
	send("strike.object", map[string]any{"name": "ogre-scan", "generation": 7, "authorityGeneration": 7,
		"authorityInteractionRevision": 2, "authorityInteractionActive": false, "interactionRevision": 2, "interactionActive": true})
	if state := runtime.Snapshot().State; state["phase"] != "kovik" || state["completed"] == true {
		t.Fatal("explicit offline prerequisites failed", state)
	}
}
