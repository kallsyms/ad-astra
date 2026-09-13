// d1-bounty-seed prepares an isolated, offline DB for a repeatable UI trial.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"github.com/kallsyms/d1-server/v2/internal/db"
	"github.com/kallsyms/d1-server/v2/internal/investment"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
func run() error {
	path := flag.String("db", "", "offline trial database (back up first)")
	spec := flag.String("spec", "", "JSON trial specification")
	flag.Parse()
	if *path == "" || *spec == "" {
		return fmt.Errorf("-db and -spec required")
	}
	data, err := os.ReadFile(*spec)
	if err != nil {
		return err
	}
	var input struct {
		RuntimeKeyHex string                 `json:"runtime_key_hex"`
		RawKind       uint16                 `json:"raw_kind"`
		Slot          int                    `json:"slot"`
		Values        []int32                `json:"values"`
		Progressions  []db.RewardProgression `json:"progressions"`
	}
	if err = json.Unmarshal(data, &input); err != nil {
		return err
	}
	def, ok := investment.QuestByRawKind(input.RawKind)
	_, supported := investment.BountyByRawKind(input.RawKind)
	if !ok || !supported || len(input.Values) != len(def.Objectives) {
		return fmt.Errorf("unsupported bounty or objective count")
	}
	ctx := context.Background()
	store, err := db.Open(ctx, *path, "tower-solo-gold")
	if err != nil {
		return err
	}
	defer store.Close()
	a, c, err := store.SelectedAccount(ctx)
	if err != nil {
		return err
	}
	claims, err := store.ListBountyClaims(ctx, c.ID)
	if err != nil {
		return err
	}
	for _, claim := range claims {
		if claim.RuntimeKeyHex == input.RuntimeKeyHex {
			return fmt.Errorf("key already redeemed; use a fresh trial DB/key")
		}
	}
	refs, err := store.ListSelectedItemReferences(ctx, c.ID)
	if err != nil {
		return err
	}
	nextOrder := 0
	for _, ref := range refs {
		if ref.SelectedCount > nextOrder {
			nextOrder = ref.SelectedCount
		}
		if ref.Meta1 != nil && *ref.Meta1 >= nextOrder {
			nextOrder = *ref.Meta1 + 1
		}
	}
	m0, m1 := 1, nextOrder
	_, err = store.GrantItem(ctx, db.GrantItemInput{OwnerAccountID: a.ID, CharacterID: c.ID, RuntimeKeyHex: input.RuntimeKeyHex, RawBAPKind: int(input.RawKind), PublicHash: int64(def.PublicHash), Name: def.Name, Bucket: "bounty", Container: "inventory", StackCount: 1, SelectedRef: &db.SelectedItemReferenceInput{Slot: input.Slot, SelectedCount: nextOrder + 1, Meta0: &m0, Meta1: &m1, Source: "bounty-ui-trial"}})
	if err != nil {
		return err
	}
	changes := []db.QuestObjectiveChange{}
	for i, o := range def.Objectives {
		changes = append(changes, db.QuestObjectiveChange{Hash: o.Hash, Value: input.Values[i]})
	}
	p, _, err := store.ApplyQuestProgress(ctx, db.QuestProgressMutation{CharacterID: c.ID, RuntimeKeyHex: input.RuntimeKeyHex, EventID: "bounty-ui-trial-initialize", Mode: "set", Objectives: changes})
	if err != nil {
		return err
	}
	for _, progress := range input.Progressions {
		if err = store.InitializeRewardProgression(ctx, c.ID, progress); err != nil {
			return err
		}
	}
	return json.NewEncoder(os.Stdout).Encode(p)
}
