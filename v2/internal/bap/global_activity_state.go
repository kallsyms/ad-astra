package bap

import (
	"fmt"
	"math"

	"github.com/kallsyms/ad-astra/internal/bapwire"
)

// ActivityVariableValue is the native tagged value in 80800d17. The selected
// schema determines its representation; nil is an absent value, not false.
type ActivityVariableValue struct {
	Schema  uint32
	Boolean bool
	Real    float32
	Integer int32
	Enum    int8
	Bytes   [16]int8
}

const (
	activityVariableBoolean uint32 = 0x80800004
	activityVariableInteger uint32 = 0x80800007
	activityVariableReal    uint32 = 0x8080000f
	activityVariableBytes16 uint32 = 0x80804376
	// Native002139dc selects these schemas from specialized package
	// initializers. Both transmit a signed byte in -1..2, with wire bias1.
	// AIAggression is a provisional label from the FNV1 preimage
	// "ai_aggression_tier" for key 0x65de5ea5; its decision consumer and
	// individual value meanings remain unqualified.
	activityVariableTier                 uint32 = 0x8080443f
	activityVariableAIAggression         uint32 = 0x80804616
	activityVariableFirstPlay            uint32 = 0x06e8f892
	activityVariableAllowIdleControllers uint32 = 0xb3e043b7
	activityVariableObjectiveType        uint32 = 0x66a8938f
	activityVariableObjectiveParameter   uint32 = 0xf00beea0
	activityVariableCompleteTimer        uint32 = 0x2d5bb36e
	activityVariablePostgameTimer        uint32 = 0x295eea83
	activityVariableDarknessRespawnTime  uint32 = 0x11fec628
)

type ActivityVariable struct {
	Key   uint32
	Value *ActivityVariableValue
}

func (v *ActivityVariableValue) write(w *SchemaBitWriter) error {
	w.WriteBit(v != nil)
	if v == nil {
		return nil
	}
	w.WriteUint(uint64(v.Schema), 32)
	switch v.Schema {
	case activityVariableBoolean:
		w.WriteBit(v.Boolean)
	case activityVariableReal:
		w.WriteUint(uint64(math.Float32bits(v.Real)), 32)
	case activityVariableInteger:
		w.WriteUint(uint64(uint32(v.Integer)^0x80000000), 32)
	case activityVariableTier, activityVariableAIAggression:
		if v.Enum < -1 || v.Enum > 2 {
			return fmt.Errorf("activity variable enum %08x outside -1..2: %d", v.Schema, v.Enum)
		}
		w.WriteUint(uint64(v.Enum+1), 2)
	case activityVariableBytes16:
		for _, b := range v.Bytes {
			w.WriteUint(uint64(uint8(b)^0x80), 8)
		}
	default:
		return fmt.Errorf("unsupported activity variable schema %08x", v.Schema)
	}
	return nil
}
func readActivityVariableValue(r *bubbleReader) *ActivityVariableValue {
	if !r.bit() {
		return nil
	}
	v := &ActivityVariableValue{Schema: uint32(r.u(32))}
	switch v.Schema {
	case activityVariableBoolean:
		v.Boolean = r.bit()
	case activityVariableReal:
		v.Real = math.Float32frombits(uint32(r.u(32)))
	case activityVariableInteger:
		v.Integer = int32(uint32(r.u(32)) ^ 0x80000000)
	case activityVariableTier, activityVariableAIAggression:
		v.Enum = int8(r.u(2)) - 1
	case activityVariableBytes16:
		for i := range v.Bytes {
			v.Bytes[i] = int8(uint8(r.u(8)) ^ 0x80)
		}
	default:
		r.err = fmt.Errorf("unsupported activity variable schema %08x", v.Schema)
	}
	return v
}

// ActivityDescriptor is 8080198e. Unknown01 is the wire resolver control;
// the native-only resolver byte at +00 is not transmitted. ResolvedIndex is
// an Activity-node short ID, not a package-local scenario ordinal.
// CheckpointOrdinal is the signed index into that node's checkpoint array;
// -1 selects a fresh start. Native 00c3d6fc and the Director publishers
// 00797868/0079c2cc establish its meaning (notes/crotas-end.md).
// Orbis 56578 replaces the PS3 identifier and hash with a signed short
// and up to 32 signed-short pairs (8080032b/2c/2a). A fresh ordinary
// launch sends -1 with an empty list. The pair meanings remain unknown.
type OrbisActivityOptions struct {
	Unknown06 int16
	Count     uint8
	Pairs     [32][2]int16
}

type ActivityDescriptor struct {
	Build             bapwire.ClientBuild `json:",omitempty"`
	Orbis             OrbisActivityOptions
	Unknown01         int8
	ResolvedIndex     int16
	CheckpointOrdinal int8
	Identifier        [40]byte
	IdentifierHash    uint32
}

type ActivityOptionalIndex struct {
	Unknown00 *int16
	Unknown02 *int8
}

// GlobalActivityState is 80800b8f (S01), with tail 80800cc5 at native +60.
// Variable-sized wire maps move every later field. Native offsets provide
// stable names where the client consumers do not establish intent.
// Unknown60 is a required Boolean with unresolved decision meaning; its
// historical JSON key remains Valid for diagnostic state compatibility.
type GlobalActivityState struct {
	Unknown00, Unknown01, Unknown02 bool
	Unknown08                       uint64
	BubbleCount                     int32
	BubbleStates                    [64]int8
	// ReferenceIndex seeds the world-controller reference. Native bootstrap
	// copies it to reference+0 and+8; the server later echoes Current.Index.
	// General reference Ordinal and Index remain distinct.
	ReferenceIndex int32 `json:"InsertionPoint"`
	// ReferenceHash seeds the initial world-controller reference. The server
	// later echoes Current.Hash here; native spawn-selection meaning is unresolved.
	ReferenceHash    uint32 `json:"SpawnHash"`
	ResourceChecksum uint32
	Unknown60        bool `json:"Valid"`
	Variables        []ActivityVariable
	// The native constructor initializes Unknown518 to 0x811c9dc5.
	// Its meaning is unresolved; the historical JSON key is retained.
	Unknown518          uint32 `json:"VariableStateHash"`
	Unknown51C          bool
	WorldServerTime     uint64
	OptionalIndices     []ActivityOptionalIndex
	Descriptor          ActivityDescriptor
	ActiveActivityIndex int16
	Unknown62A          int16
	Unknown62C          int32
	ActivityIdentifier  [40]byte
}

func (s GlobalActivityState) Marshal() ([]byte, error) {
	if s.BubbleCount < 0 || s.BubbleCount > 64 || s.ReferenceIndex < -1 || s.ReferenceIndex > 1022 || len(s.Variables) > 50 || len(s.OptionalIndices) > 50 || s.Descriptor.Unknown01 < -1 || s.Descriptor.Unknown01 > 6 {
		return nil, fmt.Errorf("global activity state exceeds native bounds")
	}
	var w SchemaBitWriter
	w.WriteBit(s.Unknown00)
	w.WriteBit(s.Unknown01)
	w.WriteBit(s.Unknown02)
	w.WriteUint(s.Unknown08, 64)
	w.WriteUint(uint64(uint32(s.BubbleCount)^0x80000000), 32)
	for _, v := range s.BubbleStates {
		w.WriteUint(uint64(uint8(v)^0x80), 8)
	}
	w.WriteUint(uint64(s.ReferenceIndex+1), 10)
	w.WriteUint(uint64(s.ReferenceHash), 32)
	w.WriteUint(uint64(s.ResourceChecksum), 32)
	w.WriteBit(s.Unknown60)
	w.WriteUint(uint64(len(s.Variables)), 6)
	for _, v := range s.Variables {
		w.WriteUint(uint64(v.Key), 32)
		if err := v.Value.write(&w); err != nil {
			return nil, err
		}
	}
	w.WriteUint(uint64(s.Unknown518), 32)
	w.WriteBit(s.Unknown51C)
	w.WriteUint(s.WorldServerTime, 64)
	w.WriteUint(uint64(len(s.OptionalIndices)), 6)
	for _, v := range s.OptionalIndices {
		w.WriteBit(v.Unknown00 != nil)
		if v.Unknown00 != nil {
			w.WriteUint(uint64(uint16(*v.Unknown00)^0x8000), 16)
		}
		w.WriteBit(v.Unknown02 != nil)
		if v.Unknown02 != nil {
			if *v.Unknown02 < -1 || *v.Unknown02 > 2 {
				return nil, fmt.Errorf("optional activity index state exceeds native bounds")
			}
			w.WriteUint(uint64(*v.Unknown02+1), 2)
		}
	}
	d := s.Descriptor
	w.WriteUint(uint64(d.Unknown01+1), 3)
	w.WriteUint(uint64(uint16(d.ResolvedIndex)^0x8000), 16)
	w.WriteUint(uint64(uint8(d.CheckpointOrdinal)^0x80), 8)
	if d.Build == bapwire.ClientBuildOrbis56578 {
		if int(d.Orbis.Count) > len(d.Orbis.Pairs) {
			return nil, fmt.Errorf("activity option count exceeds Orbis capacity")
		}
		w.WriteUint(uint64(uint16(d.Orbis.Unknown06)^0x8000), 16)
		w.WriteUint(uint64(d.Orbis.Count), 6)
		for _, pair := range d.Orbis.Pairs[:d.Orbis.Count] {
			for _, v := range pair {
				w.WriteUint(uint64(uint16(v)^0x8000), 16)
			}
		}
	} else {
		writeActivityIdentifier(&w, d.Identifier)
		w.WriteUint(uint64(d.IdentifierHash), 32)
	}
	w.WriteUint(uint64(uint16(s.ActiveActivityIndex)^0x8000), 16)
	w.WriteUint(uint64(uint16(s.Unknown62A)^0x8000), 16)
	w.WriteUint(uint64(uint32(s.Unknown62C)^0x80000000), 32)
	writeActivityIdentifier(&w, s.ActivityIdentifier)
	return w.Bytes(), nil
}
func writeActivityIdentifier(w *SchemaBitWriter, identifier [40]byte) {
	for _, v := range identifier {
		w.WriteUint(uint64(v^0x80), 8)
	}
}
func readActivityIdentifier(r *bubbleReader) (out [40]byte) {
	for i := range out {
		out[i] = byte(r.u(8)) ^ 0x80
	}
	return out
}
func ParseGlobalActivityState(body []byte) (GlobalActivityState, error) {
	return parseGlobalActivityForBuild(body, bapwire.ClientBuildPS3)
}

func parseGlobalActivityForBuild(body []byte, build bapwire.ClientBuild) (GlobalActivityState, error) {
	r := newBubbleReader(body)
	s := GlobalActivityState{Unknown00: r.bit(), Unknown01: r.bit(), Unknown02: r.bit(), Unknown08: r.u(64), BubbleCount: int32(uint32(r.u(32)) ^ 0x80000000)}
	if s.BubbleCount < 0 || s.BubbleCount > 64 {
		return s, fmt.Errorf("global activity bubble count outside capacity")
	}
	for i := range s.BubbleStates {
		s.BubbleStates[i] = int8(uint8(r.u(8)) ^ 0x80)
	}
	s.ReferenceIndex = int32(r.u(10)) - 1
	s.ReferenceHash = uint32(r.u(32))
	s.ResourceChecksum = uint32(r.u(32))
	s.Unknown60 = r.bit()
	count := int(r.u(6))
	if count > 50 {
		return s, fmt.Errorf("global activity variable capacity exceeded")
	}
	for range count {
		s.Variables = append(s.Variables, ActivityVariable{Key: uint32(r.u(32)), Value: readActivityVariableValue(r)})
	}
	s.Unknown518 = uint32(r.u(32))
	s.Unknown51C = r.bit()
	s.WorldServerTime = r.u(64)
	count = int(r.u(6))
	if count > 50 {
		return s, fmt.Errorf("global activity index capacity exceeded")
	}
	for range count {
		var v ActivityOptionalIndex
		if r.bit() {
			x := int16(uint16(r.u(16)) ^ 0x8000)
			v.Unknown00 = &x
		}
		if r.bit() {
			x := int8(r.u(2)) - 1
			v.Unknown02 = &x
		}
		s.OptionalIndices = append(s.OptionalIndices, v)
	}
	s.Descriptor = readActivityDescriptor(r, build)
	s.ActiveActivityIndex = int16(uint16(r.u(16)) ^ 0x8000)
	s.Unknown62A = int16(uint16(r.u(16)) ^ 0x8000)
	s.Unknown62C = int32(uint32(r.u(32)) ^ 0x80000000)
	s.ActivityIdentifier = readActivityIdentifier(r)
	if r.err != nil || !r.padding() {
		return GlobalActivityState{}, fmt.Errorf("invalid global activity schema: %v", r.err)
	}
	return s, nil
}

func readActivityDescriptor(r *bubbleReader, build bapwire.ClientBuild) ActivityDescriptor {
	d := ActivityDescriptor{Build: build, Unknown01: int8(r.u(3)) - 1, ResolvedIndex: int16(uint16(r.u(16)) ^ 0x8000), CheckpointOrdinal: int8(uint8(r.u(8)) ^ 0x80)}
	if build == bapwire.ClientBuildOrbis56578 {
		d.Orbis.Unknown06 = int16(uint16(r.u(16)) ^ 0x8000)
		d.Orbis.Count = uint8(r.u(6))
		if int(d.Orbis.Count) > len(d.Orbis.Pairs) {
			r.err = fmt.Errorf("activity option count exceeds Orbis capacity")
			return d
		}
		for i := range d.Orbis.Count {
			for j := range d.Orbis.Pairs[i] {
				d.Orbis.Pairs[i][j] = int16(uint16(r.u(16)) ^ 0x8000)
			}
		}
		return d
	}
	d.Identifier = readActivityIdentifier(r)
	d.IdentifierHash = uint32(r.u(32))
	return d
}
