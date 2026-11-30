package bap

import (
	"fmt"
	"path/filepath"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// A labelled new-entry stimulus derived from the independently decoded native
// report. Only its producer serial changes; it is not a claimed native event.
func authoredTriggerNewSerial(t *testing.T, body []byte, serial uint32) []byte {
	t.Helper()
	incident, err := DecodeStoryIncident(body)
	if err != nil {
		t.Fatal(err)
	}
	trigger, err := DecodeTriggerIncident(incident)
	if err != nil {
		t.Fatal(err)
	}
	trigger.Header.Serial = serial
	var writer SchemaBitWriter
	for _, write := range []func(*SchemaBitWriter) error{trigger.Header.write, trigger.Player.write, trigger.Sensor.write} {
		if err := write(&writer); err != nil {
			t.Fatal(err)
		}
	}
	writer.WriteUint(uint64(trigger.Unknown48), 32)
	incident.Payload = writer.Bytes()
	result, err := incident.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	return result
}

func primaryTriggerOccurrenceContext(t *testing.T) (*activityInstance, *Session, map[int32]resolvedStrikeScene, []byte) {
	t.Helper()
	activity, primary, _, scenes, body, _ := authoredTriggerReportTestContext(t, true)
	key := StorySensorKey{0xead551eb, 29, 21}
	binding := scenes[0].bindings[key]
	binding.ReportRole = 0
	scenes[0].bindings[key] = binding
	// This fixture changes the captured world reporter into a primary one.
	// Supply that recipient's settled transport and matching native load epoch;
	// the player Ready/Started fields remain the independent captured record.
	player := primary.selectedCore.Senses[primary.selectedCore.primaryPlayerSensorKey()]
	primary.restorationWire().active = true
	primary.restorationWire().sensorEpoch = player.LoadEpoch
	primary.selectedCore.Load.Epoch = player.LoadEpoch
	return activity, primary, scenes, body
}

func TestAuthoredStrikePrimaryTriggerSerialSurvivesReentryAndAllowsNewEntry(t *testing.T) {
	t.Parallel()
	activity, primary, scenes, body := primaryTriggerOccurrenceContext(t)
	input := func(body []byte) {
		t.Helper()
		if err := activity.authoredStrikeInput(t.Context(), primary, SelectedAccountRequest{Kind: SAIncident, Body: body}, scenes); err != nil {
			t.Fatal(err)
		}
	}
	input(body)
	if err := activity.game.Dispatch(t.Context(), game.Event{ID: "reentry", Type: "test.reentry"}); err != nil {
		t.Fatal(err)
	}
	primary.resourceJoinGeneration++
	input(body)
	if got := activity.game.Snapshot().State["triggers"]; got != float64(1) {
		t.Fatal("same primary occurrence acquired a new epoch identity", got)
	}
	newEntry := authoredTriggerNewSerial(t, body, 1584655132)
	input(newEntry)
	input(newEntry)
	if got := activity.game.Snapshot().State["triggers"]; got != float64(2) {
		t.Fatal("repeatable trigger suppressed a genuine new serial or credited its duplicate", got)
	}
	key := StorySensorKey{0xead551eb, 29, 21}
	primary.selectedCore.MissionAuthority[key] = TriggerInitialState{Enabled: false}
	unarmedEntry := authoredTriggerNewSerial(t, body, 1584655133)
	input(unarmedEntry)
	primary.selectedCore.MissionAuthority[key] = TriggerInitialState{Enabled: true}
	input(unarmedEntry)
	if got := activity.game.Snapshot().State["triggers"]; got != float64(3) {
		t.Fatal("unadmitted report poisoned a later enabled occurrence", got)
	}
}

func TestAuthoredStrikePrimaryTriggerLegacyReceiptSurvivesCacheEviction(t *testing.T) {
	t.Parallel()
	for _, trial := range []struct {
		name     string
		id       string
		foreign  bool
		future   bool
		consumed bool
	}{
		{"same occurrence", "strike/1/0/1/0/trigger/find_ghosts/1584655131", false, false, true},
		{"other instance", "strike/1/0/1/0/trigger/find_ghosts/1584655131", true, false, false},
		{"other scene", "strike/1/0/1/8/trigger/find_ghosts/1584655131", false, false, false},
		{"other binding", "strike/1/0/1/0/trigger/finish_approach/1584655131", false, false, false},
		{"other reporter", "strike/1/0/1/0/trigger/find_ghosts/1584655131/world", false, false, false},
		{"uncommitted future", "strike/1/0/1/0/trigger/find_ghosts/1584655131", false, true, false},
		{"malformed epoch", "strike/invalid/0/1/0/trigger/find_ghosts/1584655131", false, false, false},
	} {
		t.Run(trial.name, func(t *testing.T) {
			activity, primary, scenes, body := primaryTriggerOccurrenceContext(t)
			store, err := db.Open(t.Context(), filepath.Join(t.TempDir(), "occurrence.sqlite"), "none")
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = store.Close() })
			definition := game.Definition{Activity: "trigger-report-test", Source: `(function(ctx) {
                ctx.on("activity.created", function() {
                    ctx.state.scene = "skywatch"; ctx.state.sceneEpoch = 2;
                    ctx.state.observationEpoch = 1; ctx.state.triggers = 0;
                });
                ctx.on("strike.trigger", function(event) {
                    if (event.name === "find_ghosts" && event.scene === ctx.state.scene &&
                        event.epoch === ctx.state.sceneEpoch && event.observationEpoch === ctx.state.observationEpoch)
                        ctx.state.triggers++;
                });
            })`}
			runtime, err := game.OpenDefinition(t.Context(), t.Name(), "owner", definition, store)
			if err != nil {
				t.Fatal(err)
			}
			activity.game, activity.id, activity.owner = runtime, t.Name(), "owner"
			primary.server = &Server{Store: store}
			if err := runtime.Dispatch(t.Context(), game.Event{ID: "created", Type: "activity.created"}); err != nil {
				t.Fatal(err)
			}
			prior := runtime
			if trial.foreign {
				prior, err = game.OpenDefinition(t.Context(), t.Name()+"/foreign", "owner", definition, store)
				if err != nil {
					t.Fatal(err)
				}
			}
			if !trial.future {
				// Structural legacy-ledger fixture. It records an unhandled old
				// occurrence without manufacturing a current native callback.
				if err := prior.Dispatch(t.Context(), game.Event{ID: trial.id, Type: "unit.legacy-unhandled"}); err != nil {
					t.Fatal(err)
				}
			}
			for index := range 300 {
				if err := runtime.Dispatch(t.Context(), game.Event{ID: fmt.Sprintf("unit/cache/%d", index), Type: "unit.cache"}); err != nil {
					t.Fatal(err)
				}
			}
			if runtime.Snapshot().Seen[trial.id] {
				t.Fatal("fixture did not evict the legacy occurrence from the diagnostic cache")
			}
			if trial.future {
				if _, err := store.DB().ExecContext(t.Context(), "INSERT INTO game_event_receipts(instance_id,event_id,revision) VALUES(?,?,?)", activity.id, trial.id, runtime.Snapshot().Revision+1); err != nil {
					t.Fatal(err)
				}
			}
			if err := activity.authoredStrikeInput(t.Context(), primary, SelectedAccountRequest{Kind: SAIncident, Body: body}, scenes); err != nil {
				t.Fatal(err)
			}
			want := float64(1)
			if trial.consumed {
				want = 0
			}
			if got := runtime.Snapshot().State["triggers"]; got != want {
				t.Fatal("legacy receipt scope or revision admitted the wrong occurrence", got, want)
			}
			if err := activity.authoredStrikeInput(t.Context(), primary, SelectedAccountRequest{Kind: SAIncident,
				Body: authoredTriggerNewSerial(t, body, 1584655132)}, scenes); err != nil {
				t.Fatal(err)
			}
			if got := runtime.Snapshot().State["triggers"]; got != want+1 {
				t.Fatal("legacy prior serial suppressed a new entry", got, want+1)
			}
		})
	}
}
