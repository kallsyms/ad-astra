package bap

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/internal/bapwire"
)

// Real selected-account admission, Current handling, S05 serialization and
// successful writer receipts establish this context. No initialized/owner or
// published-authority flags are installed by the fixture.
func publicAmbushTestWorld(t *testing.T, budget int, selections ...DirectorSelection) (*Session, *Session) {
	t.Helper()
	main := newPeerPublicationSession(t, NewRegistry(), nil, t.Name())
	if budget > 0 {
		main.server.WorldPopulationBudget = budget
	}
	selection := cosmodromePatrolActivity
	if len(selections) > 0 {
		selection = selections[0]
	}
	if _, err := main.resourceActivity.selectActivity(selection); err != nil {
		t.Fatal(err)
	}
	_, _ = admitGeneratedMissionForTest(t, main, "ambush-primary", selection)
	world, join := admitGeneratedMissionForTest(t, main, "ambush-world", selection, 321)
	world.lifetime, world.outbound = t.Context(), make(chan outboundBatch, 32)
	t.Cleanup(func() {
		world.mu.Lock()
		world.stopSensorIdle()
		world.selectedCore.Publication.stopScheduling()
		world.mu.Unlock()
		world.retireSelectedAccountCore()
	})
	publicAmbushRequest(t, world, NewSelectedAccountRequest(join.ServiceToken, SASendClientHeartbeat, []byte{0}, 0), false)
	publicAmbushRequest(t, world, movieCurrentRequest(join, 56, EmptyDefinitionHash), false)
	if world.selectedCore.Role != SelectedAccountCurrentWorldStream || !world.selectedCore.ClientSceneInitialized ||
		world.selectedCore.PublicWorld.Scenes[56] == nil {
		t.Fatal("normal handler did not establish actual initialized Steppes")
	}
	return main, world
}

func TestPublicMonitorAmbushRestorationAuxiliaryUsesPatrolWorldBinding(t *testing.T) {
	t.Parallel()
	_, world := publicAmbushTestWorld(t, 0, restorationActivity)
	if world.selectedCore.Catalog != "patrol_world" || world.selectedCore.Selection != restorationActivity {
		t.Fatal("Restoration auxiliary did not preserve separate activity/world source identity")
	}
	binding := steppesMonitorAmbushBindings[0]
	publicAmbushSeed(t, world, binding)
	publicAmbushRequest(t, world, publicAmbushSenseRequest(t, world, publicAmbushMonitor(binding.Monitor, 1, 1)), false)
	assertPublicAmbushQuota(t, world, binding, []int16{1, 2})
}

func publicAmbushRequest(t *testing.T, world *Session, request SelectedAccountRequest, fail bool) []outboundBatch {
	t.Helper()
	rows, err := runCinematicStoryOperation(t, world, func(ctx context.Context) error {
		handled, err := world.handleSelectedAccountCore(ctx, request)
		if !handled && err == nil {
			return fmt.Errorf("public request was not handled: %d", request.Kind)
		}
		return err
	}, fail)
	if err != nil {
		t.Fatal(err)
	}
	return rows
}

type publicAmbushTestSense struct {
	Key      StorySensorKey
	Sequence uint32
	Fields   bapwire.SchemaFields
}

func publicAmbushSenseRequest(t *testing.T, world *Session, records ...publicAmbushTestSense) SelectedAccountRequest {
	t.Helper()
	schemas, err := loadSensedSchemas()
	if err != nil {
		t.Fatal(err)
	}
	var writer SchemaBitWriter
	writer.WriteUint(uint64(world.restorationWire().sensorEpoch)<<1, 10)
	for _, record := range records {
		writer.WriteBit(true)
		writer.WriteUint(uint64(record.Key.Key), 32)
		writer.WriteUint(uint64(record.Key.Variant+1), 7)
		writer.WriteUint(uint64(record.Key.Index+32768), 16)
		writer.WriteBit(true)
		if err := (bapwire.SchemaRecord{Schema: bapwire.SchemaID(schemas[record.Key.Variant]), Fields: record.Fields}).WriteTo(&writer); err != nil {
			t.Fatal(err)
		}
		writer.WriteUint(uint64(record.Sequence), 32)
	}
	writer.WriteBit(false)
	return NewSelectedAccountRequest(world.serviceToken, SAKind06, writer.Bytes(), 0)
}

func publicAmbushMonitor(key StorySensorKey, sequence uint32, count int32) publicAmbushTestSense {
	matched := uint64(0)
	if count > 0 {
		matched = 1
	}
	return publicAmbushTestSense{key, sequence, bapwire.SchemaFields{
		0: {Scalar: matched}, 1: {Scalar: matched},
		2: {Scalar: uint64(uint32(count) ^ 0x80000000)}, 3: {Scalar: 0x80000000},
	}}
}

func publicAmbushQuota(key StorySensorKey, sequence uint32, generation *uint32, consumed []int32) publicAmbushTestSense {
	fields := bapwire.SchemaFields{}
	if generation != nil {
		fields[0] = bapwire.SchemaValue{Scalar: uint64(*generation)}
	}
	if consumed != nil {
		entries := make(map[int]bapwire.SchemaFields)
		for i, count := range consumed {
			entries[i] = bapwire.SchemaFields{0: {Scalar: uint64(uint32(count) ^ 0x80000000)}}
		}
		fields[10] = bapwire.SchemaValue{Fields: bapwire.SchemaFields{
			0: {Scalar: uint64(len(consumed))}, 1: {Array: &bapwire.SchemaArray{Count: len(consumed), Entries: entries}},
		}}
	}
	return publicAmbushTestSense{key, sequence, fields}
}

func publicAmbushSeed(t *testing.T, world *Session, binding publicMonitorAmbushBinding) {
	t.Helper()
	demand := world.selectedCore.MissionAuthority[binding.Squad].(SquadSensorState)
	publicAmbushRequest(t, world, publicAmbushSenseRequest(t, world,
		publicAmbushQuota(binding.Squad, world.selectedCore.Senses[binding.Squad].Sequence+1, demand.Generation, []int32{0, 0})), false)
}

func assertPublicAmbushQuota(t *testing.T, world *Session, binding publicMonitorAmbushBinding, counts []int16) {
	t.Helper()
	scene := world.selectedCore.PublicWorld.Scenes[56]
	state := scene.Ambushes[binding.Monitor]
	demand := world.selectedCore.MissionAuthority[binding.Squad].(SquadSensorState)
	if !reflect.DeepEqual(*demand.DesiredMemberCounts, counts) || !reflect.DeepEqual(scene.Authority[binding.Squad], demand) {
		t.Fatal("ambush retained quota differs", *demand.DesiredMemberCounts, counts)
	}
	// This record came from captureSensorWrite on the actual writer, not the
	// expected command or a source-only observer. Decode its independent schema.
	r := newBubbleReader(state.Published.Squad.Data)
	r.bit()
	if !r.bit() {
		t.Fatal("actual writer has no published squad authority")
	}
	fields, err := scanSelectedSchemaState(r, 0x8080071e, -1, 0, true)
	if err != nil || !fields[3].Present || !fields[5].Present || fields[5].Value != uint64(*demand.Generation) {
		t.Fatal("actual writer did not publish complete generation/quota", err)
	}
	var written []int16
	for _, item := range fields[3].Children[1].Children {
		written = append(written, int16(uint16(item.Value)^0x8000))
	}
	if !reflect.DeepEqual(written, counts) {
		t.Fatal("actual S05 quota differs", written, counts)
	}
}

func TestPublicMonitorAmbushActualWriterEntryAndConsumedRefill(t *testing.T) {
	t.Parallel()
	_, world := publicAmbushTestWorld(t, 0) // Actual default16, including ordinary Steppes allocation.
	for _, binding := range steppesMonitorAmbushBindings {
		publicAmbushSeed(t, world, binding)
		assertPublicAmbushQuota(t, world, binding, []int16{0, 0})
		before := world.selectedCore.MissionAuthority[binding.Squad].(SquadSensorState)
		batches := publicAmbushRequest(t, world, publicAmbushSenseRequest(t, world, publicAmbushMonitor(binding.Monitor, 1, 1)), false)
		assertPublicAmbushQuota(t, world, binding, []int16{1, 2})
		for _, batch := range batches {
			for key := range feedbackRecordKeys(t, feedbackBatchRows(t, batch)) {
				if key != binding.Squad {
					t.Fatal("entry emitted an unrelated controller, including an unsupported timer", key)
				}
			}
		}
		// More players, duplicate packets and rapid exit/re-entry do not
		// multiply an outstanding cohort (original3120 is the same constraint).
		for _, monitor := range []publicAmbushTestSense{
			publicAmbushMonitor(binding.Monitor, 2, 2), publicAmbushMonitor(binding.Monitor, 2, 2),
			publicAmbushMonitor(binding.Monitor, 3, 0), publicAmbushMonitor(binding.Monitor, 4, 1),
		} {
			publicAmbushRequest(t, world, publicAmbushSenseRequest(t, world, monitor), false)
		}
		assertPublicAmbushQuota(t, world, binding, []int16{1, 2})
		publicAmbushRequest(t, world, publicAmbushSenseRequest(t, world,
			publicAmbushQuota(binding.Squad, 2, nil, []int32{1, 1})), false)
		publicAmbushRequest(t, world, publicAmbushSenseRequest(t, world,
			publicAmbushMonitor(binding.Monitor, 5, 0), publicAmbushMonitor(binding.Monitor, 6, 1)), false)
		assertPublicAmbushQuota(t, world, binding, []int16{1, 2})
		publicAmbushRequest(t, world, publicAmbushSenseRequest(t, world,
			publicAmbushQuota(binding.Squad, 3, nil, []int32{1, 2})), false)
		assertPublicAmbushQuota(t, world, binding, []int16{1, 2}) // Staying inside is not another entry.
		publicAmbushRequest(t, world, publicAmbushSenseRequest(t, world,
			publicAmbushMonitor(binding.Monitor, 7, 0), publicAmbushMonitor(binding.Monitor, 8, 1)), false)
		assertPublicAmbushQuota(t, world, binding, []int16{2, 4})
		after := world.selectedCore.MissionAuthority[binding.Squad].(SquadSensorState)
		if *after.Generation != *before.Generation || *after.SpawnSeed != *before.SpawnSeed {
			t.Fatal("repeat entry restarted generation or seed")
		}
	}
	scene := world.selectedCore.PublicWorld.Scenes[56]
	if publicMonitorAmbushReserved(scene) > world.selectedCore.PublicWorld.PopulationBudget {
		t.Fatal("actual default scene exceeded its actor reservation budget")
	}
	t.Logf("STEPPES_MONITOR_RUNTIME %s", fmt.Sprintf("default_budget=%d reserved=%d bindings=%d", world.selectedCore.PublicWorld.PopulationBudget, publicMonitorAmbushReserved(scene), len(scene.Ambushes)))
}

func TestPublicMonitorAmbushNoBudgetConsumesEntryAndCapacityDoesNotTrigger(t *testing.T) {
	t.Parallel()
	_, world := publicAmbushTestWorld(t, 2)
	comms, cable := steppesMonitorAmbushBindings[0], steppesMonitorAmbushBindings[1]
	publicAmbushSeed(t, world, comms)
	publicAmbushSeed(t, world, cable)
	publicAmbushRequest(t, world, publicAmbushSenseRequest(t, world, publicAmbushMonitor(comms.Monitor, 1, 1)), false)
	assertPublicAmbushQuota(t, world, comms, []int16{0, 0})
	world.selectedCore.PublicWorld.mu.Lock()
	world.selectedCore.PublicWorld.PopulationBudget = 3 // Explicit capacity change, not a retail event.
	world.selectedCore.PublicWorld.mu.Unlock()
	publicAmbushRequest(t, world, publicAmbushSenseRequest(t, world,
		publicAmbushMonitor(comms.Monitor, 2, 2)), false)
	assertPublicAmbushQuota(t, world, comms, []int16{0, 0})
	publicAmbushRequest(t, world, publicAmbushSenseRequest(t, world,
		publicAmbushMonitor(comms.Monitor, 3, 0), publicAmbushMonitor(comms.Monitor, 4, 1)), false)
	assertPublicAmbushQuota(t, world, comms, []int16{1, 2})
	publicAmbushRequest(t, world, publicAmbushSenseRequest(t, world, publicAmbushMonitor(cable.Monitor, 1, 1)), false)
	assertPublicAmbushQuota(t, world, cable, []int16{0, 0})
	publicAmbushRequest(t, world, publicAmbushSenseRequest(t, world,
		publicAmbushQuota(comms.Squad, 2, nil, []int32{1, 2})), false)
	publicAmbushRequest(t, world, publicAmbushSenseRequest(t, world, publicAmbushMonitor(cable.Monitor, 2, 2)), false)
	assertPublicAmbushQuota(t, world, cable, []int16{0, 0})
	publicAmbushRequest(t, world, publicAmbushSenseRequest(t, world,
		publicAmbushMonitor(cable.Monitor, 3, 0), publicAmbushMonitor(cable.Monitor, 4, 1)), false)
	assertPublicAmbushQuota(t, world, cable, []int16{1, 2})
	if reserved := publicMonitorAmbushReserved(world.selectedCore.PublicWorld.Scenes[56]); reserved != 3 {
		t.Fatal("refill borrowed or multiplied reserved capacity", reserved)
	}
}

func TestPublicMonitorAmbushPartialWriteCannotEarnQuotaAndFrozenRetryPreservesBytes(t *testing.T) {
	t.Parallel()
	_, world := publicAmbushTestWorld(t, 0)
	binding := steppesMonitorAmbushBindings[0]
	publicAmbushSeed(t, world, binding)
	state := world.selectedCore.PublicWorld.Scenes[56].Ambushes[binding.Monitor]
	rows, err := world.destinationCoreSensorFeedback(publicAmbushSenseRequest(t, world, publicAmbushMonitor(binding.Monitor, 1, 1)))
	if err != nil || len(rows) == 0 {
		t.Fatal("owned entry did not prepare its finite demand", err)
	}
	world.mu.Lock()
	world.stopSensorIdle()
	world.mu.Unlock()
	if err := world.enqueueBatch(t.Context(), selectedAccountResponseBatch(rows)); err != nil {
		t.Fatal(err)
	}
	pending := nextStoryBatch(t, t.Context(), world)
	before := append([]byte(nil), state.Published.Squad.Data...)
	// The target exists only in planned authority; it has not passed the writer.
	publicAmbushRequest(t, world, publicAmbushSenseRequest(t, world,
		publicAmbushQuota(binding.Squad, 2, nil, []int32{1, 2})), false)
	if !reflect.DeepEqual(state.Consumed, []int32{0, 0}) {
		t.Fatal("unpublished allocation accepted consumed quota")
	}
	world.conn = &storyPartialWriteConn{fail: true}
	if err := world.writeMessages(pending.messages); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal("partial transport control did not fail", err)
	}
	if !bytes.Equal(before, state.Published.Squad.Data) {
		t.Fatal("partial batch advanced the actual published authority")
	}
	retryMessages := append([]outboundMessage(nil), pending.messages...)
	if err := world.enqueueBatch(t.Context(), retryMessages); err != nil {
		t.Fatal(err)
	}
	retry := nextStoryBatch(t, t.Context(), world)
	for i := range retry.messages {
		if retry.messages[i].context != pending.messages[i].context || !bytes.Equal(retry.messages[i].payload, pending.messages[i].payload) {
			t.Fatal("retry changed frozen selected-account bytes/context")
		}
	}
	world.conn = &storyPartialWriteConn{}
	if err := world.writeMessages(retry.messages); err != nil {
		t.Fatal(err)
	}
	assertPublicAmbushQuota(t, world, binding, []int16{1, 2})
	publicAmbushRequest(t, world, publicAmbushSenseRequest(t, world,
		publicAmbushQuota(binding.Squad, 3, nil, []int32{1, 2})), false)
	if !reflect.DeepEqual(state.Consumed, []int32{1, 2}) {
		t.Fatal("successful retry did not allow a later fresh quota report")
	}
}

func replacePublicAmbushTestWorld(t *testing.T, main, world *Session) *Session {
	t.Helper()
	world.mu.Lock()
	world.stopSensorIdle()
	world.selectedCore.Publication.stopScheduling()
	world.mu.Unlock()
	world.closed.Store(true)
	replacement, join := admitGeneratedMissionForTest(t, main, "ambush-replacement", cosmodromePatrolActivity, 322)
	replacement.lifetime, replacement.outbound = t.Context(), make(chan outboundBatch, 32)
	t.Cleanup(func() {
		replacement.mu.Lock()
		replacement.stopSensorIdle()
		replacement.selectedCore.Publication.stopScheduling()
		replacement.mu.Unlock()
		replacement.retireSelectedAccountCore()
	})
	publicAmbushRequest(t, replacement, NewSelectedAccountRequest(join.ServiceToken, SASendClientHeartbeat, []byte{0}, 0), false)
	publicAmbushRequest(t, replacement, movieCurrentRequest(join, 56, EmptyDefinitionHash), false)
	return replacement
}

func TestPublicMonitorAmbushReplacementRetainsPreseedEntryLatch(t *testing.T) {
	t.Parallel()
	main, world := publicAmbushTestWorld(t, 0)
	binding := steppesMonitorAmbushBindings[0]
	// A valid monitor entry before its native F1 generation seed is consumed,
	// but cannot allocate. Neither reconnect nor the seed itself is a new entry.
	publicAmbushRequest(t, world, publicAmbushSenseRequest(t, world, publicAmbushMonitor(binding.Monitor, 1, 1)), false)
	state := world.selectedCore.PublicWorld.Scenes[56].Ambushes[binding.Monitor]
	if !state.Inside {
		t.Fatal("preseed entry lost its world latch")
	}
	replacement := replacePublicAmbushTestWorld(t, main, world)
	if replacement.selectedCore.PublicWorld.Scenes[56].Ambushes[binding.Monitor] != state || !state.Inside {
		t.Fatal("new simulator recreated the retained entry latch")
	}
	publicAmbushSeed(t, replacement, binding)
	publicAmbushRequest(t, replacement, publicAmbushSenseRequest(t, replacement, publicAmbushMonitor(binding.Monitor, 1, 1)), false)
	assertPublicAmbushQuota(t, replacement, binding, []int16{0, 0})
	publicAmbushRequest(t, replacement, publicAmbushSenseRequest(t, replacement,
		publicAmbushMonitor(binding.Monitor, 2, 0), publicAmbushMonitor(binding.Monitor, 3, 1)), false)
	assertPublicAmbushQuota(t, replacement, binding, []int16{1, 2})
	_, err := world.destinationCoreSensorFeedback(publicAmbushSenseRequest(t, world,
		publicAmbushMonitor(binding.Monitor, 2, 0)))
	if err == nil || !state.Inside || !state.Published.Owner.matches(replacement, replacement.selectedCore) {
		t.Fatal("stale simulator changed the replacement's entry/publication ownership")
	}
}

func TestPublicMonitorAmbushReplacementRetainsNoBudgetEntryLatch(t *testing.T) {
	t.Parallel()
	main, world := publicAmbushTestWorld(t, 2)
	binding := steppesMonitorAmbushBindings[0]
	publicAmbushSeed(t, world, binding)
	publicAmbushRequest(t, world, publicAmbushSenseRequest(t, world, publicAmbushMonitor(binding.Monitor, 1, 1)), false)
	state := world.selectedCore.PublicWorld.Scenes[56].Ambushes[binding.Monitor]
	replacement := replacePublicAmbushTestWorld(t, main, world)
	if replacement.selectedCore.PublicWorld.Scenes[56].Ambushes[binding.Monitor] != state || !state.Inside {
		t.Fatal("replacement lost a no-budget entry")
	}
	publicAmbushSeed(t, replacement, binding)
	replacement.selectedCore.PublicWorld.mu.Lock()
	replacement.selectedCore.PublicWorld.PopulationBudget = 3
	replacement.selectedCore.PublicWorld.mu.Unlock()
	publicAmbushRequest(t, replacement, publicAmbushSenseRequest(t, replacement, publicAmbushMonitor(binding.Monitor, 1, 1)), false)
	assertPublicAmbushQuota(t, replacement, binding, []int16{0, 0})
	publicAmbushRequest(t, replacement, publicAmbushSenseRequest(t, replacement,
		publicAmbushMonitor(binding.Monitor, 2, 0), publicAmbushMonitor(binding.Monitor, 3, 1)), false)
	assertPublicAmbushQuota(t, replacement, binding, []int16{1, 2})
}

func TestPublicMonitorAmbushPacketOrderAndFreshness(t *testing.T) {
	t.Parallel()
	for _, quotaFirst := range []bool{false, true} {
		t.Run(fmt.Sprintf("quotaFirst%v", quotaFirst), func(t *testing.T) {
			_, world := publicAmbushTestWorld(t, 0)
			binding := steppesMonitorAmbushBindings[0]
			publicAmbushSeed(t, world, binding)
			publicAmbushRequest(t, world, publicAmbushSenseRequest(t, world, publicAmbushMonitor(binding.Monitor, 1, 1)), false)
			publicAmbushRequest(t, world, publicAmbushSenseRequest(t, world, publicAmbushMonitor(binding.Monitor, 2, 0)), false)
			entry, quota := publicAmbushMonitor(binding.Monitor, 3, 1), publicAmbushQuota(binding.Squad, 2, nil, []int32{1, 2})
			records := []publicAmbushTestSense{entry, quota}
			if quotaFirst {
				records = []publicAmbushTestSense{quota, entry}
			}
			publicAmbushRequest(t, world, publicAmbushSenseRequest(t, world, records...), false)
			want := []int16{1, 2}
			if quotaFirst {
				want = []int16{2, 4}
			}
			assertPublicAmbushQuota(t, world, binding, want)
			publicAmbushRequest(t, world, publicAmbushSenseRequest(t, world, publicAmbushMonitor(binding.Monitor, 3, 1)), false)
			assertPublicAmbushQuota(t, world, binding, want)
		})
	}
}

func TestPublicMonitorAmbushRejectsStaleEpochWrongEchoAndWholePacketForeignKey(t *testing.T) {
	t.Parallel()
	_, world := publicAmbushTestWorld(t, 0)
	binding := steppesMonitorAmbushBindings[0]
	publicAmbushSeed(t, world, binding)
	state := world.selectedCore.PublicWorld.Scenes[56].Ambushes[binding.Monitor]
	wrongEcho := publicAmbushMonitor(binding.Monitor, 1, 1)
	wrongEcho.Fields[3] = bapwire.SchemaValue{Scalar: 0x80000001}
	publicAmbushRequest(t, world, publicAmbushSenseRequest(t, world, wrongEcho), false)
	if state.Inside {
		t.Fatal("unacknowledged monitor authority echo earned an entry")
	}
	stale := publicAmbushSenseRequest(t, world, publicAmbushMonitor(binding.Monitor, 2, 1))
	stale.Body[1] ^= 0x80 // Prefix bit8: epoch bit0, independently framed before the record chain.
	publicAmbushRequest(t, world, stale, false)
	if state.Inside {
		t.Fatal("previous load epoch earned an entry")
	}
	foreign := publicAmbushMonitor(StorySensorKey{0x12345678, 28, 63}, 1, 1)
	_, err := world.destinationCoreSensorFeedback(publicAmbushSenseRequest(t, world,
		publicAmbushMonitor(binding.Monitor, 2, 1), foreign))
	if err == nil || state.Inside {
		t.Fatal("foreign later record allowed a partial packet commit")
	}
	publicAmbushRequest(t, world, publicAmbushSenseRequest(t, world, publicAmbushMonitor(binding.Monitor, 2, 1)), false)
	assertPublicAmbushQuota(t, world, binding, []int16{1, 2})
}

func TestPublicMonitorAmbushGenerationAndQuotaExhaustionFailClosed(t *testing.T) {
	t.Parallel()
	for _, boundary := range []string{"generation", "quota"} {
		t.Run(boundary, func(t *testing.T) {
			_, world := publicAmbushTestWorld(t, 0)
			binding := steppesMonitorAmbushBindings[0]
			scene := world.selectedCore.PublicWorld.Scenes[56]
			state := scene.Ambushes[binding.Monitor]
			demand := world.selectedCore.MissionAuthority[binding.Squad].(SquadSensorState)
			if boundary == "generation" {
				// A different producer's terminal generation must not be wrapped,
				// adopted or restarted by this public policy.
				demand.Generation = resourcePointer(uint32(0x7fffffff))
			} else {
				// Synthetic protocol-limit fixture, not a retail population.
				demand.DesiredMemberCounts = resourcePointer([]int16{32767, 32767})
			}
			scene.Authority[binding.Squad], world.selectedCore.MissionAuthority[binding.Squad] = demand, demand
			refresh := make([]byte, 8)
			binary.BigEndian.PutUint32(refresh[4:], 0x80000007)
			publicAmbushRequest(t, world, NewSelectedAccountRequest(world.serviceToken, SAActivityClientRequestRefresh, refresh, 0), false)
			consumed := []int32{0, 0}
			if boundary == "quota" {
				consumed = []int32{32767, 32767}
			}
			publicAmbushRequest(t, world, publicAmbushSenseRequest(t, world,
				publicAmbushQuota(binding.Squad, 1, demand.Generation, consumed)), false)
			publicAmbushRequest(t, world, publicAmbushSenseRequest(t, world, publicAmbushMonitor(binding.Monitor, 1, 1)), false)
			current := world.selectedCore.MissionAuthority[binding.Squad].(SquadSensorState)
			if !reflect.DeepEqual(current, demand) || state.Generation != 1 {
				t.Fatal("exhausted generation/vector wrapped or took over another producer")
			}
		})
	}
}
