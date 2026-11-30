package bap

import (
	"context"
	"encoding/hex"
	"errors"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func TestNativeQuestPurchaseDebitsOnceAndRetriesCurrentState(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	store, account, character := newQuestMutationTestStore(t, ctx)
	level, ok := investment.ProgressionByHash(investment.ProgressionCharacterLevel)
	if !ok || len(level.Steps) < 40 {
		t.Fatal("native level rank source missing")
	}
	var xp int32
	for _, amount := range level.Steps[:40] {
		xp += int32(amount)
	}
	if _, err := store.DB().ExecContext(ctx, `INSERT INTO reward_progression_layouts(character_id,entry_count) VALUES(?,?) ON CONFLICT(character_id) DO NOTHING`, character.ID, len(investment.ProgressionDefinitions())); err != nil {
		t.Fatal(err)
	}
	if _, err := store.DB().ExecContext(ctx, `INSERT INTO reward_progressions(character_id,slot,value0,value1,value2) VALUES(?,?,?,?,?) ON CONFLICT(character_id,slot) DO UPDATE SET value0=excluded.value0,value1=excluded.value1,value2=excluded.value2`, character.ID, level.Slot, xp, xp, xp); err != nil {
		t.Fatal(err)
	}
	baseline := map[int]uint8{}
	for slot := range investment.AccountOfferEntryCount {
		baseline[slot] = 1
	}
	baseline[248] = 3 // Explicit TTK entitlement prerequisite, not a quest award.
	if _, err := store.UpdateAccountOffers(ctx, baseline); err != nil {
		t.Fatal(err)
	}
	const glimmer = 3159615086
	if _, err := store.DB().ExecContext(ctx, `INSERT INTO account_currencies(account_id,public_hash,value) VALUES(?,?,350) ON CONFLICT(account_id,public_hash) DO UPDATE SET value=350`, account.ID, glimmer); err != nil {
		t.Fatal(err)
	}
	const key = "60000019f9999990"
	grantKnownBAPQuest(t, store, account, character, 39312, key)
	main := &Session{id: "native-sigil-purchase", role: "main", server: &Server{Store: store}, outbound: make(chan outboundBatch, 1)}
	request, err := hex.DecodeString("0385a6801700") // Ordinary native Variks38/sale23, timestamp absent.
	if err != nil {
		t.Fatal(err)
	}
	writeFailure := errors.New("native purchase whole write failed")
	runGeneratedMutationRequest(t, ctx, main, 701, request, writeFailure)
	claims, err := store.ListQuestRewardClaims(ctx, character.ID)
	if err != nil || len(claims) != 1 || claims[0].RuntimeKeyHex != key {
		t.Fatal("native purchase did not atomically advance the original owned step", claims, err)
	}
	items, err := store.ItemsForCharacter(ctx, character.ID)
	if err != nil {
		t.Fatal(err)
	}
	var sigil string
	for _, item := range items {
		if item.RawBAPKind == 38324 {
			if sigil != "" || item.StackCount != 1 {
				t.Fatal("purchase did not grant exactly one Elders Sigil")
			}
			sigil = item.RuntimeKeyHex
		}
	}
	if sigil == "" {
		t.Fatal("paid source-qualified Sigil missing")
	}
	if _, err := store.ReplaceDebugItem(ctx, character.ID, sigil, nil); err != nil {
		t.Fatal(err)
	}
	batch := runGeneratedMutationRequest(t, ctx, main, 701, request, nil)
	if len(batch.messages) != 2 {
		t.Fatal("accepted purchase did not publish current state and native status together")
	}
	list, err := ParseResourceListPayload(batch.messages[0].payload)
	if err != nil {
		t.Fatal(err)
	}
	retired, resurrected := false, false
	oldKey, _ := parseHexUint64(key)
	sigilKey, _ := parseHexUint64(sigil)
	for _, parent := range list.Parents {
		for _, child := range parent.Children {
			retired = retired || child.Token == runtimeItemChildToken && child.Key == oldKey && len(child.Body) == 0
			resurrected = resurrected || child.Token == runtimeItemChildToken && child.Key == sigilKey && len(child.Body) != 0
		}
	}
	if !retired || resurrected {
		t.Fatal("purchase retry lost its quest tombstone or resurrected an old item", retired, resurrected)
	}
	var balance int
	if err := store.DB().QueryRowContext(ctx, `SELECT value FROM account_currencies WHERE account_id=? AND public_hash=?`, account.ID, glimmer).Scan(&balance); err != nil || balance != 250 {
		t.Fatal("native purchase retry charged the account again", balance, err)
	}
	final, err := store.ListQuestRewardClaims(ctx, character.ID)
	if err != nil || len(final) != 1 {
		t.Fatal("native purchase retry duplicated quest progression", final, err)
	}
}
