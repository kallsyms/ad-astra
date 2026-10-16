package db

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"math"
	"reflect"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func questLootFixture(t *testing.T, owned bool) (*Store, string, string, string, QuestCombatFactRequest, string) {
	t.Helper()
	store, account, cid, path := freshQuestCharacterStore(t)
	character, err := store.Character(t.Context(), cid)
	if err != nil {
		t.Fatal(err)
	}
	key, err := strconv.ParseUint(character.RuntimeKeyHex, 16, 64)
	if err != nil {
		t.Fatal(err)
	}
	const instance = "source-venus-patrol"
	if err := game.CreateUnscriptedActivityWithHash(t.Context(), instance, account+"/"+cid, "venus-patrol", 2045385030, store); err != nil {
		t.Fatal(err)
	}
	quest := "6001ff0000000600"
	if owned {
		grantShiplinkQuest(t, store, account, cid, quest)
	}
	return store, account, cid, path, QuestCombatFactRequest{AccountID: account, CharacterID: cid, InstanceID: instance, EventID: "native-kill/1", Destination: "venus", CombatantHash: 0xf0b819f4, PayloadSHA256: fmt.Sprintf("%x", sha256.Sum256([]byte("qualified Vandal native incident"))), SourceSerial: 1, SourceCharacter: key, LifetimeID: "native-c03-admission/owned-world/7"}, quest
}

func grantShiplinkQuest(t *testing.T, store *Store, account, cid, key string) {
	t.Helper()
	if _, err := store.GrantItem(t.Context(), GrantItemInput{OwnerAccountID: account, CharacterID: cid, RuntimeKeyHex: key, RawBAPKind: 39118, PublicHash: 661390093, Bucket: "quest", Container: "inventory", StackCount: 1}); err != nil {
		t.Fatal(err)
	}
	initializeMissionQuest(t, store, cid, key, 39118)
}

func lootPickup(request QuestCombatFactRequest, allocation QuestLootAllocation, context string) QuestLootPickupRequest {
	return QuestLootPickupRequest{AccountID: request.AccountID, CharacterID: request.CharacterID, RequestID: context, InstanceID: request.InstanceID, LifetimeID: request.LifetimeID, Category: allocation.Category, SourceSerial: allocation.SourceSerial, SourceCharacter: allocation.SourceCharacter, AllocationID: allocation.AllocationID}
}

func TestQuestLootRequiresRealPickupAndOriginalStep(t *testing.T) {
	store, account, cid, path, request, key := questLootFixture(t, true)
	// Source quantity4 is a physical Shiplink descriptor.26 pending drops let
	// the last pickup test replacement rather than a mutable revision pin.
	for index := 1; index <= 26; index++ {
		request.EventID, request.SourceSerial = fmt.Sprintf("native-kill/%d", index), int32(index)
		result, applied, err := store.RecordQuestPersonalKill(t.Context(), request)
		if err != nil || !applied || !result.LootUpdated || len(result.Claims) != 0 || len(result.GrantedKeys) != 0 {
			t.Fatal("qualifying kill did not allocate only physical loot", result, applied, err)
		}
	}
	states, _ := store.ListQuestProgress(t.Context(), cid)
	if findQuestProgressKind(t, states, 39118).Values != [8]int32{} {
		t.Fatal("kill directly credited the pickup objective")
	}
	state, err := store.ListQuestLootState(t.Context(), account, cid, request.InstanceID, request.LifetimeID)
	if err != nil || len(state.Slots) != 26 || state.Counter != 27 {
		t.Fatal("source64-slot allocation state missing", state, err)
	}
	var first QuestVendorActionResult
	for index, allocation := range state.Slots {
		if allocation.RawKind != 0x8c35 || allocation.Quantity != 4 || allocation.Category != 5 {
			t.Fatal("physical loot source descriptor changed", allocation)
		}
		result, applied, err := store.PickupQuestLoot(t.Context(), lootPickup(request, allocation, fmt.Sprintf("native-pickup/%d", index)))
		if err != nil || !applied || !result.LootUpdated {
			t.Fatal("actual original-bound pickup failed", result, applied, err)
		}
		if index == 0 {
			first = result
		}
		if index < 24 {
			states, _ := store.ListQuestProgress(t.Context(), cid)
			if findQuestProgressKind(t, states, 39118).Values[0] != int32((index+1)*4) {
				t.Fatal("pending drops pinned a mutable objective revision", states)
			}
		} else if index == 24 {
			if result.Claim == nil || result.Claim.RuntimeKeyHex != key || result.Claim.CompletedProgress.Values[0] != 100 {
				t.Fatal("25 real pickups did not complete exactly100", result)
			}
		} else if len(result.Claims) != 0 {
			t.Fatal("old pending drop borrowed the successor step", result)
		}
	}
	var inventory int
	if err := store.db.QueryRowContext(t.Context(), `SELECT COUNT(*) FROM items WHERE character_id=? AND raw_bap_kind=35893`, cid).Scan(&inventory); err != nil || inventory != 0 {
		t.Fatal("hidden quest material became an invented inventory reward", inventory, err)
	}
	states, _ = store.ListQuestProgress(t.Context(), cid)
	if next := findQuestProgressKind(t, states, 39119); next.Values != [8]int32{} {
		t.Fatal("pickup completion invented successor credit", next)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	store, err = openBackendStore(t, t.Context(), path, "")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	retry, applied, err := store.PickupQuestLoot(t.Context(), lootPickup(request, state.Slots[0], "native-pickup/0"))
	if err != nil || applied || !reflect.DeepEqual(first, retry) {
		t.Fatal("pickup reconnect replay changed the original once decision", retry, applied, err)
	}
	cleared, err := store.ListQuestLootState(t.Context(), account, cid, request.InstanceID, request.LifetimeID)
	if err != nil || len(cleared.Slots) != 26 {
		t.Fatal("consumed native slots disappeared from retry state", cleared, err)
	}
	for _, allocation := range cleared.Slots {
		if allocation.RawKind != -1 || allocation.Quantity != 0 || allocation.Category != 0 || allocation.SourceCharacter != 0 || allocation.AllocationID != 0 {
			t.Fatal("consumed bauble retained a live nonce", allocation)
		}
	}
}

func TestQuestLootConcurrentNativeRequestsConsumeOneAllocation(t *testing.T) {
	store, account, cid, _, request, _ := questLootFixture(t, true)
	if _, _, err := store.RecordQuestPersonalKill(t.Context(), request); err != nil {
		t.Fatal(err)
	}
	state, err := store.ListQuestLootState(t.Context(), account, cid, request.InstanceID, request.LifetimeID)
	if err != nil || len(state.Slots) != 1 {
		t.Fatal("one original drop required", state, err)
	}
	var applied atomic.Int32
	var wait sync.WaitGroup
	errors := make(chan error, 8)
	start := make(chan struct{})
	for index := range 8 {
		wait.Add(1)
		go func() {
			defer wait.Done()
			<-start
			_, changed, err := store.PickupQuestLoot(t.Context(), lootPickup(request, state.Slots[0], fmt.Sprintf("native-context/%d", index)))
			if changed {
				applied.Add(1)
			}
			errors <- err
		}()
	}
	close(start)
	wait.Wait()
	close(errors)
	for err := range errors {
		if err != nil {
			t.Fatal("concurrent native pickup failed", err)
		}
	}
	progress, err := store.ListQuestProgress(t.Context(), cid)
	if err != nil || applied.Load() != 1 || findQuestProgressKind(t, progress, 39118).Values[0] != 4 {
		t.Fatal("concurrent contexts consumed one bauble more than once", applied.Load(), progress, err)
	}
	state, err = store.ListQuestLootState(t.Context(), account, cid, request.InstanceID, request.LifetimeID)
	if err != nil || state.Counter != 2 || len(state.Slots) != 1 || state.Slots[0].RawKind != -1 {
		t.Fatal("concurrent pickup changed allocation identity", state, err)
	}
}

func TestQuestLootEmptyDecisionNonceAndRestartBoundaries(t *testing.T) {
	store, account, cid, _, request, key := questLootFixture(t, false)
	if result, applied, err := store.RecordQuestPersonalKill(t.Context(), request); err != nil || applied || result.LootUpdated {
		t.Fatal("unowned quest allocated loot", result, applied, err)
	}
	grantShiplinkQuest(t, store, account, cid, key)
	if result, applied, err := store.RecordQuestPersonalKill(t.Context(), request); err != nil || applied || result.LootUpdated {
		t.Fatal("old EMPTY kill acquired later quest membership", result, applied, err)
	}
	request.EventID, request.SourceSerial = "native-kill/2", 2
	if _, applied, err := store.RecordQuestPersonalKill(t.Context(), request); err != nil || !applied {
		t.Fatal("fresh owned source did not allocate", applied, err)
	}
	state, _ := store.ListQuestLootState(t.Context(), account, cid, request.InstanceID, request.LifetimeID)
	pickup := lootPickup(request, state.Slots[0], "native-pickup/2")
	for _, variant := range []string{"serial", "character", "lifetime", "category", "account"} {
		wrong := pickup
		switch variant {
		case "serial":
			wrong.SourceSerial++
		case "character":
			wrong.SourceCharacter++
		case "lifetime":
			wrong.LifetimeID = "new-native-c03/restarted-world/7"
		case "category":
			wrong.Category = 4
		case "account":
			wrong.AccountID = "foreign-account"
		}
		if _, _, err := store.PickupQuestLoot(t.Context(), wrong); err == nil {
			t.Fatal("pickup borrowed a different bound identity", variant)
		}
	}
	if restarted, err := store.ListQuestLootState(t.Context(), account, cid, request.InstanceID, "new-native-c03/restarted-world/7"); err != nil || len(restarted.Slots) != 0 {
		t.Fatal("old death-ring allocation projected into a restarted native lifetime", restarted, err)
	}
	if _, err := store.ReplaceDebugItem(t.Context(), cid, key, nil); err != nil {
		t.Fatal(err)
	}
	grantShiplinkQuest(t, store, account, cid, "6001ff0000000601")
	if result, applied, err := store.PickupQuestLoot(t.Context(), pickup); err != nil || !applied || len(result.Claims) != 0 {
		t.Fatal("abandoned original bauble could not retire without credit", result, applied, err)
	}
	states, _ := store.ListQuestProgress(t.Context(), cid)
	if findQuestProgressKind(t, states, 39118).Values != [8]int32{} {
		t.Fatal("old allocation credited a reacquired runtime step")
	}
	changed := pickup
	changed.AllocationID++
	if _, _, err := store.PickupQuestLoot(t.Context(), changed); err == nil {
		t.Fatal("actual pickup request identity accepted a changed nonce")
	}
}

func TestQuestLootCapacityAndNonceExhaustionKeepOriginalNoDrop(t *testing.T) {
	store, account, cid, _, request, _ := questLootFixture(t, true)
	for index := 1; index <= 64; index++ {
		request.EventID, request.SourceSerial = fmt.Sprintf("native-kill/%d", index), int32(index)
		if _, applied, err := store.RecordQuestPersonalKill(t.Context(), request); err != nil || !applied {
			t.Fatal("bounded source slot unavailable", index, applied, err)
		}
	}
	request.EventID, request.SourceSerial = "native-kill/65", 65
	if result, applied, err := store.RecordQuestPersonalKill(t.Context(), request); err != nil || applied || result.LootUpdated {
		t.Fatal("full optional ring blocked native combat or evicted a slot", result, applied, err)
	}
	state, _ := store.ListQuestLootState(t.Context(), account, cid, request.InstanceID, request.LifetimeID)
	if len(state.Slots) != 64 || state.Counter != 65 {
		t.Fatal("source capacity silently exceeded", state)
	}
	if _, _, err := store.PickupQuestLoot(t.Context(), lootPickup(request, state.Slots[0], "native-pickup/free-slot")); err != nil {
		t.Fatal(err)
	}
	if result, applied, err := store.RecordQuestPersonalKill(t.Context(), request); err != nil || applied || result.LootUpdated {
		t.Fatal("old full-ring EMPTY decision became a delayed drop", result, applied, err)
	}
	request.EventID, request.SourceSerial = "native-kill/66", 66
	if _, applied, err := store.RecordQuestPersonalKill(t.Context(), request); err != nil || !applied {
		t.Fatal("fresh source could not reuse a consumed slot", applied, err)
	}
	state, _ = store.ListQuestLootState(t.Context(), account, cid, request.InstanceID, request.LifetimeID)
	if state.Slots[0].AllocationID != 65 || state.Counter != 66 {
		t.Fatal("slot reuse reused an old nonce", state.Slots[0], state.Counter)
	}
	if _, _, err := store.PickupQuestLoot(t.Context(), lootPickup(request, state.Slots[1], "native-pickup/second-free")); err != nil {
		t.Fatal(err)
	}
	if _, err := store.db.ExecContext(t.Context(), `UPDATE quest_loot_counters SET next_allocation_id=? WHERE character_id=?`, int64(math.MaxInt32), cid); err != nil {
		t.Fatal(err)
	}
	request.EventID, request.SourceSerial = "native-kill/exhausted", 67
	if result, applied, err := store.RecordQuestPersonalKill(t.Context(), request); err != nil || applied || result.LootUpdated {
		t.Fatal("exhausted optional IDs blocked a legitimate native kill", result, applied, err)
	}
	// The same exhausted optional resource must not roll back an authored event.
	const instance = "authored-native-source"
	snapshot := game.Snapshot{ID: instance, Owner: account + "/" + cid, Activity: "venus-patrol", ActivityHash: 2045385030, ScriptHash: "fixture-script", State: map[string]any{"kills": 0}}
	body, _ := json.Marshal(snapshot)
	if err := store.CommitGameState(t.Context(), instance, 0, body, []byte(`{}`), "created"); err != nil {
		t.Fatal(err)
	}
	snapshot.State["kills"] = 1
	body, _ = json.Marshal(snapshot)
	event, _ := json.Marshal(game.Event{ID: "actual-native-kill", Type: "combat.report", Data: map[string]any{"kind": "kill", "quest_combat_fact": QuestCombatEvidence{Destination: request.Destination, CombatantHash: request.CombatantHash, PayloadSHA256: request.PayloadSHA256, SourceSerial: 68, SourceCharacter: request.SourceCharacter, LifetimeID: "other-current-native-admission/1"}}})
	if err := store.CommitGameState(t.Context(), instance, 1, body, event, "actual-native-kill"); err != nil {
		t.Fatal("optional nonce exhaustion rolled back actual combat CAS", err)
	}
	if seen, err := store.GameEventSeen(t.Context(), instance, "actual-native-kill", 2); err != nil || !seen {
		t.Fatal("genuine native kill receipt lost at optional loot limit", seen, err)
	}
}

// The attached and ambient streams can report the same native kill under
// different event identities. That occurrence allocates one bauble.
func TestQuestLootStreamAliasesOfOneKillAllocateOnce(t *testing.T) {
	store, account, cid, _, request, _ := questLootFixture(t, true)
	if _, applied, err := store.RecordQuestPersonalKill(t.Context(), request); err != nil || !applied {
		t.Fatal("first report did not allocate", applied, err)
	}
	alias := request
	alias.EventID = "combat/ambient/0000000000000002/admission/kill/1"
	result, applied, err := store.RecordQuestPersonalKill(t.Context(), alias)
	if err != nil || applied || result.LootUpdated {
		t.Fatal("alias of the same native kill allocated again", result, applied, err)
	}
	state, err := store.ListQuestLootState(t.Context(), account, cid, request.InstanceID, request.LifetimeID)
	if err != nil || len(state.Slots) != 1 {
		t.Fatal("one native kill produced several allocations", len(state.Slots), err)
	}
}
