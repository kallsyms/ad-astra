package bap

import (
	"encoding/binary"
	"fmt"
)

// Tower family-12 sensors 4..35 are player slots. In the occupied Sept11
// snapshot, membership slots 0,1,5 bind character keys to sensors 4,5,9.
// The full 520-bit record has its character reference at bit 112. The solo
// scene supplies a portable initial player record; unoccupied slots are empty.
func (a *towerInstance) playerScene(body []byte, onlySlot int) ([]byte, error) {
	a.mu.Lock()
	var characters [20]uint64
	sensed := a.playerSense
	for i, g := range a.state.Slots {
		if len(g.Identity) == 40 && a.state.Counters[0] != nil && *a.state.Counters[0]&(1<<i) != 0 {
			characters[i] = binary.BigEndian.Uint64(g.Identity[24:32])
		}
	}
	board := a.scoreboard
	a.mu.Unlock()
	return worldPlayerSceneWithScoreboard(body, onlySlot, characters, sensed, 0x40aebf90, 4, board)
}

// Player schemas are shared across worlds; their content key and first slot
// are supplied by the activity's own snapshot, never by a Tower scene.
func worldPlayerScene(body []byte, onlySlot int, characters [20]uint64, sensed [20]*towerPlayerSense, key uint32, first int) ([]byte, error) {
	return worldPlayerSceneWithScoreboard(body, onlySlot, characters, sensed, key, first, nil)
}

func worldPlayerSceneWithScoreboard(body []byte, onlySlot int, characters [20]uint64, sensed [20]*towerPlayerSense, key uint32, first int, scoreboard *ActivityScoreboard) ([]byte, error) {
	parsed, err := parseSensorInitializationRecords(body)
	if err != nil {
		return nil, err
	}
	if parsed.Header.Ownership != nil {
		return nil, fmt.Errorf("player scene requires separate ownership map")
	}
	parsed.Header.StreamStart = parsed.Header.StreamStart && onlySlot < 0
	var records []orderedInitialSensorRecord
	found := false
	for _, r := range parsed.Records {
		slot := r.Key.Index - first
		isPlayer := r.Key.Key == key && r.Key.Variant == 12 && slot >= 0 && slot < 20
		isCommon := r.Key.Key == key && r.Key.Variant == 15 && r.Key.Index == 0
		if onlySlot >= 0 && !isCommon && (!isPlayer || slot != onlySlot) {
			continue
		}
		record := r.initialSensorRecord
		if isPlayer {
			found = true
			p, e := parsePlayerSensorRecord(record)
			if e != nil {
				return nil, e
			}
			if p.Authority == nil {
				return nil, fmt.Errorf("initial player lacks authority")
			}
			p.Authority.CharacterKey = characters[slot]
			if p.Authority.Core.ContentOrdinal < 0 {
				p.Authority.Unknown70 = -1
				if characters[slot] != 0 {
					p.Authority.Unknown70 = 0
				}
			}
			if sensed[slot] != nil {
				live := sensed[slot].State
				p.Authority.Core = live.Core
				p.Authority.Adjustments = live.Adjustments
				p.Authority.LevelMetric = live.LevelMetric
				p.Authority.Unknown38 = live.Unknown38
				p.Authority.Unknown39 = live.Unknown39
				p.Authority.Unknown3A = live.Unknown3A
			}
			if onlySlot >= 0 {
				p.Reset = false
				p.Sense = nil
			}
			record, err = p.marshal()
			if err != nil {
				return nil, err
			}
		}
		if isCommon {
			if scoreboard != nil {
				_, reset, parseErr := parseActivityScoreboard(record)
				if parseErr != nil {
					return nil, parseErr
				}
				record, err = scoreboard.marshal(reset)
				if err != nil {
					return nil, err
				}
			}
			record.Data, record.Bits, err = towerCommonPlayers(record.Data, record.Bits, characters, onlySlot >= 0)
			if err != nil {
				return nil, err
			}
		}
		records = append(records, orderedInitialSensorRecord{Key: r.Key, initialSensorRecord: record})
	}
	if !found {
		return nil, fmt.Errorf("missing initial world player sensor")
	}
	return marshalSensorStream(parsed.Header, records)
}

// Bind the common activity player list structurally. Other fields survive full
// initialization; a player delta omits totals/controller state entirely.
func towerCommonPlayers(data []byte, bits int, characters [20]uint64, authOnly bool) ([]byte, int, error) {
	s, reset, err := parseActivityScoreboard(initialSensorRecord{data, bits})
	if err != nil {
		return nil, 0, err
	}
	var players []ActivityScoreboardPlayer
	seen := map[uint64]bool{}
	for _, key := range characters {
		if key == 0 || seen[key] {
			continue
		}
		seen[key] = true
		player := ActivityScoreboardPlayer{CharacterKey: resourcePointer(key)}
		if reset || s.Players != nil {
			player.Statistics = zeroScoreboardStatistics(23)
			player.ClearRewards = true
		}
		if s.Players != nil {
			for _, old := range *s.Players {
				if old.CharacterKey != nil && *old.CharacterKey == key {
					player = old
					break
				}
			}
		}
		players = append(players, player)
	}
	if len(players) > 16 {
		return nil, 0, fmt.Errorf("common activity exceeds sixteen players")
	}
	if authOnly {
		reset = false
		s = ActivityScoreboard{}
	}
	s.Players = &players
	record, err := s.marshal(reset)
	return record.Data, record.Bits, err
}
func zeroScoreboardStatistics(count int) *[]*float32 {
	values := make([]*float32, count)
	for i := range values {
		values[i] = new(float32)
	}
	return &values
}

// Retain the complete decoded player observation, including variable arrays.
// Authority projection copies the client-owned fields while preserving the
// server's character assignment and the remaining authority fields.
type towerPlayerSense struct {
	State    PlayerSensorState
	Sequence uint32
}

// Decode the common C06 stream before applying room ownership. A native player
// record may contain adjustment/object arrays and share a batch with other
// families; framing is owned by DecodeStorySense.
func (a *towerInstance) observePlayerSenses(sender *Session, data []byte) ([]int, error) {
	update, err := DecodeStorySense(data)
	if err != nil {
		return nil, err
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	local, joined := a.streams[sender]
	if !joined {
		return nil, fmt.Errorf("tower observation from unjoined stream")
	}
	indices := map[int32]bool{}
	for slot, group := range a.state.Slots {
		if slot != local && sender != a.world {
			continue
		}
		if group.Authority == nil {
			continue
		}
		for _, ref := range []*worldReference{group.Authority.Current, group.Authority.Requested} {
			if ref != nil && ref.Index >= 0 {
				indices[ref.Index] = true
			}
		}
	}
	if len(indices) == 0 {
		indices[24] = true
	}
	definitions, err := towerObservationDefinitions(indices)
	if err != nil {
		return nil, err
	}
	next := a.playerSense
	changed := map[int]bool{}
	for _, record := range update.Records {
		if _, owned := definitions[record.Sensor]; !owned {
			return nil, fmt.Errorf("tower observation outside admitted scenes: %v", record.Sensor)
		}
		if record.Sensor.Variant != 12 {
			continue
		}
		slot := record.Sensor.Index - 4
		if record.Sensor.Key != 0x40aebf90 || slot < 0 || slot >= len(next) ||
			a.state.Counters[0] == nil || *a.state.Counters[0]&(1<<slot) == 0 ||
			sender != a.world && slot != local || record.PlayerState == nil {
			return nil, fmt.Errorf("tower player observation outside admitted slot")
		}
		if old := next[slot]; old != nil && record.Sequence <= old.Sequence {
			continue
		}
		next[slot] = &towerPlayerSense{State: *record.PlayerState, Sequence: record.Sequence}
		changed[slot] = true
	}
	a.playerSense = next
	var slots []int
	for slot := range next {
		if changed[slot] {
			slots = append(slots, slot)
		}
	}
	return slots, nil
}

// scoreboardRecordLocked projects only connected members. The retained board is
// not replaced by this projection, so leaving/rejoining does not erase state.
// Callers hold a.mu and never acquire another session's lock here.
func (a *towerInstance) scoreboardRecordLocked() (initialSensorRecord, error) {
	var characters [20]uint64
	for i, group := range a.state.Slots {
		if len(group.Identity) == 40 && a.state.Counters[0] != nil && *a.state.Counters[0]&(1<<i) != 0 {
			characters[i] = binary.BigEndian.Uint64(group.Identity[24:32])
		}
	}
	if a.scoreboard == nil {
		return initialSensorRecord{}, fmt.Errorf("shared Tower has no admitted room scoreboard")
	}
	record, err := a.scoreboard.marshal(true)
	if err != nil {
		return initialSensorRecord{}, err
	}
	data, bits, err := towerCommonPlayers(record.Data, record.Bits, characters, false)
	return initialSensorRecord{Data: data, Bits: bits}, err
}
