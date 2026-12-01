package db

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func TestROIWretchedEyeOrdinaryReplayAndOwnedQuestCompletion(t *testing.T) {
	for _, owned := range []bool{false, true} {
		t.Run(fmt.Sprint(owned), func(t *testing.T) {
			store, account, cid, _ := freshQuestCharacterStore(t)
			if owned {
				// An already-owned earned/imported strike step is a starting
				// fixture. This does not claim Bad Blood gameplay or acquisition.
				step, parent, known := investment.QuestChainStepByKind(0xa202)
				if !known || parent != investment.ROIKovikQuestHash {
					t.Fatal("installed Wretched Eye step missing")
				}
				tx, err := store.db.BeginTx(t.Context(), nil)
				if err != nil {
					t.Fatal(err)
				}
				if _, err := insertQuestStepTx(t.Context(), tx, account, cid, step, parent, "2026-12-01T00:00:00Z"); err != nil {
					tx.Rollback()
					t.Fatal(err)
				}
				if err := tx.Commit(); err != nil {
					t.Fatal(err)
				}
			}
			roiQuestInstance(t, store, account, cid, "wretched-eye-terminal", "wretched-eye", 3101766066, true)
			award := ActivityAward{InstanceID: "wretched-eye-terminal", EventID: "mission-complete", AccountID: account, CharacterID: cid,
				CompletionCommandID: "wretched-eye.complete/current-life-kovik-terminal"}
			receipt, applied, err := store.ApplyActivityAward(t.Context(), award)
			if err != nil || !applied || receipt.ActivityHash != 3101766066 || receipt.QuestChanges == nil || len(receipt.QuestChanges.Claims) != boolCount(owned) {
				t.Fatal("ordinary strike results depended on owning its separate quest", receipt, applied, err)
			}
			if owned {
				claim := receipt.QuestChanges.Claims[0]
				item, err := store.ItemByRuntimeKey(t.Context(), claim.SuccessorKey)
				if err != nil || claim.StepHash != 16529350 || item.PublicHash != 2783272737 || item.RawBAPKind != 0xa203 {
					t.Fatal("Kovik terminal skipped or duplicated its Shiro successor", claim, item, err)
				}
			}
			if retry, applied, err := store.ApplyActivityAward(t.Context(), award); err != nil || applied || !reflect.DeepEqual(retry, receipt) {
				t.Fatal("strike replay duplicated quest progression", retry, applied, err)
			}
		})
	}
}
