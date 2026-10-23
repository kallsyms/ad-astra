package bap

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/v2/internal/game"
)

var lastArrayAVMusic = StorySensorKey{lastArrayPresentation, 5, 19}

func lastArrayAVAssertActorRecord(t *testing.T, record initialSensorRecord, actor lastArrayFixedActor) uint32 {
	t.Helper()
	reader := newBubbleReader(record.Data)
	reader.bit()
	authorityPresent := reader.bit()
	generationPresent := reader.bit()
	if !authorityPresent || !generationPresent {
		t.Fatal("enabled fixed actor omitted authority/generation", actor.Index)
	}
	generation := uint32(reader.u(31))
	if reader.u(2) != 1 || reader.u(3) != 1 || !reader.bit() || reader.bit() || reader.bit() || !reader.bit() {
		t.Fatal("fixed actor prefix differs from original initialized actor", actor.Index)
	}
	revision, cursor, count := reader.u(31), reader.u(6), reader.u(6)
	present, key, value, hash := reader.bit(), reader.u(4), reader.u(2), uint32(reader.u(32))
	if revision != 1 || cursor != 0 || count != 1 || !present || key != 2 || value != 1 || hash != actor.CommandHash || reader.err != nil {
		t.Fatal("captured stable hash command/revision changed", actor.Index, revision, cursor, count, present, key, value, hash, reader.err)
	}
	return generation
}

func lastArrayAVAssertWrittenActors(t *testing.T, trial *retailPresentationTrial) map[int]uint32 {
	t.Helper()
	mark := trial.PopulationMark()
	trial.Refresh(t, 1)
	return lastArrayAVAssertWrittenActorsSince(t, trial, mark)
}

func lastArrayAVAssertWrittenActorsSince(t *testing.T, trial *retailPresentationTrial, mark int) map[int]uint32 {
	t.Helper()
	found := map[int]uint32{}
	for _, row := range trial.PopulationObservations()[mark:] {
		if row.Key.Key != lastArrayRoom || row.Key.Variant != 2 || row.Record.Bits <= 2 || bitAt(row.Record.Data, 1) == 0 {
			continue
		}
		for _, actor := range lastArrayFixedActors {
			if actor.Index == row.Key.Index && darkWithinAVActorEnabled(t, row.Record) {
				found[actor.Index] = lastArrayAVAssertActorRecord(t, row.Record, actor)
			}
		}
		if slices.Contains([]int{16, 60, 62, 64, 66}, row.Key.Index) && darkWithinAVActorEnabled(t, row.Record) {
			t.Fatal("unearned alternate actor or unsupported bare transport enabled", row.Key)
		}
	}
	if len(found) != 4 {
		t.Fatal("actual writer omitted earned fixed actor", found)
	}
	return found
}

func TestLastArrayAVFixedActorNeedsOwnedTerminalAndRetainsClear(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial, _ := lastArrayAVPrivate(t)
		echo, _ := lastArrayMonitorRevision(trial.activity.game.Snapshot().State)
		lastArrayAVMonitor(t, trial, "corridor-ambush", echo, 1)
		actor := lastArrayFixedActors[0]
		key := StorySensorKey{lastArrayRoom, 2, actor.Index}
		session := trial.sessions[1]
		before := trial.activity.publishedStrikeCaptureAuthority(session, session.selectedCore, key).(ActorSensorState)
		if before.Generation == nil || !before.Enabled {
			t.Fatal("ground actor was not actually published")
		}
		generation := *before.Generation
		sense := func(body uint64) {
			fields := bapwire.SchemaFields{0: {Scalar: uint64(generation)}, 8: {Scalar: body}, 9: {Scalar: 15}, 10: {Scalar: 0}}
			if err := lastArrayAVInput(t, trial, 1, lastArrayAVRequest(t, session, key, fields)); err != nil {
				t.Fatal(err)
			}
		}
		// A current native zero alone never constitutes a kill report.
		sense(0)
		if trial.activity.game.Snapshot().State["fixedClears"].(map[string]any)[actor.ID] == true {
			t.Fatal("default zero retired a fixed actor")
		}
		sense(7)
		state := trial.activity.game.Snapshot().State
		// This is a declared adapter-boundary ordinary terminal, not a modified
		// native incident. The shared decoder's native proof is tested separately.
		terminalSerial := 0
		terminal := func(epoch any, gen uint32) {
			terminalSerial++
			trial.Dispatch(t, game.Event{ID: fmt.Sprintf("declared-terminal/%d", terminalSerial), Type: "strike.actor.killed", Data: map[string]any{
				"name": actor.ID, "scene": state["scene"], "epoch": epoch, "observationEpoch": state["observationEpoch"],
				"authorityGeneration": gen, "killed": true, "requiresDeathWitness": true,
			}})
		}
		terminal(state["sceneEpoch"].(float64)+1, generation)
		terminal(state["sceneEpoch"], generation+1)
		sense(0)
		if trial.activity.game.Snapshot().State["fixedClears"].(map[string]any)[actor.ID] == true {
			t.Fatal("foreign terminal borrowed current zero")
		}
		sense(7)
		terminal(state["sceneEpoch"], generation)
		sense(0)
		if trial.activity.game.Snapshot().State["fixedClears"].(map[string]any)[actor.ID] != true {
			t.Fatal("qualified fixed terminal was not made durable")
		}
		mark := trial.PopulationMark()
		lastArrayAVMonitor(t, trial, "corridor-ambush", echo, 1)
		trial.Dispatch(t, game.Event{ID: "fixed-observer-restart", Type: "activity.observer-restarted"})
		trial.Refresh(t, 1)
		seen := false
		for _, row := range trial.PopulationObservations()[mark:] {
			if row.Key == key {
				seen = true
				if darkWithinAVActorEnabled(t, row.Record) {
					t.Fatal("repeat entry/observer refilled cleared fixed actor")
				}
			}
		}
		if !seen {
			t.Fatal("actual writer omitted fixed retirement")
		}
	})
}

func lastArrayAVPlayerBefore(t *testing.T, source retailPresentationSegment, frame int) retailPresentationInput {
	t.Helper()
	var latest retailPresentationInput
	for _, input := range source.OriginalInputs {
		if input.Kind != SAKind06 || input.ConnIndex != 6 || input.FrameOrder > frame || input.TimestampUS < latest.TimestampUS {
			continue
		}
		body := retailPresentationBytes(t, input.InnerHex, input.InnerSHA256, input.ID)
		update, err := DecodeStorySense(body[4:])
		if err != nil {
			t.Fatal(input.ID, err)
		}
		for _, record := range update.Records {
			if record.PlayerState != nil {
				latest = input
			}
		}
	}
	if latest.ID == "" {
		t.Fatal("missing independent preceding player", frame)
	}
	return latest
}

func lastArrayAVPrivate(t *testing.T) (*retailPresentationTrial, retailPresentationSegment) {
	t.Helper()
	source := loadRetailPresentationSegment(t, "last-array-av-runtime.json", "last-array-av-full-flow")
	player := lastArrayAVPlayerBefore(t, source, 17710)
	deploy := laterEarthMoonRetailInput(t, source, "s0:c6:f18648:i1979:o292370")
	// The complete interaction, rather than the companion incident in the same
	// frame, independently identifies this capture's character.
	trial := newRetailPresentationTrial(t, retailPresentationOptions{
		Kind: "last-array", Selection: lastArraySelection, Scenes: map[int]int32{1: 72, 2: 72},
		SensorEpochs: map[int]byte{1: 1}, OwnerCharacterKey: laterEarthMoonRetailOwner(t, deploy),
		CutoffState:    map[string]any{"phase": "station", "recoveredGhosts": 3},
		CutoffEvidence: []string{player.ID, "Earned three Ghost recoveries and private Array admission; no local encounter clearance is seeded"},
		OriginUS:       player.TimestampUS,
	})
	trial.Input(t, 1, player)
	return trial, source
}

// These declared canonical native-schema probes acknowledge the serving
// generation and challenge, rather than replaying captured epochs. The original
// July26 stream also contains positive consumed-template field10 reports.
func lastArrayAVRequest(t *testing.T, session *Session, key StorySensorKey, fields bapwire.SchemaFields) SelectedAccountRequest {
	t.Helper()
	schemas, err := loadSensedSchemas()
	if err != nil {
		t.Fatal(err)
	}
	var writer SchemaBitWriter
	writer.WriteUint(uint64(session.restorationWire().sensorEpoch)<<1, 10)
	writer.WriteBit(true)
	writer.WriteUint(uint64(key.Key), 32)
	writer.WriteUint(uint64(key.Variant+1), 7)
	writer.WriteUint(uint64(key.Index+32768), 16)
	writer.WriteBit(true)
	if err := (bapwire.SchemaRecord{Schema: bapwire.SchemaID(schemas[key.Variant]), Fields: fields}).WriteTo(&writer); err != nil {
		t.Fatal(err)
	}
	writer.WriteUint(uint64(max(uint32(100), session.selectedCore.Senses[key].Sequence+1)), 32)
	writer.WriteBit(false)
	return NewSelectedAccountRequest(session.serviceToken, SAKind06, writer.Bytes(), 0)
}

func lastArrayAVInput(t *testing.T, trial *retailPresentationTrial, role int, request SelectedAccountRequest) error {
	t.Helper()
	session := trial.sessions[role]
	if _, err := session.destinationCoreSensorFeedback(request); err != nil {
		return err
	}
	trial.activity.mu.Lock()
	defer trial.activity.mu.Unlock()
	if role == 1 && session.selectedCore.Story != nil {
		if err := trial.activity.advanceRetainedStoryStartup(trial.ctx, session, session.selectedCore); err != nil {
			return err
		}
	}
	return trial.activity.input(trial.ctx, session, request)
}

func lastArrayAVMonitorRequest(t *testing.T, trial *retailPresentationTrial, name string, echo int32, count int32) SelectedAccountRequest {
	t.Helper()
	for _, binding := range lastArrayMonitors {
		if binding.ID != name {
			continue
		}
		matched := uint64(0)
		if count > 0 {
			matched = 1
		}
		key := StorySensorKey{binding.Registry, 28, binding.Index}
		fields := bapwire.SchemaFields{0: {Scalar: matched}, 1: {Scalar: matched},
			2: {Scalar: uint64(uint32(count) ^ 0x80000000)}, 3: {Scalar: uint64(uint32(echo) ^ 0x80000000)}}
		return lastArrayAVRequest(t, trial.sessions[1], key, fields)
	}
	t.Fatal("unknown source monitor", name)
	return SelectedAccountRequest{}
}

func lastArrayAVMonitor(t *testing.T, trial *retailPresentationTrial, name string, echo int32, count int32) {
	t.Helper()
	if err := lastArrayAVInput(t, trial, 1, lastArrayAVMonitorRequest(t, trial, name, echo, count)); err != nil {
		t.Fatal("actual monitor ingress/adapter/writer", name, err)
	}
}

func lastArrayAVClear(t *testing.T, trial *retailPresentationTrial, name string) {
	t.Helper()
	key, err := (storySensorCommand{Registry: lastArrayRoom, Name: name, Family: 1}).sensorKey("last-array")
	if err != nil {
		t.Fatal(err)
	}
	session := trial.sessions[1]
	demand, ok := trial.activity.publishedStrikeCaptureAuthority(session, session.selectedCore, key).(SquadSensorState)
	if !ok || demand.Generation == nil || demand.DesiredMemberCounts == nil {
		t.Fatal("missing actually published cohort", name, demand)
	}
	for _, consumed := range []bool{false, true} {
		entries := make(map[int]bapwire.SchemaFields)
		for index, quota := range *demand.DesiredMemberCounts {
			count := int32(0)
			if consumed {
				count = int32(quota)
			}
			entries[index] = bapwire.SchemaFields{0: {Scalar: uint64(uint32(count) ^ 0x80000000)}}
		}
		fields := bapwire.SchemaFields{0: {Scalar: uint64(*demand.Generation)},
			10: {Fields: bapwire.SchemaFields{0: {Scalar: uint64(len(entries))},
				1: {Array: &bapwire.SchemaArray{Count: len(entries), Entries: entries}}}}}
		if err := lastArrayAVInput(t, trial, 1, lastArrayAVRequest(t, session, key, fields)); err != nil {
			t.Fatal("canonical quota ingress/adapter/writer", name, err)
		}
	}
}

func lastArrayAVWrittenCounts(t *testing.T, record initialSensorRecord) []int16 {
	t.Helper()
	reader := newBubbleReader(record.Data)
	reader.bit()
	if !reader.bit() {
		return nil
	}
	fields, err := scanSelectedSchemaState(reader, 0x8080071e, -1, 0, true)
	if err != nil {
		t.Fatal(err)
	}
	if !fields[3].Present {
		return nil
	}
	return feedbackSquadCounts(t, record)
}

func TestLastArrayAVFiniteSourceCohortsAndEarnedOutdoorRelease(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial, source := lastArrayAVPrivate(t)
		primary, main := trial.sessions[1], trial.main
		trial.activity.startedAt = trial.origin
		primary.resourceJoinGeneration = main.resourceActivity.Generation
		main.resourceActivity.admit(primary.resourceJoinGeneration, primary.selectedCore.Join.ServiceToken, primary.selectedCore.Join.Identity.ConnectionIdentity)
		main.resourceActivity.prepare(primary.resourceJoinGeneration, primary.selectedCore.Join.ServiceToken)
		account, character, err := main.accountProjectionState(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		publishInitialMissionLevelForTest(t, main, account, character)
		main.lifetime, main.outbound = trial.ctx, make(chan outboundBatch, 8)
		if state := trial.activity.game.Snapshot().State; state["phase"] != "station" || state["arrayMusicEarned"] != true {
			t.Fatal("actual private admission omitted the registered station policy", state)
		}
		// Original16922/17715 constructor demand precedes every route monitor.
		// A later aggregate match must not hide an omitted initial cohort.
		for index, counts := range map[int][]int16{11: {2}, 12: {1, 1}, 18: {2}, 19: {1, 1}} {
			found := false
			for _, row := range trial.PopulationObservations() {
				if row.Key == (StorySensorKey{lastArrayRoom, 1, index}) && slices.Equal(lastArrayAVWrittenCounts(t, row.Record), counts) {
					found = true
				}
			}
			if !found {
				t.Fatal("private admission omitted constructor corridor cohort", index, counts)
			}
		}
		echo := int32(trial.activity.game.Snapshot().State["arrayMonitorRevision"].(float64))
		for _, monitor := range []string{"corridor-ambush", "outdoor", "guards", "station"} {
			lastArrayAVMonitor(t, trial, monitor, echo, 1)
		}
		lastArrayAVAssertWrittenActors(t, trial)
		for _, group := range []string{"sq_fallen_controlentrance01", "sq_fallen_controlentrance_guards"} {
			lastArrayAVClear(t, trial, group)
		}
		if trial.activity.game.Snapshot().State["phase"] != "terminal" {
			t.Fatal("optional living Shanks changed the original station gate")
		}
		deploy := laterEarthMoonRetailInput(t, source, "s0:c6:f18648:i1979:o292370")
		trial.Observe(t, 1, lastArrayAVPlayerBefore(t, source, deploy.FrameOrder))
		trial.Input(t, 1, deploy)
		if trial.activity.game.Snapshot().State["wave"] != float64(0) {
			t.Fatal("console released Hive before earned outdoor occupancy")
		}
		lastArrayAVMonitor(t, trial, "assault", echo, 1)
		if trial.activity.game.Snapshot().State["wave"] != float64(0) {
			t.Fatal("pre-tap monitor occurrence borrowed later eligibility")
		}
		echo = int32(trial.activity.game.Snapshot().State["arrayMonitorRevision"].(float64))
		lastArrayAVMonitor(t, trial, "assault", echo, 1)
		if trial.activity.game.Snapshot().State["wave"] != float64(1) {
			t.Fatal("fresh current occupancy failed to release the first Hive cohort")
		}
		for index, names := range [][]string{
			{"sq_hive_assault_thrall_first1", "sq_hive_assault_heavy01a"},
			{"sq_hive_assault_trooper02a", "sq_hive_assault_heavy02a"},
			{"sq_hive_assault_trooper03a", "sq_hive_assault_heavy03a"},
		} {
			if trial.activity.game.Snapshot().State["wave"] != float64(index+1) {
				t.Fatal("required wave order changed", index)
			}
			for _, name := range names {
				lastArrayAVClear(t, trial, name)
			}
		}
		if trial.activity.game.Snapshot().State["phase"] != "finish" {
			t.Fatal("optional living cohorts blocked the preserved final gate")
		}
		var fixture struct {
			Groups []struct {
				Index   int
				Name    string
				Desired []int16
			}
		}
		data, err := os.ReadFile("testdata/last-array-av-source.json")
		if err != nil || json.Unmarshal(data, &fixture) != nil || len(fixture.Groups) != 22 {
			t.Fatal("independent positive source population fixture", err)
		}
		for _, group := range fixture.Groups {
			found := false
			for _, row := range trial.PopulationObservations() {
				if row.Role == 1 && row.Key == (StorySensorKey{lastArrayRoom, 1, group.Index}) && row.Record.Bits > 2 &&
					slices.Equal(lastArrayAVWrittenCounts(t, row.Record), group.Desired) {
					found = true
				}
			}
			if !found {
				t.Fatal("actual writer omitted independent positive source demand", group.Name, group.Desired)
			}
		}
		var initial retailPresentationObservation
		for _, row := range trial.Observations() {
			if row.Key != lastArrayAVMusic || row.State.Marker != 0 {
				continue
			}
			if initial.Key != lastArrayAVMusic {
				initial = row
				continue
			}
			if row.State.StartTick != initial.State.StartTick || row.State.Source != initial.State.Source {
				t.Fatal("allowed-choice update replaced the retained activation", initial, row)
			}
			if row.State.StartTick < 0 || row.Header < uint32(row.State.StartTick) {
				t.Fatal("nonnegative native age violated", row)
			}
		}
		mark := trial.Mark()
		time.Sleep(time.Second)
		trial.Refresh(t, 1)
		if len(trial.Observations()[mark:]) == 0 {
			t.Fatal("actual refresh control was empty")
		}
		finish := lastArrayAVFinishInput(t, source, 19979)
		trial.Observe(t, 1, lastArrayAVPlayerBefore(t, source, finish.FrameOrder))
		trial.AdvanceTo(t, finish.TimestampUS)
		session, request := trial.request(t, 1, finish)
		_, err = runCinematicStoryOperation(t, main, func(ctx context.Context) error { return session.handleGeneratedStory(ctx, request) }, false)
		if err != nil {
			t.Fatal("original return approach/main award writer", err)
		}
		if trial.activity.game.Snapshot().State["phase"] != "mission_complete" {
			t.Fatal("original owned approach did not complete earned defense")
		}
		receipt, found, err := main.server.Store.ActivityAwardReceipt(t.Context(), trial.activity.id, "mission-complete", character.ID)
		if err != nil || !found || receipt.CompletedAtUnixMilli == 0 {
			t.Fatal("missing actual once-only award receipt", found, err)
		}
		mark = trial.Mark()
		trial.Input(t, 1, finish)
		trial.AssertNone(t, mark, StorySensorKey{lastArrayPresentation, 5, 17}, StorySensorKey{lastArrayPresentation, 5, 21})
		time.Sleep(29 * time.Second)
		_, err = runCinematicStoryOperation(t, main, func(context.Context) error { time.Sleep(2 * time.Second); return nil }, false)
		if err != nil || trial.activity.game.Snapshot().State["phase"] != "postgame" || !trial.activity.resultsDelivered {
			t.Fatal("actual30second Results delivery", err, trial.activity.game.Snapshot().State["phase"])
		}
		out, err := json.Marshal(map[string]any{"runtime_kind": "registered_private_native_monitor_and_quota_probes_actual_writers",
			"captured_positive_vectors_checked": len(fixture.Groups), "award_receipt_found": found, "results_delivered": trial.activity.resultsDelivered, "observations": trial.Observations(),
			"population_observations": trial.PopulationObservations(), "positive_demands": lastArrayAVPositiveDemands(t, trial), "final_state": trial.activity.game.Snapshot().State,
			"limits": []string{"Private admission cutoff has three earned Ghosts; this is not a full-mission native replay.",
				"Monitor challenge echoes and consumed-template quota reports are explicit canonical probes.",
				"Additional living groups do not become new mandatory gates; no cumulative pressure refill timer."}})
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("LAST_ARRAY_AV_PRIVATE_FLOW %s", out)
	})
}

func lastArrayAVTerminal(t *testing.T, trial *retailPresentationTrial) {
	t.Helper()
	echo, err := lastArrayMonitorRevision(trial.activity.game.Snapshot().State)
	if err != nil {
		t.Fatal(err)
	}
	lastArrayAVMonitor(t, trial, "station", echo, 1)
	for _, name := range []string{"sq_fallen_controlentrance01", "sq_fallen_controlentrance_guards"} {
		lastArrayAVClear(t, trial, name)
	}
	if trial.activity.game.Snapshot().State["phase"] != "terminal" {
		t.Fatal("earned station fixture did not enable console")
	}
}

func TestLastArrayAVOriginalPlayingBatchAndLandingAreSeparatedBy25Ticks(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		source := loadRetailPresentationSegment(t, "last-array-av-runtime.json", "last-array-av-full-flow")
		var ready, started retailPresentationInput
		for _, input := range source.OriginalInputs {
			if input.Kind != SAKind06 || input.ConnIndex != 6 || input.FrameOrder >= 11949 {
				continue
			}
			body := retailPresentationBytes(t, input.InnerHex, input.InnerSHA256, input.ID)
			update, err := DecodeStorySense(body[4:])
			if err != nil {
				t.Fatal(err)
			}
			for _, record := range update.Records {
				if record.PlayerState == nil || !record.PlayerState.Core.Ready() {
					continue
				}
				if !record.PlayerState.Core.Started() && ready.ID == "" {
					ready = input
				}
				if record.PlayerState.Core.Started() && started.ID == "" {
					started = input
				}
			}
		}
		if ready.ID == "" || started.ID == "" {
			t.Fatal("missing independent startup Ready/Started", ready.ID, started.ID)
		}
		trial := newRetailPresentationTrial(t, retailPresentationOptions{Kind: "last-array", Selection: lastArraySelection,
			Scenes: map[int]int32{1: 56}, Startup: true, OwnerCharacterKey: 0x2000000011f35ec8,
			CutoffState: map[string]any{"phase": "loading"}, OriginUS: ready.TimestampUS,
			CutoffEvidence: []string{ready.ID, "Existing reconstructed fresh insertion56; original Ready/Started report ordinal6, so canonical ordinal7 readiness is tested separately"}})
		initial := earthMoonRetailAnchors(t, source, 11949, lastArrayPresentation)
		landing := earthMoonRetailAnchors(t, source, 11999, lastArrayPresentation)
		if len(initial) != 3 || len(landing) != 1 || landing[0].Authority.StartTick-initial[0].Authority.StartTick != 25 {
			t.Fatal("independent Playing/landing contract changed")
		}
		scope := earthMoonRetailScope(t, source, lastArrayPresentation)
		mark := trial.Mark()
		trial.Input(t, 1, ready)
		trial.Input(t, 1, started)
		trial.AssertNone(t, mark, scope...)
		// The original source reports ordinal6. Fresh insertion56 is an older
		// reconstruction, so do not mutate those bytes or claim insertion parity.
		// Canonical native Ready/Started for the admitted ordinal7 isolates the
		// independently captured Playing batch and exact25tick interval.
		primary := trial.sessions[1]
		base := NewSelectedAccountRequest(primary.serviceToken, SAKind06, nil, 0)
		sequence := primary.selectedCore.Senses[primary.selectedCore.primaryPlayerSensorKey()].Sequence + 1
		if err := lastArrayAVInput(t, trial, 1, startupPlayerRequest(t, base, 7, sequence, true, false)); err != nil {
			t.Fatal(err)
		}
		trial.AssertNone(t, mark, scope...)
		mark = trial.Mark()
		if err := lastArrayAVInput(t, trial, 1, startupPlayerRequest(t, base, 7, sequence+1, true, true)); err != nil {
			t.Fatal(err)
		}
		trial.Assert(t, mark, scope, initial...)
		var playing retailPresentationObservation
		for _, row := range trial.Observations()[mark:] {
			if row.Key == initial[0].Resource.key(t) {
				playing = row
			}
		}
		pending := trial.activity.game.Snapshot().State["startupPresentation"].(map[string]any)
		due := time.UnixMilli(int64(pending["deadline"].(float64)))
		if int32(pending["targetTick"].(float64))-playing.State.StartTick != 25 {
			t.Fatal("scheduled native tick gap differs", pending, playing)
		}
		mark = trial.Mark()
		time.Sleep(time.Until(due) - time.Millisecond)
		synctest.Wait()
		trial.AssertNone(t, mark, scope...)
		time.Sleep(time.Millisecond)
		synctest.Wait()
		trial.Assert(t, mark, scope, landing...)
		for _, row := range trial.Observations()[mark:] {
			if row.Key == landing[0].Resource.key(t) && row.State.StartTick-playing.State.StartTick != 25 {
				t.Fatal("actual wire lost25tick interval", playing, row)
			}
		}
		mark = trial.Mark()
		if err := lastArrayAVInput(t, trial, 1, startupPlayerRequest(t, base, 7, sequence+1, true, true)); err != nil {
			t.Fatal(err)
		}
		trial.AssertNone(t, mark, scope...)
		t.Logf("LAST_ARRAY_STARTUP ready=%s started=%s initial=%d landing=%d", ready.ID, started.ID, initial[0].Authority.StartTick, landing[0].Authority.StartTick)
	})
}

func TestLastArrayAVMonitorRequiresPublishedCurrentOccurrenceAndRetriesOrderedOutput(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial, source := lastArrayAVPrivate(t)
		echo, _ := lastArrayMonitorRevision(trial.activity.game.Snapshot().State)
		for _, bad := range []struct {
			name        string
			echo, count int32
		}{{"cold", 0, 1}, {"empty", echo, 0}, {"foreign", echo + 1, 1}, {"negative", echo, -1}} {
			lastArrayAVMonitor(t, trial, "station", bad.echo, bad.count)
			if trial.activity.game.Snapshot().State["stationReleased"] == true {
				t.Fatal("unearned monitor changed defense")
			}
		}
		lastArrayAVTerminal(t, trial)
		deploy := laterEarthMoonRetailInput(t, source, "s0:c6:f18648:i1979:o292370")
		trial.Observe(t, 1, lastArrayAVPlayerBefore(t, source, deploy.FrameOrder))
		trial.AdvanceTo(t, deploy.TimestampUS)
		primary, request := trial.request(t, 1, deploy)
		trial.connections[1].fail.Store(true)
		trial.activity.mu.Lock()
		err := trial.activity.input(trial.ctx, primary, request)
		trial.activity.mu.Unlock()
		if err == nil || len(trial.activity.storyPending) == 0 {
			t.Fatal("withheld console projection was not a real failed write", err)
		}
		current, _ := lastArrayMonitorRevision(trial.activity.game.Snapshot().State)
		if current == echo {
			t.Fatal("console did not rearm outdoor occupancy")
		}
		probe := lastArrayAVMonitorRequest(t, trial, "assault", current, 2)
		// Native sensing can be admitted while the original output is pending;
		// the monitor producer must still reject its uncommitted challenge.
		_ = lastArrayAVInput(t, trial, 1, probe)
		if trial.activity.game.Snapshot().State["wave"] != float64(0) {
			t.Fatal("prepared monitor authority was treated as written")
		}
		trial.connections[1].fail.Store(false)
		trial.activity.mu.Lock()
		err = trial.activity.drain(trial.ctx)
		trial.activity.mu.Unlock()
		if err != nil {
			t.Fatal("frozen console retry", err)
		}
		lastArrayAVMonitor(t, trial, "assault", echo, 2)
		if trial.activity.game.Snapshot().State["wave"] != float64(0) {
			t.Fatal("old occurrence borrowed new console eligibility")
		}
		mark := trial.PopulationMark()
		trial.connections[1].fail.Store(true)
		probe = lastArrayAVMonitorRequest(t, trial, "assault", current, 2)
		err = lastArrayAVInput(t, trial, 1, probe)
		if err == nil || len(trial.activity.storyPending) == 0 {
			t.Fatal("control did not withhold first Hive cohort", err)
		}
		if trial.PopulationMark() != mark {
			t.Fatal("failed actual writer recorded a population")
		}
		key := StorySensorKey{lastArrayRoom, 1, 43}
		prepared := primary.selectedCore.MissionAuthority[lastArrayAVMusic].(SequenceSensorState)
		trial.connections[1].fail.Store(false)
		trial.activity.mu.Lock()
		err = trial.activity.drain(trial.ctx)
		trial.activity.mu.Unlock()
		if err != nil {
			t.Fatal(err)
		}
		published := trial.activity.publishedStrikeCaptureAuthority(primary, primary.selectedCore, key).(SquadSensorState)
		writtenMusic := trial.activity.publishedStrikeCaptureAuthority(primary, primary.selectedCore, lastArrayAVMusic).(SequenceSensorState)
		if published.Generation == nil || *published.Generation == 0 || prepared.StartTick != writtenMusic.StartTick || !slices.Equal(prepared.Arguments, writtenMusic.Arguments) {
			t.Fatal("ordered retry changed retained music or omitted first allocation", prepared, writtenMusic, published)
		}
		writes := 0
		for _, row := range trial.PopulationObservations()[mark:] {
			if row.Key == key && slices.Equal(lastArrayAVWrittenCounts(t, row.Record), []int16{3}) {
				writes++
			}
		}
		if writes != 1 {
			t.Fatal("ordered retry did not write exactly one first cohort", writes)
		}
		if trial.activity.game.Snapshot().State["wave"] != float64(1) {
			t.Fatal("already-outside cooperative count2 did not release one wave")
		}
		before := trial.PopulationMark()
		if err := lastArrayAVInput(t, trial, 1, probe); err != nil {
			t.Fatal(err)
		}
		lastArrayAVMonitor(t, trial, "assault", current, 2)
		if trial.PopulationMark() != before {
			t.Fatal("duplicate occupancy multiplied or refilled the cohort")
		}
	})
}

func lastArrayAVLiveMusic(t *testing.T, trial *retailPresentationTrial) retailPresentationObservation {
	t.Helper()
	var found retailPresentationObservation
	for _, row := range trial.Observations() {
		if row.Key == lastArrayAVMusic && row.State.Marker == 0 {
			found = row
		}
	}
	if found.Key != lastArrayAVMusic {
		t.Fatal("missing real live music publication")
	}
	return found
}

func TestLastArrayAVPendingCancellationAndAcceptedRetryKeepDistinctMusicLifetimes(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial, _ := lastArrayAVPrivate(t)
		before := lastArrayAVLiveMusic(t, trial)
		target := map[string]any{"scene": "array", "phase": "station", "index": 72, "epoch": 1}
		mark := trial.Mark()
		trial.Dispatch(t, game.Event{ID: "last-array-av/pending", Type: "combat.report", Data: map[string]any{"kind": "death", "solo": true, "checkpointWipe": true, "checkpointTarget": target}})
		if trial.activity.game.Snapshot().State["interrupted"] != true {
			t.Fatal("pending wipe was not admitted")
		}
		trial.AssertNone(t, mark, lastArrayAVMusic)
		trial.Dispatch(t, game.Event{ID: "last-array-av/stale-cancel", Type: "player.respawned", Data: map[string]any{"scene": "array", "epoch": 0, "checkpointCancelled": true}})
		if trial.activity.game.Snapshot().State["interrupted"] != true {
			t.Fatal("stale cancellation resumed music")
		}
		time.Sleep(time.Second)
		trial.Dispatch(t, game.Event{ID: "last-array-av/cancel", Type: "player.respawned", Data: map[string]any{"scene": "array", "epoch": 1, "checkpointCancelled": true}})
		if trial.activity.game.Snapshot().State["interrupted"] != false {
			t.Fatal("matching cancellation did not resume")
		}
		trial.Refresh(t, 1)
		for _, row := range trial.Observations()[mark:] {
			if row.Key == lastArrayAVMusic {
				if row.State.Marker != 0 {
					t.Fatal("cancellable wipe retired live selection", row)
				}
				assertRetailPresentationRetainedAge(t, before, row)
			}
		}
		mark = trial.Mark()
		trial.Dispatch(t, game.Event{ID: "last-array-av/accepted", Type: "combat.report", Data: map[string]any{"kind": "death", "solo": true, "checkpointWipe": true, "checkpointTarget": target}})
		time.Sleep(time.Second)
		trial.Dispatch(t, game.Event{ID: "last-array-av/retry", Type: "strike.checkpoint.retry", Data: map[string]any{"scene": "array", "epoch": 2}})
		stopped, resumed := false, false
		for _, row := range trial.Observations()[mark:] {
			if row.Key == lastArrayAVMusic {
				if row.State.Marker == SequenceStoppedMarker {
					stopped = true
				}
				if row.State.Marker == 0 {
					resumed = true
					if row.State.StartTick <= before.State.StartTick {
						t.Fatal("committed retry borrowed retired activation age", before, row)
					}
				}
			}
		}
		if !stopped || !resumed {
			t.Fatal("actual retry did not retire then restore selection", stopped, resumed)
		}
	})
}

func TestLastArrayAVActualPrimaryReplacementRestoresOptionalCohortWithoutRefillOrMusicRestart(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial, _ := lastArrayAVPrivate(t)
		echo, _ := lastArrayMonitorRevision(trial.activity.game.Snapshot().State)
		lastArrayAVMonitor(t, trial, "outdoor", echo, 1)
		lastArrayAVMonitor(t, trial, "corridor-ambush", echo, 1)
		lastArrayAVMonitor(t, trial, "guards", echo, 1)
		actorGenerations := lastArrayAVAssertWrittenActors(t, trial)
		lastArrayAVClear(t, trial, "sq_fallen_landing01")
		old := trial.sessions[1]
		liveKey := StorySensorKey{lastArrayRoom, 1, 24}
		before := trial.activity.publishedStrikeCaptureAuthority(old, old.selectedCore, liveKey).(SquadSensorState)
		music := lastArrayAVLiveMusic(t, trial)
		priorClock := old.restorationWire().sensorClock()
		old.closed.Store(true)
		replacement, _ := admitGeneratedMissionForTest(t, trial.main, "last-array-av/new-primary", lastArraySelection)
		if err := replacement.attachGeneratedMission("last-array"); err != nil {
			t.Fatal(err)
		}
		if replacement.selectedCore == old.selectedCore || !replacement.selectedCore.ResumedMission || trial.activity.sockets[0] != replacement {
			t.Fatal("did not exercise actual new-primary admission")
		}
		scene, err := destinationPackageScene("last-array", 72)
		if err != nil {
			t.Fatal(err)
		}
		if err := trial.activity.policy.Mission.InitializeScene(replacement.selectedCore, scene); err != nil {
			t.Fatal(err)
		}
		replacement.selectedCore.Published, replacement.selectedCore.ClientSceneInitialized = true, true
		replacement.restorationWire().current = &bubbleReference{Index: 72}
		clock := replacement.restorationWire().sensorClock()
		if clock.Sequence < priorClock.Sequence || clock.Frame < priorClock.Frame {
			t.Fatal("actual admission lost publication clock", priorClock, clock)
		}
		admitStrikePresentationSceneForTest(t, replacement)
		replacement.restorationWire().restoreSensorClock(clock)
		replacement.conn = &storyPartialWriteConn{}
		replacement.cryptoReady, replacement.crypto = true, newSessionCryptoFromPlaintext(sessionPlaintext())
		trial.sessions[1] = replacement
		replacement.lifetime = trial.ctx
		replacement.outbound = make(chan outboundBatch, 8)
		mark := trial.Mark()
		time.Sleep(time.Second)
		trial.Refresh(t, 1)
		found := false
		for _, row := range trial.Observations()[mark:] {
			if row.Key == lastArrayAVMusic {
				found = true
				assertRetailPresentationRetainedAge(t, music, row)
				if row.Header < uint32(row.State.StartTick) {
					t.Fatal("negative native age after replacement", row)
				}
			}
		}
		if !found {
			t.Fatal("actual refresh omitted earned music")
		}
		// Fresh admitted sensing drives the reopened VM's scene-ready path;
		// this restores earned finite cohorts rather than starting a new entry.
		request := lastArrayAVMonitorRequest(t, trial, "outdoor", 0, 0)
		written, err := runCinematicStoryOperation(t, replacement, func(context.Context) error {
			return lastArrayAVInput(t, trial, 1, request)
		}, false)
		if err != nil {
			t.Fatal("actual new-primary readmission writer", err)
		}
		for _, batch := range written {
			if err := trial.record(1, batch.messages); err != nil {
				t.Fatal(err)
			}
		}
		after := trial.activity.publishedStrikeCaptureAuthority(replacement, replacement.selectedCore, liveKey).(SquadSensorState)
		if before.Generation == nil || after.Generation == nil || *before.Generation != *after.Generation || *before.SpawnSeed != *after.SpawnSeed || !slices.Equal(*before.DesiredMemberCounts, *after.DesiredMemberCounts) {
			t.Fatal("restoration refilled or replaced living optional cohort", before, after)
		}
		cleared := trial.activity.publishedStrikeCaptureAuthority(replacement, replacement.selectedCore, StorySensorKey{lastArrayRoom, 1, 22}).(SquadSensorState)
		if cleared.DesiredMemberCounts == nil || !slices.Equal(*cleared.DesiredMemberCounts, []int16{0, 0}) {
			t.Fatal("reconnect replenished cleared finite cohort", cleared)
		}
		if restored := lastArrayAVAssertWrittenActors(t, trial); !maps.Equal(actorGenerations, restored) {
			t.Fatal("replacement reallocated earned fixed actors", actorGenerations, restored)
		}
		t.Logf("LAST_ARRAY_REPLACEMENT %s", fmt.Sprint(clock.Sequence, "→", replacement.restorationWire().sensorClock().Sequence))
	})
}

func lastArrayAVFinishInput(t *testing.T, source retailPresentationSegment, frame int) retailPresentationInput {
	t.Helper()
	for _, input := range source.OriginalInputs {
		if input.FrameOrder != frame || input.Kind != SAIncident || input.ConnIndex != 6 {
			continue
		}
		body := retailPresentationBytes(t, input.InnerHex, input.InnerSHA256, input.ID)
		incident, err := DecodeStoryIncident(body[4:])
		if err != nil {
			t.Fatal(err)
		}
		_, key, err := DecodeSensorIncident2665(incident)
		if err == nil && key == (StorySensorKey{lastArrayMission, 29, 23}) {
			return input
		}
	}
	t.Fatal("missing independently captured owned return approach", frame)
	return retailPresentationInput{}
}

func TestLastArrayAVOriginalLunarRouteTriggerPublishesIdentifiedSpeechOnce(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		source := loadRetailPresentationSegment(t, "last-array-av-runtime.json", "last-array-av-full-flow")
		trigger := earthMoonRetailInput(t, source, 16032, SAIncident)
		player := lastArrayAVPlayerBefore(t, source, trigger.FrameOrder)
		body := retailPresentationBytes(t, trigger.InnerHex, trigger.InnerSHA256, trigger.ID)
		incident, err := DecodeStoryIncident(body[4:])
		if err != nil {
			t.Fatal(err)
		}
		owner, _, err := DecodeSensorIncident2665(incident)
		if err != nil {
			t.Fatal(err)
		}
		trial := newRetailPresentationTrial(t, retailPresentationOptions{Kind: "last-array", Selection: lastArraySelection, Scenes: map[int]int32{1: 64}, OwnerCharacterKey: owner,
			CutoffState: map[string]any{"phase": "reach_ghosts"}, CutoffEvidence: []string{player.ID, "Declared earned Lunar-upper admission; no Skywatch recovery or private progress seeded"}, OriginUS: player.TimestampUS})
		trial.Input(t, 1, player)
		mark := trial.Mark()
		trial.Input(t, 1, trigger)
		key := StorySensorKey{lastArrayPresentation, 5, 2}
		var expected retailPresentationAnchor
		for _, anchor := range earthMoonRetailAnchors(t, source, 15992, lastArrayPresentation) {
			if anchor.Resource.key(t) == key {
				expected = anchor
			}
		}
		if expected.ID == "" {
			t.Fatal("missing original identified speech2")
		}
		// This earned source route trigger follows original15992. It is an
		// explicitly later best-effort producer, not captured causal identity.

		trial.Assert(t, mark, []StorySensorKey{key}, expected)
		mark = trial.Mark()
		trial.Input(t, 1, trigger)
		trial.AssertNone(t, mark, key)
	})
}

func lastArrayAVPositiveDemands(t *testing.T, trial *retailPresentationTrial) map[string][][]int16 {
	t.Helper()
	result := map[string][][]int16{}
	for _, row := range trial.PopulationObservations() {
		if row.Role != 1 || row.Key.Key != lastArrayRoom || row.Key.Variant != 1 {
			continue
		}
		counts := lastArrayAVWrittenCounts(t, row.Record)
		if !slices.ContainsFunc(counts, func(count int16) bool { return count > 0 }) {
			continue
		}
		key := fmt.Sprintf("%08x:1:%d", row.Key.Key, row.Key.Index)
		if !slices.ContainsFunc(result[key], func(prior []int16) bool { return slices.Equal(prior, counts) }) {
			result[key] = append(result[key], counts)
		}
	}
	return result
}
