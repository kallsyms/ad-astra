package bap

import (
	"fmt"
	"time"
)

// InitialActivityLoad identifies the server-requested cinematic load protocol.
// Idle destinations begin from their ordinary global insertion instead.
type InitialActivityLoad uint8

const (
	InitialActivityLoadIdle InitialActivityLoad = iota
	InitialActivityLoadCinematic
)

// ActivityGlobalDefinition contains authored package/catalog identity, not an
// admitted player's state. Controller insertion/spawn may change during play;
// CurrentReference overrides the initial values when the owner has one.
type ActivityGlobalDefinition struct {
	ActivityIndex                  int16
	Scenario                       string
	BubbleCount                    int32
	DisabledBubbles                []int
	InitialLoad                    InitialActivityLoad
	InitialInsertion               int32
	InitialSpawnHash               uint32
	PrimaryChecksum, WorldChecksum uint32
	InitialVariables               []ActivityVariable
	ResolverControl                int8
	HasGameplayStatistics          bool
	GameplayClockInitiallyPaused   bool
}

type ActivityGlobalInputs struct {
	Role             SelectedAccountStreamRole
	InstanceTime     time.Time
	CurrentReference *worldReference
	CharacterGlobals CharacterActivityGlobals
}

func (d ActivityGlobalDefinition) State(in ActivityGlobalInputs) (GlobalActivityState, error) {
	if len(d.Scenario) > 40 || d.BubbleCount < 0 || d.BubbleCount > 64 || in.InstanceTime.Unix() < 0 {
		return GlobalActivityState{}, fmt.Errorf("invalid global activity definition or instance time")
	}
	s := GlobalActivityState{Unknown00: true, Unknown01: true, BubbleCount: d.BubbleCount, InsertionPoint: d.InitialInsertion, SpawnHash: d.InitialSpawnHash, ResourceChecksum: d.PrimaryChecksum, Valid: true, VariableStateHash: EmptyDefinitionHash, WorldServerTime: uint64(in.InstanceTime.Unix()), Descriptor: ActivityDescriptor{Unknown01: d.ResolverControl, ResolvedIndex: d.ActivityIndex, Unknown04: -1, IdentifierHash: EmptyDefinitionHash}, ActiveActivityIndex: d.ActivityIndex, Unknown62A: -1, Unknown62C: -1}
	copy(s.ScenarioIdentifier[:], d.Scenario)
	for i := range s.BubbleStates {
		s.BubbleStates[i] = -1
		if i < int(d.BubbleCount) {
			s.BubbleStates[i] = 0
		}
	}
	for _, i := range d.DisabledBubbles {
		if i < 0 || i >= int(d.BubbleCount) {
			return s, fmt.Errorf("disabled bubble outside activity")
		}
		s.BubbleStates[i] = -1
	}
	if in.Role == SelectedAccountPrimaryStream {
		s.Variables = append(s.Variables, d.InitialVariables...)
		s.Variables = append(s.Variables, in.CharacterGlobals.Variables()...)
	} else {
		s.ResourceChecksum = d.WorldChecksum
		s.InsertionPoint, s.SpawnHash = 0, 0
	}
	if ref := in.CurrentReference; ref != nil {
		s.InsertionPoint = ref.Ordinal
		s.SpawnHash = ref.Hash
	}
	return s, nil
}

func activityBoolean(key uint32, value bool) ActivityVariable {
	return ActivityVariable{key, &ActivityVariableValue{Schema: activityVariableBoolean, Boolean: value}}
}
func activityReal(key uint32, value float32) ActivityVariable {
	return ActivityVariable{key, &ActivityVariableValue{Schema: activityVariableReal, Real: value}}
}
func activityByteArray(key uint32, value [16]int8) ActivityVariable {
	return ActivityVariable{key, &ActivityVariableValue{Schema: activityVariableBytes16, Bytes: value}}
}
func missionObjectiveVariables() []ActivityVariable {
	// Authored initializer80a585c5; these are objective types/parameters, not
	// anonymous packed bytes. Values occupy16 signed slots in schema80804376.
	return []ActivityVariable{activityByteArray(activityVariableObjectiveType, [16]int8{4, 3, 4, 3, 4, 4, 3}), activityByteArray(activityVariableObjectiveParameter, [16]int8{1, 1, 1, 1, 1, 1, 1})}
}

func activityGlobalDefinition(selection DirectorSelection) (ActivityGlobalDefinition, error) {
	var d ActivityGlobalDefinition
	switch selection {
	case towerActivity:
		d = ActivityGlobalDefinition{ActivityIndex: 1, Scenario: "city_tower_default1", BubbleCount: 5, InitialInsertion: 24, InitialSpawnHash: EmptyDefinitionHash, PrimaryChecksum: 0xdf967705, WorldChecksum: 0xdf967705, InitialVariables: []ActivityVariable{activityBoolean(activityVariableAllowIdleControllers, true)}}
	case guardianActivity:
		d = ActivityGlobalDefinition{ActivityIndex: 161, InitialLoad: InitialActivityLoadCinematic, Scenario: "act_cosmo_m0_highway", BubbleCount: 22, InitialInsertion: 113, InitialSpawnHash: 0xeaec2335, PrimaryChecksum: 0x8fe07299, WorldChecksum: 0xe354f1ea, ResolverControl: 1}
		d.InitialVariables = append(missionObjectiveVariables(), activityBoolean(activityVariableAllowIdleControllers, true), activityReal(activityVariableCompleteTimer, 0), activityReal(0x91d94faa, 1.75), activityBoolean(0x65a69a6a, true))
	case cityArrivalActivity:
		d = ActivityGlobalDefinition{ActivityIndex: 162, InitialLoad: InitialActivityLoadCinematic, Scenario: "cine_reveal", BubbleCount: 4, InitialInsertion: 25, InitialSpawnHash: EmptyDefinitionHash, PrimaryChecksum: 0x14cda256, WorldChecksum: 0xd56dca6e, ResolverControl: 1, InitialVariables: []ActivityVariable{activityByteArray(activityVariableObjectiveType, [16]int8{}), activityByteArray(activityVariableObjectiveParameter, [16]int8{}), activityReal(activityVariableCompleteTimer, 0), activityReal(activityVariablePostgameTimer, 0)}}
	case restorationActivity:
		d = ActivityGlobalDefinition{ActivityIndex: 163, Scenario: "act_cosmo_m0_5_hangar", BubbleCount: 22, InitialInsertion: 56, InitialSpawnHash: 0x2ea8fb98, PrimaryChecksum: 0x31429b32, WorldChecksum: 0xe354f1ea, InitialVariables: missionObjectiveVariables()}
	case darkWithinActivity:
		d = ActivityGlobalDefinition{ActivityIndex: 165, Scenario: "act_cosmo_m1_dome_a", BubbleCount: 22, InitialInsertion: 56, InitialSpawnHash: 0xae62b01b, PrimaryChecksum: 0x42fe77a5, WorldChecksum: 0xe354f1ea, InitialVariables: missionObjectiveVariables()}
	case warmindActivity:
		d = ActivityGlobalDefinition{ActivityIndex: 167, Scenario: "act_cosmo_m2_dome_c", BubbleCount: 22, InitialInsertion: 56, InitialSpawnHash: 0xae62b01b, PrimaryChecksum: 0xc7a70681, WorldChecksum: 0xe354f1ea, InitialVariables: missionObjectiveVariables()}
	case moonDarkBeyondActivity:
		d = ActivityGlobalDefinition{ActivityIndex: 171, Scenario: "act_moon_m1_launchtubes", InitialLoad: InitialActivityLoadCinematic, BubbleCount: 15, DisabledBubbles: []int{0, 4}, InitialInsertion: 9, InitialSpawnHash: 0x87875158, PrimaryChecksum: 0xde8eb9b4, WorldChecksum: 0x4776b394, InitialVariables: missionObjectiveVariables()}
	case venusIshtarActivity:
		d = ActivityGlobalDefinition{ActivityIndex: 184, Scenario: "act_venus_m02_southern_tides", BubbleCount: 29, DisabledBubbles: []int{14, 19}, InitialInsertion: 80, InitialSpawnHash: 0xbac57d4b, PrimaryChecksum: 0x31a42294, WorldChecksum: 0xe24950ec, InitialVariables: missionObjectiveVariables()}
	case marsExclusionZoneActivity:
		d = ActivityGlobalDefinition{ActivityIndex: 193, Scenario: "act_mars_m01_valley", InitialLoad: InitialActivityLoadCinematic, BubbleCount: 29, InitialInsertion: 145, InitialSpawnHash: EmptyDefinitionHash, PrimaryChecksum: 0xfaed265c, WorldChecksum: 0x325c4bed, InitialVariables: missionObjectiveVariables()}
	case cosmodromePatrolActivity:
		d = ActivityGlobalDefinition{ActivityIndex: 90, Scenario: "patrol_deltas_com01", BubbleCount: 22, InitialInsertion: 56, InitialSpawnHash: EmptyDefinitionHash, PrimaryChecksum: 0x6a556a7f, WorldChecksum: 0xe354f1ea}
		d.InitialVariables = append([]ActivityVariable{activityBoolean(0x06e8f892, true)}, missionObjectiveVariables()...)
	case devilsLairActivity:
		d = ActivityGlobalDefinition{ActivityIndex: 299, Scenario: "cosmo_portal_1", BubbleCount: 22, InitialInsertion: 160, InitialSpawnHash: 0x70808b57, PrimaryChecksum: 0x7bafa9d6, WorldChecksum: 0xe354f1ea, InitialVariables: []ActivityVariable{activityBoolean(0x06e8f892, true), activityByteArray(activityVariableObjectiveType, [16]int8{1, 3, 1, 3, 1, 2}), activityByteArray(activityVariableObjectiveParameter, [16]int8{20, 1, 20, 1, 20, 1}), activityReal(0x11fec628, 30)}}
	default:
		return d, fmt.Errorf("global activity definition unavailable for %v", selection)
	}
	// Cinematic-only activities have explicitly empty statistic vectors.
	// A story that starts by loading a cinematic still owns gameplay statistics.
	d.HasGameplayStatistics = selection.ActivityType != directorActivityTypeCinematic
	// Story/strike gameplay and cinematic-only admissions begin at zero. Social
	// and patrol clocks are already running and require a publication-time sample.
	switch selection.ActivityType {
	case directorActivityTypeStory, directorActivityTypeStrike, directorActivityTypeCinematic:
		d.GameplayClockInitiallyPaused = true
	}
	return d, nil
}
