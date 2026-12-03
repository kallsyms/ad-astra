package bap

import (
	"fmt"
	"math"
)

// CombatIncidentContext is80803024, including its808009c2 base. Offsets name
// native fields, not wire positions. AppliedHitTags at+4b is the compact attack
// classification published from native applied-hit context+2e4; see mission_shotgun.go.
type CombatIncidentContext struct {
	Header               SensorIncidentHeader
	Unknown18, Unknown19 *int8
	Unknown20            [3]float32
	Unknown30            *int16
	Unknown34            *float32
	Unknown38            uint32
	Unknown3C            int32
	Unknown40            int8 // Orbis 56578 applied damage type from native applied hit +0x26.
	Unknown41            *CombatIncidentPair
	Unknown43            bool
	Unknown44            [7]byte
	AppliedHitTags       [7]byte
	Unknown52            [7]byte
}

type CombatIncidentPair struct {
	Unknown00 uint8
	Unknown01 uint8
}

// CombatActorIdentity is80800986, shared by both candidate actor schemas.
// CombatantNameHash is the authored combatant identity, which can override
// the base AI name (Ir Yut uses r1_s2_raid_moon0_major0, not major_wizard_a).
type CombatActorIdentity struct {
	Unknown00, Unknown01, Unknown02 bool
	CombatantNameHash               *uint32
	Unknown08, Unknown09, Unknown0A int8
}

// CombatActor is the identical wire layout of80803020/8080301e. CharacterKey
// is native+14's context-dependent type35. This incident context uses the same
// u64 player identity as80800d28; it is not a universal type35 decoder.
type CombatActor struct {
	Identity             CombatActorIdentity
	Unknown0B            int8
	Unknown0C, Unknown10 *uint32
	CharacterKey         *uint64
	Unknown20, Unknown28 *uint64
}

// CombatContributor is80803026/80803022 (identical wire layouts).
type CombatContributor struct {
	Unknown00 int8
	Player    SensorIncidentPlayer
	Unknown30 int8
}

// CombatIncidentTail preserves each compatible layout without choosing between
// ambiguous schemas. After the optional C0/C4 fields of80803023, offsets below
// are eight bytes greater than their names (which follow80803021).
type CombatIncidentTail struct {
	Schema                             uint32
	UnknownC0, UnknownC4               *uint32 // Only80803023.
	Contributors                       []CombatContributor
	Unknown2C0                         float32
	Unknown2C4, Unknown304, Unknown344 []uint32
	Unknown384, Unknown388             uint32
}

// CombatIncident carries the prefix shared by80803021/80803023. Retail reports
// can match both tails; actor ownership is identical and requires no guess about
// which tail was produced. Terminal event tags remain an independent policy.
type CombatIncident struct {
	Context          CombatIncidentContext
	Attacker, Victim CombatActor
	CompatibleTails  []CombatIncidentTail
}

func readCombatOptional[T any](r *bubbleReader, read func() T) *T {
	if !r.bit() {
		return nil
	}
	value := read()
	return &value
}

func readCombatContext(r *bubbleReader) CombatIncidentContext {
	var x CombatIncidentContext
	x.Header = readIncidentHeader(r)
	readInt8 := func() int8 { return int8(uint8(r.u(8)) ^ 0x80) }
	x.Unknown18 = readCombatOptional(r, readInt8)
	x.Unknown19 = readCombatOptional(r, readInt8)
	for i := range x.Unknown20 {
		x.Unknown20[i] = math.Float32frombits(uint32(r.u(32)))
	}
	x.Unknown30 = readCombatOptional(r, func() int16 { return int16(uint16(r.u(16)) ^ 0x8000) })
	x.Unknown34 = readCombatOptional(r, func() float32 { return math.Float32frombits(uint32(r.u(32))) })
	x.Unknown38 = uint32(r.u(32))
	x.Unknown3C = int32(uint32(r.u(32)) ^ 0x80000000)
	x.Unknown40 = int8(r.u(3)) - 1
	x.Unknown41 = readCombatOptional(r, func() CombatIncidentPair { return CombatIncidentPair{uint8(r.u(8)), uint8(r.u(3))} })
	x.Unknown43 = r.bit()
	for _, field := range []*[7]byte{&x.Unknown44, &x.AppliedHitTags, &x.Unknown52} {
		for i := range field {
			field[i] = byte(r.u(8))
		}
	}
	return x
}

func readCombatActor(r *bubbleReader) CombatActor {
	var x CombatActor
	x.Identity.Unknown00, x.Identity.Unknown01, x.Identity.Unknown02 = r.bit(), r.bit(), r.bit()
	readUint32 := func() uint32 { return uint32(r.u(32)) }
	readUint64 := func() uint64 { return r.u(64) }
	x.Identity.CombatantNameHash = readCombatOptional(r, readUint32)
	x.Identity.Unknown08 = int8(r.u(3)) - 1
	x.Identity.Unknown09 = int8(r.u(2)) - 1
	x.Identity.Unknown0A = int8(r.u(6)) - 3
	x.Unknown0B = int8(r.u(2)) - 1
	x.Unknown0C = readCombatOptional(r, readUint32)
	x.Unknown10 = readCombatOptional(r, readUint32)
	x.CharacterKey = readCombatOptional(r, readUint64)
	x.Unknown20 = readCombatOptional(r, readUint64)
	x.Unknown28 = readCombatOptional(r, readUint64)
	return x
}

func readCombatTail(r *bubbleReader, schema uint32) CombatIncidentTail {
	x := CombatIncidentTail{Schema: schema}
	if schema == 0x80803023 {
		readUint32 := func() uint32 { return uint32(r.u(32)) }
		x.UnknownC0 = readCombatOptional(r, readUint32)
		x.UnknownC4 = readCombatOptional(r, readUint32)
	}
	count := int(r.u(4))
	if count > 9 {
		r.err = fmt.Errorf("combat contributor count exceeds native capacity")
		return x
	}
	for range count {
		x.Contributors = append(x.Contributors, CombatContributor{
			Unknown00: int8(r.u(3)) - 1,
			Player:    readIncidentPlayer(r),
			Unknown30: int8(uint8(r.u(8)) ^ 0x80),
		})
	}
	x.Unknown2C0 = math.Float32frombits(uint32(r.u(32)))
	for _, field := range []*[]uint32{&x.Unknown2C4, &x.Unknown304, &x.Unknown344} {
		count := int(r.u(4)) //80804755: up to15 u32 values.
		for range count {
			*field = append(*field, uint32(r.u(32)))
		}
	}
	x.Unknown384, x.Unknown388 = uint32(r.u(32)), uint32(r.u(32))
	return x
}

func DecodeCombatIncident(in StoryIncident) (CombatIncident, error) {
	var x CombatIncident
	if len(in.Arguments) != 0 || !incidentHasEvent(in, 606) {
		return x, fmt.Errorf("not a combat incident")
	}
	r := newBubbleReader(in.Payload)
	x.Context = readCombatContext(r)
	x.Attacker, x.Victim = readCombatActor(r), readCombatActor(r)
	if r.err != nil {
		return x, r.err
	}
	for _, schema := range []uint32{0x80803021, 0x80803023} {
		tailReader := newBubbleReader(in.Payload)
		tailReader.Position = r.Position
		tail := readCombatTail(tailReader, schema)
		if storyPadding(tailReader, len(in.Payload)) == nil {
			x.CompatibleTails = append(x.CompatibleTails, tail)
		}
	}
	if len(x.CompatibleTails) == 0 {
		return x, fmt.Errorf("unsupported combat incident tail")
	}
	return x, nil
}

func incidentHasEvent(in StoryIncident, want uint16) bool {
	for _, event := range in.Events {
		if event == want {
			return true
		}
	}
	return false
}

func (x CombatActor) ownedBy(subject IncidentSubject) bool {
	return subject.Kind == 1 && subject.Key != 0 && x.CharacterKey != nil && *x.CharacterKey == subject.Key
}
