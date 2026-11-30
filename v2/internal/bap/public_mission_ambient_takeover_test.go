package bap

import (
	"errors"
	"io"
	"reflect"
	"testing"
)

func publicAmbientTakeoverCommand(t *testing.T, world *Session) (storySensorCommand, StorySensorKey) {
	t.Helper()
	core := world.selectedCore
	reference, committed := core.auxiliarySceneReference(nil)
	if !committed || reference == nil {
		t.Fatal("actual public fixture has no committed Current")
	}
	authored, err := destinationPackageScene(core.Catalog, reference.Index)
	if err != nil {
		t.Fatal(err)
	}
	scene := core.PublicWorld.Scenes[reference.Index]
	for _, definition := range authored.Sensors {
		key, err := definition.sensorKey()
		if err != nil || key.Variant != 1 || scene.Squads[key] == nil {
			continue
		}
		state, ok := scene.Authority[key].(SquadSensorState)
		if !ok || state.DesiredMemberCounts == nil {
			continue
		}
		for _, count := range *state.DesiredMemberCounts {
			if count > 0 {
				return storySensorCommand{Role: 2, Registry: key.Key, Name: definition.Name, Family: 1,
					RetainWorld: true, State: SquadSensorState{DesiredMemberCounts: state.DesiredMemberCounts}}, key
			}
		}
	}
	t.Fatal("actual constructor has no positively allocated ambient cohort")
	return storySensorCommand{}, StorySensorKey{}
}

func TestPublicMissionAmbientTakeoverKeepsItsDistinctGeneration(t *testing.T) {
	t.Parallel()
	main, activity, world := admittedPublicMissionAuthority(t)
	command, key := publicAmbientTakeoverCommand(t, world)
	scene := world.selectedCore.PublicWorld.Scenes[0]
	before := scene.Authority[key].(SquadSensorState)
	ambient := scene.Squads[key].AmbientGeneration
	if before.Generation == nil || *before.Generation != ambient {
		t.Fatal("fixture did not retain the original ambient occurrence")
	}
	prepared := world.selectedCore.prepareMissionCommands()
	if prepared.core.PublicWorld != nil {
		t.Fatal("isolated preparation unexpectedly has a writable public world")
	}
	if !world.newPublicMissionCohort(world.selectedCore, key, prepared.core.MissionAuthority[key], command.State) {
		t.Fatal("actual owned ambient occurrence did not qualify initial takeover")
	}
	if err := projectPublicMissionAuthority(t, activity, "take-over-ambient", command); err != nil {
		t.Fatal(err)
	}
	owned := world.selectedCore.MissionAuthority[key].(SquadSensorState)
	if owned.Generation == nil || *owned.Generation != ambient+1 || reflect.DeepEqual(before.SpawnSeed, owned.SpawnSeed) ||
		!reflect.DeepEqual(scene.Authority[key], owned) || scene.Squads[key].AmbientGeneration != ambient {
		t.Fatal("mission takeover failed to separate its allocation from ambient", before, owned)
	}
	if err := projectPublicMissionAuthority(t, activity, "retain-owned-generation", command); err != nil {
		t.Fatal(err)
	}
	if got := world.selectedCore.MissionAuthority[key]; !reflect.DeepEqual(got, owned) {
		t.Fatal("same mission occurrence restarted", owned, got)
	}
	replacement := replacePublicMissionWorld(t, main, world)
	if err := projectPublicMissionAuthority(t, activity, "retain-replaced-generation", command); err != nil {
		t.Fatal(err)
	}
	if got := replacement.selectedCore.MissionAuthority[key]; !reflect.DeepEqual(got, owned) {
		t.Fatal("replacement restarted the distinct mission occurrence", owned, got)
	}
}

func TestPublicMissionAmbientTakeoverRequiresSuccessfulWholeWrite(t *testing.T) {
	t.Parallel()
	_, activity, world := admittedPublicMissionAuthority(t)
	command, key := publicAmbientTakeoverCommand(t, world)
	scene := world.selectedCore.PublicWorld.Scenes[0]
	before := scene.Authority[key]
	connection := world.conn.(*storyPartialWriteConn)
	connection.fail = true
	if err := projectPublicMissionAuthority(t, activity, "failed-ambient-takeover", command); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal("control did not fail the initial takeover write", err)
	}
	if !reflect.DeepEqual(scene.Authority[key], before) {
		t.Fatal("failed takeover changed the replacement baseline")
	}
	plan := activity.storyPending["failed-ambient-takeover"]
	frozen := clonePublicationRows(plan.batches[0].rows)
	connection.fail = false
	if err := projectPublicMissionAuthority(t, activity, "failed-ambient-takeover", command); err != nil {
		t.Fatal(err)
	}
	owned := world.selectedCore.MissionAuthority[key].(SquadSensorState)
	if !reflect.DeepEqual(frozen, plan.batches[0].rows) || !reflect.DeepEqual(scene.Authority[key], owned) ||
		*owned.Generation != scene.Squads[key].AmbientGeneration+1 {
		t.Fatal("takeover retry changed frozen bytes or failed to retain its new occurrence")
	}
}

func TestPublicMissionAmbientTakeoverRejectsUnownedCurrent(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"no-current", "uninitialized", "foreign-world", "stale-prepared-generation"} {
		t.Run(name, func(t *testing.T) {
			main, activity, world := admittedPublicMissionAuthority(t)
			command, key := publicAmbientTakeoverCommand(t, world)
			core := world.selectedCore
			scene := core.PublicWorld.Scenes[0]
			before := scene.Authority[key]
			retained := core.MissionAuthority[key]
			world.mu.Lock()
			restore := func() {}
			switch name {
			case "no-current":
				slot, _ := core.localMembershipGroup()
				original := core.Membership.Slots[slot].Authority
				missing := *original
				missing.Current = nil
				core.Membership.Slots[slot].Authority = &missing
				restore = func() { core.Membership.Slots[slot].Authority = original }
			case "uninitialized":
				core.ClientSceneInitialized = false
				restore = func() { core.ClientSceneInitialized = true }
			case "foreign-world":
				original := core.PublicWorld
				core.PublicWorld = &publicWorldState{Scenes: map[int32]*publicSceneState{0: scene},
					Owners: map[int32]publicSceneOwner{0: {session: main, core: main.selectedCore}}}
				restore = func() { core.PublicWorld = original }
			case "stale-prepared-generation":
				stale := retained.(SquadSensorState)
				stale.Generation = resourcePointer(*stale.Generation + 1)
				retained = stale
			}
			world.mu.Unlock()
			defer func() { world.mu.Lock(); restore(); world.mu.Unlock() }()
			if world.newPublicMissionCohort(core, key, retained, command.State) {
				t.Fatal("unowned or stale ambient occurrence qualified a new allocation")
			}
			if name != "stale-prepared-generation" {
				if err := projectPublicMissionAuthority(t, activity, "unowned-ambient-takeover", command); err == nil {
					t.Fatal("public publication guard admitted the unowned context")
				}
			}
			if !reflect.DeepEqual(scene.Authority[key], before) {
				t.Fatal("rejected takeover changed the public replacement baseline")
			}
		})
	}
}
