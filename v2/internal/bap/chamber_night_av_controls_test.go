package bap

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"reflect"
	"slices"
	"strconv"
	"testing"
	"testing/synctest"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

type chamberNightAVCohort struct {
	Generation, Seed uint32
	Counts           []int16
}

// Decode the successful serialized writer, rather than the prepared map.
func (trial *chamberNightAVTrial) populations(t *testing.T) map[StorySensorKey]chamberNightAVCohort {
	t.Helper()
	mark := trial.PopulationMark()
	trial.publish(t, trial.sessions[1].restorationWire().current.Index)
	result := map[StorySensorKey]chamberNightAVCohort{}
	for _, row := range trial.PopulationObservations()[mark:] {
		if row.Key.Variant != 1 {
			continue
		}
		generation, seed, counts := wolvesGambitSquadWireIdentity(t, row.Record)
		value := chamberNightAVCohort{Counts: counts}
		if generation != nil {
			value.Generation = *generation
		}
		if seed != nil {
			value.Seed = *seed
		}
		result[row.Key] = value
	}
	return result
}

func (trial *chamberNightAVTrial) sequence(t *testing.T, index int, marker uint8, mask uint32, prior *SequenceSensorState) SequenceSensorState {
	t.Helper()
	mark := trial.Mark()
	trial.publish(t, trial.sessions[1].restorationWire().current.Index)
	for _, row := range trial.Observations()[mark:] {
		if row.Key != (StorySensorKey{chamberNightHelper, 5, index}) {
			continue
		}
		if row.State.Marker != marker || marker == 0 && row.State.StartTick < 0 || marker == 0 && index == 1 && !slices.Equal(row.State.Arguments, []uint32{mask}) || marker == SequenceStoppedMarker && row.State.StartTick != -1 {
			t.Fatal("wrong actual sequence authority", row)
		}
		if prior != nil && row.State.StartTick != prior.StartTick {
			t.Fatal("restoration changed activation age", prior, row.State)
		}
		return row.State
	}
	t.Fatal("actual writer omitted controller", index)
	return SequenceSensorState{}
}

func chamberNightAVTemple(t *testing.T, owners ...uint64) *chamberNightAVTrial {
	t.Helper()
	trial := newChamberNightAVTrial(t, owners...)
	trial.start(t)
	trial.enter(t, "hellmouth", 16)
	for _, name := range []string{"crack-a", "crack-b"} {
		trial.send(t, "strike.interaction", map[string]any{"name": name})
	}
	trial.enter(t, "temple", 24)
	return trial
}

func chamberNightAVGrave(t *testing.T, owners ...uint64) *chamberNightAVTrial {
	t.Helper()
	trial := chamberNightAVTemple(t, owners...)
	trial.send(t, "strike.trigger", map[string]any{"name": "gate-approach"})
	trial.gateMovie(t)
	trial.enter(t, "grave", 88)
	return trial
}

func chamberNightAVResume(t *testing.T, trial *chamberNightAVTrial, scene string, index int32) {
	t.Helper()
	trial.serial++
	trial.activity.mu.Lock()
	err := trial.activity.policy.Mission.Resume(trial.ctx, trial.activity, fmt.Sprintf("chamber-av-resume/%d", trial.serial))
	trial.activity.mu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	definition, _ := trial.activity.policy.gameDefinition()
	definition.ActivityHash = chamberNightSelection.ActivityHash
	trial.activity.game, err = game.OpenDefinition(t.Context(), trial.activity.id, trial.activity.owner, definition, trial.main.server.Store)
	if err != nil {
		t.Fatal(err)
	}
	trial.enter(t, scene, index)
}

func chamberNightAVRewrite(t *testing.T, trial *chamberNightAVTrial, mutate func(map[string]any)) {
	t.Helper()
	snapshot := trial.activity.game.Snapshot()
	prior := snapshot.Revision
	mutate(snapshot.State)
	snapshot.Revision++
	body, err := json.Marshal(snapshot)
	if err != nil {
		t.Fatal(err)
	}
	if err = trial.main.server.Store.CommitGameState(t.Context(), trial.activity.id, prior, body, []byte(`{"type":"test.legacy-chamber-journal"}`)); err != nil {
		t.Fatal(err)
	}
	definition, _ := trial.activity.policy.gameDefinition()
	definition.ActivityHash = chamberNightSelection.ActivityHash
	trial.activity.game, err = game.OpenDefinition(t.Context(), trial.activity.id, trial.activity.owner, definition, trial.main.server.Store)
	if err != nil {
		t.Fatal(err)
	}
}

func chamberNightAVFinishWaves(t *testing.T, trial *chamberNightAVTrial) {
	t.Helper()
	for _, id := range []string{"wave-1", "wave-2", "wave-3"} {
		for _, group := range chamberNightEncounters[id].Groups {
			name := group.Name
			if name == "sq_minibosses" {
				name = "telthor"
				trial.send(t, "strike.quest.kill", map[string]any{"name": name, "combatantHash": uint32(0x1ba8ebe4), "authorityGeneration": 1})
			}
			counts := make([]int, len(group.Counts))
			for i, n := range group.Counts {
				counts[i] = int(n)
			}
			trial.clear(t, name, counts)
		}
	}
}

func TestChamberNightAVSourceMembershipRoutingAndGeometry(t *testing.T) {
	body, err := os.ReadFile("testdata/chamber-night-av-source.json")
	if err != nil {
		t.Fatal(err)
	}
	var source struct {
		Candidates []struct {
			Key, Name, Index string
			Categories       string `json:"candidate_categories"`
		}
		Routing []struct {
			Registry, Objective string
			Selector, Row       int32
			Areas               []json.RawMessage
			Unresolved          []json.RawMessage `json:"unresolved_members"`
		}
		Triggers []struct {
			Key, Name      string
			Variant, Index int
			References     []struct{ Target string } `json:"sensor_reference_candidates"`
		}
	}
	if err = json.Unmarshal(body, &source); err != nil {
		t.Fatal(err)
	}
	if len(source.Candidates) != 15 || len(source.Routing) != 6 || len(source.Triggers) != 6 {
		t.Fatal("independent source scope changed")
	}
	seen := map[string]bool{}
	for _, id := range chamberNightApproachOrder {
		t.Run(id, func(t *testing.T) {
			encounter := chamberNightApproaches[id]
			commands, err := chamberNightApproachCommands(id, map[string]any{}, false)
			if err != nil {
				t.Fatal(err)
			}
			routed := false
			for _, row := range source.Routing {
				if row.Registry == fmt.Sprintf("%08x", encounter.Registry) && row.Objective == encounter.Objective && row.Selector == encounter.Groups[0].Selector && row.Row == encounter.Groups[0].Attachment {
					routed = len(row.Areas) > 0 && len(row.Unresolved) == 0
				}
			}
			if !routed {
				t.Fatal("routing borrowed unresolved or foreign firing areas")
			}
			for _, command := range commands {
				key, err := command.sensorKey("chamber-night")
				if err != nil {
					t.Fatal(err)
				}
				if seen[fmt.Sprint(key)] {
					t.Fatal("duplicate source producer", key)
				}
				seen[fmt.Sprint(key)] = true
				found := false
				for _, candidate := range source.Candidates {
					index, _ := strconv.Atoi(candidate.Index)
					if candidate.Key != fmt.Sprintf("%08x", key.Key) || index != key.Index {
						continue
					}
					var members []publicSquadMember
					if err = json.Unmarshal([]byte(candidate.Categories), &members); err != nil {
						t.Fatal(err)
					}
					scene, _ := destinationPackageScene("chamber-night", encounter.MapBubble*8)
					actual, err := missionSquadMembers("chamber-night", scene, key.Key, candidate.Name)
					if err != nil || !reflect.DeepEqual(actual, members) {
						t.Fatal("candidate categories differ from independent source", key, err)
					}
					state := command.State.(SquadSensorState)
					if state.MemberSelection == nil || state.MemberSelection.CandidateSet != 0 || state.Unknown68 == nil || *state.Unknown68 != encounter.Groups[0].Selector || state.ObjectiveAttachment == nil || *state.ObjectiveAttachment != encounter.Groups[0].Attachment {
						t.Fatal("normal source routing/selection changed", state)
					}
					found = true
				}
				if !found {
					t.Fatal("producer absent from independent exact source", key)
				}
			}
		})
	}
	if len(seen) != 15 {
		t.Fatal("lost finite producer scope", len(seen))
	}
	for _, route := range chamberNightRoutes {
		t.Run(route.ID, func(t *testing.T) {
			key, err := (storySensorCommand{Registry: route.Registry, Name: route.Name, Family: 29}).sensorKey("chamber-night")
			if err != nil {
				t.Fatal(err)
			}
			found := false
			for _, row := range source.Triggers {
				if row.Key == fmt.Sprintf("%08x", key.Key) && row.Index == key.Index {
					for _, ref := range row.References {
						if ref.Target == fmt.Sprintf("%08x:58:%d", key.Key, map[string]int{"temple-signal": 108, "temple-court": 121, "temple-seeder": 112, "temple-exit": 120, "grave-tower": 55, "grave-guard": 54}[route.ID]) {
							found = true
						}
					}
				}
			}
			if !found {
				t.Fatal("route borrowed a foreign source volume", key)
			}
		})
	}
}

func TestChamberNightAVApproachesAreEarnedNongatingAndRetained(t *testing.T) {
	trial := chamberNightAVTemple(t)
	before := trial.populations(t)
	for _, value := range before {
		for _, count := range value.Counts {
			if count > 0 {
				t.Fatal("pre-film population", before)
			}
		}
	}
	for _, name := range []string{"temple-court", "temple-seeder", "temple-exit"} {
		trial.send(t, "strike.trigger", map[string]any{"name": name})
	}
	if len(trial.activity.game.Snapshot().State["approachStages"].(map[string]any)) != 0 {
		t.Fatal("early volumes borrowed the film")
	}
	triggerKey := StorySensorKey{chamberNightTemple, 29, 46}
	initial := trial.sessions[1].selectedCore.MissionAuthority[triggerKey].(TriggerInitialState)
	trial.send(t, "strike.trigger", map[string]any{"name": "gate-approach"})
	if len(trial.activity.game.Snapshot().State["approachStages"].(map[string]any)) != 0 {
		t.Fatal("requested but withheld film allocated gate Ogre")
	}
	trial.gateMovie(t)
	rearmed := trial.sessions[1].selectedCore.MissionAuthority[triggerKey].(TriggerInitialState)
	if !initial.Enabled || !rearmed.Enabled || rearmed.ActivationTick <= initial.ActivationTick {
		t.Fatal("earned return failed to rearm already enabled route", initial, rearmed)
	}
	actual := trial.populations(t)
	if actual[StorySensorKey{chamberNightTemple, 1, 12}].Generation != 1 {
		t.Fatal("actual film did not earn source Ogre", actual)
	}
	for _, name := range []string{"temple-court", "temple-seeder", "temple-exit"} {
		trial.send(t, "strike.trigger", map[string]any{"name": name, "epoch": -1})
		trial.send(t, "strike.trigger", map[string]any{"name": name})
	}
	actual = trial.populations(t)
	for _, name := range []string{"temple-court", "temple-seeder", "temple-exit"} {
		trial.send(t, "strike.trigger", map[string]any{"name": name})
	}
	if !reflect.DeepEqual(actual, trial.populations(t)) {
		t.Fatal("duplicate route replaced allocation")
	}
	chamberNightAVResume(t, trial, "temple", 24)
	if !reflect.DeepEqual(actual, trial.populations(t)) {
		t.Fatal("real Resume replaced surviving Temple cohorts")
	}
	if trial.sessions[1].selectedCore.MissionAuthority[triggerKey].(TriggerInitialState) != rearmed {
		t.Fatal("ordinary Resume rearmed route")
	}
	trial.enter(t, "grave", 88)
	for _, name := range []string{"grave-tower", "grave-guard"} {
		trial.send(t, "strike.trigger", map[string]any{"name": name})
	}
	approach := trial.populations(t)
	trial.send(t, "strike.trigger", map[string]any{"name": "ritual-approach"})
	if trial.activity.game.Snapshot().State["phase"] != "kill-witches" {
		t.Fatal("surviving approach groups blocked ritual")
	}
	// Grave approach survives current fixed-actor restoration without being an
	// extra mandatory clear gate. An earned Witch death must remain retired.
	trial.destroy(t, "witch-a")
	witch := trial.sessions[1].selectedCore.MissionAuthority[StorySensorKey{chamberNightRitual, 2, 34}].(ActorSensorState)
	chamberNightAVResume(t, trial, "grave", 88)
	if !reflect.DeepEqual(witch, trial.sessions[1].selectedCore.MissionAuthority[StorySensorKey{chamberNightRitual, 2, 34}]) || trial.sessions[1].selectedCore.MissionAuthority[StorySensorKey{chamberNightRitual, 2, 33}].(ActorSensorState).Enabled {
		t.Fatal("Resume replaced live Witch or resurrected cleared one")
	}
	after := trial.populations(t)
	for key, value := range approach {
		if key.Key == chamberNightGrave && !reflect.DeepEqual(value, after[key]) {
			t.Fatal("ritual restore replaced surviving route group", key)
		}
	}
	for _, name := range []string{"witch-b", "witch-c"} {
		trial.destroy(t, name)
	}
	music := trial.sequence(t, 1, 0, 2, nil)
	current := trial.populations(t)
	trial.send(t, "strike.squad", map[string]any{"name": "sq_thrall", "generation": 1, "authorityGeneration": 1, "quota": []int{3}, "consumedByTemplate": []int{1}})
	chamberNightAVResume(t, trial, "grave", 88)
	trial.sequence(t, 1, 0, 2, &music)
	if !reflect.DeepEqual(current[StorySensorKey{chamberNightRitual, 1, 18}], trial.populations(t)[StorySensorKey{chamberNightRitual, 1, 18}]) {
		t.Fatal("Resume replaced partial current wave")
	}
	chamberNightAVFinishWaves(t, trial)
	beforeComplete := trial.populations(t)
	trial.send(t, "strike.interaction", map[string]any{"name": "shard"})
	afterComplete := trial.populations(t)
	if trial.activity.game.Snapshot().State["completed"] != true {
		t.Fatal("surviving optional adds blocked final Ghost")
	}
	for key, prior := range beforeComplete {
		if prior.Generation == 0 {
			continue
		}
		next := afterComplete[key]
		if prior.Generation != next.Generation || prior.Seed != next.Seed {
			t.Fatal("completion disposed/reseeded cohort", key, prior, next)
		}
		for _, count := range next.Counts {
			if count != 0 {
				t.Fatal("completion left replenishment demand", key, next)
			}
		}
	}
	trial.sequence(t, 1, SequenceStoppedMarker, 0, nil)
}

func TestChamberNightAVMusicLifecycleAndLegacyRestore(t *testing.T) {
	trial := chamberNightAVGrave(t)
	trial.sequence(t, 1, SequenceStoppedMarker, 0, nil)
	trial.send(t, "strike.trigger", map[string]any{"name": "ritual-approach"})
	trial.sequence(t, 1, SequenceStoppedMarker, 0, nil)
	for i, name := range []string{"witch-a", "witch-b", "witch-c"} {
		trial.destroy(t, name)
		if i < 2 {
			trial.sequence(t, 1, SequenceStoppedMarker, 0, nil)
		}
	}
	first := trial.sequence(t, 1, 0, 2, nil)
	trial.send(t, "combat.report", map[string]any{"kind": "death", "solo": true, "checkpointWipe": true})
	trial.sequence(t, 1, 0, 2, &first)
	state := trial.activity.game.Snapshot().State
	trial.send(t, "player.respawned", map[string]any{"scene": "grave", "epoch": state["sceneEpoch"], "checkpointCancelled": true})
	trial.sequence(t, 1, 0, 2, &first)
	for _, id := range []string{"wave-1", "wave-2"} {
		for _, group := range chamberNightEncounters[id].Groups {
			counts := make([]int, len(group.Counts))
			for i, n := range group.Counts {
				counts[i] = int(n)
			}
			trial.clear(t, group.Name, counts)
		}
	}
	boss := trial.sequence(t, 1, 0, 32, &first)
	chamberNightAVResume(t, trial, "grave", 88)
	trial.sequence(t, 1, 0, 32, &boss)
	// Legacy current journals can recover sustained earned music and missing
	// authority without inventing a historical finite travel cue or Witch death.
	chamberNightAVRewrite(t, trial, func(state map[string]any) {
		delete(state, "musicMask")
		delete(state, "travelCues")
		delete(state, "approachStages")
	})
	core := trial.sessions[1].selectedCore
	delete(core.MissionAuthority, StorySensorKey{chamberNightRitual, 1, 29})
	finiteAges := map[int]int32{}
	for _, row := range trial.Observations() {
		if row.Key.Key == chamberNightHelper && row.Key.Index >= 3 && row.State.Marker == 0 {
			finiteAges[row.Key.Index] = row.State.StartTick
		}
	}
	mark := trial.Mark()
	chamberNightAVResume(t, trial, "grave", 88)
	if trial.populations(t)[StorySensorKey{chamberNightRitual, 1, 29}].Generation == 0 {
		t.Fatal("cold earned boss did not allocate")
	}
	trial.sequence(t, 1, 0, 32, &boss)
	for _, row := range trial.Observations()[mark:] {
		if row.Key.Key == chamberNightHelper && row.Key.Index >= 3 && row.State.Marker == 0 && row.State.StartTick != finiteAges[row.Key.Index] {
			t.Fatal("legacy restoration earned historical finite VO", row)
		}
	}
	trial.send(t, "combat.report", map[string]any{"kind": "death", "solo": true, "checkpointWipe": true})
	state = trial.activity.game.Snapshot().State
	trial.send(t, "strike.checkpoint.retry", map[string]any{"scene": "grave", "epoch": state["sceneEpoch"].(float64) + 1})
	trial.sequence(t, 1, SequenceStoppedMarker, 0, nil)
	if trial.activity.game.Snapshot().State["phase"] != "find-ritual" {
		t.Fatal("committed retry did not restore earned Grave entry")
	}
	trial.send(t, "strike.trigger", map[string]any{"name": "ritual-approach"})
	// The retry is allowed to allocate a new Witch generation. No old terminal
	// or quota is reused; this case only checks source entry/music restoration.
	trial.sequence(t, 1, SequenceStoppedMarker, 0, nil)
}

func TestChamberNightAVLandingRetainsCapturedTwentyFiveTickInterval(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newChamberNightAVTrial(t)
		trial.start(t)
		var intro, landing *SequenceSensorState
		for _, row := range trial.Observations() {
			if row.Key.Key != chamberNightHelper || row.Refresh || row.State.Marker != 0 {
				continue
			}
			copy := row.State
			if row.Key.Index == 0 {
				intro = &copy
			}
			if row.Key.Index == 3 {
				landing = &copy
			}
		}
		clock, _ := trial.sessions[1].selectedCore.publicationGameplayClock()
		if intro == nil || landing == nil || landing.StartTick != int32(clock.origin+25) {
			t.Fatal("actual landing did not retain captured Playing-origin deadline", clock, intro, landing)
		}
		// The ordinary fixture publishes two packets before its initial music;
		// publication flooring can move that music beyond the Playing origin.
		// The independent retail bracket still pins344→369, not video time.
		retail := loadRetailPresentationSegment(t, "earth-moon-july-brackets.json", "chamber-startup")
		capturedIntro := laterEarthMoonRetailAnchor(t, retail, chamberNightHelper, 0, 38611)
		capturedLanding := laterEarthMoonRetailAnchor(t, retail, chamberNightHelper, 3, 38627)
		if capturedLanding.Authority.StartTick-capturedIntro.Authority.StartTick != 25 {
			t.Fatal("original25tick bracket changed")
		}
		prior := *landing
		chamberNightAVResume(t, trial, "route-1", 8)
		trial.sequence(t, 3, 0, 0, &prior)
	})
}

// Complete recovered2665 layout, rebound to an exact installed source key.
// These generated controls do not claim original Chamber coordinates/packets.
func chamberNightAVTrigger(t *testing.T, trial *chamberNightAVTrial, role int, key StorySensorKey, serial uint32, owner uint64) {
	t.Helper()
	session := trial.sessions[role]
	var payload SchemaBitWriter
	for _, write := range []func(*SchemaBitWriter) error{(SensorIncidentHeader{Serial: serial, Subject: IncidentSubject{Kind: 1, Key: owner}}).write, (SensorIncidentPlayer{CharacterKey: owner}).write, (SensorReference{key.Key, int8(key.Variant), int16(key.Index)}).write} {
		if err := write(&payload); err != nil {
			t.Fatal(err)
		}
	}
	payload.WriteUint(0, 32)
	body, err := (StoryIncident{Events: []uint16{2665}, Payload: payload.Bytes()}).Marshal()
	if err != nil {
		t.Fatal(err)
	}
	trial.activity.mu.Lock()
	err = trial.activity.input(trial.ctx, session, NewSelectedAccountRequest(session.serviceToken, SAIncident, body, 0))
	trial.activity.mu.Unlock()
	if err != nil && !errors.Is(err, io.ErrClosedPipe) && !errors.Is(err, errStoryStreamPending) {
		t.Fatal(err)
	}
}

func TestChamberNightAVNativeRouteRejectsUnpublishedForeignAndStale(t *testing.T) {
	cases := []struct {
		name       string
		invalidate func(*chamberNightAVTrial) func()
	}{
		{"unpublished", func(trial *chamberNightAVTrial) func() {
			core := trial.sessions[1].selectedCore
			old := core.Published
			core.Published = false
			return func() { core.Published = old }
		}},
		{"unstarted", func(trial *chamberNightAVTrial) func() {
			core := trial.sessions[1].selectedCore
			old := core.Story.Started
			core.Story.Started = false
			return func() { core.Story.Started = old }
		}},
		{"foreign-selection", func(trial *chamberNightAVTrial) func() {
			core := trial.sessions[1].selectedCore
			old := core.Selection
			core.Selection = worldsGraveSelection
			return func() { core.Selection = old }
		}},
		{"stale-load", func(trial *chamberNightAVTrial) func() {
			core := trial.sessions[1].selectedCore
			old := core.Load.Epoch
			core.Load.Epoch++
			return func() { core.Load.Epoch = old }
		}},
		{"pending-load", func(trial *chamberNightAVTrial) func() {
			core := trial.sessions[1].selectedCore
			old := core.Load.GoalPhase
			core.Load.GoalPhase = 2
			return func() { core.Load.GoalPhase = old }
		}},
	}
	for _, sample := range cases {
		t.Run(sample.name, func(t *testing.T) {
			trial := chamberNightAVTemple(t)
			trial.publish(t, 24)
			key := StorySensorKey{chamberNightTemple, 29, 43}
			owner := trial.sessions[1].selectedCore.Join.Identity.CharacterKey
			restore := sample.invalidate(trial)
			chamberNightAVTrigger(t, trial, 1, key, 701, owner)
			if trial.activity.game.Snapshot().State["travelCues"].(map[string]any)["signal-noise"] == true {
				t.Fatal("unadmitted native route earned speech")
			}
			restore()
			if sample.name == "foreign-selection" {
				trial.enter(t, "temple", 24)
				trial.publish(t, 24)
			}
			chamberNightAVTrigger(t, trial, 1, key, 702, owner+1)
			chamberNightAVTrigger(t, trial, 2, key, 703, owner)
			if trial.activity.game.Snapshot().State["travelCues"].(map[string]any)["signal-noise"] == true {
				t.Fatal("foreign owner or world role earned private cue")
			}
			mark := trial.Mark()
			chamberNightAVTrigger(t, trial, 1, key, 704, owner)
			fresh := 0
			for _, row := range trial.Observations()[mark:] {
				if row.Key == (StorySensorKey{chamberNightHelper, 5, 15}) && row.State.Marker == 0 && !row.Refresh {
					fresh++
				}
			}
			if fresh != 1 {
				t.Fatal("current admitted native route did not earn one cue", fresh)
			}
			mark = trial.Mark()
			chamberNightAVTrigger(t, trial, 1, key, 704, owner)
			trial.AssertNone(t, mark, StorySensorKey{chamberNightHelper, 5, 15})
		})
	}
}

func TestChamberNightAVPreparedTriggerEnableIsNotPublished(t *testing.T) {
	trial := chamberNightAVTemple(t)
	trial.publish(t, 24)
	key := StorySensorKey{chamberNightTemple, 29, 43}
	command := primarySensorCommand(chamberNightTemple, "pt_hp_1_thrall", 29, TriggerInitialState{Enabled: false})
	project := func(id string) error {
		trial.activity.mu.Lock()
		defer trial.activity.mu.Unlock()
		return trial.activity.projectStoryCommands(trial.ctx, id, []storySensorCommand{command})
	}
	if err := project("chamber-disable-route"); err != nil {
		t.Fatal(err)
	}
	trial.connections[1].fail.Store(true)
	command.State = TriggerInitialState{Enabled: true}
	if err := project("chamber-prepare-route"); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal("expected failed immutable write", err)
	}
	owner := trial.sessions[1].selectedCore.Join.Identity.CharacterKey
	chamberNightAVTrigger(t, trial, 1, key, 801, owner)
	if trial.activity.game.Snapshot().State["travelCues"].(map[string]any)["signal-noise"] == true {
		t.Fatal("prepared route borrowed unpublished enable")
	}
	trial.connections[1].fail.Store(false)
	if err := project("chamber-prepare-route"); err != nil {
		t.Fatal(err)
	}
	chamberNightAVTrigger(t, trial, 1, key, 802, owner)
	if trial.activity.game.Snapshot().State["travelCues"].(map[string]any)["signal-noise"] != true {
		t.Fatal("whole-write publication could not admit current route")
	}
}

func (trial *chamberNightAVTrial) monitor(t *testing.T, key StorySensorKey) TriggerInitialState {
	t.Helper()
	session := trial.sessions[1]
	rows, err := session.destinationCoreSensorSnapshot(NewSelectedAccountRequest(session.serviceToken, SAActivityClientRequestRefresh, nil, 0))
	if err != nil {
		t.Fatal(err)
	}
	messages := selectedAccountResponseBatch(rows)
	if err = session.writeMessages(messages); err != nil {
		t.Fatal(err)
	}
	for _, message := range messages {
		if message.msgID != MsgSelectedAccountResp {
			continue
		}
		row, err := ParseSelectedAccountResponse(message.payload)
		if err != nil {
			t.Fatal(err)
		}
		if row.RowKind != SASensorAuthUpdate {
			continue
		}
		stream, err := parseSensorInitializationRecords(row.Body)
		if err != nil {
			t.Fatal(err)
		}
		for _, record := range stream.Records {
			if record.Key != key {
				continue
			}
			r := newBubbleReader(record.Data)
			r.bit()
			if !r.bit() {
				t.Fatal("source monitor has no actual authority", key)
			}
			state := TriggerInitialState{Enabled: r.bit(), ActivationTick: int32(uint32(r.u(32)) ^ 0x80000000)}
			if r.err != nil || r.BitOffset() != record.Bits {
				t.Fatal("actual native monitor extent changed", key, record.Bits, r.BitOffset(), r.err)
			}
			return state
		}
	}
	t.Fatal("actual writer omitted source monitor", key)
	return TriggerInitialState{}
}

func TestChamberNightAVEncodedRouteConstructorsAreEnabled(t *testing.T) {
	trial := chamberNightAVTemple(t)
	for _, index := range []int{43, 46, 55, 56} {
		key := StorySensorKey{chamberNightTemple, 29, index}
		if state := trial.monitor(t, key); !state.Enabled {
			t.Fatal("actual encoded monitor remained disabled after baseline constructor", key, state)
		}
	}
	trial.send(t, "strike.trigger", map[string]any{"name": "gate-approach"})
	trial.gateMovie(t)
	trial.enter(t, "grave", 88)
	for _, index := range []int{21, 22} {
		key := StorySensorKey{chamberNightGrave, 29, index}
		if state := trial.monitor(t, key); !state.Enabled {
			t.Fatal("actual encoded Grave monitor remained disabled", key, state)
		}
	}
}
