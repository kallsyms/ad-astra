package bap

import (
	"bytes"
	"encoding/binary"
)

// The transport setup rewriter does not replace all investment identity fields
// in legacy scene rows. Bind the solo fixture's self slot and sensed character
// key to C03, just as shared Tower's initial host bootstrap does.
func projectSoloSceneIdentity(response SelectedAccountResponse, joinData []byte) SelectedAccountResponse {
	if len(joinData) < 52 {
		return response
	}
	var capturedKey [8]byte
	binary.BigEndian.PutUint64(capturedKey[:], selectedCharacterResourceKey)
	if response.RowKind == SAReplicateMembership {
		if m, ok := decodeTowerMembership(response.Body); ok && len(m.Slots[0].Identity) == 40 {
			copy(m.Slots[0].Identity[:32], joinData[12:44])
			response.Body = m.marshal()
		}
	}
	if response.RowKind == SASensorAuthUpdate && !bytes.Equal(capturedKey[:], joinData[36:44]) {
		response.Body = append([]byte(nil), response.Body...)
		replaceAllEqualLengthBits(response.Body, capturedKey[:], joinData[36:44])
	}
	return response
}
