package bap

import "fmt"

// The owned Last Array drop-consume callback publishes this observed class.
// Native808029e9 method4 ->00d0ea24 constructs80800cb6, carrying F35
// definition+50 as Target. This is a scoped reconstruction, not a universal
// numeric pickup enum or an alias for collectible1504 inventory rewards.
const incidentAuthoredLootPickup uint16 = 2863

type LootPickupIncident CollectibleIncident

func DecodeLootPickupIncident(in StoryIncident) (LootPickupIncident, error) {
	if len(in.Events) != 1 || in.Events[0] != incidentAuthoredLootPickup || len(in.Arguments) != 0 {
		return LootPickupIncident{}, fmt.Errorf("unsupported authored loot pickup incident")
	}
	x, err := decodeCollectibleContext(in.Payload)
	if err != nil {
		return LootPickupIncident{}, err
	}
	if x.Header.Serial == 0 || x.Header.Subject.Kind != 1 || x.Header.Subject.Key == 0 ||
		x.Actor.CharacterKey != x.Header.Subject.Key || x.Actor.Unknown08 || x.Actor.Unknown09 || x.Actor.Unknown0A ||
		x.Actor.Unknown0B != -1 || x.Actor.NameHashes != [3]uint32{EmptyDefinitionHash, EmptyDefinitionHash, EmptyDefinitionHash} ||
		x.Target == 0 || x.Target == EmptyDefinitionHash {
		return LootPickupIncident{}, fmt.Errorf("authored loot pickup lacks the observed owned player context")
	}
	return LootPickupIncident(x), nil
}

func (x LootPickupIncident) ownedBy(character uint64) bool {
	return CollectibleIncident(x).ownedBy(character)
}
