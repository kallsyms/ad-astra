package bap

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"strconv"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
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

func fistCrotaFixture(t *testing.T) fistCrotaSourceFixture {
	t.Helper()
	blob, err := os.ReadFile("testdata/fist-of-crota-source-contract.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture fistCrotaSourceFixture
	if err := json.Unmarshal(blob, &fixture); err != nil {
		t.Fatal(err)
	}
	return fixture
}

func fistCrotaHex(t *testing.T, value string) uint32 {
	t.Helper()
	parsed, err := strconv.ParseUint(value, 16, 32)
	if err != nil {
		t.Fatal(err)
	}
	return uint32(parsed)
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
		hash := sha256.Sum256(blob)
		if hex.EncodeToString(hash[:]) != source.SHA256 {
			t.Fatal("retained source hash differs", tag)
		}
		return binary.BigEndian.Uint32(blob[offset : offset+4])
	}
	t.Fatal("missing Fist source", tag)
	return 0
}

func TestFistOfCrotaOrdinaryIdentityAndExplicitReconstructedStartup(t *testing.T) {
	fixture := fistCrotaFixture(t)
	for _, content := range fixture.RuntimeContent {
		blob, err := readDiskContentJSON(content.Path)
		if err != nil {
			t.Fatal(err)
		}
		hash := sha256.Sum256(blob)
		if hex.EncodeToString(hash[:]) != content.SHA256 {
			t.Fatal("normalized source changed", content.Path)
		}
	}
	definition := activityDefinitions[fistOfCrotaSelection]
	if definition.Kind != "fist-of-crota" || definition.Global.ActivityIndex != 204 ||
		definition.Global.ActivityIdentifier != "quest_bonzo_dlc01" || definition.MissionLevel != 10 ||
		fistOfCrotaSelection.ActivityHash != 0xcf0e39ac || fistOfCrotaSelection.ActivityType != directorActivityTypeStory ||
		definition.Global.BubbleCount != int32(fixture.word(t, "80cb8036", 0x34)) ||
		definition.Global.PrimaryChecksum != fixture.word(t, "80cb8036", 8) || definition.Global.WorldChecksum != fixture.word(t, "80cb8036", 12) {
		t.Fatal("ordinary204 differs from installed source")
	}
	for index, offset := range []int{2144, 2152} {
		if fistOfCrotaLifetime(int32(index)).PhaseHash != fixture.word(t, "80cb8036", offset) {
			t.Fatal("phase order differs from source")
		}
	}
	if activityDefinitions[DirectorSelection{ActivityHash: 0xa109b566, ActivityType: directorActivityTypeStory}].Kind == "fist-of-crota" {
		t.Fatal("heroic205 silently acquired normal policy")
	}
	core := &selectedAccountCore{Catalog: definition.Catalog, Selection: fistOfCrotaSelection, Definition: definition.Global, Role: SelectedAccountPrimaryStream}
	startup, err := newConfiguredDestinationStartup(core, *definition.Adapter.Startup)
	if err != nil || startup == nil || startup.Complete || startup.CinematicKey != nil || startup.Playable.Index != 16 ||
		startup.Playable.Hash != 0x2ea8fb98 || startup.Lifetime.Phase != ActivityLifetimeInitial {
		t.Fatal("reconstructed Blast startup fabricated readiness/cinematic", startup, err)
	}
	policy, ok := activityCompletionPolicy(fistOfCrotaSelection, definition)
	if !ok || policy.activity != 204 || len(policy.items) != 0 {
		t.Fatal("mission completion invented weapon/quest loot", policy)
	}
	reward, ok := investment.MissionRewardByActivity(fistOfCrotaSelection.ActivityHash)
	if !ok || reward.XP != 4000 || reward.Basis != "historical-guide-fallback" || reward.QuestObjective != nil {
		t.Fatal("ordinary reward lost guide provenance or invented quest credit", reward)
	}
	if _, ok := investment.MissionRewardByActivity(0xa109b566); ok {
		t.Fatal("normal XP policy silently covers heroic205")
	}
}

func TestFistOfCrotaUniqueFixedActorsUseExactMembersAndDeathWitness(t *testing.T) {
	fixture := fistCrotaFixture(t)
	resolved, err := fistOfCrotaSpec().resolve()
	if err != nil || len(resolved) != 22 {
		t.Fatal("finite source scene resolution", len(resolved), err)
	}
	for _, actor := range fistOfCrotaFixedActors {
		scene, err := destinationPackageScene("fist-of-crota", actor.Map*8)
		if err != nil {
			t.Fatal(err)
		}
		sensor, err := scene.sensorNamed(fmt.Sprintf("%08x", actor.Registry), actor.Name, 2)
		if err != nil {
			t.Fatal(err)
		}
		binding := resolved[actor.Map*8].bindings[StorySensorKey{actor.Registry, 2, sensor.Index}]
		if binding.ID != actor.ID || binding.CombatantHash != actor.Combatant || !binding.RequireDeathWitness || binding.sourceRole() != 1 {
			t.Fatal("fixed actor lost exact owned terminal fences", binding)
		}
		found := false
		for _, source := range fixture.FixedActors {
			if source.ID != actor.ID {
				continue
			}
			found = true
			root := int(fixture.word(t, source.Config, 12)) + 12
			if fixture.word(t, source.Config, root+0x34) != actor.Member || fistCrotaHex(t, source.Member) != actor.Member || len(source.Tiers) != 3 {
				t.Fatal("wrong fixed member", actor.ID)
			}
			for _, tier := range source.Tiers {
				if fixture.word(t, source.SquadDefinition, tier.IdentityOffset) != actor.Combatant || fistCrotaHex(t, source.Combatant) != actor.Combatant {
					t.Fatal("candidate tier borrowed another combatant", actor.ID)
				}
			}
		}
		if !found {
			t.Fatal("missing independent fixed actor source", actor.ID)
		}
		commands, err := fistOfCrotaFixedPopulation(actor.ID, false)
		if err != nil {
			t.Fatal(err)
		}
		core := &selectedAccountCore{Catalog: "fist-of-crota"}
		missionPolicyRecords(t, core, commands)
		state := core.MissionAuthority[StorySensorKey{actor.Registry, 1, int(actor.SquadIndex)}].(SquadSensorState)
		for _, count := range *state.DesiredMemberCounts {
			if count != 0 {
				t.Fatal("fixed member acquired duplicate dynamic demand")
			}
		}
	}
	for _, scene := range resolved {
		for key, binding := range scene.bindings {
			if binding.InteractionToken != 0 || binding.PickupToken != 0 || binding.ReportRole != 0 {
				t.Fatal("unproved interaction/loot/reporting alias", key)
			}
		}
	}
}

func TestFistOfCrotaCohortsUseAuthoredCategoriesAndSelectorAttachmentPairs(t *testing.T) {
	fixture := fistCrotaFixture(t)
	for id, encounter := range fistOfCrotaEncounters {
		t.Run(id, func(t *testing.T) {
			objectiveConfig := map[int32]string{2: "80cc00d6", 19: "80cc052c", 15: "80cc0352"}[encounter.MapBubble]
			if id == "ritual" {
				objectiveConfig = "80cc0534"
			}
			for _, group := range encounter.Groups {
				valid := false
				for _, source := range fixture.AIPolicies {
					if source.Tag != objectiveConfig {
						continue
					}
					for _, policy := range source.Policies {
						if int32(policy.Row) == group.Attachment {
							valid = int32(fixture.word(t, source.Tag, policy.Offset+12)) == group.Selector
						}
					}
				}
				if !valid {
					t.Fatal("selector is not the authored attachment's selector", group)
				}
				found := false
				for _, squad := range fixture.Squads {
					if squad.Name != group.Name || fistCrotaHex(t, squad.Registry) != encounter.Registry {
						continue
					}
					found = true
					if len(squad.Members) != len(group.Counts) {
						t.Fatal("finite demand differs from source category count", group)
					}
					for _, member := range squad.Members {
						if fixture.word(t, squad.Definition, member.Offset) != fistCrotaHex(t, member.NameHash) {
							t.Fatal("authored member changed")
						}
						for _, tier := range member.Tiers {
							for _, candidate := range tier {
								if fixture.word(t, squad.Definition, candidate.Placement.Offset) != fistCrotaHex(t, candidate.Placement.Template) {
									t.Fatal("authored placement changed")
								}
							}
						}
					}
				}
				if !found {
					t.Fatal("missing source cohort", group.Name)
				}
			}
		})
	}
}

func TestFistOfCrotaColdConstructorAndPhaseArmedBossTrigger(t *testing.T) {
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

func TestFistOfCrotaBladeDeathResponseNamesActualSwordEntity(t *testing.T) {
	fixture := fistCrotaFixture(t)
	// Exact installed death response287d668b has decreasing threshold0,
	// once-only spawn_entity80802894. It supplies a native sword, not a
	// reconstructed Ghost interaction or collectible reward alias.
	if fixture.word(t, "80cc0554", 4496) != 0x287d668b || fixture.word(t, "80cc0554", 5272-4) != 0x80802894 || fixture.word(t, "80cc0554", 5272+8) != 0x80cc0557 {
		t.Fatal("Blade death no longer spawns the source sword")
	}
}
