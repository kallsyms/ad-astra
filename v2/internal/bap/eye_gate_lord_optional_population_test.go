package bap

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func gateLordOptionalTriggerRequest(t *testing.T, primary *Session, key StorySensorKey, serial uint32) SelectedAccountRequest {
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

func TestEyeGateLordOptionalProjectionRetainsActualMandatorySummitPath(t *testing.T) {
	gateLordTestDefinition(t)
	main := newPeerPublicationSession(t, NewRegistry(), nil, t.Name())
	main.outbound = make(chan outboundBatch, 8)
	startTriggerAdmissionWriter(t, main)
	if _, err := main.resourceActivity.selectActivity(eyeGateLordSelection); err != nil {
		t.Fatal(err)
	}
	if err := main.selectMissionInstance(t.Context(), true, 1, eyeGateLordSelection); err != nil {
		t.Fatal(err)
	}
	activity := main.missionInstance()
	t.Cleanup(activity.cancelMissionDeadline)
	// Only the already-accepted earlier combat/scan is a policy fixture. Steps
	// admission, optional reports, publication and summit C12 use actual handlers.
	send := func(kind string, data map[string]any) {
		t.Helper()
		if data == nil {
			data = map[string]any{}
		}
		before := activity.game.Snapshot()
		data["scene"], data["epoch"], data["observationEpoch"] = before.State["scene"], before.State["sceneEpoch"], before.State["observationEpoch"]
		if err := activity.game.Dispatch(t.Context(), game.Event{ID: fmt.Sprintf("earned-prefix-%d", before.Revision), Type: kind, Data: data}); err != nil {
			t.Fatal(err)
		}
	}
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "citadel"})
	send("strike.squad", map[string]any{"name": "conflux-guards", "sequence": 1, "generation": 1, "authorityGeneration": 1, "quota": []int{1, 2}, "consumedByTemplate": []int{1, 2}})
	send("strike.interaction", map[string]any{"name": "scan-node", "token": gateLordScanToken, "serial": 1, "authorityGeneration": 1})
	send("strike.scene.ready", map[string]any{"id": "campus"})
	actors := map[string]any{}
	for _, name := range []string{"gate-pocket", "gate-01", "gate-02", "gate-03", "gate-05", "gate-06"} {
		actors[name] = map[string]any{"generation": 1, "liveSequence": 2, "retiredZeroSequence": 3}
	}
	send("strike.actor.cohort.dead", map[string]any{"id": "transfer-gates", "trusted": true, "authorityGeneration": 1, "terminalSerials": []int{10, 11, 12, 13, 14, 15}, "actors": actors})
	send("strike.squad", map[string]any{"name": "hydra", "sequence": 1, "generation": 1, "authorityGeneration": 1, "quota": []int{1}, "consumedByTemplate": []int{1}})
	if activity.game.Snapshot().State["campusCleared"] != true {
		t.Fatal("earlier-policy fixture did not earn Campus")
	}
	if err := activity.game.Drain(t.Context(), func(game.Command) error { return nil }); err != nil {
		t.Fatal(err)
	}
	primary, join := admitTriggerReporter(t, main, "gate-lord-optional-primary", 1901)
	runTriggerAdmissionRequest(t, primary, NewSelectedAccountRequest(primary.serviceToken, SASendClientHeartbeat, []byte{0}, 0))
	runTriggerAdmissionRequest(t, primary, movieCurrentRequest(join, 24, 0x2ea8fb98))
	runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, join, primary.selectedCore.primaryPlayerSensorKey(), 3, 1, true, true))
	runTriggerAdmissionRequest(t, primary, movieCurrentRequest(join, 104, EmptyDefinitionHash))
	runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, join, primary.selectedCore.primaryPlayerSensorKey(), 13, 2, true, true))
	if activity.game.Snapshot().State["phase"] != "ascend-steps" {
		t.Fatal("actual Steps admission did not reach the earned ascent", activity.game.Snapshot().State)
	}
	scenes, err := eyeGateLordSpec().resolve()
	if err != nil {
		t.Fatal(err)
	}
	keys := map[string]StorySensorKey{}
	for key, binding := range scenes[104].bindings {
		keys[binding.ID] = key
	}
	assertSummit := func(enabled bool) {
		t.Helper()
		state, ok := primary.selectedCore.MissionAuthority[keys["top-stairs"]].(TriggerInitialState)
		if !ok || state.Enabled != enabled {
			t.Fatal("optional projection changed the mandatory summit trigger", state, enabled)
		}
		if _, err := primary.selectedCore.destinationSensorSnapshot(104, false); err != nil {
			t.Fatal("actual serving snapshot failed", err)
		}
	}
	assertSummit(true)
	for index, id := range []string{"steps-top", "steps-mid"} {
		runTriggerAdmissionRequest(t, primary, gateLordOptionalTriggerRequest(t, primary, keys[id], uint32(100+index)))
		assertSummit(true)
	}
	if state := activity.game.Snapshot().State; state["stepsMidReached"] != true || state["stepsTopReached"] != true {
		t.Fatal("actual reordered optional C12 reports were not accepted", state)
	}
	runTriggerAdmissionRequest(t, primary, gateLordOptionalTriggerRequest(t, primary, keys["top-stairs"], 102))
	if state := activity.game.Snapshot().State; state["phase"] != "summon" || state["topReached"] != true || state["summoned"] == true {
		t.Fatal("actual mandatory summit path was trapped by optional projection", state)
	}
	assertSummit(false)
	monitor, ok := primary.selectedCore.MissionAuthority[keys["pillar"]].(PlayerMonitorState)
	if !ok || monitor.Filter != nullSensorReference() {
		t.Fatal("summit lost the existing native participant occupancy filter", monitor)
	}
}

func TestEyeGateLordOptionalAscentSourceVolumesAndLocalRoutes(t *testing.T) {
	blob, err := os.ReadFile("testdata/eye-of-a-gate-lord-optional-steps-source.json")
	if err != nil {
		t.Fatal(err)
	}
	var raw archiveSourceFixture
	if err := json.Unmarshal(blob, &raw); err != nil {
		t.Fatal(err)
	}
	var source struct {
		Triggers []struct {
			Config           string `json:"config_tag"`
			Offset           int    `json:"descriptor_offset"`
			Index            int    `json:"index"`
			ReferenceOffsets []int  `json:"reference_offsets"`
		} `json:"triggers"`
		Volumes []struct {
			Key              string `json:"key"`
			Config           string `json:"config_tag"`
			Offset           int    `json:"offset"`
			Minimum, Maximum [3]float32
		} `json:"volumes"`
		FiringAreas struct {
			Sets []struct {
				Members []struct {
					Area       string `json:"area"`
					Unresolved string `json:"unresolved"`
				} `json:"members"`
			} `json:"sets"`
		} `json:"firing_areas"`
	}
	if err := json.Unmarshal(blob, &source); err != nil {
		t.Fatal(err)
	}
	if len(source.Triggers) != 2 || len(source.FiringAreas.Sets) != 3 {
		t.Fatal("incomplete independent ascent source")
	}
	scenes, err := eyeGateLordSpec().resolve()
	if err != nil {
		t.Fatal(err)
	}
	for _, trigger := range source.Triggers {
		if raw.word(t, trigger.Config, trigger.Offset+36) != gateLordSteps || raw.word(t, trigger.Config, trigger.Offset+40) != uint32(29<<24|trigger.Index) || len(trigger.ReferenceOffsets) != 1 {
			t.Fatal("ascent trigger borrowed a foreign controller", trigger.Index)
		}
		ref := trigger.ReferenceOffsets[0]
		if raw.word(t, trigger.Config, ref) != gateLordSteps || raw.word(t, trigger.Config, ref+4)>>24 != 58 {
			t.Fatal("ascent trigger lost its authored volume")
		}
		binding := scenes[104].bindings[StorySensorKey{gateLordSteps, 29, trigger.Index}]
		if binding.ID != "steps-mid" && binding.ID != "steps-top" || binding.sourceRole() != 1 {
			t.Fatal("actual adapter lacks source-owned ascent trigger", binding)
		}
	}
	for _, volume := range source.Volumes {
		for axis := range 3 {
			minimum := math.Float32frombits(raw.word(t, volume.Config, volume.Offset+160+axis*4))
			maximum := math.Float32frombits(raw.word(t, volume.Config, volume.Offset+176+axis*4))
			if minimum != volume.Minimum[axis] || maximum != volume.Maximum[axis] || minimum >= maximum {
				t.Fatal("source 3D volume bounds differ", volume.Key)
			}
		}
	}
	for _, set := range source.FiringAreas.Sets {
		for _, member := range set.Members {
			if member.Area == "" || member.Unresolved != "" {
				t.Fatal("optional ascent chose an unresolved external AI route")
			}
		}
	}
}

func TestEyeGateLordOptionalAscentColdSnapshotOwnEntryAndFinalSnapshotRetirement(t *testing.T) {
	definition := activityDefinitions[eyeGateLordSelection]
	core := &selectedAccountCore{Catalog: definition.Catalog, Selection: eyeGateLordSelection, Definition: definition.Global, Role: SelectedAccountPrimaryStream, PlayerCharacterKey: 0x2000000011f35ec8}
	body, err := core.destinationSensorSnapshot(104, true)
	if err != nil {
		t.Fatal("actual cold Steps snapshot failed", err)
	}
	if len(body) == 0 {
		t.Fatal("empty cold snapshot")
	}
	for _, index := range []int{63, 65} {
		value, ok := core.MissionAuthority[StorySensorKey{gateLordSteps, 29, index}].(TriggerInitialState)
		if !ok || value.Enabled {
			t.Fatal("cold admission armed unearned ascent", index)
		}
	}
	for _, tc := range []struct {
		id    string
		state map[string]any
		want  int16
	}{
		{"steps-mid", map[string]any{"scene": "steps", "phase": "ascend-steps", "stepsMidReached": true}, 0},
		{"steps-mid", map[string]any{"scene": "steps", "phase": "ascend-steps", "campusCleared": true}, 0},
		{"steps-top", map[string]any{"scene": "steps", "phase": "ascend-steps", "campusCleared": true, "stepsTopReached": true}, 1},
		{"steps-mid", map[string]any{"scene": "steps", "phase": "summon", "campusCleared": true, "stepsMidReached": true}, 1},
		{"steps-mid", map[string]any{"scene": "steps", "phase": "summon", "campusCleared": true, "stepsMidReached": true, "clearedGroups": map[string]any{"sq_mid_hill_snipers": true}}, 0},
	} {
		commands, err := gateLordPopulation(tc.id, tc.state)
		if err != nil {
			t.Fatal(err)
		}
		missionPolicyRecords(t, core, commands)
		index := 34
		if tc.id == "steps-top" {
			index = 35
		}
		state := core.MissionAuthority[StorySensorKey{gateLordSteps, 1, index}].(SquadSensorState)
		if state.DesiredMemberCounts == nil || len(*state.DesiredMemberCounts) != 1 || (*state.DesiredMemberCounts)[0] != tc.want {
			t.Fatal("own entry, partial clear or summon-stage retention differs", tc.id, tc.state)
		}
	}
	// Queued approach effects can project using the later boss snapshot. They
	// must all withdraw demand, even when their source entry flags remain set.
	final := map[string]any{"scene": "steps", "phase": "kill-gate-lord", "campusCleared": true, "stepsMidReached": true, "stepsTopReached": true, "summoned": true}
	for _, id := range []string{"steps-top", "steps-mid", "boss", "finished"} {
		commands, err := gateLordPopulation(id, final)
		if err != nil {
			t.Fatal(err)
		}
		missionPolicyRecords(t, core, commands)
		for _, index := range []int{34, 35} {
			value := core.MissionAuthority[StorySensorKey{gateLordSteps, 1, index}].(SquadSensorState)
			if value.DesiredMemberCounts != nil && (*value.DesiredMemberCounts)[0] != 0 {
				t.Fatal("a queued approach effect respawned support after summon", id, index)
			}
		}
	}
	if _, err := core.destinationSensorSnapshot(104, false); err != nil {
		t.Fatal("serving source routes did not serialize", err)
	}
}
