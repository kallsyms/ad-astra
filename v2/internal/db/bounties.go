package db

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

// Progression counters have three independent accumulation windows on the
// wire. A reward advances each; these are not three copies of a currency.
type RewardProgression struct {
	EntryCount int      `json:"entry_count"`
	Slot       int      `json:"slot"`
	Values     [3]int32 `json:"values"`
}
type BountyClaim struct {
	CharacterID   string                      `json:"character_id"`
	RuntimeKeyHex string                      `json:"runtime_key_hex"`
	Slot          int                         `json:"slot"`
	NextItemOrder int                         `json:"selected_count"`
	Definition    investment.BountyDefinition `json:"definition"`
	ClaimedAt     string                      `json:"claimed_at"`
	QuestChanges  *QuestVendorActionResult    `json:"quest_changes,omitempty"`
	SubclassXP    *SubclassXPAward            `json:"subclass_xp,omitempty"`
}

func (s *Store) ListBountyClaims(ctx context.Context, characterID string) ([]BountyClaim, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT receipt_json FROM bounty_claims WHERE character_id=? AND (?='' OR character_id IN (SELECT id FROM characters WHERE account_id=?)) ORDER BY runtime_key_hex`, characterID, s.accountID, s.accountID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []BountyClaim{}
	for rows.Next() {
		var data string
		var c BountyClaim
		if err = rows.Scan(&data); err != nil {
			return nil, err
		}
		if err = json.Unmarshal([]byte(data), &c); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}
func (s *Store) ListRewardProgressions(ctx context.Context, characterID string) ([]RewardProgression, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT l.entry_count,p.slot,p.value0,p.value1,p.value2 FROM reward_progressions p JOIN reward_progression_layouts l ON l.character_id=p.character_id WHERE p.character_id=? AND (?='' OR p.character_id IN (SELECT id FROM characters WHERE account_id=?)) ORDER BY p.slot`, characterID, s.accountID, s.accountID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []RewardProgression{}
	for rows.Next() {
		var p RewardProgression
		if err = rows.Scan(&p.EntryCount, &p.Slot, &p.Values[0], &p.Values[1], &p.Values[2]); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// Explicit import/admin initialization. Redemption uses the stored character
// baseline for missing counters. Existing counters cannot be overwritten here.
func (s *Store) InitializeRewardProgression(ctx context.Context, characterID string, p RewardProgression) error {
	return retryWrite(ctx, func(ctx context.Context) error {
		return s.initializeRewardProgressionAttempt(ctx, characterID, p)
	})
}

func (s *Store) initializeRewardProgressionAttempt(ctx context.Context, characterID string, p RewardProgression) error {
	if p.EntryCount <= p.Slot || p.EntryCount > 127 || p.Slot < 0 {
		return fmt.Errorf("invalid progression slot")
	}
	for _, v := range p.Values {
		if v < 0 {
			return fmt.Errorf("negative progression")
		}
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var owned string
	if err = tx.QueryRowContext(ctx, `SELECT id FROM characters WHERE id=? AND (?='' OR account_id=?)`, characterID, s.accountID, s.accountID).Scan(&owned); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO reward_progression_layouts(character_id,entry_count) VALUES(?,?) ON CONFLICT(character_id) DO NOTHING`, characterID, p.EntryCount); err != nil {
		return err
	}
	var count int
	if err = tx.QueryRowContext(ctx, `SELECT entry_count FROM reward_progression_layouts WHERE character_id=?`, characterID).Scan(&count); err != nil {
		return err
	}
	if count != p.EntryCount {
		return fmt.Errorf("progression layout mismatch")
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO reward_progressions(character_id,slot,value0,value1,value2) VALUES(?,?,?,?,?)`, characterID, p.Slot, p.Values[0], p.Values[1], p.Values[2])
	if err != nil {
		return err
	}
	return tx.Commit()
}

// ClaimBounty is the authoritative redemption boundary. Removal, receipt and
// all reward balances commit together. The receipt survives item deletion and
// exact retries after reconnect; it is also the replay-resurrection tombstone.
func (s *Store) ClaimBounty(ctx context.Context, accountID, characterID, key string, rawKind uint16) (BountyClaim, bool, error) {
	return retryReceipt(ctx, func(ctx context.Context) (BountyClaim, bool, error) {
		return s.claimBountyAttempt(ctx, accountID, characterID, key, rawKind)
	})
}

func (s *Store) claimBountyAttempt(ctx context.Context, accountID, characterID, key string, rawKind uint16) (BountyClaim, bool, error) {
	fail := func(e error) (BountyClaim, bool, error) { return BountyClaim{}, false, e }
	if s.accountID != "" && s.accountID != accountID {
		return fail(fmt.Errorf("character ownership mismatch"))
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fail(err)
	}
	defer tx.Rollback()
	if _, err := lockQuestCharacterTx(ctx, tx, accountID, characterID); err != nil {
		return fail(err)
	}
	var data string
	err = tx.QueryRowContext(ctx, `SELECT receipt_json FROM bounty_claims WHERE character_id=? AND runtime_key_hex=?`, characterID, key).Scan(&data)
	if err == nil {
		var c BountyClaim
		if err = json.Unmarshal([]byte(data), &c); err != nil {
			return fail(err)
		}
		if c.Definition.RawKind != rawKind {
			return fail(fmt.Errorf("claim kind mismatch"))
		}
		return c, false, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return fail(err)
	}
	var kind int
	var hash uint32
	var c BountyClaim
	err = tx.QueryRowContext(ctx, `SELECT i.raw_bap_kind,i.public_hash,r.slot,(SELECT next_item_order FROM character_inventory_state WHERE character_id=i.character_id) FROM items i JOIN selected_item_references r ON r.runtime_key_hex=i.runtime_key_hex AND r.character_id=i.character_id AND r.raw_bap_kind=i.raw_bap_kind WHERE i.runtime_key_hex=? AND i.character_id=? AND i.owner_account_id=? AND i.bucket='bounty'`, key, characterID, accountID).Scan(&kind, &hash, &c.Slot, &c.NextItemOrder)
	if err != nil {
		return fail(fmt.Errorf("active owned bounty required: %w", err))
	}
	def, ok := investment.BountyByRawKind(uint16(kind))
	quest, known := investment.QuestByRawKind(uint16(kind))
	if !ok || !known || kind != int(rawKind) || (hash != 0 && hash != quest.PublicHash) {
		return fail(fmt.Errorf("unsupported bounty identity"))
	}
	p, err := scanQuestProgress(tx.QueryRowContext(ctx, `SELECT `+questProgressColumns+` FROM quest_progress WHERE character_id=? AND runtime_key_hex=?`, characterID, key))
	if err != nil || !p.ObjectivesComplete {
		return fail(fmt.Errorf("bounty objectives not complete"))
	}
	if p.Definition.RawKind != rawKind || len(p.Definition.Objectives) != len(quest.Objectives) {
		return fail(fmt.Errorf("bounty definition mismatch"))
	}
	for i, o := range quest.Objectives {
		if p.Definition.Objectives[i] != o {
			return fail(fmt.Errorf("bounty objective definition mismatch"))
		}
	}
	var subclassBaseXP int64
	for _, r := range def.Rewards {
		// Bounty declarations identify Experience semantically and publish it
		// through display XP. Native claims also credit the level counter; the
		// same base award reaches the equipped subclass once, not once per slot.
		if r.Hash == investment.RewardExperience {
			for _, progression := range investment.CharacterXPProgressions() {
				if err = addRewardProgressionTx(ctx, tx, characterID, progression.Slot, r.Amount); err != nil {
					return fail(err)
				}
			}
			subclassBaseXP += int64(r.Amount)
		} else if err = addRewardProgressionTx(ctx, tx, characterID, r.ProgressionSlot, r.Amount); err != nil {
			return fail(err)
		}
	}
	if subclassBaseXP > math.MaxInt32 {
		return fail(fmt.Errorf("subclass base XP award exceeds signed native counter"))
	}
	c.SubclassXP, err = awardEquippedSubclassXPTx(ctx, tx, accountID, characterID, int32(subclassBaseXP))
	if err != nil {
		return fail(err)
	}
	if err = syncCharacterLevelTx(ctx, tx, characterID); err != nil {
		return fail(err)
	}
	if err = completeNativeHistoryTx(ctx, tx, characterID, []int{def.HistoryIndex}); err != nil {
		return fail(err)
	}
	c.CharacterID, c.RuntimeKeyHex, c.Definition, c.ClaimedAt = characterID, key, def, time.Now().UTC().Format(time.RFC3339Nano)
	encoded, _ := json.Marshal(c)
	if _, err = tx.ExecContext(ctx, `INSERT INTO bounty_claims(character_id,runtime_key_hex,receipt_json) VALUES(?,?,?)`, characterID, key, string(encoded)); err != nil {
		return fail(err)
	}
	changes, _, err := s.applyQuestFactTx(ctx, tx, QuestFactRequest{AccountID: accountID, CharacterID: characterID, Kind: "bounty-claimed", EventID: "bounty/" + key, BountyKey: key}, true)
	if err != nil {
		return fail(err)
	}
	current, _, err := s.reconcileQuestConditionsTx(ctx, tx, accountID, characterID)
	if err != nil {
		return fail(err)
	}
	mergeQuestChanges(&changes, current)
	c.QuestChanges = &changes
	encoded, err = json.Marshal(c)
	if err != nil {
		return fail(err)
	}
	if _, err := tx.ExecContext(ctx, `UPDATE bounty_claims SET receipt_json=? WHERE character_id=? AND runtime_key_hex=?`, string(encoded), characterID, key); err != nil {
		return fail(err)
	}
	if _, err = tx.ExecContext(ctx, `DELETE FROM items WHERE runtime_key_hex=?`, key); err != nil {
		return fail(err)
	}
	if err = tx.Commit(); err != nil {
		return fail(err)
	}
	return c, true, nil
}
