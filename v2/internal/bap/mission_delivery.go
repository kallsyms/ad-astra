package bap

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/kallsyms/ad-astra/v2/internal/db"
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
			// Observed starter reward buckets; do not spill into arbitrary
			// selected slots when a bucket is full. Leave the award pending.
			start, end := 0, 0
			switch item.Bucket {
			case "primary":
				start, end = 93, 103
			case "chest":
				start, end = 63, 73
			default:
				return fmt.Errorf("unsupported activity reward bucket %q", item.Bucket)
			}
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
		payload, err = (ResourceList{Parents: []ResourceParent{{Type: ResourceParentInvestment, Key: defaultAccountParentKey, Sequence: s.nextResourceSeq(ctx), Children: []ResourceChild{{Token: selectedCharacterSummaryChildToken, Key: selectedCharacterResourceKey, Body: body}}}}}).MarshalPayload()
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
