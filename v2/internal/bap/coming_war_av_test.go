package bap

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"slices"
	"testing"
	"testing/synctest"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func comingWarAVEscape(t *testing.T) *earnedCheckpointTrial {
	t.Helper()
	trial := newEarnedCheckpointTrial(t, comingWarDefinition(), comingWarSpec())
	trial.send("strike.scene.ready", map[string]any{"id": "impactsite"})
	trial.send("strike.trigger", map[string]any{"name": "enter-base"})
	trial.send("strike.scene.ready", map[string]any{"id": "base"})
	trial.send("strike.trigger", map[string]any{"name": "investigate"})
	trial.send("strike.trigger", map[string]any{"name": "reveal"})
	trial.killFixed(8, "syrok")
	trial.clear("arena-psions-left", "arena-psions-right")
	if trial.runtime.Snapshot().State["phase"] != "escape" {
		t.Fatal("qualified Syrok and both cohorts did not earn escape")
	}
	return trial
}

func TestComingWarAVVolumeBindingsMatchRawIndependentSource(t *testing.T) {
	raw, err := os.ReadFile("testdata/coming-war-av-source.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Triggers []struct {
			Name, RawHex string
			ConfigSHA    string `json:"config_sha256"`
			Raw          string `json:"raw_hex"`
			Index        int
			SceneIndex   int32 `json:"scene_index"`
		}
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	scenes, err := comingWarSpec().resolve()
	if err != nil {
		t.Fatal(err)
	}
	if len(fixture.Triggers) != 8 {
		t.Fatal("incomplete independent outdoor trigger set")
	}
	for _, row := range fixture.Triggers {
		blob, err := hex.DecodeString(row.Raw)
		if err != nil || fmt.Sprintf("%x", sha256.Sum256(blob)) != row.ConfigSHA {
			t.Fatal("raw trigger config integrity", row.Name, err)
		}
		packed := binary.BigEndian.Uint32(blob[380:384])
		key := StorySensorKey{binary.BigEndian.Uint32(blob[376:380]), int(packed >> 24), int(packed & 0xffffff)}
		binding, present := scenes[row.SceneIndex].bindings[key]
		if !present || binding.Name != row.Name || key.Index != row.Index || key.Variant != 29 {
			t.Fatal("new outdoor event is not the independently authored primary trigger", row.Name, key, binding)
		}
		volume := binary.BigEndian.Uint32(blob[452:456])
		if binary.BigEndian.Uint32(blob[448:452]) != key.Key || volume>>24 != 58 {
			t.Fatal("outdoor trigger lost its authored local volume", row.Name)
		}
		wrong := int32(8)
		if row.SceneIndex == 8 {
			wrong = 24
		}
		if _, wrongScene := scenes[wrong].bindings[key]; wrongScene {
			t.Fatal("airfield producer was admitted from the locked base encounter")
		}
	}
}

func TestComingWarAVMusicKeepsConfiguredArityAndNonNullPredicates(t *testing.T) {
	data, err := os.ReadFile("testdata/coming-war-av-source.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Music struct {
			Raw            string `json:"raw_hex"`
			SHA            string `json:"sha256"`
			ParameterCount int    `json:"parameter_count"`
			Choices        []struct {
				ChoiceOffset int `json:"choice_offset"`
				ActionOffset int `json:"action_offset"`
			}
		}
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	blob, err := hex.DecodeString(fixture.Music.Raw)
	if err != nil || fmt.Sprintf("%x", sha256.Sum256(blob)) != fixture.Music.SHA {
		t.Fatal("independent music config integrity", err)
	}
	configured, err := musicControllerFor(comingWarDialogue, "music")
	if err != nil || len(configured.Parameters) != fixture.Music.ParameterCount || len(configured.Parameters) != 1 ||
		configured.Parameters[0].DeclaredMask != 1023 || len(fixture.Music.Choices) != 10 {
		t.Fatal("music authority does not preserve the complete authored one-word vector", err)
	}
	volumes := []uint32{0, 23, 24, 25, 26, 0, 26, 27, 28, 0}
	for index, row := range fixture.Music.Choices {
		registry := binary.BigEndian.Uint32(blob[row.ChoiceOffset+4:])
		packed := binary.BigEndian.Uint32(blob[row.ChoiceOffset+8:])
		if volumes[index] == 0 {
			if registry != 0x811c9dc5 || packed != 0xff00ffff {
				t.Fatal("unconditional authored choice changed", index)
			}
		} else if registry != comingWarDialogue || packed != 58<<24|volumes[index] {
			t.Fatal("valid music volume predicate was treated as an empty reference", index)
		}
		if binary.BigEndian.Uint32(blob[row.ActionOffset:]) != 0x812a761b {
			t.Fatal("music descriptor identity changed between rows", index)
		}
	}
	for _, invalid := range [][]uint32{nil, {0, 0}, {1024}} {
		if _, err := primaryMusicCommand(comingWarDialogue, "music", invalid...); err == nil {
			t.Fatal("omitted, partial or undeclared music vector accepted", invalid)
		}
	}
	if _, err := primaryMusicCommand(comingWarDialogue, "music", 0); err != nil {
		t.Fatal("complete explicit release rejected", err)
	}
}

type comingWarAVServing struct {
	*retailPresentationTrial
	serial int
}

func newComingWarAVServing(t *testing.T) *comingWarAVServing {
	t.Helper()
	return newComingWarAVServingAt(t, nil)
}

func newComingWarAVServingAt(t *testing.T, state map[string]any) *comingWarAVServing {
	t.Helper()
	options := retailPresentationOptions{
		Kind: "coming-war", Selection: comingWarSelection, Scenes: map[int]int32{1: 24},
	}
	if len(state) != 0 {
		options.Scenes[1] = 0
		options.CutoffState = state
		options.CutoffEvidence = []string{"Earned registered mission traversal, Syrok terminal and both arena quotas, source outdoor volume inputs; no controller authority injected"}
	}
	trial := &comingWarAVServing{retailPresentationTrial: newRetailPresentationTrial(t, options)}
	trial.activity.selection = comingWarSelection
	primary := trial.sessions[1]
	// Ordinary resource preparation precedes a real cinematic service request.
	// It does not retire the owned film or manufacture completion.
	trial.main.resourceActivity.prepare(primary.resourceJoinGeneration, primary.selectedCore.Join.ServiceToken)
	return trial
}

func TestComingWarAVColdRestoreAllocatesOnlyEarnedUnclearedWaves(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		earned := comingWarAVEscape(t)
		earned.send("strike.scene.ready", map[string]any{"id": "airfield"})
		earned.send("strike.trigger", map[string]any{"name": "airfield"})
		for _, wave := range []string{"upper", "elevator", "bridge", "exfil"} {
			earned.send("strike.trigger", map[string]any{"name": "airfield-" + wave})
		}
		earned.clear("optional:upper_phalanx_squad")
		trial := newComingWarAVServingAt(t, earned.runtime.Snapshot().State)
		voiceMark := trial.Mark()
		resume := func(id string) {
			t.Helper()
			trial.activity.mu.Lock()
			err := trial.activity.activityAdapter().Resume(t.Context(), trial.activity, id)
			trial.activity.mu.Unlock()
			if err != nil {
				t.Fatal(err)
			}
			trial.scene(t, 0, "airfield")
		}
		resume("coming-war-cold-first-admission")
		core := trial.sessions[1].selectedCore
		for _, index := range []int{4, 7, 13, 17, 19, 15} {
			state, ok := core.MissionAuthority[StorySensorKey{comingWarAirfield, 1, index}].(SquadSensorState)
			if !ok || state.Generation == nil || *state.Generation != 1 || state.DesiredMemberCounts == nil || (*state.DesiredMemberCounts)[0] < 1 {
				t.Fatal("cold admitted route failed to allocate its earned active cohort", index, state)
			}
		}
		cleared := core.MissionAuthority[StorySensorKey{comingWarAirfield, 1, 20}].(SquadSensorState)
		if cleared.DesiredMemberCounts == nil || !slices.Equal(*cleared.DesiredMemberCounts, []int16{0}) ||
			cleared.Generation != nil && *cleared.Generation != 0 {
			t.Fatal("cold restore reallocated a durably cleared cohort", cleared)
		}
		trial.music(t, 448)
		resume("coming-war-retained-second-admission")
		for _, index := range []int{4, 7, 13, 17, 19, 15} {
			state := core.MissionAuthority[StorySensorKey{comingWarAirfield, 1, index}].(SquadSensorState)
			if state.Generation == nil || *state.Generation != 1 {
				t.Fatal("second admission restarted an allocated cohort", index, state)
			}
		}
		trial.AssertNone(t, voiceMark, StorySensorKey{comingWarDialogue, 5, 0}, StorySensorKey{comingWarDialogue, 5, 2},
			StorySensorKey{comingWarDialogue, 5, 4}, StorySensorKey{comingWarDialogue, 5, 5}, StorySensorKey{comingWarDialogue, 5, 11},
			StorySensorKey{comingWarDialogue, 5, 12}, StorySensorKey{comingWarDialogue, 5, 13})
	})
}

func (trial *comingWarAVServing) send(t *testing.T, kind string, values map[string]any) {
	t.Helper()
	trial.serial++
	state := trial.activity.game.Snapshot().State
	data := map[string]any{"scene": state["scene"], "epoch": state["sceneEpoch"],
		"observationEpoch": state["observationEpoch"], "sequence": trial.serial}
	for key, value := range values {
		data[key] = value
	}
	trial.Dispatch(t, game.Event{ID: fmt.Sprintf("coming-av/%d", trial.serial), Type: kind, Data: data})
}

func (trial *comingWarAVServing) scene(t *testing.T, index int32, name string) {
	t.Helper()
	trial.serial++
	session := trial.sessions[1]
	core := session.selectedCore
	session.restorationWire().current = &bubbleReference{Index: index, Ordinal: index, Kind: 1}
	core.PhaseScenes.observeCurrent(*session.restorationWire().current)
	if _, err := core.buildDestinationSensorSnapshot(index, true, true); err != nil {
		t.Fatal(err)
	}
	ready := startupPlayerSensorRequest(t, NewSelectedAccountRequest(session.serviceToken, SAKind06, nil, 0),
		core.primaryPlayerSensorKey(), index>>3, uint32(10001+trial.serial), true, true)
	if _, err := session.destinationCoreSensorFeedback(ready); err != nil {
		t.Fatal(err)
	}
	trial.activity.mu.Lock()
	err := trial.activity.input(trial.ctx, session, ready)
	trial.activity.mu.Unlock()
	if err != nil || trial.activity.game.Snapshot().State["scene"] != name {
		t.Fatal("real Started admission", name, err, trial.activity.game.Snapshot().State)
	}
}

// Native-shaped C12 with an explicitly substituted owned source trigger/player.
// This exercises production ownership, enabled authority and occurrence gates;
// it is a generated contract input, not a retail Coming War packet.
func (trial *comingWarAVServing) trigger(t *testing.T, key StorySensorKey, foreign bool) {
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
	trial.serial++
	character := trial.sessions[1].selectedCore.Join.Identity.CharacterKey
	trigger.Header.Serial = uint32(1000 + trial.serial)
	trigger.Header.Subject = IncidentSubject{Kind: 1, Key: character}
	trigger.Player.CharacterKey = character
	if foreign {
		trigger.Player.CharacterKey++
	}
	trigger.Sensor = SensorReference{Registry: key.Key, Family: int8(key.Variant), Index: int16(key.Index)}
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
	trial.activity.mu.Lock()
	err = trial.activity.input(trial.ctx, trial.sessions[1], NewSelectedAccountRequest(trial.sessions[1].serviceToken, SAIncident, body, 0))
	trial.activity.mu.Unlock()
	if err != nil {
		movie := trial.activity.cinematic
		// A movie load deliberately waits for fresh Current/Ready in scene1.
		// The already-written music release must precede that waiting boundary.
		if !errors.Is(err, errStoryStreamPending) || movie == nil || !movie.loadSent ||
			movie.definition.Scene.Index != 1 || trial.activity.game.Snapshot().State["phase"] != "outro" {
			t.Fatal(err)
		}
	}
}

func (trial *comingWarAVServing) music(t *testing.T, mask uint32) {
	t.Helper()
	mark := trial.MusicMark()
	trial.Refresh(t, 1)
	found := false
	for _, row := range trial.MusicObservations()[mark:] {
		if row.Key != (StorySensorKey{comingWarDialogue, 11, 16}) {
			continue
		}
		found = true
		if !row.Refresh || !slices.Equal(row.State.Arguments, []uint32{mask}) {
			t.Fatal("actual writer changed complete F11 vector", row, mask)
		}
	}
	if !found {
		t.Fatal("actual selected writer omitted F11", mask)
	}
}

func TestComingWarAVRegisteredWriterAndOwnedVolumeControls(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newComingWarAVServing(t)
		trial.music(t, 0)
		trial.send(t, "activity.ready", nil)
		trial.scene(t, 24, "impactsite")
		trial.music(t, 3)
		trial.trigger(t, StorySensorKey{comingWarImpactsite, 29, 25}, false)
		trial.trigger(t, StorySensorKey{comingWarMission, 29, 26}, false)
		trial.scene(t, 8, "base")
		trial.music(t, 14)
		premature := trial.Mark()
		trial.trigger(t, StorySensorKey{comingWarBase, 29, 67}, false)
		trial.AssertNone(t, premature, StorySensorKey{comingWarDialogue, 5, 4})
		trial.trigger(t, StorySensorKey{comingWarBase, 29, 55}, false)
		trial.trigger(t, StorySensorKey{comingWarBase, 29, 67}, false)
		trial.trigger(t, StorySensorKey{comingWarMission, 29, 27}, false)
		trial.trigger(t, StorySensorKey{comingWarMission, 29, 28}, false)
		trial.music(t, 16)
		trial.send(t, "strike.actor", map[string]any{"name": "syrok", "generation": 4, "authorityGeneration": 4, "bodyVitality": 8, "retired": false})
		trial.music(t, 32)
		trial.send(t, "strike.actor.killed", map[string]any{"name": "syrok", "authorityGeneration": 4, "killed": true, "requiresDeathWitness": true})
		trial.send(t, "strike.actor", map[string]any{"name": "syrok", "generation": 4, "authorityGeneration": 4, "bodyVitality": 0, "retired": false})
		for _, name := range []string{"arena-psions-left", "arena-psions-right"} {
			trial.send(t, "strike.squad", map[string]any{"name": name, "generation": 4, "authorityGeneration": 4, "quota": []int{3}, "consumedByTemplate": []int{3}})
		}
		trial.music(t, 448)
		trial.scene(t, 0, "airfield")
		core := trial.sessions[1].selectedCore
		upper := StorySensorKey{comingWarAirfield, 1, 20}
		if state, ok := core.MissionAuthority[upper].(SquadSensorState); ok && state.Generation != nil {
			t.Fatal("outdoor wave was activated before its volume")
		}
		key := StorySensorKey{comingWarAirfield, 29, 63}
		trial.trigger(t, key, true)
		core.MissionAuthority[key] = TriggerInitialState{Enabled: false}
		trial.trigger(t, key, false)
		if state, ok := core.MissionAuthority[upper].(SquadSensorState); ok && state.Generation != nil {
			t.Fatal("foreign or disabled producer earned an outdoor cohort")
		}
		core.MissionAuthority[key] = TriggerInitialState{Enabled: true}
		trial.trigger(t, key, false)
		population, ok := core.MissionAuthority[upper].(SquadSensorState)
		if !ok || population.Generation == nil || population.DesiredMemberCounts == nil || !slices.Equal(*population.DesiredMemberCounts, []int16{1}) {
			t.Fatal("owned source volume did not publish upper Phalanx demand", population)
		}
		generation := *population.Generation
		trial.trigger(t, key, false)
		if got := core.MissionAuthority[upper].(SquadSensorState); got.Generation == nil || *got.Generation != generation {
			t.Fatal("repeat volume restarted its admitted cohort")
		}
		trial.trigger(t, StorySensorKey{comingWarAirfield, 29, 58}, false)
		trial.trigger(t, StorySensorKey{comingWarMission, 29, 29}, false)
		trial.trigger(t, StorySensorKey{comingWarAirfield, 29, 60}, false)
		trial.trigger(t, StorySensorKey{comingWarAirfield, 29, 62}, false)
		knight, ok := core.MissionAuthority[StorySensorKey{comingWarAirfield, 1, 19}].(SquadSensorState)
		if !ok || knight.Generation == nil || knight.DesiredMemberCounts == nil || !slices.Equal(*knight.DesiredMemberCounts, []int16{1}) {
			t.Fatal("final owned volume did not publish the source-matched ordinary Knight", knight)
		}
		for _, index := range []int{0, 2, 4, 5, 11, 12, 13} {
			voice, ok := core.MissionAuthority[StorySensorKey{comingWarDialogue, 5, index}].(SequenceSensorState)
			if !ok || voice.Marker != 0 || voice.StartTick < 0 {
				t.Fatal("earned outdoor voice absent from retained serving authority", index, voice)
			}
			written := false
			for _, row := range trial.Observations() {
				if !row.Refresh && row.Key == (StorySensorKey{comingWarDialogue, 5, index}) && row.State.Marker == 0 {
					written = true
				}
			}
			if !written {
				t.Fatal("successful selected writer omitted an earned voice", index)
			}
		}
		trial.send(t, "strike.squad", map[string]any{"name": "optional:upper_phalanx_squad", "generation": generation,
			"authorityGeneration": generation, "quota": []int{1}, "consumedByTemplate": []int{1}})
		trial.activity.mu.Lock()
		err := trial.activity.activityAdapter().Resume(t.Context(), trial.activity, "coming-war-av-owned-resume")
		trial.activity.mu.Unlock()
		if err != nil {
			t.Fatal(err)
		}
		trial.music(t, 448)
		trial.scene(t, 0, "airfield")
		if got := core.MissionAuthority[upper].(SquadSensorState); got.Generation == nil || *got.Generation != generation ||
			got.DesiredMemberCounts == nil || !slices.Equal(*got.DesiredMemberCounts, []int16{0}) {
			t.Fatal("replacement admission restarted a cleared cohort", got)
		}
		trial.music(t, 448)
		mark := trial.MusicMark()
		trial.trigger(t, StorySensorKey{comingWarMission, 29, 32}, false)
		if trial.activity.game.Snapshot().State["phase"] != "outro" {
			t.Fatal("owned exfil did not retain the authored movie boundary")
		}
		released := false
		for _, row := range trial.MusicObservations()[mark:] {
			if row.Key == (StorySensorKey{comingWarDialogue, 11, 16}) {
				released = slices.Equal(row.State.Arguments, []uint32{0})
			}
		}
		if !released {
			t.Fatal("selected writer did not release music before the movie took ownership")
		}
	})
}

func TestComingWarAVAirfieldRestrictionUsesQualifiedEntranceSpawn(t *testing.T) {
	trial := comingWarAVEscape(t)
	trial.send("strike.scene.ready", map[string]any{"id": "airfield"})
	policy := trial.activity.RespawnRestriction
	if _, restricted := policy.Evaluate(restrictionSceneFixture(t, trial.activity, trial.runtime.Snapshot().State)); restricted {
		t.Fatal("unearned Airfield objective entry was restricted")
	}
	trial.send("strike.trigger", map[string]any{"name": "airfield"})
	state := trial.runtime.Snapshot().State
	if index, restricted := policy.Evaluate(restrictionSceneFixture(t, trial.activity, state)); index != 0 || !restricted {
		t.Fatal("earned ship objective omitted observed outdoor Darkness Zone")
	}
	checkpoint := trial.activity.Checkpoints.Scenes["airfield"]
	if checkpoint.Scene.Index != 0 || checkpoint.Scene.SpawnGroupName != 0xad82cd01 || !slices.Equal(checkpoint.Phases, []string{"ship"}) {
		t.Fatal("outdoor retry does not use native-qualified entrance spawn group", checkpoint)
	}
	trial.send("strike.trigger", map[string]any{"name": "airfield-upper"})
	trial.send("combat.report", map[string]any{"kind": "death", "checkpointWipe": true})
	core, _ := trial.resetRetry(0)
	life := core.MissionAuthority[StorySensorKey{storyCommonRegistry, 16, 3}].(ActivityLifetimeState)
	if life.Phase != ActivityLifetimePlaying || life.PhaseIndex != 5 || life.MapBubble != 0 ||
		life.SpawnOverrideSlice != 0 || life.SpawnGroupName != 0xad82cd01 {
		t.Fatal("actual reset/Playing reconstruction lost the qualified entrance spawn", life)
	}
	if music := core.MissionAuthority[StorySensorKey{comingWarDialogue, 11, 16}].(MusicSensorState); !slices.Equal(music.Arguments, []uint32{448}) {
		t.Fatal("actual reset reconstruction lost the complete music mask", music)
	}
	state = trial.runtime.Snapshot().State
	state["scene"], state["phase"] = "base", "escape"
	if _, restricted := policy.Evaluate(restrictionSceneFixture(t, trial.activity, state)); restricted {
		t.Fatal("earned escape rearmed Darkness in the Keep")
	}
}

// This export comes from the registered script and real mission effects. Step
// clocks label contract input order; they are deliberately not video times.
// The identical driver also runs against the frozen intake production files.
func TestComingWarAVRuntimeDriver(t *testing.T) {
	trial := newEarnedCheckpointTrial(t, comingWarDefinition(), comingWarSpec())
	var emissions, populations, steps []map[string]any
	projected := 0
	record := func(label string) {
		t.Helper()
		snapshot := trial.runtime.Snapshot()
		steps = append(steps, map[string]any{"id": label, "phase": snapshot.State["phase"], "scene": snapshot.State["scene"]})
		for _, command := range snapshot.Pending[projected:] {
			if command.Type != "encounter.activate" && command.Type != "objective.activate" || command.Objective == "strike.retire-cleared" {
				continue
			}
			commands, err := comingWarEffects(command, snapshot.State)
			if err != nil {
				t.Fatal(label, err)
			}
			for _, sensor := range commands {
				key, err := sensor.sensorKey("coming-war")
				if err != nil {
					t.Fatal(err)
				}
				row := map[string]any{"controller_key": fmt.Sprintf("%08x:%d:%d", key.Key, key.Variant, key.Index),
					"controller_name": sensor.Name, "source": label, "scene": snapshot.State["scene"],
					"step_index": trial.serial, "time_us": trial.serial * 1_000_000,
					"clock_kind": "synthetic_contract_step_not_retail_time"}
				switch state := sensor.State.(type) {
				case SequenceSensorState:
					row["marker"], row["arguments"] = state.Marker, state.Arguments
					emissions = append(emissions, row)
				case MusicSensorState:
					row["arguments"] = state.Arguments
					emissions = append(emissions, row)
				case SquadSensorState:
					row["desired_counts"], row["restart"] = state.DesiredMemberCounts, sensor.Restart
					populations = append(populations, row)
				}
			}
		}
		projected = len(snapshot.Pending)
	}
	send := func(label, kind string, data map[string]any) { trial.send(kind, data); record(label) }
	trigger := func(label, name string) { send(label, "strike.trigger", map[string]any{"name": name}) }
	record("ready")
	send("playable-impactsite", "strike.scene.ready", map[string]any{"id": "impactsite"})
	trigger("first-person-evacuation", "evacuation-bridge")
	trigger("early-outdoor-rejected", "airfield-bridge")
	trigger("base-entrance", "enter-base")
	send("base-admission", "strike.scene.ready", map[string]any{"id": "base"})
	trigger("lower-base-reaction", "base-elevator")
	trigger("upper-base-whispers", "base-ceiling")
	trigger("investigation", "investigate")
	trigger("arena-reveal", "reveal")
	send("bound-syrok-engagement", "strike.actor", map[string]any{"name": "syrok", "authorityGeneration": 4, "generation": 4, "bodyVitality": 8, "retired": false})
	trial.killFixed(8, "syrok")
	record("owned-syrok-terminal")
	for _, name := range []string{"arena-psions-left", "arena-psions-right"} {
		send(name, "strike.squad", map[string]any{"name": name, "authorityGeneration": 4, "generation": 4, "quota": []int{3}, "consumedByTemplate": []int{3}})
	}
	send("airfield-admission", "strike.scene.ready", map[string]any{"id": "airfield"})
	trigger("airfield-hallway", "airfield-hallway")
	trigger("earned-ship-objective", "airfield")
	trigger("upper-walkway", "airfield-upper")
	trigger("elevator-descent", "airfield-elevator")
	trigger("bridge-approach", "airfield-bridge")
	trigger("duplicate-bridge", "airfield-bridge")
	trigger("final-platform", "airfield-exfil")
	trigger("owned-exfil", "exfil")
	send("owned-outro-retirement", "coming-war.outro.retired", nil)
	send("results", "mission.countdown.elapsed", nil)
	if trial.runtime.Snapshot().State["phase"] != "postgame" {
		t.Fatal("driver did not retain the owned cinematic retirement/completion gate")
	}
	body, err := json.Marshal(map[string]any{"runtime_kind": "registered_coming_war_contract_driver",
		"presentation_emissions": emissions, "population_emissions": populations, "steps": steps,
		"limits": []string{"Admitted contract inputs are not a gameplay recording", "Step clocks are unregistered to source video", "F11 complete allowed masks do not prove client predicate admission or audible selection"}})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("D1_COMING_WAR_AV_JSON=%s", body)
}
