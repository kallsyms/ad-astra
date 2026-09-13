package bap

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/kallsyms/d1-server/v2/internal/db"
)

func TestQuestObjectiveLiveVectors(t *testing.T) {
	// Independent 33-byte schema-built packet accepted by RPCS3 September 11:
	// selectors were all -1; root.6 alone displayed 2/10 and 10%.
	want, _ := hex.DecodeString("030000000500000065000000010000000100000001000000010000000100000000")
	got, err := BuildQuestObjectiveDelta([]int32{2, 50})
	if err != nil || !bytes.Equal(got, want) {
		t.Fatalf("encoded %x: %v", got, err)
	}
	decoded, err := DecodeQuestObjectiveDelta(want)
	if err != nil || decoded != [8]int32{2, 50} {
		t.Fatalf("decoded %+v: %v", decoded, err)
	}
	for n := 0; n < len(want); n++ {
		if _, err := DecodeQuestObjectiveDelta(want[:n]); err == nil {
			t.Fatalf("accepted truncation %d", n)
		}
	}
	bad := append([]byte(nil), want...)
	bad[len(bad)-1] |= 1
	if _, err := DecodeQuestObjectiveDelta(bad); err == nil {
		t.Fatal("accepted nonzero padding")
	}
	if _, err := DecodeQuestObjectiveDelta(append(want, 0)); err == nil {
		t.Fatal("accepted trailing byte")
	}
	bad = append([]byte(nil), want...)
	bad[0] |= 0x80
	if _, err := DecodeQuestObjectiveDelta(bad); err == nil {
		t.Fatal("accepted other item fields")
	}
}

func TestQuestObjectiveProbeOwnershipSequenceAndNoAward(t *testing.T) {
	ctx := context.Background()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "probe.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	_, character, err := store.SelectedAccount(ctx)
	if err != nil {
		t.Fatal(err)
	}
	const key = "60000019d457b1a9"
	_, err = store.GrantItem(ctx, db.GrantItemInput{OwnerAccountID: character.AccountID,
		CharacterID: character.ID, RuntimeKeyHex: key, RawBAPKind: 0x9738,
		Name: "Essential Elements (Arc)", Bucket: "quest", Container: "inventory", StackCount: 1})
	if err != nil {
		t.Fatal(err)
	}
	_, err = store.UpsertActivitySession(ctx, db.ActivitySessionInput{ID: "probe-main", AccountID: character.AccountID,
		CharacterID: character.ID, Kind: "main", NextAppSequence: 690})
	if err != nil {
		t.Fatal(err)
	}
	s := &Session{id: "probe-main", role: "main", server: &Server{Store: store},
		outbound: make(chan outboundBatch, 2), nextResourceSequence: 0x200}
	before, err := store.ItemsForCharacter(ctx, character.ID)
	if err != nil {
		t.Fatal(err)
	}
	event := DebugEvent{Type: "quest_objective_probe", Payload: json.RawMessage(`{"runtime_key_hex":"60000019d457b1a9","materials":1,"arc_kills":0}`)}
	for i := 0; i < 2; i++ {
		if err := s.dispatchDebugEvent(ctx, event); err != nil {
			t.Fatal(err)
		}
		batch := <-s.outbound
		if len(batch.messages) != 1 || batch.messages[0].msgID != MsgResourceList || batch.messages[0].context != uint32(690+i) {
			t.Fatalf("wrong batch %+v", batch)
		}
		list, err := ParseResourceListPayload(batch.messages[0].payload)
		if err != nil {
			t.Fatal(err)
		}
		if len(list.Parents) != 1 || list.Parents[0].Sequence != uint32(0x200+i) || len(list.Parents[0].Children) != 1 {
			t.Fatalf("wrong delta %+v", list)
		}
		child := list.Parents[0].Children[0]
		if child.Key != 0x60000019d457b1a9 || child.Token != runtimeItemChildToken {
			t.Fatalf("wrong item %+v", child)
		}
	}
	after, err := store.ItemsForCharacter(ctx, character.ID)
	if err != nil || !reflect.DeepEqual(before, after) {
		t.Fatalf("diagnostic changed items: %v", err)
	}
	for _, raw := range []string{
		`{"runtime_key_hex":"60000019d457b1a9","materials":11,"arc_kills":0}`,
		`{"runtime_key_hex":"60000019d457b1a9","materials":1}`,
		`{"runtime_key_hex":"60000019d457b1a9","materials":0,"arc_kills":501}`,
		`{"runtime_key_hex":"60000019d457b1aa","materials":1,"arc_kills":0}`,
	} {
		if err := s.pushQuestObjectiveProbe(ctx, json.RawMessage(raw)); err == nil {
			t.Fatalf("accepted %s", raw)
		}
	}
	s.role = "activity"
	if err := s.dispatchDebugEvent(ctx, event); err == nil {
		t.Fatal("accepted activity session")
	}
	if len(s.outbound) != 0 {
		t.Fatal("rejected probe enqueued traffic")
	}
}

func TestQuestObjectiveValidation(t *testing.T) {
	for _, bad := range [][]int32{{-1}, make([]int32, 9)} {
		if _, err := BuildQuestObjectiveDelta(bad); err == nil {
			t.Fatalf("accepted %+v", bad)
		}
	}
	b, err := BuildQuestObjectiveDelta(nil)
	if err != nil {
		t.Fatal(err)
	}
	x, err := DecodeQuestObjectiveDelta(b)
	if err != nil || x != [8]int32{} {
		t.Fatalf("empty objectives %+v: %v", x, err)
	}
}
