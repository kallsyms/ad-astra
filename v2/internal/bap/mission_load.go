package bap

import (
	"context"
	"fmt"
	"maps"
)

// A requested slice change is separate from lifetime/objective authority.
// Keep its membership and global rows together, with the same retry and
// replacement ownership used by mission sensor publications.
type missionLoadContinuation struct {
	target  WorldLoadReference
	started bool
	batch   *storyDeliveryBatch
}

func (c *missionLoadContinuation) finish(ctx context.Context, owner *storyDeliveryOwner) error {
	s := owner.target
	if c.batch == nil || c.batch.receipt.core != owner.core {
		s.mu.Lock()
		if s.closed.Load() || s.selectedCore != owner.core || s.resourceJoinGeneration != owner.generation {
			s.mu.Unlock()
			return fmt.Errorf("%w: mission load owner changed", errStoryStreamPending)
		}
		prepared := *owner.core
		if !c.started {
			if c.target.Index < 0 || c.target.Index > 1022 {
				s.mu.Unlock()
				return fmt.Errorf("mission load slice outside wire range")
			}
			prepared.Load.GoalPhase, prepared.Load.Goal = 2, c.target
			prepared.Membership.Load = prepared.Load.Marshal()
			prepared.Globals.ReferenceIndex, prepared.Globals.ReferenceHash = c.target.Index, c.target.Hash
		}
		wire := *s.restorationWire()
		rows, membership, err := prepared.activityLoadRows(&wire, s.serviceToken)
		if err != nil {
			s.mu.Unlock()
			return err
		}
		receipt := &missionPublicationReceipt{core: owner.core, generation: owner.generation}
		for i := range rows {
			rows[i].missionPublication = receipt
		}
		owner.core.Load, owner.core.Globals, owner.core.Membership = prepared.Load, prepared.Globals, membership
		*s.restorationWire() = wire
		c.started = true
		c.batch = &storyDeliveryBatch{rows: rows, receipt: receipt}
		owner.core.prepareMissionPlayerSequenceLoad(s, receipt, c.target)
		s.mu.Unlock()
	}
	if !c.batch.receipt.written.Load() {
		return s.sendFrozenStoryBatch(ctx, c.batch)
	}
	return nil
}

func (a *activityInstance) projectMissionLoad(ctx context.Context, id string, target WorldLoadReference) error {
	id = "mission-load/" + id
	if a.storyApplied[id] {
		return nil
	}
	if plan := a.storyPending[id]; plan != nil {
		return a.deliverStoryPlan(ctx, id, plan)
	}
	if len(a.storyPending) != 0 {
		return fmt.Errorf("%w: earlier mission publication remains due", errStoryStreamPending)
	}
	s := a.sockets[0]
	if s == nil || s.closed.Load() {
		return errStoryStreamPending
	}
	if err := a.publishDueSensorStatus(s); err != nil {
		return err
	}
	s.mu.Lock()
	core := s.selectedCore
	if core == nil || core.MissionPublishing {
		s.mu.Unlock()
		return errStoryStreamPending
	}
	owner := &storyDeliveryOwner{target: s, core: core, generation: s.resourceJoinGeneration,
		baseline: make(map[StorySensorKey]missionSensorState), initial: maps.Clone(core.SensorAuthority)}
	core.MissionPublishing = true
	s.mu.Unlock()
	load := &missionLoadContinuation{target: target}
	plan := &storyDeliveryPlan{owners: map[int]*storyDeliveryOwner{1: owner}}
	plan.finish = func(ctx context.Context, plan *storyDeliveryPlan) error {
		return load.finish(ctx, plan.owners[1])
	}
	if a.storyPending == nil {
		a.storyPending = make(map[string]*storyDeliveryPlan)
	}
	a.storyPending[id] = plan
	return a.deliverStoryPlan(ctx, id, plan)
}
func (core *selectedAccountCore) activityLoadRows(wire *towerBubbleState, token [8]byte) ([]SelectedAccountResponse, towerMembership, error) {
	globals, err := core.Globals.Marshal()
	if err != nil {
		return nil, towerMembership{}, err
	}
	membership := core.Membership
	membership.Revision++
	wire.global, wire.revision = globals, membership.Revision
	return []SelectedAccountResponse{wire.generatedResponse(token, SAGlobalActivityState, globals), wire.generatedResponse(token, SAReplicateMembership, membership.marshal())}, membership, nil
}
