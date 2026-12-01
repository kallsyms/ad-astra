package bap

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

// June 16 main 54776/54781: Director initialization after results moves
// pending reward references 163/164 into ordinary gear membership. 00cd is
// also used to inspect summaries, so it must never redeem pending rewards.
func (s *Session) deliverMissionRewardsOnReturn(ctx context.Context) error {
	if s.role != "main" || s.server == nil || s.server.Store == nil {
		return nil
	}
	if a := s.missionInstance(); a != nil {
		a.mu.Lock()
		active := !a.retired && a.sockets[0] != nil && !a.sockets[0].closed.Load()
		postgame := a.game != nil && a.game.Snapshot().State["phase"] == "postgame"
		a.mu.Unlock()
		if active && !postgame {
			return nil
		}
	}
	// With no live activity, this also recovers committed pending rewards on
	// reconnect. No award exists for an unfinished mission.
	cid, err := s.selectedCharacterID(ctx)
	if err != nil {
		return err
	}
	s.questSyncMu.Lock()
	defer s.questSyncMu.Unlock()
	// The transfer transaction survives a failed transport write. Keep its
	// publication dirty on this connection; a reconnect receives current owned
	// inventory through normal login without rerunning the reference transfer.
	if s.missionRewardDelivery[cid] {
		if err := s.publishNativeMissionRewardDelivery(ctx, cid); err != nil {
			return err
		}
	}
	parentKey, characterKey, err := ownedInvestmentKeys(ctx, s.server.Store, cid)
	if err != nil {
		return err
	}
	awards, err := s.server.Store.PendingActivityAwards(ctx, cid)
	if err != nil {
		return err
	}
	for _, award := range awards {
		refs, err := s.server.Store.ListSelectedItemReferences(ctx, cid)
		if err != nil {
			return err
		}
		var destinations []db.SelectedItemReferenceInput
		for _, item := range award.Items {
			// The package layout owns inventory ranges (ships123, special
			// weapons103). Never infer a bucket from a captured slot number.
			layout, ok := investment.InventoryLayout(investment.BucketHash(item.Bucket))
			if !ok || layout.Shared || layout.Capacity <= 0 {
				return fmt.Errorf("unsupported activity reward bucket %q", item.Bucket)
			}
			start, end := layout.Start, layout.Start+layout.Capacity
			slots, err := missionRewardReferenceSlotsInRange(refs, 1, start, end)
			if err != nil {
				slog.Warn("mission reward remains pending", "instance_id", award.InstanceID, "error", err)
				return nil
			}
			meta0 := 1
			ref := db.SelectedItemReferenceInput{CharacterID: cid, RuntimeKeyHex: item.RuntimeKeyHex, RawBAPKind: item.RawBAPKind, Slot: slots[0], Meta0: &meta0, Source: "mission-reward-delivery"}
			destinations = append(destinations, ref)
			refs = append(refs, db.SelectedItemReference{Slot: ref.Slot})
		}
		delivered, err := s.server.Store.DeliverActivityAward(ctx, award.InstanceID, award.EventID, cid, destinations)
		if err != nil {
			return err
		}
		if !delivered {
			continue
		}
		if s.activityBuild() == bapwire.ClientBuildOrbis56578 {
			if s.missionRewardDelivery == nil {
				s.missionRewardDelivery = make(map[string]bool)
			}
			s.missionRewardDelivery[cid] = true
			if err := s.publishNativeMissionRewardDelivery(ctx, cid); err != nil {
				return err
			}
			slog.Info("mission rewards delivered after results", "instance_id", award.InstanceID, "items", len(destinations))
			continue
		}
		// Publish DB-owned equipment and inventory-discovery history alongside
		// the transfer. This includes the intro's first equipped jumpship.
		current, err := ProjectCharacterInventory(ctx, s.server.Store, cid, 0)
		if err != nil {
			return err
		}
		projected, err := ParseResourceListPayload(current)
		if err != nil {
			return err
		}
		var metadata []byte
		for _, parent := range projected.Parents {
			if parent.Type != ResourceParentInvestment || parent.Key != parentKey {
				continue
			}
			for _, child := range parent.Children {
				if child.Token != selectedCharacterSummaryChildToken || child.Key != characterKey {
					continue
				}
				metadata = child.Body
			}
		}
		if metadata == nil {
			return fmt.Errorf("delivered character metadata unavailable")
		}
		body, err := BuildSelectedReferenceEntriesBody(nil)
		if err != nil {
			return err
		}
		// Publish the committed shared counter and membership, including cleared
		// results slots, rather than orders guessed before the delivery transaction.
		for _, field := range []int{3, 5, 11} {
			body, err = setSchemaPath(body, metadata, SchemaSelectedCharacter, field)
			if err != nil {
				return err
			}
		}
		resourceSequence, sequenceErr := s.nextResourceSeq(ctx)
		if sequenceErr != nil {
			return sequenceErr
		}
		payload, err := (ResourceList{Parents: []ResourceParent{{Type: ResourceParentInvestment, Key: parentKey, Sequence: resourceSequence, Children: []ResourceChild{{Token: selectedCharacterSummaryChildToken, Key: characterKey, Body: body}}}}}).MarshalPayload()
		if err != nil {
			return err
		}
		if err = s.enqueueBatchAndWait(ctx, []outboundMessage{outboundEncryptedMessage(MsgResourceList, s.nextAppSeq(ctx), payload)}); err != nil {
			return err
		}
		slog.Info("mission rewards delivered after results", "instance_id", award.InstanceID, "items", len(destinations))
	}
	return nil
}

// Caller holds questSyncMu. A retry publishes current committed owned rows so
// later inventory mutations cannot be rewound by a frozen pre-mutation page.
func (s *Session) publishNativeMissionRewardDelivery(ctx context.Context, characterID string) error {
	sequence, err := s.nextResourceSeq(ctx)
	if err != nil {
		return err
	}
	payload, err := BuildQuestInventoryUpdateForBuild(ctx, s.server.Store, characterID, sequence, nil, false, s.activityBuild())
	if err != nil {
		return err
	}
	if err := s.enqueueBatchAndWait(ctx, []outboundMessage{outboundEncryptedMessage(MsgResourceList, s.nextAppSeq(ctx), payload)}); err != nil {
		return err
	}
	delete(s.missionRewardDelivery, characterID)
	return nil
}
