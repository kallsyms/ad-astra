package bap

import (
	"context"
	"fmt"
	"log/slog"
	"math"
	"strconv"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// Four retail mission starts independently separate their Playing-origin
// controllers and landing speech by 25 native ticks. Their original S02 gives
// 100ms/tick. This opt-in preserves that empirical interval; it does not recover
// the original retail script or postpone gameplay/objective setup.
type missionStartupPresentationPolicy struct {
	AfterPlayingTicks uint32
	InitialCommands   []storySensorCommand
	Commands          []storySensorCommand
}

func (a *activityInstance) ownsStartupPresentationTimer() bool {
	g := a.missionGroup()
	if g == nil {
		return true
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.host == a
}

func (a *activityInstance) armStartupPresentation(ctx context.Context, session *Session, core *selectedAccountCore) error {
	if !a.ownsStartupPresentationTimer() {
		return nil
	}
	adapter := a.activityAdapter()
	if adapter == nil || adapter.StartupPresentation == nil || a.game == nil {
		return nil
	}
	if a.game.Snapshot().State["startupPresentation"] != nil {
		return nil
	}
	policy := adapter.StartupPresentation
	session.mu.Lock()
	wire := session.restorationWire()
	clock, world := core.publicationGameplayClock()
	if session.selectedCore != core || wire.current == nil || !clock.started || clock.stopped || clock.worldID != world ||
		core.World.TickIntervalMilliseconds != float32(sensorClockTick/time.Millisecond) || policy.AfterPlayingTicks == 0 || len(policy.Commands) == 0 {
		session.mu.Unlock()
		return fmt.Errorf("startup presentation lacks its qualified Playing world")
	}
	target := uint64(clock.origin) + uint64(policy.AfterPlayingTicks)
	anchor := wire.sensorClock()
	if target > math.MaxInt32 || anchor.At.IsZero() {
		session.mu.Unlock()
		return fmt.Errorf("startup presentation has no bounded native clock origin")
	}
	// The sensor clock's time/frame anchor is separate from its publication
	// floor. Other startup packets cannot add an arbitrary delay to this age.
	due := anchor.At.Add(time.Duration(int64(target)-int64(anchor.Frame)) * sensorClockTick)
	deadline := due.UnixMilli()
	if !due.Equal(time.UnixMilli(deadline)) {
		deadline++ // A durable millisecond deadline must not wake before its native tick.
	}
	core.PhaseScenes.observeCurrent(*wire.current)
	data := map[string]any{"deadline": deadline, "targetTick": target, "sceneIndex": wire.current.Index,
		"nativeEpoch": wire.sensorEpoch, "occurrence": core.PhaseScenes.occurrence, "seed": fmt.Sprintf("%016x", core.MissionSeed)}
	session.mu.Unlock()
	return a.game.Dispatch(ctx, game.Event{ID: "startup-presentation/armed", Type: "mission.startup.presentation.armed", Data: data})
}

type missionStartupPresentationProof struct {
	scene                  int32
	seed                   uint64
	epoch                  byte
	occurrence             uint64
	issuedObservationEpoch float64
}

func (a *activityInstance) startupPresentationProof(command game.Command, state map[string]any) (*missionStartupPresentationProof, error) {
	if command.Type != "encounter.activate" || command.Objective != "presentation/startup-landing" {
		return nil, nil
	}
	adapter := a.activityAdapter()
	if adapter == nil || adapter.StartupPresentation == nil {
		return nil, fmt.Errorf("startup presentation has no registered policy")
	}
	pending, _ := state["startupPresentation"].(map[string]any)
	integer := func(name string, maximum float64) (uint64, bool) {
		value, ok := pending[name].(float64)
		return uint64(value), ok && value >= 0 && value <= maximum && math.Trunc(value) == value
	}
	index, indexOK := integer("sceneIndex", math.MaxInt32)
	epoch, epochOK := integer("nativeEpoch", math.MaxUint8)
	occurrence, occurrenceOK := integer("occurrence", 9007199254740991)
	issuedObservation, issuedObservationOK := integer("issuedObservationEpoch", 9007199254740991)
	seedText, _ := pending["seed"].(string)
	seed, seedErr := strconv.ParseUint(seedText, 16, 64)
	if !indexOK || !epochOK || !occurrenceOK || !issuedObservationOK || seedErr != nil || pending["status"] != "issued" {
		return nil, fmt.Errorf("startup presentation lacks its original admitted native source")
	}
	return &missionStartupPresentationProof{scene: int32(index), seed: seed, epoch: byte(epoch), occurrence: occurrence,
		issuedObservationEpoch: float64(issuedObservation)}, nil
}

func (a *activityInstance) projectStartupPresentation(ctx context.Context, command game.Command, state map[string]any, policy *missionStartupPresentationPolicy) error {
	pending, _ := state["startupPresentation"].(map[string]any)
	index, ok := pending["sceneIndex"].(float64)
	if !ok || index < 0 || index > math.MaxInt32 || math.Trunc(index) != index {
		return fmt.Errorf("startup presentation has no durable source scene")
	}
	source, err := readMissionPresentationSource(state, command.Objective)
	if err != nil {
		return err
	}
	scenes := []authoredStrikeScene{{ID: source.scene, Index: int32(index)}}
	if handled, err := a.preflightMissionPresentation(command, state, scenes); handled || err != nil {
		return err
	}
	return a.projectMissionPresentationCommands(ctx, command, state, policy.Commands, scenes)
}

func (a *activityInstance) cancelStartupPresentationTimer() {
	a.startupPresentationGeneration++
	if a.startupPresentationTimer != nil {
		a.startupPresentationTimer.Stop()
	}
	a.startupPresentationTimer = nil
	a.startupPresentationRetryAt = time.Time{}
}

// Like missionDeadline, this timer is only a wakeup for durable state/outbox.
// It has its own slot so an optional landing cannot replace a gameplay timer.
// Caller holds the activity lock. A reconnect rearms the same deadline/intent.
func (a *activityInstance) scheduleStartupPresentation(ctx context.Context) {
	if !a.ownsStartupPresentationTimer() {
		a.cancelStartupPresentationTimer()
		return
	}
	adapter := a.activityAdapter()
	if a.isRetired() || ctx.Err() != nil || a.game == nil || adapter == nil || adapter.StartupPresentation == nil ||
		a.sockets[0] == nil || a.sockets[0].closed.Load() {
		a.cancelStartupPresentationTimer()
		return
	}
	snapshot := a.game.Snapshot()
	state := snapshot.State
	pending, _ := state["startupPresentation"].(map[string]any)
	deadline, valid := pending["deadline"].(float64)
	retry := false
	if pending["status"] == "issued" {
		for _, command := range snapshot.Pending {
			if command.Type == "encounter.activate" && command.Objective == "presentation/startup-landing" {
				retry = true
			}
		}
	}
	if !valid || pending["status"] != "pending" && !retry {
		a.cancelStartupPresentationTimer()
		return
	}
	if a.startupPresentationTimer != nil {
		return
	}
	ctx = context.WithoutCancel(ctx)
	generation := a.startupPresentationGeneration
	delay := max(time.Duration(0), time.Until(time.UnixMilli(int64(deadline))))
	if retry {
		delay = missionDeadlineRetryInitial
	}
	delay = max(delay, time.Until(a.startupPresentationRetryAt))
	a.startupPresentationTimer = time.AfterFunc(delay, func() {
		a.mu.Lock()
		defer a.mu.Unlock()
		if a.startupPresentationGeneration != generation || a.isRetired() {
			return
		}
		a.startupPresentationTimer = nil
		if !a.ownsStartupPresentationTimer() {
			return
		}
		primary := a.sockets[0]
		if primary == nil || primary.closed.Load() {
			return // Ordinary readmission/drain rearms this retained demand.
		}
		state := a.game.Snapshot().State
		pending, _ := state["startupPresentation"].(map[string]any)
		if pending["deadline"] != deadline || pending["status"] != "pending" && pending["status"] != "issued" {
			return
		}
		if pending["status"] == "issued" {
			if err := a.drain(ctx); err != nil {
				if !a.isRetired() && a.sockets[0] != nil && !a.sockets[0].closed.Load() {
					a.startupPresentationRetryAt = time.Now().Add(missionDeadlineRetryInitial)
					a.scheduleStartupPresentation(ctx)
				}
			}
			return
		}
		primary.mu.Lock()
		core, wire := primary.selectedCore, primary.restorationWire()
		if core == nil || wire.current == nil || wire.current.Index < 0 {
			primary.mu.Unlock()
			return
		}
		cancelled := pending["sceneIndex"] != float64(wire.current.Index) || pending["nativeEpoch"] != float64(wire.sensorEpoch) ||
			pending["occurrence"] != float64(core.PhaseScenes.occurrence) || pending["seed"] != fmt.Sprintf("%016x", core.MissionSeed)
		ready := missionPresentationPlayerReady(primary, core, wire)
		primary.mu.Unlock()
		if !cancelled && (!ready || state["scene"] == "" || state["scene"] == nil) {
			return // A missing source proof is pending, never evidence of crossing.
		}
		data := map[string]any{"deadline": deadline, "atUnixMilli": time.Now().UnixMilli(), "cancelled": cancelled}
		event := game.Event{ID: fmt.Sprintf("startup-presentation/elapsed/%.0f", deadline), Type: "mission.startup.presentation.elapsed", Data: data}
		// Coordinator migration also occurs under group.mu outside the event
		// lock. Keep ownership stable through the durable elapsed commit; never
		// hold this lock while draining or acquiring a participant's Session.mu.
		g := a.missionGroup()
		if g != nil {
			g.mu.Lock()
			if g.host != a {
				g.mu.Unlock()
				return
			}
		}
		err := a.game.Dispatch(ctx, event)
		if g != nil {
			g.mu.Unlock()
		}
		if err == nil {
			err = a.drain(ctx)
		}
		if err != nil {
			slog.Warn("Startup presentation delivery", "instance_id", a.instanceID(), "error", err)
			// Failed publication remains in the durable outbox and is retried
			// independently of gameplay deadlines or further client input.
			if !a.isRetired() && a.sockets[0] != nil && !a.sockets[0].closed.Load() {
				a.startupPresentationRetryAt = time.Now().Add(missionDeadlineRetryInitial)
				a.scheduleStartupPresentation(ctx)
			}
		}
	})
}
