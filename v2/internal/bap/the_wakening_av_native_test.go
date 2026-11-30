package bap

import (
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"slices"
	"testing"
)

func wakeningAVTerminal(t *testing.T, trial *wakeningAVTrial, combatant, member, serial uint32) SelectedAccountRequest {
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
	for _, word := range [][2]uint32{{0x91f04fce, combatant}, {0x5cfe4c22, member}} {
		matches, offset := 0, 0
		for bit := 0; bit+32 <= len(incident.Payload)*8; bit++ {
			if readMSBUintBits(incident.Payload, bit, 32) == uint64(word[0]) {
				matches++
				offset = bit
			}
		}
		if matches != 1 {
			t.Fatal("independent native identity word not unique", fmt.Sprintf("%08x", word[0]), matches)
		}
		writeMSBUintBits(incident.Payload, offset, 32, uint64(word[1]))
	}
	writeMSBUintBits(incident.Payload, 0, 32, uint64(serial))
	report, err := DecodeCombatIncident(incident)
	if err != nil || report.Context.Header.Subject.Key != trial.sessions[1].selectedCore.Join.Identity.CharacterKey || report.Victim.Identity.CombatantNameHash == nil || *report.Victim.Identity.CombatantNameHash != combatant || report.Victim.Unknown10 == nil || *report.Victim.Unknown10 != member {
		t.Fatal("rebound native identities changed", err)
	}

	request.Body, err = incident.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	request.ServiceToken = trial.sessions[1].serviceToken
	return request
}

func (trial *wakeningAVTrial) nativeActor(t *testing.T, index int, sequence uint32, retired bool) {
	t.Helper()
	session := trial.sessions[1]
	key := StorySensorKey{wakeningSelection, 2, index}
	actor := session.selectedCore.MissionAuthority[key].(ActorSensorState)
	if actor.Generation == nil || !actor.Enabled {
		t.Fatal("no published actor allocation", key)
	}
	vitality := uint64(14)
	if retired {
		vitality = 0
	}
	trial.native(t, NewSelectedAccountRequest(session.serviceToken, SAKind06, aKellRisingActorSense(t, key, *actor.Generation, sequence, vitality, retired), 0))
}

func TestWakeningAVNativeFourWakerWholeProofAndRecovery(t *testing.T) {
	for _, order := range []string{"interleaved", "all-terminals-first", "observation-reset"} {
		t.Run(order, func(t *testing.T) {
			trial := wakeningAVChamber(t, "wakers")
			keys := []int{37, 39, 41, 43}
			for _, index := range keys {
				trial.nativeActor(t, index, 100, false)
			}
			serial := uint32(9000)
			if order == "observation-reset" {
				trial.native(t, wakeningAVWakerTerminal(t, trial, serial))
				trial.nativeActor(t, 37, 101, true)
				before := trial.population(t)
				trial.resume(t, "native-waker-proof-lost")
				trial.enter(t, "chamber", 80)
				after := trial.population(t)
				for _, index := range keys {
					key := StorySensorKey{wakeningSelection, 2, index}
					if after[key].Generation != before[key].Generation+1 {
						t.Fatal("lost partial native proof left a retired Waker", key, before[key], after[key])
					}
				}
				// Prior transport occurrence cannot become this generation's kill.
				trial.native(t, wakeningAVWakerTerminal(t, trial, serial))
				for _, index := range keys {
					trial.nativeActor(t, index, 200, false)
				}
				serial += 100
			}
			for n, index := range keys {
				trial.native(t, wakeningAVWakerTerminal(t, trial, serial+uint32(n)+1))
				if order != "all-terminals-first" {
					trial.nativeActor(t, index, 301, true)
				}
				if n < 3 && trial.activity.game.Snapshot().State["wakersCleared"] == true {
					t.Fatal("partial repeated tuple invented whole clear")
				}
			}
			if order == "all-terminals-first" {
				for n, index := range keys {
					trial.nativeActor(t, index, 301, true)
					if n < 3 && trial.activity.game.Snapshot().State["wakersCleared"] == true {
						t.Fatal("missing retirement accepted")
					}
				}
			}
			if state := trial.activity.game.Snapshot().State; state["wakersCleared"] != true || state["phase"] != "soul" {
				t.Fatal("four current native terminals/getters did not earn Soul", state, trial.activity.actorCohorts["wakers"])
			}
			before := trial.population(t)
			trial.resume(t, "whole-earned")
			trial.enter(t, "chamber", 80)
			after := trial.population(t)
			for _, index := range keys {
				key := StorySensorKey{wakeningSelection, 2, index}
				if after[key].ActorEnabled || after[key].Generation != before[key].Generation {
					t.Fatal("earned whole cohort recreated", key)
				}
			}
			// Surviving Soul keeps its full published command revision on Resume.
			soul := StorySensorKey{wakeningSelection, 2, 112}
			if after[soul].Generation != before[soul].Generation || after[soul].ActorCommandRevision != before[soul].ActorCommandRevision {
				t.Fatal("Resume replayed Soul AI commands", before[soul], after[soul])
			}
		})
	}
}

func TestWakeningAVNativeUniqueBossRetiredProofLossRequiresFreshKill(t *testing.T) {
	for _, phase := range []string{"ogre", "soul"} {
		t.Run(phase, func(t *testing.T) {
			trial := wakeningAVChamber(t, phase)
			index, combatant, member := 33, uint32(0x2f11592a), uint32(0xce573cc0)
			if phase == "soul" {
				index, combatant, member = 112, 0x1ac2fd43, 0x14f87720
			}
			trial.nativeActor(t, index, 500, false)
			trial.nativeActor(t, index, 501, true) // Retirement alone is not a kill.
			before := trial.population(t)
			trial.resume(t, "native-unpaired-"+phase)
			trial.enter(t, "chamber", 80)
			key := StorySensorKey{wakeningSelection, 2, index}
			after := trial.population(t)
			if after[key].Generation != before[key].Generation+1 {
				t.Fatal("retired unique required boss cannot recover", before[key], after[key])
			}
			trial.native(t, wakeningAVTerminal(t, trial, combatant, member, 16001)) // No new-generation live baseline.
			if state := trial.activity.game.Snapshot().State; state["completed"] == true || phase == "ogre" && state["ogreCleared"] == true {
				t.Fatal("unacknowledged new actor inherited terminal")
			}
			trial.nativeActor(t, index, 600, false)
			trial.native(t, wakeningAVTerminal(t, trial, combatant, member, 16002))
			trial.nativeActor(t, index, 601, true)
			state := trial.activity.game.Snapshot().State
			if phase == "ogre" && state["ogreCleared"] != true || phase == "soul" && state["completed"] != true {
				t.Fatal("fresh required native boss cannot complete", state)
			}
		})
	}
}

func TestWakeningAVNativeRouteOwnershipAndPublication(t *testing.T) {
	for _, name := range []string{"ordinary", "unpublished", "unstarted", "foreign-selection", "stale-load", "missing-authority"} {
		t.Run(name, func(t *testing.T) {
			trial := newWakeningAVTrial(t)
			trial.start(t)
			trial.enter(t, "temple", 24)
			session := trial.sessions[1]
			core := session.selectedCore
			key := StorySensorKey{wakeningTemple, 29, 36}
			switch name {
			case "unpublished":
				core.Published = false
			case "unstarted":
				core.Story.Started = false
			case "foreign-selection":
				core.Selection = worldsGraveSelection
			case "stale-load":
				core.Load.Epoch++
			case "missing-authority":
				delete(core.MissionAuthority, key)
			}
			request := wakeningAVTriggerRequest(t, trial, key, 18001, core.Join.Identity.CharacterKey)
			if name == "ordinary" {
				trial.native(t, request)
			} else {
				// Registered collector boundary; full ingress can reject sooner.
				trial.activity.mu.Lock()
				err := trial.activity.policy.Adapter.Input(trial.ctx, trial.activity, session, request)
				trial.activity.mu.Unlock()
				if err != nil && !errors.Is(err, io.ErrClosedPipe) && !errors.Is(err, errStoryStreamPending) {
					t.Fatal(err)
				}
			}
			if earned := trial.activity.game.Snapshot().State["templeStages"].(map[string]any)["temple-bowl"] == true; earned != (name == "ordinary") {
				t.Fatal("route ignored published owning admission", name, earned)
			}
		})
	}
}

func TestWakeningAVPreparedRouteEnableRequiresSuccessfulWrite(t *testing.T) {
	trial := newWakeningAVTrial(t)
	trial.start(t)
	trial.enter(t, "temple", 24)
	session := trial.sessions[1]
	key := StorySensorKey{wakeningTemple, 29, 36}
	command := theWakeningTrigger(wakeningTemple, "pt_bowl", false)
	project := func(id string) error {
		trial.activity.mu.Lock()
		defer trial.activity.mu.Unlock()
		return trial.activity.projectStoryCommands(trial.ctx, id, []storySensorCommand{command})
	}
	if err := project("wakening-disable"); err != nil {
		t.Fatal(err)
	}
	trial.connections[1].fail.Store(true)
	command.State = TriggerInitialState{Enabled: true}
	if err := project("wakening-unwritten"); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal("missing failed write", err)
	}
	input := func(serial uint32) {
		t.Helper()
		trial.activity.mu.Lock()
		err := trial.activity.policy.Adapter.Input(trial.ctx, trial.activity, session, wakeningAVTriggerRequest(t, trial, key, serial, session.selectedCore.Join.Identity.CharacterKey))
		trial.activity.mu.Unlock()
		if err != nil && !errors.Is(err, io.ErrClosedPipe) && !errors.Is(err, errStoryStreamPending) {
			t.Fatal(err)
		}
	}
	input(19001)
	if trial.activity.game.Snapshot().State["templeStages"].(map[string]any)["temple-bowl"] == true {
		t.Fatal("prepared enable earned stage")
	}
	trial.connections[1].fail.Store(false)
	if err := project("wakening-unwritten"); err != nil {
		t.Fatal(err)
	}
	input(19002)
	if trial.activity.game.Snapshot().State["templeStages"].(map[string]any)["temple-bowl"] != true {
		t.Fatal("published enable failed")
	}
	before := trial.activity.game.Snapshot().Revision
	input(19002)
	if trial.activity.game.Snapshot().Revision != before {
		t.Fatal("duplicate input changed stage")
	}
}
func wakeningAVWakerTerminal(t *testing.T, trial *wakeningAVTrial, serial uint32) SelectedAccountRequest {
	t.Helper()
	fixture := loadDarkbladeTerminalFixture(t)
	source, err := hex.DecodeString(fixture.Frames[5].RequestBodyHex)
	if err != nil {
		t.Fatal(err)
	}
	combatant, member := uint32(0xd0c26567), uint32(0xf1f5294a)
	incident, err := DecodeStoryIncident(source)
	if err != nil {
		t.Fatal(err)
	}
	reader := newBubbleReader(incident.Payload)
	readCombatContext(reader)
	readCombatActor(reader)
	reader.u(3)
	if !reader.bit() {
		t.Fatal("independent victim has no combatant identity")
	}
	combatantOffset := reader.Position
	reader.u(32)
	reader.u(3)
	reader.u(2)
	reader.u(6)
	reader.u(2)
	if reader.bit() {
		reader.u(32)
	}
	if !reader.bit() {
		t.Fatal("independent victim has no member identity")
	}
	memberOffset := reader.Position
	reader.u(32)
	if reader.err != nil {
		t.Fatal(reader.err)
	}
	writeMSBUintBits(incident.Payload, combatantOffset, 32, uint64(combatant))
	writeMSBUintBits(incident.Payload, memberOffset, 32, uint64(member))
	report, err := DecodeCombatIncident(incident)
	if err != nil || !authoredStrikeOrdinaryActorKillReport(incident, report) ||
		*report.Victim.Identity.CombatantNameHash != combatant || *report.Victim.Unknown10 != member {
		t.Fatal("counterfactual source identity failed complete typed decoding", err)
	}
	raw, err := incident.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	// Existing schema-span helper changes only the decoded map and serial.
	request := risingTideEncodeTerminalContext(t, raw, 10, serial)
	request.ServiceToken = trial.sessions[1].serviceToken
	return request
}

func TestWakeningAVNativeCancelledWipePartialProof(t *testing.T) {
	trial := wakeningAVChamber(t, "wakers")
	keys := []int{37, 39, 41, 43}
	for _, index := range keys {
		trial.nativeActor(t, index, 100, false)
	}
	trial.native(t, wakeningAVWakerTerminal(t, trial, 20001))
	trial.nativeActor(t, 37, 101, true)
	state := trial.activity.game.Snapshot().State
	trial.send(t, "combat.report", map[string]any{"kind": "death", "checkpointWipe": true, "checkpointTarget": map[string]any{"scene": "chamber", "phase": state["phase"], "index": 80, "epoch": state["sceneEpoch"]}})
	// Real C06 during a pending wipe can invalidate the private proof's
	// eligibility. Cancellation must not leave an impossible finite cohort.
	trial.nativeActor(t, 39, 102, false)
	trial.send(t, "player.respawned", map[string]any{"checkpointCancelled": true})
	for n, index := range keys[1:] {
		trial.native(t, wakeningAVWakerTerminal(t, trial, uint32(20002+n)))
		trial.nativeActor(t, index, 103, true)
	}
	if trial.activity.game.Snapshot().State["wakersCleared"] != true {
		t.Fatal("cancelled wipe lost partial native cohort proof")
	}
}

func TestWakeningAVSourceSpeechWaitsForOwnVolume(t *testing.T) {
	trial := wakeningAVChamber(t, "twist")
	if got := trial.sequence(t, 9); got.Marker != SequenceStoppedMarker {
		t.Fatal("selection speech preceded owned volume", got)
	}
	trial.send(t, "strike.trigger", map[string]any{"name": "deck_approach"})
	if got := trial.sequence(t, 10); got.Marker != SequenceStoppedMarker {
		t.Fatal("future deck report banked speech", got)
	}
	session := trial.sessions[1]
	trial.native(t, wakeningAVTriggerRequest(t, trial, StorySensorKey{wakeningPhase, 29, 16}, 27001, session.selectedCore.Join.Identity.CharacterKey))
	first := trial.sequence(t, 9)
	if first.Marker != 0 {
		t.Fatal("owned selection volume lacks its qualified speech", first)
	}
	trial.native(t, wakeningAVTriggerRequest(t, trial, StorySensorKey{wakeningPhase, 29, 16}, 27002, session.selectedCore.Join.Identity.CharacterKey))
	if got := trial.sequence(t, 9); got.StartTick != first.StartTick {
		t.Fatal("repeated source volume replayed finite speech")
	}
	for _, name := range []string{"cave_approach", "hall_approach"} {
		trial.send(t, "strike.trigger", map[string]any{"name": name})
	}
	trial.native(t, wakeningAVTriggerRequest(t, trial, StorySensorKey{wakeningSelection, 29, 208}, 27003, session.selectedCore.Join.Identity.CharacterKey))
	if got := trial.sequence(t, 10); got.Marker != 0 {
		t.Fatal("earned source deck lacks its own speech", got)
	}
}
