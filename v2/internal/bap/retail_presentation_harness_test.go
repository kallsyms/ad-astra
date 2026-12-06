package bap

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"os"
	"reflect"
	"slices"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// These are independent retail observations. Original inner bytes retain their
// hashes and compound-frame record IDs; a frame number alone is not unique.
type retailPresentationInput struct {
	ID          string              `json:"id"`
	FrameOrder  int                 `json:"frame_order"`
	TimestampUS int64               `json:"timestamp_us"`
	Kind        SelectedAccountKind `json:"kind"`
	InnerHex    string              `json:"inner_hex"`
	InnerSHA256 string              `json:"inner_sha256"`
	SchemaHex   string              `json:"schema_hex"`
	ConnIndex   int                 `json:"conn_index"`
}

type retailPresentationResource struct {
	Registry string `json:"registry"`
	Family   int    `json:"family"`
	Index    int    `json:"index"`
}

func (resource retailPresentationResource) key(t *testing.T) StorySensorKey {
	t.Helper()
	registry, err := strconv.ParseUint(resource.Registry, 16, 32)
	if err != nil {
		t.Fatal("invalid retail registry", resource, err)
	}
	return StorySensorKey{uint32(registry), resource.Family, resource.Index}
}

type retailPresentationAuthority struct {
	StartTick int32                      `json:"start_tick"`
	Marker    uint8                      `json:"marker"`
	Arguments []uint32                   `json:"arguments"`
	Source    retailPresentationResource `json:"source"`
}

func (authority retailPresentationAuthority) state(t *testing.T) SequenceSensorState {
	t.Helper()
	source := authority.Source.key(t)
	return SequenceSensorState{StartTick: authority.StartTick, Marker: authority.Marker,
		Arguments: slices.Clone(authority.Arguments), Source: SensorReference{source.Key, int8(source.Variant), int16(source.Index)}}
}

type retailPresentationAnchor struct {
	ID               string                      `json:"id"`
	OutputID         string                      `json:"output_id"`
	FrameOrder       int                         `json:"frame_order"`
	RecordIndex      int                         `json:"record_index"`
	TimestampUS      int64                       `json:"timestamp_us"`
	HeaderSequence   uint32                      `json:"header_sequence"`
	Epoch            byte                        `json:"epoch"`
	Resource         retailPresentationResource  `json:"resource"`
	Authority        retailPresentationAuthority `json:"authority"`
	Change           string                      `json:"change"`
	Bits             int                         `json:"bits"`
	RecordPayloadHex string                      `json:"record_payload_hex"`
	RecordSHA256     string                      `json:"record_sha256"`
}

type retailPresentationSegment struct {
	ID              string                     `json:"id"`
	Activity        string                     `json:"activity"`
	Scenario        string                     `json:"scenario"`
	Anchors         []retailPresentationAnchor `json:"anchors"`
	OriginalInputs  []retailPresentationInput  `json:"original_inputs"`
	OriginalOutputs []retailPresentationInput  `json:"original_outputs"`
	Boundaries      []json.RawMessage          `json:"boundaries"`
	Limits          []string                   `json:"limits"`
}

func loadRetailPresentationSegment(t *testing.T, filename, id string) retailPresentationSegment {
	t.Helper()
	data, err := os.ReadFile("testdata/retail-presentation/" + filename)
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Version  int                         `json:"schema_version"`
		Sources  []json.RawMessage           `json:"sources"`
		Segments []retailPresentationSegment `json:"segments"`
	}
	if err := json.Unmarshal(data, &fixture); err != nil || fixture.Version != 1 || len(fixture.Sources) == 0 {
		t.Fatal("invalid independent retail fixture", filename, err)
	}
	for _, segment := range fixture.Segments {
		if segment.ID != id {
			continue
		}
		outputs := make(map[string]sensorInitializationRecords)
		for _, output := range segment.OriginalOutputs {
			body := retailPresentationBytes(t, output.InnerHex, output.InnerSHA256, output.ID)
			stream, err := parseSensorInitializationRecords(body)
			if err != nil {
				t.Fatal("retail S05 did not decode", output.ID, err)
			}
			outputs[output.ID] = stream
		}
		for _, anchor := range segment.Anchors {
			stream, ok := outputs[anchor.OutputID]
			if !ok || anchor.RecordIndex < 0 || anchor.RecordIndex >= len(stream.Records) {
				t.Fatal("retail anchor lost its complete output", anchor.ID)
			}
			record := stream.Records[anchor.RecordIndex]
			payload := retailPresentationBytes(t, anchor.RecordPayloadHex, anchor.RecordSHA256, anchor.ID)
			state, err := decodeRetailPresentationSequence(record.initialSensorRecord)
			if err != nil || record.Key != anchor.Resource.key(t) || record.Bits != anchor.Bits ||
				!bytes.Equal(record.Data, payload) || !equalRetailPresentationState(state, anchor.Authority.state(t), true) ||
				stream.Header.Sequence != anchor.HeaderSequence || stream.Header.Epoch != anchor.Epoch {
				t.Fatal("retail typed anchor differs from original S05 record", anchor.ID, err)
			}
		}
		return segment
	}
	t.Fatal("missing retail segment", filename, id)
	return retailPresentationSegment{}
}

func retailPresentationBytes(t *testing.T, encoded, digest, id string) []byte {
	t.Helper()
	data, err := hex.DecodeString(encoded)
	if err != nil || digest == "" {
		t.Fatal("original retail bytes changed", id, err)
	}
	return data
}

func decodeRetailPresentationSequence(record initialSensorRecord) (SequenceSensorState, error) {
	r := newBubbleReader(record.Data)
	r.bit() // Native schema reset is independent of activation marker.
	if !r.bit() {
		return SequenceSensorState{}, fmt.Errorf("family 5 authority absent")
	}
	state := SequenceSensorState{StartTick: int32(uint32(r.u(32)) ^ 0x80000000), Marker: uint8(r.u(8))}
	for count := r.u(2); count > 0; count-- {
		state.Arguments = append(state.Arguments, uint32(r.u(32)))
	}
	state.Source = readSensorReference(r)
	if r.err != nil || r.BitOffset() != record.Bits {
		return state, fmt.Errorf("incomplete family 5 authority: %w", r.err)
	}
	return state, nil
}

func equalRetailPresentationState(actual, expected SequenceSensorState, clock bool) bool {
	return actual.Marker == expected.Marker && slices.Equal(actual.Arguments, expected.Arguments) &&
		actual.Source == expected.Source && (!clock || actual.StartTick == expected.StartTick)
}

// A bounded cutoff declares only preceding, independently observed state. It
// does not seed the cue under test, replace JavaScript, or reconstruct missing
// earlier gameplay. Startup runs the real readiness path from a fresh script.
type retailPresentationOptions struct {
	Kind              string
	Selection         DirectorSelection
	Scenes            map[int]int32
	SensorEpochs      map[int]byte
	OwnerCharacterKey uint64
	Startup           bool
	MainWriter        bool // Combat trials can also publish quest updates on the main connection.
	CutoffState       map[string]any
	CutoffEvidence    []string
	OriginUS          int64
}

type retailPresentationObservation struct {
	Role    int
	At      time.Duration
	Header  uint32
	Key     StorySensorKey
	State   SequenceSensorState
	Refresh bool
}

// Population records come only from the same successful serialized writer as
// presentation observations. They retain raw F1/F2 state so tests can decode
// the actual wire independently of the candidate's prepared authority map.
type retailPresentationPopulationObservation struct {
	Role    int
	At      time.Duration
	Header  uint32
	Key     StorySensorKey
	Record  initialSensorRecord
	Refresh bool
}

// Family11 has a complete configured argument vector and no sequence marker
// or StartTick. A historical count-zero body remains an empty observation,
// distinct from an explicit zero-mask stop. Constructor-only bodies are absent.
type retailPresentationMusicObservation struct {
	Role    int
	At      time.Duration
	Header  uint32
	Key     StorySensorKey
	State   MusicSensorState
	Refresh bool
}

type retailPresentationTrial struct {
	activity    *activityInstance
	main        *Session
	sessions    map[int]*Session
	connections map[int]*retailPresentationConn
	ctx         context.Context
	origin      time.Time
	originUS    int64
	mu          sync.Mutex
	observed    []retailPresentationObservation
	music       []retailPresentationMusicObservation
	populations []retailPresentationPopulationObservation
	refresh     bool
}

type retailPresentationConn struct {
	missionLevelWriteConn
	fail atomic.Bool
}

func (connection *retailPresentationConn) Write(data []byte) (int, error) {
	if connection.fail.Load() {
		return len(data) / 2, io.ErrClosedPipe
	}
	return len(data), nil
}

func newRetailPresentationTrial(t *testing.T, options retailPresentationOptions) *retailPresentationTrial {
	t.Helper()
	index, primaryPresent := options.Scenes[1]
	if !primaryPresent || index < 0 || (len(options.CutoffState) != 0 || len(options.SensorEpochs) != 0) && len(options.CutoffEvidence) == 0 {
		t.Fatal("retail trial requires explicit admitted scenes and evidence for a bounded cutoff")
	}
	definition, ok := activityDefinitions[options.Selection]
	if !ok || definition.Kind != options.Kind {
		t.Fatal("retail scenario does not select the registered mission", options.Kind)
	}
	gameDefinition, ok := definition.gameDefinition()
	if !ok {
		t.Fatal("registered mission has no real script", options.Kind)
	}
	gameDefinition.ActivityHash = options.Selection.ActivityHash
	main := newPeerPublicationSession(t, NewRegistry(), nil, t.Name())
	if definition.Build != "" {
		main.server.clientBuild = definition.Build
	}
	if options.Selection == roiWretchedEyeSelection {
		allowStrikePrivateMultiplayer(t, main)
	}
	account, character, err := main.accountProjectionState(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if options.OwnerCharacterKey != 0 {
		if _, err := main.server.Store.DB().ExecContext(t.Context(), "UPDATE characters SET runtime_key_hex=? WHERE id=?",
			fmt.Sprintf("%016x", options.OwnerCharacterKey), character.ID); err != nil {
			t.Fatal(err)
		}
	}
	_, _ = main.resourceActivity.selectActivity(options.Selection)
	activity := &activityInstance{kind: options.Kind, selection: options.Selection, id: t.Name(), owner: account.ID + "/" + character.ID, policy: &definition}
	main.activity = activity
	activity.game, err = game.OpenDefinition(t.Context(), activity.id, activity.owner, gameDefinition, main.server.Store)
	if err != nil {
		t.Fatal(err)
	}
	if err := activity.game.Dispatch(t.Context(), game.Event{ID: "created", Type: "activity.created"}); err != nil {
		t.Fatal(err)
	}
	if len(options.CutoffState) != 0 {
		snapshot := activity.game.Snapshot()
		prior := snapshot.Revision
		maps.Copy(snapshot.State, options.CutoffState)
		snapshot.Revision++
		body, err := json.Marshal(snapshot)
		if err != nil {
			t.Fatal(err)
		}
		if err := main.server.Store.CommitGameState(t.Context(), activity.id, prior, body, []byte(`{"type":"test.retail-prior-cutoff"}`)); err != nil {
			t.Fatal(err)
		}
		activity.game, err = game.OpenDefinition(t.Context(), activity.id, activity.owner, gameDefinition, main.server.Store)
		if err != nil {
			t.Fatal(err)
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	trial := &retailPresentationTrial{activity: activity, main: main, sessions: make(map[int]*Session), connections: make(map[int]*retailPresentationConn), ctx: ctx,
		origin: time.Now(), originUS: options.OriginUS}
	var writers sync.WaitGroup
	startWriter := func(role int, session *Session) {
		connection := &retailPresentationConn{}
		trial.connections[role] = connection
		session.outbound, session.conn = make(chan outboundBatch, 8), connection
		session.crypto, session.cryptoReady = newSessionCryptoFromPlaintext(sessionPlaintext()), true
		writers.Add(1)
		go func() {
			defer writers.Done()
			for {
				select {
				case <-ctx.Done():
					return
				case batch := <-session.outbound:
					err := session.writeMessages(batch.messages)
					if err == nil && role != 0 {
						err = trial.record(role, batch.messages)
					}
					if batch.done != nil {
						batch.done <- err
					}
				}
			}
		}()
	}
	if options.MainWriter {
		startWriter(0, main)
	}
	for role := 1; role <= 4; role++ {
		index, present := options.Scenes[role]
		if !present {
			continue
		}
		session, request := admitGeneratedMissionForTest(t, main, fmt.Sprintf("%s/role-%d", t.Name(), role), options.Selection)
		if role == 1 {
			if err := session.attachGeneratedMission(options.Kind); err != nil {
				t.Fatal(err)
			}
		}
		core, wire := session.selectedCore, session.restorationWire()
		if epoch, declared := options.SensorEpochs[role]; declared {
			wire.sensorEpoch, core.Load.Epoch = epoch, epoch
			core.Membership.Load = core.Load.Marshal()
		}
		wire.current = &bubbleReference{Index: index, Ordinal: index, Kind: 1}
		wire.active, wire.handoff, wire.pendingScene = true, false, nil
		if core.Role != SelectedAccountPrimaryStream {
			// This is the declared prior auxiliary Current, rather than the
			// primary wire's unrelated Current. Production sensing resolves the
			// admitted local membership and its peer owner before accepting it.
			slot, ok := core.localMembershipGroup()
			if !ok || core.Membership.Slots[slot].Authority == nil {
				t.Fatal("retail auxiliary cutoff lacks its admitted membership", role)
			}
			core.Membership.Slots[slot].Authority.Current = &worldReference{
				bubbleReference: *wire.current,
				Peer:            &worldPeer{Role: 1, Owner: core.Join.ServiceToken},
			}
		}
		if _, err := session.publishSelectedAccountCore(request); err != nil {
			t.Fatal(err)
		}
		core.Publication.stop()
		if core.PublicWorld != nil {
			if err := session.claimPublicScene(core, index); err != nil {
				t.Fatal(err)
			}
		}
		if _, err := core.buildDestinationSensorSnapshot(index, true, true); err != nil {
			t.Fatal("declared prior scene constructor", role, err)
		}
		core.Published, core.ClientSceneInitialized = true, true
		core.PendingMissionSceneLoad, core.Load.GoalPhase = nil, 0
		if core.Story != nil {
			core.Story.Ready, core.Story.Started = !options.Startup, !options.Startup
		}
		core.PhaseScenes.observeCurrent(*wire.current)
		if role == 1 && !options.Startup {
			_, world := core.publicationGameplayClock()
			clock, err := newGameplayClock(world, 10000)
			if err != nil {
				t.Fatal(err)
			}
			core.commitGameplayClock(clock)
		}
		wire.restoreSensorClock(sensorClockState{Sequence: 10000, Frame: 10000, At: trial.origin})
		session.activity, session.restorationSocket = activity, role
		activity.sockets[role-1], trial.sessions[role] = session, session
		startWriter(role, session)
	}
	t.Cleanup(func() {
		activity.mu.Lock()
		if activity.missionTimer != nil {
			activity.missionTimer.Stop()
		}
		activity.cancelStartupPresentationTimer()
		activity.retired = true
		activity.mu.Unlock()
		cancel()
		writers.Wait()
	})
	return trial
}

func (trial *retailPresentationTrial) record(role int, messages []outboundMessage) error {
	for _, message := range messages {
		if message.msgID != MsgSelectedAccountResp {
			continue
		}
		row, err := ParseSelectedAccountResponse(message.payload)
		if err != nil {
			return err
		}
		if row.RowKind != SASensorAuthUpdate {
			continue
		}
		stream, err := parseSensorInitializationRecords(row.Body)
		if err != nil {
			return err
		}
		for _, record := range stream.Records {
			if record.Key.Variant == 1 || record.Key.Variant == 2 {
				wire := record.initialSensorRecord
				wire.Data = slices.Clone(wire.Data)
				trial.mu.Lock()
				trial.populations = append(trial.populations, retailPresentationPopulationObservation{
					Role: role, At: time.Since(trial.origin), Header: stream.Header.Sequence,
					Key: record.Key, Record: wire, Refresh: trial.refresh,
				})
				trial.mu.Unlock()
				continue
			}
			if record.Key.Variant == 11 && record.Bits > 2 {
				state, err := readMusicSensorRecord(record.initialSensorRecord)
				if err != nil {
					return err
				}
				trial.mu.Lock()
				trial.music = append(trial.music, retailPresentationMusicObservation{Role: role, At: time.Since(trial.origin),
					Header: stream.Header.Sequence, Key: record.Key, State: state, Refresh: trial.refresh})
				trial.mu.Unlock()
				continue
			}
			if record.Key.Variant != 5 || record.Bits <= 2 {
				continue
			}
			state, err := decodeRetailPresentationSequence(record.initialSensorRecord)
			if err != nil {
				return err
			}
			trial.mu.Lock()
			trial.observed = append(trial.observed, retailPresentationObservation{Role: role, At: time.Since(trial.origin),
				Header: stream.Header.Sequence, Key: record.Key, State: state, Refresh: trial.refresh})
			trial.mu.Unlock()
		}
	}
	return nil
}

func (trial *retailPresentationTrial) AdvanceTo(t *testing.T, timestampUS int64) {
	t.Helper()
	if timestampUS == 0 || trial.originUS == 0 {
		return
	}
	due := time.Duration(timestampUS-trial.originUS) * time.Microsecond
	if delay := due - time.Since(trial.origin); delay > 0 {
		time.Sleep(delay) // Tests call this inside synctest; capture time is virtual.
	}
}

func (trial *retailPresentationTrial) request(t *testing.T, role int, input retailPresentationInput) (*Session, SelectedAccountRequest) {
	t.Helper()
	session := trial.sessions[role]
	if session == nil {
		t.Fatal("undeclared retail source role", role, input.ID)
	}
	inner := retailPresentationBytes(t, input.InnerHex, input.InnerSHA256, input.ID)
	if len(inner) < 4 {
		t.Fatal("retail request lacks selector", input.ID)
	}
	if input.SchemaHex != "" && hex.EncodeToString(inner[4:]) != input.SchemaHex {
		t.Fatal("retail schema slice differs from original request", input.ID)
	}
	return session, NewSelectedAccountRequest(session.serviceToken, input.Kind, inner[4:], binary.BigEndian.Uint32(inner[:4]))
}

func (trial *retailPresentationTrial) Observe(t *testing.T, role int, input retailPresentationInput) {
	t.Helper()
	trial.AdvanceTo(t, input.TimestampUS)
	session, request := trial.request(t, role, input)
	if request.Kind != SAKind06 {
		t.Fatal("prior observation must be an original C06", input.ID)
	}
	if _, err := session.destinationCoreSensorFeedback(request); err != nil {
		t.Fatal("original retail prior observation", input.ID, err)
	}
	// Feedback does not consume scene admission. The normal adapter must still
	// observe Current/Started and dispatch the real script's scene-ready event.
}

func (trial *retailPresentationTrial) Input(t *testing.T, role int, input retailPresentationInput) {
	t.Helper()
	trial.AdvanceTo(t, input.TimestampUS)
	session, request := trial.request(t, role, input)
	if request.Kind != SAKind06 && request.Kind != SAIncident {
		t.Fatal("this bounded harness has not reconstructed that original control path", input.ID, request.Kind)
	}
	if request.Kind == SAKind06 {
		if _, err := session.destinationCoreSensorFeedback(request); err != nil {
			t.Fatal("original retail feedback", input.ID, err)
		}
	}
	trial.activity.mu.Lock()
	defer trial.activity.mu.Unlock()
	if role == 1 && session.selectedCore.Story != nil {
		if err := trial.activity.advanceRetainedStoryStartup(trial.ctx, session, session.selectedCore); err != nil {
			t.Fatal("real retail startup", input.ID, err)
		}
	}
	if err := trial.activity.input(trial.ctx, session, request); err != nil {
		t.Fatal("real mission input", input.ID, err)
	}
}

// Dispatch is only for explicitly documented decoder-boundary cases. The case
// must identify the original native input and its semantic translation.
func (trial *retailPresentationTrial) Dispatch(t *testing.T, event game.Event) {
	t.Helper()
	trial.activity.mu.Lock()
	defer trial.activity.mu.Unlock()
	if err := trial.activity.game.Dispatch(trial.ctx, event); err != nil {
		t.Fatal(err)
	}
	if err := trial.activity.drain(trial.ctx); err != nil {
		t.Fatal("real mission projection", err)
	}
}

func (trial *retailPresentationTrial) Refresh(t *testing.T, role int) {
	t.Helper()
	session := trial.sessions[role]
	trial.mu.Lock()
	trial.refresh = true
	trial.mu.Unlock()
	rows, err := session.destinationCoreSensorSnapshot(NewSelectedAccountRequest(session.serviceToken, SAActivityClientRequestRefresh, nil, 0))
	if err == nil {
		messages := selectedAccountResponseBatch(rows)
		err = session.writeMessages(messages)
		if err == nil {
			err = trial.record(role, messages)
		}
	}
	trial.mu.Lock()
	trial.refresh = false
	trial.mu.Unlock()
	if err != nil {
		t.Fatal("real mission refresh", err)
	}
}

func (trial *retailPresentationTrial) Mark() int {
	trial.mu.Lock()
	defer trial.mu.Unlock()
	return len(trial.observed)
}

func (trial *retailPresentationTrial) Observations() []retailPresentationObservation {
	trial.mu.Lock()
	defer trial.mu.Unlock()
	return slices.Clone(trial.observed)
}

func (trial *retailPresentationTrial) MusicMark() int {
	trial.mu.Lock()
	defer trial.mu.Unlock()
	return len(trial.music)
}

func (trial *retailPresentationTrial) PopulationMark() int {
	trial.mu.Lock()
	defer trial.mu.Unlock()
	return len(trial.populations)
}

func (trial *retailPresentationTrial) PopulationObservations() []retailPresentationPopulationObservation {
	trial.mu.Lock()
	defer trial.mu.Unlock()
	observations := slices.Clone(trial.populations)
	for index := range observations {
		observations[index].Record.Data = slices.Clone(observations[index].Record.Data)
	}
	return observations
}

func (trial *retailPresentationTrial) MusicObservations() []retailPresentationMusicObservation {
	trial.mu.Lock()
	defer trial.mu.Unlock()
	observations := slices.Clone(trial.music)
	for index := range observations {
		observations[index].State.Arguments = slices.Clone(observations[index].State.Arguments)
	}
	return observations
}

// Assert compares the watched controller transitions, including ordering. It
// deliberately does not equate capture arrival delay with activation timing.
// Cases qualify native age and any causal timing window separately.
func (trial *retailPresentationTrial) Assert(t *testing.T, mark int, scope []StorySensorKey, anchors ...retailPresentationAnchor) {
	t.Helper()
	if len(scope) == 0 {
		t.Fatal("retail assertion requires an independently selected controller scope")
	}
	watched := make(map[StorySensorKey]bool)
	for _, key := range scope {
		watched[key] = true
	}
	for _, anchor := range anchors {
		if !watched[anchor.Resource.key(t)] {
			t.Fatal("retail expected anchor is outside the declared watch scope", anchor.ID)
		}
	}
	var actual []retailPresentationObservation
	for _, observation := range trial.Observations()[mark:] {
		if watched[observation.Key] && !observation.Refresh {
			actual = append(actual, observation)
		}
	}
	if len(actual) != len(anchors) {
		t.Fatalf("retail controller transition count %d/%d: %+v", len(actual), len(anchors), actual)
	}
	for index, anchor := range anchors {
		if actual[index].Key != anchor.Resource.key(t) || !equalRetailPresentationState(actual[index].State, anchor.Authority.state(t), false) {
			t.Fatalf("real script differs from retail anchor %s: %+v", anchor.ID, actual[index])
		}
	}
}

func (trial *retailPresentationTrial) AssertNone(t *testing.T, mark int, scope ...StorySensorKey) {
	t.Helper()
	trial.Assert(t, mark, scope)
}

// PriorSequence installs only a capture-pinned earlier authority at a bounded
// cutoff. It cannot be used as the output-producing event under test.
func (trial *retailPresentationTrial) PriorSequence(t *testing.T, role int, anchor retailPresentationAnchor) retailPresentationObservation {
	t.Helper()
	if anchor.ID == "" || anchor.RecordSHA256 == "" || len(trial.activity.game.Snapshot().Pending) != 0 {
		t.Fatal("prior sequence needs an original captured authority and empty cutoff outbox")
	}
	key, state := anchor.Resource.key(t), anchor.Authority.state(t)
	session := trial.sessions[role]
	if session == nil {
		t.Fatal("prior sequence has no declared source role", role)
	}
	session.mu.Lock()
	header := session.restorationWire().sensorSequence
	if state.StartTick != -1 {
		if state.StartTick < 0 || uint32(state.StartTick) > anchor.HeaderSequence {
			session.mu.Unlock()
			t.Fatal("captured prior activation is outside its publication clock", anchor.ID)
		}
		age := anchor.HeaderSequence - uint32(state.StartTick)
		if age > header {
			session.mu.Unlock()
			t.Fatal("serving cutoff cannot retain the captured activation age", anchor.ID)
		}
		state.StartTick = int32(header - age)
	}
	session.selectedCore.MissionAuthority[key] = state
	session.mu.Unlock()
	return retailPresentationObservation{Role: role, At: time.Since(trial.origin), Header: header, Key: key, State: state}
}

// RetainedAge checks the actual serving clock rather than packet arrival time.
func assertRetailPresentationRetainedAge(t *testing.T, before, after retailPresentationObservation) {
	t.Helper()
	if before.Key != after.Key || before.State.StartTick != after.State.StartTick || after.Header <= before.Header ||
		!reflect.DeepEqual(before.State.Source, after.State.Source) {
		t.Fatal("refresh/update changed the retained native activation age", before, after)
	}
}
