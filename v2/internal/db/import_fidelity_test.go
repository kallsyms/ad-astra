package db

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/identity"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func importedWeapon(t *testing.T) identity.Item {
	t.Helper()
	raw, err := os.ReadFile("testdata/bungie_weapon_roll.json")
	if err != nil {
		t.Fatal(err)
	}
	var item identity.Item
	if err = json.Unmarshal(raw, &item); err != nil {
		t.Fatal(err)
	}
	return item
}
func TestImportRandomRollUsesPropertiesNotAPIStepAsAcquiredStep(t *testing.T) {
	i := importedWeapon(t)
	d, _ := investment.APIItemByHash(i.Hash)
	state, err := importTalents(i, d)
	if err != nil {
		t.Fatal(err)
	}
	if state.Grid != 326 || state.Progression != 228 || state.XP != [3]int32{180, 0, 180} {
		t.Fatal(state)
	}
	// The live API's second sight and Grenadier remain available but inactive.
	// Native nodes are acquired-step counts; properties are in separate variables.
	if state.Rolls != [8]byte{0, 1, 1, 1, 0, 2, 0, 0} {
		t.Fatal(state.Rolls)
	}
	var active [36]byte
	active[0] = 1
	active[5] = 1
	if state.Nodes != active {
		t.Fatal(state.Nodes)
	}
	// Provider order does not address wire slots.
	for a, b := 0, len(i.Nodes)-1; a < b; a, b = a+1, b-1 {
		i.Nodes[a], i.Nodes[b] = i.Nodes[b], i.Nodes[a]
	}
	reordered, err := importTalents(i, d)
	if err != nil || reordered != state {
		t.Fatal(reordered, err)
	}
	i.Nodes[0].Step = 1000
	if _, err = importTalents(i, d); err == nil {
		t.Fatal("accepted unavailable perk")
	}
}

func TestImportSubclassMatchesRetailTalentState(t *testing.T) {
	// Hardware 20260529-003132 selected inventory: Striker, 3210 XP,
	// active 9/12/15/24; ability slots 0/2/4 bind nodes 15/9/12.
	d, _ := investment.APIItemByRawKind(0x82c6)
	g, _ := investment.TalentGridByHash(d.TalentGridHash)
	item := identity.Item{Hash: d.Hash, TalentGridHash: d.TalentGridHash, Progression: &identity.Progression{Hash: g.ProgressionHash, Current: 3210}}
	for n := range 30 {
		item.Nodes = append(item.Nodes, identity.TalentNode{Hash: uint32(n), Activated: n == 9 || n == 12 || n == 15 || n == 24})
	}
	state, err := importTalents(item, d)
	if err != nil {
		t.Fatal(err)
	}
	if state.Grid != 132 || state.Progression != 109 || state.Abilities != [5][3]int8{{15, 0, 0}, {-1, -1, -1}, {9, 0, 0}, {-1, -1, -1}, {12, 0, 0}} {
		t.Fatal(state)
	}
}

func TestImportedQuestAndRollSurviveRestartAndFurtherProgress(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "import.sqlite")
	root, err := openBackendStore(t, ctx, path, "none")
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	account, err := root.ResolveRPCNAccount(ctx, "issuer", "importer", "Importer")
	if err != nil {
		t.Fatal(err)
	}
	store, _ := root.WithAccount(ctx, account.ID)
	q, _ := investment.QuestByRawKind(0x9738)
	nine, kills := int32(9), int32(500)
	quest := identity.Item{Hash: q.PublicHash, ID: "quest", Stack: 1, State: 2, Objectives: []identity.ItemObjective{{Hash: q.Objectives[1].Hash, Progress: &kills, Complete: true}, {Hash: q.Objectives[0].Hash, Progress: &nine}}}
	snapshot := identity.Snapshot{MembershipType: 1, MembershipID: "member", Character: identity.Character{Base: identity.CharacterBase{MembershipID: "member", CharacterID: "source", ClassType: 0, RaceHash: 2803282938, GenderType: 1}, Level: 40}, Progression: json.RawMessage(`{"levelProgression":{"progressionHash":1716568313,"currentProgress":346000}}`), Inventory: identity.Inventory{Buckets: map[string][]identity.Bucket{"Equippable": {{Items: []identity.Item{importedWeapon(t)}}}, "Item": {{Items: []identity.Item{quest}}}}}}
	result, err := store.ImportBungieCharacter(ctx, snapshot)
	if err != nil || result.ImportedItems != 2 || len(result.Skipped) != 0 {
		t.Fatal(result, err)
	}
	talents, err := store.ItemTalentsForCharacter(ctx, result.CharacterID)
	talents = importedFirearmTalents(talents)
	if err != nil || len(talents) != 1 {
		t.Fatal(talents, err)
	}
	progress, err := store.ListQuestProgress(ctx, result.CharacterID)
	if err != nil || len(progress) != 1 || progress[0].Values != [8]int32{9, 500} {
		t.Fatal(progress, err)
	}
	tracked, err := store.APIItemTracked(ctx, progress[0].RuntimeKeyHex)
	if err != nil || !tracked {
		t.Fatal(tracked, err)
	}
	character, err := store.Character(ctx, result.CharacterID)
	if err != nil || character.Gender != "feminine" {
		t.Fatal(character, err)
	}
	values, err := investment.CharacterNativeValues(character.ProgressionJSON)
	if err != nil || values != nil {
		t.Fatal("import fabricated a native scalar baseline", values, err)
	}
	xp := missionQuestXP(t, store, result.CharacterID)
	questKey := progress[0].RuntimeKeyHex
	pickup := change(result.CharacterID, questKey, "pickup", "increment", QuestObjectiveChange{Hash: q.Objectives[0].Hash, Value: 1})
	p, applied, err := store.ApplyQuestProgress(ctx, pickup)
	if err != nil || !applied || p.Values != [8]int32{10, 500} || !p.ObjectivesComplete {
		t.Fatal(p, applied, err)
	}
	beforeClaim := assertQuestStepAdvanced(t, store, result.CharacterID, questKey, 0x9738, [8]int32{10, 500}, 0x9739, 2055602674)
	if beforeClaim.NativeValuesUpdated {
		t.Fatal("imported completion claimed to publish an unknown scalar baseline", beforeClaim)
	}
	assertQuestCreditPreservesCharacter(t, store, character)
	again, err := store.ImportBungieCharacter(ctx, snapshot)
	if err != nil || !again.AlreadyImported {
		t.Fatal(again, err)
	}
	if err = root.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := openBackendStore(t, ctx, path, "none")
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	states, err := reopened.ItemTalentsForCharacter(ctx, result.CharacterID)
	states = importedFirearmTalents(states)
	if err != nil || !reflect.DeepEqual(states, talents) {
		t.Fatal(states, err)
	}
	afterClaim := assertQuestStepAdvanced(t, reopened, result.CharacterID, questKey, 0x9738, [8]int32{10, 500}, 0x9739, 2055602674)
	if !reflect.DeepEqual(beforeClaim, afterClaim) {
		t.Fatal("restart changed imported completion receipt", beforeClaim, afterClaim)
	}
	progress, err = reopened.ListQuestProgress(ctx, result.CharacterID)
	if err != nil || len(progress) != 1 {
		t.Fatal("unexpected imported successor state", progress, err)
	}
	if p, applied, err := reopened.ApplyQuestProgress(ctx, pickup); err != nil || applied || !reflect.DeepEqual(p, beforeClaim.CompletedProgress) {
		t.Fatal("imported completion retry was not durable", p, applied, err)
	}
	after, err := reopened.ListQuestProgress(ctx, result.CharacterID)
	retriedClaim := assertQuestStepAdvanced(t, reopened, result.CharacterID, questKey, 0x9738, [8]int32{10, 500}, 0x9739, 2055602674)
	if err != nil || !reflect.DeepEqual(progress, after) || !reflect.DeepEqual(beforeClaim, retriedClaim) || !reflect.DeepEqual(xp, missionQuestXP(t, reopened, result.CharacterID)) {
		t.Fatal("imported completion retry changed successor, receipt or XP", err)
	}
	character, err = reopened.Character(ctx, result.CharacterID)
	if err != nil {
		t.Fatal(err)
	}
	values, err = investment.CharacterNativeValues(character.ProgressionJSON)
	if err != nil || values != nil {
		t.Fatal("restart or completion fabricated imported native values", values, err)
	}
}

func TestImportedObjectivesRejectMissingConflictingAndForeignCounters(t *testing.T) {
	q, _ := investment.QuestByRawKind(0x9738)
	zero := int32(0)
	neg := int32(-1)
	for _, objectives := range [][]identity.ItemObjective{
		nil,
		{{Hash: q.Objectives[0].Hash, Progress: &zero}},
		{{Hash: q.Objectives[0].Hash, Progress: &zero}, {Hash: q.Objectives[0].Hash, Progress: &zero}},
		{{Hash: q.Objectives[0].Hash, Progress: &neg}, {Hash: q.Objectives[1].Hash, Progress: &zero}},
		{{Hash: q.Objectives[0].Hash, Progress: &zero, Complete: true}, {Hash: q.Objectives[1].Hash, Progress: &zero}},
		{{Hash: 123, Progress: &zero}, {Hash: q.Objectives[1].Hash, Progress: &zero}},
	} {
		if _, err := importedQuestProgress(identity.Item{Objectives: objectives}, q); err == nil {
			t.Fatal("accepted", objectives)
		}
	}
	values, err := importedQuestProgress(identity.Item{Objectives: []identity.ItemObjective{{Hash: q.Objectives[0].Hash, Complete: true}, {Hash: q.Objectives[1].Hash, Complete: true}}}, q)
	if err != nil || values != [8]int32{10, 500} {
		t.Fatal(values, err)
	}
}

func TestImportAppearanceConvertsHashesAndReportsUnexportedChannels(t *testing.T) {
	// Hashes corresponding to the known 20260914 Awoken female create payload.
	raw := json.RawMessage(`{"personality":2166136261,"face":2695914757,"skinColor":1815484269,"lipColor":2844894634,"eyeColor":1511637746,"hairColor":2335728272,"featureColor":2166136261,"decalColor":1609827953,"wearHelmet":false,"hairIndex":8,"featureIndex":0,"decalIndex":2}`)
	profile, warnings, err := importAppearance(raw)
	if err != nil {
		t.Fatal(err)
	}
	b, err := CharacterAppearance(profile)
	if err != nil || len(b) != 30 {
		t.Fatalf("%s %v %v", profile, warnings, err)
	}
	if len(warnings) != 1 || !strings.Contains(warnings[0], "additional PS3 channels") {
		t.Fatal(warnings)
	}
	// Check exact fixed-width encoding independently of the encoder.
	got := func(at, width int) uint64 {
		var v uint64
		for n := range width {
			v = v<<1 | uint64(b[(at+n)/8]>>(7-(at+n)%8)&1)
		}
		return v
	}
	if got(0, 16) != 32768+551 || got(16, 8) != 128+8 || got(88, 16) != 32768+1764 || got(104, 16) != 32767 || got(120, 16) != 32767 || got(200, 32) != 0x811c9dc5 || got(232, 2) != 1 {
		t.Fatalf("appearance %x", b)
	}
}

func TestImportFailureRollsBackCharacterItemsAndReceipt(t *testing.T) {
	ctx := context.Background()
	root, err := openBackendStore(t, ctx, filepath.Join(t.TempDir(), "rollback.sqlite"), "none")
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	a, err := root.ResolveRPCNAccount(ctx, "issuer", "capacity", "Capacity")
	if err != nil {
		t.Fatal(err)
	}
	store, _ := root.WithAccount(ctx, a.ID)
	q, _ := investment.QuestByRawKind(0x9738)
	items := []identity.Item{}
	for n := range 65 {
		items = append(items, identity.Item{Hash: q.PublicHash, ID: fmt.Sprintf("quest-%d", n), Stack: 1, Objectives: []identity.ItemObjective{{Hash: q.Objectives[0].Hash, Complete: true}, {Hash: q.Objectives[1].Hash, Complete: true}}})
	}
	snapshot := identity.Snapshot{MembershipType: 1, MembershipID: "member", Character: identity.Character{Base: identity.CharacterBase{MembershipID: "member", CharacterID: "source", ClassType: 0}, Level: 40}, Progression: json.RawMessage(`{"levelProgression":{"progressionHash":1716568313,"currentProgress":346000}}`), Inventory: identity.Inventory{Buckets: map[string][]identity.Bucket{"Item": {{Items: items}}}}}
	if _, err = store.ImportBungieCharacter(ctx, snapshot); err == nil || !strings.Contains(err.Error(), "capacity") {
		t.Fatal("expected bounded import rollback", err)
	}
	chars, err := store.ListCharacters(ctx)
	if err != nil || len(chars) != 0 {
		t.Fatal("partial imported character", chars, err)
	}
	inventory, err := store.ListItems(ctx)
	if err != nil || len(inventory) != 0 {
		t.Fatal("partial imported items", inventory, err)
	}
	snapshot.Inventory.Buckets["Item"][0].Items = items[:1]
	result, err := store.ImportBungieCharacter(ctx, snapshot)
	if err != nil || result.AlreadyImported || result.ImportedItems != 1 {
		t.Fatal("failed transaction left a receipt", result, err)
	}
}

func TestImportRejectsConflictingSharedRollVariable(t *testing.T) {
	// This retail grid uses variable 4 for both node 1 (four choices) and node 5
	// (two choices). Remainder 0 mod 4 and remainder 1 mod 2 cannot coexist.
	def, _ := investment.APIItemByHash(3387472393)
	grid, _ := investment.TalentGridByHash(def.TalentGridHash)
	item := identity.Item{Hash: def.Hash, TalentGridHash: def.TalentGridHash, Progression: &identity.Progression{Hash: grid.ProgressionHash}}
	for _, node := range grid.Nodes {
		selected := 0
		if node.Variable < 0 {
			selected = node.Steps[0].PropertyCount - 1
		}
		if node.Hash == 5 {
			selected = 1
		}
		item.Nodes = append(item.Nodes, identity.TalentNode{Hash: node.Hash, Step: selected})
	}
	if _, err := importTalents(item, def); err == nil || !strings.Contains(err.Error(), "incompatible random choices") {
		t.Fatal("accepted incompatible shared roll", err)
	}
}

// The imported firearm fixture uses grid 326; starter items now also have
// persisted native talent state and must not be mistaken for that firearm.
func importedFirearmTalents(all []ItemTalentState) []ItemTalentState {
	var out []ItemTalentState
	for _, v := range all {
		if v.State.Grid == 326 {
			out = append(out, v)
		}
	}
	return out
}
