package bap

import (
	"context"
	"fmt"
	"unicode/utf16"

	"github.com/kallsyms/ad-astra/internal/bapwire"
)

// participationNestedReader locates a present native subobject without searching
// its encoded contents. Omitted subobjects preserve the previous live state.
func participationNestedReader(body []byte, path ...int) (*bubbleReader, bool, error) {
	r := newBubbleReader(body)
	handle := SchemaActivityParticipation
	for _, index := range path {
		spans, err := scanSelectedSchema(r, handle, -1, 0)
		if err != nil {
			return nil, false, err
		}
		if index >= len(spans) {
			return nil, false, fmt.Errorf("invalid participation field %d", index)
		}
		if !spans[index].Present {
			return nil, false, nil
		}
		r.Position = spans[index].Start + 1
		handle = selectedSchemas[handle].Fields[index].Nested
	}
	return r, true, nil
}

func readParticipationScalar[T ~uint64 | ~int32 | ~int16 | ~int8 | ~uint8](r *bubbleReader, previous *T, width int, bias uint64) *T {
	if !r.bit() {
		return previous
	}
	v := T(r.u(width) ^ bias)
	return &v
}

func decodeParticipationRoster(body []byte, previous bapwire.ParticipationRoster) (bapwire.ParticipationRoster, error) {
	r, present, err := participationNestedReader(body, 1, 1)
	if err != nil || !present {
		return previous, err
	}
	out := previous
	if r.bit() {
		members := new([20]bapwire.ParticipationMember)
		if previous.Members != nil {
			*members = *previous.Members
		}
		for i := range members {
			m := &members[i]
			m.AccountKey = readParticipationScalar(r, m.AccountKey, 64, 0)
			m.Emblem = readParticipationScalar(r, m.Emblem, 16, 0x8000)
			if r.bit() {
				name := new([17]uint16)
				for j := range name {
					name[j] = uint16(r.u(16)) ^ 0x8000
				}
				m.DisplayName = name
			}
			m.Unknown2C = readParticipationScalar(r, m.Unknown2C, 4, 0)
		}
		out.Members = members
	}
	out.Unknown3C0 = readParticipationScalar(r, out.Unknown3C0, 64, 0)
	out.Unknown3C8 = readParticipationScalar(r, out.Unknown3C8, 64, 0)
	out.Unknown3D0 = readParticipationScalar(r, out.Unknown3D0, 32, 0x80000000)
	out.Unknown3D4 = readParticipationScalar(r, out.Unknown3D4, 32, 0x80000000)
	out.Unknown3D8 = readParticipationScalar(r, out.Unknown3D8, 8, 0x80)
	out.Unknown3D9 = readParticipationScalar(r, out.Unknown3D9, 8, 0x80)
	if r.err != nil {
		return previous, r.err
	}
	return out, nil
}

// A native member name has 16 usable UTF-16 units and a trailing NUL. Truncate
// by rune so a non-BMP character can never leave an unmatched high surrogate.
func participationDisplayName(name string) [17]uint16 {
	var out [17]uint16
	i := 0
	for _, ch := range name {
		if ch == 0 {
			break
		}
		units := utf16.Encode([]rune{ch})
		if i+len(units) > len(out)-1 {
			break
		}
		copy(out[i:], units)
		i += len(units)
	}
	return out
}

func (s *Session) ownedParticipationRoster(ctx context.Context) (bapwire.ParticipationRoster, error) {
	account, character, err := s.server.selectedAccount(ctx)
	if err != nil {
		return bapwire.ParticipationRoster{}, err
	}
	key, err := parseHexUint64(account.ParentKeyHex)
	if err != nil {
		return bapwire.ParticipationRoster{}, err
	}
	items, err := s.server.Store.ItemsForCharacter(ctx, character.ID)
	if err != nil {
		return bapwire.ParticipationRoster{}, err
	}
	display := storedCharacterDisplay(character, nil, items)
	s.mu.Lock()
	roster := s.participationRoster
	name := s.localOnlineName
	s.mu.Unlock()
	if name == "" {
		name = account.DisplayName
	}
	// Membership admission is owned by the server. Until a peer is admitted,
	// untrusted client roster keys cannot install other accounts' member rows.
	members := new([20]bapwire.ParticipationMember)
	self := bapwire.ParticipationMember{AccountKey: &key, Emblem: display.Emblem, DisplayName: resourcePointer(participationDisplayName(name))}
	if roster.Members != nil {
		for _, m := range roster.Members {
			if m.AccountKey != nil && *m.AccountKey == key {
				self.Unknown2C = m.Unknown2C
				break
			}
		}
	}
	members[0] = self
	roster.Members = members
	return roster, nil
}
