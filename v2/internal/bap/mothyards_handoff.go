package bap

import (
	"context"
	"fmt"
)

// First entry from Restoration's Steppes host into the shared Mothyards host.
// Entity masks and references come from this client. Only the opaque initial
// destination sensor records are capture-backed (June 16, 45462/45467/45482).
// Further public areas and return-scene serialization are not modeled here.
type mothyardsHandoff struct {
	current, requested                             *worldReference
	release                                        [entityMaskBytes]byte
	abdicated, withdrawn, claimed, purged, crossed bool
	destination                                    worldAuthority
}

func init() {
	for name, def := range map[string]selectedAccountBurstDef{
		"mothyards-primary-scene":   {conn: 9, frameOrder: 45453, context: 85, responseFrameOrder: 45455},
		"mothyards-secondary-scene": {conn: 10, frameOrder: 45456, context: 133, responseFrameOrder: 45458},
		"mothyards-host-scene":      {conn: 11, frameOrder: 45454, context: 22, responseFrameOrder: 45461},
	} {
		def.name, def.source = name, restorationFixtureSource
		selectedAccountFixtureDefs[name] = def
	}
}

func (s *Session) mothyardsScene() ([]byte, error) {
	if s.warmindActive() && s.restorationSocket == 1 {
		return s.warmindScene("warmind_mothyards")
	}
	names := []string{"", "mothyards-primary-scene", "mothyards-secondary-scene", "mothyards-host-scene"}
	f, ok, err := LoadSelectedAccountBurstFixture(names[s.restorationSocket])
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, fmt.Errorf("missing Mothyards scene")
	}
	for _, response := range f.Responses {
		if response.RowKind != SASensorAuthUpdate || len(response.Body) < 1000 {
			continue
		}
		response.ServiceToken = s.serviceToken
		rows, err := s.rewriteMothyardsPreparation(names[s.restorationSocket], []SelectedAccountResponse{response})
		if err != nil {
			return nil, err
		}
		rows = s.rewriteRestorationSharedState(rows)
		if s.restorationSocket == 1 && !s.darkWithinActive() {
			// The reference primary belongs to The Dark Within. Only this
			// shared primary family exists in the live Restoration registry;
			// its other 35 records are private to that different mission.
			body, _, err := filterSensorRecordKeys(rows[0].Body, map[uint32]bool{0x4786c0e0: true})
			if err != nil {
				return nil, err
			}
			return s.patrolSceneProbe(body)
		}
		return s.patrolSceneProbe(rows[0].Body)
	}
	return nil, fmt.Errorf("mothyards scene has no sensor records")
}

// Called under the activity lock. Session state is held only while constructing
// responses, never while sending them or projecting the captured scene.
func (s *Session) handleMothyardsHandoff(ctx context.Context, req SelectedAccountRequest, ordinal int, requestContext uint32) (bool, error) {
	selector, data, ok := selectedAccountSchemaBody(req)
	if !ok || selector != 0 {
		return false, nil
	}
	s.mu.Lock()
	h, b := &s.mothyardsHandoff, s.restorationWire()
	role := s.restorationSocket
	active := s.restorationSent["mothyards-primary-prepare"] || s.restorationSent["mothyards-secondary-prepare"] || role == 3 && s.restorationSent["mothyards-host-setup"]
	var out []SelectedAccountResponse
	handled, scene := false, false
	withdraw := func() {
		if h.withdrawn || h.current == nil {
			return
		}
		out = append(out, b.sensorMapResponse(req.ServiceToken, 7, false))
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
		if active && d.Current != nil && d.Current.Index == 48 && d.Current.Hash == 0xa9276ae3 && d.Requested != nil && d.Requested.Index == 56 && h.abdicated && !h.crossed {
			if h.current == nil {
				h.current = d.Requested
			}
			withdraw()
			h.destination = d
			h.destination.State = nil
			h.crossed = true
			handled = true
			scene = role != 2 || h.purged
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
		if h.requested == nil || h.requested.Index != 48 || h.requested.Hash != 0xa9276ae3 || h.requested.Kind != 1 {
			break
		}
		// Scope this implementation to the prepared first Mothyards crossing.
		for i := range h.release {
			h.release[i] |= data[i+1]
		}
		h.abdicated, handled = true, true
	case 0x19:
		if !active || role != 2 || !h.abdicated || h.claimed || len(data) != entityMaskBytes+2 {
			break
		}
		for i := range h.release {
			h.release[i] |= data[i+1]
		}
		withdraw()
		b.epoch++
		body := append([]byte{b.epoch}, h.release[:]...)
		body = append(body, 0xa0)
		out = append(out, b.response(req.ServiceToken, 0x17, body))
		h.claimed, handled = true, true
	case 0x1a:
		if !active || role != 2 || !h.claimed || h.purged || len(data) != entityMaskBytes+1 {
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
		s.traceSelectedAccountResolution(req, ordinal, requestContext, "mothyards_authority", nil, out)
		if err := s.sendSelectedAccountResponsesAndWait(ctx, out); err != nil {
			return true, err
		}
	}
	if scene {
		body, err := s.mothyardsScene()
		if err != nil {
			return true, err
		}
		patrol := s.patrolProfileActive()
		s.mu.Lock()
		out = []SelectedAccountResponse{b.sensorMapResponse(req.ServiceToken, 7, true), b.sensorResponse(req.ServiceToken, body), b.response(req.ServiceToken, SAReplicateMembership, b.worldMembership(h.destination))}
		if len(b.global) > 0 {
			global := append([]byte(nil), b.global...)
			if patrol {
				global, err = patrolMothyardsGlobal(global, true)
				if err != nil {
					s.mu.Unlock()
					return true, err
				}
			} else if s.activity != nil && s.activity.kind == "dark-within" {
				// June16 primary globals switch insertion 56 -> 48 at this
				// crossing and retain 48 while preloading the private interior.
				writeMSBUintBits(global, globalActivityInsertionPointBit, 10, 49)
				writeMSBUintBits(global, globalActivitySpawnHashBit, 32, 0xa9276ae3)
			}
			b.global = append([]byte(nil), global...)
			out = append(out, b.response(req.ServiceToken, SAGlobalActivityState, global))
		}
		if len(b.world) > 0 {
			out = append(out, b.response(req.ServiceToken, 2, append([]byte(nil), b.world...)))
		}
		s.mu.Unlock()
		s.traceSelectedAccountResolution(req, ordinal, requestContext, "mothyards_destination_scene", nil, out)
		return true, s.sendSelectedAccountResponsesAndWait(ctx, out)
	}
	return true, nil
}
