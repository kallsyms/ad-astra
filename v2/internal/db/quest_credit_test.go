package db

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func commitQuestCreditSnapshot(t *testing.T, store *Store, account, character, instance, activity string, hash uint32, completed bool, commands ...game.Command) {
	t.Helper()
	snapshot := game.Snapshot{
		ID:           instance,
		Owner:        account + "/" + character,
		Activity:     activity,
		ActivityHash: hash,
		State:        map[string]any{"completed": completed},
		Pending:      commands,
	}
	raw, err := json.Marshal(snapshot)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.CommitGameState(t.Context(), instance, 0, raw, []byte(`{}`)); err != nil {
		t.Fatal(err)
	}
}

func TestActivityQuestCreditAuthorizationAndAdvancement(t *testing.T) {
	type creditCase struct {
		name               string
		activity           string
		wrongActivity      string
		hash               uint32
		wrongHash          uint32
		commandID          string
		objective          string
		requiresCompletion bool
		kind               uint16
		completedValues    [8]int32
		successorKind      uint16
		successorHash      uint32
		rewardKinds        []uint16
		otherQuestKind     uint16
		alternateObjective string
	}

	cases := []creditCase{
		// Main story missions (ordinary completion)
		{name: "story/regicide", activity: "regicide", wrongActivity: "foreign", hash: 0xc280b997, wrongHash: 0, commandID: "earned/0", objective: "regicide.complete", requiresCompletion: true, kind: 38926, completedValues: [8]int32{1}, successorKind: 38927, successorHash: 3339677238},
		{name: "story/a-kell-rising", activity: "a-kell-rising", wrongActivity: "foreign", hash: 0xaec1f80e, wrongHash: 0, commandID: "earned/0", objective: "a-kell-rising.complete", requiresCompletion: true, kind: 39116, completedValues: [8]int32{1}, successorKind: 39117, successorHash: 1754795744},
		{name: "story/the-silent-fang", activity: "the-silent-fang", wrongActivity: "foreign", hash: 0x22915411, wrongHash: 0, commandID: "earned/0", objective: "the-silent-fang.complete", requiresCompletion: true, kind: 39121, completedValues: [8]int32{1}, successorKind: 39122, successorHash: 895412665},
		{name: "story/black-garden", activity: "black-garden", wrongActivity: "foreign", hash: 0x53ad8482, wrongHash: 0, commandID: "earned/0", objective: "black-garden.complete", requiresCompletion: true, kind: 39142, completedValues: [8]int32{1}, successorKind: 39143, successorHash: 125491408},
		{name: "story/ruling-house", activity: "ruling-house", wrongActivity: "foreign", hash: 0xa64dc3f8, wrongHash: 0, commandID: "earned/0", objective: "ruling-house.complete", requiresCompletion: true, kind: 39123, completedValues: [8]int32{1}, successorKind: 39124, successorHash: 1754795751},
		{name: "story/queens-ransom", activity: "queens-ransom", wrongActivity: "foreign", hash: 0x60391bdf, wrongHash: 0, commandID: "earned/0", objective: "queens-ransom.complete", requiresCompletion: true, kind: 39128, completedValues: [8]int32{1}, successorKind: 39129, successorHash: 1754795748},
		{name: "story/wolves-gambit", activity: "wolves-gambit", wrongActivity: "foreign", hash: 0xd5230014, wrongHash: 0, commandID: "earned/0", objective: "wolves-gambit.complete", requiresCompletion: true, kind: 39126, completedValues: [8]int32{1}, successorKind: 39127, successorHash: 1754795749},
		{name: "story/eye-of-a-gate-lord", activity: "eye-of-a-gate-lord", wrongActivity: "foreign", hash: 0xcaa57e4e, wrongHash: 0, commandID: "earned/0", objective: "eye-of-a-gate-lord.complete", requiresCompletion: true, kind: 39136, completedValues: [8]int32{1}, successorKind: 39137, successorHash: 2134204356},
		{name: "story/enemy-of-my-enemy", activity: "enemy-of-my-enemy", wrongActivity: "foreign", hash: 0xece80ead, wrongHash: 0, commandID: "earned/0", objective: "enemy-of-my-enemy.complete", requiresCompletion: true, kind: 38919, completedValues: [8]int32{1}, successorKind: 38920, successorHash: 3433529836},
		{name: "story/lost-to-light", activity: "lost-to-light", wrongActivity: "foreign", hash: 0x4f2ca5ee, wrongHash: 0, commandID: "earned/0", objective: "lost-to-light.complete", requiresCompletion: true, kind: 38921, completedValues: [8]int32{1}, successorKind: 38922, successorHash: 3488003837},
		{name: "story/promethean-code", activity: "promethean-code", wrongActivity: "foreign", hash: 0xfcc4b6bb, wrongHash: 0, commandID: "earned/0", objective: "promethean-code.complete", requiresCompletion: true, kind: 38924, completedValues: [8]int32{1}, successorKind: 38925, successorHash: 536491215},
		{name: "story/chamber-night", activity: "chamber-night", wrongActivity: "foreign", hash: 0xdd37b120, wrongHash: 0, commandID: "earned/0", objective: "chamber-night.complete", requiresCompletion: true, kind: 39109, completedValues: [8]int32{1}, successorKind: 39110, successorHash: 2905391643},
		{name: "story/scourge-of-winter", activity: "scourge-of-winter", wrongActivity: "foreign", hash: 0xcaa57e4f, wrongHash: 0, commandID: "earned/0", objective: "scourge-of-winter.complete", requiresCompletion: true, kind: 39114, completedValues: [8]int32{1}, successorKind: 39115, successorHash: 1754795745},
		{name: "story/sword-crota", activity: "sword-crota", wrongActivity: "foreign", hash: 0xdd37b121, wrongHash: 0, commandID: "earned/0", objective: "sword-crota.complete", requiresCompletion: true, kind: 39081, completedValues: [8]int32{1}, successorKind: 39082, successorHash: 1589234007},
		{name: "story/worlds-grave", activity: "worlds-grave", wrongActivity: "foreign", hash: 0xdd37b126, wrongHash: 0, commandID: "earned/0", objective: "worlds-grave.complete", requiresCompletion: true, kind: 39107, completedValues: [8]int32{1}, successorKind: 39108, successorHash: 2905391642},
		{name: "story/dark-beyond", activity: "dark-beyond", wrongActivity: "foreign", hash: 0xdd37b124, wrongHash: 0, commandID: "earned/0", objective: "dark-beyond.complete", requiresCompletion: true, kind: 39105, completedValues: [8]int32{1}, successorKind: 39106, successorHash: 2905391641},
		{name: "story/coming-war", activity: "coming-war", wrongActivity: "foreign", hash: 0x8c78c021, wrongHash: 0, commandID: "earned/0", objective: "coming-war.complete", requiresCompletion: true, kind: 38913, completedValues: [8]int32{1}, successorKind: 38914, successorHash: 1392201709},
		{name: "story/a-strangers-call", activity: "a-strangers-call", wrongActivity: "foreign", hash: 0xcaa57e48, wrongHash: 0, commandID: "earned/0", objective: "a-strangers-call.complete", requiresCompletion: true, kind: 39132, completedValues: [8]int32{1}, successorKind: 39133, successorHash: 4123137946},

		// Ordinary strike completions
		{name: "strike/sunless-cell", activity: "sunless-cell", wrongActivity: "foreign", hash: 0x920d685b, wrongHash: 0, commandID: "finish/0", objective: "sunless.complete", requiresCompletion: true, kind: 39066, completedValues: [8]int32{1}, successorKind: 39067, successorHash: 49392834},
		{name: "strike/shield-brothers", activity: "shield-brothers", wrongActivity: "foreign", hash: 0xbdbb8a41, wrongHash: 0, commandID: "finish/0", objective: "shield.complete", requiresCompletion: true, kind: 39060, completedValues: [8]int32{1}, successorKind: 39061, successorHash: 1722579380},
		{name: "strike/fallen-saber", activity: "fallen-saber", wrongActivity: "foreign", hash: 0x020bca3c, wrongHash: 0, commandID: "finish/0", objective: "saber.complete", requiresCompletion: true, kind: 39069, completedValues: [8]int32{1}, successorKind: 39070, successorHash: 3132582128},

		// Blighted Chalice strike variants
		{name: "chalice/75aaf5c8", activity: "blighted-chalice", wrongActivity: "summoning-pits", hash: 0x75aaf5c8, wrongHash: 0x91d7a4c7, commandID: "malok-death/0", objective: "chalice.complete", requiresCompletion: true, kind: 39320, completedValues: [8]int32{1}, successorKind: 39321, successorHash: 3424836619, otherQuestKind: 39069},
		{name: "chalice/7b8b5941", activity: "blighted-chalice", wrongActivity: "summoning-pits", hash: 0x7b8b5941, wrongHash: 0x91d7a4c7, commandID: "malok-death/0", objective: "chalice.complete", requiresCompletion: true, kind: 39320, completedValues: [8]int32{1}, successorKind: 39321, successorHash: 3424836619, otherQuestKind: 39069},
		{name: "chalice/78882a7c", activity: "blighted-chalice", wrongActivity: "summoning-pits", hash: 0x78882a7c, wrongHash: 0x91d7a4c7, commandID: "malok-death/0", objective: "chalice.complete", requiresCompletion: true, kind: 39320, completedValues: [8]int32{1}, successorKind: 39321, successorHash: 3424836619, otherQuestKind: 39069},
		{name: "chalice/acb681d8", activity: "blighted-chalice", wrongActivity: "summoning-pits", hash: 0xacb681d8, wrongHash: 0x91d7a4c7, commandID: "malok-death/0", objective: "chalice.complete", requiresCompletion: true, kind: 39320, completedValues: [8]int32{1}, successorKind: 39321, successorHash: 3424836619, otherQuestKind: 39069},

		// Special quest strike variants (Sleeper SABER, Sunless Cell sword, Undying Mind Morgath)
		{name: "sleeper/fallen-saber", activity: "fallen-saber", wrongActivity: "will-of-crota", hash: 0x31a01db8, wrongHash: 0x020bca3c, commandID: "final-death/0", objective: "saber.sleeper", requiresCompletion: true, kind: 39031, completedValues: [8]int32{1}, successorKind: 39032, successorHash: 3989739295, rewardKinds: []uint16{37374}, otherQuestKind: 39069},
		{name: "sunless/arc-sword", activity: "sunless-cell", wrongActivity: "foreign", hash: 0x8529c59a, wrongHash: 0x920d685b, commandID: "darkblade-kill/0", objective: "sunless.arc", requiresCompletion: false, kind: 38716, completedValues: [8]int32{1, 1}, successorKind: 38717, successorHash: 2055602672, alternateObjective: "sunless.void"},
		{name: "undying/morgath", activity: "undying-mind-taken", wrongActivity: "foreign", hash: 0xf9988d64, wrongHash: 0x030ef564, commandID: "morgath-terminal/0", objective: "undying.morgath", requiresCompletion: false, kind: 38955, completedValues: [8]int32{1}, successorKind: 38956, successorHash: 2487097444},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			store, account, character, _ := missionQuestStore(t)
			_, _, questKey, _ := rewardQuest(t, store, tc.kind)
			initializeMissionQuest(t, store, character, questKey, tc.kind)
			var otherKey string
			if tc.otherQuestKind != 0 {
				_, _, otherKey, _ = rewardQuest(t, store, tc.otherQuestKind)
				initializeMissionQuest(t, store, character, otherKey, tc.otherQuestKind)
			}
			beforeCharacter, err := store.Character(t.Context(), character)
			if err != nil {
				t.Fatal(err)
			}
			xp := missionQuestXP(t, store, character)
			var itemCount int
			if err := store.db.QueryRowContext(t.Context(), `SELECT count(*) FROM items WHERE character_id=?`, character).Scan(&itemCount); err != nil {
				t.Fatal(err)
			}

			command := game.Command{ID: tc.commandID, Type: "strike.quest.credit", Objective: tc.objective}
			type rejectionCase struct {
				id, activity string
				hash         uint32
				completed    bool
				pending      bool
			}
			rejections := []rejectionCase{
				{id: "wrong-activity", activity: tc.wrongActivity, hash: tc.hash, completed: true, pending: true},
				{id: "wrong-hash", activity: tc.activity, hash: tc.wrongHash, completed: true, pending: true},
				{id: "missing-outbox", activity: tc.activity, hash: tc.hash, completed: true, pending: false},
			}
			if tc.requiresCompletion {
				rejections = append(rejections, rejectionCase{id: "unfinished", activity: tc.activity, hash: tc.hash, completed: false, pending: true})
			}

			for _, rej := range rejections {
				var cmds []game.Command
				if rej.pending {
					cmds = []game.Command{command}
				}
				commitQuestCreditSnapshot(t, store, account, character, rej.id, rej.activity, rej.hash, rej.completed, cmds...)
				if receipt, applied, err := store.ApplyStrikeQuestCredit(t.Context(), account, character, rej.id, command); err == nil || applied {
					t.Fatalf("rejection %s accepted: %+v %v", rej.id, receipt, applied)
				}
			}

			// Valid snapshot: foreign account must still be rejected.
			commitQuestCreditSnapshot(t, store, account, character, "earned", tc.activity, tc.hash, true, command)
			if _, _, err := store.ApplyStrikeQuestCredit(t.Context(), "foreign-account", character, "earned", command); err == nil {
				t.Fatal("foreign account received quest credit")
			}

			receipt, applied, err := store.ApplyStrikeQuestCredit(t.Context(), account, character, "earned", command)
			if err != nil || !applied || !reflect.DeepEqual(receipt.RuntimeKeys, []string{questKey}) {
				t.Fatalf("valid credit failed: receipt=%+v applied=%v err=%v", receipt, applied, err)
			}

			beforeClaim := assertQuestStepAdvanced(t, store, character, questKey, tc.kind, tc.completedValues, tc.successorKind, tc.successorHash, tc.rewardKinds...)
			beforeStates, err := store.ListQuestProgress(t.Context(), character)
			if err != nil {
				t.Fatal(err)
			}

			// Idempotent retry must leave quest progress and receipts unchanged.
			if _, applied, err := store.ApplyStrikeQuestCredit(t.Context(), account, character, "earned", command); err != nil || applied {
				t.Fatalf("retry reapplied credit: applied=%v err=%v", applied, err)
			}
			afterStates, err := store.ListQuestProgress(t.Context(), character)
			afterClaim := assertQuestStepAdvanced(t, store, character, questKey, tc.kind, tc.completedValues, tc.successorKind, tc.successorHash, tc.rewardKinds...)
			if err != nil || !reflect.DeepEqual(beforeStates, afterStates) || !reflect.DeepEqual(beforeClaim, afterClaim) {
				t.Fatal("retry altered quest state or claim receipt")
			}

			if tc.alternateObjective != "" {
				alt := command
				alt.Objective = tc.alternateObjective
				if _, _, err := store.ApplyStrikeQuestCredit(t.Context(), account, character, "earned", alt); err == nil {
					t.Fatal("receipt accepted a different objective under the same command ID")
				}
			}

			if otherKey != "" {
				for _, state := range afterStates {
					if state.RuntimeKeyHex != beforeClaim.SuccessorKey && (state.RuntimeKeyHex != otherKey || state.Values != [8]int32{} || state.ObjectivesComplete) {
						t.Fatalf("unrelated quest changed: %+v", state)
					}
				}
			}

			var afterCount int
			if err := store.db.QueryRowContext(t.Context(), `SELECT count(*) FROM items WHERE character_id=?`, character).Scan(&afterCount); err != nil || afterCount != itemCount+len(tc.rewardKinds) {
				t.Fatalf("item count changed unexpectedly: before=%d after=%d wantDelta=%d err=%v", itemCount, afterCount, len(tc.rewardKinds), err)
			}
			if !reflect.DeepEqual(xp, missionQuestXP(t, store, character)) {
				t.Fatal("quest credit transition modified XP")
			}
			assertQuestCreditPreservesCharacter(t, store, beforeCharacter)
		})
	}
}

func TestEmptyQuestCreditReceiptDoesNotCreditLaterAcquisition(t *testing.T) {
	cases := []struct {
		name, activity, commandID, objective string
		hash                                 uint32
		lateKind                             uint16
		wrongInitialKind                     uint16
	}{
		{name: "chalice", activity: "blighted-chalice", hash: 0x78882a7c, commandID: "malok-death/0", objective: "chalice.complete", lateKind: 39320},
		{name: "sleeper", activity: "fallen-saber", hash: 0x31a01db8, commandID: "final-death/0", objective: "saber.sleeper", lateKind: 39031, wrongInitialKind: 39032},
		{name: "dark-beyond", activity: "dark-beyond", hash: 0xdd37b124, commandID: "earned/0", objective: "dark-beyond.complete", lateKind: 39105},
		{name: "queens-ransom", activity: "queens-ransom", hash: 0x60391bdf, commandID: "earned/0", objective: "queens-ransom.complete", lateKind: 39128},
		{name: "sunless-solar", activity: "sunless-cell", hash: 0x8529c59a, commandID: "darkblade-kill/0", objective: "sunless.solar", lateKind: 38723},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			store, account, character, _ := missionQuestStore(t)
			var wrongKey string
			if tc.wrongInitialKind != 0 {
				_, _, wrongKey, _ = rewardQuest(t, store, tc.wrongInitialKind)
				initializeMissionQuest(t, store, character, wrongKey, tc.wrongInitialKind)
			}
			command := game.Command{ID: tc.commandID, Type: "strike.quest.credit", Objective: tc.objective}
			commitQuestCreditSnapshot(t, store, account, character, "unowned", tc.activity, tc.hash, true, command)

			receipt, applied, err := store.ApplyStrikeQuestCredit(t.Context(), account, character, "unowned", command)
			if err != nil || !applied || len(receipt.RuntimeKeys) != 0 {
				t.Fatalf("empty applicability decision failed: %+v applied=%v err=%v", receipt, applied, err)
			}

			if wrongKey != "" {
				if _, err := store.ReplaceDebugItem(t.Context(), character, wrongKey, nil); err != nil {
					t.Fatal(err)
				}
			}
			_, _, key, _ := rewardQuest(t, store, tc.lateKind)
			initializeMissionQuest(t, store, character, key, tc.lateKind)

			if _, applied, err := store.ApplyStrikeQuestCredit(t.Context(), account, character, "unowned", command); err != nil || applied {
				t.Fatalf("retry credited late acquisition: applied=%v err=%v", applied, err)
			}
			states, err := store.ListQuestProgress(t.Context(), character)
			if err != nil || len(states) != 1 || states[0].RuntimeKeyHex != key || states[0].Values != [8]int32{} || states[0].ObjectivesComplete {
				t.Fatalf("late quest acquisition modified: %+v err=%v", states, err)
			}
		})
	}
}

func TestShieldQuestCreditsEachBrotherAndScopesCommandToInstance(t *testing.T) {
	t.Run("credits each brother independently", func(t *testing.T) {
		store, account, character, _ := missionQuestStore(t)
		_, _, key, _ := rewardQuest(t, store, 38986)
		initializeMissionQuest(t, store, character, key, 38986)
		melee := game.Command{ID: "melee-kill/0", Type: "strike.quest.credit", Objective: "shield.valus-mauual"}
		mortar := game.Command{ID: "mortar-kill/0", Type: "strike.quest.credit", Objective: "shield.valus-tluurn"}
		commitQuestCreditSnapshot(t, store, account, character, "brothers", "shield-brothers", 0xd51e1dca, false, melee, mortar)

		for i, command := range []game.Command{melee, melee, mortar} {
			_, applied, err := store.ApplyStrikeQuestCredit(context.Background(), account, character, "brothers", command)
			if err != nil || applied != (i != 1) {
				t.Fatalf("credit %d: applied=%v err=%v", i, applied, err)
			}
			if i == 2 {
				assertQuestStepAdvanced(t, store, character, key, 38986, [8]int32{1, 1}, 38987, 1075814377)
				continue
			}
			states, err := store.ListQuestProgress(t.Context(), character)
			if err != nil || len(states) != 1 || states[0].RuntimeKeyHex != key || states[0].Values != [8]int32{1, 0} || states[0].ObjectivesComplete {
				t.Fatalf("progress %d: %+v %v", i, states, err)
			}
			claims, err := store.ListQuestRewardClaims(t.Context(), character)
			if err != nil || len(claims) != 0 {
				t.Fatal("first brother retired the quest before both objectives completed", claims, err)
			}
		}
		before, err := store.ListQuestProgress(t.Context(), character)
		if err != nil || len(before) != 1 {
			t.Fatal("unexpected successor state", before, err)
		}
		beforeClaim := assertQuestStepAdvanced(t, store, character, key, 38986, [8]int32{1, 1}, 38987, 1075814377)
		for _, command := range []game.Command{melee, mortar} {
			if _, applied, err := store.ApplyStrikeQuestCredit(t.Context(), account, character, "brothers", command); err != nil || applied {
				t.Fatal("brother retry repeated a retired-step award", applied, err)
			}
		}
		after, err := store.ListQuestProgress(t.Context(), character)
		afterClaim := assertQuestStepAdvanced(t, store, character, key, 38986, [8]int32{1, 1}, 38987, 1075814377)
		if err != nil || !reflect.DeepEqual(before, after) || !reflect.DeepEqual(beforeClaim, afterClaim) {
			t.Fatal("brother retry changed the successor or completed receipt", err)
		}
	})

	t.Run("command identity is scoped to activity instance", func(t *testing.T) {
		store, account, character, _ := missionQuestStore(t)
		_, _, key, _ := rewardQuest(t, store, 38986)
		initializeMissionQuest(t, store, character, key, 38986)
		for _, trial := range []struct{ instance, credit string }{
			{"first-run", "shield.valus-mauual"},
			{"second-run", "shield.valus-tluurn"},
		} {
			command := game.Command{ID: "terminal/0", Type: "strike.quest.credit", Objective: trial.credit}
			commitQuestCreditSnapshot(t, store, account, character, trial.instance, "shield-brothers", 0xd51e1dca, false, command)
			if _, applied, err := store.ApplyStrikeQuestCredit(t.Context(), account, character, trial.instance, command); err != nil || !applied {
				t.Fatalf("%s credit: applied=%v error=%v", trial.instance, applied, err)
			}
		}
		assertQuestStepAdvanced(t, store, character, key, 38986, [8]int32{1, 1}, 38987, 1075814377)
	})
}

func TestSleeperFrameRedemptionRequiresOwnedFrameAndSurvivesReconnect(t *testing.T) {
	store, account, character, path := missionQuestStore(t)
	_, _, questKey, _ := rewardQuest(t, store, 39032)
	initializeMissionQuest(t, store, character, questKey, 39032)

	request := QuestVendorActionRequest{AccountID: account, CharacterID: character, RequestID: "missing-frame", Vendor: 25, Event: 9, Action: 0, Sale: 244}
	if _, _, err := store.ApplyQuestVendorActionRequest(t.Context(), request); err == nil {
		t.Fatal("final vendor turn-in accepted a missing frame")
	}

	frame := grantRelicFixture(t, store, account, character, 37374)
	if _, _, err := store.ApplyQuestVendorActionRequest(t.Context(), request); err == nil {
		t.Fatal("rejected original request gained later frame ownership")
	}

	wrongVendor := request
	wrongVendor.RequestID, wrongVendor.Vendor = "wrong-npc", 24
	if _, _, err := store.ApplyQuestVendorActionRequest(t.Context(), wrongVendor); err == nil {
		t.Fatal("another vendor redeemed the Sleeper frame")
	}

	request.RequestID = "owned-frame"
	receipt, applied, err := store.ApplyQuestVendorActionRequest(t.Context(), request)
	if err != nil || !applied || len(receipt.GrantedKeys) != 1 {
		t.Fatalf("owned frame did not redeem: %+v applied=%v err=%v", receipt, applied, err)
	}
	weapon, err := store.ItemByRuntimeKey(t.Context(), receipt.GrantedKeys[0])
	if err != nil || weapon.RawBAPKind != 37842 || weapon.PowerLevel != 49 {
		t.Fatalf("wrong Sleeper reward or creation level: %+v err=%v", weapon, err)
	}
	if _, err := store.ItemByRuntimeKey(t.Context(), frame); err == nil {
		t.Fatal("redeemed frame remains owned")
	}

	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := openBackendStore(t, t.Context(), path, "")
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()

	for _, requestID := range []string{"owned-frame", "new-session/new-context"} {
		request.RequestID = requestID
		replay, applied, err := reopened.ApplyQuestVendorActionRequest(t.Context(), request)
		if err != nil || applied || !reflect.DeepEqual(receipt, replay) {
			t.Fatalf("reconnect repeated final reward (%s): %+v applied=%v err=%v", requestID, replay, applied, err)
		}
	}
	var count int
	if err := reopened.db.QueryRowContext(t.Context(), `SELECT count(*) FROM items WHERE character_id=? AND raw_bap_kind=37842`, character).Scan(&count); err != nil || count != 1 {
		t.Fatalf("final turn-in did not retain exactly one Sleeper: count=%d err=%v", count, err)
	}
}

// Successor kinds and hashes in these tests are fixed from the installed parent
// step arrays in captures/ps3/analysis/20260912-quest-rules/catalog.json. They
// intentionally do not derive expectations from the runtime transition policy.
func assertQuestStepAdvanced(t *testing.T, store *Store, character, oldKey string, oldKind uint16, completedValues [8]int32, successorKind uint16, successorHash uint32, rewardKinds ...uint16) QuestRewardClaim {
	t.Helper()
	claims, err := store.ListQuestRewardClaims(t.Context(), character)
	if err != nil || len(claims) != 1 {
		t.Fatalf("expected one completed-step receipt: %+v error=%v", claims, err)
	}
	claim := claims[0]
	completed := claim.CompletedProgress
	if claim.CharacterID != character || claim.RuntimeKeyHex != oldKey || completed.RuntimeKeyHex != oldKey || completed.CharacterID != character {
		t.Fatalf("completed-step receipt has the wrong owner or instance: %+v", claim)
	}
	if completed.Definition.RawKind != oldKind || claim.StepHash != completed.Definition.PublicHash || completed.Values != completedValues || !completed.ObjectivesComplete {
		t.Fatalf("completed-step receipt lost the earned objective snapshot: %+v", claim)
	}
	if claim.SuccessorKey == "" || claim.SuccessorKey == oldKey || !reflect.DeepEqual(claim.RetiredKeys, []string{oldKey}) {
		t.Fatalf("transition retired an unexpected item or omitted its successor: %+v", claim)
	}
	if claim.Marks != 0 || len(claim.GrantedItems) != len(rewardKinds) || len(claim.Acquisitions) != 0 {
		t.Fatalf("transition granted an unexpected reward: %+v", claim)
	}
	for index, kind := range rewardKinds {
		item, err := store.ItemByRuntimeKey(t.Context(), claim.GrantedItems[index])
		if err != nil || item.RawBAPKind != int(kind) || item.CharacterID != character {
			t.Fatal("transition granted the wrong reward", item, err)
		}
	}
	if len(claim.ProgressRequests) == 0 || claim.DefinitionVersion == "" {
		t.Fatalf("transition omitted durable request or definition provenance: %+v", claim)
	}
	if _, err := store.ItemByRuntimeKey(t.Context(), oldKey); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("completed quest item remains: error=%v", err)
	}
	item, err := store.ItemByRuntimeKey(t.Context(), claim.SuccessorKey)
	if err != nil || item.CharacterID != character || item.RawBAPKind != int(successorKind) || item.PublicHash != int64(successorHash) {
		t.Fatalf("wrong successor item: %+v error=%v", item, err)
	}
	states, err := store.ListQuestProgress(t.Context(), character)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, state := range states {
		if state.RuntimeKeyHex == oldKey {
			t.Fatal("retired quest counter remains active", state)
		}
		if state.RuntimeKeyHex == claim.SuccessorKey {
			found = true
			if state.Definition.RawKind != successorKind || state.Definition.PublicHash != successorHash || state.Values != [8]int32{} || state.Revision != 1 || state.ObjectivesComplete {
				t.Fatal("successor did not begin with fresh objective counters", state)
			}
		}
	}
	if !found {
		t.Fatal("successor has no persisted objective state", claim)
	}
	return claim
}

func assertQuestCreditPreservesCharacter(t *testing.T, store *Store, before Character) {
	t.Helper()
	after, err := store.Character(t.Context(), before.ID)
	if err != nil {
		t.Fatal(err)
	}
	var beforeProfile, afterProfile map[string]any
	if err := json.Unmarshal([]byte(before.ProgressionJSON), &beforeProfile); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(after.ProgressionJSON), &afterProfile); err != nil {
		t.Fatal(err)
	}
	// Source-qualified parent stage publication is allowed. All other character
	// progression and appearance must survive the quest item replacement.
	delete(beforeProfile, investment.NativeValuesProgressionKey)
	delete(afterProfile, investment.NativeValuesProgressionKey)
	if !reflect.DeepEqual(beforeProfile, afterProfile) {
		t.Fatal("quest transition changed unrelated character progression")
	}
	before.ProgressionJSON, after.ProgressionJSON = "", ""
	if before != after {
		t.Fatal("quest transition changed character metadata", before, after)
	}
}
