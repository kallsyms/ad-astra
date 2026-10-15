package db

import (
	"encoding/json"
	"reflect"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestWarsatComponentsRequireOriginalCoreAndKeepOriginalDecisions(t *testing.T) {
	for _, trial := range []struct {
		planet, activity string
		kind, history    uint16
	}{{"earth", "cosmodrome-patrol", 37369, 5096}, {"moon", "moon-patrol", 37370, 5097}, {"mars", "mars-patrol", 37371, 5098}} {
		t.Run(trial.planet, func(t *testing.T) {
			store, account, cid, _ := freshQuestCharacterStore(t)
			instance := "warsat-patrol-" + trial.planet
			snapshot := game.Snapshot{ID: instance, Owner: account + "/" + cid, Activity: trial.activity, State: map[string]any{}}
			raw, err := json.Marshal(snapshot)
			if err != nil {
				t.Fatal(err)
			}
			if err := store.CommitGameState(t.Context(), instance, 0, raw, []byte(`{}`)); err != nil {
				t.Fatal(err)
			}
			request := RelicWarsatCompletionRequest{AccountID: account, CharacterID: cid, InstanceID: instance, EventID: "controller/map/occurrence-1", Planet: trial.planet, CompletedAtUnixMilli: time.Now().UnixMilli()}
			empty, applied, err := store.ApplyRelicWarsatCompletion(t.Context(), request)
			if err != nil || !applied || len(empty.GrantedKeys) != 0 {
				t.Fatal("unowned core received component", empty, applied, err)
			}
			core := grantRelicFixture(t, store, account, cid, 37366)
			if replay, applied, err := store.ApplyRelicWarsatCompletion(t.Context(), request); err != nil || applied || !reflect.DeepEqual(empty, replay) {
				t.Fatal("old Warsat gained later core ownership", replay, applied, err)
			}
			request.EventID = "controller/map/occurrence-2"
			request.CompletedAtUnixMilli = time.Now().UnixMilli()
			receipt, applied, err := store.ApplyRelicWarsatCompletion(t.Context(), request)
			if err != nil || !applied || len(receipt.GrantedKeys) != 1 || len(receipt.RetiredKeys) != 0 {
				t.Fatal("qualified Warsat omitted component", receipt, applied, err)
			}
			item, err := store.ItemByRuntimeKey(t.Context(), receipt.GrantedKeys[0])
			if err != nil || item.RawBAPKind != int(trial.kind) || readRelicHistory(t, store, cid, trial.history) != 3 {
				t.Fatal("wrong planet component or history", item, err)
			}
			if _, err := store.ItemByRuntimeKey(t.Context(), core); err != nil {
				t.Fatal("Warsat consumed original core", err)
			}
			if replay, applied, err := store.ApplyRelicWarsatCompletion(t.Context(), request); err != nil || applied || !reflect.DeepEqual(receipt, replay) {
				t.Fatal("delivery retry changed component", replay, applied, err)
			}
			request.EventID = "controller/map/occurrence-3"
			if repeat, _, err := store.ApplyRelicWarsatCompletion(t.Context(), request); err != nil || len(repeat.GrantedKeys) != 0 {
				t.Fatal("another Warsat duplicated component", repeat, err)
			}
		})
	}
}

func TestWarsatComponentRejectsStrikeAndContradictoryPlanet(t *testing.T) {
	store, account, cid, _ := freshQuestCharacterStore(t)
	grantRelicFixture(t, store, account, cid, 37366)
	for _, trial := range []struct {
		activity, planet string
	}{{"fallen-saber", "earth"}, {"moon-patrol", "earth"}, {"venus-patrol", "venus"}} {
		instance := trial.activity + "-" + trial.planet
		snapshot := game.Snapshot{ID: instance, Owner: account + "/" + cid, Activity: trial.activity, State: map[string]any{}}
		raw, _ := json.Marshal(snapshot)
		if err := store.CommitGameState(t.Context(), instance, 0, raw, []byte(`{}`)); err != nil {
			t.Fatal(err)
		}
		if _, _, err := store.ApplyRelicWarsatCompletion(t.Context(), RelicWarsatCompletionRequest{AccountID: account, CharacterID: cid, InstanceID: instance, EventID: "warsat", Planet: trial.planet, CompletedAtUnixMilli: time.Now().UnixMilli()}); err == nil {
			t.Fatal("unqualified patrol identity accepted", trial)
		}
	}
	for _, flag := range []uint16{5096, 5097, 5098} {
		if readRelicHistory(t, store, cid, flag) == 3 {
			t.Fatal("unqualified completion changed component history", flag)
		}
	}
}

func TestWarsatDelayedFirstDecisionDoesNotObserveLaterCore(t *testing.T) {
	store, account, cid, _ := freshQuestCharacterStore(t)
	snapshot := game.Snapshot{ID: "delayed-warsat", Owner: account + "/" + cid, Activity: "moon-patrol", State: map[string]any{}}
	raw, err := json.Marshal(snapshot)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.CommitGameState(t.Context(), snapshot.ID, 0, raw, []byte(`{}`)); err != nil {
		t.Fatal(err)
	}
	// Model a failed DB delivery without creating a decision. The controller
	// preserves its original terminal clock; acquiring the core during the
	// retry interval cannot make that earlier physical event eligible.
	terminal := time.Now().Add(-time.Hour).UnixMilli()
	grantRelicFixture(t, store, account, cid, 37366)
	request := RelicWarsatCompletionRequest{AccountID: account, CharacterID: cid, InstanceID: snapshot.ID, EventID: "frozen-success", Planet: "moon", CompletedAtUnixMilli: terminal}
	receipt, applied, err := store.ApplyRelicWarsatCompletion(t.Context(), request)
	if err != nil || !applied || len(receipt.GrantedKeys) != 0 || readRelicHistory(t, store, cid, 5097) == 3 {
		t.Fatal("delayed source gained later core ownership", receipt, applied, err)
	}
	request.CompletedAtUnixMilli = time.Now().UnixMilli()
	if _, _, err := store.ApplyRelicWarsatCompletion(t.Context(), request); err == nil {
		t.Fatal("same physical event changed its terminal clock")
	}
}
