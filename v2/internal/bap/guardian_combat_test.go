package bap

import (
	"bufio"
	"os"
	"testing"
)

func TestGuardianHardwareCombatXP(t *testing.T) {
	t.Parallel()
	path, err := resolveRepoRelativePath(guardianSource)
	if err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	scan := bufio.NewScanner(f)
	scan.Buffer(make([]byte, 4096), 4<<20)
	kills, total := 0, int32(0)
	for scan.Scan() {
		row, err := parseFixtureFrame(scan.Bytes())
		if err != nil {
			t.Fatal(err)
		}
		if row.ID != int(MsgSelectedAccountReq) {
			continue
		}
		req, err := ParseSelectedAccountRequest(row.Payload)
		if err != nil {
			t.Fatal(err)
		}
		if req.Kind != SAIncident {
			continue
		}
		in, err := DecodeStoryIncident(row.Payload[21:])
		if err != nil {
			continue
		}
		kind, _, _ := classifyMissionCombat(in)
		if kind != "kill" {
			continue
		}
		xp := guardianCombatXP(in)
		if xp == 0 {
			t.Fatalf("unclassified kill at frame%d", row.FrameOrder)
		}
		kills++
		total += xp
	}
	if err := scan.Err(); err != nil {
		t.Fatal(err)
	}
	if kills != 52 || total != 1155 {
		t.Fatalf("hardware kills=%d XP=%d", kills, total)
	}
}
