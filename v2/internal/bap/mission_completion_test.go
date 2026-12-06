package bap

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/game"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
	"github.com/kallsyms/ad-astra/v2/internal/testfixture/dbfixture"
)

func TestMissionCompletionPublishesCommittedRewardIdentities(t *testing.T) {
	t.Parallel()
	for _, kind := range []string{"dark-within", "guardian-intro", "restoration", "warmind", "devils-lair"} {
		t.Run(kind, func(t *testing.T) { testMissionCompletion(t, kind, false) })
	}
}

func TestLastArrayCompletionAwardsXPOnce(t *testing.T) {
	t.Parallel()
	testMissionCompletion(t, "last-array", false)
}

func TestFistOfCrotaCompletionAwardsXPOnce(t *testing.T) {
	t.Parallel()
	testMissionCompletion(t, "fist-of-crota", false)
}

func TestSiegeOfTheWarmindCompletionAwardsXPOnce(t *testing.T) {
	t.Parallel()
	testMissionCompletion(t, "siege-warmind", false)
}

func TestSwordOfCrotaCompletionAwardsXPOnce(t *testing.T) {
	t.Parallel()
	testMissionCompletion(t, "sword-crota", false)
}

func TestScourgeOfWinterCompletionAwardsXPOnce(t *testing.T) {
	t.Parallel()
	testMissionCompletion(t, "scourge-of-winter", false)
}

func TestTheWakeningCompletionAwardsXPOnce(t *testing.T) {
	t.Parallel()
	testMissionCompletion(t, "the-wakening", false)
}

func TestExclusionZoneCompletionAwardsXPOnce(t *testing.T) {
	t.Parallel()
	testMissionCompletion(t, "exclusion-zone", false)
}

func TestBuriedCityCompletionAwardsHistoricalXPAndHistoryOnce(t *testing.T) {
	t.Parallel()
	policy, ok := completionPolicy("buried-city")
	if !ok || policy.history != 50 || policy.activity != 195 || policy.statusValue != 17 || len(policy.items) != 0 {
		t.Fatal("ordinary195 completion policy changed installed history or inferred items", policy)
	}
	reward, ok := investment.MissionRewardByActivity(marsBuriedCityActivity.ActivityHash)
	if !ok || reward.Kind != "buried-city" || reward.XP != 4000 {
		t.Fatal("existing historical Buried City XP policy", reward)
	}
	testMissionCompletion(t, "buried-city", false)
}

func TestEyeGateLordCompletionAwardsHistoricalXPAndHistoryOnce(t *testing.T) {
	t.Parallel()
	policy, ok := completionPolicy("eye-of-a-gate-lord")
	if !ok || policy.history != 69 || policy.activity != 190 || policy.statusValue != 12 || len(policy.items) != 0 {
		t.Fatal("ordinary190 completion policy changed installed history or inferred items", policy)
	}
	reward, ok := investment.MissionRewardByActivity(eyeGateLordSelection.ActivityHash)
	if !ok || reward.Kind != "eye-of-a-gate-lord" || reward.XP != 3000 {
		t.Fatal("existing historical Gate Lord XP policy", reward)
	}
	testMissionCompletion(t, "eye-of-a-gate-lord", false)
}

func TestChamberNightCompletionAwardsXPOnce(t *testing.T) {
	t.Parallel()
	testMissionCompletion(t, "chamber-night", false)
}

func TestTheArchiveCompletionAwardsXPOnce(t *testing.T) {
	t.Parallel()
	testMissionCompletion(t, "the-archive", false)
}

func TestTheDreadnaughtCompletionKeepsHistoryOnceWithoutInferredRewards(t *testing.T) {
	t.Parallel()
	testMissionCompletion(t, "the-dreadnaught", false)
}

func TestEnemyOfMyEnemyCompletionKeepsHistoryOnceWithoutInferredRewards(t *testing.T) {
	t.Parallel()
	testMissionCompletion(t, "enemy-of-my-enemy", false)
}

func TestPrometheanCodeCompletionKeepsHistoryOnceWithoutInferredRewards(t *testing.T) {
	t.Parallel()
	policy, ok := completionPolicy("promethean-code")
	if !ok || policy.history != 937 || policy.activity != 274 || policy.statusValue != 32 || len(policy.items) != 0 {
		t.Fatal("ordinary274 changed installed history or inferred items", policy)
	}
	if reward, found := investment.MissionRewardByActivity(prometheanCodeSelection.ActivityHash); found {
		t.Fatal("normal274 has no qualified numeric XP policy", reward)
	}
	testMissionCompletion(t, "promethean-code", false)
}

func TestLostToLightCompletionKeepsHistoryOnceWithoutInferredRewards(t *testing.T) {
	t.Parallel()
	policy, ok := completionPolicy("lost-to-light")
	if !ok || policy.history != 912 || policy.activity != 235 || policy.statusValue != 31 || len(policy.items) != 0 {
		t.Fatal("ordinary235 changed installed history or inferred items", policy)
	}
	if reward, found := investment.MissionRewardByActivity(lostToLightSelection.ActivityHash); found {
		t.Fatal("normal235 has no qualified numeric XP policy", reward)
	}
	testMissionCompletion(t, "lost-to-light", false)
}

func TestRisingTideAndAKellRisingCompletionAwardsHistoryAndHistoricalXPOnce(t *testing.T) {
	t.Parallel()
	for _, trial := range []struct {
		kind      string
		history   int
		node      uint16
		level     uint32
		selection DirectorSelection
	}{
		{"rising-tide", 53, 199, 17, marsRisingTideActivity},
		{"a-kell-rising", 147, 211, 16, aKellRisingSelection},
	} {
		t.Run(trial.kind, func(t *testing.T) {
			policy, ok := completionPolicy(trial.kind)
			if !ok || policy.history != trial.history || policy.activity != trial.node || policy.statusValue != trial.level || len(policy.items) != 0 {
				t.Fatal("ordinary mission changed installed history or inferred items", policy)
			}
			reward, ok := investment.MissionRewardByActivity(trial.selection.ActivityHash)
			if !ok || reward.Kind != trial.kind || reward.XP != 4000 || reward.Basis != "historical-guide-fallback" {
				t.Fatal("historical normal XP-only fallback", reward)
			}
			testMissionCompletion(t, trial.kind, false)
		})
	}
}

func TestGardensSpireCompletionAwardsHistoricalXPAndHistoryOnce(t *testing.T) {
	t.Parallel()
	policy, ok := completionPolicy("gardens-spire")
	if !ok || policy.history != 52 || policy.activity != 197 || policy.statusValue != 16 || len(policy.items) != 0 {
		t.Fatal("ordinary197 completion policy changed installed history or inferred items", policy)
	}
	reward, ok := investment.MissionRewardByActivity(marsGardensSpireActivity.ActivityHash)
	if !ok || reward.Kind != "gardens-spire" || reward.XP != 4000 {
		t.Fatal("existing historical Garden's Spire XP policy", reward)
	}
	testMissionCompletion(t, "gardens-spire", false)
}

func TestRegicideCompletionKeepsHistoryOnceWithoutInferredRewards(t *testing.T) {
	t.Parallel()
	policy, ok := completionPolicy("regicide")
	if !ok || policy.history != 935 || policy.activity != 270 || policy.statusValue != 34 || len(policy.items) != 0 {
		t.Fatal("ordinary270 changed installed history or inferred items", policy)
	}
	if reward, found := investment.MissionRewardByActivity(regicideSelection.ActivityHash); found {
		t.Fatal("normal270 has no qualified numeric XP policy", reward)
	}
	testMissionCompletion(t, "regicide", false)
}

func TestLastRitesCompletionKeepsHistoryOnceWithoutInferredRewards(t *testing.T) {
	t.Parallel()
	policy, ok := completionPolicy("last-rites")
	if !ok || policy.history != 933 || policy.activity != 265 || policy.statusValue != 33 || len(policy.items) != 0 {
		t.Fatal("ordinary265 changed installed history or inferred items", policy)
	}
	if reward, found := investment.MissionRewardByActivity(lastRitesSelection.ActivityHash); found {
		t.Fatal("normal265 has no qualified numeric XP policy", reward)
	}
	testMissionCompletion(t, "last-rites", false)
}

func TestShrineOryxCompletionAwardsHistoricalXPAndHistoryOnce(t *testing.T) {
	t.Parallel()
	policy, ok := completionPolicy("shrine-oryx")
	if !ok || policy.history != 60 || policy.activity != 179 || policy.statusValue != 9 || len(policy.items) != 0 {
		t.Fatal("ordinary179 changed installed history or inferred items", policy)
	}
	reward, ok := investment.MissionRewardByActivity(shrineOryxSelection.ActivityHash)
	if !ok || reward.Kind != "shrine-oryx" || reward.XP != 2000 || reward.Basis != "historical-guide-fallback" || reward.QuestObjective != nil {
		t.Fatal("normal179 historical XP-only fallback", reward)
	}
	testMissionCompletion(t, "shrine-oryx", false)
}

func TestMissionCompletionWithUnresolvedQuestBaseline(t *testing.T) {
	t.Parallel()
	testMissionCompletion(t, "warmind", true)
}

func testMissionCompletion(t *testing.T, kind string, unresolvedQuest bool) {
	seed, script, rewardCount, xp := "tower-solo-gold", game.DarkWithinScript, 2, int32(3500)
	if kind == "guardian-intro" {
		seed, script, rewardCount, xp = "guardian-intro", game.GuardianScript, 1, 500
	}

	historyOnly := kind == "the-dreadnaught" || kind == "enemy-of-my-enemy" || kind == "promethean-code" || kind == "lost-to-light" || kind == "last-rites" || kind == "regicide" || kind == "ruling-house" || kind == "wolves-gambit"
	pendingXPFixture := kind == "shrine-oryx" || kind == "scourge-of-winter" || kind == "the-wakening" || kind == "exclusion-zone" || kind == "chamber-night" || kind == "buried-city" || kind == "gardens-spire" || kind == "eye-of-a-gate-lord" || kind == "rising-tide" || kind == "a-kell-rising" || kind == "the-silent-fang" || kind == "black-garden" || kind == "queens-ransom"
	usesRewardFixture := historyOnly || kind == "restoration" || kind == "warmind" || kind == "devils-lair" || kind == "last-array" || kind == "fist-of-crota" || kind == "siege-warmind" || kind == "the-archive" || kind == "sword-crota" || pendingXPFixture
	if historyOnly || kind == "last-array" || kind == "fist-of-crota" || kind == "siege-warmind" || kind == "the-archive" || kind == "sword-crota" || pendingXPFixture {
		rewardCount = 0 // These normal definitions infer no item grant.
	}
	if historyOnly {
		xp = 0 // These history-only story definitions have no qualified XP policy.
	} else if kind == "shrine-oryx" {
		xp = 2000 // Historical normal guide fallback; Tower weapon choice is separate.
	} else if kind == "sword-crota" {
		xp = 2000 // Independent historical normal-guide fallback; no item inference.
	} else if kind == "scourge-of-winter" {
		xp = 3000 // Independent historical normal-guide fallback; installed XPBonus is 0.
	} else if kind == "the-wakening" {
		xp = 4000 // Historical Level26 guide fallback; installed MissionLevel14 is unchanged.
	} else if kind == "exclusion-zone" {
		xp = 4000 // Retain the existing historical normal-guide fallback; no item inference.
	} else if kind == "buried-city" {
		xp = 4000 // Retain the existing historical normal-guide fallback; no item inference.
	} else if kind == "rising-tide" || kind == "a-kell-rising" || kind == "the-silent-fang" || kind == "black-garden" || kind == "queens-ransom" {
		xp = 4000 // Explicit historical normal guide fallback; no item quantity inferred.
	} else if kind == "gardens-spire" {
		xp = 4000 // Existing historical normal fallback; no item/quest inference.
	} else if kind == "eye-of-a-gate-lord" {
		xp = 3000 // Retain the existing historical normal-guide fallback; no item inference.
	} else if kind == "chamber-night" {
		xp = 2000 // Retain the existing historical normal-guide fallback; no item inference.
	} else if usesRewardFixture {
		policy, ok := investment.MissionRewardByKind(kind)
		if kind == "the-archive" {
			// Keep the actual launch hash so an old wrong-kind policy reaches
			// the normal DB award guard instead of failing fixture setup.
			policy, ok = investment.MissionRewardByActivity(theArchiveSelection.ActivityHash)
		}
		if !ok {
			t.Fatal("missing mission reward policy")
		}
		xp = policy.XP
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	store, err := dbfixture.Open(ctx, filepath.Join(t.TempDir(), "mission.sqlite"), seed)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	account, character, err := store.SelectedAccount(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, slot := range []int{3, 5} {
		if err := store.InitializeRewardProgression(ctx, character.ID, db.RewardProgression{EntryCount: 37, Slot: slot, Values: [3]int32{0, 6150, 6150}}); err != nil {
			t.Fatal(err)
		}
	}
	const questKey = "60000019f90098b7"
	if unresolvedQuest {
		definition, ok := investment.APIItemByRawKind(0x98b7)
		if !ok {
			t.Fatal("missing Secrets quest")
		}
		if _, err = store.GrantItem(ctx, db.GrantItemInput{OwnerAccountID: account.ID, CharacterID: character.ID, RuntimeKeyHex: questKey, RawBAPKind: int(definition.RawKind), PublicHash: int64(definition.Hash), Bucket: "quest", Container: "inventory"}); err != nil {
			t.Fatal(err)
		}
	}
	// Match the live character's existing high quest/reference overlay.
	key := "60000019f0000282"
	_, err = store.GrantItem(ctx, db.GrantItemInput{OwnerAccountID: account.ID, CharacterID: character.ID, RuntimeKeyHex: key, RawBAPKind: 0x93b0, Bucket: "heavy", Container: "backpack", StackCount: 1, SelectedRef: &db.SelectedItemReferenceInput{CharacterID: character.ID, RuntimeKeyHex: key, RawBAPKind: 0x93b0, Slot: 282, NextItemOrder: 112}})
	if err != nil {
		t.Fatal(err)
	}
	var g *game.Instance
	if usesRewardFixture {
		// Isolate the award/Continue lifecycle with an explicitly completed encounter.
		// Admission and Results still use the normal publication/retry path.
		definition := game.Definition{Activity: kind, Source: `(function(ctx) { ctx.on("activity.created", function() { ctx.state.postgameControllerPhase = "complete"; ctx.state.completed = true; }); ctx.on("mission.countdown.elapsed", function() { ctx.state.phase = "postgame"; }); })`}
		if kind == "sword-crota" {
			definition.ActivityHash = swordCrotaSelection.ActivityHash
		}
		if pendingXPFixture {
			switch kind {
			case "shrine-oryx":
				definition.ActivityHash = shrineOryxSelection.ActivityHash
			case "scourge-of-winter":
				definition.ActivityHash = scourgeOfWinterSelection.ActivityHash
			case "the-wakening":
				definition.ActivityHash = theWakeningSelection.ActivityHash
			case "exclusion-zone":
				definition.ActivityHash = marsExclusionZoneActivity.ActivityHash
			case "buried-city":
				definition.ActivityHash = marsBuriedCityActivity.ActivityHash
			case "rising-tide":
				definition.ActivityHash = marsRisingTideActivity.ActivityHash
			case "a-kell-rising":
				definition.ActivityHash = aKellRisingSelection.ActivityHash
			case "the-silent-fang":
				definition.ActivityHash = silentFangSelection.ActivityHash
			case "black-garden":
				definition.ActivityHash = marsBlackGardenActivity.ActivityHash
			case "ruling-house":
				definition.ActivityHash = rulingHouseSelection.ActivityHash
			case "queens-ransom":
				definition.ActivityHash = queensRansomSelection.ActivityHash
			case "wolves-gambit":
				definition.ActivityHash = wolvesGambitSelection.ActivityHash
			case "gardens-spire":
				definition.ActivityHash = marsGardensSpireActivity.ActivityHash
			case "eye-of-a-gate-lord":
				definition.ActivityHash = eyeGateLordSelection.ActivityHash
			case "chamber-night":
				definition.ActivityHash = chamberNightSelection.ActivityHash
			}
			definition.Source = fmt.Sprintf(`(function(ctx) {
				ctx.on("activity.created", function() {
					ctx.state.postgameControllerPhase = "complete";
					ctx.state.completed = true;
					ctx.emit("activity.complete", {id: %q});
				});
				ctx.on("mission.countdown.elapsed", function() {
					ctx.state.phase = "postgame";
				});
			})`, kind)
			definition.Commands = []game.CommandCapability{{Type: "activity.complete", Names: []string{kind}}}
		}
		if kind == "the-archive" {
			definition.ActivityHash = theArchiveSelection.ActivityHash
			definition.Source = `(function(ctx) { ctx.on("activity.created", function() { ctx.state.postgameControllerPhase = "complete"; ctx.state.completed = true; ctx.state.stats = {kills:50, precision:10, deaths:4, primary:50}; ctx.emit("activity.complete", {id:"the-archive"}); }); ctx.on("mission.countdown.elapsed", function() { ctx.state.phase = "postgame"; }); })`
			definition.Commands = []game.CommandCapability{{Type: "activity.complete", Names: []string{"the-archive"}}}
		}
		g, err = game.OpenDefinition(ctx, "completion-test", account.ID+"/"+character.ID, definition, store)
	} else {
		g, err = game.Open(ctx, "completion-test", account.ID+"/"+character.ID, kind, script, store)
	}
	if err != nil {
		t.Fatal(err)
	}
	if err = g.Dispatch(ctx, game.Event{ID: "created", Type: "activity.created"}); err != nil {
		t.Fatal(err)
	}
	server := &Server{Store: store, Registry: NewRegistry()}
	a := &activityInstance{id: "completion-test", owner: account.ID + "/" + character.ID, kind: kind, game: g, startedAt: time.Now().Add(-time.Minute)}
	main := &Session{id: "main-1", role: "main", server: server, activity: a, outbound: make(chan outboundBatch, 4), conn: &storyPartialWriteConn{}, cryptoReady: true, crypto: newSessionCryptoFromPlaintext(sessionPlaintext())}
	publishInitialMissionLevelForTest(t, main, account, character)
	primary := &Session{id: "activity-1", role: "activity", server: server, activity: a, restorationSocket: 1, outbound: make(chan outboundBatch, 4)}
	if usesRewardFixture || kind == "dark-within" {
		characterKey, _ := parseHexUint64(character.RuntimeKeyHex)
		primary.selectedCore = &selectedAccountCore{Catalog: kind, Role: SelectedAccountPrimaryStream, Story: &storyMissionState{Kind: kind}, PlayerCharacterKey: characterKey}
		primary.selectedCoreOwned = true
	}
	a.sockets[0] = primary
	prepareMissionResourcesForTest(t, main, primary, kind)
	server.Registry.register(main)
	server.Registry.register(primary)
	var mu sync.Mutex
	var mainMessages []outboundMessage
	var statisticMessages [][]byte
	failedStatistics := false
	for _, s := range []*Session{main, primary} {
		go func(s *Session) {
			for {
				select {
				case batch := <-s.outbound:
					var writeErr error
					if s == main {
						mu.Lock()
						mainMessages = append(mainMessages, batch.messages...)
						mu.Unlock()
						writeErr = s.writeMessages(batch.messages)
					} else if kind == "the-archive" && len(batch.messages) == 1 {
						response, err := ParseSelectedAccountResponse(batch.messages[0].payload)
						if err == nil {
							got := append([]byte(nil), response.Body...)
							if len(got) >= 6 {
								got[0] = 0
								writeMSBUintBits(got, 9, 32, 0)
								mu.Lock()
								statisticMessages = append(statisticMessages, got)
								if !failedStatistics {
									failedStatistics = true
									writeErr = io.ErrClosedPipe
								}
								mu.Unlock()
							}
						}
					}
					if batch.done != nil {
						batch.done <- writeErr
					}
				case <-ctx.Done():
					return
				}
			}
		}(s)
	}
	if kind == "guardian-intro" {
		core := primary.selectedCore
		core.Guardian = &guardianMissionState{}
		core.Load = MembershipLoadState{Goal: WorldLoadReference{Index: guardianShipCinematicBubble, Hash: EmptyDefinitionHash}}
		primary.restorationSent = map[string]bool{"guardian-effect/ship-ready": true}
		core.Publication.startup = true
		completionConn := &storyPartialWriteConn{fail: true}
		main.conn = completionConn
		if err := primary.resumeStartupAfterLoad(ctx, core); !errors.Is(err, io.ErrClosedPipe) {
			t.Fatal("failed ship completion wakeup", err)
		}
		if (primary.guardian != nil && primary.guardian.shipGoalReady) || !core.Publication.startup {
			t.Fatal("failed award publication consumed ship readiness")
		}
		completionConn.fail = false
		mu.Lock()
		mainMessages = nil
		mu.Unlock()
		if err := primary.resumeStartupAfterLoad(ctx, core); err != nil {
			t.Fatal("ship completion wakeup retry", err)
		}
		if primary.guardian == nil || !primary.guardian.shipGoalReady || core.Publication.startup {
			t.Fatal("successful ship completion remained due")
		}
	} else if kind == "the-archive" {
		before := g.Snapshot()
		if len(before.Pending) != 1 || before.Pending[0].Type != "activity.complete" {
			t.Fatal("completed checkpoint lacks its pending command", before.Pending)
		}
		if err := a.drain(ctx); !errors.Is(err, io.ErrClosedPipe) {
			t.Fatal("statistics write failure did not retain completion", err)
		}
		if _, found, err := store.ActivityAwardReceipt(ctx, a.id, "mission-complete", character.ID); err != nil || found {
			t.Fatal("failed statistics publication granted an award", found, err)
		}
		if pending := g.Snapshot().Pending; len(pending) != 1 || pending[0] != before.Pending[0] {
			t.Fatal("failed publication changed the pending completion", pending)
		}
		if err := a.drain(ctx); err != nil {
			t.Fatal(err)
		}
		if len(g.Snapshot().Pending) != 0 {
			t.Fatal("successful retry retained completion")
		}
		want, err := buildMissionStatsSensorState(primary.selectedCore.scoreboardSensorKey(), missionStats{Kills: 50, Precision: 10, Deaths: 4, Primary: 50}, true)
		if err != nil {
			t.Fatal(err)
		}
		mu.Lock()
		first, second := append([]byte(nil), statisticMessages[0]...), append([]byte(nil), statisticMessages[1]...)
		mu.Unlock()
		if string(first) != string(want) || string(second) != string(want) {
			t.Fatal("completion retry did not publish saved50/10/4 statistics")
		}
		receipt, found, err := store.ActivityAwardReceipt(ctx, a.id, "mission-complete", character.ID)
		if err != nil || !found || receipt.CompletionCommandID != before.Pending[0].ID || receipt.CompletedAtUnixMilli != before.Pending[0].IssuedAtUnixMilli {
			t.Fatal("retry replaced the original completion command or time", receipt, err)
		}
	} else if pendingXPFixture {
		// The fixture explicitly declares completed gameplay; only its pending
		// command may reach the normal award path. Opening it grants nothing.
		before := g.Snapshot()
		if before.State["completed"] != true || len(before.Pending) != 1 || before.Pending[0].Type != "activity.complete" {
			t.Fatal("completed reward fixture lacks its command", before.Pending)
		}
		if _, found, err := store.ActivityAwardReceipt(ctx, a.id, "mission-complete", character.ID); err != nil || found {
			t.Fatal("opening granted an award before completion drain", found, err)
		}
		if err := a.drain(ctx); err != nil {
			t.Fatal(err)
		}
		if len(g.Snapshot().Pending) != 0 {
			t.Fatal("completion retained a pending command")
		}
	} else if err = a.completeMission(ctx); err != nil {
		t.Fatal(err)
	}
	if !main.resourceActivity.Activity.Activated {
		t.Fatal("successful completion write did not retain the activity edge")
	}
	if unresolvedQuest && !a.resultsScheduled {
		t.Fatal("unknown quest baseline prevented mission countdown/results")
	}
	receipt, found, err := store.ActivityAwardReceipt(ctx, a.id, "mission-complete", character.ID)
	if err != nil || !found || len(receipt.Items) != rewardCount || receipt.CompletedAtUnixMilli <= 0 {
		t.Fatalf("receipt %+v %v", receipt, err)
	}
	wantBuckets := map[string][]string{"restoration": {"gauntlets", "special"}, "warmind": {"gauntlets", "primary"}}
	for i, bucket := range wantBuckets[kind] {
		if receipt.Items[i].Bucket != bucket {
			t.Fatalf("reward bucket %d: %s want %s", i, receipt.Items[i].Bucket, bucket)
		}
	}
	policy, _ := completionPolicy(kind)
	if len(receipt.CompletedHistory) != 1 || receipt.CompletedHistory[0] != policy.history {
		t.Fatalf("wrong completion history: %+v", receipt.CompletedHistory)
	}
	if kind == "guardian-intro" && (receipt.Items[0].Bucket != "ship" || receipt.Items[0].PublicHash != 2390487994 || receipt.Items[0].Name != "Arcadia Class Jumpship") {
		t.Fatalf("intro must award the native jumpship: %+v", receipt.Items[0])
	}
	for _, reward := range receipt.Items {
		if reward.SelectedRef.NextItemOrder != *receipt.Items[0].SelectedRef.ItemOrder+rewardCount {
			t.Fatalf("reward count includes ungranted items: %+v", reward.SelectedRef)
		}
	}
	// Another acquisition may commit before an old completion is republished.
	// Its immutable reward receipt must not rewind the shared inventory order.
	if _, err = store.GrantItem(ctx, db.GrantItemInput{OwnerAccountID: account.ID, CharacterID: character.ID, RuntimeKeyHex: key, RawBAPKind: 0x93b0, Bucket: "heavy", Container: "backpack", StackCount: 2}); err != nil {
		t.Fatal(err)
	}
	nextOrder, err := store.NextItemOrder(ctx, character.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err = a.completeMission(ctx); err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	messages := append([]outboundMessage(nil), mainMessages...)
	mu.Unlock()
	if len(messages) != 4 {
		t.Fatalf("investment messages %d", len(messages))
	}
	status, err := ParseResourceListPayload(messages[1].payload)
	if err != nil || len(status.Parents) != 1 || len(status.Parents[0].Children) != 1 {
		t.Fatal("completion status unavailable", err)
	}
	statusFields, err := scanSelectedSchemaState(newBubbleReader(status.Parents[0].Children[0].Body), SchemaSelectedCharacter, -1, 0, true)
	if err != nil || !statusFields[6].Present || statusFields[6].Children[5].Value != 1 {
		t.Fatal("actual completion producer omitted activity edge", err)
	}
	for _, n := range []int{0, 2} {
		list, err := ParseResourceListPayload(messages[n].payload)
		if err != nil {
			t.Fatal(err)
		}
		if n == 2 {
			found := false
			for _, parent := range list.Parents {
				for _, child := range parent.Children {
					if child.Token != selectedCharacterSummaryChildToken {
						continue
					}
					fields, err := selectedFieldSpans(child.Body)
					if err != nil {
						t.Fatal(err)
					}
					start := fields[3].Start
					if readMSBUintBits(child.Body, start, 1) == 0 {
						continue
					}
					found = true
					if got := readMSBUintBits(child.Body, start+2, 32); got != uint64(0x80000000+nextOrder) {
						t.Fatalf("completion retry rewound current order %d: wire %#x", nextOrder, got)
					}
				}
			}
			if found != (rewardCount > 0) {
				t.Fatal("completion retry changed reward membership outside the committed item receipt")
			}
		}
		for _, item := range receipt.Items {
			key, _ := parseHexUint64(item.RuntimeKeyHex)
			found := false
			for _, p := range list.Parents {
				for _, c := range p.Children {
					if c.Token == runtimeItemChildToken && c.Key == key {
						found = true
					}
				}
			}
			if !found {
				t.Fatalf("committed reward %s absent from publication", item.RuntimeKeyHex)
			}
		}
	}
	progress, err := store.ListRewardProgressions(ctx, character.ID)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range progress {
		if p.Values != [3]int32{xp, 6150 + xp, 6150 + xp} {
			t.Fatalf("completion XP duplicated or missing: %+v", p)
		}
	}
	items, err := store.ItemsForCharacter(ctx, character.ID)
	if err != nil {
		t.Fatal(err)
	}
	matches := 0
	for _, item := range items {
		for _, reward := range receipt.Items {
			if item.RuntimeKeyHex == reward.RuntimeKeyHex {
				matches++
			}
		}
	}
	if matches != rewardCount {
		t.Fatalf("retry item count %d", matches)
	}

	for _, reward := range receipt.Items {
		item, err := store.ItemByRuntimeKey(ctx, reward.RuntimeKeyHex)
		ref, refErr := store.SelectedItemReference(ctx, character.ID, reward.RuntimeKeyHex)
		if refErr != nil || ref.Slot != reward.SelectedRef.Slot {
			t.Fatalf("pending reference moved before Continue: %+v %v", ref, refErr)
		}
		if err != nil || item.Container != "inventory" || reward.SelectedRef.Slot < 163 || reward.SelectedRef.Slot > 164 {
			t.Fatalf("reward delivered before Continue: %+v %v", item, err)
		}
	}
	// A Director request during live gameplay/countdown cannot deliver rewards.
	if err = main.deliverMissionRewardsOnReturn(ctx); err != nil {
		t.Fatal(err)
	}
	pendingCount := 0
	if rewardCount > 0 {
		pendingCount = 1
	}
	pending, err := store.PendingActivityAwards(ctx, character.ID)
	if err != nil || len(pending) != pendingCount {
		t.Fatalf("early delivery: %+v %v", pending, err)
	}
	// Reach postgame through the real mission script while its socket stays
	// connected. Merely opening a summary must still leave rewards pending.
	events := []game.Event{
		{Type: "activity.ready"},
		{Type: "sensor.signal", Data: map[string]any{"sensor": "ff4a0c1a:29:13"}},
		{Type: "interaction.evidence", Data: map[string]any{"incident": 2934}},
		{Type: "interaction.evidence", Data: map[string]any{"incident": 2805, "sensor": true}},
		{Type: "sensor.signal", Data: map[string]any{"sensor": "ff4a0c1a:29:14"}},
		{Type: "combat.report", Data: map[string]any{"kind": "kill", "encounter": "dark_wizard"}},
		{Type: "mission.countdown.elapsed"},
	}
	if kind == "guardian-intro" {
		events = []game.Event{{Type: "guardian.boss.started"}}
		for _, state := range []int{4, 2} {
			for index := 8; index <= 12; index++ {
				events = append(events, game.Event{Type: "guardian.encounter.state", Data: map[string]any{"index": index, "state": state}})
			}
		}
		events = append(events, game.Event{Type: "guardian.cinematic.retired"})
	}
	if usesRewardFixture {
		events = []game.Event{{Type: "mission.countdown.elapsed"}}
	}
	for i, event := range events {
		event.ID = fmt.Sprintf("return-test-%d", i)
		if err = g.Dispatch(ctx, event); err != nil {
			t.Fatal(err)
		}
	}
	if g.Snapshot().State["phase"] != "postgame" {
		t.Fatal("test did not reach postgame")
	}
	if err = main.handleGenerated(ctx, Plaintext{Payload: []byte{0, 0xcd, 0}, Context: 500}); err != nil {
		t.Fatal(err)
	}
	pending, err = store.PendingActivityAwards(ctx, character.ID)
	if err != nil || len(pending) != pendingCount {
		t.Fatal("summary request delivered rewards", err)
	}
	if err = main.handleGenerated(ctx, Plaintext{Payload: []byte{0, 0x68, 0}, Context: 501}); err != nil {
		t.Fatal(err)
	}
	if err = main.handleGenerated(ctx, Plaintext{Payload: []byte{0, 0x68, 0}, Context: 502}); err != nil {
		t.Fatal(err)
	}
	pending, err = store.PendingActivityAwards(ctx, character.ID)
	if err != nil || len(pending) != 0 {
		t.Fatal("return did not deliver rewards", err)
	}
	for _, reward := range receipt.Items {
		item, err := store.ItemByRuntimeKey(ctx, reward.RuntimeKeyHex)
		wantContainer := "backpack"
		if kind == "guardian-intro" {
			wantContainer = "equipped"
		}
		if err != nil || item.Container != wantContainer {
			t.Fatalf("reward still pending: %+v %v", item, err)
		}
		ref, err := store.SelectedItemReference(ctx, character.ID, reward.RuntimeKeyHex)
		layout, ok := investment.InventoryLayout(investment.BucketHash(reward.Bucket))
		if !ok || ref.Slot < layout.Start || ref.Slot >= layout.Start+layout.Capacity {
			t.Fatalf("reward delivered outside its inventory bucket: %+v", ref)
		}
		if err != nil || ref.Slot == reward.SelectedRef.Slot {
			t.Fatalf("reference not transferred: %+v %v", ref, err)
		}
	}
	if kind == "guardian-intro" {
		ref, err := store.SelectedItemReference(ctx, character.ID, receipt.Items[0].RuntimeKeyHex)
		if err != nil || ref.Slot != 123 {
			t.Fatalf("ship delivery slot: %+v %v", ref, err)
		}
		c, err := store.Character(ctx, character.ID)
		if err != nil {
			t.Fatal(err)
		}
		var p struct {
			History []uint8 `json:"native_history"`
		}
		if err := json.Unmarshal([]byte(c.ProgressionJSON), &p); err != nil {
			t.Fatal(err)
		}
		if len(p.History) <= 610 || p.History[610] != 3 {
			t.Fatal("ship inventory was not unlocked")
		}
	}
	if err = a.completeMission(ctx); err != nil {
		t.Fatal("late completion retry", err)
	}
	if unresolvedQuest {
		// Even after results and Continue, no unknown counter, claim or quest
		// receipt was invented. The mission reward was still delivered once.
		progress, err := store.ListQuestProgress(ctx, character.ID)
		if err != nil || len(progress) != 0 {
			t.Fatal("inferred unknown quest progress", progress, err)
		}
		claims, err := store.ListQuestRewardClaims(ctx, character.ID)
		if err != nil || len(claims) != 0 {
			t.Fatal("claimed unresolved quest", claims, err)
		}
		if _, found, err := store.ActivityAwardReceipt(ctx, a.id, "mission-quest-progress", character.ID); err != nil || found {
			t.Fatal("unresolved quest was marked processed", found, err)
		}
		if item, err := store.ItemByRuntimeKey(ctx, questKey); err != nil || item.RawBAPKind != 0x98b7 {
			t.Fatal("unresolved quest was replaced", item, err)
		}
		// Explicit, trusted full baseline: Dark Within complete, Warmind not.
		// A completion retry must reconcile before its already-delivered guard.
		_, _, err = store.ApplyQuestProgress(ctx, db.QuestProgressMutation{CharacterID: character.ID, RuntimeKeyHex: questKey, EventID: "trusted-baseline", Mode: "set", Objectives: []db.QuestObjectiveChange{{Hash: 2024917207, Value: 1}, {Hash: 2024917204, Value: 0}}})
		if err != nil {
			t.Fatal(err)
		}
		for range 2 {
			if err = a.completeMission(ctx); err != nil {
				t.Fatal("retry with trusted baseline", err)
			}
		}
		claims, err = store.ListQuestRewardClaims(ctx, character.ID)
		if err != nil || len(claims) != 1 {
			t.Fatal("quest retry lost or duplicated claim", claims, err)
		}
		if item, err := store.ItemByRuntimeKey(ctx, claims[0].SuccessorKey); err != nil || item.RawBAPKind != 0x98b8 {
			t.Fatal("quest successor", item, err)
		}
		xpRows, err := store.ListRewardProgressions(ctx, character.ID)
		if err != nil {
			t.Fatal(err)
		}
		for _, p := range xpRows {
			if p.Values != [3]int32{xp + 500, 6150 + xp + 500, 6150 + xp + 500} {
				t.Fatal("quest XP missing/duplicated or mission XP replayed", p)
			}
		}
		pending, err := store.PendingActivityAwards(ctx, character.ID)
		if err != nil || len(pending) != 0 {
			t.Fatal("quest retry restaged mission rewards", pending, err)
		}
	}
}

func TestMissionRewardBucketCapacity(t *testing.T) {
	t.Parallel()
	var refs []db.SelectedItemReference
	for slot := 93; slot < 103; slot++ {
		refs = append(refs, db.SelectedItemReference{Slot: slot})
	}
	if _, err := missionRewardReferenceSlotsInRange(refs, 1, 93, 103); err == nil {
		t.Fatal("full weapon bucket spilled into another selected bucket")
	}
	refs = append(refs, db.SelectedItemReference{Slot: 163}, db.SelectedItemReference{Slot: 164})
	if _, err := missionRewardReferenceSlotsInRange(refs, 2, 163, 165); err == nil {
		t.Fatal("pending reward collision")
	}
}

type countdownFailureStore struct {
	game.Store
	failures, attempts, saved int
}

func (s *countdownFailureStore) CommitGameState(ctx context.Context, id string, revision uint64, state, event []byte, processedIDs ...string) error {
	var e game.Event
	if err := json.Unmarshal(event, &e); err != nil {
		return err
	}
	countdown := e.Type == "mission.countdown.elapsed"
	if countdown {
		if e.ID != "results-countdown" {
			return fmt.Errorf("unstable countdown event ID %q", e.ID)
		}
		s.attempts++
		if s.failures > 0 {
			s.failures--
			return fmt.Errorf("injected countdown commit failure")
		}
	}
	if err := s.Store.CommitGameState(ctx, id, revision, state, event, processedIDs...); err != nil {
		return err
	}
	if countdown {
		s.saved++
	}
	return nil
}

type countdownTestTimer struct {
	callback func()
	delay    time.Duration
}

func (q *countdownTestTimer) after(delay time.Duration, callback func()) {
	if q.callback != nil {
		panic("multiple results timers queued")
	}
	q.delay, q.callback = delay, callback
}

func (q *countdownTestTimer) fire(t *testing.T, delay time.Duration) {
	t.Helper()
	if q.callback == nil || q.delay != delay {
		t.Fatalf("queued timer: present=%v delay=%v, want %v", q.callback != nil, q.delay, delay)
	}
	callback := q.callback
	q.callback = nil
	callback()
}

func countdownTestGame(t *testing.T, store game.Store) *game.Instance {
	t.Helper()
	g, err := game.OpenDefinition(context.Background(), "countdown-retry", "owner", game.Definition{
		Activity: "warmind",
		Source: `(function(ctx) { ctx.on("mission.countdown.elapsed", function() {
			ctx.state.transitions = (ctx.state.transitions || 0) + 1;
			ctx.state.phase = "postgame";
			ctx.emit("activity.results", {id:"warmind"});
		}); })`,
		Commands: []game.CommandCapability{{Type: "activity.results", Names: []string{"warmind"}}},
	}, store)
	if err != nil {
		t.Fatal(err)
	}
	return g
}

func TestMissionResultsCountdownRetriesDurableEvent(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "countdown.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	faults := &countdownFailureStore{Store: store, failures: 7}
	g := countdownTestGame(t, faults)
	primary := &Session{}
	a := &activityInstance{game: g}
	a.sockets[0] = primary
	queue := &countdownTestTimer{}
	delivered, deliveryFailed := 0, false
	drain := func(ctx context.Context) error {
		return g.Drain(ctx, func(c game.Command) error {
			if c.ID != "results-countdown/0" || c.Type != "activity.results" || c.Objective != "warmind" {
				t.Fatalf("unexpected results command: %+v", c)
			}
			if !deliveryFailed {
				deliveryFailed = true
				return fmt.Errorf("injected delivery failure")
			}
			delivered++
			return nil
		})
	}
	schedule := func() {
		a.mu.Lock()
		defer a.mu.Unlock()
		// An already elapsed completion deadline must not wrap or wait30s.
		a.scheduleMissionResults(ctx, primary, -time.Second, queue.after, drain)
	}
	schedule()
	for _, delay := range []time.Duration{0, time.Second, 2 * time.Second, 4 * time.Second, 8 * time.Second, 16 * time.Second, 30 * time.Second} {
		schedule() // Completion retries cannot queue another callback.
		queue.fire(t, delay)
		if !a.resultsScheduled || g.Snapshot().Seen["results-countdown"] || delivered != 0 {
			t.Fatal("failed dispatch was consumed or retry latch lost")
		}
	}
	queue.fire(t, 30*time.Second) // Event commits, but its first delivery fails.
	if !g.Snapshot().Seen["results-countdown"] || len(g.Snapshot().Pending) != 1 || delivered != 0 {
		t.Fatal("failed delivery lost its durable outbox command")
	}
	queue.fire(t, 30*time.Second)
	schedule() // Success is terminal within this session.
	if queue.callback != nil || !a.resultsScheduled || faults.attempts != 8 || faults.saved != 1 || delivered != 1 {
		t.Fatalf("retry duplicated results or left a timer: attempts=%d saved=%d delivered=%d queued=%v", faults.attempts, faults.saved, delivered, queue.callback != nil)
	}
	data, err := store.LoadGameState(ctx, "countdown-retry")
	var saved game.Snapshot
	if err != nil || json.Unmarshal(data, &saved) != nil || saved.State["phase"] != "postgame" || saved.State["transitions"] != float64(1) || len(saved.Pending) != 0 {
		t.Fatal("persisted results transition was not exactly once", saved, err)
	}
}

func TestMissionResultsCountdownStopsWithOwnedSession(t *testing.T) {
	t.Parallel()
	for _, reason := range []string{"retired", "closed", "replaced"} {
		t.Run(reason, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			g := countdownTestGame(t, nil)
			primary := &Session{}
			a := &activityInstance{game: g}
			a.sockets[0] = primary
			queue := &countdownTestTimer{}
			attempts := 0
			drain := func(context.Context) error {
				attempts++
				return fmt.Errorf("injected temporary delivery failure")
			}
			a.scheduleMissionResults(ctx, primary, 30*time.Second, queue.after, drain)
			queue.fire(t, 30*time.Second)
			if queue.callback == nil || attempts != 1 {
				t.Fatal("missing first retry")
			}
			switch reason {
			case "retired":
				a.retired = true
			case "closed":
				primary.closed.Store(true)
			case "replaced":
				a.sockets[0] = &Session{}
			}
			queue.fire(t, time.Second)
			a.scheduleMissionResults(ctx, primary, 0, queue.after, drain)
			if queue.callback != nil || a.resultsScheduled || attempts != 1 {
				t.Fatal("stopped session retried results or retained scheduling latch")
			}
		})
	}
}

// Any participant's drain can schedule the countdown. That request's
// connection closing must not stop results for the still-owned primary.
func TestMissionResultsCountdownOutlivesSchedulingRequest(t *testing.T) {
	t.Parallel()
	request, requestClosed := context.WithCancel(context.Background())
	g := countdownTestGame(t, nil)
	primary := &Session{}
	a := &activityInstance{game: g}
	a.sockets[0] = primary
	queue := &countdownTestTimer{}
	attempts := 0
	drain := func(context.Context) error {
		attempts++
		if attempts == 1 {
			return fmt.Errorf("injected temporary delivery failure")
		}
		return nil
	}
	a.scheduleMissionResults(request, primary, 30*time.Second, queue.after, drain)
	requestClosed()
	queue.fire(t, 30*time.Second)
	queue.fire(t, time.Second)
	if attempts != 2 || !a.resultsDelivered {
		t.Fatal("closing the scheduling request stopped the owned primary's results", attempts, a.resultsDelivered)
	}
}

func TestMissionResultsReplacementCannotLoseOrDuplicateCountdown(t *testing.T) {
	t.Parallel()
	for _, expired := range []bool{false, true} {
		t.Run(fmt.Sprint("expired-", expired), func(t *testing.T) {
			oldCtx, cancel := context.WithCancel(context.Background())
			defer cancel()
			g := countdownTestGame(t, nil)
			old := &Session{}
			a := &activityInstance{game: g, resultsDeadline: time.Now().Add(30 * time.Second)}
			a.sockets[0] = old
			var callbacks []func()
			after := func(_ time.Duration, callback func()) { callbacks = append(callbacks, callback) }
			delivered := 0
			drain := func(ctx context.Context) error {
				return g.Drain(ctx, func(game.Command) error { delivered++; return nil })
			}
			a.scheduleMissionResults(oldCtx, old, 30*time.Second, after, drain)
			old.closed.Store(true)
			cancel()
			if expired {
				callbacks[0]()
				callbacks = callbacks[1:]
			}
			replacement := &Session{}
			a.sockets[0] = replacement
			a.scheduleMissionResults(context.Background(), replacement, 0, after, drain)
			// A queued callback from the old owner must neither dispatch nor clear the new latch.
			if !expired {
				callbacks[0]()
				callbacks = callbacks[1:]
				if !a.resultsScheduled {
					t.Fatal("old callback cleared replacement timer")
				}
			}
			callbacks[0]()
			callbacks = callbacks[1:]
			a.scheduleMissionResults(context.Background(), replacement, 0, after, drain)
			if delivered != 1 || !a.resultsDelivered || len(callbacks) != 0 || g.Snapshot().State["transitions"] != float64(1) {
				t.Fatal("replacement lost or duplicated results", delivered, g.Snapshot())
			}
		})
	}
}

func TestSilentFangCompletionAwardsHistoryAndHistoricalXPOnce(t *testing.T) {
	t.Parallel()
	policy, ok := completionPolicy("the-silent-fang")
	if !ok || policy.history != 149 || policy.activity != 217 || policy.statusValue != 18 || len(policy.items) != 0 {
		t.Fatal("ordinary217 changed installed history or inferred items", policy)
	}
	reward, ok := investment.MissionRewardByActivity(silentFangSelection.ActivityHash)
	if !ok || reward.Kind != "the-silent-fang" || reward.XP != 4000 || reward.Basis != "historical-guide-fallback" {
		t.Fatal("normal217 historical guide XP-only fallback", reward)
	}
	testMissionCompletion(t, "the-silent-fang", false)
}

func TestBlackGardenCompletionAwardsHistoryAndHistoricalXPOnce(t *testing.T) {
	t.Parallel()
	policy, ok := completionPolicy("black-garden")
	if !ok || policy.history != 54 || policy.activity != 201 || policy.statusValue != 18 || len(policy.items) != 0 {
		t.Fatal("ordinary201 changed installed history or inferred campaign items", policy)
	}
	reward, ok := investment.MissionRewardByActivity(marsBlackGardenActivity.ActivityHash)
	if !ok || reward.Kind != "black-garden" || reward.XP != 4000 || reward.Basis != "historical-guide-fallback" || reward.QuestObjective != nil {
		t.Fatal("normal201 historical guide XP fallback changed", reward)
	}
	testMissionCompletion(t, "black-garden", false)
}

func TestRulingHouseCompletionKeepsHistoryOnceWithoutInferredRewards(t *testing.T) {
	t.Parallel()
	policy, ok := completionPolicy("ruling-house")
	if !ok || policy.history != 146 || policy.activity != 213 || policy.statusValue != 20 || len(policy.items) != 0 {
		t.Fatal("ordinary213 changed installed history or inferred items", policy)
	}
	if reward, found := investment.MissionRewardByActivity(rulingHouseSelection.ActivityHash); found {
		t.Fatal("normal213 has no qualified numeric XP policy", reward)
	}
	testMissionCompletion(t, "ruling-house", false)
}

func TestQueensRansomCompletionAwardsHistoryAndHistoricalXPOnce(t *testing.T) {
	t.Parallel()
	policy, ok := completionPolicy("queens-ransom")
	if !ok || policy.history != 148 || policy.activity != 215 || policy.statusValue != 24 || len(policy.items) != 0 {
		t.Fatal("ordinary215 changed installed history or inferred campaign items", policy)
	}
	reward, ok := investment.MissionRewardByActivity(queensRansomSelection.ActivityHash)
	if !ok || reward.Kind != "queens-ransom" || reward.XP != 4000 || reward.Basis != "historical-guide-fallback" || reward.QuestObjective != nil {
		t.Fatal("normal215 historical guide XP fallback changed", reward)
	}
	testMissionCompletion(t, "queens-ransom", false)
}

func TestWolvesGambitCompletionKeepsHistoryOnceWithoutInferredRewards(t *testing.T) {
	t.Parallel()
	policy, ok := completionPolicy("wolves-gambit")
	if !ok || policy.history != 151 || policy.activity != 220 || policy.statusValue != 22 || len(policy.items) != 0 {
		t.Fatal("ordinary220 changed installed history or inferred items", policy)
	}
	if reward, found := investment.MissionRewardByActivity(wolvesGambitSelection.ActivityHash); found {
		t.Fatal("normal220 has no qualified numeric XP policy", reward)
	}
	testMissionCompletion(t, "wolves-gambit", false)
}
