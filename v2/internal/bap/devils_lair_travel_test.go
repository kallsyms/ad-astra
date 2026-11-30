package bap

import "testing"

func TestDevilsRefineryFixtures(t *testing.T) {
	t.Parallel()
	for _, role := range []string{"primary", "source"} {
		for _, phase := range []string{"preload", "loaded", "ready", "scene"} {
			f := loadSelectedAccountBurstFixtureForTest(t, "devils-refinery-"+role+"-"+phase)
			if len(f.Responses) == 0 {
				t.Fatal("missing phase", role, phase)
			}
			if phase == "scene" {
				found := false
				for _, r := range f.Responses {
					if r.RowKind == SASensorAuthUpdate && len(r.Body) > 1000 {
						_, err := parseSensorInitializationRecords(r.Body)
						if err != nil {
							t.Fatal(err)
						}
						found = true
					}
				}
				if !found {
					t.Fatal("missing scene", role)
				}
			}
		}
	}
}

func TestDevilsBlastSceneDoesNotRestoreEarlierEncounters(t *testing.T) {
	t.Parallel()
	body, err := devilsBlastScene()
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := parseSensorInitializationRecords(body)
	if err != nil {
		t.Fatal(err)
	}
	locals := 0
	for _, r := range parsed.Records {
		if r.Key.Key == 0x634863c2 {
			locals++
		}
		if r.Key.Key == 0x4c63792c || r.Key.Key == 0x3c3ec728 && r.Key != (StorySensorKey{0x3c3ec728, 4, 22}) && r.Key != (StorySensorKey{0x3c3ec728, 29, 48}) || r.Key.Key == 0x4786c0e0 && (r.Key.Variant == 12 || r.Key.Variant == 15 || r.Key.Variant == 17) {
			t.Fatalf("stale earlier mission/player state: %+v", r.Key)
		}
	}
	if locals != 23 {
		t.Fatalf("Walker scene locals=%d, want 23", locals)
	}
}
