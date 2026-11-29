package bap

import (
	"context"
	"log/slog"
	"maps"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// Mission policy selects the next durable event and the streams needed to
// deliver it. A timer is only a wakeup; it never owns mission progression.
type missionDeadline struct {
	At              int64
	Event           game.Event
	RequiredStreams []int
}

const missionDeadlineRetryInitial = time.Second
const missionDeadlineRetryMaximum = 30 * time.Second

func (a *activityInstance) hasRequiredDeadlineStreams(required []int) bool {
	if len(required) == 0 {
		return a.hasLiveSocket()
	}
	for _, role := range required {
		if role < 0 || role >= len(a.sockets) || a.sockets[role] == nil || a.sockets[role].closed.Load() {
			return false
		}
	}
	return true
}

// Caller holds the activity lock. The event ID includes its stage and deadline,
// so replacing a deadline also invalidates a callback already waiting on mu.
func (a *activityInstance) scheduleMissionDeadline(ctx context.Context, next *missionDeadline, rearm func(context.Context)) {
	if a.isRetired() || ctx.Err() != nil || next == nil {
		a.cancelMissionDeadline()
		return
	}
	if a.missionTimer != nil && a.missionTimerID == next.Event.ID {
		return
	}
	a.cancelMissionDeadline()
	a.armMissionDeadline(ctx, next, rearm, max(time.Duration(0), time.Until(time.UnixMilli(next.At))), missionDeadlineRetryInitial)
}

// A failed dispatch retains the same event identity. A failed publication
// retries its durable outbox through Dispatch's duplicate-event handling.
// A newer deadline or retired activity invalidates either retry via generation.
func (a *activityInstance) armMissionDeadline(ctx context.Context, next *missionDeadline, rearm func(context.Context), delay, retry time.Duration) {
	// Any participant's request can arm the shared deadline. Its connection
	// may close first; retirement, generation and RequiredStreams already bound
	// the timer, so it must not inherit that request's cancellation.
	ctx = context.WithoutCancel(ctx)
	a.missionTimerID = next.Event.ID
	a.missionTimerRequired = append([]int(nil), next.RequiredStreams...)
	generation := a.missionTimerGeneration
	a.missionTimer = time.AfterFunc(delay, func() {
		a.mu.Lock()
		defer a.mu.Unlock()
		if a.missionTimerGeneration != generation || a.missionTimerID != next.Event.ID {
			return
		}
		a.missionTimer, a.missionTimerID, a.missionTimerRequired = nil, "", nil
		if a.isRetired() || ctx.Err() != nil {
			return
		}
		if !a.hasRequiredDeadlineStreams(next.RequiredStreams) {
			return
		}
		now := time.Now().UnixMilli()
		if now < next.At {
			rearm(ctx)
			return
		}
		event := next.Event
		event.Data = maps.Clone(event.Data)
		if event.Data == nil {
			event.Data = make(map[string]any)
		}
		event.Data["atUnixMilli"] = now
		err := a.game.Dispatch(ctx, event)
		if err == nil {
			err = a.drain(ctx)
		}
		if err != nil {
			slog.Warn("Mission deadline delivery", "instance_id", a.instanceID(), "event", event.ID, "error", err)
			if a.missionTimerGeneration == generation && !a.isRetired() && ctx.Err() == nil && a.hasRequiredDeadlineStreams(next.RequiredStreams) {
				a.armMissionDeadline(ctx, next, rearm, retry, min(2*retry, missionDeadlineRetryMaximum))
			}
		}
	})
}

func (a *activityInstance) cancelMissionDeadline() {
	a.missionTimerGeneration++
	if a.missionTimer != nil {
		a.missionTimer.Stop()
	}
	a.missionTimer, a.missionTimerID, a.missionTimerRequired = nil, "", nil
}
