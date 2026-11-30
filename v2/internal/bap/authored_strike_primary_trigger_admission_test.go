package bap

import (
	"testing"
	"testing/synctest"
)

func TestAuthoredStrikePrimaryTriggerRequiresCurrentAdmission(t *testing.T) {
	t.Parallel()
	for _, name := range []string{
		"owned", "unpublished", "unowned", "withdrawn", "unstarted", "foreign selection",
		"pending load", "old player load", "old core load", "pre-respawn getter",
	} {
		t.Run(name, func(t *testing.T) {
			activity, session, scenes, body := primaryTriggerOccurrenceContext(t)
			core := session.selectedCore
			switch name {
			case "unpublished":
				core.Published = false
			case "unowned":
				session.selectedCoreOwned = false
			case "withdrawn":
				core.PeerWithdrawn = true
			case "unstarted":
				core.Story.Started = false
			case "foreign selection":
				core.Selection.ActivityHash ^= 1
			case "pending load":
				core.Load.GoalPhase = 2
			case "old player load":
				key := core.primaryPlayerSensorKey()
				player := core.Senses[key]
				player.LoadEpoch ^= 1
				core.Senses[key] = player
			case "old core load":
				core.Load.Epoch ^= 1
			case "pre-respawn getter":
				core.respawnRestrictionFloor = core.Senses[core.primaryPlayerSensorKey()].Sequence
				core.respawnRestrictionReady = nil
			}
			if err := activity.authoredStrikeInput(t.Context(), session, SelectedAccountRequest{Kind: SAIncident, Body: body}, scenes); err != nil {
				t.Fatal(err)
			}
			want := float64(0)
			if name == "owned" {
				want = 1
			}
			if got := activity.game.Snapshot().State["triggers"]; got != want {
				t.Fatalf("trigger count=%v, want %v for %s", got, want, name)
			}
		})
	}
}

// Use the registered mission and actual selected writer, but call the common
// adapter directly so a mission-specific wrapper cannot conceal a regression.
func TestAuthoredStrikePrimaryTriggerUsesWrittenController(t *testing.T) {
	t.Parallel()
	for _, pending := range []string{"unwritten enable", "unrelated VO"} {
		t.Run(pending, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				trial := newShadowAVTrial(t)
				activity, session := trial.serving.activity, trial.serving.sessions[1]
				scenes, err := shadowCallSpec().resolve()
				if err != nil {
					t.Fatal(err)
				}
				floor := func(enabled bool) []storySensorCommand {
					return []storySensorCommand{{Role: 1, Registry: shadowCallSpire, Name: "pt_floor00_start", Family: 29, State: TriggerInitialState{Enabled: enabled}}}
				}
				if pending == "unwritten enable" {
					if err := activity.projectStoryCommands(trial.serving.ctx, "shared-floor-off", floor(false)); err != nil {
						t.Fatal(err)
					}
				}
				commands := floor(true)
				if pending == "unrelated VO" {
					commands = []storySensorCommand{primarySequenceCommand(0xbe7daf71, "cdm_hel_010_010_seq", 0)}
				}
				trial.serving.connections[1].fail.Store(true)
				if err := activity.projectStoryCommands(trial.serving.ctx, pending, commands); err == nil {
					t.Fatal("control did not fail the selected write")
				}
				request := gateLordOptionalTriggerRequest(t, session, shadowAVFloor, 700)
				activity.mu.Lock()
				inputErr := activity.authoredStrikeInput(trial.serving.ctx, session, request, scenes)
				activity.cancelMissionDeadline()
				activity.mu.Unlock()
				want := float64(1)
				if pending == "unrelated VO" {
					want = 2
				}
				if got := activity.game.Snapshot().State["musicStage"]; got != want {
					t.Fatalf("stage=%v, want %v with %s; input error=%v", got, want, pending, inputErr)
				}
				if pending == "unwritten enable" && inputErr != nil {
					t.Fatal("unpublished trigger attempted to drain", inputErr)
				}
				trial.serving.connections[1].fail.Store(false)
				if err := activity.projectStoryCommands(trial.serving.ctx, pending, commands); err != nil {
					t.Fatal(err)
				}
				if err := activity.drain(trial.serving.ctx); err != nil {
					t.Fatal(err)
				}
				activity.cancelMissionDeadline()
				trial.floor(701)
				trial.music(2)
			})
		})
	}
}
