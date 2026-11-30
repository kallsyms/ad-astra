package bap

import "testing"

func TestCrotasSharedSliceRetainsEncounterSpawnAcrossRetry(t *testing.T) {
	t.Parallel()
	// Independent named groups from Lens resource810b0724, not generated
	// server state. All three encounters inhabit Current32, so selecting the
	// right map alone formerly sent every retry to the Bridge entrance.
	for _, tc := range []struct {
		scene string
		phase int
		name  uint32
	}{
		{"hall", 3, 0x0c76999d},
		{"council", 4, 0x73253222},
		{"finale", 5, 0x10be84b5},
	} {
		t.Run(tc.scene, func(t *testing.T) {
			ordinary := crotasEndPhaseLifetime(tc.phase)
			if ordinary.SpawnOverrideSlice != 32 || ordinary.SpawnGroupName != tc.name {
				t.Fatalf("ordinary phase lost its native spawn group: %+v", ordinary)
			}
			for _, kind := range []string{"crotas-end", "crotas-end-hard"} {
				definition, err := missionCheckpointDefinition(kind, tc.scene, tc.scene)
				if err != nil {
					t.Fatal(err)
				}
				body, err := crotasEndCheckpointScene(tc.scene)
				if err != nil {
					t.Fatal(err)
				}
				for _, resume := range []bool{false, true} {
					wire, err := definition.lifecycle(body, resume)
					if err != nil {
						t.Fatal(err)
					}
					records, err := readInitialSensorRecords(wire)
					if err != nil {
						t.Fatal(err)
					}
					life, err := readActivityLifetimeRecord(records[StorySensorKey{definition.Admission.Registry, 16, definition.Admission.Lifetime}])
					if err != nil {
						t.Fatal(err)
					}
					phase := ActivityLifetimeInitial
					if resume {
						phase = ActivityLifetimePlaying
					}
					if life.Phase != phase || life.SpawnOverrideSlice != 32 || life.SpawnGroupName != tc.name {
						t.Fatalf("%s resume=%v selected another encounter: %+v", kind, resume, life)
					}
				}
			}
		})
	}
}

func TestCheckpointWithoutNamedSpawnPreservesDefault(t *testing.T) {
	t.Parallel()
	for _, phase := range []int{0, 1, 2} {
		life := crotasEndPhaseLifetime(phase)
		if life.SpawnOverrideSlice != -1 || life.SpawnGroupName != EmptyDefinitionHash {
			t.Fatalf("phase%d replaced its working native default: %+v", phase, life)
		}
	}
	life := initialActivityLifetimeState(ActivityLifetimePlaying)
	checkpointScenePolicy{Index: 168}.applySpawnOverride(&life)
	if life.SpawnOverrideSlice != -1 || life.SpawnGroupName != EmptyDefinitionHash {
		t.Fatal("unnamed shared checkpoint policy invented an override")
	}
}
