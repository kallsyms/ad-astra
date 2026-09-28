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
	if parsed.HeaderBits != 42 {
		return nil, fmt.Errorf("player scene requires separate ownership map")
	}
	var w SchemaBitWriter
	copySchemaBits(&w, body, 0, 41)
	w.WriteBit(bitAt(body, 41) != 0 && onlySlot < 0)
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
				p.Authority.Level = live.Level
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
		w.WriteBit(true)
		w.WriteUint(uint64(r.Key.Key), 32)
		w.WriteUint(uint64(r.Key.Variant+1), 7)
		w.WriteUint(uint64(r.Key.Index+32768), 16)
		w.WriteUint(uint64(record.Bits), 32)
		writeOpaqueBits(&w, record.Data, record.Bits)
	}
	if !found {
		return nil, fmt.Errorf("missing initial world player sensor")
	}
	w.WriteBit(false)
	return w.Bytes(), nil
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

// Both family-12 schemas begin with the same 110-bit core when the
// four-element adjustment array is empty. Retail frame1335 mirrors exactly
// this portion of C06 frame1317, retaining server-owned character assignment
// and the remaining auth fields from frame1291.
type towerPlayerSense struct {
	State    PlayerSensorState
	Sequence uint32
}

func towerPlayerSenseIndex(data []byte) (int, bool) {
	return worldPlayerSenseIndex(data, 0x40aebf90, 4)
}
func worldPlayerSenseIndex(data []byte, key uint32, first int) (int, bool) {
	if len(data) != 43 {
		return 0, false
	}
	r := newBubbleReader(data)
	prefix := r.u(10)
	if prefix != 0 && prefix != 512 || !r.bit() || r.u(32) != uint64(key) || r.u(7) != 13 {
		return 0, false
	}
	slot := int(r.u(16)) - 32768 - first
	return slot, slot >= 0 && slot < 20
}

func decodeTowerPlayerSense(data []byte, slot int) (*towerPlayerSense, bool) {
	return decodeWorldPlayerSense(data, slot, 0x40aebf90, 4)
}
func decodeWorldPlayerSense(data []byte, slot int, key uint32, first int) (*towerPlayerSense, bool) {
	if len(data) != 43 || slot < 0 || slot >= 20 {
		return nil, false
	}
	r := newBubbleReader(data)
	prefix := r.u(10)
	if prefix != 0 && prefix != 512 || !r.bit() || r.u(32) != uint64(key) || r.u(7) != 13 || int(r.u(16))-32768 != slot+first || !r.bit() {
		return nil, false
	}
	if readMSBUintBits(data, 139, 3) != 0 || readMSBUintBits(data, 255, 4) != 0 {
		return nil, false
	}
	state := readPlayerSensorState(r)
	seq := uint32(r.u(32))
	if r.bit() || !r.padding() {
		return nil, false
	}
	return &towerPlayerSense{State: state, Sequence: seq}, true
}

// The simulation host sends senses for remote players as well as itself.
// Authorize the reported slot before decoding or changing shared state.
func (a *towerInstance) observePlayerSense(sender *Session, data []byte) (int, bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	slot, mapped := a.streams[sender]
	if sender == a.world {
		slot, mapped = a.streams[sender]
		if target, ok := towerPlayerSenseIndex(data); ok && a.state.Counters[0] != nil && *a.state.Counters[0]&(1<<target) != 0 {
			slot = target
		}
	}
	sense, ok := decodeTowerPlayerSense(data, slot)
	if !mapped || !ok {
		return 0, false
	}
	if old := a.playerSense[slot]; old != nil && sense.Sequence <= old.Sequence {
		return slot, false
	}
	a.playerSense[slot] = sense
	return slot, true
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
