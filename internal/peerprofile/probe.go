// Package peerprofile constructs native peer messages from owned session state.
// Wire field boundaries and codecs live separately in worldwire.
package peerprofile

import (
	"fmt"

	"github.com/kallsyms/ad-astra/internal/worldwire"
)

// Compatibility identifies the supported client build. Native 0093e380 derives
// Checksum from the build/version strings; 008970e8 obtains both build words
// from 000b99b4 and supplies protocol selector 5. UnknownActivity00 is shared
// by the activity advertisement and its nested state; its intent is unresolved.
// It is not a Demonware security ID or the join transaction ID.
type Compatibility struct {
	Checksum          uint16
	Build04, Build08  uint32
	Protocol          uint8
	UnknownActivity00 uint64
}

func Retail124Compatibility() Compatibility {
	return Compatibility{Checksum: 0xbe72, Build04: 0xc953, Build08: 0xc953, Protocol: 5, UnknownActivity00: 0x90e7330801f4d000}
}

// Advertisement is the local host's current matchmaking state. It contains no
// captured player, address, host name, or security credential. The owner must
// publish a new snapshot when activity or membership changes.
type Advertisement struct {
	Compatibility Compatibility
	State         worldwire.PeerState
}

// EmptyAdvertisement describes a headless host with no locally controlled
// players. Party capacities follow native 0091b894's unpartitioned policy:
// min(remaining groups, remaining player slots / requested party size).
// Partitioned/team matchmaking needs its own current policy inputs.
func EmptyAdvertisement(activityHash uint32, playerCapacity, groupCapacity uint8) (Advertisement, error) {
	capacity, err := UnpartitionedCapacity(playerCapacity, groupCapacity, nil)
	if err != nil {
		return Advertisement{}, err
	}
	compatibility := Retail124Compatibility()
	state := worldwire.PeerState{
		Unknown00:               compatibility.UnknownActivity00,
		Unknown08:               activityHash,
		Unknown14:               true,
		Unknown1BD:              1, // Native publication validity bit, set by 008aa468.
		AvailablePlayerSlots:    capacity.AvailablePlayerSlots,
		JoinCapacityByPartySize: capacity.JoinCapacityByPartySize,
	}
	return Advertisement{Compatibility: compatibility, State: state}, nil
}

func (a Advertisement) Probe() worldwire.ProbeReplySuffix {
	return worldwire.ProbeReplySuffix{Unknown30: 1, Data: worldwire.ActivityProbeData{
		Unknown00: a.Compatibility.UnknownActivity00,
		Unknown08: a.Compatibility.Checksum,
		Unknown0C: a.Compatibility.Protocol,
		Unknown10: int32(a.Compatibility.Build04),
		Unknown14: int32(a.Compatibility.Build08),
		State:     a.State,
	}}
}

// CapacityState is derived from admitted parties, not from a sampled population.
// The policy is the unpartitioned native 0091b894 branch. Occupied slots and
// group counts are separate limits; each party occupies one group.
type CapacityState struct {
	PartySizeCounts                           [20]uint8
	JoinCapacityByPartySize                   [20]uint8
	OccupiedPlayerSlots, AvailablePlayerSlots uint8
}

func UnpartitionedCapacity(playerCapacity, groupCapacity uint8, parties []uint8) (CapacityState, error) {
	var state CapacityState
	if playerCapacity > 20 || groupCapacity > 20 || len(parties) > int(groupCapacity) {
		return state, fmt.Errorf("peer capacity exceeds native or policy limit")
	}
	for _, size := range parties {
		if size == 0 || size > 20 || int(state.OccupiedPlayerSlots)+int(size) > int(playerCapacity) {
			return CapacityState{}, fmt.Errorf("party exceeds available peer capacity")
		}
		state.PartySizeCounts[size-1]++
		state.OccupiedPlayerSlots += size
	}
	state.AvailablePlayerSlots = playerCapacity - state.OccupiedPlayerSlots
	remainingGroups := groupCapacity - uint8(len(parties))
	for i := range state.JoinCapacityByPartySize {
		state.JoinCapacityByPartySize[i] = min(remainingGroups, state.AvailablePlayerSlots/uint8(i+1))
	}
	return state, nil
}
