package bap

import (
	"bufio"
	"context"
	"fmt"
	"log/slog"
	"os"
	"sync"

	"github.com/kallsyms/d1-server/v2/internal/game"
)

// Capture-backed serializers for the first Restoration transition. These are
// state rows, not a timed replay. Membership/ownership and client incidents are
// never replayed here. Replace opaque entity payloads as their codecs mature.
type storyProjectionRow struct{ role, frame, size int }

var storyObjectiveRows = map[string][]storyProjectionRow{
	"objective.complete/crash_site":                {{1, 2642, 365}, {2, 2644, 69}, {1, 2646, 686}, {1, 2652, 59}},
	"objective.activate/access_cosmodrome_network": {{1, 2840, 343}, {1, 2840, 750}},
}
var storyProjectionCache struct {
	sync.Once
	rows map[storyProjectionRow]SelectedAccountResponse
	err  error
}

func loadStoryProjection() (map[storyProjectionRow]SelectedAccountResponse, error) {
	storyProjectionCache.Do(func() {
		rows := make(map[storyProjectionRow]SelectedAccountResponse)
		storyProjectionCache.rows = rows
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
			key := storyProjectionRow{connection - 1, frame.FrameOrder, len(response.Body)}
			if wanted[key] {
				rows[key] = response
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
	defs, ok := storyObjectiveRows[c.Type+"/"+c.Objective]
	if !ok {
		return fmt.Errorf("unsupported mission command %s/%s", c.Type, c.Objective)
	}
	rows, err := loadStoryProjection()
	if err != nil {
		return err
	}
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
	for _, key := range defs {
		target := a.sockets[key.role-1]
		captured := rows[key]
		response := captured
		response.Body = append([]byte(nil), captured.Body...)
		target.mu.Lock()
		response.ServiceToken = target.serviceToken
		target.mu.Unlock()
		response.Body = rewriteSelectedAccountTokenBytes(response.Body, captured.ServiceToken[:], response.ServiceToken[:])
		responses := target.rewriteRestorationSharedState(target.rewriteSelectedAccountResponsesWithSetup([]SelectedAccountResponse{response}))
		target.mu.Lock()
		responses[0] = target.restorationWire().sensorResponse(response.ServiceToken, responses[0].Body)
		target.mu.Unlock()
		if err := target.sendSelectedAccountResponsesAndWait(ctx, responses); err != nil {
			return err
		}
	}
	slog.Info("mission command delivered", "instance_id", a.id, "command_id", c.ID, "type", c.Type, "objective", c.Objective)
	return nil
}
