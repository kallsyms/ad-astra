package db

import (
	"context"
	"encoding/json"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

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
