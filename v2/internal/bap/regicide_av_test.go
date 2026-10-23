package bap

import (
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"testing"
	"testing/synctest"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// This serving driver is also run unchanged against intake source. C06 inputs
// are constructed schema continuations. The C12 layout is independently captured
// ordinary combat, rebound at the source victim/map/serial words and decoded
// again. Neither is represented as captured Regicide combat or video time.
type regicideAVTrial struct {
	t        *testing.T
	serving  *retailPresentationTrial
	sequence uint32
	terminal []byte
	commands []game.Command
}

func newRegicideAVTrial(t *testing.T) *regicideAVTrial {
	t.Helper()
	fixture := loadDarkbladeTerminalFixture(t)
	terminal, err := hex.DecodeString(fixture.Frames[5].RequestBodyHex)
	if err != nil {
		t.Fatal(err)
	}
	incident, err := DecodeStoryIncident(terminal)
	if err != nil {
		t.Fatal(err)
	}
	report, err := DecodeCombatIncident(incident)
	if err != nil {
		t.Fatal(err)
	}
	serving := newRetailPresentationTrial(t, retailPresentationOptions{Kind: "regicide", Selection: regicideSelection,
		Scenes: map[int]int32{1: 8}, OwnerCharacterKey: report.Context.Header.Subject.Key})
	serving.sessions[1].lifetime = serving.ctx
	trial := &regicideAVTrial{t: t, serving: serving, terminal: terminal}
	serving.activity.startedAt = serving.origin
	prepareMissionResourcesForTest(t, serving.main, serving.sessions[1], "regicide")
	account, character, err := serving.main.accountProjectionState(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	publishInitialMissionLevelForTest(t, serving.main, account, character)
	serving.main.outbound = make(chan outboundBatch, 8)
	startTriggerAdmissionWriter(t, serving.main)
	if serving.activity.selection != regicideSelection || serving.activity.game.Snapshot().ActivityHash != regicideSelection.ActivityHash {
		t.Fatal("registered selected identity was not retained")
	}
	trial.send("activity.ready", nil)
	trial.scene("hull", 8)
	return trial
}

func (trial *regicideAVTrial) send(kind string, fields map[string]any) {
	trial.t.Helper()
	trial.sequence++
	state := trial.serving.activity.game.Snapshot().State
	data := map[string]any{"scene": state["scene"], "epoch": state["sceneEpoch"],
		"observationEpoch": state["observationEpoch"], "sequence": trial.sequence}
	for key, value := range fields {
		data[key] = value
	}
	if err := trial.serving.activity.game.Dispatch(trial.serving.ctx, game.Event{
		ID: fmt.Sprintf("regicide-av/%d", trial.sequence), Type: kind, Data: data}); err != nil {
		trial.t.Fatal(err)
	}
	trial.drain()
}

func (trial *regicideAVTrial) drain() {
	trial.t.Helper()
	a := trial.serving.activity
	trial.commands = append(trial.commands, a.game.Snapshot().Pending...)
	if err := a.drain(trial.serving.ctx); err != nil &&
		!(errors.Is(err, errStoryStreamPending) && a.game.Snapshot().State["phase"] == "outro") {
		trial.t.Fatal("actual registered projector/writer", err)
	}
	a.cancelMissionDeadline()
}

func (trial *regicideAVTrial) scene(name string, index int32) {
	trial.t.Helper()
	session := trial.serving.sessions[1]
	if session.selectedCore.Load.GoalPhase != 0 {
		goal := session.selectedCore.Load.Goal
		if goal.Index != index {
			trial.t.Fatal("route attempted a scene other than the requested source portal destination", goal, index)
		}
		// Portal loads must cross the real Current/Started/load acknowledgements;
		// writing a new fixture Current alone leaves the primary unadmitted.
		trial.admitLoad(goal)
	}
	wire := session.restorationWire()
	wire.current = &bubbleReference{Index: index, Ordinal: index, Hash: EmptyDefinitionHash}
	if _, err := session.selectedCore.buildDestinationSensorSnapshot(index, true, true); err != nil {
		trial.t.Fatal(err)
	}
	clock := wire.sensorClock()
	if !session.selectedCore.Published || !session.selectedCore.ClientSceneInitialized || session.selectedCore.PendingMissionSceneLoad != nil || session.selectedCore.Publication.loadPending() {
		trial.t.Fatalf("route %s lacks completed scene publication: published=%v initialized=%v pending=%+v load=%+v script=%v", name,
			session.selectedCore.Published, session.selectedCore.ClientSceneInitialized, session.selectedCore.PendingMissionSceneLoad,
			session.selectedCore.Load, trial.serving.activity.game.Snapshot().State)
	}
	admitStrikePresentationSceneForTest(trial.t, session)
	wire.restoreSensorClock(clock)
	trial.send("strike.scene.ready", map[string]any{"id": name})
}

func (trial *regicideAVTrial) selected(request SelectedAccountRequest) {
	trial.t.Helper()
	session := trial.serving.sessions[1]
	if err := session.handleSelectedAccount(trial.serving.ctx, Plaintext{Payload: request.Marshal()}); err != nil && !errors.Is(err, errStoryStreamPending) {
		trial.t.Fatal("actual selected-account lifecycle", err)
	}
	if err := session.flushSelectedAccountPublication(trial.serving.ctx, session.selectedCore); err != nil {
		trial.t.Fatal("actual selected-account publication", err)
	}
}

func (trial *regicideAVTrial) admitLoad(target WorldLoadReference) {
	trial.t.Helper()
	join := SelectedAccountRequest{ServiceToken: trial.serving.sessions[1].serviceToken}
	trial.selected(movieCurrentRequest(join, target.Index, target.Hash))
	trial.selected(startupPlayerRequest(trial.t, join, target.Index>>3, 1, true, true))
	trial.selected(startupLoadRequest(join, 3, target))
	trial.selected(startupLoadRequest(join, 0, target))
	trial.drain()
}

func (trial *regicideAVTrial) input(request SelectedAccountRequest) {
	trial.t.Helper()
	session := trial.serving.sessions[1]
	if request.Kind == SAKind06 {
		if _, err := session.destinationCoreSensorFeedback(request); err != nil {
			trial.t.Fatal("accepted native C06", err)
		}
	}
	a := trial.serving.activity
	a.mu.Lock()
	err := a.input(trial.serving.ctx, session, request)
	a.mu.Unlock()
	if err != nil && !(errors.Is(err, errStoryStreamPending) && a.game.Snapshot().State["phase"] == "outro") {
		trial.t.Fatal("actual client input adapter", err)
	}
	a.cancelMissionDeadline()
}

func (trial *regicideAVTrial) c06(body []byte) {
	trial.t.Helper()
	session := trial.serving.sessions[1]
	writeMSBUintBits(body, 0, 10, uint64(session.restorationWire().sensorEpoch)<<1)
	trial.input(NewSelectedAccountRequest(session.serviceToken, SAKind06, body, 0))
}

func (trial *regicideAVTrial) trigger(id string) {
	trial.t.Helper()
	for _, trigger := range regicideTriggers {
		if trigger.ID != id {
			continue
		}
		scene, err := destinationPackageScene("regicide", trigger.Current)
		if err != nil {
			trial.t.Fatal(err)
		}
		sensor, err := scene.sensorNamed(fmt.Sprintf("%08x", trigger.Registry), trigger.Name, 29)
		if err != nil {
			trial.t.Fatal(err)
		}
		trial.sequence++
		trial.input(gateLordOptionalTriggerRequest(trial.t, trial.serving.sessions[1],
			StorySensorKey{trigger.Registry, 29, sensor.Index}, trial.sequence+1000))
		return
	}
	trial.t.Fatal("unknown Regicide source trigger", id)
}

func (trial *regicideAVTrial) clearAsylum() {
	trial.t.Helper()
	scene, err := destinationPackageScene("regicide", 136)
	if err != nil {
		trial.t.Fatal(err)
	}
	for _, encounter := range regicideEncounters {
		if encounter.Phase != "asylum" {
			continue
		}
		for _, group := range encounter.Groups {
			sensor, err := scene.sensorNamed(fmt.Sprintf("%08x", encounter.Registry), group.Name, 1)
			if err != nil {
				trial.t.Fatal(err)
			}
			key := StorySensorKey{encounter.Registry, 1, sensor.Index}
			state, ok := trial.serving.sessions[1].selectedCore.MissionAuthority[key].(SquadSensorState)
			if !ok || state.Generation == nil || state.DesiredMemberCounts == nil {
				trial.t.Fatal("Asylum cohort lacks published allocation", key)
			}
			consumed := make([]int32, len(*state.DesiredMemberCounts))
			for i, count := range *state.DesiredMemberCounts {
				consumed[i] = int32(count)
			}
			trial.sequence++
			trial.c06(queensRansomHydraQuotaRequest(trial.t, key, *state.Generation, trial.sequence+2000, consumed))
		}
	}
}

func (trial *regicideAVTrial) actor(id string, vitality uint64, retired bool) {
	trial.t.Helper()
	for _, actor := range regicideActors {
		if actor.ID != id {
			continue
		}
		key := StorySensorKey{actor.Registry, 2, actor.SquadIndex + 1}
		state, ok := trial.serving.sessions[1].selectedCore.MissionAuthority[key].(ActorSensorState)
		if !ok || !state.Enabled || state.Generation == nil || *state.Generation == 0 {
			trial.t.Fatal("actor lacks published live allocation", key, state, trial.serving.activity.game.Snapshot().State)
		}
		trial.sequence++
		trial.c06(aKellRisingActorSense(trial.t, key, *state.Generation, trial.sequence+3000, vitality, retired))
		return
	}
	trial.t.Fatal("unknown Regicide actor", id)
}

func (trial *regicideAVTrial) kill(id string) {
	trial.t.Helper()
	trial.actor(id, 14, false)
	trial.actor(id, 3, false)
	for _, actor := range regicideActors {
		if actor.ID != id {
			continue
		}
		trial.sequence++
		request := firewallAVNativeTerminal(trial.t, trial.terminal, actor.Combatant, actor.Member, trial.sequence+10000)
		request = risingTideEncodeTerminalContext(trial.t, request.Body, actor.Current>>3, trial.sequence+10000)
		request.ServiceToken = trial.serving.sessions[1].serviceToken
		trial.input(request)
		trial.actor(id, 0, true)
		return
	}
}

func (trial *regicideAVTrial) henchmen() {
	trial.t.Helper()
	trial.scene("mausoleum", 152)
	trial.trigger("wall-arrival")
	trial.trigger("wall-enter")
	trial.scene("founts", 0)
	trial.scene("asylum", 136)
	trial.trigger("tower-arrival")
	trial.clearAsylum()
	trial.trigger("henchmen")
}

func TestRegicideAVExportWithoutPresentationAssertions(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newRegicideAVTrial(t)
		trial.henchmen()
		trial.actor("taaun", 14, false)
		trial.actor("taaun", 9, false)
		trial.kill("taaun")
		trial.kill("baxx")
		trial.trigger("tower-enter")
		trial.scene("trenchway", 128)
		trial.trigger("bridge")
		trial.trigger("orb-arrival")
		trial.scene("altar", 104)
		trial.trigger("oryx-line")
		trial.actor("oryx", 14, false)
		trial.actor("oryx", 4, false)
		trial.kill("oryx")
		activity := trial.serving.activity
		if activity.game.Snapshot().State["phase"] != "outro" || activity.game.Snapshot().State["completed"] == true {
			t.Fatal("native three-actor route bypassed the source movie retirement", activity.game.Snapshot().State)
		}
		cinematic := activity.cinematic
		if cinematic == nil || cinematic.key != (StorySensorKey{regicideMission, 6, 35}) || cinematic.playing {
			t.Fatal("source F6 must await its own scene admission", cinematic)
		}
		session := trial.serving.sessions[1]
		join := SelectedAccountRequest{ServiceToken: session.serviceToken}
		trial.admitLoad(cinematic.definition.Scene)
		if !cinematic.playing {
			t.Fatal("actual movie scene admission did not start source F6")
		}
		trial.selected(cinematicRequest(t, join, IncidentCinematicStarted, 20001, cinematic.owner, cinematic.key))
		trial.selected(cinematicRequest(t, join, IncidentCinematicRetired, 20002, cinematic.owner, cinematic.key))
		trial.drain()
		if activity.game.Snapshot().State["completed"] != true {
			t.Fatal("current owned source movie retirement did not complete")
		}
		_, character, err := trial.serving.main.accountProjectionState(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		receipt, found, err := trial.serving.main.server.Store.ActivityAwardReceipt(t.Context(), activity.id, "mission-complete", character.ID)
		if err != nil || !found || receipt.ActivityHash != regicideSelection.ActivityHash || len(receipt.Items) != 0 || len(receipt.CompletedHistory) != 1 || receipt.CompletedHistory[0] != 935 {
			t.Fatal("Regicide ordinary history/reward identity changed", receipt, found, err)
		}
		time.Sleep(30 * time.Second)
		trial.send("mission.countdown.elapsed", nil)
		if activity.game.Snapshot().State["phase"] != "postgame" || len(activity.game.Snapshot().Pending) != 0 {
			t.Fatal("registered Results failed to drain", activity.game.Snapshot())
		}
		directory := os.Getenv("D1_REGICIDE_AV_EXPORT_DIR")
		if directory == "" {
			return
		}
		if err := os.MkdirAll(directory, 0755); err != nil {
			t.Fatal(err)
		}
		var emissions []map[string]any
		for _, row := range trial.serving.Observations() {
			if !row.Refresh {
				emissions = append(emissions, map[string]any{"controller_key": fmt.Sprintf("%08x:5:%d", row.Key.Key, row.Key.Index),
					"marker": row.State.Marker, "arguments": row.State.Arguments, "time_us": row.At.Microseconds(), "header": row.Header})
			}
		}
		var music []map[string]any
		for _, row := range trial.serving.MusicObservations() {
			music = append(music, map[string]any{"controller_key": fmt.Sprintf("%08x:11:%d", row.Key.Key, row.Key.Index),
				"arguments": row.State.Arguments, "time_us": row.At.Microseconds(), "header": row.Header, "refresh": row.Refresh})
		}
		value := map[string]any{"runtime_kind": "offline_contract_driver", "presentation_emissions": emissions,
			"music_emissions_ungraded": music,
			"gameplay_checks": map[string]bool{"native_route_triggers": true, "native_asylum_quota": true,
				"native_three_unique_actor_terminals": true, "actual_movie_admission_retirement": true, "history935": true, "actual_results": true},
			"limits": []string{"Actual registered mission/adapters/projector/selected writer; synthetic C06/schema-rebound C12, not retail Regicide input or physical combat.",
				"Virtual fixture clock is unregistered to video/audio. F11 is separately decoded and ungraded by F5 acoustic feedback."}}
		for name, item := range map[string]any{"runtime": value, "commands": trial.commands} {
			raw, err := json.MarshalIndent(item, "", "  ")
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(directory+"/"+name+".json", append(raw, '\n'), 0644); err != nil {
				t.Fatal(err)
			}
		}
	})
}
