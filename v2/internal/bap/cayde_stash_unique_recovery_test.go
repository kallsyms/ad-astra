package bap

import (
	"fmt"
	"reflect"
	"slices"
	"testing"
	"testing/synctest"

	"github.com/kallsyms/ad-astra/v2/internal/db"
)

// The earned route is scaffolding. Actor getters, terminal identity, observer
// admission, projection and successful selected-writer records use production.
// Both owned mission test files share this supplement fixture.
type requiredUniqueActorTrial struct {
	serving                 *retailPresentationTrial
	key, parent             StorySensorKey
	binding                 resolvedStrikeBinding
	earnedFlag, pendingFlag string
	admit, depart           func(*testing.T)
	send                    func(*testing.T, string, map[string]any)
	serial                  uint32
}

func newRequiredUniqueActorTrial(t *testing.T, kind string) *requiredUniqueActorTrial {
	t.Helper()
	frame := loadFixtureBAPFrameForTest(t, "captures/rpcs3/analysis/20261007-crota-review/crota-terminal-kill-feedback.jsonl", MsgSelectedAccountReq, 2698)
	request, err := ParseSelectedAccountRequest(frame.Payload)
	if err != nil {
		t.Fatal(err)
	}
	incident, err := DecodeStoryIncident(request.Body)
	if err != nil {
		t.Fatal(err)
	}
	terminal, err := DecodeCombatIncident(incident)
	if err != nil {
		t.Fatal(err)
	}
	owner := terminal.Context.Header.Subject.Key
	var out requiredUniqueActorTrial
	if kind == "cayde-stash" {
		earned := caydeStashBossCheckpointTrial(t)
		serving := newRetailPresentationTrial(t, retailPresentationOptions{Kind: "cayde-stash", Selection: caydeStashSelection, Scenes: map[int]int32{1: 8}, CutoffState: earned.runtime.Snapshot().State, CutoffEvidence: []string{"Accepted earned Echo route; no actor authority injected"}, OwnerCharacterKey: owner, MainWriter: true})
		trial := &caydeStashAVServing{retailPresentationTrial: serving}
		trial.activity.startedAt = trial.origin
		out.serving, out.admit, out.send = trial.retailPresentationTrial, func(t *testing.T) { trial.scene(t, 8, "spire") }, trial.send
		out.depart = func(t *testing.T) { trial.scene(t, 168, "lair") }
		out.key, out.parent = StorySensorKey{caydeStashBall, 2, 24}, StorySensorKey{caydeStashBall, 1, 23}
		out.earnedFlag, out.pendingFlag = "bossDead", "echoRecoveryPending"
		scenes, err := caydeStashSpec().resolve()
		if err != nil {
			t.Fatal(err)
		}
		out.binding = scenes[8].bindings[out.key]
	} else {
		earned := newEarnedCheckpointTrial(t, theDreadnaughtDefinition(), theDreadnaughtSpec())
		earned.send("strike.scene.ready", map[string]any{"id": "cores"})
		for _, name := range theDreadnaughtCoreNames {
			earned.send("strike.object", map[string]any{"name": name, "generation": 3, "authorityGeneration": 3, "hasLiveEntity": true})
			revision := earned.runtime.Snapshot().State["scanRevision"]
			earned.send("strike.ghost-link", map[string]any{"name": "scan:" + name, "authorityRevision": revision, "restartRevision": revision, "scanning": false, "normalizedProgress": 1})
			earned.send("strike.object", map[string]any{"name": name, "generation": 3, "authorityGeneration": 3, "boundDead": true})
		}
		earned.send("strike.scene.ready", map[string]any{"id": "hull"})
		earned.send("strike.interaction", map[string]any{"name": "beacon"})
		serving := newRetailPresentationTrial(t, retailPresentationOptions{Kind: "the-dreadnaught", Selection: theDreadnaughtSelection, Scenes: map[int]int32{1: 8}, CutoffState: earned.runtime.Snapshot().State, CutoffEvidence: []string{"Accepted earned Goliath route; no actor authority injected"}, OwnerCharacterKey: owner, MainWriter: true})
		trial := &dreadnaughtAVServing{retailPresentationTrial: serving}
		trial.activity.startedAt = trial.origin
		out.serving, out.admit, out.send = trial.retailPresentationTrial, func(t *testing.T) { trial.scene(t, 8, "hull") }, trial.send
		out.depart = func(t *testing.T) { trial.scene(t, 72, "cores") }
		out.key, out.parent = StorySensorKey{theDreadnaughtHull, 2, 8}, StorySensorKey{theDreadnaughtHull, 1, 7}
		out.earnedFlag, out.pendingFlag = "tankDead", "goliathRecoveryPending"
		scenes, err := theDreadnaughtSpec().resolve()
		if err != nil {
			t.Fatal(err)
		}
		out.binding = scenes[8].bindings[out.key]
	}
	out.reset(t)
	return &out
}

func (trial *requiredUniqueActorTrial) actor() ActorSensorState {
	return trial.serving.sessions[1].selectedCore.MissionAuthority[trial.key].(ActorSensorState)
}

func (trial *requiredUniqueActorTrial) restartObserver(t *testing.T) {
	t.Helper()
	trial.serial++
	a := trial.serving.activity
	a.mu.Lock()
	err := a.activityAdapter().Resume(trial.serving.ctx, a, fmt.Sprintf("unique-actor-resume/%d", trial.serial))
	a.mu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
}

func (trial *requiredUniqueActorTrial) reset(t *testing.T) {
	t.Helper()
	trial.restartObserver(t)
	trial.admit(t)
}

func (trial *requiredUniqueActorTrial) input(t *testing.T, request SelectedAccountRequest) {
	t.Helper()
	s := trial.serving.sessions[1]
	request.ServiceToken = s.serviceToken
	if request.Kind == SAKind06 {
		if _, err := s.destinationCoreSensorFeedback(request); err != nil {
			t.Fatal(err)
		}
	}
	a := trial.serving.activity
	a.mu.Lock()
	err := a.input(trial.serving.ctx, s, request)
	if err == nil {
		err = a.drain(trial.serving.ctx)
	}
	a.mu.Unlock()
	if err != nil && err != errStoryStreamPending {
		t.Fatal(err)
	}
}

func (trial *requiredUniqueActorTrial) sense(t *testing.T, generation uint32, body uint64, retired bool) {
	t.Helper()
	trial.serial++
	data := aKellRisingActorSense(t, trial.key, generation, trial.serial+20000, body, retired)
	writeMSBUintBits(data, 0, 10, uint64(trial.serving.sessions[1].restorationWire().sensorEpoch)<<1)
	trial.input(t, NewSelectedAccountRequest([8]byte{}, SAKind06, data, 0))
}

// Rebind an independent ordinary Crota terminal's unique victim/member words.
// This is a generated source/schema contract input, not either mission's retail
// kill capture or a direct script death event.
func (trial *requiredUniqueActorTrial) terminal(t *testing.T) SelectedAccountRequest {
	t.Helper()
	frame := loadFixtureBAPFrameForTest(t, "captures/rpcs3/analysis/20261007-crota-review/crota-terminal-kill-feedback.jsonl", MsgSelectedAccountReq, 2698)
	request, err := ParseSelectedAccountRequest(frame.Payload)
	if err != nil {
		t.Fatal(err)
	}
	incident, err := DecodeStoryIncident(request.Body)
	if err != nil {
		t.Fatal(err)
	}
	incident.Payload = slices.Clone(incident.Payload)
	for _, word := range [][2]uint32{{0x91f04fce, trial.binding.CombatantHash}, {0x5cfe4c22, trial.binding.MemberNameHash}} {
		count, offset := 0, 0
		for bit := 0; bit+32 <= len(incident.Payload)*8; bit++ {
			if readMSBUintBits(incident.Payload, bit, 32) == uint64(word[0]) {
				count++
				offset = bit
			}
		}
		if count != 1 {
			t.Fatal("independent terminal victim is not unique", count)
		}
		writeMSBUintBits(incident.Payload, offset, 32, uint64(word[1]))
	}
	trial.serial++
	writeMSBUintBits(incident.Payload, 0, 32, uint64(trial.serial+30000))
	report, err := DecodeCombatIncident(incident)
	if err != nil || report.Context.Header.Subject.Key != trial.serving.sessions[1].selectedCore.Join.Identity.CharacterKey {
		t.Fatal("terminal fixture ownership", err)
	}
	request.Body, err = incident.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	return request
}

func (trial *requiredUniqueActorTrial) assertWriter(t *testing.T, generation uint32) {
	t.Helper()
	mark := trial.serving.PopulationMark()
	trial.serving.Refresh(t, 1)
	seen := false
	for _, row := range trial.serving.PopulationObservations()[mark:] {
		if row.Key != trial.key {
			continue
		}
		wire, err := readDevilsLairActorAuthority(row.Record)
		if err != nil || wire.Field0 == nil || *wire.Field0 != generation {
			t.Fatal("actual writer omitted current actor generation", wire, err)
		}
		t.Logf("UNIQUE_ACTOR_WRITER=%08x:2:%d generation=%d role=%d refresh=%v", trial.key.Key, trial.key.Index, generation, row.Role, row.Refresh)
		seen = true
	}
	if !seen {
		t.Fatal("selected writer never published the required actor")
	}
}

func runRequiredUniqueActorObserverRecovery(t *testing.T, kind string) {
	for _, retired := range []bool{false, true} {
		t.Run(fmt.Sprintf("retired=%v", retired), func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				trial := newRequiredUniqueActorTrial(t, kind)
				before := trial.actor()
				parent := trial.serving.sessions[1].selectedCore.MissionAuthority[trial.parent]
				trial.sense(t, *before.Generation, 8, false)
				oldTerminal := trial.terminal(t)
				if retired {
					trial.sense(t, *before.Generation, 0, true)
				}
				if trial.serving.activity.game.Snapshot().State[trial.earnedFlag] == true {
					t.Fatal("unpaired retirement earned actor death")
				}
				trial.reset(t)
				after := trial.actor()
				if !after.Enabled || after.Generation == nil || retired && *after.Generation <= *before.Generation || !retired && *after.Generation != *before.Generation {
					t.Fatal("current unearned retired life was retained, or live survivor restarted", before, after)
				}
				if !reflect.DeepEqual(parent, trial.serving.sessions[1].selectedCore.MissionAuthority[trial.parent]) {
					t.Fatal("actor refight changed zero-demand parent")
				}
				trial.assertWriter(t, *after.Generation)
				trial.reset(t) // No new getter: stale retained retired flag cannot restart again.
				if !reflect.DeepEqual(after, trial.actor()) {
					t.Fatal("repeated reset without new getter restarted actor again")
				}
				if trial.serving.activity.game.Snapshot().State[trial.pendingFlag] != nil {
					t.Fatal("recovery intent not consumed into durable command")
				}
				if !retired {
					return
				}
				trial.input(t, oldTerminal)
				trial.sense(t, *before.Generation, 0, true)
				if trial.serving.activity.game.Snapshot().State[trial.earnedFlag] == true {
					t.Fatal("old-life terminal/getter earned current death")
				}
				trial.reset(t)
				if !reflect.DeepEqual(after, trial.actor()) {
					t.Fatal("stale old-generation retirement scheduled another refight")
				}
				trial.sense(t, *after.Generation, 8, false)
				trial.input(t, trial.terminal(t))
				trial.sense(t, *after.Generation, 0, false)
				if trial.serving.activity.game.Snapshot().State[trial.earnedFlag] != true {
					t.Fatal("fresh current-life native terminal failed required completion")
				}
				earned := trial.actor()
				trial.restartObserver(t)
				if kind == "cayde-stash" {
					trial.admit(t)
				}
				if !reflect.DeepEqual(earned, trial.actor()) || trial.serving.activity.game.Snapshot().State[trial.pendingFlag] != nil || trial.serving.activity.game.Snapshot().State[trial.earnedFlag] != true {
					t.Fatal("earned required actor was renewed or lost at observer restoration")
				}

			})
		})
	}
}

func TestCaydeStashUniqueActorObserverRecovery(t *testing.T) {
	t.Parallel()
	runRequiredUniqueActorObserverRecovery(t, "cayde-stash")
}

func runRequiredUniqueActorResetBoundaries(t *testing.T, kind string) {
	for _, boundary := range []string{"repeated-before-admission", "departure-return", "legacy-respawn", "cancelled-proposal"} {
		t.Run(boundary, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				trial := newRequiredUniqueActorTrial(t, kind)
				before := trial.actor()
				parent := trial.serving.sessions[1].selectedCore.MissionAuthority[trial.parent]
				trial.sense(t, *before.Generation, 8, false)
				trial.sense(t, *before.Generation, 0, true)
				switch boundary {
				case "repeated-before-admission":
					trial.restartObserver(t)
					trial.restartObserver(t)
					trial.admit(t)
				case "departure-return":
					trial.depart(t)
					trial.admit(t)
				default:
					death := map[string]any{"kind": "death", "solo": true, "character": "guardian", "serial": 9400}
					respawn := map[string]any{}
					if boundary == "cancelled-proposal" {
						death["checkpointWipe"], respawn["checkpointCancelled"] = true, true
					}
					trial.send(t, "combat.report", death)
					if trial.serving.activity.game.Snapshot().State["interrupted"] != true {
						t.Fatal("boundary fixture did not earn actual interruption")
					}
					trial.send(t, "player.respawned", respawn)
					if trial.serving.activity.game.Snapshot().State["interrupted"] == true {
						t.Fatal("accepted respawn/cancellation did not settle interruption")
					}
				}
				after := trial.actor()
				if boundary == "cancelled-proposal" {
					if !reflect.DeepEqual(before, after) || trial.serving.activity.game.Snapshot().State[trial.pendingFlag] != nil {
						t.Fatal("cancellation invalidated proof or renewed unavailable life")
					}
					return
				}
				if after.Generation == nil || *after.Generation <= *before.Generation || !reflect.DeepEqual(parent, trial.serving.sessions[1].selectedCore.MissionAuthority[trial.parent]) {
					t.Fatal("proof-loss boundary retained retired actor or changed parent", before, after)
				}
				if trial.serving.activity.game.Snapshot().State[trial.earnedFlag] == true {
					t.Fatal("proof-loss recovery invented earned death")
				}
				trial.assertWriter(t, *after.Generation)
				trial.reset(t)
				if !reflect.DeepEqual(after, trial.actor()) {
					t.Fatal("new getter was required before another unavailable-life recovery")
				}
			})
		})
	}
}

func TestCaydeStashUniqueActorResetBoundaries(t *testing.T) {
	t.Parallel()
	runRequiredUniqueActorResetBoundaries(t, "cayde-stash")
}

// Use the ordinary current/Started collector, allowing its actual write error to
// be asserted by the frozen-publication control rather than hidden by a helper.
func (trial *requiredUniqueActorTrial) admitWithError(t *testing.T) error {
	t.Helper()
	trial.serial++
	s := trial.serving.sessions[1]
	core := s.selectedCore
	s.restorationWire().current = &bubbleReference{Index: 8, Ordinal: 8, Kind: 1}
	core.PhaseScenes.observeCurrent(*s.restorationWire().current)
	if _, err := core.buildDestinationSensorSnapshot(8, true, true); err != nil {
		return err
	}
	ready := startupPlayerSensorRequest(t, NewSelectedAccountRequest(s.serviceToken, SAKind06, nil, 0), core.primaryPlayerSensorKey(), 1, 40000+trial.serial, true, true)
	if _, err := s.destinationCoreSensorFeedback(ready); err != nil {
		return err
	}
	a := trial.serving.activity
	a.mu.Lock()
	defer a.mu.Unlock()
	if err := a.input(trial.serving.ctx, s, ready); err != nil {
		return err
	}
	return a.drain(trial.serving.ctx)
}

func runRequiredUniqueActorFrozenRecovery(t *testing.T, kind string) {
	synctest.Test(t, func(t *testing.T) {
		trial := newRequiredUniqueActorTrial(t, kind)
		before := trial.actor()
		parent := trial.serving.sessions[1].selectedCore.MissionAuthority[trial.parent]
		trial.sense(t, *before.Generation, 8, false)
		trial.sense(t, *before.Generation, 0, true)
		trial.restartObserver(t)
		mark := trial.serving.PopulationMark()
		trial.serving.connections[1].fail.Store(true)
		err := trial.admitWithError(t)
		if err == nil {
			t.Fatal("frozen actor restore did not exercise failed selected write")
		}
		if !reflect.DeepEqual(before, trial.actor()) || len(trial.serving.PopulationObservations()) != mark {
			t.Fatal("failed write advanced published actor or created a false writer receipt")
		}
		snapshot := trial.serving.activity.game.Snapshot()
		if snapshot.State[trial.pendingFlag] != nil || len(snapshot.Pending) == 0 {
			t.Fatal("recovery command was not durable after consuming its one-time intent", snapshot.Pending)
		}
		trial.serving.connections[1].fail.Store(false)
		a := trial.serving.activity
		a.mu.Lock()
		err = a.drain(trial.serving.ctx)
		a.mu.Unlock()
		if err != nil {
			t.Fatal(err)
		}
		after := trial.actor()
		if after.Generation == nil || *after.Generation != *before.Generation+1 || !reflect.DeepEqual(parent, trial.serving.sessions[1].selectedCore.MissionAuthority[trial.parent]) {
			t.Fatal("exact frozen retry omitted or repeated target-only allocation", before, after)
		}
		trial.assertWriter(t, *after.Generation)
		trial.serving.Refresh(t, 1)
		if !reflect.DeepEqual(after, trial.actor()) || trial.serving.activity.game.Snapshot().State[trial.earnedFlag] == true {
			t.Fatal("refresh repeated recovery or fabricated required death")
		}
	})
}

func TestCaydeStashUniqueActorFrozenRecovery(t *testing.T) {
	t.Parallel()
	runRequiredUniqueActorFrozenRecovery(t, "cayde-stash")
}

func runRequiredUniqueActorProjectionIsolation(t *testing.T, kind string) {
	var state map[string]any
	var effect, earnedFlag string
	var project func(string, map[string]any) ([]storySensorCommand, error)
	if kind == "cayde-stash" {
		state = map[string]any{"phase": "boss", "scene": "spire", "bridgePowered": true}
		effect, earnedFlag, project = "echo-recover", "bossDead", caydeStashPopulation
	} else {
		state = map[string]any{"phase": "tank", "scene": "hull", "beaconPlaced": true, "coreDead": map[string]any{"breech": true, "passage": true, "wall": true}}
		effect, earnedFlag, project = "goliath-recover", "tankDead", theDreadnaughtPopulation
	}
	batch, err := project(effect, state)
	if err != nil || len(batch) != 1 || batch[0].Family != 2 || !batch[0].Restart || batch[0].ResumeAllocation {
		t.Fatal("recovery changed parent/support or omitted target-only restart", batch, err)
	}
	for _, change := range []map[string]any{{"scene": "foreign"}, {"phase": "travel"}, {"completed": true}, {earnedFlag: true}} {
		altered := map[string]any{}
		for key, value := range state {
			altered[key] = value
		}
		for key, value := range change {
			altered[key] = value
		}
		if _, err := project(effect, altered); err == nil {
			t.Fatal("recovery escaped current unearned phase", change)
		}
	}
}

func TestCaydeStashUniqueActorProjectionIsolation(t *testing.T) {
	t.Parallel()
	runRequiredUniqueActorProjectionIsolation(t, "cayde-stash")
}

// Combat can acquire a quest regardless of which actor assertion follows it.
// Require the real inventory publication to finish, independently of whether a
// particular generated account happens to receive a drop in this trial.
func TestRequiredUniqueActorTrialDeliversQuestUpdates(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		trial := newRequiredUniqueActorTrial(t, "cayde-stash").serving
		account, character, err := trial.main.accountProjectionState(trial.ctx)
		if err != nil {
			t.Fatal(err)
		}
		err = trial.main.publishCurrentQuestMutation(trial.ctx, account.ID, character.ID, db.QuestVendorActionResult{CharacterID: character.ID, NativeValuesUpdated: true})
		if err != nil {
			t.Fatal(err)
		}
		trial.main.mu.Lock()
		published := len(trial.main.resourceSequences) != 0
		trial.main.mu.Unlock()
		if !published {
			t.Fatal("quest update returned without publishing resource revisions")
		}
	})
}
