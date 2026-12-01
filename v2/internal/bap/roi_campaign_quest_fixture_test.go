package bap

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/game"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

// This is explicit offline prerequisite scaffolding, not gameplay evidence.
// It uses the normal original activity/vendor/distinct-torch transactions to
// obtain the retained Tomb claim, without putting a sword in the inventory.
func earnROITombClaimForFilmTest(t *testing.T, main *Session) {
	t.Helper()
	earnROICampaignPrerequisitesForTest(t, main, 11)
}

func earnROICampaignPrerequisitesForTest(t *testing.T, main *Session, stepCount int) {
	t.Helper()
	store := main.server.Store
	account, character, err := main.accountProjectionState(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	level, known := investment.ProgressionByHash(investment.ProgressionCharacterLevel)
	if !known || len(level.Steps) < 40 {
		t.Fatal("source level-40 boundary unavailable")
	}
	var xp int64
	for _, amount := range level.Steps[:40] {
		xp += amount
	}
	if _, err := store.DB().ExecContext(t.Context(), `INSERT INTO reward_progressions(character_id,slot,value0,value1,value2) VALUES(?,?,?,0,0) ON CONFLICT(character_id,slot) DO UPDATE SET value0=excluded.value0`, character.ID, level.Slot, xp); err != nil {
		t.Fatal(err)
	}
	instance := func(id, kind string, hash uint32, complete bool) {
		t.Helper()
		state, err := json.Marshal(game.Snapshot{ID: id, Owner: account.ID + "/" + character.ID, Activity: kind, ActivityHash: hash, State: map[string]any{"completed": complete}})
		if err != nil {
			t.Fatal(err)
		}
		if err := store.CommitGameState(t.Context(), id, 0, state, []byte(`{}`)); err != nil {
			t.Fatal(err)
		}
	}
	instance("roi-film-quest-admission", "king-of-the-mountain", 103493304, false)
	if _, _, err := store.ApplyQuestActivityStart(t.Context(), account.ID, character.ID, "roi-film-quest-admission"); err != nil {
		t.Fatal(err)
	}
	for index, step := range investment.ROICampaignQuestSteps()[:stepCount] {
		switch {
		case step.ActivityHash != 0:
			id := fmt.Sprintf("roi-film-prior-%d", index)
			instance(id, step.ActivityKind, step.ActivityHash, true)
			if _, _, err := store.ApplyActivityAward(t.Context(), db.ActivityAward{AccountID: account.ID, CharacterID: character.ID, InstanceID: id, EventID: "mission-complete", CompletionCommandID: "explicit-offline-prerequisite"}); err != nil {
				t.Fatal(err)
			}
		case step.Vendor != nil:
			binding := step.Vendor
			if _, _, err := store.ApplyQuestVendorActionRequest(t.Context(), db.QuestVendorActionRequest{AccountID: account.ID, CharacterID: character.ID,
				RequestID: fmt.Sprintf("roi-film-prior-vendor-%d", index), Vendor: binding.VendorIndex, Event: binding.EventIndex, Action: binding.ActionIndex, Sale: binding.SaleIndex}); err != nil {
				t.Fatal(err)
			}
		default:
			state, err := store.ROITempleQuestState(t.Context(), account.ID, character.ID)
			if err != nil || !state.Active {
				t.Fatal("owned torch prerequisite missing", err)
			}
			instance("roi-film-prior-temple", "iron-temple", 2319702946, false)
			for slot := 9; slot <= 11; slot++ {
				if _, _, err := store.RecordROITempleBrazier(t.Context(), db.ROITempleBrazierRequest{AccountID: account.ID, CharacterID: character.ID, InstanceID: "roi-film-prior-temple", StepKey: state.StepKey,
					Slot: slot, Generation: 1, Revision: 1, Sequence: uint32(slot), PayloadSHA256: fmt.Sprintf("%x", sha256.Sum256([]byte(fmt.Sprint(slot))))}); err != nil {
					t.Fatal(err)
				}
			}
		}
	}
	claims, err := store.ListQuestRewardClaims(t.Context(), character.ID)
	if err != nil || len(claims) != stepCount {
		t.Fatal("ordered campaign fixture did not retain its prerequisite claims", len(claims), stepCount, err)
	}
	for _, claim := range claims {
		if claim.StepHash == 1176783853 && len(claim.GrantedItems) != 0 {
			t.Fatal("Tomb prerequisite fixture granted a sword before the peace film")
		}
	}
}
