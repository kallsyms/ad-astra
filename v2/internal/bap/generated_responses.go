package bap

import (
	"context"
	"time"

	"github.com/kallsyms/ad-astra/internal/bapwire"
)

// The bounded Unknown fields and scalar37 value2 agree across May–July
// hardware captures. Scalar37's individual meaning remains unresolved. Runtime
// unlock flags are derived from registered activity policy; character
// progression remains in its own investment resource.
func generatedSummaryState(now time.Time) bapwire.GeneratedSummaryState {
	return bapwire.GeneratedSummaryState{
		Unknown00:    0x7fffffffffffffff,
		ServerTime:   uint64(now.Unix()),
		UnlockFlags:  activityAvailabilityFlags(now),
		UnlockValues: []bapwire.RuntimeUnlockValue{{ID: 37, Value: 2}},
		Unknown2DC:   14,
	}
}

func (s *Session) generatedCompletionMessage(token uint16, responseContext uint32) (outboundMessage, error) {
	if token == GeneratedTokenCharacterRoster {
		return s.characterRosterMessage(context.Background(), responseContext)
	}
	var payload []byte
	var err error
	switch token {
	case GeneratedTokenSummary:
		payload, err = (bapwire.GeneratedSummaryResponse{
			Status: StatusOK, State: generatedSummaryState(time.Now()),
		}).Marshal()
	case GeneratedTokenProfileGate:
		account, _, accountErr := s.rosterDatabaseState(context.Background())
		if accountErr != nil {
			return outboundMessage{}, accountErr
		}
		key, keyErr := parseHexUint64(account.ParentKeyHex)
		if keyErr != nil {
			return outboundMessage{}, keyErr
		}
		payload, err = (bapwire.GeneratedProfileResponse{
			Status: StatusOK, Sequence: int32(s.nextGeneratedSequence() >> 4),
			AccountKey: key, Unknown10: 0x98895613, Unknown14: 0x9f5b1e4d,
			State: generatedSummaryState(time.Now()),
		}).Marshal()
	default:
		// 02be participation and 0068 Director preparation both return
		// 80801796, including after creation and on activity streams.
		// Their state-bearing side effects are separate resource messages.
		payload = NewGeneratedStatus(token, s.nextGeneratedSequence()).Marshal()
	}
	if err != nil {
		return outboundMessage{}, err
	}
	return outboundEncryptedMessage(MsgGeneratedResponse, responseContext, payload), nil
}
