package db

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func subclassSwitchFixture(t *testing.T) (*Store, string, string, Item, investment.TalentState) {
	t.Helper()
	store, account, cid, _ := freshQuestCharacterStore(t)
	items, err := store.ItemsForCharacter(t.Context(), cid)
	if err != nil {
		t.Fatal(err)
	}
	for _, item := range items {
		if item.RawBAPKind == 0x82c6 {
			state, err := store.ItemTalents(t.Context(), item.ID)
			if err != nil {
				t.Fatal(err)
			}
			state.XP = [3]int32{1000000, 123, 456}
			state.Rolls = [8]byte{1, 2, 3, 4, 5, 6, 7, 8}
			return store, account, cid, item, state
		}
	}
	t.Fatal("owned Striker missing")
	return nil, "", "", Item{}, investment.TalentState{}
}

func TestSubclassSwitchMatchesCompleteCapturedNodeVectors(t *testing.T) {
	var fixture struct {
		Cases []struct {
			RequestHex    string   `json:"request_hex"`
			BeforeNodes   [36]byte `json:"before_nodes"`
			AfterNodes    [36]byte `json:"after_nodes"`
			BeforeBodyHex string   `json:"before_body_hex"`
			AfterBodyHex  string   `json:"after_body_hex"`
			BeforeHash    string   `json:"before_body_sha256"`
			AfterHash     string   `json:"after_body_sha256"`
		} `json:"cases"`
	}
	raw, err := os.ReadFile("testdata/subclass_switch_retail.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	for index, captured := range fixture.Cases {
		t.Run(fmt.Sprint(index), func(t *testing.T) {
			for _, body := range []struct{ hex, hash string }{{captured.BeforeBodyHex, captured.BeforeHash}, {captured.AfterBodyHex, captured.AfterHash}} {
				bytes, err := hex.DecodeString(body.hex)
				if err != nil || fmt.Sprintf("%x", sha256.Sum256(bytes)) != body.hash {
					t.Fatal("captured body changed", err)
				}
			}
			store, account, cid, item, state := subclassSwitchFixture(t)
			state.Nodes = captured.BeforeNodes
			state.Abilities[0] = [3]int8{16, 0, 0}
			state.Abilities[1] = [3]int8{20, 0, 0}
			state.Abilities[3] = [3]int8{0, 0, 0}
			writeTalentFixture(t, store, item, state)
			request, err := hex.DecodeString(captured.RequestHex)
			if err != nil || len(request) != 12 || request[0] != 3 || request[1] != 0x22 {
				t.Fatal("not actual0322 request", err)
			}
			// Only the item key is rebound to this isolated owned Store fixture.
			result, changed, err := store.UpgradeItemTalent(t.Context(), TalentNodeUpgradeRequest{AccountID: account, CharacterID: cid, RequestID: "captured-switch", ItemKey: item.RuntimeKeyHex, NodeIndex: int(request[10]) - 128, SwitchOnly: true})
			if err != nil || !changed || result.Outcome != "talent-node-selected" {
				t.Fatal(result, changed, err)
			}
			want := state
			want.Nodes = captured.AfterNodes
			got, err := store.ItemTalents(t.Context(), item.ID)
			if err != nil || got != want {
				t.Fatal("complete captured vector or held fields differ", got, want, err)
			}
		})
	}
}

func TestSubclassSwitchGrenadeSelectionAndReplay(t *testing.T) {
	store, account, cid, item, state := subclassSwitchFixture(t)
	state.Nodes[15] = 1
	state.Abilities[0] = [3]int8{15, 0, 0}
	writeTalentFixture(t, store, item, state)
	original := state
	request := TalentNodeUpgradeRequest{AccountID: account, CharacterID: cid, RequestID: "to-pulse", ItemKey: item.RuntimeKeyHex, NodeIndex: 16, SwitchOnly: true}
	if _, changed, err := store.UpgradeItemTalent(t.Context(), request); err != nil || !changed {
		t.Fatal(changed, err)
	}
	want := state
	want.Nodes[15], want.Nodes[16] = 0, 1
	want.Abilities[0] = [3]int8{16, 0, 0}
	got, err := store.ItemTalents(t.Context(), item.ID)
	if err != nil || got != want || investment.ActiveAbilityPatterns(got)[0] != 23 {
		t.Fatal(got, want, err)
	}
	if reflect.DeepEqual(investment.ActivePassivePerks(original), investment.ActivePassivePerks(got)) {
		t.Fatal("ordinary switch retained old Flashbang passive contribution")
	}
	reverse := request
	reverse.NodeIndex = 15
	reverse.RequestID = "to-flashbang"
	if _, changed, err := store.UpgradeItemTalent(t.Context(), reverse); err != nil || !changed {
		t.Fatal(changed, err)
	}
	if _, changed, err := store.UpgradeItemTalent(t.Context(), request); err != nil || changed {
		t.Fatal("replay reselected an old snapshot", changed, err)
	}
	got, err = store.ItemTalents(t.Context(), item.ID)
	if err != nil || got != original || investment.ActiveAbilityPatterns(got)[0] != 32 {
		t.Fatal("replay/reverse lost held state", got, original, err)
	}
	reverse.RequestID = "already-selected"
	if _, changed, err := store.UpgradeItemTalent(t.Context(), reverse); err != nil || changed {
		t.Fatal("already selected switch mutated state", changed, err)
	}
}

func TestSubclassSwitchRefusesUnqualifiedOrAmbiguousState(t *testing.T) {
	for _, trial := range []struct {
		name   string
		mutate func(*investment.TalentState, *TalentNodeUpgradeRequest)
	}{
		{"no-active", func(s *investment.TalentState, _ *TalentNodeUpgradeRequest) { s.Nodes[15] = 0 }},
		{"ambiguous", func(s *investment.TalentState, _ *TalentNodeUpgradeRequest) { s.Nodes[16] = 1 }},
		{"invalid-step", func(s *investment.TalentState, _ *TalentNodeUpgradeRequest) { s.Nodes[15] = 2 }},
		{"low-xp", func(s *investment.TalentState, _ *TalentNodeUpgradeRequest) { s.XP[0] = 30999 }},
		{"wrong-grid", func(s *investment.TalentState, _ *TalentNodeUpgradeRequest) { s.Grid++ }},
		{"wrong-progression", func(s *investment.TalentState, _ *TalentNodeUpgradeRequest) { s.Progression++ }},
		{"unsupported-sequential", func(_ *investment.TalentState, r *TalentNodeUpgradeRequest) { r.NodeIndex = 9 }},
		{"missing-prerequisite-set", func(s *investment.TalentState, r *TalentNodeUpgradeRequest) {
			s.Nodes[25] = 1
			r.NodeIndex = 27 // Own set71603276 requires separate set9c92f19a.
		}},
		{"wrong-selection", func(s *investment.TalentState, _ *TalentNodeUpgradeRequest) { s.Abilities[0] = [3]int8{16, 0, 0} }},
		{"foreign-item", func(_ *investment.TalentState, r *TalentNodeUpgradeRequest) { r.ItemKey = "6000000000000001" }},
		{"foreign-account", func(_ *investment.TalentState, r *TalentNodeUpgradeRequest) { r.AccountID = "another-account" }},
		{"foreign-character", func(_ *investment.TalentState, r *TalentNodeUpgradeRequest) { r.CharacterID = "another-character" }},
	} {
		t.Run(trial.name, func(t *testing.T) {
			store, account, cid, item, state := subclassSwitchFixture(t)
			state.Nodes[15] = 1
			state.Abilities[0] = [3]int8{15, 0, 0}
			request := TalentNodeUpgradeRequest{AccountID: account, CharacterID: cid, RequestID: trial.name, ItemKey: item.RuntimeKeyHex, NodeIndex: 16, SwitchOnly: true}
			trial.mutate(&state, &request)
			writeTalentFixture(t, store, item, state)
			if _, changed, err := store.UpgradeItemTalent(t.Context(), request); err == nil || changed {
				t.Fatal("invalid switch accepted", changed, err)
			}
			got, err := store.ItemTalents(t.Context(), item.ID)
			if err != nil || got != state {
				t.Fatal("refusal changed owned talents", got, state, err)
			}
			if trial.name == "low-xp" {
				state.XP[0] = 1000000
				writeTalentFixture(t, store, item, state)
				if _, changed, err := store.UpgradeItemTalent(t.Context(), request); err == nil || changed {
					t.Fatal("old denial became a new purchase", changed, err)
				}
			}
		})
	}
}
