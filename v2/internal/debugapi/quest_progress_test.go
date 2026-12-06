package debugapi

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/bap"
	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/testfixture/dbfixture"
)

type failedQuestDispatcher struct{}

func (failedQuestDispatcher) DispatchDebugEvent(context.Context, bap.DebugEvent) (map[string]any, error) {
	return nil, fmt.Errorf("connection closed")
}
func TestBountyProgressOfflineCommitAndFailedDeliveryRetry(t *testing.T) {
	ctx := context.Background()
	store, err := dbfixture.Open(ctx, filepath.Join(t.TempDir(), "api.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	_, c, _ := store.SelectedAccount(ctx)
	key := "60000019f2000000"
	_, err = store.GrantItem(ctx, db.GrantItemInput{OwnerAccountID: c.AccountID, CharacterID: c.ID, RuntimeKeyHex: key, RawBAPKind: 0x96f3, Bucket: "bounty", Container: "inventory", SelectedRef: &db.SelectedItemReferenceInput{Slot: 286}})
	if err != nil {
		t.Fatal(err)
	}
	s := sandboxServer(t, store, nil)
	request := db.QuestProgressMutation{CharacterID: c.ID, RuntimeKeyHex: key, EventID: "api-baseline", Mode: "set", Objectives: []db.QuestObjectiveChange{{Hash: 34968766, Value: 37}}}
	send := func(wantApplied bool, wantDeliveryError bool) {
		t.Helper()
		raw, _ := json.Marshal(request)
		rec := httptest.NewRecorder()
		serveSandbox(s, rec, httptest.NewRequest("POST", "/Sandbox/bounties/progress", bytes.NewReader(raw)))
		if rec.Code != 200 {
			t.Fatalf("%d %s", rec.Code, rec.Body.String())
		}
		var response struct {
			Persisted     bool             `json:"persisted"`
			Applied       bool             `json:"applied"`
			DeliveryError string           `json:"delivery_error"`
			Quest         db.QuestProgress `json:"quest"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
			t.Fatal(err)
		}
		if !response.Persisted || response.Applied != wantApplied || response.Quest.Values[0] != 37 || (response.DeliveryError != "") != wantDeliveryError {
			t.Fatalf("%+v", response)
		}
	}
	send(true, false)
	s.Dispatcher = failedQuestDispatcher{}
	send(false, true)
	request.EventID = "new-set-same-value"
	send(true, true)
	rec := httptest.NewRecorder()
	serveSandbox(s, rec, httptest.NewRequest("GET", "/Sandbox/bounties/progress?character_id="+c.ID, nil))
	if rec.Code != 200 {
		t.Fatalf("GET %d %s", rec.Code, rec.Body.String())
	}
	var got struct {
		Quests []db.QuestProgress `json:"quests"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode GET progress: %v", err)
	}
	if len(got.Quests) != 1 || got.Quests[0].Revision != 2 || got.Quests[0].Definition.Name != "Eliksni Hunting" {
		t.Fatalf("GET %+v", got)
	}
	raw := []byte(`{"character_id":"` + c.ID + `","runtime_key_hex":"` + key + `","event_id":"typo","mode":"set","objectives":[{"objective_hash":34968766,"value":1}],"materials":9}`)
	rec = httptest.NewRecorder()
	serveSandbox(s, rec, httptest.NewRequest("POST", "/Sandbox/bounties/progress", bytes.NewReader(raw)))
	if rec.Code != 400 {
		t.Fatalf("unknown field accepted: %s", rec.Body.String())
	}
	// Removal must still persist if a live session stops answering. It clears
	// the selected reference and reports the delivery failure rather than a claim.
	raw = []byte(`{"action":"remove","character_id":"` + c.ID + `","runtime_key_hex":"` + key + `"}`)
	rec = httptest.NewRecorder()
	serveSandbox(s, rec, httptest.NewRequest("POST", "/Sandbox/bounties", bytes.NewReader(raw)))
	if rec.Code != 200 {
		t.Fatalf("remove %d %s", rec.Code, rec.Body.String())
	}
	var removeResp struct {
		Removed       bool   `json:"removed"`
		DeliveryError string `json:"delivery_error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &removeResp); err != nil {
		t.Fatalf("decode remove response: %v", err)
	}
	if !removeResp.Removed || removeResp.DeliveryError == "" {
		t.Fatalf("remove response = %+v", removeResp)
	}
	if _, err := store.ItemByRuntimeKey(ctx, key); err == nil {
		t.Fatal("removed bounty retained")
	}
	if _, err := store.SelectedItemReference(ctx, c.ID, key); err == nil {
		t.Fatal("removed bounty reference retained")
	}
}
