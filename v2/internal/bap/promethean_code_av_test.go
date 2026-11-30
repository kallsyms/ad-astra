package bap

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"reflect"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

type prometheanCodeAVServing struct {
	*retailPresentationTrial
	serial int
}

func newPrometheanCodeAVServing(t *testing.T, state map[string]any, scene int32) *prometheanCodeAVServing {
	t.Helper()
	options := retailPresentationOptions{Kind: "promethean-code", Selection: prometheanCodeSelection, Scenes: map[int]int32{1: scene}}
	if state != nil {
		options.CutoffState = state
		options.CutoffEvidence = []string{"Registered ordinary274 eighteen required finite groups plus actual final scan, no injected controller authority"}
	}
	trial := &prometheanCodeAVServing{retailPresentationTrial: newRetailPresentationTrial(t, options)}
	trial.activity.startedAt = trial.origin
	if trial.activity.game.Snapshot().ActivityHash != prometheanCodeSelection.ActivityHash {
		t.Fatal("normal274 fixture lost persisted selection identity")
	}
	if state == nil {
		// This presentation harness starts after the separately tested native
		// Current/Ready-only/Started admission. Supply that labelled policy
		// boundary; following triggers/actors/scans/objects use real ingress.
		trial.send(t, "activity.ready", nil)
		trial.scene(t, scene, prometheanCodeAVScene(scene))
	}
	return trial
}

func (trial *prometheanCodeAVServing) send(t *testing.T, kind string, values map[string]any) {
	t.Helper()
	trial.serial++
	state := trial.activity.game.Snapshot().State
	data := map[string]any{"scene": state["scene"], "epoch": state["sceneEpoch"], "observationEpoch": state["observationEpoch"], "sequence": trial.serial}
	for key, value := range values {
		data[key] = value
	}
	trial.Dispatch(t, game.Event{ID: fmt.Sprintf("promethean-av/%d", trial.serial), Type: kind, Data: data})
}

func (trial *prometheanCodeAVServing) input(t *testing.T, request SelectedAccountRequest) {
	t.Helper()
	if err := trial.tryInput(request); err != nil {
		t.Fatal("registered native input", err)
	}
}

func (trial *prometheanCodeAVServing) tryInput(request SelectedAccountRequest) error {
	session := trial.sessions[1]
	request.ServiceToken = session.serviceToken
	if request.Kind == SAKind06 {
		if _, err := session.destinationCoreSensorFeedback(request); err != nil {
			return err
		}
	}
	trial.activity.mu.Lock()
	var err error
	if request.Kind == SAKind06 {
		err = trial.activity.advanceRetainedStoryStartup(trial.ctx, session, session.selectedCore)
	}
	if err == nil {
		err = trial.activity.input(trial.ctx, session, request)
	}
	if err == nil {
		err = trial.activity.drain(trial.ctx)
	}
	trial.activity.mu.Unlock()
	return err
}

func (trial *prometheanCodeAVServing) admit(t *testing.T) {
	t.Helper()
	trial.serial++
	session := trial.sessions[1]
	core := session.selectedCore
	request := startupPlayerSensorRequest(t, NewSelectedAccountRequest(session.serviceToken, SAKind06, nil, 0),
		core.primaryPlayerSensorKey(), session.restorationWire().current.Index>>3, uint32(10000+trial.serial), true, true)
	trial.input(t, request)
}

func (trial *prometheanCodeAVServing) scene(t *testing.T, index int32, name string) {
	t.Helper()
	session := trial.sessions[1]
	core := session.selectedCore
	session.restorationWire().current = &bubbleReference{Index: index, Ordinal: index, Kind: 1}
	core.PhaseScenes.observeCurrent(*session.restorationWire().current)
	if _, err := core.buildDestinationSensorSnapshot(index, true, true); err != nil {
		t.Fatal(err)
	}
	trial.admit(t)
	if trial.activity.game.Snapshot().State["scene"] != name {
		t.Fatal("actual Current/Started admission", name, trial.activity.game.Snapshot().State)
	}
}

// Original generic C12 framing, explicitly substituting an owned source key.
// These generated inputs are not Lost retail packets or observed coordinates.
func prometheanCodeAVTriggerRequest(t *testing.T, primary *Session, key StorySensorKey, serial uint32, foreign ...bool) SelectedAccountRequest {
	t.Helper()
	_, body, _ := loadAuthoredTriggerReportFixture(t)
	incident, err := DecodeStoryIncident(body)
	if err != nil {
		t.Fatal(err)
	}
	trigger, err := DecodeTriggerIncident(incident)
	if err != nil {
		t.Fatal(err)
	}
	owner := primary.selectedCore.Join.Identity.CharacterKey
	trigger.Header.Serial, trigger.Header.Subject.Key, trigger.Player.CharacterKey = serial, owner, owner
	if len(foreign) > 0 && foreign[0] {
		trigger.Player.CharacterKey++
	}
	trigger.Sensor = SensorReference{key.Key, int8(key.Variant), int16(key.Index)}
	var writer SchemaBitWriter
	for _, write := range []func(*SchemaBitWriter) error{trigger.Header.write, trigger.Player.write, trigger.Sensor.write} {
		if err := write(&writer); err != nil {
			t.Fatal(err)
		}
	}
	writer.WriteUint(uint64(trigger.Unknown48), 32)
	incident.Payload = writer.Bytes()
	body, err = incident.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	return NewSelectedAccountRequest(primary.serviceToken, SAIncident, body, 0)
}

func (trial *prometheanCodeAVServing) trigger(t *testing.T, key StorySensorKey) {
	t.Helper()
	trial.serial++
	trial.input(t, prometheanCodeAVTriggerRequest(t, trial.sessions[1], key, uint32(20000+trial.serial)))
}

func (trial *prometheanCodeAVServing) prepareCompletion(t *testing.T) {
	t.Helper()
	if _, err := trial.main.resourceActivity.selectActivity(prometheanCodeSelection); err != nil {
		t.Fatal(err)
	}
	primary := trial.sessions[1]
	primary.resourceJoinGeneration = trial.main.resourceActivity.Generation
	trial.main.resourceActivity.admit(primary.resourceJoinGeneration, primary.selectedCore.Join.ServiceToken, primary.selectedCore.Join.Identity.ConnectionIdentity)
	trial.main.resourceActivity.prepare(primary.resourceJoinGeneration, primary.selectedCore.Join.ServiceToken)
	account, character, err := trial.main.accountProjectionState(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	publishInitialMissionLevelForTest(t, trial.main, account, character)
	trial.main.outbound = make(chan outboundBatch, 8)
	trial.main.crypto, trial.main.cryptoReady = newSessionCryptoFromPlaintext(sessionPlaintext()), true
	ctx, cancel := context.WithCancel(trial.ctx)
	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			select {
			case <-ctx.Done():
				return
			case batch := <-trial.main.outbound:
				err := trial.main.writeMessages(batch.messages)
				if batch.done != nil {
					batch.done <- err
				}
			}
		}
	}()
	t.Cleanup(func() { cancel(); <-done })
}

func (trial *prometheanCodeAVServing) clear(t *testing.T, registry uint32, name string) {
	t.Helper()
	key := earnedCheckpointSensor(t, "promethean-code", registry, name, 1)
	state, ok := trial.sessions[1].selectedCore.MissionAuthority[key].(SquadSensorState)
	if !ok {
		t.Fatal("source cohort absent from actual publication", name, trial.activity.game.Snapshot().State)
	}
	if state.Generation == nil || state.DesiredMemberCounts == nil {
		t.Fatal("unallocated current quota", name, state)
	}
	trial.serial++
	trial.input(t, NewSelectedAccountRequest([8]byte{}, SAKind06,
		enemyOfMyEnemyQuotaBody(t, key, uint32(30000+trial.serial), *state.Generation, *state.DesiredMemberCounts), 0))
}

func (trial *prometheanCodeAVServing) resume(t *testing.T, scene int32, name string) {
	t.Helper()
	trial.serial++
	trial.activity.mu.Lock()
	err := trial.activity.activityAdapter().Resume(trial.ctx, trial.activity, fmt.Sprintf("promethean-resume/%d", trial.serial))
	trial.activity.mu.Unlock()
	if err != nil {
		t.Fatal("observer replacement", err)
	}
	trial.scene(t, scene, name)
}

func prometheanCodeAVScene(index int32) string {
	if index == 40 {
		return "bunker"
	}
	if index == 128 {
		return "mine"
	}
	return fmt.Sprintf("route-%d", index>>3)
}

func (trial *prometheanCodeAVServing) scan(t *testing.T, scanning bool, progress float32, revision int32) {
	t.Helper()
	trial.input(t, trial.scanRequest(scanning, progress, revision))
}

func (trial *prometheanCodeAVServing) scanRequest(scanning bool, progress float32, revision int32) SelectedAccountRequest {
	trial.serial++
	key := StorySensorKey{prometheanCodeMission, 63, 16}
	var writer SchemaBitWriter
	writer.WriteUint(0, 10)
	writer.WriteBit(true)
	writer.WriteUint(uint64(key.Key), 32)
	writer.WriteUint(uint64(key.Variant+1), 7)
	writer.WriteUint(uint64(key.Index+32768), 16)
	writer.WriteBit(true)
	writer.WriteBit(scanning)
	writer.WriteUint(uint64(math.Float32bits(progress)), 32)
	writer.WriteUint(uint64(uint32(revision)^0x80000000), 32)
	writer.WriteUint(uint64(60000+trial.serial), 32)
	writer.WriteBit(false)
	return NewSelectedAccountRequest([8]byte{}, SAKind06, writer.Bytes(), 0)
}

func (trial *prometheanCodeAVServing) music(t *testing.T, mask uint32) {
	t.Helper()
	mark := trial.MusicMark()
	trial.Refresh(t, 1)
	found := false
	for _, row := range trial.MusicObservations()[mark:] {
		if row.Key == (StorySensorKey{prometheanCodeAudio, 11, 21}) {
			found = true
			if !slices.Equal(row.State.Arguments, []uint32{mask}) {
				t.Fatal("selected writer changed complete allowed word", row, mask)
			}
		}
	}
	if !found {
		t.Fatal("selected writer omitted F11", mask)
	}
	trial.admit(t)
}

func (trial *prometheanCodeAVServing) codes(t *testing.T) {
	t.Helper()
	trial.scene(t, 40, "bunker")
	for _, group := range prometheanCodeEncounters["bunker"].Groups {
		trial.clear(t, prometheanCodeBunker, group.Name)
	}
	trial.trigger(t, StorySensorKey{prometheanCodeBunker, 29, 8})
	trial.scene(t, 128, "mine")
	for _, stage := range []string{"entry", "hall", "depths"} {
		for _, group := range prometheanCodeEncounters[stage].Groups {
			trial.clear(t, prometheanCodeMine, group.Name)
		}
	}
	if trial.activity.game.Snapshot().State["phase"] != "codes" {
		t.Fatal("registered collectors lost required18-group route")
	}
}

func TestPrometheanCodeAVActualCollectorsWriterAndResults(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newPrometheanCodeAVServing(t, nil, 88)
		trial.scene(t, 144, "route-18")
		trial.music(t, 6)
		trial.scene(t, 136, "route-17")
		trial.music(t, 8)
		core := trial.sessions[1].selectedCore
		late := earnedCheckpointSensor(t, "promethean-code", prometheanCodeVault, "thrall_squad02", 1)
		if state, ok := core.MissionAuthority[late].(SquadSensorState); ok && enemyOfMyEnemyHasDemand(state) {
			t.Fatal("late Thralls allocated before their source trigger")
		}
		for _, index := range []int{20, 21} {
			trial.trigger(t, StorySensorKey{prometheanCodeVault, 29, index})
		}
		for _, encounter := range prometheanCodeInboundEncounters {
			for _, group := range encounter.Groups {
				trial.clear(t, prometheanCodeVault, group.Name)
			}
		}
		trial.codes(t)
		trial.music(t, 256)
		key := StorySensorKey{prometheanCodeMission, 63, 16}
		revision := core.MissionAuthority[key].(GhostLinkState).RestartRevision
		trial.scan(t, true, 0.2, revision-1)
		if trial.activity.game.Snapshot().State["codesAnalysisStarted"] == true {
			t.Fatal("stale scan earned narrative")
		}
		trial.scan(t, true, 0.25, revision)
		analysis := core.MissionAuthority[StorySensorKey{prometheanCodeAudio, 5, 9}].(SequenceSensorState)
		if analysis.Marker == 255 || trial.activity.game.Snapshot().State["completed"] == true {
			t.Fatal("published partial scan failed to separate narrative from completion")
		}
		trial.scan(t, true, 0.5, revision)
		if !reflect.DeepEqual(analysis, core.MissionAuthority[StorySensorKey{prometheanCodeAudio, 5, 9}]) {
			t.Fatal("second partial restarted analysis")
		}
		trial.prepareCompletion(t)
		trial.scan(t, false, 1.05, revision)
		ending := core.MissionAuthority[StorySensorKey{prometheanCodeAudio, 5, 10}].(SequenceSensorState)
		time.Sleep(31 * time.Second)
		synctest.Wait()
		if trial.activity.game.Snapshot().State["phase"] != "postgame" || !trial.activity.resultsDelivered {
			t.Fatal("actual completion/results drain did not finish")
		}
		if final := core.MissionAuthority[StorySensorKey{prometheanCodeAudio, 5, 10}].(SequenceSensorState); !reflect.DeepEqual(final, ending) || final.Marker == 255 {
			t.Fatal("Results stopped or replayed ending speech", ending, final)
		}
		trial.music(t, 256)
		var emissions []map[string]any
		for _, row := range trial.Observations() {
			if !row.Refresh {
				emissions = append(emissions, map[string]any{"controller_key": fmt.Sprintf("%08x:%d:%d", row.Key.Key, row.Key.Variant, row.Key.Index), "marker": row.State.Marker, "arguments": row.State.Arguments, "time_us": row.At.Microseconds(), "source": "actual_selected_writer"})
			}
		}
		for _, row := range trial.MusicObservations() {
			if !row.Refresh {
				emissions = append(emissions, map[string]any{"controller_key": fmt.Sprintf("%08x:%d:%d", row.Key.Key, row.Key.Variant, row.Key.Index), "arguments": row.State.Arguments, "source": "actual_selected_writer_family11_ungraded"})
			}
		}
		body, err := json.Marshal(map[string]any{"runtime_kind": "registered_promethean_native_collectors_projector_selected_writer", "presentation_emissions": emissions,
			"population_records": len(trial.PopulationObservations()), "limits": []string{"Generated inputs, not original Promethean packets", "No recording clock alignment or audible playback claim", "F11 remains ungraded"}})
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("D1_PROMETHEAN_WRITER_JSON=%s", body)
	})
}

func TestPrometheanCodeAVOptionalVaultDoesNotGateBunker(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newPrometheanCodeAVServing(t, nil, 136)
		trial.scene(t, 40, "bunker")
		if trial.activity.game.Snapshot().State["phase"] != "bunker" {
			t.Fatal("optional inbound combat became a new travel prerequisite")
		}
	})
}

func TestPrometheanCodeAVNativeTriggerAdmissionNegatives(t *testing.T) {
	for _, test := range []struct {
		name    string
		mutate  func(*prometheanCodeAVServing)
		foreign bool
	}{
		{name: "unpublished", mutate: func(trial *prometheanCodeAVServing) { trial.sessions[1].selectedCore.Published = false }},
		{name: "unstarted", mutate: func(trial *prometheanCodeAVServing) { trial.sessions[1].selectedCore.Story.Started = false }},
		{name: "foreign-player", foreign: true},
		{name: "foreign-selection", mutate: func(trial *prometheanCodeAVServing) { trial.sessions[1].selectedCore.Selection.ActivityHash++ }},
		{name: "stale-load", mutate: func(trial *prometheanCodeAVServing) { trial.sessions[1].selectedCore.Load.GoalPhase = 2 }},
	} {
		t.Run(test.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				trial := newPrometheanCodeAVServing(t, nil, 136)
				trial.admit(t)
				before := trial.activity.game.Snapshot().State
				if test.mutate != nil {
					test.mutate(trial)
				}
				trial.input(t, prometheanCodeAVTriggerRequest(t, trial.sessions[1], StorySensorKey{prometheanCodeVault, 29, 20}, 97000, test.foreign))
				if !reflect.DeepEqual(before, trial.activity.game.Snapshot().State) {
					t.Fatal("unqualified trigger earned a source cohort")
				}
			})
		})
	}
}

func TestPrometheanCodeAVCurrentScanRequiresPublishedAdmission(t *testing.T) {
	for _, test := range []struct {
		name   string
		mutate func(*selectedAccountCore)
	}{
		{"unpublished", func(core *selectedAccountCore) { core.Published = false }},
		{"unstarted", func(core *selectedAccountCore) {
			core.Story.Started = false
			key := core.primaryPlayerSensorKey()
			player := core.Senses[key]
			player.PlayerState.Core.Unknown09 = false
			core.Senses[key] = player
		}},
		{"foreign-selection", func(core *selectedAccountCore) { core.Selection.ActivityHash++ }},
		{"stale-load", func(core *selectedAccountCore) { core.Load.GoalPhase = 2 }},
		{"stale-epoch", func(core *selectedAccountCore) { core.Load.Epoch++ }},
	} {
		t.Run(test.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				trial := newPrometheanCodeAVServing(t, nil, 88)
				trial.codes(t)
				core := trial.sessions[1].selectedCore
				revision := core.MissionAuthority[StorySensorKey{prometheanCodeMission, 63, 16}].(GhostLinkState).RestartRevision
				test.mutate(core)
				err := trial.tryInput(trial.scanRequest(true, 0.25, revision))
				if err != nil && test.name != "unpublished" && test.name != "unstarted" {
					t.Fatal("unexpected negative input error", err)
				}
				if trial.activity.game.Snapshot().State["codesAnalysisStarted"] == true {
					t.Fatal("unadmitted scanner earned narrative")
				}
			})
		})
	}
}

func TestPrometheanCodeAVActualRetainedAndColdObserverRecovery(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newPrometheanCodeAVServing(t, nil, 136)
		trial.trigger(t, StorySensorKey{prometheanCodeVault, 29, 20})
		trial.clear(t, prometheanCodeVault, "sniper_front_squad")
		core := trial.sessions[1].selectedCore
		key := earnedCheckpointSensor(t, "promethean-code", prometheanCodeVault, "thrall_squad02", 1)
		before := core.MissionAuthority[key].(SquadSensorState)
		speechKey := StorySensorKey{prometheanCodeAudio, 5, 4}
		speech := core.MissionAuthority[speechKey].(SequenceSensorState)
		earned := trial.activity.game.Snapshot().State
		trial.resume(t, 136, "route-17")
		if !reflect.DeepEqual(before, core.MissionAuthority[key]) || !reflect.DeepEqual(speech, core.MissionAuthority[speechKey]) {
			t.Fatal("observer replayed narrative or respawned current survivors")
		}
		front := earnedCheckpointSensor(t, "promethean-code", prometheanCodeVault, "sniper_front_squad", 1)
		if enemyOfMyEnemyHasDemand(core.MissionAuthority[front].(SquadSensorState)) {
			t.Fatal("observer replenished earned optional clear")
		}
		trial.music(t, 8)
		cold := newPrometheanCodeAVServing(t, earned, 136)
		cold.resume(t, 136, "route-17")
		allocated := cold.sessions[1].selectedCore.MissionAuthority[key].(SquadSensorState)
		if allocated.Generation == nil || *allocated.Generation == 0 || !enemyOfMyEnemyHasDemand(allocated) {
			t.Fatal("cold missing authority failed first allocation", allocated)
		}
		if state := cold.sessions[1].selectedCore.MissionAuthority[speechKey].(SequenceSensorState); state.Marker != 255 {
			t.Fatal("cold retained scene invented historical arrival", state)
		}
		cold.music(t, 8)
	})
}

func TestPrometheanCodeAVIndependentSourceArraysAndMusicWords(t *testing.T) {
	blob, err := os.ReadFile("testdata/promethean-code-av-source.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Raw map[string]struct {
			SHA256 string
			RawHex string `json:"raw_hex"`
		} `json:"raw_sources"`
		Controllers []struct {
			Name       string
			Definition string `json:"squad_definition"`
		}
		AI struct {
			Selectors []string
			Policies  []struct{ Selector int32 }
		}
	}
	if err := json.Unmarshal(blob, &fixture); err != nil {
		t.Fatal(err)
	}
	raw := map[string][]byte{}
	for tag, row := range fixture.Raw {
		b, err := hex.DecodeString(row.RawHex)
		if err != nil || fmt.Sprintf("%x", sha256.Sum256(b)) != row.SHA256 {
			t.Fatal("independent source hash", tag, err)
		}
		raw[tag] = b
	}
	scene, err := destinationPackageScene("promethean-code", 136)
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range fixture.Controllers {
		b := raw[row.Definition]
		count := int(binary.BigEndian.Uint32(b[0x1c:]))
		header := 0x20 + int(int32(binary.BigEndian.Uint32(b[0x20:])))
		if binary.BigEndian.Uint32(b[header+4:]) != 0x808014d6 {
			t.Fatal("raw squad categories", row.Name)
		}
		members, err := missionSquadMembers("promethean-code", scene, prometheanCodeVault, row.Name)
		if err != nil || len(members) != count {
			t.Fatal("source category width", row.Name, err)
		}
		for index, member := range members {
			if member.NameHash != fmt.Sprintf("%08x", binary.BigEndian.Uint32(b[header+16+28*index:])) {
				t.Fatal("source category identity", row.Name)
			}
		}
	}
	if len(fixture.Controllers) != 9 {
		t.Fatal("optional source scope changed")
	}
	for _, encounter := range prometheanCodeInboundEncounters {
		for _, group := range encounter.Groups {
			if group.Attachment < 0 || int(group.Attachment) >= len(fixture.AI.Policies) ||
				fixture.AI.Policies[group.Attachment].Selector != group.Selector || group.Selector < 1 || int(group.Selector) >= len(fixture.AI.Selectors) {
				t.Fatal("optional cohort substituted source AI selector/attachment", group)
			}
		}
	}
	b := raw["80cc15a8"]
	if len(b) != 941 || binary.BigEndian.Uint32(b[464:]) != 2046 {
		t.Fatal("F11 State classification substituted")
	}
	for _, row := range []struct{ index, volume int }{{1, 26}, {2, 27}} {
		offset := 528 + 12*row.index
		if binary.BigEndian.Uint32(b[offset+4:]) != prometheanCodeAudio || binary.BigEndian.Uint32(b[offset+8:]) != 0x3a000000|uint32(row.volume) {
			t.Fatal("native music predicate changed", row)
		}
	}
	for _, index := range []int{1, 2, 3, 8} {
		if binary.BigEndian.Uint32(b[688+12*index:]) != 0x80cc15d7 {
			t.Fatal("music descriptor changed")
		}
	}
	for _, arguments := range [][]uint32{nil, {2048}, {1, 2}} {
		if _, err := primaryMusicCommand(prometheanCodeAudio, "turing_music", arguments...); err == nil {
			t.Fatal("unsafe F11 word accepted", arguments)
		}
	}
	for _, row := range []struct {
		tag      string
		registry uint32
		volume   uint32
	}{
		{"80cc1455", prometheanCodeVault, 67}, {"80cc1456", prometheanCodeVault, 68}, {"80cc1351", prometheanCodeBunker, 17},
	} {
		b := raw[row.tag]
		if binary.BigEndian.Uint32(b[448:]) != row.registry || binary.BigEndian.Uint32(b[452:]) != 0x3a000000|row.volume {
			t.Fatal("F29 owns another source volume", row)
		}
	}
}

func TestPrometheanCodeAVPreparedTriggerCannotBorrowFailedWrite(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newPrometheanCodeAVServing(t, nil, 136)
		trial.admit(t)
		activity, session := trial.activity, trial.sessions[1]
		commands := func(enabled bool) []storySensorCommand {
			return []storySensorCommand{primarySensorCommand(prometheanCodeVault, "thrall_squad02_trigger", 29, TriggerInitialState{Enabled: enabled})}
		}
		if err := activity.projectStoryCommands(trial.ctx, "promethean-disabled", commands(false)); err != nil {
			t.Fatal(err)
		}
		trial.connections[1].fail.Store(true)
		if err := activity.projectStoryCommands(trial.ctx, "promethean-unwritten", commands(true)); err == nil {
			t.Fatal("negative did not fail write")
		}
		scenes, err := prometheanCodeSpec().resolve()
		if err != nil {
			t.Fatal(err)
		}
		activity.mu.Lock()
		err = activity.authoredStrikeInput(trial.ctx, session, prometheanCodeAVTriggerRequest(t, session, StorySensorKey{prometheanCodeVault, 29, 20}, 95000), scenes)
		activity.cancelMissionDeadline()
		activity.mu.Unlock()
		if err != nil || activity.game.Snapshot().State["vaultThrall2"] == true {
			t.Fatal("unwritten trigger earned cohort", err)
		}
		trial.connections[1].fail.Store(false)
		if err := activity.projectStoryCommands(trial.ctx, "promethean-unwritten", commands(true)); err != nil {
			t.Fatal(err)
		}
		if err := activity.drain(trial.ctx); err != nil {
			t.Fatal(err)
		}
		trial.trigger(t, StorySensorKey{prometheanCodeVault, 29, 20})
		if activity.game.Snapshot().State["vaultThrall2"] != true {
			t.Fatal("committed trigger failed source cohort")
		}
	})
}

func TestPrometheanCodeAVLegacyAndLateArrivalCannotInventFiniteCue(t *testing.T) {
	for _, legacy := range []bool{false, true} {
		t.Run(fmt.Sprint("legacy=", legacy), func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				first := newPrometheanCodeAVServing(t, nil, 136)
				state := first.activity.game.Snapshot().State
				if legacy {
					for _, name := range []string{"avInitialized", "shoreArrived", "rasApproached", "vaultEntered", "vaultThrall2", "vaultThrall3", "bunkerExitReached", "codesAnalysisStarted", "musicMask"} {
						delete(state, name)
					}
				} else {
					state["phase"], state["bunkerCleared"], state["vaultEntered"], state["musicMask"] = "enter-mine", true, false, float64(0)
				}
				trial := newPrometheanCodeAVServing(t, state, 136)
				trial.resume(t, 136, "route-17")
				if speech := trial.sessions[1].selectedCore.MissionAuthority[StorySensorKey{prometheanCodeAudio, 5, 4}].(SequenceSensorState); speech.Marker != 255 {
					t.Fatal("legacy/late admission invented finite arrival", speech)
				}
			})
		})
	}
}
