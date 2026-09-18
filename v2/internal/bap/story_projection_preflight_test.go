package bap

import (
	"context"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestStoryProjectionRejectsLaterMalformedSequenceBeforeSending(t *testing.T) {
	a := &activityInstance{kind: "restoration"}
	target := &Session{
		activity: a, restorationSocket: 1,
		selectedAccountLiveSetup: []byte{1},
		outbound:                 make(chan outboundBatch, 4),
	}
	a.sockets[0] = target
	a.streams[0] = towerBubbleState{
		sensorEpoch: 7, sensorSequence: 50000, sensorClockFrame: 49000,
		sensorClockAt: time.Now().Add(-time.Minute), responseContext: 42,
	}
	before := a.streams[0]
	// Use two independently transformed copies of a real selected sequence
	// row. The second advertises an argument without supplying its32-bit value.
	key := storyProjectionRow{1, 2652, 59}
	for attempt := 0; attempt < 2; attempt++ {
		transformed := 0
		ctx, cancel := context.WithTimeout(context.Background(), 250*time.Millisecond)
		err := a.projectStoryRows(ctx, game.Command{ID: "preflight-test"}, []storyProjectionRow{key, key}, func(_ storyProjectionRow, body []byte) ([]byte, error) {
			transformed++
			if transformed == 1 {
				return body, nil
			}
			parsed, err := parseSensorInitializationRecords(body)
			if err != nil {
				return nil, err
			}
			replacements := map[StorySensorKey]initialSensorRecord{}
			for _, row := range parsed.Records {
				if row.Key.Variant == 5 {
					replacements[row.Key] = sequenceClockReplaceBits(row.initialSensorRecord, 42, 2, 1)
				}
			}
			if len(replacements) == 0 {
				t.Fatal("native source lacks a sequence")
			}
			return replaceInitialSensorRecords(body, parsed, replacements)
		})
		cancel()
		if err == nil || !strings.Contains(err.Error(), "preflight mission effect") || !strings.Contains(err.Error(), "invalid fresh sequence start layout") {
			t.Fatal("expected later-row validation error, not delivery failure", err)
		}
		if transformed != 2 {
			t.Fatal("command did not reach second transformed row")
		}
		if len(target.outbound) != 0 {
			t.Fatal("invalid command sent a prefix")
		}
		if !reflect.DeepEqual(a.streams[0], before) {
			t.Fatal("invalid command consumed stream state or clocks")
		}
	}
}
