package bap

import (
	"compress/gzip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"reflect"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestROIRaidFoundryChargeCriterionHasOrdinaryGuardianSource(t *testing.T) {
	file, err := os.Open("../../../progress_logs/ps4-port/roi-raid-foundry-attached-source-v7.json.gz")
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
		Creation struct {
			Range      []int  `json:"range"`
			Identifier string `json:"identifier"`
		} `json:"charged_creation"`
		Station struct {
			Criterion  string `json:"criterion_schema"`
			Identifier string `json:"identifier"`
			Inverted   bool   `json:"criterion_inverted"`
		} `json:"station"`
		Query struct {
			Flags    int `json:"selection_flags"`
			Bypass   int `json:"criterion_bypass_bit"`
			Guardian struct {
				Definition string `json:"definition"`
				Runtime    string `json:"runtime"`
			} `json:"guardian_source_binding"`
		} `json:"interaction_query_callers"`
	}
	if err := json.NewDecoder(reader).Decode(&source); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(source.Creation.Range, []int{4, 4}) || source.Creation.Identifier != "22ea417b" ||
		source.Station.Criterion != "8080233a" || source.Station.Identifier != source.Creation.Identifier || source.Station.Inverted ||
		source.Query.Flags != 0 || source.Query.Bypass != 0x10 || source.Query.Guardian.Definition != "80b1a06f" ||
		source.Query.Guardian.Runtime != "808025c8" {
		t.Fatal("ordinary four-contact criterion lost its independent source", source)
	}
}

func TestROIRaidFoundryStationPositionsUseActualWorldDevices(t *testing.T) {
	file, err := os.Open("../../../progress_logs/ps4-port/roi-raid-foundry-station-source-v2.json.gz")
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
		Controllers []struct {
			Name       string `json:"name"`
			Index      int    `json:"index"`
			Identity   string `json:"placement_identity"`
			Placements []struct {
				Identity string `json:"identity"`
				Template string `json:"template"`
			} `json:"target_placements"`
		} `json:"device_controllers"`
	}
	if err := json.NewDecoder(reader).Decode(&source); err != nil {
		t.Fatal(err)
	}
	if len(source.Controllers) < 3 {
		t.Fatal("independent station controller source is incomplete")
	}
	for station := range 3 {
		controller := source.Controllers[station]
		if controller.Index != 69+station || controller.Name != fmt.Sprintf("d_station%d", station) ||
			len(controller.Placements) != 1 || controller.Identity != controller.Placements[0].Identity ||
			controller.Placements[0].Template != "817e83b1" {
			t.Fatal("station is not bound to its actual world instance", controller)
		}
		for quarter := range 5 {
			commands, handled, err := roiRaidFoundryStationPositionCommands(game.Command{Type: "encounter.activate",
				Objective: fmt.Sprintf("foundry-station-%d-%d", station, quarter)}, map[string]any{"phase": "foundry"})
			if err != nil || !handled || len(commands) != 1 {
				t.Fatal("bounded station position was not projected", station, quarter, err)
			}
			key, err := commands[0].sensorKey(roiRaidCatalog)
			if err != nil || key != (StorySensorKey{roiRaidFoundryRegistry, 22, controller.Index}) ||
				len(commands[0].DeviceTargets) != 1 || commands[0].DeviceTargets[0].Channel != 0 ||
				commands[0].DeviceTargets[0].Target != float32(quarter)/4 || commands[0].Restart {
				t.Fatal("station position uses a spark anchor or changes its lifetime", commands[0], err)
			}
		}
	}
	for _, name := range []string{"foundry-station-3-0", "foundry-station-0-5", "foundry-station--1-0", "foundry-station-01-0", "foundry-station-0-1-extra"} {
		if _, handled, err := roiRaidFoundryStationPositionCommands(game.Command{Type: "encounter.activate", Objective: name}, map[string]any{"phase": "foundry"}); !handled || err == nil {
			t.Fatal("invalid station command accepted", name)
		}
	}
}

func TestROIRaidFoundryStationPositionFreezesFailedWholeWrite(t *testing.T) {
	activity, session, connection, written := resumeAllocationFixture(t)
	definition := roiRaidCandidateDefinition()
	activity.kind, activity.policy, activity.selection = definition.Kind, &definition, roiRaidNormalSelection
	session.selectedCore.Catalog = roiRaidCatalog
	session.selectedCore.Admission = &ActivityAdmissionLayout{Registry: roiRaidCommonRegistry, FirstPlayer: 4, PlayerSlots: 16}
	state := map[string]any{"phase": "foundry", "sceneEpoch": float64(1)}
	if err := activity.projectROIRaid(t.Context(), game.Command{ID: "opening", Type: "encounter.activate", Objective: "foundry-opening"}, state); err != nil {
		t.Fatal(err)
	}
	<-written
	key := StorySensorKey{roiRaidFoundryRegistry, 22, 70}
	if err := activity.projectStoryCommands(t.Context(), "prior-independent-channel", []storySensorCommand{{Role: 1,
		Registry: roiRaidFoundryRegistry, Name: "d_station1", Family: 22,
		DeviceTargets: []DeviceChannelTarget{{Channel: 1, Target: 1}}}}); err != nil {
		t.Fatal(err)
	}
	<-written
	prior := session.selectedCore.MissionAuthority[key].(DeviceControllerState)
	bossKey := StorySensorKey{roiRaidFoundryRegistry, 2, 50}
	boss := session.selectedCore.MissionAuthority[bossKey]
	command := game.Command{ID: "one-earned-deposit", Type: "encounter.activate", Objective: "foundry-station-1-1"}
	connection.fail = true
	if err := activity.projectROIRaid(t.Context(), command, state); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal("station position bypassed the failing actual writer", err)
	}
	failed := <-written
	record := resumeAllocationRecord(t, failed, key)
	bits := newBubbleReader(record.Data)
	resetAuthority, hasAuthority := bits.bit(), bits.bit()
	if !resetAuthority || !hasAuthority || bits.u(32) != uint64(math.Float32bits(.25)) ||
		bits.u(16) != uint64(uint16(prior.Channels[0].Revision+1)^0x8000) || bits.bit() {
		t.Fatal("actual native station packet lost its fraction or revision")
	}
	connection.fail = false
	if err := activity.projectROIRaid(t.Context(), command, map[string]any{"phase": "nest-boss"}); err != nil {
		t.Fatal(err)
	}
	if retry := <-written; !reflect.DeepEqual(failed, retry) {
		t.Fatal("newer policy state reinterpreted the frozen station position")
	}
	after := session.selectedCore.MissionAuthority[key].(DeviceControllerState)
	if after.Channels[0].Target != .25 || after.Channels[0].Revision != prior.Channels[0].Revision+1 ||
		after.Channels[1] != prior.Channels[1] || !reflect.DeepEqual(boss, session.selectedCore.MissionAuthority[bossKey]) {
		t.Fatal("station position changed another channel or boss lifetime", after)
	}
	if err := activity.projectROIRaid(t.Context(), command, state); err != nil || len(written) != 0 {
		t.Fatal("duplicate station command advanced the device revision", err)
	}
}

func TestROIRaidFoundryChargesPublishesExistingFullSpinners(t *testing.T) {
	activity, session, connection, written := resumeAllocationFixture(t)
	definition := roiRaidCandidateDefinition()
	activity.kind, activity.policy, activity.selection = definition.Kind, &definition, roiRaidNormalSelection
	session.selectedCore.Catalog = roiRaidCatalog
	session.selectedCore.Admission = &ActivityAdmissionLayout{Registry: roiRaidCommonRegistry, FirstPlayer: 4, PlayerSlots: 16}
	state := map[string]any{"phase": "foundry", "sceneEpoch": float64(1)}
	if err := activity.projectROIRaid(t.Context(), game.Command{ID: "opening", Type: "encounter.activate", Objective: "foundry-opening"}, state); err != nil {
		t.Fatal(err)
	}
	<-written
	bossKey := StorySensorKey{roiRaidFoundryRegistry, 2, 50}
	boss := session.selectedCore.MissionAuthority[bossKey]
	before := make(map[StorySensorKey]missionSensorState)
	for key, value := range session.selectedCore.MissionAuthority {
		if key.Variant == 4 {
			before[key] = value
		}
	}
	command := game.Command{ID: "three-earned-full-spinners", Type: "encounter.activate", Objective: "foundry-charges"}
	connection.fail = true
	if err := activity.projectROIRaid(t.Context(), command, state); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal("full spinner output bypassed the actual failing writer", err)
	}
	failed := <-written
	for station := range 3 {
		key := StorySensorKey{roiRaidFoundryRegistry, 22, 69 + station}
		record := resumeAllocationRecord(t, failed, key)
		bits := newBubbleReader(record.Data)
		reset, present := bits.bit(), bits.bit()
		if !reset || !present || bits.u(32) != uint64(math.Float32bits(1)) {
			t.Fatal("charge output does not target the actual native full endpoint", station)
		}
	}
	connection.fail = false
	if err := activity.projectROIRaid(t.Context(), command, map[string]any{"phase": "nest-boss"}); err != nil {
		t.Fatal(err)
	}
	if retry := <-written; !reflect.DeepEqual(failed, retry) {
		t.Fatal("later scene reinterpreted a frozen full-spinner output")
	}
	objects := 0
	for key, value := range session.selectedCore.MissionAuthority {
		if key.Variant != 4 {
			continue
		}
		objects++
		if !reflect.DeepEqual(value, before[key]) {
			t.Fatal("charge output allocated or restarted an F4 object", key)
		}
	}
	if objects != len(before) {
		t.Fatal("charge output changed the managed-object cohort")
	}
	if !reflect.DeepEqual(boss, session.selectedCore.MissionAuthority[bossKey]) {
		t.Fatal("charge emission changed the boss lifetime")
	}
	if err := activity.projectROIRaid(t.Context(), command, state); err != nil || len(written) != 0 {
		t.Fatal("duplicate full-spinner command republished a source emission", err)
	}
	if _, handled, err := roiRaidFoundryStationPositionCommands(game.Command{Type: "encounter.activate", Objective: "foundry-charges"}, map[string]any{"phase": "nest-boss"}); !handled || err == nil {
		t.Fatal("new full-spinner output escaped its source scene", err)
	}
}

func TestROIRaidFoundryCriterionAndRestoredQueryEarnOneQuarterAndStartBoss(t *testing.T) {
	activity, source, connection, written, now := roiRaidStationProbeCriterionFixture(t, true)
	connection.fail = false
	opening := game.Command{ID: "initial-entry", Type: "encounter.activate", Objective: "foundry-opening"}
	if err := activity.projectROIRaid(t.Context(), opening, activity.game.Snapshot().State); err != nil {
		t.Fatal(err)
	}
	bossKey := StorySensorKey{roiRaidFoundryRegistry, 2, 50}
	openingBoss := source.selectedCore.MissionAuthority[bossKey].(ActorSensorState)
	if enabled, generation := readFoundryBossAuthority(t, <-written); enabled || openingBoss.Enabled || generation != *openingBoss.Generation {
		t.Fatal("original Foundry admission exposed enabled Vosik before the first use", openingBoss)
	}
	if err := activity.roiRaidFoundryStationPostDeliveryAt(t.Context(), now); err != nil {
		t.Fatal(err)
	}
	<-written
	probe := activity.roiRaidFoundryStationSampler(false).Current
	update := roiRaidStationReports(source, probe, [3]uint64{0, 1, 0}, 11)
	_, phase, _ := roiRaidPhase("foundry")
	if err := activity.roiRaidFoundryStationInputAt(t.Context(), source, update, activity.game.Snapshot().State, phase, now.Add(20*time.Millisecond)); err != nil {
		t.Fatal(err)
	}
	if err := activity.roiRaidFoundryStationPostDeliveryAt(t.Context(), now.Add(100*time.Millisecond)); err != nil {
		t.Fatal(err)
	}
	<-written
	state := activity.game.Snapshot().State["foundry"].(map[string]any)
	if !reflect.DeepEqual(state["stations"], []any{float64(0), float64(1), float64(0)}) ||
		roiRaidStationUseState(activity, probe.Use.ID)["quarter"] != float64(1) || state["stage"] != "voltage" ||
		!reflect.DeepEqual(state["bossStart"], map[string]any{"use": probe.Use.ID, "station": float64(1), "quarter": float64(1)}) {
		t.Fatal("criterion-qualified use did not earn exactly one personal deposit", state)
	}
	snapshot := activity.game.Snapshot()
	if len(snapshot.Pending) != 1 || snapshot.Pending[0].Objective != "foundry-station-1-1" {
		t.Fatal("the original native quarter did not own the durable motion command", snapshot.Pending)
	}
	otherUse := snapshot.Pending[0]
	otherUse.ID = "later-deposit/0"
	if commands, handled, err := roiRaidFoundryStationPositionCommands(otherUse, snapshot.State); err != nil || !handled || len(commands) != 1 {
		t.Fatal("a later quarter at the same spinner could replay first-dunk boss activation", commands, err)
	}
	connection.fail = true
	if err := activity.drain(t.Context()); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal("earned quarter bypassed failed native publication", err)
	}
	failed := <-written
	if enabled, generation := readFoundryBossAuthority(t, failed); !enabled || generation == *openingBoss.Generation {
		t.Fatal("the earned quarter did not open a fresh native boss generation", generation)
	}
	connection.fail = false
	if err := activity.drain(t.Context()); err != nil {
		t.Fatal(err)
	}
	if retry := <-written; !reflect.DeepEqual(failed, retry) {
		t.Fatal("quarter retry changed its native publication")
	}
	activeBoss := source.selectedCore.MissionAuthority[bossKey].(ActorSensorState)
	if err := activity.roiRaidFoundryStationInputAt(t.Context(), source, update, activity.game.Snapshot().State, phase, now.Add(150*time.Millisecond)); err != nil {
		t.Fatal(err)
	}
	if err := activity.drain(t.Context()); err != nil || len(written) != 0 || !reflect.DeepEqual(source.selectedCore.MissionAuthority[bossKey], activeBoss) ||
		!reflect.DeepEqual(activity.game.Snapshot().State["foundry"].(map[string]any)["stations"], []any{float64(0), float64(1), float64(0)}) {
		t.Fatal("duplicate native query credited or published another deposit", err)
	}
	// The real selected-account replacement path must restore the earned
	// allocation and quarter without a second use or a new boss generation.
	admission := &selectedAccountCore{Catalog: roiRaidCatalog, Role: SelectedAccountPrimaryStream,
		Join: source.selectedCore.Join, Story: &storyMissionState{}}
	replacement := &Session{selectedCore: admission, selectedCoreOwned: true, resourceJoinGeneration: source.resourceJoinGeneration}
	source.closed.Store(true)
	if err := replacement.resumeGeneratedMission(t.Context(), &Session{activity: activity}, admission); err != nil {
		t.Fatal(err)
	}
	if !admission.ResumedMission || activity.sockets[0] != replacement || len(activity.game.Snapshot().Pending) != 0 ||
		!reflect.DeepEqual(admission.MissionAuthority[bossKey], activeBoss) ||
		!reflect.DeepEqual(admission.MissionAuthority[StorySensorKey{roiRaidFoundryRegistry, 22, 70}], source.selectedCore.MissionAuthority[StorySensorKey{roiRaidFoundryRegistry, 22, 70}]) {
		t.Fatal("current selected-account restoration replaced or lost the earned boss")
	}
}

func readFoundryBossAuthority(t *testing.T, messages []outboundMessage) (bool, uint32) {
	t.Helper()
	row := resumeAllocationRecord(t, messages, StorySensorKey{roiRaidFoundryRegistry, 2, 50})
	bits := newBubbleReader(row.Data)
	bits.bit() // Reset flag.
	hasAuthority, hasGeneration := bits.bit(), bits.bit()
	if !hasAuthority || !hasGeneration {
		t.Fatal("native F2 row omitted its authority or generation")
	}
	generation := uint32(bits.u(31))
	bits.u(2) // Native mode enum.
	bits.u(3) // Native submode enum.
	enabled := bits.bit()
	if bits.err != nil {
		t.Fatal(bits.err)
	}
	return enabled, generation
}
