package bap

import (
	"fmt"
	"math"
)

// These event tags recur across activities. They do not imply a C30 response.
const (
	incidentActivityPlayer uint16 = 2426
	incidentActivityPhase  uint16 = 2938
	incidentActivityResult uint16 = 789
	// Captures bind this domain's key to the admitted service token. The native
	// subject-domain consumer is not yet resolved, so retain its numeric name.
	incidentSubjectDomain2 int8 = 2
)

// ActivityPhaseIncident is8080048e,212 wire bits. The activity index and phase
// hash agree with earlier S01/lifetime authority and authored phase catalogs.
// Native type18 copies both identifiers into incident context and compares
// them with optional match criteria (0026d350/0026d408).
// Unknown28 is the Boolean child of80800985; it is not a completion predicate.
type ActivityPhaseIncident struct {
	Header        SensorIncidentHeader
	Unknown18     uint64
	ActivityIndex int16
	PhaseHash     uint32
	Unknown28     bool
}

func (x ActivityPhaseIncident) Marshal() ([]byte, error) {
	var w SchemaBitWriter
	if err := x.Header.write(&w); err != nil {
		return nil, err
	}
	w.WriteUint(x.Unknown18, 64)
	w.WriteUint(uint64(uint16(x.ActivityIndex)^0x8000), 16)
	w.WriteUint(uint64(x.PhaseHash), 32)
	w.WriteBit(x.Unknown28)
	return w.Bytes(), nil
}

func DecodeActivityPhaseIncident(payload []byte) (ActivityPhaseIncident, error) {
	r := newBubbleReader(payload)
	x := ActivityPhaseIncident{
		Header:        readIncidentHeader(r),
		Unknown18:     r.u(64),
		ActivityIndex: int16(uint16(r.u(16)) ^ 0x8000),
		PhaseHash:     uint32(r.u(32)),
		Unknown28:     r.bit(),
	}
	return x, storyPadding(r, len(payload))
}

// ActivityPlayerIncident is80800d14,463 wire bits. Unknown offsets are native
// offsets in this enclosing schema. ActivityHash is the selected Director hash;
// ScenarioHash's name is inferred from cross-capture agreement with FNV-1 of
// the authored package scenario name. Other hashes await their native consumers.
type ActivityPlayerIncident struct {
	Header                  SensorIncidentHeader
	Player                  SensorIncidentPlayer
	ActivityHash            uint32
	Unknown44, Unknown48    uint32
	Unknown4C, ScenarioHash uint32
}

func (x ActivityPlayerIncident) Marshal() ([]byte, error) {
	var w SchemaBitWriter
	if err := x.Header.write(&w); err != nil {
		return nil, err
	}
	if err := x.Player.write(&w); err != nil {
		return nil, err
	}
	for _, value := range []uint32{x.ActivityHash, x.Unknown44, x.Unknown48, x.Unknown4C, x.ScenarioHash} {
		w.WriteUint(uint64(value), 32)
	}
	return w.Bytes(), nil
}

func DecodeActivityPlayerIncident(payload []byte) (ActivityPlayerIncident, error) {
	r := newBubbleReader(payload)
	x := ActivityPlayerIncident{
		Header:       readIncidentHeader(r),
		Player:       readIncidentPlayer(r),
		ActivityHash: uint32(r.u(32)),
		Unknown44:    uint32(r.u(32)),
		Unknown48:    uint32(r.u(32)),
		Unknown4C:    uint32(r.u(32)),
		ScenarioHash: uint32(r.u(32)),
	}
	return x, storyPadding(r, len(payload))
}

// ActivityResultIncident is80800595,629 wire bits. It is the payload of the
// observed789/.../509 bundles, including cinematic activities. Fields with no
// established interpretation remain native offsets, not invented score/reward
// or victory meanings. Shared children retain their own offset conventions.
type ActivityResultIncident struct {
	Header                                     SensorIncidentHeader
	Player                                     SensorIncidentPlayer
	Unknown40, Unknown41                       int8
	ActivityHash                               uint32
	Unknown48, Unknown4C                       uint32
	Unknown50, ScenarioHash                    uint32
	Unknown58                                  bool
	Unknown5C                                  float32
	Unknown60, Unknown64, Unknown68, Unknown6C int32
}

func (x ActivityResultIncident) Marshal() ([]byte, error) {
	if x.Unknown40 < -1 || x.Unknown40 > 2 || x.Unknown41 < -1 || x.Unknown41 > 6 {
		return nil, fmt.Errorf("activity result incident exceeds native bounds")
	}
	var w SchemaBitWriter
	if err := x.Header.write(&w); err != nil {
		return nil, err
	}
	if err := x.Player.write(&w); err != nil {
		return nil, err
	}
	w.WriteUint(uint64(x.Unknown40+1), 2)
	w.WriteUint(uint64(x.Unknown41+1), 3)
	for _, value := range []uint32{x.ActivityHash, x.Unknown48, x.Unknown4C, x.Unknown50, x.ScenarioHash} {
		w.WriteUint(uint64(value), 32)
	}
	w.WriteBit(x.Unknown58)
	w.WriteUint(uint64(math.Float32bits(x.Unknown5C)), 32)
	for _, value := range []int32{x.Unknown60, x.Unknown64, x.Unknown68, x.Unknown6C} {
		w.WriteUint(uint64(uint32(value)^0x80000000), 32)
	}
	return w.Bytes(), nil
}

func DecodeActivityResultIncident(payload []byte) (ActivityResultIncident, error) {
	r := newBubbleReader(payload)
	x := ActivityResultIncident{
		Header:       readIncidentHeader(r),
		Player:       readIncidentPlayer(r),
		Unknown40:    int8(r.u(2)) - 1,
		Unknown41:    int8(r.u(3)) - 1,
		ActivityHash: uint32(r.u(32)),
		Unknown48:    uint32(r.u(32)),
		Unknown4C:    uint32(r.u(32)),
		Unknown50:    uint32(r.u(32)),
		ScenarioHash: uint32(r.u(32)),
		Unknown58:    r.bit(),
		Unknown5C:    math.Float32frombits(uint32(r.u(32))),
		Unknown60:    int32(uint32(r.u(32)) ^ 0x80000000),
		Unknown64:    int32(uint32(r.u(32)) ^ 0x80000000),
		Unknown68:    int32(uint32(r.u(32)) ^ 0x80000000),
		Unknown6C:    int32(uint32(r.u(32)) ^ 0x80000000),
	}
	return x, storyPadding(r, len(payload))
}
