package bap

import (
	"context"
	"encoding/binary"
)

func (s *Session) guardianCharacterKey(ctx context.Context) (uint64, error) {
	_, c, err := s.accountProjectionState(ctx)
	if err != nil {
		return 0, err
	}
	return parseHexUint64(c.RuntimeKeyHex)
}

// Guardian fixtures describe a solo player. Their sensor state and admission
// response repeat the character key separately from the full setup identity,
// often at unaligned bit offsets. Rewriting only the setup left the new player
// waiting forever for admission addressed to the capture's original Titan.
func (s *Session) rewriteGuardianCharacter(ctx context.Context, responses []SelectedAccountResponse) ([]SelectedAccountResponse, error) {
	if s.server == nil || s.server.Store == nil {
		return responses, nil
	}
	key, err := s.guardianCharacterKey(ctx)
	if err != nil {
		return nil, err
	}
	var captured, live [8]byte
	binary.BigEndian.PutUint64(captured[:], selectedCharacterResourceKey)
	binary.BigEndian.PutUint64(live[:], key)
	out := append([]SelectedAccountResponse(nil), responses...)
	for i := range out {
		out[i].Body = append([]byte(nil), out[i].Body...)
		replaceAllEqualLengthBits(out[i].Body, captured[:], live[:])
	}
	return out, nil
}
