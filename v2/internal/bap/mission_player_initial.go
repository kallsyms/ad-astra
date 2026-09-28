package bap

import (
	"fmt"
	"math"
)

// Common admission constructors use the shared typed sensor codecs.
func emptyAdmittedPlayerRecord() ([]byte, int) {
	state := initialPlayerSensorState(0)
	state.Unknown44 = 1
	record, _ := (PlayerSensorRecord{Reset: true, Authority: &state}).marshal()
	return record.Data, record.Bits
}
func inactivePlayerTimerRecord() ([]byte, int) {
	record := inactiveActivityTimer().record(true)
	return record.Data, record.Bits
}
func initialMissionScoreboardRecord(key uint64, stats missionStats) ([]byte, int, error) {
	if key == 0 {
		return nil, 0, fmt.Errorf("missing admitted character key")
	}
	board, err := missionScoreboard(key, stats, true)
	if err != nil {
		return nil, 0, err
	}
	(*board.Players)[0].ClearRewards = true
	board.Teams = resourcePointer([]ActivityScoreboardTeam{{Team: resourcePointer(int8(0))}})
	record, err := board.marshal(true)
	return record.Data, record.Bits, err
}

// Re-admission binds the fresh observed core to the owned character and level.
func buildAdmittedPlayerRecord(body []byte, ordinal int32, key uint64, level float32) ([]byte, int, error) {
	if len(body) != 9 || ordinal < 0 || key == 0 || level < 1 || level > 41 || math.IsNaN(float64(level)) {
		return nil, 0, fmt.Errorf("invalid ship player state")
	}
	r := newBubbleReader(body)
	core := readPlayerCore(r)
	if !r.padding() {
		return nil, 0, fmt.Errorf("invalid player core")
	}
	state := initialPlayerSensorState(key)
	state.Core = core
	state.Core.ContentOrdinal = ordinal
	state.Core.DefinitionHash = EmptyDefinitionHash
	state.Level = level
	state.Unknown44 = 1
	record, err := (PlayerSensorRecord{Reset: true, Authority: &state}).marshal()
	return record.Data, record.Bits, err
}
