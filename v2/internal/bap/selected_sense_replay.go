package bap

import (
	"fmt"
)

// decodeSelectedSense validates the entire schema stream, including the bits
// historically exposed as SelectedAccountRequest.Trailer. Those bits include
// record sequence numbers; they are not an independent, ignorable trailer.
func decodeSelectedSense(req SelectedAccountRequest) (StorySenseUpdate, error) {
	if req.Kind != SAKind06 {
		return StorySenseUpdate{}, fmt.Errorf("not a sensor sense update")
	}
	word, data, ok := selectedAccountSchemaBody(req)
	if !ok || word != 0 {
		return StorySenseUpdate{}, fmt.Errorf("unsupported sensor sense word %08x", word)
	}
	return DecodeStorySense(data)
}
