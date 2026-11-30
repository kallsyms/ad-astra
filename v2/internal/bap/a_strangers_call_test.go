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

type strangerSourceFixture struct {
	RuntimeContent []struct {
		Path, SHA256 string
	} `json:"runtime_content"`
	Interactions []struct {
		Key, Config, Token string
		Index, Role        int
		DefinitionOffset   int `json:"definition_offset"`
	}
	AIObjectives []struct {
		Config   string
		Policies []struct {
			Row, Selector, Offset int
		}
	} `json:"ai_objectives"`
	Squads []struct {
		Key, Name, Definition string
		Index                 int
		Members               []struct {
			Offset    int
			NameHash  string `json:"name_hash"`
			Templates [][]struct {
				Offset int
				Tag    string
			}
		}
	}
	RawSpans []struct {
		Tag    string
		Offset int
		Raw    string `json:"raw_hex"`
	} `json:"raw_spans"`
}

func strangerHex(t *testing.T, value string) uint32 {
	t.Helper()
	parsed, err := strconv.ParseUint(value, 16, 32)
	if err != nil {
		t.Fatal(err)
	}
	return uint32(parsed)
}

func strangerFixture(t *testing.T) strangerSourceFixture {
	t.Helper()
	blob, err := os.ReadFile("testdata/a-strangers-call-source-contract.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture strangerSourceFixture
	if err := json.Unmarshal(blob, &fixture); err != nil {
		t.Fatal(err)
	}
	return fixture
}

func (fixture strangerSourceFixture) raw(t *testing.T, tag string, offset, size int) []byte {
	t.Helper()
	for _, span := range fixture.RawSpans {
		if span.Tag != tag {
			continue
		}
		blob, err := hex.DecodeString(span.Raw)
		if err != nil {
			t.Fatal(err)
		}
		start := offset - span.Offset
		if start >= 0 && start+size <= len(blob) {
			return blob[start : start+size]
		}
	}
	t.Fatalf("missing installed span %s+%x/%d", tag, offset, size)
	return nil
}

func (fixture strangerSourceFixture) word(t *testing.T, tag string, offset int) uint32 {
	t.Helper()
	return binary.BigEndian.Uint32(fixture.raw(t, tag, offset, 4))
}

func TestAStrangersCallInstalledIdentityVariablesAndMovieBindings(t *testing.T) {
	fixture := strangerFixture(t)
	for _, content := range fixture.RuntimeContent {
		blob, err := readDiskContentJSON(content.Path)
		if err != nil {
			t.Fatal(err)
		}
		hash := sha256.Sum256(blob)
		if hex.EncodeToString(hash[:]) != content.SHA256 {
			t.Fatal("runtime content differs from the installed extraction", content.Path)
		}
	}
	selection := DirectorSelection{ActivityHash: 0xcaa57e48, ActivityType: directorActivityTypeStory}
	definition := activityDefinitions[selection]
	if definition.Kind != "a-strangers-call" || !definition.StoryProtocol || !definition.Completes ||
		definition.Global.ActivityIndex != 181 || definition.MissionLevel != 10 ||
		definition.Global.ActivityIdentifier != "act_venus_m01_engineering" ||
		definition.Global.PrimaryChecksum != fixture.word(t, "80fe000d", 8) ||
		definition.Global.WorldChecksum != fixture.word(t, "80fe000d", 12) {
		t.Fatal("ordinary181 was replaced by Ishtar184 or a survey definition")
	}
	variables := definition.Global.InitialVariables
	if len(variables) != 3 {
		t.Fatal("installed181 initializer lost a declaration")
	}
	for index, offset := range []int{0x2c, 0x44} {
		if fixture.word(t, "80a585ce", offset) != 0x808007ee ||
			variables[index].Key != fixture.word(t, "80a585ce", offset+4) || variables[index].Value.Schema != activityVariableBytes16 {
			t.Fatal("objective variable declaration differs from181 source")
		}
		for slot, value := range fixture.raw(t, "80a585ce", offset+8, 16) {
			if variables[index].Value.Bytes[slot] != int8(value) {
				t.Fatal("objective initializer changed", index, slot)
			}
		}
	}
	if fixture.word(t, "80a585ce", 0x5c) != 0x808008cc || variables[2].Key != fixture.word(t, "80a585ce", 0x60) ||
		variables[2].Value.Schema != activityVariableReal || math.Float32bits(variables[2].Value.Real) != fixture.word(t, "80a585ce", 0x64) {
		t.Fatal("activity-complete timer was replaced by strike defaults")
	}
	core := &selectedAccountCore{Catalog: definition.Catalog, Selection: selection, Definition: definition.Global, Role: SelectedAccountPrimaryStream}
	startup, err := newDestinationStartup(core)
	if err != nil || startup == nil || startup.Complete || startup.InitialLoadComplete ||
		startup.CinematicKey == nil || *startup.CinematicKey != (StorySensorKey{strangerMission, 6, 0}) ||
		startup.Cinematic.Revision != cinematicInitialRevision || startup.Playable.Index != 160 ||
		startup.ObjectiveKey != (StorySensorKey{strangerMission, 32, 1}) {
		t.Fatal("named intro profile bypassed the pending native handshake", startup, err)
	}
	movie, key, err := resolveMissionCinematic(core, "outro")
	if err != nil || key != (StorySensorKey{strangerMission, 6, 19}) || movie.Scene.Index != 65 ||
		movie.Return != nil || movie.RetiredEvent != "stranger.outro.retired" {
		t.Fatal("outro used another scene or fabricated a playable return", movie, key, err)
	}
	playable, err := destinationPackageScene(definition.Catalog, 64)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := playable.sensorNamed(fmt.Sprintf("%08x", strangerMission), movie.SensorName, 6); err == nil {
		t.Fatal("outro was invented in the playable Academy")
	}
	flag, ok := investment.ActivityCompletionFlag(selection.ActivityHash)
	if !ok || flag.PublicHash != 2388787017 || flag.SourceSlot != 62 {
		t.Fatal("ordinary Stranger completion history binding changed", flag)
	}
	completion, ok := activityCompletionPolicy(selection, definition)
	if !ok || completion.history != flag.SourceSlot || completion.activity != 181 ||
		completion.statusValue != 10 || len(completion.items) != 0 {
		t.Fatal("Stranger completion inherited another mission's award", completion)
	}
	reward, ok := investment.MissionRewardByActivity(selection.ActivityHash)
	if !ok || reward.Kind != "a-strangers-call" || reward.XP != 3000 || reward.Basis != "historical-guide-fallback" {
		t.Fatal("explicit guide-derived completion bonus changed", reward)
	}
}

func TestAStrangersCallConsoleTokensAndServiceOwnership(t *testing.T) {
	fixture := strangerFixture(t)
	scenes, err := aStrangersCallSpec().resolve()
	if err != nil {
		t.Fatal(err)
	}
	for _, source := range fixture.Interactions {
		registry := strangerHex(t, source.Key)
		key := StorySensorKey{registry, 4, source.Index}
		current := int32(64)
		catalog := "a-strangers-call"
		if source.Role == 2 {
			current, catalog = 160, "venus_world"
		}
		binding, ok := scenes[current].bindings[key]
		if !ok || binding.sourceRole() != source.Role || binding.InteractionToken != fixture.word(t, source.Config, source.DefinitionOffset+52) {
			t.Fatal("interaction lost its native token/current service binding", key)
		}
		scene, err := destinationPackageScene(catalog, current)
		if err != nil {
			t.Fatal(err)
		}
		definition, err := scene.sensorNamed(source.Key, binding.Name, 4)
		if err != nil {
			t.Fatal(err)
		}
		primary := &selectedAccountCore{Catalog: "a-strangers-call", Role: SelectedAccountPrimaryStream,
			Selection: DirectorSelection{0xcaa57e48, directorActivityTypeStory}}
		if primary.ownsSensorResource(definition) != (source.Role == 1) {
			t.Fatal("primary imported another service's console", key)
		}
		if source.Role == 2 {
			world := &selectedAccountCore{Catalog: "venus_world", Role: SelectedAccountCurrentWorldStream}
			if !world.ownsSensorResource(definition) {
				t.Fatal("actual public-world service cannot own the coast console", key)
			}
		}
	}
	commands, err := aStrangersCallPopulation("sensor_1")
	if err != nil {
		t.Fatal(err)
	}
	for _, command := range commands {
		if command.Family != 4 || command.Name != "pf_sensor01._object" && command.Name != "pf_sensor02._object" {
			continue
		}
		state := command.State.(ObjectInitialState)
		if state.Enabled != (command.Name == "pf_sensor01._object") || len(state.Arguments) != 2 ||
			state.Arguments[0].Filter == nil || state.Arguments[0].Filter.Field3 {
			t.Fatal("first console projection fabricated accepted interaction state", command.Name, state)
		}
	}
}

func TestAStrangersCallRoutingAndMemberOrderMatchInstalledSpans(t *testing.T) {
	fixture := strangerFixture(t)
	encounters := map[string]missionEncounter{"outpost": aStrangersCallOutpost}
	for name, encounter := range aStrangersCallEncounters {
		encounters[name] = encounter
	}
	for name, encounter := range encounters {
		t.Run(name, func(t *testing.T) {
			config := "80fe0282"
			if name == "outpost" {
				config = "80ff51f4"
			}
			scene, err := destinationPackageScene("a-strangers-call", encounter.MapBubble*8)
			if err != nil {
				t.Fatal(err)
			}
			for _, group := range encounter.Groups {
				matchedPolicy := false
				for _, objective := range fixture.AIObjectives {
					if objective.Config != config {
						continue
					}
					for _, policy := range objective.Policies {
						if int32(policy.Row) == group.Attachment {
							matchedPolicy = int32(fixture.word(t, config, policy.Offset+12)) == group.Selector
						}
					}
				}
				if !matchedPolicy {
					t.Fatal("selector was confused with attachment row", group)
				}
				members, err := missionSquadMembers("a-strangers-call", scene, encounter.Registry, group.Name)
				if err != nil || len(members) != len(group.Counts) {
					t.Fatal("finite demand does not match authored categories", group, err)
				}
				matchedSquad := false
				for _, squad := range fixture.Squads {
					if squad.Name != group.Name || strangerHex(t, squad.Key) != encounter.Registry {
						continue
					}
					matchedSquad = true
					if len(squad.Members) != len(members) {
						t.Fatal("member count differs from installed definition", group.Name)
					}
					for index, source := range squad.Members {
						if fixture.word(t, squad.Definition, source.Offset) != strangerHex(t, members[index].NameHash) {
							t.Fatal("member category order changed", group.Name, index)
						}
						for tier, templates := range source.Templates {
							if len(templates) != len(members[index].Alternatives[tier]) {
								t.Fatal("candidate tier changed", group.Name, index, tier)
							}
							for candidate, template := range templates {
								if fixture.word(t, squad.Definition, template.Offset) != strangerHex(t, members[index].Alternatives[tier][candidate]) {
									t.Fatal("candidate template changed", group.Name, index, tier)
								}
							}
						}
					}
				}
				if !matchedSquad {
					t.Fatal("population has no installed member proof", group.Name)
				}
			}
		})
	}
}

func TestAStrangersCallColdSceneAndFirstCohortAdmission(t *testing.T) {
	selection := DirectorSelection{0xcaa57e48, directorActivityTypeStory}
	definition := activityDefinitions[selection]
	for _, current := range []int32{161, 160, 64, 65} {
		scene, err := destinationPackageScene(definition.Catalog, current)
		if err != nil {
			t.Fatal(err)
		}
		core := &selectedAccountCore{Catalog: definition.Catalog, Selection: selection, Role: SelectedAccountPrimaryStream, Definition: definition.Global}
		if err := definition.Adapter.InitializeScene(core, scene); err != nil {
			t.Fatal("cold initialization", current, err)
		}
		for key, authority := range core.MissionAuthority {
			if key.Variant == 1 || key.Variant == 2 {
				t.Fatal("scene construction admitted combatants before the policy", key, authority)
			}
		}
		if current != 64 {
			continue
		}
		confluxKey := StorySensorKey{strangerAcademy, 4, 47}
		if state, ok := core.MissionAuthority[confluxKey].(ObjectInitialState); !ok || state.Enabled {
			t.Fatal("cold Academy enabled a scan before earned scene admission", core.MissionAuthority[confluxKey])
		}
		commands, err := aStrangersCallPopulation("entry_clear")
		if err != nil {
			t.Fatal(err)
		}
		missionPolicyRecords(t, core, commands)
		for key := range core.MissionAuthority {
			if key.Variant == 1 || key.Variant == 2 {
				t.Fatal("legacy entry effect reintroduced the disproved pre-scan cohort", key)
			}
		}
		commands, err = aStrangersCallPopulation("wave_1")
		if err != nil {
			t.Fatal(err)
		}
		missionPolicyRecords(t, core, commands)
		key := StorySensorKey{strangerAcademy, 1, 9}
		retained := core.MissionAuthority[key]
		state := retained.(SquadSensorState)
		if state.Generation == nil || *state.Generation != 1 || state.DesiredMemberCounts == nil || (*state.DesiredMemberCounts)[0] != 4 {
			t.Fatal("first post-scan cohort lacks finite current-life demand", state)
		}
		if err := definition.Adapter.InitializeScene(core, scene); err != nil || !reflect.DeepEqual(retained, core.MissionAuthority[key]) {
			t.Fatal("ordinary scene refresh reset the admitted cohort", err)
		}
	}
	for _, effect := range []string{"sensor_1", "sensor_2", "academy", "entry_clear", "conflux", "wave_1", "wave_2", "wave_3", "finished"} {
		commands, err := aStrangersCallPopulation(effect)
		if err != nil {
			t.Fatal(effect, err)
		}
		core := &selectedAccountCore{Catalog: "a-strangers-call"}
		missionPolicyRecords(t, core, commands)
	}
}

func TestAStrangersCallObjectivesAndAcademyCheckpointProjection(t *testing.T) {
	for _, objective := range []string{"sensor_1", "sensor_2", "academy", "entry_clear", "conflux", "defense"} {
		commands, err := aStrangersCallObjective(objective)
		if err != nil {
			t.Fatal(err)
		}
		missionPolicyRecords(t, &selectedAccountCore{Catalog: "a-strangers-call"}, commands)
		active := 0
		for _, command := range commands {
			if state, ok := command.State.(PlayerObjectiveState); ok && state.Phase == 3 {
				active++
				if state.Waypoints == nil {
					t.Fatal("active objective lost its authored presentation target", objective)
				}
			}
		}
		if active != 1 {
			t.Fatal("phase exposed multiple active objectives", objective, active)
		}
	}
	policy := aStrangersCallDefinitionFor(181, 10).Checkpoints
	if policy.supports("coast", "sensor_1") || policy.supports("academy", "conflux") ||
		policy.supports("academy", "entry_clear") || !policy.supports("academy", "defense") {
		t.Fatal("checkpoint bypasses a required interaction or omits an active combat phase")
	}
	if _, err := policy.Generate("academy"); err != nil {
		t.Fatal("Academy checkpoint cannot serialize its normal load/lifetime", err)
	}
}
