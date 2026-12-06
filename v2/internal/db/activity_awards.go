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

// ActivityAward is a server decision, never a client-supplied grant request.
// EventID identifies either an incremental award or the final completion grant.
// Persisting the decision keeps retries from rerolling loot or duplicating XP.
type ActivityAward struct {
	QuestChanges                *QuestVendorActionResult   `json:"quest_changes,omitempty"`
	SubclassXP                  *SubclassXPAward           `json:"subclass_xp,omitempty"`
	Checkpoint                  *CheckpointMutation        `json:"checkpoint,omitempty"`
	CompleteGuardianIntro       bool                       `json:"complete_guardian_intro,omitempty"`
	ActivityHash                uint32                     `json:"activity_hash,omitempty"`
	CompletedHistory            []int                      `json:"completed_history,omitempty"`
	InstanceID                  string                     `json:"instance_id"`
	EventID                     string                     `json:"event_id"`
	AccountID                   string                     `json:"account_id"`
	CharacterID                 string                     `json:"character_id"`
	DeferItemsUntilReturn       bool                       `json:"defer_items_until_return,omitempty"`
	EquipEmptyBucketsOnDelivery bool                       `json:"equip_empty_buckets_on_delivery,omitempty"`
	CompletedAtUnixMilli        int64                      `json:"completed_at_unix_milli,omitempty"`
	CompletionCommandID         string                     `json:"completion_command_id,omitempty"`
	Progressions                []ActivityProgressionAward `json:"progressions,omitempty"`
	Items                       []GrantItemInput           `json:"items,omitempty"`
	Stacks                      []StackAward               `json:"stacks,omitempty"`
	QueueStacksOnOverflow       bool                       `json:"queue_stacks_on_overflow,omitempty"`
	Weekly                      []WeeklyAward              `json:"weekly,omitempty"`
	AccountWeekly               []AccountWeeklyAward       `json:"account_weekly,omitempty"`
	Discovery                   *DiscoveryAward            `json:"discovery,omitempty"`
	Glimmer                     int                        `json:"glimmer,omitempty"`
}

// DiscoveryAward gates a server-authored reward sequence on persistent history.
// Rewards are indexed by the number of discoveries already completed in Group.
// Counting and marking happen under the same character lock as the inventory
// mutation, so another launch cannot claim or advance the sequence twice.
type DiscoveryAward struct {
	Slot    int            `json:"slot"`
	Group   []int          `json:"group"`
	Rewards [][]StackAward `json:"rewards,omitempty"`
}

type ActivityProgressionAward struct {
	Slot   int   `json:"slot"`
	Amount int32 `json:"amount"`
}

// ActivityAwardReceipt retrieves a previously committed decision. This lets
// delivery retries proceed even if no new inventory reference slots are free.
func (s *Store) ActivityAwardReceipt(ctx context.Context, instanceID, eventID, characterID string) (ActivityAward, bool, error) {
	var encoded string
	err := s.db.QueryRowContext(ctx, `SELECT receipt_json FROM activity_awards WHERE instance_id=? AND event_id=? AND character_id=? AND (?='' OR character_id IN (SELECT id FROM characters WHERE account_id=?))`, instanceID, eventID, characterID, s.accountID, s.accountID).Scan(&encoded)
	if errors.Is(err, sql.ErrNoRows) {
		return ActivityAward{}, false, nil
	}
	if err != nil {
		return ActivityAward{}, false, err
	}
	var receipt ActivityAward
	if err = json.Unmarshal([]byte(encoded), &receipt); err != nil {
		return ActivityAward{}, false, err
	}
	return receipt, true, nil
}

// ApplyActivityAward commits the immutable award receipt, inventory and XP
// together. On retry the stored decision wins, including its original loot roll.
// Callers must project the returned receipt, not their newly proposed award.
func (s *Store) ApplyActivityAward(ctx context.Context, award ActivityAward) (ActivityAward, bool, error) {
	return retryReceipt(ctx, func(ctx context.Context) (ActivityAward, bool, error) {
		return s.applyActivityAwardAttempt(ctx, award)
	})
}

func (s *Store) applyActivityAwardAttempt(ctx context.Context, award ActivityAward) (ActivityAward, bool, error) {
	fail := func(err error) (ActivityAward, bool, error) { return ActivityAward{}, false, err }
	if s.accountID != "" && s.accountID != award.AccountID {
		return fail(fmt.Errorf("activity award account ownership mismatch"))
	}
	if award.InstanceID == "" || award.EventID == "" || len(award.EventID) > 256 {
		return fail(fmt.Errorf("activity award identity required"))
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fail(err)
	}
	defer tx.Rollback()
	if _, err := lockQuestCharacterTx(ctx, tx, award.AccountID, award.CharacterID); err != nil {
		return fail(fmt.Errorf("activity award character ownership mismatch: %w", err))
	}
	var state string
	if err := tx.QueryRowContext(ctx, `SELECT state_json FROM game_instances WHERE id=?`, award.InstanceID).Scan(&state); err != nil {
		return fail(err)
	}

	var instance struct {
		Owner        string                   `json:"owner"`
		State        map[string]any           `json:"state"`
		Activity     string                   `json:"activity"`
		ActivityHash uint32                   `json:"activity_hash"`
		Pending      []completionAwardCommand `json:"pending"`
	}
	if err = json.Unmarshal([]byte(state), &instance); err != nil {
		return fail(fmt.Errorf("activity award instance ownership mismatch"))
	}
	participant, err := gameParticipantTx(ctx, tx, award.InstanceID, instance.Owner, award.AccountID, award.CharacterID, false)
	if err != nil {
		return fail(err)
	}
	if !participant {
		return fail(fmt.Errorf("activity award instance ownership mismatch"))
	}
	if award.ActivityHash != 0 && instance.ActivityHash != 0 && award.ActivityHash != instance.ActivityHash {
		return fail(fmt.Errorf("mission reward activity mismatch"))
	}
	receipt, found, err := loadJSONReceiptTx[ActivityAward](
		ctx, tx,
		`SELECT receipt_json FROM activity_awards WHERE instance_id=? AND event_id=? AND character_id=?`,
		award.InstanceID, award.EventID, award.CharacterID,
	)
	if err != nil {
		return fail(err)
	}
	if found {
		return receipt, false, nil
	}
	if instance.Owner != award.AccountID+"/"+award.CharacterID {
		if err := validateParticipantAwardTx(ctx, tx, award, instance.Pending); err != nil {
			return fail(fmt.Errorf("activity award instance ownership mismatch: %w", err))
		}
	}
	award.SubclassXP = nil // Derived only from this transaction's earned base XP.
	if err = applyCheckpointMutationTx(ctx, tx, &award, instance.Activity); err != nil {
		return fail(err)
	}
	roiRaidCompletion := award.EventID == "mission-complete" && investment.ROIRaidNormalActivity(instance.Activity, instance.ActivityHash)
	if roiRaidCompletion {
		if instance.State["completed"] != true {
			return fail(fmt.Errorf("normal Wrath completion requires the completed encounter"))
		}
		if err = qualifyROIRaidCompletionTx(ctx, tx, &award, instance.Pending); err != nil {
			return fail(err)
		}
	}
	addHeroicStrikeCompletionAwards(&award, instance.Activity, instance.ActivityHash, instance.Pending)
	addNightfallStrikeCompletionAwards(&award, instance.Activity, instance.ActivityHash, instance.Pending)
	if err = claimWeeklyAwardsTx(ctx, tx, &award); err != nil {
		return fail(err)
	}
	if err = claimAccountWeeklyAwardsTx(ctx, tx, &award); err != nil {
		return fail(err)
	}
	discoveryAlreadyComplete := false
	skippedDiscoverySlot := 0
	if award.Discovery != nil {
		var raw string
		if err = tx.QueryRowContext(ctx, `SELECT progression_json FROM characters WHERE id=?`, award.CharacterID).Scan(&raw); err != nil {
			return fail(err)
		}
		history, err := investment.StoredCharacterHistory(raw)
		if err != nil {
			return fail(err)
		}
		discovery := award.Discovery
		seen, completed := map[int]bool{}, 0
		for _, slot := range discovery.Group {
			if slot < 0 || slot >= len(history) || seen[slot] {
				return fail(fmt.Errorf("invalid discovery history group"))
			}
			seen[slot] = true
			if history[slot] == investment.HistoryTrue {
				completed++
			}
		}
		if !seen[discovery.Slot] || len(discovery.Rewards) != len(discovery.Group) {
			return fail(fmt.Errorf("invalid discovery reward sequence"))
		}
		if history[discovery.Slot] == investment.HistoryTrue {
			discoveryAlreadyComplete = true
			skippedDiscoverySlot = discovery.Slot
			award.Discovery = nil
		} else {
			award.Stacks = append(append([]StackAward(nil), award.Stacks...), discovery.Rewards[completed]...)
			award.CompletedHistory = append(append([]int(nil), award.CompletedHistory...), discovery.Slot)
		}
	}
	if award.EventID == "mission-complete" {
		if instance.ActivityHash != 0 {
			// The launch, rather than the first policy sharing a mission name,
			// owns variant identity across retries and server restarts.
			award.ActivityHash = instance.ActivityHash
		} else if policy, ok := investment.MissionRewardByKind(instance.Activity); ok {
			if award.ActivityHash != 0 && award.ActivityHash != policy.ActivityHash {
				return fail(fmt.Errorf("mission reward activity mismatch"))
			}
			award.ActivityHash = policy.ActivityHash
		}
	}
	if award.ActivityHash != 0 {
		policy, ok := investment.MissionRewardByActivity(award.ActivityHash)
		if award.EventID != "mission-complete" || (!ok && instance.ActivityHash == 0) || (ok && policy.Kind != instance.Activity) {
			return fail(fmt.Errorf("unsupported story completion policy"))
		}
		// Raids and the introductory mission use their own reward policies.
		// An admitted activity without an XP policy must not inherit another
		// variant's bonus just because it shares the same script.
		if ok {
			xp := investment.CharacterXPProgressions()
			progressions := []ActivityProgressionAward{{Slot: xp[0].Slot, Amount: policy.XP}, {Slot: xp[1].Slot, Amount: policy.XP}}
			for _, p := range award.Progressions {
				if p.Slot != xp[0].Slot && p.Slot != xp[1].Slot {
					progressions = append(progressions, p)
				}
			}
			award.Progressions = progressions
		}
	}
	if award.Checkpoint == nil && len(award.Weekly) == 0 && len(award.AccountWeekly) == 0 && len(award.Progressions) == 0 && len(award.Items) == 0 && len(award.Stacks) == 0 && len(award.CompletedHistory) == 0 && award.Glimmer == 0 && !award.CompleteGuardianIntro {
		if discoveryAlreadyComplete {
			return ActivityAward{InstanceID: award.InstanceID, EventID: award.EventID, AccountID: award.AccountID, CharacterID: award.CharacterID, CompletedHistory: []int{skippedDiscoverySlot}}, false, nil
		}
		// The normal RoI campaign has source-qualified quest credit even
		// while its numeric XP/loot policy remains unrecovered. Preserve the
		// original owned-set decision without inventing an XP amount.
		if !roiRaidCompletion && (award.CompletionCommandID == "" || instance.State["completed"] != true || !investment.ROICampaignActivity(instance.Activity, instance.ActivityHash)) {
			return fail(fmt.Errorf("empty activity award"))
		}
	}
	const glimmerHash, glimmerCap = 3159615086, 25000
	if award.Glimmer < 0 || award.Glimmer > glimmerCap {
		return fail(fmt.Errorf("invalid glimmer award"))
	}
	if award.Glimmer > 0 {
		if _, err = tx.ExecContext(ctx, `
INSERT INTO account_currencies(account_id,public_hash,value) VALUES(?,?,?)
ON CONFLICT(account_id,public_hash) DO UPDATE SET value=CASE
 WHEN account_currencies.value>=? THEN account_currencies.value
 WHEN account_currencies.value+excluded.value>? THEN ?
 ELSE account_currencies.value+excluded.value END`, award.AccountID, glimmerHash, award.Glimmer, glimmerCap, glimmerCap, glimmerCap); err != nil {
			return fail(err)
		}
	}
	var subclassBaseXP int64
	for _, p := range award.Progressions {
		if p.Slot < 0 || p.Slot >= 127 || p.Amount <= 0 {
			return fail(fmt.Errorf("invalid activity progression award"))
		}
		if err = addRewardProgressionTx(ctx, tx, award.CharacterID, p.Slot, p.Amount); err != nil {
			return fail(err)
		}
		if p.Slot == investment.CharacterXPProgressions()[1].Slot {
			subclassBaseXP += int64(p.Amount)
		}
	}
	if subclassBaseXP > math.MaxInt32 {
		return fail(fmt.Errorf("subclass base XP award exceeds signed native counter"))
	}
	award.SubclassXP, err = awardEquippedSubclassXPTx(ctx, tx, award.AccountID, award.CharacterID, int32(subclassBaseXP))
	if err != nil {
		return fail(err)
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	pendingStacks := false
	if len(award.Stacks) != 0 {
		if pendingStacks, err = grantOrQueueStacksTx(ctx, tx, award, now); err != nil {
			return fail(err)
		}
	}
	award.Items = append([]GrantItemInput(nil), award.Items...)
	delivery := grantDeliveryImmediate
	if award.DeferItemsUntilReturn {
		delivery = grantDeliveryOnReturn
	}
	for _, item := range award.Items {
		if item.CharacterID != award.CharacterID || item.OwnerAccountID != award.AccountID || item.RuntimeKeyHex == "" || item.RawBAPKind == 0 || (item.Container != "backpack" && !(award.DeferItemsUntilReturn && item.Container == "inventory")) || item.StackCount <= 0 || item.SelectedRef == nil {
			return fail(fmt.Errorf("invalid activity inventory award"))
		}
		r := item.SelectedRef
		if r.CharacterID != item.CharacterID || r.RuntimeKeyHex != item.RuntimeKeyHex || r.RawBAPKind != item.RawBAPKind {
			return fail(fmt.Errorf("activity reward reference mismatch"))
		}
		var occupied int
		if err = tx.QueryRowContext(ctx, `SELECT count(*) FROM items WHERE runtime_key_hex=?`, item.RuntimeKeyHex).Scan(&occupied); err != nil {
			return fail(err)
		}
		if occupied != 0 {
			return fail(fmt.Errorf("activity item key already exists"))
		}
		if err = tx.QueryRowContext(ctx, `SELECT count(*) FROM selected_item_references WHERE character_id=? AND slot=?`, item.CharacterID, r.Slot).Scan(&occupied); err != nil {
			return fail(err)
		}
		if occupied != 0 {
			return fail(fmt.Errorf("activity reward reference slot occupied"))
		}
		if err = grantItemWithReferencePolicyTx(ctx, tx, item, now, !award.DeferItemsUntilReturn, delivery); err != nil {
			return fail(err)
		}
	}
	// Receipts carry committed orders, never a caller's pre-transaction guess.
	for index, item := range award.Items {
		ref, err := selectedItemReferenceTx(ctx, tx, item.CharacterID, item.RuntimeKeyHex)
		if err != nil {
			return fail(err)
		}
		input := *item.SelectedRef
		input.Slot, input.NextItemOrder, input.ItemOrder = ref.Slot, ref.NextItemOrder, ref.ItemOrder
		award.Items[index].SelectedRef = &input
	}
	if err = syncCharacterLevelTx(ctx, tx, award.CharacterID); err != nil {
		return fail(err)
	}
	if err = completeNativeHistoryTx(ctx, tx, award.CharacterID, award.CompletedHistory); err != nil {
		return fail(err)
	}
	if roiRaidCompletion {
		if err = completeROIRaidHistoryTx(ctx, tx, award.CharacterID); err != nil {
			return fail(err)
		}
	}
	if award.CompleteGuardianIntro {
		if instance.Activity != "guardian-intro" || award.EventID != "mission-complete" {
			return fail(fmt.Errorf("intro completion requires its owned mission"))
		}
		var raw string
		if err = tx.QueryRowContext(ctx, `SELECT progression_json FROM characters WHERE id=?`, award.CharacterID).Scan(&raw); err != nil {
			return fail(err)
		}
		var profile map[string]json.RawMessage
		if err = json.Unmarshal([]byte(raw), &profile); err != nil {
			return fail(err)
		}
		var history []uint8
		if err = json.Unmarshal(profile["native_history"], &history); err != nil {
			return fail(err)
		}
		if len(history) != investment.HistoryEntryCount {
			return fail(fmt.Errorf("intro history unavailable"))
		}
		history[investment.HistoryInitialRestoration] = investment.HistoryFalse
		profile["native_history"], _ = json.Marshal(history)
		flags, e := investment.CharacterUnlockFlags(raw)
		if e != nil {
			return fail(e)
		}
		if flags != nil {
			flags[investment.HistoryInitialRestoration] = investment.LegacyHistoryFalse
			profile[investment.UnlockFlagProgressionKey], _ = json.Marshal(flags)
		}
		profile["guardian_intro"] = json.RawMessage(`false`)
		profile["first_run_cinematics_played"] = json.RawMessage(`true`)
		data, e := json.Marshal(profile)
		if e != nil {
			return fail(e)
		}
		if _, err = tx.ExecContext(ctx, `UPDATE characters SET progression_json=? WHERE id=?`, string(data), award.CharacterID); err != nil {
			return fail(err)
		}
	}
	if err = saveJSONReceiptTx(ctx, tx, award, `INSERT INTO activity_awards(instance_id,event_id,character_id,receipt_json) VALUES(?,?,?,?)`, award.InstanceID, award.EventID, award.CharacterID); err != nil {
		return fail(err)
	}
	if pendingStacks {
		if _, err = tx.ExecContext(ctx, `INSERT INTO activity_pending_stack_awards(instance_id,event_id,character_id) VALUES(?,?,?)`, award.InstanceID, award.EventID, award.CharacterID); err != nil {
			return fail(err)
		}
	}
	if award.DeferItemsUntilReturn {
		for _, item := range award.Items {
			if item.Container != "inventory" {
				return fail(fmt.Errorf("deferred reward must use pending inventory"))
			}
			if _, err = tx.ExecContext(ctx, `INSERT INTO activity_pending_rewards(runtime_key_hex,instance_id,event_id,character_id) VALUES(?,?,?,?)`, item.RuntimeKeyHex, award.InstanceID, award.EventID, award.CharacterID); err != nil {
				return fail(err)
			}
		}
	}
	if award.CompletionCommandID != "" && instance.State["completed"] == true {
		changes, _, err := s.applyQuestFactTx(ctx, tx, QuestFactRequest{AccountID: award.AccountID, CharacterID: award.CharacterID, Kind: "activity-completed", EventID: "activity/" + award.InstanceID + "/" + award.EventID, InstanceID: award.InstanceID, AwardEventID: award.EventID}, true)
		if err != nil {
			return fail(err)
		}
		current, _, err := s.reconcileQuestConditionsTx(ctx, tx, award.AccountID, award.CharacterID)
		if err != nil {
			return fail(err)
		}
		mergeQuestChanges(&changes, current)
		award.QuestChanges = &changes
		if err := updateJSONReceiptTx(ctx, tx, award, `UPDATE activity_awards SET receipt_json=? WHERE instance_id=? AND event_id=? AND character_id=?`, award.InstanceID, award.EventID, award.CharacterID); err != nil {
			return fail(err)
		}
	}
	if award.QuestChanges == nil && len(award.Progressions) != 0 {
		changes, _, err := s.reconcileQuestConditionsTx(ctx, tx, award.AccountID, award.CharacterID)
		if err != nil {
			return fail(err)
		}
		award.QuestChanges = &changes
		if err := updateJSONReceiptTx(ctx, tx, award, `UPDATE activity_awards SET receipt_json=? WHERE instance_id=? AND event_id=? AND character_id=?`, award.InstanceID, award.EventID, award.CharacterID); err != nil {
			return fail(err)
		}
	}
	if err = tx.Commit(); err != nil {
		return fail(err)
	}
	return award, true, nil
}

// PendingActivityAwards survives a disconnect between results and Director return.
func (s *Store) PendingActivityAwards(ctx context.Context, characterID string) ([]ActivityAward, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT a.receipt_json FROM activity_awards a WHERE a.character_id=? AND (?='' OR a.character_id IN (SELECT id FROM characters WHERE account_id=?)) AND EXISTS(SELECT 1 FROM activity_pending_rewards p WHERE p.instance_id=a.instance_id AND p.event_id=a.event_id AND p.character_id=a.character_id) ORDER BY a.instance_id,a.event_id`, characterID, s.accountID, s.accountID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var awards []ActivityAward
	for rows.Next() {
		var encoded string
		var award ActivityAward
		if err = rows.Scan(&encoded); err != nil {
			return nil, err
		}
		if err = json.Unmarshal([]byte(encoded), &award); err != nil {
			return nil, err
		}
		awards = append(awards, award)
	}
	return awards, rows.Err()
}

// DeliverActivityAward moves existing pending identities; it never grants or
// rerolls items or XP. Destination slots come from current stored references;
// DB collisions are checked here atomically.
func (s *Store) DeliverActivityAward(ctx context.Context, instanceID, eventID, characterID string, destinations []SelectedItemReferenceInput) (bool, error) {
	return retryValue(ctx, func(ctx context.Context) (bool, error) {
		return s.deliverActivityAwardAttempt(ctx, instanceID, eventID, characterID, destinations)
	})
}

func (s *Store) deliverActivityAwardAttempt(ctx context.Context, instanceID, eventID, characterID string, destinations []SelectedItemReferenceInput) (bool, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer tx.Rollback()
	var owner string
	if err = tx.QueryRowContext(ctx, `SELECT account_id FROM characters WHERE id=? AND (?='' OR account_id=?)`, characterID, s.accountID, s.accountID).Scan(&owner); err != nil {
		return false, err
	}
	// Serialize delivery with other character inventory mutations in accounts -> characters order.
	if _, err := lockQuestCharacterTx(ctx, tx, owner, characterID); err != nil {
		return false, err
	}
	var pending int
	if err = tx.QueryRowContext(ctx, `SELECT count(*) FROM activity_pending_rewards WHERE instance_id=? AND event_id=? AND character_id=?`, instanceID, eventID, characterID).Scan(&pending); err != nil {
		return false, err
	}
	if pending == 0 {
		return false, nil
	}
	var encoded string
	if err = tx.QueryRowContext(ctx, `SELECT receipt_json FROM activity_awards WHERE instance_id=? AND event_id=? AND character_id=?`, instanceID, eventID, characterID).Scan(&encoded); err != nil {
		return false, err
	}
	var award ActivityAward
	if err = json.Unmarshal([]byte(encoded), &award); err != nil {
		return false, err
	}
	if !award.DeferItemsUntilReturn || pending != len(award.Items) || pending != len(destinations) {
		return false, fmt.Errorf("incomplete pending activity award")
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	equippedAny := false
	for i, item := range award.Items {
		ref := destinations[i]
		if ref.CharacterID != characterID || ref.RuntimeKeyHex != item.RuntimeKeyHex || ref.RawBAPKind != item.RawBAPKind || ref.Slot < 0 || ref.Slot >= investment.StoredCharacterReferenceCapacity || ref.Slot == item.SelectedRef.Slot {
			return false, fmt.Errorf("invalid activity delivery destination")
		}
		var occupied int
		if err = tx.QueryRowContext(ctx, `SELECT count(*) FROM selected_item_references WHERE character_id=? AND slot=?`, characterID, ref.Slot).Scan(&occupied); err != nil {
			return false, err
		}
		if occupied != 0 {
			return false, fmt.Errorf("activity delivery slot occupied")
		}
		// Delete only inside this transaction to release the pending-item guard.
		res, e := tx.ExecContext(ctx, `DELETE FROM activity_pending_rewards WHERE runtime_key_hex=? AND instance_id=? AND event_id=? AND character_id=?`, item.RuntimeKeyHex, instanceID, eventID, characterID)
		if e != nil {
			return false, e
		}
		n, e := res.RowsAffected()
		if e != nil || n != 1 {
			return false, fmt.Errorf("pending activity item missing")
		}
		res, e = tx.ExecContext(ctx, `UPDATE items SET container='backpack',updated_at=? WHERE runtime_key_hex=? AND character_id=? AND owner_account_id=? AND container='inventory'`, now, item.RuntimeKeyHex, characterID, award.AccountID)
		if e != nil {
			return false, e
		}
		n, e = res.RowsAffected()
		if e != nil || n != 1 {
			return false, fmt.Errorf("pending activity item ownership changed")
		}
		if err = upsertSelectedItemReferenceTx(ctx, tx, ref, now); err != nil {
			return false, err
		}
		if award.EquipEmptyBucketsOnDelivery {
			var equipped int
			if err = tx.QueryRowContext(ctx, `SELECT count(*) FROM character_equipment WHERE character_id=? AND bucket=?`, characterID, item.Bucket).Scan(&equipped); err != nil {
				return false, err
			}
			if equipped == 0 {
				if _, err = tx.ExecContext(ctx, `UPDATE items SET container='equipped',updated_at=? WHERE runtime_key_hex=? AND character_id=?`, now, item.RuntimeKeyHex, characterID); err != nil {
					return false, err
				}
				if _, err = tx.ExecContext(ctx, `INSERT INTO character_equipment(character_id,bucket,item_id,created_at,updated_at) VALUES(?,?,(SELECT id FROM items WHERE runtime_key_hex=?),?,?)`, characterID, item.Bucket, item.RuntimeKeyHex, now, now); err != nil {
					return false, err
				}
				equippedAny = true
			}
		}
		if err = discoverOwnedInventoryItemTx(ctx, tx, award.AccountID, characterID, item.RuntimeKeyHex); err != nil {
			return false, err
		}
	}
	if equippedAny {
		if err = s.updateCharacterLightTx(ctx, tx, characterID, now); err != nil {
			return false, err
		}
	}
	if err = tx.Commit(); err != nil {
		return false, err
	}
	return true, nil
}
