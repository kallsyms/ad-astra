package db

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/kallsyms/ad-astra/v2/internal/identity"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func importTalents(item identity.Item, def investment.APIItemDefinition) (investment.TalentState, error) {
	var out investment.TalentState
	if item.ItemLevel < 0 || item.ItemLevel > 2147483647 || item.EquipRequiredLevel < 0 || item.EquipRequiredLevel > 40 || item.QualityLevel < 0 || item.QualityLevel > 32767 {
		return out, fmt.Errorf("invalid item level or quality")
	}
	out.ItemLevel, out.RequiredLevel, out.QualityLevel = item.ItemLevel, item.EquipRequiredLevel, item.QualityLevel
	for n := range out.Abilities {
		out.Abilities[n] = [3]int8{-1, -1, -1}
	}
	hash := item.TalentGridHash
	if hash == 0 {
		hash = def.TalentGridHash
	}
	grid, ok := investment.TalentGridByHash(hash)
	if !ok || hash != def.TalentGridHash {
		return out, fmt.Errorf("talent grid is unavailable or differs from the PS3 definition")
	}
	out.Grid, out.Progression = grid.Index, grid.Progression
	if len(item.Nodes) != len(grid.Nodes) {
		return out, fmt.Errorf("talent nodes were not fully exported or differ from PS3")
	}
	if grid.Progression >= 0 && item.Progression == nil {
		return out, fmt.Errorf("item progression was not exported")
	}
	if item.Progression != nil {
		p := item.Progression
		if p.Hash != grid.ProgressionHash || p.Current < 0 || p.Daily < 0 || p.Weekly < 0 {
			return out, fmt.Errorf("invalid item progression")
		}
		out.XP = [3]int32{p.Current, p.Daily, p.Weekly}
	}
	byHash := map[uint32]identity.TalentNode{}
	for _, n := range item.Nodes {
		if _, found := byHash[n.Hash]; found {
			return out, fmt.Errorf("duplicate talent node")
		}
		byHash[n.Hash] = n
	}
	type constraint struct{ modulus, value int }
	var constraints [8][]constraint
	for idx, n := range grid.Nodes {
		src, ok := byHash[n.Hash]
		if !ok || src.Step < 0 || src.Step >= len(n.Steps) {
			return out, fmt.Errorf("invalid talent node %d step", n.Hash)
		}
		step := n.Steps[src.Step]
		if n.Variable >= 0 {
			modulus, value := step.PropertyCount, step.Property
			if n.StepCount > 1 {
				modulus, value = n.StepCount, step.Step
			}
			constraints[n.Variable] = append(constraints[n.Variable], constraint{modulus, value})
		} else if step.Property != step.PropertyCount-1 {
			return out, fmt.Errorf("node %d property cannot be represented", n.Hash)
		}
		if src.Activated {
			out.Nodes[idx] = byte(step.Step + 1)
			for _, a := range step.Abilities {
				out.Abilities[a[0]] = [3]int8{int8(idx), int8(step.Step), int8(a[1])}
			}
		} else if n.StepCount > 1 && n.Variable < 0 {
			// On sequential nodes, an inactive API step is the next upgrade. The
			// native byte counts already acquired steps, not that next step.
			out.Nodes[idx] = byte(step.Step)
		}
	}
	// Several nodes may share a variable; solve all modular constraints together
	// within the package's allowed byte range instead of letting the last win.
	for n, limit := range grid.Limits {
		found := false
		for v := 0; v <= limit; v++ {
			matches := true
			for _, c := range constraints[n] {
				matches = matches && c.modulus > 0 && v%c.modulus == c.value
			}
			if matches {
				out.Rolls[n] = byte(v)
				found = true
				break
			}
		}
		if !found {
			return out, fmt.Errorf("incompatible random choices for talent variable %d", n)
		}
	}
	return out, nil
}

type ItemTalentState struct {
	RuntimeKeyHex string
	State         investment.TalentState
}

func (s *Store) ItemTalents(ctx context.Context, itemID string) (investment.TalentState, error) {
	var state investment.TalentState
	var raw string
	err := s.db.QueryRowContext(ctx, `SELECT t.state_json FROM item_talent_state t JOIN items i ON i.id=t.item_id WHERE i.id=? AND (?='' OR i.owner_account_id=?)`, itemID, s.accountID, s.accountID).Scan(&raw)
	if err != nil {
		return state, err
	}
	err = json.Unmarshal([]byte(raw), &state)
	return state, err
}

func (s *Store) ItemTalentsForCharacter(ctx context.Context, cid string) ([]ItemTalentState, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT i.runtime_key_hex,t.state_json FROM item_talent_state t JOIN items i ON i.id=t.item_id WHERE (i.character_id=? OR i.container = 'vault') AND i.owner_account_id=(SELECT account_id FROM characters WHERE id=?) AND (?='' OR i.owner_account_id=?) ORDER BY i.runtime_key_hex`, cid, cid, s.accountID, s.accountID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []ItemTalentState{}
	for rows.Next() {
		var i ItemTalentState
		var raw string
		if err = rows.Scan(&i.RuntimeKeyHex, &raw); err != nil {
			return nil, err
		}
		if err = json.Unmarshal([]byte(raw), &i.State); err != nil {
			return nil, err
		}
		out = append(out, i)
	}
	return out, rows.Err()
}

func (s *Store) ItemTalentsForAccount(ctx context.Context) ([]ItemTalentState, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT i.runtime_key_hex,t.state_json FROM item_talent_state t JOIN items i ON i.id=t.item_id WHERE i.owner_account_id=? ORDER BY i.runtime_key_hex`, s.accountID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []ItemTalentState{}
	for rows.Next() {
		var i ItemTalentState
		var raw string
		if err = rows.Scan(&i.RuntimeKeyHex, &raw); err != nil {
			return nil, err
		}
		if err = json.Unmarshal([]byte(raw), &i.State); err != nil {
			return nil, err
		}
		out = append(out, i)
	}
	return out, rows.Err()
}
