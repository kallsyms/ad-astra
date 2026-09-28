package bap

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

var errStoryStreamPending = errors.New("mission service is not available yet")

func (a *activityInstance) project(ctx context.Context, command game.Command) error {
	if a.kind == "devils-lair" {
		return a.projectDevilsLair(ctx, command)
	}
	commands, err := storyEffectCommands(command.Type + "/" + command.Objective)
	if err != nil {
		return err
	}
	return a.projectStoryCommands(ctx, command.Type+"/"+command.Objective+"/"+command.ID, commands)
}

// The activity mutex serializes mission commands. Build and validate the whole
// effect before committing authority or consuming output contexts. Retained
// state is committed before the send; reconnect snapshots recover that state.
func (a *activityInstance) projectStoryCommands(ctx context.Context, id string, commands []storySensorCommand) error {
	if a.storyApplied[id] {
		return nil
	}
	type pendingStream struct {
		target   *Session
		commands *missionCommandPreparation
		wire     towerBubbleState
	}
	type pendingPublication struct {
		role      int
		stream    *pendingStream
		builder   missionPublicationStages
		stages    []missionPublicationStage
		responses []SelectedAccountResponse
	}
	var publications []*pendingPublication
	pending := map[int]*pendingStream{}
	for _, command := range commands {
		if command.Role < 1 || command.Role > len(a.sockets) {
			return fmt.Errorf("invalid mission role %d", command.Role)
		}
		target := a.sockets[command.Role-1]
		if target == nil || target.closed.Load() {
			return fmt.Errorf("%w: role %d", errStoryStreamPending, command.Role)
		}
		p := pending[command.Role]
		if p == nil {
			target.mu.Lock()
			if target.selectedCore == nil {
				target.mu.Unlock()
				return fmt.Errorf("mission role %d has not joined", command.Role)
			}
			prepared := target.selectedCore.prepareMissionCommands()
			clock := *target.restorationWire()
			clock.advanceSensorClock(time.Now())
			prepared.core.MissionClock = clock.sensorSequence
			target.mu.Unlock()
			p = &pendingStream{target: target, commands: prepared}
			pending[command.Role] = p
		}
		key, err := command.sensorKey(a.kind)
		if err != nil {
			return err
		}
		var state missionSensorState
		if command.PlayerTokens != nil {
			player := p.commands.core.currentMissionPlayer(key)
			player.ObjectTokens = append([]uint32(nil), (*command.PlayerTokens)...)
			state = missionPlayerState{player}
			p.commands.retain(key, state)
		} else {
			p.commands.core.MissionClock++
			result, applyErr := p.commands.apply(key, command.State, command.Restart, p.commands.core.MissionClock)
			state, err = result.Publication, applyErr
			if err != nil {
				return err
			}
		}
		record, err := state.record(false)
		if err != nil {
			return err
		}
		// A role switch is an explicit application barrier, even when a
		// later command returns to the previous service stream.
		if len(publications) == 0 || publications[len(publications)-1].role != command.Role {
			publications = append(publications, &pendingPublication{role: command.Role, stream: p})
		}
		publication := publications[len(publications)-1]
		if err := publication.builder.add(key, record); err != nil {
			return err
		}
	}
	for _, publication := range publications {
		var err error
		publication.stages, err = publication.builder.build()
		if err != nil {
			return err
		}
	}
	var locked []*pendingStream
	for role := 1; role <= len(a.sockets); role++ {
		p := pending[role]
		if p == nil {
			continue
		}
		p.target.mu.Lock()
		locked = append(locked, p)
		if p.target.closed.Load() || p.target.selectedCore == nil || p.target.selectedCore.Join.ServiceToken != p.commands.core.Join.ServiceToken {
			for _, held := range locked {
				held.target.mu.Unlock()
			}
			return fmt.Errorf("%w: owner changed before commit", errStoryStreamPending)
		}
	}
	// Other handlers may advance a stream while its commands are prepared.
	// Reserve against fresh locked counters, not the earlier clock snapshot.
	for _, p := range locked {
		p.wire = *p.target.restorationWire()
	}
	for _, publication := range publications {
		p := publication.stream
		for _, stage := range publication.stages {
			response, err := stage.response(&p.wire, p.target.serviceToken)
			if err != nil {
				for _, held := range locked {
					held.target.mu.Unlock()
				}
				return err
			}
			publication.responses = append(publication.responses, response)
		}
	}
	for _, p := range locked {
		p.commands.commit(p.target.selectedCore)
		wire := p.target.restorationWire()
		wire.sensorSequence, wire.responseContext = p.wire.sensorSequence, p.wire.responseContext
	}
	for _, p := range locked {
		p.target.mu.Unlock()
	}
	if a.storyApplied == nil {
		a.storyApplied = map[string]bool{}
	}
	a.storyApplied[id] = true
	for _, publication := range publications {
		target := publication.stream.target
		responses := target.projectStrikeWorldRows(publication.responses)
		if err := target.sendSelectedAccountResponsesAndWait(ctx, responses); err != nil {
			return err
		}
		if err := target.publishStrikeRows(ctx, responses, false); err != nil {
			return err
		}
	}
	return nil
}

type missionPlayerState struct{ PlayerSensorState }

func (s missionPlayerState) record(reset bool) (initialSensorRecord, error) {
	return (PlayerSensorRecord{Reset: reset, Authority: &s.PlayerSensorState}).marshal()
}
func (core *selectedAccountCore) currentMissionPlayer(key StorySensorKey) PlayerSensorState {
	character := core.PlayerCharacterKey
	if character == 0 {
		character = core.Join.Identity.CharacterKey
	}
	player := initialPlayerSensorState(character)
	if retained, ok := core.MissionAuthority[key].(missionPlayerState); ok {
		player = retained.PlayerSensorState
	}
	if sensed, ok := core.Senses[key]; ok && sensed.PlayerState != nil {
		live := sensed.PlayerState
		player.Core, player.Adjustments, player.Level = live.Core, live.Adjustments, live.Level
		player.Unknown38, player.Unknown39, player.Unknown3A = live.Unknown38, live.Unknown39, live.Unknown3A
	}
	return player
}
