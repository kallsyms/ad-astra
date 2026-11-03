package bap

import (
	"fmt"
	"math"
)

// ObjectInitialArgument is one typed dynamic argument of schema808007d9.
// Exactly one branch is required. These are server-owned arguments; sensed
// interaction state and captured player identities are never included.
type ObjectInitialArgument struct {
	Filter     *ObjectFilterArgument   `json:"filter,omitempty"`
	Fields     *ObjectArgumentFields   `json:"fields,omitempty"`
	Fields14E4 *ObjectArgument14E4     `json:"fields_14e4,omitempty"`
	Patrol     *PatrolTerminalArgument `json:"patrol,omitempty"`
	Timer      *ObjectTimerArgument    `json:"timer,omitempty"`
	Capture    *ObjectCaptureArgument  `json:"capture,omitempty"`
	// Empty schema8080063a asks native0021546c to append80800478 while the
	// object retains a valid, nonremoved entity. It has no scalar payload.
	ReportBoundEntity bool `json:"report_bound_entity,omitempty"`
}

// ObjectTimerArgument is808027e9, consumed by the object's8080292d timer
// component at00c82fb8. Timer contributes only its80800ab3 core. Unknown20
// gates a separate presentation accessor; its exact UI meaning is unresolved.
type ObjectTimerArgument struct {
	Enabled   bool
	Timer     ActivityTimerState
	Unknown20 bool
}

// ObjectCaptureArgument is 0x808029fe, consumed by the 0x808026f4 capture receiver
// at 0x00397fa4. A newer ResetRevision latches HoldReset; while held the receiver
// restores its configured capture time and clears the capturing team. Revision
// is copied without a newer-value test to receiver +0x3c and can feed a separate
// capture progress model (00396738/007847f8) under its authored/mode conditions.
// It is not echoed in 8080244d. ResetRevision gates HoldReset separately.
// Qualified Moon Warsat controls retain the applied latch at equal revision;
// false with a newer revision releases progress. Other capture modes and revision
// ranges remain unverified. See notes/patrol-public-events.md.
// Unknown0C drives a separate owner-change notification and is deliberately left
// zero by the patrol Warsat producer.
type ObjectCaptureArgument struct {
	Revision      int32
	ResetRevision int32
	HoldReset     bool
	Unknown0C     int32
	Filter        *StorySensorKey
}

// Interactive devices use a replicated filter to match their authored token
// against the player's authorized object tokens. The ready object parameters
// differ from the later scan/return animation parameters.
func initialFilteredInteraction(filter StorySensorKey) ObjectInitialState {
	return ObjectInitialState{Enabled: true, Arguments: []ObjectInitialArgument{
		{Filter: &ObjectFilterArgument{Field0: ObjectFilterRequireExternal, Reference: &filter}},
		{Fields: &ObjectArgumentFields{Channel0Target: 1}},
	}}
}

func interactionTokenFilter(token uint32) ObjectFilterState {
	return ObjectFilterState{Predicates: []ObjectFilterPredicate{HashFilterPredicate{Hash: token}}}
}

// PatrolTerminalArgument is the native 80802ba1 dynamic argument. In the
// qualified unused Steppes terminal, Available hides/restores the nearby marker
// and distance label; Get Mission remains visible and acceptance was not tested.
// See progress_logs/2026-10-26-visual-semantics/actors/patrol-available-result004.json.
// Unknown14 varies between offered terminals; its category meaning is unresolved.
type PatrolTerminalArgument struct {
	Available            bool
	Reference            *StorySensorKey
	Unknown0C            int8
	Unknown10            uint32
	Unknown14            int32
	Unknown18, Unknown1C float32
}

// ObjectArgument14E4 is schema808014e4. Its six-bit field0 uses a +3
// wire bias; field1 is a signed32 scalar. Native Warmind array48 uses 0/1.
// Their gameplay meanings are unresolved, so keep numeric field names.
type ObjectArgument14E4 struct {
	Field0 int8  `json:"field0"`
	Field1 int32 `json:"field1"`
}

// ObjectFilterMode retains the existing signed wire storage. Native 005755e0
// retains, sets or clears the external-match requirement flag. A nonnull
// Reference is still evaluated when that flag is clear, selecting nonmatches.
// The alias preserves existing numeric callers and the codec's unknown -1.
type ObjectFilterMode = int8

const (
	ObjectFilterKeepExternalRequirement ObjectFilterMode = iota
	ObjectFilterRequireExternal
	// Intrinsic-only behavior requires a null Reference. With a nonnull
	// Reference, mode 2 excludes external matches instead.
	ObjectFilterIntrinsicOnly
)

// initialIntrinsicInteraction is for a source-qualified interaction without an
// authored external filter. It retains intrinsic, distance and view checks.
// Revision1 is armed inactive until the client acknowledges that revision.
func initialIntrinsicInteraction(enabled bool) ObjectInitialState {
	return ObjectInitialState{Enabled: enabled, Arguments: []ObjectInitialArgument{
		{Filter: &ObjectFilterArgument{Field0: ObjectFilterIntrinsicOnly, Field2: 1}},
		{Fields: &ObjectArgumentFields{Channel0Target: 1}},
	}}
}

// ObjectFilterArgument is schema80802140. Reference can identify a named
// package object filter; the other fields retain wire names until their full
// semantics are known. A nil Reference uses the native null reference.
type ObjectFilterArgument struct {
	Field0    ObjectFilterMode `json:"field0"`
	Reference *StorySensorKey  `json:"reference,omitempty"`
	Field2    int32            `json:"field2"`
	Field3    bool             `json:"field3"`
}

// ObjectArgumentFields is schema8080279a. Native005bbea4 accepts a channel
// target only when Revision increases. A channel's own newer ImmediateRevision
// in that same dispatch makes its setter copy the target directly to current;
// its numeric value need not equal Revision. Other channel changes affect the
// shared change notification, not this immediate flag. Each target is clamped
// to [0,1] by its native setter. The
// channels' effects and endpoint directions depend on the authored binding.
// The Council side shield's channel 2 endpoints 0/1 remove/restore its visible
// panes; collision was not tested. This does not establish global polarity.
// Sensed80802a74 echoes counters and targets, not current interpolation progress.
// See notes/device-motion.md and notes/combat-checkpoint-protocol.md.
type ObjectArgumentFields struct {
	Channel0Revision          int32   `json:"field0"`
	Channel0ImmediateRevision int32   `json:"field1"`
	Channel0Target            float32 `json:"field2"`
	Channel1Revision          int32   `json:"field3"`
	Channel1ImmediateRevision int32   `json:"field4"`
	Channel1Target            float32 `json:"field5"`
	Channel2Revision          int32   `json:"field6"`
	Channel2ImmediateRevision int32   `json:"field7"`
	Channel2Target            float32 `json:"field8"`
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
		if argument.Patrol != nil {
			branches++
		}
		if argument.Timer != nil {
			branches++
		}
		if argument.Capture != nil {
			branches++
		}
		if argument.ReportBoundEntity {
			branches++
		}
		if branches != 1 {
			return fmt.Errorf("exactly one dynamic argument schema required")
		}
		w.WriteBit(true)
		if capture := argument.Capture; capture != nil {
			w.WriteUint(0x808029fe, 32)
			w.WriteUint(uint64(uint32(capture.Revision)^0x80000000), 32)
			w.WriteUint(uint64(uint32(capture.ResetRevision)^0x80000000), 32)
			w.WriteBit(capture.HoldReset)
			w.WriteUint(uint64(uint32(capture.Unknown0C)^0x80000000), 32)
			if err := writeObjectInitialReference(w, capture.Filter); err != nil {
				return err
			}
			continue
		}
		if argument.ReportBoundEntity {
			w.WriteUint(0x8080063a, 32)
			continue
		}
		if timer := argument.Timer; timer != nil {
			if math.IsNaN(float64(timer.Timer.Rate)) || math.IsInf(float64(timer.Timer.Rate), 0) {
				return fmt.Errorf("nonfinite object timer rate")
			}
			w.WriteUint(0x808027e9, 32)
			w.WriteBit(timer.Enabled)
			timer.Timer.writeCore(w)
			w.WriteBit(timer.Unknown20)
			continue
		}
		if p := argument.Patrol; p != nil {
			if p.Unknown0C < -1 || p.Unknown0C > 30 || math.IsNaN(float64(p.Unknown18)) || math.IsInf(float64(p.Unknown18), 0) || math.IsNaN(float64(p.Unknown1C)) || math.IsInf(float64(p.Unknown1C), 0) {
				return fmt.Errorf("invalid patrol terminal argument")
			}
			w.WriteUint(0x80802ba1, 32)
			w.WriteBit(p.Available)
			if err := writeObjectInitialReference(w, p.Reference); err != nil {
				return err
			}
			w.WriteUint(uint64(p.Unknown0C+1), 5)
			w.WriteUint(uint64(p.Unknown10), 32)
			w.WriteUint(uint64(uint32(p.Unknown14)^0x80000000), 32)
			w.WriteUint(uint64(math.Float32bits(p.Unknown18)), 32)
			w.WriteUint(uint64(math.Float32bits(p.Unknown1C)), 32)
			continue
		}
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
		for _, value := range []float32{f.Channel0Target, f.Channel1Target, f.Channel2Target} {
			if math.IsNaN(float64(value)) || math.IsInf(float64(value), 0) {
				return fmt.Errorf("nonfinite object argument")
			}
		}
		w.WriteUint(0x8080279a, 32)
		for _, triple := range []struct {
			a, b int32
			c    float32
		}{{f.Channel0Revision, f.Channel0ImmediateRevision, f.Channel0Target}, {f.Channel1Revision, f.Channel1ImmediateRevision, f.Channel1Target}, {f.Channel2Revision, f.Channel2ImmediateRevision, f.Channel2Target}} {
			w.WriteUint(uint64(uint32(triple.a)^0x80000000), 32)
			w.WriteUint(uint64(uint32(triple.b)^0x80000000), 32)
			w.WriteUint(uint64(math.Float32bits(triple.c)), 32)
		}
	}
	return nil
}
