package bap

import (
	"strings"
	"testing"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func installOrbisRegistryTestDefinition(t *testing.T) DirectorSelection {
	t.Helper()
	selection := DirectorSelection{ActivityHash: 355605844, ActivityType: directorActivityTypePatrol}
	old, existed := activityDefinitions[selection]
	activityDefinitions[selection] = activityDefinition{
		Build: bapwire.ClientBuildOrbis56578, Kind: "orbis-registry-fixture",
		Global: ActivityGlobalDefinition{ActivityIndex: 424},
	}
	t.Cleanup(func() {
		if existed {
			activityDefinitions[selection] = old
		} else {
			delete(activityDefinitions, selection)
		}
	})
	return selection
}

func TestOrbisOnlyActivityCannotEnterPS3ServingPaths(t *testing.T) {
	selection := installOrbisRegistryTestDefinition(t)
	session := &Session{}
	for name, run := range map[string]func() error{
		"selection": func() error { return session.publishResourceSelection(t.Context(), selection) },
		"runtime":   func() error { return session.selectMissionInstance(t.Context(), true, 1, selection) },
		"index": func() error {
			_, err := session.clientActivityIndex(selection, 424)
			return err
		},
		"admission": func() error {
			_, err := session.admitSelectedAccountCore(t.Context(), SelectedAccountRequest{}, selection)
			return err
		},
	} {
		t.Run(name, func(t *testing.T) {
			if err := run(); err == nil || !strings.Contains(err.Error(), "requires client build") {
				t.Fatalf("Orbis-only selection entered PS3 %s: %v", name, err)
			}
		})
	}
	if session.activity != nil || session.selectedCoreOwned || session.resourceActivity.Selection != (DirectorSelection{}) {
		t.Fatal("rejected build changed activity state")
	}
}

func TestOrbisActivityIndicesKeepExistingPublicIdentities(t *testing.T) {
	selection := installOrbisRegistryTestDefinition(t)
	ps3 := &Session{}
	orbis := &Session{server: &Server{clientBuild: bapwire.ClientBuildOrbis56578}}
	for _, test := range []struct {
		session   *Session
		selection DirectorSelection
		legacy    int16
		want      int16
	}{
		{ps3, guardianActivity, 161, 161},
		{orbis, guardianActivity, 161, 164},
		{orbis, selection, -1, 424},
	} {
		index, err := test.session.clientActivityIndex(test.selection, test.legacy)
		if err != nil || index != test.want {
			t.Fatalf("selection %+v resolved to %d, want %d: %v", test.selection, index, test.want, err)
		}
	}
	unknown := DirectorSelection{ActivityHash: 0x10203040, ActivityType: directorActivityTypeStory}
	if _, err := orbis.clientActivityIndex(unknown, 161); err == nil {
		t.Fatal("unknown activity inherited a legacy index")
	}
	if _, err := activityDefinitionForBuild(guardianActivity, "unknown-build"); err == nil {
		t.Fatal("unknown build inherited PS3 policy")
	}
}

func TestOrbisScenarioUsesSymbolInsteadOfDestinationLabel(t *testing.T) {
	// 8108e004 is moon_raid_1:scenario_client in the installed package,
	// while its raw resource's name is moon_hive_raid1.
	for _, test := range []struct {
		selection DirectorSelection
		private   uint32
		public    uint32
		count     int32
	}{
		{crotasEndActivity, 0x334523bb, 0x8a286828, 15},
		{guardianActivity, 0x8fe07299, 0xe354f1ea, 22},
		{devilsLairActivity, 0x7bafa9d6, 0xe354f1ea, 22},
	} {
		scenario, err := orbisScenarioForActivity(activityDefinitions[test.selection])
		if err != nil || scenario.PrivateChecksum != test.private || scenario.PublicChecksum != test.public || scenario.BubbleCount != test.count {
			t.Fatalf("installed scenario for %+v: %+v (%v)", test.selection, scenario, err)
		}
	}
	if _, err := orbisScenarioForActivity(activityDefinition{Scenario: "moon_hive_raid1"}); err == nil {
		t.Fatal("destination label accepted as scenario symbol")
	}
	definition := activityDefinition{Scenario: "moon_raid_1", Global: ActivityGlobalDefinition{ActivityIdentifier: "destination-label"}}
	if _, err := orbisScenarioForActivity(definition); err != nil {
		t.Fatal(err)
	}
}

func TestOrbisRegistrationRejectsUnconnectedDefinitions(t *testing.T) {
	selection := DirectorSelection{ActivityHash: 355605844, ActivityType: directorActivityTypePatrol}
	for _, test := range []struct {
		name       string
		definition activityDefinition
	}{
		{"legacy-build", activityDefinition{Global: ActivityGlobalDefinition{ActivityIndex: 424}}},
		{"wrong-index", activityDefinition{Build: bapwire.ClientBuildOrbis56578, Global: ActivityGlobalDefinition{ActivityIndex: 161}}},
		{"catalog-only", activityDefinition{
			Build: bapwire.ClientBuildOrbis56578, Kind: "roi-fixture", Scenario: "plaguelands_patrol",
			Catalog: "orbis56578_roi_fixture", Global: ActivityGlobalDefinition{ActivityIndex: 424},
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			registry := make(map[DirectorSelection]activityDefinition)
			if err := registerOrbisActivityDefinitions(registry, map[DirectorSelection]activityDefinition{selection: test.definition}); err == nil {
				t.Fatal("unconnected definition was registered")
			}
			if len(registry) != 0 {
				t.Fatal("failed registration changed the registry")
			}
		})
	}
	registry := map[DirectorSelection]activityDefinition{guardianActivity: activityDefinitions[guardianActivity]}
	if err := registerOrbisActivityDefinitions(registry, map[DirectorSelection]activityDefinition{guardianActivity: {}}); err == nil {
		t.Fatal("Orbis registration replaced a shared activity")
	}
}

func TestRegisteredOrbisActivitiesReachGameRuntime(t *testing.T) {
	count := 0
	for selection, definition := range activityDefinitions {
		if definition.Build != bapwire.ClientBuildOrbis56578 {
			continue
		}
		count++
		if err := validateOrbisActivityDefinition(selection, definition); err != nil {
			t.Fatal(err)
		}
		if definition.isSocialDestination() {
			store, account, character := newQuestMutationTestStore(t, t.Context())
			owner := account.ID + "/" + character.ID
			if err := game.CreateUnscriptedActivityWithHash(t.Context(), "registered-orbis-social", owner, definition.Kind, selection.ActivityHash, store); err != nil {
				t.Fatal(err)
			}
			continue
		}
		mission, ok := definition.gameDefinition()
		if !ok {
			t.Fatalf("registered activity %+v has no game definition", selection)
		}
		instance, err := game.OpenDefinition(t.Context(), "registered-orbis-test", "owner", mission, nil)
		if err != nil {
			t.Fatal(err)
		}
		if err := instance.Dispatch(t.Context(), game.Event{ID: "created", Type: "activity.created"}); err != nil {
			t.Fatal(err)
		}
		if instance.Snapshot().Activity != definition.Kind {
			t.Fatalf("registered activity %+v opened the wrong game runtime", selection)
		}
	}
	if count == 0 {
		t.Skip("no Orbis-only gameplay adapters registered")
	}
}
