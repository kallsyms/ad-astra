package bap

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// This nonasserting AV route is also run against intake source. Native-shaped
// inputs use actual registered selection, admitted player and published quota;
// their synthetic consumption is not represented as recorded retail combat.
type silentFangAVTrial struct {
	t        *testing.T
	serving  *retailPresentationTrial
	sequence uint32
	commands []game.Command
}

func newSilentFangAVTrial(t *testing.T) *silentFangAVTrial {
	t.Helper()
	serving := newRetailPresentationTrial(t, retailPresentationOptions{Kind: "the-silent-fang", Selection: silentFangSelection, Scenes: map[int]int32{1: 96}})
	trial := &silentFangAVTrial{t: t, serving: serving}
	serving.activity.startedAt = serving.origin // Admitted launch clock; no video registration.
	// Declare preceding selected-resource service preparation, using the
	// shared completion fixture. This is not an original C03 replay.
	prepareMissionResourcesForTest(t, serving.main, serving.sessions[1], "the-silent-fang")
	account, character, err := serving.main.accountProjectionState(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	publishInitialMissionLevelForTest(t, serving.main, account, character)
	serving.main.outbound = make(chan outboundBatch, 8)
	startTriggerAdmissionWriter(t, serving.main)
	if serving.activity.selection != silentFangSelection || serving.activity.game.Snapshot().ActivityHash != silentFangSelection.ActivityHash {
		t.Fatal("registered runtime lost admitted activity identity")
	}
	trial.send("activity.ready", nil)
	trial.scene("divide", 96)
	return trial
}

func (trial *silentFangAVTrial) send(kind string, fields map[string]any) {
	trial.t.Helper()
	trial.sequence++
	state := trial.serving.activity.game.Snapshot().State
	data := map[string]any{"scene": state["scene"], "epoch": state["sceneEpoch"], "observationEpoch": state["observationEpoch"], "sequence": trial.sequence, "atUnixMilli": time.Now().UnixMilli()}
	for k, v := range fields {
		data[k] = v
	}
	if err := trial.serving.activity.game.Dispatch(trial.serving.ctx, game.Event{ID: fmt.Sprintf("fang-av/%d", trial.sequence), Type: kind, Data: data}); err != nil {
		trial.t.Fatal(err)
	}
	trial.drain()
}

func (trial *silentFangAVTrial) drain() {
	trial.t.Helper()
	activity := trial.serving.activity
	activity.mu.Lock()
	defer activity.mu.Unlock()
	trial.commands = append(trial.commands, activity.game.Snapshot().Pending...)
	if err := activity.drain(trial.serving.ctx); err != nil {
		trial.t.Fatal("production activity delivery/projector/actual selected writer", err)
	}
	activity.cancelMissionDeadline()
}

func (trial *silentFangAVTrial) scene(name string, index int32) {
	trial.t.Helper()
	session := trial.serving.sessions[1]
	wire := session.restorationWire()
	wire.current = &bubbleReference{Index: index, Ordinal: index, Hash: EmptyDefinitionHash}
	if _, err := session.selectedCore.buildDestinationSensorSnapshot(index, true, true); err != nil {
		trial.t.Fatal(err)
	}
	clock := wire.sensorClock()
	admitStrikePresentationSceneForTest(trial.t, session)
	wire.restoreSensorClock(clock)
	trial.send("strike.scene.ready", map[string]any{"id": name})
}

func (trial *silentFangAVTrial) input(request SelectedAccountRequest) {
	trial.t.Helper()
	session := trial.serving.sessions[1]
	if request.Kind == SAKind06 {
		if _, err := session.destinationCoreSensorFeedback(request); err != nil {
			trial.t.Fatal("native C06 feedback", err)
		}
	}
	a := trial.serving.activity
	a.mu.Lock()
	err := a.input(trial.serving.ctx, session, request)
	// Keep the final countdown wake-up deterministic. Its registered event
	// is dispatched explicitly by the same before/after route below.
	a.cancelMissionDeadline()
	a.mu.Unlock()
	if err != nil {
		trial.t.Fatal("whole native input admission/drain", err)
	}
}

func (trial *silentFangAVTrial) trigger(name string) {
	trial.t.Helper()
	index, registry, sourceName := int32(24), silentFangMission, "phase_breach.cliff_trigger_volume_objective._player_trigger"
	if name == "highway" {
		index, sourceName = 112, "phase_highway.cliff_trigger_volume_objective._player_trigger"
	} else if name != "breach" {
		trial.t.Fatal("unknown source trigger", name)
	}
	scene, err := destinationPackageScene("the-silent-fang", index)
	if err != nil {
		trial.t.Fatal(err)
	}
	sensor, err := scene.sensorNamed(fmt.Sprintf("%08x", registry), sourceName, 29)
	if err != nil {
		trial.t.Fatal(err)
	}
	trial.sequence++
	trial.input(gateLordOptionalTriggerRequest(trial.t, trial.serving.sessions[1], StorySensorKey{registry, 29, sensor.Index}, trial.sequence+1000))
}

func (trial *silentFangAVTrial) cohort(id string) {
	trial.t.Helper()
	for _, plan := range silentFangEncounters {
		if plan.ID != id {
			continue
		}
		scene, err := destinationPackageScene("the-silent-fang", plan.MapBubble*8)
		if err != nil {
			trial.t.Fatal(err)
		}
		for _, group := range plan.Groups {
			sensor, err := scene.sensorNamed(fmt.Sprintf("%08x", plan.Registry), group.Name, 1)
			if err != nil {
				trial.t.Fatal(err)
			}
			key := StorySensorKey{plan.Registry, 1, sensor.Index}
			authority, ok := trial.serving.sessions[1].selectedCore.MissionAuthority[key].(SquadSensorState)
			if !ok || authority.Generation == nil || *authority.Generation == 0 || authority.DesiredMemberCounts == nil {
				trial.t.Fatal("native quota lacks published allocation", key, authority)
			}
			consumed := make([]int32, len(*authority.DesiredMemberCounts))
			for i, count := range *authority.DesiredMemberCounts {
				consumed[i] = int32(count)
			}
			trial.sequence++
			session := trial.serving.sessions[1]
			body := queensRansomHydraQuotaRequest(trial.t, key, *authority.Generation, trial.sequence+2000, consumed)
			writeMSBUintBits(body, 0, 10, uint64(session.restorationWire().sensorEpoch)<<1)
			trial.input(NewSelectedAccountRequest(session.serviceToken, SAKind06, body, 0))
		}
		return
	}
	trial.t.Fatal("unknown authored cohort", id)
}

func TestSilentFangAVExportWithoutPresentationAssertions(t *testing.T) {
	for _, internalDrain := range []bool{false, true} {
		name := "helper-observed"
		if internalDrain {
			name = "production-drain-before-helper"
		}
		t.Run(name, func(t *testing.T) { silentFangAVExport(t, internalDrain) })
	}
}

func silentFangAVExport(t *testing.T, internalDrain bool) {
	synctest.Test(t, func(t *testing.T) {
		trial := newSilentFangAVTrial(t)
		trial.scene("breach", 24)
		trial.cohort("breach")
		trial.trigger("breach")
		if trial.serving.activity.game.Snapshot().State["breachReached"] != true {
			t.Fatal("native admitted Breach C12 did not earn travel")
		}
		trial.scene("highway", 112)
		trial.trigger("highway")
		if trial.serving.activity.game.Snapshot().State["highwayReached"] != true {
			t.Fatal("distinct native Highway C12 did not earn captain")
		}
		for _, id := range []string{"captain", "wave-1", "wave-2", "wave-3"} {
			trial.cohort(id)
		}
		if trial.serving.activity.game.Snapshot().State["completed"] != true || !trial.serving.main.resourceActivity.Activity.Activated {
			t.Fatal("full native-shaped quota route did not complete")
		}
		_, character, err := trial.serving.main.accountProjectionState(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		receipt, found, err := trial.serving.main.server.Store.ActivityAwardReceipt(t.Context(), trial.serving.activity.id, "mission-complete", character.ID)
		if err != nil || !found || receipt.ActivityHash != silentFangSelection.ActivityHash || len(receipt.Items) != 0 ||
			len(receipt.CompletedHistory) != 1 || receipt.CompletedHistory[0] != 149 {
			t.Fatal("actual native quota completion lost ordinary no-item/history reward", receipt, found, err)
		}
		trial.cohort("wave-3") // Repeated fresh reports cannot earn another award.
		var awards int
		if err := trial.serving.main.server.Store.DB().QueryRowContext(t.Context(), "SELECT count(*) FROM activity_awards WHERE instance_id=? AND event_id='mission-complete'", trial.serving.activity.id).Scan(&awards); err != nil || awards != 1 {
			t.Fatal("native duplicate reports changed once-only completion receipt", awards, err)
		}
		time.Sleep(30 * time.Second)
		if internalDrain {
			// The production deadline/input path can drain before the helper
			// samples Pending. Exercise that ordering without a timing race.
			activity := trial.serving.activity
			activity.mu.Lock()
			err := activity.game.Dispatch(trial.serving.ctx, game.Event{
				ID: "fang-av/internal-results", Type: "mission.countdown.elapsed",
			})
			if err == nil {
				err = activity.drain(trial.serving.ctx)
			}
			activity.cancelMissionDeadline()
			activity.mu.Unlock()
			if err != nil {
				t.Fatal("production Results drain before helper", err)
			}
			trial.drain()
		} else {
			trial.send("mission.countdown.elapsed", nil)
		}
		counts := map[string]int{}
		for _, c := range trial.commands {
			counts[c.Type]++
		}
		if internalDrain && counts["activity.results"] != 0 {
			t.Fatal("internal drain did not demonstrate the helper's incomplete observation", counts)
		}
		life := assertSilentFangResultsDelivered(t, trial)
		wire, err := life.record(true)
		if err != nil {
			t.Fatal(err)
		}
		decoded, err := readActivityLifetimeRecord(wire)
		if err != nil || decoded.Phase != ActivityLifetimeResults {
			t.Fatal("serialized Results lifetime", decoded, err)
		}
		directory := os.Getenv("D1_FANG_AV_EXPORT_DIR")
		if directory == "" || internalDrain {
			return
		}
		if err := os.MkdirAll(directory, 0755); err != nil {
			t.Fatal(err)
		}
		var emissions []map[string]any
		for _, row := range trial.serving.Observations() {
			if !row.Refresh {
				emissions = append(emissions, map[string]any{"controller_key": fmt.Sprintf("%08x:5:%d", row.Key.Key, row.Key.Index), "marker": row.State.Marker, "arguments": row.State.Arguments, "time_us": row.At.Microseconds(), "header": row.Header})
			}
		}
		for name, value := range map[string]any{"runtime": map[string]any{"runtime_kind": "offline_contract_driver", "presentation_emissions": emissions, "gameplay_checks": map[string]bool{"native_breach_trigger": true, "native_highway_trigger": true, "native_quota_route_completed": true, "actual_award_once": true, "results_once": true}, "limits": []string{"Actual registered JavaScript/adapters/projector/selected writer; constructed native C12 triggers and C06 finite cumulative quota reports. These are not real attacks or a retail capture replay.", "Production activity drain executes completion/reward and Results projection after declared shared service/launch prerequisites. No original C03 or physical-attack claim; separate DB tests establish active quest eligibility.", "Virtual time is not registered to video or audible activation."}}, "commands": trial.commands} {
			b, err := json.MarshalIndent(value, "", "  ")
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(directory+"/"+name+".json", append(b, '\n'), 0644); err != nil {
				t.Fatal(err)
			}
		}
	})
}

// A pending-snapshot observer can miss an already delivered command. Correlate
// the whole-write receipt with the runtime's durable delivered event instead.
func assertSilentFangResultsDelivered(t *testing.T, trial *silentFangAVTrial) ActivityLifetimeState {
	t.Helper()
	activity := trial.serving.activity
	activity.mu.Lock()
	snapshot := activity.game.Snapshot()
	var resultIDs []string
	for id, written := range activity.storyApplied {
		if written && strings.HasPrefix(id, "results.present/") {
			resultIDs = append(resultIDs, id)
		}
	}
	primary := trial.serving.sessions[1]
	primary.mu.Lock()
	life, found := primary.selectedCore.MissionAuthority[primary.selectedCore.lifetimeSensorKey()].(ActivityLifetimeState)
	primary.mu.Unlock()
	activity.mu.Unlock()
	if snapshot.State["phase"] != "postgame" || len(snapshot.Pending) != 0 ||
		len(resultIDs) != 1 || !found || life.Phase != ActivityLifetimeResults {
		t.Fatal("Results phase, pending commands, whole-write receipt or lifetime mismatch", snapshot.State["phase"], len(snapshot.Pending), resultIDs, found, life)
	}
	parts := strings.SplitN(resultIDs[0], "/", 3)
	if len(parts) != 3 {
		t.Fatal("malformed whole-write Results identity", resultIDs[0])
	}
	commandID := parts[2]
	rows, err := trial.serving.main.server.Store.DB().QueryContext(t.Context(), "SELECT event_json FROM game_events WHERE instance_id=?", activity.id)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	delivered := 0
	for rows.Next() {
		var raw string
		var event game.Event
		if err := rows.Scan(&raw); err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal([]byte(raw), &event); err != nil {
			t.Fatal(err)
		}
		if event.Type == "command.delivered" && event.ID == commandID {
			delivered++
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if delivered != 1 {
		t.Fatal("whole-written Results command lacks exactly one durable delivered event", commandID, delivered)
	}
	return life
}
