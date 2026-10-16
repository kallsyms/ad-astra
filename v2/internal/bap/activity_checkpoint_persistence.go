package bap

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/game"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

// Called under resourcePublishMu, after authenticated lease validation and before
// constructing the first core. Selection alone lacks the client's launch choice.
func (s *Session) prepareCheckpointAdmission(ctx context.Context, main *Session, selection DirectorSelection, characterKey uint64, definition *ActivityGlobalDefinition) (int8, error) {
	policy := activityDefinitions[selection].Checkpoints
	if policy == nil || len(policy.DirectorScenes) == 0 || s.selectedAccountStreamRole() != SelectedAccountPrimaryStream {
		return -1, nil
	}
	main.mu.Lock()
	lease, leased := main.activityServiceLeases[s.id]
	a := main.activity
	main.mu.Unlock()
	if !leased || lease.RequestedActivity == nil {
		return -1, nil
	}
	if a == nil || a.game == nil {
		return -1, fmt.Errorf("checkpoint admission has no mission")
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	requested := lease.RequestedActivity.CheckpointOrdinal
	if a.checkpointAdmission != nil {
		requested = *a.checkpointAdmission
	} else {
		if a.sockets[0] != nil {
			return -1, fmt.Errorf("checkpoint intent arrived after mission admission")
		}
		ownerAccount, ownerCharacter, ownerKnown := a.ownerIdentity()
		if !ownerKnown {
			return -1, fmt.Errorf("checkpoint admission has no authenticated character")
		}
		character, err := s.server.Store.Character(ctx, ownerCharacter)
		if err != nil {
			return -1, err
		}
		expected, err := strconv.ParseUint(character.RuntimeKeyHex, 16, 64)
		if err != nil || expected != characterKey {
			return -1, fmt.Errorf("checkpoint admission character differs from launch owner")
		}
		if requested < -1 || int(requested) >= len(policy.DirectorScenes) {
			return -1, fmt.Errorf("checkpoint ordinal exceeds mission policy")
		}
		if requested >= 0 {
			if _, ok := policy.Scenes[policy.DirectorScenes[requested]]; !ok || policy.Lifetime == nil {
				return -1, fmt.Errorf("checkpoint scene policy incomplete")
			}
		}
		award := db.ActivityAward{InstanceID: a.id, EventID: "checkpoint-admission", AccountID: ownerAccount, CharacterID: ownerCharacter, CompletedAtUnixMilli: time.Now().UnixMilli(), Checkpoint: &db.CheckpointMutation{Operation: db.CheckpointAdmit, Ordinal: int(requested), LaunchStartedAtUnixNano: a.startedAt.UnixNano()}}
		receipt, _, err := s.server.Store.ApplyActivityAward(ctx, award)
		if err != nil {
			return -1, err
		}
		requested = int8(receipt.Checkpoint.Ordinal)
		phase := ""
		if requested >= 0 {
			phase = policy.DirectorScenes[requested]
		}
		if err := a.game.Dispatch(ctx, game.Event{ID: "checkpoint-admission", Type: "activity.checkpoint.admitted", Data: map[string]any{"phase": phase}}); err != nil {
			return -1, err
		}
		a.checkpointAdmission = resourcePointer(requested)
	}
	if requested >= 0 {
		scene, ok := policy.Scenes[policy.DirectorScenes[requested]]
		if !ok {
			return -1, fmt.Errorf("checkpoint has no authored scene")
		}
		definition.InitialInsertion = scene.Scene.Index
		// The lifetime spawn override chooses the authored encounter entry group.
		definition.InitialSpawnHash = EmptyDefinitionHash
	}
	return requested, nil
}

// Earned objective commands are persisted before delivery and carry their
// original timestamp. The existing immutable award receipt supplies exactly-once
// mutation while the checkpoint's instance epoch rejects retired outboxes.
func (a *activityInstance) persistMissionCheckpoint(ctx context.Context, command game.Command) error {
	if a.checkpointAdmission == nil {
		return nil
	}
	policy := a.checkpointPolicy()
	if policy == nil || len(policy.DirectorScenes) == 0 {
		return nil
	}
	operation := db.CheckpointAdvance
	ordinal := -1
	if command.Type == "objective.activate" {
		for i, phase := range policy.DirectorScenes {
			if phase == command.Objective {
				ordinal = i
				break
			}
		}
		if ordinal < 0 {
			return nil
		}
	} else if command.Type == "activity.complete" {
		operation = db.CheckpointComplete
	} else {
		return nil
	}
	primary := a.sockets[0]
	if primary == nil || primary.server == nil || primary.server.Store == nil {
		return fmt.Errorf("checkpoint persistence owner unavailable")
	}
	ownerAccount, ownerCharacter, ownerKnown := a.ownerIdentity()
	if !ownerKnown {
		return fmt.Errorf("checkpoint character unavailable")
	}
	receipt, _, err := primary.server.Store.ApplyActivityAward(ctx, db.ActivityAward{InstanceID: a.id, EventID: "checkpoint/" + command.ID, AccountID: ownerAccount, CharacterID: ownerCharacter, CompletedAtUnixMilli: command.IssuedAtUnixMilli, Checkpoint: &db.CheckpointMutation{Operation: operation, Ordinal: ordinal}})
	if err != nil {
		return err
	}
	if receipt.Checkpoint == nil || !receipt.Checkpoint.Applied {
		return nil
	}
	binding, _ := investment.CheckpointPolicy(a.kind)
	main := primary.associatedMain()
	if main == nil {
		return fmt.Errorf("checkpoint history publication owner unavailable")
	}
	return main.pushInventoryAndHistory(ctx, ownerCharacter, binding.HistorySlots)
}
