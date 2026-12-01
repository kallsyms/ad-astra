package db

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func insertROIRaidQuestFixture(t *testing.T, store *Store, account, character string) {
	t.Helper()
	step, parent, exists := investment.QuestChainStepByKind(0xa301)
	if !exists || parent != investment.ROIRaidQuestHash {
		t.Fatal("installed raid quest step is unavailable")
	}
	tx, err := store.db.BeginTx(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	if _, err := insertQuestStepTx(t.Context(), tx, account, character, step, parent, "2026-12-01T00:00:00Z"); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
}

func TestROIRaidQuestRequiresThreeSeparatePersistedEncounterCreditsAndOriginalShiroAction(t *testing.T) {
	store, account, character, _ := freshQuestCharacterStore(t)
	insertROIRaidQuestFixture(t, store, account, character)
	for ordinal, name := range []string{"roi-raid.vosik", "roi-raid.siege", "roi-raid.aksis"} {
		command := game.Command{ID: fmt.Sprintf("native-earned-%d", ordinal), Type: "strike.quest.credit", Objective: name}
		instance := fmt.Sprintf("raid-encounter-%d", ordinal)
		commitQuestCreditSnapshot(t, store, account, character, instance, "wrath-of-the-machine", 260765522, ordinal == 2, command)
		receipt, applied, err := store.ApplyStrikeQuestCredit(t.Context(), account, character, instance, command)
		if err != nil || !applied || len(receipt.RuntimeKeys) != 1 {
			t.Fatal("earned encounter credit failed", receipt, applied, err)
		}
		if retry, applied, err := store.ApplyStrikeQuestCredit(t.Context(), account, character, instance, command); err != nil || applied || !reflect.DeepEqual(retry, receipt) {
			t.Fatal("encounter replay changed its owned-step decision", retry, applied, err)
		}
		states, err := store.ListQuestProgress(t.Context(), character)
		if err != nil {
			t.Fatal(err)
		}
		if ordinal < 2 {
			state := findQuestProgressKind(t, states, 0xa301)
			for index := range 3 {
				want := int32(0)
				if index <= ordinal {
					want = 1
				}
				if state.Values[index] != want {
					t.Fatal("one encounter filled a different authored objective", state.Values)
				}
			}
			if len(receipt.Claims) != 0 {
				t.Fatal("partial quest granted the Shiro successor")
			}
		} else {
			findQuestProgressKind(t, states, 0xa302)
			if len(receipt.Claims) != 1 || receipt.Claims[0].SuccessorKey == "" {
				t.Fatal("three earned encounters did not grant the original successor", receipt)
			}
			item, err := store.ItemByRuntimeKey(t.Context(), receipt.Claims[0].SuccessorKey)
			if err != nil || item.PublicHash != 3672764486 {
				t.Fatal("encounter completion selected a different successor", item, err)
			}
		}
	}
	request := QuestVendorActionRequest{AccountID: account, CharacterID: character, RequestID: "native-shiro-raid-final", Vendor: 120, Event: 5, Action: 0, Sale: -1}
	wrong := request
	wrong.Event++
	if _, _, err := store.ApplyQuestVendorActionRequest(t.Context(), wrong); err == nil {
		t.Fatal("different NPC action consumed the raid hand-in")
	}
	receipt, applied, err := store.ApplyQuestVendorActionRequest(t.Context(), request)
	if err != nil || !applied || len(receipt.Claims) != 1 {
		t.Fatal("original Shiro action failed", receipt, applied, err)
	}
	if retry, applied, err := store.ApplyQuestVendorActionRequest(t.Context(), request); err != nil || applied || !reflect.DeepEqual(retry, receipt) {
		t.Fatal("Shiro replay changed its reward receipt", retry, applied, err)
	}
	items, err := store.ItemsForCharacter(t.Context(), character)
	if err != nil {
		t.Fatal(err)
	}
	keys := 0
	for _, item := range items {
		if item.PublicHash == 3815757277 {
			if item.RawBAPKind != 0xa10f {
				t.Fatal("native item index was persisted as a canonical server kind")
			}
			keys += item.StackCount
		}
		if item.PublicHash == 3224304722 {
			t.Fatal("hand-in granted the display material")
		}
	}
	if keys != 2 {
		t.Fatalf("original hand-in delivered %d actual keys, want2", keys)
	}
}

func TestROIRaidQuestEmptyReceiptCannotCreditLaterAcquisition(t *testing.T) {
	store, account, character, _ := freshQuestCharacterStore(t)
	command := game.Command{ID: "native-vosik-life", Type: "strike.quest.credit", Objective: "roi-raid.vosik"}
	commitQuestCreditSnapshot(t, store, account, character, "raid-unowned", "wrath-of-the-machine", 260765522, false, command)
	receipt, applied, err := store.ApplyStrikeQuestCredit(t.Context(), account, character, "raid-unowned", command)
	if err != nil || !applied || len(receipt.RuntimeKeys) != 0 {
		t.Fatal("empty raid credit was not frozen", receipt, applied, err)
	}
	insertROIRaidQuestFixture(t, store, account, character)
	if _, applied, err := store.ApplyStrikeQuestCredit(t.Context(), account, character, "raid-unowned", command); err != nil || applied {
		t.Fatal("retry acquired a newly owned quest", applied, err)
	}
	states, err := store.ListQuestProgress(t.Context(), character)
	if err != nil || findQuestProgressKind(t, states, 0xa301).Values != ([8]int32{}) {
		t.Fatal("late acquisition inherited old encounter credit", states, err)
	}
	for _, hash := range []uint32{1387993552, 430160982, 3356249023} {
		id := fmt.Sprintf("unsupported-raid-%d", hash)
		commitQuestCreditSnapshot(t, store, account, character, id, "wrath-of-the-machine", hash, true, command)
		if _, applied, err := store.ApplyStrikeQuestCredit(t.Context(), account, character, id, command); err == nil || applied {
			t.Fatal("normal-only raid policy admitted a heroic or390 identity", hash)
		}
	}
}
