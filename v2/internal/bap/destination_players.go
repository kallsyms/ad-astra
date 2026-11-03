package bap

import (
	"fmt"
	"slices"
)

// activeAmbientCharacters identifies roster membership independently of client
// loading State. Connected membership owns a player instance; reservation
// can outlive its departure and does not keep that instance active.
func (core *selectedAccountCore) activeAmbientCharacters() [20]uint64 {
	var characters [20]uint64
	connected := core.Membership.Counters[0]
	for group, member := range core.Membership.Slots {
		if connected != nil && *connected&(1<<group) == 0 {
			continue
		}
		if member.DisconnectReason != nil && *member.DisconnectReason != towerDisconnectNone {
			continue
		}
		identity, err := ParseSelectedAccountJoinIdentity(member.Identity)
		if err == nil {
			characters[group] = identity.CharacterKey
		}
	}
	return characters
}

// mergeMembership retires ambient player instance state only on an observed
// roster departure. Omitted fields and loading-state changes retain it. The
// old identity may remain in a disconnected slot; a subsequent rejoin must not
// inherit that instance's object tokens or sensed sequence.
func (core *selectedAccountCore) mergeMembership(delta towerMembership) {
	before := core.activeAmbientCharacters()
	mergeTowerMembership(&core.Membership, delta)
	if core.Catalog == "" || core.Role == SelectedAccountPrimaryStream {
		return
	}
	after := core.activeAmbientCharacters()
	departed := map[uint64]bool{}
	for _, character := range before {
		if character != 0 {
			departed[character] = true
		}
	}
	for _, character := range after {
		delete(departed, character)
	}
	for key, value := range core.MissionAuthority {
		player, ok := value.(missionPlayerState)
		if ok && key.Key == 0xeaaf16e2 && key.Variant == 12 && departed[player.CharacterKey] {
			delete(core.MissionAuthority, key)
			delete(core.Senses, key)
			delete(core.PlayerSenseOwners, key)
		}
	}
	for key, owner := range core.PlayerSenseOwners {
		if departed[owner] {
			delete(core.Senses, key)
			delete(core.PlayerSenseOwners, key)
		}
	}
}

// Established sensor authority owns player placement. For a fresh ambient
// registry, the existing membership roster supplies initial slots (retail
// Ishtar solo and Patrol occupied admission). This bounded initializer does
// not alias the twenty membership groups into sixteen authored player slots.
func (core *selectedAccountCore) ambientPlayerCharacters(slots int) ([20]uint64, error) {
	var characters [20]uint64
	roster := core.activeAmbientCharacters()
	active := map[uint64]bool{}
	for _, character := range roster {
		if character != 0 {
			active[character] = true
		}
	}
	assigned := map[uint64]bool{}
	for key, value := range core.MissionAuthority {
		player, ok := value.(missionPlayerState)
		if !ok || key.Key != 0xeaaf16e2 || key.Variant != 12 || key.Index < 0 || key.Index >= slots {
			continue
		}
		if player.CharacterKey != 0 && !active[player.CharacterKey] {
			continue
		}
		characters[key.Index] = player.CharacterKey
		if player.CharacterKey != 0 {
			if assigned[player.CharacterKey] {
				return characters, fmt.Errorf("ambient character occupies multiple retained sensors")
			}
			assigned[player.CharacterKey] = true
		}
	}
	for group, character := range roster {
		if character == 0 || assigned[character] {
			continue
		}
		if group >= slots || characters[group] != 0 {
			return characters, fmt.Errorf("ambient player lacks a retained sensor assignment")
		}
		characters[group] = character
		assigned[character] = true
	}
	return characters, nil
}

func (core *selectedAccountCore) localAmbientPlayerIndex() (int, error) {
	characters, err := core.ambientPlayerCharacters(16)
	if err != nil {
		return 0, err
	}
	for slot, character := range characters[:16] {
		if character != 0 && character == core.Join.Identity.CharacterKey {
			return slot, nil
		}
	}
	return 0, fmt.Errorf("ambient observation has no admitted player sensor")
}

func (core *selectedAccountCore) ambientPlayerRecord(key StorySensorKey, character uint64, resetAuthority, initializeSense bool) PlayerSensorRecord {
	authority := initialPlayerSensorState(character)
	// Native +70 is a required signed scalar. Its semantic name remains
	// unresolved; independent Ishtar source/preload/commit and Patrol source
	// full initialization all use -1, including occupied player slots.
	authority.Unknown70 = -1
	if retained, ok := core.MissionAuthority[key].(missionPlayerState); ok && retained.CharacterKey == character {
		authority = retained.PlayerSensorState
	}
	player := initialPlayerSensorRecord(authority, resetAuthority, initializeSense)
	if live, ok := core.Senses[key]; ok && live.PlayerState != nil && character != 0 && core.PlayerSenseOwners[key] == character {
		state := *live.PlayerState
		authority.Core, authority.Adjustments, authority.LevelMetric = state.Core, state.Adjustments, state.LevelMetric
		authority.Unknown38, authority.Unknown39, authority.Unknown3A = state.Unknown38, state.Unknown39, state.Unknown3A
		player.Authority = &authority
		// C06 supplies state and sequence, not the S05 UnknownFlag. Do not
		// invent that metadata or reset a buffer containing live feedback.
		player.Sense = nil
	}
	return player
}

// Retain and acknowledge only the admitted ambient player's changed shared
// fields. Both primary and world managers report readiness; acknowledging just
// the primary leaves native Patrol waiting at arrival (July30 frames13742/13744).
// Server identity, object ownership and instance flags never come from C06.
func (core *selectedAccountCore) observeAmbientPlayer(key StorySensorKey) bool {
	if core.Role == SelectedAccountPrimaryStream || key.Variant != 12 {
		return false
	}
	character := core.Join.Identity.CharacterKey
	player := core.ambientPlayerRecord(key, character, true, false)
	if player.Authority == nil || core.PlayerSenseOwners[key] != character {
		return false
	}
	next := *player.Authority
	if old, ok := core.MissionAuthority[key].(missionPlayerState); ok &&
		old.Core == next.Core && old.LevelMetric == next.LevelMetric &&
		old.Unknown38 == next.Unknown38 && old.Unknown39 == next.Unknown39 && old.Unknown3A == next.Unknown3A &&
		slices.Equal(old.Adjustments, next.Adjustments) {
		return false
	}
	core.retainMissionSensorState(key, missionPlayerState{next})
	return true
}
