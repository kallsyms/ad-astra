package bap

import "encoding/binary"

const mothyardsServiceLocator = "Tue_06162026_160946_577228@x64@tiger.service@N15C03VM0332"

var mothyardsPrerequisites = map[string]string{
	"mothyards-primary-peer":     "mothyards-primary-prepare",
	"mothyards-primary-ready":    "mothyards-primary-peer",
	"mothyards-primary-member":   "mothyards-primary-ready",
	"mothyards-secondary-peer":   "mothyards-secondary-prepare",
	"mothyards-secondary-ready":  "mothyards-secondary-peer",
	"mothyards-secondary-member": "mothyards-secondary-ready",
	"mothyards-host-setup":       "",
	"mothyards-host-state":       "mothyards-host-setup",
	"mothyards-host-authorize":   "mothyards-host-state",
	"mothyards-host-member-3":    "mothyards-host-authorize",
	"mothyards-host-member-4":    "mothyards-host-member-3",
}

func init() {
	for name, def := range map[string]selectedAccountBurstDef{
		"mothyards-primary-peer":     {conn: 9, frameOrder: 45263, context: 68, responseFrameOrder: 45274},
		"mothyards-primary-ready":    {conn: 9, frameOrder: 45325, context: 71, responseFrameOrder: 45328},
		"mothyards-primary-member":   {conn: 9, frameOrder: 45334, context: 72, responseFrameOrder: 45337},
		"mothyards-secondary-peer":   {conn: 10, frameOrder: 45271, context: 94, responseFrameOrder: 45272},
		"mothyards-secondary-ready":  {conn: 10, frameOrder: 45326, context: 102, responseFrameOrder: 45330},
		"mothyards-secondary-member": {conn: 10, frameOrder: 45340, context: 103, responseFrameOrder: 45342},
		"mothyards-host-setup":       {conn: 11, frameOrder: 45292, context: 3},
		"mothyards-host-state":       {conn: 11, frameOrder: 45309, context: 6, responseFrameOrder: 45310},
		"mothyards-host-authorize":   {conn: 11, frameOrder: 45322, context: 8, responseFrameOrder: 45324},
		"mothyards-host-member-3":    {conn: 11, frameOrder: 45335, context: 9, responseFrameOrder: 45336},
		"mothyards-host-member-4":    {conn: 11, frameOrder: 45343, context: 10, responseFrameOrder: 45347},
	} {
		def.name, def.source = name, restorationFixtureSource
		selectedAccountFixtureDefs[name] = def
	}
}

func mothyardsFlexibleRequest(name string, req SelectedAccountRequest) bool {
	// Retail and RPCS3 can deliver acknowledgement and the new peer report
	// in either order. Emit only after both have arrived, from the later one.
	return name == "mothyards-secondary-peer" &&
		((req.Kind == SAMembershipAcknowledgement && len(req.Body) == 4) ||
			(req.Kind == SAClientAuthoritativeDataUpdate && len(req.Body) == 100))
}

func (s *Session) mothyardsContinuation(req SelectedAccountRequest, ordinal int) string {
	data := req.Marshal()[21:]
	var d worldAuthority
	if req.Kind == SAClientAuthoritativeDataUpdate {
		var valid bool
		d, valid = decodeWorldAuthority(data)
		if !valid {
			return ""
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	ack := func(captured uint32) bool {
		live, found := s.mothyardsRevisions[captured]
		return found && req.Kind == SAMembershipAcknowledgement && len(data) == 4 && binary.BigEndian.Uint32(data) == live
	}
	var peer *worldPeer
	if r := d.Requested; r != nil && r.Index == 48 && r.Ordinal == 48 && r.Hash == 0xa9276ae3 && r.Kind == 1 {
		peer = r.Peer
	}
	switch s.restorationSocket {
	case 1:
		if !s.restorationSent["mothyards-primary-prepare"] {
			return ""
		}
		if peer != nil && len(peer.Record) == 78 {
			if peer.Role == 1 && peer.Owner == 0 {
				return "mothyards-primary-peer"
			}
			if peer.Role == 2 && peer.Owner != 0 {
				return "mothyards-primary-ready"
			}
		}
		if ack(15) {
			return "mothyards-primary-member"
		}
	case 2:
		if !s.restorationSent["mothyards-secondary-prepare"] {
			return ""
		}
		if ack(9) {
			s.mothyardsWorldAcked = true
		}
		if peer != nil && len(peer.Record) == 78 {
			if peer.Role == 1 && peer.Owner == 0 {
				s.mothyardsWorldPeerReady = true
			}
			if peer.Role == 2 && peer.Owner != 0 {
				return "mothyards-secondary-ready"
			}
		}
		if s.mothyardsWorldAcked && s.mothyardsWorldPeerReady && !s.restorationSent["mothyards-secondary-peer"] {
			return "mothyards-secondary-peer"
		}
		if ack(11) {
			return "mothyards-secondary-member"
		}
	case 3:
		if req.Kind == SAJoinRequest && ordinal == 1 {
			return "mothyards-host-setup"
		}
		if peer != nil && len(peer.Record) == 78 && peer.Owner != 0 {
			if peer.Role == 1 {
				return "mothyards-host-state"
			}
			if peer.Role == 2 {
				return "mothyards-host-authorize"
			}
		}
		if ack(3) {
			return "mothyards-host-member-3"
		}
		if ack(4) {
			return "mothyards-host-member-4"
		}
	}
	return ""
}
