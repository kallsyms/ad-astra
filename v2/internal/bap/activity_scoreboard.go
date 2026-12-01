package bap

import (
	"fmt"
	"math"

	"github.com/kallsyms/ad-astra/internal/bapwire"
)

// ActivityScoreboard is schema808008d0. Nil vectors mean absent; non-nil empty
// vectors clear current state. The same shape is used for Tower and missions.
// Native team statistics have capacity12 (8080411e), not a single float.
type ActivityScoreboard struct {
	// Publication history belongs to the referenced gameplay world. It is
	// retained by value and is never part of schema808008d0 serialization.
	gameplayClock gameplayClockState
	Players       *[]ActivityScoreboardPlayer
	Teams         *[]ActivityScoreboardTeam
	// Native+43d4 is an optional vector of up to 24 optional float32 values.
	// Its aggregate meaning and visible consumer remain unqualified.
	Unknown43D4 *[]*float32 `json:"Totals"`
	Unknown4438 *[]ActivityScoreboardEntry
	// Native+445c selects a keyed configuration within the already-selected
	// scoreboard definition; native+4470 is its separate asset handle.
	ConfigurationKey *uint32 `json:"DefinitionHash"`
	ClockReference   *ActivityClockReference
}
type ActivityScoreboardPlayer struct {
	CharacterKey *uint64
	Unknown08    bool
	Statistics   *[]*float32
	// Nil retains rewards; nonnil is a current committed reward vector.
	Rewards *[]missionRewardItem
	// ClearRewards publishes an empty Rewards vector when Rewards is nil.
	// It is an encoder hint, not a native Boolean; nonnil Rewards takes precedence.
	ClearRewards bool
}
type ActivityScoreboardTeam struct {
	OrbisUnknown01 bool
	Team           *int8
	Statistics     *[]*float32
}
type ActivityScoreboardEntry struct {
	// DefinitionKey matches an authored scoreboard entry key (native003a5490).
	// It is raw32 (type9, aux0=0), including its high bit; retain the legacy JSON key.
	DefinitionKey *int32 `json:"Unknown00"`
	Unknown08     *uint64
	Team          *int8
}

// ActivityClockReference is the scoreboard reference at native+4460.
// Native00c17200 resolves WorldID and converts Ticks using that world's tick
// interval. This does not prescribe a mission start or pause policy.
type ActivityClockReference struct {
	Ticks   int32
	WorldID *uint64
}

func writeFloatVector(w *SchemaBitWriter, values *[]*float32, width, capacity int) error {
	w.WriteBit(values != nil)
	if values == nil {
		return nil
	}
	if len(*values) > capacity {
		return fmt.Errorf("scoreboard vector exceeds%d", capacity)
	}
	w.WriteUint(uint64(len(*values)), width)
	for _, p := range *values {
		w.WriteBit(p != nil)
		if p != nil {
			w.WriteUint(uint64(math.Float32bits(*p)), 32)
		}
	}
	return nil
}
func readFloatVector(r *bubbleReader, width, capacity int) *[]*float32 {
	if !r.bit() {
		return nil
	}
	n := int(r.u(width))
	if n > capacity {
		r.err = fmt.Errorf("scoreboard vector exceeds%d", capacity)
		return nil
	}
	values := make([]*float32, n)
	for i := range values {
		if r.bit() {
			v := math.Float32frombits(uint32(r.u(32)))
			values[i] = &v
		}
	}
	return &values
}
func (s ActivityScoreboard) marshal(reset bool) (initialSensorRecord, error) {
	return s.marshalForBuild(reset, bapwire.ClientBuildPS3)
}

func (s ActivityScoreboard) marshalForBuild(reset bool, build bapwire.ClientBuild) (initialSensorRecord, error) {
	var w SchemaBitWriter
	w.WriteBit(reset)
	w.WriteBit(true)
	w.WriteBit(s.Players != nil)
	if s.Players != nil {
		if len(*s.Players) > 16 {
			return initialSensorRecord{}, fmt.Errorf("scoreboard player capacity")
		}
		w.WriteUint(uint64(len(*s.Players)), 5)
		for _, p := range *s.Players {
			writeJoinScalar(&w, p.CharacterKey, 64, 0)
			w.WriteBit(p.Unknown08)
			if err := writeFloatVector(&w, p.Statistics, 7, 64); err != nil {
				return initialSensorRecord{}, err
			}
			w.WriteBit(p.ClearRewards || p.Rewards != nil)
			if p.Rewards != nil {
				if err := writeMissionRewardItemsForBuild(&w, *p.Rewards, build); err != nil {
					return initialSensorRecord{}, err
				}
			} else if p.ClearRewards {
				w.WriteUint(0, 3)
			}
		}
	}
	w.WriteBit(s.Teams != nil)
	if s.Teams != nil {
		capacity := 8
		if build == bapwire.ClientBuildOrbis56578 {
			capacity = 12
		}
		if len(*s.Teams) > capacity {
			return initialSensorRecord{}, fmt.Errorf("scoreboard team capacity")
		}
		w.WriteUint(uint64(len(*s.Teams)), 4)
		for _, p := range *s.Teams {
			if err := writeScoreboardTeam(&w, p.Team); err != nil {
				return initialSensorRecord{}, err
			}
			if build == bapwire.ClientBuildOrbis56578 {
				w.WriteBit(p.OrbisUnknown01)
			}
			if err := writeFloatVector(&w, p.Statistics, 4, 12); err != nil {
				return initialSensorRecord{}, err
			}
		}
	}
	if err := writeFloatVector(&w, s.Unknown43D4, 5, 24); err != nil {
		return initialSensorRecord{}, err
	}
	w.WriteBit(s.Unknown4438 != nil)
	if s.Unknown4438 != nil {
		if len(*s.Unknown4438) > 2 {
			return initialSensorRecord{}, fmt.Errorf("scoreboard entry capacity")
		}
		w.WriteUint(uint64(len(*s.Unknown4438)), 2)
		for _, e := range *s.Unknown4438 {
			writeJoinScalar(&w, e.DefinitionKey, 32, 0)
			writeJoinScalar(&w, e.Unknown08, 64, 0)
			if err := writeScoreboardTeam(&w, e.Team); err != nil {
				return initialSensorRecord{}, err
			}
		}
	}
	w.WriteBit(s.ConfigurationKey != nil)
	if s.ConfigurationKey != nil {
		w.WriteUint(uint64(*s.ConfigurationKey), 32)
	}
	w.WriteBit(s.ClockReference != nil)
	if p := s.ClockReference; p != nil {
		w.WriteUint(uint64(uint32(p.Ticks)^0x80000000), 32)
		writeJoinScalar(&w, p.WorldID, 64, 0)
	}
	return initialSensorRecord{w.Bytes(), w.BitLen()}, nil
}
func writeScoreboardTeam(w *SchemaBitWriter, p *int8) error {
	w.WriteBit(p != nil)
	if p != nil {
		if *p < -3 || *p > 60 {
			return fmt.Errorf("team exceeds native range")
		}
		w.WriteUint(uint64(*p+3), 6)
	}
	return nil
}
func readScoreboardTeam(r *bubbleReader) *int8 {
	if !r.bit() {
		return nil
	}
	v := int8(r.u(6)) - 3
	return &v
}
func parseActivityScoreboard(record initialSensorRecord) (ActivityScoreboard, bool, error) {
	r := newBubbleReader(record.Data)
	reset := r.bit()
	var s ActivityScoreboard
	if !r.bit() {
		if r.err != nil || r.Position != record.Bits || !r.padding() {
			return s, reset, fmt.Errorf("invalid absent scoreboard authority")
		}
		return s, reset, nil
	}
	if r.bit() {
		n := int(r.u(5))
		if n > 16 {
			return s, reset, fmt.Errorf("scoreboard player capacity")
		}
		p := make([]ActivityScoreboardPlayer, n)
		for i := range p {
			p[i].CharacterKey = readParticipationScalar(r, p[i].CharacterKey, 64, 0)
			p[i].Unknown08 = r.bit()
			p[i].Statistics = readFloatVector(r, 7, 64)
			p[i].ClearRewards = r.bit()
			if p[i].ClearRewards {
				rewards, err := readMissionRewardItems(r)
				if err != nil {
					return s, reset, err
				}
				if len(rewards) > 0 {
					p[i].Rewards = &rewards
					p[i].ClearRewards = false
				}
			}
		}
		s.Players = &p
	}
	if r.bit() {
		n := int(r.u(4))
		if n > 8 {
			return s, reset, fmt.Errorf("scoreboard team capacity")
		}
		p := make([]ActivityScoreboardTeam, n)
		for i := range p {
			p[i].Team = readScoreboardTeam(r)
			p[i].Statistics = readFloatVector(r, 4, 12)
		}
		s.Teams = &p
	}
	s.Unknown43D4 = readFloatVector(r, 5, 24)
	if r.bit() {
		n := int(r.u(2))
		if n > 2 {
			return s, reset, fmt.Errorf("scoreboard entry capacity")
		}
		p := make([]ActivityScoreboardEntry, n)
		for i := range p {
			p[i].DefinitionKey = readParticipationScalar(r, p[i].DefinitionKey, 32, 0)
			p[i].Unknown08 = readParticipationScalar(r, p[i].Unknown08, 64, 0)
			p[i].Team = readScoreboardTeam(r)
		}
		s.Unknown4438 = &p
	}
	if r.bit() {
		v := uint32(r.u(32))
		s.ConfigurationKey = &v
	}
	if r.bit() {
		p := &ActivityClockReference{Ticks: int32(uint32(r.u(32)) ^ 0x80000000)}
		p.WorldID = readParticipationScalar(r, p.WorldID, 64, 0)
		s.ClockReference = p
	}
	if r.err != nil || r.Position != record.Bits || !r.padding() {
		return s, reset, fmt.Errorf("invalid scoreboard framing%d/%d: %v", r.Position, record.Bits, r.err)
	}
	return s, reset, nil
}

func (s ActivityScoreboard) record(reset bool) (initialSensorRecord, error) { return s.marshal(reset) }
