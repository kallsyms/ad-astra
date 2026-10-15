package db

import (
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestHungerPangsCreditRequiresOwnedQuestExactHashAndOutbox(t *testing.T) {
	store, account, character, _ := missionQuestStore(t)
	_, _, key, _ := rewardQuest(t, store, 38955)
	initializeMissionQuest(t, store, character, key, 38955)
	command := game.Command{ID: "morgath-terminal/0", Type: "strike.quest.credit", Objective: "undying.morgath"}
	pendingStrikeQuest(t, store, account, character, "ordinary", "undying-mind-taken", 0x030ef564, command)
	pendingStrikeQuest(t, store, account, character, "missing-outbox", "undying-mind-taken", 0xf9988d64)
	pendingStrikeQuest(t, store, account, character, "hunger", "undying-mind-taken", 0xf9988d64, command)
	for _, instance := range []string{"ordinary", "missing-outbox"} {
		if _, _, err := store.ApplyStrikeQuestCredit(t.Context(), account, character, instance, command); err == nil {
			t.Fatalf("accepted %s", instance)
		}
	}
	if _, _, err := store.ApplyStrikeQuestCredit(t.Context(), "foreign-account", character, "hunger", command); err == nil {
		t.Fatal("credited a foreign selected character")
	}
	xp := missionQuestXP(t, store, character)
	receipt, applied, err := store.ApplyStrikeQuestCredit(t.Context(), account, character, "hunger", command)
	if err != nil || !applied || !reflect.DeepEqual(receipt.RuntimeKeys, []string{key}) {
		t.Fatalf("credit: %+v applied=%v error=%v", receipt, applied, err)
	}
	beforeClaim := assertQuestStepAdvanced(t, store, character, key, 38955, [8]int32{1}, 38956, 2487097444)
	before, err := store.ListQuestProgress(t.Context(), character)
	if err != nil || len(before) != 1 {
		t.Fatal("unexpected successor state", before, err)
	}
	if _, applied, err := store.ApplyStrikeQuestCredit(t.Context(), account, character, "hunger", command); err != nil || applied {
		t.Fatalf("replay: applied=%v error=%v", applied, err)
	}
	states, err := store.ListQuestProgress(t.Context(), character)
	afterClaim := assertQuestStepAdvanced(t, store, character, key, 38955, [8]int32{1}, 38956, 2487097444)
	if err != nil || !reflect.DeepEqual(states, before) || !reflect.DeepEqual(beforeClaim, afterClaim) || !reflect.DeepEqual(xp, missionQuestXP(t, store, character)) {
		t.Fatal("receipt replay changed the successor, completed receipt or XP")
	}
}
