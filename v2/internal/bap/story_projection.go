package bap

import (
	"bufio"
	"context"
	"fmt"
	"log/slog"
	"os"
	"sync"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// Capture-backed serializers for the first Restoration transition. These are
// state rows, not a timed replay. Membership/ownership and client incidents are
// never replayed here. Replace opaque entity payloads as their codecs mature.
type storyProjectionRow struct{ role, frame, size int }

var storyObjectiveRows = map[string][]storyProjectionRow{
	"encounter.activate/dark_lunar_47":     {{1, 46527, 176}},
	"encounter.activate/dark_lunar_48":     {{1, 46551, 92}, {1, 46551, 49}, {1, 46561, 60}},
	"encounter.activate/dark_lunar_49":     {{1, 46565, 45}},
	"encounter.activate/dark_lunar_50":     {{1, 46578, 153}},
	"encounter.activate/dark_lunar_51":     {{1, 46811, 69}},
	"encounter.activate/dark_lunar_52":     {{1, 46890, 73}},
	"encounter.activate/dark_lunar_53":     {{1, 47116, 60}},
	"encounter.activate/dark_lunar_54":     {{1, 47190, 50}},
	"encounter.activate/dark_lunar_55":     {{1, 47451, 75}},
	"results.prepare/dark_within":          {{1, 51422, 123}, {1, 51422, 68}, {1, 51422, 42}, {1, 51456, 63}, {1, 51481, 29}},
	"results.present/dark_within":          {{1, 53386, 107}},
	"objective.complete/dark_hive":         {{1, 51261, 46}, {1, 51261, 397}, {1, 51261, 147}, {1, 51299, 45}},
	"objective.activate/dark_clear_hive":   {{1, 46827, 463}, {1, 46827, 555}},
	"objective.activate/dark_deploy_ghost": {{1, 46292, 366}, {1, 46312, 413}, {1, 46312, 766}},
	// The reference pairs Ghost completion with interaction/controller
	// changes and four initial Hive actor activations, before combat motion.
	"objective.activate/dark_enter_hive":     {{1, 46345, 1023}, {1, 46349, 100}, {1, 46365, 69}, {1, 46371, 100}, {1, 46378, 233}, {1, 46398, 85}, {1, 46409, 36}, {1, 46415, 78}, {1, 46419, 78}, {1, 46419, 414}, {1, 46423, 78}},
	"objective.activate/dark_reach_skywatch": {{1, 45091, 363}},
	"objective.complete/crash_site":          {{1, 2642, 365}, {2, 2644, 69}, {1, 2646, 686}, {1, 2652, 59}, {2, 2654, 47}},
	// Finish the named ship interaction object, then release its cage.
	// These native lifecycle rows follow the owned ship interaction evidence.
	"objective.activate/restoration_ship_scan_return": {{2, 2823, 84}, {1, 2832, 82}},
	"objective.activate/access_cosmodrome_network":    {{1, 2840, 343}, {1, 2840, 750}, {2, 2843, 69}, {2, 2851, 51}},
	"objective.complete/restoration_ship_scan":        {{2, 2873, 84}},
}
var storyProjectionCache struct {
	sync.Once
	rows  map[storyProjectionRow]SelectedAccountResponse
	extra map[storyProjectionRow][]SelectedAccountResponse
	err   error
}

func loadStoryProjection() (map[storyProjectionRow]SelectedAccountResponse, error) {
	storyProjectionCache.Do(func() {
		rows := make(map[storyProjectionRow]SelectedAccountResponse)
		storyProjectionCache.rows = rows
		storyProjectionCache.extra = make(map[storyProjectionRow][]SelectedAccountResponse)
		wanted := make(map[storyProjectionRow]bool)
		for _, list := range storyObjectiveRows {
			for _, key := range list {
				wanted[key] = true
			}
		}
		path, err := resolveRepoRelativePath(restorationFixtureSource)
		if err != nil {
			storyProjectionCache.err = err
			return
		}
		f, err := os.Open(path)
		if err != nil {
			storyProjectionCache.err = err
			return
		}
		defer f.Close()
		scanner := bufio.NewScanner(f)
		scanner.Buffer(make([]byte, 4096), 4<<20)
		connection := -1
		for scanner.Scan() {
			frame, err := parseFixtureFrame(scanner.Bytes())
			if err != nil {
				storyProjectionCache.err = err
				return
			}
			if frame.Kind == "bap_connection" {
				connection++
				continue
			}
			if frame.ID != int(MsgSelectedAccountResp) {
				continue
			}
			response, err := ParseSelectedAccountResponse(frame.Payload)
			if err != nil {
				storyProjectionCache.err = err
				return
			}
			if response.RowKind != SASensorAuthUpdate {
				continue
			}
			frameConnection := connection
			if frame.HasConnIndex {
				frameConnection = frame.ConnIndex
			}
			role := frameConnection - 1 // Restoration's primary is connection 2.
			if frameConnection >= 9 && frameConnection <= 11 {
				role = frameConnection - 8 // Dark Within primary/world/public host.
			}
			if frameConnection >= 13 && frameConnection <= 16 {
				role = frameConnection - 12
			}
			key := storyProjectionRow{role, frame.FrameOrder, len(response.Body)}
			if wanted[key] {
				if _, exists := rows[key]; exists {
					storyProjectionCache.extra[key] = append(storyProjectionCache.extra[key], response)
				} else {
					rows[key] = response
				}
			}
		}
		if err := scanner.Err(); err != nil {
			storyProjectionCache.err = err
			return
		}
		for key := range wanted {
			if _, ok := rows[key]; !ok {
				storyProjectionCache.err = fmt.Errorf("missing story state row %+v", key)
				return
			}
		}
	})
	return storyProjectionCache.rows, storyProjectionCache.err
}

// Caller serializes activity events with activityInstance.mu. Context/epoch/
// sequence come from the live role stream, and all peer identities are rebased.
func (a *activityInstance) project(ctx context.Context, c game.Command) error {
	if a.kind == "devils-lair" {
		return a.projectDevilsLair(ctx, c)
	}
	defs, ok := storyObjectiveRows[c.Type+"/"+c.Objective]
	if !ok {
		return fmt.Errorf("unsupported mission command %s/%s", c.Type, c.Objective)
	}
	return a.projectStoryRows(ctx, c, defs, nil)
}

func (a *activityInstance) projectStoryRows(ctx context.Context, c game.Command, defs []storyProjectionRow, transform func(storyProjectionRow, []byte) ([]byte, error)) error {
	rows, err := loadStoryProjection()
	if err != nil {
		return err
	}
	return a.projectPreparedStoryRows(ctx, c, defs, transform, rows, storyProjectionCache.extra)
}

func (a *activityInstance) projectPreparedStoryRows(ctx context.Context, c game.Command, defs []storyProjectionRow, transform func(storyProjectionRow, []byte) ([]byte, error), rows map[storyProjectionRow]SelectedAccountResponse, extra map[storyProjectionRow][]SelectedAccountResponse) error {
	var err error
	for _, key := range defs {
		target := a.sockets[key.role-1]
		if target == nil || target.closed.Load() {
			return fmt.Errorf("mission role %d unavailable", key.role)
		}
		target.mu.Lock()
		ready := len(target.selectedAccountLiveSetup) > 0
		target.mu.Unlock()
		if !ready {
			return fmt.Errorf("mission role %d has not joined", key.role)
		}
	}
	// Validate the entire command before consuming stream clocks or sending a
	// prefix. A deterministic error in a later row must not cause that prefix
	// to be replayed on every outbox retry. Keep final-clock rebasing below.
	type preparedEffect struct {
		target        *Session
		captured      SelectedAccountResponse
		response      SelectedAccountResponse
		capturedClock uint32
	}
	var prepared []preparedEffect
	for _, key := range defs {
		target := a.sockets[key.role-1]
		capturedRows := append([]SelectedAccountResponse{rows[key]}, extra[key]...)
		for _, captured := range capturedRows {
			response := captured
			response.Body = append([]byte(nil), captured.Body...)
			if a.kind == "dark-within" || a.kind == "warmind" || a.kind == "restoration" || a.kind == "devils-lair" {
				// Player statistics, elapsed time and rewards belong to this live
				// instance. Capture-backed encounter effects must not restore the
				// reference player's counters over generated updates.
				response.Body, _, err = filterSensorRecords(response.Body, keepLiveMissionEffect)
				if err != nil {
					return fmt.Errorf("filter mission effect frame %d: %w", key.frame, err)
				}
			}
			if transform != nil {
				response.Body, err = transform(key, response.Body)
				if err != nil {
					return err
				}
			}
			var capturedClock uint32
			if a.kind == "restoration" || a.kind == "warmind" || a.kind == "devils-lair" {
				if len(response.Body) < 6 || response.Body[1]&0x80 != 0 {
					return fmt.Errorf("mission effect has unsupported sensor clock header")
				}
				capturedClock = uint32(readMSBUintBits(response.Body, 9, 32))
				// Source clock equals the temporary outgoing clock here, so
				// validation preserves every valid source bit.
				if _, err := rebaseMissionSequenceEffects(a.kind, response.Body, capturedClock); err != nil {
					return fmt.Errorf("preflight mission effect frame %d: %w", key.frame, err)
				}
			}
			prepared = append(prepared, preparedEffect{target, captured, response, capturedClock})
		}
	}
	for _, effect := range prepared {
		target, response := effect.target, effect.response
		target.mu.Lock()
		response.ServiceToken = target.serviceToken
		target.mu.Unlock()
		// Generated rows have no captured token. Replacing eight zero bytes
		// would corrupt legitimate empty arrays and constructor fields.
		if selectedAccountTokensCanRewrite(effect.captured.ServiceToken[:], response.ServiceToken[:]) {
			response.Body = rewriteSelectedAccountTokenBytes(response.Body, effect.captured.ServiceToken[:], response.ServiceToken[:])
		}
		responses := target.rewriteRestorationSharedState(target.rewriteSelectedAccountResponsesWithSetup([]SelectedAccountResponse{response}))
		target.mu.Lock()
		preserveStoryActivationClock(target.restorationWire(), responses[0].Body)
		responses[0] = target.restorationWire().sensorResponse(response.ServiceToken, responses[0].Body)
		target.mu.Unlock()
		responses[0].Body, err = rebaseMissionSequenceEffects(a.kind, responses[0].Body, effect.capturedClock)
		if err != nil {
			return err
		}
		if err := target.sendSelectedAccountResponsesAndWait(ctx, responses); err != nil {
			return err
		}
	}
	slog.Info("mission command delivered", "instance_id", a.id, "command_id", c.ID, "type", c.Type, "objective", c.Objective)
	return nil
}

func keepLiveMissionEffect(key StorySensorKey) bool {
	return key.Key != 0x4786c0e0 || (key.Variant != 15 && key.Variant != 17)
}

// Opaque capture-backed records can contain activation frames in the S05 clock
// domain. Keep their original outer frame as a lower bound, as in Guardian's
// effect/admission serializers. Generated counters do not need this repair.
// This preserves ordering; it does not claim to rebase every embedded clock.
func preserveStoryActivationClock(stream *towerBubbleState, body []byte) {
	if len(body) < 6 || body[1]&0x80 != 0 {
		return
	}
	now := time.Now()
	stream.advanceSensorClock(now)
	captured := uint32(readMSBUintBits(body, 9, 32))
	if captured > stream.sensorSequence {
		stream.sensorSequence = captured - 1
		stream.sensorClockAt = now
		stream.sensorClockFrame = stream.sensorSequence
	}
	if stream.sensorClockAt.IsZero() {
		stream.sensorClockAt = now
		stream.sensorClockFrame = stream.sensorSequence
	}
}
