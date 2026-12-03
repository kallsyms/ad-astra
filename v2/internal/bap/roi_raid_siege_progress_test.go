package bap

import (
	"errors"
	"io"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestROIRaidSiegeOpeningAllocatesOnlyTheInstalledInitialEngine(t *testing.T) {
	var source struct {
		Controllers []struct {
			Key, Name      string
			Config         string `json:"config_tag"`
			Variant, Index int
			Placements     []struct{ Template string }
		}
	}
	loadROIRaidAksisArtifact(t, "roi-raid-siege-source.json.gz", &source)
	commands, handled, err := roiRaidSiegeCommands(game.Command{Type: "encounter.activate", Objective: "siege-opening"},
		map[string]any{"phase": "horizon", "siege": map[string]any{"stage": "turrets"}})
	if err != nil || !handled || len(commands) != 1 {
		t.Fatal("opening did not allocate exactly its physical rig", err)
	}
	command := commands[0]
	matched := false
	for _, row := range source.Controllers {
		if row.Key == "89ee93a7" && row.Variant == 4 && row.Index == 0 && row.Name == command.Name && row.Config == "8179f62e" &&
			len(row.Placements) == 1 && row.Placements[0].Template == "8179f62f" {
			matched = true
		}
	}
	object, valid := command.State.(ObjectInitialState)
	if !matched || !valid || !object.Enabled || !command.Restart || len(object.Arguments) != 1 || !object.Arguments[0].ReportBoundEntity ||
		command.Registry != roiRaidSiegeRegistry || command.Family != 4 || len(command.DeviceTargets) != 0 {
		t.Fatal("opening changed the source rig or guessed a movement/weak-point state", command)
	}
}

func TestROIRaidSiegeOperationalExitMatchesInstalledTrigger(t *testing.T) {
	var source struct {
		Controllers []struct {
			Key, Name string
			Variant   int
			Index     int
			Map       int `json:"map_bubble"`
		}
	}
	loadROIRaidAksisArtifact(t, "roi-raid-encounter-source.json.gz", &source)
	state := map[string]any{"phase": "horizon", "siege": map[string]any{
		"stage": "operational", "meksisDead": true, "installed": []any{true, true, true},
	}}
	commands, handled, err := roiRaidSiegeCommands(game.Command{Type: "encounter.activate", Objective: "siege-operational"}, state)
	if err != nil || !handled || len(commands) != 1 {
		t.Fatal("repaired rig did not arm its one genuine departure producer", err)
	}
	command := commands[0]
	matched := false
	for _, row := range source.Controllers {
		if row.Key == "89ee93a7" && row.Variant == 29 && row.Index == 108 && row.Map == 23 && row.Name == command.Name {
			matched = true
		}
	}
	if !matched || command.Registry != roiRaidSiegeRegistry || command.Family != 29 ||
		command.State != (TriggerInitialState{Enabled: true}) {
		t.Fatal("operational projection differs from the authored exit producer", command)
	}
	for _, stage := range []string{"turrets", "core", "breach", "repair"} {
		state["siege"].(map[string]any)["stage"] = stage
		if _, _, err := roiRaidSiegeCommands(game.Command{Type: "encounter.activate", Objective: "siege-operational"}, state); err == nil {
			t.Fatal("an unearned stage armed the departure producer", stage)
		}
	}
}

func roiRaidSiegeInstallNextPart(t *testing.T, activity *activityInstance, session *Session, phase roiRaidPhaseContract, socket int) {
	t.Helper()
	part := roiRaidSiegeParts[socket]
	key := StorySensorKey{roiRaidSiegeRegistry, 4, part.Index}
	if socket != 0 {
		session.selectedCore.MissionAuthority[key] = ObjectInitialState{Enabled: true, Generation: 8,
			Arguments: []ObjectInitialArgument{{ReportBoundEntity: true}}}
		record := StorySenseRecord{Sensor: key, State: 8, Sequence: uint32(10 + socket), Enabled: true,
			Values: []StoryValue{{Schema: 0x80800478, BoundEntity: &ObjectBoundEntitySenseState{
				HasParent: true, ParentCharacterKey: session.selectedCore.Join.Identity.CharacterKey}}}}
		roiRaidSiegePartPacket(t, activity, session, phase, record, time.Now(), true)
	}
	native := [...]uint16{ROIRaidNativeSocketA, ROIRaidNativeSocketB, ROIRaidNativeSocketC}[socket]
	request := roiRaidSocketRequest(t, session, []uint16{native, ROIRaidNativeSocketUsed}, uint32(70+socket),
		session.selectedCore.Join.Identity.CharacterKey)
	roiRaidDispatchInput(t, activity, session, request)
}

func TestROIRaidSiegeEarnedSocketsArmNativeExitBeforeCompletion(t *testing.T) {
	for _, failWrite := range []bool{false, true} {
		t.Run(map[bool]string{false: "whole-write", true: "failed-write-retry"}[failWrite], func(t *testing.T) {
			// Opening weak points, wall motion and the two Captain outcomes
			// remain disclosed semantic prerequisites. All three acquisitions
			// use the native F4 translator; accepted sockets and exit use the
			// encoded ordinary incident adapter. No siege.install/departed
			// semantic event is supplied directly by this test.
			activity, session, phase := roiRaidSiegeSocketFixture(t, 0, time.Now())
			connection := session.conn.(*storyPartialWriteConn)
			connection.fail = false
			if err := activity.projectROIRaid(t.Context(), game.Command{ID: "initial-exit-disabled", Type: "objective.activate", Objective: "horizon"}, activity.game.Snapshot().State); err != nil {
				t.Fatal(err)
			}
			key := StorySensorKey{roiRaidSiegeRegistry, 29, 108}
			if session.selectedCore.MissionAuthority[key] != (TriggerInitialState{}) {
				t.Fatal("combat entry armed the exit before repairing the rig")
			}
			crossing := NewSelectedAccountRequest(session.serviceToken, SAIncident,
				triggerIncidentBody(t, session.selectedCore.Join.Identity.CharacterKey, key), 0)
			for socket := range 3 {
				roiRaidDispatchInput(t, activity, session, crossing)
				if activity.game.Snapshot().State["phaseCleared"] == true {
					t.Fatal("an early crossing replaced a real socket installation")
				}
				if socket == 2 {
					connection.fail = failWrite
				}
				roiRaidSiegeInstallNextPart(t, activity, session, phase, socket)
			}
			state := activity.game.Snapshot().State
			if state["siege"].(map[string]any)["stage"] != "operational" || state["phaseCleared"] == true || state["phase"] != "horizon" {
				t.Fatal("actual final socket did not await the separate native departure", state["siege"])
			}
			if failWrite {
				roiRaidDispatchInput(t, activity, session, crossing)
				if activity.game.Snapshot().State["phaseCleared"] == true {
					t.Fatal("an unwritten exit request authorized departure")
				}
				connection.fail = false
				if err := activity.drain(t.Context()); err != nil {
					t.Fatal("ordinary retry could not arm the original departure trigger", err)
				}
			}
			armed, published := session.selectedCore.MissionAuthority[key].(TriggerInitialState)
			if !published || !armed.Enabled || armed.ActivationTick <= 0 {
				t.Fatalf("earned third socket left the actual native exit disabled: authority=%#v pending=%v", armed, activity.game.Snapshot().Pending)
			}
			// The isolated input fixture intentionally has no investment DB.
			// Its real earned quest-credit outbox remains pending separately.
			if err := activity.input(t.Context(), session, crossing); err != nil && !errors.Is(err, io.ErrClosedPipe) && !errors.Is(err, errStoryStreamPending) {
				t.Fatal(err)
			}
			if state := activity.game.Snapshot().State; state["phase"] != "horizon-trench" || state["completed"] == true {
				t.Fatal("genuine armed crossing did not leave only the earned Siege phase", state["phase"])
			}
		})
	}
}
