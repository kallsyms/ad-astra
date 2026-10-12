package bap

import "testing"

func TestPublicWorldAuthoredRoutingInitializesEveryWorldScene(t *testing.T) {
	catalogs, err := publicEncounterCatalogs()
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range publicEncounterCatalogNames {
		for _, authored := range catalogs[name] {
			scene, err := destinationPackageScene(name, authored.MapBubble*8+authored.StateIndex)
			if err != nil {
				t.Fatal(err)
			}
			core := &selectedAccountCore{
				Catalog: name, Role: SelectedAccountCurrentWorldStream,
				PublicWorld: &publicWorldState{},
			}
			if _, err := core.newPublicScene(scene, 1, 16); err != nil {
				t.Fatalf("%s map%d state%d: %v", name, authored.MapBubble, authored.StateIndex, err)
			}
		}
	}
}

// The package has a selector for the Pike objective but no policy rows. Native
// 0020b7a4 skips list removal for attachment -1; row0 instead enters the dummy
// list self-cycle recorded in the independent native trial witness.
func TestPublicWorldZeroPolicyObjectiveStaysDetached(t *testing.T) {
	scene, err := destinationPackageScene("patrol_world", 88)
	if err != nil {
		t.Fatal(err)
	}
	for _, budget := range []int{0, 256} {
		core := &selectedAccountCore{
			Catalog: "patrol_world", Role: SelectedAccountCurrentWorldStream,
			PublicWorld: &publicWorldState{},
		}
		state, err := core.newPublicScene(scene, 1, budget)
		if err != nil {
			t.Fatal(err)
		}
		key := StorySensorKey{0x96268dc5, 1, 23}
		objective := StorySensorKey{0x96268dc5, 3, 24}
		command := state.Authority[key].(SquadSensorState)
		if command.ObjectiveAttachment == nil || *command.ObjectiveAttachment != -1 {
			t.Fatalf("budget%d: zero-policy objective attached to %v", budget, command.ObjectiveAttachment)
		}
		if command.AIObjective == nil || *command.AIObjective != (SensorReference{objective.Key, 3, int16(objective.Index)}) {
			t.Fatal("detachment lost the authored objective reference")
		}
		if command.DesiredMemberCounts == nil || len(*command.DesiredMemberCounts) != 1 {
			t.Fatal("detachment lost Pike member demand")
		}
		want := int16(0)
		if budget > 0 {
			want = 1
		}
		if (*command.DesiredMemberCounts)[0] != want {
			t.Fatalf("budget%d: changed member demand", budget)
		}
		if _, reset := state.Initial[objective]; reset {
			t.Fatal("zero-policy objective received a nonexistent policy reset")
		}
	}
}

func TestPublicWorldRoutingUsesPolicyRowRatherThanSelector(t *testing.T) {
	scene, err := destinationPackageScene("patrol_world", 88)
	if err != nil {
		t.Fatal(err)
	}
	core := &selectedAccountCore{
		Catalog: "patrol_world", Role: SelectedAccountCurrentWorldStream,
		PublicWorld: &publicWorldState{},
	}
	state, err := core.newPublicScene(scene, 1, 256)
	if err != nil {
		t.Fatal(err)
	}
	// The independent package row0 selects selector2. The authority routes to
	// policy row0, never to selector2, and resets that same row's revision.
	squad := state.Authority[StorySensorKey{0x96268dc5, 1, 14}].(SquadSensorState)
	if squad.ObjectiveAttachment == nil || *squad.ObjectiveAttachment != 0 {
		t.Fatal("valid first authored row was not preserved")
	}
	initial := state.Initial[StorySensorKey{0x96268dc5, 3, 16}].AIObjective
	if initial == nil || initial.PolicyRevisions[0] == nil || *initial.PolicyRevisions[0] != 1 ||
		initial.PolicyRevisions[2] == nil || *initial.PolicyRevisions[2] != 0 {
		t.Fatal("policy reset followed the selector instead of its row")
	}
}

func TestPublicWorldRoutingRejectsForeignOrMalformedPolicies(t *testing.T) {
	objective := SensorInitialDefinition{Key: "12345678", Index: 9, Name: "amb_smpl_fixture._objective"}
	valid := publicAIObjectiveDefinition{
		Key: objective.Key, Index: objective.Index, Name: objective.Name,
		Selectors: []string{"aaaaaaaa"},
		Policies:  []publicAIPolicyDefinition{{Row: 2, Selector: 0, NameHash: "aaaaaaaa"}},
	}
	squad := publicSquadDefinition{Name: "amb_smpl_fixture._squad[0]", AIObjective: &valid}
	if row, err := publicSquadPolicyRow(squad, objective); err != nil || row != 2 {
		t.Fatalf("authored nonzero row: %d %v", row, err)
	}
	for _, mutate := range []func(*publicAIObjectiveDefinition){
		func(d *publicAIObjectiveDefinition) { d.Key = "87654321" },
		func(d *publicAIObjectiveDefinition) { d.Index++ },
		func(d *publicAIObjectiveDefinition) { d.Policies[0].Row = 32 },
		func(d *publicAIObjectiveDefinition) { d.Policies[0].Selector = 1 },
		func(d *publicAIObjectiveDefinition) { d.Policies[0].NameHash = "bbbbbbbb" },
		func(d *publicAIObjectiveDefinition) { d.Policies = append(d.Policies, d.Policies[0]) },
	} {
		changed := valid
		changed.Policies = append([]publicAIPolicyDefinition(nil), valid.Policies...)
		mutate(&changed)
		squad.AIObjective = &changed
		if _, err := publicSquadPolicyRow(squad, objective); err == nil {
			t.Fatal("accepted foreign or malformed authored routing")
		}
	}
}
