package bap

import (
	"fmt"
	"math"
)

// ObjectInitialArgument is one typed dynamic argument of schema808007d9.
// Exactly one branch is required. These are server-owned arguments; sensed
// interaction state and captured player identities are never included.
type ObjectInitialArgument struct {
	Filter     *ObjectFilterArgument `json:"filter,omitempty"`
	Fields     *ObjectArgumentFields `json:"fields,omitempty"`
	Fields14E4 *ObjectArgument14E4   `json:"fields_14e4,omitempty"`
}

// ObjectArgument14E4 is schema808014e4. Its six-bit field0 uses a +3
// wire bias; field1 is a signed32 scalar. Native Warmind array48 uses 0/1.
// Their gameplay meanings are unresolved, so keep numeric field names.
type ObjectArgument14E4 struct {
	Field0 int8  `json:"field0"`
	Field1 int32 `json:"field1"`
}

// ObjectFilterArgument is schema80802140. Reference can identify a named
// package object filter; the other fields retain wire names until their full
// semantics are known. A nil Reference uses the native null reference.
type ObjectFilterArgument struct {
	Field0    int8            `json:"field0"`
	Reference *StorySensorKey `json:"reference,omitempty"`
	Field2    int32           `json:"field2"`
	Field3    bool            `json:"field3"`
}

// ObjectArgumentFields is schema8080279a: three signed-int/signed-int/float
// triplets used by doors, terminals and FX objects. Retail FX updates advance
// the third triplet's first integer through71 while its float remains0, and
// other updates repeat floats0.4/0.6/0.9/0 with increasing integers. This
// suggests a command revision and parameter, but the consumer is unresolved:
// retain unknown names, and do not interpret these as a door-state enum or
// assume float1 universally means open. See notes/combat-checkpoint-protocol.md.
type ObjectArgumentFields struct {
	Unknown00 int32   `json:"field0"`
	Unknown04 int32   `json:"field1"`
	Unknown08 float32 `json:"field2"`
	Unknown0C int32   `json:"field3"`
	Unknown10 int32   `json:"field4"`
	Unknown14 float32 `json:"field5"`
	Unknown18 int32   `json:"field6"`
	Unknown1C int32   `json:"field7"`
	Unknown20 float32 `json:"field8"`
}

func writeObjectInitialReference(w *SchemaBitWriter, ref *StorySensorKey) error {
	if ref == nil {
		w.WriteUint(EmptyDefinitionHash, 32)
		w.WriteUint(0, 7)
		w.WriteUint(0x7fff, 16)
		return nil
	}
	if ref.Key == EmptyDefinitionHash || ref.Variant < 0 || ref.Variant > 126 || ref.Index < 0 || ref.Index > 32767 {
		return fmt.Errorf("invalid object reference %+v", *ref)
	}
	w.WriteUint(uint64(ref.Key), 32)
	w.WriteUint(uint64(ref.Variant+1), 7)
	w.WriteUint(uint64(ref.Index+32768), 16)
	return nil
}

func writeObjectInitialArguments(w *SchemaBitWriter, state *ObjectInitialState) error {
	if len(state.Arguments) > 3 {
		return fmt.Errorf("too many dynamic arguments")
	}
	if err := writeObjectInitialReference(w, state.Source); err != nil {
		return err
	}
	w.WriteUint(uint64(len(state.Arguments)), 2)
	for _, argument := range state.Arguments {
		branches := 0
		if argument.Filter != nil {
			branches++
		}
		if argument.Fields != nil {
			branches++
		}
		if argument.Fields14E4 != nil {
			branches++
		}
		if branches != 1 {
			return fmt.Errorf("exactly one dynamic argument schema required")
		}
		w.WriteBit(true)
		if f := argument.Filter; f != nil {
			if f.Field0 < -1 || f.Field0 > 2 {
				return fmt.Errorf("object filter enum out of range")
			}
			w.WriteUint(0x80802140, 32)
			w.WriteUint(uint64(f.Field0+1), 2)
			if err := writeObjectInitialReference(w, f.Reference); err != nil {
				return err
			}
			w.WriteUint(uint64(uint32(f.Field2)^0x80000000), 32)
			w.WriteBit(f.Field3)
			continue
		}
		if f := argument.Fields14E4; f != nil {
			if f.Field0 < -3 || f.Field0 > 60 {
				return fmt.Errorf("object argument 808014e4 field0 out of range")
			}
			w.WriteUint(0x808014e4, 32)
			w.WriteUint(uint64(f.Field0+3), 6)
			w.WriteUint(uint64(uint32(f.Field1)^0x80000000), 32)
			continue
		}
		f := argument.Fields
		for _, value := range []float32{f.Unknown08, f.Unknown14, f.Unknown20} {
			if math.IsNaN(float64(value)) || math.IsInf(float64(value), 0) {
				return fmt.Errorf("nonfinite object argument")
			}
		}
		w.WriteUint(0x8080279a, 32)
		for _, triple := range []struct {
			a, b int32
			c    float32
		}{{f.Unknown00, f.Unknown04, f.Unknown08}, {f.Unknown0C, f.Unknown10, f.Unknown14}, {f.Unknown18, f.Unknown1C, f.Unknown20}} {
			w.WriteUint(uint64(uint32(triple.a)^0x80000000), 32)
			w.WriteUint(uint64(uint32(triple.b)^0x80000000), 32)
			w.WriteUint(uint64(math.Float32bits(triple.c)), 32)
		}
	}
	return nil
}
