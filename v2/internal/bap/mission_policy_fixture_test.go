package bap

import (
	"fmt"
	"testing"
)

// Exercise the same authored commands, state application and serialization as
// serving projection. The returned records keep generated identities/counters;
// tests compare only independently established behavior or stable wire fields.
func missionPolicyRecords(t *testing.T, core *selectedAccountCore, commands []storySensorCommand) map[StorySensorKey]initialSensorRecord {
	t.Helper()
	out := map[StorySensorKey]initialSensorRecord{}
	for _, command := range commands {
		key, err := command.sensorKey(core.Catalog)
		if err != nil {
			t.Fatal(err)
		}
		if command.State == nil {
			continue
		} // Player tokens require a bound player; tested separately.
		_, applied, err := core.applyMissionSensorCommand(key, command.State, command.Restart, 901)
		if err != nil {
			t.Fatal(err)
		}
		record, err := missionCommandRecord(applied.Publication, false)
		if err != nil {
			t.Fatal(err)
		}
		out[key] = record
	}
	return out
}

func devilsLatePolicyRecords(t *testing.T, core *selectedAccountCore, effect string) map[StorySensorKey]initialSensorRecord {
	t.Helper()
	commands, handled, err := devilsLairLateCommands(effect)
	if err != nil || !handled {
		t.Fatalf("late effect %s: handled=%v err=%v", effect, handled, err)
	}
	return missionPolicyRecords(t, core, commands)
}

func TestStoryInteractionCommandsPreserveNativeArguments(t *testing.T) {
	t.Parallel()
	// Native captures independently identify the released endpoints and their
	// argument changes. Compare generated arguments, omitting reset/generation:
	// these belong to the current stream's lifetime rather than the capture.
	for _, tc := range []struct {
		effect      string
		frame, size int
		key         StorySensorKey
		enabled     bool
	}{
		{"objective.activate/access_cosmodrome_network", 2843, 69, StorySensorKey{0xd7f68da0, 4, 0}, false},
		{"objective.activate/restoration_ship_scan_return", 2823, 84, StorySensorKey{0xd7f68da0, 4, 52}, true},
		{"objective.complete/restoration_ship_scan", 2873, 84, StorySensorKey{0xd7f68da0, 4, 52}, true},
		// The network reset belongs to its target acknowledgement; later
		// warp-drive activation must not restart the completed interaction.
		{"encounter.activate/restoration_network_target_acknowledged", 3403, 107, StorySensorKey{0xd7f68da0, 4, 53}, true},
		{"objective.activate/restoration_warp_drive", 3403, 107, StorySensorKey{0xd7f68da0, 4, 2}, false},
	} {
		t.Run(tc.effect+"/"+fmt.Sprint(tc.key), func(t *testing.T) {
			commands, err := storyEffectCommands(tc.effect)
			if err != nil {
				t.Fatal(err)
			}
			generated := missionPolicyRecords(t, &selectedAccountCore{Catalog: "restoration"}, commands)
			native, err := readInitialSensorRecords(nativeInitialFrameForReplacement(t, tc.frame, tc.size))
			if err != nil {
				t.Fatal(err)
			}
			got, ok := generated[tc.key]
			want := native[tc.key]
			if !ok || got.Bits != want.Bits || (bitAt(got.Data, 34) != 0) != tc.enabled {
				t.Fatal("missing endpoint or wrong enabled state", tc.key, got.Bits, want.Bits)
			}
			for bit := 35; bit < want.Bits; bit++ {
				if bitAt(got.Data, bit) != bitAt(want.Data, bit) {
					t.Fatal("changed native argument", tc.key, bit)
				}
			}
		})
	}
}

func TestWarmindPipeCommandsMatchNativeAuthority(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name        string
		frame, size int
	}{
		{"warmind_pipe_room_door", 58520, 85}, {"warmind_pipe_room02", 58536, 80}, {"warmind_pipe_reinforcement", 58597, 50},
	} {
		t.Run(tc.name, func(t *testing.T) {
			commands, err := storyEffectCommands("encounter.activate/" + tc.name)
			if err != nil {
				t.Fatal(err)
			}
			native, err := readInitialSensorRecords(nativeInitialFrameForReplacement(t, tc.frame, tc.size))
			if err != nil {
				t.Fatal(err)
			}
			generated := missionPolicyRecords(t, &selectedAccountCore{Catalog: "warmind", MissionSeed: 123}, commands)
			for _, command := range commands {
				key, err := command.sensorKey("warmind")
				if err != nil {
					t.Fatal(err)
				}
				got := generated[key]
				want, ok := native[key]
				if !ok {
					t.Fatal("generated unobserved sensor", key)
				}
				if key.Variant == 1 {
					actualReader, nativeReader := newBubbleReader(got.Data), newBubbleReader(want.Data)
					actualReader.u(2)
					nativeReader.u(2)
					actualFields, err := scanSelectedSchemaState(actualReader, 0x8080071e, -1, 0, true)
					if err != nil {
						t.Fatal(err)
					}
					nativeFields, err := scanSelectedSchemaState(nativeReader, 0x8080071e, -1, 0, true)
					if err != nil {
						t.Fatal(err)
					}
					if !actualFields[5].Present || actualFields[5].Value != 1 || !actualFields[6].Present {
						t.Fatal("missing generated squad lifetime")
					}
					for field, actual := range actualFields {
						if field == 5 || field == 6 {
							continue
						} // Owned generation/scoring seed are intentionally fresh.
						expected := nativeFields[field]
						if actual.Present != expected.Present || actual.End-actual.Start != expected.End-expected.Start {
							t.Fatal("authored field extent differs", key, field)
						}
						for bit := 0; bit < actual.End-actual.Start; bit++ {
							if bitAt(got.Data, actual.Start+bit) != bitAt(want.Data, expected.Start+bit) {
								t.Fatal("authored squad field differs", key, field, bit)
							}
						}
					}
					continue
				}
				// Object serial/reset belongs to the owned stream; arguments
				// and activation state must match this independent native door.
				if got.Bits != want.Bits {
					t.Fatal("door extent", got.Bits, want.Bits)
				}
				for bit := 34; bit < got.Bits; bit++ {
					if bitAt(got.Data, bit) != bitAt(want.Data, bit) {
						t.Fatal("native door authority differs", key, bit)
					}
				}
			}
		})
	}
}
