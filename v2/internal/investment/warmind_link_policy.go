package investment

import "fmt"

const WarmindSparrowItemHash uint32 = 1614459137 // Sparrow S-10, active kind 8dc9.

// WarmindSparrowLinkHistory is the narrow compatibility policy for the witnessed
// vehicle-grid link event. Only vehicle discovery is derived from possession.
// The Director flag was published in June 16 frame 55863, followed by
// discovery and two additional flags with the item grant in frame 55865. Their
// retail server write predicates have not been recovered. Do not
// apply this policy to arbitrary vehicle grants or Warmind completion.
func WarmindSparrowLinkHistory() ([]int, error) {
	item, ok := APIItemByHash(WarmindSparrowItemHash)
	if !ok {
		return nil, fmt.Errorf("warmind Sparrow definition unavailable")
	}
	discovery, ok := InventoryDiscoveryFlag(item.BucketHash)
	if !ok {
		return nil, fmt.Errorf("vehicle discovery definition unavailable")
	}
	// b68ac953 participates in the authored Warmind Director requirement.
	// 3241576f/runtime09cb is linked to activity-global 42cf25b4 by the
	// active 80801739 table; its write predicate and the meaning of
	// a83cc725/runtime0b3e remain unknown.
	flags := []uint32{0xb68ac953, discovery.PublicHash, 0x3241576f, 0xa83cc725}
	slots := make([]int, 0, len(flags))
	for _, hash := range flags {
		definition, ok := DefinitionByPublicHash(hash)
		if !ok {
			return nil, fmt.Errorf("warmind link flag %08x unavailable", hash)
		}
		slots = append(slots, definition.SourceSlot)
	}
	return slots, nil
}
