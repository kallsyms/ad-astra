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
	t.Parallel()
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
			in, err := DecodeStoryIncident(req.Body)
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
		sensed, err := DecodeStorySense(req.Body)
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
	for _, stage := range []struct {
		frame int
		name  string
		at    int64
	}{{2823, "return", 28000}, {2840, "network", 30000}, {2873, "finish", 36000}} {
		inputs = append(inputs, input{stage.frame, len(inputs), game.Event{ID: "scan/" + stage.name, Type: "restoration.scan.elapsed", Data: map[string]any{"stage": stage.name, "atUnixMilli": stage.at}}})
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
	t.Parallel()
	bindings, err := restorationBindings()
	if err != nil {
		t.Fatal(err)
	}
	if len(bindings) != 10 || bindings["riksis"] != (StorySensorKey{0xb41e2f1d, 2, 3}) {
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

// Native ship deployment enables this authored object at generation1. The
// subsequent network objective must also deliver its generation2 disable;
// the live negative run received only the objective update and could not deploy.
