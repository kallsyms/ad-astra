package bap

import (
	"encoding/json"
	"fmt"
	"os"
	"testing"
	"testing/synctest"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// Presentation expectations deliberately live outside this route driver. Its
// native input boundaries and registered gameplay route also run under intake
// source and damaging controls without seeding the presentation being assessed.
type aKellAVTrial struct {
	t        *testing.T
	serving  *retailPresentationTrial
	serial   int
	commands []game.Command
}

func newAKellAVTrial(t *testing.T) *aKellAVTrial {
	t.Helper()
	serving := newRetailPresentationTrial(t, retailPresentationOptions{
		Kind: "a-kell-rising", Selection: aKellRisingSelection, Scenes: map[int]int32{1: 8},
	})
	trial := &aKellAVTrial{t: t, serving: serving}
	if serving.activity.selection != aKellRisingSelection || serving.activity.game.Snapshot().ActivityHash != aKellRisingSelection.ActivityHash {
		t.Fatal("registered activity identity differs from the admitted selection")
	}
	trial.send("activity.ready", nil)
	trial.scene("coves", 8)
	return trial
}

func (trial *aKellAVTrial) send(kind string, fields map[string]any) {
	trial.t.Helper()
	trial.serial++
	a := trial.serving.activity
	state := a.game.Snapshot().State
	data := map[string]any{"scene": state["scene"], "epoch": state["sceneEpoch"],
		"observationEpoch": state["observationEpoch"], "sequence": trial.serial, "atUnixMilli": time.Now().UnixMilli()}
	for key, value := range fields {
		data[key] = value
	}
	if err := a.game.Dispatch(trial.serving.ctx, game.Event{ID: fmt.Sprintf("kell-av/%d", trial.serial), Type: kind, Data: data}); err != nil {
		trial.t.Fatal(err)
	}
	trial.drain()
}

func (trial *aKellAVTrial) drain() {
	trial.t.Helper()
	a := trial.serving.activity
	state := a.game.Snapshot().State
	if err := a.game.Drain(trial.serving.ctx, func(command game.Command) error {
		trial.commands = append(trial.commands, command)
		switch command.Type {
		case "activity.complete", "activity.results", "activity.stats", "strike.quest.credit":
			// This explicitly bounded AV driver records these transaction
			// requests; the existing DB quest tests assess eligibility/awards.
			return nil
		default:
			return a.policy.Mission.Project(trial.serving.ctx, a, command, state)
		}
	}); err != nil {
		trial.t.Fatal("actual registered projector/selected writer", err)
	}
}

func (trial *aKellAVTrial) scene(name string, index int32) {
	trial.t.Helper()
	session := trial.serving.sessions[1]
	wire := session.restorationWire()
	wire.current = &bubbleReference{Index: index, Ordinal: index, Hash: EmptyDefinitionHash}
	if _, err := session.selectedCore.buildDestinationSensorSnapshot(index, true, true); err != nil {
		trial.t.Fatal(err)
	}
	clock := wire.sensorClock()
	admitStrikePresentationSceneForTest(trial.t, session)
	wire.restoreSensorClock(clock)
	trial.send("strike.scene.ready", map[string]any{"id": name})
}

func (trial *aKellAVTrial) input(request SelectedAccountRequest) {
	trial.t.Helper()
	session := trial.serving.sessions[1]
	if request.Kind == SAKind06 {
		if _, err := session.destinationCoreSensorFeedback(request); err != nil {
			trial.t.Fatal("actual native feedback", err)
		}
	}
	a := trial.serving.activity
	a.mu.Lock()
	err := a.input(trial.serving.ctx, session, request)
	a.mu.Unlock()
	if err != nil {
		trial.t.Fatal("actual mission input admission", err)
	}
}

func (trial *aKellAVTrial) trigger(name string) {
	trial.t.Helper()
	for _, trigger := range aKellRisingTriggers {
		if trigger.ID != name {
			continue
		}
		scene, err := destinationPackageScene("a-kell-rising", trigger.Map*8)
		if err != nil {
			trial.t.Fatal(err)
		}
		sensor, err := scene.sensorNamed(fmt.Sprintf("%08x", trigger.Registry), trigger.Name, 29)
		if err != nil {
			trial.t.Fatal(err)
		}
		trial.serial++
		request := gateLordOptionalTriggerRequest(trial.t, trial.serving.sessions[1],
			StorySensorKey{trigger.Registry, 29, sensor.Index}, uint32(1000+trial.serial))
		trial.input(request)
		return
	}
	trial.t.Fatal("unknown source trigger", name)
}

func (trial *aKellAVTrial) actor(key StorySensorKey, vitality uint64, retired bool, sequence uint32) {
	trial.t.Helper()
	session := trial.serving.sessions[1]
	authority, ok := session.selectedCore.MissionAuthority[key].(ActorSensorState)
	if !ok || !authority.Enabled || authority.Generation == nil || *authority.Generation <= 0 {
		trial.t.Fatal("actor report lacks its published allocation", key, authority)
	}
	body := aKellRisingActorSense(trial.t, key, uint32(*authority.Generation), sequence, vitality, retired)
	// Rebase only the independently encoded load-epoch prefix, preserving the
	// recovered F2 schema and independently checked actor field values.
	epoch := session.restorationWire().sensorEpoch
	body[0] = epoch >> 1
	body[1] = body[1]&0x3f | (epoch&1)<<7
	trial.input(NewSelectedAccountRequest(session.serviceToken, SAKind06, body, 0))
}

func (trial *aKellAVTrial) cohort(id string) {
	trial.t.Helper()
	for _, plan := range aKellRisingEncounters {
		if plan.ID != id {
			continue
		}
		scene, err := destinationPackageScene("a-kell-rising", plan.MapBubble*8)
		if err != nil {
			trial.t.Fatal(err)
		}
		for _, group := range plan.Groups {
			sensor, err := scene.sensorNamed(fmt.Sprintf("%08x", plan.Registry), group.Name, 1)
			if err != nil {
				trial.t.Fatal(err)
			}
			key := StorySensorKey{plan.Registry, 1, sensor.Index}
			authority := trial.serving.sessions[1].selectedCore.MissionAuthority[key].(SquadSensorState)
			if authority.Generation == nil || authority.DesiredMemberCounts == nil {
				trial.t.Fatal("declared quota boundary lacks published cohort", key)
			}
			counts := make([]int32, len(*authority.DesiredMemberCounts))
			for index, count := range *authority.DesiredMemberCounts {
				counts[index] = int32(count)
			}
			trial.send("strike.squad", map[string]any{"name": group.Name, "generation": *authority.Generation,
				"authorityGeneration": *authority.Generation, "quota": counts, "consumedByTemplate": counts})
		}
		return
	}
	trial.t.Fatal("unknown cohort", id)
}

func TestAKellRisingAVExportWithoutPresentationAssertions(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newAKellAVTrial(t)
		trial.trigger("pikes")
		trial.trigger("pool")
		trial.actor(aKellRisingWalkerKey, 14, false, 100)
		trial.input(aKellRisingRecordedWalkerRequest(t, trial.serving.sessions[1]))
		trial.actor(aKellRisingWalkerKey, 0, true, 101)
		if trial.serving.activity.game.Snapshot().State["walkerDestroyed"] != true {
			t.Fatal("actual native-class witness/newer retirement did not earn Walker")
		}
		trial.cohort("deck")
		trial.scene("dock", 48)
		trial.trigger("skolas-approach")
		skolas := StorySensorKey{aKellRisingDock, 2, 11}
		trial.actor(skolas, 14, false, 200)
		if trial.serving.activity.game.Snapshot().State["dockSkolasRemoved"] == true {
			t.Fatal("nonlethal damage alone acknowledged native escape")
		}
		trial.actor(skolas, 0, true, 201)
		trial.cohort("pursuit")
		trial.trigger("summit")
		trial.cohort("summit-clear")
		trial.scene("den", 184)
		trial.trigger("ledge")
		trial.trigger("den-flee")
		trial.cohort("den-captains")
		for _, id := range []string{"defense-1", "defense-2", "defense-3"} {
			trial.cohort(id)
		}
		time.Sleep(30 * time.Second)
		trial.send("mission.countdown.elapsed", nil)
		counts := make(map[string]int)
		for _, command := range trial.commands {
			counts[command.Type]++
		}
		if counts["activity.complete"] != 1 || counts["activity.results"] != 1 || counts["strike.quest.credit"] != 1 ||
			trial.serving.activity.game.Snapshot().State["phase"] != "postgame" {
			t.Fatal("unasserted presentation route did not preserve one completion/quest request/Results", counts)
		}
		directory := os.Getenv("D1_KELL_AV_EXPORT_DIR")
		if directory == "" {
			return
		}
		if err := os.MkdirAll(directory, 0755); err != nil {
			t.Fatal(err)
		}
		var emissions []map[string]any
		for _, row := range trial.serving.Observations() {
			if row.Refresh {
				continue
			}
			emissions = append(emissions, map[string]any{
				"controller_key": fmt.Sprintf("%08x:5:%d", row.Key.Key, row.Key.Index), "marker": row.State.Marker,
				"arguments": row.State.Arguments, "time_us": row.At.Microseconds(), "header": row.Header,
			})
		}
		for name, value := range map[string]any{
			"runtime": map[string]any{"runtime_kind": "offline_contract_driver", "presentation_emissions": emissions,
				"gameplay_checks": map[string]bool{"completion_once": true, "quest_credit_request_once": true, "results_once": true, "damage_without_retirement_rejected": true},
				"limits": []string{"Actual registered script/adapters/projector/selected writer; constructed native C06 actor and C12 trigger reports plus original native-class Walker report with only its two selected-player keys rebased.",
					"Squad quota boundaries are declared events using current published generations, not a complete native gameplay trace. Completion/quest transaction requests are recorded, not executed by this AV driver.",
					"Virtual test time has no registration to any recording and supplies no acoustic timing grade."}},
			"commands": trial.commands,
		} {
			body, err := json.MarshalIndent(value, "", "  ")
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(directory+"/"+name+".json", append(body, '\n'), 0644); err != nil {
				t.Fatal(err)
			}
		}
	})
}
