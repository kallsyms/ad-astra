package bapwire

import (
	"fmt"
	"math"

	"github.com/kallsyms/ad-astra/internal/bitstream"
	"github.com/kallsyms/ad-astra/internal/worldwire"
)

// AccountCharacterLinks is shared by world 80801921 and compact 808018b7.
// Clan strings are fixed UTF-16 arrays (including the terminating zero),
// transported as biased 16-bit scalars at native +0x10 and +0x46.
type AccountCharacterLinks struct {
	AccountKey        *uint64
	SelectedCharacter *uint64
	ClanName          *[27]uint16
	ClanTag           *[5]uint16
}

func (s AccountCharacterLinks) Marshal() []byte {
	var w bitstream.SchemaBitWriter
	optionalResourceScalar(&w, s.AccountKey, 64, 0)
	optionalResourceScalar(&w, s.SelectedCharacter, 64, 0)
	w.WriteBit(s.ClanName != nil)
	if s.ClanName != nil {
		for _, v := range s.ClanName {
			w.WriteUint(uint64(uint16(v)^0x8000), 16)
		}
	}
	w.WriteBit(s.ClanTag != nil)
	if s.ClanTag != nil {
		for _, v := range s.ClanTag {
			w.WriteUint(uint64(uint16(v)^0x8000), 16)
		}
	}
	return w.Bytes()
}

// JoinPolicy is 808018e5. Native 0074bc84 compares incoming party size with
// PublicSlots, or SessionMemberSlots when the target identity matches a player in
// the current session. This selection is separate from friendship.
// Privacy and BlockingFlags add separate denial reasons. A negative selected
// capacity makes admission unavailable.
type JoinPolicy struct {
	PublicSlots        int8
	SessionMemberSlots int8 `json:"FriendSlots"`
	Privacy            int8
	BlockingFlags      uint8
}

// JoinBlockedMatchmaking selects the client's matchmaking join-denial message;
// it does not assert that the server is actually matchmaking.
const JoinBlockedMatchmaking uint8 = 1

func (p JoinPolicy) writeTo(w *bitstream.SchemaBitWriter) error {
	if p.Privacy < -1 || p.Privacy > 6 || p.BlockingFlags > 31 {
		return fmt.Errorf("join policy exceeds native field range")
	}
	w.WriteUint(uint64(uint8(p.PublicSlots)^0x80), 8)
	w.WriteUint(uint64(uint8(p.SessionMemberSlots)^0x80), 8)
	w.WriteUint(uint64(p.Privacy+1), 3)
	w.WriteUint(uint64(p.BlockingFlags), 5)
	return nil
}

// PublicJoinState is the same 808018db value in compact field 4 and broad
// participation.network.field 0. Unknown04 changes alongside the client join
// descriptor. A conditional 0074bc84 branch compares signed Unknown08 with
// 00c36754's return; its semantic domain remains unresolved.
type PublicJoinState struct {
	Policy    *JoinPolicy
	Unknown04 *int32
	Unknown08 *int8
}

func (s PublicJoinState) WriteTo(w *bitstream.SchemaBitWriter) error {
	w.WriteBit(s.Policy != nil)
	if s.Policy != nil {
		if err := s.Policy.writeTo(w); err != nil {
			return err
		}
	}
	optionalResourceScalar(w, s.Unknown04, 32, 0x80000000)
	optionalResourceScalar(w, s.Unknown08, 8, 0x80)
	return nil
}

// CharacterDisplay is 80801923, shared by compact, broad and world characters.
type CharacterDisplay struct {
	LevelFraction *float32
	GrimoireScore *int32
	Emblem        *int16
}

func (s CharacterDisplay) WriteTo(w *bitstream.SchemaBitWriter) {
	w.WriteBit(s.LevelFraction != nil)
	if s.LevelFraction != nil {
		w.WriteUint(uint64(math.Float32bits(*s.LevelFraction)), 32)
	}
	optionalResourceScalar(w, s.GrimoireScore, 32, 0x80000000)
	optionalResourceScalar(w, s.Emblem, 16, 0x8000)
}

type CharacterLevelDisplay struct {
	Level   *int32
	Light   *int32
	Display *CharacterDisplay
}

func (s CharacterLevelDisplay) WriteTo(w *bitstream.SchemaBitWriter) {
	optionalResourceScalar(w, s.Level, 32, 0x80000000)
	optionalResourceScalar(w, s.Light, 32, 0x80000000)
	w.WriteBit(s.Display != nil)
	if s.Display != nil {
		s.Display.WriteTo(w)
	}
}

// CompactCharacterActivity is the complete 80801810 schema. ActivityIndex is
// a content Activity short ID, not a request ordinal. Nil fields are deltas.
type CompactCharacterActivity struct {
	CharacterKey  *uint64
	ActivityIndex *int16
	Class         *int8
	Display       *CharacterLevelDisplay
	Join          *PublicJoinState
}

func (s CompactCharacterActivity) Marshal() ([]byte, error) { return s.MarshalForBuild(ClientBuildPS3) }

func (s CompactCharacterActivity) MarshalForBuild(build ClientBuild) ([]byte, error) {
	var w bitstream.SchemaBitWriter
	optionalResourceScalar(&w, s.CharacterKey, 64, 0)
	optionalResourceScalar(&w, s.ActivityIndex, 16, 0x8000)
	if build == ClientBuildOrbis56578 {
		w.WriteBit(false)
	} // 80801810 +0x0a: additional content index.
	optionalResourceScalar(&w, s.Class, 8, 0x80)
	w.WriteBit(s.Display != nil)
	if s.Display != nil {
		s.Display.WriteTo(&w)
	}
	w.WriteBit(s.Join != nil)
	if s.Join != nil {
		if err := s.Join.WriteTo(&w); err != nil {
			return nil, err
		}
	}
	return w.Bytes(), nil
}

// ActivitySelection is selected field 6 (808017b9). MissionLevel is authored
// content difficulty, not a completion state or a package root ordinal.
type ActivitySelection struct {
	ActivityIndex int16
	Unknown02     int16
	Unknown04     int32
	MissionLevel  int32
	ServiceToken  uint64
	// Native +0x18 false-to-true edge resolves an authored successor. The
	// observed mission lifecycle sets it on completion, independently of the
	// participation final byte.
	Activated bool
}

// SelectedActivityDelta owns the session fields of selected 80801714. Public
// joinability is written through exactly the same model as the compact page.
// Inventory, history and mission progression are deliberately separate owners.
type SelectedActivityDelta struct {
	Activity *ActivitySelection
	Join     *PublicJoinState
	Roster   *ParticipationRoster
	Target   *ParticipationTarget
	Times    *ActivityTimes
	WallTime *uint64
}

func (s SelectedActivityDelta) Marshal() ([]byte, error) {
	var w bitstream.SchemaBitWriter
	for field := range 18 {
		switch field {
		case 6:
			w.WriteBit(s.Activity != nil)
			if s.Activity != nil {
				s.Activity.WriteTo(&w)
			}
		case 7:
			present := s.Join != nil || s.Roster != nil || s.Target != nil
			w.WriteBit(present)
			if present {
				w.WriteBit(false) // transform is independent of admission
				w.WriteBit(true)  // network
				w.WriteBit(s.Join != nil)
				if s.Join != nil {
					if err := s.Join.WriteTo(&w); err != nil {
						return nil, err
					}
				}
				w.WriteBit(s.Roster != nil)
				if s.Roster != nil {
					if err := s.Roster.WriteTo(&w); err != nil {
						return nil, err
					}
				}
				w.WriteBit(s.Target != nil)
				if s.Target != nil {
					s.Target.WriteTo(&w)
				}
				w.WriteUint(0, 2) // ancillary native network fields absent
			}
		case 9:
			w.WriteBit(s.Times != nil)
			if s.Times != nil {
				s.Times.WriteTo(&w)
			}
		case 14:
			w.WriteBit(s.WallTime != nil)
			if s.WallTime != nil {
				optionalResourceScalar(&w, s.WallTime, 64, 0)
				w.WriteBit(false) // ancillary timestamp metadata absent
			}
		default:
			w.WriteBit(false)
		}
	}
	return w.Bytes(), nil
}

// ParticipationMember is 808016d7 (native stride 0x30). Member names use 17
// UTF-16 units, copied by native 007a6644 into the fireteam menu. Unknown2C is
// a four-bit member property whose flags have not yet been named.
type ParticipationMember struct {
	AccountKey  *uint64
	Emblem      *int16
	DisplayName *[17]uint16
	Unknown2C   *uint8
}

// ParticipationRoster is 80801927, shared by C02be and selected field 7.
// The scalars after the fixed 20-member array are independent sparse fields.
type ParticipationRoster struct {
	Members                *[20]ParticipationMember
	Unknown3C0, Unknown3C8 *uint64
	Unknown3D0, Unknown3D4 *int32
	Unknown3D8             *int8
	// In player details, 007a6918 uses this byte as a lower bound on the
	// displayed player count. Preserve the historical JSON fixture name.
	Unknown3D9 *int8 `json:"Ready"`
}

func (s ParticipationRoster) WriteTo(w *bitstream.SchemaBitWriter) error {
	w.WriteBit(s.Members != nil)
	if s.Members != nil {
		for _, m := range s.Members {
			optionalResourceScalar(w, m.AccountKey, 64, 0)
			optionalResourceScalar(w, m.Emblem, 16, 0x8000)
			w.WriteBit(m.DisplayName != nil)
			if m.DisplayName != nil {
				for _, c := range m.DisplayName {
					w.WriteUint(uint64(c^0x8000), 16)
				}
			}
			if m.Unknown2C != nil && *m.Unknown2C > 15 {
				return fmt.Errorf("participation member flags exceed native range")
			}
			optionalResourceScalar(w, m.Unknown2C, 4, 0)
		}
	}
	optionalResourceScalar(w, s.Unknown3C0, 64, 0)
	optionalResourceScalar(w, s.Unknown3C8, 64, 0)
	optionalResourceScalar(w, s.Unknown3D0, 32, 0x80000000)
	optionalResourceScalar(w, s.Unknown3D4, 32, 0x80000000)
	optionalResourceScalar(w, s.Unknown3D8, 8, 0x80)
	optionalResourceScalar(w, s.Unknown3D9, 8, 0x80)
	return nil
}

type ParticipationTarget struct {
	// Clear explicitly revokes an old target. Otherwise nil means no update.
	Clear      bool
	Descriptor *worldwire.JoinDescriptor
	Stamp      *uint64
}

func (s ParticipationTarget) WriteTo(w *bitstream.SchemaBitWriter) {
	w.WriteBit(s.Clear || s.Descriptor != nil)
	if s.Clear {
		w.WriteUint(0, 8)
	} else if s.Descriptor != nil {
		body := s.Descriptor.Marshal()
		w.WriteUint(uint64(len(body)), 8)
		for _, b := range body {
			w.WriteUint(uint64(b), 8)
		}
	}
	optionalResourceScalar(w, s.Stamp, 64, 0)
}

func ParsePublicJoinState(body []byte) (PublicJoinState, error) {
	r := bitstream.NewSchemaBitReader(body)
	var state PublicJoinState
	present, err := r.ReadBit()
	if err != nil {
		return state, err
	}
	if present {
		v, err := r.ReadUint(24)
		if err != nil {
			return state, err
		}
		state.Policy = &JoinPolicy{
			PublicSlots:        int8(uint8(v>>16) ^ 0x80),
			SessionMemberSlots: int8(uint8(v>>8) ^ 0x80),
			Privacy:            int8((v>>5)&7) - 1,
			BlockingFlags:      uint8(v & 31),
		}
	}
	present, err = r.ReadBit()
	if err != nil {
		return state, err
	}
	if present {
		v, err := r.ReadUint(32)
		if err != nil {
			return state, err
		}
		n := int32(uint32(v) ^ 0x80000000)
		state.Unknown04 = &n
	}
	present, err = r.ReadBit()
	if err != nil {
		return state, err
	}
	if present {
		v, err := r.ReadUint(8)
		if err != nil {
			return state, err
		}
		n := int8(uint8(v) ^ 0x80)
		state.Unknown08 = &n
	}
	return state, nil
}

func (s ActivitySelection) WriteTo(w *bitstream.SchemaBitWriter) {
	w.WriteUint(uint64(uint16(s.ActivityIndex)^0x8000), 16)
	w.WriteUint(uint64(uint16(s.Unknown02)^0x8000), 16)
	w.WriteUint(uint64(uint32(s.Unknown04)^0x80000000), 32)
	w.WriteUint(uint64(uint32(s.MissionLevel)^0x80000000), 32)
	w.WriteUint(s.ServiceToken, 64)
	w.WriteBit(s.Activated)
}

// ActivityTimes is 80801755 under selected resource field9. The current server
// supplies elapsed counters and Unix seconds; native meanings and units remain
// unqualified. These are separate from S02/S04 and scoreboard clocks. Remaining
// fields are independently optional native scalars.
type ActivityTimes struct {
	Unknown00, Unknown04 *int32
	// Legacy JSON names describe server producer policy, not native units.
	Unknown08            *int32  `json:"GlobalTicks"`
	Unknown0C            *int32  `json:"SelectedTicks"`
	Unknown10            *uint64 `json:"UnixTime"`
	Unknown18, Unknown20 *uint64
	Unknown28            *ActivityTimeFlag
}

type ActivityTimeFlag struct {
	Unknown00 *bool
	Unknown08 *uint64
}

func (s ActivityTimes) WriteTo(w *bitstream.SchemaBitWriter) {
	for _, p := range []*int32{s.Unknown00, s.Unknown04, s.Unknown08, s.Unknown0C} {
		optionalResourceScalar(w, p, 32, 0x80000000)
	}
	for _, p := range []*uint64{s.Unknown10, s.Unknown18, s.Unknown20} {
		optionalResourceScalar(w, p, 64, 0)
	}
	w.WriteBit(s.Unknown28 != nil)
	if s.Unknown28 != nil {
		w.WriteBit(s.Unknown28.Unknown00 != nil)
		if s.Unknown28.Unknown00 != nil {
			w.WriteBit(*s.Unknown28.Unknown00)
		}
		optionalResourceScalar(w, s.Unknown28.Unknown08, 64, 0)
	}
}

type AccountServiceBinding struct {
	Service *int8
	Token   *uint64
}

const (
	ServiceConnection int8 = 0
	ServiceActivity   int8 = 1
)

// AccountServices is a sparse account 808018c7 delta. A present binding array
// always has 32 native slots; empty slots preserve their independent presence.
type AccountServices struct {
	Bindings    *[32]AccountServiceBinding
	Unknown6F48 *[32]uint64
	Unknown7048 *uint32
}

func (s AccountServices) Marshal() []byte { return s.MarshalForBuild(ClientBuildPS3) }

func (s AccountServices) MarshalForBuild(build ClientBuild) []byte {
	var w bitstream.SchemaBitWriter
	bindingField := 23
	if build == ClientBuildOrbis56578 {
		bindingField = 21
	}
	w.WriteUint(0, bindingField)
	w.WriteBit(s.Bindings != nil)
	if s.Bindings != nil {
		for _, b := range s.Bindings {
			optionalResourceScalar(&w, b.Service, 8, 0x80)
			optionalResourceScalar(&w, b.Token, 64, 0)
		}
	}
	w.WriteBit(s.Unknown6F48 != nil)
	if s.Unknown6F48 != nil {
		for _, v := range s.Unknown6F48 {
			w.WriteUint(v, 64)
		}
	}
	optionalResourceScalar(&w, s.Unknown7048, 32, 0)
	if build == ClientBuildOrbis56578 {
		w.WriteBit(false)
	} // Native field 24 is an independent 64-bit scalar.
	return w.Bytes()
}

func optionalResourceScalar[T ~int8 | ~int16 | ~int32 | ~uint8 | ~uint32 | ~uint64](w *bitstream.SchemaBitWriter, p *T, width int, bias uint64) {
	w.WriteBit(p != nil)
	if p != nil {
		w.WriteUint(uint64(*p)^bias, width)
	}
}
