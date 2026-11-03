package bap

import (
	"fmt"
	"math"
)

// SensorReference is808004b1. Its null tuple uses the empty definition hash,
// family -1 and index -1; zero-filled bytes do not encode a null reference.
type SensorReference struct {
	Registry uint32
	Family   int8
	Index    int16
}

func nullSensorReference() SensorReference { return SensorReference{EmptyDefinitionHash, -1, -1} }
func (s SensorReference) write(w *SchemaBitWriter) error {
	if s.Family < -1 || s.Family > 126 {
		return fmt.Errorf("sensor family out of range")
	}
	w.WriteUint(uint64(s.Registry), 32)
	w.WriteUint(uint64(s.Family+1), 7)
	w.WriteUint(uint64(uint16(s.Index)^0x8000), 16)
	return nil
}

// CinematicRevision is the F6 authority change word. Native00580a98 compares
// equality before reconsidering the playback flags and recipient eligibility.
// There is no demonstrated numeric playback mode or ordering in this word.
type CinematicRevision uint32

const (
	// First-cycle values are a serving convention, not native playback enums.
	cinematicInitialRevision CinematicRevision = 1
	cinematicStartRevision   CinematicRevision = 2
	cinematicStopRevision    CinematicRevision = 3
	cinematicClearRevision   CinematicRevision = 4
)

// CinematicSensorState is 8080254d. The native optional participant arrays are
// bounded16/6. These controllers are separate from destination-local scenes.
type CinematicSensorState struct {
	Unknown00            int32
	Revision             CinematicRevision `json:"Phase"` // Preserve stored and authored JSON.
	Unknown08, Unknown09 bool
	Source               SensorReference
	Team                 int8
	Unknown18            []uint64
	Unknown9C            []uint64
	UnknownD0            uint32
}

func (s CinematicSensorState) record(reset bool) (initialSensorRecord, error) {
	if len(s.Unknown18) > 16 || len(s.Unknown9C) > 6 || s.Team < -3 || s.Team > 60 {
		return initialSensorRecord{}, fmt.Errorf("cinematic state exceeds capacity")
	}
	var w SchemaBitWriter
	w.WriteBit(reset)
	w.WriteBit(true)
	w.WriteUint(uint64(uint32(s.Unknown00)^0x80000000), 32)
	w.WriteUint(uint64(s.Revision), 32)
	w.WriteBit(s.Unknown08)
	w.WriteBit(s.Unknown09)
	if err := s.Source.write(&w); err != nil {
		return initialSensorRecord{}, err
	}
	w.WriteUint(uint64(s.Team+3), 6)
	w.WriteUint(uint64(len(s.Unknown18)), 5)
	for _, v := range s.Unknown18 {
		w.WriteUint(v, 64)
	}
	w.WriteUint(uint64(len(s.Unknown9C)), 3)
	for _, v := range s.Unknown9C {
		w.WriteUint(v, 64)
	}
	w.WriteUint(uint64(s.UnknownD0), 32)
	return initialSensorRecord{w.Bytes(), w.BitLen()}, nil
}

func readCinematicSensorRecord(record initialSensorRecord) (CinematicSensorState, error) {
	r := newBubbleReader(record.Data)
	r.bit()
	if !r.bit() {
		return CinematicSensorState{}, fmt.Errorf("cinematic authority absent")
	}
	s := CinematicSensorState{Unknown00: int32(uint32(r.u(32)) ^ 0x80000000), Revision: CinematicRevision(r.u(32)), Unknown08: r.bit(), Unknown09: r.bit()}
	s.Source = readSensorReference(r)
	s.Team = int8(r.u(6)) - 3
	n := int(r.u(5))
	if n > 16 {
		return s, fmt.Errorf("cinematic participant capacity")
	}
	for range n {
		s.Unknown18 = append(s.Unknown18, r.u(64))
	}
	n = int(r.u(3))
	if n > 6 {
		return s, fmt.Errorf("cinematic secondary participant capacity")
	}
	for range n {
		s.Unknown9C = append(s.Unknown9C, r.u(64))
	}
	s.UnknownD0 = uint32(r.u(32))
	if r.err != nil || r.Position != record.Bits || !r.padding() {
		return s, fmt.Errorf("invalid cinematic authority extent")
	}
	return s, nil
}

// ActivityTimerState is 80800725, containing 80800ab3 at native +00.
// The clock/countdown helpers share this native representation. Native
// 00c15080/00c15198 sample a running timer as:
//
//	currentElapsed = clamp(
//	    ElapsedTicks + ceil((now - SampleTick) * Rate),
//	    MinElapsedTicks, MaxElapsedTicks)
//	remaining = RemainingTicks - (currentElapsed - ElapsedTicks)
//
// All five integers are scene-clock ticks, not milliseconds. When Running is
// false, the timer returns stored RemainingTicks without advancing or clamping.
// The +1c/+20 extension belongs to 80800725 and is not part of the shared
// 80800ab3 core.
type ActivityTimerState struct {
	Running         bool
	MinElapsedTicks int32
	MaxElapsedTicks int32
	ElapsedTicks    int32
	RemainingTicks  int32
	SampleTick      int32
	Rate            float32
	Unknown1C       bool
	Unknown20       int32
}

func inactiveActivityTimer() ActivityTimerState {
	return ActivityTimerState{MinElapsedTicks: math.MinInt32, MaxElapsedTicks: math.MaxInt32, Rate: 1}
}
func (s ActivityTimerState) record(reset bool) initialSensorRecord {
	var w SchemaBitWriter
	w.WriteBit(reset)
	w.WriteBit(true)
	s.writeCore(&w)
	w.WriteBit(s.Unknown1C)
	w.WriteUint(uint64(uint32(s.Unknown20)^0x80000000), 32)
	return initialSensorRecord{w.Bytes(), w.BitLen()}
}

func (s ActivityTimerState) writeCore(w *SchemaBitWriter) {
	w.WriteBit(s.Running)
	for _, v := range []int32{s.MinElapsedTicks, s.MaxElapsedTicks, s.ElapsedTicks, s.RemainingTicks, s.SampleTick} {
		w.WriteUint(uint64(uint32(v)^0x80000000), 32)
	}
	w.WriteUint(uint64(math.Float32bits(s.Rate)), 32)
}

func readActivityTimerRecord(record initialSensorRecord) (ActivityTimerState, error) {
	r := newBubbleReader(record.Data)
	r.bit()
	if !r.bit() {
		return ActivityTimerState{}, fmt.Errorf("timer authority absent")
	}
	s := ActivityTimerState{Running: r.bit()}
	s.MinElapsedTicks = int32(uint32(r.u(32)) ^ 0x80000000)
	s.MaxElapsedTicks = int32(uint32(r.u(32)) ^ 0x80000000)
	s.ElapsedTicks = int32(uint32(r.u(32)) ^ 0x80000000)
	s.RemainingTicks = int32(uint32(r.u(32)) ^ 0x80000000)
	s.SampleTick = int32(uint32(r.u(32)) ^ 0x80000000)
	s.Rate = math.Float32frombits(uint32(r.u(32)))
	s.Unknown1C = r.bit()
	s.Unknown20 = int32(uint32(r.u(32)) ^ 0x80000000)
	if r.err != nil || r.Position != record.Bits || !r.padding() {
		return s, fmt.Errorf("invalid timer authority extent")
	}
	return s, nil
}

// Initial0 and Ready1 name observed server startup stages. Their distinct
// native numeric meanings remain unqualified; packet/feedback ordering does
// not establish an isolated phase effect.
type ActivityLifetimePhase int8

const (
	ActivityLifetimeInitial   ActivityLifetimePhase = 0
	ActivityLifetimeReady     ActivityLifetimePhase = 1
	ActivityLifetimePlaying   ActivityLifetimePhase = 3
	ActivityLifetimeCinematic ActivityLifetimePhase = 4
	ActivityLifetimeCountdown ActivityLifetimePhase = 6
	ActivityLifetimeResults   ActivityLifetimePhase = 7
)

// ActivityLifetimeState is808008a3. Lifecycle phase is independent of mission
// completion. The zero-length native parameter collection is represented by
// typed entries; runtime-tagged payloads remain owned by mission controllers.
type ActivityLifetimeState struct {
	Phase      ActivityLifetimePhase
	Unknown01  int8
	Unknown02  bool
	PhaseIndex int32
	PhaseHash  uint32
	MapBubble  int32
	Parameters []ActivityLifetimeParameter
	Unknown4C4 int32
	// Native00c0849c/003a9718 apply SpawnGroupName only when this full slice
	// matches the current slice. This is an override eligibility guard, not a
	// spawn-table selector. A -1 slice or EmptyDefinitionHash disables the
	// override; a mismatch also uses the per-player group at native +580.
	SpawnOverrideSlice int32
	SpawnGroupName     uint32 `json:"SpawnPointName"`
	Unknown4D0         bool
	Unknown4D4         float32
	Unknown4D8         int32
	Source             SensorReference
	Unknown4E4         uint32
	Unknown4E8         []uint32
}

// initialActivityLifetimeState uses explicit native null references and sentinels.
// The owning activity supplies its phase selection and current lifecycle.
func initialActivityLifetimeState(phase ActivityLifetimePhase) ActivityLifetimeState {
	return ActivityLifetimeState{
		Phase: phase, Unknown01: -1, Unknown02: true,
		PhaseIndex: -1, PhaseHash: EmptyDefinitionHash, MapBubble: -1,
		SpawnOverrideSlice: -1, SpawnGroupName: EmptyDefinitionHash, Unknown4D8: -1,
		Source: nullSensorReference(), Unknown4E4: EmptyDefinitionHash,
	}
}

type ActivityLifetimeParameter struct {
	Key   uint32
	Value *SensorParameter
}

// SensorParameter is the native tagged scalar form needed by activity control.
// Additional native schema variants must be explicitly supported when used.
type SensorParameter struct {
	Boolean bool //80800004; additional tagged variants need explicit typed fields.
}

func (s ActivityLifetimeState) record(reset bool) (initialSensorRecord, error) {
	if s.Phase < -1 || s.Phase > 14 || s.Unknown01 < -1 || s.Unknown01 > 6 || s.SpawnOverrideSlice < -1 || s.SpawnOverrideSlice > 1022 || len(s.Parameters) > 50 || len(s.Unknown4E8) > 6 {
		return initialSensorRecord{}, fmt.Errorf("lifetime state exceeds native bounds")
	}
	var w SchemaBitWriter
	w.WriteBit(reset)
	w.WriteBit(true)
	w.WriteUint(uint64(s.Phase+1), 4)
	w.WriteUint(uint64(s.Unknown01+1), 3)
	w.WriteBit(s.Unknown02)
	w.WriteUint(uint64(uint32(s.PhaseIndex)^0x80000000), 32)
	w.WriteUint(uint64(s.PhaseHash), 32)
	w.WriteUint(uint64(uint32(s.MapBubble)^0x80000000), 32)
	w.WriteUint(uint64(len(s.Parameters)), 6)
	for _, p := range s.Parameters {
		w.WriteUint(uint64(p.Key), 32)
		w.WriteBit(p.Value != nil)
		if p.Value != nil {
			w.WriteUint(0x80800004, 32)
			w.WriteBit(p.Value.Boolean)
		}
	}
	w.WriteUint(uint64(uint32(s.Unknown4C4)^0x80000000), 32)
	w.WriteUint(uint64(s.SpawnOverrideSlice+1), 10)
	w.WriteUint(uint64(s.SpawnGroupName), 32)
	w.WriteBit(s.Unknown4D0)
	w.WriteUint(uint64(math.Float32bits(s.Unknown4D4)), 32)
	w.WriteUint(uint64(uint32(s.Unknown4D8)^0x80000000), 32)
	if err := s.Source.write(&w); err != nil {
		return initialSensorRecord{}, err
	}
	w.WriteUint(uint64(s.Unknown4E4), 32)
	w.WriteUint(uint64(len(s.Unknown4E8)), 3)
	for _, v := range s.Unknown4E8 {
		w.WriteUint(uint64(v), 32)
	}
	return initialSensorRecord{w.Bytes(), w.BitLen()}, nil
}

// NewUserExperienceState is80802aef. Both vectors are sparse (32 and16
// entries); the sensed80802b18 carries only the second vector.
type NewUserExperienceState struct {
	Entries    []*NewUserExperienceEntry
	Unknown284 []*uint32
	// Counted native arrays retain inactive slots across shrink/regrowth.
	inactiveEntries    []*NewUserExperienceEntry
	inactiveUnknown284 []*uint32
}
type NewUserExperienceEntry struct {
	Unknown00, Unknown01 int8
	// Sequence-bearing commands resolve this public ID through native
	// 002be1cc's first-match registered NUX catalog. Source proof:
	// progress_logs/2026-10-26-visual-semantics/presentation/P13-definition-hash-visible010-proposal.json.
	DefinitionHash       uint32
	Unknown08, Unknown0C uint8
	Unknown10            int8
	Unknown11            bool
}

func (s NewUserExperienceState) record(reset bool) (initialSensorRecord, error) {
	return s.recordWithSenseReset(reset, reset)
}

func (s NewUserExperienceState) recordWithSenseReset(resetAuthority, resetSense bool) (initialSensorRecord, error) {
	if len(s.Entries) > 32 || len(s.Unknown284) > 16 {
		return initialSensorRecord{}, fmt.Errorf("new-user state exceeds capacity")
	}
	var w SchemaBitWriter
	w.WriteBit(resetAuthority)
	w.WriteBit(true)
	w.WriteUint(uint64(len(s.Entries)), 6)
	for _, e := range s.Entries {
		w.WriteBit(e != nil)
		if e == nil {
			continue
		}
		if e.Unknown00 < -1 || e.Unknown00 > 14 || e.Unknown01 < -1 || e.Unknown01 > 62 || e.Unknown08 > 31 || e.Unknown0C > 31 || e.Unknown10 < 1 || e.Unknown10 > 64 {
			return initialSensorRecord{}, fmt.Errorf("new-user entry exceeds native bounds")
		}
		w.WriteUint(uint64(e.Unknown00+1), 4)
		w.WriteUint(uint64(e.Unknown01+1), 6)
		w.WriteUint(uint64(e.DefinitionHash), 32)
		w.WriteUint(uint64(e.Unknown08), 5)
		w.WriteUint(uint64(e.Unknown0C), 5)
		w.WriteUint(uint64(e.Unknown10-1), 6)
		w.WriteBit(e.Unknown11)
	}
	w.WriteUint(uint64(len(s.Unknown284)), 5)
	for _, p := range s.Unknown284 {
		w.WriteBit(p != nil)
		if p != nil {
			w.WriteUint(uint64(*p), 32)
		}
	}
	// A fresh admission resets the independent observed vector to empty.
	w.WriteBit(resetSense)
	if resetSense {
		w.WriteBit(false)
		w.WriteBit(true)
		w.WriteBit(true)
		w.WriteUint(0, 5)
		w.WriteUint(0, 32)
	}
	return initialSensorRecord{w.Bytes(), w.BitLen()}, nil
}

// readActivityLifetimeRecord decodes the same bounded native state used for
// current mission resets. It does not accept an opaque layout tail.
func readActivityLifetimeRecord(record initialSensorRecord) (ActivityLifetimeState, error) {
	r := newBubbleReader(record.Data)
	r.bit()
	if !r.bit() {
		return ActivityLifetimeState{}, fmt.Errorf("lifetime authority absent")
	}
	s := ActivityLifetimeState{Phase: ActivityLifetimePhase(int8(r.u(4)) - 1), Unknown01: int8(r.u(3)) - 1, Unknown02: r.bit()}
	s.PhaseIndex = int32(uint32(r.u(32)) ^ 0x80000000)
	s.PhaseHash = uint32(r.u(32))
	s.MapBubble = int32(uint32(r.u(32)) ^ 0x80000000)
	n := int(r.u(6))
	if n > 50 {
		return s, fmt.Errorf("lifetime parameter capacity")
	}
	for range n {
		p := ActivityLifetimeParameter{Key: uint32(r.u(32))}
		if r.bit() {
			if r.u(32) != 0x80800004 {
				return s, fmt.Errorf("unsupported lifetime parameter")
			}
			p.Value = &SensorParameter{Boolean: r.bit()}
		}
		s.Parameters = append(s.Parameters, p)
	}
	s.Unknown4C4 = int32(uint32(r.u(32)) ^ 0x80000000)
	s.SpawnOverrideSlice = int32(r.u(10)) - 1
	s.SpawnGroupName = uint32(r.u(32))
	s.Unknown4D0 = r.bit()
	s.Unknown4D4 = math.Float32frombits(uint32(r.u(32)))
	s.Unknown4D8 = int32(uint32(r.u(32)) ^ 0x80000000)
	s.Source = readSensorReference(r)
	s.Unknown4E4 = uint32(r.u(32))
	n = int(r.u(3))
	if n > 6 {
		return s, fmt.Errorf("lifetime index capacity")
	}
	for range n {
		s.Unknown4E8 = append(s.Unknown4E8, uint32(r.u(32)))
	}
	if r.err != nil || r.Position != record.Bits || !r.padding() {
		return s, fmt.Errorf("invalid lifetime authority extent")
	}
	return s, nil
}
