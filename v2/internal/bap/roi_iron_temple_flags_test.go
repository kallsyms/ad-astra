package bap

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"slices"
	"strconv"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/game"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func TestROITempleAvailabilityMatchesInstalledInteractionContract(t *testing.T) {
	data, err := os.ReadFile("../../../progress_logs/ps4-port/roi-iron-temple-interaction-contract.json")
	if err != nil {
		t.Fatal(err)
	}
	var source struct {
		Torches []struct {
			Slot     int    `json:"slot"`
			Hash     string `json:"public_flag"`
			Scope    int    `json:"scope"`
			Source   int16  `json:"character_source_slot"`
			Runtime  int    `json:"runtime_flag"`
			Criteria int    `json:"intrinsic_criteria_count"`
		} `json:"torches"`
	}
	if err := json.Unmarshal(data, &source); err != nil || len(source.Torches) != 3 {
		t.Fatal("installed interaction contract is incomplete", err)
	}
	for index, torch := range source.Torches {
		hash, err := strconv.ParseUint(torch.Hash, 16, 32)
		slot, known := investment.OrbisCharacterHistoryIndex(uint32(hash))
		if err != nil || !known || slot != torch.Source || torch.Scope != 3 || torch.Slot != 9+index || torch.Runtime != 6241+index ||
			torch.Criteria != 0 || roiTempleAvailabilityFlags[index] != uint32(hash) {
			t.Fatal("availability policy diverges from the independent installed contract", index, torch, err)
		}
	}
}

func templeHistoryFromRows(t *testing.T, store *db.Store, character db.Character) []uint8 {
	t.Helper()
	key, err := parseHexUint64(character.RuntimeKeyHex)
	if err != nil {
		t.Fatal(err)
	}
	rows, err := orbisCharacterRows(t.Context(), store, key)
	if err != nil {
		t.Fatal(err)
	}
	spans := orbisInvestmentSpans(t, rows[0].Body, SchemaSelectedCharacter)
	if !spans[11].Present {
		t.Fatal("native character history is absent")
	}
	r := newBubbleReader(rows[0].Body)
	r.Position = spans[11].Start + 1
	values := make([]uint8, 2560)
	for slot := range values {
		if !r.bit() {
			t.Fatal("expected explicit native history entry", slot)
		}
		values[slot] = uint8(r.u(2))
	}
	if r.err != nil {
		t.Fatal(r.err)
	}
	return values
}

func requireTempleAvailability(t *testing.T, values []uint8, want [3]uint8) {
	t.Helper()
	// Independent installed source tuples, not computed from the policy table.
	for index, source := range []struct {
		hash uint32
		slot int16
	}{{0xcced544a, 1499}, {0x3dfae873, 1500}, {0x3eb92400, 1501}} {
		slot, known := investment.OrbisCharacterHistoryIndex(source.hash)
		if !known || slot != source.slot || values[slot] != want[index] {
			t.Fatalf("torch %d source %08x/%d: known=%t slot=%d value=%d want=%d", index, source.hash, source.slot, known, slot, values[source.slot], want[index])
		}
	}
}

func TestROITempleAvailabilityChangesOnlyThreeNativeSources(t *testing.T) {
	base := make([]uint8, 2560)
	for slot := range base {
		base[slot] = uint8(slot % 4)
	}
	saved := slices.Clone(base)
	values, err := roiTempleAvailabilityHistory(base, db.ROITempleQuestState{StepKey: "6000000012345678", Active: true, Lit: [3]bool{false, true, false}})
	if err != nil {
		t.Fatal(err)
	}
	requireTempleAvailability(t, values, [3]uint8{3, 1, 3})
	for slot, value := range values {
		if slot < 1499 || slot > 1501 {
			if value != saved[slot] {
				t.Fatal("unrelated history source changed", slot)
			}
		}
	}
	if !slices.Equal(base, saved) {
		t.Fatal("native availability changed the caller's stored baseline")
	}
	for _, state := range []db.ROITempleQuestState{{}, {Active: true}, {StepKey: "6000000012345678", Lit: [3]bool{true, true, true}}} {
		values, err := roiTempleAvailabilityHistory(base, state)
		if err != nil {
			t.Fatal(err)
		}
		requireTempleAvailability(t, values, [3]uint8{1, 1, 1})
	}
}

func TestROITempleAvailabilityFollowsPersistedOwnershipAndDistinctUses(t *testing.T) {
	main, _, _ := roiFilmTrial(t, roiIronTempleSelection)
	store := main.server.Store
	account, character, err := main.accountProjectionState(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	requireTempleAvailability(t, templeHistoryFromRows(t, store, character), [3]uint8{1, 1, 1})
	earnROICampaignPrerequisitesForTest(t, main, 2) // Prior Saladin step, not Lighting.
	requireTempleAvailability(t, templeHistoryFromRows(t, store, character), [3]uint8{1, 1, 1})
	binding := investment.ROICampaignQuestSteps()[2].Vendor
	if _, _, err := store.ApplyQuestVendorActionRequest(t.Context(), db.QuestVendorActionRequest{AccountID: account.ID, CharacterID: character.ID,
		RequestID: "temple-availability-saladin", Vendor: binding.VendorIndex, Event: binding.EventIndex, Action: binding.ActionIndex, Sale: binding.SaleIndex}); err != nil {
		t.Fatal(err)
	}
	before, err := store.Character(t.Context(), character.ID)
	if err != nil {
		t.Fatal(err)
	}
	legacy, err := loadCharacterInvestmentState(t.Context(), store, character.ID)
	if err != nil {
		t.Fatal(err)
	}
	legacyBody, legacyError := legacy.Marshal()
	requireTempleAvailability(t, templeHistoryFromRows(t, store, character), [3]uint8{3, 3, 3})
	after, err := store.Character(t.Context(), character.ID)
	if err != nil || before.ProgressionJSON != after.ProgressionJSON {
		t.Fatal("native projection mutated the stored character profile", err)
	}
	legacyAfter, err := loadCharacterInvestmentState(t.Context(), store, character.ID)
	if err != nil {
		t.Fatal(err)
	}
	legacyAfterBody, legacyAfterError := legacyAfter.Marshal()
	if fmt.Sprint(legacyError) != fmt.Sprint(legacyAfterError) || !slices.Equal(legacyBody, legacyAfterBody) || !slices.Equal(legacy.History, legacyAfter.History) {
		t.Fatal("native availability changed the PS3 projection or its native-item rejection")
	}
	state, err := store.ROITempleQuestState(t.Context(), account.ID, character.ID)
	if err != nil || !state.Active {
		t.Fatal("new Lighting ownership missing", err)
	}
	snapshot, err := json.Marshal(game.Snapshot{ID: "temple-availability-use", Owner: account.ID + "/" + character.ID,
		Activity: "iron-temple", ActivityHash: 2319702946, State: map[string]any{}})
	if err != nil {
		t.Fatal(err)
	}
	if err := store.CommitGameState(t.Context(), "temple-availability-use", 0, snapshot, []byte(`{}`)); err != nil {
		t.Fatal(err)
	}
	for index, slot := range []int{10, 9, 11} {
		request := db.ROITempleBrazierRequest{AccountID: account.ID, CharacterID: character.ID, InstanceID: "temple-availability-use", StepKey: state.StepKey,
			Slot: slot, Generation: 1, Revision: 1, Sequence: uint32(slot), PayloadSHA256: fmt.Sprintf("%x", sha256.Sum256([]byte(fmt.Sprint(slot))))}
		result, applied, err := store.RecordROITempleBrazier(t.Context(), request)
		if err != nil || !applied {
			t.Fatal("distinct offline native-use fixture rejected", slot, applied, err)
		}
		if retry, applied, err := store.RecordROITempleBrazier(t.Context(), request); err != nil || applied || !reflect.DeepEqual(retry, result) {
			t.Fatal("duplicate use changed the persisted receipt", applied, err)
		}
		want := [3]uint8{3, 1, 3}
		if index >= 1 {
			want[0] = 1
		}
		if index == 2 {
			want[2] = 1
		}
		requireTempleAvailability(t, templeHistoryFromRows(t, store, character), want)
		// A replacement connection reads the same durable state, without a
		// retained native profile, prepared flag or previous session cache.
		fresh, err := store.WithAccount(t.Context(), account.ID)
		if err != nil {
			t.Fatal(err)
		}
		requireTempleAvailability(t, templeHistoryFromRows(t, fresh, character), want)
	}
	view, err := store.WithAccount(t.Context(), account.ID)
	if err != nil {
		t.Fatal(err)
	}
	other, err := view.CreateCharacter(t.Context(), db.CreateCharacterInput{Class: "hunter"})
	if err != nil {
		t.Fatal(err)
	}
	requireTempleAvailability(t, templeHistoryFromRows(t, view, other.Character), [3]uint8{1, 1, 1})
	wrong := character
	wrong.AccountID = "unrelated-account"
	if _, err := roiTempleCharacterHistory(t.Context(), view, wrong, make([]uint8, 2560)); err == nil {
		t.Fatal("foreign ownership acquired native availability")
	}
}
