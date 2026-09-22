package bap

// rewriteTransitionPreparationResponse applies the common setup identity and
// current-activity revisions. The caller chooses whether this socket replaces
// the captured global row and owns the destination-specific revision map.
func rewriteTransitionPreparationResponse(response SelectedAccountResponse, capturedSetup, liveSetup, global []byte, replaceGlobal bool, revision *uint32) (SelectedAccountResponse, uint32, bool) {
	response = rewriteSelectedAccountResponseWithSetup(response, capturedSetup, liveSetup)
	if replaceGlobal && response.RowKind == SAGlobalActivityState {
		response.Body = append([]byte(nil), global...)
	}
	if response.RowKind != SAReplicateMembership || len(response.Body) < 5 || response.Body[0]&0x80 == 0 {
		return response, 0, false
	}
	response.Body = append([]byte(nil), response.Body...)
	capturedRevision := uint32(readMSBUintBits(response.Body, 1, 32))
	*revision = *revision + 1
	writeMSBUintBits(response.Body, 1, 32, uint64(*revision))
	return response, capturedRevision, true
}

// rewriteTransitionPeerToken translates one peer's captured token into its
// live setup token across the response bodies already selected by the caller.
func rewriteTransitionPeerToken(responses []SelectedAccountResponse, capturedToken [8]byte, liveSetup []byte) error {
	request, err := ParseSelectedAccountRequest(liveSetup)
	if err != nil {
		return err
	}
	for i := range responses {
		responses[i].Body = rewriteSelectedAccountTokenBytes(responses[i].Body, capturedToken[:], request.ServiceToken[:])
	}
	return nil
}
