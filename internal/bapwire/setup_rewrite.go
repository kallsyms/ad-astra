package bapwire

import "github.com/kallsyms/ad-astra/internal/bitstream"

// SetupDerivedFields are known source spans; offsets name fields whose native
// meanings remain unknown. Callers validate the request schema first.
type SetupDerivedFields struct {
	TokenSuffix, Unknown18, Unknown30, UnknownD1 []byte
}

type SetupRewritePair struct{ Captured, Live []byte }

// SetupDerivedRewritePairs retains the diagnostic bit-pattern interpretations
// shared by legacy replay and v2. These are not structural destination locations.
func SetupDerivedRewritePairs(kind uint32, captured, live SetupDerivedFields) []SetupRewritePair {
	switch kind {
	case 0x05:
		return []SetupRewritePair{{bitstream.ShiftLeftBE(captured.TokenSuffix, 2, 7, 0), bitstream.ShiftLeftBE(live.TokenSuffix, 2, 7, 0)}}
	case 0x0b:
		return []SetupRewritePair{
			{bitstream.ShiftLeftBE(captured.Unknown18, 6, 9, 0x10), bitstream.ShiftLeftBE(live.Unknown18, 6, 9, 0x10)},
			{bitstream.ShiftLeftBE(captured.Unknown30, 6, 9, 0x39), bitstream.ShiftLeftBE(live.Unknown30, 6, 9, 0x39)},
			{bitstream.ShiftRightBE(captured.UnknownD1, 4, 9), bitstream.ShiftRightBE(live.UnknownD1, 4, 9)},
		}
	default:
		return nil
	}
}
