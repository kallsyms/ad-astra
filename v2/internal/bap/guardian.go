package bap

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/db"
)

// The intro capture starts with an unarmed level-one Titan and includes the
// first Khvostov grant. Fixtures are selected by live admission/mission cues;
// catwalk scene uses a bounded relative schedule after its live entry cue.
const guardianSource = "captures/ps3/analysis/guardian-intro/reassembled-full-mission.jsonl"

var guardianDirectorSelectionRaw = []byte{0x08, 0x89, 0xdd, 0xb6, 0xf0, 0x06, 0x10, 0xf4, 0xb3, 0xa6, 0xa4, 0x06}

func init() {
	directorActivityStatusFixtureDefs["guardian-director"] = directorActivityStatusFixtureDef{name: "guardian-director", source: guardianSource, frameOrder: 459, subtype: DirectorActivitySubtypeDirectorSelection}
	for name, frame := range map[string]int{
		"guardian-bootstrap": 374, "guardian-inventory": 403,
		"guardian-sync-1": 434, "guardian-0069": 441, "guardian-0068": 453, "guardian-sync-2": 460,
		"guardian-ack-1": 467, "guardian-ack-2": 468, "guardian-post-1": 475, "guardian-post-2": 476,
		"guardian-prep-1": 519, "guardian-prep-2": 520, "guardian-prep-3": 522, "guardian-prep-4": 523,
		"guardian-grant-p0": 1201, "guardian-grant-p4": 1202, "guardian-equip-p4": 1204,
		"guardian-sync-4": 532, "guardian-sync-5a": 612, "guardian-sync-5b": 613,
	} {
		resourceFixtureDefs[name] = resourceFixtureDef{name: name, sourcePath: guardianSource, frameOrder: frame}
	}
	for name, pair := range map[string][2]int{
		"guardian-setup": {497, 3}, "guardian-heartbeat-1": {511, 5}, "guardian-heartbeat-2": {514, 7},
		"guardian-authority-1": {535, 12}, "guardian-authority-2": {541, 14}, "guardian-keepalive": {548, 16},
		"guardian-initial-state": {551, 19}, "guardian-authority-3": {564, 22}, "guardian-authority-4": {575, 27},
	} {
		selectedAccountFixtureDefs[name] = selectedAccountBurstDef{name: name, source: guardianSource, conn: 1, frameOrder: pair[0], context: uint32(pair[1])}
	}
	selectedAccountFixtureDefs["guardian-player-ready"] = selectedAccountBurstDef{name: "guardian-player-ready", source: guardianSource, conn: 1, frameOrder: 598, context: 29, responseFrameOrder: 600}
	selectedAccountFixtureDefs["guardian-player-started"] = selectedAccountBurstDef{name: "guardian-player-started", source: guardianSource, conn: 1, frameOrder: 603, context: 32}
	for name, pair := range map[string][3]int{
		"guardian-cinematic-1-ended": {618, 34, 0}, "guardian-cinematic-1-retired": {621, 35, 0},
		"guardian-cinematic-2-ended": {672, 46, 0}, "guardian-cinematic-2-retired": {677, 47, 0},
		"guardian-gameplay-snapshot": {691, 50, 696}, "guardian-gameplay-requested": {699, 53, 704},
		"guardian-gameplay-ownership": {700, 56, 0}, "guardian-gameplay-content": {718, 60, 0}, "guardian-gameplay-spawn": {737, 66, 0},
		"guardian-wall-requested": {892, 106, 0}, "guardian-wall-prepared": {901, 109, 0}, "guardian-wall-loading": {931, 117, 0},
		"guardian-wall-snapshot": {995, 133, 0}, "guardian-wall-ownership": {1002, 139, 0},
		"guardian-wall-current":    {1061, 159, 0},
		"guardian-gameplay-loaded": {713, 58, 0}, "guardian-gameplay-current": {728, 61, 0},
	} {
		selectedAccountFixtureDefs[name] = selectedAccountBurstDef{name: name, source: guardianSource, conn: 1, frameOrder: pair[0], context: uint32(pair[1]), responseFrameOrder: pair[2]}
	}

}

func (s *Session) guardianIntro(ctx context.Context) bool {
	// An admitted intro stream must finish its cinematic/results handshake
	// even after durable completion stops future logins auto-launching it.
	if s.role == "activity" {
		if a := s.missionInstance(); a != nil && a.kind == "guardian-intro" {
			return true
		}
	}
	if s.server == nil || s.server.Store == nil {
		return false
	}
	_, c, err := s.server.Store.SelectedAccount(ctx)
	return err == nil && characterProgressionMap(ctx, s.server.Store, c.ID)["guardian_intro"] == true
}

func (s *Session) handleGuardianGenerated(ctx context.Context, token uint16, responseContext uint32) (bool, error) {
	if !s.guardianIntro(ctx) {
		return false, nil
	}
	var names []string
	switch token {
	case GeneratedTokenSummary:
		frame := 446
		fixture, ok, err := loadGeneratedResponseFixtureDef(generatedResponseDef{name: "guardian", source: guardianSource, frameOrder: frame, token: token})
		if err != nil {
			return true, err
		}
		if !ok {
			return true, fmt.Errorf("guardian summary unavailable")
		}
		return true, s.sendEncrypted(ctx, MsgGeneratedResponse, responseContext, s.projectGeneratedFixturePayload(token, fixture.Payload))
	case GeneratedTokenSelectCharacter:
		_, c, err := s.server.Store.SelectedAccount(ctx)
		if err != nil {
			return true, err
		}
		items, err := s.server.Store.ItemsForCharacter(ctx, c.ID)
		if err != nil {
			return true, err
		}
		for _, item := range items {
			if item.Bucket == "primary" && item.Container == "equipped" {
				names = []string{"guardian-grant-p0", "guardian-equip-p4"}
				break
			}
		}
	case 0x0069:
		names = []string{"guardian-0069"}
	case 0x0068:
		names = []string{"guardian-0068"}
	default:
		return false, nil
	}
	if err := s.sendResourceFixtures(ctx, names...); err != nil {
		return true, err
	}
	return true, s.sendEncrypted(ctx, MsgGeneratedResponse, responseContext, NewGeneratedStatus(token, (s.peekResourceSequence()-1)<<4).Marshal())
}

func (s *Session) handleGuardianSelectedAccount(ctx context.Context, plain Plaintext, req SelectedAccountRequest, ordinal int) error {
	if err := s.guardianActivityInput(ctx, req); err != nil {
		return err
	}
	if err := s.advanceGuardianScene(ctx, req, time.Now()); err != nil {
		return err
	}
	if req.Kind == SAKind06 {
		if err := s.guardianDropshipInput(ctx, req); err != nil {
			return err
		}
		if err := s.guardianSensedTrafficStatus(ctx, req, time.Now()); err != nil {
			return err
		}
	}
	schema := plain.Payload[21:]
	if handled, err := s.handleGuardianFinalLoad(ctx, req, schema); handled || err != nil {
		return err
	}
	if handled, err := s.handleGuardianBubble(ctx, req, schema); handled || err != nil {
		return err
	}
	name := ""
	switch req.Kind {
	case SAKind06:
		if guardianGhostStateAcknowledged(schema) {
			s.mu.Lock()
			ready := s.restorationSent["guardian-effect/ghost-response"]
			s.mu.Unlock()
			if ready {
				if err := s.sendGuardianEffect(ctx, req, "ghost-release"); err != nil {
					return err
				}
				s.mu.Lock()
				if s.guardianLightsStarted.IsZero() {
					s.guardianLightsStarted = time.Now()
				}
				s.mu.Unlock()
			}
		}
		if phase, ok := guardianPlayerAdmission(schema); ok {
			name = "guardian-player-" + phase
		}
		if _, ok := decodeGuardianObjectReport(schema); ok {
			s.mu.Lock()
			ready := s.restorationSent["guardian-wall-current"] && s.restorationSent["guardian-effect/encounter-entered"]
			s.mu.Unlock()
			if ready {
				return s.sendGuardianEffect(ctx, req, "encounter-object-response")
			}
		}
	case SAIncident:
		key, err := s.guardianCharacterKey(ctx)
		if err != nil {
			return err
		}
		name = guardianCinematicIncident(schema, key)
		if name == "" {
			return s.handleGuardianIncident(ctx, req, schema)
		}
	case SAJoinRequest:
		if ordinal == 1 {
			name = "guardian-setup"
		}
	case SASendClientHeartbeat:
		if ordinal <= 2 {
			name = fmt.Sprintf("guardian-heartbeat-%d", ordinal)
		}
	case SelectedAccountKind(0x1a):
		name = "guardian-gameplay-ownership"
		s.mu.Lock()
		if s.restorationSent["guardian-wall-snapshot"] {
			name = "guardian-wall-ownership"
		}
		s.mu.Unlock()
	case SelectedAccountKind(0x11):
		s.mu.Lock()
		loaded := s.restorationSent["guardian-gameplay-loaded"]
		s.mu.Unlock()
		if loaded && len(schema) == 8 && readMSBUintBits(schema, 32, 32) == 0x8000000e {
			name = "guardian-gameplay-content"
		}
	case SAClientAuthoritativeDataUpdate:
		if goal, ok := decodeGuardianLoadGoal(schema); ok {
			s.mu.Lock()
			s.guardianLoadGoal = &goal
			s.mu.Unlock()
			if goal.State == 0 {
				name = "guardian-gameplay-spawn"
			}
		}
		if len(schema) == 2 && schema[0] == 0xa1 && schema[1] == 0x20 {
			s.mu.Lock()
			spawned := s.restorationSent["guardian-gameplay-spawn"]
			wall := s.restorationSent["guardian-wall-requested"]
			s.mu.Unlock()
			if spawned && !wall {
				return s.sendGuardianEffect(ctx, req, "ready")
			}
		}
		s.noteSelectedAccountClientPeerRecord(plain.Payload)
		if d, ok := guardianAuthorityPrefix(schema); ok {
			s.mu.Lock()
			wall := s.restorationSent["guardian-wall-requested"]
			s.mu.Unlock()
			switch {
			case d.OtherFlags != nil && *d.OtherFlags == 1:
				name = "guardian-authority-3"
			case d.Requested != nil && d.Requested.Index == 24 && d.State != nil && *d.State == 1:
				name = "guardian-wall-requested"
			case wall && d.Requested == nil && d.State != nil && *d.State == 1:
				name = "guardian-wall-current"
			case wall && d.State != nil && (*d.State == 2 || *d.State == 3):
				if *d.State == 2 {
					name = "guardian-wall-prepared"
				} else {
					name = "guardian-wall-loading"
				}

			case d.Requested != nil && d.Requested.Index == 112 && d.Requested.Hash == 0xeaec2335 && d.State != nil && *d.State == 2:
				name = "guardian-gameplay-requested"
			case d.Current != nil && d.Current.Index == 112 && d.Current.Hash == 0xeaec2335:
				name = "guardian-gameplay-current"
			case d.Requested != nil && d.Requested.Index == 113 && d.Requested.Hash == 0xeaec2335 && d.State != nil && *d.State == 2:
				name = "guardian-authority-1"
			case d.State != nil && *d.State == 4:
				name = "guardian-authority-2"
				s.mu.Lock()
				if s.restorationSent["guardian-gameplay-requested"] {
					name = "guardian-gameplay-loaded"
				}
				s.mu.Unlock()
			case d.Current != nil && d.Current.Index == 113 && d.Current.Hash == 0xeaec2335 && d.State != nil && *d.State == 0:
				name = "guardian-authority-4"
			}
		}
	case SelectedAccountKind(0x20):
		name = "guardian-initial-state"
		s.mu.Lock()
		if s.restorationSent["guardian-cinematic-2-retired"] {
			name = "guardian-gameplay-snapshot"
		}
		if s.restorationSent["guardian-wall-loading"] {
			name = "guardian-wall-snapshot"
		}
		s.mu.Unlock()
	case SAActivityClientKeepaliveRequest:
		s.mu.Lock()
		ready := s.restorationSent["guardian-setup"]
		var responses []SelectedAccountResponse
		if ready {
			responses = []SelectedAccountResponse{s.restorationWire().sensorResponse(req.ServiceToken, newSelectedAccountMinimalStatusResponse(req).Body)}
		}
		s.mu.Unlock()
		if ready {
			return s.sendSelectedAccountResponsesAndWait(ctx, responses)
		}
	}
	if name == "" {
		s.traceSelectedAccountResolution(req, ordinal, plain.Context, "guardian_unhandled_or_silent", nil, nil)
		return nil
	}
	fixture, ok, err := LoadSelectedAccountBurstFixture(name)
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("guardian fixture %s unavailable", name)
	}
	if req.Kind != fixture.RequestKind || (len(req.Body) != fixture.RequestBodyLen && !strings.HasPrefix(name, "guardian-authority-") && !strings.HasPrefix(name, "guardian-gameplay-") && !strings.HasPrefix(name, "guardian-wall-")) {
		return nil
	}
	if req.Kind == SASendClientHeartbeat && !selectedAccountHeartbeatPayloadsMatch(fixture.CapturedRequestPayload, plain.Payload) {
		return nil
	}
	s.mu.Lock()
	prerequisite := "guardian-setup"
	switch name {
	case "guardian-setup":
		prerequisite = ""
	case "guardian-heartbeat-2":
		prerequisite = "guardian-heartbeat-1"
	case "guardian-initial-state":
		prerequisite = "guardian-authority-2"
	case "guardian-authority-3":
		prerequisite = "guardian-initial-state"
	case "guardian-authority-2":
		prerequisite = "guardian-authority-1"
	case "guardian-cinematic-1-ended", "guardian-cinematic-1-retired", "guardian-cinematic-2-ended", "guardian-cinematic-2-retired":
		prerequisite = "guardian-player-started"
	case "guardian-gameplay-snapshot":
		prerequisite = "guardian-cinematic-2-retired"
	case "guardian-wall-requested":
		prerequisite = "guardian-gameplay-current"
	case "guardian-wall-prepared", "guardian-wall-loading":
		prerequisite = "guardian-wall-requested"
	case "guardian-wall-snapshot":
		prerequisite = "guardian-wall-loading"
	case "guardian-wall-ownership":
		prerequisite = "guardian-wall-snapshot"
	case "guardian-wall-current":
		prerequisite = "guardian-wall-ownership"
	case "guardian-gameplay-ownership":
		prerequisite = "guardian-gameplay-snapshot"
	case "guardian-gameplay-content":
		prerequisite = "guardian-gameplay-loaded"
	case "guardian-gameplay-spawn":
		prerequisite = "guardian-effect/encounter-loaded"
	case "guardian-gameplay-requested":
		prerequisite = "guardian-gameplay-snapshot"
	case "guardian-gameplay-loaded":
		prerequisite = "guardian-gameplay-requested"
	case "guardian-gameplay-current":
		prerequisite = "guardian-gameplay-loaded"
	case "guardian-player-ready":
		prerequisite = "guardian-authority-4"
	case "guardian-player-started":
		prerequisite = "guardian-player-ready"
	case "guardian-authority-4":
		prerequisite = "guardian-authority-3"
	}
	if prerequisite != "" && !s.restorationSent[prerequisite] {
		s.mu.Unlock()
		return nil
	}
	if s.restorationSent[name] {
		s.mu.Unlock()
		return nil
	}
	if name != "guardian-setup" && !s.restorationSent["guardian-setup"] {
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
	responses := s.rewriteSelectedAccountResponsesWithSetup(fixture.ResponsesForLiveRequest(plain.Payload))
	responses = s.rewriteSelectedAccountResponsesWithClientPeerRecord(responses)
	responses, err = s.rewriteGuardianCharacter(ctx, responses)
	if err != nil {
		return err
	}
	responses = s.rewriteGuardianGoals(responses)
	// The C1a acknowledgment owns the transfer completion. The delayed
	// requested-state fixture overlaps this captured response group.
	if name == "guardian-gameplay-requested" {
		return nil
	}

	s.mu.Lock()
	for i := range responses {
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
	slog.Info("guardian transition", "phase", name, "responses", len(responses))
	s.traceSelectedAccountResolution(req, ordinal, plain.Context, "fixture_burst", []string{name}, responses)
	if name == "guardian-heartbeat-2" {
		if len(responses) != 7 {
			return fmt.Errorf("guardian heartbeat-2 response count %d", len(responses))
		}
		if err := s.sendSelectedAccountResponsesAndWait(ctx, responses[:6]); err != nil {
			return err
		}
		if err := s.sendRestorationPrep(ctx, "guardian-prep-1", "guardian-prep-2", "guardian-prep-3", "guardian-prep-4"); err != nil {
			return err
		}
		responses = responses[6:]
	}
	if err := s.sendSelectedAccountResponsesAndWait(ctx, responses); err != nil {
		return err
	}
	return nil
}

func (s *Session) handleGuardianIncident(ctx context.Context, req SelectedAccountRequest, schema []byte) error {
	x, err := DecodeStoryIncident(schema)
	if err != nil {
		return nil
	}
	characterKey, sensor, err := DecodeSensorIncident2665(x)
	if err != nil {
		return nil
	}
	slog.Info("guardian sensor incident", "sensor", sensor, "character", fmt.Sprintf("%016x", characterKey))
	liveKey, err := s.guardianCharacterKey(ctx)
	if err != nil {
		return err
	}
	if characterKey != liveKey {
		return nil
	}
	effects := map[StorySensorKey]string{
		{0xecf574b5, 29, 31}: "encounter-loaded",
		{0x992bb471, 29, 42}: "outside", {0x992bb471, 29, 30}: "inside",
		{0xfc0e45a3, 29, 105}: "enemy-introduction", {0xfc0e45a3, 29, 122}: "encounter-entered",
		{0xfc0e45a3, 29, 121}: "weapon-available",
		{0x992bb471, 29, 37}:  "weapon-approach",
		{0x992bb471, 29, 34}:  "weapon-objective",
	}
	if effect, ok := guardianCombatEffects[sensor]; ok {
		return s.sendGuardianEffect(ctx, req, effect)
	}
	if effect, ok := effects[sensor]; ok {
		if err := s.sendGuardianEffect(ctx, req, effect); err != nil {
			return err
		}
		if effect == "weapon-objective" {
			s.mu.Lock()
			if s.restorationSent["guardian-effect/weapon-objective"] && s.guardianSceneStarted.IsZero() {
				s.guardianSceneStarted = time.Now()
			}
			s.mu.Unlock()
		}
		return nil
	}
	if sensor != (StorySensorKey{Key: 0x992bb471, Variant: 29, Index: 35}) {
		return nil
	}
	s.mu.Lock()
	ready := s.restorationSent["guardian-effect/weapon-available"] && s.restorationSent["guardian-effect/pickup-armed"]
	sent := s.restorationSent["guardian-weapon-granted"]
	s.mu.Unlock()
	if !ready || sent {
		return nil
	}
	account, character, err := s.server.Store.SelectedAccount(ctx)
	if err != nil {
		return err
	}
	if fmt.Sprintf("%016x", characterKey) != character.RuntimeKeyHex {
		return nil
	}
	keyHash := sha256.Sum256([]byte("guardian-first-weapon/" + account.ID + "/" + character.ID))
	key := fmt.Sprintf("%016x", binary.BigEndian.Uint64(keyHash[:8])&0x0fffffffffffffff|0x6000000000000000)
	// Upgrade a previous local demo grant without duplicating its item.
	if old, e := s.server.Store.ItemByRuntimeKey(ctx, "60000019d4579372"); e == nil && old.CharacterID == character.ID && old.OwnerAccountID == account.ID {
		key = old.RuntimeKeyHex
	}
	meta0, meta1 := 1, 14
	granted, err := s.server.Store.GrantMissionWeaponOnce(ctx, db.GrantItemInput{
		OwnerAccountID: account.ID, CharacterID: character.ID, RuntimeKeyHex: key,
		PublicHash: 0x1cba8a98, RawBAPKind: 0x8e0e, Name: "KHVOSTOV 7G-02", Bucket: "primary", PowerLevel: 5, StackCount: 1,
		SelectedRef: &db.SelectedItemReferenceInput{Slot: 93, SelectedCount: 15, Meta0: &meta0, Meta1: &meta1, Source: guardianSource + ":1201"},
	})
	if err != nil {
		return err
	}
	// Investment lives on the main connection even though the cue arrived from
	// the activity. Publish grant, selected-item reference, and equip in order.
	for _, main := range s.server.Registry.sessionsForRole("main") {
		if main.registryAccountID() != s.registryAccountID() || main.closed.Load() {
			continue
		}
		selected, e := main.selectedCharacterID(ctx)
		if e != nil {
			return e
		}
		if selected != character.ID {
			continue
		}
		data, _ := json.Marshal(map[string]string{"character_id": character.ID})
		if err := main.pushAPIInventory(ctx, DebugEvent{Type: "api_inventory_sync", Payload: data}); err != nil {
			return err
		}
	}
	s.mu.Lock()
	s.restorationSent["guardian-weapon-granted"] = true
	s.mu.Unlock()
	slog.Info("guardian first weapon granted", "character", character.ID, "new_item", granted)
	return s.sendGuardianEffect(ctx, req, "weapon-acquired")
}

// C15 may append goal-member changes after its authority delta. Decode only
// the complete prefix used for admission; no claim is made about that tail.
func guardianAuthorityPrefix(schema []byte) (bubbleDelta, bool) {
	r := newBubbleReader(schema)
	if !r.bit() {
		return bubbleDelta{}, false
	}
	r.absent() // Identity updates are not admission triggers.
	if !r.bit() {
		return bubbleDelta{}, false
	}
	d := bubbleDelta{Current: readBubbleReference(r), Requested: readBubbleReference(r)}
	if r.bit() {
		v := byte(r.u(8))
		d.Flags = &v
	}
	if r.bit() {
		v := byte(r.u(8))
		d.OtherFlags = &v
	}
	if r.bit() {
		v := int8(r.u(3)) - 1
		d.State = &v
	}
	return d, r.err == nil
}

// A single family-12 player sense record (80802c30), with empty nested
// arrays, is the observed admission shape. Keep the opaque fields bounded;
// readiness is root.0.2 and the following started flag is root.0.3.
func guardianPlayerAdmission(data []byte) (string, bool) {
	if len(data) != 43 {
		return "", false
	}
	// This auxiliary enum is not the ready/started cue. The capture has 2,
	// pre-build loading has 1, and the initialized Warlock reports 4. Accept
	// those observed variants independently of the admission bit. Its full
	// semantic mapping remains unconfirmed.
	state := readMSBUintBits(data, 134, 3)
	health := readMSBUintBits(data, 142, 32)
	// 80800540.6 is a separate two-bit player metadata enum. The male
	// capture sends1; the live female character sends2. It is not readiness.
	metadata := readMSBUintBits(data, 137, 2)
	if metadata != 1 && metadata != 2 {
		return "", false
	}
	if (state != 1 && state != 2 && state != 4) || (health != 0 && health != 0x3f800000) {
		return "", false
	}
	template, _ := decodeEmbeddedHex("8028f0d81c03600170000001d02393b8b120fe000000000000000000000000060000080000000000000010")
	for bit := 0; bit < len(data)*8; bit++ {
		if bit == 0 || bit == 132 || (bit >= 134 && bit < 139) || (bit >= 142 && bit < 174) || (bit >= 308 && bit < 340) {
			continue
		}
		if readMSBUintBits(data, bit, 1) != readMSBUintBits(template, bit, 1) {
			return "", false
		}
	}
	if readMSBUintBits(data, 132, 1) == 1 {
		return "started", true
	}
	return "ready", true
}

// Cinematic notifications share the sensor-instance envelope. Only the two
// intro movie sensors and their captured ended/retired events are supported.
func guardianCinematicIncident(schema []byte, characterKey uint64) string {
	x, err := DecodeStoryIncident(schema)
	if err != nil || len(x.Events) != 1 || len(x.Arguments) != 0 || len(x.Payload) != 53 {
		return ""
	}
	p := x.Payload
	if readMSBUintBits(p, 35, 64) != characterKey || readMSBUintBits(p, 303, 32) != 0x992bb471 || readMSBUintBits(p, 335, 7) != 7 {
		return ""
	}
	index := int(readMSBUintBits(p, 342, 16)) - 32768
	if index != 1 && index != 2 && index != 29 {
		return ""
	}
	phase := ""
	switch x.Events[0] {
	case 1393:
		phase = "ended"
	case 734:
		phase = "retired"
	default:
		return ""
	}
	return fmt.Sprintf("guardian-cinematic-%d-%s", index, phase)
}
