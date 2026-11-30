package bap

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"slices"
	"testing"
	"testing/synctest"
)

func passengerACKInput(t *testing.T, a *exclusionZoneAVTrial, frame int) retailPresentationInput {
	t.Helper()
	for _, input := range a.source.OriginalInputs {
		if input.FrameOrder != frame || input.Kind != SAKind06 {
			continue
		}
		raw := retailPresentationBytes(t, input.InnerHex, input.InnerSHA256, input.ID)
		update, err := DecodeStorySense(raw[4:])
		if err != nil {
			t.Fatal(err)
		}
		for _, record := range update.Records {
			if record.Sensor == (StorySensorKey{exclusionZoneBunker, 2, 6}) {
				if _, present := record.NativeFields[7]; present {
					return input
				}
			}
		}
	}
	t.Fatal("original same-batch passenger ACK missing", frame)
	return retailPresentationInput{}
}

// Reorder or remove complete original C06 record bit spans. No getter value,
// generation, consumed counter or sequence is manufactured by this control.
func passengerReorderOriginal(t *testing.T, input retailPresentationInput, removePilot, reverse bool) retailPresentationInput {
	t.Helper()
	raw := retailPresentationBytes(t, input.InnerHex, input.InnerSHA256, input.ID)
	r := newBubbleReader(raw[4:])
	prefix := r.u(10)
	schemas, err := loadSensedSchemas()
	if err != nil {
		t.Fatal(err)
	}
	type row struct {
		key  StorySensorKey
		data []byte
		bits int
	}
	var rows []row
	for r.bit() && r.err == nil {
		start := r.Position
		key := StorySensorKey{uint32(r.u(32)), int(r.u(7)) - 1, int(r.u(16)) - 32768}
		if !r.bit() {
			t.Fatal("unexpected absent original getter")
		}
		if _, err := scanSelectedSchemaState(r, schemas[key.Variant], -1, 0, true); err != nil {
			t.Fatal(err)
		}
		r.u(32)
		end := r.Position
		copyReader := newBubbleReader(raw[4:])
		copyReader.Position = start
		rows = append(rows, row{key, readOpaqueBits(copyReader, end-start), end - start})
	}
	if r.err != nil {
		t.Fatal(r.err)
	}
	if reverse {
		slices.Reverse(rows)
	}
	var w SchemaBitWriter
	w.WriteUint(prefix, 10)
	for _, row := range rows {
		if removePilot && row.key == (StorySensorKey{exclusionZoneBunker, 2, 6}) {
			continue
		}
		w.WriteBit(true)
		writeOpaqueBits(&w, row.data, row.bits)
	}
	w.WriteBit(false)
	derived := append(slices.Clone(raw[:4]), w.Bytes()...)
	input.ID += "/declared-record-control"
	input.InnerHex = hex.EncodeToString(derived)
	input.InnerSHA256 = fmtPassengerHash(derived)
	input.SchemaHex = hex.EncodeToString(derived[4:])
	if _, err := DecodeStorySense(derived[4:]); err != nil {
		t.Fatal(err)
	}
	return input
}
func fmtPassengerHash(raw []byte) string {
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

func TestPassengerSquadOriginalSameBatchOrderAndRemoval(t *testing.T) {
	t.Parallel()
	for _, mode := range []string{"original", "reversed", "without_ack", "foreign_selection", "stale_epoch", "new_join", "stale_ack", "unrelated_pending"} {
		t.Run(mode, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				a := newExclusionZoneAVTrial(t)
				a.toControl()
				a.inputFrames(38399, 38418)
				input := passengerACKInput(t, a, 38426)
				if mode == "reversed" {
					input = passengerReorderOriginal(t, input, false, true)
				}
				if mode == "without_ack" {
					input = passengerReorderOriginal(t, input, true, false)
				}
				session := a.trial.sessions[1]
				core := session.selectedCore
				if mode == "stale_ack" {
					a.inputFrames(38521, 38521)
				}
				if mode == "new_join" {
					session.resourceJoinGeneration++
				}
				if mode == "foreign_selection" {
					core.Selection = marsGardensSpireActivity
				}
				if mode == "stale_epoch" {
					session.restorationWire().sensorEpoch++
					core.Load.Epoch++
				}
				if mode == "unrelated_pending" {
					a.trial.connections[1].fail.Store(true)
					err := a.trial.activity.projectStoryCommands(a.trial.ctx, "unrelated-pending-voice", []storySensorCommand{primarySequenceCommand(exclusionZoneNarrative, "seq_dialog_plains_control_near", 0)})
					if !errors.Is(err, io.ErrClosedPipe) || !core.MissionPublishing {
						t.Fatal("control did not create actual failed unrelated publication", err)
					}
				}
				_, request := a.trial.request(t, 1, input)
				if _, err := session.destinationCoreSensorFeedback(request); err != nil {
					t.Fatal(err)
				}
				allowed := mode == "original" || mode == "reversed" || mode == "unrelated_pending"
				key := StorySensorKey{exclusionZoneBunker, 1, 10}
				proof, found := core.passengerSquadProofs[key]
				if found != allowed {
					t.Fatal("passenger identity crossed ownership/publication or lost actual same-batch ACK", mode, found)
				}
				if _, explicit := core.squadGenerationProofs[key]; explicit {
					t.Fatal("carrier allocation mislabeled explicit native F1 receive")
				}
				if found && (proof.IdentitySource != "native_carrier_ack_and_published_passenger_vector" || core.squadGenerationProofs[key].Source != "") {
					t.Fatal("identity mislabeled as explicit F1 receive", proof)
				}
				if !allowed && core.Senses[key].Sequence != 0 {
					t.Fatal("unallocated sparse quota advanced raw highwater")
				}
				a.trial.connections[1].fail.Store(false)
			})
		})
	}
}

func TestPassengerSquadPreparedUnwrittenVectorCannotCreateAttachment(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		a := newExclusionZoneAVTrial(t)
		a.toControl()
		// Seed only the current native pilot identity before arrival. No published
		// positive F1 demand or attached vector exists at this point.
		a.inputFrames(38399, 38416)
		core := a.trial.sessions[1].selectedCore
		snapshot := a.trial.activity.game.Snapshot().State
		groups, err := exclusionZonePopulation("base-legionaries", snapshot)
		if err != nil {
			t.Fatal(err)
		}
		refs, err := exclusionZonePassengerReferences("base", 1, snapshot)
		if err != nil {
			t.Fatal(err)
		}
		ship, err := exclusionZoneTransportCommands("base", "attach", refs)
		if err != nil {
			t.Fatal(err)
		}
		a.trial.connections[1].fail.Store(true)
		err = a.trial.activity.projectStoryCommands(a.trial.ctx, "failed-passenger-deployment", append(groups, ship...))
		if !errors.Is(err, io.ErrClosedPipe) || !core.MissionPublishing {
			t.Fatal("control did not fail a real whole deployment write", err)
		}
		input := passengerACKInput(t, a, 38426)
		_, request := a.trial.request(t, 1, input)
		if _, err := a.trial.sessions[1].destinationCoreSensorFeedback(request); err != nil {
			t.Fatal(err)
		}
		key := StorySensorKey{exclusionZoneBunker, 1, 10}
		if _, present := core.passengerSquadProofs[key]; present {
			t.Fatal("prepared vector borrowed failed-write credit")
		}
		if state := core.MissionAuthority[key].(SquadSensorState); state.passengerAllocation != nil {
			t.Fatal("desired demand manufactured earned attachment")
		}
		a.trial.connections[1].fail.Store(false)
	})
}

func TestPassengerSquadRetiredCarrierReplacementNeedsItsOwnSuccessfulInitializer(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		a := newExclusionZoneAVTrialAt(t, 1)
		a.toControl()
		for _, input := range a.source.OriginalInputs {
			if input.FrameOrder >= 38647 && input.FrameOrder <= 39042 && (input.Kind == SAKind06 || input.Kind == SAIncident) {
				a.adapterInput(input)
			}
		}
		old := a.trial.sessions[1]
		key := StorySensorKey{exclusionZoneBunker, 1, 9}
		prior := old.selectedCore.MissionAuthority[key].(SquadSensorState)
		if prior.passengerAllocation == nil || prior.passengerAllocation.Epoch == "" || a.pilot("base").Enabled {
			t.Fatal("control did not leave live unloaded passengers after carrier retirement")
		}
		old.closed.Store(true)
		replacement, request := admitGeneratedMissionForTest(t, a.trial.main, t.Name()+"/replacement", marsExclusionZoneActivity, 56781)
		core := replacement.selectedCore
		if core == old.selectedCore || !core.ResumedMission || core.ResumedScene != 144 || len(core.passengerSquadProofs) != 0 {
			t.Fatal("fresh admission transplanted receiver proof")
		}
		replacement.outbound = make(chan outboundBatch, 8)
		startTriggerAdmissionWriter(t, replacement)
		a.trial.sessions[1] = replacement
		replacement.activity = a.trial.activity
		a.trial.activity.sockets[0] = replacement
		replacement.restorationSocket = 1
		wire := replacement.restorationWire()
		wire.current = &bubbleReference{Index: 144, Ordinal: 144, Kind: 1}
		wire.active = true
		wire.pendingScene = nil
		wire.handoff = false
		wire.sensorEpoch = 1
		core.Load.Epoch = 1
		core.Load.GoalPhase = 0
		core.PendingMissionSceneLoad = nil
		core.Published = true
		core.ClientSceneInitialized = true
		core.PhaseScenes.observeCurrent(*wire.current)
		admitStrikePresentationSceneForTest(t, replacement)
		wire.restoreSensorClock(old.restorationWire().sensorClock())
		// The same allocation annotation is retained, while receiver observations
		// and successful-write snapshots are fresh under the new join.
		state := core.MissionAuthority[key].(SquadSensorState)
		if state.passengerAllocation == nil || state.passengerAllocation.Epoch != prior.passengerAllocation.Epoch {
			t.Fatal("retained attachment allocation was lost")
		}
		body, err := core.buildDestinationSensorSnapshot(144, true, true)
		if err != nil || len(body) == 0 {
			t.Fatal("new recipient initializer", err)
		}
		records, err := readInitialSensorRecords(body)
		if err != nil || !passengerInitializerIdentity(records[key], state) {
			t.Fatal("actual new-recipient S05 lacks source-proven gen0/sequence initializer", err)
		}
		messages := selectedAccountResponseBatch([]SelectedAccountResponse{wire.sensorResponse(replacement.serviceToken, body)})
		connection := replacement.conn.(*storyPartialWriteConn)
		connection.fail = true
		if err := replacement.enqueueBatchAndWait(a.trial.ctx, messages); !errors.Is(err, io.ErrClosedPipe) {
			t.Fatal("initializer partial-write control", err)
		}
		_ = request
		var quota retailPresentationInput
		for _, input := range a.source.OriginalInputs {
			if input.Kind != SAKind06 || input.FrameOrder < 39190 || input.FrameOrder > 39205 {
				continue
			}
			raw := retailPresentationBytes(t, input.InnerHex, input.InnerSHA256, input.ID)
			update, err := DecodeStorySense(raw[4:])
			if err != nil {
				t.Fatal(err)
			}
			for _, row := range update.Records {
				if row.Sensor == key {
					if observed, ok := row.SquadState(); ok && observed.ConsumedByTemplate != nil {
						quota = input
					}
				}
			}
		}
		if quota.ID == "" {
			t.Fatal("original late passenger quota missing")
		}
		_, native := a.trial.request(t, 1, quota)
		if _, err := replacement.destinationCoreSensorFeedback(native); err != nil {
			t.Fatal(err)
		}
		if _, exists := core.passengerSquadProofs[key]; exists {
			t.Fatal("failed initializer granted new receiver identity")
		}
		connection.fail = false
		if err := replacement.enqueueBatchAndWait(a.trial.ctx, messages); err != nil {
			t.Fatal("whole initializer retry", err)
		}
		if _, err := replacement.destinationCoreSensorFeedback(native); err != nil {
			t.Fatal(err)
		}
		proof, exists := core.passengerSquadProofs[key]
		if !exists || proof.IdentitySource != "written_new_recipient_initializer_for_retained_native_attachment" {
			t.Fatal("retired carrier's retained allocation cannot bind fresh sparse quota", proof)
		}
		if len(core.squadGenerationProofs) != 0 {
			t.Fatal("sent initializer fabricated an explicit native F1 receive")
		}
		if err := a.trial.activity.policy.Adapter.Input(a.trial.ctx, a.trial.activity, replacement, native); err != nil {
			t.Fatal(err)
		}
		if a.trial.activity.game.Snapshot().State["clearedGroups"].(map[string]any)["sq_base_phalanx"] != true {
			t.Fatal("actual replacement quota did not retire the remaining passenger")
		}
	})
}

func TestPassengerSquadInitializerUsesOriginalNativeIdentityWithoutPopulation(t *testing.T) {
	t.Parallel()
	source := exclusionZoneAVSource(t)
	var original initialSensorRecord
	for _, output := range source.OriginalOutputs {
		if output.FrameOrder != 38018 {
			continue
		}
		raw := retailPresentationBytes(t, output.InnerHex, output.InnerSHA256, output.ID)
		stream, err := parseSensorInitializationRecords(raw)
		if err != nil {
			t.Fatal(err)
		}
		for _, row := range stream.Records {
			if row.Key == (StorySensorKey{exclusionZoneBunker, 1, 9}) {
				original = row.initialSensorRecord
			}
		}
	}
	if original.Bits == 0 {
		t.Fatal("independent original cold passenger constructor missing")
	}
	reader := newBubbleReader(original.Data)
	reader.bit()
	if !reader.bit() {
		t.Fatal("original authority missing")
	}
	if _, err := scanSelectedSchemaState(reader, 0x8080071e, -1, 0, true); err != nil {
		t.Fatal(err)
	}
	if !reader.bit() {
		t.Fatal("original native initializer missing")
	}
	reader.bit()
	sensedReset, sensedPresent := reader.bit(), reader.bit()
	if !sensedReset || !sensedPresent {
		t.Fatal("original native initializer lacks separate sensed reset")
	}
	fields, err := scanSelectedSchemaState(reader, 0x80800357, -1, 0, true)
	if err != nil {
		t.Fatal(err)
	}
	values := senseSchemaFields(fields)
	if values[0].Value != 0 || reader.u(32) != 0 || reader.Position != original.Bits {
		t.Fatal("original initializer was not native gen0/sequence0")
	}
	state := SquadSensorState{Generation: resourcePointer(uint32(0)), DesiredMemberCounts: resourcePointer([]int16{0})}
	encoded, err := state.recordWithPassengerInitializer(true, true)
	if err != nil || !passengerInitializerIdentity(encoded, state) {
		t.Fatal("typed initializer differs from original identity contract", err)
	}
	expected, err := state.record(false)
	if err != nil {
		t.Fatal(err)
	}
	sent := newBubbleReader(encoded.Data)
	sent.Position = expected.Bits - 1
	sent.bit()
	sent.bit()
	sent.bit()
	sent.bit()
	scalar, err := scanSelectedSchemaState(sent, 0x80800357, -1, 0, true)
	if err != nil {
		t.Fatal(err)
	}
	observed := StorySenseRecord{Sensor: StorySensorKey{exclusionZoneBunker, 1, 9}, SchemaFields: senseSchemaFields(scalar)}
	squad, ok := observed.SquadState()
	if !ok || squad.ConsumedByTemplate != nil {
		t.Fatal("sender initializer invented consumed quota")
	}
	plain, err := state.record(true)
	if err != nil || passengerInitializerIdentity(plain, state) {
		t.Fatal("ordinary serializer gained an implicit sensed reset")
	}
	if _, err := (SquadSensorState{Generation: resourcePointer(uint32(1))}).recordWithPassengerInitializer(true, true); err == nil {
		t.Fatal("initializer accepted ordinary positive generation")
	}
}

func TestPassengerSquadCurrentOccurrenceNeedsItsOwnWrittenInitializer(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		a := newExclusionZoneAVTrial(t)
		key := StorySensorKey{exclusionZoneBunker, 1, 9}
		session := a.trial.sessions[1]
		core := session.selectedCore
		state := core.MissionAuthority[key].(SquadSensorState)
		// This fixture attaches its live writer lifetime after admission. Send
		// the complete constructor explicitly before asserting actual receipt.
		initial, err := core.buildDestinationSensorSnapshot(144, true, true)
		if err != nil {
			t.Fatal(err)
		}
		initialMessages := selectedAccountResponseBatch([]SelectedAccountResponse{session.restorationWire().sensorResponse(session.serviceToken, initial)})
		if err := session.enqueueBatchAndWait(a.trial.ctx, initialMessages); err != nil {
			t.Fatal(err)
		}
		if core.needsPassengerSquadInitializer(key, state, 144) {
			t.Fatal("actual first scene writer did not retain its initializer receipt")
		}
		// A native Current occurrence is a separate recipient construction even
		// if this byte epoch repeats. No received quota or attachment is invented.
		core.PhaseScenes.observeCurrent(bubbleReference{Index: 24, Ordinal: 24, Kind: 1})
		core.PhaseScenes.observeCurrent(bubbleReference{Index: 144, Ordinal: 144, Kind: 1})
		if !core.needsPassengerSquadInitializer(key, state, 144) {
			t.Fatal("earlier Current occurrence suppressed fresh initializer")
		}
		body, err := core.buildDestinationSensorSnapshot(144, true, true)
		if err != nil {
			t.Fatal(err)
		}
		records, err := readInitialSensorRecords(body)
		if err != nil || !passengerInitializerIdentity(records[key], state) {
			t.Fatal("actual new-occurrence S05 omitted initializer", err)
		}
		messages := selectedAccountResponseBatch([]SelectedAccountResponse{session.restorationWire().sensorResponse(session.serviceToken, body)})
		a.trial.connections[1].fail.Store(true)
		if err := session.enqueueBatchAndWait(a.trial.ctx, messages); !errors.Is(err, io.ErrClosedPipe) {
			t.Fatal("new occurrence failed-write control", err)
		}
		if !core.needsPassengerSquadInitializer(key, state, 144) {
			t.Fatal("failed new occurrence write borrowed prior initializer credit")
		}
		a.trial.connections[1].fail.Store(false)
		if err := session.enqueueBatchAndWait(a.trial.ctx, messages); err != nil {
			t.Fatal(err)
		}
		if core.needsPassengerSquadInitializer(key, state, 144) {
			t.Fatal("successful new occurrence write did not settle initializer")
		}
	})
}

func TestPassengerSquadLeasedAdmissionCannotRenewJoinOnExistingCore(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		a := newExclusionZoneAVTrial(t)
		session := a.trial.sessions[1]
		core := session.selectedCore
		generation := session.resourceJoinGeneration
		if !session.resourceServiceOwned {
			t.Fatal("Exclusion production admission must use authenticated service lease")
		}
		body, err := core.Join.Marshal()
		if err != nil {
			t.Fatal(err)
		}
		request := NewSelectedAccountRequest(session.serviceToken, SAJoinRequest, body, 0)
		if err := session.observeResourceJoin(a.trial.ctx, request.Marshal()); err != nil {
			t.Fatal("current lease repeat", err)
		}
		if session.selectedCore != core || session.resourceJoinGeneration != generation {
			t.Fatal("repeat native join changed recipient scope")
		}
		main := a.trial.main
		main.mu.Lock()
		main.resourceActivity.Generation++
		main.mu.Unlock()
		if err := session.observeResourceJoin(a.trial.ctx, request.Marshal()); err == nil {
			t.Fatal("retired service lease renewed resource generation on an old core")
		}
		if session.selectedCore != core || session.resourceJoinGeneration != generation {
			t.Fatal("rejected renewed join mutated constructor recipient scope")
		}
	})
}
