package bap

import (
	"context"
	"encoding/hex"
	"fmt"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestNexusNativeReentrySeedAndSparseQuotaAdvanceActualServitorStage(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	session, activity := newNexusCohortSession(t)
	admitStrikePresentationSceneForTest(t, session)
	spec := nexusSpec()
	scenes, err := spec.resolve()
	if err != nil {
		t.Fatal(err)
	}
	runtime, err := game.OpenDefinition(ctx, t.Name(), "guardian", spec.Definition(), nil)
	if err != nil {
		t.Fatal(err)
	}
	activity.game = runtime
	writerDone := make(chan struct{})
	go func() {
		defer close(writerDone)
		for {
			select {
			case batch := <-session.outbound:
				err := session.writeMessages(batch.messages)
				if batch.done != nil {
					batch.done <- err
				}
			case <-ctx.Done():
				return
			}
		}
	}()
	defer func() { cancel(); <-writerDone }()
	serial := 0
	send := func(kind string, data map[string]any) {
		t.Helper()
		serial++
		if err := runtime.Dispatch(ctx, game.Event{ID: fmt.Sprintf("scene/%d", serial), Type: kind, Data: data}); err != nil {
			t.Fatal(err)
		}
		if err := activity.drain(ctx); err != nil {
			t.Fatal("actual Nexus effect projection", err)
		}
	}
	send("activity.created", nil)
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "engineering"})
	core := session.selectedCore
	if demand := core.MissionAuthority[nexusServitorSenseKey].(SquadSensorState); demand.Generation == nil || *demand.Generation != 1 {
		t.Fatal("initial production engineering encounter differs from native cohort1", demand)
	}
	bodies := nexusCohortNativeBodies(t)
	input := func(frame int, body []byte) {
		t.Helper()
		admitNexusCohortBody(t, session, body)
		if err := activity.authoredStrikeInput(ctx, session, SelectedAccountRequest{Kind: SAKind06,
			ServiceToken: session.serviceToken, Body: body}, scenes); err != nil {
			t.Fatal("actual native input/projection", frame, err)
		}
	}
	// All 142 unchanged native C06 bodies traverse the actual handler, script
	// and effect publisher. Re-entry publishes its new demand through the real
	// mission; no synthetic quota/kill or direct stage assignment substitutes.
	for _, event := range nexusCohortNativeTimeline(t) {
		if event.Event == "authority" {
			if event.Generation != nil && *event.Generation == 2 {
				if core.Senses[nexusServitorSenseKey].Sequence != 39 {
					t.Fatal("old cohort did not reach its exact native highwater")
				}
				send("strike.scene.ready", map[string]any{"id": "commons"})
				send("strike.scene.ready", map[string]any{"id": "engineering"})
				if demand := core.MissionAuthority[nexusServitorSenseKey].(SquadSensorState); demand.Generation == nil || *demand.Generation != 2 {
					t.Fatal("actual re-entry did not publish cohort2", demand)
				}
			}
			continue
		}
		body, err := hex.DecodeString(event.Body)
		if err != nil {
			t.Fatal(err)
		}
		input(event.Frame, body)
		if event.Frame < 6963 && runtime.Snapshot().State["servitorStage"] != float64(1) {
			t.Fatal("seed/live quota advanced Servitor stage", event.Frame)
		}
	}
	state := runtime.Snapshot().State
	if state["servitorStage"] != float64(2) || state["engineeringComplete"] == true || state["phase"] != "servitors" {
		t.Fatal("real sparse final quota did not advance exactly the next Servitor stage", state)
	}
	first := state["squads"].(map[string]any)["servitor_1"].(map[string]any)
	if first["cleared"] != true || first["generation"] != float64(2) || first["completedGeneration"] != float64(2) {
		t.Fatal("production script lost independently received cohort/quota identity", first)
	}
	for _, index := range []int{14, 15} {
		demand := core.MissionAuthority[StorySensorKey{nexusRegistry, 1, index}].(SquadSensorState)
		if demand.DesiredMemberCounts == nil || len(*demand.DesiredMemberCounts) != 1 || (*demand.DesiredMemberCounts)[0] != 1 {
			t.Fatal("next real Servitor demand was not published", index, demand)
		}
	}
	firstGeneration := *core.MissionAuthority[nexusServitorSenseKey].(SquadSensorState).Generation
	input(6963, bodies[6963])
	if runtime.Snapshot().State["servitorStage"] != float64(2) || *core.MissionAuthority[nexusServitorSenseKey].(SquadSensorState).Generation != firstGeneration || len(runtime.Snapshot().Pending) != 0 {
		t.Fatal("duplicate terminal quota restarted a completed Servitor or emitted effects")
	}
}
