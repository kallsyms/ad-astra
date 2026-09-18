package bap

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"sort"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestRestorationHardwareProgression(t *testing.T) {
	ctx := context.Background()
	runtime, err := game.OpenDefinition(ctx, "retail-restoration", "test", game.RestorationDefinition(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if err = runtime.Dispatch(ctx, game.Event{ID: "ready", Type: "activity.ready"}); err != nil {
		t.Fatal(err)
	}
	path, err := resolveRepoRelativePath(restorationFixtureSource)
	if err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 4096), 4<<20)
	type input struct {
		frame, order int
		event        game.Event
	}
	var inputs []input
	for sc.Scan() {
		row, err := parseFixtureFrame(sc.Bytes())
		if err != nil {
			t.Fatal(err)
		}
		if row.ID != 8 || row.FrameOrder < 2637 || row.FrameOrder > 5315 {
			continue
		}
		req, err := ParseSelectedAccountRequest(row.Payload)
		if err != nil {
			continue
		}
		phase := "crash_site"
		if row.FrameOrder >= 3262 {
			phase = "access_cosmodrome_network"
		}
		if req.Kind == SAIncident {
			in, err := DecodeStoryIncident(req.Marshal()[21:])
			if err != nil {
				continue
			}
			if (row.FrameOrder == 2637 || row.FrameOrder == 3262) && len(in.Events) == 1 && (in.Events[0] == 2934 || in.Events[0] == 2805) {
				inputs = append(inputs, input{row.FrameOrder, len(inputs), game.Event{ID: fmt.Sprintf("%s/incident/%d", phase, in.Events[0]), Type: "interaction.evidence", Data: map[string]any{"incident": in.Events[0]}}})
			}
			_, key, err := DecodeSensorIncident2665(in)
			if err == nil && key == (StorySensorKey{0x7556a7bb, 29, 9}) {
				inputs = append(inputs, input{row.FrameOrder, len(inputs), game.Event{ID: "dock-entry", Type: "sensor.signal", Data: map[string]any{"sensor": "dock_entry"}}})
			}
		}
		if req.Kind != SAKind06 {
			continue
		}
		sensed, err := DecodeStorySense(req.Marshal()[21:])
		if err != nil {
			continue
		}
		for _, r := range sensed.Records {
			if r.Sensor.Key == 0xd7f68da0 && r.Sensor.Variant == 4 && (row.FrameOrder == 2637 || row.FrameOrder == 3262) {
				x := r
				x.Sensor.Index = 52
				if !restorationGhostSense(x) {
					t.Fatalf("invalid native Ghost sense frame%d", row.FrameOrder)
				}
				inputs = append(inputs, input{row.FrameOrder, len(inputs), game.Event{ID: phase + "/sense", Type: "interaction.evidence", Data: map[string]any{"sensor": true}}})
			}
			if r.Sensor.Variant != 1 {
				continue
			}
			name := ""
			if r.Sensor.Key == 0x7556a7bb && (r.Sensor.Index == 5 || r.Sensor.Index == 6) {
				name = fmt.Sprintf("dock_%d", r.Sensor.Index)
			}
			if r.Sensor.Key == 0xb41e2f1d && (r.Sensor.Index == 2 || r.Sensor.Index == 4 || r.Sensor.Index == 6 || r.Sensor.Index == 8) {
				name = fmt.Sprintf("archon_%d", r.Sensor.Index)
			}
			if state, ok := r.NativeFields[7]; ok && name != "" {
				inputs = append(inputs, input{row.FrameOrder, len(inputs), game.Event{ID: fmt.Sprintf("%s/%d", name, r.Sequence), Type: "encounter.state", Data: map[string]any{"group": name, "state": state, "sequence": r.Sequence}}})
			}
		}
	}
	if err = sc.Err(); err != nil {
		t.Fatal(err)
	}
	sort.SliceStable(inputs, func(i, j int) bool { return inputs[i].frame < inputs[j].frame })
	completedAt := 0
	for _, in := range inputs {
		if err = runtime.Dispatch(ctx, in.event); err != nil {
			t.Fatal(err)
		}
		if err = runtime.Drain(ctx, func(c game.Command) error {
			if c.Type == "activity.complete" {
				if completedAt != 0 {
					t.Fatal("duplicate completion")
				}
				completedAt = in.frame
			}
			return nil
		}); err != nil {
			t.Fatal(err)
		}
	}
	if completedAt != 5315 {
		t.Fatalf("completion frame=%d, want5315 after final supporting group (Riksis died5133)", completedAt)
	}
	if got := runtime.Snapshot().State["phase"]; got != "fallen_cleared" {
		t.Fatalf("phase=%v", got)
	}
	// A repeated cleared report and early countdown cannot grant another award.
	if err = runtime.Dispatch(ctx, game.Event{ID: "countdown", Type: "mission.countdown.elapsed"}); err != nil {
		t.Fatal(err)
	}
	if got := runtime.Snapshot().State["phase"]; got != "postgame" {
		t.Fatalf("phase=%v", got)
	}

}

func TestRestorationNamedBindingsAndDockFixtures(t *testing.T) {
	bindings, err := restorationBindings()
	if err != nil {
		t.Fatal(err)
	}
	if len(bindings) != 9 {
		t.Fatalf("binding count=%d", len(bindings))
	}
	if _, err := loadStoryProjection(); err != nil {
		t.Fatal(err)
	}
	for _, role := range []string{"primary", "source"} {
		for _, stage := range []string{"preload", "ready", "scene"} {
			name := "restoration-dock-" + role + "-" + stage
			fixture, ok, err := LoadSelectedAccountBurstFixture(name)
			if err != nil || !ok || len(fixture.Responses) == 0 {
				t.Fatalf("%s: %v, exists=%v", name, err, ok)
			}
		}
	}
}

func TestRestorationGeneratedDockRosterRetainsMissionState(t *testing.T) {
	scene, err := packageScene("restoration", "d3ee6535")
	if err != nil {
		t.Fatal(err)
	}
	f, ok, err := LoadSelectedAccountBurstFixture("restoration-dock-primary-scene")
	if err != nil || !ok {
		t.Fatalf("native scene: %v", err)
	}
	var nativeSize int
	for _, row := range f.Responses {
		if row.RowKind == SASensorAuthUpdate && len(row.Body) > nativeSize {
			nativeSize = len(row.Body)
		}
	}
	body, err := buildRestorationDockInitial(nil)
	if err != nil {
		t.Fatal(err)
	}
	records, err := readInitialSensorRecords(body)
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != len(scene.Sensors) || len(records) != 96 {
		t.Fatalf("generated=%d package=%d", len(records), len(scene.Sensors))
	}
	trigger := StorySensorKey{0x7556a7bb, 29, 9}
	if records[trigger].Bits != 35 {
		t.Fatal("entry trigger annotation absent")
	}
	// Keep an already owned objective payload byte-for-byte instead of resetting
	// it merely because the player enters another bubble.
	objective := StorySensorKey{0x1200a031, 32, 10}
	current := initialSensorRecord{Data: []byte{0x80}, Bits: 1}
	body, err = buildRestorationDockInitial(map[StorySensorKey]initialSensorRecord{objective: current})
	if err != nil {
		t.Fatal(err)
	}
	records, err = readInitialSensorRecords(body)
	if err != nil || records[objective].Bits != 1 || records[objective].Data[0] != 0x80 {
		t.Fatalf("retained objective changed: %v", err)
	}
	t.Logf("candidate package scene: %d sensors, %d bytes; retail admission body %d bytes (includes ownership/current state)", len(records), len(body), nativeSize)
}

func TestRestorationGeneratedDockRetainsOnlyDeclaredResidentGlobals(t *testing.T) {
	keys := []StorySensorKey{{0x51f665ba, 33, 30}, {0x6071a5f0, 17, 17}, {0xbdf3e29c, 17, 26}, {0xbdf3e29c, 17, 30}}
	retained := map[StorySensorKey]initialSensorRecord{}
	for _, key := range keys {
		retained[key] = initialSensorRecord{Data: []byte{0x80}, Bits: 1}
	}
	body, err := buildRestorationDockInitial(retained)
	if err != nil {
		t.Fatal(err)
	}
	records, err := readInitialSensorRecords(body)
	if err != nil || len(records) != 100 {
		t.Fatalf("resident roster=%d, %v", len(records), err)
	}
	for _, key := range keys {
		if records[key].Bits != 1 {
			t.Fatalf("lost resident %v", key)
		}
	}
	retained[StorySensorKey{1, 1, 1}] = initialSensorRecord{Data: []byte{0x80}, Bits: 1}
	if _, err = buildRestorationDockInitial(retained); err == nil {
		t.Fatal("unknown resident accepted")
	}
}

// Native ship deployment enables this authored object at generation1. The
// subsequent network objective must also deliver its generation2 disable;
// the live negative run received only the objective update and could not deploy.
func TestRestorationNetworkActivationClosesShipInteraction(t *testing.T) {
	scene, err := packageScene("restoration", "ae426d94")
	if err != nil {
		t.Fatal(err)
	}
	def, err := scene.sensorNamed("d7f68da0", "o_m1_crash_ship_cage_1", 4)
	if err != nil {
		t.Fatal(err)
	}
	key, err := def.sensorKey()
	if err != nil || key != (StorySensorKey{0xd7f68da0, 4, 0}) {
		t.Fatalf("ship object %v: %v", key, err)
	}
	rows, err := loadStoryProjection()
	if err != nil {
		t.Fatal(err)
	}
	var records []initialSensorRecord
	for _, row := range []storyProjectionRow{{2, 2644, 69}, {2, 2843, 69}} {
		decoded, err := readInitialSensorRecords(rows[row].Body)
		if err != nil {
			t.Fatal(err)
		}
		record, ok := decoded[key]
		if !ok || record.Bits != 414 {
			t.Fatalf("missing native ship object in %v", row)
		}
		records = append(records, record)
	}
	for n, record := range records {
		if bitAt(record.Data, 0) != 1 || bitAt(record.Data, 1) != 1 {
			t.Fatal("missing reset/auth block")
		}
		generation := uint32(readMSBUintBits(record.Data, 2, 32)) ^ 0x80000000
		if generation != uint32(n+1) || bitAt(record.Data, 34) != byte(1-n) {
			t.Fatalf("generation/enabled mismatch at step%d: %d/%d", n, generation, bitAt(record.Data, 34))
		}
	}
	// Source resource, transform flags, dynamic argument count/type and all
	// argument contents are unchanged; only the lifecycle fields differ.
	for bit := 35; bit < 414; bit++ {
		if bitAt(records[0].Data, bit) != bitAt(records[1].Data, bit) {
			t.Fatalf("native argument changed at bit%d", bit)
		}
	}
	found := false
	for _, row := range storyObjectiveRows["objective.activate/access_cosmodrome_network"] {
		if row == (storyProjectionRow{2, 2843, 69}) {
			found = true
		}
	}
	if !found {
		t.Fatal("network transition omits ship interaction release")
	}
}
