package bap

import (
	"bytes"
	"encoding/binary"
	"math/big"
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
