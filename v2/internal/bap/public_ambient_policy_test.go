package bap

import (
	"reflect"
	"testing"
)

func TestPublicAmbientDefaultBudgetCoversReviewedDestinations(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		catalog string
		index   int32
		want    int
	}{
		{"moon_world", 16, 4},
		{"mars_world", 112, 5},
		{"venus_world", 120, 5},
		{"dreadnaught_world", 152, 10},
	} {
		t.Run(test.catalog, func(t *testing.T) {
			scene, err := destinationPackageScene(test.catalog, test.index)
			if err != nil {
				t.Fatal(err)
			}
			core := &selectedAccountCore{Catalog: test.catalog, Role: SelectedAccountCurrentWorldStream, PublicWorld: &publicWorldState{}}
			for _, budget := range []int{0, 1, 16} {
				state, err := core.newPublicScene(scene, 1, budget)
				if err != nil {
					t.Fatal(err)
				}
				total := 0
				for _, authority := range state.Authority {
					if squad, ok := authority.(SquadSensorState); ok && squad.DesiredMemberCounts != nil {
						for _, count := range *squad.DesiredMemberCounts {
							total += int(count)
						}
					}
				}
				if total != min(test.want, budget) {
					t.Fatalf("budget%d: ordinary source categories want%d, got%d", budget, min(test.want, budget), total)
				}
			}
		})
	}
}

func TestPublicAmbientExcludesAlternativeAndEventControllers(t *testing.T) {
	t.Parallel()
	catalogs, err := publicEncounterCatalogs()
	if err != nil {
		t.Fatal(err)
	}
	wanted := map[string]bool{
		"sp_dropship_lz_west._dropship_squad":          false,
		"bl_strike2_garage_blight_left.sq_taken[0]":    false,
		"pf_quest_house_of_wolves.sq_inf_reinforce[0]": false,
		"taken_invasion_party[0].lieutenant_squad":     false,
		"pf_event_patrol[0].sq_boss":                   false,
		"sp_pow_hi_hill_a._squad[0]":                   false,
		"sp_enc_ca_strike._squad[0]":                   false,
		"sp_enc_hi_guard_a._squad[0]":                  false,
	}
	for _, catalog := range []string{"mars_world", "dreadnaught_world"} {
		for _, authored := range catalogs[catalog] {
			scene, err := destinationPackageScene(catalog, authored.MapBubble*8+authored.StateIndex)
			if err != nil {
				t.Fatal(err)
			}
			core := &selectedAccountCore{Catalog: catalog, Role: SelectedAccountCurrentWorldStream, PublicWorld: &publicWorldState{}}
			state, err := core.newPublicScene(scene, 1, 256)
			if err != nil {
				t.Fatal(err)
			}
			for _, squad := range authored.Squads {
				if catalog == "dreadnaught_world" && ambientSquadName(squad.Name) {
					t.Fatal("new Dreadnaught catalog unexpectedly entered legacy prefix eligibility", squad.Name)
				}
				if _, negative := wanted[squad.Name]; !negative {
					continue
				}
				wanted[squad.Name] = true
				definition, err := scene.sensorNamed(squad.Key, squad.Name, 1)
				if err != nil {
					t.Fatal(err)
				}
				key, _ := definition.sensorKey()
				if _, present := state.Squads[key]; present {
					t.Fatal("excluded controller received ambient lifetime/demand", squad.Name)
				}
			}
		}
	}
	for name, checked := range wanted {
		if !checked {
			t.Fatal("negative control did not run", name)
		}
	}
}

func TestPublicAmbientRejectsChangedRoutingAndCandidateSet(t *testing.T) {
	t.Parallel()
	catalogs, err := publicEncounterCatalogs()
	if err != nil {
		t.Fatal(err)
	}
	scene, err := destinationPackageScene("mars_world", 112)
	if err != nil {
		t.Fatal(err)
	}
	var squad publicSquadDefinition
	for _, authored := range catalogs["mars_world"] {
		for _, candidate := range authored.Squads {
			if authored.MapBubble == 14 && candidate.Name == "sp_simple_garage_int._squad[0]" {
				squad = candidate
			}
		}
	}
	if squad.Name == "" {
		t.Fatal("missing independent garage control")
	}
	policy, err := reviewedPublicAmbientPolicy("mars_world", scene, squad)
	if err != nil || policy == nil {
		t.Fatal("ordinary control", err)
	}
	for _, mutate := range []func(*publicSquadDefinition){
		func(q *publicSquadDefinition) { q.Name = "sp_simple_fixture._squad[0]" },
		func(q *publicSquadDefinition) { q.DefinitionSHA256 = "changed" },
		func(q *publicSquadDefinition) {
			q.AIObjective.Policies = append(q.AIObjective.Policies, q.AIObjective.Policies[0])
		},
		func(q *publicSquadDefinition) { q.Members[0].Alternatives[0] = nil },
	} {
		changed := squad
		objective := *squad.AIObjective
		objective.Policies = append([]publicAIPolicyDefinition(nil), objective.Policies...)
		changed.AIObjective = &objective
		changed.Members = append([]publicSquadMember(nil), squad.Members...)
		mutate(&changed)
		if _, err := reviewedPublicAmbientPolicy("mars_world", scene, changed); err == nil {
			t.Fatal("changed source silently retained eligibility")
		}
	}
	foreign := squad
	foreign.Index++
	if policy, err := reviewedPublicAmbientPolicy("mars_world", scene, foreign); err != nil || policy != nil {
		t.Fatal("unreviewed similar controller inherited eligibility", err)
	}
}

func TestPublicAmbientSharedWorldRetainsSingleGenerationAndClear(t *testing.T) {
	t.Parallel()
	g, _, host, guest := sharedMissionWorldForTest(t)
	world := &publicWorldState{Group: g, Seed: 1, PopulationBudget: 16, Scenes: make(map[int32]*publicSceneState), Owners: make(map[int32]publicSceneOwner)}
	scene, err := destinationPackageScene("mars_world", 112)
	if err != nil {
		t.Fatal(err)
	}
	for _, stream := range []*Session{host, guest} {
		stream.selectedCore.Catalog = "mars_world"
		stream.selectedCore.PublicWorld = world
		if err := stream.claimPublicScene(stream.selectedCore, 112); err != nil {
			t.Fatal(err)
		}
		if err := stream.selectedCore.initializePublicWorldScene(scene); err != nil {
			t.Fatal(err)
		}
	}
	key := StorySensorKey{0x77e0c26a, 1, 36}
	original := world.Scenes[112].Authority[key].(SquadSensorState)
	if !reflect.DeepEqual(original, guest.selectedCore.MissionAuthority[key]) || world.Owners[112].session != host {
		t.Fatal("shared admission duplicated population or stole owner")
	}
	positive := StorySenseRecord{Sensor: key, NativeFields: map[int]uint64{3: 3}}
	zero := StorySenseRecord{Sensor: key, NativeFields: map[int]uint64{3: 0}}
	guest.selectedCore.observePublicPopulation(guest, 112, positive)
	guest.selectedCore.observePublicPopulation(guest, 112, zero)
	if world.Scenes[112].Squads[key].Cleared {
		t.Fatal("nonowner cleared shared ambient population")
	}
	host.selectedCore.observePublicPopulation(host, 112, positive)
	host.selectedCore.observePublicPopulation(host, 112, zero)
	if err := guest.selectedCore.initializePublicWorldScene(scene); err != nil {
		t.Fatal(err)
	}
	cleared := guest.selectedCore.MissionAuthority[key].(SquadSensorState)
	if *cleared.Generation != *original.Generation || *cleared.SpawnSeed != *original.SpawnSeed || !world.Scenes[112].Squads[key].Cleared {
		t.Fatal("guest refresh restarted cleared shared generation")
	}
	for _, count := range *cleared.DesiredMemberCounts {
		if count != 0 {
			t.Fatal("guest refresh resurrected ambient demand")
		}
	}
}
