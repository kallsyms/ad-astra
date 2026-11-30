package bap

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"testing"
)

// Identities and compatible layouts were decoded independently from native
// ELF descriptors, including the retail report that fits both tail schemas.
func TestCombatActorAttribution(t *testing.T) {
	t.Parallel()
	testCombatActorFixtures(t, "testdata/combat-actor-reports.json")
}

func testCombatActorFixtures(t *testing.T, path string) {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var fixtures []struct {
		Frame              int
		ExpectedKind       string `json:"expected_kind"`
		ExpectedPatrolKind string `json:"expected_patrol_kind"`
		Events             []uint16
		Payload            string `json:"payload_hex"`
		Candidates         []struct {
			Schema  string
			Subject string
			Actors  []struct {
				PlayerKey *string `json:"player_key"`
			}
		}
	}
	if err := json.Unmarshal(raw, &fixtures); err != nil {
		t.Fatal(err)
	}
	for _, row := range fixtures {
		t.Run(fmt.Sprint(row.Frame), func(t *testing.T) {
			payload, err := hex.DecodeString(row.Payload)
			if err != nil {
				t.Fatal(err)
			}
			in := StoryIncident{Events: row.Events, Payload: payload}
			report, err := DecodeCombatIncident(in)
			if err != nil {
				t.Fatal(err)
			}
			if len(report.CompatibleTails) != len(row.Candidates) {
				t.Fatalf("compatible tails=%d want%d", len(report.CompatibleTails), len(row.Candidates))
			}
			for i, want := range row.Candidates {
				if fmt.Sprintf("%08x", report.CompatibleTails[i].Schema) != want.Schema || fmt.Sprintf("%016x", report.Context.Header.Subject.Key) != want.Subject {
					t.Fatal("schema/subject differs from independent native decode")
				}
				for i, actor := range []CombatActor{report.Attacker, report.Victim} {
					got := actor.CharacterKey
					expected := want.Actors[i].PlayerKey
					if (got == nil) != (expected == nil) || got != nil && fmt.Sprintf("%016x", *got) != *expected {
						t.Fatalf("actor%d identity mismatch", i)
					}
				}
			}
			want := row.ExpectedKind
			if got, _ := classifyPatrolBountyIncident(in); got != row.ExpectedPatrolKind {
				t.Fatalf("patrol kind=%q want%q", got, row.ExpectedPatrolKind)
			}
			kind, _, _ := classifyMissionCombat(in)
			if kind != want {
				t.Fatalf("kind=%q want%q", kind, want)
			}
			for _, mutate := range []func(*StoryIncident){
				func(x *StoryIncident) { x.Payload = x.Payload[:len(x.Payload)-1] },
				func(x *StoryIncident) { x.Payload = append(x.Payload, 0) },
				func(x *StoryIncident) { writeMSBUintBits(x.Payload, 35, 64, 0) },
				func(x *StoryIncident) { x.Arguments = []uint32{1} },
			} {
				changed := StoryIncident{Events: row.Events, Payload: append([]byte(nil), payload...)}
				mutate(&changed)
				if kind, _, _ := classifyMissionCombat(changed); kind != "" {
					t.Fatalf("malformed or unowned incident earned %q", kind)
				}
			}
		})
	}
}
