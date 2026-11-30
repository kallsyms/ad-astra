package bap

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// Validate the script's complete encounter vocabulary against independently
// extracted package bindings. A typo or wrong family must fail before launch.
func TestCrotasCommandsAddressAuthoredControllers(t *testing.T) {
	t.Parallel()
	scene, err := packageScene("crotas-end", "53ff6ee4")
	if err != nil {
		t.Fatal(err)
	}
	for _, capability := range game.CrotasEndDefinition(false).Commands {
		if capability.Type != "encounter.activate" {
			continue
		}
		for _, name := range capability.Names {
			// Travel publishes membership/global load state, covered by the
			// partial-write travel test; it does not address a sensor controller.
			if name == "hellmouth-bridge" || name == "bridge-travel" {
				continue
			}
			commands, ok := crotasEndAbyssEncounter(name)
			if chestCommands, chest := crotasEndChestCommands(name); chest {
				commands, ok = chestCommands, true
			}
			commandScene := scene
			if strings.HasPrefix(name, "bridge-") {
				commandScene, err = destinationPackageScene("crotas-end", 32)
				if err != nil {
					t.Fatal(err)
				}
				if population, found := crotasEndBridgePopulation(name); found {
					commands, ok = population, true
				} else if name == "bridge-opening" {
					commands, ok = crotasEndBridgeOpening(), true
				} else if name == "bridge-gatekeeper" {
					commands, ok = crotasEndBridgeGatekeeper(), true
				} else if name == "bridge-gatekeeper-cleared" {
					commands, ok = crotasEndBridgeGatekeeperCleared(), true
				} else if strings.HasPrefix(name, "bridge-totem-wipe-") {
					commands, ok, err = crotasEndBridgeTotemWipe(name)
					if err != nil {
						t.Fatal(err)
					}
				} else {
					a := &activityInstance{sockets: [4]*Session{{selectedCore: &selectedAccountCore{}}}}
					commands, ok, err = a.crotasEndBridgeDevice(name)
					if err != nil {
						t.Fatal(err)
					}
				}
			}
			if strings.HasPrefix(name, "hall-") || name == "bridge-exit-open" {
				commandScene, err = destinationPackageScene("crotas-end", 32)
				if err != nil {
					t.Fatal(err)
				}
				commands, ok = crotasEndHallPopulation(name)
				if device, found := crotasEndHallDevices[name]; found {
					a := &activityInstance{sockets: [4]*Session{{selectedCore: &selectedAccountCore{}}}}
					commands, err = a.raidDevice(device)
					if err != nil {
						t.Fatal(err)
					}
					ok = true
				}
			}
			if strings.HasPrefix(name, "council-") {
				commandScene, err = destinationPackageScene("crotas-end", 32)
				if err != nil {
					t.Fatal(err)
				}
				commands, ok = crotasEndCouncilPopulation(name)
				if !ok {
					a := &activityInstance{sockets: [4]*Session{{selectedCore: &selectedAccountCore{}}}}
					commands, ok, err = a.crotasEndCouncilDevices(name)
					if err != nil {
						t.Fatal(err)
					}
				}
			}
			if strings.HasPrefix(name, "finale-") {
				commandScene, err = destinationPackageScene("crotas-end", 32)
				if err != nil {
					t.Fatal(err)
				}
				a := &activityInstance{sockets: [4]*Session{{selectedCore: &selectedAccountCore{}}}}
				commands, ok, err = a.crotasEndFinaleCommands(name)
				if err != nil {
					t.Fatal(err)
				}
			}
			if !ok || len(commands) == 0 {
				t.Fatalf("no controller publication for %s", name)
			}
			for _, command := range commands {
				def, err := commandScene.sensorNamed(fmt.Sprintf("%08x", command.Registry), command.Name, command.Family)
				if err != nil {
					t.Fatalf("%s: %v", name, err)
				}
				if !sensorResourceScopeAllows(def, SelectedAccountPrimaryStream) {
					t.Fatalf("%s addresses a controller owned by another service", name)
				}
				if _, err := command.State.record(false); err != nil {
					t.Fatalf("%s: %v", name, err)
				}
			}
		}
	}
}

func TestCrotasEntranceAcceptsOnlyOwnedEnabledPlate(t *testing.T) {
	t.Parallel()
	var fixture struct {
		BodyHex      string `json:"body_hex"`
		CharacterKey string `json:"character_key"`
	}
	data, err := os.ReadFile("testdata/crotas-end-entrance-rpcs3.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	body, err := hex.DecodeString(fixture.BodyHex)
	if err != nil {
		t.Fatal(err)
	}
	character, err := parseHexUint64(fixture.CharacterKey)
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		name                             string
		role                             int
		owner                            uint64
		bubble                           int32
		enabled, transitioning, accepted bool
	}{
		{"owned_plate", 1, character, 16, true, false, true},
		{"other_character", 1, character + 1, 16, true, false, false},
		{"other_stream", 4, character, 16, true, false, false},
		{"unloaded_entrance", 1, character, 0, true, false, false},
		{"disabled_plate", 1, character, 16, false, false, false},
		{"scene_transition", 1, character, 16, true, true, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			ctx := t.Context()
			g, err := game.OpenDefinition(ctx, "raid", "owner", game.CrotasEndDefinition(false), nil)
			if err != nil {
				t.Fatal(err)
			}
			for _, event := range []game.Event{{ID: "created", Type: "activity.created"}, {ID: "ready", Type: "activity.ready"}} {
				if err := g.Dispatch(ctx, event); err != nil {
					t.Fatal(err)
				}
			}
			core := &selectedAccountCore{
				Role:             SelectedAccountPrimaryStream,
				Join:             SelectedAccountJoin{Identity: SelectedAccountJoinIdentity{CharacterKey: test.owner}},
				MissionAuthority: map[StorySensorKey]missionSensorState{{crotasEndScenarioRegistry, 29, 40}: TriggerInitialState{Enabled: test.enabled}},
			}
			s := &Session{restorationSocket: test.role, selectedCore: core, selectedCoreOwned: true}
			s.towerBubble.current = &bubbleReference{Index: test.bubble}
			if test.transitioning {
				s.towerBubble.pendingScene = []byte{0}
			}
			a := &activityInstance{kind: "crotas-end", game: g}
			a.sockets[0] = s
			// The admitted socket has no writer: accepted input must remain in
			// the durable outbox when its publication cannot be delivered.
			err = a.crotasEndInput(ctx, s, SelectedAccountRequest{Kind: SAIncident, Body: body})
			if !test.accepted && err != nil {
				t.Fatal(err)
			}
			pending := g.Snapshot().Pending
			bridge := 0
			for _, command := range pending {
				if command.Type == "encounter.activate" && command.Objective == "hellmouth-bridge" {
					bridge++
				}
			}
			if (bridge == 1) != test.accepted {
				t.Fatalf("accepted=%v, bridge publications=%d, error=%v", test.accepted, bridge, err)
			}
		})
	}
}

func TestCrotasAbyssStartsOnlyAfterOwnedScenePublication(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		name                                      string
		role                                      int
		bubble                                    int32
		initialized, visited, published, accepted bool
	}{
		{"ready_landing", 1, 0, true, true, true, true},
		{"other_stream", 4, 0, true, true, true, false},
		{"still_descending", 1, 16, true, true, true, false},
		{"not_initialized", 1, 0, false, true, true, false},
		{"unvisited", 1, 0, true, false, true, false},
		{"scene_write_pending", 1, 0, true, true, false, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			ctx := t.Context()
			g, err := game.OpenDefinition(ctx, "raid", "owner", game.CrotasEndDefinition(false), nil)
			if err != nil {
				t.Fatal(err)
			}
			for _, kind := range []string{"activity.created", "activity.ready", "raid.entrance.activated", "raid.entrance.descended"} {
				if err := g.Dispatch(ctx, game.Event{ID: kind, Type: kind}); err != nil {
					t.Fatal(err)
				}
			}
			core := &selectedAccountCore{
				Role: SelectedAccountPrimaryStream, ClientSceneInitialized: test.initialized,
				VisitedScenes: map[int32]bool{0: test.visited},
				PhaseScenes:   activityPhaseSceneState{current: bubbleReference{Index: test.bubble}, observed: true, occurrence: 1},
			}
			if test.published {
				core.PhaseScenes.published = 1
			}
			s := &Session{restorationSocket: test.role, selectedCore: core}
			s.towerBubble.current = &bubbleReference{Index: test.bubble}
			a := &activityInstance{kind: "crotas-end", game: g}
			// With no transport, accepted activation remains in the outbox.
			err = a.crotasEndAbyssReady(ctx, s)
			if !test.accepted && err != nil {
				t.Fatal(err)
			}
			groups := 0
			for _, command := range g.Snapshot().Pending {
				if command.Type == "encounter.activate" && strings.HasPrefix(command.Objective, "abyss-thrall-") {
					groups++
				}
			}
			if (groups == 4) != test.accepted {
				t.Fatalf("accepted=%v, roaming groups=%d, delivery error=%v", test.accepted, groups, err)
			}
		})
	}
}

func TestCrotasAbyssRouteRetainsPopulationAndReplenishmentRoute(t *testing.T) {
	t.Parallel()
	key := StorySensorKey{crotasEndAbyssRegistry, 1, 27}
	core := &selectedAccountCore{MissionAuthority: map[StorySensorKey]missionSensorState{
		key: SquadSensorState{AIObjective: resourcePointer(SensorReference{crotasEndAbyssRegistry, 3, 23}),
			Unknown68: resourcePointer(int32(3)), ObjectiveAttachment: resourcePointer(int32(2))},
	}}
	apply := func(name string) SquadSensorState {
		t.Helper()
		commands, ok := crotasEndAbyssEncounter(name)
		if !ok {
			t.Fatalf("missing encounter %s", name)
		}
		command := commands[0]
		if _, _, err := core.applyMissionSensorCommand(key, command.State, command.Restart, 1); err != nil {
			t.Fatal(err)
		}
		return core.MissionAuthority[key].(SquadSensorState)
	}
	initial := apply("abyss-thrall-0")
	moved := apply("abyss-grid-upper")
	if *moved.Generation != *initial.Generation || *moved.SpawnSeed != *initial.SpawnSeed || len(*moved.DesiredMemberCounts) != 2 || (*moved.DesiredMemberCounts)[0] != 5 {
		t.Fatal("region change restarted or discarded existing population")
	}
	replenished := apply("abyss-thrall-0")
	if *replenished.Generation != *initial.Generation+1 || *replenished.ObjectiveAttachment != 0 || *replenished.Unknown68 != 1 {
		t.Fatal("replenishment lost the upper-region route or did not start a new generation")
	}
}
