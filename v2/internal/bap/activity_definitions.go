package bap

import (
	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// One catalog ties protocol identity, resource/global metadata, routing and
// metrics to an activity. Mission rewards remain investment policy, joined by
// this identity; authored controllers remain in their package scene catalogs.
type activityDefinition struct {
	// Build restricts a newly implemented activity to its installed dialect.
	// Empty retains the existing shared activity policies and PS3 identities.
	Build                      bapwire.ClientBuild
	Scenario                   string // Installed scenario symbol, independent of its resource's destination label.
	Kind, Catalog, Destination string
	WorldCatalog               string
	PatrolController           *patrolControllerDefinition
	Availability               *activityAvailability
	Adapter                    *activityAdapter
	EntryUnknown48             uint32 // Authored activity descriptor+0x5c; incident field intent remains unresolved.
	Checkpoints                *missionCheckpointPolicy
	RespawnRestriction         *missionRespawnRestrictionPolicy
	MissionLevel               uint8
	StoryProtocol              bool
	// MissionGroupCapacity overrides the Story/Patrol default for an explicitly
	// qualified activity. Shared social rooms use their own admission path.
	MissionGroupCapacity       uint8
	PrimaryHostsPrivateAreas   bool
	PrimaryHostsPrivateGlobals bool
	Completes                  bool
	RewardItems                []uint16
	Global                     ActivityGlobalDefinition
}

// Build after package variables have initialized: callbacks resolve scene
// identities through this same catalog when invoked, never during registration.
var activityDefinitions map[DirectorSelection]activityDefinition

func init() {
	activityDefinitions = builtinActivityDefinitions()
	for _, strike := range []struct {
		node       int16
		definition activityDefinition
	}{
		{72, fallenSaberDefinitionFor(72, 42)},
		{73, sunlessCellOrdinaryDefinition(73, 42)},
		{74, shieldBrothersOrdinaryDefinition(74, 42)},
		{75, dustPalaceTakenDefinition(75, 42)},
		{76, cerberusVaeIIITakenDefinition(76, 42)},
		{77, undyingMindTakenDefinition(77, 42)},
		{78, devilsLairDefinitionFor(78, 42)},
		{79, willOfCrotaDefinitionFor(79, 42)},
		{80, dustPalaceDefinitionFor(80, 42)},
		{81, cerberusVaeIIIDefinitionFor(81, 42)},
		{82, ordinaryUndyingMindPolicy().definition(82, 42)},
		{83, summoningPitsDefinitionFor(83, 42)},
		{84, shadowThiefDefinitionFor(84, 42)},
		{85, nexusActivityDefinition(85, 42)},
		{86, wintersRunActivityDefinition(86, 42)},
		{87, blightedChaliceDefinition(87, 42)},
		{88, wintersRunTakenDefinition(88, 42)},
		{89, echoChamberActivityDefinition(89, 42)},
		{279, willOfCrotaDefinitionFor(279, 36)},
		{280, fallenSaberDefinitionFor(280, 36)},
		{281, sunlessCellOrdinaryDefinition(281, 36)},
		{282, shieldBrothersOrdinaryDefinition(282, 36)},
		{283, echoChamberActivityDefinition(283, 36)},
		{284, shadowThiefDefinitionFor(284, 36)},
		{285, fallenSaberDefinition()},
		{286, fallenSaberSleeperQuestDefinition()},
		{287, fallenSaberDefinitionFor(287, 40)},
		{288, sunlessCellDefinition()},
		{289, sunlessCellSwordQuestDefinition()},
		{290, sunlessCellLevel40Definition()},
		{291, shieldBrothersDefinition()},
		{292, shieldBrothersShotgunQuestDefinition()},
		{293, shieldBrothersLevel40Definition()},
		{294, echoChamberDefinition()},
		{295, dustPalaceTakenDefinition(295, 36)},
		{296, cerberusVaeIIITakenDefinition(296, 36)},
		{297, undyingMindHungerPangsDefinition()},
		{298, undyingMindTakenDefinition(298, 36)},
		{300, willOfCrotaDefinition()},
		{301, dustPalaceDefinition()},
		{302, cerberusVaeIIIDefinition()},
		{303, undyingMindDefinition()},
		{304, summoningPitsDefinition()},
		{305, shadowThiefDefinition()},
		{306, nexusDefinition()},
		{307, wintersRunDefinition()},
		{308, devilsLairDefinitionFor(308, 20)},
		{309, willOfCrotaDefinitionFor(309, 20)},
		{310, dustPalaceDefinitionFor(310, 20)},
		{311, cerberusVaeIIIDefinitionFor(311, 20)},
		{312, ordinaryUndyingMindPolicy().definition(312, 20)},
		{313, summoningPitsDefinitionFor(313, 20)},
		{314, shadowThiefDefinitionFor(314, 20)},
		{315, nexusActivityDefinition(315, 20)},
		{316, wintersRunActivityDefinition(316, 20)},
		{318, willOfCrotaDefinitionFor(318, 41)},
		{319, fallenSaberDefinitionFor(319, 41)},
		{320, sunlessCellOrdinaryDefinition(320, 41)},
		{321, shieldBrothersOrdinaryDefinition(321, 41)},
		{322, echoChamberActivityDefinition(322, 41)},
		{323, dustPalaceTakenDefinition(323, 41)},
		{324, cerberusVaeIIITakenDefinition(324, 41)},
		{325, undyingMindTakenDefinition(325, 41)},
		{326, shadowThiefDefinitionFor(326, 41)},
		{327, blightedChaliceDefinition(327, 41)},
		{328, wintersRunTakenDefinition(328, 41)},
		{335, blightedChaliceDefinition(335, 36)},
		{336, blightedChaliceDefinition(336, 40)},
		{337, wintersRunTakenDefinition(337, 36)},
	} {
		if err := registerInstalledStrike(activityDefinitions, strike.node, strike.definition); err != nil {
			panic(err)
		}
	}
	if err := registerMainStoryActivities(activityDefinitions); err != nil {
		panic(err)
	}
	if err := registerOrbisActivityDefinitions(activityDefinitions, roiStrikeActivityDefinitions()); err != nil {
		panic(err)
	}
	if err := registerOrbisActivityDefinitions(activityDefinitions, roiCampaignActivityDefinitions()); err != nil {
		panic(err)
	}
	if err := registerOrbisActivityDefinitions(activityDefinitions, map[DirectorSelection]activityDefinition{roiFallSelection: roiFallActivityDefinition()}); err != nil {
		panic(err)
	}
	if err := registerOrbisActivityDefinitions(activityDefinitions, map[DirectorSelection]activityDefinition{roiPeaceSelection: roiPeaceActivityDefinition()}); err != nil {
		panic(err)
	}
	if err := registerOrbisActivityDefinitions(activityDefinitions, map[DirectorSelection]activityDefinition{roiIronTempleSelection: roiIronTempleActivityDefinition()}); err != nil {
		panic(err)
	}
}

func builtinActivityDefinitions() map[DirectorSelection]activityDefinition {
	return map[DirectorSelection]activityDefinition{
		dreadPatrolSelection:  dreadPatrolDefinition(),
		awokenSelection:       awokenDefinition(),
		speakerSelection:      speakerDefinition(),
		keyAwaitsSelection:    keyAwaitsDefinition(),
		heroReturnSelection:   heroReturnDefinition(),
		hangarStakesSelection: hangarStakesDefinition(),
		crotasEndActivity:     crotasEndDefinition(false),
		crotasEndHardActivity: crotasEndDefinition(true),

		towerActivity: {
			Adapter:       towerActivityAdapter(),
			Kind:          "tower",
			Catalog:       "",
			WorldCatalog:  "",
			Destination:   "tower",
			MissionLevel:  0,
			StoryProtocol: false,
			Completes:     false,
			RewardItems:   []uint16{},
			Global: ActivityGlobalDefinition{
				ActivityIndex:      1,
				ActivityIdentifier: "city_tower_default1",
				BubbleCount:        5,
				InitialInsertion:   24,
				InitialSpawnHash:   EmptyDefinitionHash,
				PrimaryChecksum:    0xdf967705,
				WorldChecksum:      0xdf967705,
				InitialVariables:   []ActivityVariable{activityBoolean(activityVariableAllowIdleControllers, true)},
			},
		},

		reefActivity: {
			Adapter: reefActivityAdapter(),
			Kind:    "reef", Catalog: "reef", WorldCatalog: "reef_world", Destination: "reef",
			PrimaryHostsPrivateAreas:   true,
			PrimaryHostsPrivateGlobals: true,
			StoryProtocol:              true,
			Global: ActivityGlobalDefinition{
				ActivityIndex: 39, ActivityIdentifier: "social_landing", BubbleCount: 2,
				InitialInsertion: 0, InitialSpawnHash: EmptyDefinitionHash,
				PrimaryChecksum: 0x14ad9cc0, WorldChecksum: 0x462d39c3,
				InitialVariables: []ActivityVariable{activityBoolean(activityVariableAllowIdleControllers, true)},
			},
		},

		guardianActivity: {
			Adapter:            guardianActivityAdapter(),
			RespawnRestriction: earthMoonRespawnRestriction("guardian-intro"),
			Kind:               "guardian-intro",
			Catalog:            "guardian",
			WorldCatalog:       "patrol_world",
			Destination:        "cosmodrome",
			MissionLevel:       1,
			StoryProtocol:      false,
			Completes:          true,
			RewardItems:        []uint16{0x8dbd},
			Global: func() ActivityGlobalDefinition {
				d := ActivityGlobalDefinition{
					ActivityIndex:      161,
					InitialLoad:        InitialActivityLoadCinematic,
					ActivityIdentifier: "act_cosmo_m0_highway",
					BubbleCount:        22,
					InitialInsertion:   113,
					InitialSpawnHash:   0xeaec2335,
					PrimaryChecksum:    0x8fe07299,
					WorldChecksum:      0xe354f1ea,
					ResolverControl:    1,
				}
				d.InitialVariables = append(missionObjectiveVariables(), activityBoolean(activityVariableAllowIdleControllers, true), activityReal(activityVariableCompleteTimer, 0), activityReal(0x91d94faa, 1.75), activityBoolean(0x65a69a6a, true))
				return d
			}(),
		},

		cityArrivalActivity: {
			RespawnRestriction: unrestrictedRespawnPolicy(),
			Kind:               "city-arrival",
			Catalog:            "city",
			WorldCatalog:       "city_world",
			Destination:        "tower",
			MissionLevel:       1,
			StoryProtocol:      false,
			Completes:          false,
			RewardItems:        []uint16{},
			Global: ActivityGlobalDefinition{
				ActivityIndex:      162,
				InitialLoad:        InitialActivityLoadCinematic,
				ActivityIdentifier: "cine_reveal",
				BubbleCount:        4,
				InitialInsertion:   25,
				InitialSpawnHash:   EmptyDefinitionHash,
				PrimaryChecksum:    0x14cda256,
				WorldChecksum:      0xd56dca6e,
				ResolverControl:    1,
				InitialVariables:   []ActivityVariable{activityByteArray(activityVariableObjectiveType, [16]int8{}), activityByteArray(activityVariableObjectiveParameter, [16]int8{}), activityReal(activityVariableCompleteTimer, 0), activityReal(activityVariablePostgameTimer, 0)},
			},
		},

		restorationActivity: {
			Adapter: restorationPresentationAdapter(), Checkpoints: legacyEarthCheckpointPolicy("restoration"),
			RespawnRestriction:         earthMoonRespawnRestriction("restoration"),
			PrimaryHostsPrivateGlobals: true,
			Kind:                       "restoration",
			Catalog:                    "restoration",
			WorldCatalog:               "patrol_world",
			Destination:                "cosmodrome",
			MissionLevel:               2,
			StoryProtocol:              true,
			Completes:                  true,
			RewardItems:                []uint16{0x80cf, 0x87e7},
			Global: ActivityGlobalDefinition{
				ActivityIndex:      163,
				ActivityIdentifier: "act_cosmo_m0_5_hangar",
				BubbleCount:        22,
				InitialInsertion:   56,
				InitialSpawnHash:   0x2ea8fb98,
				PrimaryChecksum:    0x31429b32,
				WorldChecksum:      0xe354f1ea,
				InitialVariables:   missionObjectiveVariables(),
			},
		},

		darkWithinActivity: {
			Adapter: darkWithinPresentationAdapter(), Checkpoints: legacyEarthCheckpointPolicy("dark-within"),
			RespawnRestriction:         earthMoonRespawnRestriction("dark-within"),
			PrimaryHostsPrivateGlobals: true,
			Kind:                       "dark-within",
			Catalog:                    "dark-within",
			WorldCatalog:               "patrol_world",
			Destination:                "cosmodrome",
			MissionLevel:               3,
			StoryProtocol:              true,
			Completes:                  true,
			RewardItems:                []uint16{0x87ee, 0x80e5},
			Global: ActivityGlobalDefinition{
				ActivityIndex:      165,
				ActivityIdentifier: "act_cosmo_m1_dome_a",
				BubbleCount:        22,
				InitialInsertion:   56,
				InitialSpawnHash:   0xae62b01b,
				PrimaryChecksum:    0x42fe77a5,
				WorldChecksum:      0xe354f1ea,
				InitialVariables:   missionObjectiveVariables(),
			},
		},

		warmindActivity: {
			Adapter: warmindPresentationAdapter(), Checkpoints: legacyEarthCheckpointPolicy("warmind"),
			RespawnRestriction:         earthMoonRespawnRestriction("warmind"),
			PrimaryHostsPrivateGlobals: true,
			Kind:                       "warmind",
			Catalog:                    "warmind",
			WorldCatalog:               "patrol_world",
			Destination:                "cosmodrome",
			MissionLevel:               4,
			StoryProtocol:              true,
			Completes:                  true,
			RewardItems:                []uint16{0x80e2, 0x87ea},
			Global: ActivityGlobalDefinition{
				ActivityIndex:      167,
				ActivityIdentifier: "act_cosmo_m2_dome_c",
				BubbleCount:        22,
				InitialInsertion:   56,
				InitialSpawnHash:   0xae62b01b,
				PrimaryChecksum:    0xc7a70681,
				WorldChecksum:      0xe354f1ea,
				InitialVariables:   missionObjectiveVariables(),
			},
		},

		cosmodromePatrolActivity: {
			PrimaryHostsPrivateGlobals: true,
			Kind:                       "cosmodrome-patrol",
			PatrolController: &patrolControllerDefinition{
				Registry: "0ec11855", Name: "cosmo_patrol_controller",
			},
			Catalog:       "patrol",
			WorldCatalog:  "patrol_world",
			Destination:   "cosmodrome",
			MissionLevel:  4,
			StoryProtocol: true,
			Completes:     false,
			RewardItems:   []uint16{},
			Global: func() ActivityGlobalDefinition {
				d := ActivityGlobalDefinition{
					ActivityIndex:      90,
					ActivityIdentifier: "patrol_deltas_com01",
					BubbleCount:        22,
					InitialInsertion:   56,
					InitialSpawnHash:   EmptyDefinitionHash,
					PrimaryChecksum:    0x6a556a7f,
					WorldChecksum:      0xe354f1ea,
				}
				d.InitialVariables = patrolInitialVariables()
				return d
			}(),
		},

		moonPatrolActivity: {
			Kind:         "moon-patrol",
			Catalog:      "moon-patrol",
			WorldCatalog: "moon_world",
			Destination:  "moon",
			PatrolController: &patrolControllerDefinition{
				Registry: "349cdad1",
				Name:     "moon_patrol_controller",
			},
			MissionLevel:  8,
			StoryProtocol: true,
			Global: ActivityGlobalDefinition{
				ActivityIndex:      93,
				ActivityIdentifier: "patrol_accel_com01",
				BubbleCount:        15,
				DisabledBubbles:    []int{0, 4},
				InitialInsertion:   8,
				InitialSpawnHash:   EmptyDefinitionHash,
				PrimaryChecksum:    0xbcddf0c2,
				WorldChecksum:      0x4776b394,
				InitialVariables:   patrolInitialVariables(),
			},
		},
		venusPatrolActivity: {
			Kind:         "venus-patrol",
			Catalog:      "venus-patrol",
			WorldCatalog: "venus_world",
			Destination:  "venus",
			PatrolController: &patrolControllerDefinition{
				Registry: "7cf2807b",
				Name:     "venus_patrol_controller",
			},
			MissionLevel:  11,
			StoryProtocol: true,
			Global: ActivityGlobalDefinition{
				ActivityIndex:      94,
				ActivityIdentifier: "patrol_shat_com01",
				BubbleCount:        29,
				DisabledBubbles:    []int{14, 19},
				InitialInsertion:   160,
				InitialSpawnHash:   EmptyDefinitionHash,
				PrimaryChecksum:    0xe7922b29,
				WorldChecksum:      0xe24950ec,
				InitialVariables:   patrolInitialVariables(),
			},
		},
		marsPatrolActivity: {
			Kind:         "mars-patrol",
			Catalog:      "mars-patrol",
			WorldCatalog: "mars_world",
			Destination:  "mars",
			PatrolController: &patrolControllerDefinition{
				Registry: "ed129a7d",
				Name:     "mars_patrol_controller",
			},
			MissionLevel:  17,
			StoryProtocol: true,
			Global: ActivityGlobalDefinition{
				ActivityIndex:      92,
				ActivityIdentifier: "patrol_plains_com01",
				BubbleCount:        29,
				InitialInsertion:   144,
				InitialSpawnHash:   EmptyDefinitionHash,
				PrimaryChecksum:    0x3997675b,
				WorldChecksum:      0x325c4bed,
				InitialVariables:   patrolInitialVariables(),
			},
		},

		devilsLairActivity: {
			RespawnRestriction: devilsLairRespawnRestrictionPolicy(),
			Adapter:            devilsLairActivityAdapter(), EntryUnknown48: strikeEntryUnknown48,
			Checkpoints: &missionCheckpointPolicy{
				Roster: checkpointMatchmakingRoster, RetryType: "strike.checkpoint.retry",
				Countdown: game.DevilsLairSoloWipeCountdown,
				Generate:  devilsCheckpointCompleteScene, Reset: (*selectedAccountCore).resetDevilsLairScene,
				Scenes: map[string]checkpointEncounter{
					"refinery": {Scene: devilsSceneIdentities["refinery"].checkpointScene(), Phases: []string{"barrier", "refinery_wave_1", "refinery_wave_2", "refinery_wave_3"}},
					"blast":    {Scene: devilsSceneIdentities["blast"].checkpointScene(), Phases: []string{"walker"}},
					"lair":     {Scene: devilsSceneIdentities["lair"].checkpointScene(), Phases: []string{"sepiks_guards", "sepiks"}},
				},
			},
			Kind:          "devils-lair",
			Catalog:       "devils-lair",
			WorldCatalog:  "patrol_world",
			Destination:   "cosmodrome",
			MissionLevel:  8,
			StoryProtocol: true,
			Completes:     true,
			RewardItems:   []uint16{},
			Global: ActivityGlobalDefinition{
				ActivityIndex:      299,
				ActivityIdentifier: "cosmo_portal_1",
				BubbleCount:        22,
				InitialInsertion:   160,
				InitialSpawnHash:   0x70808b57,
				PrimaryChecksum:    0x7bafa9d6,
				WorldChecksum:      0xe354f1ea,
				InitialVariables:   []ActivityVariable{activityBoolean(activityVariableFirstPlay, true), activityByteArray(activityVariableObjectiveType, [16]int8{1, 3, 1, 3, 1, 2}), activityByteArray(activityVariableObjectiveParameter, [16]int8{20, 1, 20, 1, 20, 1}), activityReal(0x11fec628, 30)},
			},
		},
	}
}

func activityDefinitionByKind(kind string) (activityDefinition, bool) {
	_, definition, found := activityCatalogEntryByKind(kind)
	return definition, found
}
