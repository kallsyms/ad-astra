package bap

// Native Cosmodrome Patrol startup, July 30 hardware capture streams 10/11.
// Initial admission and the shared first Mothyards handoff are supported.
// Unknown gameplay does not replay captured rewards or objectives.
import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
)

const patrolSteppesLocator = "Thu_07302026_223912_301796@x64@tiger.service@N15C04VM0431"

func init() {
	for name, d := range map[string]selectedAccountBurstDef{
		"patrol-setup":              {conn: 10, frameOrder: 13479, context: 3},
		"patrol-heartbeat-1":        {conn: 10, frameOrder: 13493, context: 5},
		"patrol-heartbeat-2":        {conn: 10, frameOrder: 13496, context: 7},
		"patrol-ready":              {conn: 10, frameOrder: 13534, context: 8},
		"patrol-prepare":            {conn: 10, frameOrder: 13568, context: 15},
		"patrol-empty-peer":         {conn: 10, frameOrder: 13576, context: 17},
		"patrol-wait":               {conn: 10, frameOrder: 13599, context: 23},
		"patrol-peer":               {conn: 10, frameOrder: 13616, context: 25},
		"patrol-member-7":           {conn: 10, frameOrder: 13629, context: 27},
		"patrol-commit":             {conn: 10, frameOrder: 13660, context: 32},
		"patrol-player-ready":       {conn: 10, frameOrder: 13739, context: 35},
		"patrol-world-setup":        {conn: 11, frameOrder: 13637, context: 3},
		"patrol-world-commit":       {conn: 11, frameOrder: 13656, context: 10},
		"patrol-world-member-3":     {conn: 11, frameOrder: 13696, context: 11},
		"patrol-world-sense-ready":  {conn: 11, frameOrder: 13740, context: 15},
		"patrol-world-player-ready": {conn: 11, frameOrder: 13756, context: 21},
	} {
		d.name, d.source = name, marsExclusionFixtureSource
		selectedAccountFixtureDefs[name] = d
	}
}
func (s *Session) patrolProfileActive() bool {
	a := s.missionInstance()
	return s.role == "activity" && a != nil && a.kind == "cosmodrome-patrol"
}
func (s *Session) bindPatrolProfile() (bool, error) {
	if s.role != "activity" {
		return false, nil
	}
	if s.patrolProfileActive() {
		return true, nil
	}
	s.mu.Lock()
	bound := s.restorationProfileBound
	s.mu.Unlock()
	if bound || s.server == nil || s.server.Registry == nil {
		return false, nil
	}
	selected := false
	for _, m := range s.server.Registry.sessionsForRole("main") {
		if !s.matchesActivityAccount(m) {
			continue
		}
		if a := m.missionInstance(); a != nil && a.kind == "cosmodrome-patrol" {
			selected = true
		}
	}
	if !selected {
		return false, nil
	}
	a, n, err := s.attachStoryInstance()
	if err != nil {
		return true, err
	}
	if a == nil || a.kind != "cosmodrome-patrol" {
		return true, fmt.Errorf("patrol admission has no matching launch")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.restorationProfileBound = true
	s.restorationSelected = false
	if n > 1 {
		binary.BigEndian.PutUint32(s.serviceToken[4:], binary.BigEndian.Uint32(s.serviceToken[4:])+uint32(n))
	}
	return true, nil
}

func patrolReference(r *worldReference) bool {
	return r != nil && r.Ordinal == 56 && r.Index == 56 && r.Hash == 0x811c9dc5 && r.Kind == 1
}

func (s *Session) patrolPhase(req SelectedAccountRequest, ordinal int) (string, string) {
	data := req.Marshal()[21:]
	world := s.restorationSocket == 2
	setup := "patrol-setup"
	if world {
		setup = "patrol-world-setup"
	}
	if req.Kind == SAJoinRequest && ordinal == 1 {
		return setup, ""
	}
	if world {
		switch req.Kind {
		case SAClientAuthoritativeDataUpdate:
			d, ok := decodeWorldAuthority(data)
			if ok && patrolReference(d.Current) && d.Current.Peer != nil && d.Current.Peer.Role == 2 && d.State != nil && *d.State == 0 {
				return "patrol-world-commit", setup
			}
		case SAMembershipAcknowledgement:
			if bytes.Equal(data, []byte{0, 0, 0, 3}) {
				return "patrol-world-member-3", "patrol-world-commit"
			}
		case SAKind06:
			// Recognize the captured initial-batch shape. The final readiness
			// fallback below also handles differently coalesced sensor reports.
			if len(req.Body) == 312 && restorationSenseKey(data, 0xd7f68da0, 1, 25) {
				return "patrol-world-sense-ready", "patrol-world-member-3"
			}
			if len(req.Body) == 19 && restorationSenseKey(data, 0xd7f68da0, 1, 46) {
				return "patrol-world-player-ready", "patrol-world-sense-ready"
			}
		}
		return "", ""
	}
	switch req.Kind {
	case SASendClientHeartbeat:
		if ordinal == 1 {
			return "patrol-heartbeat-1", setup
		}
		if ordinal == 2 {
			return "patrol-heartbeat-2", "patrol-heartbeat-1"
		}
	case SAMembershipAcknowledgement:
		if bytes.Equal(data, []byte{0, 0, 0, 7}) {
			return "patrol-member-7", "patrol-peer"
		}
	case SAKind06:
		if len(req.Body) == 43 && restorationSenseKey(data, 0x4786c0e0, 12, 5) {
			return "patrol-player-ready", "patrol-commit"
		}
	case SAClientAuthoritativeDataUpdate:
		d, ok := decodeWorldAuthority(data)
		if !ok {
			return "", ""
		}
		if len(d.Identity) == 1 && d.Identity[3] != 0 && d.Current == nil && d.Requested == nil {
			return "patrol-ready", "patrol-heartbeat-2"
		}
		if patrolReference(d.Requested) {
			p := d.Requested.Peer
			if p == nil && d.State != nil && *d.State == 2 {
				return "patrol-prepare", "patrol-ready"
			}
			if p != nil && p.Role == 1 && len(p.Record) == 0 {
				return "patrol-empty-peer", "patrol-prepare"
			}
			if p != nil && p.Role == 1 && len(p.Record) == 78 {
				return "patrol-peer", "patrol-wait"
			}
		}
		if len(data) == 2 && bytes.Equal(data, []byte{0xa1, 0x80}) {
			return "patrol-wait", "patrol-empty-peer"
		}
		if patrolReference(d.Current) && d.Current.Peer != nil && d.Current.Peer.Role == 2 && d.State != nil && *d.State == 0 {
			return "patrol-commit", "patrol-member-7"
		}
	}
	return "", ""
}

func (s *Session) handlePatrolSelectedAccount(ctx context.Context, plain Plaintext, req SelectedAccountRequest, ordinal int) error {
	a := s.missionInstance()
	if a == nil {
		return fmt.Errorf("patrol input without launch")
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.retired {
		return nil
	}
	if err := s.handlePatrolBountyIncident(ctx, a, req); err != nil {
		return err
	}
	if req.Kind == SAClientAuthoritativeDataUpdate {
		s.noteSelectedAccountClientPeerRecord(plain.Payload)
	}
	if req.Kind == SAActivityClientKeepaliveRequest && len(req.Body) == 1 {
		if err := s.sendPatrolSensorProbe(ctx, req); err != nil {
			return err
		}
		s.mu.Lock()
		ready := len(s.selectedAccountLiveSetup) > 0
		var responses []SelectedAccountResponse
		if ready {
			responses = []SelectedAccountResponse{s.restorationWire().sensorResponse(req.ServiceToken, newSelectedAccountMinimalStatusResponse(req).Body)}
		}
		s.mu.Unlock()
		if ready {
			return s.sendSelectedAccountResponsesAndWait(ctx, responses)
		}
		return nil
	}
	if handled, err := s.handleMothyardsHandoff(ctx, req, ordinal, plain.Context); handled || err != nil {
		return err
	}
	publicPhase := s.mothyardsPreparation(req)
	if publicPhase == "" {
		publicPhase = s.mothyardsContinuation(req, ordinal)
	}
	if publicPhase != "" {
		return s.sendRestorationSelectedPhase(ctx, plain, req, ordinal, publicPhase)
	}
	name, prereq := s.patrolPhase(req, ordinal)
	if name == "" {
		s.traceSelectedAccountResolution(req, ordinal, plain.Context, "patrol_unhandled_or_silent", nil, nil)
		return nil
	}
	// Initial sensor records are coalesced differently between clients. The
	// observed final readiness record (index 46) also proves the earlier
	// bootstrap stage has been reached, even when index 25 was not first in
	// its packet. Flush that pending stage before the final readiness reply.
	if name == "patrol-world-player-ready" {
		if err := s.sendPatrolPhase(ctx, plain, req, ordinal, "patrol-world-sense-ready", "patrol-world-member-3"); err != nil {
			return err
		}
	}
	return s.sendPatrolPhase(ctx, plain, req, ordinal, name, prereq)
}

// Caller holds the activity lock, so prerequisite and send order are atomic
// with respect to the other stream in this launch.
func (s *Session) sendPatrolPhase(ctx context.Context, plain Plaintext, req SelectedAccountRequest, ordinal int, name, prereq string) error {
	a := s.missionInstance()
	s.mu.Lock()
	sent := s.restorationSent[name]
	allowed := prereq == "" || s.restorationSent[prereq]
	s.mu.Unlock()
	if sent || !allowed {
		s.traceSelectedAccountResolution(req, ordinal, plain.Context, "patrol_duplicate_or_out_of_order", []string{name}, nil)
		return nil
	}
	f, ok, err := LoadSelectedAccountBurstFixture(name)
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("missing %s", name)
	}
	if req.Kind != f.RequestKind {
		return fmt.Errorf("patrol phase kind mismatch")
	}
	if req.Kind == SASendClientHeartbeat && !selectedAccountHeartbeatPayloadsMatch(f.CapturedRequestPayload, plain.Payload) {
		return nil
	}
	if req.Kind == SAJoinRequest {
		s.noteSelectedAccountSetup(f.CapturedRequestPayload, plain.Payload)
	}
	responses := s.rewriteSelectedAccountResponsesWithSetup(f.ResponsesForLiveRequest(plain.Payload))
	responses = s.rewriteSelectedAccountResponsesWithClientPeerRecord(responses)
	for i := range responses {
		if responses[i].RowKind == SASensorAuthUpdate {
			responses[i].Body, err = s.patrolBootstrapChoiceProbe(responses[i].Body)
			if err != nil {
				return err
			}
		}
	}
	for _, other := range a.sockets {
		if other == nil || other == s {
			continue
		}
		captured, live, ok := other.selectedAccountSetupPayloads()
		if !ok {
			continue
		}
		cr, e1 := ParseSelectedAccountRequest(captured)
		lr, e2 := ParseSelectedAccountRequest(live)
		if e1 != nil || e2 != nil {
			return fmt.Errorf("patrol linked setup invalid")
		}
		for i := range responses {
			responses[i].Body = rewriteSelectedAccountTokenBytes(responses[i].Body, cr.ServiceToken[:], lr.ServiceToken[:])
		}
	}
	s.mu.Lock()
	if s.restorationSent == nil {
		s.restorationSent = make(map[string]bool)
	}
	s.restorationSent[name] = true
	for i := range responses {
		w := s.restorationWire()
		if responses[i].Context <= w.responseContext {
			responses[i].Context = w.responseContext + 1
		}
		w.responseContext = responses[i].Context
		b := responses[i].Body
		if responses[i].RowKind == SASensorAuthUpdate && len(b) >= 6 && b[1]&0x80 == 0 {
			seq := uint32(readMSBUintBits(b, 9, 32))
			if seq <= w.sensorSequence {
				seq = w.sensorSequence + 1
				writeMSBUintBits(b, 9, 32, uint64(seq))
			}
			w.sensorSequence = seq
		}
	}
	s.mu.Unlock()
	s.traceSelectedAccountResolution(req, ordinal, plain.Context, "patrol_bootstrap", []string{name}, responses)
	if name == "patrol-ready" {
		if len(responses) != 6 {
			return fmt.Errorf("patrol readiness burst count %d", len(responses))
		}
		if err := s.sendSelectedAccountResponsesAndWait(ctx, responses[:2]); err != nil {
			return err
		}
		if err := s.sendRestorationPrep(ctx, ResourceFixtureTowerSoloActivityPrepOne, ResourceFixtureTowerSoloActivityPrepTwo, ResourceFixtureTowerSoloActivityPrepThree); err != nil {
			return err
		}
		if err := s.sendSelectedAccountResponsesAndWait(ctx, responses[2:5]); err != nil {
			return err
		}
		if err := s.sendRestorationPrep(ctx, ResourceFixtureTowerSoloActivityPrepFour); err != nil {
			return err
		}
		return s.sendSelectedAccountResponsesAndWait(ctx, responses[5:])
	}
	return s.sendSelectedAccountResponsesAndWait(ctx, responses)
}
