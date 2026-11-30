package bap

import (
	"encoding/binary"
	"encoding/hex"

	"fmt"

	"reflect"

	"testing"
)

type fistCrotaSourceFixture struct {
	RuntimeContent []struct{ Path, SHA256 string } `json:"runtime_content"`
	Source         []struct {
		Tag, SHA256 string
		RawHex      string `json:"raw_hex"`
		Size        int
	}
	FixedActors []struct {
		ID, Config, Member, Combatant string
		SquadDefinition               string `json:"squad_definition"`
		Tiers                         []struct {
			PlacementOffset int `json:"placement_offset"`
			IdentityOffset  int `json:"identity_offset"`
		}
	} `json:"fixed_actors"`
	AIPolicies []struct {
		Tag      string
		Policies []struct{ Row, Selector, Offset int }
	} `json:"ai_policies"`
	Squads []struct {
		Name, Registry, Definition string
		Index                      int
		Members                    []struct {
			Offset   int
			NameHash string `json:"name_hash"`
			Tiers    [][]struct {
				Placement struct {
					Offset   int
					Template string
				}
			}
		}
	}
}

func (fixture fistCrotaSourceFixture) word(t *testing.T, tag string, offset int) uint32 {
	t.Helper()
	for _, source := range fixture.Source {
		if source.Tag != tag {
			continue
		}
		blob, err := hex.DecodeString(source.RawHex)
		if err != nil || len(blob) != source.Size || offset < 0 || offset+4 > len(blob) {
			t.Fatal("invalid retained source extent", tag, offset, err)
		}

		return binary.BigEndian.Uint32(blob[offset : offset+4])
	}
	t.Fatal("missing Fist source", tag)
	return 0
}

func TestFistOfCrotaColdConstructorAndPhaseArmedBossTrigger(t *testing.T) {
	t.Parallel()
	for mapBubble := int32(0); mapBubble < 22; mapBubble++ {
		current := mapBubble * 8
		t.Run(fmt.Sprint(current), func(t *testing.T) {
			definition := fistOfCrotaDefinition()
			scene, err := destinationPackageScene(definition.Catalog, current)
			if err != nil {
				t.Fatal(err)
			}
			if scene.PackageName != "cosmo" {
				t.Fatal("catalog replaced installed package identity", scene.PackageName)
			}
			core := &selectedAccountCore{Catalog: definition.Catalog, Selection: fistOfCrotaSelection, Definition: definition.Global, Role: SelectedAccountPrimaryStream}
			if err := definition.Adapter.InitializeScene(core, scene); err != nil {
				t.Fatal(err)
			}
			cold := make(map[StorySensorKey]missionSensorState)
			for key, state := range core.MissionAuthority {
				cold[key] = state
			}
			if err := definition.Adapter.InitializeScene(core, scene); err != nil || !reflect.DeepEqual(cold, core.MissionAuthority) {
				t.Fatal("cold constructor is not idempotent", err)
			}
			for key, state := range core.MissionAuthority {
				if actor, ok := state.(ActorSensorState); ok && actor.Enabled {
					t.Fatal("cold constructor spawned fixed actor", key)
				}
				if trigger, ok := state.(TriggerInitialState); ok && trigger.Enabled {
					t.Fatal("cold constructor armed approach", key)
				}
			}
			if current != 120 {
				return
			}
			triggerKey := StorySensorKey{fistCrotaGrotto, 29, 44}
			holderKey := StorySensorKey{fistCrotaGrotto, 24, 43}
			if core.MissionAuthority[holderKey].(HolderSensorState).Filter != nullSensorReference() {
				t.Fatal("cold constructor applied Dark Burden")
			}
			for _, test := range []struct {
				Effect            string
				Trigger, Grounded bool
			}{{"approach", true, false}, {"boss", false, true}, {"finished", false, false}} {
				commands, err := fistOfCrotaPopulation(test.Effect, nil)
				if err != nil {
					t.Fatal(err)
				}
				for _, command := range commands {
					if len(command.DeviceTargets) != 0 {
						t.Fatal("ordinary8080092e object acquired guessed motion")
					}
				}
				missionPolicyRecords(t, core, commands)
				if core.MissionAuthority[triggerKey].(TriggerInitialState).Enabled != test.Trigger {
					t.Fatal("wrong phase trigger", test.Effect)
				}
				want := nullSensorReference()
				if test.Grounded {
					want = SensorReference{fistCrotaGrotto, 33, 46}
				}
				if core.MissionAuthority[holderKey].(HolderSensorState).Filter != want {
					t.Fatal("grounded holder omitted or stale", test.Effect)
				}
			}
		})
	}
}

// This is a reconstructed client startup sequence, not a retained204 capture.
// The ordinary authenticated service lease and C03 construct the core; the
// subsequent packets provide Current and Ready/Started without seeding them.
func TestFistOfCrotaStartsThroughAuthenticatedAdmissionAndFreshStarted(t *testing.T) {
	t.Parallel()
	main := newPeerPublicationSession(t, NewRegistry(), nil, t.Name())
	main.outbound = make(chan outboundBatch, 8)
	startTriggerAdmissionWriter(t, main)
	if _, err := main.resourceActivity.selectActivity(fistOfCrotaSelection); err != nil {
		t.Fatal(err)
	}
	if err := main.selectMissionInstance(t.Context(), true, 1, fistOfCrotaSelection); err != nil {
		t.Fatal(err)
	}
	activity := main.missionInstance()
	primary, join := admitTriggerReporter(t, main, "fist-primary", 1234)
	runTriggerAdmissionRequest(t, primary, NewSelectedAccountRequest(primary.serviceToken, SASendClientHeartbeat, []byte{0}, 0))
	core := primary.selectedCore
	if core.Catalog != "fist-of-crota" || core.Role != SelectedAccountPrimaryStream ||
		primary.activity != activity || activity.sockets[0] != primary || primary.restorationSocket != 1 {
		t.Fatal("authenticated C03 did not acquire the ordinary private primary")
	}
	assertCold := func(stage string) {
		t.Helper()
		if core.Story.Started || activity.game.Snapshot().State["ready"] == true || activity.game.Snapshot().State["phase"] != "loading" {
			t.Fatal("mission started before actual Started feedback", stage)
		}
		for key, authority := range core.MissionAuthority {
			switch state := authority.(type) {
			case ActorSensorState:
				if state.Enabled {
					t.Fatal("cold startup enabled a fixed actor", stage, key)
				}
			case SquadSensorState:
				if state.DesiredMemberCounts != nil {
					for _, count := range *state.DesiredMemberCounts {
						if count != 0 {
							t.Fatal("cold startup demanded population", stage, key)
						}
					}
				}
			}
		}
	}
	assertCold("heartbeat")
	var current SchemaBitWriter
	current.WriteBit(true)
	writeWorldDelta(&current, worldAuthority{Current: &worldReference{bubbleReference: bubbleReference{
		Ordinal: 16, Index: 16, Hash: 0x2ea8fb98, Kind: 1, Mode: 0}}})
	runTriggerAdmissionRequest(t, primary, NewSelectedAccountRequest(primary.serviceToken, SAClientAuthoritativeDataUpdate, current.Bytes(), 0))
	assertCold("Current16")
	player := core.primaryPlayerSensorKey()
	runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, join, player, 2, 1, true, false))
	assertCold("Ready-only2")
	runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, join, player, 2, 2, true, true))
	snapshot := activity.game.Snapshot()
	if !core.Published || !core.ClientSceneInitialized || !core.Story.Started || core.Startup == nil || !core.Startup.Complete ||
		snapshot.State["ready"] != true || snapshot.State["scene"] != "blast" || snapshot.State["phase"] != "blast" || len(snapshot.Pending) != 0 {
		t.Fatalf("actual Started did not finish private Blast admission: snapshot=%+v", snapshot)
	}
	scene, err := destinationPackageScene(core.Catalog, 16)
	if err != nil {
		t.Fatal(err)
	}
	for _, encounterID := range []string{"blast-hive", "blast-fallen"} {
		for _, group := range fistOfCrotaEncounters[encounterID].Groups {
			sensor, err := scene.sensorNamed(fmt.Sprintf("%08x", fistCrotaBlast), group.Name, 1)
			if err != nil {
				t.Fatal(err)
			}
			state, ok := core.MissionAuthority[StorySensorKey{fistCrotaBlast, 1, sensor.Index}].(SquadSensorState)
			if !ok || state.DesiredMemberCounts == nil || !reflect.DeepEqual(*state.DesiredMemberCounts, group.Counts) {
				t.Fatal("Started omitted exact private cohort demand", group.Name, state)
			}
		}
	}
	actor, ok := core.MissionAuthority[StorySensorKey{fistCrotaBlast, 2, 6}].(ActorSensorState)
	if !ok || !actor.Enabled {
		t.Fatal("Started did not enable the exact Omnigul binding")
	}
	authorities := make(map[StorySensorKey]missionSensorState)
	for key, state := range core.MissionAuthority {
		authorities[key] = state
	}
	runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, join, player, 2, 3, true, true))
	if !reflect.DeepEqual(snapshot.State, activity.game.Snapshot().State) || !reflect.DeepEqual(authorities, core.MissionAuthority) {
		t.Fatal("duplicate Started recreated progress or population")
	}
}

func TestFistOfCrotaRestoresClearedFiniteCohortsWithoutReplenishment(t *testing.T) {
	t.Parallel()
	encounter := fistOfCrotaEncounters["boss-thrall"]
	first := encounter.Groups[0].Name
	snapshot := map[string]any{"scene": "grotto", "phase": "boss", "bossStarted": true,
		"squads": map[string]any{first: map[string]any{"cleared": true}}}
	commands, err := fistOfCrotaPopulation("boss-thrall", snapshot)
	if err != nil {
		t.Fatal(err)
	}
	for _, command := range commands {
		state := command.State.(SquadSensorState)
		want := []int16{3}
		if command.Name == first {
			want = []int16{0}
		}
		if !reflect.DeepEqual(*state.DesiredMemberCounts, want) {
			t.Fatal("reconnect replenished cleared finite cohort", command.Name)
		}
	}
	for _, wrong := range []map[string]any{{"scene": "refinery", "phase": "boss", "bossStarted": true}, {"scene": "grotto", "phase": "approach", "bossStarted": true}, {"scene": "grotto", "phase": "boss", "bossStarted": true, "completed": true}} {
		commands, err := fistOfCrotaPopulation("boss-thrall", wrong)
		if err != nil || len(commands) != 0 {
			t.Fatal("future reinforcement escaped phase scope", commands, err)
		}
	}
}
