package destinyapi

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func TestOwnedQuestVendorInspectionUsesMutationEligibility(t *testing.T) {
	s, alice, bob := apiSetup(t)
	ctx := context.Background()
	path := "/Sandbox/quests/vendor_actions?character_id=" + alice.ID + "&vendor=9"
	if response := call(s, "GET", path, "", ""); response.Code != 401 {
		t.Fatal("unauthenticated offer inspection", response.Code)
	}
	foreign := "/Sandbox/quests/vendor_actions?character_id=" + bob.ID + "&vendor=9"
	if response := call(s, "GET", foreign, "alice", ""); response.Code != 403 {
		t.Fatal("foreign character offers exposed", response.Code, response.Body.String())
	}
	s.Sandbox = false
	if response := call(s, "GET", path, "alice", ""); response.Code != 404 {
		t.Fatal("diagnostic offer API exposed without Sandbox", response.Code)
	}
	s.Sandbox = true
	if response := call(s, "POST", path, "alice", `{}`); response.Code != 404 {
		t.Fatal("offer inspection accepted a mutation", response.Code)
	}
	read := func() db.QuestVendorActionEligibility {
		t.Helper()
		response := call(s, "GET", path, "alice", "")
		if response.Code != 200 {
			t.Fatal(response.Code, response.Body.String())
		}
		var view struct {
			CharacterID string                            `json:"character_id"`
			Actions     []db.QuestVendorActionEligibility `json:"actions"`
		}
		if err := json.Unmarshal(response.Body.Bytes(), &view); err != nil || view.CharacterID != alice.ID {
			t.Fatal("invalid owned offer view", view, err)
		}
		for _, action := range view.Actions {
			if action.Vendor == 9 && action.Event == 12 && action.Action == 0 && action.Sale == 143 {
				return action
			}
		}
		t.Fatal("source-qualified Zavala turn-in missing from inspection")
		return db.QuestVendorActionEligibility{}
	}
	if action := read(); action.Eligible || action.Reason == "" {
		t.Fatal("unowned step advertised as claimable", action)
	}
	scoped, err := s.Store.WithAccount(ctx, alice.AccountID)
	if err != nil {
		t.Fatal(err)
	}
	if _, applied, err := scoped.ApplyQuestVendorAction(ctx, alice.AccountID, alice.ID, 9, 12, 0, 143); err == nil || applied {
		t.Fatal("unowned advertised rejection differs from mutation", applied, err)
	}
	definition, ok := investment.APIItemByRawKind(38929)
	if !ok {
		t.Fatal("weapon turn-in definition missing")
	}
	if _, err := scoped.GrantItem(ctx, db.GrantItemInput{OwnerAccountID: alice.AccountID, CharacterID: alice.ID, RawBAPKind: int(definition.RawKind), PublicHash: int64(definition.Hash), Bucket: "quest", Container: "inventory", StackCount: 1}); err != nil {
		t.Fatal(err)
	}
	if action := read(); !action.Eligible {
		t.Fatal("owned exact turn-in not offered", action)
	}
	if result, applied, err := scoped.ApplyQuestVendorAction(ctx, alice.AccountID, alice.ID, 9, 12, 0, 143); err != nil || !applied || result.Claim == nil {
		t.Fatal("offered action could not commit", result, applied, err)
	}
	if action := read(); action.Eligible {
		t.Fatal("completed turn-in still advertised", action)
	}
	if _, applied, err := scoped.ApplyQuestVendorAction(ctx, alice.AccountID, alice.ID, 9, 12, 0, 143); err != nil || applied {
		t.Fatal("idempotent old claim changed state", applied, err)
	}
}
