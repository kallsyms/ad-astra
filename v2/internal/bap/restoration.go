package bap

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"strings"
	"time"
)

const restorationFixtureSource = "captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl"

const directorFixtureRestoration = "restoration-director"

var restorationDirectorSelectionRaw = []byte{0x08, 0xc3, 0x95, 0xf3, 0xcf, 0x0b, 0x10, 0xf4, 0xb3, 0xa6, 0xa4, 0x06}

var restorationResourceNames = map[string]string{
	ResourceFixtureTowerSoloPostDirectorOne:   "restoration-post-director-1",
	ResourceFixtureTowerSoloPostDirectorTwo:   "restoration-post-director-2",
	ResourceFixtureTowerSoloActivityPrepOne:   "restoration-prep-1",
	ResourceFixtureTowerSoloActivityPrepTwo:   "restoration-prep-2",
	ResourceFixtureTowerSoloActivityPrepThree: "restoration-prep-3",
	ResourceFixtureTowerSoloActivityPrepFour:  "restoration-prep-4",
}

func init() {
	directorActivityStatusFixtureDefs[directorFixtureRestoration] = directorActivityStatusFixtureDef{
		name: directorFixtureRestoration, source: restorationFixtureSource, frameOrder: 1886,
		subtype: DirectorActivitySubtypeDirectorSelection,
	}
	for name, frame := range map[string]int{
		"restoration-post-director-1": 1899, "restoration-post-director-2": 1900,
		"restoration-prep-1": 1942, "restoration-prep-2": 1943, "restoration-prep-3": 1945, "restoration-prep-4": 1947,
	} {
		resourceFixtureDefs[name] = resourceFixtureDef{name: name, sourcePath: restorationFixtureSource, frameOrder: frame}
	}
	// Capture-backed startup only. Gameplay state is not advanced by elapsed time.
	for name, pair := range map[string][2]int{
		"restoration-setup": {1913, 3}, "restoration-heartbeat-1": {1927, 5},
		"restoration-heartbeat-2": {1930, 7}, "restoration-keepalive-1": {1953, 9},
		"restoration-keepalive-2": {1960, 10}, "restoration-authority-2": {1975, 14},
		"restoration-authority-3": {1983, 16}, "restoration-keepalive-4": {1989, 18},
		"restoration-keepalive-5": {1993, 19},
		"restoration-authority-4": {2005, 22}, "restoration-authority-5": {2027, 25},
		"restoration-member-7": {2038, 26}, "restoration-handoff": {2070, 31},
		"restoration-member-9": {2121, 32}, "restoration-sense-start": {2125, 34},
		"restoration-player-ready":        {2210, 43},
		"restoration-steppes-authority-1": {2228, 44},
		"restoration-steppes-authority-2": {2239, 46},
	} {
		selectedAccountFixtureDefs[name] = selectedAccountBurstDef{name: name, source: restorationFixtureSource,
			conn: 2, frameOrder: pair[0], context: uint32(pair[1])}
	}
	for name, pair := range map[string][2]int{
		"restoration-secondary-setup":        {2047, 3},
		"restoration-secondary-init":         {2066, 10},
		"restoration-secondary-sense-ready":  {2127, 15},
		"restoration-secondary-member-3":     {2096, 11},
		"restoration-secondary-authority-18": {2138, 23},
		"restoration-secondary-player-ready": {2211, 36},
	} {
		selectedAccountFixtureDefs[name] = selectedAccountBurstDef{name: name, source: restorationFixtureSource, conn: 3, frameOrder: pair[0], context: uint32(pair[1])}
	}
	for name, def := range map[string]selectedAccountBurstDef{
		"restoration-opening-objective":   {conn: 2, frameOrder: 2249, context: 47, responseFrameOrder: 2286},
		"restoration-secondary-steppes-1": {conn: 3, frameOrder: 2229, context: 38, responseFrameOrder: 2237},
		"restoration-secondary-steppes-2": {conn: 3, frameOrder: 2236, context: 42, responseFrameOrder: 2244},
	} {
		def.name, def.source = name, restorationFixtureSource
		selectedAccountFixtureDefs[name] = def
	}
}

// Only the first typed identifier is decoded here. The sensed payload and
// acknowledgement tail remain opaque; this is not a general mission evaluator.
func restorationSenseKey(schema []byte, key uint32, variant, index int) bool {
	return len(schema) >= 9 && readMSBUintBits(schema, 10, 1) == 1 &&
		readMSBUintBits(schema, 11, 32) == uint64(key) &&
		readMSBUintBits(schema, 43, 7) == uint64(variant+1) &&
		readMSBUintBits(schema, 50, 16) == uint64(index+32768)
}

func restorationSecondarySenseReady(schema []byte) bool {
	return len(schema) == 19 && schema[0]&0x80 == 0 &&
		restorationSenseKey(schema, 0xd7f68da0, 1, 30)
}

// Bind at service selection so an outgoing Tower connection does not acquire
// Restoration's response profile merely because the main socket starts a launch.
func (s *Session) bindRestorationProfile() error {
	if s.role != "activity" {
		return nil
	}
	s.mu.Lock()
	bound := s.restorationProfileBound
	s.mu.Unlock()
	if bound {
		return nil
	}
	selected := s.restorationSelectionActive()
	socket := 1
	a, attachedSocket, err := s.attachStoryInstance()
	if err != nil {
		return err
	}
	if a != nil {
		selected = true
		socket = attachedSocket
	}
	if selected && a == nil && s.server != nil && s.server.Registry != nil {
		for _, other := range s.server.Registry.sessionsForRole("activity") {
			if other == s {
				continue
			}
			other.mu.Lock()
			bound, n := other.restorationProfileBound && other.restorationSelected, other.restorationSocket
			other.mu.Unlock()
			if bound && n >= socket {
				socket = n + 1
			}
		}
	}
	if selected && socket > 2 && ((socket != 3 && socket != 4) || a == nil) {
		return fmt.Errorf("restoration mission-host bootstrap not implemented")
	}
	s.mu.Lock()
	s.restorationSelected = selected
	s.restorationSocket = socket
	if selected && socket > 1 {
		suffix := binary.BigEndian.Uint32(s.serviceToken[4:])
		binary.BigEndian.PutUint32(s.serviceToken[4:], suffix+uint32(socket))
	}
	s.restorationProfileBound = true
	s.mu.Unlock()
	return nil
}

func (s *Session) restorationSelectionActive() bool {
	s.mu.Lock()
	selected := s.restorationSelected
	bound := s.restorationProfileBound
	s.mu.Unlock()
	if bound && s.role == "activity" {
		return selected
	}
	if selected {
		return true
	}
	if s.server != nil && s.server.Registry != nil {
		for _, main := range s.server.Registry.sessionsForRole("main") {
			if !s.matchesActivityAccount(main) {
				continue
			}
			main.mu.Lock()
			selected = main.restorationSelected
			main.mu.Unlock()
			if selected {
				return true
			}
		}
	}
	return false
}

func restorationFixtureForRequest(req SelectedAccountRequest, ordinal int) string {
	schema := req.Marshal()[21:]
	switch req.Kind {
	case SAJoinRequest:
		if ordinal == 1 {
			return "restoration-setup"
		}
	case SASendClientHeartbeat:
		if ordinal <= 2 {
			return fmt.Sprintf("restoration-heartbeat-%d", ordinal)
		}
	case SAClientAuthoritativeDataUpdate:
		// Admission to the Steppes uses a different reference from insertion
		// 56. Do not consume its 13/22-byte reports as duplicate startup input.
		if (len(req.Body) == 13 || len(req.Body) == 22) && len(schema) >= 10 &&
			schema[0]&0xf8 == 0xa8 && readMSBUintBits(schema, 5, 10) == 49 && readMSBUintBits(schema, 15, 32) == 0xa9276ae3 {
			if len(req.Body) == 13 {
				return "restoration-steppes-authority-1"
			}
			return "restoration-steppes-authority-2"
		}
		if bytes.Equal(schema, []byte{0xa1, 0x80}) {
			return "restoration-authority-4"
		}
		if bytes.Equal(schema, []byte{0xa1, 0xa0}) {
			return "restoration-authority-5"
		}
		if len(req.Body) == 130 {
			return "restoration-handoff"
		}
		// The first update advertises client metadata. Subsequent bootstrap
		// authority shapes are 13 and 22 bytes in the retail capture. A live
		// client may insert a 10-byte report before them, so do not use ordinals.
		if len(req.Body) == 13 {
			return "restoration-authority-2"
		}
		if len(req.Body) == 22 {
			return "restoration-authority-3"
		}
	case SAMembershipAcknowledgement:
		if bytes.Equal(schema, []byte{0, 0, 0, 12}) {
			return "restoration-opening-objective"
		}
		if bytes.Equal(schema, []byte{0, 0, 0, 7}) {
			return "restoration-member-7"
		}
		if bytes.Equal(schema, []byte{0, 0, 0, 9}) {
			return "restoration-member-9"
		}
	case SAKind06:
		if len(req.Body) == 43 && restorationSenseKey(schema, 0x4786c0e0, 12, 5) {
			if schema[0]&0x80 == 0 {
				return "restoration-player-ready"
			}
			return "restoration-sense-start"
		}
	default:
		if req.Kind == SelectedAccountKind(0x0f) && len(req.Body) == 1 {
			switch ordinal {
			case 1, 2, 4, 5:
				return fmt.Sprintf("restoration-keepalive-%d", ordinal)
			}
		}
	}
	return ""
}

func (s *Session) handleRestorationSelectedAccount(ctx context.Context, plain Plaintext, req SelectedAccountRequest, ordinal int) error {
	if req.Kind == SAJoinRequest && !s.restorationProfileBound {
		if err := s.bindRestorationProfile(); err != nil {
			return err
		}
	}
	a := s.missionInstance()
	if a != nil {
		a.mu.Lock()
		defer a.mu.Unlock()
		if a.retired {
			return nil
		}
		if err := a.input(ctx, s, req); err != nil {
			return err
		}
	}
	if req.Kind == SAActivityClientKeepaliveRequest && len(req.Body) == 1 {
		if a != nil {
			if err := a.drain(ctx); err != nil {
				return err
			}
		}
		s.mu.Lock()
		ready := len(s.selectedAccountLiveSetup) > 0
		var responses []SelectedAccountResponse
		if ready {
			responses = []SelectedAccountResponse{s.restorationWire().sensorResponse(req.ServiceToken, newSelectedAccountMinimalStatusResponse(req).Body)}
		}
		s.mu.Unlock()
		if ready {
			s.traceSelectedAccountResolution(req, ordinal, plain.Context, "restoration_sensor_keepalive", nil, responses)
			return s.sendSelectedAccountResponsesAndWait(ctx, responses)
		}
	}

	if req.Kind == SAClientAuthoritativeDataUpdate {
		s.noteSelectedAccountClientPeerRecord(plain.Payload)
	}
	if handled, err := s.handleStrikeAdmission(ctx, req, ordinal, plain.Context); handled || err != nil {
		return err
	}
	if a != nil && a.kind == "devils-lair" {
		if handled, err := a.devilsCheckpoint.handle(ctx, a, s, req); handled || err != nil {
			return err
		}
	}
	if handled, err := s.handleDevilsPrivateBubble(ctx, req); handled || err != nil {
		return err
	}
	if handled, err := s.handleLunarTransition(ctx, req); handled || err != nil {
		return err
	}
	if handled, err := s.handleShoreHandoff(ctx, req, ordinal, plain.Context); handled || err != nil {
		return err
	}
	if handled, err := s.handleShorePhase(ctx, plain, req, ordinal); handled || err != nil {
		return err
	}
	if handled, err := s.handleMothyardsHandoff(ctx, req, ordinal, plain.Context); handled || err != nil {
		return err
	}
	phaseReq := req
	if admission := s.strikeAdmission(); admission != nil && req.Kind == SAMembershipAcknowledgement {
		payload := req.Marshal()
		if len(payload) == 25 {
			binary.BigEndian.PutUint32(payload[21:], admission.bootstrapAck(binary.BigEndian.Uint32(payload[21:])))
			phaseReq, _ = ParseSelectedAccountRequest(payload)
		}
	}
	name := restorationFixtureForRequest(phaseReq, ordinal)
	if s.warmindActive() && s.restorationSocket == 1 {
		// The current-world report and its identity owner may arrive separately.
		if name == "restoration-handoff" {
			name = ""
		}
		if s.warmindStartupHandoffRequest(req) {
			name = "restoration-handoff"
		}
	}
	if s.restorationSocket == 2 {
		name = ""
		switch req.Kind {
		case SAJoinRequest:
			if ordinal == 1 {
				name = "restoration-secondary-setup"
			}
		case SAClientAuthoritativeDataUpdate:
			if nameForPrimary := restorationFixtureForRequest(req, ordinal); nameForPrimary == "restoration-steppes-authority-1" {
				name = "restoration-secondary-steppes-1"
			} else if nameForPrimary == "restoration-steppes-authority-2" {
				name = "restoration-secondary-steppes-2"
			}
			if len(req.Body) == 121 {
				name = "restoration-secondary-init"
			}
			if len(req.Body) == 18 {
				name = "restoration-secondary-authority-18"
			}
		case SAKind06:
			if schema := req.Marshal()[21:]; len(req.Body) == 43 && restorationSenseKey(schema, 0xeaaf16e2, 12, 0) && schema[0]&0x80 == 0 {
				name = "restoration-secondary-player-ready"
			}
			// Initial sensed records may be coalesced into one or several
			// packets. The next content-keyed local-state report is stable
			// across the hardware capture and both live packetizations.
			if restorationSecondarySenseReady(req.Marshal()[21:]) {
				name = "restoration-secondary-sense-ready"
			}
		case SAMembershipAcknowledgement:
			if bytes.Equal(phaseReq.Marshal()[21:], []byte{0, 0, 0, 3}) {
				name = "restoration-secondary-member-3"
			}
		}
	}
	if preparation := s.mothyardsPreparation(req); preparation != "" {
		name = preparation
	} else if continuation := s.mothyardsContinuation(req, ordinal); continuation != "" {
		name = continuation
	}
	if (s.darkWithinActive() || s.warmindActive()) && darkWithinAdmissionPeer(req) {
		if s.restorationSocket == 1 {
			name = "dark-within-admission-peer"
		}
		if s.restorationSocket == 2 {
			name = "dark-within-secondary-admission-peer"
		}
	}
	if s.warmindActive() {
		name = strings.Replace(name, "dark-within-", "warmind-", 1)
	}
	name = s.strikePhase(phaseReq, name)
	if name == "" {
		// Active simulation replaces the client's idle keepalive requests with
		// C06 sense deltas. A silent server then times out even though the
		// client is sending continuously. Keep the admitted stream alive without
		// assigning semantics to unknown sensed fields or replaying actor motion.
		if req.Kind == SAKind06 && a != nil {
			if response, ok := a.senseStatus(s, req, time.Now()); ok {
				return s.sendSelectedAccountResponsesAndWait(ctx, []SelectedAccountResponse{response})
			}
		}
		// Unknown story input must not enter Tower's late-auth/sensor fallback.
		s.traceSelectedAccountResolution(req, ordinal, plain.Context, "restoration_unhandled_or_silent", nil, nil)
		return nil
	}
	return s.sendRestorationSelectedPhase(ctx, plain, req, ordinal, name)
}

// Caller holds the activity lock. Shared public-host phases preserve the launch descriptor.
func (s *Session) sendRestorationSelectedPhase(ctx context.Context, plain Plaintext, req SelectedAccountRequest, ordinal int, name string) error {
	a := s.missionInstance()
	fixture, ok, err := LoadSelectedAccountBurstFixture(s.storyFixtureName(name))
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("restoration fixture %q unavailable", name)
	}
	flexible := mothyardsFlexibleRequest(name, req) || storyAdmissionPeerRequest(name, req)
	if name == "restoration-handoff" && (s.warmindActive() || s.strikeActive()) {
		s.mu.Lock()
		flexible = s.warmindStartup.ready()
		s.mu.Unlock()
	}
	if !flexible && name != "restoration-secondary-authority-18" && name != "restoration-secondary-sense-ready" && (req.Kind != fixture.RequestKind || len(req.Body) != fixture.RequestBodyLen) {
		s.traceSelectedAccountResolution(req, ordinal, plain.Context, "restoration_request_shape_mismatch", []string{name}, nil)
		return nil
	}
	if req.Kind == SASendClientHeartbeat && !selectedAccountHeartbeatPayloadsMatch(fixture.CapturedRequestPayload, plain.Payload) {
		s.traceSelectedAccountResolution(req, ordinal, plain.Context, "restoration_heartbeat_shape_mismatch", []string{name}, nil)
		return nil
	}
	s.mu.Lock()
	prerequisite := "restoration-setup"
	switch name {
	case "dark-within-admission-peer", "warmind-admission-peer", "strike-admission-peer":
		prerequisite = "restoration-authority-4"
	case "dark-within-secondary-admission-peer", "warmind-secondary-admission-peer", "strike-secondary-admission-peer":
		prerequisite = "restoration-secondary-setup"
	case "strike-peer-confirm":
		prerequisite = "restoration-member-7"
	case "strike-rocketyard-ready":
		prerequisite = "restoration-member-9"
	case "strike-secondary-rocketyard-ready":
		prerequisite = "restoration-secondary-authority-18"
	case "strike-rocketyard-clear":
		prerequisite = "strike-rocketyard-ready"
	case "strike-secondary-rocketyard-clear":
		prerequisite = "strike-secondary-rocketyard-ready"
	case "mothyards-primary-prepare":
		prerequisite = s.mothyardsBootstrapPrerequisite(1)
	case "mothyards-secondary-prepare":
		prerequisite = s.mothyardsBootstrapPrerequisite(2)
	case "restoration-setup":
		prerequisite = ""
	case "restoration-heartbeat-2":
		prerequisite = "restoration-heartbeat-1"
	case "restoration-authority-2":
		prerequisite = "restoration-heartbeat-2"
	case "restoration-authority-3":
		prerequisite = "restoration-authority-2"
	case "restoration-authority-4":
		prerequisite = "restoration-authority-3"
	case "restoration-authority-5":
		prerequisite = "restoration-authority-4"
	case "restoration-member-7", "restoration-handoff":
		prerequisite = "restoration-authority-5"
	case "restoration-member-9", "restoration-sense-start":
		prerequisite = "restoration-handoff"
	case "restoration-player-ready":
		prerequisite = "restoration-sense-start"
	case "restoration-steppes-authority-1":
		prerequisite = "restoration-player-ready"
	case "restoration-steppes-authority-2":
		prerequisite = "restoration-steppes-authority-1"
	case "restoration-opening-objective":
		prerequisite = s.mothyardsBootstrapPrerequisite(1)
	case "restoration-secondary-player-ready":
		prerequisite = "restoration-secondary-sense-ready"
	case "restoration-secondary-steppes-1":
		prerequisite = "restoration-secondary-player-ready"
	case "restoration-secondary-steppes-2":
		prerequisite = "restoration-secondary-steppes-1"
	case "restoration-secondary-setup":
		prerequisite = ""
	case "restoration-secondary-init":
		prerequisite = "restoration-secondary-setup"
	case "restoration-secondary-member-3", "restoration-secondary-authority-18", "restoration-secondary-sense-ready":
		prerequisite = "restoration-secondary-init"
	}
	if required, ok := mothyardsPrerequisites[name]; ok {
		prerequisite = required
	}
	// Dark Within's revision 7 acknowledges the peer publication, and may
	// arrive before the separate state-4 authority report on a live client.
	if a != nil && name == "restoration-member-7" {
		if a.kind == "warmind" {
			prerequisite = "warmind-admission-peer"
		}
		if a.kind == "dark-within" {
			prerequisite = "dark-within-admission-peer"
		}
		if a.kind == "devils-lair" {
			prerequisite = "strike-admission-peer"
		}
	}
	if prerequisite != "" && !s.restorationSent[prerequisite] {
		s.mu.Unlock()
		s.traceSelectedAccountResolution(req, ordinal, plain.Context, "restoration_bootstrap_out_of_order", []string{name}, nil)
		return nil
	}
	if s.restorationSent[name] {
		s.mu.Unlock()
		return nil
	}
	if s.restorationSent == nil {
		s.restorationSent = make(map[string]bool)
	}
	s.restorationSent[name] = true
	s.mu.Unlock()
	if req.Kind == SAJoinRequest {
		s.noteSelectedAccountSetup(fixture.CapturedRequestPayload, plain.Payload)
	}
	rawResponses := fixture.ResponsesForLiveRequest(plain.Payload)
	if s.warmindActive() && name == "restoration-heartbeat-2" && len(rawResponses) == 9 {
		// Warmind repeats the unchanged global/clock pair before admission.
		rawResponses = append(rawResponses[:3], rawResponses[5:]...)
	}
	responses := s.rewriteSelectedAccountResponsesWithSetup(rawResponses)
	responses, err = s.rewriteMothyardsPreparation(name, responses)
	if err != nil {
		return err
	}
	responses = s.rewriteRestorationSharedState(responses)
	s.mu.Lock()
	for i := range responses {
		// Keepalives continue while content loads. A late captured bootstrap
		// response must not reuse an envelope context or rewind sensor state.
		if responses[i].Context <= s.restorationWire().responseContext {
			responses[i].Context = s.restorationWire().responseContext + 1
		}
		s.restorationWire().responseContext = responses[i].Context
		body := responses[i].Body
		if responses[i].RowKind == SASensorAuthUpdate && len(body) >= 6 && body[1]&0x80 == 0 {
			seq := uint32(readMSBUintBits(body, 9, 32))
			if seq <= s.restorationWire().sensorSequence {
				seq = s.restorationWire().sensorSequence + 1
				writeMSBUintBits(body, 9, 32, uint64(seq))
			}
			s.restorationWire().sensorSequence = seq
		}
	}
	s.mu.Unlock()
	s.traceSelectedAccountResolution(req, ordinal, plain.Context, "fixture_burst", []string{name}, responses)
	if name == "mothyards-primary-prepare" && len(responses) == 3 {
		// Retail publishes peer membership first, then the account/world
		// wave 298 ms later (45252 -> 45262). Keep that commit boundary.
		if err := s.sendSelectedAccountResponsesAndWait(ctx, responses[:1]); err != nil {
			return err
		}
		if err := waitContext(ctx, 298*time.Millisecond); err != nil {
			return err
		}
		return s.sendSelectedAccountResponsesAndWait(ctx, responses[1:])
	}
	if name != "restoration-heartbeat-2" {
		if err := s.sendSelectedAccountResponsesAndWait(ctx, responses); err != nil {
			return err
		}
		if err := s.publishStrikeRows(ctx, responses, false); err != nil {
			return err
		}
		if a != nil && (name == "restoration-opening-objective" || a.kind == "devils-lair" && name == "restoration-player-ready") {
			return a.ready(ctx)
		}
		return nil
	}
	// Hardware interleaves main resource frames 1942/43/45 and 1947 with the
	// activity's frames 1932/37, 1946, 1950. Keep the initial sensor snapshot,
	// main activity ownership, and membership/global state in that order.
	if len(responses) != 7 {
		return fmt.Errorf("restoration heartbeat-2: unexpected response count %d", len(responses))
	}
	if err := s.sendSelectedAccountResponsesAndWait(ctx, responses[:3]); err != nil {
		return err
	}
	if err := s.sendRestorationPrep(ctx, ResourceFixtureTowerSoloActivityPrepOne, ResourceFixtureTowerSoloActivityPrepTwo, ResourceFixtureTowerSoloActivityPrepThree); err != nil {
		return err
	}
	if err := s.sendSelectedAccountResponsesAndWait(ctx, responses[3:6]); err != nil {
		return err
	}
	if err := s.sendRestorationPrep(ctx, ResourceFixtureTowerSoloActivityPrepFour); err != nil {
		return err
	}
	if err := s.sendSelectedAccountResponsesAndWait(ctx, responses[6:]); err != nil {
		return err
	}
	return s.publishStrikeRows(ctx, responses, false)
}

func (s *Session) sendRestorationPrep(ctx context.Context, names ...string) error {
	if s.server == nil || s.server.Registry == nil {
		return nil
	}
	captured, live, ok := s.selectedAccountSetupPayloads()
	if !ok {
		return fmt.Errorf("restoration activity prep requires a live join")
	}
	clocks := s.server.Registry.venusActivityPrepClocks(time.Now(), s.registryAccountID())
	for _, target := range s.server.Registry.sessionsForRole("main") {
		if !s.matchesActivityAccount(target) || (!s.strikeGuest && s.missionInstance() != nil && target.missionInstance() != s.missionInstance()) {
			continue
		}
		messages, err := target.liveSequenceResourceFixtureMessages(ctx, names...)
		if err != nil {
			return err
		}
		for i := range messages {
			// This helper rewrites common activity instance identity/time fields;
			// both its reference and live join come from Restoration here.
			if payload, changed := rewriteVenusActivityPrepResourcePayload(messages[i].payload, captured, live, clocks); changed {
				messages[i].payload = payload
			}
		}
		if err := target.enqueueBatchAndWait(ctx, messages); err != nil {
			return err
		}
	}
	return nil
}

// Keep the two activity sockets' references distinct but tied to the same
// live player. Other connection tokens in captured state are not this
// response envelope's token and therefore need an additional rewrite.
func (s *Session) rewriteRestorationSharedState(responses []SelectedAccountResponse) []SelectedAccountResponse {
	responses = s.rewriteSelectedAccountResponsesWithClientPeerRecord(responses)
	if activity := s.missionInstance(); s.strikeActive() || activity != nil && (activity.kind == "restoration" || activity.kind == "warmind") {
		if _, live, ok := s.selectedAccountSetupPayloads(); ok {
			if req, err := ParseSelectedAccountRequest(live); err == nil {
				_, data, valid := selectedAccountSchemaBody(req)
				if valid {
					for i := range responses {
						// Story missions need the same packed character-key binding,
						// while its existing membership slot mapping remains separate.
						if responses[i].RowKind == SASensorAuthUpdate || s.strikeActive() {
							responses[i] = projectStrikeIdentity(responses[i], data)
						}
					}
				}
			}
		}
	}
	if s.server == nil || s.server.Registry == nil {
		return s.observeStrikeBootstrap(responses)
	}
	for _, other := range s.server.Registry.sessionsForRole("activity") {
		if other == s || !s.matchesActivityAccount(other) || !other.restorationSelectionActive() || other.missionInstance() != s.missionInstance() {
			continue
		}
		captured, live, ok := other.selectedAccountSetupPayloads()
		if !ok {
			continue
		}
		a, err := ParseSelectedAccountRequest(captured)
		if err != nil {
			continue
		}
		b, err := ParseSelectedAccountRequest(live)
		if err != nil {
			continue
		}
		for i := range responses {
			if selectedAccountTokensCanRewrite(a.ServiceToken[:], b.ServiceToken[:]) {
				responses[i].Body = append([]byte(nil), responses[i].Body...)
				// Membership worldPeer.Owner and authority identity fields are
				// bit-packed; byte-only replacement leaves captured stream IDs.
				replaceAllEqualLengthBits(responses[i].Body, a.ServiceToken[:], b.ServiceToken[:])
			}
		}
	}
	return s.observeStrikeBootstrap(responses)
}

// Shared snapshots must contain live references to both streams. Caching before
// the cross-stream rewrite retained captured service identities in membership,
// even though the host received rewritten rows. A later guest snapshot then
// disagreed with the destination identity already negotiated over P2P.
func (s *Session) observeStrikeBootstrap(responses []SelectedAccountResponse) []SelectedAccountResponse {
	if admission := s.strikeAdmission(); admission != nil {
		for i := range responses {
			responses[i] = admission.bootstrap(responses[i])
		}
		responses = s.projectStrikeWorldRows(responses)
	}
	return responses
}
