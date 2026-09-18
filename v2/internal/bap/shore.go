package bap

// The Warmind reference enters public 88/86308fe4 from public 48/a9276ae3.
// Unlike the insertion's already advertised first public area, this requires
// a preload membership wave at state 1, before readiness state 3.
// Source: June 16 capture, connections 13 (primary), 15 (Mothyards), 16 (shore).

import (
	"context"
	"encoding/binary"
	"fmt"
	"log/slog"
	"time"
)

type shorePreparationState struct {
	requested        bool
	revisions        map[uint32]uint32
	acked, peerReady bool
}

type shoreHandoffState struct {
	mothyardsHandoff
	claimScheduled bool
}

func init() {
	for name, def := range map[string]selectedAccountBurstDef{
		"shore-primary-setup-source": {conn: 13, frameOrder: 54872, context: 3},
		"shore-source-setup-source":  {conn: 15, frameOrder: 55443, context: 3},
		"shore-primary-preload":      {conn: 13, frameOrder: 56317, context: 138, responseFrameOrder: 56319},
		"shore-source-preload":       {conn: 15, frameOrder: 56322, context: 235, responseFrameOrder: 56327},
		"shore-primary-empty-peer":   {conn: 13, frameOrder: 56347, context: 141, responseFrameOrder: 56352},
		"shore-source-empty-peer":    {conn: 15, frameOrder: 56348, context: 249, responseFrameOrder: 56353},
		"shore-primary-ready":        {conn: 13, frameOrder: 56390, context: 145, responseFrameOrder: 56392},
		"shore-source-ready":         {conn: 15, frameOrder: 56388, context: 280, responseFrameOrder: 56396},
		"shore-primary-peer":         {conn: 13, frameOrder: 56407, context: 147, responseFrameOrder: 56417},
		"shore-source-peer":          {conn: 15, frameOrder: 56409, context: 285, responseFrameOrder: 56414},
		"shore-primary-authorize":    {conn: 13, frameOrder: 56456, context: 150, responseFrameOrder: 56468},
		"shore-source-authorize":     {conn: 15, frameOrder: 56471, context: 300, responseFrameOrder: 56472},
		"shore-source-member":        {conn: 15, frameOrder: 56480, context: 301, responseFrameOrder: 56481},
		"shore-host-setup":           {conn: 16, frameOrder: 56436, context: 3},
		"shore-host-state":           {conn: 16, frameOrder: 56453, context: 6, responseFrameOrder: 56457},
		"shore-host-authorize":       {conn: 16, frameOrder: 56464, context: 8, responseFrameOrder: 56467},
		"shore-host-member-3":        {conn: 16, frameOrder: 56475, context: 9, responseFrameOrder: 56479},
		"shore-host-member-4":        {conn: 16, frameOrder: 56483, context: 10, responseFrameOrder: 56487},
		"shore-source-scene":         {conn: 15, frameOrder: 56539, context: 323, responseFrameOrder: 56541},
		"shore-host-scene":           {conn: 16, frameOrder: 56538, context: 16, responseFrameOrder: 56543},
	} {
		def.name, def.source = name, restorationFixtureSource
		selectedAccountFixtureDefs[name] = def
	}
}

func shoreSourceSetup(role int) string {
	switch role {
	case 1:
		return "shore-primary-setup-source"
	case 3:
		return "shore-source-setup-source"
	case 4:
		return "shore-host-setup"
	default:
		return ""
	}
}

func shoreReference(r *worldReference) bool {
	// First entry via delta_n_to_dry_sea. The connection hash can also
	// accompany a different destination index on a reverse crossing.
	return r != nil && r.Ordinal == 88 && r.Index == 88 && r.Hash == 0x86308fe4 && r.Kind == 1
}

// Caller serializes activity input; this helper only classifies a fully decoded
// request. Sending/committing the phase is deliberately separate.
func (s *Session) shorePhase(req SelectedAccountRequest, ordinal int) (name, prerequisite string) {
	if shoreSourceSetup(s.restorationSocket) == "" {
		return "", ""
	}
	data := req.Marshal()[21:]
	var d worldAuthority
	if req.Kind == SAClientAuthoritativeDataUpdate {
		var ok bool
		d, ok = decodeWorldAuthority(data)
		if !ok {
			return "", ""
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	st := &s.shorePreparation
	ack := func(n uint32) bool {
		v, ok := st.revisions[n]
		return ok && req.Kind == SAMembershipAcknowledgement && len(data) == 4 && binary.BigEndian.Uint32(data) == v
	}
	var peer *worldPeer
	if d.Requested != nil {
		st.requested = shoreReference(d.Requested)
		if st.requested {
			peer = d.Requested.Peer
		}
	}
	if s.restorationSocket == 4 {
		if req.Kind == SAJoinRequest && ordinal == 1 {
			return "shore-host-setup", ""
		}
		if peer != nil && len(peer.Record) == 78 {
			if peer.Role == 1 {
				return "shore-host-state", "shore-host-setup"
			}
			if peer.Role == 2 && peer.Owner != 0 {
				return "shore-host-authorize", "shore-host-state"
			}
		}
		if ack(3) {
			return "shore-host-member-3", "shore-host-authorize"
		}
		if ack(4) {
			return "shore-host-member-4", "shore-host-member-3"
		}
		return "", ""
	}
	if !s.mothyardsHandoff.crossed || !st.requested {
		return "", ""
	}
	prefix := "shore-primary-"
	if s.restorationSocket == 3 {
		prefix = "shore-source-"
	}
	// The client can replace the requested reference while leaving its state
	// unchanged (observed after a measured memory-route hop). An explicitly
	// empty role-0 peer means preparation has not started for this destination.
	if d.State == nil && shoreReference(d.Requested) && peer != nil && peer.Role == 0 && peer.Owner == 0 && len(peer.Record) == 0 {
		return prefix + "preload", ""
	}
	if d.State == nil && peer != nil && peer.Role == 1 && peer.Owner == 0 && len(peer.Record) == 0 {
		return prefix + "empty-peer", prefix + "preload"
	}
	if d.State != nil {
		switch *d.State {
		case 1:
			if shoreReference(d.Requested) && peer == nil {
				return prefix + "preload", ""
			}
		case 2:
			// RPCS3 may omit the unchanged reference/empty peer and send only
			// state 2. The preceding validated preload scopes this delta.
			if peer == nil || (peer.Role == 1 && peer.Owner == 0 && len(peer.Record) == 0) {
				return prefix + "empty-peer", prefix + "preload"
			}
		case 3, 4:
			if len(data) == 2 {
				return prefix + "ready", prefix + "empty-peer"
			}
		}
	}
	if s.restorationSocket == 3 && ack(15) {
		st.acked = true
	}
	if peer != nil && len(peer.Record) == 78 {
		if peer.Role == 1 && peer.Owner == 0 {
			st.peerReady = true
			if s.restorationSocket == 1 {
				return prefix + "peer", prefix + "ready"
			}
		}
		if peer.Role == 2 && peer.Owner != 0 {
			return prefix + "authorize", prefix + "peer"
		}
	}
	if s.restorationSocket == 3 {
		if st.acked && st.peerReady && !s.restorationSent[prefix+"peer"] {
			return prefix + "peer", prefix + "ready"
		}
		if ack(17) {
			return prefix + "member", prefix + "authorize"
		}
	}
	return "", ""
}

func (s *Session) rewriteShoreResponses(responses []SelectedAccountResponse) ([]SelectedAccountResponse, error) {
	fixture, found, err := LoadSelectedAccountBurstFixture(shoreSourceSetup(s.restorationSocket))
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, fmt.Errorf("shore source setup unavailable")
	}
	_, live, ok := s.selectedAccountSetupPayloads()
	if !ok {
		return nil, fmt.Errorf("shore response requires live setup")
	}
	s.mu.Lock()
	global := append([]byte(nil), s.restorationWire().global...)
	revision := s.restorationWire().revision
	s.mu.Unlock()
	if len(global) == 0 && s.restorationSocket != 4 {
		return nil, fmt.Errorf("shore response requires current activity descriptor")
	}
	for i, r := range responses {
		r = rewriteSelectedAccountResponseWithSetup(r, fixture.CapturedRequestPayload, live)
		if r.RowKind == SAGlobalActivityState && s.restorationSocket != 4 {
			r.Body = append([]byte(nil), global...)
		}
		if r.RowKind == SAReplicateMembership && len(r.Body) >= 5 && r.Body[0]&0x80 != 0 {
			r.Body = append([]byte(nil), r.Body...)
			captured := uint32(readMSBUintBits(r.Body, 1, 32))
			revision++
			writeMSBUintBits(r.Body, 1, 32, uint64(revision))
			s.mu.Lock()
			if s.shorePreparation.revisions == nil {
				s.shorePreparation.revisions = make(map[uint32]uint32)
			}
			s.shorePreparation.revisions[captured] = revision
			s.mu.Unlock()
		}
		responses[i] = r
	}
	if s.activity != nil {
		for _, other := range s.activity.sockets {
			if other == nil || shoreSourceSetup(other.restorationSocket) == "" {
				continue
			}
			_, setup, present := other.selectedAccountSetupPayloads()
			if !present {
				continue
			}
			captured, found, err := LoadSelectedAccountBurstFixture(shoreSourceSetup(other.restorationSocket))
			if err != nil {
				return nil, err
			}
			if !found {
				return nil, fmt.Errorf("shore peer source unavailable")
			}
			request, err := ParseSelectedAccountRequest(setup)
			if err != nil {
				return nil, err
			}
			for i := range responses {
				responses[i].Body = rewriteSelectedAccountTokenBytes(responses[i].Body, captured.CapturedToken[:], request.ServiceToken[:])
			}
		}
	}
	return s.rewriteRestorationSharedState(responses), nil
}

func (s *Session) handleShorePhase(ctx context.Context, plain Plaintext, req SelectedAccountRequest, ordinal int) (bool, error) {
	name, prerequisite := s.shorePhase(req, ordinal)
	if name == "" {
		return false, nil
	}
	s.mu.Lock()
	if s.restorationSent[name] || prerequisite != "" && !s.restorationSent[prerequisite] {
		s.mu.Unlock()
		return true, nil
	}
	s.mu.Unlock()
	f, found, err := LoadSelectedAccountBurstFixture(name)
	if err != nil {
		return true, err
	}
	if !found {
		return true, fmt.Errorf("missing shore phase %s", name)
	}
	// The classifier checks the requested content/peer and phase. Empty-peer
	// deltas and source ack/peer reordering intentionally differ in wire shape.
	if req.Kind == SAJoinRequest {
		s.noteSelectedAccountSetup(f.CapturedRequestPayload, plain.Payload)
	}
	if s.restorationSocket == 4 && len(s.selectedAccountClientPeerRecordSnapshot()) == 0 && s.activity != nil && s.activity.sockets[0] != nil {
		peer := s.activity.sockets[0].selectedAccountClientPeerRecordSnapshot()
		s.mu.Lock()
		s.selectedAccountClientPeerRecord = peer
		s.mu.Unlock()
	}
	responses, err := s.rewriteShoreResponses(f.ResponsesForLiveRequest(plain.Payload))
	if err != nil {
		return true, err
	}
	s.mu.Lock()
	if s.restorationSent == nil {
		s.restorationSent = make(map[string]bool)
	}
	s.restorationSent[name] = true
	for i := range responses {
		b := s.restorationWire()
		if responses[i].Context <= b.responseContext {
			responses[i].Context = b.responseContext + 1
		}
		b.responseContext = responses[i].Context
		body := responses[i].Body
		if responses[i].RowKind == SASensorAuthUpdate && len(body) >= 6 && body[1]&0x80 == 0 {
			seq := uint32(readMSBUintBits(body, 9, 32))
			if seq <= b.sensorSequence {
				seq = b.sensorSequence + 1
				writeMSBUintBits(body, 9, 32, uint64(seq))
			}
			b.sensorSequence = seq
		}
	}
	s.mu.Unlock()
	s.traceSelectedAccountResolution(req, ordinal, plain.Context, "shore_phase", []string{name}, responses)
	if (name == "shore-primary-preload" || name == "shore-primary-ready" || name == "shore-primary-authorize") && len(responses) == 3 {
		if err := s.sendSelectedAccountResponsesAndWait(ctx, responses[:1]); err != nil {
			return true, err
		}
		if err := waitContext(ctx, 300*time.Millisecond); err != nil {
			return true, err
		}
		return true, s.sendSelectedAccountResponsesAndWait(ctx, responses[1:])
	}
	return true, s.sendSelectedAccountResponsesAndWait(ctx, responses)
}

func (s *Session) shoreScene() ([]byte, error) {
	if s.warmindActive() && s.restorationSocket == 1 {
		return s.warmindScene("warmind_shore")
	}
	// The reference primary only withdraws/restores its map at this crossing;
	// it has no new large scene to inject from the unrelated private mission.
	if s.restorationSocket == 1 {
		return nil, nil
	}
	name := "shore-source-scene"
	if s.restorationSocket == 4 {
		name = "shore-host-scene"
	}
	f, ok, err := LoadSelectedAccountBurstFixture(name)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, fmt.Errorf("missing shore scene")
	}
	for _, r := range f.Responses {
		if r.RowKind != SASensorAuthUpdate || len(r.Body) < 1000 {
			continue
		}
		r.ServiceToken = s.serviceToken
		rows, err := s.rewriteShoreResponses([]SelectedAccountResponse{r})
		if err != nil {
			return nil, err
		}
		return rows[0].Body, nil
	}
	return nil, fmt.Errorf("shore scene has no sensor records")
}

// Caller holds the activity and session locks.
func (s *Session) shoreClaimResponsesLocked(token [8]byte) []SelectedAccountResponse {
	h, b := &s.shoreHandoff, s.restorationWire()
	if h.claimed || !h.abdicated || h.current == nil {
		return nil
	}
	var out []SelectedAccountResponse
	if !h.withdrawn {
		out = append(out, b.sensorMapResponse(token, 6, false))
		ref := *h.current
		ref.Ordinal, ref.Peer = -1, nil
		out = append(out, b.response(token, SAReplicateMembership, b.worldMembership(worldAuthority{Current: &ref})))
		h.withdrawn = true
	}
	b.epoch++
	body := append([]byte{b.epoch}, h.release[:]...)
	body = append(body, 0xa0)
	out = append(out, b.response(token, 0x17, body))
	h.claimed = true
	return out
}

func (s *Session) flushShoreRelease(ctx context.Context, req SelectedAccountRequest, ordinal int, requestContext uint32) error {
	if s.activity == nil {
		return nil
	}
	s.activity.mu.Lock()
	defer s.activity.mu.Unlock()
	s.mu.Lock()
	if ctx.Err() != nil || s.closed.Load() || s.activity.retired || s.shoreHandoff.claimed {
		s.mu.Unlock()
		return nil
	}
	out := s.shoreClaimResponsesLocked(req.ServiceToken)
	s.mu.Unlock()
	if len(out) == 0 {
		return nil
	}
	s.traceSelectedAccountResolution(req, ordinal, requestContext, "shore_authority", nil, out)
	return s.sendSelectedAccountResponsesAndWait(ctx, out)
}

func (s *Session) handleShoreHandoff(ctx context.Context, req SelectedAccountRequest, ordinal int, requestContext uint32) (bool, error) {
	selector, data, ok := selectedAccountSchemaBody(req)
	if !ok || selector != 0 {
		return false, nil
	}
	s.mu.Lock()
	h, b := &s.shoreHandoff, s.restorationWire()
	role := s.restorationSocket
	active := s.restorationSent["shore-primary-ready"] || s.restorationSent["shore-source-ready"] || role == 4 && s.restorationSent["shore-host-setup"]
	var out []SelectedAccountResponse
	handled, scene := false, false
	withdraw := func() {
		if h.withdrawn || h.current == nil {
			return
		}
		out = append(out, b.sensorMapResponse(req.ServiceToken, 6, false))
		ref := *h.current
		ref.Ordinal, ref.Peer = -1, nil
		out = append(out, b.response(req.ServiceToken, SAReplicateMembership, b.worldMembership(worldAuthority{Current: &ref})))
		h.withdrawn = true
	}
	switch req.Kind {
	case SAClientAuthoritativeDataUpdate:
		d, valid := decodeWorldAuthority(data)
		if !valid {
			break
		}
		if active && d.Current != nil && d.Current.Index == 88 && d.Current.Hash == 0x86308fe4 && d.Requested != nil && d.Requested.Index == 48 && d.Requested.Hash == 0xa9276ae3 && h.abdicated && !h.crossed {
			if h.current == nil {
				h.current = d.Requested
			}
			withdraw()
			h.destination = d
			h.destination.State = nil
			h.crossed = true
			handled = true
			scene = role != 3 || h.purged
		}
		if d.Current != nil {
			h.current = d.Current
		}
		if d.Requested != nil {
			h.requested = d.Requested
		}
	case 0x20:
		if !active || h.crossed || len(data) != entityMaskBytes+1 {
			break
		}
		if h.requested == nil || h.requested.Index != 88 || h.requested.Hash != 0x86308fe4 || h.requested.Kind != 1 {
			break
		}
		// Scope this implementation to the prepared first shore crossing.
		for i := range h.release {
			h.release[i] |= data[i+1]
		}
		h.abdicated, handled = true, true
		if role == 3 && !h.claimScheduled {
			h.claimScheduled = true
			// Abandonment is optional. Allow its short follow-up burst to
			// contribute masks, then claim even if only abdication arrived.
			time.AfterFunc(100*time.Millisecond, func() {
				if err := s.flushShoreRelease(ctx, req, ordinal, requestContext); err != nil && ctx.Err() == nil {
					slog.Warn("Shore authority release", "error", err)
				}
			})
		}
	case 0x19:
		if !active || role != 3 || !h.abdicated || h.claimed || len(data) != entityMaskBytes+2 {
			break
		}
		for i := range h.release {
			h.release[i] |= data[i+1]
		}
		out = append(out, s.shoreClaimResponsesLocked(req.ServiceToken)...)
		handled = true
	case 0x1a:
		if !active || role != 3 || !h.claimed || h.purged || len(data) != entityMaskBytes+1 {
			break
		}
		r := newBubbleReader(data)
		kind := r.u(3)
		var w SchemaBitWriter
		w.WriteUint(kind, 3)
		w.WriteUint(uint64(b.epoch+1), 8)
		for i := 0; i < entityMaskBytes; i++ {
			w.WriteUint(r.u(8), 8)
		}
		if !r.padding() {
			break
		}
		b.epoch++
		out = append(out, b.response(req.ServiceToken, 0x18, w.Bytes()))
		h.purged, handled, scene = true, true, h.crossed
	}
	s.mu.Unlock()
	if !handled {
		return false, nil
	}
	// Commit withdrawal/claim before destination owner and entity state.
	if len(out) > 0 {
		s.traceSelectedAccountResolution(req, ordinal, requestContext, "shore_authority", nil, out)
		if err := s.sendSelectedAccountResponsesAndWait(ctx, out); err != nil {
			return true, err
		}
	}
	if scene {
		body, err := s.shoreScene()
		if err != nil {
			return true, err
		}
		s.mu.Lock()
		out = []SelectedAccountResponse{b.sensorMapResponse(req.ServiceToken, 6, true)}
		if body != nil {
			out = append(out, b.sensorResponse(req.ServiceToken, body))
		}
		out = append(out, b.response(req.ServiceToken, SAReplicateMembership, b.worldMembership(h.destination)))
		if len(b.global) > 0 {
			out = append(out, b.response(req.ServiceToken, SAGlobalActivityState, append([]byte(nil), b.global...)))
		}
		if len(b.world) > 0 {
			out = append(out, b.response(req.ServiceToken, 2, append([]byte(nil), b.world...)))
		}
		s.mu.Unlock()
		s.traceSelectedAccountResolution(req, ordinal, requestContext, "shore_destination_scene", nil, out)
		return true, s.sendSelectedAccountResponsesAndWait(ctx, out)
	}
	return true, nil
}
