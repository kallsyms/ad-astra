package bap

import (
	"context"
)

func (s *Session) guardianCharacterKey(ctx context.Context) (uint64, error) {
	_, c, err := s.accountProjectionState(ctx)
	if err != nil {
		return 0, err
	}
	return parseHexUint64(c.RuntimeKeyHex)
}
