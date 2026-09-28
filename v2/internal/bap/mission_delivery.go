package bap

import (
	"context"
	"fmt"
	"log/slog"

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
	parentKey, characterKey, err := ownedInvestmentKeys(ctx, s.server.Store, cid)
	if err != nil {
		return err
	}
	awards, err := s.server.Store.PendingActivityAwards(ctx, cid)
	if err != nil {
		return err
	}
	for _, award := range awards {
		payload, err := ProjectCharacterInventory(ctx, s.server.Store, cid, 0)
		if err != nil {
			return err
		}
		list, err := ParseResourceListPayload(payload)
		if err != nil {
			return err
		}
		refs, err := s.server.Store.ListSelectedItemReferences(ctx, cid)
		if err != nil {
			return err
		}
		var destinations []db.SelectedItemReferenceInput
		var entries []SelectedReferenceEntry
		nextOrder := 0
		for _, item := range award.Items {
			// The package layout owns inventory ranges (ships123, special
			// weapons103). Never infer a bucket from a captured slot number.
			layout, ok := investment.InventoryLayout(investment.BucketHash(item.Bucket))
			if !ok || layout.Shared || layout.Capacity <= 0 {
				return fmt.Errorf("unsupported activity reward bucket %q", item.Bucket)
			}
			start, end := layout.Start, layout.Start+layout.Capacity
			slots, count, err := missionRewardReferenceSlotsInRange(list, refs, 1, start, end)
			if err != nil {
				slog.Warn("mission reward remains pending", "instance_id", award.InstanceID, "error", err)
				return nil
			}
			meta0, meta1 := 1, count
			ref := db.SelectedItemReferenceInput{CharacterID: cid, RuntimeKeyHex: item.RuntimeKeyHex, RawBAPKind: item.RawBAPKind, Slot: slots[0], SelectedCount: count + 1, Meta0: &meta0, Meta1: &meta1, Source: "mission-reward-delivery"}
			destinations = append(destinations, ref)
			refs = append(refs, db.SelectedItemReference{Slot: ref.Slot, SelectedCount: ref.SelectedCount})
			nextOrder = max(nextOrder, count+1)
			key, err := parseHexUint64(item.RuntimeKeyHex)
			if err != nil {
				return err
			}
			kind, m0, m1 := uint16(item.RawBAPKind), int32(meta0), int32(meta1)
			entries = append(entries, SelectedReferenceEntry{Slot: ref.Slot, Key: &key, Kind: &kind, Meta: [3]*int32{&m0, &m1, nil}})
			zeroKey, noKind, zero := uint64(0), uint16(0x7fff), int32(0)
			entries = append(entries, SelectedReferenceEntry{Slot: item.SelectedRef.Slot, Key: &zeroKey, Kind: &noKind, Meta: [3]*int32{&zero, &zero, nil}})
		}
		body, err := BuildSelectedReferenceDeltaBody(uint32(nextOrder), entries)
		if err != nil {
			return err
		}
		delivered, err := s.server.Store.DeliverActivityAward(ctx, award.InstanceID, award.EventID, cid, destinations)
		if err != nil {
			return err
		}
		if !delivered {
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
		for _, field := range []int{5, 11} {
			body, err = setSchemaPath(body, metadata, SchemaSelectedCharacter, field)
			if err != nil {
				return err
			}
		}
		payload, err = (ResourceList{Parents: []ResourceParent{{Type: ResourceParentInvestment, Key: parentKey, Sequence: s.nextResourceSeq(ctx), Children: []ResourceChild{{Token: selectedCharacterSummaryChildToken, Key: characterKey, Body: body}}}}}).MarshalPayload()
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
