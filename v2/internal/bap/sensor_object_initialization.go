package bap

import (
	"fmt"
	"math"
)

// ObjectInitialArgument is one typed dynamic argument of schema808007d9.
// Exactly one branch is required. These are server-owned arguments; sensed
// interaction state and captured player identities are never included.
type ObjectInitialArgument struct {
	Filter *ObjectFilterArgument `json:"filter,omitempty"`
	Fields *ObjectArgumentFields `json:"fields,omitempty"`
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
// triples. Native door and terminal updates use these fields, but their exact
// meanings are not established. Do not label them transforms or completion.
type ObjectArgumentFields struct {
	Field0 int32   `json:"field0"`
	Field1 int32   `json:"field1"`
	Field2 float32 `json:"field2"`
	Field3 int32   `json:"field3"`
	Field4 int32   `json:"field4"`
	Field5 float32 `json:"field5"`
	Field6 int32   `json:"field6"`
	Field7 int32   `json:"field7"`
	Field8 float32 `json:"field8"`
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
		if (argument.Filter == nil) == (argument.Fields == nil) {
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
		f := argument.Fields
		for _, value := range []float32{f.Field2, f.Field5, f.Field8} {
			if math.IsNaN(float64(value)) || math.IsInf(float64(value), 0) {
				return fmt.Errorf("nonfinite object argument")
			}
		}
		w.WriteUint(0x8080279a, 32)
		for _, triple := range []struct {
			a, b int32
			c    float32
		}{{f.Field0, f.Field1, f.Field2}, {f.Field3, f.Field4, f.Field5}, {f.Field6, f.Field7, f.Field8}} {
			w.WriteUint(uint64(uint32(triple.a)^0x80000000), 32)
			w.WriteUint(uint64(uint32(triple.b)^0x80000000), 32)
			w.WriteUint(uint64(math.Float32bits(triple.c)), 32)
		}
	}
	return nil
}
