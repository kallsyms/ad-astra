package bap

import (
	"context"
	"unicode/utf16"

	"github.com/kallsyms/ad-astra/internal/bapwire"
)

type participationReport struct {
	body    []byte
	network []selectedFieldSpan
}

func parseParticipationReport(body []byte, build bapwire.ClientBuild) (participationReport, error) {
	r := newBubbleReader(body)
	r.build = build
	root, err := scanSelectedSchema(r, SchemaActivityParticipation, -1, 0)
	if err != nil {
		return participationReport{}, err
	}
	if err := storyPadding(r, len(body)); err != nil {
		return participationReport{}, err
	}
	report := participationReport{body: body}
	if root[1].Present {
		r.Position = root[1].Start + 1
		report.network, err = scanSelectedSchema(r, selectedSchemas[SchemaActivityParticipation].Fields[1].Nested, -1, 0)
	}
	return report, err
}

func (report participationReport) field(index int) (*bubbleReader, bool) {
	if len(report.network) == 0 || !report.network[index].Present {
		return nil, false
	}
	r := newBubbleReader(report.body)
	r.Position = report.network[index].Start + 1
	return r, true
}

func readParticipationScalar[T ~uint64 | ~int32 | ~int16 | ~int8 | ~uint8](r *bubbleReader, previous *T, width int, bias uint64) *T {
	if !r.bit() {
		return previous
	}
	v := T(r.u(width) ^ bias)
	return &v
}

func (report participationReport) roster(previous bapwire.ParticipationRoster) (bapwire.ParticipationRoster, error) {
	r, present := report.field(1)
	if !present {
		return previous, nil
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
