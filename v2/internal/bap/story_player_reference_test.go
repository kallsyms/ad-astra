package bap

import (
	"fmt"
	"reflect"
	"testing"
)

type explicitPlayerReferenceTestGuard struct{ core *selectedAccountCore }

func (guard explicitPlayerReferenceTestGuard) validateStoryPublication(session *Session, core *selectedAccountCore) error {
	if session.selectedCore != core || core != guard.core {
		return fmt.Errorf("test player reference admission changed")
	}
	return nil
}

func TestStoryExplicitPlayerReferencePreservesNamedHostOnGuestWriter(t *testing.T) {
	for _, preserve := range []bool{false, true} {
		t.Run(fmt.Sprintf("explicit=%v", preserve), func(t *testing.T) {
			activity, source, _, written := resumeAllocationFixture(t)
			core := source.selectedCore
			core.MissionGroupSlot = 1
			host := initialPlayerSensorState(88)
			host.ObjectTokens, host.Unknown44 = []uint32{7, 9}, 1
			command := storySensorCommand{Role: 1, Registry: storyCommonRegistry, Name: "players[0]", Family: 12,
				State: missionPlayerState{host}, PreservePlayerReference: preserve,
				PublicationGuard: explicitPlayerReferenceTestGuard{core: core}}
			hostKey, err := command.sensorKey(core.Catalog)
			if err != nil {
				t.Fatal(err)
			}
			guestKey := StorySensorKey{hostKey.Key, 12, hostKey.Index + 1}
			guest := missionPlayerState{initialPlayerSensorState(77)}
			core.MissionAuthority = map[StorySensorKey]missionSensorState{guestKey: guest}
			if err := activity.projectStoryCommands(t.Context(), "explicit-roster-player", []storySensorCommand{command}); err != nil {
				t.Fatal(err)
			}
			key := guestKey
			if preserve {
				key = hostKey
			}
			record := resumeAllocationRecord(t, <-written, key)
			player, err := parsePlayerSensorRecord(record)
			if err != nil || player.Sense != nil || player.Authority == nil ||
				!reflect.DeepEqual(*player.Authority, host) {
				t.Fatal("ordinary current player publication changed authority or supplied sensed observations", player, err)
			}
			if preserve && !reflect.DeepEqual(core.MissionAuthority[guestKey], guest) {
				t.Fatal("explicit host reference rewrote the guest facade's local player")
			}
			if !preserve && core.MissionAuthority[hostKey] != nil {
				t.Fatal("ordinary players[0] policy stopped following the facade's local player")
			}
		})
	}
}

func TestStoryExplicitPlayerReferenceRejectsMixedOrUnguardedModes(t *testing.T) {
	for _, trial := range []struct {
		name   string
		mutate func(*storySensorCommand)
	}{
		{"missing-guard", func(command *storySensorCommand) { command.PublicationGuard = nil }},
		{"world-stream", func(command *storySensorCommand) { command.Role = 2 }},
		{"wrong-family", func(command *storySensorCommand) { command.Family = 4 }},
		{"untyped-player", func(command *storySensorCommand) { command.State = ObjectInitialState{} }},
		{"empty-character", func(command *storySensorCommand) { command.State = missionPlayerState{} }},
		{"reset", func(command *storySensorCommand) { command.Restart = true }},
		{"resume", func(command *storySensorCommand) { command.ResumeAllocation = true }},
		{"tokens", func(command *storySensorCommand) { command.PlayerTokens = resourcePointer([]uint32{}) }},
		{"actor-arguments", func(command *storySensorCommand) { command.ActorArguments = []ActorRouteArgument{} }},
		{"device-targets", func(command *storySensorCommand) { command.DeviceTargets = []DeviceChannelTarget{} }},
		{"timer", func(command *storySensorCommand) { command.ObjectTimerDeadlineUnixMilli = 1 }},
	} {
		t.Run(trial.name, func(t *testing.T) {
			activity, source, _, written := resumeAllocationFixture(t)
			command := storySensorCommand{Role: 1, Registry: storyCommonRegistry, Name: "players[0]", Family: 12,
				State: missionPlayerState{initialPlayerSensorState(88)}, PreservePlayerReference: true,
				PublicationGuard: explicitPlayerReferenceTestGuard{core: source.selectedCore}}
			trial.mutate(&command)
			if err := activity.projectStoryCommands(t.Context(), "invalid-explicit-player", []storySensorCommand{command}); err == nil {
				t.Fatal("invalid explicit player mode reached native publication")
			}
			if len(written) != 0 || len(source.selectedCore.MissionAuthority) != 0 || len(activity.storyPending) != 0 {
				t.Fatal("rejected player reference changed authority or retained a publication")
			}
		})
	}
}
