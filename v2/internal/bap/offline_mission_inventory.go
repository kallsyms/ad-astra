package bap

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"reflect"
	"runtime"
	"slices"
	"sort"
	"strings"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// OfflineMission is a read-only inventory of implemented server policy. A
// binding establishes a declared input, not a physically producible client event.
// Definition is available to offline replay tools and is never serialized.
type OfflineMission struct {
	BindingExtraction string                      `json:"binding_extraction"`
	Code              []OfflineMissionCode        `json:"code"`
	Incidents         []OfflineMissionIncident    `json:"incidents,omitempty"`
	ID                string                      `json:"id"`
	Kind              string                      `json:"kind"`
	Scope             string                      `json:"scope"`
	Catalog           string                      `json:"catalog"`
	WorldCatalog      string                      `json:"world_catalog,omitempty"`
	Destination       string                      `json:"destination"`
	Definition        game.Definition             `json:"-"`
	ScriptSHA256      string                      `json:"script_sha256"`
	PolicySHA256      string                      `json:"policy_sha256"`
	Commands          []game.CommandCapability    `json:"commands"`
	Aliases           []OfflineMissionAlias       `json:"aliases"`
	Scenes            []OfflineMissionScene       `json:"scenes"`
	Carries           []OfflineMissionCarry       `json:"carries,omitempty"`
	ActorCohorts      []OfflineMissionActorCohort `json:"actor_cohorts,omitempty"`
	Sources           []OfflineMissionSource      `json:"sources"`
	Adapter           OfflineMissionAdapter       `json:"adapter"`
	Unresolved        []string                    `json:"unresolved"`
}

type OfflineMissionAlias struct {
	RequiredBuild bapwire.ClientBuild        `json:"required_build,omitempty"`
	Selection     DirectorSelection          `json:"selection"`
	ActivityHash  string                     `json:"activity_hash"`
	ActivityType  string                     `json:"activity_type"`
	Variant       string                     `json:"variant"`
	Node          int16                      `json:"node"`
	Identifier    string                     `json:"identifier"`
	MissionLevel  uint8                      `json:"mission_level"`
	InitialLoad   int                        `json:"initial_load"`
	InitialScene  int32                      `json:"initial_scene"`
	InitialSpawn  string                     `json:"initial_spawn"`
	Checkpoints   *OfflineMissionCheckpoints `json:"checkpoints,omitempty"`
}

type OfflineMissionAdapter struct {
	AuthoredBindings bool     `json:"authored_bindings"`
	CustomInput      bool     `json:"custom_input"`
	CombatInput      bool     `json:"combat_input"`
	Schedule         bool     `json:"schedule"`
	Resume           bool     `json:"resume"`
	Startup          bool     `json:"startup"`
	CinematicEvents  []string `json:"cinematic_events,omitempty"`
}

type OfflineMissionScene struct {
	ID          string                  `json:"id"`
	Index       int32                   `json:"index"`
	MapBubble   int32                   `json:"map_bubble"`
	StateIndex  int32                   `json:"state_index"`
	StateHash   string                  `json:"state_hash"`
	EntryTag    string                  `json:"entry_tag"`
	Public      *bool                   `json:"public"`
	SensorCount int                     `json:"catalog_sensor_count"`
	Families    map[int]int             `json:"catalog_families"`
	Unbound     map[int]int             `json:"unbound_catalog_families"`
	Bindings    []OfflineMissionBinding `json:"bindings"`
}

type OfflineMissionBinding struct {
	InputEvents             []string        `json:"input_events,omitempty"`
	Evidence                string          `json:"evidence"`
	ID                      string          `json:"id"`
	Role                    int             `json:"role"`
	ReportRole              int             `json:"report_role,omitempty"`
	Catalog                 string          `json:"catalog"`
	Registry                string          `json:"registry"`
	Family                  int             `json:"family"`
	Index                   int             `json:"index"`
	Name                    string          `json:"name"`
	ResourceGroups          []int           `json:"resource_groups,omitempty"`
	Global                  bool            `json:"global_placement,omitempty"`
	AuthSchema              *string         `json:"auth_schema,omitempty"`
	SenseSchema             *string         `json:"sense_schema,omitempty"`
	InteractionToken        string          `json:"interaction_token,omitempty"`
	PickupToken             string          `json:"pickup_token,omitempty"`
	QuestTerminalAfterQuota bool            `json:"quest_terminal_after_quota,omitempty"`
	QuestCombatantHash      string          `json:"quest_combatant_hash,omitempty"`
	CollectibleTarget       string          `json:"collectible_target,omitempty"`
	CombatantHash           string          `json:"combatant_hash,omitempty"`
	MemberNameHash          string          `json:"member_name_hash,omitempty"`
	ObjectToken             string          `json:"object_token,omitempty"`
	ObjectDestructionReport bool            `json:"object_destruction_report,omitempty"`
	RequireDeathWitness     bool            `json:"require_death_witness,omitempty"`
	Collectible             bool            `json:"collectible,omitempty"`
	CaptureFilter           *StorySensorKey `json:"capture_filter,omitempty"`
}

type OfflineMissionCode struct {
	Role     string `json:"role"`
	Path     string `json:"path"`
	Line     int    `json:"line"`
	Function string `json:"function"`
}

type OfflineMissionIncident struct {
	Event        string   `json:"event"`
	Tags         []uint16 `json:"tags"`
	PayloadBytes int      `json:"payload_bytes,omitempty"`
	Source       string   `json:"source"`
	Unresolved   string   `json:"unresolved,omitempty"`
}

type OfflineMissionCarry struct {
	ID                      string `json:"id"`
	Scene                   string `json:"scene"`
	Registry                string `json:"registry"`
	Object                  string `json:"object"`
	HolderFilter            string `json:"holder_filter"`
	Interaction             string `json:"interaction"`
	RecoveryOnly            bool   `json:"recovery_only"`
	ComputedActivePredicate bool   `json:"computed_active_predicate"`
}

type OfflineMissionActorCohort struct {
	ID                         string   `json:"id"`
	Scene                      string   `json:"scene"`
	Actors                     []string `json:"actors"`
	TerminalClass              uint8    `json:"terminal_class"`
	RequireDisabledPeers       bool     `json:"require_disabled_peers"`
	RecoverCancelledCheckpoint bool     `json:"recover_cancelled_checkpoint,omitempty"`
}

type OfflineMissionSource struct {
	Path              string `json:"path"`
	SHA256            string `json:"sha256"`
	Evidence          string `json:"evidence"`
	Scenario          string `json:"scenario,omitempty"`
	ScenarioSHA256    string `json:"scenario_sha256,omitempty"`
	DeclaredTagHashes int    `json:"declared_tag_hash_count,omitempty"`
	SceneCount        int    `json:"scene_count,omitempty"`
}

type OfflineMissionCheckpoints struct {
	DirectorScenes []string                            `json:"director_scenes"`
	RetryType      string                              `json:"retry_type"`
	CountdownMS    int64                               `json:"countdown_ms"`
	Roster         uint8                               `json:"roster"`
	Scenes         map[string]OfflineMissionCheckpoint `json:"scenes"`
}

type OfflineMissionCheckpoint struct {
	Index      int32    `json:"index"`
	Registry   string   `json:"registry"`
	EntryPhase int32    `json:"entry_phase"`
	SpawnPoint string   `json:"spawn_point"`
	Phases     []string `json:"phases"`
}

// OfflineMissionInventory enumerates the serving registry, retaining every
// exact Director selection. Entries share a script/capability policy; alias
// rows retain launch level, spawn and checkpoint differences. It does not read
// an emulator, network capture, account DB or installed game packages.
func OfflineMissionInventory() ([]OfflineMission, error) {
	groups := map[string]*OfflineMission{}
	for selection, definition := range activityDefinitions {
		mission, supported := definition.gameDefinition()
		if !supported {
			continue
		}
		policy, err := json.Marshal(struct {
			Kind, Catalog, Source string
			Commands              []game.CommandCapability
		}{definition.Kind, definition.Catalog, mission.Source, mission.Commands})
		if err != nil {
			return nil, err
		}
		policyHash := offlineDigest(policy)
		entry := groups[policyHash]
		if entry == nil {
			entry = &OfflineMission{
				ID: definition.Kind + ":" + policyHash[:12], Kind: definition.Kind,
				Scope:   offlineMissionScope(definition.Kind, selection.ActivityType),
				Catalog: definition.Catalog, WorldCatalog: definition.WorldCatalog,
				Destination: definition.Destination, Definition: mission,
				ScriptSHA256: offlineDigest([]byte(mission.Source)), PolicySHA256: policyHash,
				Commands: mission.Commands, Scenes: []OfflineMissionScene{},
				Unresolved: []string{
					"Client feasibility, navigation, damage, physics, endpoint polarity and timing are not established by these declarations.",
					"Computed JavaScript/helper/Go predicates are not solved; source guards are syntactic prerequisites, not a complete state graph.",
					"Normalized catalogs are selected extraction products, not proof that all package dependencies, patterns, expressions or families were extracted.",
				},
			}
			for _, catalog := range []string{definition.Catalog, definition.WorldCatalog} {
				if catalog == "" {
					continue
				}
				source, err := offlineCatalogSource(catalog)
				if err != nil {
					entry.Unresolved = append(entry.Unresolved, err.Error())
					continue
				}
				entry.Sources = append(entry.Sources, source)
			}
			if adapter := definition.Adapter; adapter != nil {
				entry.Adapter = OfflineMissionAdapter{
					AuthoredBindings: adapter.inventorySpec != nil, CustomInput: adapter.Input != nil,
					CombatInput: adapter.CombatInput, Schedule: adapter.Schedule != nil,
					Resume: adapter.Resume != nil, Startup: adapter.Startup != nil,
				}
				for _, cinematic := range adapter.Cinematics {
					entry.Adapter.CinematicEvents = append(entry.Adapter.CinematicEvents, cinematic.RetiredEvent)
				}
				if adapter.inventorySpec != nil {
					if err := offlineAuthoredInventory(entry, *adapter.inventorySpec); err != nil {
						return nil, fmt.Errorf("offline inventory %s: %w", entry.ID, err)
					}
				}
			}
			entry.BindingExtraction = "resolved_authored_declarations"
			if !entry.Adapter.AuthoredBindings {
				entry.BindingExtraction = "unresolved_custom_adapter"
				if err := offlineLegacyInventory(entry); err != nil {
					return nil, err
				}
			}
			entry.Code = offlineMissionCode(definition)
			groups[policyHash] = entry
		}
		entry.Aliases = append(entry.Aliases, OfflineMissionAlias{
			RequiredBuild: definition.Build,
			Selection:     selection, ActivityHash: fmt.Sprintf("%08x", selection.ActivityHash),
			ActivityType: fmt.Sprintf("%08x", selection.ActivityType), Variant: offlineVariant(selection),
			Node: definition.Global.ActivityIndex, Identifier: definition.Global.ActivityIdentifier,
			MissionLevel: definition.MissionLevel, InitialLoad: int(definition.Global.InitialLoad),
			InitialScene: definition.Global.InitialInsertion, InitialSpawn: fmt.Sprintf("%08x", definition.Global.InitialSpawnHash),
			Checkpoints: offlineCheckpoints(definition.Checkpoints),
		})
	}
	result := make([]OfflineMission, 0, len(groups))
	for _, entry := range groups {
		sort.Slice(entry.Aliases, func(i, j int) bool {
			if entry.Aliases[i].Node != entry.Aliases[j].Node {
				return entry.Aliases[i].Node < entry.Aliases[j].Node
			}
			if entry.Aliases[i].ActivityType != entry.Aliases[j].ActivityType {
				return entry.Aliases[i].ActivityType < entry.Aliases[j].ActivityType
			}
			return entry.Aliases[i].ActivityHash < entry.Aliases[j].ActivityHash
		})
		result = append(result, *entry)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].ID < result[j].ID })
	return result, nil
}

func offlineDigest(data []byte) string { sum := sha256.Sum256(data); return hex.EncodeToString(sum[:]) }
func offlineNonzeroHash(value uint32) string {
	if value == 0 {
		return ""
	}
	return fmt.Sprintf("%08x", value)
}

func offlineMissionScope(kind string, activityType uint32) string {
	switch kind {
	case "first-firewall", "shadow-call":
		return "special_story"
	case "dread-patrol":
		return "quest_patrol"
	case "guardian-intro":
		return "main_story_tutorial"
	case "city-arrival":
		return "cinematic"
	}
	switch activityType {
	case directorActivityTypeStrike, directorActivityTypeStrikePlaylist, directorActivityTypeNightfall:
		return "strike"
	case directorActivityTypeStory:
		return "main_story"
	case directorActivityTypeMoonRaid:
		return "raid"
	case directorActivityTypeCinematic, directorActivityTypeHangarCinematic:
		return "quest_cinematic"
	default:
		return "other"
	}
}

func offlineVariant(selection DirectorSelection) string {
	switch selection.ActivityType {
	case directorActivityTypeStory:
		return "ordinary_story"
	case directorActivityTypeStrike:
		return "strike_or_quest"
	case directorActivityTypeStrikePlaylist:
		return "playlist"
	case directorActivityTypeNightfall:
		return "nightfall"
	case directorActivityTypeMoonRaid:
		return "raid"
	case directorActivityTypeCinematic, directorActivityTypeHangarCinematic:
		return "cinematic"
	default:
		return "other"
	}
}

func offlineCatalogSource(catalog string) (OfflineMissionSource, error) {
	path := "content/" + catalog + "_sensor_catalog.json.gz"
	compressed, err := sensorCatalogFiles.ReadFile(path)
	if err != nil {
		return OfflineMissionSource{}, fmt.Errorf("catalog source %s: %w", catalog, err)
	}
	data, err := gunzipContentBytes(compressed)
	if err != nil {
		return OfflineMissionSource{}, fmt.Errorf("catalog source %s: %w", catalog, err)
	}
	var metadata struct {
		Scenario struct {
			Tag    string            `json:"tag"`
			Scenes []json.RawMessage `json:"scenes"`
		} `json:"scenario"`
		Provenance struct {
			ScenarioSHA256 string            `json:"scenario_sha256"`
			SourceHashes   map[string]string `json:"source_hashes"`
		} `json:"provenance"`
	}
	if err := json.Unmarshal(data, &metadata); err != nil {
		return OfflineMissionSource{}, err
	}
	return OfflineMissionSource{Path: "v2/internal/bap/" + path, SHA256: offlineDigest(compressed),
		Evidence: "normalized_package_catalog", Scenario: metadata.Scenario.Tag,
		ScenarioSHA256:    metadata.Provenance.ScenarioSHA256,
		DeclaredTagHashes: len(metadata.Provenance.SourceHashes), SceneCount: len(metadata.Scenario.Scenes)}, nil
}

func offlineAuthoredInventory(entry *OfflineMission, spec authoredStrikeSpec) error {
	resolved, err := spec.resolve()
	if err != nil {
		return err
	}
	for _, declared := range spec.Scenes {
		scene := resolved[declared.Index]
		catalogScene, err := destinationPackageScene(spec.Catalog, scene.Index)
		if err != nil {
			return err
		}
		if spec.SceneGlobals != nil {
			catalogScene, err = spec.SceneGlobals(catalogScene)
			if err != nil {
				return err
			}
		}
		summary := OfflineMissionScene{ID: scene.ID, Index: scene.Index, MapBubble: catalogScene.MapBubble,
			StateIndex: catalogScene.StateIndex, StateHash: catalogScene.StateHash, EntryTag: catalogScene.EntryTag,
			Public: offlineCopyPointer(catalogScene.Public), SensorCount: len(catalogScene.Sensors), Families: map[int]int{}, Unbound: map[int]int{},
			Bindings: []OfflineMissionBinding{}}
		for _, sensor := range catalogScene.Sensors {
			summary.Families[sensor.Variant]++
			key, err := sensor.sensorKey()
			if err != nil {
				return err
			}
			if binding, found := scene.bindings[key]; !found || binding.sourceRole() != 1 {
				summary.Unbound[sensor.Variant]++
			}
		}
		for _, binding := range scene.bindings {
			catalog := spec.Catalog
			bindingScene := catalogScene
			if binding.sourceRole() == 2 {
				catalog = binding.Catalog
				bindingScene, err = destinationPackageScene(catalog, scene.Index)
				if err != nil {
					return err
				}
			}
			sensor, err := bindingScene.sensorNamed(fmt.Sprintf("%08x", binding.Registry), binding.Name, binding.Family)
			if err != nil {
				return err
			}
			summary.Bindings = append(summary.Bindings, OfflineMissionBinding{
				ID: binding.ID, Role: binding.sourceRole(), ReportRole: binding.ReportRole, Evidence: "resolved_server_binding",
				Catalog: catalog, Registry: fmt.Sprintf("%08x", binding.Registry), Family: binding.Family,
				Index: binding.key.Index, Name: binding.Name, ResourceGroups: offlineResourceGroups(sensor.ResourceGroups),
				Global: sensor.Global, AuthSchema: offlineCopyPointer(sensor.AuthSchema), SenseSchema: offlineCopyPointer(sensor.SenseSchema),
				InteractionToken: offlineNonzeroHash(binding.InteractionToken), PickupToken: offlineNonzeroHash(binding.PickupToken),
				QuestCombatantHash: offlineNonzeroHash(binding.QuestCombatantHash), QuestTerminalAfterQuota: binding.QuestTerminalAfterQuota,
				CollectibleTarget: offlineCollectibleTarget(binding.Collectible),
				CombatantHash:     offlineNonzeroHash(binding.CombatantHash), MemberNameHash: offlineNonzeroHash(binding.MemberNameHash),
				ObjectToken: offlineNonzeroHash(binding.ObjectToken), RequireDeathWitness: binding.RequireDeathWitness,
				ObjectDestructionReport: binding.ObjectDestructionReport, Collectible: binding.Collectible != nil, CaptureFilter: offlineCopyPointer(binding.CaptureFilter),
			})
		}
		sort.Slice(summary.Bindings, func(i, j int) bool { return summary.Bindings[i].ID < summary.Bindings[j].ID })
		entry.Scenes = append(entry.Scenes, summary)
	}
	sort.Slice(entry.Scenes, func(i, j int) bool { return entry.Scenes[i].Index < entry.Scenes[j].Index })
	for _, carry := range spec.Carries {
		entry.Carries = append(entry.Carries, OfflineMissionCarry{carry.ID, carry.Scene, fmt.Sprintf("%08x", carry.Registry),
			carry.Object, carry.HolderFilter, carry.Interaction, carry.RecoveryOnly, carry.Active != nil})
	}
	for _, cohort := range spec.ActorCohorts {
		entry.ActorCohorts = append(entry.ActorCohorts, OfflineMissionActorCohort{cohort.ID, cohort.Scene,
			slices.Clone(cohort.Actors), uint8(cohort.TerminalClass), cohort.RequireDisabledPeers, cohort.RecoverCancelledCheckpoint})
	}
	if len(spec.Carries) > 0 {
		entry.Unresolved = append(entry.Unresolved, "Carry active predicates and holder/deposit physics require separate analysis; declaration alone grants no deposit.")
	}
	return nil
}

func offlineCheckpoints(policy *missionCheckpointPolicy) *OfflineMissionCheckpoints {
	if policy == nil {
		return nil
	}
	result := &OfflineMissionCheckpoints{DirectorScenes: slices.Clone(policy.DirectorScenes), RetryType: policy.RetryType,
		CountdownMS: policy.Countdown.Milliseconds(), Roster: uint8(policy.Roster), Scenes: map[string]OfflineMissionCheckpoint{}}
	for name, encounter := range policy.Scenes {
		result.Scenes[name] = OfflineMissionCheckpoint{Index: encounter.Scene.Index, Registry: fmt.Sprintf("%08x", encounter.Scene.Registry),
			EntryPhase: encounter.Scene.EntryPhaseIndex, SpawnPoint: fmt.Sprintf("%08x", encounter.Scene.SpawnGroupName), Phases: slices.Clone(encounter.Phases)}
	}
	return result
}

// OfflineMissionExcludedActivities makes omitted registry families visible.
// These are registered destinations without an implemented game definition.
func OfflineMissionExcludedActivities() []string {
	var result []string
	for selection, definition := range activityDefinitions {
		if _, supported := definition.gameDefinition(); !supported {
			result = append(result, fmt.Sprintf("%s:%08x:%08x:%d", definition.Kind, selection.ActivityType, selection.ActivityHash, definition.Global.ActivityIndex))
		}
	}
	sort.Strings(result)
	return slices.Compact(result)
}

func offlineMissionCode(definition activityDefinition) []OfflineMissionCode {
	result := []OfflineMissionCode{}
	add := func(role string, callback any) {
		value := reflect.ValueOf(callback)
		if !value.IsValid() || value.Kind() != reflect.Func || value.IsNil() {
			return
		}
		function := runtime.FuncForPC(value.Pointer())
		if function == nil {
			return
		}
		path, line := function.FileLine(value.Pointer())
		if index := strings.LastIndex(path, "/v2/"); index >= 0 {
			path = path[index+1:]
		}
		result = append(result, OfflineMissionCode{Role: role, Path: path, Line: line, Function: function.Name()})
	}
	if adapter := definition.Adapter; adapter != nil {
		add("game_definition", adapter.Definition)
		add("input", adapter.Input)
		add("projector", adapter.Project)
		add("scene_initializer", adapter.InitializeScene)
		add("scheduler", adapter.Schedule)
		add("resume", adapter.Resume)
		if spec := adapter.inventorySpec; spec != nil {
			add("effects", spec.Effects)
			add("initializer", spec.Initialize)
			add("core_initializer", spec.InitializeCore)
			add("scene_globals", spec.SceneGlobals)
			for _, carry := range spec.Carries {
				add("carry_active:"+carry.ID, carry.Active)
			}
		}
	}
	return result
}

func offlineResourceGroups(groups []uint8) []int {
	if groups == nil {
		return nil
	}
	result := make([]int, len(groups))
	for index, group := range groups {
		result[index] = int(group)
	}
	return result
}

func offlineCollectibleTarget(collectible *authoredStrikeCollectible) string {
	if collectible == nil {
		return ""
	}
	return offlineNonzeroHash(collectible.Target)
}

func offlineCopyPointer[T any](source *T) *T {
	if source == nil {
		return nil
	}
	value := *source
	return &value
}
