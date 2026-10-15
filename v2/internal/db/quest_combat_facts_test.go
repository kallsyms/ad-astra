package db

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestQuestCombatAcquisitionAtomicSourceAndEmptyReplay(t *testing.T) {
	store, account, cid, path := freshQuestCharacterStore(t)
	state := func(id, activity string) []byte {
		encoded, _ := json.Marshal(game.Snapshot{ID: id, Owner: account + "/" + cid, Activity: activity, State: map[string]any{}})
		return encoded
	}
	event := func(id string, evidence *QuestCombatEvidence) []byte {
		data := map[string]any{"kind": "kill"}
		if evidence != nil {
			data["quest_combat_fact"] = evidence
		}
		encoded, _ := json.Marshal(game.Event{ID: id, Type: "combat.report", Data: data})
		return encoded
	}
	evidence := QuestCombatEvidence{Destination: "cosmodrome", CombatantHash: 0x7f0881b5, PayloadSHA256: fmt.Sprintf("%x", sha256.Sum256([]byte("actual native incident fixture")))}
	// The destination string cannot authorize an unrelated owned activity.
	for _, fixture := range []struct {
		instance, activity string
		victim             uint32
	}{{"venus-not-cosmodrome", "ishtar-collective", 0x7f0881b5}, {"fallen-not-hive", "dark-within", 0x12345678}} {
		body := state(fixture.instance, fixture.activity)
		if err := store.CommitGameState(t.Context(), fixture.instance, 0, body, []byte(`{}`), "created"); err != nil {
			t.Fatal(err)
		}
		wrong := evidence
		wrong.CombatantHash = fixture.victim
		if err := store.CommitGameState(t.Context(), fixture.instance, 1, body, event("native-kill/1", &wrong), "native-kill/1"); err != nil {
			t.Fatal(err)
		}
		result, applied, err := store.ApplyQuestCombatFact(t.Context(), QuestCombatFactRequest{AccountID: account, CharacterID: cid, InstanceID: fixture.instance, Destination: wrong.Destination, CombatantHash: wrong.CombatantHash, PayloadSHA256: wrong.PayloadSHA256, EventID: "native-kill/1"})
		if err != nil || applied || len(result.GrantedKeys) != 0 {
			t.Fatal("unqualified combat borrowed activity or victim identity", result, applied, err)
		}
	}
	const instance = "actual-cosmodrome-hive"
	body := state(instance, "dark-within")
	if err := store.CommitGameState(t.Context(), instance, 0, body, []byte(`{}`), "created"); err != nil {
		t.Fatal(err)
	}
	// A historical event lacks the original eligible decision. Delivery cannot
	// evaluate it for the first time after unrelated state changes.
	if err := store.CommitGameState(t.Context(), instance, 1, body, event("legacy-kill/1", nil), "legacy-kill/1"); err != nil {
		t.Fatal(err)
	}
	request := QuestCombatFactRequest{AccountID: account, CharacterID: cid, InstanceID: instance, Destination: evidence.Destination, CombatantHash: evidence.CombatantHash, PayloadSHA256: evidence.PayloadSHA256, EventID: "legacy-kill/1"}
	if result, applied, err := store.ApplyQuestCombatFact(t.Context(), request); err != nil || applied || len(result.GrantedKeys) != 0 {
		t.Fatal("historical combat synthesized later acquisition", result, applied, err)
	}
	// A stale CAS must roll back the would-be source fact as well as the game event.
	if err := store.CommitGameState(t.Context(), instance, 1, body, event("stale-kill/2", &evidence), "stale-kill/2"); err == nil {
		t.Fatal("stale combat state committed")
	}
	var acquisitions int
	if err := store.db.QueryRowContext(t.Context(), `SELECT COUNT(*) FROM quest_acquisitions WHERE character_id=?`, cid).Scan(&acquisitions); err != nil || acquisitions != 0 {
		t.Fatal("failed combat CAS leaked acquisition", acquisitions, err)
	}
	if err := store.CommitGameState(t.Context(), instance, 2, body, event("native-kill/2", &evidence), "native-kill/2"); err != nil {
		t.Fatal(err)
	}
	request.EventID = "native-kill/2"
	result, applied, err := store.ApplyQuestCombatFact(t.Context(), request)
	if err != nil || applied || len(result.Acquisitions) != 1 || result.Acquisitions[0].RawKind != 39104 || len(result.GrantedKeys) != 1 {
		t.Fatal("current original kill decision did not persist source firststep", result, applied, err)
	}
	progress, _ := store.ListQuestProgress(t.Context(), cid)
	if findQuestProgressKind(t, progress, 39104).Values != [8]int32{} || len(result.Claims) != 0 {
		t.Fatal("acquisition also fabricated Hive quest completion")
	}
	if _, err := store.ReplaceDebugItem(t.Context(), cid, result.GrantedKeys[0], nil); err != nil {
		t.Fatal(err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	store, err = openBackendStore(t, t.Context(), path, "")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	retry, applied, err := store.ApplyQuestCombatFact(t.Context(), request)
	if err != nil || applied || !reflect.DeepEqual(result, retry) {
		t.Fatal("combat delivery retry changed original decision", retry, applied, err)
	}
	if _, err := store.ItemByRuntimeKey(t.Context(), result.GrantedKeys[0]); err == nil {
		t.Fatal("combat retry resurrected abandoned quest")
	}
	request.PayloadSHA256 = fmt.Sprintf("%x", sha256.Sum256([]byte("changed native incident")))
	if _, _, err := store.ApplyQuestCombatFact(t.Context(), request); err == nil {
		t.Fatal("same native event accepted changed source payload")
	}
}
