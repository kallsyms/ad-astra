package bap

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// Complete native C06 frame8449 from the original179 trial,726 bytes.
// SHA256730991b62b8783b8b3042d9b203be400a269de7f09dacf991047775d9d4f7d2c.
// Provenance: captures/ps3/analysis/20261013-shrine-oryx-native-core-blocker/
// complete-native-inner.jsonl. No selector, actor identity or body is rebased.
const shrineCoreCapturedBirthHex = "0030f3e91f40a004a0258c00000000000000070f3e91f40e004e02100000001c3cfa47d02801a87f92c6000000000000" +
	"0003879f48fa07003701080000000e1e7d23e814011c04b18000000000000000e1e7d23e814010404b18000000000000" +
	"000e1e7d23e81400f43fc9630000000000000001c3cfa47d02802287f92c60000000000000003879f48fa0500430ff25" +
	"8c00000000000000070f3e91f40a00921fe4b18000000000000000e1e7d23e814007c04b18000000000000000e1e7d23" +
	"e81400843fc9630000000000000001c3cfa47d02801187f92c60000000000000003879f48fa0b000580000001c000000" +
	"00000000080000000380802a7480000000800000000000000080000000800000000000000080000001800000003f8000" +
	"0000000001c3cfa47d02800787f92c60000000000000003879f48fa0500110ff258c00000000000000070f3e91f40a00" +
	"261fe4b18000000000000000e1e7d23e81400543fc9630000000000000001c3cfa47d02800b87f92c600000000000000" +
	"03879f48fa0500190ff258c00000000000000070f3e91f40a00361fe4b18000000000000000e1e7d23e81400743fc963" +
	"0000000000000001c3cfa47d02801487f92c60000000000000003879f48fa05002b0ff258c00000000000000070f3e91" +
	"f40a005a1fe4b18000000000000000e1e7d23e81400bc3fc9630000000000000001c3cfa47d02801d87f92c600000000" +
	"00000003879f48fa0500310ff259c000000040000000400000000000000070f3e91f40a00661fe4b3800000008000000" +
	"08000000000000000e1e7d23e81400e43fc9630000000000000001c3cfa47d02801f87f92c60000000000000003879f4" +
	"8fa05004b0ff258c00000000000000070f3e91f40a009a1fe4b18000000000000000e1e7d23e82c015e0000000700000" +
	"000000000020000000000000000e1e7d23e82c016600000007000000000000000200000000e020011e00000000000000" +
	"000000000020"

type shrineCoreWitnessTrial struct {
	activity *activityInstance
	primary  *Session
	send     func(string, map[string]any)
	destroy  func(string)
}

func newShrineCoreWitnessTrial(t *testing.T) shrineCoreWitnessTrial {
	t.Helper()
	shrineOryxRegisterForTest(t)
	main := newPeerPublicationSession(t, NewRegistry(), nil, t.Name())
	main.outbound = make(chan outboundBatch, 8)
	startTriggerAdmissionWriter(t, main)
	if _, err := main.resourceActivity.selectActivity(shrineOryxSelection); err != nil {
		t.Fatal(err)
	}
	if err := main.selectMissionInstance(t.Context(), true, 1, shrineOryxSelection); err != nil {
		t.Fatal(err)
	}
	activity := main.missionInstance()
	primary, join := admitTriggerReporter(t, main, "shrine-core-primary", 179)
	runTriggerAdmissionRequest(t, primary, NewSelectedAccountRequest(primary.serviceToken, SASendClientHeartbeat, []byte{0}, 0))
	core := primary.selectedCore
	runTriggerAdmissionRequest(t, primary, movieCurrentRequest(join, 8, EmptyDefinitionHash))
	runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, join, core.primaryPlayerSensorKey(), 1, 1, true, false))
	runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, join, core.primaryPlayerSensorKey(), 1, 2, true, true))

	send := func(kind string, data map[string]any) {
		t.Helper()
		state := activity.game.Snapshot().State
		data["scene"], data["epoch"], data["observationEpoch"] = state["scene"], state["sceneEpoch"], state["observationEpoch"]
		if err := activity.game.Dispatch(t.Context(), game.Event{
			ID: fmt.Sprintf("earned/%d/%s", activity.game.Snapshot().Revision, kind), Type: kind, Data: data,
		}); err != nil {
			t.Fatal(err)
		}
	}
	destroy := func(name string) {
		t.Helper()
		send("strike.actor", map[string]any{"name": name, "sequence": 1, "generation": 1,
			"authorityGeneration": 1, "bodyVitality": 14, "retired": false})
		send("strike.actor.killed", map[string]any{"name": name, "authorityGeneration": 1,
			"killed": true, "requiresDeathWitness": true, "allowsRetiredDeathWitness": true})
		send("strike.actor", map[string]any{"name": name, "sequence": 2, "generation": 1,
			"authorityGeneration": 1, "bodyVitality": 0, "retired": true})
	}
	send("strike.scene.ready", map[string]any{"id": "gatehouse"})
	destroy("frigoris")
	if err := activity.game.Drain(t.Context(), func(game.Command) error { return nil }); err != nil {
		t.Fatal(err)
	}
	var requested SchemaBitWriter
	requested.WriteBit(true)
	writeWorldDelta(&requested, worldAuthority{Requested: &worldReference{bubbleReference: bubbleReference{
		Ordinal: 72, Index: 72, Hash: EmptyDefinitionHash}}, State: resourcePointer(int8(2))})
	runTriggerAdmissionRequest(t, primary, NewSelectedAccountRequest(primary.serviceToken, SAClientAuthoritativeDataUpdate, requested.Bytes(), 0))
	var arrived SchemaBitWriter
	arrived.WriteBit(true)
	writeWorldDelta(&arrived, worldAuthority{Current: &worldReference{bubbleReference: bubbleReference{
		Ordinal: 72, Index: 72, Hash: EmptyDefinitionHash}}, Requested: &worldReference{bubbleReference: bubbleReference{
		Ordinal: -1, Index: -1, Hash: EmptyDefinitionHash}}, State: resourcePointer(int8(0))})
	runTriggerAdmissionRequest(t, primary, NewSelectedAccountRequest(primary.serviceToken, SAClientAuthoritativeDataUpdate, arrived.Bytes(), 0))
	runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, join, core.primaryPlayerSensorKey(), 9, 3, true, false))
	if activity.game.Snapshot().State["scene"] == "shrine" {
		t.Fatal("Shrine Ready-only acquired Started eligibility")
	}
	runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, join, core.primaryPlayerSensorKey(), 9, 4, true, true))
	if activity.game.Snapshot().State["scene"] != "shrine" {
		t.Fatal("normal Current72/Ready9/Started did not admit Shrine")
	}

	return shrineCoreWitnessTrial{activity: activity, primary: primary, send: send, destroy: destroy}
}

func (trial shrineCoreWitnessTrial) defeatSardok(t *testing.T) {
	t.Helper()
	trial.send("strike.trigger", map[string]any{"name": "shrine-approach"})
	for _, name := range []string{"sq_chamber_trooper_a", "sq_chamber_trooper_b"} {
		trial.send("strike.squad", map[string]any{"name": name, "sequence": 1, "generation": 1,
			"authorityGeneration": 1, "quota": []int{1, 1, 1}, "consumedByTemplate": []int{1, 1, 1}})
	}
	trial.send("strike.interaction", map[string]any{"name": "ghost"})
	trial.destroy("sardok")
	if err := trial.activity.drain(t.Context()); err != nil {
		t.Fatal(err)
	}
	if trial.activity.game.Snapshot().State["phase"] != "destroy-shrine" {
		t.Fatal("trusted prerequisite fixture did not reach the final diagnostic")
	}
}

func TestShrineOryxCapturedCoreBirthSurvivesEarnedPhases(t *testing.T) {
	for _, test := range []struct {
		name             string
		prematureRemoval bool
		wantRemoval      bool
	}{
		{name: "current_birth_retained", wantRemoval: true},
		{name: "premature_removal_invalidates_birth", prematureRemoval: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			trial := newShrineCoreWitnessTrial(t)
			body, err := hex.DecodeString(shrineCoreCapturedBirthHex)
			if err != nil {
				t.Fatal(err)
			}
			if got := fmt.Sprintf("%x", sha256.Sum256(body)); got != "730991b62b8783b8b3042d9b203be400a269de7f09dacf991047775d9d4f7d2c" {
				t.Fatal("captured whole native input changed", got)
			}
			batch, err := DecodeStorySense(body)
			if err != nil {
				t.Fatal(err)
			}
			key := StorySensorKey{shrineOryxReactor, 4, 44}
			found := 0
			for _, record := range batch.Records {
				if record.Sensor != key {
					continue
				}
				found++
				object, ok := record.ObjectState()
				if !ok || object.Generation != 1 || !object.HasLiveEntity || record.Sequence != 1 {
					t.Fatal("actual enabled header lost its current live core meaning", record)
				}
				parent, present := object.BoundEntity()
				if !present || parent.HasParent || parent.ParentCharacterKey != 0 {
					t.Fatal("actual unparented getter became absence or a held core", record)
				}
			}
			if found != 1 {
				t.Fatal("captured whole input has no unique core", found)
			}
			runTriggerAdmissionRequest(t, trial.primary, NewSelectedAccountRequest(trial.primary.serviceToken, SAKind06, body, 0))
			state := trial.activity.game.Snapshot().State
			if state["phase"] != "find-shrine" || state["coreLive"] == nil || state["coreRemovalObserved"] == true {
				t.Fatal("actual pre-phase live input was discarded or advanced mission policy", state)
			}
			demand := trial.primary.selectedCore.MissionAuthority[key].(ObjectInitialState)
			sequence := uint32(1)
			absent := func() {
				t.Helper()
				sequence++
				input := carryRecoverySenseBatch(StorySenseRecord{Sensor: key, State: demand.Generation,
					Enabled: false, Sequence: sequence, Values: []StoryValue{{Schema: 0x80800478,
						BoundEntity: &ObjectBoundEntitySenseState{}}}})
				runTriggerAdmissionRequest(t, trial.primary, NewSelectedAccountRequest(trial.primary.serviceToken, SAKind06, input, 0))
			}
			if test.prematureRemoval {
				absent()
				state = trial.activity.game.Snapshot().State
				if state["coreLive"] != nil || state["coreRemovalObserved"] == true {
					t.Fatal("pre-Sardok absence retained a reusable live witness", state)
				}
			}
			trial.defeatSardok(t)
			absent()
			state = trial.activity.game.Snapshot().State
			if (state["coreRemovalObserved"] == true) != test.wantRemoval || state["completed"] == true {
				t.Fatal("phase transition borrowed a missing birth or discarded the retained diagnostic", state)
			}
			for _, command := range trial.activity.game.Snapshot().Pending {
				if command.Type == "activity.complete" || command.Type == "activity.results" || command.Type == "strike.quest.credit" {
					t.Fatal("allocation diagnostic invented a terminal or earned effect", command.Type)
				}
			}
		})
	}
}
