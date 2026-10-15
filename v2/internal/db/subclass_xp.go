package db

import (
	"context"
	"encoding/json"
	"fmt"
	"math"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

type SubclassXPAward struct {
	ItemKey           string   `json:"item_key"`
	Amount            int32    `json:"amount"`
	Before            [3]int32 `json:"before"`
	After             [3]int32 `json:"after"`
	DefinitionVersion string   `json:"definition_version"`
}

// Native Xander redemption mirrors the same positive earned XP into all three
// equipped subclass counters. Applying authorized base XP 1:1 is the declared
// preservation policy; modifiers and counter-reset meanings remain unqualified.
// The caller stores this chosen item/delta in its existing once-award receipt.
func awardEquippedSubclassXPTx(ctx context.Context, tx *transaction, account, cid string, amount int32) (*SubclassXPAward, error) {
	if amount <= 0 {
		return nil, nil
	}
	character, err := questCharacterTx(ctx, tx, account, cid, false)
	if err != nil {
		return nil, err
	}
	rows, err := tx.QueryContext(ctx, `SELECT i.id,i.runtime_key_hex,i.raw_bap_kind,i.public_hash,t.state_json FROM character_equipment e JOIN items i ON i.id=e.item_id AND i.character_id=e.character_id JOIN item_talent_state t ON t.item_id=i.id WHERE e.character_id=? AND e.bucket='subclass' AND i.owner_account_id=? AND i.container='equipped'`, cid, account)
	if err != nil {
		return nil, err
	}
	type equipped struct {
		id, key, raw string
		kind         uint16
		hash         uint32
	}
	var items []equipped
	for rows.Next() {
		var item equipped
		if err := rows.Scan(&item.id, &item.key, &item.kind, &item.hash, &item.raw); err != nil {
			rows.Close()
			return nil, err
		}
		items = append(items, item)
	}
	err = rows.Err()
	rows.Close()
	if err != nil || len(items) == 0 {
		return nil, err
	}
	if len(items) != 1 {
		return nil, fmt.Errorf("ambiguous current equipped subclass XP target")
	}
	item := items[0]
	definition, known := investment.APIItemByRawKind(item.kind)
	if !known || definition.Hash != item.hash || definition.ClassType < 0 || definition.ClassType > 2 || []string{"titan", "hunter", "warlock"}[definition.ClassType] != character.Class {
		return nil, fmt.Errorf("equipped subclass XP source identity mismatch")
	}
	grid, known := investment.TalentGridByHash(definition.TalentGridHash)
	var state investment.TalentState
	if err := json.Unmarshal([]byte(item.raw), &state); err != nil {
		return nil, err
	}
	if !known || state.Grid != grid.Index || state.Progression != grid.Progression {
		return nil, nil // Imported unsupported talent baselines remain unknown.
	}
	award := &SubclassXPAward{ItemKey: item.key, Amount: amount, Before: state.XP, DefinitionVersion: "equipped-subclass-base-xp-v1"}
	for index, current := range state.XP {
		if current < 0 || int64(current)+int64(amount) > math.MaxInt32 {
			return nil, fmt.Errorf("equipped subclass XP lies outside signed native counters")
		}
		state.XP[index] += amount
	}
	award.After = state.XP
	encoded, _ := json.Marshal(state)
	if _, err := tx.ExecContext(ctx, `UPDATE item_talent_state SET state_json=? WHERE item_id=?`, string(encoded), item.id); err != nil {
		return nil, err
	}
	return award, nil
}
