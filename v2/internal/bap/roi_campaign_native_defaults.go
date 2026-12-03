package bap

import (
	"context"
	"time"

	"github.com/kallsyms/ad-astra/internal/bapwire"
)

func (s *Session) projectCreatedCharacterResources(ctx context.Context, characterID string, sequence uint32) ([]byte, error) {
	if s.activityBuild() == bapwire.ClientBuildOrbis56578 {
		return orbisSelectedInvestment(ctx, s.server.Store, characterID, sequence, s.privateMultiplayerValue(time.Now()))
	}
	return ProjectCreatedCharacterInitialResources(ctx, s.server.Store, characterID, sequence)
}
