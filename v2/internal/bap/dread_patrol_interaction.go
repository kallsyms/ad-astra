package bap

import (
	"context"
	"fmt"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// A beacon's native 80802140 revision survives an object replacement. Trial7
// observed generation2 echoing the previous generation's accepted revision1
// without another Square press. Use the shared object's bounded generation
// calculation for the new inactive interaction challenge as well. Ordinary
// effects and frozen publication retries retain the already issued challenge.
func dreadPatrolInteractionProject(ordinary func(context.Context, *activityInstance, game.Command, map[string]any) error) func(context.Context, *activityInstance, game.Command, map[string]any) error {
	return func(ctx context.Context, activity *activityInstance, command game.Command, state map[string]any) error {
		if command.Type != "encounter.activate" || (command.Objective != "current" && command.Objective != "retry" && command.Objective != "committed-retry") {
			return ordinary(ctx, activity, command, state)
		}
		id := command.Type + "/" + command.Objective + "/" + command.ID
		if activity.storyApplied[id] || activity.storyPending[id] != nil {
			return activity.projectStoryCommands(ctx, id, nil)
		}
		commands, err := dreadPatrolEffects(command, state)
		if err != nil {
			return err
		}
		session := activity.sockets[0]
		if session == nil {
			return errStoryStreamPending
		}
		session.mu.Lock()
		if session.selectedCore == nil || session.selectedCore.Catalog != "dread-patrol" {
			session.mu.Unlock()
			return errStoryStreamPending
		}
		commands, err = dreadPatrolInteractionCommands(session.selectedCore, commands)
		session.mu.Unlock()
		if err != nil {
			return err
		}
		return activity.projectStoryCommands(ctx, id, commands)
	}
}

func dreadPatrolInteractionCommands(core *selectedAccountCore, commands []storySensorCommand) ([]storySensorCommand, error) {
	commands = append([]storySensorCommand(nil), commands...)
	prepared := core.prepareMissionCommands()
	for index, command := range commands {
		if command.Registry != dreadPatrolMission || command.Family != 4 {
			continue
		}
		beacon := false
		for _, definition := range dreadPatrolBeacons {
			beacon = beacon || command.Name == definition.Name
		}
		if !beacon {
			continue
		}
		key, err := command.sensorKey("dread-patrol")
		if err != nil {
			return nil, err
		}
		old, _ := prepared.core.MissionAuthority[key].(ObjectInitialState)
		result, err := prepared.apply(key, command.State, command.Restart, core.MissionClock)
		if err != nil {
			return nil, err
		}
		next, ok := result.Retained.(ObjectInitialState)
		if !ok || next.Generation < 0 {
			return nil, fmt.Errorf("dread patrol beacon has no object authority")
		}
		revision := max(int32(1), next.Generation)
		for _, argument := range old.Arguments {
			if argument.Filter != nil && argument.Filter.Field2 > revision {
				return nil, fmt.Errorf("dread patrol beacon interaction exceeds its object lifetime")
			}
		}
		next.Arguments = append([]ObjectInitialArgument(nil), next.Arguments...)
		filters := 0
		for argumentIndex, argument := range next.Arguments {
			if argument.Filter == nil {
				continue
			}
			filters++
			filter := *argument.Filter
			if filter.Field0 != ObjectFilterIntrinsicOnly || filter.Reference != nil || filter.Field3 {
				return nil, fmt.Errorf("dread patrol beacon requires an inactive intrinsic interaction")
			}
			filter.Field2 = revision
			next.Arguments[argumentIndex].Filter = &filter
		}
		if filters != 1 {
			return nil, fmt.Errorf("dread patrol beacon requires one interaction challenge")
		}
		commands[index].State = next
	}
	return commands, nil
}
