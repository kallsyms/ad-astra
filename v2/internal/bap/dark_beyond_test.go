package bap

import (
	"context"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"strconv"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestDarkBeyondResumeReconcilesActualSameSceneAdmission(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	definition := darkBeyondDefinition()
	adapter := *definition.Mission
	definition.Mission = &adapter
	runtime, err := game.OpenDefinition(t.Context(), t.Name(), "owner", adapter.Definition(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := runtime.Dispatch(t.Context(), game.Event{ID: "create", Type: "activity.created"}); err != nil {
		t.Fatal(err)
	}
	core := &selectedAccountCore{Catalog: "moon", Selection: moonDarkBeyondActivity, Definition: definition.Global,
		Role: SelectedAccountPrimaryStream, ClientSceneInitialized: true, Story: &storyMissionState{Started: true}}
	scene, err := destinationPackageScene("moon", 8)
	if err != nil {
		t.Fatal(err)
	}
	if err := adapter.InitializeScene(core, scene); err != nil {
		t.Fatal(err)
	}
	session := &Session{selectedCore: core, selectedCoreOwned: true, restorationSocket: 1,
		outbound: make(chan outboundBatch, 1)}
	session.towerBubble.current = &bubbleReference{Index: 8, Ordinal: 1, Hash: EmptyDefinitionHash}
	activity := &activityInstance{kind: definition.Kind, selection: moonDarkBeyondActivity, policy: &definition,
		game: runtime, sockets: [4]*Session{session}}
	session.activity = activity
	go func() {
		for {
			select {
			case batch := <-session.outbound:
				batch.done <- nil
			case <-ctx.Done():
				return
			}
		}
	}()
	var projected []game.Command
	adapter.Project = func(ctx context.Context, activity *activityInstance, command game.Command, state map[string]any) error {
		projected = append(projected, command)
		commands, err := darkBeyondEffects(command, state)
		if err != nil {
			return err
		}
		return activity.projectStoryCommands(ctx, command.ID, commands)
	}
	player := initialPlayerSensorState(0)
	player.Core = PlayerCore{ContentOrdinal: 1, Unknown08: true, Unknown09: true}
	playerKey := core.primaryPlayerSensorKey()
	core.Senses = map[StorySensorKey]StorySenseRecord{playerKey: {Sensor: playerKey, Sequence: 1, PlayerState: &player}}
	if err := adapter.ReconcileScene(t.Context(), activity, session); err != nil {
		t.Fatal(err)
	}
	before := runtime.Snapshot().State
	if before["scene"] != "accelerator" || before["phase"] != "scan-accelerator" {
		t.Fatal("first real adapter admission did not bind accelerator", before)
	}
	assertScan := func(wantActors int) {
		t.Helper()
		playerAuthority, ok := core.MissionAuthority[playerKey].(missionPlayerState)
		if !ok || !reflect.DeepEqual(playerAuthority.ObjectTokens, []uint32{darkBeyondAcceleratorToken}) ||
			playerAuthority.Core != player.Core {
			t.Fatal("available scan omitted its bound-player token or changed Ready", playerAuthority)
		}
		objectKey := StorySensorKey{darkBeyondMission, 4, 7}
		filterKey := StorySensorKey{darkBeyondMission, 33, 40}
		object, ok := core.MissionAuthority[objectKey].(ObjectInitialState)
		if !ok || !object.Enabled || len(object.Arguments) != 2 || object.Arguments[0].Filter == nil ||
			object.Arguments[0].Filter.Reference == nil || *object.Arguments[0].Filter.Reference != filterKey {
			t.Fatal("scan did not publish its installed object/filter relation", object)
		}
		filter, ok := core.MissionAuthority[filterKey].(ObjectFilterState)
		if !ok || !reflect.DeepEqual(filter, interactionTokenFilter(darkBeyondAcceleratorToken)) {
			t.Fatal("scan filter did not match the exact player token", filter)
		}
		actors := 0
		for key, authority := range core.MissionAuthority {
			switch state := authority.(type) {
			case ActorSensorState:
				if state.Enabled {
					actors++
				}
			case SquadSensorState:
				if state.DesiredMemberCounts != nil {
					for _, count := range *state.DesiredMemberCounts {
						if count != 0 {
							t.Fatal("available scan admitted defense before interaction", key, state)
						}
					}
				}
			}
		}
		if actors != wantActors {
			t.Fatal("scan removed or fabricated fixed combatants", actors, wantActors)
		}
	}
	// Original535 independently constructs all8 room actors disabled/gen0.
	// Guide/video order earns the first allocation at the real scan.
	assertScan(0)
	if err := runtime.Dispatch(ctx, game.Event{ID: "scan-before-owned-combat", Type: "strike.interaction", Data: map[string]any{"name": "accelerator-scan", "scene": "accelerator", "epoch": before["sceneEpoch"], "observationEpoch": before["observationEpoch"]}}); err != nil {
		t.Fatal(err)
	}
	if err := activity.drain(ctx); err != nil {
		t.Fatal(err)
	}
	actor := darkBeyondFixedActors[0]
	data := map[string]any{"name": actor.ID, "scene": "accelerator", "epoch": before["sceneEpoch"],
		"observationEpoch": before["observationEpoch"], "authorityGeneration": 1, "generation": 1,
		"killed": true, "requiresDeathWitness": true, "allowsRetiredDeathWitness": true}
	for index, kind := range []string{"strike.actor", "strike.actor.killed", "strike.actor"} {
		data["sequence"] = index + 1
		data["bodyVitality"] = 14
		data["retired"] = false
		if index == 2 {
			data["bodyVitality"], data["retired"] = 0, true
		}
		if err := runtime.Dispatch(t.Context(), game.Event{ID: fmt.Sprint("owned-death/", index), Type: kind, Data: data}); err != nil {
			t.Fatal(err)
		}
	}
	if runtime.Snapshot().State["clearedActors"].(map[string]any)[actor.ID] != true {
		t.Fatal("setup did not earn the actual fixed actor gate")
	}
	if err := adapter.Resume(t.Context(), activity, "new-primary"); err != nil {
		t.Fatal(err)
	}
	if err := activity.drain(t.Context()); err != nil {
		t.Fatal(err)
	}
	projected = nil
	core.Senses = nil
	if err := adapter.ReconcileScene(t.Context(), activity, session); err != nil || len(projected) != 0 {
		t.Fatal("Resume published actors before fresh player readiness", err, projected)
	}
	player.Core.Unknown09 = false
	core.Senses = map[StorySensorKey]StorySenseRecord{playerKey: {Sensor: playerKey, Sequence: 2, PlayerState: &player}}
	if err := adapter.ReconcileScene(t.Context(), activity, session); err != nil || len(projected) != 0 {
		t.Fatal("Ready without Started reconstructed actors", err)
	}
	player.Core.Unknown09 = true
	if err := adapter.ReconcileScene(t.Context(), activity, session); err != nil {
		t.Fatal(err)
	}
	after := runtime.Snapshot().State
	if len(projected) == 0 || after["scene"] != "accelerator" || after["phase"] != "accelerator-defense" || after["needsRestore"] != false ||
		after["sceneEpoch"] != before["sceneEpoch"] || after["observationEpoch"] != float64(1) ||
		after["clearedActors"].(map[string]any)[actor.ID] != true {
		t.Fatal("fresh same-scene admission lost earnings or skipped reconstruction", after, projected)
	}
	enabled := 0
	for _, authority := range core.MissionAuthority {
		if actor, ok := authority.(ActorSensorState); ok && actor.Enabled {
			enabled++
		}
	}
	if enabled != 7 {
		t.Fatal("restore lost live actors or resurrected earned death", enabled)
	}
	for _, command := range projected {
		if command.Type != "encounter.activate" {
			continue
		}
		commands, err := darkBeyondEffects(command, after)
		if err != nil {
			t.Fatal(err)
		}
		for _, sensor := range commands {
			if sensor.Family == 2 && sensor.Name == actor.Name && sensor.State.(ActorSensorState).Enabled {
				t.Fatal("earned fixed actor was re-admitted")
			}
		}
	}
	count := len(projected)
	if err := adapter.ReconcileScene(t.Context(), activity, session); err != nil || len(projected) != count {
		t.Fatal("duplicate same-scene readiness repeated reconstruction", err)
	}
	// An owned policy interaction now starts the positive-demand defense. The
	// real native scan remains a separate acceptance boundary.
	for index := range 2 {
		if err := runtime.Dispatch(ctx, game.Event{ID: fmt.Sprint("scan/", index), Type: "strike.interaction",
			Data: map[string]any{"name": "accelerator-scan", "scene": "accelerator", "epoch": after["sceneEpoch"],
				"observationEpoch": after["observationEpoch"]}}); err != nil {
			t.Fatal(err)
		}
		if err := activity.drain(ctx); err != nil {
			t.Fatal(err)
		}
	}
	defense, err := (storySensorCommand{Registry: darkBeyondAccelerator, Name: "sq_drop_initial", Family: 1}).sensorKey("moon")
	if err != nil {
		t.Fatal(err)
	}
	squad, ok := core.MissionAuthority[defense].(SquadSensorState)
	if !ok || squad.Generation == nil || *squad.Generation != 1 || squad.DesiredMemberCounts == nil ||
		!reflect.DeepEqual(*squad.DesiredMemberCounts, []int16{3, 1}) || runtime.Snapshot().State["defenseWave"] != float64(1) {
		t.Fatal("owned/duplicate scan did not admit exactly the first defense", squad)
	}
}

type darkBeyondResource struct {
	Tag   string `json:"tag"`
	Spans []struct {
		Offset int    `json:"offset"`
		Hex    string `json:"hex"`
	} `json:"spans"`
}

func darkBeyondFixture(t *testing.T, name string, value any) {
	t.Helper()
	blob, err := os.ReadFile("../../../testdata/research/ps3/analysis/20261010-dark-beyond-source/" + name)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(blob, value); err != nil {
		t.Fatal(err)
	}
}

func darkBeyondRawWord(t *testing.T, resources []darkBeyondResource, tag string, offset int) uint32 {
	t.Helper()
	for _, resource := range resources {
		if resource.Tag != tag {
			continue
		}
		for _, span := range resource.Spans {
			blob, err := hex.DecodeString(span.Hex)
			if err != nil {
				t.Fatal(err)
			}
			start := offset - span.Offset
			if start >= 0 && start+4 <= len(blob) {
				return binary.BigEndian.Uint32(blob[start : start+4])
			}
		}
	}
	t.Fatalf("missing independent source span %s+%x", tag, offset)
	return 0
}

func TestDarkBeyondFixedCombatantsMatchRawNativeIdentityAndMember(t *testing.T) {
	var fixture struct {
		Actors []struct {
			Registry        string `json:"registry"`
			Squad           string `json:"squad"`
			SquadDefinition string `json:"squad_definition"`
			Member          string `json:"member_name_hash"`
			Tiers           []struct {
				Tier           int    `json:"tier"`
				Entity         string `json:"entity"`
				EntityRow      int    `json:"entity_component_row"`
				Component      string `json:"component"`
				Definition     int    `json:"definition_offset"`
				Interface      string `json:"interface"`
				InterfaceField int    `json:"interface_field_offset"`
				Initializer    int    `json:"initializer_offset"`
			} `json:"tiers"`
		} `json:"actors"`
		Resources []darkBeyondResource `json:"resources"`
	}
	darkBeyondFixture(t, "fixed-actor-identities.json", &fixture)
	if len(fixture.Actors) != 16 {
		t.Fatal("independent fixed roster changed")
	}
	scenes, err := darkBeyondSpec().resolve()
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, source := range fixture.Actors {
		if len(source.Tiers) != 3 {
			t.Fatal("lost candidate tiers", source.Squad)
		}
		for tier, data := range source.Tiers {
			if data.Tier != tier || darkBeyondRawWord(t, fixture.Resources, data.Entity, data.EntityRow) != fixtureHex(t, data.Component) ||
				darkBeyondRawWord(t, fixture.Resources, data.Component, data.Definition-4) != 0x80801308 ||
				darkBeyondRawWord(t, fixture.Resources, data.Component, data.InterfaceField) != fixtureHex(t, data.Interface) {
				t.Fatal("typed entity/AI interface join changed", source.Squad, tier)
			}
			combatant := darkBeyondRawWord(t, fixture.Resources, source.SquadDefinition, data.Initializer+0x10)
			if combatant == EmptyDefinitionHash {
				combatant = darkBeyondRawWord(t, fixture.Resources, data.Interface, 4)
			}
			if tier != 0 {
				continue
			} // Only ordinary171 selects candidate tier zero.
			matches := 0
			for _, actor := range darkBeyondFixedActors {
				if actor.Registry != fixtureHex(t, source.Registry) || actor.Squad != source.Squad || actor.Member != fixtureHex(t, source.Member) {
					continue
				}
				matches++
				if actor.Combatant != combatant || seen[actor.ID] {
					t.Fatal("ordinary combatant differs from native source", actor)
				}
				seen[actor.ID] = true
				found := false
				for _, binding := range scenes[actor.Map*8].bindings {
					if binding.ID == actor.ID {
						found = binding.Family == 2 && binding.CombatantHash == combatant && binding.MemberNameHash == actor.Member && binding.RequireDeathWitness
					}
				}
				if !found {
					t.Fatal("fixed actor lost current-member death fence", actor.ID)
				}
			}
			if matches != 1 {
				t.Fatal("fixed member is missing or ambiguous", source.Squad, source.Member)
			}
		}
	}
	if len(seen) != len(darkBeyondFixedActors) {
		t.Fatal("production actor has no raw identity proof")
	}
}

func fixtureHex(t *testing.T, value string) uint32 {
	t.Helper()
	n, err := strconv.ParseUint(value, 16, 32)
	if err != nil {
		t.Fatal(err)
	}
	return uint32(n)
}

func TestDarkBeyondPhasesInteractionsAndMovieScopesFromRawSources(t *testing.T) {
	var fixture struct {
		Phases []struct {
			Index, Offset int
			Hash          string
		} `json:"phases"`
		Interactions []struct {
			Key    string
			Index  int
			Config string `json:"config_tag"`
			Offset int    `json:"descriptor_offset"`
			Token  string `json:"object_token"`
		} `json:"interactions"`
		Resources []darkBeyondResource `json:"resources"`
	}
	darkBeyondFixture(t, "source-contract.json", &fixture)
	if len(fixture.Phases) != 9 || len(fixture.Interactions) != 4 {
		t.Fatal("source contract incomplete")
	}
	for index, phase := range fixture.Phases {
		if phase.Index != index || authoredNameHash(darkBeyondPhases[index]) != fixtureHex(t, phase.Hash) ||
			darkBeyondRawWord(t, fixture.Resources, "80d4c00b", phase.Offset) != authoredNameHash(darkBeyondPhases[index]) {
			t.Fatal("lifetime phase differs from installed order", index)
		}
	}
	expected := map[StorySensorKey]uint32{{darkBeyondMission, 4, 7}: darkBeyondAcceleratorToken, {darkBeyondAnchor, 4, 56}: darkBeyondAnchorToken,
		{darkBeyondMission, 4, 23}: darkBeyondGuardianToken, {darkBeyondMission, 4, 38}: darkBeyondGhostToken}
	for _, object := range fixture.Interactions {
		key := StorySensorKey{fixtureHex(t, object.Key), 4, object.Index}
		if expected[key] != fixtureHex(t, object.Token) || darkBeyondRawWord(t, fixture.Resources, object.Config, object.Offset+52) != expected[key] {
			t.Fatal("interaction used a guessed token", key)
		}
	}
	movie := darkBeyondDefinition().Mission.Cinematics[0]
	if movie.Scene.Index != 25 || movie.PhaseIndex != 5 || movie.PhaseHash != 0xe9c9f974 || movie.Return == nil || movie.Return.Index != 24 || movie.Return.Hash != darkBeyondRawWord(t, fixture.Resources, "80d6ed85", 304) {
		t.Fatal("later movie/return source mismatch", movie)
	}
	for _, sceneIndex := range []int32{9, 25} {
		scene, err := destinationPackageScene("moon", sceneIndex)
		if err != nil {
			t.Fatal(err)
		}
		name := movie.SensorName
		if sceneIndex == 9 {
			name = darkBeyondDefinition().Mission.Startup.CinematicName
		}
		if _, err := scene.sensorNamed("7029bd3d", name, 6); err != nil {
			t.Fatal(err)
		}
	}
	playable, err := destinationPackageScene("moon", 24)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := playable.sensorNamed("7029bd3d", movie.SensorName, 6); err == nil {
		t.Fatal("movie was invented in the playable scene")
	}
}

func TestDarkBeyondColdConstructionAndFirstActorAdmission(t *testing.T) {
	for _, current := range []int32{8, 24} {
		t.Run(fmt.Sprint(current), func(t *testing.T) {
			definition := darkBeyondDefinition()
			core := &selectedAccountCore{Catalog: "moon", Role: SelectedAccountPrimaryStream, Selection: moonDarkBeyondActivity, Definition: definition.Global}
			scene, err := destinationPackageScene("moon", current)
			if err != nil {
				t.Fatal(err)
			}
			if err := definition.Mission.InitializeScene(core, scene); err != nil {
				t.Fatal(err)
			}
			for key, state := range core.MissionAuthority {
				if key.Variant == 1 || key.Variant == 2 {
					t.Fatal("constructor fabricated cohort authority", key, state)
				}
			}
			name := "accelerator-residents"
			if current == 24 {
				name = "temple-hive"
			}
			commands, err := darkBeyondEffects(game.Command{Type: "encounter.activate", Objective: name}, nil)
			if err != nil {
				t.Fatal(err)
			}
			actors := 0
			for _, command := range commands {
				if command.Family != 1 && command.Family != 2 {
					continue
				}
				key, err := command.sensorKey("moon")
				if err != nil {
					t.Fatal(err)
				}
				if _, _, err := core.applyMissionSensorCommand(key, command.State, command.Restart, 100); err != nil {
					t.Fatal(err)
				}
				switch state := core.MissionAuthority[key].(type) {
				case SquadSensorState:
					if state.Generation == nil || *state.Generation != 1 || state.DesiredMemberCounts == nil {
						t.Fatal("fixed squad lost first lifetime", state)
					}
					for _, count := range *state.DesiredMemberCounts {
						if count != 0 {
							t.Fatal("fixed member also requested dynamically", key)
						}
					}
				case ActorSensorState:
					actors++
					if !state.Enabled || state.Generation == nil || *state.Generation != 1 {
						t.Fatal("first admission left actor unbound", state)
					}
					kind, data, ok := authoredStrikeSenseData(StorySenseRecord{Sensor: key, Sequence: 1, NativeFields: map[int]uint64{0: 1, 8: 14, 9: 0, 10: 0}}, state)
					if !ok || kind != "actor" || data["authorityGeneration"] != uint32(1) {
						t.Fatal("first current getter cannot bind", kind, data)
					}
				}
			}
			want := 8
			if current == 24 {
				want = 7
			}
			if actors != want {
				t.Fatal("missing initial fixed actors", actors, want)
			}
			before := make(map[StorySensorKey]uint32)
			for key, state := range core.MissionAuthority {
				if actor, ok := state.(ActorSensorState); ok {
					before[key] = *actor.Generation
				}
			}
			if err := definition.Mission.InitializeScene(core, scene); err != nil {
				t.Fatal(err)
			}
			for key, generation := range before {
				retained, ok := core.MissionAuthority[key].(ActorSensorState)
				if !ok || retained.Generation == nil || *retained.Generation != generation {
					t.Fatal("refresh replaced native actor lifetime")
				}
			}
		})
	}
}

func TestDarkBeyondCapabilitiesResolveOnlyAuthoredControllers(t *testing.T) {
	spec := darkBeyondSpec()
	if _, err := spec.resolve(); err != nil {
		t.Fatal(err)
	}
	for _, capability := range spec.Definition().Commands {
		if capability.Type != "objective.activate" && capability.Type != "encounter.activate" {
			continue
		}
		for _, name := range capability.Names {
			if projectAuthoredStrikeCommonCapability(t, spec, capability.Type, name) {
				continue
			}
			var commands []storySensorCommand
			var err error
			if capability.Type == "encounter.activate" && name == "presentation/startup-landing" {
				policy := darkBeyondDefinition().Mission.StartupPresentation
				if policy == nil {
					t.Fatal("startup capability lacks its registered policy")
				}
				commands = policy.Commands
			} else {
				commands, err = darkBeyondEffects(game.Command{Type: capability.Type, Objective: name}, nil)
			}
			if err != nil {
				t.Fatal(err)
			}
			for _, command := range commands {
				if _, err := command.sensorKey("moon"); err != nil {
					t.Fatal(err)
				}
				if command.State != nil {
					if _, err := command.State.record(false); err != nil {
						t.Fatal(err)
					}
				}
			}
		}
	}
}

func TestDarkBeyondScenePrivacyMatchesRawScenarioRecords(t *testing.T) {
	var fixture struct {
		States []struct {
			Hash   string `json:"state_hash"`
			Index  int32  `json:"state_index"`
			Entry  string `json:"entry_tag"`
			Map    int32  `json:"map_bubble"`
			Offset int    `json:"scenario_record_offset"`
		} `json:"states"`
		Resources []darkBeyondResource `json:"resources"`
	}
	darkBeyondFixture(t, "scene-scope.json", &fixture)
	catalogs, err := loadPackageScenes()
	if err != nil {
		t.Fatal(err)
	}
	scenes := catalogs["moon"]
	if len(fixture.States) != 15 || len(scenes) != len(fixture.States) {
		t.Fatal("lost authored Moon state scope")
	}
	seen := make(map[string]bool)
	public := 0
	for _, source := range fixture.States {
		flag := darkBeyondRawWord(t, fixture.Resources, "80d4c00b", source.Offset+12) >> 24
		if flag > 1 || darkBeyondRawWord(t, fixture.Resources, "80d4c00b", source.Offset+4) != fixtureHex(t, source.Hash) ||
			darkBeyondRawWord(t, fixture.Resources, "80d4c00b", source.Offset+52) != fixtureHex(t, source.Entry) ||
			darkBeyondRawWord(t, fixture.Resources, source.Entry, 12) != uint32(source.Map) {
			t.Fatal("typed raw scenario/entry scope changed", source.Hash)
		}
		if flag == 1 {
			public++
		}
		for _, scene := range scenes {
			if scene.StateHash != source.Hash {
				continue
			}
			if seen[source.Hash] || scene.StateIndex != source.Index || scene.MapBubble != source.Map ||
				scene.EntryTag != source.Entry || scene.Public == nil || *scene.Public != (flag == 1) {
				t.Fatal("embedded scene lost authored privacy", source.Hash)
			}
			seen[source.Hash] = true
		}
	}
	if len(seen) != 15 || public != 2 {
		t.Fatal("missing or invented public/private scope", len(seen), public)
	}
	if _, err := privateResourceDefinitions(scenes, false); err != nil {
		t.Fatal("authored private resources cannot be owned", err)
	}
}
