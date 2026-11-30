package bap

import "testing"

func TestAuthoredStrikeWorldSourceAndReporterRequireSelectedMission(t *testing.T) {
	t.Parallel()
	full := lastArraySpec()
	for _, path := range []struct {
		name string
		keep func(authoredStrikeBinding) bool
	}{
		{"source_owner", func(binding authoredStrikeBinding) bool { return binding.sourceRole() == 2 }},
		{"incident_reporter", func(binding authoredStrikeBinding) bool { return binding.ReportRole == 2 }},
	} {
		t.Run(path.name, func(t *testing.T) {
			// Retain the actual declared bindings for one callback branch.
			// No selection, world authority or reporter binding is invented.
			spec := full
			spec.Scenes = make([]authoredStrikeScene, 0, len(full.Scenes))
			bindings := 0
			for _, source := range full.Scenes {
				scene := source
				scene.Bindings = nil
				for _, binding := range source.Bindings {
					if path.keep(binding) {
						scene.Bindings = append(scene.Bindings, binding)
						bindings++
					}
				}
				spec.Scenes = append(spec.Scenes, scene)
			}
			if bindings == 0 {
				t.Fatal("normal169 no longer declares this world callback path")
			}
			adapter := spec.adapter()
			for _, trial := range []struct {
				name      string
				selection DirectorSelection
				catalog   string
				role      SelectedAccountStreamRole
				want      int
			}{
				{"normal169", lastArraySelection, "patrol_world", SelectedAccountCurrentWorldStream, 2},
				{"missing_selection", DirectorSelection{}, "patrol_world", SelectedAccountCurrentWorldStream, 0},
				{"foreign_legacy_mission", restorationActivity, "patrol_world", SelectedAccountCurrentWorldStream, 0},
				{"foreign_registered_mission", fistOfCrotaSelection, "patrol_world", SelectedAccountCurrentWorldStream, 0},
				{"foreign_current_catalog", lastArraySelection, "venus_world", SelectedAccountCurrentWorldStream, 0},
				{"missing_current_catalog", lastArraySelection, "", SelectedAccountCurrentWorldStream, 0},
				{"primary_stream", lastArraySelection, "patrol_world", SelectedAccountPrimaryStream, 0},
				{"target_world_stream", lastArraySelection, "patrol_world", SelectedAccountTargetWorldStream, 0},
			} {
				t.Run(trial.name, func(t *testing.T) {
					core := &selectedAccountCore{Selection: trial.selection, Catalog: trial.catalog, Role: trial.role}
					if actual := adapter.WorldSceneRole(core, 0); actual != trial.want {
						t.Fatalf("world callback role %d, want %d", actual, trial.want)
					}
				})
			}
		})
	}
}
