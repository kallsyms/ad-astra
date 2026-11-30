package bap

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"reflect"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// The scenario privacy fixture independently checks the source scope. This
// invariant exercises every declared constructor, including movie states and
// private Temple resource-group1 controllers, through the actual ownership gate.
func TestDarkBeyondEverySceneConstructorRespectsServiceOwnership(t *testing.T) {
	t.Parallel()
	catalogs, err := loadPackageScenes()
	if err != nil {
		t.Fatal(err)
	}
	definition := darkBeyondDefinition()
	if len(catalogs["moon"]) != 15 {
		t.Fatal("lost declared mission states")
	}
	for _, scene := range catalogs["moon"] {
		t.Run(fmt.Sprintf("%d/%d", scene.MapBubble, scene.StateIndex), func(t *testing.T) {
			core := &selectedAccountCore{Catalog: "moon", Role: SelectedAccountPrimaryStream,
				Selection: moonDarkBeyondActivity, Definition: definition.Global}
			if err := definition.Adapter.InitializeScene(core, scene); err != nil {
				t.Fatal("primary entry crossed the authored service scope", err)
			}
			if scene.MapBubble == 6 {
				for key := range core.SensorAuthority {
					if key.Key == darkBeyondAnchor {
						t.Fatal("primary constructed public Anchor ambient authority", key)
					}
				}
				for key := range core.MissionAuthority {
					if key.Key == darkBeyondAnchor {
						t.Fatal("primary constructed public Anchor mission authority", key)
					}
				}
			}
			if scene.MapBubble == 3 && scene.StateIndex == 0 {
				device, err := scene.sensorNamed("43f9e8c0", "o_gate_intro", 4)
				if err != nil {
					t.Fatal(err)
				}
				key, err := device.sensorKey()
				if err != nil || !core.ownsSensorResource(device) || core.MissionAuthority[key] == nil {
					t.Fatal("private Temple hosting lost its owned gate", err)
				}
			}
		})
	}
}

func TestDarkBeyondRemainingBindingsAndEffectsRespectServiceOwnership(t *testing.T) {
	t.Parallel()
	definition := darkBeyondDefinition()
	spec := darkBeyondSpec()
	scenes, err := spec.resolve()
	if err != nil {
		t.Fatal(err)
	}
	check := func(index int32, role int, registry uint32, name string, family int) {
		t.Helper()
		catalog := "moon"
		stream := SelectedAccountPrimaryStream
		if role == 2 {
			catalog, stream = "moon_world", SelectedAccountCurrentWorldStream
		}
		scene, err := destinationPackageScene(catalog, index)
		if err != nil {
			t.Fatal(err)
		}
		controller, err := scene.sensorNamed(fmt.Sprintf("%08x", registry), name, family)
		if err != nil {
			t.Fatal(index, name, err)
		}
		core := &selectedAccountCore{Catalog: catalog, Role: stream, Selection: moonDarkBeyondActivity,
			Definition: definition.Global}
		if !core.ownsSensorResource(controller) {
			t.Fatal("remaining mission controller addressed another service", index, role, name)
		}
	}
	for index, scene := range scenes {
		for _, binding := range scene.bindings {
			check(index, binding.sourceRole(), binding.Registry, binding.Name, binding.Family)
			if binding.ID == "anchor-scan" && (binding.sourceRole() != 2 || binding.Catalog != "moon_world") {
				t.Fatal("Anchor observation was not bound to its source world service")
			}
		}
	}
	for _, objective := range darkBeyondObjectives {
		commands, err := darkBeyondObjectiveCommands(objective.ID)
		if err != nil {
			t.Fatal(err)
		}
		for _, command := range commands {
			check(objective.Map*8, command.Role, command.Registry, command.Name, command.Family)
		}
	}
	for _, encounter := range []struct {
		name  string
		index int32
	}{
		{"accelerator-residents", 8}, {"accelerator-finished", 8},
		{"defense-1", 8}, {"defense-2", 8},
		{"anchor-terminal", 48}, {"dead-guardian", 24},
		{"temple-hive", 24}, {"temple-court", 24}, {"final-ghost", 24}, {"cleanup", 24},
	} {
		commands, err := darkBeyondEffects(game.Command{Type: "encounter.activate", Objective: encounter.name}, nil)
		if err != nil {
			t.Fatal(encounter.name, err)
		}
		for _, command := range commands {
			check(encounter.index, command.Role, command.Registry, command.Name, command.Family)
		}
	}
}

// This uses a normal authenticated admission, then the captured Current48
// fields through the real handler. Earlier startup/player state is explicit
// fixture setup; it is not a replay of the separately validated intro movie.
func TestDarkBeyondCapturedCurrent48InitializesPrimaryScene(t *testing.T) {
	t.Parallel()
	main := newPeerPublicationSession(t, NewRegistry(), nil, t.Name())
	if _, err := main.resourceActivity.selectActivity(moonDarkBeyondActivity); err != nil {
		t.Fatal(err)
	}
	session, join := admitGeneratedMissionForTest(t, main, "anchor-primary", moonDarkBeyondActivity)
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	session.lifetime, session.outbound = ctx, make(chan outboundBatch, 8)
	session.conn, session.cryptoReady, session.crypto = &storyPartialWriteConn{}, true,
		newSessionCryptoFromPlaintext(sessionPlaintext())
	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			select {
			case <-ctx.Done():
				return
			case batch := <-session.outbound:
				err := session.writeMessages(batch.messages)
				if batch.done != nil {
					batch.done <- err
				}
			}
		}
	}()
	t.Cleanup(func() {
		cancel()
		<-done
		session.retireSelectedAccountCore()
	})
	core := session.selectedCore
	core.Startup = nil // The captured handoff follows the completed 9→8 startup.
	core.Story.Started, core.Published, core.ClientSceneInitialized = true, true, true
	core.Load.GoalPhase = 0
	session.towerBubble.current = resourcePointer(phaseSceneReferenceForTest(t, "moon", 8))
	var fixture struct {
		Current struct {
			Ordinal int32
			Index   int32
			Hash    uint32
			Kind    int8
			Mode    int8
		}
	}
	data, err := os.ReadFile("testdata/dark-beyond/anchor-current48.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	if fixture.Current.Index != 48 {
		t.Fatal("fixture lost its actual Anchor boundary")
	}
	var body SchemaBitWriter
	body.WriteBit(true)
	writeWorldDelta(&body, worldAuthority{Current: &worldReference{
		bubbleReference: bubbleReference{Ordinal: fixture.Current.Ordinal, Index: fixture.Current.Index, Hash: fixture.Current.Hash,
			Kind: fixture.Current.Kind, Mode: fixture.Current.Mode},
	}})
	request := NewSelectedAccountRequest(join.ServiceToken, SAClientAuthoritativeDataUpdate, body.Bytes(), 0)
	if _, err := session.handleSelectedAccountCore(ctx, request); err != nil {
		t.Fatal("captured Current48 could not construct its primary scene", err)
	}
	if session.towerBubble.current.Index != 48 || !core.ClientSceneInitialized {
		t.Fatal("normal handler did not commit and initialize Current48")
	}
	if _, exists := core.SensorAuthority[StorySensorKey{darkBeyondAnchor, 3, 16}]; exists {
		t.Fatal("primary stole public Anchor objective")
	}
}

// Reuse the real accelerator interaction's native schema, replacing only the
// target token for this explicit Anchor stimulus. This is not native Anchor
// acceptance, and the original fixture is checked before constructing it.
func darkBeyondAnchorInteractionFixture(t *testing.T) ([]byte, uint64) {
	t.Helper()
	var fixture struct {
		Rows []struct {
			Inner string `json:"inner_hex"`
		}
	}
	data, err := os.ReadFile("testdata/dark-beyond/anchor-interaction-shape.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &fixture); err != nil || len(fixture.Rows) != 1 {
		t.Fatal("owned native scan fixture", err)
	}
	body, err := hex.DecodeString(fixture.Rows[0].Inner)
	if err != nil {
		t.Fatal(err)
	}
	incident, err := DecodeStoryIncident(body)
	if err != nil {
		t.Fatal(err)
	}
	interaction, err := DecodeInteractionIncident(incident)
	if err != nil || interaction.Target != darkBeyondAcceleratorToken || !interaction.ownedBy(interaction.Player.CharacterKey) {
		t.Fatal("source interaction shape or ownership changed", err)
	}
	var bits SchemaBitWriter
	if err := interaction.Header.write(&bits); err != nil {
		t.Fatal(err)
	}
	if err := interaction.Player.write(&bits); err != nil {
		t.Fatal(err)
	}
	bits.WriteUint(uint64(darkBeyondAnchorToken), 32)
	for _, position := range interaction.Position {
		bits.WriteUint(uint64(math.Float32bits(position)), 32)
	}
	bits.WriteUint(uint64(interaction.Unknown60), 32)
	incident.Payload = bits.Bytes()
	body, err = incident.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	return body, interaction.Player.CharacterKey
}

func TestDarkBeyondAnchorProjectsAndAcceptsOnlyOwnedWorldInteraction(t *testing.T) {
	t.Parallel()
	body, character := darkBeyondAnchorInteractionFixture(t)
	for _, trial := range []struct {
		name   string
		mutate func(*activityInstance, *Session, *Session)
		want   float64
	}{
		{name: "owned current world and duplicate", want: 1},
		{name: "foreign activity", mutate: func(_ *activityInstance, _, w *Session) { w.activity = &activityInstance{} }},
		{name: "replaced socket", mutate: func(a *activityInstance, _, _ *Session) { a.sockets[1] = &Session{} }},
		{name: "foreign character", mutate: func(_ *activityInstance, _, w *Session) { w.selectedCore.Join.Identity.CharacterKey++ }},
		{name: "wrong catalog", mutate: func(_ *activityInstance, _, w *Session) { w.selectedCore.Catalog = "mars_world" }},
		{name: "wrong role", mutate: func(_ *activityInstance, _, w *Session) { w.selectedCore.Role = SelectedAccountPrimaryStream }},
		{name: "previous world Current", mutate: func(a *activityInstance, _, _ *Session) { a.sockets[1].towerBubble.current.Index = 8 }},
		{name: "world pending load", mutate: func(a *activityInstance, _, _ *Session) { a.sockets[1].towerBubble.pendingScene = []byte{1} }},
		{name: "primary pending load", mutate: func(_ *activityInstance, p, _ *Session) {
			p.selectedCore.ResumedMission = true
			p.selectedCore.Load.GoalPhase = 2
		}},
		{name: "primary lacks fresh Ready", mutate: func(_ *activityInstance, p, _ *Session) { p.selectedCore.Senses = nil }},
		{name: "previous primary Current", mutate: func(_ *activityInstance, p, _ *Session) { p.towerBubble.current.Index = 8 }},
		{name: "disabled object", mutate: func(_ *activityInstance, _, w *Session) {
			w.selectedCore.MissionAuthority[StorySensorKey{darkBeyondAnchor, 4, 56}] = ObjectInitialState{Enabled: false}
		}},
	} {
		t.Run(trial.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
			defer cancel()
			runtime, err := game.OpenDefinition(ctx, t.Name(), "owner", game.Definition{Activity: "anchor-ownership-test", Source: `(function(ctx) {
                ctx.on("activity.created", function() { ctx.state.scene = "anchor";
                    ctx.state.sceneEpoch = 2; ctx.state.observationEpoch = 1; ctx.state.scans = 0; });
                ctx.on("strike.interaction", function(event) {
                    if (event.name === "anchor-scan" && event.scene === "anchor") ctx.state.scans++;
                });
            })`}, nil)
			if err != nil {
				t.Fatal(err)
			}
			if err := runtime.Dispatch(ctx, game.Event{ID: "create", Type: "activity.created"}); err != nil {
				t.Fatal(err)
			}
			definition := darkBeyondDefinition()
			primary := &Session{restorationSocket: 1, selectedCoreOwned: true, selectedCore: &selectedAccountCore{
				Catalog: "moon", Role: SelectedAccountPrimaryStream, Definition: definition.Global,
				Selection: moonDarkBeyondActivity, ClientSceneInitialized: true, Story: &storyMissionState{Started: true},
				Join: SelectedAccountJoin{Identity: SelectedAccountJoinIdentity{CharacterKey: character}}}}
			primary.towerBubble.current = &bubbleReference{Index: 48}
			player := initialPlayerSensorState(0)
			player.Core = PlayerCore{ContentOrdinal: 6, Unknown08: true, Unknown09: true}
			playerKey := primary.selectedCore.primaryPlayerSensorKey()
			primary.selectedCore.Senses = map[StorySensorKey]StorySenseRecord{playerKey: {Sensor: playerKey, Sequence: 1, PlayerState: &player}}
			world := &Session{restorationSocket: 2, selectedCoreOwned: true, selectedCore: &selectedAccountCore{
				Catalog: "moon_world", Role: SelectedAccountCurrentWorldStream, ClientSceneInitialized: true,
				Selection: moonDarkBeyondActivity, Definition: definition.Global,
				Join: SelectedAccountJoin{Identity: SelectedAccountJoinIdentity{CharacterKey: character}}}}
			activity := &activityInstance{kind: "anchor-ownership-test", game: runtime, sockets: [4]*Session{primary, world}}
			primary.activity, world.activity = activity, activity
			world.towerBubble.current = &bubbleReference{Index: 48}
			for _, session := range []*Session{primary, world} {
				session.outbound = make(chan outboundBatch, 1)
				go func() {
					for {
						select {
						case <-ctx.Done():
							return
						case batch := <-session.outbound:
							batch.done <- nil
						}
					}
				}()
			}
			commands, err := darkBeyondObjectiveCommands("moonbase")
			if err != nil {
				t.Fatal(err)
			}
			objects, err := darkBeyondEffects(game.Command{Type: "encounter.activate", Objective: "anchor-terminal"}, nil)
			if err != nil {
				t.Fatal(err)
			}
			if err := activity.projectStoryCommands(ctx, "anchor-entry", append(commands, objects...)); err != nil {
				t.Fatal("real world projection rejected Anchor entry", err)
			}
			objectKey, filterKey := StorySensorKey{darkBeyondAnchor, 4, 56}, StorySensorKey{darkBeyondAnchor, 33, 57}
			object, ok := world.selectedCore.MissionAuthority[objectKey].(ObjectInitialState)
			filter, filterOK := world.selectedCore.MissionAuthority[filterKey].(ObjectFilterState)
			playerAuthority, playerOK := primary.selectedCore.MissionAuthority[playerKey].(missionPlayerState)
			if !ok || !object.Enabled || object.Generation <= 0 || !filterOK ||
				!reflect.DeepEqual(filter, interactionTokenFilter(darkBeyondAnchorToken)) || !playerOK ||
				!reflect.DeepEqual(playerAuthority.ObjectTokens, []uint32{darkBeyondAnchorToken}) {
				t.Fatal("Anchor did not split world object/filter from primary token", object, filter, playerAuthority)
			}
			if primary.selectedCore.MissionAuthority[objectKey] != nil || primary.selectedCore.MissionAuthority[filterKey] != nil {
				t.Fatal("primary acquired public console authority")
			}
			scenes, err := darkBeyondSpec().resolve()
			if err != nil {
				t.Fatal(err)
			}
			if trial.mutate != nil {
				trial.mutate(activity, primary, world)
			}
			for range 2 {
				if err := activity.authoredStrikeInput(ctx, world, SelectedAccountRequest{Kind: SAIncident, Body: body}, scenes); err != nil {
					t.Fatal(err)
				}
			}
			if got := runtime.Snapshot().State["scans"]; got != trial.want {
				t.Fatal("incorrect owned-world or duplicate admission", got, trial.want)
			}
		})
	}
}
