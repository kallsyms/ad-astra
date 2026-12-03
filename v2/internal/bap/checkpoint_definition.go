package bap

import (
	"fmt"
	"slices"
	"time"
)

// Scene reconstruction and encounter eligibility belong to mission policy.
// The membership/reset handshake is shared and retains its independent client
// readiness, ownership, publication-receipt and generation checks.
type checkpointDefinition struct {
	Scene              checkpointScenePolicy
	Admission          ActivityAdmissionLayout
	Wipe               StorySensorKey
	RetryType          string
	Countdown          time.Duration
	Reset              func(*selectedAccountCore, string) error
	ManagedRestriction bool
	RestoreLifetime    *checkpointLifetimeRestore
}

func (d checkpointDefinition) lifecycle(body []byte, resume bool) ([]byte, error) {
	controller := StorySensorKey{d.Admission.Registry, 16, d.Admission.Lifetime}
	body, err := checkpointSceneLifecycleFor(body, d.Scene, controller, d.Wipe, resume)
	if err != nil || !d.ManagedRestriction && d.RestoreLifetime == nil {
		return body, err
	}
	parsed, err := parseSensorInitializationRecords(body)
	if err != nil {
		return nil, err
	}
	for index, record := range parsed.Records {
		if record.Key == controller && d.RestoreLifetime != nil {
			life, err := readActivityLifetimeRecord(record.initialSensorRecord)
			if err != nil {
				return nil, err
			}
			life.PhaseIndex = d.RestoreLifetime.PhaseIndex
			life.PhaseHash = d.RestoreLifetime.PhaseHash
			if d.RestoreLifetime.SpawnGroupName != 0 {
				life.SpawnOverrideSlice = d.Scene.Index
				life.SpawnGroupName = d.RestoreLifetime.SpawnGroupName
			}
			parsed.Records[index].initialSensorRecord, err = life.record(true)
			if err != nil {
				return nil, err
			}
		}
		if record.Key != d.Wipe || !d.ManagedRestriction {
			continue
		}
		state, err := readHardWipeRecord(record.initialSensorRecord)
		if err != nil {
			return nil, err
		}
		parsed.Records[index].initialSensorRecord, err = state.withRespawnRestriction(false).record(true)
		if err != nil {
			return nil, err
		}
	}
	return marshalSensorStream(parsed.Header, parsed.Records)
}

// Checkpoint support is an activity capability. Encounter-specific policy is
// registered with the activity; the wire lifecycle never selects by its name.
type missionCheckpointPolicy struct {
	DirectorScenes []string
	Lifetime       func(int32) ActivityLifetimeState
	Roster         checkpointRosterSource
	RetryType      string
	Countdown      time.Duration
	Scenes         map[string]checkpointEncounter
	Generate       func(string) ([]byte, error)
	Reset          func(*selectedAccountCore, string) error
}

type checkpointRosterSource uint8

const (
	checkpointRosterUnavailable checkpointRosterSource = iota
	checkpointMatchmakingRoster
	checkpointAdmittedRoster
)

type checkpointScenePolicy struct {
	Index           int32
	Registry        uint32
	EntryPhaseIndex int32
	// Optional authored spawn-point group. Zero preserves the activity default.
	SpawnGroupName uint32 `json:"SpawnPointName"`
}

// The lifetime controller constrains native spawn selection to this named
// group in the current slice. The client still chooses a safe authored point.
func (p checkpointScenePolicy) applySpawnOverride(life *ActivityLifetimeState) {
	if p.SpawnGroupName != 0 && p.SpawnGroupName != EmptyDefinitionHash {
		life.SpawnOverrideSlice, life.SpawnGroupName = p.Index, p.SpawnGroupName
	}
}

type checkpointEncounter struct {
	Scene     checkpointScenePolicy
	Phases    []string
	Lifetimes map[string]checkpointLifetimeRestore
}

// A retained script phase can resume farther into the same reconstructed
// scene. Validate its generated entry controller first, then restore only the
// authored phase and optional named spawn group before publishing Initial or
// Playing. Activities without this policy retain the existing entry lifetime.
type checkpointLifetimeRestore struct {
	PhaseIndex     int32
	PhaseHash      uint32
	SpawnGroupName uint32
}

func (a *activityInstance) checkpointPolicy() *missionCheckpointPolicy {
	if a == nil {
		return nil
	}
	definition, _ := a.activityDefinition()
	return definition.Checkpoints
}

func missionCheckpointScene(kind, scene string) (checkpointScenePolicy, bool) {
	definition, ok := activityDefinitionByKind(kind)
	if !ok || definition.Checkpoints == nil {
		return checkpointScenePolicy{}, false
	}
	encounter, ok := definition.Checkpoints.Scenes[scene]
	return encounter.Scene, ok
}

func missionCheckpointPhase(kind, scene, phase string) bool {
	definition, ok := activityDefinitionByKind(kind)
	if !ok || definition.Checkpoints == nil {
		return false
	}
	return definition.Checkpoints.supports(scene, phase)
}

func (policy *missionCheckpointPolicy) supports(scene, phase string) bool {
	if policy == nil {
		return false
	}
	encounter, ok := policy.Scenes[scene]
	return ok && slices.Contains(encounter.Phases, phase)
}

func missionCheckpointDefinition(kind, scene, phase string) (checkpointDefinition, error) {
	activity, ok := activityDefinitionByKind(kind)
	if !ok || activity.Checkpoints == nil {
		return checkpointDefinition{}, fmt.Errorf("activity %q has no checkpoint policy", kind)
	}
	return checkpointDefinitionFor(activity, scene, phase)
}

func (a *activityInstance) checkpointDefinition(scene, phase string) (checkpointDefinition, error) {
	activity, ok := a.activityDefinition()
	if !ok || activity.Checkpoints == nil {
		return checkpointDefinition{}, fmt.Errorf("activity %q has no checkpoint policy", a.kind)
	}
	return checkpointDefinitionFor(activity, scene, phase)
}

func checkpointDefinitionFor(activity activityDefinition, scene, phase string) (checkpointDefinition, error) {
	kind := activity.Kind
	policy := activity.Checkpoints
	encounter, ok := policy.Scenes[scene]
	if !ok || !slices.Contains(encounter.Phases, phase) {
		return checkpointDefinition{}, fmt.Errorf("unsupported checkpoint encounter %s/%s/%s", kind, scene, phase)
	}
	if policy.RetryType == "" || policy.Countdown <= 0 || policy.Generate == nil || policy.Reset == nil ||
		(policy.Roster != checkpointMatchmakingRoster && policy.Roster != checkpointAdmittedRoster) {
		return checkpointDefinition{}, fmt.Errorf("incomplete checkpoint policy for %q", kind)
	}
	definition := checkpointDefinition{
		Scene: encounter.Scene, RetryType: policy.RetryType,
		Countdown: policy.Countdown, Reset: policy.Reset,
		ManagedRestriction: activity.RespawnRestriction != nil,
	}
	if restored, present := encounter.Lifetimes[phase]; present {
		definition.RestoreLifetime = &restored
	}

	authored, err := destinationPackageScene(activity.Catalog, definition.Scene.Index)
	if err != nil {
		return definition, err
	}
	definition.Admission, err = destinationAdmissionLayout(authored)
	if err != nil {
		return definition, err
	}
	wipe, err := authored.sensorNamed(fmt.Sprintf("%08x", definition.Admission.Registry), "hard_wipe_globals", 34)
	if err != nil {
		return definition, err
	}
	definition.Wipe, err = wipe.sensorKey()
	return definition, err
}

// Forget attempt-local authority and observations after a successful unload.
// The scoreboard keeps its world clock and reward receipt across reconstruction.
func (core *selectedAccountCore) clearCheckpointScene(scene packageSceneDefinition) error {
	for _, def := range scene.Sensors {
		if !core.ownsSensorResource(def) {
			continue
		}
		key, err := def.sensorKey()
		if err != nil {
			return err
		}
		if key == core.scoreboardSensorKey() {
			continue // Preserve the same world's cumulative clock and reward receipt.
		}
		delete(core.MissionAuthority, key)
		delete(core.SensorAuthority, key)
		delete(core.Senses, key)
		delete(core.passengerSenseRetired, key)
		delete(core.VisitedSensors, key)
		delete(core.PlayerSenseOwners, key)
		delete(core.squadGenerationProofs, key)
		delete(core.actorGenerationProofs, key)
		for committed := range core.freshSquadSenseGenerations {
			if committed.Sensor == key {
				delete(core.freshSquadSenseGenerations, committed)
			}
		}
		for committed := range core.freshActorSenseGenerations {
			if committed.Sensor == key {
				delete(core.freshActorSenseGenerations, committed)
			}
		}
		for committed := range core.freshObjectSenses {
			if committed.Sensor == key {
				delete(core.freshObjectSenses, committed)
			}
		}
		for index, committed := range core.freshRaidDispenserSenses {
			if committed.Sensor == key {
				delete(core.freshRaidDispenserSenses, index)
			}
		}
	}
	core.respawnRestrictionFloor = 0
	core.respawnRestrictionReady = nil
	core.respawnRestrictionArrival = nil
	return nil
}

// Player and scoreboard records are supplied by the admission owner. Only
// the common registry's timer belongs to that supplement: encounter timers
// use the same family and must remain in scene initialization.
func checkpointReservedSensor(key StorySensorKey, commonRegistry uint32) bool {
	return key.Variant == 12 || key.Variant == 15 || key.Variant == 17 && key.Key == commonRegistry
}
