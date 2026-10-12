package bap

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func (a *activityInstance) creditStrikeQuest(ctx context.Context, command game.Command) error {
	owner := strings.SplitN(a.owner, "/", 2)
	session := a.sockets[0]
	if len(owner) != 2 || session == nil || session.server == nil || session.server.Store == nil || session.server.Registry == nil {
		return errStoryStreamPending
	}
	receipt, _, err := session.server.Store.ApplyStrikeQuestCredit(ctx, owner[0], owner[1], a.id, command)
	if err != nil {
		return fmt.Errorf("strike quest credit: %w", err)
	}
	if len(receipt.RuntimeKeys) == 0 {
		return nil
	}
	payload, err := json.Marshal(map[string]string{"character_id": owner[1]})
	if err != nil {
		return err
	}
	for _, main := range session.server.Registry.sessionsForRole("main") {
		if main.registryAccountID() == owner[0] {
			if err := main.pushPersistedQuestProgress(ctx, payload); err != nil {
				return err
			}
		}
	}
	return nil
}
