package bap

import (
	"fmt"
	"time"
)

// InitialActivityLoad identifies the server-requested cinematic load protocol.
// Idle destinations begin from their ordinary global insertion instead.
type InitialActivityLoad uint8

const (
	InitialActivityLoadIdle InitialActivityLoad = iota
	InitialActivityLoadCinematic
)

// ActivityGlobalDefinition contains authored package/catalog identity, not an
// admitted player's state. The controller reference may change during play;
// CurrentReference overrides the initial values when the owner has one.
type ActivityGlobalDefinition struct {
	ActivityIndex                  int16
	ActivityIdentifier             string
	BubbleCount                    int32
	DisabledBubbles                []int
	InitialLoad                    InitialActivityLoad
	InitialInsertion               int32
	InitialSpawnHash               uint32
	PrimaryChecksum, WorldChecksum uint32
	InitialVariables               []ActivityVariable
	ResolverControl                int8
	// HasGameplayStatistics initializes the admission statistic vectors;
	// later statistic updates own their values and layout.
	HasGameplayStatistics bool
	// GameplayClockInitiallyPaused defers a fresh gameplay clock's origin
	// until its first committed Playing publication.
	GameplayClockInitiallyPaused bool
}

type ActivityGlobalInputs struct {
	Role             SelectedAccountStreamRole
	InstanceTime     time.Time
	CurrentReference *worldReference
	CharacterGlobals CharacterActivityGlobals
}

func (d ActivityGlobalDefinition) State(in ActivityGlobalInputs) (GlobalActivityState, error) {
	if len(d.ActivityIdentifier) > 40 || d.BubbleCount < 0 || d.BubbleCount > 64 || in.InstanceTime.Unix() < 0 {
		return GlobalActivityState{}, fmt.Errorf("invalid global activity definition or instance time")
	}
	s := GlobalActivityState{Unknown00: true, Unknown01: true, BubbleCount: d.BubbleCount, ReferenceIndex: d.InitialInsertion, ReferenceHash: d.InitialSpawnHash, ResourceChecksum: d.PrimaryChecksum, Unknown60: true, Unknown518: EmptyDefinitionHash, WorldServerTime: uint64(in.InstanceTime.Unix()), Descriptor: ActivityDescriptor{Unknown01: d.ResolverControl, ResolvedIndex: d.ActivityIndex, CheckpointOrdinal: -1, IdentifierHash: EmptyDefinitionHash}, ActiveActivityIndex: d.ActivityIndex, Unknown62A: -1, Unknown62C: -1}
	copy(s.ActivityIdentifier[:], d.ActivityIdentifier)
	for i := range s.BubbleStates {
		s.BubbleStates[i] = -1
		if i < int(d.BubbleCount) {
			s.BubbleStates[i] = 0
		}
	}
	for _, i := range d.DisabledBubbles {
		if i < 0 || i >= int(d.BubbleCount) {
			return s, fmt.Errorf("disabled bubble outside activity")
		}
		s.BubbleStates[i] = -1
	}
	if in.Role == SelectedAccountPrimaryStream {
		s.Variables = append(s.Variables, d.InitialVariables...)
		s.Variables = append(s.Variables, in.CharacterGlobals.Variables()...)
	} else {
		s.ResourceChecksum = d.WorldChecksum
		s.ReferenceIndex, s.ReferenceHash = 0, 0
	}
	if ref := in.CurrentReference; ref != nil {
		s.ReferenceIndex = ref.Ordinal
		s.ReferenceHash = ref.Hash
	}
	return s, nil
}

func activityBoolean(key uint32, value bool) ActivityVariable {
	return ActivityVariable{key, &ActivityVariableValue{Schema: activityVariableBoolean, Boolean: value}}
}
func activityReal(key uint32, value float32) ActivityVariable {
	return ActivityVariable{key, &ActivityVariableValue{Schema: activityVariableReal, Real: value}}
}
func activityByteArray(key uint32, value [16]int8) ActivityVariable {
	return ActivityVariable{key, &ActivityVariableValue{Schema: activityVariableBytes16, Bytes: value}}
}
func patrolInitialVariables() []ActivityVariable {
	return append([]ActivityVariable{activityBoolean(activityVariableFirstPlay, true)}, missionObjectiveVariables()...)
}

func missionObjectiveVariables() []ActivityVariable {
	// Authored initializer80a585c5; these are objective types/parameters, not
	// anonymous packed bytes. Values occupy16 signed slots in schema80804376.
	return []ActivityVariable{activityByteArray(activityVariableObjectiveType, [16]int8{4, 3, 4, 3, 4, 4, 3}), activityByteArray(activityVariableObjectiveParameter, [16]int8{1, 1, 1, 1, 1, 1, 1})}
}

func activityGlobalDefinition(selection DirectorSelection) (ActivityGlobalDefinition, error) {
	entry, ok := activityDefinitions[selection]
	if !ok {
		return ActivityGlobalDefinition{}, fmt.Errorf("global activity definition unavailable for %v", selection)
	}
	return activityGlobalDefinitionFromEntry(selection, entry)
}

func activityGlobalDefinitionFromEntry(selection DirectorSelection, entry activityDefinition) (ActivityGlobalDefinition, error) {
	d := entry.Global
	// Callers own their mutable slices.
	d.DisabledBubbles = append([]int(nil), d.DisabledBubbles...)
	d.InitialVariables = append([]ActivityVariable(nil), d.InitialVariables...)
	if installed, found := installedStrikeActivities[d.ActivityIndex]; found && installed.Selection == selection {
		variables, err := installedStrikeInitialVariables(installed.VariableInitializer, d.InitialVariables)
		if err != nil {
			return ActivityGlobalDefinition{}, err
		}
		variables, err = installedStrikeOverlayVariables(installed.VariableOverlays, variables)
		if err != nil {
			return ActivityGlobalDefinition{}, err
		}
		d.InitialVariables = variables
	}
	// Cinematic-only activities have explicitly empty statistic vectors.
	// A story that starts by loading a cinematic still owns gameplay statistics.
	d.HasGameplayStatistics = !isCinematicActivityType(selection.ActivityType)
	// Story/strike gameplay and cinematic-only admissions begin at zero. Social
	// and patrol clocks are already running and require a publication-time sample.
	switch selection.ActivityType {
	case directorActivityTypeStory, directorActivityTypeStrike, directorActivityTypeStrikePlaylist, directorActivityTypeNightfall, directorActivityTypeCinematic, directorActivityTypeHangarCinematic, directorActivityTypeMoonRaid:
		d.GameplayClockInitiallyPaused = true
	}
	return d, nil
}
