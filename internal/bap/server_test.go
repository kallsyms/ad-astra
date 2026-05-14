package bap

import (
	"crypto/aes"
	"crypto/cipher"
	"encoding/binary"
	"encoding/hex"
	"io"
	"net"
	"strings"
	"testing"
	"time"
)

func TestLoginResponseShape(t *testing.T) {
	reply := loginResponse()
	if got := reply[0:2]; got[0] != 0x01 || got[1] != 0x02 {
		t.Fatalf("unexpected frame prefix %x", got)
	}

	bodyLen := binary.BigEndian.Uint32(reply[2:6])
	if int(bodyLen) != len(reply)-6 {
		t.Fatalf("body length = %d, want %d", bodyLen, len(reply)-6)
	}
	if got := binary.BigEndian.Uint16(reply[6:8]); got != 0x1a {
		t.Fatalf("message id = %#x, want 0x1a", got)
	}
	if got := binary.BigEndian.Uint16(reply[12:14]); got != 200 {
		t.Fatalf("status = %d, want 200", got)
	}

	remaining := reply[14:]
	blobLen := binary.BigEndian.Uint32(remaining[0:4])
	if int(blobLen) != len(remaining)-4 {
		t.Fatalf("blob length prefix = %d, want %d", blobLen, len(remaining)-4)
	}
	if blobLen > 0x5c {
		t.Fatalf("blob length = %#x, want <= 0x5c", blobLen)
	}
	if got := blobLen - 0x30; got%0x10 != 0 {
		t.Fatalf("encrypted blob body length = %#x, want AES block aligned", got)
	}

	iv := remaining[4:20]
	if got := string(iv[:15]); got != "d1-local-bap-iv" || iv[15] != 0 {
		t.Fatalf("iv = %x, want d1-local-bap-iv followed by NUL", iv)
	}
}

func TestOpenObservedClientEncryptedFrame(t *testing.T) {
	frame, err := hex.DecodeString("010100000016c3486628987510353689c5b060be6285b504eb4e1518")
	if err != nil {
		t.Fatal(err)
	}
	body := frame[6:]
	plaintext, err := newSessionCrypto().openClientFrame(body[:bapGCMTagSize], body[bapGCMTagSize:])
	if err != nil {
		t.Fatal(err)
	}
	if got := binary.BigEndian.Uint16(plaintext[0:2]); got == 0 {
		t.Fatalf("decoded empty BAP message id from plaintext %x", plaintext)
	}
	t.Logf("plaintext=%x", plaintext)
}

func TestEncryptedAppPushShape(t *testing.T) {
	crypto := newSessionCrypto()
	nonce := append([]byte(nil), crypto.txNonce...)
	frame, err := encryptedAppPush(&crypto, 0x12d, 7, []byte{0xaa, 0xbb})
	if err != nil {
		t.Fatal(err)
	}
	if got := frame[0:2]; got[0] != 0x01 || got[1] != 0x01 {
		t.Fatalf("unexpected encrypted frame prefix %x", got)
	}
	bodyLen := binary.BigEndian.Uint32(frame[2:6])
	if int(bodyLen) != len(frame)-6 {
		t.Fatalf("body length = %d, want %d", bodyLen, len(frame)-6)
	}

	body := frame[6:]
	plaintext := openServerFrameForTest(t, crypto.key, nonce, body[:bapGCMTagSize], body[bapGCMTagSize:])
	if got := binary.BigEndian.Uint16(plaintext[0:2]); got != 0x11 {
		t.Fatalf("message id = %#x, want 0x11", got)
	}
	if got := binary.BigEndian.Uint32(plaintext[2:6]); got != 0 {
		t.Fatalf("context = %#x, want 0", got)
	}

	payload := plaintext[6:]
	if got := payload[0]; got != 1 {
		t.Fatalf("application wrapper marker = %#x, want 1", got)
	}
	if got := binary.BigEndian.Uint32(payload[1:5]); got != 0x12d {
		t.Fatalf("application push id = %#x, want 0x12d", got)
	}
	if got := binary.BigEndian.Uint32(payload[5:9]); got != 2 {
		t.Fatalf("application payload length = %d, want 2", got)
	}
	if got := binary.BigEndian.Uint32(payload[9:13]); got != 7 {
		t.Fatalf("application sequence = %d, want 7", got)
	}
	if got := hex.EncodeToString(payload[13:]); got != "aabb" {
		t.Fatalf("application payload = %s, want aabb", got)
	}
}

func TestParseRawPushHex(t *testing.T) {
	push, err := parseRawPushHex("aabb")
	if err != nil {
		t.Fatal(err)
	}
	if push.bapID != 0x12d {
		t.Fatalf("default BAP id = %#x, want 0x12d", push.bapID)
	}
	if got := hex.EncodeToString(push.payload); got != "aabb" {
		t.Fatalf("default payload = %s, want aabb", got)
	}

	push, err = parseRawPushHex("0xa1:01000000000000000000000000")
	if err != nil {
		t.Fatal(err)
	}
	if push.bapID != 0xa1 {
		t.Fatalf("prefixed BAP id = %#x, want 0xa1", push.bapID)
	}
	if len(push.payload) != 13 || push.payload[0] != 1 {
		t.Fatalf("prefixed payload = %x, want variant-1 13-byte payload", push.payload)
	}

	push, err = parseRawPushHex("app:0x24:0xaabb")
	if err != nil {
		t.Fatal(err)
	}
	if push.bapID != 0x11 {
		t.Fatalf("app-wrapper BAP id = %#x, want 0x11", push.bapID)
	}
	if push.appID != 0x24 {
		t.Fatalf("app-wrapper app id = %#x, want 0x24", push.appID)
	}
	if !push.appWrapper {
		t.Fatal("app-wrapper hex should set appWrapper")
	}
	if got := hex.EncodeToString(push.payload); got != "aabb" {
		t.Fatalf("app-wrapper payload = %s, want aabb", got)
	}
}

func TestParseRawPushHexList(t *testing.T) {
	pushes, err := parseRawPushHexList("mode:direct-bootstrap-valid,app:0x24:0xaabb,0xa1:02")
	if err != nil {
		t.Fatal(err)
	}
	if len(pushes) != 6 {
		t.Fatalf("push count = %d, want 6", len(pushes))
	}
	if got := pushes[0].bapID; got != 0x1b {
		t.Fatalf("first built-in push id = %#x, want 0x1b", got)
	}
	if got := pushes[3].bapID; got != 0x12d {
		t.Fatalf("last built-in push id = %#x, want 0x12d", got)
	}
	if got := pushes[4].bapID; got != 0x11 {
		t.Fatalf("app-wrapper BAP id = %#x, want 0x11", got)
	}
	if got := pushes[4].appID; got != 0x24 {
		t.Fatalf("app-wrapper app id = %#x, want 0x24", got)
	}
	if !pushes[4].appWrapper {
		t.Fatal("app-wrapper entry should set appWrapper")
	}
	if got := hex.EncodeToString(pushes[4].payload); got != "aabb" {
		t.Fatalf("app-wrapper payload = %s, want aabb", got)
	}
	if got := pushes[5].bapID; got != 0xa1 {
		t.Fatalf("direct BAP push id = %#x, want 0xa1", got)
	}
	if got := hex.EncodeToString(pushes[5].payload); got != "02" {
		t.Fatalf("direct BAP payload = %s, want 02", got)
	}
}

func TestBuildHexPushModeComposesBuiltInsAndRawEntries(t *testing.T) {
	pushes, err := buildPushes("hex", "mode:direct-bootstrap-valid,app:0x24:,0xa1:")
	if err != nil {
		t.Fatal(err)
	}
	if len(pushes) != 6 {
		t.Fatalf("push count = %d, want 6", len(pushes))
	}
	if got := pushes[0].bapID; got != 0x1b {
		t.Fatalf("first built-in push id = %#x, want 0x1b", got)
	}
	if got := pushes[4].appID; got != 0x24 {
		t.Fatalf("app-wrapper app id = %#x, want 0x24", got)
	}
	if len(pushes[4].payload) != 0 {
		t.Fatalf("app-wrapper payload len = %d, want 0", len(pushes[4].payload))
	}
	if got := pushes[5].bapID; got != 0xa1 {
		t.Fatalf("direct BAP push id = %#x, want 0xa1", got)
	}
	if len(pushes[5].payload) != 0 {
		t.Fatalf("direct BAP payload len = %d, want 0", len(pushes[5].payload))
	}
}

func TestKnownPushModesAreBuildableAndDiscoverable(t *testing.T) {
	modes := KnownPushModes()
	if len(modes) == 0 {
		t.Fatal("KnownPushModes returned no modes")
	}

	seen := make(map[string]bool, len(modes))
	for _, mode := range modes {
		if seen[mode] {
			t.Fatalf("duplicate known push mode %q", mode)
		}
		seen[mode] = true

		rawHex := ""
		if mode == "hex" {
			rawHex = "0x12d:"
		}
		if _, err := buildPushes(mode, rawHex); err != nil {
			t.Fatalf("known push mode %q did not build: %v", mode, err)
		}
	}

	if !seen["direct-bootstrap-valid-12d4-14-zero-12d16"] {
		t.Fatal("route-source probe mode is missing from KnownPushModes")
	}

	_, err := buildPushes("missing-mode", "")
	if err == nil {
		t.Fatal("missing mode built successfully, want error")
	}
	if !strings.Contains(err.Error(), "direct-bootstrap-valid-12d4-14-zero-12d16") {
		t.Fatalf("unknown mode error = %q, want known-mode list", err.Error())
	}
}

func TestCountedProfileBufferPayload(t *testing.T) {
	pushes, err := buildPushes("direct-1b-counted-profile", "")
	if err != nil {
		t.Fatalf("direct-1b-counted-profile build failed: %v", err)
	}
	if len(pushes) != 1 || pushes[0].bapID != 0x1b {
		t.Fatalf("direct-1b-counted-profile pushes = %+v, want one direct 0x1b push", pushes)
	}
	payload := pushes[0].payload
	want := "d1-local-profile"
	if len(payload) != 0x100 {
		t.Fatalf("counted profile payload len = %#x, want 0x100", len(payload))
	}
	if got := int(payload[0]); got != len(want) {
		t.Fatalf("counted profile length byte = %d, want %d", got, len(want))
	}
	if got := string(payload[1 : 1+len(want)]); got != want {
		t.Fatalf("counted profile bytes = %q, want %q", got, want)
	}
}

func TestDescribePushes(t *testing.T) {
	pushes := []appPush{
		{bapID: 0x11, appID: 0x12d, payload: []byte{0xaa, 0xbb}, appWrapper: true},
		{bapID: 0xfa},
	}
	if got := describePushes(pushes); got != "#1:bap=0x11(application-wrapper)/app=0x12d(activity-state)/len=2 #2:bap=0xfa(keepalive-request)/len=0" {
		t.Fatalf("describePushes = %q", got)
	}
}

func TestDescribePushPayloads(t *testing.T) {
	longPayload := []byte{
		0x00, 0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07,
		0x08, 0x09, 0x0a, 0x0b, 0x0c, 0x0d, 0x0e, 0x0f,
		0x10, 0x11,
	}
	pushes := []appPush{
		{bapID: 0x11, appID: 0x12d, payload: longPayload, appWrapper: true},
		{bapID: 0xfa},
	}

	if got, want := payloadHeadHex(longPayload, 4), "00010203"; got != want {
		t.Fatalf("payloadHeadHex = %q, want %q", got, want)
	}
	if got, want := payloadTailHex(longPayload, 4), "0e0f1011"; got != want {
		t.Fatalf("payloadTailHex = %q, want %q", got, want)
	}
	if got := payloadTailHex(longPayload[:4], 4); got != "" {
		t.Fatalf("payloadTailHex exact length = %q, want empty tail", got)
	}

	got := describePushPayloads(pushes)
	want := "#1:0x11(application-wrapper)/app=0x12d(activity-state)/len=18/sha256_8=" +
		payloadDigestPrefixHex(longPayload) +
		"/head=000102030405060708090a0b0c0d0e0f/tail=02030405060708090a0b0c0d0e0f1011 " +
		"#2:0xfa(keepalive-request)/len=0/sha256_8=" + payloadDigestPrefixHex(nil)
	if got != want {
		t.Fatalf("describePushPayloads = %q, want %q", got, want)
	}
}

func TestDescribeMessageIDs(t *testing.T) {
	if got := describeMessageIDs(nil); got != "" {
		t.Fatalf("describeMessageIDs(nil) = %q, want empty string", got)
	}
	if got := describeMessageIDs([]uint16{0x19, 0x79, 0x12e, 0xfa, 0x0a}); got != "0x19(session-login-request) -> 0x79(encrypted-handshake-request) -> 0x12e(nat-report) -> 0xfa(keepalive-request) -> 0xa(generated-completion-request)" {
		t.Fatalf("describeMessageIDs = %q", got)
	}

	state := &bapConnState{}
	state.recordClientMessage(0x19)
	state.recordServerMessage(0x1a)
	if got := describeMessageIDs(state.clientMessages); got != "0x19(session-login-request)" {
		t.Fatalf("client summary = %q", got)
	}
	if got := describeMessageIDs(state.serverMessages); got != "0x1a(session-login-response)" {
		t.Fatalf("server summary = %q", got)
	}
}

func TestBAPMessageNames(t *testing.T) {
	tests := []struct {
		id   uint16
		want string
	}{
		{id: 0x19, want: "session-login-request"},
		{id: 0x1a, want: "session-login-response"},
		{id: 0x79, want: "encrypted-handshake-request"},
		{id: 0x7a, want: "encrypted-handshake-status"},
		{id: 0x12e, want: "nat-report"},
		{id: 0x12f, want: "nat-report-status"},
		{id: 0xfa, want: "keepalive-request"},
		{id: 0xfb, want: "keepalive-status"},
		{id: 0x0a, want: "generated-completion-request"},
		{id: 0x0b, want: "generated-completion-response"},
		{id: 0x12d, want: "activity-state"},
		{id: 0xffff, want: ""},
	}

	for _, tt := range tests {
		if got := bapMessageName(tt.id); got != tt.want {
			t.Fatalf("bapMessageName(%#x) = %q, want %q", tt.id, got, tt.want)
		}
	}
	if got := bapAppIDName(0x12d); got != "activity-state" {
		t.Fatalf("bapAppIDName(0x12d) = %q, want activity-state", got)
	}
}

func TestKnownZeroAResponseModesAreDiscoverable(t *testing.T) {
	modes := KnownZeroAResponseModes()
	if len(modes) == 0 {
		t.Fatal("KnownZeroAResponseModes returned no modes")
	}

	seen := make(map[string]bool, len(modes))
	for _, mode := range modes {
		if seen[mode] {
			t.Fatalf("duplicate known 0x0a response mode %q", mode)
		}
		seen[mode] = true
	}
	for _, mode := range []string{
		"off",
		"id0b-statusc8-token1f7-msg0-handle1-term",
		"id0b-token1f7-entry18-selector-term",
		"0a-then-id0b-statusc8-token1f7-msg0-handle1-term",
		"hex:<payload>",
		"id0b-hex:<payload>",
	} {
		if !seen[mode] {
			t.Fatalf("0x0a response mode %q is missing from KnownZeroAResponseModes", mode)
		}
	}

	_, _, err := buildZeroAResponsePayload("missing-mode", nil)
	if err == nil {
		t.Fatal("missing 0x0a response mode built successfully, want error")
	}
	if !strings.Contains(err.Error(), "id0b-statusc8-token1f7-msg0-handle1-term") ||
		!strings.Contains(err.Error(), "id0b-hex:<payload>") {
		t.Fatalf("unknown 0x0a mode error = %q, want known-mode list", err.Error())
	}
}

func TestBuildZeroAResponsePayload(t *testing.T) {
	request := []byte{0x01, 0x02, 0x03}
	liveRequest, err := hex.DecodeString("01f752504353335f374b434a305549556355")
	if err != nil {
		t.Fatal(err)
	}
	payload, shouldReply, err := buildZeroAResponsePayload("", request)
	if err != nil {
		t.Fatal(err)
	}
	if shouldReply || payload != nil {
		t.Fatalf("default 0x0a response shouldReply=%v payload=%x, want false/nil", shouldReply, payload)
	}

	payload, shouldReply, err = buildZeroAResponsePayload("echo", request)
	if err != nil {
		t.Fatal(err)
	}
	if !shouldReply {
		t.Fatal("echo 0x0a response disabled, want reply")
	}
	if got := hex.EncodeToString(payload); got != "010203" {
		t.Fatalf("echo 0x0a payload = %s, want echo", got)
	}
	payload[0] = 0xff
	if request[0] == 0xff {
		t.Fatal("echo response aliases request payload")
	}

	payload, shouldReply, err = buildZeroAResponsePayload("zero16", request)
	if err != nil {
		t.Fatal(err)
	}
	if !shouldReply || len(payload) != 0x10 {
		t.Fatalf("zero16 response shouldReply=%v len=%d, want true/16", shouldReply, len(payload))
	}
	for i, b := range payload {
		if b != 0 {
			t.Fatalf("zero16 byte %d = %#x, want 0", i, b)
		}
	}

	payload, shouldReply, err = buildZeroAResponsePayload("token1f7-zero8", request)
	if err != nil {
		t.Fatal(err)
	}
	if !shouldReply {
		t.Fatal("token1f7-zero8 0x0a response disabled, want reply")
	}
	if got := hex.EncodeToString(payload); got != "01f70000000000000000" {
		t.Fatalf("token1f7-zero8 payload = %s, want token plus zero body", got)
	}

	payload, shouldReply, err = buildZeroAResponsePayload("token1f8-zero8", request)
	if err != nil {
		t.Fatal(err)
	}
	if !shouldReply {
		t.Fatal("token1f8-zero8 0x0a response disabled, want reply")
	}
	if got := hex.EncodeToString(payload); got != "01f80000000000000000" {
		t.Fatalf("token1f8-zero8 payload = %s, want token plus zero body", got)
	}

	payload, shouldReply, err = buildZeroAResponsePayload("token1f8-zero8-term", request)
	if err != nil {
		t.Fatal(err)
	}
	if !shouldReply {
		t.Fatal("token1f8-zero8-term 0x0a response disabled, want reply")
	}
	if got := hex.EncodeToString(payload); got != "01f8000000000000000000" {
		t.Fatalf("token1f8-zero8-term payload = %s, want token plus zero body and terminal bit byte", got)
	}

	payload, shouldReply, err = buildZeroAResponsePayload("token1f7-msg0-handle1-raw8-term", request)
	if err != nil {
		t.Fatal(err)
	}
	if !shouldReply {
		t.Fatal("token1f7-msg0-handle1-raw8-term 0x0a response disabled, want reply")
	}
	if got := hex.EncodeToString(payload); got != "01f7000000000000000100" {
		t.Fatalf("token1f7-msg0-handle1-raw8-term payload = %s, want token plus handle qword and terminal bit byte", got)
	}

	payload, shouldReply, err = buildZeroAResponsePayload("token1f7-msg0-handle1-raw9-term", request)
	if err != nil {
		t.Fatal(err)
	}
	if !shouldReply {
		t.Fatal("token1f7-msg0-handle1-raw9-term 0x0a response disabled, want reply")
	}
	if got := hex.EncodeToString(payload); got != "01f700000000000000000100" {
		t.Fatalf("token1f7-msg0-handle1-raw9-term payload = %s, want token plus type byte, handle qword, and terminal bit byte", got)
	}

	payload, shouldReply, err = buildZeroAResponsePayload("token1f7-zero-identity-handle1-term", request)
	if err != nil {
		t.Fatal(err)
	}
	if !shouldReply {
		t.Fatal("token1f7-zero-identity-handle1-term 0x0a response disabled, want reply")
	}
	wantZeroIdentity := "01f7" +
		"000000000000000000000000000000000000000000000000000000000000000000000000" +
		"0000000000000001" +
		"00"
	if got := hex.EncodeToString(payload); got != wantZeroIdentity {
		t.Fatalf("token1f7-zero-identity-handle1-term payload = %s, want schema-valid zero identity body", got)
	}

	payload, shouldReply, err = buildZeroAResponsePayload("token1f7-msg0-id1-handle1-term", request)
	if err != nil {
		t.Fatal(err)
	}
	if !shouldReply {
		t.Fatal("token1f7-msg0-id1-handle1-term 0x0a response disabled, want reply")
	}
	wantMsg0ID1 := "01f7" +
		"000000000000000000000000000000010000000000000000000000000000000000000000" +
		"0000000000000001" +
		"00"
	if got := hex.EncodeToString(payload); got != wantMsg0ID1 {
		t.Fatalf("token1f7-msg0-id1-handle1-term payload = %s, want schema-valid message type 0 and id/handle 1 body", got)
	}
	if got := zeroAResponseMessageID("token1f7-msg0-id1-handle1-term"); got != 0x0a {
		t.Fatalf("token1f7-msg0-id1-handle1-term response id = %#x, want 0x0a", got)
	}

	payload, shouldReply, err = buildZeroAResponsePayload("id0b-echo", request)
	if err != nil {
		t.Fatal(err)
	}
	if !shouldReply {
		t.Fatal("id0b-echo response disabled, want reply")
	}
	if got := hex.EncodeToString(payload); got != hex.EncodeToString(request) {
		t.Fatalf("id0b-echo payload = %s, want request echo", got)
	}
	if got := zeroAResponseMessageID("id0b-echo"); got != 0x0b {
		t.Fatalf("id0b-echo response id = %#x, want 0x0b", got)
	}

	payload, shouldReply, err = buildZeroAResponsePayload("id0b-token1f7-request-id-term", liveRequest)
	if err != nil {
		t.Fatal(err)
	}
	if !shouldReply {
		t.Fatal("id0b-token1f7-request-id-term response disabled, want reply")
	}
	wantID0BRequestID := "01f7" +
		"52504353335f374b" +
		"434a3055" +
		"49556355" +
		"00"
	if got := hex.EncodeToString(payload); got != wantID0BRequestID {
		t.Fatalf("id0b-token1f7-request-id-term payload = %s, want request identity fields and terminal bits", got)
	}
	if got := zeroAResponseMessageID("id0b-token1f7-request-id-term"); got != 0x0b {
		t.Fatalf("id0b-token1f7-request-id-term response id = %#x, want 0x0b", got)
	}

	payload, shouldReply, err = buildZeroAResponsePayload("id0b-token1f7-msg0-handle1-term", request)
	if err != nil {
		t.Fatal(err)
	}
	if !shouldReply {
		t.Fatal("id0b-token1f7-msg0-handle1-term 0x0a response disabled, want reply")
	}
	wantID0BMsg0 := "01f7" +
		"0000000000000001" +
		"00000000" +
		"00000000" +
		"00"
	if got := hex.EncodeToString(payload); got != wantID0BMsg0 {
		t.Fatalf("id0b-token1f7-msg0-handle1-term payload = %s, want dir1 message body probe", got)
	}
	if got := zeroAResponseMessageID("id0b-token1f7-msg0-handle1-term"); got != 0x0b {
		t.Fatalf("id0b-token1f7-msg0-handle1-term response id = %#x, want 0x0b", got)
	}

	payload, shouldReply, err = buildZeroAResponsePayload("id0b-statusc8-token1f7-msg0-handle1-term", request)
	if err != nil {
		t.Fatal(err)
	}
	if !shouldReply {
		t.Fatal("id0b-statusc8-token1f7-msg0-handle1-term 0x0a response disabled, want reply")
	}
	wantID0BStatusC8Msg0 := "00c8" + wantID0BMsg0
	if got := hex.EncodeToString(payload); got != wantID0BStatusC8Msg0 {
		t.Fatalf("id0b-statusc8-token1f7-msg0-handle1-term payload = %s, want status plus dir1 message body probe", got)
	}
	if got := zeroAResponseMessageID("id0b-statusc8-token1f7-msg0-handle1-term"); got != 0x0b {
		t.Fatalf("id0b-statusc8-token1f7-msg0-handle1-term response id = %#x, want 0x0b", got)
	}

	payload, shouldReply, err = buildZeroAResponsePayload("id0b-token1f7-msg0-handle1-opt-scalars-term", request)
	if err != nil {
		t.Fatal(err)
	}
	if !shouldReply {
		t.Fatal("id0b-token1f7-msg0-handle1-opt-scalars-term 0x0a response disabled, want reply")
	}
	wantID0BMsg0OptScalars := "01f7" +
		"0000000000000001" +
		"00000000" +
		"00000000" +
		"8000000000000000" +
		"c000000000000000" +
		"4400000004"
	if got := hex.EncodeToString(payload); got != wantID0BMsg0OptScalars {
		t.Fatalf("id0b-token1f7-msg0-handle1-opt-scalars-term payload = %s, want dir1 message body with optional scalar fields", got)
	}
	if got := zeroAResponseMessageID("id0b-token1f7-msg0-handle1-opt-scalars-term"); got != 0x0b {
		t.Fatalf("id0b-token1f7-msg0-handle1-opt-scalars-term response id = %#x, want 0x0b", got)
	}

	payload, shouldReply, err = buildZeroAResponsePayload("id0b-token1f7-entry18-selector-term", request)
	if err != nil {
		t.Fatal(err)
	}
	if !shouldReply {
		t.Fatal("id0b-token1f7-entry18-selector-term 0x0a response disabled, want reply")
	}
	wantID0BEntry18 := "01f7" +
		"8080345b00000000" +
		"00000000" +
		"00000000" +
		"00"
	if got := hex.EncodeToString(payload); got != wantID0BEntry18 {
		t.Fatalf("id0b-token1f7-entry18-selector-term payload = %s, want entry-18 selector probe", got)
	}
	if got := zeroAResponseMessageID("id0b-token1f7-entry18-selector-term"); got != 0x0b {
		t.Fatalf("id0b-token1f7-entry18-selector-term response id = %#x, want 0x0b", got)
	}

	payload, shouldReply, err = buildZeroAResponsePayload("hex:01f7aabb", request)
	if err != nil {
		t.Fatal(err)
	}
	if !shouldReply {
		t.Fatal("hex 0x0a response disabled, want reply")
	}
	if got := hex.EncodeToString(payload); got != "01f7aabb" {
		t.Fatalf("hex 0x0a payload = %s, want literal payload", got)
	}

	payload, shouldReply, err = buildZeroAResponsePayload("id0b-hex:01f7ccdd", request)
	if err != nil {
		t.Fatal(err)
	}
	if !shouldReply {
		t.Fatal("id0b-hex 0x0a response disabled, want reply")
	}
	if got := hex.EncodeToString(payload); got != "01f7ccdd" {
		t.Fatalf("id0b-hex payload = %s, want literal payload", got)
	}
	if got := zeroAResponseMessageID("id0b-hex:01f7ccdd"); got != 0x0b {
		t.Fatalf("id0b-hex response id = %#x, want 0x0b", got)
	}

	payload, shouldReply, err = buildZeroAResponsePayload("off", request)
	if err != nil {
		t.Fatal(err)
	}
	if shouldReply || payload != nil {
		t.Fatalf("off response shouldReply=%v payload=%x, want false/nil", shouldReply, payload)
	}
}

func TestBuildZeroAResponsesPair(t *testing.T) {
	responses, shouldReply, err := buildZeroAResponses("0a-then-id0b-statusc8-token1f7-msg0-handle1-term", []byte{0x01, 0xf7})
	if err != nil {
		t.Fatal(err)
	}
	if !shouldReply {
		t.Fatal("paired 0x0a/0x0b response disabled, want reply")
	}
	if len(responses) != 2 {
		t.Fatalf("response count = %d, want 2", len(responses))
	}
	if responses[0].msgID != 0x0a || responses[0].mode != "token1f7-msg0-id1-handle1-term" {
		t.Fatalf("first response = id %#x mode %q, want 0x0a token1f7-msg0-id1-handle1-term", responses[0].msgID, responses[0].mode)
	}
	if responses[1].msgID != 0x0b || responses[1].mode != "id0b-statusc8-token1f7-msg0-handle1-term" {
		t.Fatalf("second response = id %#x mode %q, want 0x0b id0b-statusc8-token1f7-msg0-handle1-term", responses[1].msgID, responses[1].mode)
	}
	if got := hex.EncodeToString(responses[1].payload); got != "00c801f70000000000000001000000000000000000" {
		t.Fatalf("paired id0b payload = %s, want status+c8 dir1 handle body", got)
	}
	if got := describeGeneratedResponses(responses); !strings.Contains(got, "#1:id=0xa(generated-completion-request)") ||
		!strings.Contains(got, "#2:id=0xb(generated-completion-response)") ||
		!strings.Contains(got, "/sha256_8=") {
		t.Fatalf("describeGeneratedResponses = %q, want ids and payload fingerprints", got)
	}
}

func TestImmediateZeroAResponsePairOrder(t *testing.T) {
	state := &bapConnState{
		crypto:      newSessionCrypto(),
		cryptoReady: true,
	}
	serverKey := append([]byte(nil), state.crypto.key...)
	serverNonce := append([]byte(nil), state.crypto.txNonce...)
	clientCrypto := newSessionCrypto()
	conn := &recordingConn{}
	srv := &Server{
		ZeroAResponse: "0a-then-id0b-statusc8-token1f7-msg0-handle1-term",
	}

	srv.handleEncryptedFrame(conn, "test", encryptedClientBodyForTest(t, &clientCrypto, 0x0a, 3, []byte{0x01, 0xf7}), state)
	if len(conn.writes) != 2 {
		t.Fatalf("paired response wrote %d frames, want 2", len(conn.writes))
	}

	got := decodeServerMessagesForTest(t, serverKey, serverNonce, conn.writes)
	wantIDs := []uint16{0x0a, 0x0b}
	for i := range wantIDs {
		if got[i].id != wantIDs[i] || got[i].context != 3 {
			t.Fatalf("message %d = id %#x context %d, want id %#x context 3",
				i, got[i].id, got[i].context, wantIDs[i])
		}
	}
}

func TestPendingZeroAResponseFirstKeepaliveOrder(t *testing.T) {
	tests := []struct {
		name         string
		order        string
		wantIDs      []uint16
		wantContexts []uint32
	}{
		{
			name:         "default after status",
			wantIDs:      []uint16{0xfb, 0x0b},
			wantContexts: []uint32{4, 3},
		},
		{
			name:         "explicit after status",
			order:        "after-status",
			wantIDs:      []uint16{0xfb, 0x0b},
			wantContexts: []uint32{4, 3},
		},
		{
			name:         "before status",
			order:        "before-status",
			wantIDs:      []uint16{0x0b, 0xfb},
			wantContexts: []uint32{3, 4},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			state := &bapConnState{
				crypto:      newSessionCrypto(),
				cryptoReady: true,
			}
			serverKey := append([]byte(nil), state.crypto.key...)
			serverNonce := append([]byte(nil), state.crypto.txNonce...)
			clientCrypto := newSessionCrypto()
			conn := &recordingConn{}
			srv := &Server{
				ZeroAResponse: "id0b-token1f7-msg0-handle1-term",
				ZeroATrigger:  "first-keepalive",
				ZeroAOrder:    tt.order,
			}

			srv.handleEncryptedFrame(conn, "test", encryptedClientBodyForTest(t, &clientCrypto, 0x0a, 3, []byte{0x01, 0xf7}), state)
			if len(conn.writes) != 0 {
				t.Fatalf("0x0a with first-keepalive trigger wrote %d frames, want 0", len(conn.writes))
			}
			if len(state.pendingZeroAReplies) == 0 || state.pendingZeroAContext != 3 {
				t.Fatalf("pending 0x0a response context=%d replies=%v, want queued context 3", state.pendingZeroAContext, state.pendingZeroAReplies)
			}

			srv.handleEncryptedFrame(conn, "test", encryptedClientBodyForTest(t, &clientCrypto, 0xfa, 4, nil), state)
			if len(conn.writes) != 2 {
				t.Fatalf("first keepalive wrote %d frames, want 2", len(conn.writes))
			}
			if state.pendingZeroAReplies != nil || state.pendingZeroAContext != 0 {
				t.Fatalf("pending 0x0a response not cleared: context=%d replies=%v", state.pendingZeroAContext, state.pendingZeroAReplies)
			}

			got := decodeServerMessagesForTest(t, serverKey, serverNonce, conn.writes)
			for i := range tt.wantIDs {
				if got[i].id != tt.wantIDs[i] || got[i].context != tt.wantContexts[i] {
					t.Fatalf("message %d = id %#x context %d, want id %#x context %d",
						i, got[i].id, got[i].context, tt.wantIDs[i], tt.wantContexts[i])
				}
			}
		})
	}
}

func TestPendingZeroAResponseAfterPushesPerTrigger(t *testing.T) {
	state := &bapConnState{
		crypto:      newSessionCrypto(),
		cryptoReady: true,
	}
	serverKey := append([]byte(nil), state.crypto.key...)
	serverNonce := append([]byte(nil), state.crypto.txNonce...)
	clientCrypto := newSessionCrypto()
	conn := &recordingConn{}
	srv := &Server{
		PushMode:      "direct-bootstrap-valid-14-zero",
		PushTrigger:   "first-keepalive",
		PushCadence:   "per-trigger",
		ZeroAResponse: "id0b-token1f7-msg0-handle1-term",
		ZeroATrigger:  "first-keepalive",
		ZeroAOrder:    "after-pushes",
	}

	srv.handleEncryptedFrame(conn, "test", encryptedClientBodyForTest(t, &clientCrypto, 0x0a, 3, []byte{0x01, 0xf7}), state)
	if len(conn.writes) != 0 {
		t.Fatalf("0x0a with after-pushes trigger wrote %d frames, want 0", len(conn.writes))
	}

	for i := range 5 {
		context := uint32(4 + i)
		srv.handleEncryptedFrame(conn, "test", encryptedClientBodyForTest(t, &clientCrypto, 0xfa, context, nil), state)
		wantWrites := (i + 1) * 2
		if i == 4 {
			wantWrites = 11
		}
		if len(conn.writes) != wantWrites {
			t.Fatalf("keepalive %d wrote %d frames, want %d", i+1, len(conn.writes), wantWrites)
		}
	}
	if state.pendingZeroAReplies != nil || state.pendingZeroAContext != 0 {
		t.Fatalf("pending 0x0a response not cleared: context=%d replies=%v", state.pendingZeroAContext, state.pendingZeroAReplies)
	}

	got := decodeServerMessagesForTest(t, serverKey, serverNonce, conn.writes)
	wantIDs := []uint16{0xfb, 0x1b, 0xfb, 0x09, 0xfb, 0x7b, 0xfb, 0x12d, 0xfb, 0x14, 0x0b}
	wantContexts := []uint32{4, 1, 5, 2, 6, 3, 7, 4, 8, 5, 3}
	if len(got) != len(wantIDs) {
		t.Fatalf("decoded %d messages, want %d", len(got), len(wantIDs))
	}
	for i := range wantIDs {
		if got[i].id != wantIDs[i] || got[i].context != wantContexts[i] {
			t.Fatalf("message %d = id %#x context %d, want id %#x context %d",
				i, got[i].id, got[i].context, wantIDs[i], wantContexts[i])
		}
	}
}

func TestParserValidPayloadShapes(t *testing.T) {
	list := oneRecordListPayload(true, 0)
	if len(list) != 25 {
		t.Fatalf("0x7b one-record payload length = %#x, want 0x19", len(list))
	}
	if got := binary.BigEndian.Uint32(list[0:4]); got != 1 {
		t.Fatalf("0x7b record count = %d, want 1", got)
	}
	if got := binary.BigEndian.Uint32(list[4:8]); got != 1 {
		t.Fatalf("0x7b record id = %d, want 1", got)
	}
	if got := binary.BigEndian.Uint64(list[8:16]); got != 1 {
		t.Fatalf("0x7b record key = %d, want 1", got)
	}
	if got := list[20]; got != 0 {
		t.Fatalf("0x7b default record flags = %#x, want 0", got)
	}
	if got := binary.BigEndian.Uint32(list[21:25]); got != 0 {
		t.Fatalf("0x7b child count = %d, want 0", got)
	}
	flagged := oneRecordListPayload(true, 1)
	if got := flagged[20]; got != 1 {
		t.Fatalf("0x7b flagged record flags = %#x, want bit 0 set", got)
	}

	compact := compactRecordPayload(true)
	if len(compact) != 0x0e {
		t.Fatalf("0x7c compact payload length = %#x, want 0x0e", len(compact))
	}
	if got := binary.BigEndian.Uint32(compact[0:4]); got != 1 {
		t.Fatalf("0x7c record id = %d, want 1", got)
	}
	if got := binary.BigEndian.Uint64(compact[4:12]); got != 1 {
		t.Fatalf("0x7c record key = %d, want 1", got)
	}

	nine := compactNinePayload(0, 0xffffffff)
	if len(nine) != 9 {
		t.Fatalf("compact nine payload length = %#x, want 9", len(nine))
	}
	if got := binary.BigEndian.Uint32(nine[1:5]); got != 0xffffffff {
		t.Fatalf("compact nine payload value = %#x, want 0xffffffff", got)
	}

	selected := selectedAccountPayloadWithIDs()
	if len(selected) != 0x11 {
		t.Fatalf("selected-account payload length = %#x, want 0x11", len(selected))
	}
	if got := selected[0]; got != 1 {
		t.Fatalf("selected-account variant = %#x, want 1", got)
	}
	if got := binary.BigEndian.Uint64(selected[1:9]); got != 1 {
		t.Fatalf("selected-account account id = %#x, want 1", got)
	}
	if got := binary.BigEndian.Uint32(selected[9:13]); got != 1 {
		t.Fatalf("selected-account record id = %#x, want 1", got)
	}
	if got := binary.BigEndian.Uint32(selected[13:17]); got != 0 {
		t.Fatalf("selected-account blob length = %#x, want 0", got)
	}

	bind := parentBindPayload(4, 1, 2)
	if len(bind) != 0x11 {
		t.Fatalf("parent bind payload length = %#x, want 0x11", len(bind))
	}
	if bind[0] != 4 {
		t.Fatalf("parent bind type = %#x, want 4", bind[0])
	}
	if got := binary.BigEndian.Uint64(bind[8:16]); got != 1 {
		t.Fatalf("parent bind key = %#x, want 1", got)
	}
	if bind[0x10] != 2 {
		t.Fatalf("parent bind state arg = %#x, want 2", bind[0x10])
	}

	snapshot := parentSnapshotPayload(4, 1, 0, 1)
	if len(snapshot) != 25 {
		t.Fatalf("parent snapshot payload length = %#x, want 25", len(snapshot))
	}
	if got := binary.BigEndian.Uint32(snapshot[4:8]); got != 4 {
		t.Fatalf("parent snapshot type = %#x, want 4", got)
	}
	if got := binary.BigEndian.Uint64(snapshot[8:16]); got != 1 {
		t.Fatalf("parent snapshot key = %#x, want 1", got)
	}
	if snapshot[20] != 1 {
		t.Fatalf("parent snapshot flags = %#x, want 1", snapshot[20])
	}

	pushes, err := buildPushes("direct-7b-type4-childschema-full", "")
	if err != nil {
		t.Fatalf("direct-7b-type4-childschema-full build failed: %v", err)
	}
	if len(pushes) != 1 || pushes[0].bapID != 0x7b {
		t.Fatalf("direct-7b-type4-childschema-full pushes = %+v, want one 0x7b push", pushes)
	}
	if got := binary.BigEndian.Uint32(pushes[0].payload[21:25]); got != 1 {
		t.Fatalf("direct-7b-type4-childschema-full child count = %#x, want 1", got)
	}
	if got := binary.BigEndian.Uint32(pushes[0].payload[25:29]); got != type4Class2ChildHeaderToken {
		t.Fatalf("direct-7b-type4-childschema-full child type = %#x, want %#x", got, uint32(type4Class2ChildHeaderToken))
	}

	pushes, err = buildPushes("direct-7b-type4-snapshot-a1-emptyblob", "")
	if err != nil {
		t.Fatalf("direct-7b-type4-snapshot-a1-emptyblob build failed: %v", err)
	}
	if len(pushes) != 2 {
		t.Fatalf("direct-7b-type4-snapshot-a1-emptyblob push count = %d, want 2", len(pushes))
	}
	if pushes[0].bapID != 0x7b || pushes[1].bapID != 0xa1 {
		t.Fatalf("direct-7b-type4-snapshot-a1-emptyblob pushes = %+v, want 0x7b then 0xa1", pushes)
	}
	if got := hex.EncodeToString(pushes[1].payload); got != "020000000000000000" {
		t.Fatalf("0xa1 empty blob payload = %s, want parser-valid empty kind-2 blob", got)
	}

	pushes, err = buildPushes("direct-profile-zero-account", "")
	if err != nil {
		t.Fatalf("direct-profile-zero-account build failed: %v", err)
	}
	if len(pushes) != 2 {
		t.Fatalf("direct-profile-zero-account push count = %d, want 2", len(pushes))
	}
	if pushes[0].bapID != 0x1b || pushes[1].bapID != 0x09 {
		t.Fatalf("direct-profile-zero-account pushes = %+v, want 0x1b then 0x09", pushes)
	}
	if got := hex.EncodeToString(pushes[1].payload); got != "0100000000000000000000000000000000" {
		t.Fatalf("direct-profile-zero-account selected-account payload = %s, want zero-account variant", got)
	}

	mode4 := mode4ActivityPayload()
	if len(mode4) != 0x74 {
		t.Fatalf("0x12d mode-4 payload length = %#x, want 0x74", len(mode4))
	}
	if got := binary.BigEndian.Uint16(mode4[0x18:0x1a]); got != 0x24 {
		t.Fatalf("0x12d field at 0x18 = %#x, want 0x24", got)
	}
	if got := binary.BigEndian.Uint16(mode4[0x6a:0x6c]); got != 4 {
		t.Fatalf("0x12d mode field = %#x, want 4", got)
	}

	mode16 := mode16ActivityPayload()
	if len(mode16) != 0x80 {
		t.Fatalf("0x12d mode-16 payload length = %#x, want 0x80", len(mode16))
	}
	if got := binary.BigEndian.Uint16(mode16[0x18:0x1a]); got != 0x24 {
		t.Fatalf("0x12d mode-16 field at 0x18 = %#x, want 0x24", got)
	}
	if got := binary.BigEndian.Uint16(mode16[0x6a:0x6c]); got != 0x10 {
		t.Fatalf("0x12d mode-16 mode field = %#x, want 0x10", got)
	}
	if got := binary.BigEndian.Uint16(mode16[0x6c:0x6e]); got != 1 {
		t.Fatalf("0x12d mode-16 selected id = %#x, want 1", got)
	}
	if got := binary.BigEndian.Uint32(mode16[0x7c:0x80]); got != 1 {
		t.Fatalf("0x12d mode-16 record key = %#x, want 1", got)
	}
}

func TestBuildBootstrapParent0Class1Probe(t *testing.T) {
	pushes, err := buildPushes("direct-bootstrap-valid-14-zero-7b0c1", "")
	if err != nil {
		t.Fatalf("direct-bootstrap-valid-14-zero-7b0c1 build failed: %v", err)
	}
	if len(pushes) != 6 {
		t.Fatalf("push count = %d, want 6", len(pushes))
	}
	last := pushes[len(pushes)-1]
	if last.bapID != 0x7b {
		t.Fatalf("last push id = %#x, want 0x7b", last.bapID)
	}
	if got := binary.BigEndian.Uint32(last.payload[4:8]); got != 0 {
		t.Fatalf("parent type = %#x, want 0", got)
	}
	if got := binary.BigEndian.Uint64(last.payload[8:16]); got != 0 {
		t.Fatalf("parent key = %#x, want 0", got)
	}
	if got := binary.BigEndian.Uint32(last.payload[21:25]); got != 1 {
		t.Fatalf("child count = %#x, want 1", got)
	}
	childPayload := last.payload[25:]
	if got := binary.BigEndian.Uint32(childPayload[0:4]); got != parent0Class1ChildHeaderToken {
		t.Fatalf("child type = %#x, want %#x", got, parent0Class1ChildHeaderToken)
	}
	if got := binary.BigEndian.Uint64(childPayload[4:12]); got != 1 {
		t.Fatalf("child key = %#x, want 1", got)
	}
	if got := binary.BigEndian.Uint32(childPayload[12:16]); got != 9 {
		t.Fatalf("child body len = %#x, want 9", got)
	}
	if got := hex.EncodeToString(childPayload[16:]); got != "800000000000000080" {
		t.Fatalf("child body = %s, want minimal key bitstream", got)
	}
}

func TestBuildBootstrapWith14Modes(t *testing.T) {
	tests := []struct {
		mode string
		want uint32
	}{
		{mode: "direct-bootstrap-valid-14-zero", want: 0},
		{mode: "direct-bootstrap-valid-14-minus1", want: 0xffffffff},
		{mode: "direct-bootstrap-valid16-14-zero", want: 0},
	}

	for _, tt := range tests {
		pushes, err := buildPushes(tt.mode, "")
		if err != nil {
			t.Fatalf("%s build failed: %v", tt.mode, err)
		}
		if len(pushes) != 5 {
			t.Fatalf("%s push count = %d, want 5", tt.mode, len(pushes))
		}
		last := pushes[len(pushes)-1]
		if last.bapID != 0x14 {
			t.Fatalf("%s last push id = %#x, want 0x14", tt.mode, last.bapID)
		}
		if got := binary.BigEndian.Uint32(last.payload[1:5]); got != tt.want {
			t.Fatalf("%s 0x14 value = %#x, want %#x", tt.mode, got, tt.want)
		}
	}

	pushes, err := buildPushes("direct-bootstrap-valid-14-zero-12d16", "")
	if err != nil {
		t.Fatalf("direct-bootstrap-valid-14-zero-12d16 build failed: %v", err)
	}
	if len(pushes) != 5 {
		t.Fatalf("direct-bootstrap-valid-14-zero-12d16 push count = %d, want 5", len(pushes))
	}
	if got := pushes[3].bapID; got != 0x14 {
		t.Fatalf("direct-bootstrap-valid-14-zero-12d16 fourth push id = %#x, want 0x14", got)
	}
	if got := binary.BigEndian.Uint32(pushes[3].payload[1:5]); got != 0 {
		t.Fatalf("direct-bootstrap-valid-14-zero-12d16 0x14 value = %#x, want 0", got)
	}
	if got := pushes[4].bapID; got != 0x12d {
		t.Fatalf("direct-bootstrap-valid-14-zero-12d16 final push id = %#x, want 0x12d", got)
	}
	if len(pushes[4].payload) != 0x80 {
		t.Fatalf("direct-bootstrap-valid-14-zero-12d16 0x12d payload len = %#x, want 0x80", len(pushes[4].payload))
	}

	pushes, err = buildPushes("direct-bootstrap-valid-12d4-14-zero-12d16", "")
	if err != nil {
		t.Fatalf("direct-bootstrap-valid-12d4-14-zero-12d16 build failed: %v", err)
	}
	if len(pushes) != 6 {
		t.Fatalf("direct-bootstrap-valid-12d4-14-zero-12d16 push count = %d, want 6", len(pushes))
	}
	if got := pushes[3].bapID; got != 0x12d {
		t.Fatalf("direct-bootstrap-valid-12d4-14-zero-12d16 fourth push id = %#x, want 0x12d", got)
	}
	if len(pushes[3].payload) != 0x74 {
		t.Fatalf("direct-bootstrap-valid-12d4-14-zero-12d16 mode4 payload len = %#x, want 0x74", len(pushes[3].payload))
	}
	if got := pushes[4].bapID; got != 0x14 {
		t.Fatalf("direct-bootstrap-valid-12d4-14-zero-12d16 fifth push id = %#x, want 0x14", got)
	}
	if got := pushes[5].bapID; got != 0x12d {
		t.Fatalf("direct-bootstrap-valid-12d4-14-zero-12d16 sixth push id = %#x, want 0x12d", got)
	}
	if len(pushes[5].payload) != 0x80 {
		t.Fatalf("direct-bootstrap-valid-12d4-14-zero-12d16 mode16 payload len = %#x, want 0x80", len(pushes[5].payload))
	}

	pushes, err = buildPushes("direct-bootstrap-valid-2c4-7b4-14-zero", "")
	if err != nil {
		t.Fatalf("direct-bootstrap-valid-2c4-7b4-14-zero build failed: %v", err)
	}
	if len(pushes) != 6 {
		t.Fatalf("direct-bootstrap-valid-2c4-7b4-14-zero push count = %d, want 6", len(pushes))
	}
	if got := pushes[2].bapID; got != 0x11 {
		t.Fatalf("direct-bootstrap-valid-2c4-7b4-14-zero third push BAP id = %#x, want 0x11", got)
	}
	if got := pushes[2].appID; got != 0x2c {
		t.Fatalf("direct-bootstrap-valid-2c4-7b4-14-zero third push app id = %#x, want 0x2c", got)
	}
	if !pushes[2].appWrapper {
		t.Fatalf("direct-bootstrap-valid-2c4-7b4-14-zero third push should use app wrapper")
	}
	if got := pushes[3].bapID; got != 0x7b {
		t.Fatalf("direct-bootstrap-valid-2c4-7b4-14-zero fourth push id = %#x, want 0x7b", got)
	}
	if got := pushes[5].bapID; got != 0x14 {
		t.Fatalf("direct-bootstrap-valid-2c4-7b4-14-zero final push id = %#x, want 0x14", got)
	}

	pushes, err = buildPushes("direct-bootstrap-valid-14bind-7b4", "")
	if err != nil {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4 build failed: %v", err)
	}
	if len(pushes) != 5 {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4 push count = %d, want 5", len(pushes))
	}
	if got := pushes[3].bapID; got != 0x14 {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4 fourth push id = %#x, want 0x14", got)
	}
	if got := pushes[4].bapID; got != 0x7b {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4 final push id = %#x, want 0x7b", got)
	}
	if got := binary.BigEndian.Uint32(pushes[4].payload[0:4]); got != 1 {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4 0x7b record count = %#x, want 1", got)
	}
	if got := binary.BigEndian.Uint32(pushes[4].payload[4:8]); got != 4 {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4 0x7b parent type = %#x, want 4", got)
	}

	pushes, err = buildPushes("direct-bootstrap-valid-14bind-7b4-childraw", "")
	if err != nil {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4-childraw build failed: %v", err)
	}
	if len(pushes) != 5 {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4-childraw push count = %d, want 5", len(pushes))
	}
	childPayload := pushes[4].payload
	if got := binary.BigEndian.Uint32(childPayload[21:25]); got != 1 {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4-childraw child count = %#x, want 1", got)
	}
	if got := binary.BigEndian.Uint32(childPayload[25:29]); got != 0x80801732 {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4-childraw child type = %#x, want 0x80801732", got)
	}
	if got := binary.BigEndian.Uint64(childPayload[29:37]); got != 1 {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4-childraw child key = %#x, want 1", got)
	}
	if got := binary.BigEndian.Uint32(childPayload[37:41]); got != 0x78 {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4-childraw child body len = %#x, want 0x78", got)
	}

	pushes, err = buildPushes("direct-bootstrap-valid-14bind-7b4-childkey", "")
	if err != nil {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4-childkey build failed: %v", err)
	}
	if len(pushes) != 5 {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4-childkey push count = %d, want 5", len(pushes))
	}
	childPayload = pushes[4].payload
	if got := binary.BigEndian.Uint32(childPayload[21:25]); got != 1 {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4-childkey child count = %#x, want 1", got)
	}
	if got := binary.BigEndian.Uint32(childPayload[25:29]); got != 0x80801732 {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4-childkey child type = %#x, want 0x80801732", got)
	}
	if got := binary.BigEndian.Uint32(childPayload[37:41]); got != 9 {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4-childkey child body len = %#x, want 9", got)
	}
	if got := hex.EncodeToString(childPayload[41:50]); got != "800000000000000080" {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4-childkey child body = %s, want minimal key bitstream", got)
	}

	pushes, err = buildPushes("direct-bootstrap-valid-14bind-7b4-childkey-nopres", "")
	if err != nil {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4-childkey-nopres build failed: %v", err)
	}
	childPayload = pushes[4].payload
	if got := binary.BigEndian.Uint32(childPayload[37:41]); got != 8 {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4-childkey-nopres child body len = %#x, want 8", got)
	}
	if got := hex.EncodeToString(childPayload[41:49]); got != "0000000000000001" {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4-childkey-nopres child body = %s, want raw key body", got)
	}

	pushes, err = buildPushes("direct-bootstrap-valid-14bind-7b4-childkey-delta", "")
	if err != nil {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4-childkey-delta build failed: %v", err)
	}
	if len(pushes) != 6 {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4-childkey-delta push count = %d, want 6", len(pushes))
	}
	if got := pushes[4].bapID; got != 0x7b {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4-childkey-delta promotion push id = %#x, want 0x7b", got)
	}
	if got := pushes[4].payload[20]; got != 1 {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4-childkey-delta promotion flags = %#x, want 1", got)
	}
	childPayload = pushes[5].payload
	if got := binary.BigEndian.Uint32(childPayload[16:20]); got != 1 {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4-childkey-delta child sequence = %#x, want 1", got)
	}
	if got := childPayload[20]; got != 0 {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4-childkey-delta child flags = %#x, want 0", got)
	}
	if got := hex.EncodeToString(childPayload[41:50]); got != "800000000000000080" {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4-childkey-delta child body = %s, want minimal key bitstream", got)
	}

	pushes, err = buildPushes("direct-bootstrap-valid-14bind-7b4-childschema", "")
	if err != nil {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4-childschema build failed: %v", err)
	}
	if len(pushes) != 5 {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4-childschema push count = %d, want 5", len(pushes))
	}
	childPayload = pushes[4].payload
	if got := binary.BigEndian.Uint32(childPayload[25:29]); got != type4Class2ChildHeaderToken {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4-childschema child type = %#x, want %#x", got, type4Class2ChildHeaderToken)
	}
	if got := hex.EncodeToString(childPayload[41:50]); got != "800000000000000080" {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4-childschema child body = %s, want minimal key bitstream", got)
	}

	pushes, err = buildPushes("direct-bootstrap-valid-14bind-7b4-childschema-delta", "")
	if err != nil {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4-childschema-delta build failed: %v", err)
	}
	if len(pushes) != 6 {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4-childschema-delta push count = %d, want 6", len(pushes))
	}
	childPayload = pushes[5].payload
	if got := binary.BigEndian.Uint32(childPayload[16:20]); got != 1 {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4-childschema-delta child sequence = %#x, want 1", got)
	}
	if got := binary.BigEndian.Uint32(childPayload[25:29]); got != type4Class2ChildHeaderToken {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4-childschema-delta child type = %#x, want %#x", got, type4Class2ChildHeaderToken)
	}

	pushes, err = buildPushes("direct-bootstrap-valid-14bind-7b4-childschema-full-delta", "")
	if err != nil {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4-childschema-full-delta build failed: %v", err)
	}
	if len(pushes) != 6 {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4-childschema-full-delta push count = %d, want 6", len(pushes))
	}
	childPayload = pushes[5].payload
	if got := binary.BigEndian.Uint32(childPayload[25:29]); got != type4Class2ChildHeaderToken {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4-childschema-full-delta child type = %#x, want %#x", got, type4Class2ChildHeaderToken)
	}
	if got := binary.BigEndian.Uint32(childPayload[37:41]); got != uint32(len(type4Class2FullBody())) {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4-childschema-full-delta child body len = %#x, want full body len", got)
	}
	if got := hex.EncodeToString(childPayload[41:74]); got != "8000000000000000c0000000000000006e00000007000000038001c000cc000901" {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4-childschema-full-delta child body = %s, want full schema trial body", got)
	}
}

func TestBuildRawAuthTrampolineMode(t *testing.T) {
	pushes, err := buildPushes("direct-raw-auth-trampoline", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(pushes) != 4 {
		t.Fatalf("push count = %d, want 4", len(pushes))
	}
	if got := pushes[2].bapID; got != 0x14 {
		t.Fatalf("third push id = %#x, want 0x14", got)
	}
	if got := hex.EncodeToString(pushes[2].payload[:3]); got != "000000" {
		t.Fatalf("raw 0x1d selector bytes = %s, want 000000", got)
	}
	if got := pushes[3].bapID; got != 0x12d {
		t.Fatalf("fourth push id = %#x, want 0x12d", got)
	}
	if len(pushes[3].payload) != 0x74 {
		t.Fatalf("raw 0x1e carrier payload length = %#x, want 0x74", len(pushes[3].payload))
	}
	if got := hex.EncodeToString(pushes[3].payload[:3]); got != "000000" {
		t.Fatalf("raw 0x1e selector bytes = %s, want 000000", got)
	}
	if got := string(pushes[3].payload[0x10:0x18]); got != "d1local0" {
		t.Fatalf("raw 0x1e token = %q, want d1local0", got)
	}
}

func TestBuildAppRawAuthTrampolineMode(t *testing.T) {
	pushes, err := buildPushes("app-raw-auth-trampoline", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(pushes) != 4 {
		t.Fatalf("push count = %d, want 4", len(pushes))
	}
	if got := pushes[2].bapID; got != 0x11 {
		t.Fatalf("third push BAP id = %#x, want 0x11", got)
	}
	if got := pushes[2].appID; got != 0x1d {
		t.Fatalf("third push app id = %#x, want 0x1d", got)
	}
	if !pushes[2].appWrapper {
		t.Fatal("third push should use app wrapper")
	}
	if got := hex.EncodeToString(pushes[2].payload[:3]); got != "000000" {
		t.Fatalf("raw 0x1d selector bytes = %s, want 000000", got)
	}
	if got := pushes[3].bapID; got != 0x11 {
		t.Fatalf("fourth push BAP id = %#x, want 0x11", got)
	}
	if got := pushes[3].appID; got != 0x1e {
		t.Fatalf("fourth push app id = %#x, want 0x1e", got)
	}
	if !pushes[3].appWrapper {
		t.Fatal("fourth push should use app wrapper")
	}
	if len(pushes[3].payload) != 0x74 {
		t.Fatalf("raw 0x1e carrier payload length = %#x, want 0x74", len(pushes[3].payload))
	}
	if got := string(pushes[3].payload[0x10:0x18]); got != "d1local0" {
		t.Fatalf("raw 0x1e token = %q, want d1local0", got)
	}
}

func TestBuildBootstrapWithAppRawAuthTrampoline(t *testing.T) {
	pushes, err := buildPushes("direct-bootstrap-valid-app1d1e-14-zero", "")
	if err != nil {
		t.Fatalf("direct-bootstrap-valid-app1d1e-14-zero build failed: %v", err)
	}
	if len(pushes) != 7 {
		t.Fatalf("push count = %d, want 7", len(pushes))
	}
	if got := pushes[2].bapID; got != 0x11 {
		t.Fatalf("third push BAP id = %#x, want 0x11", got)
	}
	if got := pushes[2].appID; got != 0x1d {
		t.Fatalf("third push app id = %#x, want 0x1d", got)
	}
	if got := pushes[3].bapID; got != 0x11 {
		t.Fatalf("fourth push BAP id = %#x, want 0x11", got)
	}
	if got := pushes[3].appID; got != 0x1e {
		t.Fatalf("fourth push app id = %#x, want 0x1e", got)
	}
	if got := pushes[4].bapID; got != 0x7b {
		t.Fatalf("fifth push id = %#x, want 0x7b", got)
	}
	if got := pushes[5].bapID; got != 0x12d {
		t.Fatalf("sixth push id = %#x, want 0x12d", got)
	}
	if got := pushes[6].bapID; got != 0x14 {
		t.Fatalf("seventh push id = %#x, want 0x14", got)
	}
}

func TestBuildBootstrapWithZeroAccountAppRawAuthTrampoline(t *testing.T) {
	pushes, err := buildPushes("direct-bootstrap-zero-account-app1d1e-14-zero", "")
	if err != nil {
		t.Fatalf("direct-bootstrap-zero-account-app1d1e-14-zero build failed: %v", err)
	}
	if len(pushes) != 7 {
		t.Fatalf("push count = %d, want 7", len(pushes))
	}
	if got := hex.EncodeToString(pushes[1].payload); got != "0100000000000000000000000000000000" {
		t.Fatalf("selected-account payload = %s, want zero-account variant", got)
	}
	if got := pushes[2].bapID; got != 0x11 {
		t.Fatalf("third push BAP id = %#x, want 0x11", got)
	}
	if got := pushes[2].appID; got != 0x1d {
		t.Fatalf("third push app id = %#x, want 0x1d", got)
	}
	if !pushes[2].appWrapper {
		t.Fatal("third push should use app wrapper")
	}
	if got := pushes[3].bapID; got != 0x11 {
		t.Fatalf("fourth push BAP id = %#x, want 0x11", got)
	}
	if got := pushes[3].appID; got != 0x1e {
		t.Fatalf("fourth push app id = %#x, want 0x1e", got)
	}
	if !pushes[3].appWrapper {
		t.Fatal("fourth push should use app wrapper")
	}
}

func TestBuildRawAuthCombined14Mode(t *testing.T) {
	pushes, err := buildPushes("direct-raw-auth-combined14", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(pushes) != 3 {
		t.Fatalf("push count = %d, want 3", len(pushes))
	}
	if got := pushes[2].bapID; got != 0x14 {
		t.Fatalf("third push id = %#x, want 0x14", got)
	}
	if got := hex.EncodeToString(pushes[2].payload[:3]); got != "000000" {
		t.Fatalf("raw 0x1d selector bytes = %s, want 000000", got)
	}
}

type recordingConn struct {
	writes [][]byte
}

func (c *recordingConn) Read(_ []byte) (int, error) {
	return 0, io.EOF
}

func (c *recordingConn) Write(p []byte) (int, error) {
	c.writes = append(c.writes, append([]byte(nil), p...))
	return len(p), nil
}

func (c *recordingConn) Close() error {
	return nil
}

func (c *recordingConn) LocalAddr() net.Addr {
	return testAddr("local")
}

func (c *recordingConn) RemoteAddr() net.Addr {
	return testAddr("remote")
}

func (c *recordingConn) SetDeadline(_ time.Time) error {
	return nil
}

func (c *recordingConn) SetReadDeadline(_ time.Time) error {
	return nil
}

func (c *recordingConn) SetWriteDeadline(_ time.Time) error {
	return nil
}

type testAddr string

func (a testAddr) Network() string {
	return "test"
}

func (a testAddr) String() string {
	return string(a)
}

type bapMessageForTest struct {
	id      uint16
	context uint32
	payload []byte
}

func encryptedClientBodyForTest(t *testing.T, crypto *sessionCrypto, msgID uint16, context uint32, payload []byte) []byte {
	t.Helper()
	plaintext := make([]byte, 6+len(payload))
	binary.BigEndian.PutUint16(plaintext[0:2], msgID)
	binary.BigEndian.PutUint32(plaintext[2:6], context)
	copy(plaintext[6:], payload)

	tx := sessionCrypto{
		key:     crypto.key,
		txNonce: crypto.rxNonce,
	}
	tag, ciphertext, err := tx.sealServerFrame(plaintext)
	if err != nil {
		t.Fatal(err)
	}
	body := make([]byte, 0, len(tag)+len(ciphertext))
	body = append(body, tag...)
	body = append(body, ciphertext...)
	return body
}

func decodeServerMessagesForTest(t *testing.T, key []byte, nonce []byte, frames [][]byte) []bapMessageForTest {
	t.Helper()
	messages := make([]bapMessageForTest, 0, len(frames))
	for _, frame := range frames {
		if len(frame) < 6 {
			t.Fatalf("server frame length = %d, want at least 6", len(frame))
		}
		if frame[0] != 0x01 || frame[1] != 0x01 {
			t.Fatalf("server frame prefix = %x, want 0101", frame[:2])
		}
		bodyLen := binary.BigEndian.Uint32(frame[2:6])
		if int(bodyLen) != len(frame)-6 {
			t.Fatalf("server frame body length = %d, want %d", bodyLen, len(frame)-6)
		}
		body := frame[6:]
		if len(body) < bapGCMTagSize {
			t.Fatalf("encrypted server body length = %d, want at least %d", len(body), bapGCMTagSize)
		}
		plaintext := openServerFrameForTest(t, key, nonce, body[:bapGCMTagSize], body[bapGCMTagSize:])
		incrementNonce(nonce)
		if len(plaintext) < 6 {
			t.Fatalf("server plaintext length = %d, want at least 6", len(plaintext))
		}
		messages = append(messages, bapMessageForTest{
			id:      binary.BigEndian.Uint16(plaintext[0:2]),
			context: binary.BigEndian.Uint32(plaintext[2:6]),
			payload: append([]byte(nil), plaintext[6:]...),
		})
	}
	return messages
}

func openServerFrameForTest(t *testing.T, key []byte, nonce []byte, tag []byte, ciphertext []byte) []byte {
	t.Helper()
	block, err := aes.NewCipher(key)
	if err != nil {
		t.Fatal(err)
	}
	gcm, err := cipher.NewGCMWithTagSize(block, bapGCMTagSize)
	if err != nil {
		t.Fatal(err)
	}
	sealed := make([]byte, 0, len(ciphertext)+len(tag))
	sealed = append(sealed, ciphertext...)
	sealed = append(sealed, tag...)
	plaintext, err := gcm.Open(nil, nonce, sealed, nil)
	if err != nil {
		t.Fatal(err)
	}
	return plaintext
}
