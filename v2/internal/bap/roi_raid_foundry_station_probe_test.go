package bap

import (
	"compress/gzip"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"reflect"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func roiRaidStationProbeFixture(t *testing.T) (*activityInstance, *Session, *storyPartialWriteConn, <-chan []outboundMessage, time.Time) {
	t.Helper()
	return roiRaidStationProbeCriterionFixture(t, false)
}

func roiRaidStationProbeCriterionFixture(t *testing.T, criterion bool) (*activityInstance, *Session, *storyPartialWriteConn, <-chan []outboundMessage, time.Time) {
	t.Helper()
	activity, source, connection, written := roiRaidStationWriterFixture(t)
	now := time.Now()
	person := roiRaidObservedPlayer(t, activity, source)
	admission := fmt.Sprintf("%x", source.selectedCore.combatAdmissionIdentity)
	join := fmt.Sprintf("%016x", source.resourceJoinGeneration)
	use := admission + "/" + join + "/00000000"
	data := map[string]any{
		"epoch": 1, "source": "f-use/" + admission + "/" + join, "generation": 1, "sequence": 1, "serial": 0,
		"atUnixMilli": now.UnixMilli(), "use": use, "player": fmt.Sprintf("%016x", source.selectedCore.Join.Identity.CharacterKey),
		"playerLife": person["life"], "admission": person["admission"], "participant": person["participant"], "nativeSource": person["nativeSource"],
		"sourceAdmission": admission, "sourceJoin": join, "nativeAcceptedUse": true,
	}
	if criterion {
		data["nativeChargeCriterion"] = "22ea417b"
	}
	if err := activity.game.Dispatch(t.Context(), game.Event{ID: "source-use-fixture", Type: "roi.foundry.use.reported", Data: data}); err != nil {
		t.Fatal(err)
	}
	if len(roiRaidFoundryStationPending(activity.game.Snapshot().State)) != 1 {
		t.Fatal("genuine-use policy fixture did not create pending attribution", activity.game.Snapshot().State)
	}
	return activity, source, connection, written, now
}

func roiRaidStationWriterFixture(t *testing.T) (*activityInstance, *Session, *storyPartialWriteConn, <-chan []outboundMessage) {
	t.Helper()
	raid, initial := roiRaidInputFixture(t, "foundry")
	activity, source, connection, written := resumeAllocationFixture(t)
	activity.kind, activity.policy, activity.selection, activity.game = raid.kind, raid.policy, raid.selection, raid.game
	source.selectedCore, source.towerBubble, source.serviceToken = initial.selectedCore, initial.towerBubble, initial.serviceToken
	source.server = &Server{clientBuild: bapwire.ClientBuildOrbis56578}
	roiRaidAdmitPlayerFixture(activity, source)
	_, phase, _ := roiRaidPhase("foundry")
	if err := activity.roiRaidPlayerInput(t.Context(), source, SelectedAccountRequest{ServiceToken: source.serviceToken}, activity.game.Snapshot().State, phase); err != nil {
		t.Fatal(err)
	}
	// Prior opening is an explicit fixture prerequisite. The query below uses
	// its real writer and independent native count/echo contract.
	if err := activity.game.Drain(t.Context(), func(game.Command) error { return nil }); err != nil {
		t.Fatal(err)
	}
	for _, command := range roiRaidFoundryMonitorCommands(1, false) {
		key, err := command.sensorKey(roiRaidCatalog)
		if err != nil {
			t.Fatal(err)
		}
		source.selectedCore.MissionAuthority[key] = command.State
	}
	return activity, source, connection, written
}

func roiRaidFoundryHeldFixture(t *testing.T) ROIRaidNamedPlayerIncident {
	t.Helper()
	snapshot, err := os.Open("../../../progress_logs/ps4-port/roi-raid-native-charge-wire.json.gz")
	if err != nil {
		t.Fatal(err)
	}
	defer snapshot.Close()
	compressed, err := gzip.NewReader(snapshot)
	if err != nil {
		t.Fatal(err)
	}
	defer compressed.Close()
	var trace struct {
		Incidents []struct {
			Events []uint16 `json:"native_events"`
			Body   string   `json:"incident_body_hex"`
		} `json:"incidents"`
	}
	if err := json.NewDecoder(compressed).Decode(&trace); err != nil {
		t.Fatal(err)
	}
	for _, capture := range trace.Incidents {
		if len(capture.Events) != 1 || capture.Events[0] != ROIRaidNativeChargeHeldCallback {
			continue
		}
		bytes, err := hex.DecodeString(capture.Body)
		if err != nil {
			t.Fatal(err)
		}
		canonical, err := fromOrbisIncident.translate(bytes)
		if err != nil {
			t.Fatal(err)
		}
		incident, err := DecodeStoryIncident(canonical)
		if err != nil {
			t.Fatal(err)
		}
		held, err := DecodeROIRaidNamedPlayerIncident(incident, ROIRaidNativeChargeHeldCallback)
		if err != nil || !held.ownedBy(held.Player.CharacterKey) {
			t.Fatal("captured held-associated event lost its owning player", err)
		}
		return held
	}
	t.Fatal("expected the captured held-associated event")
	return ROIRaidNamedPlayerIncident{}
}

func roiRaidReportFoundryHeldFixture(t *testing.T, activity *activityInstance, source *Session, serial uint32) {
	t.Helper()
	request := roiRaidSocketRequest(t, source, []uint16{ROIRaidNativeChargeHeldCallback}, serial, source.selectedCore.Join.Identity.CharacterKey)
	if err := activity.roiRaidInput(t.Context(), source, request); err != nil {
		t.Fatal(err)
	}
}

func TestROIRaidFoundryHeldObservationNeedsFreshSingletonAndWholeRestoration(t *testing.T) {
	authored := roiRaidFoundryHeldFixture(t)
	activity, source, connection, written := roiRaidStationWriterFixture(t)
	roiRaidReportFoundryHeldFixture(t, activity, source, authored.Header.Serial)
	now := time.Now()
	for station := range 3 {
		key := StorySensorKey{roiRaidFoundryRegistry, 27, 89 + station}
		source.selectedCore.Senses[key] = StorySenseRecord{Sensor: key, Sequence: 9, LoadEpoch: source.selectedCore.Load.Epoch}
	}
	pending := roiRaidFoundryQueryPending(activity.game.Snapshot().State)
	if len(pending) != 1 || pending[0].HeldStage != "voltage" || pending[0].Serial != authored.Header.Serial {
		t.Fatal("current qualified held-associated receipt did not request one diagnostic", pending)
	}
	if err := activity.roiRaidFoundryStationPostDeliveryAt(t.Context(), now); err != nil {
		t.Fatal(err)
	}
	<-written
	probe := activity.roiRaidFoundryStationSampler(false).Current
	if probe == nil || !probe.Armed || !reflect.DeepEqual(probe.Filter.Predicates, []ObjectFilterPredicate{PlayerEffectFilterPredicate{Identifier: 0x244e6500}}) {
		t.Fatal("solo query did not publish the authored effect filter", probe)
	}
	_, phase, _ := roiRaidPhase("foundry")
	stale := roiRaidStationReports(source, probe, [3]uint64{0, 1, 0}, 9)
	if err := activity.roiRaidFoundryStationInputAt(t.Context(), source, stale, activity.game.Snapshot().State, phase, now.Add(10*time.Millisecond)); err != nil {
		t.Fatal(err)
	}
	if probe.Received != 0 || probe.Restoring {
		t.Fatal("echoed challenge bypassed the per-monitor freshness floor")
	}
	update := roiRaidStationReports(source, probe, [3]uint64{0, 1, 0}, 10)
	for index, packet := range []StorySenseUpdate{{Records: update.Records[:2]}, {Records: update.Records[2:]}} {
		if err := activity.roiRaidFoundryStationInputAt(t.Context(), source, packet, activity.game.Snapshot().State, phase, now.Add(15*time.Millisecond)); err != nil {
			t.Fatal(err)
		}
		if index == 0 && probe.Restoring {
			t.Fatal("partial fresh echo set selected a station")
		}
	}
	if !probe.Restoring || probe.Received != 7 || len(roiRaidFoundryQueryPending(activity.game.Snapshot().State)) != 1 {
		t.Fatal("the complete query must wait for native restoration", probe)
	}
	connection.fail = true
	if err := activity.roiRaidFoundryStationPostDeliveryAt(t.Context(), now.Add(30*time.Millisecond)); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal("failed restore bypassed the native writer", err)
	}
	failed := <-written
	if len(roiRaidFoundryQueryPending(activity.game.Snapshot().State)) != 1 {
		t.Fatal("partial restore committed the diagnostic")
	}
	connection.fail = false
	if err := activity.roiRaidFoundryStationPostDeliveryAt(t.Context(), now.Add(140*time.Millisecond)); err != nil {
		t.Fatal(err)
	}
	if retry := <-written; !reflect.DeepEqual(retry, failed) {
		t.Fatal("held query restore did not retry the frozen Eater authorities")
	}
	state := activity.game.Snapshot().State
	foundry := state["foundry"].(map[string]any)
	receipts := foundry["nativeSivaReceipts"].(map[string]any)
	receipt := receipts["id:"+probe.Use.ID].(map[string]any)
	if receipt["status"] != "observed" || receipt["effectID"] != "244e6500" ||
		!reflect.DeepEqual(foundry["stations"], []any{float64(0), float64(0), float64(0)}) ||
		len(state["pickups"].(map[string]any)) != 0 || roiRaidObservedPlayer(t, activity, source)["held"] != nil {
		t.Fatal("qualified observation did not stay in its diagnostic receipt", receipt)
	}
	roiRaidReportFoundryHeldFixture(t, activity, source, authored.Header.Serial)
	if len(roiRaidFoundryQueryPending(activity.game.Snapshot().State)) != 0 {
		t.Fatal("replay created a second observation lease")
	}
}

func TestROIRaidFoundryHeldZeroCountsStayInconclusive(t *testing.T) {
	activity, source, _, written := roiRaidStationWriterFixture(t)
	roiRaidReportFoundryHeldFixture(t, activity, source, 20)
	now := time.Now()
	if err := activity.roiRaidFoundryStationPostDeliveryAt(t.Context(), now); err != nil {
		t.Fatal(err)
	}
	<-written
	probe := activity.roiRaidFoundryStationSampler(false).Current
	if probe == nil || !probe.Armed {
		t.Fatal("native held probe did not arm")
	}
	update := roiRaidStationReports(source, probe, [3]uint64{0, 0, 0}, 11)
	_, phase, _ := roiRaidPhase("foundry")
	if err := activity.roiRaidFoundryStationInputAt(t.Context(), source, update, activity.game.Snapshot().State, phase, now.Add(15*time.Millisecond)); err != nil {
		t.Fatal(err)
	}
	if err := activity.roiRaidFoundryStationPostDeliveryAt(t.Context(), now.Add(35*time.Millisecond)); err != nil {
		t.Fatal(err)
	}
	<-written
	state := activity.game.Snapshot().State
	receipt := state["foundry"].(map[string]any)["nativeSivaReceipts"].(map[string]any)["id:"+probe.Use.ID].(map[string]any)
	if receipt["status"] != "cancelled" || receipt["reason"] != "not-matching" || receipt["nativeAttachment"] != nil ||
		len(state["pickups"].(map[string]any)) != 0 || !activity.storyApplied[probe.RestoreID] {
		t.Fatal("zero volumes gained carry/release authority or left the lease changed", receipt)
	}
}

func TestROIRaidFoundryStationUsePreemptsHeldQueryOnlyAfterWholeRestore(t *testing.T) {
	activity, source, connection, written := roiRaidStationWriterFixture(t)
	roiRaidReportFoundryHeldFixture(t, activity, source, 17)
	now := time.Now()
	if err := activity.roiRaidFoundryStationPostDeliveryAt(t.Context(), now); err != nil {
		t.Fatal(err)
	}
	<-written
	sampler := activity.roiRaidFoundryStationSampler(false)
	hold := sampler.Current
	if hold == nil || hold.Use.HeldStage == "" || !hold.Armed {
		t.Fatal("held observation never acquired the shared lease")
	}
	_, phase, _ := roiRaidPhase("foundry")
	request := roiRaidSocketRequest(t, source, []uint16{ROIRaidNativeStationUsed}, 18, source.selectedCore.Join.Identity.CharacterKey)
	incident, err := DecodeStoryIncident(request.Body)
	if err != nil {
		t.Fatal(err)
	}
	if err := activity.roiRaidFoundryStationUseInput(t.Context(), source, incident, activity.game.Snapshot().State, phase); err != nil {
		t.Fatal(err)
	}
	queued := roiRaidFoundryStationPending(activity.game.Snapshot().State)
	if len(queued) != 1 {
		t.Fatal("original station use did not become pending", queued)
	}
	connection.fail = true
	if err := activity.roiRaidFoundryStationPostDeliveryAt(t.Context(), now.Add(20*time.Millisecond)); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal("held restoration failure did not reach ordinary writer", err)
	}
	failed := <-written
	if sampler.Current != hold || hold.Reason != "station-use-priority" || activity.storyApplied[hold.RestoreID] {
		t.Fatal("a new station query overlapped the outstanding held restore")
	}
	connection.fail = false
	if err := activity.roiRaidFoundryStationPostDeliveryAt(t.Context(), now.Add(131*time.Millisecond)); err != nil {
		t.Fatal(err)
	}
	if retry := <-written; !reflect.DeepEqual(failed, retry) {
		t.Fatal("priority preemption changed the original Eater restoration")
	}
	<-written // The station query follows complete restoration on the same source.
	deposit := sampler.Current
	if !activity.storyApplied[hold.RestoreID] || deposit == nil || !deposit.Armed || deposit.Use != queued[0] ||
		deposit.Challenge != hold.Challenge+1 || deposit.Use.Deadline != queued[0].Deadline {
		t.Fatal("native107 did not retain its own deadline and fresh lease after the held restore", deposit)
	}
	update := roiRaidStationReports(source, deposit, [3]uint64{1, 0, 0}, 20)
	if err := activity.roiRaidFoundryStationInputAt(t.Context(), source, update, activity.game.Snapshot().State, phase, now.Add(150*time.Millisecond)); err != nil {
		t.Fatal(err)
	}
	if err := activity.roiRaidFoundryStationPostDeliveryAt(t.Context(), now.Add(170*time.Millisecond)); err != nil {
		t.Fatal(err)
	}
	<-written
	if use := roiRaidStationUseState(activity, deposit.Use.ID); use["status"] != "attributed" || use["quarter"] != float64(1) {
		t.Fatal("genuine station deposit did not retain existing quarter behavior", use)
	}
}

func TestROIRaidFoundryHeldQueryFencesTheRestOfTheAuthenticatedRoster(t *testing.T) {
	host, source, guest, other := roiRaidTwoAdmittedPlayers(t)
	source.resourceJoinGeneration, other.resourceJoinGeneration = 1, 2
	source.selectedCore.Membership = host.group.rooms["primary"].state
	for _, session := range []*Session{source, other} {
		session.server = &Server{clientBuild: bapwire.ClientBuildOrbis56578}
		session.conn.(*storyPartialWriteConn).fail = false
	}
	for _, command := range roiRaidFoundryMonitorCommands(1, false) {
		key, err := command.sensorKey(roiRaidCatalog)
		if err != nil {
			t.Fatal(err)
		}
		source.selectedCore.MissionAuthority[key] = command.State
	}
	if err := host.game.Drain(t.Context(), func(game.Command) error { return nil }); err != nil {
		t.Fatal(err)
	}
	roiRaidReportFoundryHeldFixture(t, guest, other, 19)
	now := time.Now()
	if err := host.roiRaidFoundryStationPostDeliveryAt(t.Context(), now); err != nil {
		t.Fatal(err)
	}
	probe := host.roiRaidFoundryStationSampler(false).Current
	if probe == nil || !probe.Armed || probe.Binding.Character != other.selectedCore.Join.Identity.CharacterKey ||
		probe.Use.SourceJoin != "0000000000000002" || probe.Binding.SourceJoin != 1 {
		t.Fatal("held query substituted the simulator for the owning player", probe)
	}
	if predicates := probe.Filter.Predicates; !reflect.DeepEqual(predicates, []ObjectFilterPredicate{
		PlayerEffectFilterPredicate{Identifier: roiRaidFoundryHeldChargeEffect},
		PlayerSensorReferenceFilterPredicate{Operation: ObjectFilterExclude, Player: SensorReference{roiRaidCommonRegistry, 12, 4}},
	}) {
		t.Fatal("query failed to exclude the other authenticated current source player", predicates)
	}
	update := roiRaidStationReports(source, probe, [3]uint64{0, 1, 0}, 10)
	_, phase, _ := roiRaidPhase("foundry")
	if err := host.roiRaidFoundryStationInputAt(t.Context(), source, update, host.game.Snapshot().State, phase, now.Add(10*time.Millisecond)); err != nil {
		t.Fatal(err)
	}
	// An extra occupied F12 appears without a same-admission current owner.
	// The previous two-player filter cannot prove a singleton after the churn.
	unknown := other.selectedCore.Join
	unknown.Identity.CharacterKey = 0x4000000000000033
	source.selectedCore.Membership.Slots[2] = newSelectedAccountGroup(unknown)
	*source.selectedCore.Membership.Counters[0] |= 1 << 2
	if err := host.roiRaidFoundryStationPostDeliveryAt(t.Context(), now.Add(35*time.Millisecond)); err != nil {
		t.Fatal(err)
	}
	state := host.game.Snapshot().State
	receipt := state["foundry"].(map[string]any)["nativeSivaReceipts"].(map[string]any)["id:"+probe.Use.ID].(map[string]any)
	if receipt["status"] != "cancelled" || receipt["reason"] != "source-lost" || !host.storyApplied[probe.RestoreID] {
		t.Fatal("roster change retained the abandoned singleton or prevented cleanup", receipt)
	}
}

func roiRaidStationReports(source *Session, probe *roiRaidFoundryStationProbe, counts [3]uint64, sequence uint32) StorySenseUpdate {
	var update StorySenseUpdate
	for station, count := range counts {
		record := StorySenseRecord{Sensor: StorySensorKey{roiRaidFoundryRegistry, 27, 89 + station},
			Sequence: sequence, LoadEpoch: source.selectedCore.Load.Epoch,
			NativeFields: map[int]uint64{0: 0x80000000 + count, 1: uint64(uint32(probe.Challenge) ^ 0x80000000)}}
		source.selectedCore.Senses[record.Sensor] = record
		update.Records = append(update.Records, record)
	}
	return update
}

func roiRaidStationUseState(activity *activityInstance, use string) map[string]any {
	foundry := activity.game.Snapshot().State["foundry"].(map[string]any)
	return foundry["nativeStationUses"].(map[string]any)["id:"+use].(map[string]any)
}

func TestROIRaidFoundryStationWholeQueryAndRestoreBeforeAttribution(t *testing.T) {
	activity, source, connection, written, now := roiRaidStationProbeFixture(t)
	delete(source.selectedCore.MissionAuthority, source.selectedCore.primaryPlayerSensorKey())
	connection.fail = true
	if err := activity.roiRaidFoundryStationPostDeliveryAt(t.Context(), now); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal("failed native query bypassed", err)
	}
	failed := <-written
	probe := activity.roiRaidFoundryStationSampler(false).Current
	if probe == nil || probe.Armed || !probe.Binding.NeedsWrite {
		t.Fatal("failed query fabricated a cold F12 receipt")
	}
	if !reflect.DeepEqual(probe.Filter.Predicates, []ObjectFilterPredicate{
		PlayerSensorReferenceFilterPredicate{Player: probe.Binding.Reference},
		PlayerEffectFilterPredicate{Operation: ObjectFilterExclude, Identifier: 0xe2fbb5ec},
	}) {
		t.Fatal("personal query must select one exact player then remove the authored expiry attachment", probe.Filter)
	}
	for station := range 3 {
		record := resumeAllocationRecord(t, failed, StorySensorKey{roiRaidFoundryRegistry, 27, 89 + station})
		reader := newBubbleReader(record.Data)
		if reader.bit() || !reader.bit() || readSensorReference(reader) != (SensorReference{roiRaidFoundryRegistry, 33, int16(92 + station)}) ||
			reader.u(32) != uint64(uint32(probe.Challenge)^0x80000000) || reader.bit() || reader.err != nil || reader.Position != record.Bits {
			t.Fatal("actual native query lost fixed monitor/filter pairing or challenge", station)
		}
	}
	early := roiRaidStationReports(source, probe, [3]uint64{0, 1, 0}, 10)
	_, phase, _ := roiRaidPhase("foundry")
	if err := activity.roiRaidFoundryStationInputAt(t.Context(), source, early, activity.game.Snapshot().State, phase, now); err != nil {
		t.Fatal(err)
	}
	connection.fail = false
	if err := activity.roiRaidFoundryStationPostDeliveryAt(t.Context(), now.Add(10*time.Millisecond)); err != nil {
		t.Fatal(err)
	}
	if retry := <-written; !reflect.DeepEqual(failed, retry) {
		t.Fatal("native query retry retargeted its frozen player")
	}
	if !probe.Armed || probe.Floor != [3]uint32{10, 10, 10} {
		t.Fatal("whole write did not fence early partial-write responses", probe.Floor)
	}
	if err := activity.roiRaidFoundryStationInputAt(t.Context(), source, early, activity.game.Snapshot().State, phase, now.Add(15*time.Millisecond)); err != nil {
		t.Fatal(err)
	}
	if probe.Restoring {
		t.Fatal("early partial reply later became current")
	}
	update := roiRaidStationReports(source, probe, [3]uint64{0, 1, 0}, 11)
	if err := activity.roiRaidFoundryStationInputAt(t.Context(), source, update, activity.game.Snapshot().State, phase, now.Add(20*time.Millisecond)); err != nil {
		t.Fatal(err)
	}
	if roiRaidStationUseState(activity, probe.Use.ID)["status"] != "pending" {
		t.Fatal("attribution preceded native restore")
	}
	connection.fail = true
	if err := activity.roiRaidFoundryStationPostDeliveryAt(t.Context(), now.Add(30*time.Millisecond)); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal("restore bypassed failed native writer", err)
	}
	failedRestore := <-written
	if roiRaidStationUseState(activity, probe.Use.ID)["status"] != "pending" {
		t.Fatal("failed restore granted attribution")
	}
	connection.fail = false
	if err := activity.roiRaidFoundryStationPostDeliveryAt(t.Context(), now.Add(140*time.Millisecond)); err != nil {
		t.Fatal(err)
	}
	if retry := <-written; !reflect.DeepEqual(failedRestore, retry) {
		t.Fatal("restore retry changed its original Eater authorities")
	}
	use := roiRaidStationUseState(activity, probe.Use.ID)
	if use["status"] != "attributed" || use["station"] != float64(1) || use["nativeNotExpired"] != true {
		t.Fatal("exact singleton witness was not attributed", use)
	}
	foundry := activity.game.Snapshot().State["foundry"].(map[string]any)
	if !reflect.DeepEqual(foundry["stations"], []any{float64(0), float64(0), float64(0)}) {
		t.Fatal("attribution invented generator credit", foundry)
	}
	for station := range 3 {
		if !reflect.DeepEqual(source.selectedCore.MissionAuthority[StorySensorKey{roiRaidFoundryRegistry, 33, 92 + station}], probe.OriginalFilters[station]) ||
			!reflect.DeepEqual(source.selectedCore.MissionAuthority[StorySensorKey{roiRaidFoundryRegistry, 27, 89 + station}], probe.OriginalMonitor[station]) {
			t.Fatal("query left Eater authorities borrowed")
		}
	}
}

func TestROIRaidFoundryStationRejectsUnqualifiedSamples(t *testing.T) {
	for _, mutation := range []string{"missing", "echo", "aggregate", "uncommitted", "old-load", "foreign-filter", "overlap", "outside", "new-zero", "dead", "reentry", "timeout"} {
		t.Run(mutation, func(t *testing.T) {
			activity, source, connection, written, now := roiRaidStationProbeFixture(t)
			connection.fail = false
			if err := activity.roiRaidFoundryStationPostDeliveryAt(t.Context(), now); err != nil {
				t.Fatal(err)
			}
			<-written
			probe := activity.roiRaidFoundryStationSampler(false).Current
			update := roiRaidStationReports(source, probe, [3]uint64{1, 0, 0}, 10)
			at := now.Add(20 * time.Millisecond)
			switch mutation {
			case "missing":
				update.Records = update.Records[:2]
			case "echo":
				update.Records[0].NativeFields[1]++
			case "aggregate":
				update.Records[0].NativeFields[0] = 0x80000002
			case "uncommitted":
				delete(source.selectedCore.Senses, update.Records[0].Sensor)
			case "old-load":
				update.Records[0].LoadEpoch++
			case "foreign-filter":
				source.selectedCore.MissionAuthority[StorySensorKey{roiRaidFoundryRegistry, 33, 92}] = ObjectFilterState{Predicates: []ObjectFilterPredicate{PlayerFilterPredicate{}}}
			case "overlap":
				update.Records[1].NativeFields[0] = 0x80000001
			case "outside":
				update.Records[0].NativeFields[0] = 0x80000000
			case "new-zero":
				zero := update.Records[0]
				zero.Sequence++
				zero.NativeFields = map[int]uint64{0: 0x80000000, 1: uint64(uint32(probe.Challenge) ^ 0x80000000)}
				source.selectedCore.Senses[zero.Sensor] = zero
				update.Records = append(update.Records, zero)
			case "dead":
				activity.checkpointLife.dead = true
			case "reentry":
				source.resourceJoinGeneration++
			case "timeout":
				at = now.Add(1200 * time.Millisecond)
			}
			_, phase, _ := roiRaidPhase("foundry")
			if err := activity.roiRaidFoundryStationInputAt(t.Context(), source, update, activity.game.Snapshot().State, phase, at); err != nil {
				t.Fatal(err)
			}
			if err := activity.roiRaidFoundryStationPostDeliveryAt(t.Context(), at.Add(time.Millisecond)); err != nil {
				t.Fatal(err)
			}
			if use := roiRaidStationUseState(activity, probe.Use.ID); use["status"] == "attributed" {
				t.Fatal("unqualified singleton query attributed a station", use)
			}
		})
	}
}

func TestROIRaidFoundryStationNeedsUseAndOriginalEaterLease(t *testing.T) {
	for _, mutation := range []string{"no-use", "missing-filter", "foreign-monitor", "pending-game", "holder"} {
		t.Run(mutation, func(t *testing.T) {
			activity, source, connection, _, now := roiRaidStationProbeFixture(t)
			connection.fail = false
			switch mutation {
			case "no-use":
				use := roiRaidFoundryStationPending(activity.game.Snapshot().State)[0]
				if err := activity.game.Dispatch(t.Context(), game.Event{ID: "expired", Type: "roi.foundry.station.use-expired", Data: map[string]any{"epoch": 1, "atUnixMilli": now.UnixMilli(), "use": use.ID, "nativeCancelled": true, "reason": "timeout"}}); err != nil {
					t.Fatal(err)
				}
			case "missing-filter":
				delete(source.selectedCore.MissionAuthority, StorySensorKey{roiRaidFoundryRegistry, 33, 92})
			case "foreign-monitor":
				source.selectedCore.MissionAuthority[StorySensorKey{roiRaidFoundryRegistry, 27, 89}] = roiRaidObjectMonitorState{}
			case "holder":
				source.selectedCore.MissionAuthority[StorySensorKey{roiRaidFoundryRegistry, 24, 77}] = HolderSensorState{Filter: SensorReference{roiRaidFoundryRegistry, 33, 92}}
			case "pending-game":
				if err := activity.game.Dispatch(t.Context(), game.Event{ID: "wipe", Type: "roi.wipe", Data: map[string]any{"epoch": 1, "atUnixMilli": now.UnixMilli(), "source": "offline-wipe", "generation": 1, "sequence": 1, "qualifiedPartyWipe": true}}); err != nil {
					t.Fatal(err)
				}
			}
			if err := activity.roiRaidFoundryStationPostDeliveryAt(t.Context(), now); err != nil {
				t.Fatal(err)
			}
			if sampler := activity.roiRaidFoundryStationSampler(false); sampler != nil && sampler.Current != nil {
				t.Fatal("query borrowed missing/unavailable gameplay lease")
			}
		})
	}
}

func TestROIRaidFoundryStationRetiresColdQueryWithoutInventingF12(t *testing.T) {
	for _, written := range []bool{false, true} {
		t.Run(fmt.Sprint(written), func(t *testing.T) {
			activity, source, connection, batches, now := roiRaidStationProbeFixture(t)
			key := source.selectedCore.primaryPlayerSensorKey()
			delete(source.selectedCore.MissionAuthority, key)
			connection.fail = !written
			err := activity.roiRaidFoundryStationPostDeliveryAt(t.Context(), now)
			if written && err != nil || !written && !errors.Is(err, io.ErrClosedPipe) {
				t.Fatal(err)
			}
			<-batches
			probe := activity.roiRaidFoundryStationSampler(false).Current
			connection.fail = false
			if err := activity.roiRaidFoundryStationPostDeliveryAt(t.Context(), now.Add(1201*time.Millisecond)); err != nil {
				t.Fatal(err)
			}
			_, retained := source.selectedCore.MissionAuthority[key]
			if retained != written {
				t.Fatal("query retirement fabricated or removed actual F12 publication", retained, written)
			}
			if roiRaidStationUseState(activity, probe.Use.ID)["status"] != "expired" {
				t.Fatal("timeout did not retire original use")
			}
		})
	}
}

func TestROIRaidFoundryStationSupersededLeasePreservesGameplay(t *testing.T) {
	activity, source, connection, written, now := roiRaidStationProbeFixture(t)
	connection.fail = false
	if err := activity.roiRaidFoundryStationPostDeliveryAt(t.Context(), now); err != nil {
		t.Fatal(err)
	}
	<-written
	probe := activity.roiRaidFoundryStationSampler(false).Current
	key := StorySensorKey{roiRaidFoundryRegistry, 33, 92}
	later := ObjectFilterState{Predicates: []ObjectFilterPredicate{ActorFilterPredicate{Actor: SensorReference{roiRaidFoundryRegistry, 2, 58}}}}
	source.selectedCore.MissionAuthority[key] = later
	if err := activity.roiRaidFoundryStationPostDeliveryAt(t.Context(), now.Add(30*time.Millisecond)); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(source.selectedCore.MissionAuthority[key], later) {
		t.Fatal("query restored an old baseline over newer gameplay")
	}
	for station := 1; station < 3; station++ {
		if !reflect.DeepEqual(source.selectedCore.MissionAuthority[StorySensorKey{roiRaidFoundryRegistry, 33, 92 + station}], probe.OriginalFilters[station]) {
			t.Fatal("lease loss stranded other borrowed filters")
		}
	}
	if use := roiRaidStationUseState(activity, probe.Use.ID); use["status"] != "expired" {
		t.Fatal("lease replacement retained attribution", use)
	}
}

func TestROIRaidFoundryStationContradictedCachedPositiveIsNotCurrent(t *testing.T) {
	activity, source, connection, written, now := roiRaidStationProbeFixture(t)
	connection.fail = false
	if err := activity.roiRaidFoundryStationPostDeliveryAt(t.Context(), now); err != nil {
		t.Fatal(err)
	}
	<-written
	probe := activity.roiRaidFoundryStationSampler(false).Current
	update := roiRaidStationReports(source, probe, [3]uint64{1, 0, 0}, 10)
	_, phase, _ := roiRaidPhase("foundry")
	if err := activity.roiRaidFoundryStationInputAt(t.Context(), source, StorySenseUpdate{Records: update.Records[:1]}, activity.game.Snapshot().State, phase, now); err != nil {
		t.Fatal(err)
	}
	// A newer sparse/malformed reply cannot leave a cached old positive usable
	// when the two other getters arrive later.
	stale := update.Records[0]
	stale.Sequence++
	stale.NativeFields = map[int]uint64{}
	source.selectedCore.Senses[stale.Sensor] = stale
	if err := activity.roiRaidFoundryStationInputAt(t.Context(), source, StorySenseUpdate{Records: update.Records[1:]}, activity.game.Snapshot().State, phase, now); err != nil {
		t.Fatal(err)
	}
	if probe.Restoring || probe.Received == 7 {
		t.Fatal("superseded positive completed three-current-getter proof")
	}
}

func TestROIRaidFoundryStationQueriesDepositingGuestThroughActualSimulator(t *testing.T) {
	host, source, guest, other := roiRaidTwoAdmittedPlayers(t)
	source.resourceJoinGeneration, other.resourceJoinGeneration = 1, 2
	source.selectedCore.Membership = host.group.rooms["primary"].state
	for _, session := range []*Session{source, other} {
		session.server = &Server{clientBuild: bapwire.ClientBuildOrbis56578}
		session.conn.(*storyPartialWriteConn).fail = false
	}
	for _, command := range roiRaidFoundryMonitorCommands(1, false) {
		key, err := command.sensorKey(roiRaidCatalog)
		if err != nil {
			t.Fatal(err)
		}
		source.selectedCore.MissionAuthority[key] = command.State
	}
	if err := host.game.Drain(t.Context(), func(game.Command) error { return nil }); err != nil {
		t.Fatal(err)
	}
	request := roiRaidSocketRequest(t, other, []uint16{ROIRaidNativeStationUsed}, 17, other.selectedCore.Join.Identity.CharacterKey)
	incident, err := DecodeStoryIncident(request.Body)
	if err != nil {
		t.Fatal(err)
	}
	_, phase, _ := roiRaidPhase("foundry")
	if err := guest.roiRaidFoundryStationUseInput(t.Context(), other, incident, host.game.Snapshot().State, phase); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	if err := host.roiRaidFoundryStationPostDeliveryAt(t.Context(), now); err != nil {
		t.Fatal(err)
	}
	sampler := host.roiRaidFoundryStationSampler(false)
	if sampler == nil || sampler.Current == nil {
		t.Fatal("common simulator did not prepare actual guest query")
	}
	probe := sampler.Current
	if probe.Binding.Character != other.selectedCore.Join.Identity.CharacterKey || probe.Binding.Reference != (SensorReference{roiRaidCommonRegistry, 12, 5}) ||
		probe.Use.SourceAdmission != fmt.Sprintf("%x", other.selectedCore.combatAdmissionIdentity) || probe.Use.SourceJoin != "0000000000000002" || probe.Binding.SourceJoin != 1 {
		t.Fatal("station query borrowed simulator identity instead of accepted-use guest", probe)
	}
	update := roiRaidStationReports(source, probe, [3]uint64{0, 0, 1}, 10)
	if err := host.roiRaidFoundryStationInputAt(t.Context(), source, update, host.game.Snapshot().State, phase, now); err != nil {
		t.Fatal(err)
	}
	if err := host.roiRaidFoundryStationPostDeliveryAt(t.Context(), now.Add(20*time.Millisecond)); err != nil {
		t.Fatal(err)
	}
	use := roiRaidStationUseState(host, probe.Use.ID)
	if use["status"] != "attributed" || use["player"] != probe.Binding.Player || use["station"] != float64(2) {
		t.Fatal("native singleton result did not retain original guest", use)
	}
}

func TestROIRaidFoundryStationRejectsSplitFilterAndVolumeAuthority(t *testing.T) {
	host, source, _, other := roiRaidTwoAdmittedPlayers(t)
	binary.BigEndian.PutUint64(source.selectedCore.Join.Identity.HardwareID[:], 1)
	binary.BigEndian.PutUint64(other.selectedCore.Join.Identity.HardwareID[:], 2)
	definitions, err := roiRaidFoundryStationDefinitions()
	if err != nil {
		t.Fatal(err)
	}
	owners := new([65]bubbleSensorOwner)
	owners[64] = bubbleSensorOwner{owner: 1, enabled: true, generation: 1}
	owners[21] = bubbleSensorOwner{owner: 2, enabled: true, generation: 1}
	host.group.rooms["primary"].sensorOwnership = owners
	for _, session := range []*Session{source, other} {
		core := session.selectedCore
		binding := roiRaidPlayerProbeBinding{sourceCore: core, SourceAdmission: core.combatAdmissionIdentity, SourceJoin: session.resourceJoinGeneration, SourceToken: session.serviceToken, SourceEpoch: core.Load.Epoch}
		guard := roiRaidFoundryStationGuard{Binding: binding, Group: host.group, Definitions: definitions, SourceOnly: true}
		if guard.validateStoryPublication(session, core) == nil {
			t.Fatal("split source domains became a station attribution authority")
		}
	}
}

func TestROIRaidFoundryStationRestoreFailureExpiresWithoutStrandingEaters(t *testing.T) {
	activity, source, connection, written, now := roiRaidStationProbeFixture(t)
	connection.fail = false
	if err := activity.roiRaidFoundryStationPostDeliveryAt(t.Context(), now); err != nil {
		t.Fatal(err)
	}
	<-written
	probe := activity.roiRaidFoundryStationSampler(false).Current
	update := roiRaidStationReports(source, probe, [3]uint64{1, 0, 0}, 10)
	_, phase, _ := roiRaidPhase("foundry")
	if err := activity.roiRaidFoundryStationInputAt(t.Context(), source, update, activity.game.Snapshot().State, phase, now); err != nil {
		t.Fatal(err)
	}
	connection.fail = true
	if err := activity.roiRaidFoundryStationPostDeliveryAt(t.Context(), now.Add(20*time.Millisecond)); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
	failed := <-written
	if err := activity.roiRaidFoundryStationPostDeliveryAt(t.Context(), now.Add(1300*time.Millisecond)); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
	if retry := <-written; !reflect.DeepEqual(failed, retry) {
		t.Fatal("expiry retargeted uncertain native restoration")
	}
	if use := roiRaidStationUseState(activity, probe.Use.ID); use["status"] != "expired" {
		t.Fatal("restore failure kept expired use eligible", use)
	}
	deadline := activity.roiRaidFoundryStationDeadline(activity.game.Snapshot().State)
	if deadline == nil || deadline.At <= now.Add(1300*time.Millisecond).UnixMilli() {
		t.Fatal("cleanup scheduled an already expired busy-loop deadline", deadline)
	}
	connection.fail = false
	if err := activity.roiRaidFoundryStationPostDeliveryAt(t.Context(), now.Add(1410*time.Millisecond)); err != nil {
		t.Fatal(err)
	}
	<-written
	if activity.roiRaidFoundryStationSampler(false).Current != nil {
		t.Fatal("expired query retained its completed native lease")
	}
	for station := range 3 {
		if !reflect.DeepEqual(source.selectedCore.MissionAuthority[StorySensorKey{roiRaidFoundryRegistry, 33, 92 + station}], probe.OriginalFilters[station]) {
			t.Fatal("expired use left Eater query borrowed")
		}
	}
}

func TestROIRaidFoundryStationOutsideDuringFailedRestoreRevokesCandidate(t *testing.T) {
	activity, source, connection, written, now := roiRaidStationProbeFixture(t)
	connection.fail = false
	if err := activity.roiRaidFoundryStationPostDeliveryAt(t.Context(), now); err != nil {
		t.Fatal(err)
	}
	<-written
	probe := activity.roiRaidFoundryStationSampler(false).Current
	_, phase, _ := roiRaidPhase("foundry")
	update := roiRaidStationReports(source, probe, [3]uint64{1, 0, 0}, 10)
	if err := activity.roiRaidFoundryStationInputAt(t.Context(), source, update, activity.game.Snapshot().State, phase, now); err != nil {
		t.Fatal(err)
	}
	connection.fail = true
	if err := activity.roiRaidFoundryStationPostDeliveryAt(t.Context(), now.Add(20*time.Millisecond)); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
	<-written
	outside := roiRaidStationReports(source, probe, [3]uint64{}, 11)
	if err := activity.roiRaidFoundryStationInputAt(t.Context(), source, outside, activity.game.Snapshot().State, phase, now.Add(30*time.Millisecond)); err != nil {
		t.Fatal(err)
	}
	if probe.Reason != "not-matching" {
		t.Fatal("fresh outside was ignored while native restoration was uncertain")
	}
	connection.fail = false
	if err := activity.roiRaidFoundryStationPostDeliveryAt(t.Context(), now.Add(140*time.Millisecond)); err != nil {
		t.Fatal(err)
	}
	<-written
	if use := roiRaidStationUseState(activity, probe.Use.ID); use["status"] != "expired" || use["reason"] != "not-matching" {
		t.Fatal("outside player retained station attribution", use)
	}
}

func TestROIRaidFoundryStationLaterGameplayDuringRestoreIsPreserved(t *testing.T) {
	activity, source, connection, written, now := roiRaidStationProbeFixture(t)
	connection.fail = false
	if err := activity.roiRaidFoundryStationPostDeliveryAt(t.Context(), now); err != nil {
		t.Fatal(err)
	}
	<-written
	probe := activity.roiRaidFoundryStationSampler(false).Current
	update := roiRaidStationReports(source, probe, [3]uint64{1, 0, 0}, 10)
	_, phase, _ := roiRaidPhase("foundry")
	if err := activity.roiRaidFoundryStationInputAt(t.Context(), source, update, activity.game.Snapshot().State, phase, now); err != nil {
		t.Fatal(err)
	}
	connection.fail = true
	if err := activity.roiRaidFoundryStationPostDeliveryAt(t.Context(), now.Add(20*time.Millisecond)); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
	<-written
	key := StorySensorKey{roiRaidFoundryRegistry, 33, 92}
	later := ObjectFilterState{Predicates: []ObjectFilterPredicate{ActorFilterPredicate{Actor: SensorReference{roiRaidFoundryRegistry, 2, 58}}}}
	source.selectedCore.MissionAuthority[key] = later
	connection.fail = false
	if err := activity.roiRaidFoundryStationPostDeliveryAt(t.Context(), now.Add(140*time.Millisecond)); err != nil {
		t.Fatal(err)
	}
	<-written
	if !reflect.DeepEqual(source.selectedCore.MissionAuthority[key], later) {
		t.Fatal("uncertain restore overwrote newer gameplay")
	}
	if roiRaidStationUseState(activity, probe.Use.ID)["status"] != "expired" {
		t.Fatal("lease replacement during restore granted attribution")
	}
	if activity.roiRaidFoundryStationSampler(false).Current != nil {
		t.Fatal("replaced restore stranded remaining borrowed fields")
	}
}

func TestROIRaidFoundryStationPostDeliveryDoesNotReenterRuntimeDrain(t *testing.T) {
	activity, _ := roiRaidInputFixture(t, "foundry")
	done := make(chan error, 1)
	go func() {
		done <- activity.game.Drain(t.Context(), func(game.Command) error {
			activity.projectingCommands = true
			defer func() { activity.projectingCommands = false }()
			return activity.roiRaidFoundryStationPostDelivery(t.Context())
		})
	}()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("station callback nested the raid runtime mutex")
	}
}

func TestROIRaidFoundryStationUsesIndependentNativeSingletonVolumeContract(t *testing.T) {
	file, err := os.Open("../../../progress_logs/ps4-port/roi-raid-foundry-station-query-source-v1.json.gz")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader, err := gzip.NewReader(file)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	var source struct {
		Stations []struct {
			Station                 int
			Filter, Monitor, Volume string
		}
		Hashes     map[string]any `json:"source_hashes"`
		References map[string][]struct {
			Config string
			Offset int
		} `json:"explicit_filter_references"`
		Player struct {
			Callback  string `json:"callback_rva"`
			Semantics string
		} `json:"player_reference_filter"`
		Code map[string]struct {
			SHA256       string
			Instructions []struct{ RVA, Operation, Operands string }
		}
	}
	if err := json.NewDecoder(reader).Decode(&source); err != nil {
		t.Fatal(err)
	}
	for station, row := range source.Stations {
		if row.Station != station || row.Filter != fmt.Sprintf("9248431d:33:%d", 92+station) ||
			row.Monitor != fmt.Sprintf("9248431d:27:%d", 89+station) || row.Volume != fmt.Sprintf("9248431d:58:%d", 124+station) {
			t.Fatal("station identity/volume differs from installed source", row)
		}
		references := source.References[fmt.Sprint(92+station)]
		if len(references) != 1 || references[0].Config != fmt.Sprintf("%08x", 0x8179ee5b+station) || references[0].Offset != 1016 {
			t.Fatal("borrowed filter has another explicit managed consumer", references)
		}
	}
	if len(source.Stations) != 3 || len(source.Hashes) != 97 || len(source.References) != 3 || source.Player.Callback != "00125e10" || source.Code["00127d00"].SHA256 != "449166571c635f0dfa5bc19df5e81cc56f16f5a698c6fa6b5ae65adef59fb2b2" {
		t.Fatal("native station consumer closure changed")
	}
	found := false
	for _, instruction := range source.Code["00126a20"].Instructions {
		if instruction.RVA == "00126a38" && instruction.Operation == "cmp" && instruction.Operands == "dword ptr [rdi + rdx*4 + 4], esi" {
			found = true
		}
	}
	if !found {
		t.Fatal("native getter no longer requires actual F33 entity membership")
	}
}
