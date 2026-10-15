package db

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

type QuestObjectiveChange struct {
	Hash  uint32 `json:"objective_hash"`
	Value int32  `json:"value"`
}

func (c *QuestObjectiveChange) UnmarshalJSON(data []byte) error {
	var input struct {
		Hash  *uint32 `json:"objective_hash"`
		Value *int32  `json:"value"`
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&input); err != nil {
		return err
	}
	if input.Hash == nil || input.Value == nil {
		return fmt.Errorf("objective_hash and explicit value required")
	}
	c.Hash, c.Value = *input.Hash, *input.Value
	return nil
}

// Trusted gameplay/admin input. Client incidents must first be validated by
// their gameplay handler. An event ID names one award for one quest instance.
type QuestProgressMutation struct {
	CharacterID      string                 `json:"character_id"`
	RuntimeKeyHex    string                 `json:"runtime_key_hex"`
	EventID          string                 `json:"event_id"`
	Mode             string                 `json:"mode"` // set or increment; unspecified objectives are preserved
	Objectives       []QuestObjectiveChange `json:"objectives"`
	ExpectedRevision *int64                 `json:"expected_revision,omitempty"`
}

type QuestProgress struct {
	CharacterID        string                     `json:"character_id"`
	RuntimeKeyHex      string                     `json:"runtime_key_hex"`
	Definition         investment.QuestDefinition `json:"definition"`
	Values             [8]int32                   `json:"values"`
	Revision           int64                      `json:"revision"`
	UpdatedAt          string                     `json:"updated_at"`
	DefinitionVersion  string                     `json:"definition_version,omitempty"`
	ObjectivesComplete bool                       `json:"objectives_complete"`
}

func (p *QuestProgress) evaluate() {
	p.ObjectivesComplete = len(p.Definition.Objectives) != 0
	for i, o := range p.Definition.Objectives {
		p.ObjectivesComplete = p.ObjectivesComplete && p.Values[i] >= o.Target
	}
}

type rowScanner interface{ Scan(...any) error }

func scanQuestProgress(row rowScanner) (QuestProgress, error) {
	var p QuestProgress
	var definition, values string
	if err := row.Scan(&p.CharacterID, &p.RuntimeKeyHex, &definition, &values, &p.Revision, &p.UpdatedAt, &p.DefinitionVersion); err != nil {
		return p, err
	}
	if err := json.Unmarshal([]byte(definition), &p.Definition); err != nil {
		return p, err
	}
	if err := json.Unmarshal([]byte(values), &p.Values); err != nil {
		return p, err
	}
	if len(p.Definition.Objectives) > 8 {
		return p, fmt.Errorf("invalid stored objective count")
	}
	p.evaluate()
	return p, nil
}

const questProgressColumns = `character_id, runtime_key_hex, definition_json, values_json, revision, updated_at, policy_version`

// ListQuestProgress returns active quest instances only. Replaced/abandoned
// items cannot regain membership merely because their old progress still exists.
func (s *Store) ListQuestProgress(ctx context.Context, characterID string) ([]QuestProgress, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT p.character_id, p.runtime_key_hex, p.definition_json, p.values_json, p.revision, p.updated_at, p.policy_version
      FROM quest_progress p JOIN selected_item_references r ON r.character_id=p.character_id AND r.runtime_key_hex=p.runtime_key_hex
      WHERE p.character_id=? AND (?='' OR p.character_id IN (SELECT id FROM characters WHERE account_id=?)) ORDER BY r.slot`, characterID, s.accountID, s.accountID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []QuestProgress{}
	for rows.Next() {
		p, err := scanQuestProgress(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// ApplyQuestProgress commits counters and the deduplication receipt together.
// Success is durable even if later network delivery fails. A repeated event
// returns CURRENT state, so retries cannot roll the client back to an old value.
func (s *Store) ApplyQuestProgress(ctx context.Context, input QuestProgressMutation) (QuestProgress, bool, error) {
	return retryReceipt(ctx, func(ctx context.Context) (QuestProgress, bool, error) {
		return s.applyQuestProgressAttempt(ctx, input)
	})
}

func (s *Store) applyQuestProgressAttempt(ctx context.Context, input QuestProgressMutation) (QuestProgress, bool, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return QuestProgress{}, false, err
	}
	defer tx.Rollback()
	state, applied, err := s.applyQuestProgressTx(ctx, tx, input)
	if err != nil || !applied {
		return state, applied, err
	}
	if err := tx.Commit(); err != nil {
		return QuestProgress{}, false, err
	}
	return state, true, nil
}

// applyQuestProgressTx shares validation, counters, claims and event receipts
// with callers that atomically credit several owned quests in one activity.
func (s *Store) applyQuestProgressTx(ctx context.Context, tx *transaction, input QuestProgressMutation) (QuestProgress, bool, error) {
	fail := func(err error) (QuestProgress, bool, error) { return QuestProgress{}, false, err }
	key, err := strconv.ParseUint(strings.TrimPrefix(strings.ToLower(input.RuntimeKeyHex), "0x"), 16, 64)
	if err != nil || key == 0 {
		return fail(fmt.Errorf("valid runtime_key_hex required"))
	}
	input.RuntimeKeyHex = fmt.Sprintf("%016x", key)
	if input.CharacterID == "" || strings.TrimSpace(input.EventID) == "" || len(input.EventID) > 200 {
		return fail(fmt.Errorf("character_id and event_id (1..200 bytes) required"))
	}
	if input.Mode != "set" && input.Mode != "increment" {
		return fail(fmt.Errorf("mode must be set or increment"))
	}
	if len(input.Objectives) == 0 || len(input.Objectives) > 8 {
		return fail(fmt.Errorf("one to eight objective changes required"))
	}
	input.Objectives = append([]QuestObjectiveChange(nil), input.Objectives...)
	sort.Slice(input.Objectives, func(i, j int) bool { return input.Objectives[i].Hash < input.Objectives[j].Hash })
	for i, o := range input.Objectives {
		if o.Hash == 0 || o.Value < 0 || (i > 0 && input.Objectives[i-1].Hash == o.Hash) {
			return fail(fmt.Errorf("invalid or duplicate objective change"))
		}
	}
	request, _ := json.Marshal(input)
	// Check the scoped owner before either the active item or a redeemed-event
	// retry can expose another character's receipt or update its progress.
	var account string
	if err := tx.QueryRowContext(ctx, `SELECT account_id FROM characters WHERE id=? AND (?='' OR account_id=?)`, input.CharacterID, s.accountID, s.accountID).Scan(&account); err != nil {
		return fail(fmt.Errorf("quest character is not owned: %w", err))
	}
	if _, err := lockQuestCharacterTx(ctx, tx, account, input.CharacterID); err != nil {
		return fail(err)
	}
	// An automatic step award retires its old runtime row. Preserve exact
	// final-event retry semantics using the durable claim instead of resurrecting it.
	var claimJSON string
	err = tx.QueryRowContext(ctx, `SELECT receipt_json FROM quest_reward_claims WHERE character_id=? AND runtime_key_hex=?`, input.CharacterID, input.RuntimeKeyHex).Scan(&claimJSON)
	if err == nil {
		var claim QuestRewardClaim
		if err = json.Unmarshal([]byte(claimJSON), &claim); err != nil {
			return fail(err)
		}
		if claim.CompletionRequest != string(request) && claim.ProgressRequests[input.EventID] != string(request) {
			return fail(fmt.Errorf("quest instance already redeemed"))
		}
		return claim.CompletedProgress, false, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return fail(err)
	}
	var kind int
	var publicHash int64
	// An active selected reference and matching account/character ownership
	// are required; possession of a runtime key alone is not authorization.
	err = tx.QueryRowContext(ctx, `SELECT i.raw_bap_kind, i.public_hash FROM items i
      JOIN characters c ON c.id=i.character_id AND c.account_id=i.owner_account_id
      JOIN selected_item_references r ON r.runtime_key_hex=i.runtime_key_hex AND r.character_id=i.character_id AND r.raw_bap_kind=i.raw_bap_kind
      WHERE i.runtime_key_hex=? AND i.character_id=? AND i.bucket IN ('quest','bounty')`, input.RuntimeKeyHex, input.CharacterID).Scan(&kind, &publicHash)
	if err != nil {
		return fail(fmt.Errorf("active owned quest required: %w", err))
	}
	def, ok := investment.QuestByRawKind(uint16(kind))
	if kind < 0 || kind > 65535 || !ok || (publicHash != 0 && uint32(publicHash) != def.PublicHash) {
		return fail(fmt.Errorf("quest has no matching numeric objective definition"))
	}
	state, err := scanQuestProgress(tx.QueryRowContext(ctx, `SELECT `+questProgressColumns+` FROM quest_progress WHERE runtime_key_hex=?`, input.RuntimeKeyHex))
	if errors.Is(err, sql.ErrNoRows) {
		state = QuestProgress{CharacterID: input.CharacterID, RuntimeKeyHex: input.RuntimeKeyHex, Definition: def}
	} else if err != nil {
		return fail(err)
	}
	if !reflect.DeepEqual(state.Definition, def) {
		return fail(fmt.Errorf("stored quest definition changed; explicit migration required"))
	}
	transition, supported := investment.QuestStepTransitionByKind(def.RawKind)
	if state.Revision == 0 && supported {
		state.DefinitionVersion = transition.DefinitionVersion
	}
	if err := validateQuestProgressPolicyTx(ctx, tx, input.CharacterID, input.RuntimeKeyHex, state, transition, supported); err != nil {
		return fail(err)
	}
	var prior string
	err = tx.QueryRowContext(ctx, `SELECT request_json FROM quest_progress_events WHERE runtime_key_hex=? AND event_id=?`, input.RuntimeKeyHex, input.EventID).Scan(&prior)
	if err == nil {
		if prior != string(request) {
			return fail(fmt.Errorf("event_id reused with a different mutation"))
		}
		return state, false, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return fail(err)
	}
	itemDefinition, _ := investment.APIItemByRawKind(def.RawKind)
	if err := requireUnambiguousQuestParentTx(ctx, tx, account, input.CharacterID, itemDefinition.QuestlineHash); err != nil {
		return fail(err)
	}
	if input.ExpectedRevision != nil && *input.ExpectedRevision != state.Revision {
		return fail(fmt.Errorf("quest revision conflict: current %d", state.Revision))
	}
	// Legacy captured progress is not a database baseline. Require an explicit
	// complete starting snapshot rather than silently zeroing other objectives.
	if state.Revision == 0 && (input.Mode != "set" || len(input.Objectives) != len(def.Objectives)) {
		return fail(fmt.Errorf("initialize quest with mode set and every defined objective"))
	}
	for _, change := range input.Objectives {
		slot := -1
		for i, objective := range def.Objectives {
			if objective.Hash == change.Hash {
				slot = i
				break
			}
		}
		if slot < 0 {
			return fail(fmt.Errorf("objective %d does not belong to quest %s", change.Hash, def.Name))
		}
		value := int64(change.Value)
		if input.Mode == "increment" {
			value += int64(state.Values[slot])
		}
		if value > int64(def.Objectives[slot].Target) {
			value = int64(def.Objectives[slot].Target)
		}
		state.Values[slot] = int32(value)
	}
	state.Revision++
	state.UpdatedAt = time.Now().UTC().Format(time.RFC3339Nano)
	state.evaluate()
	definitions, _ := json.Marshal(def)
	values, _ := json.Marshal(state.Values)
	_, err = tx.ExecContext(ctx, `INSERT INTO quest_progress (runtime_key_hex, character_id, definition_json, values_json, revision, updated_at, policy_version)
      VALUES (?,?,?,?,?,?,?) ON CONFLICT(runtime_key_hex) DO UPDATE SET values_json=excluded.values_json, revision=excluded.revision, updated_at=excluded.updated_at, policy_version=excluded.policy_version`,
		state.RuntimeKeyHex, state.CharacterID, string(definitions), string(values), state.Revision, state.UpdatedAt, state.DefinitionVersion)
	if err != nil {
		return fail(err)
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO quest_progress_events(runtime_key_hex,event_id,request_json) VALUES(?,?,?)`, state.RuntimeKeyHex, input.EventID, string(request)); err != nil {
		return fail(err)
	}
	if supported && transition.Trigger == investment.QuestTransitionAutomatic && !investment.QuestStepRequiresMissionCompletion(def.RawKind) && state.ObjectivesComplete {
		claim, _, e := claimQuestRewardTx(ctx, tx, account, input.CharacterID, input.RuntimeKeyHex, def.RawKind, 0, false)
		if e != nil {
			return fail(e)
		}
		claim.CompletionRequest = string(request)
		encoded, _ := json.Marshal(claim)
		if _, err = tx.ExecContext(ctx, `UPDATE quest_reward_claims SET receipt_json=? WHERE character_id=? AND step_hash=?`, string(encoded), input.CharacterID, transition.StepHash); err != nil {
			return fail(err)
		}
	}
	return state, true, nil
}
