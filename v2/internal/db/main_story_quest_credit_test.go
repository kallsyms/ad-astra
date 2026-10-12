package db

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestMainStoryQuestCreditRequiresOwnedCompletedOrdinaryMission(t *testing.T) {
	for _, trial := range []struct {
		Activity, Command string
		Hash              uint32
		Kind              uint16
	}{
		{"scourge-of-winter", "scourge-of-winter.complete", 0xcaa57e4f, 39114},
		{"sword-crota", "sword-crota.complete", 0xdd37b121, 39081},
		{"worlds-grave", "worlds-grave.complete", 0xdd37b126, 39107},
		{"dark-beyond", "dark-beyond.complete", 0xdd37b124, 39105},
		{"coming-war", "coming-war.complete", 0x8c78c021, 38913},
		{"a-strangers-call", "a-strangers-call.complete", 0xcaa57e48, 39132},
	} {
		t.Run(trial.Activity, func(t *testing.T) {
			store, account, character, _ := missionQuestStore(t)
			_, _, questKey, _ := rewardQuest(t, store, trial.Kind)
			initializeMissionQuest(t, store, character, questKey, trial.Kind)
			beforeCharacter, err := store.Character(t.Context(), character)
			if err != nil {
				t.Fatal(err)
			}
			xp := missionQuestXP(t, store, character)
			var itemCount int
			if err := store.db.QueryRowContext(t.Context(), `SELECT count(*) FROM items WHERE character_id=?`, character).Scan(&itemCount); err != nil {
				t.Fatal(err)
			}
			command := game.Command{ID: "earned-completion/0", Type: "strike.quest.credit", Objective: trial.Command}
			for _, state := range []struct {
				Name, Activity               string
				Hash                         uint32
				Completed, Pending, Accepted bool
			}{
				{"unfinished", trial.Activity, trial.Hash, false, true, false},
				{"foreign-activity", "foreign", trial.Hash, true, true, false},
				{"foreign-difficulty", trial.Activity, 0, true, true, false},
				{"missing-outbox", trial.Activity, trial.Hash, true, false, false},
				{"earned", trial.Activity, trial.Hash, true, true, true},
			} {
				snapshot := game.Snapshot{ID: state.Name, Owner: account + "/" + character, Activity: state.Activity, ActivityHash: state.Hash, State: map[string]any{"completed": state.Completed}}
				if state.Pending {
					snapshot.Pending = []game.Command{command}
				}
				raw, err := json.Marshal(snapshot)
				if err != nil {
					t.Fatal(err)
				}
				if err := store.CommitGameState(t.Context(), snapshot.ID, 0, raw, []byte(`{}`)); err != nil {
					t.Fatal(err)
				}
				if _, _, err := store.ApplyStrikeQuestCredit(t.Context(), "foreign-account", character, snapshot.ID, command); err == nil {
					t.Fatal("foreign owner received story credit")
				}
				receipt, applied, err := store.ApplyStrikeQuestCredit(t.Context(), account, character, snapshot.ID, command)
				if !state.Accepted {
					if err == nil || applied {
						t.Fatal("unearned story credit accepted", state.Name, receipt)
					}
					continue
				}
				if err != nil || !applied || !reflect.DeepEqual(receipt.RuntimeKeys, []string{questKey}) {
					t.Fatal("earned story objective not credited", receipt, applied, err)
				}
				if _, applied, err := store.ApplyStrikeQuestCredit(t.Context(), account, character, snapshot.ID, command); err != nil || applied {
					t.Fatal("delivery retry repeated story credit", err)
				}
			}
			states, err := store.ListQuestProgress(t.Context(), character)
			if err != nil || len(states) != 1 || states[0].RuntimeKeyHex != questKey || states[0].Values != [8]int32{1} || !states[0].ObjectivesComplete {
				t.Fatal("story objective counter incorrect", states, err)
			}
			var afterCount int
			if err := store.db.QueryRowContext(t.Context(), `SELECT count(*) FROM items WHERE character_id=?`, character).Scan(&afterCount); err != nil || afterCount != itemCount {
				t.Fatal("story objective credit granted an item", err)
			}
			claims, err := store.ListQuestRewardClaims(t.Context(), character)
			afterCharacter, charErr := store.Character(t.Context(), character)
			if err != nil || charErr != nil || len(claims) != 0 || !reflect.DeepEqual(xp, missionQuestXP(t, store, character)) || !reflect.DeepEqual(beforeCharacter, afterCharacter) {
				t.Fatal("story objective inferred XP, successor or reward", err, charErr)
			}
		})
	}
}

func TestMainStoryEmptyCreditDoesNotApplyToLaterQuestAcquisition(t *testing.T) {
	store, account, character, _ := missionQuestStore(t)
	command := game.Command{ID: "earned-completion/0", Type: "strike.quest.credit", Objective: "dark-beyond.complete"}
	snapshot := game.Snapshot{ID: "unowned-story-quest", Owner: account + "/" + character, Activity: "dark-beyond", ActivityHash: 0xdd37b124,
		State: map[string]any{"completed": true}, Pending: []game.Command{command}}
	raw, err := json.Marshal(snapshot)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.CommitGameState(t.Context(), snapshot.ID, 0, raw, []byte(`{}`)); err != nil {
		t.Fatal(err)
	}
	receipt, applied, err := store.ApplyStrikeQuestCredit(t.Context(), account, character, snapshot.ID, command)
	if err != nil || !applied || len(receipt.RuntimeKeys) != 0 {
		t.Fatal("empty quest applicability decision failed", receipt, err)
	}
	_, _, key, _ := rewardQuest(t, store, 39105)
	initializeMissionQuest(t, store, character, key, 39105)
	if _, applied, err := store.ApplyStrikeQuestCredit(t.Context(), account, character, snapshot.ID, command); err != nil || applied {
		t.Fatal("retry invented retrospective quest applicability", err)
	}
	states, err := store.ListQuestProgress(t.Context(), character)
	if err != nil || len(states) != 1 || states[0].Values != [8]int32{} || states[0].ObjectivesComplete {
		t.Fatal("later quest acquisition received old mission credit", states, err)
	}
}
