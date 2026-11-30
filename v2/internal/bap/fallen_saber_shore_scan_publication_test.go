package bap

import (
	"bytes"
	"context"
	"errors"
	"io"
	"math"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// This fixture earns the Warsat through the real script, then supplies an
// admitted primary stream for testing the existing command writer and adapter.
// It does not stand in for native scanner progress or transport admission.
func saberShorePublicationTrial(t *testing.T) (*earnedCheckpointTrial, *activityInstance, *Session, StorySensorKey) {
	t.Helper()
	definition, spec := fallenSaberDefinition(), fallenSaberSpec()
	trial := newEarnedCheckpointTrial(t, definition, spec)
	trial.send("strike.scene.ready", map[string]any{"id": "warsat"})
	trial.send("strike.object", map[string]any{"name": "warsat_ghost", "atUnixMilli": 1000, "generation": 4, "authorityGeneration": 4,
		"authorityInteractionRevision": 1, "authorityInteractionActive": false,
		"interactionRevision": 1, "interactionActive": true})
	trial.send("strike.monitor", map[string]any{"name": "warsat_ring", "count": 1, "atUnixMilli": 1000})
	earnSaberCheckpointCapture(trial)
	if state := trial.runtime.Snapshot().State; state["phase"] != "shore_scan" || state["shoreScanRevision"] != float64(1) {
		t.Fatal("earned Warsat did not reach the shore scan", state)
	}
	if err := trial.runtime.Drain(t.Context(), func(game.Command) error { return nil }); err != nil {
		t.Fatal(err)
	}
	core := &selectedAccountCore{Catalog: spec.Catalog, Role: SelectedAccountPrimaryStream,
		ClientSceneInitialized: true, Published: true}
	core.Join = SelectedAccountJoin{ServiceToken: 1, Identity: SelectedAccountJoinIdentity{CharacterKey: 22}}
	scene, err := destinationPackageScene(spec.Catalog, 120)
	if err != nil {
		t.Fatal(err)
	}
	if err := definition.Adapter.InitializeScene(core, scene); err != nil {
		t.Fatal(err)
	}
	activity := &activityInstance{id: t.Name(), kind: spec.Catalog, policy: &definition, game: trial.runtime}
	session := &Session{activity: activity, restorationSocket: 1, selectedCore: core, selectedCoreOwned: true,
		resourceJoinGeneration: 3, serviceToken: [8]byte{7: 1}, outbound: make(chan outboundBatch, 4), conn: &storyPartialWriteConn{},
		cryptoReady: true, crypto: newSessionCryptoFromPlaintext(sessionPlaintext())}
	session.towerBubble.current = &bubbleReference{Index: 120}
	admitStrikePresentationSceneForTest(t, session)
	activity.sockets[0] = session
	key := earnedCheckpointSensor(t, spec.Catalog, saberScenario, "goto_hiveshore_phase_reliquary.gl_hive_door_r", 63)
	if core.MissionAuthority[key] != (GhostLinkState{}) {
		t.Fatal("constructor did not leave the scan unarmed", core.MissionAuthority[key])
	}
	return trial, activity, session, key
}

func saberShoreSenseBody(key StorySensorKey, sequence uint32, revision int32, progress float32) []byte {
	var writer SchemaBitWriter
	writer.WriteUint(0, 10)
	writer.WriteBit(true)
	writer.WriteUint(uint64(key.Key), 32)
	writer.WriteUint(uint64(key.Variant+1), 7)
	writer.WriteUint(uint64(key.Index+32768), 16)
	writer.WriteBit(true)
	// Mandatory 8080315e fields, independently retained in the native contract.
	writer.WriteBit(false)
	writer.WriteUint(uint64(math.Float32bits(progress)), 32)
	writer.WriteUint(uint64(uint32(revision)^0x80000000), 32)
	writer.WriteUint(uint64(sequence), 32)
	writer.WriteBit(false)
	return writer.Bytes()
}

func runSaberShorePublication(t *testing.T, session *Session, run func(context.Context) error) ([]orderedInitialSensorRecord, error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- run(ctx) }()
	var records []orderedInitialSensorRecord
	for {
		select {
		case err := <-done:
			return records, err
		case batch := <-session.outbound:
			for _, message := range batch.messages {
				row, err := ParseSelectedAccountResponse(message.payload)
				if err != nil {
					t.Fatal(err)
				}
				if row.RowKind != SASensorAuthUpdate {
					continue
				}
				stream, err := parseSensorInitializationRecords(row.Body)
				if err != nil {
					t.Fatal(err)
				}
				records = append(records, stream.Records...)
			}
			// A failed write is deliberately returned to the projector; the
			// retained frozen batch may be retried by the existing delivery path.
			_ = finishStoryBatch(session, batch)
		case <-ctx.Done():
			t.Fatal("shore scan publication did not finish", ctx.Err())
		}
	}
}

func TestFallenSaberShoreEncodedProgressRequiresPublishedEnabledDemand(t *testing.T) {
	t.Parallel()
	trial, activity, session, key := saberShorePublicationTrial(t)
	input := func(sequence uint32, revision int32, progress float32) []orderedInitialSensorRecord {
		t.Helper()
		body := saberShoreSenseBody(key, sequence, revision, progress)
		decoded, err := DecodeStorySense(body)
		if err != nil || len(decoded.Records) != 1 || decoded.Records[0].Sensor != key {
			t.Fatal("encoded native Ghost-link schema did not decode", decoded, err)
		}
		records, err := runSaberShorePublication(t, session, func(ctx context.Context) error {
			return activity.policy.Adapter.Input(ctx, activity, session, SelectedAccountRequest{Kind: SAKind06, Body: body})
		})
		if err != nil {
			t.Fatal(err)
		}
		return records
	}
	input(1, 1, 1.05)
	if trial.runtime.Snapshot().State["shoreScanComplete"] != false {
		t.Fatal("unarmed C06 earned the entrance scan")
	}
	command := game.Command{ID: "arm", Type: "objective.activate", Objective: "shore_scan"}
	session.selectedCore.PeerWithdrawn = true
	if err := activity.policy.Adapter.Project(t.Context(), activity, command, trial.runtime.Snapshot().State); !errors.Is(err, errStoryStreamPending) {
		t.Fatal("withdrawn stream accepted arming publication", err)
	}
	session.selectedCore.PeerWithdrawn = false
	if session.selectedCore.MissionAuthority[key] != (GhostLinkState{}) || len(activity.storyPending) != 0 {
		t.Fatal("rejected preparation installed enabled scan demand")
	}
	input(2, 1, 1.05)
	if trial.runtime.Snapshot().State["shoreScanComplete"] != false {
		t.Fatal("rejected arming authorized progress")
	}
	records, err := runSaberShorePublication(t, session, func(ctx context.Context) error {
		return activity.policy.Adapter.Project(ctx, activity, command, trial.runtime.Snapshot().State)
	})
	if err != nil || len(records) == 0 || session.selectedCore.MissionAuthority[key] != (GhostLinkState{RestartRevision: 1, Enabled: true}) || len(activity.storyPending) != 0 {
		t.Fatal("right-link arming was not delivered", records, err)
	}
	input(3, 2, 1.05)
	if trial.runtime.Snapshot().State["shoreScanComplete"] != false {
		t.Fatal("unacknowledged revision completed")
	}
	input(4, 1, 0.5)
	if trial.runtime.Snapshot().State["shoreScanComplete"] != false {
		t.Fatal("partial scan completed")
	}
	records = input(5, 1, 1.05)
	state := trial.runtime.Snapshot().State
	if state["shoreScanComplete"] != true || state["phase"] != "reach_bunker" || state["completed"] == true || state["scene"] != "warsat" ||
		session.selectedCore.MissionAuthority[key] != (GhostLinkState{RestartRevision: 1}) {
		t.Fatal("encoded current-revision completion did not withdraw the exact scan", state)
	}
	disabled := 0
	for _, record := range records {
		if record.Key != key {
			continue
		}
		reader := newBubbleReader(record.Data)
		reset, authorityPresent := reader.bit(), reader.bit()
		revision := int32(uint32(reader.u(32)) ^ 0x80000000)
		enabled, sensePresent := reader.bit(), reader.bit()
		if !reset || !authorityPresent || revision != 1 || enabled || sensePresent || reader.err != nil {
			t.Fatal("completion publication changed revision or left scan enabled", record, reader.err)
		}
		disabled++
	}
	if disabled != 1 || len(input(6, 1, 1.05)) != 0 {
		t.Fatal("completion withdrawal repeated", disabled)
	}
}

func TestFallenSaberShoreArmingWriteRetriesFrozenRevision(t *testing.T) {
	t.Parallel()
	trial, activity, session, key := saberShorePublicationTrial(t)
	conn := session.conn.(*storyPartialWriteConn)
	conn.fail = true
	command := game.Command{ID: "arm", Type: "objective.activate", Objective: "shore_scan"}
	project := func(ctx context.Context) error {
		return activity.policy.Adapter.Project(ctx, activity, command, trial.runtime.Snapshot().State)
	}
	first, err := runSaberShorePublication(t, session, project)
	if !errors.Is(err, io.ErrClosedPipe) || len(first) == 0 || len(activity.storyPending) != 1 {
		t.Fatal("failed arming lost its frozen delivery", first, err)
	}
	// The raw adapter is not a transport-dispatch test: prepared authority is
	// retained before the write. Exercise the actual pending-publication hook
	// and keep failure distinct from a completed delivery before input.
	_, err = runSaberShorePublication(t, session, session.resumePendingMissionPublications)
	if !errors.Is(err, io.ErrClosedPipe) || trial.runtime.Snapshot().State["shoreScanComplete"] != false {
		t.Fatal("failed publication hook reported success or credited a scan", err)
	}
	conn.fail = false
	retried, err := runSaberShorePublication(t, session, session.resumePendingMissionPublications)
	if err != nil || len(retried) != len(first) || len(activity.storyPending) != 0 || session.selectedCore.MissionAuthority[key] != (GhostLinkState{RestartRevision: 1, Enabled: true}) {
		t.Fatal("arming retry did not deliver its exact revision", retried, err)
	}
	for index := range first {
		if first[index].Key != retried[index].Key || first[index].Bits != retried[index].Bits || !bytes.Equal(first[index].Data, retried[index].Data) {
			t.Fatal("retry changed frozen scan authority", index)
		}
	}
}
