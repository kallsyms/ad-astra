package bap

import (
	"context"
	"fmt"
	"math"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

const (
	warmindAmplifierCoastTarget        = 45
	warmindAmplifierShipTarget         = 46
	warmindAmplifierCoastToken  uint32 = 0xc9a2ca78
	warmindAmplifierShipToken   uint32 = 0x9742d95d
)

func isWarmindAmplifierCommand(c game.Command) bool {
	return c.Type == "objective.activate" && (c.Objective == "warmind_amplifier_ship" || c.Objective == "warmind_amplifier_coast")
}

// Primary objective/controller changes belong to the scan count; world object
// changes belong to the actual terminal. Retail scanned ship then coast, but
// both authored terminals are available together and the script permits either.
func warmindAmplifierProjection(c game.Command, state map[string]any) ([]storyProjectionRow, initialSensorRecord, error) {
	if !isWarmindAmplifierCommand(c) {
		return nil, initialSensorRecord{}, fmt.Errorf("not a Warmind amplifier command")
	}
	amplifiers, ok := state["amplifiers"].(map[string]any)
	if !ok {
		return nil, initialSensorRecord{}, fmt.Errorf("missing owned amplifier progress")
	}
	ship, _ := amplifiers["amplifier_ship"].(bool)
	coast, _ := amplifiers["amplifier_coast"].(bool)
	if c.Objective == "warmind_amplifier_ship" && !ship || c.Objective == "warmind_amplifier_coast" && !coast {
		return nil, initialSensorRecord{}, fmt.Errorf("amplifier command is not backed by owned progress")
	}
	count, remaining := int32(1), warmindAmplifierCoastTarget
	primary := storyProjectionRow{1, 57291, 1184}
	player := storyProjectionRow{4, 57303, 67}
	if !ship {
		remaining = warmindAmplifierShipTarget
	}
	if ship && coast {
		count, remaining = 2, -1
		primary = storyProjectionRow{1, 57910, 1097}
		player = storyProjectionRow{4, 57915, 63}
	}
	world := storyProjectionRow{4, 57293, 147}
	if c.Objective == "warmind_amplifier_coast" {
		world = storyProjectionRow{4, 57911, 147}
	}
	return []storyProjectionRow{primary, world, player}, buildWarmindAmplifierProgress(count, remaining), nil
}

// Schema80802a1b fields5/8: native57291 and57910 encode the completed count
// and a fixed ten-entry waypoint list. The remaining target is a typed family61
// reference, not a guessed player position; both native targets share this XYZ.
func buildWarmindAmplifierProgress(count int32, remaining int) initialSensorRecord {
	var w SchemaBitWriter
	w.WriteBit(false) // delta, not a constructor reset
	w.WriteBit(true)
	w.WriteUint(0, 5) // fields0..4 absent
	w.WriteBit(true)  // field5: completed scans
	w.WriteUint(uint64(uint32(count)^0x80000000), 32)
	w.WriteUint(0, 2) // fields6..7 absent
	w.WriteBit(true)  // field8: ten fixed marker entries
	ref := func(key uint32, family, index int) {
		w.WriteUint(uint64(key), 32)
		w.WriteUint(uint64(family+1), 7)
		w.WriteUint(uint64(index+32768), 16)
	}
	for i := range 10 {
		active := i == 0 && remaining >= 0
		kind, value := uint64(1), uint32(0x7fffffff) // decoded0/-1
		if active {
			kind, value = 10, uint32(11)^0x80000000
		}
		w.WriteUint(kind, 5)
		w.WriteUint(1, 3) // decoded mode0
		ref(0x811c9dc5, -1, -1)
		w.WriteUint(uint64(value), 32)
		position := [3]float32{}
		if active {
			position = [3]float32{-353.7460021972656, -114.5578384399414, 0.7857575416564941}
		}
		for _, component := range position {
			w.WriteUint(uint64(math.Float32bits(component)), 32)
		}
		if active {
			ref(0x79d97fdd, 61, remaining)
		} else {
			ref(0x811c9dc5, -1, -1)
		}
	}
	w.WriteUint(0, 7) // fields9..15 absent; no sensed schema
	return initialSensorRecord{Data: w.Bytes(), Bits: w.BitLen()}
}

func (a *activityInstance) projectWarmindAmplifier(ctx context.Context, c game.Command, state map[string]any) error {
	rows, progress, err := warmindAmplifierProjection(c, state)
	if err != nil {
		return err
	}
	amplifiers := state["amplifiers"].(map[string]any) // validated above
	tokens := make([]uint32, 0, 2)
	if ship, _ := amplifiers["amplifier_ship"].(bool); !ship {
		tokens = append(tokens, warmindAmplifierShipToken)
	}
	if coast, _ := amplifiers["amplifier_coast"].(bool); !coast {
		tokens = append(tokens, warmindAmplifierCoastToken)
	}
	return a.projectStoryRows(ctx, c, rows, func(row storyProjectionRow, body []byte) ([]byte, error) {
		return projectWarmindAmplifierBody(row, body, progress, tokens)
	})
}

func projectWarmindAmplifierBody(row storyProjectionRow, body []byte, progress initialSensorRecord, tokens []uint32) ([]byte, error) {
	if row.role != 1 && row.frame != 57303 && row.frame != 57915 {
		return body, nil
	}
	parsed, err := parseSensorInitializationRecords(body)
	if err != nil {
		return nil, err
	}
	player := StorySensorKey{0x4786c0e0, 12, 5}
	if row.role == 4 {
		player = StorySensorKey{0xeaaf16e2, 12, 0}
	}
	replacements := make(map[StorySensorKey]initialSensorRecord)
	if row.role == 1 {
		replacements[StorySensorKey{0x79d97fdd, 32, 6}] = progress
	}
	for _, record := range parsed.Records {
		if record.Key != player {
			continue
		}
		updated, err := replacePlayerObjectTokens(record.initialSensorRecord, tokens)
		if err != nil {
			return nil, err
		}
		replacements[player] = updated
	}
	if _, ok := replacements[player]; !ok {
		return nil, fmt.Errorf("Warmind amplifier effect lacks owned player record")
	}
	return replaceInitialSensorRecords(body, parsed, replacements)
}
