package bap

import (
	"bytes"
	"encoding/binary"
	"math/big"
)

const selectedAccountPeerRecordLen = 60

const venusIshtarActivityKey uint32 = 0x0385bdb2

var selectedAccountPeerNATMask = []byte{
	0x00, 0xff, 0x00, 0xff, 0x00, 0x00,
	0x00, 0xff, 0x00, 0xff, 0x00, 0x00,
}

var (
	towerMissionHostAuthority10Tail    = []byte{0xc4, 0x00, 0x03, 0xc4, 0xd1, 0xa8}
	towerMissionHostAuthority10Trailer = []byte{0xc3, 0x2a, 0x10, 0x00}
	towerMissionHostAuthority13Tail    = []byte{0xa8, 0x33, 0x02, 0x39, 0x3b, 0x8b, 0x00, 0x00, 0x00}
	towerMissionHostAuthority13Trailer = []byte{0x30, 0xc4, 0x05, 0x60}
	// These five-byte packed activity keys are isolated by the same-session
	// 22/23-byte authority pair in the 2026-07-30 Eye of a Gate Lord capture
	// and the 2026-07-28 Ishtar response used by the live Venus projection.
	venusEyeAuthorityActivityKey    = []byte{0xf7, 0x4d, 0x0f, 0xc8, 0x40}
	venusIshtarAuthorityActivityKey = []byte{0x81, 0xc2, 0xde, 0xd9, 0x40}
)

type selectedAccountDiffSpan struct {
	start         int
	end           int
	allowZeroLive bool
}

type selectedAccountSetupDerivedRewrite struct {
	captured []byte
	live     []byte
}

type selectedAccountPeerRecordSpan struct {
	startBit int
	endBit   int
}

func rewriteVenusEyeAuthority23ActivityKey(responses []SelectedAccountResponse) ([]SelectedAccountResponse, bool) {
	out := append([]SelectedAccountResponse(nil), responses...)
	rewritten := false
	for i := range out {
		if out[i].RowKind != SAReplicateMembership {
			continue
		}
		body := append([]byte(nil), out[i].Body...)
		if replaceAllEqualLength(body, venusEyeAuthorityActivityKey, venusIshtarAuthorityActivityKey) {
			out[i].Body = body
			rewritten = true
		}
	}
	return out, rewritten
}

// rewriteSelectedAccountActivityKey projects a 32-bit investment activity key
// wherever it is packed in a selected-account membership bitstream. The same
// Ishtar key is observed at bit offset 1 in ordinary membership rows and at a
// byte boundary in the later authority rows, so matching a fixed five-byte
// window is not sufficient.
func rewriteSelectedAccountActivityKey(responses []SelectedAccountResponse, from, to uint32) ([]SelectedAccountResponse, int) {
	if from == to {
		return responses, 0
	}
	var fromBytes [4]byte
	var toBytes [4]byte
	binary.BigEndian.PutUint32(fromBytes[:], from)
	binary.BigEndian.PutUint32(toBytes[:], to)

	out := append([]SelectedAccountResponse(nil), responses...)
	rewritten := 0
	for i := range out {
		if out[i].RowKind != SAReplicateMembership || len(out[i].Body) < len(fromBytes) {
			continue
		}
		body := append([]byte(nil), out[i].Body...)
		bodyRewritten := false
		for startBit := 0; startBit+32 <= len(body)*8; startBit++ {
			if !bitRangeEqual(body, startBit, fromBytes[:], 32) {
				continue
			}
			writeBits(body, startBit, toBytes[:], 32)
			rewritten++
			bodyRewritten = true
			startBit += 31
		}
		if bodyRewritten {
			out[i].Body = body
		}
	}
	return out, rewritten
}

// rewriteVenusEyeWorldAuthority23MembershipForIshtar replaces the one
// mission-specific membership row in the Eye-of-a-Gate-Lord 23-byte authority
// burst with the native Ishtar Collective row captured at the equivalent
// post-peer boundary. The Eye row is one byte longer and retains active-state
// bits beyond the packed activity key, so rewriting only that key still causes
// the Ishtar client to abdicate authority immediately after the response.
// Keep the Eye status/account rows and their capture-backed timing; only the
// membership body is sourced from the Ishtar fixture.
func rewriteVenusEyeWorldAuthority23MembershipForIshtar(responses, ishtarResponses []SelectedAccountResponse) ([]SelectedAccountResponse, bool) {
	out := append([]SelectedAccountResponse(nil), responses...)
	var ishtarMembership []byte
	for _, response := range ishtarResponses {
		if response.RowKind == SAReplicateMembership && len(response.Body) == 38 &&
			bytes.Contains(response.Body, venusIshtarAuthorityActivityKey) {
			ishtarMembership = response.Body
			break
		}
	}
	if len(ishtarMembership) == 0 {
		return responses, false
	}
	for i := range out {
		if out[i].RowKind != SAReplicateMembership || len(out[i].Body) != 39 {
			continue
		}
		out[i].Body = append([]byte(nil), ishtarMembership...)
		return out, true
	}
	return responses, false
}

// selectedAccountPeerRecordSpans finds the 60-byte Demonware peer records
// embedded directly in selected-account authoritative and membership rows.
// Unlike Director protobuf peer records, these are neither byte-aligned nor
// prefixed by 0a 3c. Use the fixed NAT mask and the two non-zero sockaddrs to
// anchor their MSB-first bitstream shape.
func selectedAccountPeerRecordSpans(payload []byte) []selectedAccountPeerRecordSpan {
	var spans []selectedAccountPeerRecordSpan
	recordBits := selectedAccountPeerRecordLen * 8
	maskBits := len(selectedAccountPeerNATMask) * 8
	for maskStartBit := 14 * 8; maskStartBit+maskBits <= len(payload)*8; maskStartBit++ {
		if !bitRangeEqual(payload, maskStartBit, selectedAccountPeerNATMask, maskBits) {
			continue
		}
		startBit := maskStartBit - 14*8
		endBit := startBit + recordBits
		if endBit > len(payload)*8 {
			continue
		}
		record := extractBits(payload, startBit, recordBits)
		privateEndpoint := record[8:14]
		publicEndpoint := record[26:32]
		if allZeroBytes(privateEndpoint) || allZeroBytes(publicEndpoint) ||
			binary.LittleEndian.Uint16(privateEndpoint[4:6]) == 0 ||
			binary.LittleEndian.Uint16(publicEndpoint[4:6]) == 0 {
			continue
		}
		spans = append(spans, selectedAccountPeerRecordSpan{startBit: startBit, endBit: endBit})
		maskStartBit = endBit - 1
	}
	return spans
}

func selectedAccountPeerRecord(payload []byte) ([]byte, bool) {
	spans := selectedAccountPeerRecordSpans(payload)
	if len(spans) != 1 {
		return nil, false
	}
	return extractBits(payload, spans[0].startBit, spans[0].endBit-spans[0].startBit), true
}

// rewriteSelectedAccountResponsePeerRecords projects the live client's
// transport identity into captured membership rows. The response deliberately
// changes bytes 32:44 (account identity plus membership flags), so retain that
// response-owned span while replacing the session id, both endpoints, and the
// security-key tail from the live authoritative update.
func rewriteSelectedAccountResponsePeerRecords(response SelectedAccountResponse, liveRecord []byte) (SelectedAccountResponse, bool) {
	if len(liveRecord) != selectedAccountPeerRecordLen {
		return response, false
	}
	spans := selectedAccountPeerRecordSpans(response.Body)
	if len(spans) == 0 {
		return response, false
	}
	response.Body = append([]byte(nil), response.Body...)
	for _, span := range spans {
		writeBits(response.Body, span.startBit, liveRecord[0:32], 32*8)
		writeBits(response.Body, span.startBit+44*8, liveRecord[44:60], 16*8)
	}
	return response, true
}

// rewriteSelectedAccountResponsePeerRecordExact is reserved for peer-prep
// rows which echo the complete record previously published by the client.
// Ordinary membership rows own bytes 32:44 and must continue using the
// partial transport projection above.
func rewriteSelectedAccountResponsePeerRecordExact(response SelectedAccountResponse, liveRecord []byte) (SelectedAccountResponse, bool) {
	if len(liveRecord) != selectedAccountPeerRecordLen {
		return response, false
	}
	spans := selectedAccountPeerRecordSpans(response.Body)
	if len(spans) == 0 {
		return response, false
	}
	response.Body = append([]byte(nil), response.Body...)
	for _, span := range spans {
		writeBits(response.Body, span.startBit, liveRecord, selectedAccountPeerRecordLen*8)
	}
	return response, true
}

// rewriteSelectedAccountMissionHostAuthority10Mirror projects the compact
// local host's preceding 10-byte authority request into the May 29 no-peer
// membership row. The captured row packs body[4:] at bit 72 and the request
// trailer at bit 120; neither field is byte-family-compatible with RPCS3.
func rewriteSelectedAccountMissionHostAuthority10Mirror(responses []SelectedAccountResponse, live SelectedAccountRequest) ([]SelectedAccountResponse, bool) {
	if live.Kind != SAClientAuthoritativeDataUpdate || len(live.Body) != 10 {
		return responses, false
	}
	out := append([]SelectedAccountResponse(nil), responses...)
	rewritten := false
	for i := range out {
		if out[i].RowKind != SAReplicateMembership || len(out[i].Body) != 26 ||
			!bitRangeEqual(out[i].Body, 72, towerMissionHostAuthority10Tail, len(towerMissionHostAuthority10Tail)*8) ||
			!bitRangeEqual(out[i].Body, 120, towerMissionHostAuthority10Trailer, len(towerMissionHostAuthority10Trailer)*8) {
			continue
		}
		out[i].Body = append([]byte(nil), out[i].Body...)
		writeBits(out[i].Body, 72, live.Body[4:], len(live.Body[4:])*8)
		writeBits(out[i].Body, 120, live.Trailer[:], len(live.Trailer)*8)
		rewritten = true
	}
	return out, rewritten
}

// rewriteSelectedAccountMissionHostStateAuthority10Mirror projects the compact
// authority tail into the state row emitted after the host's initial
// 163-byte/10-byte/heartbeat request batch. Body bytes 6:10 begin at bit 4249
// of the 538-byte kind-0x05 body, followed by the first 23 trailer bits; the
// row ends before the trailer's final nine zero bits.
func rewriteSelectedAccountMissionHostStateAuthority10Mirror(responses []SelectedAccountResponse, live SelectedAccountRequest) ([]SelectedAccountResponse, bool) {
	if live.Kind != SAClientAuthoritativeDataUpdate || len(live.Body) != 10 {
		return responses, false
	}
	out := append([]SelectedAccountResponse(nil), responses...)
	rewritten := false
	for i := range out {
		if out[i].RowKind != SelectedAccountKind(0x05) || len(out[i].Body) != 538 ||
			!bitRangeEqual(out[i].Body, 4249, towerMissionHostAuthority10Tail[2:], len(towerMissionHostAuthority10Tail[2:])*8) ||
			!bitRangeEqual(out[i].Body, 4281, towerMissionHostAuthority10Trailer, 23) {
			continue
		}
		out[i].Body = append([]byte(nil), out[i].Body...)
		writeBits(out[i].Body, 4249, live.Body[6:], len(live.Body[6:])*8)
		writeBits(out[i].Body, 4281, live.Trailer[:], 23)
		rewritten = true
	}
	return out, rewritten
}

// rewriteSelectedAccountMissionHostStateAuthority171Mirror handles the retry
// family in which RPCS3 folds the same 55 selector/trailer bits into its
// 171-byte state request at bit 1140 instead of sending a separate 10-byte
// request. The leading 03c4 marker identifies the packed mirror.
func rewriteSelectedAccountMissionHostStateAuthority171Mirror(responses []SelectedAccountResponse, live SelectedAccountRequest) ([]SelectedAccountResponse, bool) {
	if live.Kind != SAClientAuthoritativeDataUpdate || len(live.Body) != 171 ||
		!bitRangeEqual(live.Body, 1140, []byte{0x03, 0xc4}, 16) {
		return responses, false
	}
	mirror := extractBits(live.Body, 1140, 55)
	out := append([]SelectedAccountResponse(nil), responses...)
	rewritten := false
	for i := range out {
		if out[i].RowKind != SelectedAccountKind(0x05) || len(out[i].Body) != 538 ||
			!bitRangeEqual(out[i].Body, 4249, towerMissionHostAuthority10Tail[2:], len(towerMissionHostAuthority10Tail[2:])*8) ||
			!bitRangeEqual(out[i].Body, 4281, towerMissionHostAuthority10Trailer, 23) {
			continue
		}
		out[i].Body = append([]byte(nil), out[i].Body...)
		writeBits(out[i].Body, 4249, mirror, 55)
		rewritten = true
	}
	return out, rewritten
}

// rewriteSelectedAccountMissionHostAuthority171Mirror reconstructs the
// 10-byte authority mirror used by the 26-byte membership row from the retry
// request's merged 55-bit fragment. The omitted c400 prefix and final nine
// zero trailer bits are stable in both the captured and local authority form.
func rewriteSelectedAccountMissionHostAuthority171Mirror(responses []SelectedAccountResponse, live SelectedAccountRequest) ([]SelectedAccountResponse, bool) {
	if live.Kind != SAClientAuthoritativeDataUpdate || len(live.Body) != 171 ||
		!bitRangeEqual(live.Body, 1140, []byte{0x03, 0xc4}, 16) {
		return responses, false
	}
	mirror := extractBits(live.Body, 1140, 55)
	tail := make([]byte, 6)
	copy(tail, []byte{0xc4, 0x00})
	writeBits(tail, 16, mirror, 32)
	var trailer [4]byte
	writeBits(trailer[:], 0, extractBits(mirror, 32, 23), 23)

	out := append([]SelectedAccountResponse(nil), responses...)
	rewritten := false
	for i := range out {
		if out[i].RowKind != SAReplicateMembership || len(out[i].Body) != 26 ||
			!bitRangeEqual(out[i].Body, 72, towerMissionHostAuthority10Tail, len(towerMissionHostAuthority10Tail)*8) ||
			!bitRangeEqual(out[i].Body, 120, towerMissionHostAuthority10Trailer, len(towerMissionHostAuthority10Trailer)*8) {
			continue
		}
		out[i].Body = append([]byte(nil), out[i].Body...)
		writeBits(out[i].Body, 72, tail, len(tail)*8)
		writeBits(out[i].Body, 120, trailer[:], len(trailer)*8)
		rewritten = true
	}
	return out, rewritten
}

// rewriteSelectedAccountMissionHostAuthority13Mirror performs the equivalent
// projection for the heartbeat membership snapshot. Its 13-byte authority
// body tail begins at bit 72 and its trailer begins at bit 144.
func rewriteSelectedAccountMissionHostAuthority13Mirror(responses []SelectedAccountResponse, live SelectedAccountRequest) ([]SelectedAccountResponse, bool) {
	if live.Kind != SAClientAuthoritativeDataUpdate || len(live.Body) != 13 {
		return responses, false
	}
	out := append([]SelectedAccountResponse(nil), responses...)
	rewritten := false
	for i := range out {
		if out[i].RowKind != SAReplicateMembership || len(out[i].Body) != 1691 ||
			!bitRangeEqual(out[i].Body, 72, towerMissionHostAuthority13Tail, len(towerMissionHostAuthority13Tail)*8) ||
			!bitRangeEqual(out[i].Body, 144, towerMissionHostAuthority13Trailer, len(towerMissionHostAuthority13Trailer)*8) {
			continue
		}
		out[i].Body = append([]byte(nil), out[i].Body...)
		writeBits(out[i].Body, 72, live.Body[4:], len(live.Body[4:])*8)
		writeBits(out[i].Body, 144, live.Trailer[:], len(live.Trailer)*8)
		rewritten = true
	}
	return out, rewritten
}

func extractBits(payload []byte, bitOffset, bitCount int) []byte {
	out := make([]byte, (bitCount+7)/8)
	for bit := 0; bit < bitCount; bit++ {
		setBit(out, bit, bitAt(payload, bitOffset+bit))
	}
	return out
}

func (f SelectedAccountBurstFixture) ResponsesForLiveRequest(livePayload []byte) []SelectedAccountResponse {
	liveReq, err := ParseSelectedAccountRequest(livePayload)
	if err != nil {
		return f.ResponsesForLiveToken(f.CapturedToken)
	}
	out := make([]SelectedAccountResponse, 0, len(f.Responses))
	for _, response := range f.Responses {
		payload := response.Marshal()
		payload, _ = rewriteSelectedAccountTokenPayload(payload, f.CapturedToken[:], liveReq.ServiceToken[:])
		payload, _ = rewriteSelectedAccountRequestPayload(payload, f.CapturedRequestPayload, livePayload)
		payload, _ = rewriteSelectedAccountSetupDerivedPayload(payload, f.CapturedRequestPayload, livePayload)
		rewritten, err := ParseSelectedAccountResponse(payload)
		if err != nil {
			response.ServiceToken = liveReq.ServiceToken
			response.Body = rewriteSelectedAccountTokenBytes(response.Body, f.CapturedToken[:], liveReq.ServiceToken[:])
			out = append(out, response)
			continue
		}
		rewritten.Context = response.Context
		rewritten, _ = rewriteSelectedAccountJoinResultMirror(rewritten, f.CapturedRequestPayload, livePayload)
		out = append(out, rewritten)
	}
	return out
}

// The setup kind-0x04 row starts with an exact echo of the join request from
// body offset +4 through the four-byte request trailer. Projecting only known
// identity spans is insufficient when a newer client/capture changes another
// opaque setup field. Preserve the captured row tail, but source the complete
// echoed prefix from the live request.
func rewriteSelectedAccountJoinResultMirror(response SelectedAccountResponse, capturedRequest, liveRequest []byte) (SelectedAccountResponse, bool) {
	if response.RowKind != 0x04 ||
		len(capturedRequest) != len(liveRequest) ||
		len(capturedRequest) < selectedAccountRequestBodyOffset+4 {
		return response, false
	}
	capturedMirror := capturedRequest[selectedAccountRequestBodyOffset+4:]
	liveMirror := liveRequest[selectedAccountRequestBodyOffset+4:]
	if len(response.Body) < len(capturedMirror) ||
		!bytes.Equal(response.Body[:len(capturedMirror)], capturedMirror) {
		return response, false
	}
	response.Body = append([]byte(nil), response.Body...)
	copy(response.Body[:len(liveMirror)], liveMirror)
	return response, true
}

func rewriteSelectedAccountResponseWithSetup(response SelectedAccountResponse, capturedSetup, liveSetup []byte) SelectedAccountResponse {
	payload := response.Marshal()
	rewritten := false
	if rewrittenPayload, ok := rewriteSelectedAccountRequestPayload(payload, capturedSetup, liveSetup); ok {
		payload = rewrittenPayload
		rewritten = true
	}
	if rewrittenPayload, ok := rewriteSelectedAccountSetupIdentityPayload(payload, capturedSetup, liveSetup); ok {
		payload = rewrittenPayload
		rewritten = true
	}
	if rewrittenPayload, ok := rewriteSelectedAccountSetupDerivedPayload(payload, capturedSetup, liveSetup); ok {
		payload = rewrittenPayload
		rewritten = true
	}
	if rewrittenPayload, ok := rewriteSelectedAccountIdentityBitsPayload(payload, capturedSetup, liveSetup); ok {
		payload = rewrittenPayload
		rewritten = true
	}
	if rewrittenPayload, ok := rewriteSelectedAccountSetupBitMirrorsPayload(payload, capturedSetup, liveSetup); ok {
		payload = rewrittenPayload
		rewritten = true
	}
	if !rewritten {
		return response
	}
	parsed, err := ParseSelectedAccountResponse(payload)
	if err != nil {
		return response
	}
	parsed.Context = response.Context
	return parsed
}

func rewriteSelectedAccountTokenPayload(payload, capturedToken, liveToken []byte) ([]byte, bool) {
	if len(payload) < 17 || payload[0] != DefaultSelectedAccountVariant || !selectedAccountTokensCanRewrite(capturedToken, liveToken) {
		return payload, false
	}
	out := append([]byte(nil), payload...)
	rewritten := false
	if bytes.Equal(out[1:9], capturedToken) {
		copy(out[1:9], liveToken)
		rewritten = true
	}
	bodyStart, bodyEnd, ok := selectedAccountResponseBodyBounds(payload)
	if ok {
		rewritten = replaceAllEqualLength(out[bodyStart:bodyEnd], capturedToken, liveToken) || rewritten
		if capturedBodyToken, liveBodyToken, ok := selectedAccountBodyTokenVariant(capturedToken, liveToken); ok {
			rewritten = replaceAllEqualLength(out[bodyStart:bodyEnd], capturedBodyToken, liveBodyToken) || rewritten
		}
	}
	if !rewritten {
		return payload, false
	}
	return out, true
}

func rewriteSelectedAccountTokenBytes(body, capturedToken, liveToken []byte) []byte {
	out := append([]byte(nil), body...)
	replaceAllEqualLength(out, capturedToken, liveToken)
	if capturedBodyToken, liveBodyToken, ok := selectedAccountBodyTokenVariant(capturedToken, liveToken); ok {
		replaceAllEqualLength(out, capturedBodyToken, liveBodyToken)
	}
	return out
}

func selectedAccountTokensCanRewrite(capturedToken, liveToken []byte) bool {
	return len(capturedToken) == 8 &&
		len(liveToken) == 8 &&
		!bytes.Equal(capturedToken, liveToken) &&
		!allZeroBytes(capturedToken) &&
		!allZeroBytes(liveToken)
}

func selectedAccountBodyTokenVariant(capturedToken, liveToken []byte) ([]byte, []byte, bool) {
	if len(capturedToken) != 8 || len(liveToken) != 8 {
		return nil, nil, false
	}
	if !bytes.Equal(capturedToken[:2], []byte{0x00, 0x00}) || !bytes.Equal(liveToken[:2], []byte{0x00, 0x00}) {
		return nil, nil, false
	}
	capturedBodyToken := capturedToken[2:]
	liveBodyToken := liveToken[2:]
	if bytes.Equal(capturedBodyToken, liveBodyToken) || allZeroBytes(capturedBodyToken) {
		return nil, nil, false
	}
	return capturedBodyToken, liveBodyToken, true
}

func rewriteSelectedAccountRequestPayload(payload, capturedRequest, liveRequest []byte) ([]byte, bool) {
	spans := selectedAccountSetupLiveMirrorSpans(capturedRequest, liveRequest)
	if len(spans) == 0 {
		return payload, false
	}
	_, bodyStart, bodyEnd, ok := selectedAccountResponseBodyRange(payload)
	if !ok {
		return payload, false
	}
	out := append([]byte(nil), payload...)
	if !rewriteSelectedAccountRequestSpansInRange(out[bodyStart:bodyEnd], capturedRequest, liveRequest, spans) {
		return payload, false
	}
	return out, true
}

func selectedAccountSetupLiveMirrorSpans(capturedRequest, liveRequest []byte) []selectedAccountDiffSpan {
	if _, _, ok := parseSelectedAccountSetup03RequestForRewrite(capturedRequest); !ok {
		return nil
	}
	if _, _, ok := parseSelectedAccountSetup03RequestForRewrite(liveRequest); !ok {
		return nil
	}
	allowed := []selectedAccountDiffSpan{
		selectedAccountSetupPayloadSpan(selectedAccountSetup03Body04Offset, 4, false),
		selectedAccountSetupPayloadSpan(selectedAccountSetup03Body0BOffset, 5, false),
		selectedAccountSetupPayloadSpan(selectedAccountSetup03AccountID10Offset, 8, true),
		selectedAccountSetupPayloadSpan(selectedAccountSetup03Body18Offset, 8, false),
		selectedAccountSetupPayloadSpan(selectedAccountSetup03Body30Offset, 8, false),
		selectedAccountSetupPayloadSpan(selectedAccountSetup03BodyD1Offset, 9, false),
		selectedAccountSetupPayloadSpan(selectedAccountSetup03BodyE0Offset, 8, true),
	}
	var spans []selectedAccountDiffSpan
	for _, span := range allowed {
		if span.start < 0 || span.end > len(capturedRequest) || span.end > len(liveRequest) {
			continue
		}
		if bytes.Equal(capturedRequest[span.start:span.end], liveRequest[span.start:span.end]) {
			continue
		}
		spans = append(spans, span)
	}
	return spans
}

func rewriteSelectedAccountSetupDerivedPayload(payload, capturedRequest, liveRequest []byte) ([]byte, bool) {
	responseKind, bodyStart, bodyEnd, ok := selectedAccountResponseBodyRange(payload)
	if !ok {
		return payload, false
	}
	pairs := selectedAccountSetupDerivedRewritePairs(responseKind, capturedRequest, liveRequest)
	if len(pairs) == 0 {
		return payload, false
	}
	out := append([]byte(nil), payload...)
	rewritten := false
	for _, pair := range pairs {
		if len(pair.captured) == 0 || len(pair.captured) != len(pair.live) || bytes.Equal(pair.captured, pair.live) {
			continue
		}
		rewritten = replaceAllEqualLength(out[bodyStart:bodyEnd], pair.captured, pair.live) || rewritten
	}
	if !rewritten {
		return payload, false
	}
	return out, true
}

func rewriteSelectedAccountSetupIdentityPayload(payload, capturedRequest, liveRequest []byte) ([]byte, bool) {
	_, bodyStart, bodyEnd, ok := selectedAccountResponseBodyRange(payload)
	if !ok {
		return payload, false
	}
	spans := selectedAccountSetupIdentityRewriteSpans(capturedRequest, liveRequest)
	if len(spans) == 0 {
		return payload, false
	}
	out := append([]byte(nil), payload...)
	if !rewriteSelectedAccountRequestSpansInRange(out[bodyStart:bodyEnd], capturedRequest, liveRequest, spans) {
		return payload, false
	}
	return out, true
}

func selectedAccountSetupIdentityRewriteSpans(capturedRequest, liveRequest []byte) []selectedAccountDiffSpan {
	if _, _, ok := parseSelectedAccountSetup03RequestForRewrite(capturedRequest); !ok {
		return nil
	}
	if _, _, ok := parseSelectedAccountSetup03RequestForRewrite(liveRequest); !ok {
		return nil
	}
	candidates := []selectedAccountDiffSpan{
		selectedAccountSetupPayloadSpan(selectedAccountSetup03AccountID10Offset, 8, true),
		selectedAccountSetupPayloadSpan(selectedAccountSetup03BodyE0Offset, 8, true),
		selectedAccountSetupPayloadSpan(selectedAccountSetup03BodyE0Offset+2, 6, true),
	}
	var spans []selectedAccountDiffSpan
	for _, span := range candidates {
		if span.start < 0 || span.end > len(capturedRequest) || span.end > len(liveRequest) {
			continue
		}
		if bytes.Equal(capturedRequest[span.start:span.end], liveRequest[span.start:span.end]) {
			continue
		}
		spans = append(spans, span)
	}
	return spans
}

func rewriteSelectedAccountIdentityBitsPayload(payload, capturedRequest, liveRequest []byte) ([]byte, bool) {
	_, bodyStart, bodyEnd, ok := selectedAccountResponseBodyRange(payload)
	if !ok {
		return payload, false
	}
	capturedIdentity, ok := selectedAccountSetupAccountIdentity(capturedRequest)
	if !ok || allZeroBytes(capturedIdentity) {
		return payload, false
	}
	liveIdentity, ok := selectedAccountSetupAccountIdentity(liveRequest)
	if !ok || len(liveIdentity) != len(capturedIdentity) || bytes.Equal(capturedIdentity, liveIdentity) {
		return payload, false
	}
	out := append([]byte(nil), payload...)
	if !replaceAllEqualLengthBits(out[bodyStart:bodyEnd], capturedIdentity, liveIdentity) {
		return payload, false
	}
	return out, true
}

// The kind-0x0b setup state encodes several join-request fields at non-byte
// aligned offsets. Two hardware setup pairs (Tower and Venus) demonstrate the
// exact mirrors below, and the RPCS3 request varies several more of them. Raw
// byte replacement cannot reach these values; replace the observed bit
// sequences while retaining the surrounding packed flags.
func rewriteSelectedAccountSetupBitMirrorsPayload(payload, capturedRequest, liveRequest []byte) ([]byte, bool) {
	responseKind, bodyStart, bodyEnd, ok := selectedAccountResponseBodyRange(payload)
	if !ok || responseKind != 0x0b {
		return payload, false
	}
	if _, _, ok := parseSelectedAccountSetup03RequestForRewrite(capturedRequest); !ok {
		return payload, false
	}
	if _, _, ok := parseSelectedAccountSetup03RequestForRewrite(liveRequest); !ok {
		return payload, false
	}
	spans := []selectedAccountDiffSpan{
		selectedAccountSetupPayloadSpan(selectedAccountSetup03AccountID10Offset, selectedAccountSetup03AccountIDMatchLen, true),
		selectedAccountSetupPayloadSpan(selectedAccountSetup03Body18Offset, 8, false),
		selectedAccountSetupPayloadSpan(selectedAccountSetup03Body30Offset, 8, false),
		selectedAccountSetupPayloadSpan(0x39, 3, false),
		selectedAccountSetupPayloadSpan(0x3e, 2, false),
		selectedAccountSetupPayloadSpan(0x46, 6, false),
		selectedAccountSetupPayloadSpan(0x5c, 3, false),
		selectedAccountSetupPayloadSpan(0x61, 10, false),
		selectedAccountSetupPayloadSpan(0xb8, 9, false),
		selectedAccountSetupPayloadSpan(selectedAccountSetup03BodyD1Offset, 9, false),
		selectedAccountSetupPayloadSpan(selectedAccountSetup03BodyE0Offset, 8, true),
		selectedAccountSetupPayloadSpan(selectedAccountSetup03BodyE0Offset+2, 6, true),
	}
	out := append([]byte(nil), payload...)
	rewritten := false
	for _, span := range spans {
		if span.start < 0 || span.end > len(capturedRequest) || span.end > len(liveRequest) {
			continue
		}
		oldValue := capturedRequest[span.start:span.end]
		newValue := liveRequest[span.start:span.end]
		if len(oldValue) < 2 || bytes.Equal(oldValue, newValue) || allZeroBytes(oldValue) {
			continue
		}
		if allZeroBytes(newValue) && !span.allowZeroLive {
			continue
		}
		rewritten = replaceAllEqualLengthBits(out[bodyStart:bodyEnd], oldValue, newValue) || rewritten
	}
	if !rewritten {
		return payload, false
	}
	return out, true
}

func selectedAccountSetupAccountIdentity(payload []byte) ([]byte, bool) {
	_, body, ok := parseSelectedAccountSetup03RequestForRewrite(payload)
	if !ok {
		return nil, false
	}
	return body.AccountIdentityMatchBytes(), true
}

func selectedAccountSetupDerivedRewritePairs(responseKind SelectedAccountKind, capturedRequest, liveRequest []byte) []selectedAccountSetupDerivedRewrite {
	captured, ok := parseSelectedAccountSetupDerivedFields(capturedRequest)
	if !ok {
		return nil
	}
	live, ok := parseSelectedAccountSetupDerivedFields(liveRequest)
	if !ok {
		return nil
	}
	switch responseKind {
	case 0x05:
		return []selectedAccountSetupDerivedRewrite{{
			captured: selectedAccountShiftLeftBE(captured.serviceTokenSuffix, 2, 7, 0),
			live:     selectedAccountShiftLeftBE(live.serviceTokenSuffix, 2, 7, 0),
		}}
	case 0x0b:
		return []selectedAccountSetupDerivedRewrite{
			{
				captured: selectedAccountShiftLeftBE(captured.field18, 6, 9, 0x10),
				live:     selectedAccountShiftLeftBE(live.field18, 6, 9, 0x10),
			},
			{
				captured: selectedAccountShiftLeftBE(captured.field30, 6, 9, 0x39),
				live:     selectedAccountShiftLeftBE(live.field30, 6, 9, 0x39),
			},
			{
				captured: selectedAccountShiftRightBE(captured.fieldD1, 4, 9),
				live:     selectedAccountShiftRightBE(live.fieldD1, 4, 9),
			},
		}
	default:
		return nil
	}
}

type selectedAccountSetupDerivedFields struct {
	serviceTokenSuffix []byte
	field18            []byte
	field30            []byte
	fieldD1            []byte
}

func parseSelectedAccountSetupDerivedFields(payload []byte) (selectedAccountSetupDerivedFields, bool) {
	var fields selectedAccountSetupDerivedFields
	request, body, ok := parseSelectedAccountSetup03RequestForRewrite(payload)
	if !ok {
		return fields, false
	}
	if request.ServiceToken[0] != 0 || request.ServiceToken[1] != 0 {
		return fields, false
	}
	fields.serviceTokenSuffix = append([]byte(nil), request.ServiceToken[2:8]...)
	fields.field18 = append([]byte(nil), body.UnkBody18[:]...)
	fields.field30 = append([]byte(nil), body.UnkBody30[:]...)
	fields.fieldD1 = append([]byte(nil), body.UnkBodyD1[:]...)
	return fields, true
}

func parseSelectedAccountSetup03RequestForRewrite(payload []byte) (SelectedAccountRequest, SelectedAccountSetup03Body, bool) {
	request, body, err := ParseSelectedAccountSetup03Request(payload)
	if err != nil {
		return SelectedAccountRequest{}, SelectedAccountSetup03Body{}, false
	}
	return request, body, true
}

func selectedAccountSetupPayloadSpan(bodyOffset, length int, allowZeroLive bool) selectedAccountDiffSpan {
	start := selectedAccountRequestBodyOffset + bodyOffset
	return selectedAccountDiffSpan{
		start:         start,
		end:           start + length,
		allowZeroLive: allowZeroLive,
	}
}

func rewriteSelectedAccountRequestSpansInRange(out, capturedRequest, liveRequest []byte, spans []selectedAccountDiffSpan) bool {
	rewritten := false
	for _, span := range spans {
		oldValue := capturedRequest[span.start:span.end]
		newValue := liveRequest[span.start:span.end]
		if len(oldValue) < 4 || bytes.Equal(oldValue, newValue) || allZeroBytes(oldValue) {
			continue
		}
		if allZeroBytes(newValue) && !span.allowZeroLive {
			continue
		}
		rewritten = replaceAllEqualLength(out, oldValue, newValue) || rewritten
	}
	return rewritten
}

func selectedAccountRequestKind(payload []byte) SelectedAccountKind {
	if len(payload) < 13 {
		return 0
	}
	return SelectedAccountKind(binary.BigEndian.Uint32(payload[9:13]))
}

func selectedAccountRequestDeclaredBodyLen(payload []byte) (int, bool) {
	if len(payload) < 17 {
		return 0, false
	}
	bodyLen := int(binary.BigEndian.Uint32(payload[13:17]))
	if bodyLen < 0 || 17+bodyLen+4 > len(payload) {
		return 0, false
	}
	return bodyLen, true
}

func selectedAccountResponseBodyRange(payload []byte) (SelectedAccountKind, int, int, bool) {
	if len(payload) < 17 || payload[0] != DefaultSelectedAccountVariant {
		return 0, 0, 0, false
	}
	bodyLen := int(binary.BigEndian.Uint32(payload[13:17]))
	if bodyLen < 0 || 17+bodyLen > len(payload) {
		return 0, 0, 0, false
	}
	return SelectedAccountKind(binary.BigEndian.Uint32(payload[9:13])), 17, 17 + bodyLen, true
}

func selectedAccountResponseBodyBounds(payload []byte) (int, int, bool) {
	_, start, end, ok := selectedAccountResponseBodyRange(payload)
	return start, end, ok
}

func selectedAccountShiftLeftBE(value []byte, shift uint, outLen int, orValue uint64) []byte {
	if outLen <= 0 {
		return nil
	}
	n := new(big.Int).SetBytes(value)
	n.Lsh(n, shift)
	if orValue != 0 {
		n.Or(n, new(big.Int).SetUint64(orValue))
	}
	return selectedAccountFixedWidthBigInt(n, outLen)
}

func selectedAccountShiftRightBE(value []byte, shift uint, outLen int) []byte {
	if outLen <= 0 {
		return nil
	}
	n := new(big.Int).SetBytes(value)
	n.Rsh(n, shift)
	return selectedAccountFixedWidthBigInt(n, outLen)
}

func selectedAccountFixedWidthBigInt(n *big.Int, outLen int) []byte {
	out := make([]byte, outLen)
	encoded := n.Bytes()
	if len(encoded) > outLen {
		encoded = encoded[len(encoded)-outLen:]
	}
	copy(out[outLen-len(encoded):], encoded)
	return out
}

func replaceAllEqualLength(buf, oldValue, newValue []byte) bool {
	if len(oldValue) == 0 || len(oldValue) != len(newValue) || bytes.Equal(oldValue, newValue) {
		return false
	}
	replaced := false
	for search := 0; search+len(oldValue) <= len(buf); {
		index := bytes.Index(buf[search:], oldValue)
		if index < 0 {
			break
		}
		index += search
		copy(buf[index:index+len(newValue)], newValue)
		search = index + len(newValue)
		replaced = true
	}
	return replaced
}

func replaceAllEqualLengthBits(buf, oldValue, newValue []byte) bool {
	if len(oldValue) == 0 || len(oldValue) != len(newValue) || bytes.Equal(oldValue, newValue) {
		return false
	}
	patternBits := len(oldValue) * 8
	totalBits := len(buf) * 8
	replaced := false
	for bitOffset := 0; bitOffset+patternBits <= totalBits; {
		if bitRangeEqual(buf, bitOffset, oldValue, patternBits) {
			writeBits(buf, bitOffset, newValue, patternBits)
			bitOffset += patternBits
			replaced = true
			continue
		}
		bitOffset++
	}
	return replaced
}

func bitRangeEqual(buf []byte, bitOffset int, pattern []byte, patternBits int) bool {
	for i := 0; i < patternBits; i++ {
		if bitAt(buf, bitOffset+i) != bitAt(pattern, i) {
			return false
		}
	}
	return true
}

func writeBits(buf []byte, bitOffset int, pattern []byte, patternBits int) {
	for i := 0; i < patternBits; i++ {
		setBit(buf, bitOffset+i, bitAt(pattern, i))
	}
}

func bitAt(buf []byte, bitOffset int) byte {
	return (buf[bitOffset/8] >> (7 - uint(bitOffset%8))) & 1
}

func setBit(buf []byte, bitOffset int, value byte) {
	mask := byte(1 << (7 - uint(bitOffset%8)))
	if value == 0 {
		buf[bitOffset/8] &^= mask
		return
	}
	buf[bitOffset/8] |= mask
}

func allZeroBytes(data []byte) bool {
	for _, b := range data {
		if b != 0 {
			return false
		}
	}
	return true
}
