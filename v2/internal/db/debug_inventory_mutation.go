package db

import (
	"context"
	"fmt"
	"strconv"
	"time"
)

// ReplaceDebugItem commits a diagnostic grant/replacement/deletion atomically.
// Explicit ownership and fresh-key checks prevent a failed grant from consuming
// the old item or adopting an unrelated item. Ordinary grant semantics remain
// separate from this destructive replacement operation.
func (s *Store) ReplaceDebugItem(ctx context.Context, cid, oldKey string, next *GrantItemInput) (Item, error) {
	return retryValue(ctx, func(ctx context.Context) (Item, error) {
		return s.replaceDebugItemAttempt(ctx, cid, oldKey, next)
	})
}

func (s *Store) replaceDebugItemAttempt(ctx context.Context, cid, oldKey string, next *GrantItemInput) (Item, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Item{}, err
	}
	defer tx.Rollback()
	var owner string
	if err = tx.QueryRowContext(ctx, "SELECT account_id FROM characters WHERE id=?", cid).Scan(&owner); err != nil {
		return Item{}, err
	}
	if s.accountID != "" && owner != s.accountID {
		return Item{}, fmt.Errorf("character is not owned")
	}
	if _, err = lockQuestCharacterTx(ctx, tx, owner, cid); err != nil {
		return Item{}, err
	}
	if oldKey != "" {
		var itemOwner, itemCharacter string
		if err = tx.QueryRowContext(ctx, "SELECT owner_account_id,coalesce(character_id,'') FROM items WHERE runtime_key_hex=?", oldKey).Scan(&itemOwner, &itemCharacter); err != nil {
			return Item{}, err
		}
		if itemOwner != owner || itemCharacter != cid {
			return Item{}, fmt.Errorf("old item is not owned by character")
		}
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	if next != nil {
		key, keyErr := strconv.ParseUint(next.RuntimeKeyHex, 16, 64)
		if keyErr != nil || key>>60 != 6 || fmt.Sprintf("%016x", key) != next.RuntimeKeyHex {
			return Item{}, fmt.Errorf("replacement key must be a canonical item resource ID")
		}
		if s.accountID != "" && !next.RuntimeKeyIsPreview {
			if err := checkScopedExplicitItemRuntimeKeyTx(ctx, tx, key); err != nil {
				return Item{}, err
			}
		}
		if next.OwnerAccountID != owner || next.CharacterID != cid || next.RuntimeKeyHex == "" || next.RuntimeKeyHex == oldKey {
			return Item{}, fmt.Errorf("replacement must have a fresh key and matching owner")
		}
	}
	if oldKey != "" {
		if _, err = tx.ExecContext(ctx, "DELETE FROM items WHERE runtime_key_hex=?", oldKey); err != nil {
			return Item{}, err
		}
	}
	// Remove the predecessor before rebuilding membership for its successor.
	// Otherwise its displaced reference looks like a fresh acquisition and
	// consumes a second order while temporarily competing for the same slot.
	if next != nil {
		if err = insertItemTx(ctx, tx, *next, now); err != nil {
			return Item{}, err
		}
	} else if err = rebuildCharacterReferencesTx(ctx, tx, cid, now); err != nil {
		return Item{}, err
	}
	if err = tx.Commit(); err != nil {
		return Item{}, err
	}
	if next == nil {
		return Item{}, nil
	}
	return s.ItemByRuntimeKey(ctx, next.RuntimeKeyHex)
}
