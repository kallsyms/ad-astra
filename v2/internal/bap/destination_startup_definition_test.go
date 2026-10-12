package bap

import (
	"reflect"
	"testing"
)

func moonStartupDefinitionForTest() destinationStartupDefinition {
	return destinationStartupDefinition{
		CinematicRegistry: 0x7029bd3d, CinematicName: "phase_intro_cin.pf_cine_109_mnr._cinematic",
		ObjectiveRegistry: 0x7029bd3d, ObjectiveName: "phase_1_accelerator.pf_gen_obj_explore._player_objective",
		Playable:           WorldLoadReference{Unknown00: 1, Index: 8, Hash: EmptyDefinitionHash},
		InitialPhaseHash:   authoredNameHash("phase_intro_cin"),
		PlayablePhaseIndex: 1, PlayablePhaseHash: authoredNameHash("phase_1_accelerator"),
	}
}

func TestConfiguredDestinationStartupMatchesLegacyMoonRecords(t *testing.T) {
	definition := activityDefinitions[moonDarkBeyondActivity]
	core := &selectedAccountCore{Role: SelectedAccountPrimaryStream, Catalog: "moon", Definition: definition.Global}
	// Force the legacy branch even after central registration opts Moon into
	// the same named profile. This remains an independent byte comparison.
	legacyDefinition := definition
	legacyDefinition.Mission = nil
	activityDefinitions[moonDarkBeyondActivity] = legacyDefinition
	legacy, err := newDestinationStartup(core)
	activityDefinitions[moonDarkBeyondActivity] = definition
	if err != nil {
		t.Fatal(err)
	}
	configured, err := newConfiguredDestinationStartup(core, moonStartupDefinitionForTest())
	if err != nil {
		t.Fatal(err)
	}
	for _, reset := range []bool{false, true} {
		want, err := legacy.records(reset)
		if err != nil {
			t.Fatal(err)
		}
		got, err := configured.records(reset)
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Fatalf("configured startup changed legacy records, reset=%v: %v", reset, err)
		}
	}
	core.Startup = legacy
	core.activateDestinationObjective()
	core.Startup = configured
	core.activateDestinationObjective()
	if !reflect.DeepEqual(configured.Lifetime, legacy.Lifetime) || !reflect.DeepEqual(configured.Objective, legacy.Objective) {
		t.Fatal("configured playable activation differs from legacy Moon policy")
	}
}

func TestConfiguredDestinationStartupOptInUsesNormalHandshake(t *testing.T) {
	t.Chdir(t.TempDir())
	old := activityDefinitions[moonDarkBeyondActivity]
	// This isolates the startup profile on the explicit survey definition. A
	// registered story adapter also needs its full mission service, which is
	// covered by the captured cinematic-to-story integration tests.
	definition := builtinActivityDefinitions()[moonDarkBeyondActivity]
	adapter := &missionAdapter{Startup: resourcePointer(moonStartupDefinitionForTest())}
	definition.Mission = adapter
	activityDefinitions[moonDarkBeyondActivity] = definition
	t.Cleanup(func() { activityDefinitions[moonDarkBeyondActivity] = old })
	session, request, ctx := startupSession(t, moonDarkBeyondActivity, 0x2000000123456789)
	attachStartupPublisherForTest(session)
	startup := session.selectedCore.Startup
	if startup == nil || startup.definition == nil || startup.Complete || startup.Cinematic.Phase != CinematicIdle {
		t.Fatal("opt-in startup bypassed initial pending cinematic")
	}
	startupPlayer(t, session, request, 1, true, true)
	if startup.Cinematic.Phase != CinematicIdle {
		t.Fatal("player readiness bypassed committed initial load")
	}
	initial := session.selectedCore.Load.Goal
	startupLoad(t, session, request, ctx, 3, initial)
	startupLoad(t, session, request, ctx, 0, initial)
	startupPlayer(t, session, request, 2, true, true)
	if startup.Cinematic.Phase != CinematicPlaying || startup.Complete {
		t.Fatal("opt-in did not start the authored intro through normal feedback")
	}
	if _, err := session.destinationCoreIncident(cinematicRequest(t, request, IncidentCinematicRetired, 3,
		0x2000000123456789, *startup.CinematicKey)); err != nil {
		t.Fatal(err)
	}
	if startup.Complete || startup.PlayableRequested {
		t.Fatal("unpublished retirement bypassed the playable-load receipt")
	}
}

func TestConfiguredDestinationStartupRejectsUnresolvedMetadata(t *testing.T) {
	definition := activityDefinitions[moonDarkBeyondActivity]
	for _, mutate := range []func(*destinationStartupDefinition){
		func(d *destinationStartupDefinition) { d.ObjectiveName = "" },
		func(d *destinationStartupDefinition) { d.NoObjective = true },
		func(d *destinationStartupDefinition) { d.CinematicName = "not_an_authored_movie" },
		func(d *destinationStartupDefinition) { d.Playable.Index = 32767 },
		func(d *destinationStartupDefinition) { d.Playable.Unknown00 = 0 },
	} {
		profile := moonStartupDefinitionForTest()
		mutate(&profile)
		core := &selectedAccountCore{Role: SelectedAccountPrimaryStream, Catalog: "moon", Definition: definition.Global}
		if _, err := newConfiguredDestinationStartup(core, profile); err == nil || len(core.MissionAuthority) != 0 {
			t.Fatal("unresolved startup metadata changed authority")
		}
	}
	profile := moonStartupDefinitionForTest()
	profile.NoObjective, profile.ObjectiveRegistry, profile.ObjectiveName = true, 0, ""
	core := &selectedAccountCore{Role: SelectedAccountPrimaryStream, Catalog: "moon", Definition: definition.Global}
	startup, err := newConfiguredDestinationStartup(core, profile)
	if err != nil {
		t.Fatal(err)
	}
	core.Startup = startup
	core.activateDestinationObjective()
	if !startup.Complete || startup.Objective != nil {
		t.Fatal("explicit objective opt-out synthesized a HUD objective")
	}
}

func TestConfiguredDestinationStartupRejectsSocialAdmissionLayout(t *testing.T) {
	core := &selectedAccountCore{Role: SelectedAccountPrimaryStream, Catalog: "tower",
		Definition: ActivityGlobalDefinition{InitialInsertion: 0}}
	profile := destinationStartupDefinition{
		NoObjective: true, Playable: WorldLoadReference{Unknown00: 1, Index: 0, Hash: EmptyDefinitionHash},
	}
	if _, err := newConfiguredDestinationStartup(core, profile); err == nil || len(core.MissionAuthority) != 0 {
		t.Fatal("startup accepted an unsupported common lifetime/player layout")
	}
}
