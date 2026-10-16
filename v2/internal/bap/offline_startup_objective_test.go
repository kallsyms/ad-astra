//go:build offlineaudit

package bap

import (
	"encoding/hex"
	"fmt"
	"math"
	"testing"
)

// This audit inventories independent captured transitions. It deliberately does
// not turn elapsed sample numbers or adjacent transport frames into triggers.
func TestOfflineStartupControllerChronology(t *testing.T) {
	for _, test := range []struct {
		name, path         string
		connection, cutoff int
		timer, objective   StorySensorKey
	}{
		{"dark", "captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl", 9, 47000, StorySensorKey{0xbdf3e29c, 17, 30}, StorySensorKey{0xff4a0c1a, 32, 0}},
		{"restoration-background", "captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl", 2, 5500, StorySensorKey{0xbdf3e29c, 17, 30}, StorySensorKey{0x1200a031, 32, 10}},
		{"venus", "captures/ps3/traffic/20260728-122404/decrypted/decrypted_bap.jsonl", 2, 14200, StorySensorKey{}, StorySensorKey{0x6d4a34f4, 32, 7}},
	} {
		t.Run(test.name, func(t *testing.T) {
			path, err := resolveRepoRelativePath(test.path)
			if err != nil {
				t.Fatal(err)
			}
			objective := initialPlayerObjectiveState()
			timerRows, objectiveRows := 0, 0
			for _, frame := range startupAuditConnectionFrames(t, path, test.connection, test.cutoff) {
				if frame.ID != MsgSelectedAccountResp {
					continue
				}
				payload, err := hex.DecodeString(frame.PayloadHex)
				if err != nil {
					t.Fatal(err)
				}
				row, err := ParseSelectedAccountResponse(payload)
				if err != nil {
					t.Fatal(err)
				}
				if row.RowKind != SASensorAuthUpdate {
					continue
				}
				stream, _, sequence, _ := admissionStreamForTest(t, row.Body)
				for _, record := range stream.Records {
					if record.Key == test.timer && record.Bits > 2 && bitAt(record.Data, 1) != 0 {
						timerRows++
						timer, err := readActivityTimerRecord(record.initialSensorRecord)
						if err != nil {
							t.Fatal(err)
						}
						t.Logf("frame%d context%d tick%d timer%+v", frame.Order, frame.Context, sequence, timer)
					}
					if record.Key == test.objective {
						objectiveRows++
						if bitAt(record.Data, 0) != 0 {
							objective = initialPlayerObjectiveState()
						}
						objective, err = startupAuditObjective(record.initialSensorRecord, objective)
						if err != nil {
							t.Fatal(err)
						}
						t.Logf("frame%d context%d tick%d objective phase%d waypoint0%+v bits%d", frame.Order, frame.Context, sequence, objective.Phase, objective.Waypoints[0], record.Bits)
					}
				}
			}
			if objectiveRows == 0 || test.timer.Variant != 0 && timerRows == 0 {
				t.Fatal("capture did not exercise the declared controllers")
			}
		})
	}
}

// Restore the preceding sparse 80802a1b authority in the offline oracle. These
// values come only from earlier server rows, never the response under comparison.
func startupAuditObjective(record initialSensorRecord, state PlayerObjectiveState) (PlayerObjectiveState, error) {
	r := newBubbleReader(record.Data)
	r.bit()
	if !r.bit() {
		if r.err != nil || r.Position != record.Bits {
			return state, fmt.Errorf("invalid absent objective authority")
		}
		return state, nil
	}
	if r.bit() {
		state.Phase = int8(r.u(3)) - 1
	}
	reference := func() *SensorReference { return resourcePointer(readSensorReference(r)) }
	integer := func() *int32 { return resourcePointer(int32(uint32(r.u(32)) ^ 0x80000000)) }
	float := func() *float32 { return resourcePointer(math.Float32frombits(uint32(r.u(32)))) }
	if r.bit() {
		state.Unknown04 = reference()
	}
	if r.bit() {
		state.Unknown0C = integer()
	}
	if r.bit() {
		timer := ActivityTimerState{Running: r.bit()}
		timer.MinElapsedTicks, timer.MaxElapsedTicks, timer.ElapsedTicks = *integer(), *integer(), *integer()
		timer.RemainingTicks, timer.SampleTick, timer.Rate = *integer(), *integer(), *float()
		state.Timer = &timer
	}
	if r.bit() {
		state.ShowTimer = resourcePointer(r.bit())
	}
	if r.bit() {
		state.Completed = integer()
	}
	if r.bit() {
		state.Required = integer()
	}
	if r.bit() {
		state.ProgressSource = reference()
	}
	if r.bit() {
		points := emptyObjectiveWaypoints()
		for i := range points {
			point := &points[i]
			point.Kind, point.Unknown01 = int8(r.u(5))-1, int8(r.u(3))-1
			point.Source = *reference()
			point.MapBubble = *integer()
			for axis := range point.Position {
				point.Position[axis] = *float()
			}
			point.Target = *reference()
		}
		state.Waypoints = &points
	}
	if r.bit() {
		state.PlayerMask = resourcePointer(ObjectivePlayerMask(*integer()))
	}
	if r.bit() {
		state.ObjectiveCount = integer()
	}
	if r.bit() {
		state.Unknown2C8 = float()
	}
	if r.bit() {
		state.Unknown2CC = resourcePointer(r.u(64))
	}
	if r.bit() {
		state.Unknown2D4 = reference()
	}
	if r.bit() {
		state.Unknown2DC = float()
	}
	if r.bit() {
		state.Unknown2E0 = resourcePointer(uint32(r.u(32)))
	}
	if r.err != nil || r.Position != record.Bits || !r.padding() {
		return state, fmt.Errorf("invalid objective authority extent: %d/%d: %v", r.Position, record.Bits, r.err)
	}
	return state, nil
}
