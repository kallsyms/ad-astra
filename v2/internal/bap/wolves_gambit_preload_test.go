package bap

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"maps"
	"math"
	"os"
	"reflect"
	"sync"
	"testing"
	"time"
)

// Literal typed offsets bind the allocated current-world public gate. The
// placement's DeviceGroup wrapper needs no interaction entity to set targets.
// Future private nutblocks are distinct source objects, not this entrance.
func TestWolvesGambitPreloadDeclaredCurrentPublicGate(t *testing.T) {
	blob, err := os.ReadFile("testdata/wolves-gambit-passive-door-contract.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Rows []struct {
			Tag, SHA256                  string
			Raw                          string `json:"raw_hex"`
			Root, Placement, Initializer int
			Position                     [3]float32
			Template                     string
			DeviceGroup                  string `json:"device_group"`
		}
		Entity struct {
			SHA256 string
			Raw    string `json:"raw_hex"`
		}
		DeviceComponent struct {
			SHA256 string
			Raw    string `json:"raw_hex"`
		} `json:"device_component"`
	}
	if err := json.Unmarshal(blob, &fixture); err != nil || len(fixture.Rows) != 1 {
		t.Fatal("source fixture", err)
	}
	decode := func(rawHex, wantHash string) []byte {
		t.Helper()
		raw, err := hex.DecodeString(rawHex)
		if err != nil || len(raw) < 128 {
			t.Fatal("source bytes", err)
		}
		hash := sha256.Sum256(raw)
		if hex.EncodeToString(hash[:]) != wantHash {
			t.Fatal("source hash")
		}
		return raw
	}
	row := fixture.Rows[0]
	raw := decode(row.Raw, row.SHA256)
	word := func(offset int) uint32 { return binary.BigEndian.Uint32(raw[offset : offset+4]) }
	if row.Tag != "80ff54ae" || row.Root != 820 || row.Placement != 960 || row.Initializer != 1092 ||
		word(816) != 0x808007dd || word(820) != 0x80ff54ae || word(824) != 0x40 || word(828) != 0x8080092e ||
		word(856) != 0x726e51de || word(860) != 0x04000000 || word(864) != 28 ||
		word(876) != 0x80800387 || word(880) != 0x808007d9 || word(968) != 0x80800906 || word(960) != 0x80ffa064 ||
		row.Template != "80ffa064" || word(1088) != 0x808028fa || word(1092) != 0 || word(1096) != 0 {
		t.Fatal("literal current map/controller/placement/device initializer association")
	}
	for axis := range 3 {
		if math.Float32frombits(word(992+axis*4)) != row.Position[axis] {
			t.Fatal("source position", axis)
		}
	}
	nameOffset := 1100 + int(int32(word(1100)))
	nameBytes := append([]byte(row.DeviceGroup), 0)
	if row.DeviceGroup != "vex_warp_ruins_gate" || nameOffset < 0 || nameOffset+len(nameBytes) > len(raw) ||
		!bytes.Equal(raw[nameOffset:nameOffset+len(nameBytes)], nameBytes) {
		t.Fatal("typed named device-group binding")
	}
	entity := decode(fixture.Entity.Raw, fixture.Entity.SHA256)
	entityWord := func(offset int) uint32 { return binary.BigEndian.Uint32(entity[offset : offset+4]) }
	if entityWord(16) != 2 || entityWord(92) != 0x80800184 || entityWord(96) != 2 || entityWord(100) != 0x80800715 ||
		entityWord(112) != 0x80aad787 || entityWord(124) != 0x80aad785 {
		t.Fatal("placement ordinal0 is not the declared device wrapper")
	}
	component := decode(fixture.DeviceComponent.Raw, fixture.DeviceComponent.SHA256)
	componentWord := func(offset int) uint32 { return binary.BigEndian.Uint32(component[offset : offset+4]) }
	if componentWord(56) != 0x808028fa || componentWord(76) != 0x808028ef || componentWord(1200) != 0x808025e3 {
		t.Fatal("DeviceGroup initial/runtime/definition classes")
	}
	commands := wolvesGambitPublicGateConstructors()
	if len(commands) != 1 {
		t.Fatal("preload must publish only the current public gate")
	}
	key, err := commands[0].sensorKey("wolves-gambit")
	if err != nil || key != (StorySensorKey{0x726e51de, 4, 0}) || key != wolvesGambitDoorKeys()[0] {
		t.Fatal("actual serving name/source key", key, err)
	}
	scene, err := destinationPackageScene("wolves-gambit", 224)
	if err != nil {
		t.Fatal(err)
	}
	definition, err := scene.sensorNamed("726e51de", commands[0].Name, 4)
	if err != nil || definition.Global || definition.Name != "vex_infinity_portal_gate" {
		t.Fatal("current local ownership", definition, err)
	}
}

type wolvesPreloadWrite struct {
	messages []outboundMessage
	err      error
}

type wolvesPreloadWriter struct {
	mu             sync.Mutex
	writes         []wolvesPreloadWrite
	before, during func(*Session)
	fail           bool
	guarded        bool
	physicalWrites int
	current        *Session
}

// Only opt-in guarded batches are faulted or observed. Ordinary leased C03,
// membership, readiness and baseline writes continue through writeMessages.
type wolvesPreloadConn struct {
	*storyPartialWriteConn
	control *wolvesPreloadWriter
}

func (c *wolvesPreloadConn) Write(data []byte) (int, error) {
	c.control.mu.Lock()
	guarded, session := c.control.guarded, c.control.current
	if guarded {
		c.control.physicalWrites++
	}
	hook, fail := c.control.during, c.control.fail
	if guarded {
		c.control.during = nil
	}
	c.control.mu.Unlock()
	if guarded && hook != nil {
		hook(session)
	}
	if guarded && fail {
		return len(data) / 2, io.ErrClosedPipe
	}
	return len(data), nil
}

func startWolvesPreloadWriter(t *testing.T, session *Session, control *wolvesPreloadWriter) {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	session.lifetime = ctx
	session.conn = &wolvesPreloadConn{storyPartialWriteConn: &storyPartialWriteConn{}, control: control}
	session.cryptoReady, session.crypto = true, newSessionCryptoFromPlaintext(sessionPlaintext())
	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			select {
			case <-ctx.Done():
				return
			case batch := <-session.outbound:
				guarded := false
				if len(batch.messages) != 0 && batch.messages[0].missionPublication != nil {
					for _, guard := range batch.messages[0].missionPublication.guards {
						// Other legitimate scene/presentation publications can
						// now carry their own guards. Fault and observe only
						// this test's exact speculative-door producer scope.
						if _, preload := guard.(wolvesGambitDoorPreloadScope); preload {
							guarded = true
						}
					}
				}
				control.mu.Lock()
				control.guarded, control.current = guarded, session
				hook := control.before
				if guarded {
					control.before = nil
				}
				control.mu.Unlock()
				if guarded && hook != nil {
					hook(session)
				}
				err := session.writeMessages(batch.messages)
				if guarded {
					control.mu.Lock()
					control.writes = append(control.writes, wolvesPreloadWrite{messages: append([]outboundMessage(nil), batch.messages...), err: err})
					control.mu.Unlock()
				}
				if batch.done != nil {
					batch.done <- err
				}
			}
		}
	}()
	t.Cleanup(func() { cancel(); <-done; session.retireSelectedAccountCore() })
}

func (control *wolvesPreloadWriter) captured() []wolvesPreloadWrite {
	control.mu.Lock()
	defer control.mu.Unlock()
	return append([]wolvesPreloadWrite(nil), control.writes...)
}

func (control *wolvesPreloadWriter) physicalCount() int {
	control.mu.Lock()
	defer control.mu.Unlock()
	return control.physicalWrites
}

func (control *wolvesPreloadWriter) configure(fail bool, before, during func(*Session)) {
	control.mu.Lock()
	defer control.mu.Unlock()
	control.fail, control.before, control.during = fail, before, during
}

type wolvesPreloadTrial struct {
	activity *activityInstance
	primary  *Session
	join     SelectedAccountRequest
	writer   *wolvesPreloadWriter
}

// This uses the ordinary account/service lease and C03 handler. Initial24 and
// the actual Current224/source content28 Ready/Started are supplied as separate
// inputs. No core, mission phase, request, lifetime or readiness is seeded.
func newWolvesPreloadTrial(t *testing.T) wolvesPreloadTrial {
	t.Helper()
	previous, existed := activityDefinitions[wolvesGambitSelection]
	activityDefinitions[wolvesGambitSelection] = wolvesGambitDefinition()
	t.Cleanup(func() {
		if existed {
			activityDefinitions[wolvesGambitSelection] = previous
		} else {
			delete(activityDefinitions, wolvesGambitSelection)
		}
	})
	main := newPeerPublicationSession(t, NewRegistry(), nil, t.Name())
	main.outbound = make(chan outboundBatch, 8)
	startTriggerAdmissionWriter(t, main)
	if _, err := main.resourceActivity.selectActivity(wolvesGambitSelection); err != nil {
		t.Fatal(err)
	}
	if err := main.selectMissionInstance(t.Context(), true, 1, wolvesGambitSelection); err != nil {
		t.Fatal(err)
	}
	activity := main.missionInstance()
	t.Cleanup(activity.cancelMissionDeadline)
	account, character, err := main.accountProjectionState(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	accountKey, err := parseHexUint64(account.ParentKeyHex)
	if err != nil {
		t.Fatal(err)
	}
	characterKey, err := parseHexUint64(character.RuntimeKeyHex)
	if err != nil {
		t.Fatal(err)
	}
	primary := &Session{id: "wolves-preload-primary", role: "activity", server: main.server,
		authenticatedAccountID: main.authenticatedAccountID, outbound: make(chan outboundBatch, 8)}
	control := &wolvesPreloadWriter{}
	startWolvesPreloadWriter(t, primary, control)
	main.server.Registry.register(primary)
	if err := primary.issueActivityServiceLease(nil); err != nil {
		t.Fatal(err)
	}
	token := primary.currentServiceToken()
	join := SelectedAccountJoin{ServiceToken: binary.BigEndian.Uint64(token[:]), Identity: SelectedAccountJoinIdentity{
		AccountKey: accountKey, CharacterKey: characterKey, HardwareID: [8]byte{1, 2, 3, 4, 5, 6, 7, 8}, ConnectionIdentity: 22001}}
	body, err := join.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	request := NewSelectedAccountRequest(token, SAJoinRequest, body, 0)
	if err := primary.observeResourceJoin(t.Context(), request.Marshal()); err != nil {
		t.Fatal(err)
	}
	runTriggerAdmissionRequest(t, primary, request)
	trial := wolvesPreloadTrial{activity, primary, request, control}
	trial.advance(t, NewSelectedAccountRequest(token, SASendClientHeartbeat, []byte{0}, 0))
	trial.advance(t, wolvesPreloadAuthority(primary, &bubbleReference{Ordinal: 24, Index: 24, Hash: 0x2ea8fb98, Kind: 1}, nil))
	player := primary.selectedCore.primaryPlayerSensorKey()
	trial.advance(t, startupPlayerSensorRequest(t, request, player, 3, 1, true, false))
	trial.advance(t, startupPlayerSensorRequest(t, request, player, 3, 2, true, true))
	trial.advance(t, wolvesPreloadAuthority(primary, &bubbleReference{Ordinal: 224, Index: 224, Hash: 0x0385bdb2}, nil))
	trial.advance(t, startupPlayerSensorRequest(t, request, player, 28, 3, true, false))
	trial.advance(t, startupPlayerSensorRequest(t, request, player, 28, 4, true, true))
	primary.mu.Lock()
	ready := wolvesGambitPreloadSourceReady(primary.selectedCore, primary.restorationWire())
	primary.mu.Unlock()
	if !ready || activity.game.Snapshot().State["scene"] != "route-28" || len(control.captured()) != 0 {
		t.Fatal("actual source admission did not remain unpreloaded")
	}
	return trial
}

func wolvesPreloadAuthority(session *Session, current, requested *bubbleReference) SelectedAccountRequest {
	var w SchemaBitWriter
	w.WriteBit(true)
	reference := func(value *bubbleReference) *worldReference {
		if value == nil {
			return nil
		}
		return &worldReference{bubbleReference: *value}
	}
	writeWorldDelta(&w, worldAuthority{Current: reference(current), Requested: reference(requested)})
	return NewSelectedAccountRequest(session.serviceToken, SAClientAuthoritativeDataUpdate, w.Bytes(), 0)
}

func (trial wolvesPreloadTrial) advance(t *testing.T, request SelectedAccountRequest) {
	t.Helper()
	if err := trial.handle(t, request); err != nil {
		t.Fatal(err)
	}
	if err := trial.primary.flushSelectedAccountPublication(t.Context(), trial.primary.selectedCore); err != nil {
		t.Fatal(err)
	}
}

func (trial wolvesPreloadTrial) handle(t *testing.T, request SelectedAccountRequest) error {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- trial.primary.handleGeneratedStory(ctx, request) }()
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		t.Fatal("preload handler timed out")
		return ctx.Err()
	}
}

func wolvesPreloadTarget(session *Session) SelectedAccountRequest {
	return wolvesPreloadAuthority(session, nil, &bubbleReference{Ordinal: 16, Index: 16, Hash: 0x575c33a4})
}

func assertWolvesPreloadDoors(t *testing.T, core *selectedAccountCore, target float32) {
	t.Helper()
	for _, key := range wolvesGambitDoorKeys() {
		object, ok := core.MissionAuthority[key].(ObjectInitialState)
		if !ok || !object.Enabled || len(object.Arguments) != 1 || object.Arguments[0].Fields == nil {
			t.Fatal("passive controller authority", key, object)
		}
		fields := object.Arguments[0].Fields
		revision := int32(1)
		if target == 1 {
			revision = 2
		}
		if fields.Channel2Target != target || fields.Channel2Revision != revision || fields.Channel0Target != 1 || fields.Channel0Revision != 1 || fields.Channel1Revision != 0 {
			t.Fatal("source channel/revision", key, fields)
		}
	}
}

func TestWolvesGambitPreloadActualRequestWritesOnlyPublicGateAndWithdrawalRestores(t *testing.T) {
	trial := newWolvesPreloadTrial(t)
	core := trial.primary.selectedCore
	before := maps.Clone(core.MissionAuthority)
	state := trial.activity.game.Snapshot().State
	trial.advance(t, wolvesPreloadTarget(trial.primary))
	writes := trial.writer.captured()
	if len(writes) != 1 || writes[0].err != nil || len(writes[0].messages) != 2 {
		t.Fatal("constructor and motion must share the existing two-stage whole burst", writes)
	}
	for stage, message := range writes[0].messages {
		response, err := ParseSelectedAccountResponse(message.payload)
		if err != nil || response.RowKind != SASensorAuthUpdate {
			t.Fatal("whole S05 envelope", err)
		}
		rows, err := parseSensorInitializationRecords(response.Body)
		if err != nil {
			t.Fatal("whole S05 framing", err)
		}
		doors := 0
		for _, row := range rows.Records {
			if row.Key.Variant == 15 && row.Key == core.scoreboardSensorKey() {
				continue
			}
			if row.Key != (StorySensorKey{0x726e51de, 4, 0}) {
				t.Fatal("preload published another controller", row.Key)
			}
			doors++
			expected := core.MissionAuthority[row.Key].(ObjectInitialState)
			expected.Arguments = []ObjectInitialArgument{{Fields: &ObjectArgumentFields{Channel0Revision: 1, Channel0Target: 1, Channel2Revision: 1}}}
			if stage == 1 {
				expected.Arguments[0].Fields.Channel2Revision = 2
				expected.Arguments[0].Fields.Channel2Target = 1
			}
			record, err := expected.record(false)
			if err != nil || record.Bits != row.Bits || !bytes.Equal(record.Data, row.Data) {
				t.Fatal("encoded constructor/motion state", row.Key, stage, err)
			}
		}
		if doors != 1 {
			t.Fatal("whole stage omitted a declared door", stage, doors)
		}
	}
	assertWolvesPreloadDoors(t, core, 1)
	keys := map[StorySensorKey]bool{}
	for _, key := range wolvesGambitDoorKeys() {
		keys[key] = true
	}
	for key, value := range before {
		if !keys[key] && key != core.scoreboardSensorKey() && !reflect.DeepEqual(value, core.MissionAuthority[key]) {
			t.Fatal("preload changed unrelated authority", key)
		}
	}
	if !reflect.DeepEqual(state, trial.activity.game.Snapshot().State) || trial.primary.towerBubble.current.Index != 224 {
		t.Fatal("preload fabricated arrival/progression")
	}
	trial.advance(t, NewSelectedAccountRequest(trial.primary.serviceToken, SASendClientHeartbeat, []byte{0}, 0))
	if len(trial.writer.captured()) != 1 {
		t.Fatal("same-scope duplicate resent")
	}
	// A new current reference withdraws the request domain. The wrapper must
	// restore only its original public gate state before ordinary scene reconciliation.
	trial.primary.mu.Lock()
	trial.primary.towerBubble.requested = nil
	trial.primary.mu.Unlock()
	trial.advance(t, NewSelectedAccountRequest(trial.primary.serviceToken, SASendClientHeartbeat, []byte{0}, 0))
	if getActivityExtension[wolvesGambitDoorPreload](&trial.activity.extensions) != nil || len(trial.activity.storyPending) != 0 {
		t.Fatal("successful scope survived withdrawal")
	}
	for _, key := range wolvesGambitDoorKeys() {
		if !reflect.DeepEqual(before[key], core.MissionAuthority[key]) {
			t.Fatal("withdrawal failed to restore exact baseline", key)
		}
	}
	trial.advance(t, wolvesPreloadTarget(trial.primary))
	if len(trial.writer.captured()) != 2 {
		t.Fatal("new request borrowed prior storyApplied receipt")
	}
}

func TestWolvesGambitPreloadPartialRetryKeepsFrozenConstructorAndMotion(t *testing.T) {
	trial := newWolvesPreloadTrial(t)
	trial.writer.configure(true, nil, nil)
	if err := trial.handle(t, wolvesPreloadTarget(trial.primary)); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal("expected partial-write refusal", err)
	}
	first := trial.writer.captured()
	if len(first) != 1 || first[0].messages[0].missionPublication.written.Load() || len(trial.activity.storyPending) != 1 {
		t.Fatal("failed batch consumed scope")
	}
	staged := maps.Clone(trial.primary.selectedCore.MissionAuthority)
	trial.writer.configure(false, nil, nil)
	if err := trial.primary.resumePendingMissionPublications(t.Context()); err != nil {
		t.Fatal(err)
	}
	writes := trial.writer.captured()
	if len(writes) != 2 || len(writes[0].messages) != len(writes[1].messages) {
		t.Fatal("frozen retry shape")
	}
	for i, first := range writes[0].messages {
		if !bytes.Equal(first.payload, writes[1].messages[i].payload) || first.context != writes[1].messages[i].context {
			t.Fatal("same-scope retry regenerated frozen bytes")
		}
	}
	if len(trial.activity.storyPending) != 0 {
		t.Fatal("successful retry remained pending")
	}
	current := trial.primary.selectedCore.MissionAuthority
	if len(staged) != len(current) {
		t.Fatal("retry changed authority membership")
	}
	for key, before := range staged {
		after := current[key]
		if key == trial.primary.selectedCore.scoreboardSensorKey() {
			prior, ok := before.(ActivityScoreboard)
			if !ok {
				t.Fatal("staged scoreboard type")
			}
			board, ok := after.(ActivityScoreboard)
			if !ok || prior.ClockReference == nil || board.ClockReference == nil ||
				prior.ClockReference.WorldID == nil || board.ClockReference.WorldID == nil ||
				*prior.ClockReference.WorldID != *board.ClockReference.WorldID || board.ClockReference.Ticks < prior.ClockReference.Ticks ||
				board.gameplayClock.ticks < prior.gameplayClock.ticks {
				t.Fatal("retry replaced or reversed the committed gameplay clock")
			}
			// commitGameplayClock acknowledges the frozen whole-write sample.
			// Only those cumulative ticks may differ from staged authority.
			reference := *board.ClockReference
			reference.Ticks = prior.ClockReference.Ticks
			board.ClockReference = &reference
			board.gameplayClock.ticks = prior.gameplayClock.ticks
			after = board
		}
		if !reflect.DeepEqual(before, after) {
			t.Fatal("retry changed retained controller or unrelated scoreboard state", key)
		}
	}
	assertWolvesPreloadDoors(t, trial.primary.selectedCore, 1)
}

func TestWolvesGambitPreloadScopeChangesRefuseWriteCommitAndDirectResumption(t *testing.T) {
	for _, boundary := range []string{"before-write", "during-write", "pending-resume", "lease-withdrawal"} {
		t.Run(boundary, func(t *testing.T) {
			trial := newWolvesPreloadTrial(t)
			before := maps.Clone(trial.primary.selectedCore.MissionAuthority)
			withdraw := func(s *Session) { s.mu.Lock(); s.towerBubble.requested = nil; s.mu.Unlock() }
			switch boundary {
			case "before-write":
				trial.writer.configure(false, withdraw, nil)
			case "during-write":
				trial.writer.configure(false, nil, withdraw)
			case "pending-resume":
				trial.writer.configure(true, nil, nil)
			case "lease-withdrawal":
				trial.writer.configure(false, func(s *Session) { s.mu.Lock(); s.resourceServiceOwned = false; s.mu.Unlock() }, nil)
			}
			err := trial.handle(t, wolvesPreloadTarget(trial.primary))
			if boundary == "pending-resume" {
				if !errors.Is(err, io.ErrClosedPipe) {
					t.Fatal(err)
				}
				withdraw(trial.primary)
				trial.writer.configure(false, nil, nil)
				if err := trial.primary.resumePendingMissionPublications(t.Context()); err != nil {
					t.Fatal(err)
				}
				if len(trial.writer.captured()) != 1 {
					t.Fatal("direct resumption wrote stale request")
				}
				trial.advance(t, NewSelectedAccountRequest(trial.primary.serviceToken, SASendClientHeartbeat, []byte{0}, 0))
			} else if err != nil {
				t.Fatal(err)
			}
			if (boundary == "before-write" || boundary == "lease-withdrawal") && trial.writer.physicalCount() != 0 {
				t.Fatal("withdrawn request bytes reached the transport")
			}
			for _, write := range trial.writer.captured() {
				if write.messages[0].missionPublication.written.Load() {
					t.Fatal("changed request acquired successful receipt")
				}
			}
			for _, key := range wolvesGambitDoorKeys() {
				if !reflect.DeepEqual(before[key], trial.primary.selectedCore.MissionAuthority[key]) {
					t.Fatal("scope rejection retained staged authority", key)
				}
			}
			if getActivityExtension[wolvesGambitDoorPreload](&trial.activity.extensions) != nil || len(trial.activity.storyPending) != 0 {
				t.Fatal("canceled scope blocked next ordinary input")
			}
		})
	}
}

func TestWolvesGambitPreloadForeignStaleAndUnreadyRequestsHaveNoEffect(t *testing.T) {
	for _, name := range []string{"no-request", "wrong-hash", "wrong-kind", "wrong-ordinal", "wrong-current-hash", "not-ready", "not-started", "wrong-content", "withdrawn", "load-pending", "foreign-token", "foreign-account", "foreign-character", "foreign-socket", "foreign-catalog", "no-service-lease", "replaced-generation"} {
		t.Run(name, func(t *testing.T) {
			trial := newWolvesPreloadTrial(t)
			s, core := trial.primary, trial.primary.selectedCore
			request := NewSelectedAccountRequest(s.serviceToken, SASendClientHeartbeat, []byte{0}, 0)
			s.mu.Lock()
			s.towerBubble.requested = &bubbleReference{Ordinal: 16, Index: 16, Hash: 0x575c33a4}
			switch name {
			case "no-request":
				s.towerBubble.requested = nil
			case "wrong-hash":
				s.towerBubble.requested.Hash++
			case "wrong-kind":
				s.towerBubble.requested.Kind = 1
			case "wrong-ordinal":
				s.towerBubble.requested.Ordinal++
			case "wrong-current-hash":
				s.towerBubble.current.Hash++
			case "not-ready":
				core.Story.Ready = false
			case "not-started":
				core.Story.Started = false
			case "wrong-content":
				v := core.Senses[core.primaryPlayerSensorKey()]
				p := *v.PlayerState
				p.Core.ContentOrdinal = 3
				v.PlayerState = &p
				core.Senses[core.primaryPlayerSensorKey()] = v
			case "withdrawn":
				core.PeerWithdrawn = true
			case "load-pending":
				core.Load.GoalPhase = 2
			case "foreign-token":
				request.ServiceToken[0]++
			case "foreign-account":
				core.Join.Identity.AccountKey++
			case "foreign-character":
				core.Join.Identity.CharacterKey++
			case "foreign-socket":
				s.restorationSocket = 2
			case "foreign-catalog":
				core.Catalog = "queens-ransom"
			case "no-service-lease":
				s.resourceServiceOwned = false
			case "replaced-generation":
				s.resourceJoinGeneration = 0
			}
			before := maps.Clone(core.MissionAuthority)
			s.mu.Unlock()
			trial.activity.mu.Lock()
			err := trial.activity.publishWolvesGambitPreload(t.Context(), s, request)
			trial.activity.mu.Unlock()
			if err != nil || len(trial.writer.captured()) != 0 || getActivityExtension[wolvesGambitDoorPreload](&trial.activity.extensions) != nil || !reflect.DeepEqual(before, core.MissionAuthority) {
				t.Fatal("invalid request acquired preload authority", err)
			}
		})
	}
}

func TestWolvesGambitPreloadReplacementCannotRecoverOrRebaseOldScope(t *testing.T) {
	trial := newWolvesPreloadTrial(t)
	old := trial.primary
	before := maps.Clone(old.selectedCore.MissionAuthority)
	trial.writer.configure(true, nil, nil)
	if err := trial.handle(t, wolvesPreloadTarget(old)); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
	active := getActivityExtension[wolvesGambitDoorPreload](&trial.activity.extensions)
	plan := trial.activity.storyPending[active.id]
	core := *old.selectedCore
	core.MissionAuthority = maps.Clone(core.MissionAuthority)
	core.StoryRecovery = nil
	replacement := &Session{selectedCore: &core, selectedCoreOwned: true, resourceServiceOwned: true, restorationSocket: 1, activity: trial.activity,
		resourceJoin: old.resourceJoin, resourceJoinGeneration: old.resourceJoinGeneration, serviceToken: old.serviceToken,
		towerBubble: old.towerBubble, outbound: make(chan outboundBatch, 8)}
	trial.activity.mu.Lock()
	old.mu.Lock()
	if err := trial.activity.resumeStoryDelivery(old, replacement, &core, 1, 224); err != nil {
		t.Fatal(err)
	}
	old.mu.Unlock()
	trial.activity.sockets[0] = replacement
	if err := trial.activity.deliverStoryPlan(t.Context(), active.id, plan); !errors.Is(err, errStoryPublicationScope) {
		t.Fatal("replacement acquired old scope", err)
	}
	if err := trial.activity.rebaseStoryBatch(plan.owners[1], plan.batches[0]); !errors.Is(err, errStoryPublicationScope) {
		t.Fatal("rebase blessed replacement", err)
	}
	if len(replacement.outbound) != 0 || plan.owners[1].recovery.receipt.written.Load() {
		t.Fatal("replacement sent speculative recovery baseline")
	}
	if err := trial.activity.cancelWolvesGambitPreload(replacement); err != nil {
		t.Fatal(err)
	}
	trial.activity.mu.Unlock()
	if core.MissionPublishing || core.StoryRecovery != nil || getActivityExtension[wolvesGambitDoorPreload](&trial.activity.extensions) != nil || len(trial.activity.storyPending) != 0 {
		t.Fatal("replacement cancellation retained old publication ownership")
	}
	for _, key := range wolvesGambitDoorKeys() {
		if !reflect.DeepEqual(before[key], core.MissionAuthority[key]) {
			t.Fatal("replacement retained speculative local state", key)
		}
	}
}

func TestWolvesGambitPreloadSnapshotPreservesGuardThroughWriteAndCommit(t *testing.T) {
	for _, boundary := range []string{"before-write", "during-write"} {
		t.Run(boundary, func(t *testing.T) {
			trial := newWolvesPreloadTrial(t)
			trial.writer.configure(true, nil, nil)
			if err := trial.handle(t, wolvesPreloadTarget(trial.primary)); !errors.Is(err, io.ErrClosedPipe) {
				t.Fatal(err)
			}
			active := getActivityExtension[wolvesGambitDoorPreload](&trial.activity.extensions)
			plan := trial.activity.storyPending[active.id]
			trial.primary.mu.Lock()
			trial.primary.selectedCore.DeferredMissionSnapshot = &missionSnapshotDemand{sceneRequested: true, scene: 224}
			trial.primary.mu.Unlock()
			// Finish the frozen door burst, then stop at the separately prepared
			// ordinary snapshot. The source request changes at its real writer.
			// A receipt is the same immutable scope in both direct effect and
			// derived snapshot. Prepare the latter after the first whole write,
			// without a synthetic gameplay event or readiness observation.
			trial.writer.configure(false, nil, nil)
			trial.activity.mu.Lock()
			batch := plan.batches[0]
			if err := trial.primary.sendFrozenStoryBatch(t.Context(), batch); err != nil {
				t.Fatal(err)
			}
			plan.next = 1
			maps.Copy(plan.owners[1].baseline, batch.after)
			withdraw := func(s *Session) { s.mu.Lock(); s.towerBubble.requested = nil; s.mu.Unlock() }
			if boundary == "before-write" {
				trial.writer.configure(false, withdraw, nil)
			} else {
				trial.writer.configure(false, nil, withdraw)
			}
			err := trial.activity.flushStorySnapshots(t.Context(), plan.owners[1])
			if !errors.Is(err, errStoryPublicationScope) {
				t.Fatal("snapshot borrowed stale request", err)
			}
			snapshot := plan.owners[1].snapshot
			if snapshot == nil || len(snapshot.receipt.guards) == 0 || snapshot.receipt.written.Load() {
				t.Fatal("derived snapshot omitted immutable scope")
			}
			if err := trial.activity.cancelWolvesGambitPreload(trial.primary); err != nil {
				t.Fatal(err)
			}
			trial.activity.mu.Unlock()
		})
	}
}

func TestWolvesGambitPreloadActualAdmissionKeepsNormalInitializer(t *testing.T) {
	trial := newWolvesPreloadTrial(t)
	trial.advance(t, wolvesPreloadTarget(trial.primary))
	active := getActivityExtension[wolvesGambitDoorPreload](&trial.activity.extensions)
	core := trial.primary.selectedCore
	trial.primary.mu.Lock()
	// Actual target admission is separate from the earlier passive request.
	// Its normal source initializer supplies the four physical states.
	scene, err := destinationPackageScene("wolves-gambit", 16)
	if err != nil {
		t.Fatal(err)
	}
	if err := wolvesGambitDefinition().Adapter.InitializeScene(core, scene); err != nil {
		t.Fatal(err)
	}
	trial.primary.towerBubble.current = &bubbleReference{Ordinal: 16, Index: 16, Hash: 0x575c33a4}
	// The public preload must not replace the normal four private constructors.
	privateKeys := []StorySensorKey{{wolvesRuins, 4, 0}, {wolvesRuins, 4, 1}, {wolvesRuins, 4, 2}, {wolvesRuins, 4, 3}}
	for _, key := range privateKeys {
		object, ok := core.MissionAuthority[key].(ObjectInitialState)
		if !ok || !object.Enabled || len(object.Arguments) != 1 || object.Arguments[0].Fields == nil ||
			object.Arguments[0].Fields.Channel0Target != 1 || object.Arguments[0].Fields.Channel2Revision != 1 {
			t.Fatal("actual16 omitted its normal private door constructor", key, object)
		}
	}
	after := maps.Clone(core.MissionAuthority)
	trial.primary.mu.Unlock()
	trial.activity.mu.Lock()
	err = trial.activity.cancelWolvesGambitPreload(trial.primary)
	trial.activity.mu.Unlock()
	if err != nil || getActivityExtension[wolvesGambitDoorPreload](&trial.activity.extensions) != nil {
		t.Fatal(err)
	}
	for _, key := range wolvesGambitDoorKeys() {
		if !reflect.DeepEqual(after[key], core.MissionAuthority[key]) {
			t.Fatal("cancel overwrote normal actual16 constructor", key)
		}
	}
	for _, key := range privateKeys {
		if !reflect.DeepEqual(after[key], core.MissionAuthority[key]) {
			t.Fatal("public scope cancellation changed actual16 private authority", key)
		}
	}
	if !trial.activity.storyApplied[active.id] {
		t.Fatal("scope cleanup changed existing whole-write receipt history")
	}
}

func TestStoryPublicationNilScopeRetainsOrdinaryWriterBehavior(t *testing.T) {
	trial := newWolvesPreloadTrial(t)
	commands := wolvesGambitPublicGateConstructors()
	for _, command := range commands {
		if command.PublicationGuard != nil {
			t.Fatal("normal constructor acquired speculative request scope")
		}
	}
	trial.activity.mu.Lock()
	err := trial.activity.projectStoryCommands(t.Context(), "normal-constructor-default", commands)
	trial.activity.mu.Unlock()
	if err != nil || !trial.activity.storyApplied["normal-constructor-default"] || len(trial.activity.storyPending) != 0 || len(trial.writer.captured()) != 0 {
		t.Fatal("nil guard changed ordinary whole-write semantics", err)
	}
	assertWolvesPreloadDoors(t, trial.primary.selectedCore, 0)
}

func TestWolvesGambitPreloadDirectSnapshotWithdrawalRefusesBeforePreparation(t *testing.T) {
	trial := newWolvesPreloadTrial(t)
	trial.writer.configure(true, nil, nil)
	if err := trial.handle(t, wolvesPreloadTarget(trial.primary)); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
	plan := trial.activity.storyPending[getActivityExtension[wolvesGambitDoorPreload](&trial.activity.extensions).id]
	core := trial.primary.selectedCore
	trial.primary.mu.Lock()
	demand := &missionSnapshotDemand{sceneRequested: true, scene: 224, reset: true}
	core.DeferredMissionSnapshot = demand
	trial.primary.towerBubble.requested = nil
	wire := *trial.primary.restorationWire()
	authority := maps.Clone(core.MissionAuthority)
	publishing := core.MissionPublishing
	trial.primary.mu.Unlock()
	trial.activity.mu.Lock()
	err := trial.activity.flushStorySnapshots(t.Context(), plan.owners[1])
	trial.activity.mu.Unlock()
	if !errors.Is(err, errStoryPublicationScope) {
		t.Fatal("direct snapshot accepted withdrawn scope", err)
	}
	if plan.owners[1].snapshot != nil || core.DeferredMissionSnapshot != demand || core.MissionPublishing != publishing ||
		trial.primary.restorationWire().responseContext != wire.responseContext || trial.primary.restorationWire().sensorSequence != wire.sensorSequence ||
		!reflect.DeepEqual(authority, core.MissionAuthority) || len(trial.writer.captured()) != 1 {
		t.Fatal("scope rejection prepared/consumed snapshot demand, contexts or authority")
	}
	trial.activity.mu.Lock()
	err = trial.activity.cancelWolvesGambitPreload(trial.primary)
	trial.activity.mu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
}
