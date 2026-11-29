package db

import (
	"context"
	"database/sql"
	"fmt"
	"sort"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

// QuestParentConflict preserves the identities needed for an explicit legacy
// migration. Neither item order nor a possibly stale scalar selects a winner.
type QuestParentConflict struct {
	ParentHash uint32                    `json:"parent_hash"`
	Items      []QuestParentConflictItem `json:"items"`
}

type QuestParentConflictItem struct {
	RuntimeKey string `json:"runtime_key"`
	RawKind    uint16 `json:"raw_kind"`
}

type questParentConflictError struct{ parent uint32 }

func (err *questParentConflictError) Error() string {
	return fmt.Sprintf("quest parent %d has multiple active steps; explicit migration required", err.parent)
}

func questParentConflicts(items []questActiveItem) []QuestParentConflict {
	parents := make(map[uint32][]QuestParentConflictItem)
	for _, item := range items {
		definition, known := investment.APIItemByRawKind(item.kind)
		if known && definition.QuestlineHash != 0 {
			parents[definition.QuestlineHash] = append(parents[definition.QuestlineHash], QuestParentConflictItem{
				RuntimeKey: item.key, RawKind: item.kind,
			})
		}
	}
	var conflicts []QuestParentConflict
	for parent, children := range parents {
		if len(children) > 1 {
			conflicts = append(conflicts, QuestParentConflict{ParentHash: parent, Items: children})
		}
	}
	sort.Slice(conflicts, func(i, j int) bool { return conflicts[i].ParentHash < conflicts[j].ParentHash })
	return conflicts
}

func conflictedQuestParents(items []questActiveItem) map[uint32]bool {
	parents := make(map[uint32]bool)
	for _, conflict := range questParentConflicts(items) {
		parents[conflict.ParentHash] = true
	}
	return parents
}

// Automatic source decisions omit the whole ambiguous parent. They retain its
// items, objectives, scalar and receipts, while unrelated parents can progress.
func unambiguousQuestItems(items []questActiveItem) []questActiveItem {
	conflicts := conflictedQuestParents(items)
	var eligible []questActiveItem
	for _, item := range items {
		definition, known := investment.APIItemByRawKind(item.kind)
		if !known || !conflicts[definition.QuestlineHash] {
			eligible = append(eligible, item)
		}
	}
	return eligible
}

func requireUnambiguousQuestParentTx(ctx context.Context, tx *transaction, account, cid string, parent uint32) error {
	if parent == 0 {
		return nil
	}
	items, err := allActiveQuestItemsTx(ctx, tx, account, cid)
	if err != nil {
		return err
	}
	if conflictedQuestParents(items)[parent] {
		return &questParentConflictError{parent: parent}
	}
	return nil
}

// ListQuestParentConflicts is diagnostic only. It never retires an earned item
// or changes the trusted native vector to make legacy state appear coherent.
func (s *Store) ListQuestParentConflicts(ctx context.Context, account, cid string) ([]QuestParentConflict, error) {
	if s.accountID != "" && s.accountID != account {
		return nil, fmt.Errorf("quest account ownership mismatch")
	}
	return retryValue(ctx, func(ctx context.Context) ([]QuestParentConflict, error) {
		tx, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
		if err != nil {
			return nil, err
		}
		defer tx.Rollback()
		if _, err := questCharacterTx(ctx, tx, account, cid, false); err != nil {
			return nil, err
		}
		items, err := allActiveQuestItemsTx(ctx, tx, account, cid)
		if err != nil {
			return nil, err
		}
		return questParentConflicts(items), nil
	})
}
