package bap

import (
	"context"
	"strings"
)

// ownerIdentity splits the activity owner, stored as "account/character".
func (a *activityInstance) ownerIdentity() (account, character string, ok bool) {
	parts := strings.SplitN(a.owner, "/", 2)
	if len(parts) != 2 {
		return "", "", false
	}
	return parts[0], parts[1], true
}

// ownerCharacterKey resolves the owning character's runtime key. It returns
// zero without error when the owner is unparsable, the session has no store,
// or the stored character belongs to a different account.
func (a *activityInstance) ownerCharacterKey(ctx context.Context, s *Session) (uint64, error) {
	account, characterID, ok := a.ownerIdentity()
	if !ok || s.server == nil || s.server.Store == nil {
		return 0, nil
	}
	character, err := s.server.Store.Character(ctx, characterID)
	if err != nil {
		return 0, err
	}
	if character.AccountID != account {
		return 0, nil
	}
	key, err := parseHexUint64(character.RuntimeKeyHex)
	if err != nil {
		return 0, nil
	}
	return key, nil
}
