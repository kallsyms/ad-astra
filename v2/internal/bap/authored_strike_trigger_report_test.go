package bap

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

type authoredTriggerReportFixture struct {
	Frames map[string]struct {
		Frame      int     `json:"frame"`
		Connection int     `json:"connection"`
		Time       float64 `json:"time"`
		Body       string  `json:"schema_body_hex"`
		SHA256     string  `json:"schema_body_sha256"`
	} `json:"frames"`
}

func loadAuthoredTriggerReportFixture(t *testing.T) (authoredTriggerReportFixture, []byte, StorySenseRecord) {
	t.Helper()
	blob, err := os.ReadFile("testdata/authored-trigger-world-report.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture authoredTriggerReportFixture
	if err := json.Unmarshal(blob, &fixture); err != nil {
		t.Fatal(err)
	}
	body := func(frame string) []byte {
		t.Helper()
		row := fixture.Frames[frame]
		data, err := hex.DecodeString(row.Body)
		if err != nil {
			t.Fatal(err)
		}
		hash := sha256.Sum256(data)
		if hex.EncodeToString(hash[:]) != row.SHA256 {
			t.Fatal("captured inner body changed", frame)
		}
		return data
	}
	sense, err := DecodeStorySense(body("5425"))
	if err != nil || len(sense.Records) != 1 {
		t.Fatal("complete captured primary Ready/Started", err)
	}
	player := sense.Records[0]
	if player.Sensor != (StorySensorKey{0x4786c0e0, 12, 5}) || player.Sequence != 5 || player.PlayerState == nil ||
		player.PlayerState.Core.ContentOrdinal != 0 || !player.PlayerState.Core.Ready() || !player.PlayerState.Core.Started() {
		t.Fatal("capture does not establish fresh Skywatch player readiness", player)
	}
	if fixture.Frames["5415"].Connection != 5 || fixture.Frames["5418"].Connection != 8 ||
		fixture.Frames["5425"].Time >= fixture.Frames["5442"].Time {
		t.Fatal("actual primary/world admission order changed")
	}
	return fixture, body("5442"), player
}

func authoredTriggerReportTestContext(t *testing.T, ready bool) (*activityInstance, *Session, *Session, map[int32]resolvedStrikeScene, []byte, StorySenseRecord) {
	t.Helper()
	_, body, player := loadAuthoredTriggerReportFixture(t)
	incident, err := DecodeStoryIncident(body)
	if err != nil {
		t.Fatal(err)
	}
	trigger, err := DecodeTriggerIncident(incident)
	if err != nil || !trigger.ownedBy(0x2000000011f35ec8) || trigger.Header.Serial != 1584655131 ||
		trigger.Sensor != (SensorReference{0xead551eb, 29, 21}) {
		t.Fatal("actual world-socket trigger fixture", trigger, err)
	}
	spec := lastArraySpec()
	for i := range spec.Scenes {
		for j := range spec.Scenes[i].Bindings {
			if spec.Scenes[i].Bindings[j].ID == "find_ghosts" {
				spec.Scenes[i].Bindings[j].ReportRole = 2
			}
		}
	}
	scenes, err := spec.resolve()
	if err != nil {
		t.Fatal(err)
	}
	runtime, err := game.OpenDefinition(t.Context(), t.Name(), "owner", game.Definition{
		Activity: "trigger-report-test", Source: `(function(ctx) {
            ctx.on("activity.created", function() {
                ctx.state.scene = "skywatch"; ctx.state.sceneEpoch = 1;
                ctx.state.observationEpoch = 0; ctx.state.triggers = 0;
            });
            ctx.on("strike.trigger", function(event) {
                if (event.name === "find_ghosts" && event.scene === ctx.state.scene &&
                    event.epoch === ctx.state.sceneEpoch && event.observationEpoch === ctx.state.observationEpoch)
                    ctx.state.triggers++;
            });
            ctx.on("test.reentry", function() { ctx.state.sceneEpoch++; ctx.state.observationEpoch++; });
        })`,
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := runtime.Dispatch(t.Context(), game.Event{ID: "create", Type: "activity.created"}); err != nil {
		t.Fatal(err)
	}
	definition := activityDefinitions[lastArraySelection]
	join := SelectedAccountJoin{Identity: SelectedAccountJoinIdentity{AccountKey: 7, CharacterKey: trigger.Player.CharacterKey}}
	primaryCore := &selectedAccountCore{Catalog: definition.Catalog, Selection: lastArraySelection,
		Role: SelectedAccountPrimaryStream, Definition: definition.Global, Join: join,
		Published: true, ClientSceneInitialized: true, Story: &storyMissionState{Started: true}}
	primaryCore.MissionAuthority = map[StorySensorKey]missionSensorState{
		{0xead551eb, 29, 21}:            TriggerInitialState{Enabled: true, ActivationTick: 4838},
		primaryCore.lifetimeSensorKey(): initialActivityLifetimeState(ActivityLifetimePlaying),
	}
	if ready {
		primaryCore.Senses = map[StorySensorKey]StorySenseRecord{player.Sensor: player}
	}
	primary := &Session{selectedCoreOwned: true, selectedCore: primaryCore, restorationSocket: 1, resourceJoinGeneration: 1}
	world := &Session{selectedCoreOwned: true, restorationSocket: 2, resourceJoinGeneration: 1,
		selectedCore: &selectedAccountCore{Catalog: definition.WorldCatalog, Selection: lastArraySelection,
			Role: SelectedAccountCurrentWorldStream, Definition: definition.Global, Join: join,
			Published: true, ClientSceneInitialized: true}}
	activity := &activityInstance{kind: "trigger-report-test", game: runtime, selection: lastArraySelection,
		sockets: [4]*Session{primary, world}}
	primary.activity, world.activity = activity, activity
	primary.restorationWire().current = &bubbleReference{Ordinal: 0, Index: 0, Hash: 0x50a4da9a, Kind: 1}
	world.restorationWire().current = &bubbleReference{Ordinal: 0, Index: 0, Hash: 0x50a4da9a, Kind: 1}
	world.restorationWire().active = true
	return activity, primary, world, scenes, body, player
}

func TestAuthoredStrikeWorldTriggerCapturedAdmissionOrder(t *testing.T) {
	t.Parallel()
	a, primary, world, scenes, body, player := authoredTriggerReportTestContext(t, false)
	request := SelectedAccountRequest{Kind: SAIncident, Body: body}
	if err := a.authoredStrikeInput(t.Context(), world, request, scenes); err != nil {
		t.Fatal(err)
	}
	if got := a.game.Snapshot().State["triggers"]; got != float64(0) {
		t.Fatal("world Current alone granted primary readiness", got)
	}
	// This complete native sequence5 Ready/Started followed both Current0
	// reports and preceded the real world-socket trigger. No readiness bits
	// are fabricated or inherited from the previous Lunar64 scene.
	primary.selectedCore.Senses = map[StorySensorKey]StorySenseRecord{player.Sensor: player}
	if err := a.authoredStrikeInput(t.Context(), primary, request, scenes); err != nil {
		t.Fatal(err)
	}
	if got := a.game.Snapshot().State["triggers"]; got != float64(0) {
		t.Fatal("explicit world reporter also accepted a primary-socket report", got)
	}
	for range 2 {
		if err := a.authoredStrikeInput(t.Context(), world, request, scenes); err != nil {
			t.Fatal(err)
		}
	}
	if got := a.game.Snapshot().State["triggers"]; got != float64(1) {
		t.Fatal("actual primary authority/world incident did not dispatch once", got)
	}
	if len(world.selectedCore.MissionAuthority) != 0 {
		t.Fatal("reporting socket acquired primary trigger authority")
	}
	if err := a.game.Dispatch(t.Context(), game.Event{ID: "reentry", Type: "test.reentry"}); err != nil {
		t.Fatal(err)
	}
	primary.resourceJoinGeneration++
	world.resourceJoinGeneration++
	if err := a.authoredStrikeInput(t.Context(), world, request, scenes); err != nil {
		t.Fatal(err)
	}
	if got := a.game.Snapshot().State["triggers"]; got != float64(1) {
		t.Fatal("consumed serial acquired another credit after reentry", got)
	}
}

func TestAuthoredStrikeTriggerDefaultStillUsesPrimary(t *testing.T) {
	t.Parallel()
	a, primary, world, scenes, body, _ := authoredTriggerReportTestContext(t, true)
	player := primary.selectedCore.Senses[primary.selectedCore.primaryPlayerSensorKey()]
	primary.restorationWire().active = true
	primary.restorationWire().sensorEpoch = player.LoadEpoch
	primary.selectedCore.Load.Epoch = player.LoadEpoch
	key := StorySensorKey{0xead551eb, 29, 21}
	binding := scenes[0].bindings[key]
	binding.ReportRole = 0
	scenes[0].bindings[key] = binding
	request := SelectedAccountRequest{Kind: SAIncident, Body: body}
	if err := a.authoredStrikeInput(t.Context(), world, request, scenes); err != nil {
		t.Fatal(err)
	}
	if got := a.game.Snapshot().State["triggers"]; got != float64(0) {
		t.Fatal("default binding widened to the world socket", got)
	}
	for range 2 {
		if err := a.authoredStrikeInput(t.Context(), primary, request, scenes); err != nil {
			t.Fatal(err)
		}
	}
	if got := a.game.Snapshot().State["triggers"]; got != float64(1) {
		t.Fatal("default primary behavior changed", got)
	}
}

func TestAuthoredStrikeWorldTriggerRejectsOtherEventsAndTargets(t *testing.T) {
	t.Parallel()
	for _, trial := range []struct {
		name   string
		mutate func(*StoryIncident, *TriggerIncident)
	}{
		{"wrong event", func(incident *StoryIncident, _ *TriggerIncident) { incident.Events = []uint16{2805} }},
		{"different registry", func(_ *StoryIncident, trigger *TriggerIncident) { trigger.Sensor.Registry++ }},
		{"different sensor index", func(_ *StoryIncident, trigger *TriggerIncident) { trigger.Sensor.Index++ }},
		{"different sensor family", func(_ *StoryIncident, trigger *TriggerIncident) { trigger.Sensor.Family = 28 }},
		{"foreign report subject", func(_ *StoryIncident, trigger *TriggerIncident) { trigger.Header.Subject.Key++ }},
		{"foreign report player", func(_ *StoryIncident, trigger *TriggerIncident) { trigger.Player.CharacterKey++ }},
	} {
		t.Run(trial.name, func(t *testing.T) {
			a, _, world, scenes, body, _ := authoredTriggerReportTestContext(t, true)
			incident, err := DecodeStoryIncident(body)
			if err != nil {
				t.Fatal(err)
			}
			trigger, err := DecodeTriggerIncident(incident)
			if err != nil {
				t.Fatal(err)
			}
			trial.mutate(&incident, &trigger)
			var payload SchemaBitWriter
			if err := trigger.Header.write(&payload); err != nil {
				t.Fatal(err)
			}
			if err := trigger.Player.write(&payload); err != nil {
				t.Fatal(err)
			}
			if err := trigger.Sensor.write(&payload); err != nil {
				t.Fatal(err)
			}
			payload.WriteUint(uint64(trigger.Unknown48), 32)
			incident.Payload = payload.Bytes()
			altered, err := incident.Marshal()
			if err != nil {
				t.Fatal(err)
			}
			if err := a.authoredStrikeInput(t.Context(), world, SelectedAccountRequest{Kind: SAIncident, Body: altered}, scenes); err != nil {
				t.Fatal(err)
			}
			if got := a.game.Snapshot().State["triggers"]; got != float64(0) {
				t.Fatal("another event or resource was accepted", got)
			}
		})
	}
}

func TestAuthoredStrikeWorldTriggerRejectsUnqualifiedContexts(t *testing.T) {
	t.Parallel()
	for _, trial := range []struct {
		name   string
		mutate func(*activityInstance, *Session, *Session, map[int32]resolvedStrikeScene)
	}{
		{"binding did not opt in", func(_ *activityInstance, _, _ *Session, scenes map[int32]resolvedStrikeScene) {
			key := StorySensorKey{0xead551eb, 29, 21}
			binding := scenes[0].bindings[key]
			binding.ReportRole = 0
			scenes[0].bindings[key] = binding
		}},
		{"replaced world socket", func(a *activityInstance, _, _ *Session, _ map[int32]resolvedStrikeScene) { a.sockets[1] = &Session{} }},
		{"foreign activity", func(_ *activityInstance, _, world *Session, _ map[int32]resolvedStrikeScene) {
			world.activity = &activityInstance{}
		}},
		{"foreign selected account", func(_ *activityInstance, _, world *Session, _ map[int32]resolvedStrikeScene) {
			world.selectedCore.Join.Identity.AccountKey++
		}},
		{"foreign character", func(_ *activityInstance, _, world *Session, _ map[int32]resolvedStrikeScene) {
			world.selectedCore.Join.Identity.CharacterKey++
		}},
		{"wrong selection", func(_ *activityInstance, _, world *Session, _ map[int32]resolvedStrikeScene) {
			world.selectedCore.Selection = moonDarkBeyondActivity
		}},
		{"wrong world catalog", func(_ *activityInstance, _, world *Session, _ map[int32]resolvedStrikeScene) {
			world.selectedCore.Catalog = "moon_world"
		}},
		{"unowned world admission", func(_ *activityInstance, _, world *Session, _ map[int32]resolvedStrikeScene) {
			world.selectedCoreOwned = false
		}},
		{"unowned primary admission", func(_ *activityInstance, primary, _ *Session, _ map[int32]resolvedStrikeScene) {
			primary.selectedCoreOwned = false
		}},
		{"unpublished world", func(_ *activityInstance, _, world *Session, _ map[int32]resolvedStrikeScene) {
			world.selectedCore.Published = false
		}},
		{"unpublished primary", func(_ *activityInstance, primary, _ *Session, _ map[int32]resolvedStrikeScene) {
			primary.selectedCore.Published = false
		}},
		{"inactive world allocation", func(_ *activityInstance, _, world *Session, _ map[int32]resolvedStrikeScene) {
			world.restorationWire().active = false
		}},
		{"old world Current", func(_ *activityInstance, _, world *Session, _ map[int32]resolvedStrikeScene) {
			world.restorationWire().current.Index = 64
		}},
		{"old primary Current", func(_ *activityInstance, primary, _ *Session, _ map[int32]resolvedStrikeScene) {
			primary.restorationWire().current.Index = 64
		}},
		{"pending world scene", func(_ *activityInstance, _, world *Session, _ map[int32]resolvedStrikeScene) {
			world.restorationWire().pendingScene = []byte{1}
		}},
		{"pending primary scene", func(_ *activityInstance, primary, _ *Session, _ map[int32]resolvedStrikeScene) {
			primary.restorationWire().pendingScene = []byte{1}
		}},
		{"pending primary load", func(_ *activityInstance, primary, _ *Session, _ map[int32]resolvedStrikeScene) {
			primary.selectedCore.Load.GoalPhase = 2
		}},
		{"pending world load", func(_ *activityInstance, _, world *Session, _ map[int32]resolvedStrikeScene) {
			world.selectedCore.Load.GoalPhase = 2
		}},
		{"uncommitted primary authority", func(_ *activityInstance, primary, _ *Session, _ map[int32]resolvedStrikeScene) {
			primary.selectedCore.MissionPublishing = true
		}},
		{"uncommitted world authority", func(_ *activityInstance, _, world *Session, _ map[int32]resolvedStrikeScene) {
			world.selectedCore.MissionPublishing = true
		}},
		{"old player ordinal", func(_ *activityInstance, primary, _ *Session, _ map[int32]resolvedStrikeScene) {
			primary.selectedCore.Senses[primary.selectedCore.primaryPlayerSensorKey()].PlayerState.Core.ContentOrdinal = 8
		}},
		{"unready player", func(_ *activityInstance, primary, _ *Session, _ map[int32]resolvedStrikeScene) {
			primary.selectedCore.Senses[primary.selectedCore.primaryPlayerSensorKey()].PlayerState.Core.Unknown08 = false
		}},
		{"inactive primary lifetime", func(_ *activityInstance, primary, _ *Session, _ map[int32]resolvedStrikeScene) {
			primary.selectedCore.MissionAuthority[primary.selectedCore.lifetimeSensorKey()] = initialActivityLifetimeState(ActivityLifetimeReady)
		}},
		{"disabled primary trigger", func(_ *activityInstance, primary, _ *Session, _ map[int32]resolvedStrikeScene) {
			primary.selectedCore.MissionAuthority[StorySensorKey{0xead551eb, 29, 21}] = TriggerInitialState{}
		}},
	} {
		t.Run(trial.name, func(t *testing.T) {
			a, primary, world, scenes, body, _ := authoredTriggerReportTestContext(t, true)
			trial.mutate(a, primary, world, scenes)
			if err := a.authoredStrikeInput(t.Context(), world, SelectedAccountRequest{Kind: SAIncident, Body: body}, scenes); err != nil {
				t.Fatal(err)
			}
			if got := a.game.Snapshot().State["triggers"]; got != float64(0) {
				t.Fatal("unqualified context accepted", got)
			}
		})
	}
}

func TestAuthoredStrikeWorldTriggerReportMetadataIsExplicit(t *testing.T) {
	t.Parallel()
	for _, trial := range []struct {
		name   string
		mutate func(*authoredStrikeBinding)
	}{
		{"wrong family", func(binding *authoredStrikeBinding) { binding.Family = 4 }},
		{"world authority", func(binding *authoredStrikeBinding) { binding.Role = 2; binding.Catalog = "patrol_world" }},
		{"arbitrary report role", func(binding *authoredStrikeBinding) { binding.ReportRole = 3 }},
	} {
		t.Run(trial.name, func(t *testing.T) {
			binding := authoredStrikeBinding{ID: "find_ghosts", Registry: 0xead551eb, Family: 29, ReportRole: 2,
				Name: "cosmo_m4_phase00_array.obj_m4_o1a._player_trigger"}
			trial.mutate(&binding)
			spec := authoredStrikeSpec{Catalog: "last-array", Scenes: []authoredStrikeScene{{ID: "skywatch", Index: 0, Bindings: []authoredStrikeBinding{binding}}}}
			if _, err := spec.resolve(); err == nil {
				t.Fatal("invalid reporting metadata was accepted")
			}
		})
	}
}
