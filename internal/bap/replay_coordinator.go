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
	activityStarted            bool
	activityLaunchMainState    *bapConnState
	demoVaultMain              *coordinatedBAPConnection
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

type coordinatedBAPConnection struct {
	server *Server
	conn   net.Conn
	remote string
	state  *bapConnState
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
	c.activityStarted = false
	c.activityLaunchMainState = state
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
	}
	if c.activityLaunchMainState == state {
		c.activityLaunchMainState = nil
		c.activityStarted = false
		c.activitySawSmallSelected0B = false
		c.activityObserved = false
	}
	c.mu.Unlock()
}

func (c *ReplayCoordinator) markActivityReplayStartedForRootRewrite() {
	if c == nil {
		return
	}
	c.mu.Lock()
	if c.activityLaunchMainState != nil {
		c.activityStarted = true
	}
	c.mu.Unlock()
}

func (c *ReplayCoordinator) activityReplayStartedForRootRewrite(state *bapConnState) bool {
	if c == nil || state == nil {
		return false
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.activityStarted && c.activityLaunchMainState == state
}

func (c *ReplayCoordinator) registerDemoVaultMainConnection(server *Server, conn net.Conn, remote string, state *bapConnState) {
	if c == nil || state == nil {
		return
	}
	c.mu.Lock()
	replaced := c.demoVaultMain != nil && c.demoVaultMain.state != state
	c.demoVaultMain = &coordinatedBAPConnection{
		server: server,
		conn:   conn,
		remote: remote,
		state:  state,
	}
	c.mu.Unlock()
	slog.Info("bap demo vault main connection registered",
		"remote", remote,
		"replaced_pending", replaced,
	)
}

func (c *ReplayCoordinator) clearDemoVaultMainConnectionForState(state *bapConnState) {
	if c == nil || state == nil {
		return
	}
	c.mu.Lock()
	if c.demoVaultMain != nil && c.demoVaultMain.state == state {
		c.demoVaultMain = nil
	}
	c.mu.Unlock()
}

func (c *ReplayCoordinator) demoVaultMainConnection() *coordinatedBAPConnection {
	if c == nil {
		return nil
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.demoVaultMain == nil {
		return nil
	}
	return &coordinatedBAPConnection{
		server: c.demoVaultMain.server,
		conn:   c.demoVaultMain.conn,
		remote: c.demoVaultMain.remote,
		state:  c.demoVaultMain.state,
	}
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
	if c.activityLaunchMainState != nil {
		c.activityStarted = true
	}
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
