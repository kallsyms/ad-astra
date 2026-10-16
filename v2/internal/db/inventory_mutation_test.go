package db

import "testing"

// Fixtures use the same account-scoped mutations as native and public API
// callers. Preserve an explicitly scoped store for ownership rejection tests.
func testInventoryMutation(t *testing.T, store *Store, mutation APIMutation) error {
	t.Helper()
	if store.accountID == "" {
		character, err := store.Character(t.Context(), mutation.CharacterID)
		if err != nil {
			return err
		}
		store, err = store.WithAccount(t.Context(), character.AccountID)
		if err != nil {
			return err
		}
	}
	return store.APIMutate(t.Context(), mutation)
}
