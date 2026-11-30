package bap

import "testing"

func TestNexusStartupAndSceneRefreshPreserveLifetime(t *testing.T) {
	t.Parallel()
	initial, err := destinationPackageScene("nexus", 120)
	if err != nil {
		t.Fatal(err)
	}
	layout, err := destinationAdmissionLayout(initial)
	if err != nil {
		t.Fatal(err)
	}
	core := &selectedAccountCore{Catalog: "nexus", Role: SelectedAccountPrimaryStream,
		Selection: installedStrikeActivities[306].Selection, Admission: &layout}
	if err := core.initializeStoryScene(initial); err != nil {
		t.Fatal(err)
	}
	activity := &activityInstance{sockets: [4]*Session{{selectedCore: core}}}
	commands, err := activity.authoredStrikePlayingCommands()
	if err != nil {
		t.Fatal(err)
	}
	missionPolicyRecords(t, core, commands)
	key := core.lifetimeSensorKey()
	if life := core.MissionAuthority[key].(ActivityLifetimeState); life.Phase != ActivityLifetimePlaying {
		t.Fatal("combined ready/started handshake did not reach playing")
	}
	progress := nexusLifetime(3)
	core.MissionAuthority[key] = progress
	for _, index := range []int32{56, 216, 120} {
		scene, err := destinationPackageScene("nexus", index)
		if err != nil {
			t.Fatal(err)
		}
		if err := core.initializeStoryScene(scene); err != nil {
			t.Fatal(err)
		}
		if got := core.MissionAuthority[key].(ActivityLifetimeState); got.PhaseIndex != progress.PhaseIndex || got.Phase != progress.Phase {
			t.Fatal("scene refresh reset earned mission progress")
		}
	}
}

func TestNexusPopulationResolvesAuthoredControllers(t *testing.T) {
	t.Parallel()
	if _, err := nexusSpec().resolve(); err != nil {
		t.Fatal(err)
	}
	for _, effect := range []string{"nexus_engineering", "nexus_servitors_2", "nexus_engineering_clear", "nexus_dig_site", "nexus_guards", "nexus_boss", "nexus_enforcer", "nexus_adds_1", "nexus_adds_2", "nexus_finished"} {
		commands, err := nexusPopulation(effect)
		if err != nil {
			t.Fatalf("%s: %v", effect, err)
		}
		for _, command := range commands {
			if _, err := command.sensorKey("nexus"); err != nil {
				t.Fatalf("%s: %v", effect, err)
			}
			if command.State != nil {
				if _, err := command.State.record(false); err != nil {
					t.Fatalf("%s: %v", effect, err)
				}
			}
		}
		if effect == "nexus_boss" {
			if len(commands) != 2 || commands[0].State.(SquadSensorState).DesiredMemberCounts == nil ||
				(*commands[0].State.(SquadSensorState).DesiredMemberCounts)[0] != 0 || !commands[1].State.(ActorSensorState).Enabled {
				t.Fatal("Sekrion must have one fixed actor and no duplicate dynamic squad demand")
			}
		}
	}
}
