package bap

import (
	"testing"
	"time"
)

func TestRaidAdmissionKeepsActivityAndScenarioIdentitiesDistinct(t *testing.T) {
	t.Parallel()
	for _, selection := range []DirectorSelection{crotasEndActivity, crotasEndHardActivity} {
		definition, err := activityGlobalDefinition(selection)
		if err != nil {
			t.Fatal(err)
		}
		state, err := definition.State(ActivityGlobalInputs{InstanceTime: time.Unix(1791280800, 0)})
		if err != nil {
			t.Fatal(err)
		}
		body, err := state.Marshal()
		if err != nil {
			t.Fatal(err)
		}
		decoded, err := ParseGlobalActivityState(body)
		if err != nil {
			t.Fatal(err)
		}
		// Director80a60d9f node15/16 +2c names the activity; scenario8108e004
		// has a different name. Confusing them produces native Lime at launch.
		var identifier [40]byte
		copy(identifier[:], "moon_raid_1")
		if decoded.ActivityIdentifier != identifier {
			t.Fatalf("wrong raid activity identity %q", decoded.ActivityIdentifier)
		}
		scene, err := destinationPackageScene("crotas-end", definition.InitialInsertion)
		if err != nil {
			t.Fatal(err)
		}
		if scene.PackageName != "moon_hive_raid1" || scene.MapBubble != 2 {
			t.Fatalf("activity name replaced packaged scene identity: %+v", scene)
		}
	}
}

func TestRaidAdmissionUsesAuthoredCommonRegistry(t *testing.T) {
	t.Parallel()
	scenes, err := loadPackageScenes()
	if err != nil {
		t.Fatal(err)
	}
	for _, scene := range scenes["crotas-end"] {
		layout, err := destinationAdmissionLayout(scene)
		if err != nil {
			t.Fatal(err)
		}
		// Independently extracted raid common object 8108eae9 has no family39.
		if layout.Registry != 0x24c67333 || layout.FirstPlayer != 4 || layout.PlayerSlots != 16 || layout.ExperienceIndex != -1 {
			t.Fatalf("unexpected raid admission: %+v", layout)
		}
		var characters [20]uint64
		characters[0], characters[1] = 123, 456
		records, err := activityAdmissionStateRecords(characters, layout, true, true)
		if err != nil {
			t.Fatal(err)
		}
		if len(records) != 19 {
			t.Fatalf("got %d records, want 16 players and 3 common controllers", len(records))
		}
		for key := range records {
			found := false
			for _, def := range scene.Sensors {
				authored, err := def.sensorKey()
				if err != nil {
					t.Fatal(err)
				}
				found = found || key == authored
			}
			if !found {
				t.Fatalf("admission invented unplaced sensor %+v", key)
			}
		}
	}
}
