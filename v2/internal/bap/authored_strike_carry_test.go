package bap

import (
	"fmt"
	"math"
	"testing"
)

func echoCarryTrial(t *testing.T) (*activityInstance, map[string]any, authoredStrikeSpec, map[int32]resolvedStrikeScene) {
	t.Helper()
	spec := echoChamberSpec()
	scenes, err := spec.resolve()
	if err != nil {
		t.Fatal(err)
	}
	const character uint64 = 0x2000000011f35ec8
	core := &selectedAccountCore{Catalog: "echo-chamber", ClientSceneInitialized: true,
		Admission: &ActivityAdmissionLayout{Registry: storyCommonRegistry, FirstPlayer: 5, PlayerSlots: 16},
		MissionAuthority: map[StorySensorKey]missionSensorState{
			{storyCommonRegistry, 12, 5}: missionPlayerState{initialPlayerSensorState(character)},
		}}
	for _, carry := range spec.Carries {
		if carry.Scene != "campus" {
			continue
		}
		scene, err := destinationPackageScene(spec.Catalog, 168)
		if err != nil {
			t.Fatal(err)
		}
		pickup, err := scene.sensorNamed(fmt.Sprintf("%08x", carry.Registry), carry.Object, 4)
		if err != nil {
			t.Fatal(err)
		}
		pickupKey, _ := pickup.sensorKey()
		filter, err := scene.sensorNamed(fmt.Sprintf("%08x", carry.Registry), carry.HolderFilter, 33)
		if err != nil {
			t.Fatal(err)
		}
		filterKey, _ := filter.sensorKey()
		interaction, err := scene.sensorNamed(fmt.Sprintf("%08x", carry.Registry), carry.Interaction, 4)
		if err != nil {
			t.Fatal(err)
		}
		interactionKey, _ := interaction.sensorKey()
		core.MissionAuthority[pickupKey] = ObjectInitialState{Enabled: carry.ID == "southern_deposit_0_carry", Generation: 7,
			Arguments: []ObjectInitialArgument{{ReportBoundEntity: true}}}
		core.MissionAuthority[filterKey] = ObjectFilterState{}
		authority := initialFilteredInteraction(filterKey)
		authority.Enabled, authority.Generation = false, 9
		authority.Arguments[0].Filter.Field2 = 1
		core.MissionAuthority[interactionKey] = authority
	}
	snapshot := map[string]any{"scene": "campus", "phase": "southern_charge", "southernGate": float64(0),
		"carryRevisions": map[string]any{"southern_deposit_0_carry": float64(2)},
		"objects": map[string]any{"southern_deposit_0_carry": map[string]any{
			"hasLiveEntity": true, "hasParent": true, "generation": float64(7), "authorityGeneration": float64(7),
			"parentCharacterKey": "2000000011f35ec8", "parentPlayerSensor": map[string]any{
				"registry": float64(storyCommonRegistry), "family": float64(12), "index": float64(5)},
		}},
	}
	return &activityInstance{sockets: [4]*Session{{selectedCore: core}}}, snapshot, spec, scenes
}

func TestAuthoredCarryPickupDropRepickupAndAuthorityWithdrawal(t *testing.T) {
	t.Parallel()
	activity, snapshot, spec, scenes := echoCarryTrial(t)
	core := activity.sockets[0].selectedCore
	carry := spec.Carries[0]
	witness := snapshot["objects"].(map[string]any)[carry.ID].(map[string]any)
	for _, step := range []struct {
		name     string
		revision int32
		held     bool
	}{
		{"pickup", 2, true}, {"drop", 3, false}, {"repickup", 4, true},
	} {
		t.Run(step.name, func(t *testing.T) {
			witness["hasParent"] = step.held
			snapshot["carryRevisions"].(map[string]any)[carry.ID] = float64(step.revision)
			commands, err := activity.authoredStrikeCarryCommands(snapshot, spec.Carries, scenes, nil)
			if err != nil || len(commands) != 2 {
				t.Fatal("carry did not update its exact filter and interaction", commands, err)
			}
			filter := commands[0].State.(ObjectFilterState)
			interaction := commands[1].State.(ObjectInitialState)
			if commands[0].Name != carry.HolderFilter || commands[1].Name != carry.Interaction ||
				interaction.Enabled != step.held || interaction.Arguments[0].Filter.Field2 != step.revision ||
				interaction.Arguments[0].Filter.Field3 {
				t.Fatal("incorrect carried-object acknowledgement authority", commands)
			}
			if step.held {
				if len(filter.Predicates) != 1 || filter.Predicates[0] != (PlayerSensorReferenceFilterPredicate{
					Player: SensorReference{storyCommonRegistry, 12, 5}}) {
					t.Fatal("socket was not restricted to the full-key parent", filter)
				}
			} else if len(filter.Predicates) != 0 {
				t.Fatal("drop retained holder permission", filter)
			}
			for _, command := range commands {
				key, err := command.sensorKey(spec.Catalog)
				if err != nil {
					t.Fatal(err)
				}
				core.MissionAuthority[key] = command.State
				if _, err := command.State.record(false); err != nil {
					t.Fatal("carry update cannot be serialized", err)
				}
			}
			repeated, err := activity.authoredStrikeCarryCommands(snapshot, spec.Carries, scenes, nil)
			if err != nil || len(repeated) != 0 {
				t.Fatal("duplicate carry observation changed authority", repeated, err)
			}
		})
	}
	// Roster loss has no new JS report. It must still revoke the already issued
	// interaction using a newer native revision, without mutating its old args.
	var priorKey StorySensorKey
	for key, binding := range scenes[168].bindings {
		if binding.ID == "southern_deposit_0" {
			priorKey = key
		}
	}
	prior, exists := core.MissionAuthority[priorKey].(ObjectInitialState)
	if !exists {
		t.Fatal("first socket binding missing")
	}
	delete(core.MissionAuthority, StorySensorKey{storyCommonRegistry, 12, 5})
	commands, err := activity.authoredStrikeCarryCommands(snapshot, spec.Carries, scenes, nil)
	if err != nil || len(commands) != 2 {
		t.Fatal("roster removal failed to withdraw carry authority", commands, err)
	}
	revoked := commands[1].State.(ObjectInitialState)
	if revoked.Enabled || revoked.Arguments[0].Filter.Field2 != 5 || prior.Arguments[0].Filter.Field2 != 4 {
		t.Fatal("withdrawal retained permission or mutated prior acknowledgement", revoked, prior)
	}
}

func TestAuthoredCarryRejectsStaleUnknownOrUnrequestedParent(t *testing.T) {
	t.Parallel()
	for _, trial := range []struct {
		name   string
		mutate func(*selectedAccountCore, map[string]any, map[string]any)
	}{
		{"old object generation", func(_ *selectedAccountCore, _ map[string]any, witness map[string]any) {
			witness["generation"] = float64(6)
		}},
		{"old authority", func(_ *selectedAccountCore, _ map[string]any, witness map[string]any) {
			witness["authorityGeneration"] = float64(6)
		}},
		{"removed entity", func(_ *selectedAccountCore, _ map[string]any, witness map[string]any) {
			witness["hasLiveEntity"] = false
		}},
		{"different exact key", func(_ *selectedAccountCore, _ map[string]any, witness map[string]any) {
			witness["parentCharacterKey"] = "2000000011f35ec9"
		}},
		{"numeric rounded key", func(_ *selectedAccountCore, _ map[string]any, witness map[string]any) {
			witness["parentCharacterKey"] = float64(0x2000000011f35ec8)
		}},
		{"wrong roster slot", func(_ *selectedAccountCore, _ map[string]any, witness map[string]any) {
			witness["parentPlayerSensor"].(map[string]any)["index"] = float64(6)
		}},
		{"inactive phase", func(_ *selectedAccountCore, snapshot map[string]any, _ map[string]any) { snapshot["phase"] = "guards" }},
		{"different active gate", func(_ *selectedAccountCore, snapshot map[string]any, _ map[string]any) {
			snapshot["southernGate"] = float64(1)
		}},
		{"uninitialized scene", func(core *selectedAccountCore, _ map[string]any, _ map[string]any) {
			core.ClientSceneInitialized = false
		}},
		{"unrequested getter", func(core *selectedAccountCore, _ map[string]any, _ map[string]any) {
			key := StorySensorKey{echoSouthern, 4, 122}
			object := core.MissionAuthority[key].(ObjectInitialState)
			object.Arguments = nil
			core.MissionAuthority[key] = object
		}},
		{"duplicate roster key", func(core *selectedAccountCore, _ map[string]any, _ map[string]any) {
			core.MissionAuthority[StorySensorKey{storyCommonRegistry, 12, 6}] = core.MissionAuthority[StorySensorKey{storyCommonRegistry, 12, 5}]
		}},
	} {
		t.Run(trial.name, func(t *testing.T) {
			activity, snapshot, spec, scenes := echoCarryTrial(t)
			witness := snapshot["objects"].(map[string]any)[spec.Carries[0].ID].(map[string]any)
			trial.mutate(activity.sockets[0].selectedCore, snapshot, witness)
			commands, err := activity.authoredStrikeCarryCommands(snapshot, spec.Carries, scenes, nil)
			if err != nil {
				t.Fatal(err)
			}
			for _, command := range commands {
				if object, ok := command.State.(ObjectInitialState); ok && object.Enabled {
					t.Fatal("invalid parent enabled a deposit", command)
				}
			}
		})
	}
}

func TestCarryInteractionKeepsIssuedRevisionAcrossOrdinaryEffects(t *testing.T) {
	t.Parallel()
	activity, snapshot, spec, scenes := echoCarryTrial(t)
	commands, err := activity.authoredStrikeCarryCommands(snapshot, spec.Carries, scenes, nil)
	if err != nil {
		t.Fatal(err)
	}
	core := activity.sockets[0].selectedCore
	for _, command := range commands {
		key, _ := command.sensorKey(spec.Catalog)
		core.MissionAuthority[key] = command.State
	}
	normal := echoChamberChargeCommands(echoChamberCharges[0], true)
	restored, err := activity.authoredStrikeCarryCommands(snapshot, spec.Carries, scenes, normal)
	if err != nil || len(restored) != 2 || !restored[1].State.(ObjectInitialState).Enabled ||
		restored[1].State.(ObjectInitialState).Arguments[0].Filter.Field2 != 2 {
		t.Fatal("ordinary phase effect reset the issued carry acknowledgement", restored, err)
	}
	filterKey := StorySensorKey{echoSouthern, 33, 240}
	prior := initialFilteredInteraction(filterKey)
	prior.Arguments[0].Filter.Field2 = math.MaxInt32
	_, _, err = carryInteractionAuthority(prior, ObjectFilterState{}, filterKey, SensorReference{}, false, math.MaxInt32)
	if err == nil {
		t.Fatal("carry revocation silently wrapped its native acknowledgement revision")
	}
}

func TestAuthoredCarryAuthorizesReportedFireteamParticipant(t *testing.T) {
	t.Parallel()
	activity, snapshot, spec, scenes := echoCarryTrial(t)
	core := activity.sockets[0].selectedCore
	core.MissionAuthority[StorySensorKey{storyCommonRegistry, 12, 6}] = missionPlayerState{initialPlayerSensorState(0x2000000011f35ec9)}
	witness := snapshot["objects"].(map[string]any)[spec.Carries[0].ID].(map[string]any)
	witness["parentCharacterKey"] = "2000000011f35ec9"
	witness["parentPlayerSensor"].(map[string]any)["index"] = float64(6)
	commands, err := activity.authoredStrikeCarryCommands(snapshot, spec.Carries, scenes, nil)
	if err != nil || len(commands) != 2 || !commands[1].State.(ObjectInitialState).Enabled {
		t.Fatal("another admitted player could not carry the shared charge", commands, err)
	}
	filter := commands[0].State.(ObjectFilterState)
	if len(filter.Predicates) != 1 || filter.Predicates[0] != (PlayerSensorReferenceFilterPredicate{
		Player: SensorReference{storyCommonRegistry, 12, 6}}) {
		t.Fatal("carry permission was assigned to the originating stream instead of its actual parent", filter)
	}
}
