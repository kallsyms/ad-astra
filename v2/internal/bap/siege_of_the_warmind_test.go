package bap

import (
	"encoding/binary"
	"encoding/hex"

	"reflect"
	"testing"
)

type siegeWarmindSourceFixture struct {
	Source []struct {
		Tag, SHA256 string
		RawHex      string `json:"raw_hex"`
		Size        int
	}
	RuntimeContent []struct{ Path, SHA256 string } `json:"runtime_content"`
	AIPolicies     []struct {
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
	FixedActors []struct {
		ID, Config, Member, Combatant string
		SquadDefinition               string `json:"squad_definition"`
		Tiers                         []struct {
			IdentityOffset int `json:"identity_offset"`
		}
	} `json:"fixed_actors"`
	GateComponentOffset int `json:"gate_component_offset"`
	Gates               []struct {
		Name, Registry, Config string
		Index                  int
		Placement              struct {
			Offset    int
			Template  string
			Arguments []struct {
				Offset         int
				Schema         string
				ComponentIndex int `json:"component_index"`
			}
		}
	}
}

func (fixture siegeWarmindSourceFixture) word(t *testing.T, tag string, offset int) uint32 {
	t.Helper()
	for _, resource := range fixture.Source {
		if resource.Tag != tag {
			continue
		}
		blob, err := hex.DecodeString(resource.RawHex)
		if err != nil || len(blob) != resource.Size || offset < 0 || offset+4 > len(blob) {
			t.Fatal("invalid Siege source extent", tag, offset, err)
		}

		return binary.BigEndian.Uint32(blob[offset : offset+4])
	}
	t.Fatal("missing Siege raw source", tag)
	return 0
}

// Authenticated C03 and ordinary client packets construct this reconstructed
// startup; no socket, Current, Ready, or Started field is manually seeded.
func TestSiegeOfTheWarmindStartsThroughFreshAuthenticatedAdmission(t *testing.T) {
	t.Parallel()
	main := newPeerPublicationSession(t, NewRegistry(), nil, t.Name())
	main.outbound = make(chan outboundBatch, 8)
	startTriggerAdmissionWriter(t, main)
	if _, err := main.resourceActivity.selectActivity(siegeOfTheWarmindSelection); err != nil {
		t.Fatal(err)
	}
	if err := main.selectMissionInstance(t.Context(), true, 1, siegeOfTheWarmindSelection); err != nil {
		t.Fatal(err)
	}
	activity := main.missionInstance()
	primary, join := admitTriggerReporter(t, main, "siege-primary", 1234)
	runTriggerAdmissionRequest(t, primary, NewSelectedAccountRequest(primary.serviceToken, SASendClientHeartbeat, []byte{0}, 0))
	core := primary.selectedCore
	assertCold := func(stage string) {
		t.Helper()
		if core.Story.Started || activity.game.Snapshot().State["ready"] == true || activity.game.Snapshot().State["phase"] != "loading" {
			t.Fatal("startup played before genuine Started", stage)
		}
	}
	if core.Catalog != "siege-warmind" || core.Role != SelectedAccountPrimaryStream || activity.sockets[0] != primary {
		t.Fatal("C03 did not bind the ordinary primary")
	}
	assertCold("heartbeat")
	var current SchemaBitWriter
	current.WriteBit(true)
	writeWorldDelta(&current, worldAuthority{Current: &worldReference{bubbleReference: bubbleReference{
		Ordinal: 56, Index: 56, Hash: 0x2ea8fb98, Kind: 1, Mode: 0}}})
	runTriggerAdmissionRequest(t, primary, NewSelectedAccountRequest(primary.serviceToken, SAClientAuthoritativeDataUpdate, current.Bytes(), 0))
	assertCold("Current56")
	player := core.primaryPlayerSensorKey()
	runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, join, player, 7, 1, true, false))
	assertCold("Ready-only7")
	runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, join, player, 7, 2, true, true))
	snapshot := activity.game.Snapshot()
	if !core.Published || !core.ClientSceneInitialized || !core.Story.Started || !core.Startup.Complete ||
		snapshot.State["ready"] != true || snapshot.State["phase"] != "travel" || len(snapshot.Pending) != 0 {
		t.Fatal("fresh Started omitted ordinary travel admission", snapshot)
	}
	for key, state := range core.MissionAuthority {
		if actor, ok := state.(ActorSensorState); ok && actor.Enabled {
			t.Fatal("Steppes startup spawned future Vault boss", key)
		}
	}
	runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, join, player, 7, 3, true, true))

	if activity.game.Snapshot().State["scene"] != "route-7" {
		t.Fatal("fresh ordinary Current/Started scene was not admitted")
	}
	landing, ok := core.MissionAuthority[StorySensorKey{0xef78ad7a, 5, 3}].(SequenceSensorState)
	if !ok || landing.Marker != 0 || landing.StartTick < 0 {
		t.Fatal("first admitted ordinary arrival omitted its installed landing", landing)
	}
	snapshot = activity.game.Snapshot()
	runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, join, player, 7, 4, true, true))
	if !reflect.DeepEqual(snapshot.State, activity.game.Snapshot().State) {
		t.Fatal("duplicate Started manufactured stage progress")
	}
}

func TestSiegeOfTheWarmindRestorePreservesClearedFiniteSupply(t *testing.T) {
	t.Parallel()
	encounter := siegeOfTheWarmindEncounters["wave-2"]
	cleared := encounter.Groups[0].Name
	commands, err := siegeOfTheWarmindCohorts("wave-2", map[string]any{
		"squads": map[string]any{cleared: map[string]any{"cleared": true}},
	}, false)
	if err != nil {
		t.Fatal(err)
	}
	for _, command := range commands {
		state := command.State.(SquadSensorState)
		want := []int16{1}
		if command.Name == cleared {
			want = []int16{0}
		}
		if !reflect.DeepEqual(*state.DesiredMemberCounts, want) {
			t.Fatal("reconnect replenished a cleared finite cohort", command.Name)
		}
	}
}
