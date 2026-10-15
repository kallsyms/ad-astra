package db

import (
	"fmt"
	"reflect"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func readRelicHistory(t *testing.T, store *Store, cid string, runtime uint16) uint8 {
	t.Helper()
	character, err := store.Character(t.Context(), cid)
	if err != nil {
		t.Fatal(err)
	}
	history, err := investment.StoredCharacterHistory(character.ProgressionJSON)
	if err != nil {
		t.Fatal(err)
	}
	flag, err := relicHistoryFlag(runtime)
	if err != nil {
		t.Fatal(err)
	}
	return history[flag.SourceSlot]
}

func TestDvalinTurnInsConsumeOwnedRelicsOnceAndUnlockOnlyAfterAllFour(t *testing.T) {
	store, account, cid, _ := freshQuestCharacterStore(t)
	before := weeklyProgressionValues(t, store, cid, 27)
	// Independent installed action tuples in retail relic order.
	for i, row := range []struct {
		kind        uint16
		event, sale int
	}{{37353, 16, 240}, {37355, 1, 241}, {37357, 2, 242}, {37359, 3, 243}} {
		request := QuestVendorActionRequest{AccountID: account, CharacterID: cid, Vendor: 25, Event: row.event, Sale: row.sale, RequestID: fmt.Sprint("missing/", i)}
		if _, _, err := store.ApplyQuestVendorActionRequest(t.Context(), request); err == nil {
			t.Fatal("unowned turn-in accepted")
		}
		key := grantRelicFixture(t, store, account, cid, row.kind)
		if _, _, err := store.ApplyQuestVendorActionRequest(t.Context(), request); err == nil {
			t.Fatal("rejected request gained later ownership")
		}
		request.RequestID = fmt.Sprint("owned/", i)
		receipt, applied, err := store.ApplyQuestVendorActionRequest(t.Context(), request)
		if err != nil || !applied || !reflect.DeepEqual(receipt.RetiredKeys, []string{key}) || len(receipt.GrantedKeys) != 0 {
			t.Fatal("wrong hand-in", receipt, applied, err)
		}
		request.RequestID = fmt.Sprint("retry-alias/", i)
		replay, applied, err := store.ApplyQuestVendorActionRequest(t.Context(), request)
		if err != nil || applied || !reflect.DeepEqual(receipt, replay) {
			t.Fatal("turn-in repeated rep or item mutation", replay, applied, err)
		}
		if (readRelicHistory(t, store, cid, 4803) == 3) != (i == 3) {
			t.Fatal("Firewall availability does not match four hand-ins")
		}
	}
	after := weeklyProgressionValues(t, store, cid, 27)
	if after[0]-before[0] != 800 {
		t.Fatal("four relics did not give800 Gunsmith reputation", before, after)
	}
}

func TestReassembledCoreWaitsUntilNextResetAndReconcilesIdempotently(t *testing.T) {
	store, account, cid, _ := freshQuestCharacterStore(t)
	grantRelicFixture(t, store, account, cid, 37372)
	request := QuestVendorActionRequest{AccountID: account, CharacterID: cid, Vendor: 25, Event: 4, Sale: 245, RequestID: "core"}
	at := time.Date(2026, 10, 15, 9, 0, 0, 0, time.UTC)
	tx, err := store.db.BeginTx(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	character, err := lockQuestCharacterTx(t.Context(), tx, account, cid)
	if err != nil {
		t.Fatal(err)
	}
	policy, _ := investment.RelicTurnInFor(25, 4, 0, 245)
	decision, applied, err := applyRelicTurnInTx(t.Context(), tx, request, character, policy, at)
	if err != nil || !applied || decision.Rejection != "" {
		t.Fatal(decision, applied, err)
	}
	if err = tx.Commit(); err != nil {
		t.Fatal(err)
	}
	if readRelicHistory(t, store, cid, 5080) == 3 {
		t.Fatal("core immediately unlocked final quest")
	}
	for _, trial := range []struct {
		at      time.Time
		changed bool
	}{{at.Add(24*time.Hour - time.Millisecond), false}, {at.Add(24 * time.Hour), true}, {at.Add(25 * time.Hour), false}} {
		tx, err := store.db.BeginTx(t.Context(), nil)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = lockQuestCharacterTx(t.Context(), tx, account, cid); err != nil {
			t.Fatal(err)
		}
		changed, err := reconcileRelicUnlocksTx(t.Context(), tx, account, cid, trial.at)
		if err != nil || changed != trial.changed {
			t.Fatal("wrong reset boundary", changed, err)
		}
		if err = tx.Commit(); err != nil {
			t.Fatal(err)
		}
	}
	if readRelicHistory(t, store, cid, 5080) != 3 {
		t.Fatal("reset did not expose Banshee's quest")
	}
}
