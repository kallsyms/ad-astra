package bap

import (
	"bufio"
	"bytes"
	"encoding/hex"
	"os"
	"testing"
)

func TestParseDirectorActivityRequestPreservesRawTokenVarint(t *testing.T) {
	req, err := ParseDirectorActivityRequest([]byte{
		0x08, 0x02,
		0x10, 0x04,
		0x18, 0x81, 0x00,
		0x5a, 0x04, 0x08, 0xcb, 0x01, 0x10,
	})
	if err != nil {
		t.Fatal(err)
	}
	if req.Subtype != DirectorActivitySubtypeDirectorSelection {
		t.Fatalf("subtype = %d", req.Subtype)
	}
	if !bytes.Equal(req.TokenRaw, []byte{0x81, 0x00}) {
		t.Fatalf("token raw = %x", req.TokenRaw)
	}
	if !bytes.Equal(req.SelectionRaw, []byte{0x08, 0xcb, 0x01, 0x10}) {
		t.Fatalf("selection raw = %x", req.SelectionRaw)
	}
}

func TestParseDirectorActivityPeerSetupHandle(t *testing.T) {
	source := "captures/ps3/traffic/20260728-122404/decrypted/decrypted_bap.jsonl"

	phaseZero := loadFixtureBAPFrameForTest(t, source, MsgDirectorActivityReq, 13958)
	req, err := ParseDirectorActivityRequest(phaseZero.Payload)
	if err != nil {
		t.Fatal(err)
	}
	if !req.PeerSetupPhasePresent || req.PeerSetupPhase != 0 || len(req.PeerSetupIdentityState) != 20 ||
		bytes.Equal(req.PeerSetupIdentityState, make([]byte, 20)) {
		t.Fatalf("phase-zero peer setup state = phase:%d present:%v identity:%x", req.PeerSetupPhase, req.PeerSetupPhasePresent, req.PeerSetupIdentityState)
	}

	withHandle := loadFixtureBAPFrameForTest(t, source, MsgDirectorActivityReq, 14071)
	req, err = ParseDirectorActivityRequest(withHandle.Payload)
	if err != nil {
		t.Fatal(err)
	}
	if req.Subtype != DirectorActivitySubtypePeerSetup || !req.PeerSetupHandlePresent || req.PeerSetupHandle != 0x02757555 {
		t.Fatalf("peer setup handle = %#x present=%v subtype=%d", req.PeerSetupHandle, req.PeerSetupHandlePresent, req.Subtype)
	}
	if !req.PeerSetupPhasePresent || req.PeerSetupPhase != 1 || len(req.PeerSetupIdentityState) != 20 ||
		bytes.Equal(req.PeerSetupIdentityState, make([]byte, 20)) {
		t.Fatalf("phase-one peer setup state = phase:%d present:%v identity:%x", req.PeerSetupPhase, req.PeerSetupPhasePresent, req.PeerSetupIdentityState)
	}

	withoutHandle := loadFixtureBAPFrameForTest(t, source, MsgDirectorActivityReq, 14152)
	req, err = ParseDirectorActivityRequest(withoutHandle.Payload)
	if err != nil {
		t.Fatal(err)
	}
	if req.Subtype != DirectorActivitySubtypePeerSetup || req.PeerSetupHandlePresent {
		t.Fatalf("simple peer setup unexpectedly carried handle %#x", req.PeerSetupHandle)
	}
}

func TestRewriteDirectorActivityStatusToken(t *testing.T) {
	payload, err := hex.DecodeString("00c808041081002200")
	if err != nil {
		t.Fatal(err)
	}
	rewritten, ok := RewriteDirectorActivityStatusToken(payload, []byte{0xac, 0x02})
	if !ok {
		t.Fatal("rewrite failed")
	}
	if got := hex.EncodeToString(rewritten[:8]); got != "00c8080410ac0222" {
		t.Fatalf("rewritten head = %s", got)
	}
	if subtype, ok := DirectorActivityStatusSubtype(rewritten); !ok || subtype != DirectorActivitySubtypeDirectorSelection {
		t.Fatalf("rewritten subtype = %d ok=%v", subtype, ok)
	}
}

func TestApplicationChallengeCaptureRoundTrip(t *testing.T) {
	source := "captures/ps3/traffic/20260529-001245/decrypted/decrypted_bap.jsonl"
	challengeRow := loadFixtureBAPFrameForTest(t, source, MsgApplicationChallenge, 11462)
	challenge, err := ParseApplicationChallenge(challengeRow.Payload)
	if err != nil {
		t.Fatal(err)
	}
	if len(challenge.Body) != 80 {
		t.Fatalf("challenge body len = %d, want 80", len(challenge.Body))
	}
	if !bytes.Equal(challenge.Marshal(), challengeRow.Payload) {
		t.Fatal("challenge marshal did not preserve captured opaque body")
	}

	responseRow := loadFixtureBAPFrameForTest(t, source, MsgApplicationResponse, 11464)
	response, err := ParseApplicationChallengeResponse(responseRow.Payload)
	if err != nil {
		t.Fatal(err)
	}
	if len(response.Body) != 80 {
		t.Fatalf("challenge response body len = %d, want 80", len(response.Body))
	}
	if !bytes.Equal(response.Marshal(), responseRow.Payload) {
		t.Fatal("challenge response marshal did not preserve captured opaque body")
	}
	if bytes.Equal(challenge.Body, response.Body) {
		t.Fatal("challenge and response opaque bodies should stay distinct")
	}
	if _, err := ParseApplicationChallenge([]byte{0, 0, 0, 2, 0}); err == nil {
		t.Fatal("malformed challenge length was accepted")
	}
}

func TestRetailPrefaceOpaqueMaterialCaptureRoundTrip(t *testing.T) {
	source := "captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl"
	requestRow := loadFixtureBAPFrameForTest(t, source, MsgRetailPrefaceReq, 98)
	request, err := ParseRetailPrefaceRequest(requestRow.Payload)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(request.Marshal(), requestRow.Payload) {
		t.Fatal("retail preface request marshal did not preserve captured opaque material")
	}
	if bytes.Equal(request.OpaqueClientMaterial[:], make([]byte, len(request.OpaqueClientMaterial))) {
		t.Fatal("retail preface request opaque material is all zero")
	}

	responseRow := loadFixtureBAPFrameForTest(t, source, MsgRetailPrefaceResp, 99)
	response, err := ParseRetailPrefaceResponse(responseRow.Payload)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(response.Marshal(), responseRow.Payload) {
		t.Fatal("retail preface response marshal did not preserve captured opaque material")
	}
	zeroResponse := NewRetailPrefaceResponse(nil)
	if bytes.Equal(response.OpaqueServerMaterial[:], zeroResponse.OpaqueServerMaterial[:]) {
		t.Fatal("retail preface response opaque material matches synthetic zero fallback")
	}
	fixture, ok, err := LoadRetailPrefaceFixture("")
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("retail preface fixture not loaded")
	}
	if !bytes.Equal(responseRow.Payload, fixture.Payload) {
		t.Fatal("retail preface fixture does not match capture row 99")
	}
}

func TestSelectedAccountRequestCaptureRoundTrip(t *testing.T) {
	source := "captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl"
	row := loadFixtureBAPFrameForTest(t, source, MsgSelectedAccountReq, 310)
	request, err := ParseSelectedAccountRequest(row.Payload)
	if err != nil {
		t.Fatal(err)
	}
	if request.Kind != SARefreshInspirations {
		t.Fatalf("selected-account kind = %#x, want refresh inspirations", request.Kind)
	}
	if request.Variant != DefaultSelectedAccountVariant {
		t.Fatalf("selected-account variant = %d", request.Variant)
	}
	body, err := ParseSelectedAccountUint32Body(request.Body)
	if err != nil {
		t.Fatal(err)
	}
	if body.Value != 0 {
		t.Fatalf("refresh body value = %#x, want 0", body.Value)
	}
	if got := hex.EncodeToString(request.Trailer[:]); got != "80000000" {
		t.Fatalf("refresh trailer = %s", got)
	}
	if !bytes.Equal(request.Marshal(), row.Payload) {
		t.Fatal("selected-account request marshal did not preserve captured envelope")
	}

	rebuilt := NewSelectedAccountRequest(request.ServiceToken, request.Kind, request.Body, request.Trailer)
	if !bytes.Equal(rebuilt.Marshal(), row.Payload) {
		t.Fatal("selected-account request constructor did not preserve captured packet")
	}
}

func TestSelectedAccountSetup03BodyCaptureRoundTrip(t *testing.T) {
	source := "captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl"
	row := loadFixtureBAPFrameForTest(t, source, MsgSelectedAccountReq, 269)
	request, body, err := ParseSelectedAccountSetup03Request(row.Payload)
	if err != nil {
		t.Fatal(err)
	}
	if request.Kind != SAJoinRequest {
		t.Fatalf("selected-account kind = %#x, want join request", request.Kind)
	}
	if len(body.OpaqueBody) != SelectedAccountSetup03BodyLen {
		t.Fatalf("setup body len = %d, want %d", len(body.OpaqueBody), SelectedAccountSetup03BodyLen)
	}
	if got := hex.EncodeToString(body.UnkBody04[:]); got != "d9055dc9" {
		t.Fatalf("setup body +0x04 = %s", got)
	}
	if got := hex.EncodeToString(body.UnkBody0B[:]); got != "376a2dc728" {
		t.Fatalf("setup body +0x0b = %s", got)
	}
	if got := hex.EncodeToString(body.AccountIdentityAt10[:]); got != "00248d7586d40000" {
		t.Fatalf("setup account identity = %s", got)
	}
	if got := hex.EncodeToString(body.UnkBody18[:]); got != "73125f5f4eb49491" {
		t.Fatalf("setup body +0x18 = %s", got)
	}
	if !bytes.Equal(body.Marshal(), request.Body) {
		t.Fatal("setup body marshal did not preserve capture body")
	}
	if !bytes.Equal(request.Marshal(), row.Payload) {
		t.Fatal("setup request marshal did not preserve captured envelope")
	}
	if _, _, err := ParseSelectedAccountSetup03Request(row.Payload[:len(row.Payload)-1]); err == nil {
		t.Fatal("truncated setup request was accepted")
	}
}

func TestSelectedAccountPeerLeaveBodyCaptureRoundTrip(t *testing.T) {
	source := "captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl"
	row := loadFixtureBAPFrameForTest(t, source, MsgSelectedAccountReq, 518)
	request, err := ParseSelectedAccountRequest(row.Payload)
	if err != nil {
		t.Fatal(err)
	}
	if request.Kind != SAPeerLeaveRequest {
		t.Fatalf("selected-account kind = %#x, want peer leave", request.Kind)
	}
	body, err := ParseSelectedAccountPeerLeaveBody(request.Body)
	if err != nil {
		t.Fatal(err)
	}
	if body.Word0 != 0 || body.Word1 != 0 || body.Selector != 0x0b {
		t.Fatalf("peer-leave words = %#x/%#x/%#x, want 0/0/0xb", body.Word0, body.Word1, body.Selector)
	}
	if got := hex.EncodeToString(body.TailKey[:]); got != "00248d7586d40000" {
		t.Fatalf("peer-leave tail key = %s", got)
	}
	if got := hex.EncodeToString(request.Trailer[:]); got != "141c102a" {
		t.Fatalf("peer-leave trailer = %s", got)
	}
	if !bytes.Equal(body.Marshal(), request.Body) {
		t.Fatal("peer-leave body marshal did not preserve capture body")
	}
	if !bytes.Equal(request.Marshal(), row.Payload) {
		t.Fatal("peer-leave request marshal did not preserve captured envelope")
	}
}

func TestSelectedAccountClientAuthoritativeDataUpdateBodyCaptureRoundTrip(t *testing.T) {
	source := "captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl"
	selectorRow := loadFixtureBAPFrameForTestByContext(t, source, MsgSelectedAccountReq, 335, 15)
	selectorRequest, err := ParseSelectedAccountRequest(selectorRow.Payload)
	if err != nil {
		t.Fatal(err)
	}
	if selectorRequest.Kind != SAClientAuthoritativeDataUpdate {
		t.Fatalf("selected-account kind = %#x, want client authoritative update", selectorRequest.Kind)
	}
	selectorBody, err := ParseSelectedAccountClientAuthoritativeDataUpdateBody(selectorRequest.Body)
	if err != nil {
		t.Fatal(err)
	}
	if !selectorBody.HasSelector || selectorBody.Selector != 0 || len(selectorBody.OpaqueTail) != 9 {
		t.Fatalf("selector body = has:%v selector:%#x tail:%d", selectorBody.HasSelector, selectorBody.Selector, len(selectorBody.OpaqueTail))
	}
	if got := hex.EncodeToString(selectorBody.OpaqueTail); got != "a83302393b8b000000" {
		t.Fatalf("selector tail = %s", got)
	}
	if got := hex.EncodeToString(selectorRequest.Trailer[:]); got != "30c40560" {
		t.Fatalf("selector trailer = %s", got)
	}
	if !bytes.Equal(selectorBody.Marshal(), selectorRequest.Body) {
		t.Fatal("selector body marshal did not preserve capture body")
	}

	shortRow := loadFixtureBAPFrameForTestByContext(t, source, MsgSelectedAccountReq, 344, 17)
	shortRequest, err := ParseSelectedAccountRequest(shortRow.Payload)
	if err != nil {
		t.Fatal(err)
	}
	shortBody, err := ParseSelectedAccountClientAuthoritativeDataUpdateBody(shortRequest.Body)
	if err != nil {
		t.Fatal(err)
	}
	if shortBody.HasSelector || !bytes.Equal(shortBody.OpaqueTail, []byte{0x00, 0x00}) {
		t.Fatalf("short body = has:%v tail:%x", shortBody.HasSelector, shortBody.OpaqueTail)
	}
	if got := hex.EncodeToString(shortRequest.Trailer[:]); got != "0000a1a0" {
		t.Fatalf("short trailer = %s", got)
	}
	if !bytes.Equal(shortBody.Marshal(), shortRequest.Body) {
		t.Fatal("short body marshal did not preserve capture body")
	}
}

func TestSelectedAccountSmallControlBodiesCaptureRoundTrip(t *testing.T) {
	source := "captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl"

	keepaliveRow := loadFixtureBAPFrameForTestByContext(t, source, MsgSelectedAccountReq, 316, 9)
	keepaliveReq, err := ParseSelectedAccountRequest(keepaliveRow.Payload)
	if err != nil {
		t.Fatal(err)
	}
	if keepaliveReq.Kind != SAActivityClientKeepaliveRequest {
		t.Fatalf("keepalive kind = %#x", keepaliveReq.Kind)
	}
	keepaliveBody, err := ParseSelectedAccountByteBody(keepaliveReq.Body)
	if err != nil {
		t.Fatal(err)
	}
	if keepaliveBody.Value != 0 || hex.EncodeToString(keepaliveReq.Trailer[:]) != "00000000" {
		t.Fatalf("keepalive body/trailer = %#x/%x", keepaliveBody.Value, keepaliveReq.Trailer)
	}
	if !bytes.Equal(keepaliveBody.Marshal(), keepaliveReq.Body) {
		t.Fatal("keepalive body marshal did not preserve capture body")
	}

	refreshRow := loadFixtureBAPFrameForTestByContext(t, source, MsgSelectedAccountReq, 283, 4)
	refreshReq, err := ParseSelectedAccountRequest(refreshRow.Payload)
	if err != nil {
		t.Fatal(err)
	}
	if refreshReq.Kind != SAActivityClientRequestRefresh {
		t.Fatalf("state-refresh kind = %#x", refreshReq.Kind)
	}
	refreshBody, err := ParseSelectedAccountUint64Body(refreshReq.Body)
	if err != nil {
		t.Fatal(err)
	}
	if refreshBody.Value != 0 || hex.EncodeToString(refreshReq.Trailer[:]) != "80000003" {
		t.Fatalf("state-refresh body/trailer = %#x/%x", refreshBody.Value, refreshReq.Trailer)
	}
	if !bytes.Equal(refreshBody.Marshal(), refreshReq.Body) {
		t.Fatal("state-refresh body marshal did not preserve capture body")
	}

	allocationRow := loadFixtureBAPFrameForTestByContext(t, source, MsgSelectedAccountReq, 335, 14)
	allocationReq, err := ParseSelectedAccountRequest(allocationRow.Payload)
	if err != nil {
		t.Fatal(err)
	}
	if allocationReq.Kind != SelectedAccountKind(0x13) {
		t.Fatalf("allocate-entity kind = %#x", allocationReq.Kind)
	}
	allocationBody, err := ParseSelectedAccountUint32Body(allocationReq.Body)
	if err != nil {
		t.Fatal(err)
	}
	if allocationBody.Value != 0 || hex.EncodeToString(allocationReq.Trailer[:]) != "800000fb" {
		t.Fatalf("allocate body/trailer = %#x/%x", allocationBody.Value, allocationReq.Trailer)
	}

	membershipRow := loadFixtureBAPFrameForTestByContext(t, source, MsgSelectedAccountReq, 335, 13)
	membershipReq, err := ParseSelectedAccountRequest(membershipRow.Payload)
	if err != nil {
		t.Fatal(err)
	}
	if membershipReq.Kind != SAMembershipAcknowledgement {
		t.Fatalf("membership kind = %#x", membershipReq.Kind)
	}
	membershipBody, err := ParseSelectedAccountUint32Body(membershipReq.Body)
	if err != nil {
		t.Fatal(err)
	}
	if membershipBody.Value != 0 || hex.EncodeToString(membershipReq.Trailer[:]) != "00000003" {
		t.Fatalf("membership body/trailer = %#x/%x", membershipBody.Value, membershipReq.Trailer)
	}
}

func TestSelectedAccountClientIdentityAndConnectivityBodiesCaptureRoundTrip(t *testing.T) {
	source := "captures/ps3/traffic/20260609-154432/decrypted/decrypted_bap.jsonl"

	identityRow := loadFixtureBAPFrameForTestByContext(t, source, MsgSelectedAccountReq, 508, 5)
	identityReq, err := ParseSelectedAccountRequest(identityRow.Payload)
	if err != nil {
		t.Fatal(err)
	}
	if identityReq.Kind != SAClientIdentityUpdate {
		t.Fatalf("identity update kind = %#x", identityReq.Kind)
	}
	identityBody, err := ParseSelectedAccountClientIdentityUpdateBody(identityReq.Body)
	if err != nil {
		t.Fatal(err)
	}
	if identityBody.Word0 != 0 {
		t.Fatalf("identity word0 = %#x", identityBody.Word0)
	}
	if got := hex.EncodeToString(identityBody.SelectedKey[:]); got != "00248d7586d40000" {
		t.Fatalf("identity selected key = %s", got)
	}
	if got := hex.EncodeToString(identityBody.AccountMaterial[:]); got != "91321d9c08f834884000000007bad13f" {
		t.Fatalf("identity account material = %s", got)
	}
	if got := hex.EncodeToString(identityBody.CharacterKey[:]); got != "200000000ef35ec8" {
		t.Fatalf("identity character key = %s", got)
	}
	if identityBody.TailWord != 0x05328a57 || hex.EncodeToString(identityReq.Trailer[:]) != "0e422d81" {
		t.Fatalf("identity tail/trailer = %#x/%x", identityBody.TailWord, identityReq.Trailer)
	}
	if !bytes.Equal(identityBody.Marshal(), identityReq.Body) {
		t.Fatal("identity body marshal did not preserve capture body")
	}

	connectivityRow := loadFixtureBAPFrameForTestByContext(t, source, MsgSelectedAccountReq, 2480, 35)
	connectivityReq, err := ParseSelectedAccountRequest(connectivityRow.Payload)
	if err != nil {
		t.Fatal(err)
	}
	if connectivityReq.Kind != SelectedAccountKind(0x23) {
		t.Fatalf("connectivity kind = %#x", connectivityReq.Kind)
	}
	connectivityBody, err := ParseSelectedAccountUint32PairBody(connectivityReq.Body)
	if err != nil {
		t.Fatal(err)
	}
	if connectivityBody.Word0 != 0x20 || connectivityBody.Word1 != 0xfc0fe6da {
		t.Fatalf("connectivity words = %#x/%#x", connectivityBody.Word0, connectivityBody.Word1)
	}
	if hex.EncodeToString(connectivityReq.Trailer[:]) != "c97e0000" {
		t.Fatalf("connectivity trailer = %x", connectivityReq.Trailer)
	}
	if !bytes.Equal(connectivityBody.Marshal(), connectivityReq.Body) {
		t.Fatal("connectivity body marshal did not preserve capture body")
	}
}

func TestSelectedAccountHeartbeatBodyCaptureRoundTripAndNormalization(t *testing.T) {
	source := "captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl"
	row := loadFixtureBAPFrameForTestByContext(t, source, MsgSelectedAccountReq, 283, 5)
	request, err := ParseSelectedAccountRequest(row.Payload)
	if err != nil {
		t.Fatal(err)
	}
	if request.Kind != SASendClientHeartbeat {
		t.Fatalf("heartbeat kind = %#x", request.Kind)
	}
	body, err := ParseSelectedAccountHeartbeatBody(request.Body)
	if err != nil {
		t.Fatal(err)
	}
	if body.Word0 != 0 || body.Word1 != 0xc04017a8 || len(body.OpaqueBody) != 1311 {
		t.Fatalf("heartbeat body word0/word1/len = %#x/%#x/%d", body.Word0, body.Word1, len(body.OpaqueBody))
	}
	if got := hex.EncodeToString(request.Trailer[:]); got != "011c9dc5" {
		t.Fatalf("heartbeat trailer = %s", got)
	}
	if !bytes.Equal(body.Marshal(), request.Body) {
		t.Fatal("heartbeat body marshal did not preserve capture body")
	}

	mutatedBodyBytes := append([]byte(nil), request.Body...)
	for _, span := range selectedAccountHeartbeatDynamicSpans {
		for i := span[0]; i < span[1] && i < len(mutatedBodyBytes); i++ {
			mutatedBodyBytes[i] ^= 0xa5
		}
	}
	mutated, err := ParseSelectedAccountHeartbeatBody(mutatedBodyBytes)
	if err != nil {
		t.Fatal(err)
	}
	if !body.StableEqual(mutated) {
		t.Fatal("heartbeat bodies should match across known dynamic spans")
	}

	stableMutationBytes := append([]byte(nil), mutatedBodyBytes...)
	stableMutationBytes[525] ^= 0x01
	stableMutation, err := ParseSelectedAccountHeartbeatBody(stableMutationBytes)
	if err != nil {
		t.Fatal(err)
	}
	if body.StableEqual(stableMutation) {
		t.Fatal("heartbeat bodies should not match when adjacent stable bytes differ")
	}
	if _, err := ParseSelectedAccountHeartbeatBody(make([]byte, 15)); err == nil {
		t.Fatal("short heartbeat body was accepted")
	}
}

func TestSelectedAccountSensorSenseUpdateBodyCaptureRoundTrip(t *testing.T) {
	fixture := loadSelectedAccountBurstFixtureForTest(t, SAFixtureTowerSoloKind06_13)
	request, body, err := ParseSelectedAccountSensorSenseUpdateRequest(fixture.CapturedRequestPayload)
	if err != nil {
		t.Fatal(err)
	}
	if request.Kind != SAKind06 {
		t.Fatalf("selected-account kind = %#x, want kind 0x06", request.Kind)
	}
	if body.Word0 != 0 || body.BodyLen() != 19 {
		t.Fatalf("sensor/sense word0/len = %#x/%d, want 0/19", body.Word0, body.BodyLen())
	}
	if got := hex.EncodeToString(body.Marshal()); got != "000000000031986286c0a00620256080000000" {
		t.Fatalf("sensor/sense body = %s", got)
	}
	if got := hex.EncodeToString(request.Trailer[:]); got != "00000200" {
		t.Fatalf("sensor/sense trailer = %s", got)
	}
	prefix := []byte{
		0x00, 0x00, 0x00, 0x00, 0x00, 0x31, 0x98, 0x62,
		0x86, 0xc0, 0xa0, 0x06, 0x20, 0x25, 0x60, 0x80,
	}
	if !body.HasPrefix(prefix) {
		t.Fatalf("sensor/sense body does not have prefix %x", prefix)
	}
	tail, ok := body.TailAfter(len(prefix))
	if !ok || !bytes.Equal(tail, []byte{0x00, 0x00, 0x00}) {
		t.Fatalf("sensor/sense tail = %x ok=%v, want 000000/true", tail, ok)
	}
	prefixCopy, ok := body.Prefix(len(prefix))
	if !ok || !bytes.Equal(prefixCopy, prefix) {
		t.Fatalf("sensor/sense prefix copy = %x ok=%v", prefixCopy, ok)
	}
	prefixCopy[0] = 0xff
	if body.Marshal()[0] == 0xff {
		t.Fatal("sensor/sense prefix returned mutable body storage")
	}
	if !bytes.Equal(body.Marshal(), request.Body) {
		t.Fatal("sensor/sense body marshal did not preserve capture body")
	}
	if !bytes.Equal(request.Marshal(), fixture.CapturedRequestPayload) {
		t.Fatal("sensor/sense request marshal did not preserve captured envelope")
	}
	if _, err := ParseSelectedAccountSensorSenseUpdateBody([]byte{0, 1, 2}); err == nil {
		t.Fatal("short sensor/sense body was accepted")
	}

	wrongKind := append([]byte(nil), fixture.CapturedRequestPayload...)
	wrongKind[12] = byte(SAActivityClientKeepaliveRequest)
	if _, _, err := ParseSelectedAccountSensorSenseUpdateRequest(wrongKind); err == nil {
		t.Fatal("non-kind-0x06 selected-account request was accepted as sensor/sense")
	}
}

func TestSelectedAccountStatus05BodyCaptureRoundTrip(t *testing.T) {
	source := "captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl"
	row := loadFixtureBAPFrameForTest(t, source, MsgSelectedAccountResp, 379)
	response, err := ParseSelectedAccountResponse(row.Payload)
	if err != nil {
		t.Fatal(err)
	}
	if response.RowKind != 0x05 {
		t.Fatalf("selected-account response kind = %#x, want 0x05", response.RowKind)
	}
	body, err := ParseSelectedAccountStatus05Body(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	if body.SelectorOrStatus != 0 || len(body.OpaqueTail) != 59 {
		t.Fatalf("status body selector/tail = %#x/%d, want 0/59", body.SelectorOrStatus, len(body.OpaqueTail))
	}
	if !bytes.Equal(body.Marshal(), response.Body) {
		t.Fatal("status 0x05 body marshal did not preserve capture body")
	}
	if !bytes.Equal(response.Marshal(), row.Payload) {
		t.Fatal("selected-account response marshal did not preserve captured envelope")
	}

	rebuilt := NewSelectedAccountResponse(response.ServiceToken, response.RowKind, response.Body)
	if !bytes.Equal(rebuilt.Marshal(), row.Payload) {
		t.Fatal("selected-account response constructor did not preserve captured packet")
	}
	if _, err := ParseSelectedAccountStatus05Body([]byte{0, 1, 2}); err == nil {
		t.Fatal("short status 0x05 body was accepted")
	}
}

func loadFixtureBAPFrameForTest(t *testing.T, source string, id uint16, frameOrder int) fixtureFrameRow {
	t.Helper()
	return loadFixtureBAPFrameMatchingForTest(t, source, func(row fixtureFrameRow) bool {
		return row.ID == int(id) && row.FrameOrder == frameOrder
	}, "frame id %#x order %d not found in %s", id, frameOrder, source)
}

func loadFixtureBAPFrameForTestByContext(t *testing.T, source string, id uint16, frameOrder int, context uint32) fixtureFrameRow {
	t.Helper()
	return loadFixtureBAPFrameMatchingForTest(t, source, func(row fixtureFrameRow) bool {
		return row.ID == int(id) && row.FrameOrder == frameOrder && row.Context == context
	}, "frame id %#x order %d context %d not found in %s", id, frameOrder, context, source)
}

func loadFixtureBAPFrameMatchingForTest(t *testing.T, source string, match func(fixtureFrameRow) bool, notFound string, args ...any) fixtureFrameRow {
	t.Helper()
	path, err := resolveRepoRelativePath(source)
	if err != nil {
		t.Fatal(err)
	}
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 64*1024), 8*1024*1024)
	for lineNo := 1; scanner.Scan(); lineNo++ {
		row, err := parseFixtureFrame(scanner.Bytes())
		if err != nil {
			t.Fatalf("%s:%d: %v", source, lineNo, err)
		}
		if row.Kind == "bap_frame" && match(row) {
			return row
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
	t.Fatalf(notFound, args...)
	return fixtureFrameRow{}
}
