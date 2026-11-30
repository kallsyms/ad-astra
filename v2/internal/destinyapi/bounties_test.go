package destinyapi

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/db"
)

func TestSandboxBountyManagement(t *testing.T) {
	s, alice, bob := apiSetup(t)
	ctx := context.Background()
	const key = "60000019f2000000"
	_, err := s.Store.GrantItem(ctx, db.GrantItemInput{
		OwnerAccountID: alice.AccountID, CharacterID: alice.ID,
		RuntimeKeyHex: key, RawBAPKind: 0x96fe, PublicHash: 1005944510,
		Bucket: "bounty", Container: "inventory", StackCount: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	const questKey = "60000019f2000001"
	_, err = s.Store.GrantItem(ctx, db.GrantItemInput{
		OwnerAccountID: alice.AccountID, CharacterID: alice.ID,
		RuntimeKeyHex: questKey, RawBAPKind: 0x98b9, PublicHash: 0x05965e79,
		Bucket: "quest", Container: "inventory", StackCount: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	progress := fmt.Sprintf(`{"character_id":%q,"runtime_key_hex":%q,"event_id":"sandbox-test","mode":"set","objectives":[{"objective_hash":1730759188,"value":30}]}`, alice.ID, key)
	remove := fmt.Sprintf(`{"action":"remove","character_id":%q,"runtime_key_hex":%q}`, alice.ID, key)
	for _, tc := range []struct{ path, body string }{
		{"/Sandbox/bounties/progress", progress}, {"/Sandbox/bounties", remove},
	} {
		s.Sandbox = false
		if w := call(s, "POST", tc.path, "alice", tc.body); w.Code != 404 {
			t.Fatal(w.Code, w.Body.String())
		}
		s.Sandbox = true
		if w := call(s, "POST", tc.path, "alice", strings.ReplaceAll(tc.body, key, questKey)); w.Code != 400 {
			t.Fatal("bounty endpoint accepted quest", w.Code, w.Body.String())
		}
		if w := call(s, "POST", tc.path, "", tc.body); w.Code != 401 {
			t.Fatal(w.Code, w.Body.String())
		}
		if w := call(s, "POST", tc.path, "alice", strings.ReplaceAll(tc.body, alice.ID, bob.ID)); w.Code != 403 {
			t.Fatal(w.Code, w.Body.String())
		}
	}
	for i := 0; i < 2; i++ {
		w := call(s, "POST", "/Sandbox/bounties/progress", "alice", progress)
		if w.Code != 200 {
			t.Fatal(w.Code, w.Body.String())
		}
		var result struct {
			Applied bool             `json:"applied"`
			Quest   db.QuestProgress `json:"quest"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
			t.Fatal(err)
		}
		if result.Applied != (i == 0) || !result.Quest.ObjectivesComplete || result.Quest.Values[0] != 30 {
			t.Fatalf("%+v", result)
		}
	}
	w := call(s, "GET", "/Sandbox/bounties?character_id="+alice.ID, "alice", "")
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	var bountiesResp struct {
		Bounties []struct {
			RuntimeKeyHex string `json:"runtime_key_hex"`
		} `json:"bounties"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &bountiesResp); err != nil {
		t.Fatalf("decode /Sandbox/bounties: %v", err)
	}
	foundBounty := false
	for _, b := range bountiesResp.Bounties {
		if b.RuntimeKeyHex == key {
			foundBounty = true
		}
	}
	if !foundBounty {
		t.Fatalf("bounty %s missing from /Sandbox/bounties: %+v", key, bountiesResp)
	}

	w = call(s, "GET", "/Sandbox/bounties/progress?character_id="+alice.ID, "alice", "")
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	var progressResp struct {
		Quests []db.QuestProgress `json:"quests"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &progressResp); err != nil {
		t.Fatalf("decode /Sandbox/bounties/progress: %v", err)
	}
	foundProgress := false
	for _, q := range progressResp.Quests {
		if q.RuntimeKeyHex == key {
			foundProgress = true
		}
	}
	if !foundProgress {
		t.Fatalf("bounty %s missing from /Sandbox/bounties/progress: %+v", key, progressResp)
	}
	claims, err := s.Store.ListBountyClaims(ctx, alice.ID)
	if err != nil || len(claims) != 0 {
		t.Fatal("setting completion redeemed bounty", claims, err)
	}
	w = call(s, "POST", "/Sandbox/bounties", "alice", remove)
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	if _, err := s.Store.ItemByRuntimeKey(ctx, key); err == nil {
		t.Fatal("bounty retained")
	}
	if _, err := s.Store.SelectedItemReference(ctx, alice.ID, key); err == nil {
		t.Fatal("reference retained")
	}
	claims, err = s.Store.ListBountyClaims(ctx, alice.ID)
	if err != nil || len(claims) != 0 {
		t.Fatal("removal redeemed bounty", claims, err)
	}
}
