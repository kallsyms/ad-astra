package bap

import (
	"bufio"
	"encoding/json"
	"os"
	"testing"
)

func TestCosmodromeCombatXPEveryRetailKill(t *testing.T) {
	t.Parallel()
	data, err := os.ReadFile("../../../progress_logs/mission-completion-20260917-evidence/retail-combat.json")
	if err != nil {
		t.Fatal(err)
	}
	var evidence struct {
		Missions map[string]struct {
			Kills int
			XP    int32 `json:"combat_xp"`
			Pairs []struct {
				Kill  struct{ Frame int }
				Delta int32
			}
		}
	}
	if err := json.Unmarshal(data, &evidence); err != nil {
		t.Fatal(err)
	}
	for activity, mission := range evidence.Missions {
		t.Run(activity, func(t *testing.T) {
			want := make(map[int][]int32)
			for _, pair := range mission.Pairs {
				want[pair.Kill.Frame] = append(want[pair.Kill.Frame], pair.Delta)
			}
			f, err := os.Open("../../../captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl")
			if err != nil {
				t.Fatal(err)
			}
			defer f.Close()
			scan := bufio.NewScanner(f)
			scan.Buffer(make([]byte, 4096), 4<<20)
			count, total := 0, int32(0)
			primary := 0
			for scan.Scan() {
				row, err := parseFixtureFrame(scan.Bytes())
				if err != nil {
					t.Fatal(err)
				}
				if len(want[row.FrameOrder]) == 0 || row.ID != int(MsgSelectedAccountReq) {
					continue
				}
				req, err := ParseSelectedAccountRequest(row.Payload)
				if err != nil || req.Kind != SAIncident {
					continue
				}
				in, err := DecodeStoryIncident(row.Payload[21:])
				if err != nil {
					t.Fatal(err)
				}
				if kind, _, _ := classifyMissionCombat(in); kind != "kill" {
					continue
				}
				xp := cosmodromeStoryCombatXP(activity, in)
				if xp != want[row.FrameOrder][0] {
					t.Fatalf("frame%d: XP%d want%d", row.FrameOrder, xp, want[row.FrameOrder][0])
				}
				want[row.FrameOrder] = want[row.FrameOrder][1:]
				count++
				total += xp
				if missionPrimaryWeaponKill(in) {
					primary++
				}
				// Valid native payloads must still not credit another mission,
				// ambiguous tags, malformed reports, or death reports.
				if cosmodromeStoryCombatXP("unknown", in) != 0 {
					t.Fatal("unknown mission acquired policy")
				}
				in.Events = append(in.Events, 2547, 2633)
				if cosmodromeStoryCombatXP(activity, in) != 0 {
					t.Fatal("ambiguous kill acquired XP")
				}
				in.Events = []uint16{606, 1662, 2184, 2547, 2396}
				if missionPrimaryWeaponKill(in) {
					t.Fatal("death acquired primary kill")
				}
				if cosmodromeStoryCombatXP(activity, in) != 0 {
					t.Fatal("death acquired XP")
				}
				in.Events = []uint16{606, 1484, 1893, 2547}
				in.Payload = nil
				if cosmodromeStoryCombatXP(activity, in) != 0 {
					t.Fatal("malformed kill acquired XP")
				}
			}
			if primary != map[string]int{"restoration": 20, "warmind": 27}[activity] {
				t.Fatalf("primary kills%d", primary)
			}
			if err := scan.Err(); err != nil {
				t.Fatal(err)
			}
			if count != mission.Kills || total != mission.XP {
				t.Fatalf("kills%d XP%d want%d/%d", count, total, mission.Kills, mission.XP)
			}
			for frame, pending := range want {
				if len(pending) != 0 {
					t.Fatalf("missing frame%d native kills", frame)
				}
			}
		})
	}
}
