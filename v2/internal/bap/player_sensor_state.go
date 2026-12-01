package bap

import (
	"fmt"
	"math"

	"github.com/kallsyms/ad-astra/internal/bapwire"
)

// PlayerCore is 80800540 (native16 bytes), shared by sensed and authoritative
// player state. ContentOrdinal names a loaded content object. The own-player
// sensed producer derives native+04 from the Team category13 definition's leading
// resource+48 presentation key; an absent lookup retains its previous value.
// The received+04 consumer remains unqualified. Remaining storage names are
// native offsets.
// Evidence: progress_logs/2026-10-26-visual-semantics/identity/player-core-producer578.json.
type PlayerCore struct {
	ContentOrdinal                  int32
	DefinitionHash                  uint32
	Unknown08, Unknown09, Unknown0A bool
	Unknown0B, Unknown0C            int8
}

type PlayerAdjustment struct{ Unknown00, Unknown04 uint32 }

// PlayerSensorState is 808022a5/80802c30. These schemas share all five children.
// CharacterKey is authoritative; observations must never replace that binding.
type PlayerSensorState struct {
	Core        PlayerCore
	Adjustments []PlayerAdjustment // 80802619.+00, capacity4
	// LevelMetric occupies 80802619.+24. The sensed producer copies the World
	// effective scalar, also matched by retail authority: 53.5 at displayed
	// level 40/Light 335. Authority visual and combat effects remain unqualified.
	// Preserve the historical JSON key used by captures and debug consumers.
	LevelMetric                     float32 `json:"Level"`
	OrbisUnknown28                  int32
	Unknown38, Unknown39, Unknown3A bool
	CharacterKey                    uint64 // 80800646.+00, containing native+3c
	Unknown44                       uint8
	Team                            int8 // native+45, bias3
	// ObjectTokens is a counted identifier list. Native Hash predicates test
	// membership; in the qualified Lair console this gates Deploy Ghost.
	// Other token uses remain context-specific. See notes/mission-player-interaction-state.md.
	ObjectTokens []uint32 // native+48, capacity8
	Unknown6C    bool
	Unknown6E    uint16
	Unknown70    int32
}

// PlayerSensorRecord includes the independent sensed-buffer reset and sequence.
// An authority-only update leaves sensed state absent rather than rewinding it.
type PlayerSensorRecord struct {
	Reset     bool
	Authority *PlayerSensorState
	Sense     *PlayerSensorObservation
}
type PlayerSensorObservation struct {
	UnknownFlag bool
	Reset       bool
	State       *PlayerSensorState
	Sequence    uint32
}

func initialPlayerSensorState(character uint64) PlayerSensorState {
	s := PlayerSensorState{Core: PlayerCore{ContentOrdinal: -1, DefinitionHash: EmptyDefinitionHash}, CharacterKey: character, Unknown6E: 0xbc00, Unknown70: -1}
	if character != 0 {
		s.Unknown70 = 0
	}
	return s
}
func (c PlayerCore) write(w *SchemaBitWriter) error {
	if c.Unknown0B < -1 || c.Unknown0B > 6 || c.Unknown0C < -1 || c.Unknown0C > 2 {
		return fmt.Errorf("player core enum out of range")
	}
	w.WriteUint(uint64(uint32(c.ContentOrdinal)^0x80000000), 32)
	w.WriteUint(uint64(c.DefinitionHash), 32)
	w.WriteBit(c.Unknown08)
	w.WriteBit(c.Unknown09)
	w.WriteBit(c.Unknown0A)
	w.WriteUint(uint64(c.Unknown0B+1), 3)
	w.WriteUint(uint64(c.Unknown0C+1), 2)
	return nil
}
func readPlayerCore(r *bubbleReader) PlayerCore {
	return PlayerCore{ContentOrdinal: int32(uint32(r.u(32)) ^ 0x80000000), DefinitionHash: uint32(r.u(32)), Unknown08: r.bit(), Unknown09: r.bit(), Unknown0A: r.bit(), Unknown0B: int8(r.u(3)) - 1, Unknown0C: int8(r.u(2)) - 1}
}
func (s PlayerSensorState) write(w *SchemaBitWriter) error {
	return s.writeForBuild(w, bapwire.ClientBuildPS3)
}

func (s PlayerSensorState) writeForBuild(w *SchemaBitWriter, build bapwire.ClientBuild) error {
	if len(s.Adjustments) > 4 || len(s.ObjectTokens) > 8 || s.Team < -3 || s.Team > 60 {
		return fmt.Errorf("player state exceeds native capacity")
	}
	if err := s.Core.write(w); err != nil {
		return err
	}
	w.WriteUint(uint64(len(s.Adjustments)), 3)
	for _, a := range s.Adjustments {
		w.WriteUint(uint64(a.Unknown00), 32)
		w.WriteUint(uint64(a.Unknown04), 32)
	}
	w.WriteUint(uint64(math.Float32bits(s.LevelMetric)), 32)
	if build == bapwire.ClientBuildOrbis56578 {
		w.WriteUint(uint64(uint32(s.OrbisUnknown28)^0x80000000), 32)
	}
	w.WriteBit(s.Unknown38)
	w.WriteBit(s.Unknown39)
	w.WriteBit(s.Unknown3A)
	w.WriteUint(s.CharacterKey, 64)
	w.WriteUint(uint64(s.Unknown44), 8)
	w.WriteUint(uint64(s.Team+3), 6)
	w.WriteUint(uint64(len(s.ObjectTokens)), 4)
	for _, v := range s.ObjectTokens {
		w.WriteUint(uint64(v), 32)
	}
	w.WriteBit(s.Unknown6C)
	w.WriteUint(uint64(s.Unknown6E), 16)
	w.WriteUint(uint64(uint32(s.Unknown70)^0x80000000), 32)
	return nil
}
func readPlayerSensorState(r *bubbleReader) PlayerSensorState {
	s := PlayerSensorState{Core: readPlayerCore(r)}
	n := int(r.u(3))
	if n > 4 {
		r.err = fmt.Errorf("player adjustments exceed capacity")
		return s
	}
	for range n {
		s.Adjustments = append(s.Adjustments, PlayerAdjustment{uint32(r.u(32)), uint32(r.u(32))})
	}
	s.LevelMetric = math.Float32frombits(uint32(r.u(32)))
	if r.build == bapwire.ClientBuildOrbis56578 {
		s.OrbisUnknown28 = int32(uint32(r.u(32)) ^ 0x80000000)
	}
	s.Unknown38 = r.bit()
	s.Unknown39 = r.bit()
	s.Unknown3A = r.bit()
	s.CharacterKey = r.u(64)
	s.Unknown44 = uint8(r.u(8))
	s.Team = int8(r.u(6)) - 3
	n = int(r.u(4))
	if n > 8 {
		r.err = fmt.Errorf("player object tokens exceed capacity")
		return s
	}
	for range n {
		s.ObjectTokens = append(s.ObjectTokens, uint32(r.u(32)))
	}
	s.Unknown6C = r.bit()
	s.Unknown6E = uint16(r.u(16))
	s.Unknown70 = int32(uint32(r.u(32)) ^ 0x80000000)
	return s
}
func (p PlayerSensorRecord) marshal() (initialSensorRecord, error) {
	return p.marshalForBuild(bapwire.ClientBuildPS3)
}

func (p PlayerSensorRecord) marshalForBuild(build bapwire.ClientBuild) (initialSensorRecord, error) {
	var w SchemaBitWriter
	w.WriteBit(p.Reset)
	w.WriteBit(p.Authority != nil)
	if p.Authority != nil {
		if err := p.Authority.writeForBuild(&w, build); err != nil {
			return initialSensorRecord{}, err
		}
	}
	w.WriteBit(p.Sense != nil)
	if s := p.Sense; s != nil {
		w.WriteBit(s.UnknownFlag)
		w.WriteBit(s.Reset)
		w.WriteBit(s.State != nil)
		if s.State != nil {
			if err := s.State.writeForBuild(&w, build); err != nil {
				return initialSensorRecord{}, err
			}
		}
		w.WriteUint(uint64(s.Sequence), 32)
	}
	return initialSensorRecord{w.Bytes(), w.BitLen()}, nil
}
func parsePlayerSensorRecord(record initialSensorRecord) (PlayerSensorRecord, error) {
	r := newBubbleReader(record.Data)
	p := PlayerSensorRecord{Reset: r.bit()}
	if r.bit() {
		s := readPlayerSensorState(r)
		p.Authority = &s
	}
	if r.bit() {
		s := &PlayerSensorObservation{UnknownFlag: r.bit(), Reset: r.bit()}
		if r.bit() {
			v := readPlayerSensorState(r)
			s.State = &v
		}
		s.Sequence = uint32(r.u(32))
		p.Sense = s
	}
	if r.err != nil || r.Position != record.Bits || !r.padding() {
		return PlayerSensorRecord{}, fmt.Errorf("invalid player sensor framing: %d/%d: %v", r.Position, record.Bits, r.err)
	}
	return p, nil
}

// Ready exposes 80800540.+08 to server admission gates. The own-player sensed
// producer latches it after content/provider prerequisites; its complete native
// readiness meaning remains unqualified (player-core-producer578.json).
func (c PlayerCore) Ready() bool { return c.Unknown08 }

// Started exposes the separate 80800540.+09 startup observation.
func (c PlayerCore) Started() bool { return c.Unknown09 }

// initialPlayerSensorRecord initializes the independent sensed buffer only at
// an explicit client initialization boundary. Authority-only refreshes omit it.
func initialPlayerSensorRecord(authority PlayerSensorState, resetAuthority, resetSense bool) PlayerSensorRecord {
	player := PlayerSensorRecord{Reset: resetAuthority, Authority: &authority}
	if resetSense {
		sense := initialPlayerSensorState(0)
		sense.Unknown6E = 0
		player.Sense = &PlayerSensorObservation{Reset: true, State: &sense}
	}
	return player
}
