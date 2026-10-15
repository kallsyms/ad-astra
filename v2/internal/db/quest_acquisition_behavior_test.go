package db

import (
	"encoding/json"
	"fmt"
	"reflect"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func findQuestProgressKind(t *testing.T, states []QuestProgress, kind uint16) QuestProgress {
	t.Helper()
	for _, state := range states {
		if state.Definition.RawKind == kind {
			return state
		}
	}
	t.Fatalf("owned quest kind %d missing: %+v", kind, states)
	return QuestProgress{}
}

func setQuestCharacterRank(t *testing.T, store *Store, cid string, rank int) {
	t.Helper()
	definition, known := investment.ProgressionByHash(investment.ProgressionCharacterLevel)
	if !known || rank > len(definition.Steps) {
		t.Fatal("source character progression missing")
	}
	var xp int64
	for _, amount := range definition.Steps[:rank] {
		xp += amount
	}
	if _, err := store.db.ExecContext(t.Context(), `INSERT INTO reward_progressions(character_id,slot,value0,value1,value2) VALUES(?,?,?,0,0) ON CONFLICT(character_id,slot) DO UPDATE SET value0=excluded.value0`, cid, definition.Slot, xp); err != nil {
		t.Fatal(err)
	}
}

func TestQuestUnresolvedPredicateKeepsThreeValuedLogic(t *testing.T) {
	store, account, cid, _ := freshQuestCharacterStore(t)
	tx, err := store.db.BeginTx(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	character, err := questCharacterTx(t.Context(), tx, account, cid, false)
	if err != nil {
		t.Fatal(err)
	}
	unknown := investment.QuestEligibility{UnresolvedRuntimeFlags: []uint16{5637}}
	trueBranch := investment.QuestEligibility{Class: ptrQuestClass(investment.ClassTitan)}
	falseBranch := investment.QuestEligibility{Class: ptrQuestClass(investment.ClassHunter)}
	for _, fixture := range []struct {
		name      string
		condition investment.QuestEligibility
		expected  questPredicate
	}{
		{"unknown", unknown, questPredicate{}},
		{"not-unknown", investment.QuestEligibility{Not: &unknown}, questPredicate{}},
		{"known-true-or-unknown", investment.QuestEligibility{AnyOf: []investment.QuestEligibility{unknown, trueBranch}}, questPredicate{matches: true, known: true}},
		{"false-or-unknown", investment.QuestEligibility{AnyOf: []investment.QuestEligibility{falseBranch, unknown}}, questPredicate{}},
		{"true-and-unknown", investment.QuestEligibility{AllOf: []investment.QuestEligibility{trueBranch, unknown}}, questPredicate{}},
		{"false-and-unknown", investment.QuestEligibility{AllOf: []investment.QuestEligibility{unknown, falseBranch}}, questPredicate{known: true}},
	} {
		t.Run(fixture.name, func(t *testing.T) {
			result, err := questEligibilityTx(t.Context(), tx, account, cid, character, fixture.condition, 0)
			if err != nil || result != fixture.expected {
				t.Fatal("native predicate uncertainty changed", result, fixture.expected, err)
			}
		})
	}
}

func ptrQuestClass(class investment.Class) *investment.Class { return &class }

func TestOwnedTalentRequirementDoesNotInventPathAcquisition(t *testing.T) {
	// The installed grids declare these Super nodes. The Path acquisition timing
	// remains unqualified, so this tests the generic owned-talent predicate without
	// treating that predicate as authority to grant a Path.
	for _, fixture := range []struct {
		class string
		kind  uint16
		grid  uint32
		node  int
	}{
		{"hunter", 38829, 1354605290, 19},
		{"hunter", 38839, 4105408709, 20},
		{"titan", 38849, 4027063972, 20},
		{"titan", 38859, 1457455054, 20},
		{"warlock", 38869, 329013260, 20},
		{"warlock", 38879, 2164667995, 20},
	} {
		t.Run(fmt.Sprint(fixture.kind), func(t *testing.T) {
			store, _, _, _ := freshQuestCharacterStore(t)
			created, err := store.CreateCharacter(t.Context(), CreateCharacterInput{Class: fixture.class, Race: "human", Gender: "masculine"})
			if err != nil {
				t.Fatal(err)
			}
			account, cid := created.Character.AccountID, created.Character.ID
			items, err := store.ItemsForCharacter(t.Context(), cid)
			if err != nil {
				t.Fatal(err)
			}
			var subclass Item
			for _, item := range items {
				definition, known := investment.APIItemByRawKind(uint16(item.RawBAPKind))
				if known && definition.TalentGridHash == fixture.grid {
					subclass = item
				}
			}
			if subclass.ID == "" {
				t.Fatal("source starter subclass missing")
			}
			matches := func(characterID string) bool {
				t.Helper()
				tx, err := store.db.BeginTx(t.Context(), nil)
				if err != nil {
					t.Fatal(err)
				}
				defer tx.Rollback()
				character, err := questCharacterTx(t.Context(), tx, account, characterID, false)
				if err != nil {
					t.Fatal(err)
				}
				predicate, err := questEligibilityTx(t.Context(), tx, account, characterID, character, investment.QuestEligibility{Talents: []investment.QuestTalentRequirement{{GridHash: fixture.grid, NodeIndex: fixture.node, MinAcquiredStep: 1}}}, 0)
				if err != nil || !predicate.known {
					t.Fatal("owned talent baseline unavailable", predicate, err)
				}
				return predicate.matches
			}
			if matches(cid) {
				t.Fatal("subclass ownership/equipment counted as acquiring its Super")
			}
			talents, err := store.ItemTalents(t.Context(), subclass.ID)
			if err != nil || talents.Nodes[fixture.node] != 0 {
				t.Fatal("fixture Super already acquired", talents, err)
			}
			talents.Nodes[fixture.node] = 1
			write := func() {
				encoded, _ := json.Marshal(talents)
				if _, err := store.db.ExecContext(t.Context(), `UPDATE item_talent_state SET state_json=? WHERE item_id=?`, string(encoded), subclass.ID); err != nil {
					t.Fatal(err)
				}
			}
			grid := talents.Grid
			talents.Grid = -1
			write()
			if matches(cid) {
				t.Fatal("talent node borrowed another grid")
			}
			talents.Grid = grid
			write()
			other, err := store.CreateCharacter(t.Context(), CreateCharacterInput{Class: fixture.class, Race: "human", Gender: "masculine"})
			if err != nil {
				t.Fatal(err)
			}
			if matches(other.Character.ID) {
				t.Fatal("other character borrowed acquired Super")
			}
			if _, _, err := store.ReconcileQuestConditions(t.Context(), "foreign-account", cid); err == nil {
				t.Fatal("foreign account inspected acquired Super")
			}
			if !matches(cid) {
				t.Fatal("actual acquired source node did not satisfy owned-talent predicate")
			}
			result, applied, err := store.ReconcileQuestConditions(t.Context(), account, cid)
			if err != nil || applied || len(result.Acquisitions) != 0 || len(result.GrantedKeys) != 0 {
				t.Fatal("provisional Path acquisition hypothesis became executable", result, applied, err)
			}
			receipts, err := store.ListQuestAcquisitions(t.Context(), cid)
			if err != nil || len(receipts) != 0 {
				t.Fatal("provisional Path acquisition produced durable receipt", receipts, err)
			}
		})
	}
}

func TestAlreadyLevelFortyLegendTurnInAcquiresNextParentOnce(t *testing.T) {
	store, account, cid, path := freshQuestCharacterStore(t)
	setQuestCharacterRank(t, store, cid, 40)
	// Actual Titan level-30 final step/native tuple and level-40 first step.
	definition, _ := investment.APIItemByRawKind(38780)
	const key = "6001ff0000000300"
	if _, err := store.GrantItem(t.Context(), GrantItemInput{OwnerAccountID: account, CharacterID: cid, RuntimeKeyHex: key, RawBAPKind: 38780, PublicHash: int64(definition.Hash), Bucket: "quest", Container: "inventory", StackCount: 1}); err != nil {
		t.Fatal(err)
	}
	initializeMissionQuest(t, store, cid, key, 38780)
	request := QuestVendorActionRequest{AccountID: account, CharacterID: cid, RequestID: "legend-native/7", Vendor: 9, Event: 7, Action: 0, Sale: 117}
	result, applied, err := store.ApplyQuestVendorActionRequest(t.Context(), request)
	if err != nil || !applied || result.Claim == nil || len(result.Claim.Acquisitions) != 1 || result.Claim.Acquisitions[0].RawKind != 38782 {
		t.Fatal("already40 character lost level40 Legend acquisition", result, applied, err)
	}
	states, _ := store.ListQuestProgress(t.Context(), cid)
	next := findQuestProgressKind(t, states, 38782)
	if next.Values != [8]int32{} {
		t.Fatal("cross-parent grant fabricated level40 objective progress", next)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	store, err = openBackendStore(t, t.Context(), path, "")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	retry, applied, err := store.ApplyQuestVendorActionRequest(t.Context(), request)
	if err != nil || applied || !reflect.DeepEqual(result, retry) {
		t.Fatal("Legend turn-in retry duplicated reward/acquisition", retry, applied, err)
	}
}

func TestConcurrentZeroRewardQuestRecoveryWithUnknownNativeBaseline(t *testing.T) {
	store, account, cid, _ := freshQuestCharacterStore(t)
	if _, err := store.UpdateCharacterProgression(t.Context(), cid, map[string]any{investment.NativeValuesProgressionKey: nil}); err != nil {
		t.Fatal(err)
	}
	states, _ := store.ListQuestProgress(t.Context(), cid)
	writeCompleteQuestSnapshot(t, store, cid, states[0].RuntimeKeyHex, 0x9755, "")
	var applied atomic.Int32
	errors := make(chan error, 8)
	start := make(chan struct{})
	var wait sync.WaitGroup
	for range 8 {
		wait.Add(1)
		go func() {
			defer wait.Done()
			<-start
			result, changed, err := store.ReconcileQuestTransitions(t.Context(), account, cid)
			if result.NativeValuesUpdated {
				errors <- fmt.Errorf("unknown native baseline synthesized")
				return
			}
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
			t.Fatal("concurrent serializable recovery failed", err)
		}
	}
	claims, err := store.ListQuestRewardClaims(t.Context(), cid)
	if err != nil || applied.Load() != 1 || len(claims) != 1 || claims[0].Marks != 0 || claims[0].Glimmer != 0 || len(claims[0].GrantedItems) != 0 {
		t.Fatal("concurrent zero reward transition duplicated effects", applied.Load(), claims, err)
	}
}

func TestCurrentQuestConditionsPreserveImportedCompletedParent(t *testing.T) {
	store, account, cid, _ := freshQuestCharacterStore(t)
	setQuestCharacterRank(t, store, cid, 40)
	const key = "6001ff0000000500"
	if _, err := store.GrantItem(t.Context(), GrantItemInput{OwnerAccountID: account, CharacterID: cid, RuntimeKeyHex: key, RawBAPKind: 38771, PublicHash: 0, Bucket: "quest", Container: "inventory", StackCount: 1}); err != nil {
		t.Fatal(err)
	}
	initializeMissionQuest(t, store, cid, key, 38771)
	if _, err := store.db.ExecContext(t.Context(), `INSERT INTO imported_quest_history(character_id,public_hash,source_json) VALUES(?,236529542,'{"completed":true}')`, cid); err != nil {
		t.Fatal(err)
	}
	before, _ := store.ListQuestProgress(t.Context(), cid)
	result, applied, err := store.ReconcileQuestConditions(t.Context(), account, cid)
	if err != nil || applied || len(result.Claims) != 0 || len(result.Acquisitions) != 0 {
		t.Fatal("login current conditions revived completed imported parent", result, applied, err)
	}
	after, _ := store.ListQuestProgress(t.Context(), cid)
	if !reflect.DeepEqual(before, after) {
		t.Fatal("completed imported parent counter changed", before, after)
	}
	if _, err := store.db.ExecContext(t.Context(), `UPDATE quest_progress SET policy_version='old-source-version' WHERE runtime_key_hex=?`, key); err != nil {
		t.Fatal(err)
	}
	if _, _, err := store.ReconcileQuestConditions(t.Context(), account, cid); err == nil {
		t.Fatal("completed parent hid incompatible stored definition version")
	}
}
