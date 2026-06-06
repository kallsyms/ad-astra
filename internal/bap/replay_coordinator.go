package bap

import (
	"log/slog"
	"net"
	"sync"
)

// ReplayCoordinator shares replay ordering state between the main BAP
// connection and the activity BAP connection. cmd/d1-server creates one
// coordinator and passes it to every BAP listener.
type ReplayCoordinator struct {
	mu sync.Mutex

	endpointLaunchTail         *coordinatedEndpointLaunchTail
	activitySawSmallSelected0B bool
	activityObserved           bool
	activityConnectionHeads    map[string]int
}

// NewReplayCoordinator returns a cross-connection coordinator for capture
// replay ordering.
func NewReplayCoordinator() *ReplayCoordinator {
	return &ReplayCoordinator{}
}

type coordinatedEndpointLaunchTail struct {
	server *Server
	conn   net.Conn
	remote string
	state  *bapConnState
	frames []capturedBAPFrame
}

func (c *ReplayCoordinator) registerEndpointLaunchTail(server *Server, conn net.Conn, remote string, state *bapConnState, frames []capturedBAPFrame) {
	if c == nil || len(frames) == 0 {
		return
	}

	c.mu.Lock()
	replaced := c.endpointLaunchTail != nil
	c.endpointLaunchTail = &coordinatedEndpointLaunchTail{
		server: server,
		conn:   conn,
		remote: remote,
		state:  state,
		frames: cloneCapturedBAPFrames(frames),
	}
	c.activitySawSmallSelected0B = false
	c.activityObserved = false
	c.mu.Unlock()

	slog.Info("bap capture replay coordinated endpoint launch tail registered",
		"remote", remote,
		"frame_count", len(frames),
		"replaced_pending", replaced,
	)
}

func (c *ReplayCoordinator) clearEndpointLaunchTailForState(state *bapConnState) {
	if c == nil || state == nil {
		return
	}
	c.mu.Lock()
	if c.endpointLaunchTail != nil && c.endpointLaunchTail.state == state {
		c.endpointLaunchTail = nil
		c.activitySawSmallSelected0B = false
		c.activityObserved = false
	}
	c.mu.Unlock()
}

func (c *ReplayCoordinator) resetActivityConnectionSelection() {
	if c == nil {
		return
	}
	c.mu.Lock()
	reset := len(c.activityConnectionHeads) > 0
	c.activityConnectionHeads = nil
	c.mu.Unlock()
	if reset {
		slog.Info("bap capture replay reset next activity connection selection")
	}
}

func (c *ReplayCoordinator) selectNextActivityConnectionIndex(connections []capturedBAPConnection, port string) (int, int, bool) {
	if c == nil {
		return -1, 0, false
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	if c.activityConnectionHeads == nil {
		c.activityConnectionHeads = make(map[string]int)
	}
	occurrence := c.activityConnectionHeads[port]
	selected, ok := capturedConnectionIndexForServerPortOccurrence(connections, port, occurrence)
	exhausted := false
	if !ok && occurrence > 0 {
		selected, ok = capturedConnectionIndexForServerPortOccurrence(connections, port, -1)
		exhausted = ok
	}
	if !ok {
		return -1, occurrence, false
	}
	c.activityConnectionHeads[port] = occurrence + 1

	slog.Info("bap capture replay selected next activity connection",
		"server_port", port,
		"occurrence", occurrence,
		"selected_connection_index", selected,
		"exhausted", exhausted,
	)
	return selected, occurrence, true
}

func (c *ReplayCoordinator) takeEndpointLaunchTailForActivityFrame(frame capturedBAPFrame, payload []byte) *coordinatedEndpointLaunchTail {
	if c == nil || frame.id != 0x09 {
		return nil
	}

	kind, ok := capturedSelectedAccountResponseKind(payload)
	if !ok {
		return nil
	}
	body, bodyOK := capturedSelectedAccountResponseBody(payload, kind)
	smallSelected0B := kind == 0x0b && bodyOK && len(body) <= 64

	c.mu.Lock()
	defer c.mu.Unlock()

	c.activityObserved = true
	if smallSelected0B {
		c.activitySawSmallSelected0B = true
	}
	if c.endpointLaunchTail == nil {
		return nil
	}

	release := c.activitySawSmallSelected0B && kind == 0x02
	// Fallback inside the same retail activity burst: if we somehow miss the
	// post-0x0b 0x02 marker, release before the next client 0x30 by the 0x12 row.
	release = release || (c.activitySawSmallSelected0B && kind == 0x12)
	if !release {
		return nil
	}

	pending := c.endpointLaunchTail
	c.endpointLaunchTail = nil
	c.activitySawSmallSelected0B = false
	c.activityObserved = false
	return pending
}

func (c *ReplayCoordinator) takeEndpointLaunchTailForMainPoll(state *bapConnState, clientID uint16, payload []byte) *coordinatedEndpointLaunchTail {
	if c == nil || state == nil {
		return nil
	}
	release := false
	if clientID == 0x2a && capturedTwoARequestSubtype(payload) == 0x03 {
		release = true
	}
	if clientID == 0x0a && capturedZeroAToken(payload) == 0x02be {
		release = true
	}
	if !release {
		return nil
	}

	c.mu.Lock()
	defer c.mu.Unlock()
	if c.endpointLaunchTail == nil || c.endpointLaunchTail.state != state {
		return nil
	}
	if c.activityObserved {
		return nil
	}
	pending := c.endpointLaunchTail
	c.endpointLaunchTail = nil
	c.activitySawSmallSelected0B = false
	c.activityObserved = false
	return pending
}

func cloneCapturedBAPFrames(frames []capturedBAPFrame) []capturedBAPFrame {
	out := make([]capturedBAPFrame, len(frames))
	for i, frame := range frames {
		out[i] = frame
		out[i].payload = append([]byte(nil), frame.payload...)
		out[i].resource = nil
		out[i].selectedAccountCapturedRequest = append([]byte(nil), frame.selectedAccountCapturedRequest...)
		out[i].selectedAccountLiveRequest = append([]byte(nil), frame.selectedAccountLiveRequest...)
	}
	return out
}
