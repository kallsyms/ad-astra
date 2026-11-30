package bap

import (
	"context"
	"encoding/binary"
	"fmt"
)

// EntitySlotMask is the three 4096-bit pools carried by S00 and C14. C14
// returns unused indices, unlike C1a, which purges replicated entity authority.
// Native 008df400 removes these bits from its free cache after sending C14.
type EntitySlotMask [entityMaskBytes]byte

func parseEntitySlotMask(body []byte) (EntitySlotMask, error) {
	if len(body) != entityMaskBytes {
		return EntitySlotMask{}, fmt.Errorf("invalid entity slot mask length %d", len(body))
	}
	return EntitySlotMask(body), nil
}

// Room locks protect allocation ownership. Keep departed owners until the
// native recovery query/claim transfers their slots; departure alone does not
// prove that other clients have stopped referring to their entities.
type entitySlotOwners map[*Session]EntitySlotMask

func (owners *entitySlotOwners) retain(peer *Session, mask []byte) {
	if *owners == nil {
		*owners = make(entitySlotOwners)
	}
	owned := (*owners)[peer]
	for i, b := range mask {
		owned[i] |= b
	}
	(*owners)[peer] = owned
}

func (owners *entitySlotOwners) transfer(peer *Session, mask []byte) {
	for previous, owned := range *owners {
		for i, b := range mask {
			owned[i] &^= b
		}
		if owned == (EntitySlotMask{}) {
			delete(*owners, previous)
		} else {
			(*owners)[previous] = owned
		}
	}
	owners.retain(peer, mask)
}

func (owners entitySlotOwners) release(peer *Session, allocated *[entityMaskBytes]byte, returned EntitySlotMask) error {
	owned := owners[peer]
	for i, b := range returned {
		if b&allocated[i]&^owned[i] != 0 {
			return fmt.Errorf("entity slot return includes another manager's allocation")
		}
	}
	for i, b := range returned {
		allocated[i] &^= b
		owned[i] &^= b
	}
	if owned == (EntitySlotMask{}) {
		delete(owners, peer)
	} else {
		owners[peer] = owned
	}
	return nil
}

func (s *Session) updateSelectedEntitySlots(ctx context.Context, req SelectedAccountRequest) (bool, error) {
	var count int
	var returned EntitySlotMask
	if req.Kind == SAAllocateEntityIndices {
		if len(req.Body) != 4 {
			return true, fmt.Errorf("invalid entity allocation request")
		}
		count = int(int32(binary.BigEndian.Uint32(req.Body) ^ 0x80000000))
		if count < 1 || count > 4096 {
			return true, fmt.Errorf("invalid entity allocation count")
		}
	} else {
		var err error
		returned, err = parseEntitySlotMask(req.Body)
		if err != nil {
			return true, err
		}
	}
	var (
		grant []byte
		err   error
		row   SelectedAccountResponse
	)
	for {
		s.mu.Lock()
		var group *missionGroup
		if s.selectedCore != nil {
			group = s.selectedCore.MissionGroup
		}
		s.mu.Unlock()
		if group != nil {
			group.mu.Lock()
		}
		s.mu.Lock()
		if s.selectedCore != nil && s.selectedCore.MissionGroup != group {
			s.mu.Unlock()
			if group != nil {
				group.mu.Unlock()
			}
			continue
		}
		grant, err = s.updateSelectedEntitySlotsLocked(group, count, returned)
		if err == nil && count != 0 {
			row = s.towerBubble.generatedResponse(req.ServiceToken, 0, grant)
		}
		s.mu.Unlock()
		if group != nil {
			group.mu.Unlock()
		}
		break
	}
	if err != nil || count == 0 {
		return true, err
	}
	return true, s.sendGeneratedAccountResponses(ctx, []SelectedAccountResponse{row})
}

func (s *Session) updateSelectedEntitySlotsLocked(group *missionGroup, count int, returned EntitySlotMask) ([]byte, error) {
	core := s.selectedCore
	if core == nil {
		return nil, fmt.Errorf("entity slot request before admission")
	}
	allocated := &core.Allocated
	var owners entitySlotOwners
	if group != nil {
		room := group.rooms[core.MissionRoomKey]
		if room == nil || room.cores[s] != core {
			return nil, fmt.Errorf("entity slot request from retired mission manager")
		}
		if room.entityOwners == nil {
			room.entityOwners = make(entitySlotOwners)
		}
		allocated, owners = &room.allocated, room.entityOwners
	}
	if count == 0 {
		if owners != nil {
			if err := owners.release(s, allocated, returned); err != nil {
				return nil, err
			}
		} else {
			for i, b := range returned {
				allocated[i] &^= b
			}
		}
		core.Allocated = *allocated
		return nil, nil
	}
	grant, err := allocateWorldEntities(allocated, [3]int{count, 0, 0})
	if err == nil {
		if owners != nil {
			owners.retain(s, grant)
		}
		core.Allocated = *allocated
	}
	return grant, err
}
