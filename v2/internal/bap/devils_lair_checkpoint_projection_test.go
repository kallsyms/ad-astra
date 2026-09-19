package bap

import (
	"bytes"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestCheckpointPlayerProjectionOnlyDuringDeliveredRetry(t *testing.T) {
	// A malformed body must remain untouched outside the retry. During the
	// delivered retry it must reach validation rather than silently falling back
	// to the capture's player record.
	body := []byte{0xff}
	live := &initialSensorRecord{}
	retry := devilsCheckpointPlan{Actions: []devilsCheckpointAction{{Retry: &game.Event{ID: "checkpoint-retry"}}}}
	for _, pending := range []*devilsCheckpointDelivery{
		nil,
		{plan: retry, resumePlayer: live},
		{plan: retry, wireDone: true},
		{wireDone: true, resumePlayer: live},
	} {
		c := devilsCheckpointSession{pending: pending}
		got, err := c.projectRetryPlayer(body)
		if err != nil || !bytes.Equal(got, body) {
			t.Fatalf("projection outside delivered retry: %x %v", got, err)
		}
	}
	c := devilsCheckpointSession{pending: &devilsCheckpointDelivery{plan: retry, wireDone: true, resumePlayer: live}}
	if _, err := c.projectRetryPlayer(body); err == nil {
		t.Fatal("delivered retry bypassed player validation")
	}
}
