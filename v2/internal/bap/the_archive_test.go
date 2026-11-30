package bap

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"reflect"
	"strconv"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

type archiveSourceFixture struct {
	RuntimeContent []struct{ Path, SHA256 string } `json:"runtime_content"`
	Phases         []struct {
		Index, Offset int
		Hash          string
	}
	Interactions []struct {
		Name, Config string
		Index        int
		Definition   int `json:"definition_offset"`
	}
	AIPolicies []struct {
		Config   string
		Policies struct {
			Policies []struct{ Row, Selector, Offset int }
		}
	} `json:"ai_policies"`
	FixedActors []struct {
		ID, Registry, Squad, Name, Member, Combatant string
		SquadIndex                                   int `json:"squad_index"`
		Tiers                                        []struct {
			Component, Interface, Combatant string
			InterfaceField                  int `json:"interface_field_offset"`
			Initializer                     int `json:"initializer_offset"`
		}
		SquadDefinition string `json:"squad_definition"`
	} `json:"fixed_actors"`
	Squads []struct {
		Key, Name     string
		Index         int
		Definition    string `json:"definition_tag"`
		SourceMembers []struct {
			Offset       int
			NameHash     string `json:"name_hash"`
			Alternatives [][]struct {
				Placement int `json:"placement_offset"`
				Template  string
			}
		} `json:"source_members"`
	}
	HUDPoints []struct {
		Key      string
		Offset   int
		Position [3]float32
	} `json:"hud_points"`
	Resources []struct {
		Tag   string
		Spans []struct {
			Offset int
			Hex    string
		}
	}
}

func archiveFixture(t *testing.T) archiveSourceFixture {
	t.Helper()
	blob, err := os.ReadFile("testdata/the-archive-source-contract.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture archiveSourceFixture
	if err := json.Unmarshal(blob, &fixture); err != nil {
		t.Fatal(err)
	}
	return fixture
}

func archiveHex(t *testing.T, value string) uint32 {
	t.Helper()
	parsed, err := strconv.ParseUint(value, 16, 32)
	if err != nil {
		t.Fatal(err)
	}
	return uint32(parsed)
}

func (fixture archiveSourceFixture) word(t *testing.T, tag string, offset int) uint32 {
	t.Helper()
	for _, resource := range fixture.Resources {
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
	t.Fatalf("missing exact Archive source word %s+%x", tag, offset)
	return 0
}

func TestTheArchiveOrdinaryRegistrationAndReconstructedStartup(t *testing.T) {
	fixture := archiveFixture(t)
	for _, content := range fixture.RuntimeContent {
		blob, err := readDiskContentJSON(content.Path)
		if err != nil {
			t.Fatal(err)
		}
		hash := sha256.Sum256(blob)
		if hex.EncodeToString(hash[:]) != content.SHA256 {
			t.Fatal("changed normalized installed content", content.Path)
		}
	}
	definition := activityDefinitions[theArchiveSelection]
	if definition.Kind != "the-archive" || definition.Global.ActivityIndex != 186 ||
		definition.Global.ActivityIdentifier != "act_venus_m05_vault" || definition.MissionLevel != 12 ||
		!definition.StoryProtocol || !definition.Completes || definition.Adapter == nil || definition.Global.BubbleCount != int32(fixture.word(t, "80fe0055", 0x34)) ||
		definition.Global.PrimaryChecksum != fixture.word(t, "80fe0055", 8) || definition.Global.WorldChecksum != fixture.word(t, "80fe0055", 12) {
		t.Fatal("normal186 is not the installed Archive adapter")
	}
	if activityDefinitions[DirectorSelection{ActivityHash: 0xe193f506, ActivityType: directorActivityTypeStory}].Kind == "the-archive" {
		t.Fatal("ordinary registration silently included heroic187")
	}
	for _, phase := range fixture.Phases {
		if life := theArchiveLifetime(int32(phase.Index)); life.PhaseHash != fixture.word(t, "80fe0055", phase.Offset) || life.PhaseHash != archiveHex(t, phase.Hash) {
			t.Fatal("phase ordinal/hash differs from exact installed8080073f row", phase)
		}
	}
	core := &selectedAccountCore{Catalog: definition.Catalog, Selection: theArchiveSelection, Definition: definition.Global, Role: SelectedAccountPrimaryStream}
	startup, err := newConfiguredDestinationStartup(core, *definition.Adapter.Startup)
	if err != nil || startup == nil || startup.Complete || startup.CinematicKey != nil ||
		startup.Playable.Index != 24 || definition.Global.InitialInsertion != 24 || startup.Playable.Hash != 0x2ea8fb98 || startup.Lifetime.Phase != ActivityLifetimeInitial {
		t.Fatal("Archive startup copied Cliffs or fabricated readiness/cinematic", startup, err)
	}
	completion, ok := activityCompletionPolicy(theArchiveSelection, definition)
	if !ok || completion.history != 67 || completion.activity != 186 || len(completion.items) != 0 {
		t.Fatal("Archive completion inherited inventory or another history", completion)
	}
	reward, ok := investment.MissionRewardByActivity(theArchiveSelection.ActivityHash)
	if !ok || reward.XP != 3000 || reward.QuestObjective != nil || reward.Basis != "historical-guide-fallback" {
		t.Fatal("exact normal completion reward lacks guide basis or invented a quest", reward)
	}
}

func TestTheArchiveExactFixedActorAndInteractionBindings(t *testing.T) {
	fixture := archiveFixture(t)
	scenes, err := theArchiveSpec().resolve()
	if err != nil {
		t.Fatal(err)
	}
	for _, actor := range theArchiveFixedActors {
		scene, err := destinationPackageScene("the-archive", actor.Map*8)
		if err != nil {
			t.Fatal(err)
		}
		controller, err := scene.sensorNamed(fmt.Sprintf("%08x", actor.Registry), actor.Name, 2)
		if err != nil {
			t.Fatal(err)
		}
		binding := scenes[actor.Map*8].bindings[StorySensorKey{actor.Registry, 2, controller.Index}]
		if binding.ID != actor.ID || binding.CombatantHash != actor.Combatant || !binding.RequireDeathWitness || binding.sourceRole() != 1 {
			t.Fatal("fixed actor lost its source identity/current native death witness", binding)
		}
		found := false
		for _, source := range fixture.FixedActors {
			if source.ID != actor.ID {
				continue
			}
			found = true
			if archiveHex(t, source.Member) != actor.Member || archiveHex(t, source.Combatant) != actor.Combatant || source.SquadIndex != int(actor.SquadIndex) || len(source.Tiers) != 3 {
				t.Fatal("fixed actor differs from its installed category", source)
			}
			for _, tier := range source.Tiers {
				if fixture.word(t, tier.Component, tier.InterfaceField) != archiveHex(t, tier.Interface) {
					t.Fatal("AI definition/interface join changed", tier)
				}
				combatant := fixture.word(t, source.SquadDefinition, tier.Initializer+16)
				if combatant == EmptyDefinitionHash {
					combatant = fixture.word(t, tier.Interface, 4)
				}
				if combatant != actor.Combatant || archiveHex(t, tier.Combatant) != combatant {
					t.Fatal("fixed combatant override/fallback changed", tier)
				}
			}
		}
		if !found {
			t.Fatal("missing fixed source fixture", actor.ID)
		}
	}
	for _, interaction := range theArchiveInteractions {
		found := false
		for _, source := range fixture.Interactions {
			if source.Name != interaction.Name {
				continue
			}
			found = true
			binding := scenes[interaction.Map*8].bindings[StorySensorKey{theArchiveMission, 4, source.Index}]
			if binding.ID != interaction.ID || binding.InteractionToken != fixture.word(t, source.Config, source.Definition+52) || binding.InteractionToken != interaction.Token || binding.sourceRole() != 1 {
				t.Fatal("Ghost interaction lost exact object-token/service join", binding)
			}
		}
		if !found {
			t.Fatal("missing interaction source", interaction.ID)
		}
	}
}

func TestTheArchivePopulationsUseSourceSelectorsAndZeroFixedDemand(t *testing.T) {
	fixture := archiveFixture(t)
	for id, cohort := range theArchiveCohorts {
		t.Run(id, func(t *testing.T) {
			config := "80fe1422"
			if cohort.MapBubble == 26 {
				config = "80fec2c4"
			}
			for _, group := range cohort.Groups {
				valid := false
				for _, source := range fixture.AIPolicies {
					if source.Config != config {
						continue
					}
					for _, policy := range source.Policies.Policies {
						if int32(policy.Row) == group.Attachment {
							valid = int32(fixture.word(t, config, policy.Offset+12)) == group.Selector
						}
					}
				}
				if !valid {
					t.Fatal("selector/attachment absent from exact installed AI policy", group)
				}
				for _, source := range fixture.Squads {
					if source.Name != group.Name || archiveHex(t, source.Key) != cohort.Registry {
						continue
					}
					if len(group.Counts) != len(source.SourceMembers) {
						t.Fatal("quota category count differs from installed squad", group.Name)
					}
					for index, member := range source.SourceMembers {
						if fixture.word(t, source.Definition, member.Offset) != archiveHex(t, member.NameHash) {
							t.Fatal("installed category name changed")
						}
						for _, tier := range member.Alternatives {
							for _, candidate := range tier {
								if fixture.word(t, source.Definition, candidate.Placement) != archiveHex(t, candidate.Template) {
									t.Fatal("candidate template differs from raw placement")
								}
							}
						}
						for _, actor := range theArchiveFixedActors {
							if actor.Squad == group.Name && actor.Member == archiveHex(t, member.NameHash) && group.Counts[index] != 0 {
								t.Fatal("fixed category also requests dynamic demand", actor.ID)
							}
						}
					}
				}
			}
			commands, err := theArchiveCohortCommands(id, nil)
			if err != nil {
				t.Fatal(err)
			}
			missionPolicyRecords(t, &selectedAccountCore{Catalog: "the-archive"}, commands)
		})
	}
}

func TestTheArchiveColdConstructorAndEarnedPhysicalDoor(t *testing.T) {
	fixture := archiveFixture(t)
	if fixture.word(t, "80fe7b3d", 16) != 2 || fixture.word(t, "80bb61bc", 76) != 0x808028ef || fixture.word(t, "80bb61bc", 1200) != 0x808025e3 {
		t.Fatal("door placement no longer owns the Family4 device-group wrapper")
	}
	for _, current := range []int32{24, 0, 208} {
		scene, err := destinationPackageScene("the-archive", current)
		if err != nil {
			t.Fatal(err)
		}
		core := &selectedAccountCore{Catalog: "the-archive", Selection: theArchiveSelection, Role: SelectedAccountPrimaryStream}
		if err := theArchiveSpec().adapter().InitializeScene(core, scene); err != nil {
			t.Fatal("actual cold constructor failed", current, err)
		}
		for key, state := range core.MissionAuthority {
			if actor, ok := state.(ActorSensorState); ok && actor.Enabled {
				t.Fatal("cold constructor admitted a fixed actor", key)
			}
			if key.Key == theArchiveMission && key.Variant == 4 && key.Index != 4 && state.(ObjectInitialState).Enabled {
				t.Fatal("cold constructor enabled an unearned Ghost interaction", key)
			}
		}
		if current == 0 {
			door := core.MissionAuthority[StorySensorKey{theArchiveMission, 4, 4}].(ObjectInitialState)
			if !door.Enabled || len(door.Arguments) != 1 || door.Arguments[0].Fields.Channel2Target != 0 || door.Arguments[0].Fields.Channel2Revision != 1 {
				t.Fatal("actual constructor ignored the initial closed motion channel", door)
			}
		}
	}
	commands, err := theArchivePopulation("vault", map[string]any{"scene": "hall", "accessOpened": true})
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, command := range commands {
		if command.Name == "phase_archive_objective01.o_vault_door" {
			found = reflect.DeepEqual(command.DeviceTargets, []DeviceChannelTarget{{Channel: objectDeviceMotionChannel, Target: 1}})
			if command.Family != 4 || command.Registry != theArchiveMission {
				t.Fatal("passage demand targeted an unrelated device family")
			}
		}
	}
	if !found {
		t.Fatal("earned access did not project Family4 motion channel2")
	}
	for _, objective := range theArchiveObjectives {
		matched := false
		for _, point := range fixture.HUDPoints {
			if point.Key == fmt.Sprintf("%08x:44:%d", theArchiveMission, objective.Point) {
				matched = true
				for axis := range 3 {
					value := math.Float32frombits(fixture.word(t, "80fe158d", point.Offset+32+axis*4))
					if math.Abs(float64(value-objective.Position[axis])) > .0001 {
						t.Fatal("HUD point differs from the authored transform", objective.ID)
					}
				}
			}
		}
		if !matched {
			t.Fatal("missing exact HUD point", objective.ID)
		}
	}
}
