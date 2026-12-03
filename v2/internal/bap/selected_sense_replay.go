package bap

import (
	"fmt"
)

// decodeSelectedSense validates the entire schema stream, including the bits
// historically exposed as SelectedAccountRequest.Trailer. C08's separate +17
// uint32 is opaque envelope metadata, not a sensed-schema selector: native PS3
// Patrol/Tower captures contain nonzero values with the same typed record chain.
// Its meaning stays unresolved; it cannot change the +21 schema boundary.
func decodeSelectedSense(req SelectedAccountRequest) (StorySenseUpdate, error) {
	if req.Kind != SAKind06 {
		return StorySenseUpdate{}, fmt.Errorf("not a sensor sense update")
	}
	update, err := DecodeStorySense(req.Body)
	if err != nil {
		return StorySenseUpdate{}, err
	}
	if err := restoreOrbisPlayerWords(req, &update); err != nil {
		return StorySenseUpdate{}, err
	}
	return update, nil
}
