package bap

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
	"github.com/kallsyms/ad-astra/v2/internal/testfixture/dbfixture"
)

func nativeMissionRespawnForTest(t *testing.T, frame int) SelectedAccountRequest {
	t.Helper()
	row := loadFixtureBAPFrameMatchingForTest(t, restorationFixtureSource, func(row fixtureFrameRow) bool {
		if row.ID != 8 || row.FrameOrder != frame {
			return false
		}
		req, err := ParseSelectedAccountRequest(row.Payload)
		return err == nil && req.Kind == SAIncident
	}, "incident frame%d not found", frame)
	req, err := ParseSelectedAccountRequest(row.Payload)
	if err != nil {
		t.Fatal(err)
	}
	return req
}

func TestMissionRespawnNativeClass(t *testing.T) {
	t.Parallel()
	for _, frame := range []int{55135, 56828, 56885, 57576, 57627} {
		req := nativeMissionRespawnForTest(t, frame)
		in, err := DecodeStoryIncident(req.Body)
		if err != nil {
			t.Fatal(err)
		}
		serial, ok := classifyMissionRespawn(in)
		want := frame == 56885 || frame == 57627
		if ok != want || (ok && len(serial) != 8) {
			t.Fatalf("frame%d: %q %v", frame, serial, ok)
		}
	}
	req := nativeMissionRespawnForTest(t, 56885)
	for _, mutate := range []func(*StoryIncident){
		func(in *StoryIncident) { in.Events[2] = in.Events[0] },
		func(in *StoryIncident) { in.Events = append(in.Events, 606) },
		func(in *StoryIncident) { in.Arguments = []uint32{0} },
		func(in *StoryIncident) { in.Payload = in.Payload[:75] },
		func(in *StoryIncident) { writeMSBUintBits(in.Payload, 32, 3, 1) },
	} {
		in, err := DecodeStoryIncident(req.Body)
		if err != nil {
			t.Fatal(err)
		}
		mutate(&in)
		if _, ok := classifyMissionRespawn(in); ok {
			t.Fatal("accepted wrong respawn class")
		}
	}
}

func TestMissionRespawnRequiresOwnedPrimaryIncident(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store, err := dbfixture.Open(ctx, filepath.Join(t.TempDir(), "respawn.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	account, character, err := store.SelectedAccount(ctx)
	if err != nil {
		t.Fatal(err)
	}
	key, err := parseHexUint64(character.RuntimeKeyHex)
	if err != nil {
		t.Fatal(err)
	}
	g, err := game.OpenDefinition(ctx, "respawn-owner", account.ID+"/"+character.ID, game.Definition{Activity: "restoration", Source: `(function(ctx) { ctx.on("player.respawned", function() { ctx.state.respawns = (ctx.state.respawns || 0) + 1; }); })`}, store)
	if err != nil {
		t.Fatal(err)
	}
	a := &activityInstance{owner: account.ID + "/" + character.ID, kind: "restoration", game: g}
	s := &Session{server: &Server{Store: store}, restorationSocket: 1}
	native := nativeMissionRespawnForTest(t, 56885).Marshal()
	// Native header: three 12-bit tags, no arguments, then 9-bit byte count.
	const ownerBit = 21*8 + 5 + 3*12 + 1 + 9 + 35
	for _, tc := range []struct {
		socket int
		owner  uint64
		want   float64
	}{{2, key, 0}, {1, key ^ 1, 0}, {1, key, 1}, {1, key, 1}} {
		raw := append([]byte(nil), native...)
		writeMSBUintBits(raw, ownerBit, 64, tc.owner)
		req, err := ParseSelectedAccountRequest(raw)
		if err != nil {
			t.Fatal(err)
		}
		s.restorationSocket = tc.socket
		if err = a.missionCombatInput(ctx, s, req); err != nil {
			t.Fatal(err)
		}
		got, _ := g.Snapshot().State["respawns"].(float64)
		if got != tc.want {
			t.Fatalf("socket%d owner%x: respawns%v want%v", tc.socket, tc.owner, got, tc.want)
		}
		if len(g.Snapshot().Pending) != 0 {
			t.Fatal("respawn produced combat stats or XP")
		}
	}
}
