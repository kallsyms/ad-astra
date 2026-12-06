package bap

import (
	"context"
	"encoding/json"
	"path/filepath"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
	"github.com/kallsyms/ad-astra/v2/internal/testfixture/dbfixture"
)

func TestQuestProgressAfterRewardPreservesActivityParticipation(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	store, e := dbfixture.Open(ctx, filepath.Join(t.TempDir(), "q.sqlite"), "tower-solo-gold")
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
	result := make(chan error, 1)
	go func() { result <- s.pushPersistedQuestProgress(ctx, payload) }()
	var batch outboundBatch
	select {
	case batch = <-s.outbound:
	case err := <-result:
		t.Fatal("failed before publication", err)
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	list, e := ParseResourceListPayload(batch.messages[0].payload)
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
	batch.done <- nil
	if err := <-result; err != nil {
		t.Fatal(err)
	}
}
