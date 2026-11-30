package bap

import (
	"bytes"
	"context"
	"fmt"
	"strings"

	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestDevilsCheckpointLairGuardEntryBaseline(t *testing.T) {
	t.Parallel()
	body, err := devilsLairCheckpointScene()
	if err != nil {
		t.Fatal(err)
	}
	records, err := readInitialSensorRecords(body)
	if err != nil {
		t.Fatal(err)
	}
	local, err := devilsSepiksScene()
	if err != nil {
		t.Fatal(err)
	}
	want, err := readInitialSensorRecords(local)
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != len(want)+3 {
		t.Fatal("unexpected reset scope", len(records), len(want))
	}
	for key, r := range want {
		if key == (StorySensorKey{0x3c3ec728, 4, 26}) {
			// The only constructor override is the reconstructed open hangar;
			// the separate native comparator verifies its full authority.
			got := records[key]
			if got.Bits != 414 || readMSBUintBits(got.Data, 0, 2) != 3 || readMSBUintBits(got.Data, 2, 32) != 0x80000001 || readMSBUintBits(got.Data, 34, 1) != 1 || readMSBUintBits(got.Data, 317, 32) != 0x80000001 || readMSBUintBits(got.Data, 381, 32) != 0x3f800000 || bitAt(got.Data, 413) != 0 {
				t.Fatal("checkpoint reclosed hangar or copied sensed state", got)
			}
			continue
		}
		got := records[key]
		if got.Bits != r.Bits || !bytes.Equal(got.Data, r.Data) {
			t.Fatal("changed constructor", key)
		}
	}
	controller := StorySensorKey{0x4786c0e0, 16, 3}
	r := records[controller]
	if r.Bits != 341 || readMSBUintBits(r.Data, 2, 4) != 1 || readMSBUintBits(r.Data, 10, 32) != 0x80000005 || readMSBUintBits(r.Data, 42, 32) != 0x45bc13ab || readMSBUintBits(r.Data, 74, 32) != 0x80000015 {
		t.Fatal("wrong Lair reset phase/map")
	}
	baseline, err := devilsLairWalkerController()
	if err != nil {
		t.Fatal(err)
	}
	for bit := 106; bit < 341; bit++ {
		if bitAt(r.Data, bit) != bitAt(baseline.Data, bit) {
			t.Fatal("changed opaque controller field", bit)
		}
	}
	objective := records[StorySensorKey{0x3c3ec728, 32, 34}]
	if objective.Bits != 2481 || readMSBUintBits(objective.Data, 0, 6) != 0x19 || readMSBUintBits(objective.Data, 6, 8) != 1 {
		t.Fatal("boss objective not retired with a waypoint replacement", objective)
	}
	// Retirement must clear every marker, not merely change field0. Each
	// schema8080293c entry is 246 bits: kind/mode, source ref, map, XYZ,
	// target ref. Assert decoded neutral values independently of the builder.
	for i := range 10 {
		offset := 14 + i*246
		if readMSBUintBits(objective.Data, offset, 5) != 1 || readMSBUintBits(objective.Data, offset+5, 3) != 1 || readMSBUintBits(objective.Data, offset+63, 32) != 0x7fffffff {
			t.Fatal("retired waypoint retains kind, mode or map", i)
		}
		for _, refOffset := range []int{offset + 8, offset + 191} {
			if readMSBUintBits(objective.Data, refOffset, 32) != 0x811c9dc5 || readMSBUintBits(objective.Data, refOffset+32, 7) != 0 || readMSBUintBits(objective.Data, refOffset+39, 16) != 0x7fff {
				t.Fatal("retired waypoint retains a source or target", i)
			}
		}
		for axis := range 3 {
			if readMSBUintBits(objective.Data, offset+95+axis*32, 32) != 0 {
				t.Fatal("retired waypoint retains a position", i, axis)
			}
		}
	}
	if readMSBUintBits(objective.Data, 2474, 7) != 0 {
		t.Fatal("retirement changes unrelated objective fields")
	}
	if records[StorySensorKey{0x4786c0e0, 34, 1}].Bits != 199 {
		t.Fatal("missing wipe")
	}
	for key := range records {
		if key.Variant == 12 || key.Variant == 15 || key.Variant == 17 {
			t.Fatal("player state bypasses owned supplement", key)
		}
	}
	resume, err := devilsCheckpointSceneLifecycle(body, "lair", true)
	if err != nil {
		t.Fatal(err)
	}
	resumed, err := readInitialSensorRecords(resume)
	if err != nil || len(resumed) != 2 {
		t.Fatal("resume replays local population", err)
	}
	if readMSBUintBits(resumed[controller].Data, 2, 4) != 4 || readMSBUintBits(resumed[controller].Data, 10, 32) != 0x80000005 {
		t.Fatal("resume wrong phase")
	}
	bad := append([]byte(nil), r.Data...)
	writeMSBUintBits(bad, 10, 32, 0x80000006)
	parsed, _ := parseSensorInitializationRecords(body)
	wrong, _ := replaceInitialSensorRecords(body, parsed, map[StorySensorKey]initialSensorRecord{controller: {bad, r.Bits}})
	if _, err = devilsCheckpointSceneLifecycle(wrong, "lair", false); err == nil {
		t.Fatal("boss-phase baseline accepted for guard reset")
	}
	body[0] ^= 0xff
	fresh, err := devilsLairCheckpointScene()
	if err != nil || bytes.Equal(body, fresh) {
		t.Fatal("shared mutable scene")
	}
}

func TestDevilsCheckpointLairPolicyScope(t *testing.T) {
	t.Parallel()
	p, ok := missionCheckpointScene("devils-lair", "lair")
	if !ok || p.Index != 168 || p.Registry != 0xfe8501fa || p.EntryPhaseIndex != 5 {
		t.Fatal("Lair binding")
	}
	for _, phase := range []string{"sepiks_guards", "sepiks"} {
		if !missionCheckpointPhase("devils-lair", "lair", phase) {
			t.Fatal("missing encounter", phase)
		}
	}
	for _, phase := range []string{"reach_lair", "walker", "mission_complete", "postgame", "barrier"} {
		if missionCheckpointPhase("devils-lair", "lair", phase) {
			t.Fatal("wrong phase admitted", phase)
		}
	}
	ref := worldReference{bubbleReference: bubbleReference{Ordinal: 168, Index: 168, Hash: 0x37565730}}
	if _, err := armDevilsLairCheckpoint("lair", 3, 4, ref, "owned-death"); err != nil {
		t.Fatal(err)
	}
	ref.Index++
	if _, err := armDevilsLairCheckpoint("lair", 3, 4, ref, "owned-death"); err == nil {
		t.Fatal("foreign scene admitted")
	}
}

func TestDevilsCheckpointLairRetryRestartsGuardsPreservingStats(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	def := game.DevilsLairDefinition()
	// Seed an actual boss-stage snapshot; execute the unchanged production handlers.
	def.Source = strings.Replace(def.Source, "(function(ctx) {", `(function(ctx) {
 ctx.on("test.seed",function(){ctx.state.ready=true;ctx.state.scene="lair";ctx.state.sceneEpoch=7;ctx.state.phase="sepiks";ctx.state.stats={kills:81,primary:3,precision:2,deaths:0};ctx.state.squads={sq_bossbattle_boss01:{sequence:10,active:true,cleared:false,state:4}};});`, 1)
	inst, err := game.OpenDefinition(ctx, "lair-checkpoint", "owner", def, nil)
	if err != nil {
		t.Fatal(err)
	}
	serial := 0
	send := func(kind string, data map[string]any) {
		t.Helper()
		serial++
		if err := inst.Dispatch(ctx, game.Event{ID: fmt.Sprint(serial), Type: kind, Data: data}); err != nil {
			t.Fatal(err)
		}
	}
	send("test.seed", nil)
	send("combat.report", map[string]any{"kind": "death", "solo": true})
	send("strike.squad.state", map[string]any{"scene": "lair", "epoch": 7, "name": "sq_bossbattle_boss01", "state": 2, "sequence": 11})
	if inst.Snapshot().State["phase"] != "sepiks" {
		t.Fatal("death cleanup completed boss")
	}
	send("strike.checkpoint.retry", map[string]any{"scene": "lair", "epoch": 8})
	state := inst.Snapshot().State
	if state["phase"] != "sepiks_guards" || state["sceneEpoch"] != float64(8) || state["interrupted"] != false {
		t.Fatal("wrong retry state", state)
	}
	stats := state["stats"].(map[string]any)
	if stats["kills"] != float64(81) || stats["primary"] != float64(3) || stats["precision"] != float64(2) || stats["deaths"] != float64(1) {
		t.Fatal("checkpoint rewrote stats", stats)
	}
	for _, guard := range devilsLairSepiksGuardCounts {
		send("strike.squad.state", map[string]any{"scene": "lair", "epoch": 7, "name": guard.Name, "state": 4, "sequence": 900})
		send("strike.squad.state", map[string]any{"scene": "lair", "epoch": 8, "name": guard.Name, "state": 2, "sequence": 1})
	}
	if inst.Snapshot().State["phase"] != "sepiks_guards" {
		t.Fatal("old lifetime or initial clear bypassed guards")
	}
	for _, guard := range devilsLairSepiksGuardCounts {
		send("strike.squad.state", map[string]any{"scene": "lair", "epoch": 8, "name": guard.Name, "state": 4, "sequence": 2})
		send("strike.squad.state", map[string]any{"scene": "lair", "epoch": 8, "name": guard.Name, "state": 2, "sequence": 3})
	}
	if inst.Snapshot().State["phase"] != "sepiks" {
		t.Fatal("fresh guards did not permit boss")
	}
	send("strike.squad.state", map[string]any{"scene": "lair", "epoch": 8, "name": "sq_bossbattle_boss01", "state": 2, "sequence": 1})
	if inst.Snapshot().State["phase"] != "sepiks" {
		t.Fatal("initial boss clear completed mission")
	}
}
