package bap

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"reflect"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func insertUnrelatedNativeQuestClaim(t *testing.T, store *db.Store, character db.Character) db.QuestRewardClaim {
	t.Helper()
	// The real native Shiplink failure replayed this historical deletion even
	// though the resource was absent from that client's initial inventory.
	body, err := os.ReadFile("../../../testdata/research/rpcs3/analysis/20261014-scattered-pack-native-auxiliary-loot/native3-historical-claim.json")
	if err != nil {
		t.Fatal(err)
	}
	var claim db.QuestRewardClaim
	if err := json.Unmarshal(body, &claim); err != nil {
		t.Fatal(err)
	}
	if claim.RuntimeKeyHex != "60000019d757a51a" || !claim.NativeValuesUpdated {
		t.Fatal("independent historical receipt changed")
	}
	claim.CharacterID = character.ID
	body, err = json.Marshal(claim)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.DB().ExecContext(t.Context(), `INSERT INTO quest_reward_claims(character_id,step_hash,runtime_key_hex,receipt_json) VALUES(?,?,?,?)`, character.ID, claim.StepHash, claim.RuntimeKeyHex, string(body)); err != nil {
		t.Fatal(err)
	}
	return claim
}

func TestQuestPublicationKeepsRetirementsScopedToCurrentReceipt(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	store, _, character := newQuestMutationTestStore(t, ctx)
	claim := insertUnrelatedNativeQuestClaim(t, store, character)
	session := &Session{server: &Server{Store: store}}
	for _, keys := range [][]string{nil, {claim.RuntimeKeyHex}} {
		changes, retained, err := session.currentQuestPublication(ctx, character.ID, db.QuestVendorActionResult{CharacterID: character.ID, RetiredKeys: keys})
		if err != nil || !retained || !changes.NativeValuesUpdated {
			t.Fatal("retained history/scalar publication lost", err)
		}
		if !reflect.DeepEqual(changes.RetiredKeys, keys) {
			t.Fatalf("publication changed receipt-scoped retirements: got %v, want %v", changes.RetiredKeys, keys)
		}
		payload, err := BuildQuestInventoryUpdate(ctx, store, character.ID, 10, changes.RetiredKeys, changes.NativeValuesUpdated)
		if err != nil {
			t.Fatal(err)
		}
		list, err := ParseResourceListPayload(payload)
		if err != nil {
			t.Fatal(err)
		}
		var retired []string
		for _, parent := range list.Parents {
			for _, child := range parent.Children {
				if child.Token == runtimeItemChildToken && len(child.Body) == 0 {
					retired = append(retired, fmt.Sprintf("%016x", child.Key))
				}
			}
		}
		if !reflect.DeepEqual(retired, keys) {
			t.Fatalf("wire tombstones escaped the current receipt: got %v, want %v", retired, keys)
		}
	}
}

func TestQuestReceiptSyncRetriesOnlyItsRetirementWithCurrentProgress(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	store, account, character := newQuestMutationTestStore(t, ctx)
	unrelated := insertUnrelatedNativeQuestClaim(t, store, character)
	const completedKey = "6000000000c01004"
	grantKnownBAPQuest(t, store, account, character, 38889, completedKey)
	definition, _ := investment.QuestByRawKind(38889)
	mutation := db.QuestProgressMutation{CharacterID: character.ID, RuntimeKeyHex: completedKey, EventID: "owned-step-completed", Mode: "set"}
	for _, objective := range definition.Objectives {
		mutation.Objectives = append(mutation.Objectives, db.QuestObjectiveChange{Hash: objective.Hash, Value: objective.Target})
	}
	if _, _, err := store.ApplyQuestProgress(ctx, mutation); err != nil {
		t.Fatal(err)
	}
	claims, err := store.ListQuestRewardClaims(ctx, character.ID)
	if err != nil {
		t.Fatal(err)
	}
	var receipt db.QuestRewardClaim
	for _, claim := range claims {
		if claim.RuntimeKeyHex == completedKey {
			receipt = claim
		}
	}
	if receipt.RuntimeKeyHex == "" {
		t.Fatal("normal completion did not retain its claim")
	}
	const currentKey = "60000019f99998ce"
	grantKnownBAPQuest(t, store, account, character, 39118, currentKey)
	currentDefinition, _ := investment.QuestByRawKind(39118)
	if _, err := store.UpsertActivitySession(ctx, db.ActivitySessionInput{ID: "typed-quest-sync", AccountID: account.ID, CharacterID: character.ID, Kind: "main"}); err != nil {
		t.Fatal(err)
	}
	session := &Session{id: "typed-quest-sync", role: "main", server: &Server{Store: store}, outbound: make(chan outboundBatch, 1)}
	changes := db.QuestVendorActionResult{CharacterID: character.ID, RetiredKeys: questClaimRetiredKeys(receipt), NativeValuesUpdated: receipt.NativeValuesUpdated}
	for index, value := range []int32{1, 4} {
		if _, _, err := store.ApplyQuestProgress(ctx, db.QuestProgressMutation{CharacterID: character.ID, RuntimeKeyHex: currentKey,
			EventID: fmt.Sprintf("later-owned-progress/%d", index), Mode: "set",
			Objectives: []db.QuestObjectiveChange{{Hash: currentDefinition.Objectives[0].Hash, Value: value}}}); err != nil {
			t.Fatal(err)
		}
		result := make(chan error, 1)
		go func() { result <- session.pushPersistedQuestMutation(ctx, character.ID, changes) }()
		var batch outboundBatch
		select {
		case batch = <-session.outbound:
		case err := <-result:
			t.Fatal("failed before current-state delivery", err)
		case <-time.After(5 * time.Second):
			t.Fatal("quest publication did not queue")
		}
		list, err := ParseResourceListPayload(batch.messages[0].payload)
		if err != nil {
			t.Fatal(err)
		}
		var retired []string
		progressFound := false
		for _, parent := range list.Parents {
			for _, child := range parent.Children {
				if child.Token != runtimeItemChildToken {
					continue
				}
				if len(child.Body) == 0 {
					retired = append(retired, fmt.Sprintf("%016x", child.Key))
				}
				if child.Key == 0x60000019f99998ce {
					state, err := DecodeRuntimeItemState(child.Body)
					if err != nil || state.Objectives[0] != value {
						t.Fatal("retry restored stale objective state", state.Objectives, err)
					}
					progressFound = true
				}
			}
		}
		if !progressFound || !reflect.DeepEqual(retired, []string{completedKey}) || retired[0] == unrelated.RuntimeKeyHex {
			t.Fatal("delivery lost scoped retirement/current state or injected historical deletion", retired, progressFound)
		}
		var deliveryError error
		if index == 0 {
			deliveryError = io.ErrUnexpectedEOF
		}
		batch.done <- deliveryError
		if err := <-result; !errors.Is(err, deliveryError) {
			t.Fatal("whole-write failure was not retained", err)
		}
	}
}
