package bap

import (
	"context"
	"encoding/json"
	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
	"path/filepath"
	"testing"
)

func TestQuestProgressAfterRewardPreservesActivityParticipation(t *testing.T) {
	ctx := context.Background()
	store, e := db.Open(ctx, filepath.Join(t.TempDir(), "q.sqlite"), "tower-solo-gold")
	if e != nil {
		t.Fatal(e)
	}
	defer store.Close()
	a, c, e := store.SelectedAccount(ctx)
	if e != nil {
		t.Fatal(e)
	}
	const kind = 38889
	const key = "6000000000c01004"
	d, _ := investment.APIItemByRawKind(kind)
	_, e = store.GrantItem(ctx, db.GrantItemInput{OwnerAccountID: a.ID, CharacterID: c.ID, RuntimeKeyHex: key, PublicHash: int64(d.Hash), RawBAPKind: kind, Name: d.Name, Bucket: "quest", Container: "inventory", StackCount: 1})
	if e != nil {
		t.Fatal(e)
	}
	q, _ := investment.QuestByRawKind(kind)
	m := db.QuestProgressMutation{CharacterID: c.ID, RuntimeKeyHex: key, EventID: "complete", Mode: "set"}
	for _, o := range q.Objectives {
		m.Objectives = append(m.Objectives, db.QuestObjectiveChange{Hash: o.Hash, Value: o.Target})
	}
	if _, _, e = store.ApplyQuestProgress(ctx, m); e != nil {
		t.Fatal(e)
	}
	claims, e := store.ListQuestRewardClaims(ctx, c.ID)
	if e != nil || len(claims) == 0 {
		t.Fatal("missing receipt", e)
	}
	if _, err := store.UpsertActivitySession(ctx, db.ActivitySessionInput{ID: "quest-sync", AccountID: a.ID, CharacterID: c.ID, Kind: "main"}); err != nil {
		t.Fatal(err)
	}
	s := &Session{id: "quest-sync", role: "main", server: &Server{Store: store}, outbound: make(chan outboundBatch, 2)}
	payload, _ := json.Marshal(map[string]string{"character_id": c.ID})
	if e = s.pushPersistedQuestProgress(ctx, payload); e != nil {
		t.Fatal(e)
	}
	list, e := ParseResourceListPayload((<-s.outbound).messages[0].payload)
	if e != nil {
		t.Fatal(e)
	}
	found := false
	for _, p := range list.Parents {
		for _, ch := range p.Children {
			if ch.Token != BAP7BTokenSelectedActivity {
				continue
			}
			sp, e := selectedFieldSpans(ch.Body)
			if e != nil {
				t.Fatal(e)
			}
			found = true
			if sp[6].Present || sp[7].Present {
				t.Fatal("live progress initialized activity participation")
			}
		}
	}
	if !found {
		t.Fatal("missing selected character update")
	}
}
