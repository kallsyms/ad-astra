package bap

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
	"github.com/kallsyms/ad-astra/v2/internal/testfixture/dbfixture"
)

func TestQuestReconciliationKeepsLoginAvailableWithConflictedParent(t *testing.T) {
	store, err := dbfixture.Open(t.Context(), filepath.Join(t.TempDir(), "legacy-quests.sqlite"), "account")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	created, err := store.CreateCharacter(t.Context(), db.CreateCharacterInput{Class: "titan", Race: "human", Gender: "masculine"})
	if err != nil {
		t.Fatal(err)
	}
	account, cid := created.Character.AccountID, created.Character.ID
	initial, err := store.ListQuestProgress(t.Context(), cid)
	if err != nil || len(initial) != 1 {
		t.Fatal("starter fixture", initial, err)
	}
	completeLegacy := func(key string, kind uint16) {
		t.Helper()
		definition, known := investment.QuestByRawKind(kind)
		if !known {
			t.Fatal("legacy definition missing")
		}
		values := [8]int32{}
		for index, objective := range definition.Objectives {
			values[index] = objective.Target
		}
		encodedDefinition, _ := json.Marshal(definition)
		encodedValues, _ := json.Marshal(values)
		if _, err := store.DB().ExecContext(t.Context(), `INSERT INTO quest_progress(character_id,runtime_key_hex,definition_json,values_json,revision,updated_at,policy_version) VALUES(?,?,?,?,1,'2026-10-14T00:00:00Z','') ON CONFLICT(runtime_key_hex) DO UPDATE SET values_json=excluded.values_json`, cid, key, string(encodedDefinition), string(encodedValues)); err != nil {
			t.Fatal(err)
		}
	}
	completeLegacy(initial[0].RuntimeKeyHex, 0x9755)
	keys := []string{"6001ff0000000911", "6001ff0000000912"}
	for index, kind := range []uint16{0x9809, 0x980e} {
		definition, _ := investment.QuestByRawKind(kind)
		if _, err := store.GrantItem(t.Context(), db.GrantItemInput{OwnerAccountID: account, CharacterID: cid,
			RuntimeKeyHex: keys[index], RawBAPKind: int(kind), PublicHash: int64(definition.PublicHash),
			Bucket: "quest", Container: "inventory", StackCount: 1}); err != nil {
			t.Fatal(err)
		}
		completeLegacy(keys[index], kind)
	}
	var warnings bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&warnings, nil)))
	t.Cleanup(func() { slog.SetDefault(previous) })
	session := &Session{server: &Server{Store: store}}
	result, advanced, err := session.reconcileCurrentQuestState(t.Context(), account, cid)
	if err != nil || !advanced || len(result.Claims) != 1 || result.Claims[0].RuntimeKeyHex != initial[0].RuntimeKeyHex {
		t.Fatal("login reconciliation blocked healthy parent", result, advanced, err)
	}
	if _, _, err := session.reconcileCurrentQuestState(t.Context(), account, cid); err != nil {
		t.Fatal("repeated login/current-state reconciliation failed", err)
	}
	if count := strings.Count(warnings.String(), "quest parent quarantined"); count != 1 {
		t.Fatal("conflict warning must be actionable once per session/parent", count, warnings.String())
	}
	for _, key := range keys {
		if _, err := store.ItemByRuntimeKey(t.Context(), key); err != nil {
			t.Fatal("login discarded legacy earned item", key, err)
		}
	}
	claims, err := store.ListQuestRewardClaims(t.Context(), cid)
	if err != nil || len(claims) != 1 {
		t.Fatal("ambiguous parent produced an award", claims, err)
	}
}
