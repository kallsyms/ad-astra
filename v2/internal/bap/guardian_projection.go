package bap

import (
	"context"
	"fmt"
	"log/slog"
	"time"
)

func (s *Session) sendGuardianEffect(ctx context.Context, req SelectedAccountRequest, name string) error {
	commands, err := guardianEffectCommands(name)
	if err != nil {
		return err
	}
	unlock, err := s.lockDestinationAdmission(req)
	if err != nil {
		return err
	}
	core := s.selectedCore
	if core == nil || core.Guardian == nil || !s.restorationSent["guardian-gameplay-current"] || s.restorationSent["guardian-effect/"+name] {
		unlock()
		return nil
	}
	// Resolve and validate the entire effect against detached authority and a
	// private wire clock. A later invalid command must consume neither state
	// nor response contexts, including the public-world retained mirror.
	prepared := core.prepareMissionCommands()
	wire := *s.restorationWire()
	responses, err := prepareGuardianEffect(prepared, &wire, req.ServiceToken, commands)
	if err != nil {
		unlock()
		return fmt.Errorf("guardian %s: %w", name, err)
	}
	prepared.commit(core)
	*s.restorationWire() = wire
	// The effect is committed with its retained state before transmission. A
	// network failure retires this stream; refresh regenerates the committed state.
	s.restorationSent["guardian-effect/"+name] = true
	unlock()
	if err := s.sendSelectedAccountResponsesAndWait(ctx, responses); err != nil {
		return err
	}
	slog.Info("Guardian command effect", "effect", name, "commands", len(commands))
	if name == "ship-ready" {
		return s.startGuardianShipLoad(ctx, req)
	}
	return nil
}

func prepareGuardianEffect(prepared *missionCommandPreparation, wire *towerBubbleState, token [8]byte, commands []guardianSensorCommand) ([]SelectedAccountResponse, error) {
	var publication missionPublicationStages
	clock := *wire
	for _, command := range commands {
		key, err := command.sensorKey()
		if err != nil {
			return nil, err
		}
		clock.advanceSensorClock(time.Now())
		result, err := prepared.apply(key, command.State, command.Restart, clock.sensorSequence)
		if err != nil {
			return nil, err
		}
		record, err := result.Publication.record(false)
		if err != nil {
			return nil, err
		}
		if err := publication.add(key, record); err != nil {
			return nil, err
		}
		if err := reserveMissionSequence(&clock, 1); err != nil {
			return nil, err
		}
	}
	stages, err := publication.build()
	if err != nil {
		return nil, err
	}
	var responses []SelectedAccountResponse
	for _, stage := range stages {
		response, err := stage.response(wire, token)
		if err != nil {
			return nil, err
		}
		responses = append(responses, response)
	}
	return responses, nil
}
