package db

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"reflect"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

const missionQuestEvent = "mission-quest-progress"

// ErrMissionQuestBaseline means an owned multi-objective quest has no durable
// starting counters. Callers must initialize its complete known state, not infer
// the other objectives from a mission completion or a captured inventory row.
var ErrMissionQuestBaseline = errors.New("mission quest requires a persisted objective baseline")

// MissionQuestResult is the durable decision for one completed mission. Empty
// decisions are stored too: retrying an old completion cannot credit a quest
// acquired after that completion was processed.
type MissionQuestResult struct {
	InstanceID  string            `json:"instance_id"`
	EventID     string            `json:"event_id"`
	AccountID   string            `json:"account_id"`
	CharacterID string            `json:"character_id"`
	Activity    string            `json:"activity"`
	Outcome     string            `json:"outcome"`
	Progress    *QuestProgress    `json:"quest_progress,omitempty"`
	Claim       *QuestRewardClaim `json:"quest_claim,omitempty"`
	XP          int32             `json:"quest_xp,omitempty"`
}

type missionQuestBinding struct {
	kind      uint16
	objective uint32
}

// These are evidenced mission events, not permission to complete every quest
// objective. June16: Dark Within51399 sets Secrets[0]; Warmind60760 retires the
// two-objective step. Step replacements5332/60760 each grant a separate500XP.
var missionQuestBindings = map[string]missionQuestBinding{
	"restoration": {0x98b5, 726714903},
	"dark-within": {0x98b7, 2024917207},
	"warmind":     {0x98b7, 2024917204},
}

// ApplyMissionQuestProgress requires an owned, persisted mission-complete award.
// It atomically credits only the matching active quest, replaces a completed
// step using its package successor, awards500XP, and stores both mission and
// once-per-character-step receipts. The bool reports a newly stored decision;
// callers must project current DB state even on a retry after delivery failure.
func (s *Store) ApplyMissionQuestProgress(ctx context.Context, accountID, cid, instanceID string) (MissionQuestResult, bool, error) {
	fail := func(e error) (MissionQuestResult, bool, error) { return MissionQuestResult{}, false, e }
	if accountID == "" || cid == "" || instanceID == "" || len(instanceID) > 160 || s.accountID != "" && s.accountID != accountID {
		return fail(fmt.Errorf("invalid mission quest identity"))
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fail(err)
	}
	defer tx.Rollback()
	query := `SELECT account_id FROM characters WHERE id=?`
	if tx.postgres {
		query += ` FOR UPDATE`
	}
	var owner string
	if err = tx.QueryRowContext(ctx, query, cid).Scan(&owner); err != nil || owner != accountID {
		return fail(fmt.Errorf("mission quest character ownership mismatch"))
	}
	var raw string
	if err = tx.QueryRowContext(ctx, `SELECT state_json FROM game_instances WHERE id=?`, instanceID).Scan(&raw); err != nil {
		return fail(err)
	}
	var instance struct{ Owner, Activity string }
	if err = json.Unmarshal([]byte(raw), &instance); err != nil || instance.Owner != accountID+"/"+cid {
		return fail(fmt.Errorf("mission quest instance ownership mismatch"))
	}
	if err = tx.QueryRowContext(ctx, `SELECT receipt_json FROM activity_awards WHERE instance_id=? AND event_id='mission-complete' AND character_id=?`, instanceID, cid).Scan(&raw); err != nil {
		return fail(fmt.Errorf("mission completion receipt required: %w", err))
	}
	var completed ActivityAward
	if err = json.Unmarshal([]byte(raw), &completed); err != nil || completed.AccountID != accountID || completed.CharacterID != cid || completed.InstanceID != instanceID || completed.EventID != "mission-complete" {
		return fail(fmt.Errorf("invalid mission completion receipt"))
	}
	result := MissionQuestResult{InstanceID: instanceID, EventID: missionQuestEvent, AccountID: accountID, CharacterID: cid, Activity: instance.Activity}
	binding, supported := missionQuestBindings[instance.Activity]
	if !supported {
		result.Outcome = "not-applicable"
		return result, false, nil
	}
	err = tx.QueryRowContext(ctx, `SELECT receipt_json FROM activity_awards WHERE instance_id=? AND event_id=? AND character_id=?`, instanceID, missionQuestEvent, cid).Scan(&raw)
	if err == nil {
		if err = json.Unmarshal([]byte(raw), &result); err != nil {
			return fail(err)
		}
		return result, false, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return fail(err)
	}
	finish := func(outcome string) (MissionQuestResult, bool, error) {
		result.Outcome = outcome
		encoded, e := json.Marshal(result)
		if e != nil {
			return fail(e)
		}
		if _, e = tx.ExecContext(ctx, `INSERT INTO activity_awards(instance_id,event_id,character_id,receipt_json) VALUES(?,?,?,?)`, instanceID, missionQuestEvent, cid, string(encoded)); e != nil {
			return fail(e)
		}
		if e = tx.Commit(); e != nil {
			return fail(e)
		}
		return result, true, nil
	}
	step, ok := investment.StoryQuestStepByRawKind(binding.kind)
	itemDefinition, itemDefined := investment.APIItemByRawKind(binding.kind)
	definition, defined := investment.QuestByRawKind(binding.kind)
	if !ok || !defined || !itemDefined || step.Item.Hash != definition.PublicHash || step.SuccessorHash == 0 {
		return fail(fmt.Errorf("mission quest package definition unavailable"))
	}
	var claimed int
	if err = tx.QueryRowContext(ctx, `SELECT count(*) FROM quest_reward_claims WHERE character_id=? AND step_hash=?`, cid, step.Item.Hash).Scan(&claimed); err != nil {
		return fail(err)
	}
	if claimed != 0 {
		return finish("already-claimed")
	}
	err = tx.QueryRowContext(ctx, `SELECT source_json FROM imported_quest_history WHERE character_id=? AND public_hash=?`, cid, itemDefinition.QuestlineHash).Scan(&raw)
	if err == nil {
		var history struct{ Completed bool }
		if err = json.Unmarshal([]byte(raw), &history); err != nil {
			return fail(err)
		}
		if history.Completed {
			return finish("imported-complete")
		}
	} else if !errors.Is(err, sql.ErrNoRows) {
		return fail(err)
	}
	rows, err := tx.QueryContext(ctx, `SELECT i.runtime_key_hex,i.public_hash FROM items i JOIN selected_item_references r ON r.runtime_key_hex=i.runtime_key_hex AND r.character_id=i.character_id AND r.raw_bap_kind=i.raw_bap_kind WHERE i.owner_account_id=? AND i.character_id=? AND i.bucket='quest' AND i.raw_bap_kind=?`, accountID, cid, binding.kind)
	if err != nil {
		return fail(err)
	}
	var key string
	count := 0
	for rows.Next() {
		var hash uint32
		if err = rows.Scan(&key, &hash); err != nil {
			break
		}
		if hash != 0 && hash != step.Item.Hash {
			err = fmt.Errorf("mission quest identity mismatch")
			break
		}
		count++
	}
	if err == nil {
		err = rows.Err()
	}
	rows.Close()
	if err != nil {
		return fail(err)
	}
	if count == 0 {
		return finish("quest-not-owned")
	}
	if count != 1 {
		return fail(fmt.Errorf("ambiguous owned mission quest"))
	}
	progress, err := scanQuestProgress(tx.QueryRowContext(ctx, `SELECT `+questProgressColumns+` FROM quest_progress WHERE character_id=? AND runtime_key_hex=?`, cid, key))
	if errors.Is(err, sql.ErrNoRows) {
		if len(definition.Objectives) != 1 {
			return fail(fmt.Errorf("%w: %s", ErrMissionQuestBaseline, key))
		}
		progress = QuestProgress{CharacterID: cid, RuntimeKeyHex: key, Definition: definition}
	} else if err != nil {
		return fail(err)
	}
	if !reflect.DeepEqual(progress.Definition, definition) {
		return fail(fmt.Errorf("mission quest definition changed; explicit migration required"))
	}
	found := false
	for i, objective := range definition.Objectives {
		if objective.Hash == binding.objective {
			progress.Values[i], found = objective.Target, true
		}
	}
	if !found {
		return fail(fmt.Errorf("mission quest objective missing from package definition"))
	}
	progress.Revision++
	progress.UpdatedAt = time.Now().UTC().Format(time.RFC3339Nano)
	progress.evaluate()
	result.Progress = &progress
	definitions, _ := json.Marshal(definition)
	values, _ := json.Marshal(progress.Values)
	if _, err = tx.ExecContext(ctx, `INSERT INTO quest_progress(runtime_key_hex,character_id,definition_json,values_json,revision,updated_at) VALUES(?,?,?,?,?,?) ON CONFLICT(runtime_key_hex) DO UPDATE SET values_json=excluded.values_json,revision=excluded.revision,updated_at=excluded.updated_at`, key, cid, string(definitions), string(values), progress.Revision, progress.UpdatedAt); err != nil {
		return fail(err)
	}
	request, _ := json.Marshal(QuestProgressMutation{CharacterID: cid, RuntimeKeyHex: key, EventID: "mission/" + instanceID, Mode: "set", Objectives: []QuestObjectiveChange{{Hash: binding.objective, Value: 1}}})
	if _, err = tx.ExecContext(ctx, `INSERT INTO quest_progress_events(runtime_key_hex,event_id,request_json) VALUES(?,?,?)`, key, "mission/"+instanceID, string(request)); err != nil {
		return fail(err)
	}
	if !progress.ObjectivesComplete {
		return finish("objective-updated")
	}
	next, nextOK := investment.APIItemByHash(step.SuccessorHash)
	nextDefinition, nextDefined := investment.QuestByRawKind(next.RawKind)
	if !nextOK || !nextDefined || nextDefinition.PublicHash != next.Hash || next.QuestlineHash != itemDefinition.QuestlineHash {
		return fail(fmt.Errorf("mission quest successor unavailable"))
	}
	claim := QuestRewardClaim{CharacterID: cid, RuntimeKeyHex: key, StepHash: step.Item.Hash, SuccessorKey: questRewardKey(cid, step.Item.Hash, "successor"), ClaimedAt: progress.UpdatedAt, CompletedProgress: progress, CompletionRequest: string(request)}
	// Reject an occupied successor instead of letting GrantItem's upsert adopt it.
	var occupied int
	if err = tx.QueryRowContext(ctx, `SELECT count(*) FROM items WHERE runtime_key_hex=?`, claim.SuccessorKey).Scan(&occupied); err != nil {
		return fail(err)
	}
	if occupied != 0 {
		return fail(fmt.Errorf("mission quest successor key occupied"))
	}
	if _, err = tx.ExecContext(ctx, `DELETE FROM items WHERE runtime_key_hex=? AND character_id=?`, key, cid); err != nil {
		return fail(err)
	}
	if err = grantItemTx(ctx, tx, GrantItemInput{OwnerAccountID: accountID, CharacterID: cid, RuntimeKeyHex: claim.SuccessorKey, RawBAPKind: int(next.RawKind), PublicHash: int64(next.Hash), Name: next.Name, Bucket: "quest", Container: "inventory", StackCount: 1}, progress.UpdatedAt); err != nil {
		return fail(err)
	}
	definitions, _ = json.Marshal(nextDefinition)
	values, _ = json.Marshal([8]int32{})
	if _, err = tx.ExecContext(ctx, `INSERT INTO quest_progress(character_id,runtime_key_hex,definition_json,values_json,revision,updated_at) VALUES(?,?,?,?,1,?)`, cid, claim.SuccessorKey, string(definitions), string(values), progress.UpdatedAt); err != nil {
		return fail(err)
	}
	if err = awardMissionQuestXPTx(ctx, tx, cid); err != nil {
		return fail(err)
	}
	encoded, _ := json.Marshal(claim)
	if _, err = tx.ExecContext(ctx, `INSERT INTO quest_reward_claims(character_id,step_hash,runtime_key_hex,receipt_json) VALUES(?,?,?,?)`, cid, step.Item.Hash, key, string(encoded)); err != nil {
		return fail(err)
	}
	result.Claim, result.XP = &claim, 500
	return finish("step-advanced")
}

func awardMissionQuestXPTx(ctx context.Context, tx *transaction, cid string) error {
	for _, slot := range []int{3, 5} {
		if err := initializeMissingRewardProgressionTx(ctx, tx, cid, slot); err != nil {
			return err
		}
		var values [3]int64
		if err := tx.QueryRowContext(ctx, `SELECT value0,value1,value2 FROM reward_progressions WHERE character_id=? AND slot=?`, cid, slot).Scan(&values[0], &values[1], &values[2]); err != nil {
			return err
		}
		for i := range values {
			values[i] += 500
			if values[i] > math.MaxInt32 {
				return fmt.Errorf("mission quest XP overflow")
			}
		}
		if _, err := tx.ExecContext(ctx, `UPDATE reward_progressions SET value0=?,value1=?,value2=? WHERE character_id=? AND slot=?`, values[0], values[1], values[2], cid, slot); err != nil {
			return err
		}
	}
	return syncCharacterLevelTx(ctx, tx, cid)
}
