package db

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/kallsyms/ad-astra/v2/internal/identity"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

// Match hashes rather than provider array order. A missing counter is unknown,
// not zero: never silently restart an objective the provider did not disclose.
func importedQuestProgress(item identity.Item, def investment.QuestDefinition) ([8]int32, error) {
	var values [8]int32
	byHash := make(map[uint32]identity.ItemObjective, len(item.Objectives))
	for _, o := range item.Objectives {
		if _, exists := byHash[o.Hash]; exists {
			return values, fmt.Errorf("duplicate objective %d", o.Hash)
		}
		byHash[o.Hash] = o
	}
	if len(byHash) != len(def.Objectives) {
		return values, fmt.Errorf("objective list differs from the item definition or counters were not exported")
	}
	for n, d := range def.Objectives {
		o, ok := byHash[d.Hash]
		if !ok {
			return values, fmt.Errorf("objective %d was not exported", d.Hash)
		}
		if o.Progress == nil {
			if !o.Complete {
				return values, fmt.Errorf("objective %d has no progress", d.Hash)
			}
			values[n] = d.Target
		} else {
			if *o.Progress < 0 {
				return values, fmt.Errorf("negative objective progress")
			}
			values[n] = min(*o.Progress, d.Target)
			if o.Complete && values[n] != d.Target {
				return values, fmt.Errorf("inconsistent objective completion")
			}
		}
	}
	return values, nil
}

func importQuestTx(ctx context.Context, tx *transaction, item GrantItemInput, def investment.QuestDefinition, values [8]int32, now string) error {
	if item.SelectedRef == nil {
		return fmt.Errorf("quest import requires an allocated inventory reference")
	}
	definition, _ := json.Marshal(def)
	counters, _ := json.Marshal(values)
	_, err := tx.ExecContext(ctx, `INSERT INTO quest_progress(character_id,runtime_key_hex,definition_json,values_json,revision,updated_at) VALUES(?,?,?,?,1,?)`, item.CharacterID, item.RuntimeKeyHex, string(definition), string(counters), now)
	return err
}
