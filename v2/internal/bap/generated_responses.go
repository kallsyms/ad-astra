package bap

import (
	"context"
	"time"

	"github.com/kallsyms/ad-astra/internal/bapwire"
)

// These bounded protocol parameters are identical across May–July hardware
// captures, including two different account keys. They are not character
// progression. Their application meanings remain unresolved after descriptor,
// caller and native-offset searches; see the shared wire-layout ledger.
func generatedSummaryState(now time.Time) bapwire.GeneratedSummaryState {
	return bapwire.GeneratedSummaryState{
		Unknown00:  0x7fffffffffffffff,
		ServerTime: uint64(now.Unix()),
		Unknown108: []bapwire.SummaryUnknown108Entry{{Unknown00: 37, Unknown04: 2}},
		Unknown2DC: 14,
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
