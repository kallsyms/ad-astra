package bap

// The public-area readiness exchange is distinct from insertion readiness.
// Sources: June 16 Dark Within, primary 45250/45252 and world 45251/45266.
// Peer preparation is separate from host admission and the first ownership
// transfer in mothyards_host.go and mothyards_handoff.go.

import (
	"fmt"
	"strings"
)

func init() {
	for name, def := range map[string]selectedAccountBurstDef{
		"mothyards-primary-source-setup":   {conn: 9, frameOrder: 44750, context: 3},
		"mothyards-secondary-source-setup": {conn: 10, frameOrder: 44880, context: 3},
		"mothyards-primary-prepare":        {conn: 9, frameOrder: 45250, context: 66, responseFrameOrder: 45252},
		"mothyards-secondary-prepare":      {conn: 10, frameOrder: 45251, context: 89, responseFrameOrder: 45266},
	} {
		def.name, def.source = name, restorationFixtureSource
		selectedAccountFixtureDefs[name] = def
	}
}

func (s *Session) mothyardsPreparation(req SelectedAccountRequest) string {
	if req.Kind != SAClientAuthoritativeDataUpdate {
		return ""
	}
	schema := req.Marshal()[21:]
	d, valid := decodeWorldAuthority(schema)
	if !valid {
		return ""
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	// Do not classify private reference 104's later readiness as Mothyards
	// just because 48 was once preloaded.
	if ref := d.Requested; ref != nil {
		s.mothyardsRequested = ref.Ordinal == 48 && ref.Index == 48 && ref.Hash == 0xa9276ae3 && ref.Kind == 1
	}
	// A measured memory revisit can reach boundary-ready (4) without an
	// intermediate preload-ready (3) report. Prepare the same requested peer
	// once in either case; this does not grant ownership or complete loading.
	if !s.mothyardsRequested || d.State == nil || (*d.State != 3 && *d.State != 4) || len(schema) != 2 {
		return ""
	}
	if s.restorationSocket == 1 && s.restorationSent[s.mothyardsBootstrapPrerequisite(1)] {
		return "mothyards-primary-prepare"
	}
	if s.restorationSocket == 2 && s.restorationSent[s.mothyardsBootstrapPrerequisite(2)] {
		return "mothyards-secondary-prepare"
	}
	return ""
}

func (s *Session) rewriteMothyardsPreparation(name string, responses []SelectedAccountResponse) ([]SelectedAccountResponse, error) {
	if !strings.HasPrefix(name, "mothyards-") {
		return responses, nil
	}
	source := mothyardsSourceSetup(s.restorationSocket)
	f, found, err := LoadSelectedAccountBurstFixture(source)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, fmt.Errorf("mothyards source setup unavailable: %s", source)
	}
	_, live, ok := s.selectedAccountSetupPayloads()
	if !ok {
		return nil, fmt.Errorf("mothyards preparation requires live setup")
	}
	s.mu.Lock()
	global := append([]byte(nil), s.restorationWire().global...)
	revision := s.restorationWire().revision
	crossed := s.mothyardsHandoff.crossed
	s.mu.Unlock()
	if len(global) == 0 && s.restorationSocket != 3 {
		return nil, fmt.Errorf("mothyards preparation requires current activity descriptor")
	}
	// The third socket joins after the primary advertises the new public
	// peer. Its setup must use that transport record, not the recording's.
	if s.restorationSocket == 3 && len(s.selectedAccountClientPeerRecordSnapshot()) == 0 && s.activity != nil && s.activity.sockets[0] != nil {
		peer := s.activity.sockets[0].selectedAccountClientPeerRecordSnapshot()
		s.mu.Lock()
		s.selectedAccountClientPeerRecord = peer
		s.mu.Unlock()
	}
	for i, response := range responses {
		response = rewriteSelectedAccountResponseWithSetup(response, f.CapturedRequestPayload, live)
		// The reference's global descriptor names The Dark Within. Retain
		// this launch's already projected Restoration descriptor and clocks.
		if response.RowKind == SAGlobalActivityState && s.restorationSocket != 3 {
			response.Body = append([]byte(nil), global...)
		}
		if response.RowKind == SAGlobalActivityState && s.restorationSocket == 3 && s.patrolProfileActive() {
			response.Body, err = patrolMothyardsGlobal(response.Body, crossed)
			if err != nil {
				return nil, err
			}
		}
		if response.RowKind == SAReplicateMembership && len(response.Body) >= 5 && response.Body[0]&0x80 != 0 {
			response.Body = append([]byte(nil), response.Body...)
			capturedRevision := uint32(readMSBUintBits(response.Body, 1, 32))
			revision++
			writeMSBUintBits(response.Body, 1, 32, uint64(revision))
			s.mu.Lock()
			if s.mothyardsRevisions == nil {
				s.mothyardsRevisions = make(map[uint32]uint32)
			}
			s.mothyardsRevisions[capturedRevision] = revision
			s.mu.Unlock()
		}
		responses[i] = response
	}
	if s.server != nil && s.server.Registry != nil {
		activity := s.missionInstance()
		for _, other := range s.server.Registry.sessionsForRole("activity") {
			other.mu.Lock()
			otherActivity, otherRole := other.activity, other.restorationSocket
			other.mu.Unlock()
			if otherActivity != activity || otherRole < 1 || otherRole > 3 {
				continue
			}
			_, liveSetup, present := other.selectedAccountSetupPayloads()
			if !present {
				continue
			}
			captured, _, err := LoadSelectedAccountBurstFixture(mothyardsSourceSetup(otherRole))
			if err != nil {
				return nil, err
			}
			liveRequest, err := ParseSelectedAccountRequest(liveSetup)
			if err != nil {
				return nil, err
			}
			for i := range responses {
				responses[i].Body = rewriteSelectedAccountTokenBytes(responses[i].Body, captured.CapturedToken[:], liveRequest.ServiceToken[:])
			}
		}
	}
	return responses, nil
}

func mothyardsSourceSetup(role int) string {
	switch role {
	case 1:
		return "mothyards-primary-source-setup"
	case 2:
		return "mothyards-secondary-source-setup"
	case 3:
		return "mothyards-host-setup"
	default:
		return ""
	}
}

// Caller holds Session.mu; the activity binding is immutable.
func (s *Session) mothyardsBootstrapPrerequisite(role int) string {
	if s.activity != nil && s.activity.kind == "cosmodrome-patrol" {
		if role == 1 {
			return "patrol-player-ready"
		}
		return "patrol-world-player-ready"
	}
	if role == 1 {
		return "restoration-steppes-authority-2"
	}
	return "restoration-secondary-steppes-2"
}
