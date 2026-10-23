package bap

import (
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"reflect"
	"testing"
)

type shrineOryxAVPopulation struct {
	Counts           []int16
	Generation, Seed uint64
	ActorEnabled     bool
}

// Read only successful selected-writer records, including generation/seed and
// all F1 demand. Prepared MissionAuthority is never the publication oracle.
func (trial *shrineOryxAVTrial) population(t *testing.T) map[StorySensorKey]shrineOryxAVPopulation {
	t.Helper()
	mark := trial.PopulationMark()
	trial.publish(t)
	out := map[StorySensorKey]shrineOryxAVPopulation{}
	for _, row := range trial.PopulationObservations()[mark:] {
		if row.Role != 1 || row.Record.Bits <= 2 {
			continue
		}
		state := shrineOryxAVPopulation{}
		r := newBubbleReader(row.Record.Data)
		r.bit()
		if !r.bit() {
			continue
		}
		if row.Key.Variant == 1 {
			fields, err := scanSelectedSchemaState(r, 0x8080071e, -1, 0, true)
			if err != nil {
				t.Fatal(err)
			}
			state.Counts = feedbackSquadCounts(t, row.Record)
			state.Generation, state.Seed = fields[5].Value, fields[6].Value
		} else if row.Key.Variant == 2 {
			if _, err := readDevilsLairActorAuthority(row.Record); err != nil {
				t.Fatal(err)
			}
			if r.bit() {
				state.Generation = r.u(31)
			}
			r.u(2)
			r.u(3)
			state.ActorEnabled = r.bit()
		} else {
			continue
		}
		out[row.Key] = state
	}
	return out
}

func (trial *shrineOryxAVTrial) sequence(t *testing.T, index int) SequenceSensorState {
	t.Helper()
	mark := trial.Mark()
	trial.Refresh(t, 1)
	for _, row := range trial.Observations()[mark:] {
		if row.Role == 1 && row.Key == (StorySensorKey{shrineOryxHelper, 5, index}) {
			return row.State
		}
	}
	t.Fatal("successful selected writer omitted sequence", index)
	return SequenceSensorState{}
}

func shrineOryxAVGhost(t *testing.T, owners ...uint64) *shrineOryxAVTrial {
	t.Helper()
	trial := newShrineOryxAVTrial(t, owners...)
	trial.start(t)
	trial.enter(t, "gatehouse", 96)
	trial.destroy(t, "frigoris")
	trial.enter(t, "shrine", 72)
	trial.send(t, "strike.trigger", map[string]any{"name": "shrine-approach"})
	trial.clear(t, "sq_chamber_trooper_a", []int{1, 1, 1})
	trial.clear(t, "sq_chamber_trooper_b", []int{1, 1, 1})
	if trial.activity.game.Snapshot().State["phase"] != "weaken-shrine" {
		t.Fatal("fixture did not earn Ghost prompt")
	}
	return trial
}

func shrineOryxAVTriggerRequest(t *testing.T, trial *shrineOryxAVTrial, key StorySensorKey, serial uint32, owner uint64) SelectedAccountRequest {
	t.Helper()
	var payload SchemaBitWriter
	for _, write := range []func(*SchemaBitWriter) error{
		(SensorIncidentHeader{Serial: serial, Subject: IncidentSubject{Kind: 1, Key: owner}}).write,
		(SensorIncidentPlayer{CharacterKey: owner}).write,
		(SensorReference{key.Key, int8(key.Variant), int16(key.Index)}).write,
	} {
		if err := write(&payload); err != nil {
			t.Fatal(err)
		}
	}
	payload.WriteUint(0, 32)
	body, err := (StoryIncident{Events: []uint16{2665}, Payload: payload.Bytes()}).Marshal()
	if err != nil {
		t.Fatal(err)
	}
	return NewSelectedAccountRequest(trial.sessions[1].serviceToken, SAIncident, body, 0)
}

func TestShrineOryxAVIndependentSourceGeometryPoliciesAndFixedSlots(t *testing.T) {
	raw, err := os.ReadFile("testdata/shrine-oryx-av-source.json")
	if err != nil {
		t.Fatal(err)
	}
	var source struct {
		Routes []struct {
			Key            string
			Variant, Index int
			Name           string
			Config         string `json:"config_tag"`
			Offset         int    `json:"volume_reference_offset"`
			Hex            string `json:"volume_reference_hex"`
			Volume         struct {
				Key              string
				Minimum, Maximum [3]float64
			}
		}
		AIPolicies []struct {
			Registry, Objective string
			Selector, Row       int32
		} `json:"ai_policies"`
		NormalFixedCombatants []struct {
			Registry     string
			ParentIndex  int    `json:"parent_index"`
			MemberHash   string `json:"member_hash"`
			CombatantHex string `json:"combatant_hex"`
		} `json:"normal_fixed_combatants"`
		Performance struct {
			Hex    string `json:"bound_reference_hex"`
			Offset int    `json:"bound_reference_offset"`
		}
	}
	if err := json.Unmarshal(raw, &source); err != nil {
		t.Fatal(err)
	}
	for _, route := range shrineOryxRoutes {
		found := false
		for _, row := range source.Routes {
			if row.Key != fmt.Sprintf("%08x", route.Registry) || row.Name != route.Name {
				continue
			}
			ref, err := hex.DecodeString(row.Hex)
			if err != nil || len(ref) != 8 || row.Offset != 448 || ref[4] != 58 || row.Volume.Key != fmt.Sprintf("%08x:58:%d", binary.BigEndian.Uint32(ref), binary.BigEndian.Uint16(ref[6:])) {
				t.Fatal("route lost independent F58 source", route, row)
			}
			for i := range 3 {
				if row.Volume.Minimum[i] >= row.Volume.Maximum[i] {
					t.Fatal("source geometry inverted")
				}
			}
			found = true
		}
		if !found {
			t.Fatal("route not independently bound", route)
		}
	}
	for _, encounter := range shrineOryxApproaches {
		for _, group := range encounter.Groups {
			found := false
			for _, row := range source.AIPolicies {
				found = found || row.Registry == fmt.Sprintf("%08x", encounter.Registry) && row.Objective == encounter.Objective && row.Selector == group.Selector && row.Row == group.Attachment
			}
			if !found {
				t.Fatal("reconstructed routing uses an undeclared AI policy", group)
			}
		}
	}
	scenes, err := shrineOryxSpec().resolve()
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range source.NormalFixedCombatants {
		matched := false
		for _, scene := range scenes {
			for _, binding := range scene.bindings {
				actor, exists := shrineOryxFixedActors[binding.ID]
				if exists && fmt.Sprintf("%08x", actor.Registry) == row.Registry && actor.SquadIndex == row.ParentIndex {
					if !binding.RequireDeathWitness || fmt.Sprintf("%08x", binding.CombatantHash) != row.CombatantHex || fmt.Sprintf("%08x", binding.MemberNameHash) != row.MemberHash {
						t.Fatal("normal fixed actor lost independent combat/member pairing", row, binding)
					}
					matched = true
				}
			}
		}
		if !matched {
			t.Fatal("source normal fixed actor is not bound", row)
		}
	}
	if source.Performance.Hex != "879f48fa0200001b" || source.Performance.Offset != 444 {
		t.Fatal("Sardok performance owner changed")
	}
	for stage, id := range shrineOryxApproachActors {
		commands, err := shrineOryxApproachCommands(stage, map[string]any{}, false)
		if err != nil {
			t.Fatal(err)
		}
		actor := shrineOryxFixedActors[id]
		for _, command := range commands {
			if command.Registry == actor.Registry && command.Name == actor.Squad {
				state := command.State.(SquadSensorState)
				for _, count := range *state.DesiredMemberCounts {
					if count != 0 {
						t.Fatal("fixed member enabled through dynamic F1 too", id)
					}
				}
			}
		}
	}
	inventory, err := json.Marshal(map[string]any{"approaches": shrineOryxApproaches, "encounters": shrineOryxEncounters, "fixed_actors": shrineOryxFixedActors, "routes": shrineOryxRoutes, "normal_fixed_combatants": shrineOryxApproachCombatants})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("D1_SHRINE_POLICY_JSON=%s", inventory)

}

func TestShrineOryxAVWriterKeepsMusicBeforeDeploymentAndSurvivorsOnResume(t *testing.T) {
	trial := shrineOryxAVGhost(t)
	state := trial.sequence(t, 1)
	if state.Marker != 0 || !reflect.DeepEqual(state.Arguments, []uint32{4}) {
		t.Fatal("Ghost prompt lacks source branch4 before deployment", state)
	}
	if trial.activity.game.Snapshot().State["ghostDeployed"] == true {
		t.Fatal("music fixture already deployed Ghost")
	}
	trial.send(t, "strike.interaction", map[string]any{"name": "ghost"})
	if got := trial.sequence(t, 1); !equalRetailPresentationState(got, state, true) {
		t.Fatal("deployment restarted same reactor music", state, got)
	}
	trial.send(t, "strike.trigger", map[string]any{"name": "reactor-storage"})
	before := trial.population(t)
	parent, actor := StorySensorKey{shrineOryxReactor, 1, 18}, StorySensorKey{shrineOryxReactor, 2, 19}
	if before[parent].Generation == 0 || before[actor].Generation == 0 || !before[actor].ActorEnabled || !reflect.DeepEqual(before[parent].Counts, []int16{0}) {
		t.Fatal("fixed Ogre did not get one independent zero-demand parent", before[parent], before[actor])
	}
	trial.activity.mu.Lock()
	err := trial.activity.policy.Mission.Resume(trial.ctx, trial.activity, "shrine-av-observer")
	trial.activity.mu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	trial.enter(t, "shrine", 72)
	after := trial.population(t)
	for _, key := range []StorySensorKey{parent, actor, {shrineOryxReactor, 1, 13}, {shrineOryxReactor, 1, 28}, {shrineOryxReactor, 2, 27}} {
		if !reflect.DeepEqual(after[key], before[key]) {
			t.Fatal("Resume recreated a surviving owned allocation", key, before[key], after[key])
		}
	}
	if got := trial.sequence(t, 1); !equalRetailPresentationState(got, state, true) {
		t.Fatal("observer reset changed earned music age", state, got)
	}
}

func TestShrineOryxAVNativeRoutePublicationAndOwnershipNegatives(t *testing.T) {
	cases := []string{"ordinary", "unpublished", "unstarted", "foreign-selection", "stale-load", "missing-authority"}
	for _, name := range cases {
		t.Run(name, func(t *testing.T) {
			trial := newShrineOryxAVTrial(t)
			trial.start(t)
			trial.enter(t, "gatehouse", 96)
			session := trial.sessions[1]
			core := session.selectedCore
			key := StorySensorKey{shrineOryxGatehouse, 29, 34}
			owner := core.Join.Identity.CharacterKey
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
			request := shrineOryxAVTriggerRequest(t, trial, key, 3001, owner)
			// The registered collector boundary distinguishes published authority; full
			// ingress can reject invalid fixtures earlier. Ordinary also uses ingress.
			if name == "ordinary" {
				trial.native(t, request)
			} else {
				trial.activity.mu.Lock()
				err := trial.activity.policy.Mission.Input(trial.ctx, trial.activity, session, request)
				trial.activity.mu.Unlock()
				if err != nil && !errors.Is(err, io.ErrClosedPipe) && !errors.Is(err, errStoryStreamPending) {
					t.Fatal(err)
				}
			}
			stages, _ := trial.activity.game.Snapshot().State["approachStages"].(map[string]any)
			if (stages["gate-ledge"] == true) != (name == "ordinary") {
				t.Fatal("route ignored current published/selection admission", name, stages)
			}
		})
	}
}

func TestShrineOryxAVPreparedRouteMustWaitForWholeWrite(t *testing.T) {
	trial := newShrineOryxAVTrial(t)
	trial.start(t)
	trial.enter(t, "gatehouse", 96)
	key := StorySensorKey{shrineOryxGatehouse, 29, 34}
	command := primarySensorCommand(shrineOryxGatehouse, "pt_ledge", 29, TriggerInitialState{Enabled: false})
	project := func(id string) error {
		trial.activity.mu.Lock()
		defer trial.activity.mu.Unlock()
		return trial.activity.projectStoryCommands(trial.ctx, id, []storySensorCommand{command})
	}
	if err := project("shrine-disable-route"); err != nil {
		t.Fatal(err)
	}
	trial.connections[1].fail.Store(true)
	command.State = TriggerInitialState{Enabled: true}
	if err := project("shrine-prepare-route"); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal("failed immutable publication missing", err)
	}
	owner := trial.sessions[1].selectedCore.Join.Identity.CharacterKey
	input := func(serial uint32) {
		t.Helper()
		trial.activity.mu.Lock()
		defer trial.activity.mu.Unlock()
		err := trial.activity.policy.Mission.Input(trial.ctx, trial.activity, trial.sessions[1], shrineOryxAVTriggerRequest(t, trial, key, serial, owner))
		if err != nil && !errors.Is(err, io.ErrClosedPipe) && !errors.Is(err, errStoryStreamPending) {
			t.Fatal(err)
		}
	}
	input(4001)
	if trial.activity.game.Snapshot().State["approachStages"].(map[string]any)["gate-ledge"] == true {
		t.Fatal("prepared route borrowed unpublished enable")
	}
	trial.connections[1].fail.Store(false)
	if err := project("shrine-prepare-route"); err != nil {
		t.Fatal(err)
	}
	input(4002)
	if trial.activity.game.Snapshot().State["approachStages"].(map[string]any)["gate-ledge"] != true {
		t.Fatal("published current route could not earn approach")
	}
	before := trial.activity.game.Snapshot().Revision
	input(4002)
	if trial.activity.game.Snapshot().Revision != before {
		t.Fatal("duplicate native report changed mission")
	}
}

func TestShrineOryxAVFreshPlayingArrivalAndLateEntryNegative(t *testing.T) {
	trial := newShrineOryxAVTrial(t)
	session := trial.sessions[1]
	join := NewSelectedAccountRequest(session.serviceToken, SAKind06, nil, 0)
	trial.native(t, NewSelectedAccountRequest(session.serviceToken, SASendClientHeartbeat, []byte{0}, 0))
	trial.native(t, movieCurrentRequest(join, 8, EmptyDefinitionHash))
	trial.native(t, startupPlayerSensorRequest(t, join, session.selectedCore.primaryPlayerSensorKey(), 1, 1, true, false))
	for _, row := range trial.Observations() {
		if row.Key.Key == shrineOryxHelper && (row.Key.Index == 0 || row.Key.Index == 3) && row.State.Marker == 0 {
			t.Fatal("Ready-only published finite arrival", row)
		}
	}
	trial.native(t, startupPlayerSensorRequest(t, join, session.selectedCore.primaryPlayerSensorKey(), 1, 2, true, true))
	intro, landing := trial.sequence(t, 0), trial.sequence(t, 3)
	clock, world := session.selectedCore.publicationGameplayClock()
	if !clock.started || clock.worldID != world || intro.Marker != 0 || landing.Marker != 0 || intro.StartTick < int32(clock.origin) || landing.StartTick < int32(clock.origin) {
		t.Fatal("finite arrival outran owning Playing clock", intro, landing, clock)
	}
	mark := trial.Mark()
	trial.activity.mu.Lock()
	err := trial.activity.policy.Mission.Resume(trial.ctx, trial.activity, "shrine-arrival-resume")
	trial.activity.mu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	trial.enter(t, "route-1", 8)
	for _, row := range trial.Observations()[mark:] {
		if row.Key.Key == shrineOryxHelper && row.Key.Index == 3 && row.State.Marker == 0 && row.State.StartTick != landing.StartTick {
			t.Fatal("Resume restarted finite landing")
		}
	}
	// A fresh instance admitted only at an interior checkpoint cannot invent the
	// finite arrival belonging to the ordinary initial Current8.
	late := &shrineOryxAVTrial{retailPresentationTrial: newRetailPresentationTrial(t, retailPresentationOptions{Kind: "shrine-oryx", Selection: shrineOryxSelection, Scenes: map[int]int32{1: 72}})}
	late.enter(t, "shrine", 72)
	if state := late.sequence(t, 3); state.Marker != SequenceStoppedMarker {
		t.Fatal("late first admission invented historical landing", state)
	}
}

func TestShrineOryxAVPendingCancellationLegacyRespawnRetryAndDeparture(t *testing.T) {
	trial := shrineOryxAVGhost(t)
	started := trial.sequence(t, 1)
	wipe := func(modern bool) {
		state := trial.activity.game.Snapshot().State
		event := map[string]any{"kind": "death", "checkpointWipe": true}
		if modern {
			event["checkpointTarget"] = map[string]any{"scene": "shrine", "phase": state["phase"], "index": 72, "epoch": state["sceneEpoch"]}
		}
		trial.send(t, "combat.report", event)
	}
	wipe(true)
	if got := trial.sequence(t, 1); !equalRetailPresentationState(got, started, true) {
		t.Fatal("pending wipe stopped music", started, got)
	}
	trial.send(t, "player.respawned", map[string]any{"checkpointCancelled": true, "epoch": -1})
	if got := trial.sequence(t, 1); !equalRetailPresentationState(got, started, true) {
		t.Fatal("stale cancellation changed music")
	}
	trial.send(t, "player.respawned", map[string]any{"checkpointCancelled": true})
	if got := trial.sequence(t, 1); !equalRetailPresentationState(got, started, true) {
		t.Fatal("cancelled wipe restarted music")
	}
	wipe(false)
	if got := trial.sequence(t, 1); got.Marker != SequenceStoppedMarker {
		t.Fatal("accepted legacy interruption did not release native music")
	}
	trial.send(t, "player.respawned", nil)
	resumed := trial.sequence(t, 1)
	if resumed.Marker != 0 || !reflect.DeepEqual(resumed.Arguments, []uint32{4}) || resumed.StartTick <= started.StartTick {
		t.Fatal("supported same-encounter respawn left earned music stopped", resumed)
	}
	trial.enter(t, "route-14", 112)
	if got := trial.sequence(t, 1); got.Marker != SequenceStoppedMarker {
		t.Fatal("committed departure retained reactor music")
	}
	trial.enter(t, "shrine", 72)
	if got := trial.sequence(t, 1); got.Marker != 0 || !reflect.DeepEqual(got.Arguments, []uint32{4}) {
		t.Fatal("earned chamber did not restore after return", got)
	}
	wipe(true)
	trial.send(t, "strike.checkpoint.retry", map[string]any{"epoch": trial.activity.game.Snapshot().State["sceneEpoch"].(float64) + 1})
	if got := trial.sequence(t, 1); got.Marker != SequenceStoppedMarker {
		t.Fatal("committed retry retained later branch")
	}
	if state := trial.activity.game.Snapshot().State; state["phase"] != "find-shrine" || state["ghostDeployed"] == true || state["chamberCleared"] == true {
		t.Fatal("retry retained later encounter", state)
	}
}

func TestShrineOryxAVMusicWaitsForChamberAndRetainsAgeAcrossChoiceChange(t *testing.T) {
	trial := newShrineOryxAVTrial(t)
	trial.start(t)
	trial.enter(t, "gatehouse", 96)
	if got := trial.sequence(t, 1); got.Marker != SequenceStoppedMarker {
		t.Fatal("reactor music started at Baron")
	}
	trial.destroy(t, "frigoris")
	trial.enter(t, "shrine", 72)
	if got := trial.sequence(t, 1); got.Marker != SequenceStoppedMarker {
		t.Fatal("reactor music started before owned chamber input")
	}
	trial.send(t, "strike.trigger", map[string]any{"name": "shrine-approach", "epoch": -1})
	if got := trial.sequence(t, 1); got.Marker != SequenceStoppedMarker {
		t.Fatal("stale chamber input advanced music")
	}
	trial.send(t, "strike.trigger", map[string]any{"name": "shrine-approach"})
	prior := trial.sequence(t, 1)
	if prior.Marker != 0 || !reflect.DeepEqual(prior.Arguments, []uint32{2}) {
		t.Fatal("earned chamber did not choose bounded source mask2", prior)
	}
	trial.clear(t, "sq_chamber_trooper_a", []int{1, 1, 1})
	if got := trial.sequence(t, 1); !equalRetailPresentationState(got, prior, true) {
		t.Fatal("partial chamber clear advanced music")
	}
	trial.clear(t, "sq_chamber_trooper_b", []int{1, 1, 1})
	next := trial.sequence(t, 1)
	if next.Marker != 0 || !reflect.DeepEqual(next.Arguments, []uint32{4}) || next.StartTick != prior.StartTick {
		t.Fatal("2to4 changed retained age or argument policy", prior, next)
	}
}

func TestShrineOryxAVColdEarnedRestoreAllocatesOnceWithoutHistoricalVoice(t *testing.T) {
	earned := shrineOryxAVGhost(t)
	earned.send(t, "strike.interaction", map[string]any{"name": "ghost"})
	earned.send(t, "strike.trigger", map[string]any{"name": "reactor-storage"})
	earned.send(t, "strike.actor", map[string]any{"name": "sardok", "generation": 1, "authorityGeneration": 1, "bodyVitality": 6, "retired": false})
	state := earned.activity.game.Snapshot().State
	cold := &shrineOryxAVTrial{retailPresentationTrial: newRetailPresentationTrial(t, retailPresentationOptions{
		Kind: "shrine-oryx", Selection: shrineOryxSelection, Scenes: map[int]int32{1: 72}, CutoffState: state,
		CutoffEvidence: []string{"Same test's registered earned Frigoris/chamber/Ghost/currentdamage state; observation witnesses discarded by actual Resume"},
	})}
	resume := func(id string) {
		t.Helper()
		cold.activity.mu.Lock()
		err := cold.activity.policy.Mission.Resume(cold.ctx, cold.activity, id)
		cold.activity.mu.Unlock()
		if err != nil {
			t.Fatal(err)
		}
		cold.enter(t, "shrine", 72)
	}
	resume("shrine-cold-earned")
	before := cold.population(t)
	for _, key := range []StorySensorKey{{shrineOryxReactor, 1, 13}, {shrineOryxReactor, 1, 18}, {shrineOryxReactor, 2, 19}, {shrineOryxReactor, 2, 27}, {shrineOryxReactor, 1, 34}, {shrineOryxReactor, 1, 37}} {
		if before[key].Generation == 0 {
			t.Fatal("cold earned Resume left allocation at zero", key, before[key])
		}
	}
	if got := cold.sequence(t, 3); got.Marker != SequenceStoppedMarker {
		t.Fatal("cold earned restore invented finite landing", got)
	}
	music := cold.sequence(t, 1)
	if music.Marker != 0 || !reflect.DeepEqual(music.Arguments, []uint32{4}) {
		t.Fatal("cold steady encounter did not restore source branch", music)
	}
	resume("shrine-cold-earned-repeat")
	after := cold.population(t)
	for key, value := range before {
		if !reflect.DeepEqual(after[key], value) {
			t.Fatal("repeated cold restoration replaced an owned generation", key, value, after[key])
		}
	}
	if got := cold.sequence(t, 1); !equalRetailPresentationState(got, music, true) {
		t.Fatal("repeat restore restarted current music")
	}
}

func TestShrineOryxAVHomonymousGroupsDoNotShareClearsAcrossScenes(t *testing.T) {
	trial := newShrineOryxAVTrial(t)
	trial.start(t)
	trial.enter(t, "gatehouse", 96)
	trial.send(t, "strike.trigger", map[string]any{"name": "gate-ledge"})
	trial.clear(t, "sq_ledge_dreg_a", []int{1})
	trial.destroy(t, "frigoris")
	trial.enter(t, "shrine", 72)
	trial.send(t, "strike.trigger", map[string]any{"name": "reactor-entry"})
	state := trial.population(t)[StorySensorKey{shrineOryxReactor, 1, 7}]
	if !reflect.DeepEqual(state.Counts, []int16{1}) || state.Generation == 0 {
		t.Fatal("Gatehouse clear retired a different registry's same-name group", state)
	}
}
