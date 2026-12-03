package bap

import (
	"errors"
	"fmt"
	"io"
	"math"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestROIRaidFoundryRefillRequiresPhysicalLowBeforeRaising(t *testing.T) {
	activity, session := roiRaidInputFixture(t, "foundry")
	roiRaidAdmitPlayerFixture(activity, session)
	session.resourceJoinGeneration = 1
	now, serial := time.Now().UnixMilli(), 0
	send := func(kind string, station int) {
		t.Helper()
		serial++
		data := map[string]any{"epoch": 1, "source": "fixture-player", "generation": 1,
			"sequence": serial, "atUnixMilli": now, "player": "fixture", "playerLife": 1, "station": station}
		if err := activity.game.Dispatch(t.Context(), game.Event{ID: fmt.Sprint(serial), Type: "roi." + kind, Data: data}); err != nil {
			t.Fatal(err)
		}
	}
	// Start from trusted full-voltage inputs. The motion samples below enter
	// through C06 and motion effects use the production outbox and writer.
	send("player.present", 0)
	for station := range 3 {
		for range 4 {
			for range 4 {
				send("foundry.voltage", station)
			}
			send("foundry.deposit", station)
		}
	}
	connection := session.conn.(*storyPartialWriteConn)
	connection.fail = false
	if err := activity.drain(t.Context()); err != nil {
		t.Fatal(err)
	}
	state := func() map[string]any {
		return activity.game.Snapshot().State["foundry"].(map[string]any)
	}
	channel := func(index int) DeviceControllerChannel {
		t.Helper()
		return session.selectedCore.MissionAuthority[StorySensorKey{roiRaidFoundryRegistry, 22, index}].(DeviceControllerState).Channels[0]
	}
	observe := func(sequence uint32, position float32, indices ...int) {
		t.Helper()
		var records []StorySenseRecord
		for _, index := range indices {
			key := StorySensorKey{roiRaidFoundryRegistry, 22, index}
			revision := channel(index).Revision
			records = append(records, StorySenseRecord{Sensor: key, Sequence: sequence,
				NativeFields: map[int]uint64{1: uint64(uint32(revision) ^ 0x80000000)}},
				StorySenseRecord{Sensor: key, Sequence: sequence + 1, NativeFields: map[int]uint64{0: uint64(math.Float32bits(position))}})
		}
		request := roiRaidDeviceMotionRequest(session, records)
		if _, err := session.destinationCoreSensorFeedback(request); err != nil {
			t.Fatal(err)
		}
		roiRaidDispatchInput(t, activity, session, request)
	}
	observe(4, 1, 69, 70)
	if state()["refillAt"] != nil {
		t.Fatal("incomplete full positions started a refill", state())
	}
	observe(4, 1, 71)
	deadline, present := state()["refillAt"].(float64)
	if !present {
		t.Fatal("three actual full-endpoint samples did not arm refill", state())
	}
	now = int64(deadline)
	send("elapsed", 0)
	connection.fail = true
	if err := activity.drain(t.Context()); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal("low command did not freeze on the intentional partial write", err)
	}
	id := activity.game.Snapshot().Pending[0].ID
	observe(10, 0.75, 69, 70, 71)
	if state()["refillLeg"] != "lower" || activity.game.Snapshot().Pending[0].ID != id {
		t.Fatal("unwritten lower motion opened a raise", state())
	}
	connection.fail = false
	if err := activity.drain(t.Context()); err != nil {
		t.Fatal(err)
	}
	for index := 69; index <= 71; index++ {
		if channel(index).Target != 0.75 {
			t.Fatal("retry did not write the original lower target", index, channel(index))
		}
	}
	observe(12, 0.75, 69, 70)
	if state()["refillLeg"] != "lower" {
		t.Fatal("partial feedback opened the raise", state())
	}
	observe(12, 0.75, 71)
	for index := 69; index <= 71; index++ {
		if channel(index).Target != 1 {
			t.Fatal("qualified lower endpoint did not reissue the real full target", index, channel(index))
		}
	}
	observe(14, 1, 69, 70, 71)
	if state()["refillAt"] == nil || state()["stage"] != "charges" || state()["impacts"] != float64(0) ||
		!roiRaidFoundryStationsFull(state()) || len(activity.game.Snapshot().State["pickups"].(map[string]any)) != 0 {
		t.Fatal("refill advanced gameplay or lost the next finite schedule", state())
	}
}
