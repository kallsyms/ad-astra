package bap

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// This nonasserting AV route is also run against intake source. Native-shaped
// inputs use actual registered selection, admitted player and published quota;
// their synthetic consumption is not represented as recorded retail combat.
type wolvesAVTrial struct {
	t        *testing.T
	serving  *retailPresentationTrial
	sequence uint32
	commands []game.Command
}

func newWolvesAVTrial(t *testing.T) *wolvesAVTrial {
	t.Helper()
	serving := newRetailPresentationTrial(t, retailPresentationOptions{Kind: "wolves-gambit", Selection: wolvesGambitSelection, Scenes: map[int]int32{1: 24}, OwnerCharacterKey: wolvesAVSubject(t)})
	trial := &wolvesAVTrial{t: t, serving: serving}
	serving.activity.startedAt = serving.origin // Admitted launch clock; no video registration.
	// Declare preceding selected-resource service preparation, using the
	// shared completion fixture. This is not an original C03 replay.
	prepareMissionResourcesForTest(t, serving.main, serving.sessions[1], "wolves-gambit")
	account, character, err := serving.main.accountProjectionState(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	publishInitialMissionLevelForTest(t, serving.main, account, character)
	serving.main.outbound = make(chan outboundBatch, 8)
	startTriggerAdmissionWriter(t, serving.main)
	if serving.activity.selection != wolvesGambitSelection || serving.activity.game.Snapshot().ActivityHash != wolvesGambitSelection.ActivityHash {
		t.Fatal("registered runtime lost admitted activity identity")
	}
	trial.send("activity.ready", nil)
	trial.scene("headlands", 24)
	return trial
}

func (trial *wolvesAVTrial) send(kind string, fields map[string]any) {
	trial.t.Helper()
	trial.sequence++
	state := trial.serving.activity.game.Snapshot().State
	data := map[string]any{"scene": state["scene"], "epoch": state["sceneEpoch"], "observationEpoch": state["observationEpoch"], "sequence": trial.sequence, "atUnixMilli": time.Now().UnixMilli()}
	for k, v := range fields {
		data[k] = v
	}
	if err := trial.serving.activity.game.Dispatch(trial.serving.ctx, game.Event{ID: fmt.Sprintf("wolves-av/%d", trial.sequence), Type: kind, Data: data}); err != nil {
		trial.t.Fatal(err)
	}
	trial.drain()
}

func (trial *wolvesAVTrial) drain() {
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

func (trial *wolvesAVTrial) scene(name string, index int32) {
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

func (trial *wolvesAVTrial) input(request SelectedAccountRequest) {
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
	a.mu.Unlock()
	if err != nil {
		trial.t.Fatal("whole native input admission/drain", err)
	}
	// Keep the final countdown wake-up deterministic. Its registered event
	// is dispatched explicitly by the same before/after route below.
	a.cancelMissionDeadline()
}

func wolvesAVSubject(t *testing.T) uint64 {
	t.Helper()
	packets := coldActorPacketsFrom(t, "captains-cold-generation-actual-fixture.json", 26, "857bfb5e14f21fa5f5804eeb893a282a43067ed3026ed7681ffb945c11c61731")
	incident, err := DecodeStoryIncident(packets[1523].request(t).Body)
	if err != nil {
		t.Fatal(err)
	}
	report, err := DecodeCombatIncident(incident)
	if err != nil {
		t.Fatal(err)
	}
	return report.Context.Header.Subject.Key
}

func (trial *wolvesAVTrial) trigger(id string) {
	trial.t.Helper()
	for _, trigger := range wolvesGambitTriggers {
		if trigger.ID != id {
			continue
		}
		scene, err := destinationPackageScene("wolves-gambit", trigger.Current)
		if err != nil {
			trial.t.Fatal(err)
		}
		sensor, err := scene.sensorNamed(fmt.Sprintf("%08x", wolvesMission), trigger.Name, 29)
		if err != nil {
			trial.t.Fatal(err)
		}
		trial.sequence++
		trial.input(gateLordOptionalTriggerRequest(trial.t, trial.serving.sessions[1], StorySensorKey{wolvesMission, 29, sensor.Index}, trial.sequence+1000))
		return
	}
	trial.t.Fatal("unknown source trigger", id)
}

func (trial *wolvesAVTrial) cohort(phase string) {
	trial.t.Helper()
	scene, err := destinationPackageScene("wolves-gambit", 128)
	if err != nil {
		trial.t.Fatal(err)
	}
	for _, plan := range wolvesGambitEncounters {
		if plan.Phase != phase {
			continue
		}
		for _, group := range plan.Groups {
			sensor, err := scene.sensorNamed(fmt.Sprintf("%08x", plan.Registry), group.Name, 1)
			if err != nil {
				trial.t.Fatal(err)
			}
			key := StorySensorKey{plan.Registry, 1, sensor.Index}
			authority, ok := trial.serving.sessions[1].selectedCore.MissionAuthority[key].(SquadSensorState)
			if !ok || authority.Generation == nil || *authority.Generation == 0 || authority.DesiredMemberCounts == nil {
				trial.t.Fatal("quota lacks current allocation", key, authority)
			}
			consumed := make([]int32, len(*authority.DesiredMemberCounts))
			for i, count := range *authority.DesiredMemberCounts {
				consumed[i] = int32(count)
			}
			trial.sequence++
			session := trial.serving.sessions[1]
			body := queensRansomHydraQuotaRequest(trial.t, key, *authority.Generation, trial.sequence+2000, consumed)
			trial.c06(body, session)
		}
	}
}

func (trial *wolvesAVTrial) c06(body []byte, session *Session) {
	trial.t.Helper()
	writeMSBUintBits(body, 0, 10, uint64(session.restorationWire().sensorEpoch)<<1)
	trial.input(NewSelectedAccountRequest(session.serviceToken, SAKind06, body, 0))
}

func (trial *wolvesAVTrial) oracle(index int) {
	trial.t.Helper()
	key := StorySensorKey{wolvesVault, 4, index}
	session := trial.serving.sessions[1]
	authority, ok := session.selectedCore.MissionAuthority[key].(ObjectInitialState)
	if !ok || authority.Generation <= 0 || !authority.Enabled {
		trial.t.Fatal("Oracle lacks requested current allocation", key, authority)
	}
	trial.sequence++
	body := carryRecoverySenseBatch(StorySenseRecord{Sensor: key, State: authority.Generation, Enabled: false, Sequence: trial.sequence + 3000,
		Values: []StoryValue{{Schema: 0x80800478, BoundEntity: &ObjectBoundEntitySenseState{}}}})
	trial.c06(body, session)
}

func (trial *wolvesAVTrial) oracles() {
	trial.t.Helper()
	// Input order is an independently declared spatial reconstruction, never
	// read from the candidate's production ordering table.
	for _, index := range []int{48, 44, 52, 56, 60, 64} {
		time.Sleep(time.Second)
		trial.oracle(index)
	}
}

func (trial *wolvesAVTrial) opening() {
	trial.t.Helper()
	trial.scene("ruins", 16)
	trial.trigger("ruins-arrival")
	trial.scene("vault", 128)
	trial.trigger("vault-arrival")
	trial.trigger("oracle-arrival")
	trial.cohort("opening")
}

func (trial *wolvesAVTrial) finale() {
	trial.opening()
	trial.oracles()
	if trial.serving.activity.game.Snapshot().State["phase"] != "finale" {
		trial.t.Fatal("native-shaped opening/Oracle route did not earn finale", trial.serving.activity.game.Snapshot().State)
	}
}

// Captured C12 terminal payloads are retained byte-for-byte. Their native
// owner character is the serving fixture owner; only transport token and C06
// load envelope are rebased. Constructed F2 getter values below are labelled
// schema-level continuation, not original physical attacks.
func (trial *wolvesAVTrial) actor(id string, vitality uint64, retired bool) {
	trial.t.Helper()
	for _, actor := range wolvesGambitActors {
		if actor.ID != id {
			continue
		}
		key := StorySensorKey{wolvesVault, 2, actor.SquadIndex + 1}
		session := trial.serving.sessions[1]
		authority, ok := session.selectedCore.MissionAuthority[key].(ActorSensorState)
		if !ok || !authority.Enabled || authority.Generation == nil || *authority.Generation == 0 {
			trial.t.Fatal("actor lacks published live allocation", key, authority)
		}
		trial.sequence++
		trial.c06(aKellRisingActorSense(trial.t, key, *authority.Generation, trial.sequence+4000, vitality, retired), session)
		return
	}
	trial.t.Fatal("unknown source actor", id)
}

func (trial *wolvesAVTrial) terminal(packet coldActorPacket, serialDelta uint32) {
	trial.t.Helper()
	incident, err := DecodeStoryIncident(packet.request(trial.t).Body)
	if err != nil {
		trial.t.Fatal(err)
	}
	if serialDelta != 0 {
		incident.Payload = slices.Clone(incident.Payload)
		writeMSBUintBits(incident.Payload, 0, 32, readMSBUintBits(incident.Payload, 0, 32)+uint64(serialDelta))
	}
	body, err := incident.Marshal()
	if err != nil {
		trial.t.Fatal(err)
	}
	trial.input(NewSelectedAccountRequest(trial.serving.sessions[1].serviceToken, SAIncident, body, 0))
}

func (trial *wolvesAVTrial) captains() {
	trial.t.Helper()
	packets := coldActorPacketsFrom(trial.t, "captains-cold-generation-actual-fixture.json", 26, "857bfb5e14f21fa5f5804eeb893a282a43067ed3026ed7681ffb945c11c61731")
	trial.actor("captain-left", 14, false)
	trial.actor("captain-right", 14, false)
	trial.actor("captain-left", 3, false)
	trial.actor("captain-right", 3, false)
	trial.terminal(packets[1523], 0)
	trial.actor("captain-left", 0, true)
	if trial.serving.activity.game.Snapshot().State["captainsCleared"] == true {
		trial.t.Fatal("one terminal cleared two captains")
	}
	trial.terminal(packets[3857], 0)
	trial.actor("captain-right", 0, true)
	if trial.serving.activity.game.Snapshot().State["captainsCleared"] != true {
		trial.t.Fatal("two current native terminals and retirements did not earn pair", trial.serving.activity.game.Snapshot().State)
	}
}

func (trial *wolvesAVTrial) spear() {
	trial.t.Helper()
	packets := coldActorPackets(trial.t)
	var packet coldActorPacket
	for _, candidate := range packets {
		if candidate.Kind != SAIncident {
			continue
		}
		incident, err := DecodeStoryIncident(candidate.request(trial.t).Body)
		if err != nil {
			trial.t.Fatal(err)
		}
		report, err := DecodeCombatIncident(incident)
		if err == nil && report.Context.Header.Serial == 0x258fb1c4 {
			packet = candidate
		}
	}
	if packet.Frame == 0 {
		trial.t.Fatal("missing immutable native spear terminal")
	}
	trial.actor("captain-spear", 14, false)
	trial.actor("captain-spear", 3, false)
	trial.terminal(packet, 0)
	trial.actor("captain-spear", 0, true)
	if trial.serving.activity.game.Snapshot().State["spearCleared"] != true {
		trial.t.Fatal("native unique Spear terminal/retirement did not earn gate")
	}
}

func TestWolvesGambitAVExportWithoutPresentationAssertions(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newWolvesAVTrial(t)
		trial.finale()
		trial.captains()
		trial.spear()
		trial.cohort("finale")
		if trial.serving.activity.game.Snapshot().State["completed"] != true {
			t.Fatal("full registered/native-shaped route did not complete")
		}
		_, character, err := trial.serving.main.accountProjectionState(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		receipt, found, err := trial.serving.main.server.Store.ActivityAwardReceipt(t.Context(), trial.serving.activity.id, "mission-complete", character.ID)
		if err != nil || !found || receipt.ActivityHash != wolvesGambitSelection.ActivityHash || len(receipt.Items) != 0 || len(receipt.CompletedHistory) != 1 || receipt.CompletedHistory[0] != 151 {
			t.Fatal("ordinary award/history changed", receipt, found, err)
		}
		trial.cohort("finale") // Fresh duplicate quota reports cannot award twice.
		var awards int
		if err := trial.serving.main.server.Store.DB().QueryRowContext(t.Context(), "SELECT count(*) FROM activity_awards WHERE instance_id=? AND event_id='mission-complete'", trial.serving.activity.id).Scan(&awards); err != nil || awards != 1 {
			t.Fatal("duplicate native reports changed once-only completion", awards, err)
		}
		time.Sleep(30 * time.Second)
		trial.send("mission.countdown.elapsed", nil)
		core := trial.serving.sessions[1].selectedCore
		life, ok := core.MissionAuthority[core.lifetimeSensorKey()].(ActivityLifetimeState)
		if !ok || life.Phase != ActivityLifetimeResults || trial.serving.activity.game.Snapshot().State["phase"] != "postgame" || len(trial.serving.activity.game.Snapshot().Pending) != 0 {
			t.Fatal("actual Results/drain failed", life)
		}
		directory := os.Getenv("D1_WOLVES_AV_EXPORT_DIR")
		if directory == "" {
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
		for name, value := range map[string]any{"runtime": map[string]any{"runtime_kind": "offline_contract_driver", "presentation_emissions": emissions, "gameplay_checks": map[string]bool{"native_three_route_triggers": true, "native_finite_quota_ingress": true, "native_requested_oracle_bound_deaths": true, "native_source_captain_pair_terminals": true, "native_unique_spear_terminal": true, "ordinary_history151": true, "actual_results": true}, "limits": []string{"Actual registered JavaScript, adapters, projector and selected writer. Constructed schema-level C06 getters/quotas plus immutable captured native terminal payloads using their actual subject identity; no physical combat replay or retail parity claim.", "Launch/resource readiness declared by shared serving fixture; no original C03. Active eligible39126 quest credit has independent DB regressions.", "Virtual clock is unregistered to source video/audio; one-second input spacing is fixture scheduling only."}}, "commands": trial.commands} {
			raw, err := json.MarshalIndent(value, "", "  ")
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(directory+"/"+name+".json", append(raw, '\n'), 0644); err != nil {
				t.Fatal(err)
			}
		}
	})
}

func TestWolvesGambitAVCaptainObserverRecoveryRegeneratesOnlyUnprovenPair(t *testing.T) {
	for _, completedPair := range []bool{false, true} {
		t.Run(fmt.Sprint(completedPair), func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				trial := newWolvesAVTrial(t)
				trial.finale()
				if completedPair {
					trial.captains()
				} else {
					packets := coldActorPacketsFrom(t, "captains-cold-generation-actual-fixture.json", 26,
						"857bfb5e14f21fa5f5804eeb893a282a43067ed3026ed7681ffb945c11c61731")
					trial.actor("captain-left", 14, false)
					trial.actor("captain-right", 14, false)
					trial.actor("captain-left", 3, false)
					trial.terminal(packets[1523], 0)
					trial.actor("captain-left", 0, true)
				}
				core := trial.serving.sessions[1].selectedCore
				left, right := StorySensorKey{wolvesVault, 2, 9}, StorySensorKey{wolvesVault, 2, 12}
				oldLeft := core.MissionAuthority[left].(ActorSensorState)
				oldRight := core.MissionAuthority[right].(ActorSensorState)
				trial.send("strike.observation.restarted", nil)
				trial.scene("vault", 128)
				afterLeft := core.MissionAuthority[left].(ActorSensorState)
				afterRight := core.MissionAuthority[right].(ActorSensorState)
				if completedPair {
					if afterLeft.Enabled || afterRight.Enabled || *afterLeft.Generation != *oldLeft.Generation ||
						*afterRight.Generation != *oldRight.Generation || trial.serving.activity.game.Snapshot().State["captainsCleared"] != true {
						t.Fatal("earned complete pair was replayed", afterLeft, afterRight)
					}
					return
				}
				if !afterLeft.Enabled || !afterRight.Enabled || *afterLeft.Generation <= *oldLeft.Generation ||
					*afterRight.Generation <= *oldRight.Generation || *afterLeft.Generation != *afterRight.Generation {
					t.Fatal("observer retained dead ambiguous cohort after its partial terminal proof was invalidated", oldLeft, oldRight, afterLeft, afterRight)
				}
				// A fresh refight needs two fresh serials. The original first
				// terminal remains consumed and cannot be lent into the new scope.
				packets := coldActorPacketsFrom(t, "captains-cold-generation-actual-fixture.json", 26,
					"857bfb5e14f21fa5f5804eeb893a282a43067ed3026ed7681ffb945c11c61731")
				trial.actor("captain-left", 14, false)
				trial.actor("captain-right", 14, false)
				trial.actor("captain-left", 3, false)
				trial.actor("captain-right", 3, false)
				trial.terminal(packets[1523], 0)
				trial.terminal(packets[3857], 100)
				trial.actor("captain-left", 0, true)
				trial.actor("captain-right", 0, true)
				if trial.serving.activity.game.Snapshot().State["captainsCleared"] == true {
					t.Fatal("one fresh terminal borrowed the prior consumed serial")
				}
				trial.terminal(packets[1523], 101)
				if trial.serving.activity.game.Snapshot().State["captainsCleared"] != true {
					t.Fatal("two fresh source-cohort terminals did not finish the regenerated pair")
				}
			})
		})
	}
}
