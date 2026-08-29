package bap

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"encoding/binary"
	"encoding/hex"
	"io"
	"net"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestServerLoadCaptureReplayCached(t *testing.T) {
	path := t.TempDir() + "/capture.jsonl"
	if err := os.WriteFile(path, []byte("{\"kind\":\"bap_connection\",\"client\":\"client\",\"server\":\"server\"}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	server := &Server{}
	first, err := server.loadCaptureReplayCached(path)
	if err != nil {
		t.Fatal(err)
	}
	second, err := server.loadCaptureReplayCached(path)
	if err != nil {
		t.Fatal(err)
	}
	if first != second {
		t.Fatal("capture replay was parsed more than once")
	}
}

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

func TestCaptureReplaySessionOptionsEnableLaunchBypassForRewrittenPeerEndpoint(t *testing.T) {
	options := (&Server{ReplayPeerUDPEndpoint: "none"}).captureReplaySessionOptions(false)
	if !options.BypassLaunchSubtypeForEndpoint {
		t.Fatal("none peer endpoint should enable launch subtype bypass")
	}
	if options.PreferNoPeerApplicationChallenge {
		t.Fatal("none peer endpoint should not prefer the 0x1c application challenge unless explicitly requested")
	}

	options = (&Server{ReplayPeerUDPEndpoint: "127.0.0.2:3074"}).captureReplaySessionOptions(false)
	if !options.BypassLaunchSubtypeForEndpoint {
		t.Fatal("explicit rewritten peer endpoint should enable launch subtype bypass")
	}

	options = (&Server{ReplayPeerUDPEndpoint: "zero"}).captureReplaySessionOptions(false)
	if !options.BypassLaunchSubtypeForEndpoint {
		t.Fatal("zero peer endpoint should enable launch subtype bypass")
	}

	options = (&Server{ReplayPeerUDPEndpoint: "drop"}).captureReplaySessionOptions(false)
	if options.BypassLaunchSubtypeForEndpoint {
		t.Fatal("dropped peer endpoint should not enable launch subtype bypass")
	}

	options = (&Server{ReplayPreferNoPeerChallenge: true}).captureReplaySessionOptions(false)
	if !options.PreferNoPeerApplicationChallenge {
		t.Fatal("explicit no-peer challenge option should enable 0x1c application challenge preference")
	}
}

func TestCaptureReplaySessionOptionsAllowActivityTerminalOverride(t *testing.T) {
	server := &Server{
		ReplaySelectedAccountTerminal:  "minimal",
		ReplayActivitySelectedTerminal: "capture",
	}
	if got := server.captureReplaySessionOptions(false).SelectedAccountTerminalMode; got != "minimal" {
		t.Fatalf("main terminal mode = %q, want minimal", got)
	}
	if got := server.captureReplaySessionOptions(true).SelectedAccountTerminalMode; got != "capture" {
		t.Fatalf("activity terminal mode = %q, want capture", got)
	}
}

func TestCaptureReplaySessionOptionsAllowActivityPost25Override(t *testing.T) {
	server := &Server{
		ReplayActivitySelectedAccountAllowPost25:          true,
		ReplayActivitySelectedAccountPost25PollStatusOnly: true,
	}
	mainOptions := server.captureReplaySessionOptions(false)
	if mainOptions.SelectedAccountAllowPost25Poll {
		t.Fatal("main selected-account post-25 continuation should stay disabled")
	}
	if mainOptions.SelectedAccountPost25PollStatusOnly {
		t.Fatal("main selected-account post-25 status-only mode should stay disabled")
	}

	activityOptions := server.captureReplaySessionOptions(true)
	if !activityOptions.SelectedAccountAllowPost25Poll {
		t.Fatal("activity selected-account post-25 continuation should be enabled")
	}
	if !activityOptions.SelectedAccountPost25PollStatusOnly {
		t.Fatal("activity selected-account post-25 status-only mode should be enabled")
	}
}

func TestCaptureReplaySessionOptionsAllowActivityProbeOverride(t *testing.T) {
	server := &Server{
		ReplaySelectedAccountProbeMode:         selectedAccountProbeModeMinimal,
		ReplayActivitySelectedAccountProbeMode: selectedAccountProbeModeDefer,
	}
	if got := server.captureReplaySessionOptions(false).SelectedAccountProbeMode; got != selectedAccountProbeModeMinimal {
		t.Fatalf("main probe mode = %q, want minimal", got)
	}
	if got := server.captureReplaySessionOptions(true).SelectedAccountProbeMode; got != selectedAccountProbeModeDefer {
		t.Fatalf("activity probe mode = %q, want defer", got)
	}
	if got := server.captureReplaySessionOptions(false).SelectedAccountProbeMode; got != selectedAccountProbeModeMinimal {
		t.Fatalf("main probe mode after activity call = %q, want minimal", got)
	}
}

func TestCaptureReplayPathUsesActivitySidecarOnlyForActivityListener(t *testing.T) {
	server := &Server{
		ReplayCapture:         "main.jsonl",
		ReplayActivityCapture: "activity.jsonl",
	}
	if got := server.captureReplayPath(false); got != "main.jsonl" {
		t.Fatalf("main replay path = %q, want main.jsonl", got)
	}
	if got := server.captureReplayPath(true); got != "activity.jsonl" {
		t.Fatalf("activity replay path = %q, want activity.jsonl", got)
	}
}

func TestCaptureReplayActivityConnectionIndexOverridesCapturedPort(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":2,"id":31,"context":0,"payload_hex":"00c87501"}
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":2,"id":31,"context":0,"payload_hex":"00c83001"}
{"kind":"bap_connection","client":"192.0.2.10:3333","server":"198.51.100.22:30001"}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":2,"id":31,"context":0,"payload_hex":"00c83002"}
`)

	server := &Server{
		ReplayActivityEndpoint:   "127.0.0.1:30001",
		ReplayActivityConnection: "2",
	}
	session := replay.newSession()
	port, policy := server.selectCaptureReplayConnectionForLocalPort(session, "127.0.0.1:30001")
	if port != "30001" || policy != "activity-connection-index" {
		t.Fatalf("selection returned port=%q policy=%q, want 30001/activity-connection-index", port, policy)
	}
	if got := session.selectedConnectionIndex(); got != 2 {
		t.Fatalf("selected connection index = %d, want 2", got)
	}
}

func TestCaptureReplayActivityConnectionSequenceUsesAcceptedConnectionOrder(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:30001"}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":2,"id":31,"context":0,"payload_hex":"00c83000"}
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":2,"id":31,"context":0,"payload_hex":"00c83001"}
{"kind":"bap_connection","client":"192.0.2.10:3333","server":"198.51.100.22:30001"}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":2,"id":31,"context":0,"payload_hex":"00c83002"}
`)
	server := &Server{
		ReplayActivityEndpoint:   "127.0.0.1:30001",
		ReplayActivityConnection: "0,2",
	}
	for attempt, want := range []int{0, 2, 2} {
		session := replay.newSession()
		port, policy := server.selectCaptureReplayConnectionForLocalPort(session, "127.0.0.1:30001")
		if port != "30001" || policy != "activity-connection-sequence" {
			t.Fatalf("attempt %d selection returned port=%q policy=%q", attempt, port, policy)
		}
		if got := session.selectedConnectionIndex(); got != want {
			t.Fatalf("attempt %d selected connection index = %d, want %d", attempt, got, want)
		}
	}
}

func TestLoginResponseForContext(t *testing.T) {
	reply := loginResponseForContext(7)
	if got := binary.BigEndian.Uint32(reply[8:12]); got != 7 {
		t.Fatalf("login response context = %d, want 7", got)
	}
	_, ok, err := sessionCryptoFromLoginPayload(reply[12:], retailBAPTokenKey, retailBAPTokenMACKey)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("synthetic login response did not produce retail session crypto")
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
	if got := binary.BigEndian.Uint32(plaintext[2:6]); got != 7 {
		t.Fatalf("context = %#x, want 7", got)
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

func TestCapturedServerInitiatedFramesFiltersResponseToForcedClient(t *testing.T) {
	client := capturedBAPFrame{id: 0x0a, context: 12}
	frames := []capturedBAPFrame{
		{id: 0x7b, context: 2, payload: []byte{0xaa}},
		{id: 0x0b, context: 12, payload: []byte{0xbb}},
	}

	got := capturedServerInitiatedFrames(client, frames)
	if len(got) != 1 {
		t.Fatalf("filtered frame count = %d, want 1", len(got))
	}
	if got[0].id != 0x7b || got[0].context != 2 || !bytes.Equal(got[0].payload, []byte{0xaa}) {
		t.Fatalf("filtered frame = %#v, want 0x7b ctx2", got[0])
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

func TestRewritePushSelectedAccountTokenUsesLiveReplayToken(t *testing.T) {
	capturedToken := mustDecodeHexForTest(t, "0000f1376a2e088e")
	liveToken := mustDecodeHexForTest(t, "0000f1376a2e08ff")
	payload := mustDecodeHexForTest(t, "010000f1376a2e088e000000050000000a00000002f1376a2e088e")
	push := appPush{bapID: 0x09, payload: payload}

	if _, rewritten := rewritePushSelectedAccountToken(&bapConnState{}, push); rewritten {
		t.Fatal("selected-account push rewrote without a live replay token")
	}

	got, rewritten := rewritePushSelectedAccountToken(&bapConnState{
		replay: &captureReplaySession{selectedAccountLiveServiceToken: liveToken},
	}, push)
	if !rewritten {
		t.Fatal("selected-account push token was not rewritten")
	}
	if !bytes.Equal(got.payload[1:9], liveToken) {
		t.Fatalf("envelope token = %x, want %x", got.payload[1:9], liveToken)
	}
	if bytes.Contains(got.payload, capturedToken) || bytes.Contains(got.payload, capturedToken[2:]) {
		t.Fatalf("rewritten push still contains captured token material: %x", got.payload)
	}
	if !bytes.Contains(got.payload, liveToken[2:]) {
		t.Fatalf("rewritten push missing live token suffix: %x", got.payload)
	}
	if bytes.Contains(payload, liveToken) {
		t.Fatal("rewrite mutated original push payload")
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
	if !seen[stage20RouteBits4C4ERouteBranchKeysSelectorTokensRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyThen14ClearPushMode] {
		t.Fatal("selector-token source7 then-14clear probe mode is missing from KnownPushModes")
	}
	if !seen[stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyProfileCompleteThen14ClearPushMode] {
		t.Fatal("profilecomplete branch-only source7 then-14clear probe mode is missing from KnownPushModes")
	}
	if !seen[stage20RouteBits4C4ERouteAndPackageRowKeysSelectorTokensRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyProfileCompleteThen14ClearPushMode] {
		t.Fatal("profilecomplete route/package selector-token probe mode is missing from KnownPushModes")
	}
	if !seen[stage20ActiveRow0008ProviderListSource7ChildrenProfileCompleteThen14ClearPushMode] {
		t.Fatal("active row0008 provider-list source7 diagnostic mode is missing from KnownPushModes")
	}
	if !seen[stage20ActiveRow0008KeyProviderListSource7ChildrenProfileCompleteThen14ClearPushMode] {
		t.Fatal("active row0008 key provider-list source7 diagnostic mode is missing from KnownPushModes")
	}
	if !seen[stage20RouteBits4C4ERouteAndPackageRowKeysSelectorTokensRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyProfileCompleteThen12DTupleThen14ClearPushMode] {
		t.Fatal("profilecomplete route/package selector-token 12d tuple then-14clear probe mode is missing from KnownPushModes")
	}
	if !seen[splitStage20RouteBits4C4ERouteAndPackageRowKeysRouteRow2DKeysMinRow4SourceKeysPushMode] {
		t.Fatal("row4 source-key probe mode is missing from KnownPushModes")
	}
	if !seen[splitStage20RouteBits4C4ERouteAndPackageRowKeysRouteRow2DKeysMinRow4SourceKeysMinPushMode] {
		t.Fatal("row4 source-key minimal probe mode is missing from KnownPushModes")
	}

	_, err := buildPushes("missing-mode", "")
	if err == nil {
		t.Fatal("missing mode built successfully, want error")
	}
	if !strings.Contains(err.Error(), "direct-bootstrap-valid-12d4-14-zero-12d16") {
		t.Fatalf("unknown mode error = %q, want known-mode list", err.Error())
	}
}

func TestPushModeDisabledAliases(t *testing.T) {
	for _, mode := range []string{"", "off", " none ", "disabled"} {
		if got := pushMode(mode); got != "" {
			t.Fatalf("pushMode(%q) = %q, want disabled", mode, got)
		}
	}
	if got := pushMode(" direct-1b-profile "); got != "direct-1b-profile" {
		t.Fatalf("pushMode returned %q, want trimmed mode", got)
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

	pushes, err = buildPushes("direct-1b-profile-setup-complete", "")
	if err != nil {
		t.Fatalf("direct-1b-profile-setup-complete build failed: %v", err)
	}
	if len(pushes) != 1 || pushes[0].bapID != 0x1b {
		t.Fatalf("direct-1b-profile-setup-complete pushes = %+v, want one direct 0x1b push", pushes)
	}
	payload = pushes[0].payload
	if len(payload) != 0x100 {
		t.Fatalf("profile setup-complete payload len = %#x, want 0x100", len(payload))
	}
	if got := int(payload[0]); got != len(want)+1 {
		t.Fatalf("profile setup-complete length byte = %d, want %d", got, len(want)+1)
	}
	if got := string(payload[1 : 1+len(want)]); got != want {
		t.Fatalf("profile setup-complete profile bytes = %q, want %q", got, want)
	}
	if got := payload[1+len(want)]; got != 1 {
		t.Fatalf("profile setup-complete byte = %#x, want 1", got)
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
		{id: 0x0c, want: "generated-completion-ack-request"},
		{id: 0x0d, want: "generated-completion-ack-status"},
		{id: 0x0e, want: "unknown-0e-request"},
		{id: 0x0f, want: "unknown-0f-status"},
		{id: 0x17, want: "identity-key-lookup-request"},
		{id: 0x18, want: "identity-key-lookup-status"},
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

func TestEncryptedIdentityLookupGeneratesLiveEchoResponse(t *testing.T) {
	request, err := hex.DecodeString("000107ff52504353335f374b434a3055495563550000000000000000000000000000000000000000")
	if err != nil {
		t.Fatal(err)
	}
	wantPayload, ok := buildIdentityLookupResponse(request)
	if !ok {
		t.Fatal("test identity lookup request shape rejected")
	}

	state := &bapConnState{
		crypto:      newSessionCrypto(),
		cryptoReady: true,
	}
	serverKey := append([]byte(nil), state.crypto.key...)
	serverNonce := append([]byte(nil), state.crypto.txNonce...)
	clientCrypto := newSessionCrypto()
	conn := &recordingConn{}
	srv := &Server{}

	srv.handleEncryptedFrame(conn, "test", encryptedClientBodyForTest(t, &clientCrypto, 0x17, 78, request), state)
	if len(conn.writes) != 1 {
		t.Fatalf("identity lookup wrote %d frames, want 1", len(conn.writes))
	}

	got := decodeServerMessagesForTest(t, serverKey, serverNonce, conn.writes)
	if got[0].id != 0x18 || got[0].context != 78 {
		t.Fatalf("identity lookup response = id %#x context %d, want 0x18/78", got[0].id, got[0].context)
	}
	if !bytes.Equal(got[0].payload, wantPayload) {
		t.Fatalf("identity lookup payload = %x, want %x", got[0].payload, wantPayload)
	}
	if got := describeMessageIDs(state.serverMessages); got != "0x18(identity-key-lookup-status)" {
		t.Fatalf("server summary = %q", got)
	}
}

func TestEncryptedIdentityLookupKeepsStableParentKeyWithZeroIdentity(t *testing.T) {
	request, err := hex.DecodeString("000107ff52504353335f374b434a3055495563550000000000000000000000000000000000000000")
	if err != nil {
		t.Fatal(err)
	}
	wantPayload, ok := buildIdentityLookupResponse(request)
	if !ok {
		t.Fatal("test identity lookup request shape rejected")
	}

	state := &bapConnState{
		crypto:      newSessionCrypto(),
		cryptoReady: true,
		replay: &captureReplaySession{
			liveAccountIdentity: make([]byte, 6),
		},
	}
	serverKey := append([]byte(nil), state.crypto.key...)
	serverNonce := append([]byte(nil), state.crypto.txNonce...)
	clientCrypto := newSessionCrypto()
	conn := &recordingConn{}
	srv := &Server{ReplaySelectedAccountRewriteMode: selectedAccountRewriteModeRequestSpansZeroIdentity}

	srv.handleEncryptedFrame(conn, "test", encryptedClientBodyForTest(t, &clientCrypto, 0x17, 78, request), state)
	if len(conn.writes) != 1 {
		t.Fatalf("identity lookup wrote %d frames, want 1", len(conn.writes))
	}

	got := decodeServerMessagesForTest(t, serverKey, serverNonce, conn.writes)
	if got[0].id != 0x18 || got[0].context != 78 {
		t.Fatalf("identity lookup response = id %#x context %d, want 0x18/78", got[0].id, got[0].context)
	}
	if !bytes.Equal(got[0].payload, wantPayload) {
		t.Fatalf("identity lookup payload = %x, want %x", got[0].payload, wantPayload)
	}
}

func TestEncryptedServiceSelectGeneratesStatusResponse(t *testing.T) {
	state := &bapConnState{
		crypto:      newSessionCrypto(),
		cryptoReady: true,
	}
	serverKey := append([]byte(nil), state.crypto.key...)
	serverNonce := append([]byte(nil), state.crypto.txNonce...)
	clientCrypto := newSessionCrypto()
	conn := &recordingConn{}
	srv := &Server{}

	srv.handleEncryptedFrame(conn, "test", encryptedClientBodyForTest(t, &clientCrypto, 0x06, 2, []byte{0x03, 0x00, 0x05}), state)
	if len(conn.writes) != 1 {
		t.Fatalf("service-select wrote %d frames, want 1", len(conn.writes))
	}

	got := decodeServerMessagesForTest(t, serverKey, serverNonce, conn.writes)
	if got[0].id != 0x07 || got[0].context != 2 {
		t.Fatalf("service-select response = id %#x context %d, want 0x07/2", got[0].id, got[0].context)
	}
	if gotPayload := hex.EncodeToString(got[0].payload); gotPayload != "00c8" {
		t.Fatalf("service-select payload = %s, want 00c8", gotPayload)
	}
	if gotSummary := describeMessageIDs(state.serverMessages); gotSummary != "0x7(service-select-status)" {
		t.Fatalf("server summary = %q", gotSummary)
	}
}

func TestEncryptedServiceSelectGeneratesReplayServiceLocatorResponse(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":2,"payload_hex":"0000f1346a30ca840100000003000000ee"}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":0,"payload_hex":"010000f1346a30ca8400000004"}
`)
	session := replay.newSession()
	if !session.selectConnectionForServerPort("30001") {
		t.Fatal("failed to select replay activity connection")
	}
	state := &bapConnState{
		crypto:      newSessionCrypto(),
		cryptoReady: true,
		replay:      session,
	}
	serverKey := append([]byte(nil), state.crypto.key...)
	serverNonce := append([]byte(nil), state.crypto.txNonce...)
	clientCrypto := newSessionCrypto()
	conn := &recordingConn{}
	srv := &Server{}

	srv.handleEncryptedFrame(conn, "test", encryptedClientBodyForTest(t, &clientCrypto, 0x06, 2, []byte{0x03, 0x00, 0x05}), state)
	if len(conn.writes) != 1 {
		t.Fatalf("service-select wrote %d frames, want 1", len(conn.writes))
	}

	got := decodeServerMessagesForTest(t, serverKey, serverNonce, conn.writes)
	if got[0].id != 0x07 || got[0].context != 2 {
		t.Fatalf("service-select response = id %#x context %d, want 0x07/2", got[0].id, got[0].context)
	}
	if len(got[0].payload) != 139 {
		t.Fatalf("service-select payload len = %d, want 139", len(got[0].payload))
	}
	if gotStatus := binary.BigEndian.Uint16(got[0].payload[:2]); gotStatus != 200 {
		t.Fatalf("service-select status = %d, want 200", gotStatus)
	}
	if got[0].payload[2] != 2 {
		t.Fatalf("service-select variant = %#x, want 2", got[0].payload[2])
	}
	if gotToken := hex.EncodeToString(got[0].payload[3:11]); gotToken != "0000f1346a30ca84" {
		t.Fatalf("service-select token = %s", gotToken)
	}
	if gotLocator := string(bytes.TrimRight(got[0].payload[11:], "\x00")); gotLocator != serviceSelectLocator {
		t.Fatalf("service-select locator = %q", gotLocator)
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
		"id0b-status0-token1f7-request-id-term",
		"id0b-statusc8-token1f7-request-id-term",
		"id0b-status0-token1f7-msg0-handle1-term",
		"id0b-statusc8-token1f7-msg0-handle1-term",
		"id0b-statusc8-sentinel-token1f7-msg0-handle1-term",
		"id0b-statusc8-token1f7-msg1-handle1-term",
		"id0b-statusc8-token1f7-msg0-handle1-raw8-term",
		"id0b-statusc8-token1f7-msg0-handle1-raw9-term",
		"id0b-statusc8-token1f7-msg0-handle1-opt-scalars-term",
		"id0b-statusc8-token1f7-msg0-handle1-aligned-sentinel-term",
		"id0b-statusc8-token1f7-msg0-handle1-mask-sentinel-term",
		"id0b-statusc8-token1f7-msg0-handle1-header3ffffff-sentinel-term",
		"id0b-statusc8-token1f7-msg0-handle1-header3ffffff-sentinel-stage20-off",
		"id0b-statusc8-token1f7-msg0-handle1-header3ffffff-sentinel-stage20-echo-term",
		"id0b-statusc8-token1f7-msg0-handle1-header3ffffff-sentinel-stage20-token02bd-zero-term",
		"id0b-statusc8-token1f7-msg0-handle1-header3ffffff-sentinel-stage20-status0-term",
		"id0b-statusc8-token1f7-msg0-handle1-header3ffffff-sentinel-stage20-status0-echo-term",
		stage20ProfileDispatcherMsg14ZeroAResponseMode,
		"id0b-statusc8-token1f7-msg0-handle1-header3ffffff-sentinel-stage20-key:<hex>",
		"id0b-statusc8-token1f7-msg0-handle1-header3ffffff-key1-term",
		"id0b-token1f7-entry18-selector-term",
		"0a-then-id0b-statusc8-token1f7-msg0-handle1-term",
		"stage20-seq:<mode>[,<mode>...]",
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

func TestStage20ProfileDispatcherMsg14ZeroAResponseMode(t *testing.T) {
	request := []byte{0x01, 0xf7, 0xaa}
	responses, shouldReply, err := buildZeroAResponses(stage20ProfileDispatcherMsg14ZeroAResponseMode, request)
	if err != nil {
		t.Fatal(err)
	}
	if !shouldReply || len(responses) != 1 {
		t.Fatalf("non-stage20 profile-dispatcher response shouldReply=%v count=%d, want one reply", shouldReply, len(responses))
	}
	if responses[0].msgID != 0x0b || responses[0].mode != stage20ProfileDispatcherMsg14ZeroAResponseMode {
		t.Fatalf("non-stage20 profile-dispatcher response = id %#x mode %q, want registered id0b mode", responses[0].msgID, responses[0].mode)
	}
	wantFallback := statusC8Payload(token1f7Dir1Msg0Handle1Header3FFFFFFSentinelPayload())
	if !bytes.Equal(responses[0].payload, wantFallback) {
		t.Fatalf("non-stage20 profile-dispatcher payload = %x, want baseline sentinel payload", responses[0].payload)
	}

	stage20Request := append([]byte{0x02, 0xbd, 0xe0}, bytes.Repeat([]byte{0x80}, 0x100)...)
	responses, shouldReply, err = buildZeroAResponsesForStage20Request(stage20ProfileDispatcherMsg14ZeroAResponseMode, stage20Request, 1)
	if err != nil {
		t.Fatal(err)
	}
	if !shouldReply || len(responses) != 1 {
		t.Fatalf("stage20 profile-dispatcher response shouldReply=%v count=%d, want one reply", shouldReply, len(responses))
	}
	if responses[0].msgID != 0x0b || responses[0].mode != stage20ProfileDispatcherMsg14ZeroAResponseMode {
		t.Fatalf("stage20 profile-dispatcher response = id %#x mode %q, want registered id0b mode", responses[0].msgID, responses[0].mode)
	}
	wantStage20 := statusC8Payload(token1f7Dir1Msg14Handle1Payload())
	if !bytes.Equal(responses[0].payload, wantStage20) {
		t.Fatalf("stage20 profile-dispatcher payload = %x, want selector-0x14 generated body", responses[0].payload)
	}
	const wantHex = "00c801f71000000000000000100000014000000000000000000000"
	if got := hex.EncodeToString(responses[0].payload); got != wantHex {
		t.Fatalf("stage20 profile-dispatcher payload hex = %s, want %s", got, wantHex)
	}
}

func TestStage20ZeroAResponseSequence(t *testing.T) {
	const baseline = "id0b-statusc8-token1f7-msg0-handle1-header3ffffff-sentinel-term"
	const msg1 = "id0b-statusc8-token1f7-msg1-handle1-term"

	mode := "stage20-seq:" + baseline + "," + msg1
	request := append([]byte{0x02, 0xbd, 0xe0}, bytes.Repeat([]byte{0x80}, 0x40)...)

	responses, shouldReply, err := buildZeroAResponsesForStage20Request(mode, request, 0)
	if err != nil {
		t.Fatal(err)
	}
	if !shouldReply || len(responses) != 1 {
		t.Fatalf("non-stage20 sequence response shouldReply=%v count=%d, want one reply", shouldReply, len(responses))
	}
	if responses[0].mode != baseline {
		t.Fatalf("non-stage20 sequence mode = %q, want %q", responses[0].mode, baseline)
	}

	responses, shouldReply, err = buildZeroAResponsesForStage20Request(mode, request, 1)
	if err != nil {
		t.Fatal(err)
	}
	if !shouldReply || len(responses) != 1 {
		t.Fatalf("first stage20 sequence response shouldReply=%v count=%d, want one reply", shouldReply, len(responses))
	}
	if responses[0].mode != baseline {
		t.Fatalf("first stage20 sequence mode = %q, want %q", responses[0].mode, baseline)
	}

	responses, shouldReply, err = buildZeroAResponsesForStage20Request(mode, request, 2)
	if err != nil {
		t.Fatal(err)
	}
	if !shouldReply || len(responses) != 1 {
		t.Fatalf("second stage20 sequence response shouldReply=%v count=%d, want one reply", shouldReply, len(responses))
	}
	if responses[0].mode != msg1 {
		t.Fatalf("second stage20 sequence mode = %q, want %q", responses[0].mode, msg1)
	}

	responses, shouldReply, err = buildZeroAResponsesForStage20Request(mode, request, 7)
	if err != nil {
		t.Fatal(err)
	}
	if !shouldReply || len(responses) != 1 {
		t.Fatalf("later stage20 sequence response shouldReply=%v count=%d, want one reply", shouldReply, len(responses))
	}
	if responses[0].mode != msg1 {
		t.Fatalf("later stage20 sequence mode = %q, want %q", responses[0].mode, msg1)
	}

	_, _, err = buildZeroAResponsesForStage20Request("stage20-seq:", request, 1)
	if err == nil {
		t.Fatal("empty stage20 sequence built successfully, want error")
	}
}

func TestStage20GeneratedRequestLogAttrs(t *testing.T) {
	nonStage20 := append([]byte{0x01, 0xf7}, bytes.Repeat([]byte{0x00}, 0x100)...)
	if attrs := stage20GeneratedRequestLogAttrs(nonStage20); len(attrs) != 0 {
		t.Fatalf("non-stage20 attrs = %v, want none", attrs)
	}

	request := append([]byte{0x02, 0xbd}, bytes.Repeat([]byte{0x00}, 0x100-2)...)
	tail := []byte{
		0x00, 0x00, 0x00, 0x00,
		0x00, 0x00, 0x00, 0x1c,
		0xfd, 0x66, 0x66, 0x68,
		0xfe, 0x00, 0x00, 0x02,
		0x00, 0x00, 0x00, 0x00,
		0x00, 0x00, 0x00, 0x01,
		0xa3, 0x33, 0xb6, 0xaa,
		0xe0, 0x00, 0x00, 0x00,
	}
	request = append(request, tail...)

	attrs := attrsToMap(stage20GeneratedRequestLogAttrs(request))
	if got, want := attrs["stage20_tail_hex"], hex.EncodeToString(tail); got != want {
		t.Fatalf("stage20_tail_hex = %v, want %v", got, want)
	}
	if got, want := attrs["stage20_tail_words"], "00000000,0000001c,fd666668,fe000002,00000000,00000001,a333b6aa,e0000000"; got != want {
		t.Fatalf("stage20_tail_words = %v, want %v", got, want)
	}
	if got, want := attrs["stage20_tail_qwords"], "000000000000001c,fd666668fe000002,0000000000000001,a333b6aae0000000"; got != want {
		t.Fatalf("stage20_tail_qwords = %v, want %v", got, want)
	}
}

func attrsToMap(attrs []any) map[string]any {
	out := make(map[string]any, len(attrs)/2)
	for index := 0; index+1 < len(attrs); index += 2 {
		key, ok := attrs[index].(string)
		if !ok {
			continue
		}
		out[key] = attrs[index+1]
	}
	return out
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
		"152504353335f374b" +
		"434a3055" +
		"49556355" +
		"0000000000000"
	if got := hex.EncodeToString(payload); got != wantID0BRequestID {
		t.Fatalf("id0b-token1f7-request-id-term payload = %s, want request identity fields and terminal bits", got)
	}
	if got := zeroAResponseMessageID("id0b-token1f7-request-id-term"); got != 0x0b {
		t.Fatalf("id0b-token1f7-request-id-term response id = %#x, want 0x0b", got)
	}

	payload, shouldReply, err = buildZeroAResponsePayload("id0b-status0-token1f7-request-id-term", liveRequest)
	if err != nil {
		t.Fatal(err)
	}
	if !shouldReply {
		t.Fatal("id0b-status0-token1f7-request-id-term response disabled, want reply")
	}
	wantID0BStatus0RequestID := "0000" + wantID0BRequestID
	if got := hex.EncodeToString(payload); got != wantID0BStatus0RequestID {
		t.Fatalf("id0b-status0-token1f7-request-id-term payload = %s, want zero status plus request identity fields", got)
	}
	if got := zeroAResponseMessageID("id0b-status0-token1f7-request-id-term"); got != 0x0b {
		t.Fatalf("id0b-status0-token1f7-request-id-term response id = %#x, want 0x0b", got)
	}

	payload, shouldReply, err = buildZeroAResponsePayload("id0b-statusc8-token1f7-request-id-term", liveRequest)
	if err != nil {
		t.Fatal(err)
	}
	if !shouldReply {
		t.Fatal("id0b-statusc8-token1f7-request-id-term response disabled, want reply")
	}
	wantID0BStatusC8RequestID := "00c8" + wantID0BRequestID
	if got := hex.EncodeToString(payload); got != wantID0BStatusC8RequestID {
		t.Fatalf("id0b-statusc8-token1f7-request-id-term payload = %s, want status plus request identity fields", got)
	}
	if got := zeroAResponseMessageID("id0b-statusc8-token1f7-request-id-term"); got != 0x0b {
		t.Fatalf("id0b-statusc8-token1f7-request-id-term response id = %#x, want 0x0b", got)
	}

	payload, shouldReply, err = buildZeroAResponsePayload("id0b-token1f7-msg0-handle1-term", request)
	if err != nil {
		t.Fatal(err)
	}
	if !shouldReply {
		t.Fatal("id0b-token1f7-msg0-handle1-term 0x0a response disabled, want reply")
	}
	wantID0BMsg0 := "01f7" +
		"1000000000000000100000000000000000000000000000"
	if got := hex.EncodeToString(payload); got != wantID0BMsg0 {
		t.Fatalf("id0b-token1f7-msg0-handle1-term payload = %s, want dir1 message body probe", got)
	}
	if got := zeroAResponseMessageID("id0b-token1f7-msg0-handle1-term"); got != 0x0b {
		t.Fatalf("id0b-token1f7-msg0-handle1-term response id = %#x, want 0x0b", got)
	}

	payload, shouldReply, err = buildZeroAResponsePayload("id0b-status0-token1f7-msg0-handle1-term", request)
	if err != nil {
		t.Fatal(err)
	}
	if !shouldReply {
		t.Fatal("id0b-status0-token1f7-msg0-handle1-term 0x0a response disabled, want reply")
	}
	wantID0BStatus0Msg0 := "0000" + wantID0BMsg0
	if got := hex.EncodeToString(payload); got != wantID0BStatus0Msg0 {
		t.Fatalf("id0b-status0-token1f7-msg0-handle1-term payload = %s, want zero status plus dir1 message body probe", got)
	}
	if got := zeroAResponseMessageID("id0b-status0-token1f7-msg0-handle1-term"); got != 0x0b {
		t.Fatalf("id0b-status0-token1f7-msg0-handle1-term response id = %#x, want 0x0b", got)
	}

	payload, shouldReply, err = buildZeroAResponsePayload("id0b-token1f7-msg0-handle1-raw8-term", request)
	if err != nil {
		t.Fatal(err)
	}
	if !shouldReply {
		t.Fatal("id0b-token1f7-msg0-handle1-raw8-term 0x0a response disabled, want reply")
	}
	wantID0BRaw8 := "01f7000000000000000100"
	if got := hex.EncodeToString(payload); got != wantID0BRaw8 {
		t.Fatalf("id0b-token1f7-msg0-handle1-raw8-term payload = %s, want generated descriptor 8 probe", got)
	}
	if got := zeroAResponseMessageID("id0b-token1f7-msg0-handle1-raw8-term"); got != 0x0b {
		t.Fatalf("id0b-token1f7-msg0-handle1-raw8-term response id = %#x, want 0x0b", got)
	}

	payload, shouldReply, err = buildZeroAResponsePayload("id0b-statusc8-token1f7-msg0-handle1-raw8-term", request)
	if err != nil {
		t.Fatal(err)
	}
	if !shouldReply {
		t.Fatal("id0b-statusc8-token1f7-msg0-handle1-raw8-term 0x0a response disabled, want reply")
	}
	wantID0BStatusC8Raw8 := "00c8" + wantID0BRaw8
	if got := hex.EncodeToString(payload); got != wantID0BStatusC8Raw8 {
		t.Fatalf("id0b-statusc8-token1f7-msg0-handle1-raw8-term payload = %s, want status plus descriptor 8 probe", got)
	}
	if got := zeroAResponseMessageID("id0b-statusc8-token1f7-msg0-handle1-raw8-term"); got != 0x0b {
		t.Fatalf("id0b-statusc8-token1f7-msg0-handle1-raw8-term response id = %#x, want 0x0b", got)
	}

	payload, shouldReply, err = buildZeroAResponsePayload("id0b-token1f7-msg0-handle1-raw9-term", request)
	if err != nil {
		t.Fatal(err)
	}
	if !shouldReply {
		t.Fatal("id0b-token1f7-msg0-handle1-raw9-term 0x0a response disabled, want reply")
	}
	wantID0BRaw9 := "01f700000000000000000100"
	if got := hex.EncodeToString(payload); got != wantID0BRaw9 {
		t.Fatalf("id0b-token1f7-msg0-handle1-raw9-term payload = %s, want generated descriptor 9 probe", got)
	}
	if got := zeroAResponseMessageID("id0b-token1f7-msg0-handle1-raw9-term"); got != 0x0b {
		t.Fatalf("id0b-token1f7-msg0-handle1-raw9-term response id = %#x, want 0x0b", got)
	}

	payload, shouldReply, err = buildZeroAResponsePayload("id0b-statusc8-token1f7-msg0-handle1-raw9-term", request)
	if err != nil {
		t.Fatal(err)
	}
	if !shouldReply {
		t.Fatal("id0b-statusc8-token1f7-msg0-handle1-raw9-term 0x0a response disabled, want reply")
	}
	wantID0BStatusC8Raw9 := "00c8" + wantID0BRaw9
	if got := hex.EncodeToString(payload); got != wantID0BStatusC8Raw9 {
		t.Fatalf("id0b-statusc8-token1f7-msg0-handle1-raw9-term payload = %s, want status plus descriptor 9 probe", got)
	}
	if got := zeroAResponseMessageID("id0b-statusc8-token1f7-msg0-handle1-raw9-term"); got != 0x0b {
		t.Fatalf("id0b-statusc8-token1f7-msg0-handle1-raw9-term response id = %#x, want 0x0b", got)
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

	payload, shouldReply, err = buildZeroAResponsePayload("id0b-statusc8-sentinel-token1f7-msg0-handle1-term", request)
	if err != nil {
		t.Fatal(err)
	}
	if !shouldReply {
		t.Fatal("id0b-statusc8-sentinel-token1f7-msg0-handle1-term 0x0a response disabled, want reply")
	}
	wantID0BStatusC8SentinelMsg0 := "00c87fffffffffffffff" + wantID0BMsg0
	if got := hex.EncodeToString(payload); got != wantID0BStatusC8SentinelMsg0 {
		t.Fatalf("id0b-statusc8-sentinel-token1f7-msg0-handle1-term payload = %s, want status plus type-5 sentinel key and dir1 message body probe", got)
	}
	if got := zeroAResponseMessageID("id0b-statusc8-sentinel-token1f7-msg0-handle1-term"); got != 0x0b {
		t.Fatalf("id0b-statusc8-sentinel-token1f7-msg0-handle1-term response id = %#x, want 0x0b", got)
	}

	payload, shouldReply, err = buildZeroAResponsePayload("id0b-token1f7-msg1-handle1-term", request)
	if err != nil {
		t.Fatal(err)
	}
	if !shouldReply {
		t.Fatal("id0b-token1f7-msg1-handle1-term 0x0a response disabled, want reply")
	}
	wantID0BMsg1 := "01f71000000000000000100000001000000000000000000000"
	if got := hex.EncodeToString(payload); got != wantID0BMsg1 {
		t.Fatalf("id0b-token1f7-msg1-handle1-term payload = %s, want dir1 message selector 1 body probe", got)
	}
	if got := zeroAResponseMessageID("id0b-token1f7-msg1-handle1-term"); got != 0x0b {
		t.Fatalf("id0b-token1f7-msg1-handle1-term response id = %#x, want 0x0b", got)
	}

	payload, shouldReply, err = buildZeroAResponsePayload("id0b-statusc8-token1f7-msg1-handle1-term", request)
	if err != nil {
		t.Fatal(err)
	}
	if !shouldReply {
		t.Fatal("id0b-statusc8-token1f7-msg1-handle1-term 0x0a response disabled, want reply")
	}
	wantID0BStatusC8Msg1 := "00c8" + wantID0BMsg1
	if got := hex.EncodeToString(payload); got != wantID0BStatusC8Msg1 {
		t.Fatalf("id0b-statusc8-token1f7-msg1-handle1-term payload = %s, want status plus dir1 message selector 1 body probe", got)
	}
	if got := zeroAResponseMessageID("id0b-statusc8-token1f7-msg1-handle1-term"); got != 0x0b {
		t.Fatalf("id0b-statusc8-token1f7-msg1-handle1-term response id = %#x, want 0x0b", got)
	}

	payload, shouldReply, err = buildZeroAResponsePayload("id0b-token1f7-msg0-handle1-opt-scalars-term", request)
	if err != nil {
		t.Fatal(err)
	}
	if !shouldReply {
		t.Fatal("id0b-token1f7-msg0-handle1-opt-scalars-term 0x0a response disabled, want reply")
	}
	wantID0BMsg0OptScalars := "01f71000000000000000100000000000000008000000000000000c00000000000000044000000040"
	if got := hex.EncodeToString(payload); got != wantID0BMsg0OptScalars {
		t.Fatalf("id0b-token1f7-msg0-handle1-opt-scalars-term payload = %s, want dir1 message body with optional scalar fields", got)
	}
	if got := zeroAResponseMessageID("id0b-token1f7-msg0-handle1-opt-scalars-term"); got != 0x0b {
		t.Fatalf("id0b-token1f7-msg0-handle1-opt-scalars-term response id = %#x, want 0x0b", got)
	}

	payload, shouldReply, err = buildZeroAResponsePayload("id0b-statusc8-token1f7-msg0-handle1-opt-scalars-term", request)
	if err != nil {
		t.Fatal(err)
	}
	if !shouldReply {
		t.Fatal("id0b-statusc8-token1f7-msg0-handle1-opt-scalars-term 0x0a response disabled, want reply")
	}
	wantID0BStatusC8Msg0OptScalars := "00c8" + wantID0BMsg0OptScalars
	if got := hex.EncodeToString(payload); got != wantID0BStatusC8Msg0OptScalars {
		t.Fatalf("id0b-statusc8-token1f7-msg0-handle1-opt-scalars-term payload = %s, want status plus optional scalar fields", got)
	}
	if got := zeroAResponseMessageID("id0b-statusc8-token1f7-msg0-handle1-opt-scalars-term"); got != 0x0b {
		t.Fatalf("id0b-statusc8-token1f7-msg0-handle1-opt-scalars-term response id = %#x, want 0x0b", got)
	}

	payload, shouldReply, err = buildZeroAResponsePayload("id0b-statusc8-token1f7-msg0-handle1-aligned-sentinel-term", request)
	if err != nil {
		t.Fatal(err)
	}
	if !shouldReply {
		t.Fatal("id0b-statusc8-token1f7-msg0-handle1-aligned-sentinel-term 0x0a response disabled, want reply")
	}
	wantID0BStatusC8Msg0AlignedSentinel := "00c801f7100000000000000010000000000000000000000bfffffffffffffff8000000000000"
	if got := hex.EncodeToString(payload); got != wantID0BStatusC8Msg0AlignedSentinel {
		t.Fatalf("id0b-statusc8-token1f7-msg0-handle1-aligned-sentinel-term payload = %s, want status plus aligned nested type-5 sentinel key", got)
	}
	if got := zeroAResponseMessageID("id0b-statusc8-token1f7-msg0-handle1-aligned-sentinel-term"); got != 0x0b {
		t.Fatalf("id0b-statusc8-token1f7-msg0-handle1-aligned-sentinel-term response id = %#x, want 0x0b", got)
	}

	payload, shouldReply, err = buildZeroAResponsePayload("id0b-statusc8-token1f7-msg0-handle1-mask-sentinel-term", request)
	if err != nil {
		t.Fatal(err)
	}
	if !shouldReply {
		t.Fatal("id0b-statusc8-token1f7-msg0-handle1-mask-sentinel-term 0x0a response disabled, want reply")
	}
	wantID0BStatusC8Msg0MaskSentinel := "00c801f710000000000000001000000000000000081fffffffffffffffc00000000000"
	if got := hex.EncodeToString(payload); got != wantID0BStatusC8Msg0MaskSentinel {
		t.Fatalf("id0b-statusc8-token1f7-msg0-handle1-mask-sentinel-term payload = %s, want status plus nested type-5 presence-mask sentinel key", got)
	}
	if got := zeroAResponseMessageID("id0b-statusc8-token1f7-msg0-handle1-mask-sentinel-term"); got != 0x0b {
		t.Fatalf("id0b-statusc8-token1f7-msg0-handle1-mask-sentinel-term response id = %#x, want 0x0b", got)
	}

	payload, shouldReply, err = buildZeroAResponsePayload("id0b-statusc8-token1f7-msg0-handle1-header3ffffff-sentinel-term", request)
	if err != nil {
		t.Fatal(err)
	}
	if !shouldReply {
		t.Fatal("id0b-statusc8-token1f7-msg0-handle1-header3ffffff-sentinel-term 0x0a response disabled, want reply")
	}
	wantID0BStatusC8Msg0Header3FFFFFFSentinel := "00c801f710000000000000001000000000000000081ffffffbfffffffffffffff80000000000"
	if got := hex.EncodeToString(payload); got != wantID0BStatusC8Msg0Header3FFFFFFSentinel {
		t.Fatalf("id0b-statusc8-token1f7-msg0-handle1-header3ffffff-sentinel-term payload = %s, want status plus trace-positive nested type-5 sentinel key", got)
	}
	if got := zeroAResponseMessageID("id0b-statusc8-token1f7-msg0-handle1-header3ffffff-sentinel-term"); got != 0x0b {
		t.Fatalf("id0b-statusc8-token1f7-msg0-handle1-header3ffffff-sentinel-term response id = %#x, want 0x0b", got)
	}

	payload, shouldReply, err = buildZeroAResponsePayload("id0b-statusc8-token1f7-msg0-handle1-header3ffffff-sentinel-stage20-off", request)
	if err != nil {
		t.Fatal(err)
	}
	if !shouldReply {
		t.Fatal("id0b-statusc8-token1f7-msg0-handle1-header3ffffff-sentinel-stage20-off normal 0x0a response disabled, want reply")
	}
	if got := hex.EncodeToString(payload); got != wantID0BStatusC8Msg0Header3FFFFFFSentinel {
		t.Fatalf("id0b-statusc8-token1f7-msg0-handle1-header3ffffff-sentinel-stage20-off normal payload = %s, want trace-positive nested type-5 sentinel key", got)
	}
	stage20Request := append([]byte{0x02, 0xbd, 0xe0}, bytes.Repeat([]byte{0x80}, 0x100)...)
	payload, shouldReply, err = buildZeroAResponsePayload("id0b-statusc8-token1f7-msg0-handle1-header3ffffff-sentinel-stage20-off", stage20Request)
	if err != nil {
		t.Fatal(err)
	}
	if shouldReply || payload != nil {
		t.Fatalf("stage20-off payload shouldReply=%v payload=%x, want no reply", shouldReply, payload)
	}
	if got := zeroAResponseMessageID("id0b-statusc8-token1f7-msg0-handle1-header3ffffff-sentinel-stage20-off"); got != 0x0b {
		t.Fatalf("id0b-statusc8-token1f7-msg0-handle1-header3ffffff-sentinel-stage20-off response id = %#x, want 0x0b", got)
	}

	payload, shouldReply, err = buildZeroAResponsePayload("id0b-statusc8-token1f7-msg0-handle1-header3ffffff-sentinel-stage20-echo-term", request)
	if err != nil {
		t.Fatal(err)
	}
	if !shouldReply {
		t.Fatal("id0b-statusc8-token1f7-msg0-handle1-header3ffffff-sentinel-stage20-echo-term 0x0a response disabled, want reply")
	}
	if got := hex.EncodeToString(payload); got != wantID0BStatusC8Msg0Header3FFFFFFSentinel {
		t.Fatalf("id0b-statusc8-token1f7-msg0-handle1-header3ffffff-sentinel-stage20-echo-term normal payload = %s, want trace-positive nested type-5 sentinel key", got)
	}
	payload, shouldReply, err = buildZeroAResponsePayload("id0b-statusc8-token1f7-msg0-handle1-header3ffffff-sentinel-stage20-echo-term", stage20Request)
	if err != nil {
		t.Fatal(err)
	}
	if !shouldReply {
		t.Fatal("stage20 conditional 0x0a response disabled, want reply")
	}
	wantStage20 := append([]byte{0x00, 0xc8}, stage20Request...)
	if !bytes.Equal(payload, wantStage20) {
		t.Fatalf("stage20 conditional payload = %x, want statusC8 echo", payload)
	}
	if got := zeroAResponseMessageID("id0b-statusc8-token1f7-msg0-handle1-header3ffffff-sentinel-stage20-echo-term"); got != 0x0b {
		t.Fatalf("id0b-statusc8-token1f7-msg0-handle1-header3ffffff-sentinel-stage20-echo-term response id = %#x, want 0x0b", got)
	}

	payload, shouldReply, err = buildZeroAResponsePayload("id0b-statusc8-token1f7-msg0-handle1-header3ffffff-sentinel-stage20-token02bd-zero-term", request)
	if err != nil {
		t.Fatal(err)
	}
	if !shouldReply {
		t.Fatal("id0b-statusc8-token1f7-msg0-handle1-header3ffffff-sentinel-stage20-token02bd-zero-term 0x0a response disabled, want reply")
	}
	if got := hex.EncodeToString(payload); got != wantID0BStatusC8Msg0Header3FFFFFFSentinel {
		t.Fatalf("id0b-statusc8-token1f7-msg0-handle1-header3ffffff-sentinel-stage20-token02bd-zero-term normal payload = %s, want trace-positive nested type-5 sentinel key", got)
	}
	payload, shouldReply, err = buildZeroAResponsePayload("id0b-statusc8-token1f7-msg0-handle1-header3ffffff-sentinel-stage20-token02bd-zero-term", stage20Request)
	if err != nil {
		t.Fatal(err)
	}
	if !shouldReply {
		t.Fatal("stage20 token02bd zero 0x0a response disabled, want reply")
	}
	wantStage20Token02bdZero := []byte{0x00, 0xc8, 0x02, 0xbd, 0, 0, 0, 0, 0, 0}
	if !bytes.Equal(payload, wantStage20Token02bdZero) {
		t.Fatalf("stage20 token02bd zero payload = %x, want %x", payload, wantStage20Token02bdZero)
	}
	if got := zeroAResponseMessageID("id0b-statusc8-token1f7-msg0-handle1-header3ffffff-sentinel-stage20-token02bd-zero-term"); got != 0x0b {
		t.Fatalf("id0b-statusc8-token1f7-msg0-handle1-header3ffffff-sentinel-stage20-token02bd-zero-term response id = %#x, want 0x0b", got)
	}

	payload, shouldReply, err = buildZeroAResponsePayload("id0b-statusc8-token1f7-msg0-handle1-header3ffffff-sentinel-stage20-status0-term", request)
	if err != nil {
		t.Fatal(err)
	}
	if !shouldReply {
		t.Fatal("id0b-statusc8-token1f7-msg0-handle1-header3ffffff-sentinel-stage20-status0-term 0x0a response disabled, want reply")
	}
	if got := hex.EncodeToString(payload); got != wantID0BStatusC8Msg0Header3FFFFFFSentinel {
		t.Fatalf("id0b-statusc8-token1f7-msg0-handle1-header3ffffff-sentinel-stage20-status0-term normal payload = %s, want trace-positive nested type-5 sentinel key", got)
	}
	payload, shouldReply, err = buildZeroAResponsePayload("id0b-statusc8-token1f7-msg0-handle1-header3ffffff-sentinel-stage20-status0-term", stage20Request)
	if err != nil {
		t.Fatal(err)
	}
	if !shouldReply {
		t.Fatal("stage20 status0 small-body conditional 0x0a response disabled, want reply")
	}
	wantStage20Status0Small := statusPayload(0, token1f7Dir1Msg0Handle1Header3FFFFFFSentinelPayload())
	if !bytes.Equal(payload, wantStage20Status0Small) {
		t.Fatalf("stage20 status0 small-body conditional payload = %x, want status0 sentinel body", payload)
	}
	if got := zeroAResponseMessageID("id0b-statusc8-token1f7-msg0-handle1-header3ffffff-sentinel-stage20-status0-term"); got != 0x0b {
		t.Fatalf("id0b-statusc8-token1f7-msg0-handle1-header3ffffff-sentinel-stage20-status0-term response id = %#x, want 0x0b", got)
	}

	payload, shouldReply, err = buildZeroAResponsePayload("id0b-statusc8-token1f7-msg0-handle1-header3ffffff-sentinel-stage20-status0-echo-term", request)
	if err != nil {
		t.Fatal(err)
	}
	if !shouldReply {
		t.Fatal("id0b-statusc8-token1f7-msg0-handle1-header3ffffff-sentinel-stage20-status0-echo-term 0x0a response disabled, want reply")
	}
	if got := hex.EncodeToString(payload); got != wantID0BStatusC8Msg0Header3FFFFFFSentinel {
		t.Fatalf("id0b-statusc8-token1f7-msg0-handle1-header3ffffff-sentinel-stage20-status0-echo-term normal payload = %s, want trace-positive nested type-5 sentinel key", got)
	}
	payload, shouldReply, err = buildZeroAResponsePayload("id0b-statusc8-token1f7-msg0-handle1-header3ffffff-sentinel-stage20-status0-echo-term", stage20Request)
	if err != nil {
		t.Fatal(err)
	}
	if !shouldReply {
		t.Fatal("stage20 status0 conditional 0x0a response disabled, want reply")
	}
	wantStage20Status0 := append([]byte{0x00, 0x00}, stage20Request...)
	if !bytes.Equal(payload, wantStage20Status0) {
		t.Fatalf("stage20 status0 conditional payload = %x, want status0 echo", payload)
	}
	if got := zeroAResponseMessageID("id0b-statusc8-token1f7-msg0-handle1-header3ffffff-sentinel-stage20-status0-echo-term"); got != 0x0b {
		t.Fatalf("id0b-statusc8-token1f7-msg0-handle1-header3ffffff-sentinel-stage20-status0-echo-term response id = %#x, want 0x0b", got)
	}

	payload, shouldReply, err = buildZeroAResponsePayload("id0b-statusc8-token1f7-msg0-handle1-header3ffffff-sentinel-stage20-key829f401bef391fd2-term", request)
	if err != nil {
		t.Fatal(err)
	}
	if !shouldReply {
		t.Fatal("id0b-statusc8-token1f7-msg0-handle1-header3ffffff-sentinel-stage20-key829f401bef391fd2-term normal 0x0a response disabled, want reply")
	}
	if got := hex.EncodeToString(payload); got != wantID0BStatusC8Msg0Header3FFFFFFSentinel {
		t.Fatalf("id0b-statusc8-token1f7-msg0-handle1-header3ffffff-sentinel-stage20-key829f401bef391fd2-term normal payload = %s, want trace-positive nested type-5 sentinel key", got)
	}
	payload, shouldReply, err = buildZeroAResponsePayload("id0b-statusc8-token1f7-msg0-handle1-header3ffffff-sentinel-stage20-key829f401bef391fd2-term", stage20Request)
	if err != nil {
		t.Fatal(err)
	}
	if !shouldReply {
		t.Fatal("stage20 key829f conditional 0x0a response disabled, want reply")
	}
	wantID0BStatusC8Msg0Header3FFFFFFKey829f401bef391fd2 := "00c801f710000000000000001000000000000000081ffffffc14fa00df79c8fe900000000000"
	if got := hex.EncodeToString(payload); got != wantID0BStatusC8Msg0Header3FFFFFFKey829f401bef391fd2 {
		t.Fatalf("stage20 key829f conditional payload = %s, want row 0x3c/0x3d source-family key", got)
	}
	if got := zeroAResponseMessageID("id0b-statusc8-token1f7-msg0-handle1-header3ffffff-sentinel-stage20-key829f401bef391fd2-term"); got != 0x0b {
		t.Fatalf("id0b-statusc8-token1f7-msg0-handle1-header3ffffff-sentinel-stage20-key829f401bef391fd2-term response id = %#x, want 0x0b", got)
	}

	payload, shouldReply, err = buildZeroAResponsePayload("id0b-statusc8-token1f7-msg0-handle1-header3ffffff-sentinel-stage20-key:cc635276", request)
	if err != nil {
		t.Fatal(err)
	}
	if !shouldReply {
		t.Fatal("parameterized stage20 key normal 0x0a response disabled, want reply")
	}
	if got := hex.EncodeToString(payload); got != wantID0BStatusC8Msg0Header3FFFFFFSentinel {
		t.Fatalf("parameterized stage20 key normal payload = %s, want trace-positive nested type-5 sentinel key", got)
	}
	payload, shouldReply, err = buildZeroAResponsePayload("id0b-statusc8-token1f7-msg0-handle1-header3ffffff-sentinel-stage20-key:cc635276", stage20Request)
	if err != nil {
		t.Fatal(err)
	}
	if !shouldReply {
		t.Fatal("parameterized stage20 key conditional 0x0a response disabled, want reply")
	}
	wantParameterizedStage20Key := statusC8Payload(token1f7Dir1Msg0Handle1Header3FFFFFFKeyPayload(0x00000000cc635276))
	if !bytes.Equal(payload, wantParameterizedStage20Key) {
		t.Fatalf("parameterized stage20 key payload = %x, want %x", payload, wantParameterizedStage20Key)
	}
	if got := zeroAResponseMessageID("id0b-statusc8-token1f7-msg0-handle1-header3ffffff-sentinel-stage20-key:cc635276"); got != 0x0b {
		t.Fatalf("parameterized stage20 key response id = %#x, want 0x0b", got)
	}
	if _, _, err = buildZeroAResponsePayload("id0b-statusc8-token1f7-msg0-handle1-header3ffffff-sentinel-stage20-key:", stage20Request); err == nil {
		t.Fatal("empty parameterized stage20 key built successfully, want error")
	}

	payload, shouldReply, err = buildZeroAResponsePayload("id0b-statusc8-token1f7-msg0-handle1-header3ffffff-key1-term", request)
	if err != nil {
		t.Fatal(err)
	}
	if !shouldReply {
		t.Fatal("id0b-statusc8-token1f7-msg0-handle1-header3ffffff-key1-term 0x0a response disabled, want reply")
	}
	wantID0BStatusC8Msg0Header3FFFFFFKey1 := "00c801f710000000000000001000000000000000081ffffff800000008000000000000000000"
	if got := hex.EncodeToString(payload); got != wantID0BStatusC8Msg0Header3FFFFFFKey1 {
		t.Fatalf("id0b-statusc8-token1f7-msg0-handle1-header3ffffff-key1-term payload = %s, want status plus row-key-aligned nested type-5 key", got)
	}
	if got := zeroAResponseMessageID("id0b-statusc8-token1f7-msg0-handle1-header3ffffff-key1-term"); got != 0x0b {
		t.Fatalf("id0b-statusc8-token1f7-msg0-handle1-header3ffffff-key1-term response id = %#x, want 0x0b", got)
	}

	payload, shouldReply, err = buildZeroAResponsePayload("id0b-statusc8-token1f7-msg0-handle1-header3ffffff-key603b1b64-term", request)
	if err != nil {
		t.Fatal(err)
	}
	if !shouldReply {
		t.Fatal("id0b-statusc8-token1f7-msg0-handle1-header3ffffff-key603b1b64-term 0x0a response disabled, want reply")
	}
	wantID0BStatusC8Msg0Header3FFFFFFKey603b1b64 := "00c801f710000000000000001000000000000000081ffffff80000000301d8db200000000000"
	if got := hex.EncodeToString(payload); got != wantID0BStatusC8Msg0Header3FFFFFFKey603b1b64 {
		t.Fatalf("id0b-statusc8-token1f7-msg0-handle1-header3ffffff-key603b1b64-term payload = %s, want status plus corrected owner route key", got)
	}
	if got := zeroAResponseMessageID("id0b-statusc8-token1f7-msg0-handle1-header3ffffff-key603b1b64-term"); got != 0x0b {
		t.Fatalf("id0b-statusc8-token1f7-msg0-handle1-header3ffffff-key603b1b64-term response id = %#x, want 0x0b", got)
	}

	payload, shouldReply, err = buildZeroAResponsePayload("id0b-statusc8-token1f7-msg0-handle1-header3ffffff-key603b1b64-stage20-off", request)
	if err != nil {
		t.Fatal(err)
	}
	if !shouldReply {
		t.Fatal("id0b-statusc8-token1f7-msg0-handle1-header3ffffff-key603b1b64-stage20-off normal 0x0a response disabled, want reply")
	}
	if got := hex.EncodeToString(payload); got != wantID0BStatusC8Msg0Header3FFFFFFKey603b1b64 {
		t.Fatalf("id0b-statusc8-token1f7-msg0-handle1-header3ffffff-key603b1b64-stage20-off normal payload = %s, want status plus corrected owner route key", got)
	}
	payload, shouldReply, err = buildZeroAResponsePayload("id0b-statusc8-token1f7-msg0-handle1-header3ffffff-key603b1b64-stage20-off", stage20Request)
	if err != nil {
		t.Fatal(err)
	}
	if shouldReply || payload != nil {
		t.Fatalf("key603b1b64 stage20-off payload shouldReply=%v payload=%x, want no reply", shouldReply, payload)
	}
	if got := zeroAResponseMessageID("id0b-statusc8-token1f7-msg0-handle1-header3ffffff-key603b1b64-stage20-off"); got != 0x0b {
		t.Fatalf("id0b-statusc8-token1f7-msg0-handle1-header3ffffff-key603b1b64-stage20-off response id = %#x, want 0x0b", got)
	}

	payload, shouldReply, err = buildZeroAResponsePayload("id0b-statusc8-token1f7-msg0-handle1-header3ffffff-key6c81dc24-term", request)
	if err != nil {
		t.Fatal(err)
	}
	if !shouldReply {
		t.Fatal("id0b-statusc8-token1f7-msg0-handle1-header3ffffff-key6c81dc24-term 0x0a response disabled, want reply")
	}
	wantID0BStatusC8Msg0Header3FFFFFFKey6c81dc24 := "00c801f710000000000000001000000000000000081ffffff800000003640ee1200000000000"
	if got := hex.EncodeToString(payload); got != wantID0BStatusC8Msg0Header3FFFFFFKey6c81dc24 {
		t.Fatalf("id0b-statusc8-token1f7-msg0-handle1-header3ffffff-key6c81dc24-term payload = %s, want status plus observed stage20 binding route key", got)
	}
	if got := zeroAResponseMessageID("id0b-statusc8-token1f7-msg0-handle1-header3ffffff-key6c81dc24-term"); got != 0x0b {
		t.Fatalf("id0b-statusc8-token1f7-msg0-handle1-header3ffffff-key6c81dc24-term response id = %#x, want 0x0b", got)
	}

	payload, shouldReply, err = buildZeroAResponsePayload("id0b-statusc8-token1f7-msg0-handle1-header3ffffff-key6c81dc24-stage20-off", request)
	if err != nil {
		t.Fatal(err)
	}
	if !shouldReply {
		t.Fatal("id0b-statusc8-token1f7-msg0-handle1-header3ffffff-key6c81dc24-stage20-off normal 0x0a response disabled, want reply")
	}
	if got := hex.EncodeToString(payload); got != wantID0BStatusC8Msg0Header3FFFFFFKey6c81dc24 {
		t.Fatalf("id0b-statusc8-token1f7-msg0-handle1-header3ffffff-key6c81dc24-stage20-off normal payload = %s, want status plus observed stage20 binding route key", got)
	}
	payload, shouldReply, err = buildZeroAResponsePayload("id0b-statusc8-token1f7-msg0-handle1-header3ffffff-key6c81dc24-stage20-off", stage20Request)
	if err != nil {
		t.Fatal(err)
	}
	if shouldReply || payload != nil {
		t.Fatalf("key6c81dc24 stage20-off payload shouldReply=%v payload=%x, want no reply", shouldReply, payload)
	}
	if got := zeroAResponseMessageID("id0b-statusc8-token1f7-msg0-handle1-header3ffffff-key6c81dc24-stage20-off"); got != 0x0b {
		t.Fatalf("id0b-statusc8-token1f7-msg0-handle1-header3ffffff-key6c81dc24-stage20-off response id = %#x, want 0x0b", got)
	}

	payload, shouldReply, err = buildZeroAResponsePayload("id0b-statusc8-token1f7-msg0-handle1-header3ffffff-key829f401bef391fd2-term", request)
	if err != nil {
		t.Fatal(err)
	}
	if !shouldReply {
		t.Fatal("id0b-statusc8-token1f7-msg0-handle1-header3ffffff-key829f401bef391fd2-term 0x0a response disabled, want reply")
	}
	if got := hex.EncodeToString(payload); got != wantID0BStatusC8Msg0Header3FFFFFFKey829f401bef391fd2 {
		t.Fatalf("id0b-statusc8-token1f7-msg0-handle1-header3ffffff-key829f401bef391fd2-term payload = %s, want status plus row 0x3c/0x3d source-family key", got)
	}
	if got := zeroAResponseMessageID("id0b-statusc8-token1f7-msg0-handle1-header3ffffff-key829f401bef391fd2-term"); got != 0x0b {
		t.Fatalf("id0b-statusc8-token1f7-msg0-handle1-header3ffffff-key829f401bef391fd2-term response id = %#x, want 0x0b", got)
	}

	payload, shouldReply, err = buildZeroAResponsePayload("id0b-statusc8-token1f7-msg0-handle1-header3ffffff-key829f401bef391fd2-stage20-off", request)
	if err != nil {
		t.Fatal(err)
	}
	if !shouldReply {
		t.Fatal("id0b-statusc8-token1f7-msg0-handle1-header3ffffff-key829f401bef391fd2-stage20-off normal 0x0a response disabled, want reply")
	}
	if got := hex.EncodeToString(payload); got != wantID0BStatusC8Msg0Header3FFFFFFKey829f401bef391fd2 {
		t.Fatalf("id0b-statusc8-token1f7-msg0-handle1-header3ffffff-key829f401bef391fd2-stage20-off normal payload = %s, want status plus row 0x3c/0x3d source-family key", got)
	}
	payload, shouldReply, err = buildZeroAResponsePayload("id0b-statusc8-token1f7-msg0-handle1-header3ffffff-key829f401bef391fd2-stage20-off", stage20Request)
	if err != nil {
		t.Fatal(err)
	}
	if shouldReply || payload != nil {
		t.Fatalf("key829f401bef391fd2 stage20-off payload shouldReply=%v payload=%x, want no reply", shouldReply, payload)
	}
	if got := zeroAResponseMessageID("id0b-statusc8-token1f7-msg0-handle1-header3ffffff-key829f401bef391fd2-stage20-off"); got != 0x0b {
		t.Fatalf("id0b-statusc8-token1f7-msg0-handle1-header3ffffff-key829f401bef391fd2-stage20-off response id = %#x, want 0x0b", got)
	}

	payload, shouldReply, err = buildZeroAResponsePayload("id0b-token1f7-entry18-selector-term", request)
	if err != nil {
		t.Fatal(err)
	}
	if !shouldReply {
		t.Fatal("id0b-token1f7-entry18-selector-term 0x0a response disabled, want reply")
	}
	wantID0BEntry18 := "01f718080345b0000000000000000000000000000000000000"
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
	if got := hex.EncodeToString(responses[1].payload); got != "00c801f71000000000000000100000000000000000000000000000" {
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

func TestPendingZeroAResponseAfterStatusPrecedesPushes(t *testing.T) {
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
		PushCadence:   "burst",
		ZeroAResponse: "id0b-status0-token1f7-msg0-handle1-term",
		ZeroATrigger:  "first-keepalive",
		ZeroAOrder:    "after-status",
	}

	srv.handleEncryptedFrame(conn, "test", encryptedClientBodyForTest(t, &clientCrypto, 0x0a, 3, []byte{0x01, 0xf7}), state)
	if len(conn.writes) != 0 {
		t.Fatalf("0x0a with first-keepalive trigger wrote %d frames, want 0", len(conn.writes))
	}

	srv.handleEncryptedFrame(conn, "test", encryptedClientBodyForTest(t, &clientCrypto, 0xfa, 4, nil), state)
	if len(conn.writes) != 7 {
		t.Fatalf("first keepalive wrote %d frames, want status, generated response, and five pushes", len(conn.writes))
	}
	if state.pendingZeroAReplies != nil || state.pendingZeroAContext != 0 {
		t.Fatalf("pending 0x0a response not cleared: context=%d replies=%v", state.pendingZeroAContext, state.pendingZeroAReplies)
	}

	got := decodeServerMessagesForTest(t, serverKey, serverNonce, conn.writes)
	wantIDs := []uint16{0xfb, 0x0b, 0x1b, 0x09, 0x7b, 0x12d, 0x14}
	wantContexts := []uint32{4, 3, 1, 2, 3, 4, 5}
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

func TestPostGeneratedAckPushTrigger(t *testing.T) {
	state := &bapConnState{
		crypto:      newSessionCrypto(),
		cryptoReady: true,
	}
	serverKey := append([]byte(nil), state.crypto.key...)
	serverNonce := append([]byte(nil), state.crypto.txNonce...)
	clientCrypto := newSessionCrypto()
	conn := &recordingConn{}
	srv := &Server{
		PushMode:    "direct-bootstrap-valid-14-zero",
		PushTrigger: "post-generated-ack",
		PushCadence: "burst",
	}

	srv.handleEncryptedFrame(conn, "test", encryptedClientBodyForTest(t, &clientCrypto, 0x0c, 5, []byte{0x04, 0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x00}), state)
	if len(conn.writes) != 6 {
		t.Fatalf("0x0c wrote %d frames, want status plus five pushes", len(conn.writes))
	}

	srv.handleEncryptedFrame(conn, "test", encryptedClientBodyForTest(t, &clientCrypto, 0xfa, 6, nil), state)
	if len(conn.writes) != 7 {
		t.Fatalf("keepalive after post-generated-ack push wrote total %d frames, want one more status only", len(conn.writes))
	}

	got := decodeServerMessagesForTest(t, serverKey, serverNonce, conn.writes)
	wantIDs := []uint16{0x0d, 0x1b, 0x09, 0x7b, 0x12d, 0x14, 0xfb}
	wantContexts := []uint32{5, 1, 2, 3, 4, 5, 6}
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

func TestPostGeneratedAckAndStage20PushTriggersRepeatBurst(t *testing.T) {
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
		PushTrigger:   "post-generated-ack,post-stage20-generated-3",
		PushCadence:   "repeat-burst",
		ZeroAResponse: "id0b-statusc8-token1f7-msg0-handle1-header3ffffff-sentinel-term",
	}

	srv.handleEncryptedFrame(conn, "test", encryptedClientBodyForTest(t, &clientCrypto, 0x0c, 5, []byte{0x04, 0x00, 0x00, 0x00, 0x01}), state)
	if len(conn.writes) != 6 {
		t.Fatalf("0x0c wrote %d frames, want status plus first push burst", len(conn.writes))
	}

	stage20Payload := append([]byte{0x02, 0xbd, 0xe0}, bytes.Repeat([]byte{0x80}, 0x100)...)
	for i := range 3 {
		srv.handleEncryptedFrame(conn, "test", encryptedClientBodyForTest(t, &clientCrypto, 0x0a, uint32(10+i), stage20Payload), state)
	}
	if len(conn.writes) != 14 {
		t.Fatalf("three stage20 0x0a requests wrote total %d frames, want first burst, three responses, and second burst", len(conn.writes))
	}
	if state.stage20ZeroARequests != 3 {
		t.Fatalf("stage20 request count = %d, want 3", state.stage20ZeroARequests)
	}
	if len(state.sentPushes) != 10 {
		t.Fatalf("sent pushes = %d, want two five-push bursts", len(state.sentPushes))
	}

	got := decodeServerMessagesForTest(t, serverKey, serverNonce, conn.writes)
	wantIDs := []uint16{0x0d, 0x1b, 0x09, 0x7b, 0x12d, 0x14, 0x0b, 0x0b, 0x0b, 0x1b, 0x09, 0x7b, 0x12d, 0x14}
	wantContexts := []uint32{5, 1, 2, 3, 4, 5, 10, 11, 12, 6, 7, 8, 9, 10}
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

func TestSplitStage20Field3PushModeSendsFollowupByTrigger(t *testing.T) {
	state := &bapConnState{
		crypto:      newSessionCrypto(),
		cryptoReady: true,
	}
	conn := &recordingConn{}
	srv := &Server{
		PushMode:    splitStage20Field3PushMode,
		PushTrigger: "post-generated-ack,post-stage20-generated-1",
		PushCadence: "burst",
	}

	minBootstrap := type4Class0MinBootstrapPushes(compactNinePayload(1, 0))
	followup := type4Class0Field3Stage20RequestFollowupPushes()
	combined, err := buildPushes(splitStage20Field3PushMode, "")
	if err != nil {
		t.Fatalf("%s build failed: %v", splitStage20Field3PushMode, err)
	}
	if len(combined) != len(minBootstrap)+len(followup) {
		t.Fatalf("%s combined push count = %d, want %d", splitStage20Field3PushMode, len(combined), len(minBootstrap)+len(followup))
	}
	if !bytes.Equal(combined[len(combined)-1].payload, followup[0].payload) {
		t.Fatalf("%s final push is not the stage20 follow-up payload", splitStage20Field3PushMode)
	}

	srv.maybeSendPush(conn, "test", state, 0x0c, 0)
	if len(state.sentPushes) != len(minBootstrap) {
		t.Fatalf("post-generated-ack sent %d pushes, want %d", len(state.sentPushes), len(minBootstrap))
	}
	for i := range minBootstrap {
		if state.sentPushes[i].bapID != minBootstrap[i].bapID || !bytes.Equal(state.sentPushes[i].payload, minBootstrap[i].payload) {
			t.Fatalf("bootstrap push %d does not match minimal bootstrap plan", i)
		}
	}

	srv.maybeSendPush(conn, "test", state, 0x0a, 0)
	if len(state.sentPushes) != len(minBootstrap) {
		t.Fatalf("non-stage20 generated request sent follow-up pushes")
	}

	srv.maybeSendPush(conn, "test", state, 0x0a, 1)
	if len(state.sentPushes) != len(minBootstrap)+len(followup) {
		t.Fatalf("stage20 generated request sent %d pushes total, want %d", len(state.sentPushes), len(minBootstrap)+len(followup))
	}
	gotFollowup := state.sentPushes[len(state.sentPushes)-1]
	if gotFollowup.bapID != followup[0].bapID || !bytes.Equal(gotFollowup.payload, followup[0].payload) {
		t.Fatalf("stage20 follow-up push does not match field3 request payload")
	}

	srv.maybeSendPush(conn, "test", state, 0x0a, 2)
	if len(state.sentPushes) != len(minBootstrap)+len(followup) {
		t.Fatalf("repeated stage20 generated request resent follow-up pushes")
	}
	if len(conn.writes) != len(state.sentPushes) {
		t.Fatalf("writes = %d, sent pushes = %d", len(conn.writes), len(state.sentPushes))
	}
}

func TestSplitStage20Field3SiblingValuesPushModeSendsFollowupByTrigger(t *testing.T) {
	state := &bapConnState{
		crypto:      newSessionCrypto(),
		cryptoReady: true,
	}
	conn := &recordingConn{}
	srv := &Server{
		PushMode:    splitStage20Field3SiblingValuesPushMode,
		PushTrigger: "post-generated-ack,post-stage20-generated-1",
		PushCadence: "burst",
	}

	minBootstrap := type4Class0MinBootstrapPushes(compactNinePayload(1, 0))
	followup := type4Class0Field3Stage20RequestSiblingValuesFollowupPushes()
	combined, err := buildPushes(splitStage20Field3SiblingValuesPushMode, "")
	if err != nil {
		t.Fatalf("%s build failed: %v", splitStage20Field3SiblingValuesPushMode, err)
	}
	if len(combined) != len(minBootstrap)+len(followup) {
		t.Fatalf("%s combined push count = %d, want %d", splitStage20Field3SiblingValuesPushMode, len(combined), len(minBootstrap)+len(followup))
	}
	if !bytes.Equal(combined[len(combined)-1].payload, followup[0].payload) {
		t.Fatalf("%s final push is not the stage20 sibling-values follow-up payload", splitStage20Field3SiblingValuesPushMode)
	}

	srv.maybeSendPush(conn, "test", state, 0x0c, 0)
	if len(state.sentPushes) != len(minBootstrap) {
		t.Fatalf("post-generated-ack sent %d pushes, want %d", len(state.sentPushes), len(minBootstrap))
	}
	for i := range minBootstrap {
		if state.sentPushes[i].bapID != minBootstrap[i].bapID || !bytes.Equal(state.sentPushes[i].payload, minBootstrap[i].payload) {
			t.Fatalf("bootstrap push %d does not match minimal bootstrap plan", i)
		}
	}

	srv.maybeSendPush(conn, "test", state, 0x0a, 0)
	if len(state.sentPushes) != len(minBootstrap) {
		t.Fatalf("non-stage20 generated request sent follow-up pushes")
	}

	srv.maybeSendPush(conn, "test", state, 0x0a, 1)
	if len(state.sentPushes) != len(minBootstrap)+len(followup) {
		t.Fatalf("stage20 generated request sent %d pushes total, want %d", len(state.sentPushes), len(minBootstrap)+len(followup))
	}
	gotFollowup := state.sentPushes[len(state.sentPushes)-1]
	if gotFollowup.bapID != followup[0].bapID || !bytes.Equal(gotFollowup.payload, followup[0].payload) {
		t.Fatalf("stage20 follow-up push does not match field3 request+sibling-values payload")
	}

	srv.maybeSendPush(conn, "test", state, 0x0a, 2)
	if len(state.sentPushes) != len(minBootstrap)+len(followup) {
		t.Fatalf("repeated stage20 generated request resent follow-up pushes")
	}
	if len(conn.writes) != len(state.sentPushes) {
		t.Fatalf("writes = %d, sent pushes = %d", len(conn.writes), len(state.sentPushes))
	}
}

func TestSplitStage20AdditionalField3PushModesSendFollowupByTrigger(t *testing.T) {
	tests := []struct {
		mode         string
		followup     []appPush
		followupName string
	}{
		{
			mode:         splitStage20Field3SiblingPushMode,
			followup:     type4Class0Field3Stage20RequestSiblingFollowupPushes(),
			followupName: "field3 request+sibling",
		},
		{
			mode:         splitStage20Field3SiblingOnlyPushMode,
			followup:     type4Class0Field3SiblingFollowupPushes(),
			followupName: "field3 sibling-only",
		},
	}

	for _, tc := range tests {
		t.Run(tc.mode, func(t *testing.T) {
			state := &bapConnState{
				crypto:      newSessionCrypto(),
				cryptoReady: true,
			}
			conn := &recordingConn{}
			srv := &Server{
				PushMode:    tc.mode,
				PushTrigger: "post-generated-ack,post-stage20-generated-1",
				PushCadence: "burst",
			}

			minBootstrap := type4Class0MinBootstrapPushes(compactNinePayload(1, 0))
			combined, err := buildPushes(tc.mode, "")
			if err != nil {
				t.Fatalf("%s build failed: %v", tc.mode, err)
			}
			if len(combined) != len(minBootstrap)+len(tc.followup) {
				t.Fatalf("%s combined push count = %d, want %d", tc.mode, len(combined), len(minBootstrap)+len(tc.followup))
			}
			if !bytes.Equal(combined[len(combined)-1].payload, tc.followup[0].payload) {
				t.Fatalf("%s final push is not the %s follow-up payload", tc.mode, tc.followupName)
			}

			srv.maybeSendPush(conn, "test", state, 0x0c, 0)
			if len(state.sentPushes) != len(minBootstrap) {
				t.Fatalf("post-generated-ack sent %d pushes, want %d", len(state.sentPushes), len(minBootstrap))
			}
			for i := range minBootstrap {
				if state.sentPushes[i].bapID != minBootstrap[i].bapID || !bytes.Equal(state.sentPushes[i].payload, minBootstrap[i].payload) {
					t.Fatalf("bootstrap push %d does not match minimal bootstrap plan", i)
				}
			}

			srv.maybeSendPush(conn, "test", state, 0x0a, 0)
			if len(state.sentPushes) != len(minBootstrap) {
				t.Fatalf("non-stage20 generated request sent follow-up pushes")
			}

			srv.maybeSendPush(conn, "test", state, 0x0a, 1)
			if len(state.sentPushes) != len(minBootstrap)+len(tc.followup) {
				t.Fatalf("stage20 generated request sent %d pushes total, want %d", len(state.sentPushes), len(minBootstrap)+len(tc.followup))
			}
			gotFollowup := state.sentPushes[len(state.sentPushes)-1]
			if gotFollowup.bapID != tc.followup[0].bapID || !bytes.Equal(gotFollowup.payload, tc.followup[0].payload) {
				t.Fatalf("stage20 follow-up push does not match %s payload", tc.followupName)
			}

			srv.maybeSendPush(conn, "test", state, 0x0a, 2)
			if len(state.sentPushes) != len(minBootstrap)+len(tc.followup) {
				t.Fatalf("repeated stage20 generated request resent follow-up pushes")
			}
			if len(conn.writes) != len(state.sentPushes) {
				t.Fatalf("writes = %d, sent pushes = %d", len(conn.writes), len(state.sentPushes))
			}
		})
	}
}

func TestSplitStage20Key9PushModesSendFollowupByTrigger(t *testing.T) {
	tests := []struct {
		mode     string
		followup []appPush
	}{
		{
			mode:     splitStage20Key9PushMode,
			followup: type4Class0Key9FollowupPushes(),
		},
		{
			mode:     splitStage20BodyKey9PushMode,
			followup: type4Class0BodyKey9FollowupPushes(),
		},
		{
			mode:     splitStage20Key603bPushMode,
			followup: type4Class0Key603bFollowupPushes(),
		},
		{
			mode:     splitStage20Key6c81dc24PushMode,
			followup: type4Class0Key6c81dc24FollowupPushes(),
		},
		{
			mode:     splitStage20RouteBits4C4EPushMode,
			followup: type4Class0RouteBits4C4EFollowupPushes(),
		},
		{
			mode:     splitStage20RouteBits4E4CPushMode,
			followup: type4Class0RouteBits4E4CFollowupPushes(),
		},
		{
			mode:     splitStage20RouteBits4D4FPushMode,
			followup: type4Class0RouteBits4D4FFollowupPushes(),
		},
	}

	for _, tc := range tests {
		t.Run(tc.mode, func(t *testing.T) {
			switch tc.mode {
			case splitStage20Key9PushMode:
				if got := binary.BigEndian.Uint64(tc.followup[0].payload[8:16]); got != type4Row34DescriptorKey {
					t.Fatalf("%s parent key = %#x, want %#x", tc.mode, got, uint64(type4Row34DescriptorKey))
				}
				childPayload := tc.followup[1].payload
				if got := binary.BigEndian.Uint64(childPayload[8:16]); got != type4Row34DescriptorKey {
					t.Fatalf("%s child parent key = %#x, want %#x", tc.mode, got, uint64(type4Row34DescriptorKey))
				}
				if got := binary.BigEndian.Uint64(childPayload[29:37]); got != type4Row34DescriptorKey {
					t.Fatalf("%s child key = %#x, want %#x", tc.mode, got, uint64(type4Row34DescriptorKey))
				}
				if got := testMSBUint(childPayload[41:], 1, 64); got != type4Row34DescriptorKey {
					t.Fatalf("%s body key = %#x, want %#x", tc.mode, got, uint64(type4Row34DescriptorKey))
				}
			case splitStage20BodyKey9PushMode:
				childPayload := tc.followup[0].payload
				if got := binary.BigEndian.Uint64(childPayload[8:16]); got != type4ParentDescriptorKey {
					t.Fatalf("%s child parent key = %#x, want %#x", tc.mode, got, uint64(type4ParentDescriptorKey))
				}
				if got := binary.BigEndian.Uint64(childPayload[29:37]); got != type4ParentDescriptorKey {
					t.Fatalf("%s child key = %#x, want %#x", tc.mode, got, uint64(type4ParentDescriptorKey))
				}
				if got := testMSBUint(childPayload[41:], 1, 64); got != type4Row34DescriptorKey {
					t.Fatalf("%s body key = %#x, want %#x", tc.mode, got, uint64(type4Row34DescriptorKey))
				}
			case splitStage20Key603bPushMode:
				if got := binary.BigEndian.Uint64(tc.followup[0].payload[8:16]); got != type4OwnerRouteDescriptorKey {
					t.Fatalf("%s parent key = %#x, want %#x", tc.mode, got, uint64(type4OwnerRouteDescriptorKey))
				}
				childPayload := tc.followup[1].payload
				if got := binary.BigEndian.Uint64(childPayload[8:16]); got != type4OwnerRouteDescriptorKey {
					t.Fatalf("%s child parent key = %#x, want %#x", tc.mode, got, uint64(type4OwnerRouteDescriptorKey))
				}
				if got := binary.BigEndian.Uint64(childPayload[29:37]); got != type4OwnerRouteDescriptorKey {
					t.Fatalf("%s child key = %#x, want %#x", tc.mode, got, uint64(type4OwnerRouteDescriptorKey))
				}
				if got := testMSBUint(childPayload[41:], 1, 64); got != type4OwnerRouteDescriptorKey {
					t.Fatalf("%s body key = %#x, want %#x", tc.mode, got, uint64(type4OwnerRouteDescriptorKey))
				}
			case splitStage20Key6c81dc24PushMode:
				if got := binary.BigEndian.Uint64(tc.followup[0].payload[8:16]); got != type4Stage20BindingDescriptorKey {
					t.Fatalf("%s parent key = %#x, want %#x", tc.mode, got, uint64(type4Stage20BindingDescriptorKey))
				}
				childPayload := tc.followup[1].payload
				if got := binary.BigEndian.Uint64(childPayload[8:16]); got != type4Stage20BindingDescriptorKey {
					t.Fatalf("%s child parent key = %#x, want %#x", tc.mode, got, uint64(type4Stage20BindingDescriptorKey))
				}
				if got := binary.BigEndian.Uint64(childPayload[29:37]); got != type4Stage20BindingDescriptorKey {
					t.Fatalf("%s child key = %#x, want %#x", tc.mode, got, uint64(type4Stage20BindingDescriptorKey))
				}
				if got := testMSBUint(childPayload[41:], 1, 64); got != type4Stage20BindingDescriptorKey {
					t.Fatalf("%s body key = %#x, want %#x", tc.mode, got, uint64(type4Stage20BindingDescriptorKey))
				}
			case splitStage20RouteBits4C4EPushMode, splitStage20RouteBits4E4CPushMode, splitStage20RouteBits4D4FPushMode:
				wantKeys := []uint64{type4RouteBit4DDescriptorKey, type4RouteBit4FDescriptorKey}
				if tc.mode == splitStage20RouteBits4C4EPushMode {
					wantKeys = []uint64{type4RouteBit4CDescriptorKey, type4RouteBit4EDescriptorKey}
				} else if tc.mode == splitStage20RouteBits4E4CPushMode {
					wantKeys = []uint64{type4RouteBit4EDescriptorKey, type4RouteBit4CDescriptorKey}
				}
				for i, wantKey := range wantKeys {
					parentPayload := tc.followup[i*2].payload
					if got := binary.BigEndian.Uint64(parentPayload[8:16]); got != wantKey {
						t.Fatalf("%s parent key %d = %#x, want %#x", tc.mode, i, got, wantKey)
					}
					childPayload := tc.followup[i*2+1].payload
					if got := binary.BigEndian.Uint64(childPayload[8:16]); got != wantKey {
						t.Fatalf("%s child parent key %d = %#x, want %#x", tc.mode, i, got, wantKey)
					}
					if got := binary.BigEndian.Uint64(childPayload[29:37]); got != wantKey {
						t.Fatalf("%s child key %d = %#x, want %#x", tc.mode, i, got, wantKey)
					}
					if got := testMSBUint(childPayload[41:], 1, 64); got != wantKey {
						t.Fatalf("%s body key %d = %#x, want %#x", tc.mode, i, got, wantKey)
					}
				}
			}

			state := &bapConnState{
				crypto:      newSessionCrypto(),
				cryptoReady: true,
			}
			conn := &recordingConn{}
			srv := &Server{
				PushMode:    tc.mode,
				PushTrigger: "post-generated-ack,post-stage20-generated-1",
				PushCadence: "burst",
			}

			minBootstrap := type4Class0MinBootstrapPushes(compactNinePayload(1, 0))
			combined, err := buildPushes(tc.mode, "")
			if err != nil {
				t.Fatalf("%s build failed: %v", tc.mode, err)
			}
			if len(combined) != len(minBootstrap)+len(tc.followup) {
				t.Fatalf("%s combined push count = %d, want %d", tc.mode, len(combined), len(minBootstrap)+len(tc.followup))
			}
			for i := range tc.followup {
				got := combined[len(minBootstrap)+i]
				if got.bapID != tc.followup[i].bapID || !bytes.Equal(got.payload, tc.followup[i].payload) {
					t.Fatalf("%s combined follow-up %d does not match expected delayed key payload", tc.mode, i)
				}
			}

			srv.maybeSendPush(conn, "test", state, 0x0c, 0)
			if len(state.sentPushes) != len(minBootstrap) {
				t.Fatalf("post-generated-ack sent %d pushes, want %d", len(state.sentPushes), len(minBootstrap))
			}

			srv.maybeSendPush(conn, "test", state, 0x0a, 0)
			if len(state.sentPushes) != len(minBootstrap) {
				t.Fatalf("non-stage20 generated request sent follow-up pushes")
			}

			srv.maybeSendPush(conn, "test", state, 0x0a, 1)
			if len(state.sentPushes) != len(minBootstrap)+len(tc.followup) {
				t.Fatalf("stage20 generated request sent %d pushes total, want %d", len(state.sentPushes), len(minBootstrap)+len(tc.followup))
			}
			for i := range tc.followup {
				got := state.sentPushes[len(minBootstrap)+i]
				if got.bapID != tc.followup[i].bapID || !bytes.Equal(got.payload, tc.followup[i].payload) {
					t.Fatalf("stage20 key follow-up push %d does not match expected payload", i)
				}
			}

			srv.maybeSendPush(conn, "test", state, 0x0a, 2)
			if len(state.sentPushes) != len(minBootstrap)+len(tc.followup) {
				t.Fatalf("repeated stage20 generated request resent follow-up pushes")
			}
			if len(conn.writes) != len(state.sentPushes) {
				t.Fatalf("writes = %d, sent pushes = %d", len(conn.writes), len(state.sentPushes))
			}
		})
	}
}

func TestSplitStage20ParameterizedKeyPushModeSendsFollowupByTrigger(t *testing.T) {
	const key = uint64(0x00000000cc635276)
	mode := splitStage20ParamKeyPrefix + "0xcc635276" + splitStage20ParamKeySuffix
	followup := type4Class0RouteKeyFollowupPushes(key)

	combined, err := buildPushes(mode, "")
	if err != nil {
		t.Fatalf("%s build failed: %v", mode, err)
	}
	minBootstrap := type4Class0MinBootstrapPushes(compactNinePayload(1, 0))
	if len(combined) != len(minBootstrap)+len(followup) {
		t.Fatalf("%s combined push count = %d, want %d", mode, len(combined), len(minBootstrap)+len(followup))
	}
	for i := range followup {
		got := combined[len(minBootstrap)+i]
		if got.bapID != followup[i].bapID || !bytes.Equal(got.payload, followup[i].payload) {
			t.Fatalf("%s combined follow-up %d does not match parameterized key payload", mode, i)
		}
	}
	if got := binary.BigEndian.Uint64(followup[0].payload[8:16]); got != key {
		t.Fatalf("%s parent key = %#x, want %#x", mode, got, key)
	}
	childPayload := followup[1].payload
	if got := binary.BigEndian.Uint64(childPayload[8:16]); got != key {
		t.Fatalf("%s child parent key = %#x, want %#x", mode, got, key)
	}
	if got := binary.BigEndian.Uint64(childPayload[29:37]); got != key {
		t.Fatalf("%s child key = %#x, want %#x", mode, got, key)
	}
	if got := testMSBUint(childPayload[41:], 1, 64); got != key {
		t.Fatalf("%s body key = %#x, want %#x", mode, got, key)
	}

	state := &bapConnState{
		crypto:      newSessionCrypto(),
		cryptoReady: true,
	}
	conn := &recordingConn{}
	srv := &Server{
		PushMode:    mode,
		PushTrigger: "post-generated-ack,post-stage20-generated-1",
		PushCadence: "burst",
	}

	srv.maybeSendPush(conn, "test", state, 0x0c, 0)
	if len(state.sentPushes) != len(minBootstrap) {
		t.Fatalf("post-generated-ack sent %d pushes, want %d", len(state.sentPushes), len(minBootstrap))
	}

	srv.maybeSendPush(conn, "test", state, 0x0a, 0)
	if len(state.sentPushes) != len(minBootstrap) {
		t.Fatalf("non-stage20 generated request sent follow-up pushes")
	}

	srv.maybeSendPush(conn, "test", state, 0x0a, 1)
	if len(state.sentPushes) != len(minBootstrap)+len(followup) {
		t.Fatalf("stage20 generated request sent %d pushes total, want %d", len(state.sentPushes), len(minBootstrap)+len(followup))
	}
	for i := range followup {
		got := state.sentPushes[len(minBootstrap)+i]
		if got.bapID != followup[i].bapID || !bytes.Equal(got.payload, followup[i].payload) {
			t.Fatalf("stage20 parameterized-key follow-up push %d does not match expected payload", i)
		}
	}

	srv.maybeSendPush(conn, "test", state, 0x0a, 2)
	if len(state.sentPushes) != len(minBootstrap)+len(followup) {
		t.Fatalf("repeated stage20 generated request resent follow-up pushes")
	}

	for _, badMode := range []string{
		splitStage20ParamKeyPrefix + splitStage20ParamKeySuffix,
		splitStage20ParamKeyPrefix + "not-hex" + splitStage20ParamKeySuffix,
		splitStage20ParamKeyPrefix + "cc635276",
	} {
		if _, err := buildPushes(badMode, ""); err == nil {
			t.Fatalf("invalid parameterized Stage20 key mode %q built successfully, want error", badMode)
		}
		if isSplitStage20PushMode(badMode) {
			t.Fatalf("invalid parameterized Stage20 key mode %q was treated as a split mode", badMode)
		}
	}
}

func TestSplitStage20ParameterizedKeyField3Stage20PushModeSendsFollowupByTrigger(t *testing.T) {
	const key = uint64(0x00000000cc635276)
	mode := splitStage20ParamKeyPrefix + "cc635276" + splitStage20ParamKeyField3Stage20Suffix
	followup := type4Class0RouteKeyField3Stage20FollowupPushes(key)

	combined, err := buildPushes(mode, "")
	if err != nil {
		t.Fatalf("%s build failed: %v", mode, err)
	}
	minBootstrap := type4Class0MinBootstrapPushes(compactNinePayload(1, 0))
	if len(combined) != len(minBootstrap)+len(followup) {
		t.Fatalf("%s combined push count = %d, want %d", mode, len(combined), len(minBootstrap)+len(followup))
	}
	for i := range followup {
		got := combined[len(minBootstrap)+i]
		if got.bapID != followup[i].bapID || !bytes.Equal(got.payload, followup[i].payload) {
			t.Fatalf("%s combined follow-up %d does not match parameterized field3 payload", mode, i)
		}
	}

	if got := binary.BigEndian.Uint64(followup[0].payload[8:16]); got != key {
		t.Fatalf("%s parent key = %#x, want %#x", mode, got, key)
	}
	childPayload := followup[1].payload
	if got := binary.BigEndian.Uint64(childPayload[8:16]); got != key {
		t.Fatalf("%s child parent key = %#x, want %#x", mode, got, key)
	}
	if got := binary.BigEndian.Uint64(childPayload[29:37]); got != key {
		t.Fatalf("%s child key = %#x, want %#x", mode, got, key)
	}
	wantBody := type4Class0BodyForKey(key, type4Class0BodyOptions{field3Stage20ReqSiblingValues01705Both: true})
	if !bytes.Equal(childPayload[41:], wantBody) {
		t.Fatalf("%s child body does not match keyed field3 Stage20 body", mode)
	}
	if got := testMSBUint(childPayload[41:], 1, 64); got != key {
		t.Fatalf("%s body key = %#x, want %#x", mode, got, key)
	}

	stage20Pushes, planName, handled := triggerSpecificPushes(mode, "post-stage20-generated-1")
	if !handled {
		t.Fatalf("%s trigger was not handled", mode)
	}
	if planName != "stage20-param-key-field3-stage20-followup" {
		t.Fatalf("%s plan name = %q, want field3 follow-up", mode, planName)
	}
	if len(stage20Pushes) != len(followup) {
		t.Fatalf("%s trigger push count = %d, want %d", mode, len(stage20Pushes), len(followup))
	}
	for i := range followup {
		if stage20Pushes[i].bapID != followup[i].bapID || !bytes.Equal(stage20Pushes[i].payload, followup[i].payload) {
			t.Fatalf("%s trigger follow-up push %d does not match expected payload", mode, i)
		}
	}
	if !isSplitStage20PushMode(mode) {
		t.Fatalf("%s is not treated as a split Stage20 mode", mode)
	}

	for _, badMode := range []string{
		splitStage20ParamKeyPrefix + splitStage20ParamKeyField3Stage20Suffix,
		splitStage20ParamKeyPrefix + "not-hex" + splitStage20ParamKeyField3Stage20Suffix,
	} {
		if _, err := buildPushes(badMode, ""); err == nil {
			t.Fatalf("invalid parameterized Stage20 field3 key mode %q built successfully, want error", badMode)
		}
		if isSplitStage20PushMode(badMode) {
			t.Fatalf("invalid parameterized Stage20 field3 key mode %q was treated as a split mode", badMode)
		}
	}
}

func TestSplitStage20ParameterizedKeysField3Stage20PushModeSendsFollowupByTrigger(t *testing.T) {
	keys := []uint64{0x00000000cc635276, 0x00000000efcc9d19}
	mode := splitStage20ParamKeysPrefix + "0xcc635276,efcc9d19" + splitStage20ParamKeyField3Stage20Suffix
	var followup []appPush
	for _, key := range keys {
		followup = append(followup, type4Class0RouteKeyField3Stage20FollowupPushes(key)...)
	}

	combined, err := buildPushes(mode, "")
	if err != nil {
		t.Fatalf("%s build failed: %v", mode, err)
	}
	minBootstrap := type4Class0MinBootstrapPushes(compactNinePayload(1, 0))
	if len(combined) != len(minBootstrap)+len(followup) {
		t.Fatalf("%s combined push count = %d, want %d", mode, len(combined), len(minBootstrap)+len(followup))
	}
	for i := range followup {
		got := combined[len(minBootstrap)+i]
		if got.bapID != followup[i].bapID || !bytes.Equal(got.payload, followup[i].payload) {
			t.Fatalf("%s combined follow-up %d does not match parameterized keys payload", mode, i)
		}
	}

	for i, key := range keys {
		parentPayload := followup[i*2].payload
		childPayload := followup[i*2+1].payload
		if got := binary.BigEndian.Uint64(parentPayload[8:16]); got != key {
			t.Fatalf("%s parent key %d = %#x, want %#x", mode, i, got, key)
		}
		if got := binary.BigEndian.Uint64(childPayload[8:16]); got != key {
			t.Fatalf("%s child parent key %d = %#x, want %#x", mode, i, got, key)
		}
		if got := binary.BigEndian.Uint64(childPayload[29:37]); got != key {
			t.Fatalf("%s child key %d = %#x, want %#x", mode, i, got, key)
		}
		if got := testMSBUint(childPayload[41:], 1, 64); got != key {
			t.Fatalf("%s body key %d = %#x, want %#x", mode, i, got, key)
		}
	}

	stage20Pushes, planName, handled := triggerSpecificPushes(mode, "post-stage20-generated-1")
	if !handled {
		t.Fatalf("%s trigger was not handled", mode)
	}
	if planName != "stage20-param-keys-field3-stage20-followup" {
		t.Fatalf("%s plan name = %q, want keys field3 follow-up", mode, planName)
	}
	if len(stage20Pushes) != len(followup) {
		t.Fatalf("%s trigger push count = %d, want %d", mode, len(stage20Pushes), len(followup))
	}
	for i := range followup {
		if stage20Pushes[i].bapID != followup[i].bapID || !bytes.Equal(stage20Pushes[i].payload, followup[i].payload) {
			t.Fatalf("%s trigger follow-up push %d does not match expected payload", mode, i)
		}
	}
	if !isSplitStage20PushMode(mode) {
		t.Fatalf("%s is not treated as a split Stage20 mode", mode)
	}

	for _, badMode := range []string{
		splitStage20ParamKeysPrefix + splitStage20ParamKeyField3Stage20Suffix,
		splitStage20ParamKeysPrefix + "cc635276" + splitStage20ParamKeyField3Stage20Suffix,
		splitStage20ParamKeysPrefix + "cc635276," + splitStage20ParamKeyField3Stage20Suffix,
		splitStage20ParamKeysPrefix + "cc635276,not-hex" + splitStage20ParamKeyField3Stage20Suffix,
		splitStage20ParamKeysPrefix + "cc635276,efcc9d19",
	} {
		if _, err := buildPushes(badMode, ""); err == nil {
			t.Fatalf("invalid parameterized Stage20 field3 keys mode %q built successfully, want error", badMode)
		}
		if isSplitStage20PushMode(badMode) {
			t.Fatalf("invalid parameterized Stage20 field3 keys mode %q was treated as a split mode", badMode)
		}
	}
}

func TestSplitStage20RouteBranchKeysPushModeSendsPackageDerivedFollowupByTrigger(t *testing.T) {
	mode := splitStage20RouteBranchKeysPushMode
	followup := splitStage20RouteBranchKeysFollowupPushes()

	seenKeys := make(map[uint64]bool, len(splitStage20RouteBranchKeys))
	for _, key := range splitStage20RouteBranchKeys {
		if key == 0 {
			t.Fatal("route branch key set contains zero key")
		}
		if seenKeys[key] {
			t.Fatalf("route branch key set contains duplicate key %#x", key)
		}
		seenKeys[key] = true
	}
	if len(splitStage20RouteBranchKeys) < 4 {
		t.Fatalf("route branch key set contains %d keys, want package-derived branch coverage", len(splitStage20RouteBranchKeys))
	}

	combined, err := buildPushes(mode, "")
	if err != nil {
		t.Fatalf("%s build failed: %v", mode, err)
	}
	minBootstrap := type4Class0MinBootstrapPushes(compactNinePayload(1, 0))
	if len(combined) != len(minBootstrap)+len(followup) {
		t.Fatalf("%s combined push count = %d, want %d", mode, len(combined), len(minBootstrap)+len(followup))
	}
	for i := range followup {
		got := combined[len(minBootstrap)+i]
		if got.bapID != followup[i].bapID || !bytes.Equal(got.payload, followup[i].payload) {
			t.Fatalf("%s combined follow-up %d does not match route-branch payload", mode, i)
		}
	}

	for i, key := range splitStage20RouteBranchKeys {
		parentPayload := followup[i*2].payload
		childPayload := followup[i*2+1].payload
		if got := binary.BigEndian.Uint64(parentPayload[8:16]); got != key {
			t.Fatalf("%s parent key %d = %#x, want %#x", mode, i, got, key)
		}
		if got := binary.BigEndian.Uint64(childPayload[8:16]); got != key {
			t.Fatalf("%s child parent key %d = %#x, want %#x", mode, i, got, key)
		}
		if got := binary.BigEndian.Uint64(childPayload[29:37]); got != key {
			t.Fatalf("%s child key %d = %#x, want %#x", mode, i, got, key)
		}
		wantBody := type4Class0BodyForKey(key, type4Class0BodyOptions{field3Stage20ReqSiblingValues01705Both: true})
		if !bytes.Equal(childPayload[41:], wantBody) {
			t.Fatalf("%s child body %d does not match keyed field3 Stage20 body", mode, i)
		}
	}

	stage20Pushes, planName, handled := triggerSpecificPushes(mode, "post-stage20-generated-1")
	if !handled {
		t.Fatalf("%s trigger was not handled", mode)
	}
	if planName != "stage20-route-branch-keys-field3-followup" {
		t.Fatalf("%s plan name = %q, want route branch follow-up", mode, planName)
	}
	if len(stage20Pushes) != len(followup) {
		t.Fatalf("%s trigger push count = %d, want %d", mode, len(stage20Pushes), len(followup))
	}
	for i := range followup {
		if stage20Pushes[i].bapID != followup[i].bapID || !bytes.Equal(stage20Pushes[i].payload, followup[i].payload) {
			t.Fatalf("%s trigger follow-up push %d does not match expected payload", mode, i)
		}
	}
	if !isSplitStage20PushMode(mode) {
		t.Fatalf("%s is not treated as a split Stage20 mode", mode)
	}
}

func TestSplitStage20PackageRowKeysPushModeSendsPackageDerivedFollowupByTrigger(t *testing.T) {
	mode := splitStage20PackageRowKeysPushMode
	followup := splitStage20PackageRowKeysFollowupPushes()

	seenKeys := make(map[uint64]bool, len(splitStage20PackageRowKeys))
	for _, key := range splitStage20PackageRowKeys {
		if key == 0 {
			t.Fatal("package row key set contains zero key")
		}
		if seenKeys[key] {
			t.Fatalf("package row key set contains duplicate key %#x", key)
		}
		seenKeys[key] = true
	}
	if len(splitStage20PackageRowKeys) < len(splitStage20RouteBranchKeys) {
		t.Fatalf("package row key set contains %d keys, want at least route-branch coverage", len(splitStage20PackageRowKeys))
	}

	combined, err := buildPushes(mode, "")
	if err != nil {
		t.Fatalf("%s build failed: %v", mode, err)
	}
	minBootstrap := type4Class0MinBootstrapPushes(compactNinePayload(1, 0))
	if len(combined) != len(minBootstrap)+len(followup) {
		t.Fatalf("%s combined push count = %d, want %d", mode, len(combined), len(minBootstrap)+len(followup))
	}
	for i := range followup {
		got := combined[len(minBootstrap)+i]
		if got.bapID != followup[i].bapID || !bytes.Equal(got.payload, followup[i].payload) {
			t.Fatalf("%s combined follow-up %d does not match package-row payload", mode, i)
		}
	}

	for i, key := range splitStage20PackageRowKeys {
		parentPayload := followup[i*2].payload
		childPayload := followup[i*2+1].payload
		if got := binary.BigEndian.Uint64(parentPayload[8:16]); got != key {
			t.Fatalf("%s parent key %d = %#x, want %#x", mode, i, got, key)
		}
		if got := binary.BigEndian.Uint64(childPayload[8:16]); got != key {
			t.Fatalf("%s child parent key %d = %#x, want %#x", mode, i, got, key)
		}
		if got := binary.BigEndian.Uint64(childPayload[29:37]); got != key {
			t.Fatalf("%s child key %d = %#x, want %#x", mode, i, got, key)
		}
		wantBody := type4Class0BodyForKey(key, type4Class0BodyOptions{field3Stage20ReqSiblingValues01705Both: true})
		if !bytes.Equal(childPayload[41:], wantBody) {
			t.Fatalf("%s child body %d does not match keyed field3 Stage20 body", mode, i)
		}
	}

	stage20Pushes, planName, handled := triggerSpecificPushes(mode, "post-stage20-generated-1")
	if !handled {
		t.Fatalf("%s trigger was not handled", mode)
	}
	if planName != "stage20-package-row-keys-field3-followup" {
		t.Fatalf("%s plan name = %q, want package row follow-up", mode, planName)
	}
	if len(stage20Pushes) != len(followup) {
		t.Fatalf("%s trigger push count = %d, want %d", mode, len(stage20Pushes), len(followup))
	}
	for i := range followup {
		if stage20Pushes[i].bapID != followup[i].bapID || !bytes.Equal(stage20Pushes[i].payload, followup[i].payload) {
			t.Fatalf("%s trigger follow-up push %d does not match expected payload", mode, i)
		}
	}
	if !isSplitStage20PushMode(mode) {
		t.Fatalf("%s is not treated as a split Stage20 mode", mode)
	}
}

func TestSplitStage20RouteRow2DKeysPushModeSendsPackageDerivedFollowupByTrigger(t *testing.T) {
	mode := splitStage20RouteRow2DKeysPushMode
	followup := splitStage20RouteRow2DKeysFollowupPushes()

	seenKeys := make(map[uint64]bool, len(splitStage20RouteRow2DKeys))
	for _, key := range splitStage20RouteRow2DKeys {
		if key == 0 {
			t.Fatal("route row2d key set contains zero key")
		}
		if seenKeys[key] {
			t.Fatalf("route row2d key set contains duplicate key %#x", key)
		}
		seenKeys[key] = true
	}
	for _, key := range []uint64{0x19b23bff8e0b2203, 0x9bd5f6b74e1ee9af} {
		if !seenKeys[key] {
			t.Fatalf("route row2d key set does not contain expected internal-row key %#x", key)
		}
	}

	combined, err := buildPushes(mode, "")
	if err != nil {
		t.Fatalf("%s build failed: %v", mode, err)
	}
	minBootstrap := type4Class0MinBootstrapPushes(compactNinePayload(1, 0))
	if len(combined) != len(minBootstrap)+len(followup) {
		t.Fatalf("%s combined push count = %d, want %d", mode, len(combined), len(minBootstrap)+len(followup))
	}
	for i := range followup {
		got := combined[len(minBootstrap)+i]
		if got.bapID != followup[i].bapID || !bytes.Equal(got.payload, followup[i].payload) {
			t.Fatalf("%s combined follow-up %d does not match route-row2d payload", mode, i)
		}
	}

	for i, key := range splitStage20RouteRow2DKeys {
		parentPayload := followup[i*2].payload
		childPayload := followup[i*2+1].payload
		if got := binary.BigEndian.Uint64(parentPayload[8:16]); got != key {
			t.Fatalf("%s parent key %d = %#x, want %#x", mode, i, got, key)
		}
		if got := binary.BigEndian.Uint64(childPayload[8:16]); got != key {
			t.Fatalf("%s child parent key %d = %#x, want %#x", mode, i, got, key)
		}
		if got := binary.BigEndian.Uint64(childPayload[29:37]); got != key {
			t.Fatalf("%s child key %d = %#x, want %#x", mode, i, got, key)
		}
		wantBody := type4Class0BodyForKey(key, type4Class0BodyOptions{field3Stage20ReqSiblingValues01705Both: true})
		if !bytes.Equal(childPayload[41:], wantBody) {
			t.Fatalf("%s child body %d does not match keyed field3 Stage20 body", mode, i)
		}
	}

	stage20Pushes, planName, handled := triggerSpecificPushes(mode, "post-stage20-generated-1")
	if !handled {
		t.Fatalf("%s trigger was not handled", mode)
	}
	if planName != "stage20-route-row2d-keys-field3-followup" {
		t.Fatalf("%s plan name = %q, want route row2d follow-up", mode, planName)
	}
	if len(stage20Pushes) != len(followup) {
		t.Fatalf("%s trigger push count = %d, want %d", mode, len(stage20Pushes), len(followup))
	}
	for i := range followup {
		if stage20Pushes[i].bapID != followup[i].bapID || !bytes.Equal(stage20Pushes[i].payload, followup[i].payload) {
			t.Fatalf("%s trigger follow-up push %d does not match expected payload", mode, i)
		}
	}
	if !isSplitStage20PushMode(mode) {
		t.Fatalf("%s is not treated as a split Stage20 mode", mode)
	}
}

func TestSplitStage20RouteBits4C4ERouteRow2DKeysPushModeSendsCombinedFollowupByTrigger(t *testing.T) {
	mode := splitStage20RouteBits4C4ERouteRow2DKeysPushMode
	routeBits := type4Class0RouteBits4C4EFollowupPushes()
	rowKeys := splitStage20RouteRow2DKeysFollowupPushes()
	followup := append(append([]appPush{}, routeBits...), rowKeys...)

	combined, err := buildPushes(mode, "")
	if err != nil {
		t.Fatalf("%s build failed: %v", mode, err)
	}
	minBootstrap := type4Class0MinBootstrapPushes(compactNinePayload(1, 0))
	if len(combined) != len(minBootstrap)+len(followup) {
		t.Fatalf("%s combined push count = %d, want %d", mode, len(combined), len(minBootstrap)+len(followup))
	}
	for i := range followup {
		got := combined[len(minBootstrap)+i]
		if got.bapID != followup[i].bapID || !bytes.Equal(got.payload, followup[i].payload) {
			t.Fatalf("%s combined follow-up %d does not match expected payload", mode, i)
		}
	}

	for i, wantKey := range []uint64{type4RouteBit4CDescriptorKey, type4RouteBit4EDescriptorKey} {
		parentPayload := followup[i*2].payload
		childPayload := followup[i*2+1].payload
		if got := binary.BigEndian.Uint64(parentPayload[8:16]); got != wantKey {
			t.Fatalf("%s routebit parent key %d = %#x, want %#x", mode, i, got, wantKey)
		}
		if got := binary.BigEndian.Uint64(childPayload[29:37]); got != wantKey {
			t.Fatalf("%s routebit child key %d = %#x, want %#x", mode, i, got, wantKey)
		}
	}
	firstRowKeyPayload := followup[len(routeBits)+1].payload
	if got := binary.BigEndian.Uint64(firstRowKeyPayload[29:37]); got != splitStage20RouteRow2DKeys[0] {
		t.Fatalf("%s first route-row2d child key = %#x, want %#x", mode, got, splitStage20RouteRow2DKeys[0])
	}

	stage20Pushes, planName, handled := triggerSpecificPushes(mode, "post-stage20-generated-1")
	if !handled {
		t.Fatalf("%s trigger was not handled", mode)
	}
	if planName != "stage20-routebits4c4e-route-row2d-keys-field3-followup" {
		t.Fatalf("%s plan name = %q, want combined follow-up", mode, planName)
	}
	if len(stage20Pushes) != len(followup) {
		t.Fatalf("%s trigger push count = %d, want %d", mode, len(stage20Pushes), len(followup))
	}
	for i := range followup {
		if stage20Pushes[i].bapID != followup[i].bapID || !bytes.Equal(stage20Pushes[i].payload, followup[i].payload) {
			t.Fatalf("%s trigger follow-up push %d does not match expected payload", mode, i)
		}
	}
	if !isSplitStage20PushMode(mode) {
		t.Fatalf("%s is not treated as a split Stage20 mode", mode)
	}
}

func TestSplitStage20RouteBits4C4EPackageRowKeysPushModeSendsCombinedFollowupByTrigger(t *testing.T) {
	mode := splitStage20RouteBits4C4EPackageRowKeysPushMode
	routeBits := type4Class0RouteBits4C4EFollowupPushes()
	rowKeys := splitStage20PackageRowKeysFollowupPushes()
	followup := append(append([]appPush{}, routeBits...), rowKeys...)

	combined, err := buildPushes(mode, "")
	if err != nil {
		t.Fatalf("%s build failed: %v", mode, err)
	}
	minBootstrap := type4Class0MinBootstrapPushes(compactNinePayload(1, 0))
	if len(combined) != len(minBootstrap)+len(followup) {
		t.Fatalf("%s combined push count = %d, want %d", mode, len(combined), len(minBootstrap)+len(followup))
	}
	for i := range followup {
		got := combined[len(minBootstrap)+i]
		if got.bapID != followup[i].bapID || !bytes.Equal(got.payload, followup[i].payload) {
			t.Fatalf("%s combined follow-up %d does not match expected payload", mode, i)
		}
	}

	for i, wantKey := range []uint64{type4RouteBit4CDescriptorKey, type4RouteBit4EDescriptorKey} {
		parentPayload := followup[i*2].payload
		childPayload := followup[i*2+1].payload
		if got := binary.BigEndian.Uint64(parentPayload[8:16]); got != wantKey {
			t.Fatalf("%s routebit parent key %d = %#x, want %#x", mode, i, got, wantKey)
		}
		if got := binary.BigEndian.Uint64(childPayload[29:37]); got != wantKey {
			t.Fatalf("%s routebit child key %d = %#x, want %#x", mode, i, got, wantKey)
		}
	}
	firstRowKeyPayload := followup[len(routeBits)+1].payload
	if got := binary.BigEndian.Uint64(firstRowKeyPayload[29:37]); got != splitStage20PackageRowKeys[0] {
		t.Fatalf("%s first package-row child key = %#x, want %#x", mode, got, splitStage20PackageRowKeys[0])
	}
	if wantBody := type4Class0BodyForKey(splitStage20PackageRowKeys[0], type4Class0BodyOptions{field3Stage20ReqSiblingValues01705Both: true}); !bytes.Equal(firstRowKeyPayload[41:], wantBody) {
		t.Fatalf("%s first package-row child body does not match keyed field3 Stage20 body", mode)
	}

	stage20Pushes, planName, handled := triggerSpecificPushes(mode, "post-stage20-generated-1")
	if !handled {
		t.Fatalf("%s trigger was not handled", mode)
	}
	if planName != "stage20-routebits4c4e-package-row-keys-field3-followup" {
		t.Fatalf("%s plan name = %q, want combined package-row follow-up", mode, planName)
	}
	if len(stage20Pushes) != len(followup) {
		t.Fatalf("%s trigger push count = %d, want %d", mode, len(stage20Pushes), len(followup))
	}
	for i := range followup {
		if stage20Pushes[i].bapID != followup[i].bapID || !bytes.Equal(stage20Pushes[i].payload, followup[i].payload) {
			t.Fatalf("%s trigger follow-up push %d does not match expected payload", mode, i)
		}
	}
	if !isSplitStage20PushMode(mode) {
		t.Fatalf("%s is not treated as a split Stage20 mode", mode)
	}
}

func TestSplitStage20RouteBits4C4EPackageRowKeysRouteRow2DKeysMinPushModeSendsCombinedFollowupByTrigger(t *testing.T) {
	mode := splitStage20RouteBits4C4EPackageRowKeysRouteRow2DKeysMinPushMode
	routeBits := type4Class0RouteBits4C4EFollowupPushes()
	packageRows := splitStage20PackageRowKeysFollowupPushes()
	routeRows := splitStage20RouteRow2DKeysMinFollowupPushes()
	followup := append(append(append([]appPush{}, routeBits...), packageRows...), routeRows...)

	combined, err := buildPushes(mode, "")
	if err != nil {
		t.Fatalf("%s build failed: %v", mode, err)
	}
	minBootstrap := type4Class0MinBootstrapPushes(compactNinePayload(1, 0))
	if len(combined) != len(minBootstrap)+len(followup) {
		t.Fatalf("%s combined push count = %d, want %d", mode, len(combined), len(minBootstrap)+len(followup))
	}
	for i := range followup {
		got := combined[len(minBootstrap)+i]
		if got.bapID != followup[i].bapID || !bytes.Equal(got.payload, followup[i].payload) {
			t.Fatalf("%s combined follow-up %d does not match expected payload", mode, i)
		}
	}

	firstPackageRowPayload := followup[len(routeBits)+1].payload
	if got := binary.BigEndian.Uint64(firstPackageRowPayload[29:37]); got != splitStage20PackageRowKeys[0] {
		t.Fatalf("%s first package-row child key = %#x, want %#x", mode, got, splitStage20PackageRowKeys[0])
	}
	if wantBody := type4Class0BodyForKey(splitStage20PackageRowKeys[0], type4Class0BodyOptions{field3Stage20ReqSiblingValues01705Both: true}); !bytes.Equal(firstPackageRowPayload[41:], wantBody) {
		t.Fatalf("%s first package-row child body does not match keyed field3 Stage20 body", mode)
	}

	firstRouteRowPayload := followup[len(routeBits)+len(packageRows)+1].payload
	if got := binary.BigEndian.Uint64(firstRouteRowPayload[29:37]); got != splitStage20RouteRow2DKeys[0] {
		t.Fatalf("%s first route-row2d child key = %#x, want %#x", mode, got, splitStage20RouteRow2DKeys[0])
	}
	if wantBody := type4Class0BodyForKey(splitStage20RouteRow2DKeys[0], type4Class0BodyOptions{}); !bytes.Equal(firstRouteRowPayload[41:], wantBody) {
		t.Fatalf("%s first route-row2d child body does not match minimal keyed class0 body", mode)
	}

	stage20Pushes, planName, handled := triggerSpecificPushes(mode, "post-stage20-generated-1")
	if !handled {
		t.Fatalf("%s trigger was not handled", mode)
	}
	if planName != "stage20-routebits4c4e-package-row-keys-field3-route-row2d-keys-min-followup" {
		t.Fatalf("%s plan name = %q, want combined package-row/route-row2d follow-up", mode, planName)
	}
	if len(stage20Pushes) != len(followup) {
		t.Fatalf("%s trigger push count = %d, want %d", mode, len(stage20Pushes), len(followup))
	}
	for i := range followup {
		if stage20Pushes[i].bapID != followup[i].bapID || !bytes.Equal(stage20Pushes[i].payload, followup[i].payload) {
			t.Fatalf("%s trigger follow-up push %d does not match expected payload", mode, i)
		}
	}
	if !isSplitStage20PushMode(mode) {
		t.Fatalf("%s is not treated as a split Stage20 mode", mode)
	}
}

func TestSplitStage20RouteBits4C4ERouteBranchKeysRouteRow2DKeysMinPushModeSendsCombinedFollowupByTrigger(t *testing.T) {
	mode := splitStage20RouteBits4C4ERouteBranchKeysRouteRow2DKeysMinPushMode
	routeBits := type4Class0RouteBits4C4EFollowupPushes()
	branchRows := splitStage20RouteBranchKeysFollowupPushes()
	routeRows := splitStage20RouteRow2DKeysMinFollowupPushes()
	followup := append(append(append([]appPush{}, routeBits...), branchRows...), routeRows...)

	combined, err := buildPushes(mode, "")
	if err != nil {
		t.Fatalf("%s build failed: %v", mode, err)
	}
	minBootstrap := type4Class0MinBootstrapPushes(compactNinePayload(1, 0))
	if len(combined) != len(minBootstrap)+len(followup) {
		t.Fatalf("%s combined push count = %d, want %d", mode, len(combined), len(minBootstrap)+len(followup))
	}
	for i := range followup {
		got := combined[len(minBootstrap)+i]
		if got.bapID != followup[i].bapID || !bytes.Equal(got.payload, followup[i].payload) {
			t.Fatalf("%s combined follow-up %d does not match expected payload", mode, i)
		}
	}

	firstBranchRowPayload := followup[len(routeBits)+1].payload
	if got := binary.BigEndian.Uint64(firstBranchRowPayload[29:37]); got != splitStage20RouteBranchKeys[0] {
		t.Fatalf("%s first branch child key = %#x, want %#x", mode, got, splitStage20RouteBranchKeys[0])
	}
	if wantBody := type4Class0BodyForKey(splitStage20RouteBranchKeys[0], type4Class0BodyOptions{field3Stage20ReqSiblingValues01705Both: true}); !bytes.Equal(firstBranchRowPayload[41:], wantBody) {
		t.Fatalf("%s first branch child body does not match keyed field3 Stage20 body", mode)
	}

	firstRouteRowPayload := followup[len(routeBits)+len(branchRows)+1].payload
	if got := binary.BigEndian.Uint64(firstRouteRowPayload[29:37]); got != splitStage20RouteRow2DKeys[0] {
		t.Fatalf("%s first route-row2d child key = %#x, want %#x", mode, got, splitStage20RouteRow2DKeys[0])
	}
	if wantBody := type4Class0BodyForKey(splitStage20RouteRow2DKeys[0], type4Class0BodyOptions{}); !bytes.Equal(firstRouteRowPayload[41:], wantBody) {
		t.Fatalf("%s first route-row2d child body does not match minimal keyed class0 body", mode)
	}

	stage20Pushes, planName, handled := triggerSpecificPushes(mode, "post-stage20-generated-1")
	if !handled {
		t.Fatalf("%s trigger was not handled", mode)
	}
	if planName != "stage20-routebits4c4e-route-branch-keys-field3-route-row2d-keys-min-followup" {
		t.Fatalf("%s plan name = %q, want combined route-branch/route-row2d follow-up", mode, planName)
	}
	if len(stage20Pushes) != len(followup) {
		t.Fatalf("%s trigger push count = %d, want %d", mode, len(stage20Pushes), len(followup))
	}
	for i := range followup {
		if stage20Pushes[i].bapID != followup[i].bapID || !bytes.Equal(stage20Pushes[i].payload, followup[i].payload) {
			t.Fatalf("%s trigger follow-up push %d does not match expected payload", mode, i)
		}
	}
	if !isSplitStage20PushMode(mode) {
		t.Fatalf("%s is not treated as a split Stage20 mode", mode)
	}
}

func TestSplitStage20RouteBits4C4ERouteAndPackageRowKeysRouteRow2DKeysMinPushModeSendsCombinedFollowupByTrigger(t *testing.T) {
	mode := splitStage20RouteBits4C4ERouteAndPackageRowKeysRouteRow2DKeysMinPushMode
	routeBits := type4Class0RouteBits4C4EFollowupPushes()
	branchRows := splitStage20RouteBranchKeysFollowupPushes()
	packageRows := splitStage20PackageRowKeysFollowupPushes()
	mergedRows := splitStage20RouteAndPackageRowKeysFollowupPushes()
	routeRows := splitStage20RouteRow2DKeysMinFollowupPushes()
	followup := append(append(append([]appPush{}, routeBits...), mergedRows...), routeRows...)

	if len(mergedRows) >= len(branchRows)+len(packageRows) {
		t.Fatalf("%s merged row pushes = %d, want duplicate keys collapsed below raw total %d", mode, len(mergedRows), len(branchRows)+len(packageRows))
	}
	if len(splitStage20RouteAndPackageRowKeys) <= len(splitStage20PackageRowKeys) {
		t.Fatalf("%s merged key count = %d, want more than package-only %d", mode, len(splitStage20RouteAndPackageRowKeys), len(splitStage20PackageRowKeys))
	}
	for _, key := range []uint64{0x00000000869e4b9f, 0x38b4af906dfd3218} {
		if !containsUint64(splitStage20RouteAndPackageRowKeys, key) {
			t.Fatalf("%s merged key list missing %#x", mode, key)
		}
	}

	combined, err := buildPushes(mode, "")
	if err != nil {
		t.Fatalf("%s build failed: %v", mode, err)
	}
	minBootstrap := type4Class0MinBootstrapPushes(compactNinePayload(1, 0))
	if len(combined) != len(minBootstrap)+len(followup) {
		t.Fatalf("%s combined push count = %d, want %d", mode, len(combined), len(minBootstrap)+len(followup))
	}
	for i := range followup {
		got := combined[len(minBootstrap)+i]
		if got.bapID != followup[i].bapID || !bytes.Equal(got.payload, followup[i].payload) {
			t.Fatalf("%s combined follow-up %d does not match expected payload", mode, i)
		}
	}

	firstMergedRowPayload := followup[len(routeBits)+1].payload
	if got := binary.BigEndian.Uint64(firstMergedRowPayload[29:37]); got != splitStage20RouteAndPackageRowKeys[0] {
		t.Fatalf("%s first merged child key = %#x, want %#x", mode, got, splitStage20RouteAndPackageRowKeys[0])
	}
	if wantBody := type4Class0BodyForKey(splitStage20RouteAndPackageRowKeys[0], type4Class0BodyOptions{field3Stage20ReqSiblingValues01705Both: true}); !bytes.Equal(firstMergedRowPayload[41:], wantBody) {
		t.Fatalf("%s first merged child body does not match keyed field3 Stage20 body", mode)
	}

	firstRouteRowPayload := followup[len(routeBits)+len(mergedRows)+1].payload
	if got := binary.BigEndian.Uint64(firstRouteRowPayload[29:37]); got != splitStage20RouteRow2DKeys[0] {
		t.Fatalf("%s first route-row2d child key = %#x, want %#x", mode, got, splitStage20RouteRow2DKeys[0])
	}
	if wantBody := type4Class0BodyForKey(splitStage20RouteRow2DKeys[0], type4Class0BodyOptions{}); !bytes.Equal(firstRouteRowPayload[41:], wantBody) {
		t.Fatalf("%s first route-row2d child body does not match minimal keyed class0 body", mode)
	}

	stage20Pushes, planName, handled := triggerSpecificPushes(mode, "post-stage20-generated-1")
	if !handled {
		t.Fatalf("%s trigger was not handled", mode)
	}
	if planName != "stage20-routebits4c4e-route-and-package-row-keys-field3-route-row2d-keys-min-followup" {
		t.Fatalf("%s plan name = %q, want combined route/package-row follow-up", mode, planName)
	}
	if len(stage20Pushes) != len(followup) {
		t.Fatalf("%s trigger push count = %d, want %d", mode, len(stage20Pushes), len(followup))
	}
	for i := range followup {
		if stage20Pushes[i].bapID != followup[i].bapID || !bytes.Equal(stage20Pushes[i].payload, followup[i].payload) {
			t.Fatalf("%s trigger follow-up push %d does not match expected payload", mode, i)
		}
	}
	if !isSplitStage20PushMode(mode) {
		t.Fatalf("%s is not treated as a split Stage20 mode", mode)
	}
}

func TestSplitStage20RouteBits4C4ERouteAndPackageRowKeysRouteRow2DKeysMinRow4SourceKeysPushModeAppendsSourceKeyFollowup(t *testing.T) {
	mode := splitStage20RouteBits4C4ERouteAndPackageRowKeysRouteRow2DKeysMinRow4SourceKeysPushMode
	baseline := type4Class0RouteBits4C4ERouteAndPackageRowKeysRouteRow2DKeysMinFollowupPushes()
	row4Rows := splitStage20Row4SourceKeysFollowupPushes()
	followup := append(append([]appPush{}, baseline...), row4Rows...)

	if len(splitStage20Row4SourceKeys) != 2 {
		t.Fatalf("%s row4 source key count = %d, want 2", mode, len(splitStage20Row4SourceKeys))
	}
	for _, key := range []uint64{0x08e0b32b5562154b, 0x000000000d20b3dd} {
		if !containsUint64(splitStage20Row4SourceKeys, key) {
			t.Fatalf("%s row4 source key list missing %#x", mode, key)
		}
		if containsUint64(splitStage20RouteAndPackageRowKeys, key) || containsUint64(splitStage20RouteRow2DKeys, key) {
			t.Fatalf("%s row4 source key %#x was already covered by baseline rows", mode, key)
		}
	}
	if len(row4Rows) != len(splitStage20Row4SourceKeys)*2 {
		t.Fatalf("%s row4 source follow-up count = %d, want %d", mode, len(row4Rows), len(splitStage20Row4SourceKeys)*2)
	}

	combined, err := buildPushes(mode, "")
	if err != nil {
		t.Fatalf("%s build failed: %v", mode, err)
	}
	minBootstrap := type4Class0MinBootstrapPushes(compactNinePayload(1, 0))
	if len(combined) != len(minBootstrap)+len(followup) {
		t.Fatalf("%s combined push count = %d, want %d", mode, len(combined), len(minBootstrap)+len(followup))
	}
	for i := range followup {
		got := combined[len(minBootstrap)+i]
		if got.bapID != followup[i].bapID || !bytes.Equal(got.payload, followup[i].payload) {
			t.Fatalf("%s combined follow-up %d does not match expected payload", mode, i)
		}
	}

	for i, key := range splitStage20Row4SourceKeys {
		parentPayload := row4Rows[i*2].payload
		childPayload := row4Rows[i*2+1].payload
		if got := binary.BigEndian.Uint64(parentPayload[8:16]); got != key {
			t.Fatalf("%s row4 source parent key %d = %#x, want %#x", mode, i, got, key)
		}
		if got := binary.BigEndian.Uint64(childPayload[8:16]); got != key {
			t.Fatalf("%s row4 source child parent key %d = %#x, want %#x", mode, i, got, key)
		}
		if got := binary.BigEndian.Uint64(childPayload[29:37]); got != key {
			t.Fatalf("%s row4 source child key %d = %#x, want %#x", mode, i, got, key)
		}
		wantBody := type4Class0BodyForKey(key, type4Class0BodyOptions{field3Stage20ReqSiblingValues01705Both: true})
		if !bytes.Equal(childPayload[41:], wantBody) {
			t.Fatalf("%s row4 source child body %d does not match keyed field3 Stage20 body", mode, i)
		}
	}

	stage20Pushes, planName, handled := triggerSpecificPushes(mode, "post-stage20-generated-1")
	if !handled {
		t.Fatalf("%s trigger was not handled", mode)
	}
	if planName != "stage20-routebits4c4e-route-and-package-row-keys-field3-route-row2d-keys-min-row4-source-keys-followup" {
		t.Fatalf("%s plan name = %q, want row4 source-key follow-up", mode, planName)
	}
	if len(stage20Pushes) != len(followup) {
		t.Fatalf("%s trigger push count = %d, want %d", mode, len(stage20Pushes), len(followup))
	}
	for i := range followup {
		if stage20Pushes[i].bapID != followup[i].bapID || !bytes.Equal(stage20Pushes[i].payload, followup[i].payload) {
			t.Fatalf("%s trigger follow-up push %d does not match expected payload", mode, i)
		}
	}
	if !isSplitStage20PushMode(mode) {
		t.Fatalf("%s is not treated as a split Stage20 mode", mode)
	}
}

func TestSplitStage20RouteBits4C4ERouteAndPackageRowKeysRouteRow2DKeysMinRow4SourceKeysMinPushModeAppendsMinimalSourceKeyFollowup(t *testing.T) {
	mode := splitStage20RouteBits4C4ERouteAndPackageRowKeysRouteRow2DKeysMinRow4SourceKeysMinPushMode
	baseline := type4Class0RouteBits4C4ERouteAndPackageRowKeysRouteRow2DKeysMinFollowupPushes()
	row4Rows := splitStage20Row4SourceKeysMinFollowupPushes()
	followup := append(append([]appPush{}, baseline...), row4Rows...)

	if len(row4Rows) != len(splitStage20Row4SourceKeys)*2 {
		t.Fatalf("%s row4 source minimal follow-up count = %d, want %d", mode, len(row4Rows), len(splitStage20Row4SourceKeys)*2)
	}

	combined, err := buildPushes(mode, "")
	if err != nil {
		t.Fatalf("%s build failed: %v", mode, err)
	}
	minBootstrap := type4Class0MinBootstrapPushes(compactNinePayload(1, 0))
	if len(combined) != len(minBootstrap)+len(followup) {
		t.Fatalf("%s combined push count = %d, want %d", mode, len(combined), len(minBootstrap)+len(followup))
	}
	for i := range followup {
		got := combined[len(minBootstrap)+i]
		if got.bapID != followup[i].bapID || !bytes.Equal(got.payload, followup[i].payload) {
			t.Fatalf("%s combined follow-up %d does not match expected minimal payload", mode, i)
		}
	}

	for i, key := range splitStage20Row4SourceKeys {
		parentPayload := row4Rows[i*2].payload
		childPayload := row4Rows[i*2+1].payload
		if got := binary.BigEndian.Uint64(parentPayload[8:16]); got != key {
			t.Fatalf("%s row4 source parent key %d = %#x, want %#x", mode, i, got, key)
		}
		if got := binary.BigEndian.Uint64(childPayload[8:16]); got != key {
			t.Fatalf("%s row4 source child parent key %d = %#x, want %#x", mode, i, got, key)
		}
		if got := binary.BigEndian.Uint64(childPayload[29:37]); got != key {
			t.Fatalf("%s row4 source child key %d = %#x, want %#x", mode, i, got, key)
		}
		wantBody := type4Class0BodyForKey(key, type4Class0BodyOptions{})
		if !bytes.Equal(childPayload[41:], wantBody) {
			t.Fatalf("%s row4 source minimal child body %d does not match keyed minimal class0 body", mode, i)
		}
	}

	stage20Pushes, planName, handled := triggerSpecificPushes(mode, "post-stage20-generated-1")
	if !handled {
		t.Fatalf("%s trigger was not handled", mode)
	}
	field3PlanName := "stage20-routebits4c4e-route-and-package-row-keys-field3-route-row2d-keys-min-row4-source-keys-followup"
	if planName == field3PlanName {
		t.Fatalf("%s plan name reused field3 row4 source-key follow-up", mode)
	}
	wantPlanName := "stage20-routebits4c4e-route-and-package-row-keys-field3-route-row2d-keys-min-row4-source-keys-min-followup"
	if planName != wantPlanName {
		t.Fatalf("%s plan name = %q, want %q", mode, planName, wantPlanName)
	}
	if len(stage20Pushes) != len(followup) {
		t.Fatalf("%s trigger push count = %d, want %d", mode, len(stage20Pushes), len(followup))
	}
	for i := range followup {
		if stage20Pushes[i].bapID != followup[i].bapID || !bytes.Equal(stage20Pushes[i].payload, followup[i].payload) {
			t.Fatalf("%s trigger follow-up push %d does not match expected payload", mode, i)
		}
	}
	if !isSplitStage20PushMode(mode) {
		t.Fatalf("%s is not treated as a split Stage20 mode", mode)
	}
}

func TestSplitStage20RouteBits4C4ERouteAndPackage0ERowKeysRouteRow2DKeysMinPushModeSendsCombinedFollowupByTrigger(t *testing.T) {
	mode := splitStage20RouteBits4C4ERouteAndPackage0ERowKeysRouteRow2DKeysMinPushMode
	routeBits := type4Class0RouteBits4C4EFollowupPushes()
	previousRows := splitStage20RouteAndPackageRowKeysFollowupPushes()
	package0ERows := splitStage20Package0ERowKeysFollowupPushes()
	mergedRows := splitStage20RouteAndPackage0ERowKeysFollowupPushes()
	routeRows := splitStage20RouteRow2DKeysMinFollowupPushes()
	followup := append(append(append([]appPush{}, routeBits...), mergedRows...), routeRows...)

	if len(mergedRows) != len(previousRows)+len(package0ERows) {
		t.Fatalf("%s merged row pushes = %d, want previous %d plus 8082200e rows %d", mode, len(mergedRows), len(previousRows), len(package0ERows))
	}
	if containsUint64(splitStage20RouteAndPackageRowKeys, 0x00000000cccbecb2) {
		t.Fatalf("%s previous route/package keys unexpectedly already include 8082200e row 0013 key", mode)
	}
	for _, key := range []uint64{0x000000003c22e1da, 0x00000000cccbecb2} {
		if !containsUint64(splitStage20RouteAndPackage0ERowKeys, key) {
			t.Fatalf("%s merged 8082200e key list missing %#x", mode, key)
		}
	}

	combined, err := buildPushes(mode, "")
	if err != nil {
		t.Fatalf("%s build failed: %v", mode, err)
	}
	minBootstrap := type4Class0MinBootstrapPushes(compactNinePayload(1, 0))
	if len(combined) != len(minBootstrap)+len(followup) {
		t.Fatalf("%s combined push count = %d, want %d", mode, len(combined), len(minBootstrap)+len(followup))
	}
	for i := range followup {
		got := combined[len(minBootstrap)+i]
		if got.bapID != followup[i].bapID || !bytes.Equal(got.payload, followup[i].payload) {
			t.Fatalf("%s combined follow-up %d does not match expected payload", mode, i)
		}
	}

	firstPackage0EKey := splitStage20Package0ERowKeys[0]
	foundPackage0EKey := false
	for _, push := range mergedRows {
		if len(push.payload) < 41 {
			continue
		}
		if got := binary.BigEndian.Uint64(push.payload[29:37]); got != firstPackage0EKey {
			continue
		}
		foundPackage0EKey = true
		if wantBody := type4Class0BodyForKey(firstPackage0EKey, type4Class0BodyOptions{field3Stage20ReqSiblingValues01705Both: true}); !bytes.Equal(push.payload[41:], wantBody) {
			t.Fatalf("%s first 8082200e row child body does not match keyed field3 Stage20 body", mode)
		}
		break
	}
	if !foundPackage0EKey {
		t.Fatalf("%s merged row pushes did not include 8082200e row key %#x", mode, firstPackage0EKey)
	}

	firstRouteRowPayload := followup[len(routeBits)+len(mergedRows)+1].payload
	if got := binary.BigEndian.Uint64(firstRouteRowPayload[29:37]); got != splitStage20RouteRow2DKeys[0] {
		t.Fatalf("%s first route-row2d child key = %#x, want %#x", mode, got, splitStage20RouteRow2DKeys[0])
	}
	if wantBody := type4Class0BodyForKey(splitStage20RouteRow2DKeys[0], type4Class0BodyOptions{}); !bytes.Equal(firstRouteRowPayload[41:], wantBody) {
		t.Fatalf("%s first route-row2d child body does not match minimal keyed class0 body", mode)
	}

	stage20Pushes, planName, handled := triggerSpecificPushes(mode, "post-stage20-generated-1")
	if !handled {
		t.Fatalf("%s trigger was not handled", mode)
	}
	if planName != "stage20-routebits4c4e-route-and-package0e-row-keys-field3-route-row2d-keys-min-followup" {
		t.Fatalf("%s plan name = %q, want combined route/package0e-row follow-up", mode, planName)
	}
	if len(stage20Pushes) != len(followup) {
		t.Fatalf("%s trigger push count = %d, want %d", mode, len(stage20Pushes), len(followup))
	}
	for i := range followup {
		if stage20Pushes[i].bapID != followup[i].bapID || !bytes.Equal(stage20Pushes[i].payload, followup[i].payload) {
			t.Fatalf("%s trigger follow-up push %d does not match expected payload", mode, i)
		}
	}
	if !isSplitStage20PushMode(mode) {
		t.Fatalf("%s is not treated as a split Stage20 mode", mode)
	}
}

func TestSplitStage20RouteBits4C4ERouteRow2DMinSource7KeysPushModeSendsCombinedFollowupByTrigger(t *testing.T) {
	mode := splitStage20RouteBits4C4ERouteRow2DMinSource7KeysPushMode
	routeBits := type4Class0RouteBits4C4EFollowupPushes()
	routeRows := splitStage20RouteRow2DKeysMinFollowupPushes()
	sourceRows := splitStage20RouteRow2DSource7KeysFollowupPushes()
	followup := append(append(append([]appPush{}, routeBits...), routeRows...), sourceRows...)

	for _, key := range []uint64{0x2e86ce22cfabebe6, 0xe57b39d18dcb069e} {
		if !containsUint64(splitStage20RouteRow2DSource7Keys, key) {
			t.Fatalf("%s source7 key list missing %#x", mode, key)
		}
		if containsUint64(splitStage20RouteRow2DKeys, key) || containsUint64(splitStage20RouteAndPackage0ERowKeys, key) {
			t.Fatalf("%s source7 key %#x was already covered by existing route/package row lists", mode, key)
		}
	}

	combined, err := buildPushes(mode, "")
	if err != nil {
		t.Fatalf("%s build failed: %v", mode, err)
	}
	minBootstrap := type4Class0MinBootstrapPushes(compactNinePayload(1, 0))
	if len(combined) != len(minBootstrap)+len(followup) {
		t.Fatalf("%s combined push count = %d, want %d", mode, len(combined), len(minBootstrap)+len(followup))
	}
	for i := range followup {
		got := combined[len(minBootstrap)+i]
		if got.bapID != followup[i].bapID || !bytes.Equal(got.payload, followup[i].payload) {
			t.Fatalf("%s combined follow-up %d does not match expected payload", mode, i)
		}
	}

	firstRouteRowPayload := followup[len(routeBits)+1].payload
	if got := binary.BigEndian.Uint64(firstRouteRowPayload[29:37]); got != splitStage20RouteRow2DKeys[0] {
		t.Fatalf("%s first route-row2d child key = %#x, want %#x", mode, got, splitStage20RouteRow2DKeys[0])
	}
	if wantBody := type4Class0BodyForKey(splitStage20RouteRow2DKeys[0], type4Class0BodyOptions{}); !bytes.Equal(firstRouteRowPayload[41:], wantBody) {
		t.Fatalf("%s first route-row2d child body does not match minimal keyed class0 body", mode)
	}

	firstSourcePayload := followup[len(routeBits)+len(routeRows)+1].payload
	if got := binary.BigEndian.Uint64(firstSourcePayload[29:37]); got != splitStage20RouteRow2DSource7Keys[0] {
		t.Fatalf("%s first source7 child key = %#x, want %#x", mode, got, splitStage20RouteRow2DSource7Keys[0])
	}
	if wantBody := type4Class0BodyForKey(splitStage20RouteRow2DSource7Keys[0], type4Class0BodyOptions{field3Stage20ReqSiblingValues01705Both: true}); !bytes.Equal(firstSourcePayload[41:], wantBody) {
		t.Fatalf("%s first source7 child body does not match keyed field3 Stage20 body", mode)
	}

	stage20Pushes, planName, handled := triggerSpecificPushes(mode, "post-stage20-generated-1")
	if !handled {
		t.Fatalf("%s trigger was not handled", mode)
	}
	if planName != "stage20-routebits4c4e-route-row2d-keys-min-source7-keys-field3-followup" {
		t.Fatalf("%s plan name = %q, want combined route-row2d/source7 follow-up", mode, planName)
	}
	if len(stage20Pushes) != len(followup) {
		t.Fatalf("%s trigger push count = %d, want %d", mode, len(stage20Pushes), len(followup))
	}
	for i := range followup {
		if stage20Pushes[i].bapID != followup[i].bapID || !bytes.Equal(stage20Pushes[i].payload, followup[i].payload) {
			t.Fatalf("%s trigger follow-up push %d does not match expected payload", mode, i)
		}
	}
	if !isSplitStage20PushMode(mode) {
		t.Fatalf("%s is not treated as a split Stage20 mode", mode)
	}
}

func TestStage20RouteBits4C4ERouteRow2DMinSource7KeysEarlyPushModeSendsFullPlan(t *testing.T) {
	mode := stage20RouteBits4C4ERouteRow2DMinSource7KeysEarlyPushMode
	minBootstrap := type4Class0MinBootstrapPushes(compactNinePayload(1, 0))
	routeBits := type4Class0RouteBits4C4EFollowupPushes()
	routeRows := splitStage20RouteRow2DKeysMinFollowupPushes()
	sourceRows := splitStage20RouteRow2DSource7KeysFollowupPushes()
	followup := append(append(append([]appPush{}, routeBits...), routeRows...), sourceRows...)
	want := append(append([]appPush{}, minBootstrap...), followup...)

	pushes, err := buildPushes(mode, "")
	if err != nil {
		t.Fatalf("%s build failed: %v", mode, err)
	}
	if len(pushes) != len(want) {
		t.Fatalf("%s push count = %d, want %d", mode, len(pushes), len(want))
	}
	for i := range want {
		if pushes[i].bapID != want[i].bapID || !bytes.Equal(pushes[i].payload, want[i].payload) {
			t.Fatalf("%s push %d does not match expected full source7 payload", mode, i)
		}
	}
	if isSplitStage20PushMode(mode) {
		t.Fatalf("%s should use the normal trigger path, not split Stage20 trigger plans", mode)
	}

	firstSourcePayload := followup[len(routeBits)+len(routeRows)+1].payload
	if got := binary.BigEndian.Uint64(firstSourcePayload[29:37]); got != splitStage20RouteRow2DSource7Keys[0] {
		t.Fatalf("%s first source7 child key = %#x, want %#x", mode, got, splitStage20RouteRow2DSource7Keys[0])
	}
	if wantBody := type4Class0BodyForKey(splitStage20RouteRow2DSource7Keys[0], type4Class0BodyOptions{field3Stage20ReqSiblingValues01705Both: true}); !bytes.Equal(firstSourcePayload[41:], wantBody) {
		t.Fatalf("%s first source7 child body does not match keyed field3 Stage20 body", mode)
	}

	state := &bapConnState{
		crypto:      newSessionCrypto(),
		cryptoReady: true,
	}
	conn := &recordingConn{}
	srv := &Server{
		PushMode:    mode,
		PushTrigger: "post-generated-ack",
		PushCadence: "burst",
	}

	srv.maybeSendPush(conn, "test", state, 0x0a, 0)
	if len(state.sentPushes) != 0 {
		t.Fatalf("non-generated-ack request sent %d pushes, want none", len(state.sentPushes))
	}

	srv.maybeSendPush(conn, "test", state, 0x0c, 0)
	if len(state.sentPushes) != len(want) {
		t.Fatalf("post-generated-ack sent %d pushes, want %d", len(state.sentPushes), len(want))
	}
	for i := range want {
		if state.sentPushes[i].bapID != want[i].bapID || !bytes.Equal(state.sentPushes[i].payload, want[i].payload) {
			t.Fatalf("post-generated-ack push %d does not match expected full source7 payload", i)
		}
	}
	if !state.pushSent {
		t.Fatalf("%s did not mark push plan complete after post-generated-ack", mode)
	}
}

func TestStage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7KeysEarlyPushModeSendsFullPlan(t *testing.T) {
	mode := stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7KeysEarlyPushMode
	minBootstrap := type4Class0MinBootstrapPushes(compactNinePayload(1, 0))
	routeBits := type4Class0RouteBits4C4EFollowupPushes()
	branchRows := splitStage20RouteBranchKeysFollowupPushes()
	routeRows := splitStage20RouteRow2DKeysMinFollowupPushes()
	sourceRows := splitStage20RouteRow2DSource7KeysFollowupPushes()
	followup := append(append(append(append([]appPush{}, routeBits...), branchRows...), routeRows...), sourceRows...)
	want := append(append([]appPush{}, minBootstrap...), followup...)

	pushes, err := buildPushes(mode, "")
	if err != nil {
		t.Fatalf("%s build failed: %v", mode, err)
	}
	if len(pushes) != len(want) {
		t.Fatalf("%s push count = %d, want %d", mode, len(pushes), len(want))
	}
	for i := range want {
		if pushes[i].bapID != want[i].bapID || !bytes.Equal(pushes[i].payload, want[i].payload) {
			t.Fatalf("%s push %d does not match expected branch/source7 payload", mode, i)
		}
	}
	if isSplitStage20PushMode(mode) {
		t.Fatalf("%s should use the normal trigger path, not split Stage20 trigger plans", mode)
	}

	firstBranchRowPayload := followup[len(routeBits)+1].payload
	if got := binary.BigEndian.Uint64(firstBranchRowPayload[29:37]); got != splitStage20RouteBranchKeys[0] {
		t.Fatalf("%s first branch child key = %#x, want %#x", mode, got, splitStage20RouteBranchKeys[0])
	}
	if wantBody := type4Class0BodyForKey(splitStage20RouteBranchKeys[0], type4Class0BodyOptions{field3Stage20ReqSiblingValues01705Both: true}); !bytes.Equal(firstBranchRowPayload[41:], wantBody) {
		t.Fatalf("%s first branch child body does not match keyed field3 Stage20 body", mode)
	}

	firstRouteRowPayload := followup[len(routeBits)+len(branchRows)+1].payload
	if got := binary.BigEndian.Uint64(firstRouteRowPayload[29:37]); got != splitStage20RouteRow2DKeys[0] {
		t.Fatalf("%s first route-row2d child key = %#x, want %#x", mode, got, splitStage20RouteRow2DKeys[0])
	}
	if wantBody := type4Class0BodyForKey(splitStage20RouteRow2DKeys[0], type4Class0BodyOptions{}); !bytes.Equal(firstRouteRowPayload[41:], wantBody) {
		t.Fatalf("%s first route-row2d child body does not match minimal keyed class0 body", mode)
	}

	firstSourcePayload := followup[len(routeBits)+len(branchRows)+len(routeRows)+1].payload
	if got := binary.BigEndian.Uint64(firstSourcePayload[29:37]); got != splitStage20RouteRow2DSource7Keys[0] {
		t.Fatalf("%s first source7 child key = %#x, want %#x", mode, got, splitStage20RouteRow2DSource7Keys[0])
	}
	if wantBody := type4Class0BodyForKey(splitStage20RouteRow2DSource7Keys[0], type4Class0BodyOptions{field3Stage20ReqSiblingValues01705Both: true}); !bytes.Equal(firstSourcePayload[41:], wantBody) {
		t.Fatalf("%s first source7 child body does not match keyed field3 Stage20 body", mode)
	}

	state := &bapConnState{
		crypto:      newSessionCrypto(),
		cryptoReady: true,
	}
	conn := &recordingConn{}
	srv := &Server{
		PushMode:    mode,
		PushTrigger: "post-generated-ack",
		PushCadence: "burst",
	}

	srv.maybeSendPush(conn, "test", state, 0x0a, 0)
	if len(state.sentPushes) != 0 {
		t.Fatalf("non-generated-ack request sent %d pushes, want none", len(state.sentPushes))
	}

	srv.maybeSendPush(conn, "test", state, 0x0c, 0)
	if len(state.sentPushes) != len(want) {
		t.Fatalf("post-generated-ack sent %d pushes, want %d", len(state.sentPushes), len(want))
	}
	for i := range want {
		if state.sentPushes[i].bapID != want[i].bapID || !bytes.Equal(state.sentPushes[i].payload, want[i].payload) {
			t.Fatalf("post-generated-ack push %d does not match expected branch/source7 payload", i)
		}
	}
	if !state.pushSent {
		t.Fatalf("%s did not mark push plan complete after post-generated-ack", mode)
	}
}

func TestStage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7MinKeysEarlyPushModeSendsFullPlan(t *testing.T) {
	mode := stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7MinKeysEarlyPushMode
	minBootstrap := type4Class0MinBootstrapPushes(compactNinePayload(1, 0))
	routeBits := type4Class0RouteBits4C4EFollowupPushes()
	branchRows := splitStage20RouteBranchKeysFollowupPushes()
	routeRows := splitStage20RouteRow2DKeysMinFollowupPushes()
	sourceRows := splitStage20RouteRow2DSource7KeysMinFollowupPushes()
	followup := append(append(append(append([]appPush{}, routeBits...), branchRows...), routeRows...), sourceRows...)
	want := append(append([]appPush{}, minBootstrap...), followup...)

	pushes, err := buildPushes(mode, "")
	if err != nil {
		t.Fatalf("%s build failed: %v", mode, err)
	}
	if len(pushes) != len(want) {
		t.Fatalf("%s push count = %d, want %d", mode, len(pushes), len(want))
	}
	for i := range want {
		if pushes[i].bapID != want[i].bapID || !bytes.Equal(pushes[i].payload, want[i].payload) {
			t.Fatalf("%s push %d does not match expected branch/source7-min payload", mode, i)
		}
	}
	if isSplitStage20PushMode(mode) {
		t.Fatalf("%s should use the normal trigger path, not split Stage20 trigger plans", mode)
	}

	firstBranchRowPayload := followup[len(routeBits)+1].payload
	if got := binary.BigEndian.Uint64(firstBranchRowPayload[29:37]); got != splitStage20RouteBranchKeys[0] {
		t.Fatalf("%s first branch child key = %#x, want %#x", mode, got, splitStage20RouteBranchKeys[0])
	}
	if wantBody := type4Class0BodyForKey(splitStage20RouteBranchKeys[0], type4Class0BodyOptions{field3Stage20ReqSiblingValues01705Both: true}); !bytes.Equal(firstBranchRowPayload[41:], wantBody) {
		t.Fatalf("%s first branch child body does not match keyed field3 Stage20 body", mode)
	}

	firstRouteRowPayload := followup[len(routeBits)+len(branchRows)+1].payload
	if got := binary.BigEndian.Uint64(firstRouteRowPayload[29:37]); got != splitStage20RouteRow2DKeys[0] {
		t.Fatalf("%s first route-row2d child key = %#x, want %#x", mode, got, splitStage20RouteRow2DKeys[0])
	}
	if wantBody := type4Class0BodyForKey(splitStage20RouteRow2DKeys[0], type4Class0BodyOptions{}); !bytes.Equal(firstRouteRowPayload[41:], wantBody) {
		t.Fatalf("%s first route-row2d child body does not match minimal keyed class0 body", mode)
	}

	firstSourcePayload := followup[len(routeBits)+len(branchRows)+len(routeRows)+1].payload
	if got := binary.BigEndian.Uint64(firstSourcePayload[29:37]); got != splitStage20RouteRow2DSource7Keys[0] {
		t.Fatalf("%s first source7 child key = %#x, want %#x", mode, got, splitStage20RouteRow2DSource7Keys[0])
	}
	if wantBody := type4Class0BodyForKey(splitStage20RouteRow2DSource7Keys[0], type4Class0BodyOptions{}); !bytes.Equal(firstSourcePayload[41:], wantBody) {
		t.Fatalf("%s first source7 child body does not match minimal keyed class0 body", mode)
	}

	state := &bapConnState{
		crypto:      newSessionCrypto(),
		cryptoReady: true,
	}
	conn := &recordingConn{}
	srv := &Server{
		PushMode:    mode,
		PushTrigger: "post-generated-ack",
		PushCadence: "burst",
	}

	srv.maybeSendPush(conn, "test", state, 0x0a, 0)
	if len(state.sentPushes) != 0 {
		t.Fatalf("non-generated-ack request sent %d pushes, want none", len(state.sentPushes))
	}

	srv.maybeSendPush(conn, "test", state, 0x0c, 0)
	if len(state.sentPushes) != len(want) {
		t.Fatalf("post-generated-ack sent %d pushes, want %d", len(state.sentPushes), len(want))
	}
	for i := range want {
		if state.sentPushes[i].bapID != want[i].bapID || !bytes.Equal(state.sentPushes[i].payload, want[i].payload) {
			t.Fatalf("post-generated-ack push %d does not match expected branch/source7-min payload", i)
		}
	}
	if !state.pushSent {
		t.Fatalf("%s did not mark push plan complete after post-generated-ack", mode)
	}
}

func TestStage20RouteBits4C4ERouteBranchKeysRouteRow2DMinActiveRow0008KeyEarlyPushModeSendsFullPlan(t *testing.T) {
	mode := stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinActiveRow0008KeyEarlyPushMode
	minBootstrap := type4Class0MinBootstrapPushes(compactNinePayload(1, 0))
	routeBits := type4Class0RouteBits4C4EFollowupPushes()
	branchRows := splitStage20RouteBranchKeysFollowupPushes()
	routeRows := splitStage20RouteRow2DKeysMinFollowupPushes()
	row0008Rows := splitStage20RouteRow2DActiveRow0008MissingKeysFollowupPushes()
	followup := append(append(append(append([]appPush{}, routeBits...), branchRows...), routeRows...), row0008Rows...)
	want := append(append([]appPush{}, minBootstrap...), followup...)

	pushes, err := buildPushes(mode, "")
	if err != nil {
		t.Fatalf("%s build failed: %v", mode, err)
	}
	if len(pushes) != len(want) {
		t.Fatalf("%s push count = %d, want %d", mode, len(pushes), len(want))
	}
	for i := range want {
		if pushes[i].bapID != want[i].bapID || !bytes.Equal(pushes[i].payload, want[i].payload) {
			t.Fatalf("%s push %d does not match expected branch/row0008 payload", mode, i)
		}
	}
	if isSplitStage20PushMode(mode) {
		t.Fatalf("%s should use the normal trigger path, not split Stage20 trigger plans", mode)
	}

	firstBranchRowPayload := followup[len(routeBits)+1].payload
	if got := binary.BigEndian.Uint64(firstBranchRowPayload[29:37]); got != splitStage20RouteBranchKeys[0] {
		t.Fatalf("%s first branch child key = %#x, want %#x", mode, got, splitStage20RouteBranchKeys[0])
	}
	if wantBody := type4Class0BodyForKey(splitStage20RouteBranchKeys[0], type4Class0BodyOptions{field3Stage20ReqSiblingValues01705Both: true}); !bytes.Equal(firstBranchRowPayload[41:], wantBody) {
		t.Fatalf("%s first branch child body does not match keyed field3 Stage20 body", mode)
	}

	firstRouteRowPayload := followup[len(routeBits)+len(branchRows)+1].payload
	if got := binary.BigEndian.Uint64(firstRouteRowPayload[29:37]); got != splitStage20RouteRow2DKeys[0] {
		t.Fatalf("%s first route-row2d child key = %#x, want %#x", mode, got, splitStage20RouteRow2DKeys[0])
	}
	if wantBody := type4Class0BodyForKey(splitStage20RouteRow2DKeys[0], type4Class0BodyOptions{}); !bytes.Equal(firstRouteRowPayload[41:], wantBody) {
		t.Fatalf("%s first route-row2d child body does not match minimal keyed class0 body", mode)
	}

	firstRow0008Payload := followup[len(routeBits)+len(branchRows)+len(routeRows)+1].payload
	if got := binary.BigEndian.Uint64(firstRow0008Payload[29:37]); got != splitStage20RouteRow2DActiveRow0008MissingKeys[0] {
		t.Fatalf("%s first row0008 child key = %#x, want %#x", mode, got, splitStage20RouteRow2DActiveRow0008MissingKeys[0])
	}
	if wantBody := type4Class0BodyForKey(splitStage20RouteRow2DActiveRow0008MissingKeys[0], type4Class0BodyOptions{field3Stage20ReqSiblingValues01705Both: true}); !bytes.Equal(firstRow0008Payload[41:], wantBody) {
		t.Fatalf("%s first row0008 child body does not match keyed field3 Stage20 body", mode)
	}

	state := &bapConnState{
		crypto:      newSessionCrypto(),
		cryptoReady: true,
	}
	conn := &recordingConn{}
	srv := &Server{
		PushMode:    mode,
		PushTrigger: "post-generated-ack",
		PushCadence: "burst",
	}

	srv.maybeSendPush(conn, "test", state, 0x0a, 0)
	if len(state.sentPushes) != 0 {
		t.Fatalf("non-generated-ack request sent %d pushes, want none", len(state.sentPushes))
	}

	srv.maybeSendPush(conn, "test", state, 0x0c, 0)
	if len(state.sentPushes) != len(want) {
		t.Fatalf("post-generated-ack sent %d pushes, want %d", len(state.sentPushes), len(want))
	}
	for i := range want {
		if state.sentPushes[i].bapID != want[i].bapID || !bytes.Equal(state.sentPushes[i].payload, want[i].payload) {
			t.Fatalf("post-generated-ack push %d does not match expected branch/row0008 payload", i)
		}
	}
	if !state.pushSent {
		t.Fatalf("%s did not mark push plan complete after post-generated-ack", mode)
	}
}

func TestStage20RouteBits4C4ERouteBranchKeysRouteRow2DMinActiveRow0008Link21KeyEarlyPushModeSendsFullPlan(t *testing.T) {
	mode := stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinActiveRow0008Link21KeyEarlyPushMode
	minBootstrap := type4Class0MinBootstrapPushes(compactNinePayload(1, 0))
	baseFollowup := type4Class0RouteBits4C4ERouteBranchKeysRouteRow2DMinActiveRow0008KeyFollowupPushes()
	link21Rows := splitStage20ActiveLink21KeysFollowupPushes()
	followup := append(append([]appPush{}, baseFollowup...), link21Rows...)
	want := append(append([]appPush{}, minBootstrap...), followup...)

	pushes, err := buildPushes(mode, "")
	if err != nil {
		t.Fatalf("%s build failed: %v", mode, err)
	}
	if len(pushes) != len(want) {
		t.Fatalf("%s push count = %d, want %d", mode, len(pushes), len(want))
	}
	for i := range want {
		if pushes[i].bapID != want[i].bapID || !bytes.Equal(pushes[i].payload, want[i].payload) {
			t.Fatalf("%s push %d does not match expected link21 payload", mode, i)
		}
	}
	if isSplitStage20PushMode(mode) {
		t.Fatalf("%s should use the normal trigger path, not split Stage20 trigger plans", mode)
	}

	firstLink21Payload := followup[len(baseFollowup)+1].payload
	if got := binary.BigEndian.Uint64(firstLink21Payload[29:37]); got != splitStage20ActiveLink21Keys[0] {
		t.Fatalf("%s first link21 child key = %#x, want %#x", mode, got, splitStage20ActiveLink21Keys[0])
	}
	if wantBody := type4Class0BodyForKey(splitStage20ActiveLink21Keys[0], type4Class0BodyOptions{field3Stage20ReqSiblingValues01705Both: true}); !bytes.Equal(firstLink21Payload[41:], wantBody) {
		t.Fatalf("%s first link21 child body does not match keyed field3 Stage20 body", mode)
	}

	state := &bapConnState{
		crypto:      newSessionCrypto(),
		cryptoReady: true,
	}
	conn := &recordingConn{}
	srv := &Server{
		PushMode:    mode,
		PushTrigger: "post-generated-ack",
		PushCadence: "burst",
	}

	srv.maybeSendPush(conn, "test", state, 0x0a, 0)
	if len(state.sentPushes) != 0 {
		t.Fatalf("non-generated-ack request sent %d pushes, want none", len(state.sentPushes))
	}

	srv.maybeSendPush(conn, "test", state, 0x0c, 0)
	if len(state.sentPushes) != len(want) {
		t.Fatalf("post-generated-ack sent %d pushes, want %d", len(state.sentPushes), len(want))
	}
	for i := range want {
		if state.sentPushes[i].bapID != want[i].bapID || !bytes.Equal(state.sentPushes[i].payload, want[i].payload) {
			t.Fatalf("post-generated-ack push %d does not match expected link21 payload", i)
		}
	}
	if !state.pushSent {
		t.Fatalf("%s did not mark push plan complete after post-generated-ack", mode)
	}
}

func TestStage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyEarlyPushModeSendsFullPlan(t *testing.T) {
	mode := stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyEarlyPushMode
	minBootstrap := type4Class0MinBootstrapPushes(compactNinePayload(1, 0))
	routeBits := type4Class0RouteBits4C4EFollowupPushes()
	branchRows := splitStage20RouteBranchKeysFollowupPushes()
	routeRows := splitStage20RouteRow2DKeysMinFollowupPushes()
	source7Rows := splitStage20RouteRow2DSource7KeysFollowupPushes()
	row0008Rows := splitStage20RouteRow2DActiveRow0008MissingKeysFollowupPushes()
	link21Rows := splitStage20ActiveLink21KeysFollowupPushes()
	rootSourceRows := splitStage20ActiveRootSourceKeysFollowupPushes()
	followup := append(append(append(append(append(append([]appPush{}, routeBits...), branchRows...), routeRows...), source7Rows...), row0008Rows...), link21Rows...)
	followup = append(followup, rootSourceRows...)
	want := append(append([]appPush{}, minBootstrap...), followup...)

	pushes, err := buildPushes(mode, "")
	if err != nil {
		t.Fatalf("%s build failed: %v", mode, err)
	}
	if len(pushes) != len(want) {
		t.Fatalf("%s push count = %d, want %d", mode, len(pushes), len(want))
	}
	for i := range want {
		if pushes[i].bapID != want[i].bapID || !bytes.Equal(pushes[i].payload, want[i].payload) {
			t.Fatalf("%s push %d does not match expected combined payload", mode, i)
		}
	}
	if isSplitStage20PushMode(mode) {
		t.Fatalf("%s should use the normal trigger path, not split Stage20 trigger plans", mode)
	}

	firstSource7Payload := followup[len(routeBits)+len(branchRows)+len(routeRows)+1].payload
	if got := binary.BigEndian.Uint64(firstSource7Payload[29:37]); got != splitStage20RouteRow2DSource7Keys[0] {
		t.Fatalf("%s first source7 child key = %#x, want %#x", mode, got, splitStage20RouteRow2DSource7Keys[0])
	}
	firstRow0008Payload := followup[len(routeBits)+len(branchRows)+len(routeRows)+len(source7Rows)+1].payload
	if got := binary.BigEndian.Uint64(firstRow0008Payload[29:37]); got != splitStage20RouteRow2DActiveRow0008MissingKeys[0] {
		t.Fatalf("%s first row0008 child key = %#x, want %#x", mode, got, splitStage20RouteRow2DActiveRow0008MissingKeys[0])
	}
	firstRootSourcePayload := followup[len(followup)-1].payload
	if got := binary.BigEndian.Uint64(firstRootSourcePayload[29:37]); got != splitStage20ActiveRootSourceKeys[0] {
		t.Fatalf("%s root-source child key = %#x, want %#x", mode, got, splitStage20ActiveRootSourceKeys[0])
	}

	state := &bapConnState{
		crypto:      newSessionCrypto(),
		cryptoReady: true,
	}
	conn := &recordingConn{}
	srv := &Server{
		PushMode:    mode,
		PushTrigger: "post-generated-ack",
		PushCadence: "burst",
	}

	srv.maybeSendPush(conn, "test", state, 0x0a, 0)
	if len(state.sentPushes) != 0 {
		t.Fatalf("non-generated-ack request sent %d pushes, want none", len(state.sentPushes))
	}

	srv.maybeSendPush(conn, "test", state, 0x0c, 0)
	if len(state.sentPushes) != len(want) {
		t.Fatalf("post-generated-ack sent %d pushes, want %d", len(state.sentPushes), len(want))
	}
	for i := range want {
		if state.sentPushes[i].bapID != want[i].bapID || !bytes.Equal(state.sentPushes[i].payload, want[i].payload) {
			t.Fatalf("post-generated-ack push %d does not match expected combined payload", i)
		}
	}
	if !state.pushSent {
		t.Fatalf("%s did not mark push plan complete after post-generated-ack", mode)
	}
}

func TestStage20RouteBits4C4ERouteBranchKeysSelectorTokensRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyEarlyPushModeSendsFullPlan(t *testing.T) {
	mode := stage20RouteBits4C4ERouteBranchKeysSelectorTokensRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyEarlyPushMode
	minBootstrap := type4Class0MinBootstrapPushes(compactNinePayload(1, 0))
	routeBits := type4Class0RouteBits4C4EFollowupPushes()
	branchRows := splitStage20RouteBranchKeysFollowupPushes()
	selectorTokenRows := splitStage20SelectorTokenKeysFollowupPushes()
	routeRows := splitStage20RouteRow2DKeysMinFollowupPushes()
	source7Rows := splitStage20RouteRow2DSource7KeysFollowupPushes()
	row0008Rows := splitStage20RouteRow2DActiveRow0008MissingKeysFollowupPushes()
	link21Rows := splitStage20ActiveLink21KeysFollowupPushes()
	rootSourceRows := splitStage20ActiveRootSourceKeysFollowupPushes()
	followup := append(append(append(append(append(append(append([]appPush{}, routeBits...), branchRows...), selectorTokenRows...), routeRows...), source7Rows...), row0008Rows...), link21Rows...)
	followup = append(followup, rootSourceRows...)
	want := append(append([]appPush{}, minBootstrap...), followup...)

	for _, key := range splitStage20SelectorTokenKeys {
		if containsUint64(splitStage20RouteAndPackage0ERowKeys, key) || containsUint64(splitStage20RouteRow2DKeys, key) {
			t.Fatalf("%s selector token key %#x is already covered by existing route/package rows", mode, key)
		}
	}

	pushes, err := buildPushes(mode, "")
	if err != nil {
		t.Fatalf("%s build failed: %v", mode, err)
	}
	if len(pushes) != len(want) {
		t.Fatalf("%s push count = %d, want %d", mode, len(pushes), len(want))
	}
	for i := range want {
		if pushes[i].bapID != want[i].bapID || !bytes.Equal(pushes[i].payload, want[i].payload) {
			t.Fatalf("%s push %d does not match expected selector-token payload", mode, i)
		}
	}
	if isSplitStage20PushMode(mode) {
		t.Fatalf("%s should use the normal trigger path, not split Stage20 trigger plans", mode)
	}

	firstSelectorTokenPayload := followup[len(routeBits)+len(branchRows)+1].payload
	if got := binary.BigEndian.Uint64(firstSelectorTokenPayload[29:37]); got != splitStage20SelectorTokenKeys[0] {
		t.Fatalf("%s first selector-token child key = %#x, want %#x", mode, got, splitStage20SelectorTokenKeys[0])
	}
	if wantBody := type4Class0BodyForKey(splitStage20SelectorTokenKeys[0], type4Class0BodyOptions{field3Stage20ReqSiblingValues01705Both: true}); !bytes.Equal(firstSelectorTokenPayload[41:], wantBody) {
		t.Fatalf("%s first selector-token child body does not match keyed field3 Stage20 body", mode)
	}
	firstSource7Payload := followup[len(routeBits)+len(branchRows)+len(selectorTokenRows)+len(routeRows)+1].payload
	if got := binary.BigEndian.Uint64(firstSource7Payload[29:37]); got != splitStage20RouteRow2DSource7Keys[0] {
		t.Fatalf("%s first source7 child key = %#x, want %#x", mode, got, splitStage20RouteRow2DSource7Keys[0])
	}
	firstRootSourcePayload := followup[len(followup)-1].payload
	if got := binary.BigEndian.Uint64(firstRootSourcePayload[29:37]); got != splitStage20ActiveRootSourceKeys[0] {
		t.Fatalf("%s root-source child key = %#x, want %#x", mode, got, splitStage20ActiveRootSourceKeys[0])
	}

	state := &bapConnState{
		crypto:      newSessionCrypto(),
		cryptoReady: true,
	}
	conn := &recordingConn{}
	srv := &Server{
		PushMode:    mode,
		PushTrigger: "post-generated-ack",
		PushCadence: "burst",
	}

	srv.maybeSendPush(conn, "test", state, 0x0a, 0)
	if len(state.sentPushes) != 0 {
		t.Fatalf("non-generated-ack request sent %d pushes, want none", len(state.sentPushes))
	}

	srv.maybeSendPush(conn, "test", state, 0x0c, 0)
	if len(state.sentPushes) != len(want) {
		t.Fatalf("post-generated-ack sent %d pushes, want %d", len(state.sentPushes), len(want))
	}
	for i := range want {
		if state.sentPushes[i].bapID != want[i].bapID || !bytes.Equal(state.sentPushes[i].payload, want[i].payload) {
			t.Fatalf("post-generated-ack push %d does not match expected selector-token payload", i)
		}
	}
	if !state.pushSent {
		t.Fatalf("%s did not mark push plan complete after post-generated-ack", mode)
	}
}

func TestStage20RouteBits4C4ERouteAndPackageRowKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyEarlyPushModeSendsFullPlan(t *testing.T) {
	mode := stage20RouteBits4C4ERouteAndPackageRowKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyEarlyPushMode
	minBootstrap := type4Class0MinBootstrapPushes(compactNinePayload(1, 0))
	routeBits := type4Class0RouteBits4C4EFollowupPushes()
	mergedRows := splitStage20RouteAndPackageRowKeysFollowupPushes()
	routeRows := splitStage20RouteRow2DKeysMinFollowupPushes()
	source7Rows := splitStage20RouteRow2DSource7KeysFollowupPushes()
	row0008Rows := splitStage20RouteRow2DActiveRow0008MissingKeysFollowupPushes()
	link21Rows := splitStage20ActiveLink21KeysFollowupPushes()
	rootSourceRows := splitStage20ActiveRootSourceKeysFollowupPushes()
	followup := append(append(append(append(append(append([]appPush{}, routeBits...), mergedRows...), routeRows...), source7Rows...), row0008Rows...), link21Rows...)
	followup = append(followup, rootSourceRows...)
	want := append(append([]appPush{}, minBootstrap...), followup...)

	pushes, err := buildPushes(mode, "")
	if err != nil {
		t.Fatalf("%s build failed: %v", mode, err)
	}
	if len(pushes) != len(want) {
		t.Fatalf("%s push count = %d, want %d", mode, len(pushes), len(want))
	}
	for i := range want {
		if pushes[i].bapID != want[i].bapID || !bytes.Equal(pushes[i].payload, want[i].payload) {
			t.Fatalf("%s push %d does not match expected combined payload", mode, i)
		}
	}
	if isSplitStage20PushMode(mode) {
		t.Fatalf("%s should use the normal trigger path, not split Stage20 trigger plans", mode)
	}

	firstMergedRowPayload := followup[len(routeBits)+1].payload
	if got := binary.BigEndian.Uint64(firstMergedRowPayload[29:37]); got != splitStage20RouteAndPackageRowKeys[0] {
		t.Fatalf("%s first merged child key = %#x, want %#x", mode, got, splitStage20RouteAndPackageRowKeys[0])
	}
	if wantBody := type4Class0BodyForKey(splitStage20RouteAndPackageRowKeys[0], type4Class0BodyOptions{field3Stage20ReqSiblingValues01705Both: true}); !bytes.Equal(firstMergedRowPayload[41:], wantBody) {
		t.Fatalf("%s first merged child body does not match keyed field3 Stage20 body", mode)
	}
	firstSource7Payload := followup[len(routeBits)+len(mergedRows)+len(routeRows)+1].payload
	if got := binary.BigEndian.Uint64(firstSource7Payload[29:37]); got != splitStage20RouteRow2DSource7Keys[0] {
		t.Fatalf("%s first source7 child key = %#x, want %#x", mode, got, splitStage20RouteRow2DSource7Keys[0])
	}
	firstRootSourcePayload := followup[len(followup)-1].payload
	if got := binary.BigEndian.Uint64(firstRootSourcePayload[29:37]); got != splitStage20ActiveRootSourceKeys[0] {
		t.Fatalf("%s root-source child key = %#x, want %#x", mode, got, splitStage20ActiveRootSourceKeys[0])
	}

	state := &bapConnState{
		crypto:      newSessionCrypto(),
		cryptoReady: true,
	}
	conn := &recordingConn{}
	srv := &Server{
		PushMode:    mode,
		PushTrigger: "post-generated-ack",
		PushCadence: "burst",
	}

	srv.maybeSendPush(conn, "test", state, 0x0a, 0)
	if len(state.sentPushes) != 0 {
		t.Fatalf("non-generated-ack request sent %d pushes, want none", len(state.sentPushes))
	}

	srv.maybeSendPush(conn, "test", state, 0x0c, 0)
	if len(state.sentPushes) != len(want) {
		t.Fatalf("post-generated-ack sent %d pushes, want %d", len(state.sentPushes), len(want))
	}
	for i := range want {
		if state.sentPushes[i].bapID != want[i].bapID || !bytes.Equal(state.sentPushes[i].payload, want[i].payload) {
			t.Fatalf("post-generated-ack push %d does not match expected combined payload", i)
		}
	}
	if !state.pushSent {
		t.Fatalf("%s did not mark push plan complete after post-generated-ack", mode)
	}
}

func TestStage20RouteBits4C4ERouteAndPackage0ERowKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyEarlyPushModeSendsFullPlan(t *testing.T) {
	mode := stage20RouteBits4C4ERouteAndPackage0ERowKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyEarlyPushMode
	minBootstrap := type4Class0MinBootstrapPushes(compactNinePayload(1, 0))
	routeBits := type4Class0RouteBits4C4EFollowupPushes()
	mergedRows := splitStage20RouteAndPackage0ERowKeysFollowupPushes()
	routeRows := splitStage20RouteRow2DKeysMinFollowupPushes()
	source7Rows := splitStage20RouteRow2DSource7KeysFollowupPushes()
	row0008Rows := splitStage20RouteRow2DActiveRow0008MissingKeysFollowupPushes()
	link21Rows := splitStage20ActiveLink21KeysFollowupPushes()
	rootSourceRows := splitStage20ActiveRootSourceKeysFollowupPushes()
	followup := append(append(append(append(append(append([]appPush{}, routeBits...), mergedRows...), routeRows...), source7Rows...), row0008Rows...), link21Rows...)
	followup = append(followup, rootSourceRows...)
	want := append(append([]appPush{}, minBootstrap...), followup...)

	pushes, err := buildPushes(mode, "")
	if err != nil {
		t.Fatalf("%s build failed: %v", mode, err)
	}
	if len(pushes) != len(want) {
		t.Fatalf("%s push count = %d, want %d", mode, len(pushes), len(want))
	}
	for i := range want {
		if pushes[i].bapID != want[i].bapID || !bytes.Equal(pushes[i].payload, want[i].payload) {
			t.Fatalf("%s push %d does not match expected combined payload", mode, i)
		}
	}
	if isSplitStage20PushMode(mode) {
		t.Fatalf("%s should use the normal trigger path, not split Stage20 trigger plans", mode)
	}

	firstMergedRowPayload := followup[len(routeBits)+1].payload
	if got := binary.BigEndian.Uint64(firstMergedRowPayload[29:37]); got != splitStage20RouteAndPackage0ERowKeys[0] {
		t.Fatalf("%s first merged child key = %#x, want %#x", mode, got, splitStage20RouteAndPackage0ERowKeys[0])
	}
	if wantBody := type4Class0BodyForKey(splitStage20RouteAndPackage0ERowKeys[0], type4Class0BodyOptions{field3Stage20ReqSiblingValues01705Both: true}); !bytes.Equal(firstMergedRowPayload[41:], wantBody) {
		t.Fatalf("%s first merged child body does not match keyed field3 Stage20 body", mode)
	}
	firstSource7Payload := followup[len(routeBits)+len(mergedRows)+len(routeRows)+1].payload
	if got := binary.BigEndian.Uint64(firstSource7Payload[29:37]); got != splitStage20RouteRow2DSource7Keys[0] {
		t.Fatalf("%s first source7 child key = %#x, want %#x", mode, got, splitStage20RouteRow2DSource7Keys[0])
	}
	firstRootSourcePayload := followup[len(followup)-1].payload
	if got := binary.BigEndian.Uint64(firstRootSourcePayload[29:37]); got != splitStage20ActiveRootSourceKeys[0] {
		t.Fatalf("%s root-source child key = %#x, want %#x", mode, got, splitStage20ActiveRootSourceKeys[0])
	}

	state := &bapConnState{
		crypto:      newSessionCrypto(),
		cryptoReady: true,
	}
	conn := &recordingConn{}
	srv := &Server{
		PushMode:    mode,
		PushTrigger: "post-generated-ack",
		PushCadence: "burst",
	}

	srv.maybeSendPush(conn, "test", state, 0x0a, 0)
	if len(state.sentPushes) != 0 {
		t.Fatalf("non-generated-ack request sent %d pushes, want none", len(state.sentPushes))
	}

	srv.maybeSendPush(conn, "test", state, 0x0c, 0)
	if len(state.sentPushes) != len(want) {
		t.Fatalf("post-generated-ack sent %d pushes, want %d", len(state.sentPushes), len(want))
	}
	for i := range want {
		if state.sentPushes[i].bapID != want[i].bapID || !bytes.Equal(state.sentPushes[i].payload, want[i].payload) {
			t.Fatalf("post-generated-ack push %d does not match expected combined payload", i)
		}
	}
	if !state.pushSent {
		t.Fatalf("%s did not mark push plan complete after post-generated-ack", mode)
	}
}

func TestStage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7RootSourceEarlyPushModeSendsFullPlan(t *testing.T) {
	mode := stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7RootSourceEarlyPushMode
	minBootstrap := type4Class0MinBootstrapPushes(compactNinePayload(1, 0))
	baseFollowup := type4Class0RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7KeysFollowupPushes()
	rootSourceRows := splitStage20ActiveRootSourceKeysFollowupPushes()
	followup := append(append([]appPush{}, baseFollowup...), rootSourceRows...)
	want := append(append([]appPush{}, minBootstrap...), followup...)

	pushes, err := buildPushes(mode, "")
	if err != nil {
		t.Fatalf("%s build failed: %v", mode, err)
	}
	if len(pushes) != len(want) {
		t.Fatalf("%s push count = %d, want %d", mode, len(pushes), len(want))
	}
	for i := range want {
		if pushes[i].bapID != want[i].bapID || !bytes.Equal(pushes[i].payload, want[i].payload) {
			t.Fatalf("%s push %d does not match expected root-source payload", mode, i)
		}
	}
	if isSplitStage20PushMode(mode) {
		t.Fatalf("%s should use the normal trigger path, not split Stage20 trigger plans", mode)
	}

	firstRootSourcePayload := followup[len(baseFollowup)+1].payload
	if got := binary.BigEndian.Uint64(firstRootSourcePayload[29:37]); got != splitStage20ActiveRootSourceKeys[0] {
		t.Fatalf("%s first root-source child key = %#x, want %#x", mode, got, splitStage20ActiveRootSourceKeys[0])
	}
	if wantBody := type4Class0BodyForKey(splitStage20ActiveRootSourceKeys[0], type4Class0BodyOptions{field3Stage20ReqSiblingValues01705Both: true}); !bytes.Equal(firstRootSourcePayload[41:], wantBody) {
		t.Fatalf("%s first root-source child body does not match keyed field3 Stage20 body", mode)
	}

	state := &bapConnState{
		crypto:      newSessionCrypto(),
		cryptoReady: true,
	}
	conn := &recordingConn{}
	srv := &Server{
		PushMode:    mode,
		PushTrigger: "post-generated-ack",
		PushCadence: "burst",
	}

	srv.maybeSendPush(conn, "test", state, 0x0a, 0)
	if len(state.sentPushes) != 0 {
		t.Fatalf("non-generated-ack request sent %d pushes, want none", len(state.sentPushes))
	}

	srv.maybeSendPush(conn, "test", state, 0x0c, 0)
	if len(state.sentPushes) != len(want) {
		t.Fatalf("post-generated-ack sent %d pushes, want %d", len(state.sentPushes), len(want))
	}
	for i := range want {
		if state.sentPushes[i].bapID != want[i].bapID || !bytes.Equal(state.sentPushes[i].payload, want[i].payload) {
			t.Fatalf("post-generated-ack push %d does not match expected root-source payload", i)
		}
	}
	if !state.pushSent {
		t.Fatalf("%s did not mark push plan complete after post-generated-ack", mode)
	}
}

func TestStage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7RootSource14InfEarlyPushModeSendsFullPlan(t *testing.T) {
	mode := stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7RootSource14InfEarlyPushMode
	minBootstrap := type4Class0MinBootstrapPushes(compactNinePayload(0, 0xffffffff))
	baseFollowup := type4Class0RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7KeysFollowupPushes()
	rootSourceRows := splitStage20ActiveRootSourceKeysFollowupPushes()
	followup := append(append([]appPush{}, baseFollowup...), rootSourceRows...)
	want := append(append([]appPush{}, minBootstrap...), followup...)

	pushes, err := buildPushes(mode, "")
	if err != nil {
		t.Fatalf("%s build failed: %v", mode, err)
	}
	if len(pushes) != len(want) {
		t.Fatalf("%s push count = %d, want %d", mode, len(pushes), len(want))
	}
	for i := range want {
		if pushes[i].bapID != want[i].bapID || !bytes.Equal(pushes[i].payload, want[i].payload) {
			t.Fatalf("%s push %d does not match expected 14inf root-source payload", mode, i)
		}
	}
	if isSplitStage20PushMode(mode) {
		t.Fatalf("%s should use the normal trigger path, not split Stage20 trigger plans", mode)
	}

	gatePayload := pushes[3].payload
	if got := gatePayload[0]; got != 0 {
		t.Fatalf("%s gate payload kind = %#x, want 0", mode, got)
	}
	if got := binary.BigEndian.Uint32(gatePayload[1:5]); got != 0xffffffff {
		t.Fatalf("%s gate payload value = %#x, want 0xffffffff", mode, got)
	}

	firstRootSourcePayload := followup[len(baseFollowup)+1].payload
	if got := binary.BigEndian.Uint64(firstRootSourcePayload[29:37]); got != splitStage20ActiveRootSourceKeys[0] {
		t.Fatalf("%s first root-source child key = %#x, want %#x", mode, got, splitStage20ActiveRootSourceKeys[0])
	}
	if wantBody := type4Class0BodyForKey(splitStage20ActiveRootSourceKeys[0], type4Class0BodyOptions{field3Stage20ReqSiblingValues01705Both: true}); !bytes.Equal(firstRootSourcePayload[41:], wantBody) {
		t.Fatalf("%s first root-source child body does not match keyed field3 Stage20 body", mode)
	}

	state := &bapConnState{
		crypto:      newSessionCrypto(),
		cryptoReady: true,
	}
	conn := &recordingConn{}
	srv := &Server{
		PushMode:    mode,
		PushTrigger: "post-generated-ack",
		PushCadence: "burst",
	}

	srv.maybeSendPush(conn, "test", state, 0x0a, 0)
	if len(state.sentPushes) != 0 {
		t.Fatalf("non-generated-ack request sent %d pushes, want none", len(state.sentPushes))
	}

	srv.maybeSendPush(conn, "test", state, 0x0c, 0)
	if len(state.sentPushes) != len(want) {
		t.Fatalf("post-generated-ack sent %d pushes, want %d", len(state.sentPushes), len(want))
	}
	for i := range want {
		if state.sentPushes[i].bapID != want[i].bapID || !bytes.Equal(state.sentPushes[i].payload, want[i].payload) {
			t.Fatalf("post-generated-ack push %d does not match expected 14inf root-source payload", i)
		}
	}
	if !state.pushSent {
		t.Fatalf("%s did not mark push plan complete after post-generated-ack", mode)
	}
}

func containsUint64(values []uint64, want uint64) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}

func TestSplitStage20RouteBits4C4ERouteRow2DKeysMinPushModeSendsCombinedFollowupByTrigger(t *testing.T) {
	mode := splitStage20RouteBits4C4ERouteRow2DKeysMinPushMode
	routeBits := type4Class0RouteBits4C4EFollowupPushes()
	rowKeys := splitStage20RouteRow2DKeysMinFollowupPushes()
	followup := append(append([]appPush{}, routeBits...), rowKeys...)

	combined, err := buildPushes(mode, "")
	if err != nil {
		t.Fatalf("%s build failed: %v", mode, err)
	}
	minBootstrap := type4Class0MinBootstrapPushes(compactNinePayload(1, 0))
	if len(combined) != len(minBootstrap)+len(followup) {
		t.Fatalf("%s combined push count = %d, want %d", mode, len(combined), len(minBootstrap)+len(followup))
	}
	for i := range followup {
		got := combined[len(minBootstrap)+i]
		if got.bapID != followup[i].bapID || !bytes.Equal(got.payload, followup[i].payload) {
			t.Fatalf("%s combined follow-up %d does not match expected payload", mode, i)
		}
	}

	firstRowKeyPayload := followup[len(routeBits)+1].payload
	if got := binary.BigEndian.Uint64(firstRowKeyPayload[29:37]); got != splitStage20RouteRow2DKeys[0] {
		t.Fatalf("%s first route-row2d child key = %#x, want %#x", mode, got, splitStage20RouteRow2DKeys[0])
	}
	if wantBody := type4Class0BodyForKey(splitStage20RouteRow2DKeys[0], type4Class0BodyOptions{}); !bytes.Equal(firstRowKeyPayload[41:], wantBody) {
		t.Fatalf("%s first route-row2d child body does not match minimal keyed class0 body", mode)
	}

	stage20Pushes, planName, handled := triggerSpecificPushes(mode, "post-stage20-generated-1")
	if !handled {
		t.Fatalf("%s trigger was not handled", mode)
	}
	if planName != "stage20-routebits4c4e-route-row2d-keys-min-followup" {
		t.Fatalf("%s plan name = %q, want combined min follow-up", mode, planName)
	}
	if len(stage20Pushes) != len(followup) {
		t.Fatalf("%s trigger push count = %d, want %d", mode, len(stage20Pushes), len(followup))
	}
	for i := range followup {
		if stage20Pushes[i].bapID != followup[i].bapID || !bytes.Equal(stage20Pushes[i].payload, followup[i].payload) {
			t.Fatalf("%s trigger follow-up push %d does not match expected payload", mode, i)
		}
	}
	if !isSplitStage20PushMode(mode) {
		t.Fatalf("%s is not treated as a split Stage20 mode", mode)
	}
}

func TestStage20RouteBranchKeysEarlyPushModeSendsFullPlanOnKeepalive(t *testing.T) {
	mode := stage20RouteBranchKeysEarlyPushMode
	minBootstrap := type4Class0MinBootstrapPushes(compactNinePayload(1, 0))
	followup := splitStage20RouteBranchKeysFollowupPushes()
	want := append(append([]appPush{}, minBootstrap...), followup...)

	pushes, err := buildPushes(mode, "")
	if err != nil {
		t.Fatalf("%s build failed: %v", mode, err)
	}
	if len(pushes) != len(want) {
		t.Fatalf("%s push count = %d, want %d", mode, len(pushes), len(want))
	}
	for i := range want {
		if pushes[i].bapID != want[i].bapID || !bytes.Equal(pushes[i].payload, want[i].payload) {
			t.Fatalf("%s push %d does not match expected full route-branch payload", mode, i)
		}
	}
	if isSplitStage20PushMode(mode) {
		t.Fatalf("%s should use the normal trigger path, not split Stage20 trigger plans", mode)
	}

	state := &bapConnState{
		crypto:      newSessionCrypto(),
		cryptoReady: true,
	}
	conn := &recordingConn{}
	srv := &Server{
		PushMode:    mode,
		PushTrigger: "first-keepalive",
		PushCadence: "burst",
	}

	srv.maybeSendPush(conn, "test", state, 0x0a, 0)
	if len(state.sentPushes) != 0 {
		t.Fatalf("non-keepalive request sent %d pushes, want none", len(state.sentPushes))
	}

	srv.maybeSendPush(conn, "test", state, 0xfa, 0)
	if len(state.sentPushes) != len(want) {
		t.Fatalf("first keepalive sent %d pushes, want %d", len(state.sentPushes), len(want))
	}
	for i := range want {
		if state.sentPushes[i].bapID != want[i].bapID || !bytes.Equal(state.sentPushes[i].payload, want[i].payload) {
			t.Fatalf("first keepalive push %d does not match expected full route-branch payload", i)
		}
	}
	if !state.pushSent {
		t.Fatalf("%s did not mark push plan complete after first keepalive", mode)
	}
}

func TestStage20PackageRowKeysEarlyPushModeSendsFullPlanOnKeepalive(t *testing.T) {
	mode := stage20PackageRowKeysEarlyPushMode
	minBootstrap := type4Class0MinBootstrapPushes(compactNinePayload(1, 0))
	followup := splitStage20PackageRowKeysFollowupPushes()
	want := append(append([]appPush{}, minBootstrap...), followup...)

	pushes, err := buildPushes(mode, "")
	if err != nil {
		t.Fatalf("%s build failed: %v", mode, err)
	}
	if len(pushes) != len(want) {
		t.Fatalf("%s push count = %d, want %d", mode, len(pushes), len(want))
	}
	for i := range want {
		if pushes[i].bapID != want[i].bapID || !bytes.Equal(pushes[i].payload, want[i].payload) {
			t.Fatalf("%s push %d does not match expected full package-row payload", mode, i)
		}
	}
	if isSplitStage20PushMode(mode) {
		t.Fatalf("%s should use the normal trigger path, not split Stage20 trigger plans", mode)
	}

	state := &bapConnState{
		crypto:      newSessionCrypto(),
		cryptoReady: true,
	}
	conn := &recordingConn{}
	srv := &Server{
		PushMode:    mode,
		PushTrigger: "first-keepalive",
		PushCadence: "burst",
	}

	srv.maybeSendPush(conn, "test", state, 0x0a, 0)
	if len(state.sentPushes) != 0 {
		t.Fatalf("non-keepalive request sent %d pushes, want none", len(state.sentPushes))
	}

	srv.maybeSendPush(conn, "test", state, 0xfa, 0)
	if len(state.sentPushes) != len(want) {
		t.Fatalf("first keepalive sent %d pushes, want %d", len(state.sentPushes), len(want))
	}
	for i := range want {
		if state.sentPushes[i].bapID != want[i].bapID || !bytes.Equal(state.sentPushes[i].payload, want[i].payload) {
			t.Fatalf("first keepalive push %d does not match expected full package-row payload", i)
		}
	}
	if !state.pushSent {
		t.Fatalf("%s did not mark push plan complete after first keepalive", mode)
	}
}

func TestStage20RouteRow2DKeysEarlyPushModeSendsFullPlanOnKeepalive(t *testing.T) {
	mode := stage20RouteRow2DKeysEarlyPushMode
	minBootstrap := type4Class0MinBootstrapPushes(compactNinePayload(1, 0))
	followup := splitStage20RouteRow2DKeysFollowupPushes()
	want := append(append([]appPush{}, minBootstrap...), followup...)

	pushes, err := buildPushes(mode, "")
	if err != nil {
		t.Fatalf("%s build failed: %v", mode, err)
	}
	if len(pushes) != len(want) {
		t.Fatalf("%s push count = %d, want %d", mode, len(pushes), len(want))
	}
	for i := range want {
		if pushes[i].bapID != want[i].bapID || !bytes.Equal(pushes[i].payload, want[i].payload) {
			t.Fatalf("%s push %d does not match expected full route-row2d payload", mode, i)
		}
	}
	if isSplitStage20PushMode(mode) {
		t.Fatalf("%s should use the normal trigger path, not split Stage20 trigger plans", mode)
	}

	state := &bapConnState{
		crypto:      newSessionCrypto(),
		cryptoReady: true,
	}
	conn := &recordingConn{}
	srv := &Server{
		PushMode:    mode,
		PushTrigger: "first-keepalive",
		PushCadence: "burst",
	}

	srv.maybeSendPush(conn, "test", state, 0x0a, 0)
	if len(state.sentPushes) != 0 {
		t.Fatalf("non-keepalive request sent %d pushes, want none", len(state.sentPushes))
	}

	srv.maybeSendPush(conn, "test", state, 0xfa, 0)
	if len(state.sentPushes) != len(want) {
		t.Fatalf("first keepalive sent %d pushes, want %d", len(state.sentPushes), len(want))
	}
	for i := range want {
		if state.sentPushes[i].bapID != want[i].bapID || !bytes.Equal(state.sentPushes[i].payload, want[i].payload) {
			t.Fatalf("first keepalive push %d does not match expected full route-row2d payload", i)
		}
	}
	if !state.pushSent {
		t.Fatalf("%s did not mark push plan complete after first keepalive", mode)
	}
}

func TestStage20RouteBits4C4ERouteBranchKeysRouteRow2DKeysMinEarlyPushModeSendsFullPlan(t *testing.T) {
	mode := stage20RouteBits4C4ERouteBranchKeysRouteRow2DKeysMinEarlyPushMode
	minBootstrap := type4Class0MinBootstrapPushes(compactNinePayload(1, 0))
	routeBits := type4Class0RouteBits4C4EFollowupPushes()
	branchRows := splitStage20RouteBranchKeysFollowupPushes()
	routeRows := splitStage20RouteRow2DKeysMinFollowupPushes()
	followup := append(append(append([]appPush{}, routeBits...), branchRows...), routeRows...)
	want := append(append([]appPush{}, minBootstrap...), followup...)

	pushes, err := buildPushes(mode, "")
	if err != nil {
		t.Fatalf("%s build failed: %v", mode, err)
	}
	if len(pushes) != len(want) {
		t.Fatalf("%s push count = %d, want %d", mode, len(pushes), len(want))
	}
	for i := range want {
		if pushes[i].bapID != want[i].bapID || !bytes.Equal(pushes[i].payload, want[i].payload) {
			t.Fatalf("%s push %d does not match expected full combined payload", mode, i)
		}
	}
	if isSplitStage20PushMode(mode) {
		t.Fatalf("%s should use the normal trigger path, not split Stage20 trigger plans", mode)
	}

	firstBranchRowPayload := followup[len(routeBits)+1].payload
	if got := binary.BigEndian.Uint64(firstBranchRowPayload[29:37]); got != splitStage20RouteBranchKeys[0] {
		t.Fatalf("%s first branch child key = %#x, want %#x", mode, got, splitStage20RouteBranchKeys[0])
	}
	if wantBody := type4Class0BodyForKey(splitStage20RouteBranchKeys[0], type4Class0BodyOptions{field3Stage20ReqSiblingValues01705Both: true}); !bytes.Equal(firstBranchRowPayload[41:], wantBody) {
		t.Fatalf("%s first branch child body does not match keyed field3 Stage20 body", mode)
	}

	firstRouteRowPayload := followup[len(routeBits)+len(branchRows)+1].payload
	if got := binary.BigEndian.Uint64(firstRouteRowPayload[29:37]); got != splitStage20RouteRow2DKeys[0] {
		t.Fatalf("%s first route-row2d child key = %#x, want %#x", mode, got, splitStage20RouteRow2DKeys[0])
	}
	if wantBody := type4Class0BodyForKey(splitStage20RouteRow2DKeys[0], type4Class0BodyOptions{}); !bytes.Equal(firstRouteRowPayload[41:], wantBody) {
		t.Fatalf("%s first route-row2d child body does not match minimal keyed class0 body", mode)
	}

	state := &bapConnState{
		crypto:      newSessionCrypto(),
		cryptoReady: true,
	}
	conn := &recordingConn{}
	srv := &Server{
		PushMode:    mode,
		PushTrigger: "post-generated-ack",
		PushCadence: "burst",
	}

	srv.maybeSendPush(conn, "test", state, 0x0a, 0)
	if len(state.sentPushes) != 0 {
		t.Fatalf("non-generated-ack request sent %d pushes, want none", len(state.sentPushes))
	}

	srv.maybeSendPush(conn, "test", state, 0x0c, 0)
	if len(state.sentPushes) != len(want) {
		t.Fatalf("post-generated-ack sent %d pushes, want %d", len(state.sentPushes), len(want))
	}
	for i := range want {
		if state.sentPushes[i].bapID != want[i].bapID || !bytes.Equal(state.sentPushes[i].payload, want[i].payload) {
			t.Fatalf("post-generated-ack push %d does not match expected full combined payload", i)
		}
	}
	if !state.pushSent {
		t.Fatalf("%s did not mark push plan complete after post-generated-ack", mode)
	}
}

func TestStage20RouteBits4C4ERouteAndPackageRowKeysRouteRow2DKeysMinEarlyPushModeSendsFullPlan(t *testing.T) {
	mode := stage20RouteBits4C4ERouteAndPackageRowKeysRouteRow2DKeysMinEarlyPushMode
	minBootstrap := type4Class0MinBootstrapPushes(compactNinePayload(1, 0))
	routeBits := type4Class0RouteBits4C4EFollowupPushes()
	mergedRows := splitStage20RouteAndPackageRowKeysFollowupPushes()
	routeRows := splitStage20RouteRow2DKeysMinFollowupPushes()
	followup := append(append(append([]appPush{}, routeBits...), mergedRows...), routeRows...)
	want := append(append([]appPush{}, minBootstrap...), followup...)

	pushes, err := buildPushes(mode, "")
	if err != nil {
		t.Fatalf("%s build failed: %v", mode, err)
	}
	if len(pushes) != len(want) {
		t.Fatalf("%s push count = %d, want %d", mode, len(pushes), len(want))
	}
	for i := range want {
		if pushes[i].bapID != want[i].bapID || !bytes.Equal(pushes[i].payload, want[i].payload) {
			t.Fatalf("%s push %d does not match expected full combined payload", mode, i)
		}
	}
	if isSplitStage20PushMode(mode) {
		t.Fatalf("%s should use the normal trigger path, not split Stage20 trigger plans", mode)
	}

	firstMergedRowPayload := followup[len(routeBits)+1].payload
	if got := binary.BigEndian.Uint64(firstMergedRowPayload[29:37]); got != splitStage20RouteAndPackageRowKeys[0] {
		t.Fatalf("%s first merged child key = %#x, want %#x", mode, got, splitStage20RouteAndPackageRowKeys[0])
	}
	if wantBody := type4Class0BodyForKey(splitStage20RouteAndPackageRowKeys[0], type4Class0BodyOptions{field3Stage20ReqSiblingValues01705Both: true}); !bytes.Equal(firstMergedRowPayload[41:], wantBody) {
		t.Fatalf("%s first merged child body does not match keyed field3 Stage20 body", mode)
	}

	firstRouteRowPayload := followup[len(routeBits)+len(mergedRows)+1].payload
	if got := binary.BigEndian.Uint64(firstRouteRowPayload[29:37]); got != splitStage20RouteRow2DKeys[0] {
		t.Fatalf("%s first route-row2d child key = %#x, want %#x", mode, got, splitStage20RouteRow2DKeys[0])
	}
	if wantBody := type4Class0BodyForKey(splitStage20RouteRow2DKeys[0], type4Class0BodyOptions{}); !bytes.Equal(firstRouteRowPayload[41:], wantBody) {
		t.Fatalf("%s first route-row2d child body does not match minimal keyed class0 body", mode)
	}

	state := &bapConnState{
		crypto:      newSessionCrypto(),
		cryptoReady: true,
	}
	conn := &recordingConn{}
	srv := &Server{
		PushMode:    mode,
		PushTrigger: "post-generated-ack",
		PushCadence: "burst",
	}

	srv.maybeSendPush(conn, "test", state, 0x0a, 0)
	if len(state.sentPushes) != 0 {
		t.Fatalf("non-generated-ack request sent %d pushes, want none", len(state.sentPushes))
	}

	srv.maybeSendPush(conn, "test", state, 0x0c, 0)
	if len(state.sentPushes) != len(want) {
		t.Fatalf("post-generated-ack sent %d pushes, want %d", len(state.sentPushes), len(want))
	}
	for i := range want {
		if state.sentPushes[i].bapID != want[i].bapID || !bytes.Equal(state.sentPushes[i].payload, want[i].payload) {
			t.Fatalf("post-generated-ack push %d does not match expected full combined payload", i)
		}
	}
	if !state.pushSent {
		t.Fatalf("%s did not mark push plan complete after post-generated-ack", mode)
	}
}

func TestStage20RouteBits4E4CRouteBranchKeysRouteRow2DKeysMinEarlyPushModeSendsFullPlan(t *testing.T) {
	mode := stage20RouteBits4E4CRouteBranchKeysRouteRow2DKeysMinEarlyPushMode
	minBootstrap := type4Class0MinBootstrapPushes(compactNinePayload(1, 0))
	routeBits := type4Class0RouteBits4E4CFollowupPushes()
	branchRows := splitStage20RouteBranchKeysFollowupPushes()
	routeRows := splitStage20RouteRow2DKeysMinFollowupPushes()
	followup := append(append(append([]appPush{}, routeBits...), branchRows...), routeRows...)
	want := append(append([]appPush{}, minBootstrap...), followup...)

	pushes, err := buildPushes(mode, "")
	if err != nil {
		t.Fatalf("%s build failed: %v", mode, err)
	}
	if len(pushes) != len(want) {
		t.Fatalf("%s push count = %d, want %d", mode, len(pushes), len(want))
	}
	for i := range want {
		if pushes[i].bapID != want[i].bapID || !bytes.Equal(pushes[i].payload, want[i].payload) {
			t.Fatalf("%s push %d does not match expected full combined payload", mode, i)
		}
	}
	if isSplitStage20PushMode(mode) {
		t.Fatalf("%s should use the normal trigger path, not split Stage20 trigger plans", mode)
	}

	state := &bapConnState{
		crypto:      newSessionCrypto(),
		cryptoReady: true,
	}
	conn := &recordingConn{}
	srv := &Server{
		PushMode:    mode,
		PushTrigger: "post-generated-ack",
		PushCadence: "burst",
	}

	srv.maybeSendPush(conn, "test", state, 0x0a, 0)
	if len(state.sentPushes) != 0 {
		t.Fatalf("non-generated-ack request sent %d pushes, want none", len(state.sentPushes))
	}

	srv.maybeSendPush(conn, "test", state, 0x0c, 0)
	if len(state.sentPushes) != len(want) {
		t.Fatalf("post-generated-ack sent %d pushes, want %d", len(state.sentPushes), len(want))
	}
	for i := range want {
		if state.sentPushes[i].bapID != want[i].bapID || !bytes.Equal(state.sentPushes[i].payload, want[i].payload) {
			t.Fatalf("post-generated-ack push %d does not match expected full combined payload", i)
		}
	}
	if !state.pushSent {
		t.Fatalf("%s did not mark push plan complete after post-generated-ack", mode)
	}
}

func TestStage20ParameterizedKeyField3EarlyPushModeSendsFullPlanByTrigger(t *testing.T) {
	const key = uint64(0x00000000cc635276)
	mode := stage20ParamKeyField3EarlyPrefix + "0xcc635276" + splitStage20ParamKeyField3Stage20Suffix
	minBootstrap := type4Class0MinBootstrapPushes(compactNinePayload(1, 0))
	followup := type4Class0RouteKeyField3Stage20FollowupPushes(key)
	want := append(append([]appPush{}, minBootstrap...), followup...)

	pushes, err := buildPushes(mode, "")
	if err != nil {
		t.Fatalf("%s build failed: %v", mode, err)
	}
	if len(pushes) != len(want) {
		t.Fatalf("%s push count = %d, want %d", mode, len(pushes), len(want))
	}
	for i := range want {
		if pushes[i].bapID != want[i].bapID || !bytes.Equal(pushes[i].payload, want[i].payload) {
			t.Fatalf("%s push %d does not match expected early keyed payload", mode, i)
		}
	}
	if isSplitStage20PushMode(mode) {
		t.Fatalf("%s was treated as a split Stage20 mode", mode)
	}

	childPayload := pushes[len(pushes)-1].payload
	if got := binary.BigEndian.Uint64(childPayload[8:16]); got != key {
		t.Fatalf("%s child parent key = %#x, want %#x", mode, got, key)
	}
	if got := binary.BigEndian.Uint64(childPayload[29:37]); got != key {
		t.Fatalf("%s child key = %#x, want %#x", mode, got, key)
	}
	if got := testMSBUint(childPayload[41:], 1, 64); got != key {
		t.Fatalf("%s body key = %#x, want %#x", mode, got, key)
	}

	state := &bapConnState{
		crypto:      newSessionCrypto(),
		cryptoReady: true,
	}
	conn := &recordingConn{}
	srv := &Server{
		PushMode:    mode,
		PushTrigger: "post-generated-ack",
		PushCadence: "burst",
	}

	srv.maybeSendPush(conn, "test", state, 0x0c, 0)
	if len(state.sentPushes) != len(want) {
		t.Fatalf("post-generated-ack sent %d pushes, want %d", len(state.sentPushes), len(want))
	}
	for i := range want {
		got := state.sentPushes[i]
		if got.bapID != want[i].bapID || !bytes.Equal(got.payload, want[i].payload) {
			t.Fatalf("post-generated-ack push %d does not match expected payload", i)
		}
	}

	srv.maybeSendPush(conn, "test", state, 0x0a, 1)
	if len(state.sentPushes) != len(want) {
		t.Fatalf("stage20 generated request added pushes for early mode")
	}

	for _, badMode := range []string{
		stage20ParamKeyField3EarlyPrefix + splitStage20ParamKeyField3Stage20Suffix,
		stage20ParamKeyField3EarlyPrefix + "not-hex" + splitStage20ParamKeyField3Stage20Suffix,
		stage20ParamKeyField3EarlyPrefix + "cc635276",
	} {
		if _, err := buildPushes(badMode, ""); err == nil {
			t.Fatalf("invalid early parameterized Stage20 key mode %q built successfully, want error", badMode)
		}
	}
}

func TestSplitStage20FirstKeepaliveFollowupReleasesPendingZeroAAfterPush(t *testing.T) {
	state := &bapConnState{
		crypto:      newSessionCrypto(),
		cryptoReady: true,
	}
	serverKey := append([]byte(nil), state.crypto.key...)
	serverNonce := append([]byte(nil), state.crypto.txNonce...)
	clientCrypto := newSessionCrypto()
	conn := &recordingConn{}
	srv := &Server{
		PushMode:      splitStage20BodyKey9PushMode,
		PushTrigger:   "post-generated-ack,first-keepalive",
		PushCadence:   "burst",
		ZeroAResponse: "id0b-statusc8-token1f7-msg0-handle1-header3ffffff-sentinel-stage20-key:cc635276",
		ZeroATrigger:  "stage20-first-keepalive",
		ZeroAOrder:    "after-pushes",
	}

	minBootstrap := type4Class0MinBootstrapPushes(compactNinePayload(1, 0))
	followup := type4Class0BodyKey9FollowupPushes()

	srv.handleEncryptedFrame(conn, "test", encryptedClientBodyForTest(t, &clientCrypto, 0x0a, 3, []byte{0x01, 0xf7}), state)
	if len(conn.writes) != 1 {
		t.Fatalf("non-stage20 0x0a wrote %d frames, want immediate generated response", len(conn.writes))
	}
	if state.pendingZeroAReplies != nil || state.pendingZeroAContext != 0 {
		t.Fatalf("non-stage20 0x0a was queued: context=%d replies=%v", state.pendingZeroAContext, state.pendingZeroAReplies)
	}

	srv.handleEncryptedFrame(conn, "test", encryptedClientBodyForTest(t, &clientCrypto, 0x0c, 5, nil), state)
	if len(conn.writes) != 2+len(minBootstrap) {
		t.Fatalf("generated ack wrote %d frames, want status plus %d bootstrap pushes", len(conn.writes), len(minBootstrap))
	}

	stage20Payload := append([]byte{0x02, 0xbd, 0xe0}, bytes.Repeat([]byte{0x80}, 0x100)...)
	srv.handleEncryptedFrame(conn, "test", encryptedClientBodyForTest(t, &clientCrypto, 0x0a, 20, stage20Payload), state)
	if state.stage20ZeroARequests != 1 {
		t.Fatalf("stage20 request count = %d, want 1", state.stage20ZeroARequests)
	}
	if len(conn.writes) != 2+len(minBootstrap) {
		t.Fatalf("queued stage20 0x0a wrote %d frames, want unchanged %d", len(conn.writes), 2+len(minBootstrap))
	}
	if len(state.pendingZeroAReplies) == 0 || state.pendingZeroAContext != 20 {
		t.Fatalf("pending 0x0a response context=%d replies=%v, want queued context 20", state.pendingZeroAContext, state.pendingZeroAReplies)
	}

	srv.handleEncryptedFrame(conn, "test", encryptedClientBodyForTest(t, &clientCrypto, 0xfa, 30, nil), state)
	wantWriteCount := 2 + len(minBootstrap) + 1 + len(followup) + 1
	if len(conn.writes) != wantWriteCount {
		t.Fatalf("first keepalive wrote %d total frames, want %d", len(conn.writes), wantWriteCount)
	}
	if state.pendingZeroAReplies != nil || state.pendingZeroAContext != 0 {
		t.Fatalf("pending 0x0a response not cleared: context=%d replies=%v", state.pendingZeroAContext, state.pendingZeroAReplies)
	}

	got := decodeServerMessagesForTest(t, serverKey, serverNonce, conn.writes)
	if got[0].id != 0x0b || got[0].context != 3 {
		t.Fatalf("message 0 = id %#x context %d, want immediate non-stage20 0x0b context 3", got[0].id, got[0].context)
	}
	if got[1].id != 0x0d || got[1].context != 5 {
		t.Fatalf("message 1 = id %#x context %d, want generated-ack status context 5", got[1].id, got[1].context)
	}
	for i, push := range minBootstrap {
		msg := got[2+i]
		if msg.id != push.bapID || msg.context != uint32(i+1) {
			t.Fatalf("bootstrap message %d = id %#x context %d, want id %#x context %d",
				i, msg.id, msg.context, push.bapID, i+1)
		}
	}
	keepaliveIndex := 2 + len(minBootstrap)
	if got[keepaliveIndex].id != 0xfb || got[keepaliveIndex].context != 30 {
		t.Fatalf("keepalive status = id %#x context %d, want id 0xfb context 30", got[keepaliveIndex].id, got[keepaliveIndex].context)
	}
	for i, push := range followup {
		msg := got[keepaliveIndex+1+i]
		wantContext := uint32(len(minBootstrap) + 1 + i)
		if msg.id != push.bapID || msg.context != wantContext {
			t.Fatalf("follow-up message %d = id %#x context %d, want id %#x context %d",
				i, msg.id, msg.context, push.bapID, wantContext)
		}
	}
	last := got[len(got)-1]
	if last.id != 0x0b || last.context != 20 {
		t.Fatalf("last message = id %#x context %d, want queued 0x0b context 20", last.id, last.context)
	}
}

func TestSplitStage20Mode16ActivityPushModeSendsFollowupByTrigger(t *testing.T) {
	state := &bapConnState{
		crypto:      newSessionCrypto(),
		cryptoReady: true,
	}
	conn := &recordingConn{}
	srv := &Server{
		PushMode:    splitStage20Mode16ActivityPushMode,
		PushTrigger: "post-generated-ack,post-stage20-generated-1",
		PushCadence: "burst",
	}

	minBootstrap := type4Class0MinBootstrapPushes(compactNinePayload(1, 0))
	followup := mode16ActivityFollowupPushes()
	combined, err := buildPushes(splitStage20Mode16ActivityPushMode, "")
	if err != nil {
		t.Fatalf("%s build failed: %v", splitStage20Mode16ActivityPushMode, err)
	}
	if len(combined) != len(minBootstrap)+len(followup) {
		t.Fatalf("%s combined push count = %d, want %d", splitStage20Mode16ActivityPushMode, len(combined), len(minBootstrap)+len(followup))
	}
	if combined[len(combined)-1].bapID != 0x12d || !bytes.Equal(combined[len(combined)-1].payload, followup[0].payload) {
		t.Fatalf("%s final push is not the mode16 activity follow-up payload", splitStage20Mode16ActivityPushMode)
	}

	srv.maybeSendPush(conn, "test", state, 0x0c, 0)
	if len(state.sentPushes) != len(minBootstrap) {
		t.Fatalf("post-generated-ack sent %d pushes, want %d", len(state.sentPushes), len(minBootstrap))
	}
	for i := range minBootstrap {
		if state.sentPushes[i].bapID != minBootstrap[i].bapID || !bytes.Equal(state.sentPushes[i].payload, minBootstrap[i].payload) {
			t.Fatalf("bootstrap push %d does not match minimal bootstrap plan", i)
		}
	}

	srv.maybeSendPush(conn, "test", state, 0x0a, 0)
	if len(state.sentPushes) != len(minBootstrap) {
		t.Fatalf("non-stage20 generated request sent follow-up pushes")
	}

	srv.maybeSendPush(conn, "test", state, 0x0a, 1)
	if len(state.sentPushes) != len(minBootstrap)+len(followup) {
		t.Fatalf("stage20 generated request sent %d pushes total, want %d", len(state.sentPushes), len(minBootstrap)+len(followup))
	}
	gotFollowup := state.sentPushes[len(state.sentPushes)-1]
	if gotFollowup.bapID != 0x12d || !bytes.Equal(gotFollowup.payload, followup[0].payload) {
		t.Fatalf("stage20 follow-up push does not match mode16 activity payload")
	}

	srv.maybeSendPush(conn, "test", state, 0x0a, 2)
	if len(state.sentPushes) != len(minBootstrap)+len(followup) {
		t.Fatalf("repeated stage20 generated request resent follow-up pushes")
	}
	if len(conn.writes) != len(state.sentPushes) {
		t.Fatalf("writes = %d, sent pushes = %d", len(conn.writes), len(state.sentPushes))
	}
}

func TestSplitStage20TupleActivityPushModeSendsFollowupByTrigger(t *testing.T) {
	state := &bapConnState{
		crypto:      newSessionCrypto(),
		cryptoReady: true,
	}
	conn := &recordingConn{}
	srv := &Server{
		PushMode:    splitStage20TupleActivityPushMode,
		PushTrigger: "post-generated-ack,post-stage20-generated-1",
		PushCadence: "burst",
	}

	minBootstrap := type4Class0MinBootstrapPushes(compactNinePayload(1, 0))
	followup := stage20TupleActivityFollowupPushes()
	combined, err := buildPushes(splitStage20TupleActivityPushMode, "")
	if err != nil {
		t.Fatalf("%s build failed: %v", splitStage20TupleActivityPushMode, err)
	}
	if len(combined) != len(minBootstrap)+len(followup) {
		t.Fatalf("%s combined push count = %d, want %d", splitStage20TupleActivityPushMode, len(combined), len(minBootstrap)+len(followup))
	}
	if combined[len(combined)-1].bapID != 0x12d || !bytes.Equal(combined[len(combined)-1].payload, followup[0].payload) {
		t.Fatalf("%s final push is not the tuple activity follow-up payload", splitStage20TupleActivityPushMode)
	}
	if bytes.Equal(stage20TupleActivityPayload(), mode16ActivityPayload()) {
		t.Fatal("tuple activity payload matches baseline mode16 payload")
	}
	wantKey := []byte{
		0x70, 0x1c, 0xfa, 0x3e, 0x7f, 0x9b, 0x89, 0xaf,
		0xec, 0xba, 0xba, 0xe3, 0x40, 0xfb, 0x9d, 0x24,
		0x76, 0xfa, 0xdc, 0x9a, 0x6e, 0xf5, 0x05, 0x1c,
		0xf1, 0xc2, 0xf4, 0xc2, 0xbc, 0xc0, 0xc4, 0x46,
		0x00, 0x00, 0x00, 0x24,
	}
	if !bytes.Equal(followup[0].payload[0x1a:0x3e], wantKey) {
		t.Fatalf("tuple activity key = %x, want %x", followup[0].payload[0x1a:0x3e], wantKey)
	}

	srv.maybeSendPush(conn, "test", state, 0x0c, 0)
	if len(state.sentPushes) != len(minBootstrap) {
		t.Fatalf("post-generated-ack sent %d pushes, want %d", len(state.sentPushes), len(minBootstrap))
	}

	srv.maybeSendPush(conn, "test", state, 0x0a, 1)
	if len(state.sentPushes) != len(minBootstrap)+len(followup) {
		t.Fatalf("stage20 generated request sent %d pushes total, want %d", len(state.sentPushes), len(minBootstrap)+len(followup))
	}
	gotFollowup := state.sentPushes[len(state.sentPushes)-1]
	if gotFollowup.bapID != 0x12d || !bytes.Equal(gotFollowup.payload, followup[0].payload) {
		t.Fatalf("stage20 follow-up push does not match tuple activity payload")
	}
}

func TestSplitStage20BindGatePushModeSendsFollowupByTrigger(t *testing.T) {
	state := &bapConnState{
		crypto:      newSessionCrypto(),
		cryptoReady: true,
	}
	conn := &recordingConn{}
	srv := &Server{
		PushMode:    splitStage20BindGatePushMode,
		PushTrigger: "post-generated-ack,post-stage20-generated-1",
		PushCadence: "burst",
	}

	minBootstrap := type4Class0MinBootstrapPushes(compactNinePayload(1, 0))
	followup := stage20BindGateFollowupPushes()
	combined, err := buildPushes(splitStage20BindGatePushMode, "")
	if err != nil {
		t.Fatalf("%s build failed: %v", splitStage20BindGatePushMode, err)
	}
	if len(combined) != len(minBootstrap)+len(followup) {
		t.Fatalf("%s combined push count = %d, want %d", splitStage20BindGatePushMode, len(combined), len(minBootstrap)+len(followup))
	}
	if combined[len(combined)-1].bapID != 0x14 || !bytes.Equal(combined[len(combined)-1].payload, followup[0].payload) {
		t.Fatalf("%s final push is not the 0x14 bind gate follow-up payload", splitStage20BindGatePushMode)
	}
	if len(followup[0].payload) != 9 || followup[0].payload[0] != 0 || binary.BigEndian.Uint32(followup[0].payload[1:5]) != 0 || binary.BigEndian.Uint32(followup[0].payload[5:9]) != 0 {
		t.Fatalf("bind gate follow-up payload = %x, want compact kind 0 value 0", followup[0].payload)
	}
	if !isSplitStage20PushMode(splitStage20BindGatePushMode) {
		t.Fatalf("%s is not classified as a split Stage20 mode", splitStage20BindGatePushMode)
	}

	srv.maybeSendPush(conn, "test", state, 0x0c, 0)
	if len(state.sentPushes) != len(minBootstrap) {
		t.Fatalf("post-generated-ack sent %d pushes, want %d", len(state.sentPushes), len(minBootstrap))
	}

	srv.maybeSendPush(conn, "test", state, 0x0a, 1)
	if len(state.sentPushes) != len(minBootstrap)+len(followup) {
		t.Fatalf("stage20 generated request sent %d pushes total, want %d", len(state.sentPushes), len(minBootstrap)+len(followup))
	}
	gotFollowup := state.sentPushes[len(state.sentPushes)-1]
	if gotFollowup.bapID != 0x14 || !bytes.Equal(gotFollowup.payload, followup[0].payload) {
		t.Fatalf("stage20 follow-up push does not match 0x14 bind gate payload")
	}
}

func TestStage20Row0008Then14BindPushModeSendsEarlyRow0008ThenBindFollowupByTrigger(t *testing.T) {
	state := &bapConnState{
		crypto:      newSessionCrypto(),
		cryptoReady: true,
	}
	conn := &recordingConn{}
	srv := &Server{
		PushMode:    stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinActiveRow0008KeyThen14BindPushMode,
		PushTrigger: "post-generated-ack,first-keepalive",
		PushCadence: "burst",
	}

	early := stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinActiveRow0008KeyEarlyPushes()
	followup := stage20BindGateFollowupPushes()
	combined, err := buildPushes(stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinActiveRow0008KeyThen14BindPushMode, "")
	if err != nil {
		t.Fatalf("%s build failed: %v", stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinActiveRow0008KeyThen14BindPushMode, err)
	}
	if len(combined) != len(early)+len(followup) {
		t.Fatalf("%s combined push count = %d, want %d", stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinActiveRow0008KeyThen14BindPushMode, len(combined), len(early)+len(followup))
	}
	for i := range early {
		if combined[i].bapID != early[i].bapID || !bytes.Equal(combined[i].payload, early[i].payload) {
			t.Fatalf("%s combined push %d does not match expected row0008 early payload", stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinActiveRow0008KeyThen14BindPushMode, i)
		}
	}
	if combined[len(combined)-1].bapID != 0x14 || !bytes.Equal(combined[len(combined)-1].payload, followup[0].payload) {
		t.Fatalf("%s final push is not the 0x14 bind gate follow-up payload", stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinActiveRow0008KeyThen14BindPushMode)
	}
	if !isSplitStage20PushMode(stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinActiveRow0008KeyThen14BindPushMode) {
		t.Fatalf("%s is not classified as a split Stage20 mode", stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinActiveRow0008KeyThen14BindPushMode)
	}

	srv.maybeSendPush(conn, "test", state, 0x0c, 0)
	if len(state.sentPushes) != len(early) {
		t.Fatalf("post-generated-ack sent %d pushes, want %d", len(state.sentPushes), len(early))
	}
	for i := range early {
		if state.sentPushes[i].bapID != early[i].bapID || !bytes.Equal(state.sentPushes[i].payload, early[i].payload) {
			t.Fatalf("post-generated-ack push %d does not match expected row0008 early payload", i)
		}
	}

	srv.maybeSendPush(conn, "test", state, 0xfa, 0)
	if len(state.sentPushes) != len(early)+len(followup) {
		t.Fatalf("first keepalive sent %d pushes total, want %d", len(state.sentPushes), len(early)+len(followup))
	}
	gotFollowup := state.sentPushes[len(state.sentPushes)-1]
	if gotFollowup.bapID != 0x14 || !bytes.Equal(gotFollowup.payload, followup[0].payload) {
		t.Fatalf("first keepalive follow-up push does not match 0x14 bind gate payload")
	}

	if !triggerSpecificPushPlansComplete(stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinActiveRow0008KeyThen14BindPushMode, srv.PushTrigger, state) {
		t.Fatalf("%s did not mark both trigger-specific plans complete", stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinActiveRow0008KeyThen14BindPushMode)
	}
}

func TestStage20Row0008Then14BindPushModeCanDeferBindUntilSecondKeepalive(t *testing.T) {
	state := &bapConnState{
		crypto:      newSessionCrypto(),
		cryptoReady: true,
	}
	conn := &recordingConn{}
	srv := &Server{
		PushMode:    stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinActiveRow0008KeyThen14BindPushMode,
		PushTrigger: "post-generated-ack,post-keepalive-2",
		PushCadence: "burst",
	}

	early := stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinActiveRow0008KeyEarlyPushes()
	followup := stage20BindGateFollowupPushes()

	srv.maybeSendPush(conn, "test", state, 0x0c, 0)
	if len(state.sentPushes) != len(early) {
		t.Fatalf("post-generated-ack sent %d pushes, want %d", len(state.sentPushes), len(early))
	}

	state.keepaliveRequests = 1
	srv.maybeSendPush(conn, "test", state, 0xfa, 0)
	if len(state.sentPushes) != len(early) {
		t.Fatalf("first keepalive sent %d pushes total, want still %d", len(state.sentPushes), len(early))
	}

	state.keepaliveRequests = 2
	srv.maybeSendPush(conn, "test", state, 0xfa, 0)
	if len(state.sentPushes) != len(early)+len(followup) {
		t.Fatalf("second keepalive sent %d pushes total, want %d", len(state.sentPushes), len(early)+len(followup))
	}
	gotFollowup := state.sentPushes[len(state.sentPushes)-1]
	if gotFollowup.bapID != 0x14 || !bytes.Equal(gotFollowup.payload, followup[0].payload) {
		t.Fatalf("second keepalive follow-up push does not match 0x14 bind gate payload")
	}

	if !triggerSpecificPushPlansComplete(stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinActiveRow0008KeyThen14BindPushMode, srv.PushTrigger, state) {
		t.Fatalf("%s did not mark delayed keepalive plans complete", stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinActiveRow0008KeyThen14BindPushMode)
	}
}

func TestStage20Row0008ActiveLink21Then14BindPushModeCanDeferBindUntilSecondKeepalive(t *testing.T) {
	state := &bapConnState{
		crypto:      newSessionCrypto(),
		cryptoReady: true,
	}
	conn := &recordingConn{}
	srv := &Server{
		PushMode:    stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinActiveRow0008Link21KeyThen14BindPushMode,
		PushTrigger: "post-generated-ack,post-keepalive-2",
		PushCadence: "burst",
	}

	early := stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinActiveRow0008Link21KeyEarlyPushes()
	followup := stage20BindGateFollowupPushes()
	combined, err := buildPushes(stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinActiveRow0008Link21KeyThen14BindPushMode, "")
	if err != nil {
		t.Fatalf("%s build failed: %v", stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinActiveRow0008Link21KeyThen14BindPushMode, err)
	}
	if len(combined) != len(early)+len(followup) {
		t.Fatalf("%s combined push count = %d, want %d", stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinActiveRow0008Link21KeyThen14BindPushMode, len(combined), len(early)+len(followup))
	}
	for i := range early {
		if combined[i].bapID != early[i].bapID || !bytes.Equal(combined[i].payload, early[i].payload) {
			t.Fatalf("%s combined push %d does not match expected row0008/link21 early payload", stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinActiveRow0008Link21KeyThen14BindPushMode, i)
		}
	}
	if combined[len(combined)-1].bapID != 0x14 || !bytes.Equal(combined[len(combined)-1].payload, followup[0].payload) {
		t.Fatalf("%s final push is not the 0x14 bind gate follow-up payload", stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinActiveRow0008Link21KeyThen14BindPushMode)
	}
	if !isSplitStage20PushMode(stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinActiveRow0008Link21KeyThen14BindPushMode) {
		t.Fatalf("%s is not classified as a split Stage20 mode", stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinActiveRow0008Link21KeyThen14BindPushMode)
	}

	srv.maybeSendPush(conn, "test", state, 0x0c, 0)
	if len(state.sentPushes) != len(early) {
		t.Fatalf("post-generated-ack sent %d pushes, want %d", len(state.sentPushes), len(early))
	}

	state.keepaliveRequests = 1
	srv.maybeSendPush(conn, "test", state, 0xfa, 0)
	if len(state.sentPushes) != len(early) {
		t.Fatalf("first keepalive sent %d pushes total, want still %d", len(state.sentPushes), len(early))
	}

	state.keepaliveRequests = 2
	srv.maybeSendPush(conn, "test", state, 0xfa, 0)
	if len(state.sentPushes) != len(early)+len(followup) {
		t.Fatalf("second keepalive sent %d pushes total, want %d", len(state.sentPushes), len(early)+len(followup))
	}
	gotFollowup := state.sentPushes[len(state.sentPushes)-1]
	if gotFollowup.bapID != 0x14 || !bytes.Equal(gotFollowup.payload, followup[0].payload) {
		t.Fatalf("second keepalive follow-up push does not match 0x14 bind gate payload")
	}

	if !triggerSpecificPushPlansComplete(stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinActiveRow0008Link21KeyThen14BindPushMode, srv.PushTrigger, state) {
		t.Fatalf("%s did not mark delayed keepalive plans complete", stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinActiveRow0008Link21KeyThen14BindPushMode)
	}
}

func TestStage20Source7Row0008ActiveLink21RootSourceThen14BindPushModeCanDeferBindUntilSecondKeepalive(t *testing.T) {
	state := &bapConnState{
		crypto:      newSessionCrypto(),
		cryptoReady: true,
	}
	conn := &recordingConn{}
	srv := &Server{
		PushMode:    stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyThen14BindPushMode,
		PushTrigger: "post-generated-ack,post-keepalive-2",
		PushCadence: "burst",
	}

	early := stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyEarlyPushes()
	followup := stage20BindGateFollowupPushes()
	combined, err := buildPushes(stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyThen14BindPushMode, "")
	if err != nil {
		t.Fatalf("%s build failed: %v", stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyThen14BindPushMode, err)
	}
	if len(combined) != len(early)+len(followup) {
		t.Fatalf("%s combined push count = %d, want %d", stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyThen14BindPushMode, len(combined), len(early)+len(followup))
	}
	for i := range early {
		if combined[i].bapID != early[i].bapID || !bytes.Equal(combined[i].payload, early[i].payload) {
			t.Fatalf("%s combined push %d does not match expected combined early payload", stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyThen14BindPushMode, i)
		}
	}
	if combined[len(combined)-1].bapID != 0x14 || !bytes.Equal(combined[len(combined)-1].payload, followup[0].payload) {
		t.Fatalf("%s final push is not the 0x14 bind gate follow-up payload", stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyThen14BindPushMode)
	}
	if !isSplitStage20PushMode(stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyThen14BindPushMode) {
		t.Fatalf("%s is not classified as a split Stage20 mode", stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyThen14BindPushMode)
	}

	srv.maybeSendPush(conn, "test", state, 0x0c, 0)
	if len(state.sentPushes) != len(early) {
		t.Fatalf("post-generated-ack sent %d pushes, want %d", len(state.sentPushes), len(early))
	}

	state.keepaliveRequests = 1
	srv.maybeSendPush(conn, "test", state, 0xfa, 0)
	if len(state.sentPushes) != len(early) {
		t.Fatalf("first keepalive sent %d pushes total, want still %d", len(state.sentPushes), len(early))
	}

	state.keepaliveRequests = 2
	srv.maybeSendPush(conn, "test", state, 0xfa, 0)
	if len(state.sentPushes) != len(early)+len(followup) {
		t.Fatalf("second keepalive sent %d pushes total, want %d", len(state.sentPushes), len(early)+len(followup))
	}
	gotFollowup := state.sentPushes[len(state.sentPushes)-1]
	if gotFollowup.bapID != 0x14 || !bytes.Equal(gotFollowup.payload, followup[0].payload) {
		t.Fatalf("second keepalive follow-up push does not match 0x14 bind gate payload")
	}

	if !triggerSpecificPushPlansComplete(stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyThen14BindPushMode, srv.PushTrigger, state) {
		t.Fatalf("%s did not mark delayed keepalive plans complete", stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyThen14BindPushMode)
	}
}

func TestStage20Source7Row0008ActiveLink21RootSourceThen14ClearPushModeSendsClearGateFollowupByStage20Trigger(t *testing.T) {
	state := &bapConnState{
		crypto:      newSessionCrypto(),
		cryptoReady: true,
	}
	conn := &recordingConn{}
	srv := &Server{
		PushMode:    stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyThen14ClearPushMode,
		PushTrigger: "post-generated-ack,post-stage20-generated-1",
		PushCadence: "burst",
	}

	early := stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyEarlyPushes()
	followup := stage20ClearGateFollowupPushes()
	combined, err := buildPushes(stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyThen14ClearPushMode, "")
	if err != nil {
		t.Fatalf("%s build failed: %v", stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyThen14ClearPushMode, err)
	}
	if len(combined) != len(early)+len(followup) {
		t.Fatalf("%s combined push count = %d, want %d", stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyThen14ClearPushMode, len(combined), len(early)+len(followup))
	}
	if combined[len(combined)-1].bapID != 0x14 || !bytes.Equal(combined[len(combined)-1].payload, followup[0].payload) {
		t.Fatalf("%s final push is not the 0x14 clear gate follow-up payload", stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyThen14ClearPushMode)
	}
	if payload := followup[0].payload; len(payload) != 9 || payload[0] != 1 || binary.BigEndian.Uint32(payload[1:5]) != 0 || binary.BigEndian.Uint32(payload[5:9]) != 0 {
		t.Fatalf("clear gate follow-up payload = %x, want compact kind 1 value 0", followup[0].payload)
	}
	if !isSplitStage20PushMode(stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyThen14ClearPushMode) {
		t.Fatalf("%s is not classified as a split Stage20 mode", stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyThen14ClearPushMode)
	}

	srv.maybeSendPush(conn, "test", state, 0x0c, 0)
	if len(state.sentPushes) != len(early) {
		t.Fatalf("post-generated-ack sent %d pushes, want %d", len(state.sentPushes), len(early))
	}

	srv.maybeSendPush(conn, "test", state, 0x0a, 1)
	if len(state.sentPushes) != len(early)+len(followup) {
		t.Fatalf("stage20 generated request sent %d pushes total, want %d", len(state.sentPushes), len(early)+len(followup))
	}
	gotFollowup := state.sentPushes[len(state.sentPushes)-1]
	if gotFollowup.bapID != 0x14 || !bytes.Equal(gotFollowup.payload, followup[0].payload) {
		t.Fatalf("stage20 follow-up push does not match 0x14 clear gate payload")
	}

	if !triggerSpecificPushPlansComplete(stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyThen14ClearPushMode, srv.PushTrigger, state) {
		t.Fatalf("%s did not mark stage20 generated plans complete", stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyThen14ClearPushMode)
	}
}

func TestStage20BranchOnlySource7Row0008ActiveLink21RootSourceProfileCompleteThen14ClearPushMode(t *testing.T) {
	state := &bapConnState{
		crypto:      newSessionCrypto(),
		cryptoReady: true,
	}
	conn := &recordingConn{}
	mode := stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyProfileCompleteThen14ClearPushMode
	srv := &Server{
		PushMode:    mode,
		PushTrigger: "post-generated-ack,post-stage20-generated-1",
		PushCadence: "burst",
	}

	baseEarly := stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyEarlyPushes()
	early := stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyProfileCompleteEarlyPushes()
	followup := stage20ClearGateFollowupPushes()
	combined, err := buildPushes(mode, "")
	if err != nil {
		t.Fatalf("%s build failed: %v", mode, err)
	}
	if len(combined) != len(early)+len(followup) {
		t.Fatalf("%s combined push count = %d, want %d", mode, len(combined), len(early)+len(followup))
	}
	for i := range early {
		if combined[i].bapID != early[i].bapID || !bytes.Equal(combined[i].payload, early[i].payload) {
			t.Fatalf("%s combined early push %d differs from profilecomplete branch-only early plan", mode, i)
		}
	}
	if early[0].bapID != baseEarly[0].bapID || !bytes.Equal(early[0].payload, profileSetupCompletePayload()) {
		t.Fatalf("%s first profile payload is not setup-complete", mode)
	}
	for i := 1; i < len(early); i++ {
		if early[i].bapID != baseEarly[i].bapID || !bytes.Equal(early[i].payload, baseEarly[i].payload) {
			t.Fatalf("%s early push %d differs from branch-only baseline", mode, i)
		}
	}
	if combined[len(combined)-1].bapID != 0x14 || !bytes.Equal(combined[len(combined)-1].payload, followup[0].payload) {
		t.Fatalf("%s final push is not the 0x14 clear gate follow-up payload", mode)
	}
	if payload := followup[0].payload; len(payload) != 9 || payload[0] != 1 || binary.BigEndian.Uint32(payload[1:5]) != 0 || binary.BigEndian.Uint32(payload[5:9]) != 0 {
		t.Fatalf("clear gate follow-up payload = %x, want compact kind 1 value 0", followup[0].payload)
	}
	if !isSplitStage20PushMode(mode) {
		t.Fatalf("%s is not classified as a split Stage20 mode", mode)
	}
	listed := false
	for _, known := range KnownPushModes() {
		if known == mode {
			listed = true
			break
		}
	}
	if !listed {
		t.Fatalf("%s is missing from KnownPushModes", mode)
	}

	srv.maybeSendPush(conn, "test", state, 0x0c, 0)
	if len(state.sentPushes) != len(early) {
		t.Fatalf("post-generated-ack sent %d pushes, want %d", len(state.sentPushes), len(early))
	}
	if !bytes.Equal(state.sentPushes[0].payload, profileSetupCompletePayload()) {
		t.Fatalf("post-generated-ack first profile payload is not setup-complete")
	}

	srv.maybeSendPush(conn, "test", state, 0x0a, 1)
	if len(state.sentPushes) != len(early)+len(followup) {
		t.Fatalf("stage20 generated request sent %d pushes total, want %d", len(state.sentPushes), len(early)+len(followup))
	}
	gotFollowup := state.sentPushes[len(state.sentPushes)-1]
	if gotFollowup.bapID != 0x14 || !bytes.Equal(gotFollowup.payload, followup[0].payload) {
		t.Fatalf("stage20 follow-up push does not match 0x14 clear gate payload")
	}

	if !triggerSpecificPushPlansComplete(mode, srv.PushTrigger, state) {
		t.Fatalf("%s did not mark stage20 generated plans complete", mode)
	}
}

func TestStage20SelectorTokensSource7Row0008ActiveLink21RootSourceThen14ClearPushModeSendsClearGateFollowupByStage20Trigger(t *testing.T) {
	state := &bapConnState{
		crypto:      newSessionCrypto(),
		cryptoReady: true,
	}
	conn := &recordingConn{}
	srv := &Server{
		PushMode:    stage20RouteBits4C4ERouteBranchKeysSelectorTokensRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyThen14ClearPushMode,
		PushTrigger: "post-generated-ack,post-stage20-generated-1",
		PushCadence: "burst",
	}

	early := stage20RouteBits4C4ERouteBranchKeysSelectorTokensRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyEarlyPushes()
	followup := stage20ClearGateFollowupPushes()
	combined, err := buildPushes(stage20RouteBits4C4ERouteBranchKeysSelectorTokensRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyThen14ClearPushMode, "")
	if err != nil {
		t.Fatalf("%s build failed: %v", stage20RouteBits4C4ERouteBranchKeysSelectorTokensRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyThen14ClearPushMode, err)
	}
	if len(combined) != len(early)+len(followup) {
		t.Fatalf("%s combined push count = %d, want %d", stage20RouteBits4C4ERouteBranchKeysSelectorTokensRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyThen14ClearPushMode, len(combined), len(early)+len(followup))
	}
	if combined[len(combined)-1].bapID != 0x14 || !bytes.Equal(combined[len(combined)-1].payload, followup[0].payload) {
		t.Fatalf("%s final push is not the 0x14 clear gate follow-up payload", stage20RouteBits4C4ERouteBranchKeysSelectorTokensRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyThen14ClearPushMode)
	}
	if !isSplitStage20PushMode(stage20RouteBits4C4ERouteBranchKeysSelectorTokensRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyThen14ClearPushMode) {
		t.Fatalf("%s is not classified as a split Stage20 mode", stage20RouteBits4C4ERouteBranchKeysSelectorTokensRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyThen14ClearPushMode)
	}

	srv.maybeSendPush(conn, "test", state, 0x0c, 0)
	if len(state.sentPushes) != len(early) {
		t.Fatalf("post-generated-ack sent %d pushes, want %d", len(state.sentPushes), len(early))
	}

	srv.maybeSendPush(conn, "test", state, 0x0a, 1)
	if len(state.sentPushes) != len(early)+len(followup) {
		t.Fatalf("stage20 generated request sent %d pushes total, want %d", len(state.sentPushes), len(early)+len(followup))
	}
	gotFollowup := state.sentPushes[len(state.sentPushes)-1]
	if gotFollowup.bapID != 0x14 || !bytes.Equal(gotFollowup.payload, followup[0].payload) {
		t.Fatalf("stage20 follow-up push does not match 0x14 clear gate payload")
	}

	if !triggerSpecificPushPlansComplete(stage20RouteBits4C4ERouteBranchKeysSelectorTokensRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyThen14ClearPushMode, srv.PushTrigger, state) {
		t.Fatalf("%s did not mark stage20 generated plans complete", stage20RouteBits4C4ERouteBranchKeysSelectorTokensRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyThen14ClearPushMode)
	}
}

func TestStage20RoutePackageSource7Row0008ActiveLink21RootSourceThen14ClearPushModeSendsClearGateFollowupByStage20Trigger(t *testing.T) {
	state := &bapConnState{
		crypto:      newSessionCrypto(),
		cryptoReady: true,
	}
	conn := &recordingConn{}
	srv := &Server{
		PushMode:    stage20RouteBits4C4ERouteAndPackageRowKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyThen14ClearPushMode,
		PushTrigger: "post-generated-ack,post-stage20-generated-1",
		PushCadence: "burst",
	}

	early := stage20RouteBits4C4ERouteAndPackageRowKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyEarlyPushes()
	followup := stage20ClearGateFollowupPushes()
	combined, err := buildPushes(stage20RouteBits4C4ERouteAndPackageRowKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyThen14ClearPushMode, "")
	if err != nil {
		t.Fatalf("%s build failed: %v", stage20RouteBits4C4ERouteAndPackageRowKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyThen14ClearPushMode, err)
	}
	if len(combined) != len(early)+len(followup) {
		t.Fatalf("%s combined push count = %d, want %d", stage20RouteBits4C4ERouteAndPackageRowKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyThen14ClearPushMode, len(combined), len(early)+len(followup))
	}
	if combined[len(combined)-1].bapID != 0x14 || !bytes.Equal(combined[len(combined)-1].payload, followup[0].payload) {
		t.Fatalf("%s final push is not the 0x14 clear gate follow-up payload", stage20RouteBits4C4ERouteAndPackageRowKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyThen14ClearPushMode)
	}
	if !isSplitStage20PushMode(stage20RouteBits4C4ERouteAndPackageRowKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyThen14ClearPushMode) {
		t.Fatalf("%s is not classified as a split Stage20 mode", stage20RouteBits4C4ERouteAndPackageRowKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyThen14ClearPushMode)
	}

	srv.maybeSendPush(conn, "test", state, 0x0c, 0)
	if len(state.sentPushes) != len(early) {
		t.Fatalf("post-generated-ack sent %d pushes, want %d", len(state.sentPushes), len(early))
	}

	srv.maybeSendPush(conn, "test", state, 0x0a, 1)
	if len(state.sentPushes) != len(early)+len(followup) {
		t.Fatalf("stage20 generated request sent %d pushes total, want %d", len(state.sentPushes), len(early)+len(followup))
	}
	gotFollowup := state.sentPushes[len(state.sentPushes)-1]
	if gotFollowup.bapID != 0x14 || !bytes.Equal(gotFollowup.payload, followup[0].payload) {
		t.Fatalf("stage20 follow-up push does not match 0x14 clear gate payload")
	}

	if !triggerSpecificPushPlansComplete(stage20RouteBits4C4ERouteAndPackageRowKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyThen14ClearPushMode, srv.PushTrigger, state) {
		t.Fatalf("%s did not mark stage20 generated plans complete", stage20RouteBits4C4ERouteAndPackageRowKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyThen14ClearPushMode)
	}
}

func TestStage20RoutePackageSource7Row0008ActiveLink21RootSourceProfileCompleteThen14ClearPushMode(t *testing.T) {
	state := &bapConnState{
		crypto:      newSessionCrypto(),
		cryptoReady: true,
	}
	conn := &recordingConn{}
	srv := &Server{
		PushMode:    stage20RouteBits4C4ERouteAndPackageRowKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyProfileCompleteThen14ClearPushMode,
		PushTrigger: "post-generated-ack,post-stage20-generated-1",
		PushCadence: "burst",
	}

	baseEarly := stage20RouteBits4C4ERouteAndPackageRowKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyEarlyPushes()
	early := stage20RouteBits4C4ERouteAndPackageRowKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyProfileCompleteEarlyPushes()
	followup := stage20ClearGateFollowupPushes()
	combined, err := buildPushes(stage20RouteBits4C4ERouteAndPackageRowKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyProfileCompleteThen14ClearPushMode, "")
	if err != nil {
		t.Fatalf("%s build failed: %v", stage20RouteBits4C4ERouteAndPackageRowKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyProfileCompleteThen14ClearPushMode, err)
	}
	if len(combined) != len(early)+len(followup) {
		t.Fatalf("%s combined push count = %d, want %d", stage20RouteBits4C4ERouteAndPackageRowKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyProfileCompleteThen14ClearPushMode, len(combined), len(early)+len(followup))
	}
	if !bytes.Equal(early[0].payload, profileSetupCompletePayload()) {
		t.Fatalf("%s first profile payload is not setup-complete", stage20RouteBits4C4ERouteAndPackageRowKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyProfileCompleteThen14ClearPushMode)
	}
	for i := 1; i < len(early); i++ {
		if early[i].bapID != baseEarly[i].bapID || !bytes.Equal(early[i].payload, baseEarly[i].payload) {
			t.Fatalf("%s early push %d differs from baseline", stage20RouteBits4C4ERouteAndPackageRowKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyProfileCompleteThen14ClearPushMode, i)
		}
	}
	if combined[len(combined)-1].bapID != 0x14 || !bytes.Equal(combined[len(combined)-1].payload, followup[0].payload) {
		t.Fatalf("%s final push is not the 0x14 clear gate follow-up payload", stage20RouteBits4C4ERouteAndPackageRowKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyProfileCompleteThen14ClearPushMode)
	}
	if !isSplitStage20PushMode(stage20RouteBits4C4ERouteAndPackageRowKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyProfileCompleteThen14ClearPushMode) {
		t.Fatalf("%s is not classified as a split Stage20 mode", stage20RouteBits4C4ERouteAndPackageRowKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyProfileCompleteThen14ClearPushMode)
	}

	srv.maybeSendPush(conn, "test", state, 0x0c, 0)
	if len(state.sentPushes) != len(early) {
		t.Fatalf("post-generated-ack sent %d pushes, want %d", len(state.sentPushes), len(early))
	}
	if !bytes.Equal(state.sentPushes[0].payload, profileSetupCompletePayload()) {
		t.Fatalf("post-generated-ack first profile payload is not setup-complete")
	}

	srv.maybeSendPush(conn, "test", state, 0x0a, 1)
	if len(state.sentPushes) != len(early)+len(followup) {
		t.Fatalf("stage20 generated request sent %d pushes total, want %d", len(state.sentPushes), len(early)+len(followup))
	}
	gotFollowup := state.sentPushes[len(state.sentPushes)-1]
	if gotFollowup.bapID != 0x14 || !bytes.Equal(gotFollowup.payload, followup[0].payload) {
		t.Fatalf("stage20 follow-up push does not match 0x14 clear gate payload")
	}

	if !triggerSpecificPushPlansComplete(stage20RouteBits4C4ERouteAndPackageRowKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyProfileCompleteThen14ClearPushMode, srv.PushTrigger, state) {
		t.Fatalf("%s did not mark stage20 generated plans complete", stage20RouteBits4C4ERouteAndPackageRowKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyProfileCompleteThen14ClearPushMode)
	}
}

func TestStage20RoutePackageSelectorTokensSource7Row0008ActiveLink21RootSourceProfileCompleteThen14ClearPushMode(t *testing.T) {
	state := &bapConnState{
		crypto:      newSessionCrypto(),
		cryptoReady: true,
	}
	conn := &recordingConn{}
	mode := stage20RouteBits4C4ERouteAndPackageRowKeysSelectorTokensRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyProfileCompleteThen14ClearPushMode
	srv := &Server{
		PushMode:    mode,
		PushTrigger: "post-generated-ack,post-stage20-generated-1",
		PushCadence: "burst",
	}

	minBootstrap := type4Class0MinBootstrapPushes(compactNinePayload(1, 0))
	minBootstrap[0].payload = profileSetupCompletePayload()
	routeBits := type4Class0RouteBits4C4EFollowupPushes()
	routePackageRows := splitStage20RouteAndPackageRowKeysFollowupPushes()
	selectorTokenRows := splitStage20SelectorTokenKeysFollowupPushes()
	routeRows := splitStage20RouteRow2DKeysMinFollowupPushes()
	source7Rows := splitStage20RouteRow2DSource7KeysFollowupPushes()
	row0008Rows := splitStage20RouteRow2DActiveRow0008MissingKeysFollowupPushes()
	link21Rows := splitStage20ActiveLink21KeysFollowupPushes()
	rootSourceRows := splitStage20ActiveRootSourceKeysFollowupPushes()

	early := append([]appPush{}, minBootstrap...)
	early = append(early, routeBits...)
	early = append(early, routePackageRows...)
	selectorOffset := len(early)
	early = append(early, selectorTokenRows...)
	early = append(early, routeRows...)
	early = append(early, source7Rows...)
	early = append(early, row0008Rows...)
	early = append(early, link21Rows...)
	early = append(early, rootSourceRows...)
	followup := stage20ClearGateFollowupPushes()

	baseEarly := stage20RouteBits4C4ERouteAndPackageRowKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyProfileCompleteEarlyPushes()
	if len(early) != len(baseEarly)+len(selectorTokenRows) {
		t.Fatalf("%s early push count = %d, want baseline %d + selector tokens %d", mode, len(early), len(baseEarly), len(selectorTokenRows))
	}
	if len(selectorTokenRows) != len(splitStage20SelectorTokenKeys)*2 {
		t.Fatalf("selector token push count = %d, want two pushes per key", len(selectorTokenRows))
	}

	combined, err := buildPushes(mode, "")
	if err != nil {
		t.Fatalf("%s build failed: %v", mode, err)
	}
	if len(combined) != len(early)+len(followup) {
		t.Fatalf("%s combined push count = %d, want %d", mode, len(combined), len(early)+len(followup))
	}
	for i := range early {
		if combined[i].bapID != early[i].bapID || !bytes.Equal(combined[i].payload, early[i].payload) {
			t.Fatalf("%s early push %d differs from selector-token plan", mode, i)
		}
	}
	if !bytes.Equal(early[0].payload, profileSetupCompletePayload()) {
		t.Fatalf("%s first profile payload is not setup-complete", mode)
	}

	firstSelectorTokenPayload := early[selectorOffset+1].payload
	if got := binary.BigEndian.Uint64(firstSelectorTokenPayload[29:37]); got != splitStage20SelectorTokenKeys[0] {
		t.Fatalf("%s first selector-token child key = %#x, want %#x", mode, got, splitStage20SelectorTokenKeys[0])
	}
	if wantBody := type4Class0BodyForKey(splitStage20SelectorTokenKeys[0], type4Class0BodyOptions{field3Stage20ReqSiblingValues01705Both: true}); !bytes.Equal(firstSelectorTokenPayload[41:], wantBody) {
		t.Fatalf("%s first selector-token child body does not match keyed field3 Stage20 body", mode)
	}
	if combined[len(combined)-1].bapID != 0x14 || !bytes.Equal(combined[len(combined)-1].payload, followup[0].payload) {
		t.Fatalf("%s final push is not the 0x14 clear gate follow-up payload", mode)
	}
	if !isSplitStage20PushMode(mode) {
		t.Fatalf("%s is not classified as a split Stage20 mode", mode)
	}

	srv.maybeSendPush(conn, "test", state, 0x0c, 0)
	if len(state.sentPushes) != len(early) {
		t.Fatalf("post-generated-ack sent %d pushes, want %d", len(state.sentPushes), len(early))
	}

	srv.maybeSendPush(conn, "test", state, 0x0a, 1)
	if len(state.sentPushes) != len(early)+len(followup) {
		t.Fatalf("stage20 generated request sent %d pushes total, want %d", len(state.sentPushes), len(early)+len(followup))
	}
	gotFollowup := state.sentPushes[len(state.sentPushes)-1]
	if gotFollowup.bapID != 0x14 || !bytes.Equal(gotFollowup.payload, followup[0].payload) {
		t.Fatalf("stage20 follow-up push does not match 0x14 clear gate payload")
	}

	if !triggerSpecificPushPlansComplete(mode, srv.PushTrigger, state) {
		t.Fatalf("%s did not mark stage20 generated plans complete", mode)
	}
}

func assertStage20Source7ChildrenSnapshot(t *testing.T, mode string, payload []byte, parentKey uint64) {
	t.Helper()

	if len(payload) < 25 {
		t.Fatalf("%s synthetic payload len = %d, want at least 25", mode, len(payload))
	}
	if got := binary.BigEndian.Uint32(payload[0:4]); got != 1 {
		t.Fatalf("%s synthetic record count = %#x, want 1", mode, got)
	}
	if got := binary.BigEndian.Uint32(payload[4:8]); got != 4 {
		t.Fatalf("%s synthetic parent type = %#x, want 4", mode, got)
	}
	if got := binary.BigEndian.Uint64(payload[8:16]); got != parentKey {
		t.Fatalf("%s synthetic parent key = %#x, want %#x", mode, got, parentKey)
	}
	if got := binary.BigEndian.Uint32(payload[16:20]); got != 2 {
		t.Fatalf("%s synthetic sequence = %#x, want 2", mode, got)
	}
	if got := payload[20]; got != 1 {
		t.Fatalf("%s synthetic flags = %#x, want apply flag 1", mode, got)
	}
	if got := int(binary.BigEndian.Uint32(payload[21:25])); got != len(splitStage20RouteRow2DSource7Keys) {
		t.Fatalf("%s synthetic child count = %d, want source7 count %d", mode, got, len(splitStage20RouteRow2DSource7Keys))
	}
	offset := 25
	for i, key := range splitStage20RouteRow2DSource7Keys {
		if offset+16 > len(payload) {
			t.Fatalf("%s synthetic child %d header overruns payload", mode, i)
		}
		if got := binary.BigEndian.Uint32(payload[offset : offset+4]); got != type4Class0ChildHeaderToken {
			t.Fatalf("%s synthetic child %d type = %#x, want %#x", mode, i, got, type4Class0ChildHeaderToken)
		}
		if got := binary.BigEndian.Uint64(payload[offset+4 : offset+12]); got != key {
			t.Fatalf("%s synthetic child %d key = %#x, want source7 key %#x", mode, i, got, key)
		}
		childLen := int(binary.BigEndian.Uint32(payload[offset+12 : offset+16]))
		if offset+16+childLen > len(payload) {
			t.Fatalf("%s synthetic child %d body overruns payload", mode, i)
		}
		wantBody := type4Class0BodyForKey(key, type4Class0BodyOptions{field3Stage20ReqSiblingValues01705Both: true})
		if childLen != len(wantBody) || !bytes.Equal(payload[offset+16:offset+16+childLen], wantBody) {
			t.Fatalf("%s synthetic child %d body does not match source7 field3 Stage20 body", mode, i)
		}
		offset += 16 + childLen
	}
	if offset != len(payload) {
		t.Fatalf("%s synthetic payload ended at %d, want len %d", mode, offset, len(payload))
	}
}

func TestStage20ActiveRow0008ProviderListSource7ChildrenProfileCompleteThen14ClearPushMode(t *testing.T) {
	state := &bapConnState{
		crypto:      newSessionCrypto(),
		cryptoReady: true,
	}
	conn := &recordingConn{}
	mode := stage20ActiveRow0008ProviderListSource7ChildrenProfileCompleteThen14ClearPushMode
	currentFullMode := stage20RouteBits4C4ERouteAndPackageRowKeysSelectorTokensRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyProfileCompleteThen14ClearPushMode
	srv := &Server{
		PushMode:    mode,
		PushTrigger: "post-generated-ack,post-stage20-generated-1",
		PushCadence: "burst",
	}

	early := stage20RouteBits4C4ERouteAndPackageRowKeysSelectorTokensRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyProfileCompleteEarlyPushes()
	synthetic := stage20ActiveRow0008ProviderListSource7ChildrenFollowupPushes()
	clear := stage20ClearGateFollowupPushes()
	combined, err := buildPushes(mode, "")
	if err != nil {
		t.Fatalf("%s build failed: %v", mode, err)
	}
	currentFullCombined, err := buildPushes(currentFullMode, "")
	if err != nil {
		t.Fatalf("%s build failed: %v", currentFullMode, err)
	}
	if len(combined) != len(currentFullCombined)+len(synthetic) {
		t.Fatalf("%s combined push count = %d, want current-full %d + synthetic %d", mode, len(combined), len(currentFullCombined), len(synthetic))
	}
	if len(combined) != len(early)+len(synthetic)+len(clear) {
		t.Fatalf("%s combined push count = %d, want %d", mode, len(combined), len(early)+len(synthetic)+len(clear))
	}
	for i := range early {
		if combined[i].bapID != early[i].bapID || !bytes.Equal(combined[i].payload, early[i].payload) {
			t.Fatalf("%s early push %d differs from current-full profilecomplete plan", mode, i)
		}
	}
	if combined[len(early)].bapID != 0x7b || !bytes.Equal(combined[len(early)].payload, synthetic[0].payload) {
		t.Fatalf("%s first follow-up is not the synthetic active row0008 provider-list payload", mode)
	}
	if currentFullCombined[len(early)].bapID != 0x14 {
		t.Fatalf("%s current-full comparison push = %#x, want immediate 0x14 clear", currentFullMode, currentFullCombined[len(early)].bapID)
	}
	if combined[len(combined)-1].bapID != 0x14 || !bytes.Equal(combined[len(combined)-1].payload, clear[0].payload) {
		t.Fatalf("%s final push is not the 0x14 clear gate follow-up payload", mode)
	}
	if !isSplitStage20PushMode(mode) {
		t.Fatalf("%s is not classified as a split Stage20 mode", mode)
	}

	assertStage20Source7ChildrenSnapshot(t, mode, synthetic[0].payload, splitStage20ActiveRootSourceKeys[0])

	triggerPushes, planName, handled := triggerSpecificPushes(mode, "post-stage20-generated-1")
	if !handled {
		t.Fatalf("%s was not handled as a trigger-specific mode", mode)
	}
	if planName != "stage20-diagnostic-active-row0008-provider-list-source7-children-14clear-followup" {
		t.Fatalf("%s plan name = %q, want diagnostic provider-list follow-up", mode, planName)
	}
	if len(triggerPushes) != len(synthetic)+len(clear) {
		t.Fatalf("%s trigger follow-up push count = %d, want %d", mode, len(triggerPushes), len(synthetic)+len(clear))
	}

	srv.maybeSendPush(conn, "test", state, 0x0c, 0)
	if len(state.sentPushes) != len(early) {
		t.Fatalf("post-generated-ack sent %d pushes, want %d", len(state.sentPushes), len(early))
	}

	srv.maybeSendPush(conn, "test", state, 0x0a, 1)
	if len(state.sentPushes) != len(early)+len(synthetic)+len(clear) {
		t.Fatalf("stage20 generated request sent %d pushes total, want %d", len(state.sentPushes), len(early)+len(synthetic)+len(clear))
	}
	gotSynthetic := state.sentPushes[len(early)]
	if gotSynthetic.bapID != 0x7b || !bytes.Equal(gotSynthetic.payload, synthetic[0].payload) {
		t.Fatalf("stage20 first follow-up push does not match synthetic active row0008 provider-list payload")
	}
	gotClear := state.sentPushes[len(state.sentPushes)-1]
	if gotClear.bapID != 0x14 || !bytes.Equal(gotClear.payload, clear[0].payload) {
		t.Fatalf("stage20 final follow-up push does not match 0x14 clear gate payload")
	}

	if !triggerSpecificPushPlansComplete(mode, srv.PushTrigger, state) {
		t.Fatalf("%s did not mark diagnostic stage20 generated plans complete", mode)
	}
}

func TestStage20ActiveRow0008KeyProviderListSource7ChildrenProfileCompleteThen14ClearPushMode(t *testing.T) {
	state := &bapConnState{
		crypto:      newSessionCrypto(),
		cryptoReady: true,
	}
	conn := &recordingConn{}
	mode := stage20ActiveRow0008KeyProviderListSource7ChildrenProfileCompleteThen14ClearPushMode
	currentFullMode := stage20RouteBits4C4ERouteAndPackageRowKeysSelectorTokensRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyProfileCompleteThen14ClearPushMode
	srv := &Server{
		PushMode:    mode,
		PushTrigger: "post-generated-ack,post-stage20-generated-1",
		PushCadence: "burst",
	}

	early := stage20RouteBits4C4ERouteAndPackageRowKeysSelectorTokensRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyProfileCompleteEarlyPushes()
	synthetic := stage20ActiveRow0008KeyProviderListSource7ChildrenFollowupPushes()
	clear := stage20ClearGateFollowupPushes()
	combined, err := buildPushes(mode, "")
	if err != nil {
		t.Fatalf("%s build failed: %v", mode, err)
	}
	currentFullCombined, err := buildPushes(currentFullMode, "")
	if err != nil {
		t.Fatalf("%s build failed: %v", currentFullMode, err)
	}
	if len(combined) != len(currentFullCombined)+len(synthetic) {
		t.Fatalf("%s combined push count = %d, want current-full %d + synthetic %d", mode, len(combined), len(currentFullCombined), len(synthetic))
	}
	if len(combined) != len(early)+len(synthetic)+len(clear) {
		t.Fatalf("%s combined push count = %d, want %d", mode, len(combined), len(early)+len(synthetic)+len(clear))
	}
	for i := range early {
		if combined[i].bapID != early[i].bapID || !bytes.Equal(combined[i].payload, early[i].payload) {
			t.Fatalf("%s early push %d differs from current-full profilecomplete plan", mode, i)
		}
	}
	if combined[len(early)].bapID != 0x7b || !bytes.Equal(combined[len(early)].payload, synthetic[0].payload) {
		t.Fatalf("%s first follow-up is not the synthetic active row0008-key provider-list payload", mode)
	}
	if currentFullCombined[len(early)].bapID != 0x14 {
		t.Fatalf("%s current-full comparison push = %#x, want immediate 0x14 clear", currentFullMode, currentFullCombined[len(early)].bapID)
	}
	if combined[len(combined)-1].bapID != 0x14 || !bytes.Equal(combined[len(combined)-1].payload, clear[0].payload) {
		t.Fatalf("%s final push is not the 0x14 clear gate follow-up payload", mode)
	}
	if !isSplitStage20PushMode(mode) {
		t.Fatalf("%s is not classified as a split Stage20 mode", mode)
	}

	assertStage20Source7ChildrenSnapshot(t, mode, synthetic[0].payload, splitStage20RouteRow2DActiveRow0008MissingKeys[0])

	triggerPushes, planName, handled := triggerSpecificPushes(mode, "post-stage20-generated-1")
	if !handled {
		t.Fatalf("%s was not handled as a trigger-specific mode", mode)
	}
	if planName != "stage20-diagnostic-active-row0008-key-provider-list-source7-children-14clear-followup" {
		t.Fatalf("%s plan name = %q, want diagnostic row0008-key provider-list follow-up", mode, planName)
	}
	if len(triggerPushes) != len(synthetic)+len(clear) {
		t.Fatalf("%s trigger follow-up push count = %d, want %d", mode, len(triggerPushes), len(synthetic)+len(clear))
	}

	srv.maybeSendPush(conn, "test", state, 0x0c, 0)
	if len(state.sentPushes) != len(early) {
		t.Fatalf("post-generated-ack sent %d pushes, want %d", len(state.sentPushes), len(early))
	}

	srv.maybeSendPush(conn, "test", state, 0x0a, 1)
	if len(state.sentPushes) != len(early)+len(synthetic)+len(clear) {
		t.Fatalf("stage20 generated request sent %d pushes total, want %d", len(state.sentPushes), len(early)+len(synthetic)+len(clear))
	}
	gotSynthetic := state.sentPushes[len(early)]
	if gotSynthetic.bapID != 0x7b || !bytes.Equal(gotSynthetic.payload, synthetic[0].payload) {
		t.Fatalf("stage20 first follow-up push does not match synthetic active row0008-key provider-list payload")
	}
	gotClear := state.sentPushes[len(state.sentPushes)-1]
	if gotClear.bapID != 0x14 || !bytes.Equal(gotClear.payload, clear[0].payload) {
		t.Fatalf("stage20 final follow-up push does not match 0x14 clear gate payload")
	}

	if !triggerSpecificPushPlansComplete(mode, srv.PushTrigger, state) {
		t.Fatalf("%s did not mark diagnostic stage20 generated plans complete", mode)
	}
}

func TestStage20RoutePackageSelectorTokensSource7Row0008ActiveLink21RootSourceProfileCompleteThen12DTupleThen14ClearPushMode(t *testing.T) {
	state := &bapConnState{
		crypto:      newSessionCrypto(),
		cryptoReady: true,
	}
	conn := &recordingConn{}
	mode := stage20RouteBits4C4ERouteAndPackageRowKeysSelectorTokensRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyProfileCompleteThen12DTupleThen14ClearPushMode
	srv := &Server{
		PushMode:    mode,
		PushTrigger: "post-generated-ack,post-stage20-generated-1",
		PushCadence: "burst",
	}

	early := stage20RouteBits4C4ERouteAndPackageRowKeysSelectorTokensRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyProfileCompleteEarlyPushes()
	followup := stage20TupleActivityThenClearFollowupPushes()
	combined, err := buildPushes(mode, "")
	if err != nil {
		t.Fatalf("%s build failed: %v", mode, err)
	}
	if len(combined) != len(early)+len(followup) {
		t.Fatalf("%s combined push count = %d, want %d", mode, len(combined), len(early)+len(followup))
	}
	for i := range early {
		if combined[i].bapID != early[i].bapID || !bytes.Equal(combined[i].payload, early[i].payload) {
			t.Fatalf("%s early push %d differs from selector-token plan", mode, i)
		}
	}
	if combined[len(early)].bapID != 0x12d || !bytes.Equal(combined[len(early)].payload, stage20TupleActivityPayload()) {
		t.Fatalf("%s first follow-up is not the stage20 tuple 0x12d payload", mode)
	}
	if combined[len(combined)-1].bapID != 0x14 || !bytes.Equal(combined[len(combined)-1].payload, stage20ClearGateFollowupPushes()[0].payload) {
		t.Fatalf("%s final push is not the 0x14 clear gate follow-up payload", mode)
	}
	if !isSplitStage20PushMode(mode) {
		t.Fatalf("%s is not classified as a split Stage20 mode", mode)
	}

	srv.maybeSendPush(conn, "test", state, 0x0c, 0)
	if len(state.sentPushes) != len(early) {
		t.Fatalf("post-generated-ack sent %d pushes, want %d", len(state.sentPushes), len(early))
	}

	srv.maybeSendPush(conn, "test", state, 0x0a, 1)
	if len(state.sentPushes) != len(early)+len(followup) {
		t.Fatalf("stage20 generated request sent %d pushes total, want %d", len(state.sentPushes), len(early)+len(followup))
	}
	got12D := state.sentPushes[len(early)]
	if got12D.bapID != 0x12d || !bytes.Equal(got12D.payload, stage20TupleActivityPayload()) {
		t.Fatalf("stage20 first follow-up push does not match 0x12d tuple activity payload")
	}
	got14 := state.sentPushes[len(state.sentPushes)-1]
	if got14.bapID != 0x14 || !bytes.Equal(got14.payload, stage20ClearGateFollowupPushes()[0].payload) {
		t.Fatalf("stage20 final follow-up push does not match 0x14 clear gate payload")
	}

	if !triggerSpecificPushPlansComplete(mode, srv.PushTrigger, state) {
		t.Fatalf("%s did not mark stage20 generated plans complete", mode)
	}
}

func TestStage20RoutePackage0ESource7Row0008ActiveLink21RootSourceThen14ClearPushModeSendsClearGateFollowupByStage20Trigger(t *testing.T) {
	state := &bapConnState{
		crypto:      newSessionCrypto(),
		cryptoReady: true,
	}
	conn := &recordingConn{}
	srv := &Server{
		PushMode:    stage20RouteBits4C4ERouteAndPackage0ERowKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyThen14ClearPushMode,
		PushTrigger: "post-generated-ack,post-stage20-generated-1",
		PushCadence: "burst",
	}

	early := stage20RouteBits4C4ERouteAndPackage0ERowKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyEarlyPushes()
	followup := stage20ClearGateFollowupPushes()
	combined, err := buildPushes(stage20RouteBits4C4ERouteAndPackage0ERowKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyThen14ClearPushMode, "")
	if err != nil {
		t.Fatalf("%s build failed: %v", stage20RouteBits4C4ERouteAndPackage0ERowKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyThen14ClearPushMode, err)
	}
	if len(combined) != len(early)+len(followup) {
		t.Fatalf("%s combined push count = %d, want %d", stage20RouteBits4C4ERouteAndPackage0ERowKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyThen14ClearPushMode, len(combined), len(early)+len(followup))
	}
	if combined[len(combined)-1].bapID != 0x14 || !bytes.Equal(combined[len(combined)-1].payload, followup[0].payload) {
		t.Fatalf("%s final push is not the 0x14 clear gate follow-up payload", stage20RouteBits4C4ERouteAndPackage0ERowKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyThen14ClearPushMode)
	}
	if !isSplitStage20PushMode(stage20RouteBits4C4ERouteAndPackage0ERowKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyThen14ClearPushMode) {
		t.Fatalf("%s is not classified as a split Stage20 mode", stage20RouteBits4C4ERouteAndPackage0ERowKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyThen14ClearPushMode)
	}

	srv.maybeSendPush(conn, "test", state, 0x0c, 0)
	if len(state.sentPushes) != len(early) {
		t.Fatalf("post-generated-ack sent %d pushes, want %d", len(state.sentPushes), len(early))
	}

	srv.maybeSendPush(conn, "test", state, 0x0a, 1)
	if len(state.sentPushes) != len(early)+len(followup) {
		t.Fatalf("stage20 generated request sent %d pushes total, want %d", len(state.sentPushes), len(early)+len(followup))
	}
	gotFollowup := state.sentPushes[len(state.sentPushes)-1]
	if gotFollowup.bapID != 0x14 || !bytes.Equal(gotFollowup.payload, followup[0].payload) {
		t.Fatalf("stage20 follow-up push does not match 0x14 clear gate payload")
	}

	if !triggerSpecificPushPlansComplete(stage20RouteBits4C4ERouteAndPackage0ERowKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyThen14ClearPushMode, srv.PushTrigger, state) {
		t.Fatalf("%s did not mark stage20 generated plans complete", stage20RouteBits4C4ERouteAndPackage0ERowKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyThen14ClearPushMode)
	}
}

func TestStage20Source7Row0008ActiveLink21RootSourceThen14ClearPushModeCanRepeatClearGateFromStage20Trigger(t *testing.T) {
	state := &bapConnState{
		crypto:      newSessionCrypto(),
		cryptoReady: true,
	}
	conn := &recordingConn{}
	srv := &Server{
		PushMode:    stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyThen14ClearPushMode,
		PushTrigger: "post-generated-ack,post-stage20-generated-from-1",
		PushCadence: "burst",
	}

	early := stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyEarlyPushes()
	followup := stage20ClearGateFollowupPushes()
	srv.maybeSendPush(conn, "test", state, 0x0c, 0)
	if len(state.sentPushes) != len(early) {
		t.Fatalf("post-generated-ack sent %d pushes, want %d", len(state.sentPushes), len(early))
	}

	srv.maybeSendPush(conn, "test", state, 0x0a, 1)
	if len(state.sentPushes) != len(early)+len(followup) {
		t.Fatalf("first stage20 generated request sent %d pushes total, want %d", len(state.sentPushes), len(early)+len(followup))
	}
	srv.maybeSendPush(conn, "test", state, 0x0a, 2)
	if len(state.sentPushes) != len(early)+2*len(followup) {
		t.Fatalf("second stage20 generated request sent %d pushes total, want %d", len(state.sentPushes), len(early)+2*len(followup))
	}
	for _, idx := range []int{len(early), len(early) + len(followup)} {
		gotFollowup := state.sentPushes[idx]
		if gotFollowup.bapID != 0x14 || !bytes.Equal(gotFollowup.payload, followup[0].payload) {
			t.Fatalf("stage20 repeated follow-up at sent index %d does not match 0x14 clear gate payload", idx)
		}
	}

	if !triggerSpecificPushPlansComplete(stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyThen14ClearPushMode, srv.PushTrigger, state) {
		t.Fatalf("%s did not mark repeated stage20 generated plans complete", stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyThen14ClearPushMode)
	}
}

func TestStage20Source7Row0008ActiveLink21RootSource14InfThen14BindPushModeCanDeferBindUntilSecondKeepalive(t *testing.T) {
	state := &bapConnState{
		crypto:      newSessionCrypto(),
		cryptoReady: true,
	}
	conn := &recordingConn{}
	srv := &Server{
		PushMode:    stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKey14InfThen14BindPushMode,
		PushTrigger: "post-generated-ack,post-keepalive-2",
		PushCadence: "burst",
	}

	early := stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKey14InfEarlyPushes()
	followup := stage20BindGateFollowupPushes()
	combined, err := buildPushes(stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKey14InfThen14BindPushMode, "")
	if err != nil {
		t.Fatalf("%s build failed: %v", stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKey14InfThen14BindPushMode, err)
	}
	if len(combined) != len(early)+len(followup) {
		t.Fatalf("%s combined push count = %d, want %d", stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKey14InfThen14BindPushMode, len(combined), len(early)+len(followup))
	}
	for i := range early {
		if combined[i].bapID != early[i].bapID || !bytes.Equal(combined[i].payload, early[i].payload) {
			t.Fatalf("%s combined push %d does not match expected 14inf early payload", stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKey14InfThen14BindPushMode, i)
		}
	}
	gatePayload := early[3].payload
	if early[3].bapID != 0x14 || gatePayload[0] != 0 || binary.BigEndian.Uint32(gatePayload[1:5]) != 0xffffffff {
		t.Fatalf("%s early gate payload = %x, want inactive/infinite 0x14 gate", stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKey14InfThen14BindPushMode, gatePayload)
	}
	if combined[len(combined)-1].bapID != 0x14 || !bytes.Equal(combined[len(combined)-1].payload, followup[0].payload) {
		t.Fatalf("%s final push is not the 0x14 bind gate follow-up payload", stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKey14InfThen14BindPushMode)
	}
	if !isSplitStage20PushMode(stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKey14InfThen14BindPushMode) {
		t.Fatalf("%s is not classified as a split Stage20 mode", stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKey14InfThen14BindPushMode)
	}

	srv.maybeSendPush(conn, "test", state, 0x0c, 0)
	if len(state.sentPushes) != len(early) {
		t.Fatalf("post-generated-ack sent %d pushes, want %d", len(state.sentPushes), len(early))
	}

	state.keepaliveRequests = 1
	srv.maybeSendPush(conn, "test", state, 0xfa, 0)
	if len(state.sentPushes) != len(early) {
		t.Fatalf("first keepalive sent %d pushes total, want still %d", len(state.sentPushes), len(early))
	}

	state.keepaliveRequests = 2
	srv.maybeSendPush(conn, "test", state, 0xfa, 0)
	if len(state.sentPushes) != len(early)+len(followup) {
		t.Fatalf("second keepalive sent %d pushes total, want %d", len(state.sentPushes), len(early)+len(followup))
	}
	gotFollowup := state.sentPushes[len(state.sentPushes)-1]
	if gotFollowup.bapID != 0x14 || !bytes.Equal(gotFollowup.payload, followup[0].payload) {
		t.Fatalf("second keepalive follow-up push does not match 0x14 bind gate payload")
	}

	if !triggerSpecificPushPlansComplete(stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKey14InfThen14BindPushMode, srv.PushTrigger, state) {
		t.Fatalf("%s did not mark delayed keepalive plans complete", stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKey14InfThen14BindPushMode)
	}
}

func TestStage20Source7Row0008ActiveLink21RootSource14InfThen14InfPushModeSendsInfGateFollowupByStage20Trigger(t *testing.T) {
	state := &bapConnState{
		crypto:      newSessionCrypto(),
		cryptoReady: true,
	}
	conn := &recordingConn{}
	srv := &Server{
		PushMode:    stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKey14InfThen14InfPushMode,
		PushTrigger: "post-generated-ack,post-stage20-generated-1",
		PushCadence: "burst",
	}

	early := stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKey14InfEarlyPushes()
	followup := stage20InfGateFollowupPushes()
	combined, err := buildPushes(stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKey14InfThen14InfPushMode, "")
	if err != nil {
		t.Fatalf("%s build failed: %v", stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKey14InfThen14InfPushMode, err)
	}
	if len(combined) != len(early)+len(followup) {
		t.Fatalf("%s combined push count = %d, want %d", stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKey14InfThen14InfPushMode, len(combined), len(early)+len(followup))
	}
	if combined[len(combined)-1].bapID != 0x14 || !bytes.Equal(combined[len(combined)-1].payload, followup[0].payload) {
		t.Fatalf("%s final push is not the 0x14 infinite gate follow-up payload", stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKey14InfThen14InfPushMode)
	}
	if payload := followup[0].payload; len(payload) != 9 || payload[0] != 0 || binary.BigEndian.Uint32(payload[1:5]) != 0xffffffff || binary.BigEndian.Uint32(payload[5:9]) != 0 {
		t.Fatalf("infinite gate follow-up payload = %x, want compact kind 0 value 0xffffffff", followup[0].payload)
	}
	if !isSplitStage20PushMode(stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKey14InfThen14InfPushMode) {
		t.Fatalf("%s is not classified as a split Stage20 mode", stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKey14InfThen14InfPushMode)
	}

	srv.maybeSendPush(conn, "test", state, 0x0c, 0)
	if len(state.sentPushes) != len(early) {
		t.Fatalf("post-generated-ack sent %d pushes, want %d", len(state.sentPushes), len(early))
	}

	srv.maybeSendPush(conn, "test", state, 0x0a, 1)
	if len(state.sentPushes) != len(early)+len(followup) {
		t.Fatalf("stage20 generated request sent %d pushes total, want %d", len(state.sentPushes), len(early)+len(followup))
	}
	gotFollowup := state.sentPushes[len(state.sentPushes)-1]
	if gotFollowup.bapID != 0x14 || !bytes.Equal(gotFollowup.payload, followup[0].payload) {
		t.Fatalf("stage20 follow-up push does not match 0x14 infinite gate payload")
	}

	if !triggerSpecificPushPlansComplete(stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKey14InfThen14InfPushMode, srv.PushTrigger, state) {
		t.Fatalf("%s did not mark stage20 generated plans complete", stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKey14InfThen14InfPushMode)
	}
}

func TestNumberedKeepalivePushTriggers(t *testing.T) {
	cases := []struct {
		trigger        string
		keepaliveIndex int
		want           bool
	}{
		{trigger: "first-keepalive", keepaliveIndex: 1, want: true},
		{trigger: "first-keepalive", keepaliveIndex: 2, want: true},
		{trigger: "post-keepalive", keepaliveIndex: 3, want: true},
		{trigger: "post-keepalive-1", keepaliveIndex: 1, want: true},
		{trigger: "post-keepalive-1", keepaliveIndex: 2, want: false},
		{trigger: "post-keepalive-2", keepaliveIndex: 1, want: false},
		{trigger: "post-keepalive-2", keepaliveIndex: 2, want: true},
		{trigger: "post-keepalive-from-2", keepaliveIndex: 1, want: false},
		{trigger: "post-keepalive-from-2", keepaliveIndex: 3, want: true},
	}

	for _, tc := range cases {
		if !knownPushTrigger(tc.trigger) {
			t.Fatalf("%q is not recognized as a known push trigger", tc.trigger)
		}
		if got := pushTriggerMatches(tc.trigger, 0xfa, tc.keepaliveIndex, 0, tc.keepaliveIndex); got != tc.want {
			t.Fatalf("pushTriggerMatches(%q, keepalive %d) = %v, want %v",
				tc.trigger, tc.keepaliveIndex, got, tc.want)
		}
	}
}

func TestPostIDPushTriggers(t *testing.T) {
	cases := []struct {
		trigger      string
		requestID    uint16
		requestIndex int
		want         bool
	}{
		{trigger: "post-id-0x08", requestID: 0x08, requestIndex: 1, want: true},
		{trigger: "post-id-8", requestID: 0x08, requestIndex: 12, want: true},
		{trigger: "post-id-0x08", requestID: 0x09, requestIndex: 1, want: false},
		{trigger: "post-id-0x08-39", requestID: 0x08, requestIndex: 38, want: false},
		{trigger: "post-id-0x08-39", requestID: 0x08, requestIndex: 39, want: true},
		{trigger: "post-id-0x08-39", requestID: 0x08, requestIndex: 40, want: false},
		{trigger: "post-id-0x08-from-39", requestID: 0x08, requestIndex: 38, want: false},
		{trigger: "post-id-0x08-from-39", requestID: 0x08, requestIndex: 40, want: true},
	}

	for _, tc := range cases {
		if !knownPushTrigger(tc.trigger) {
			t.Fatalf("%q is not recognized as a known push trigger", tc.trigger)
		}
		if got := pushTriggerMatches(tc.trigger, tc.requestID, tc.requestIndex, 0, 0); got != tc.want {
			t.Fatalf("pushTriggerMatches(%q, id %#x index %d) = %v, want %v",
				tc.trigger, tc.requestID, tc.requestIndex, got, tc.want)
		}
	}

	for _, trigger := range []string{"post-id-", "post-id-0x08-0", "post-id-0x08-from-0", "post-id-nope"} {
		if knownPushTrigger(trigger) {
			t.Fatalf("%q unexpectedly recognized as a known push trigger", trigger)
		}
	}
}

func TestPostIDPushTriggerSendsAfterUnsupportedMessage(t *testing.T) {
	state := &bapConnState{
		crypto:      newSessionCrypto(),
		cryptoReady: true,
	}
	serverKey := append([]byte(nil), state.crypto.key...)
	serverNonce := append([]byte(nil), state.crypto.txNonce...)
	clientCrypto := newSessionCrypto()
	conn := &recordingConn{}
	srv := &Server{
		PushMode:    "hex",
		PushHex:     "0x9:0102",
		PushTrigger: "post-id-0x08",
		PushCadence: "burst",
	}

	srv.handleEncryptedFrame(conn, "test", encryptedClientBodyForTest(t, &clientCrypto, 0x08, 5, []byte{0}), state)
	if len(conn.writes) != 1 {
		t.Fatalf("0x08 post-id push wrote %d frames, want 1", len(conn.writes))
	}

	got := decodeServerMessagesForTest(t, serverKey, serverNonce, conn.writes)
	if len(got) != 1 {
		t.Fatalf("decoded %d messages, want 1", len(got))
	}
	if got[0].id != 0x09 || got[0].context != 1 || !bytes.Equal(got[0].payload, []byte{0x01, 0x02}) {
		t.Fatalf("push = id %#x context %d payload %x, want id 0x09 context 1 payload 0102",
			got[0].id, got[0].context, got[0].payload)
	}
}

func TestStage20PushTriggerRunsWhenZeroAResponseIsDisabled(t *testing.T) {
	state := &bapConnState{
		crypto:      newSessionCrypto(),
		cryptoReady: true,
	}
	clientCrypto := newSessionCrypto()
	conn := &recordingConn{}
	srv := &Server{
		PushMode:      splitStage20Mode16ActivityPushMode,
		PushTrigger:   "post-stage20-generated-1",
		PushCadence:   "burst",
		ZeroAResponse: "id0b-statusc8-token1f7-msg0-handle1-header3ffffff-sentinel-stage20-off",
	}

	stage20Payload := append([]byte{0x02, 0xbd, 0xe0}, bytes.Repeat([]byte{0x80}, 0x100)...)
	srv.handleEncryptedFrame(conn, "test", encryptedClientBodyForTest(t, &clientCrypto, 0x0a, 7, stage20Payload), state)
	if state.stage20ZeroARequests != 1 {
		t.Fatalf("stage20 request count = %d, want 1", state.stage20ZeroARequests)
	}
	if len(state.sentPushes) != 1 {
		t.Fatalf("stage20 no-reply request sent %d pushes, want one follow-up", len(state.sentPushes))
	}
	if state.sentPushes[0].bapID != 0x12d || !bytes.Equal(state.sentPushes[0].payload, mode16ActivityPayload()) {
		t.Fatalf("stage20 no-reply follow-up = bap %#x len %d, want mode16 activity", state.sentPushes[0].bapID, len(state.sentPushes[0].payload))
	}
	if len(conn.writes) != 1 {
		t.Fatalf("stage20 no-reply request wrote %d frames, want only the follow-up push", len(conn.writes))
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

func TestPushCadenceChunk(t *testing.T) {
	state := &bapConnState{
		crypto:      newSessionCrypto(),
		cryptoReady: true,
	}
	serverKey := append([]byte(nil), state.crypto.key...)
	serverNonce := append([]byte(nil), state.crypto.txNonce...)
	clientCrypto := newSessionCrypto()
	conn := &recordingConn{}
	srv := &Server{
		PushMode:    "direct-bootstrap-valid-14-zero",
		PushTrigger: "first-keepalive",
		PushCadence: "chunk:2",
	}

	for i := range 3 {
		context := uint32(4 + i)
		srv.handleEncryptedFrame(conn, "test", encryptedClientBodyForTest(t, &clientCrypto, 0xfa, context, nil), state)
		wantPushes := min((i+1)*2, 5)
		if len(state.sentPushes) != wantPushes {
			t.Fatalf("after keepalive %d sent pushes = %d, want %d", i+1, len(state.sentPushes), wantPushes)
		}
		wantWrites := (i + 1) + wantPushes
		if len(conn.writes) != wantWrites {
			t.Fatalf("after keepalive %d writes = %d, want %d", i+1, len(conn.writes), wantWrites)
		}
	}
	if !state.pushSent || state.pushIndex != len(state.pushes) {
		t.Fatalf("push state = sent %v index %d len %d, want complete", state.pushSent, state.pushIndex, len(state.pushes))
	}

	got := decodeServerMessagesForTest(t, serverKey, serverNonce, conn.writes)
	wantIDs := []uint16{0xfb, 0x1b, 0x09, 0xfb, 0x7b, 0x12d, 0xfb, 0x14}
	wantContexts := []uint32{4, 1, 2, 5, 3, 4, 6, 5}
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

func TestParsePushDelayList(t *testing.T) {
	delays, err := parsePushDelayList("2903ms, 2200ms,0")
	if err != nil {
		t.Fatalf("parsePushDelayList returned error: %v", err)
	}
	want := []time.Duration{2903 * time.Millisecond, 2200 * time.Millisecond, 0}
	if !reflect.DeepEqual(delays, want) {
		t.Fatalf("delays = %v, want %v", delays, want)
	}

	for _, raw := range []string{"1s,,2s", "-1ms", "nope"} {
		if _, err := parsePushDelayList(raw); err == nil {
			t.Fatalf("parsePushDelayList(%q) succeeded, want error", raw)
		}
	}
}

func TestPushDelayBeforeIndexUsesListThenFallback(t *testing.T) {
	delays := []time.Duration{3 * time.Millisecond, 2 * time.Millisecond}
	fallback := 10 * time.Millisecond
	cases := []struct {
		index int
		want  time.Duration
	}{
		{index: 0, want: 0},
		{index: 1, want: 3 * time.Millisecond},
		{index: 2, want: 2 * time.Millisecond},
		{index: 3, want: fallback},
	}
	for _, tc := range cases {
		if got := pushDelayBeforeIndex(fallback, delays, tc.index); got != tc.want {
			t.Fatalf("pushDelayBeforeIndex(index=%d) = %v, want %v", tc.index, got, tc.want)
		}
	}
}

func TestPendingZeroAResponseAfterNextKeepaliveBurst(t *testing.T) {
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
		PushCadence:   "burst",
		ZeroAResponse: "id0b-token1f7-msg0-handle1-term",
		ZeroATrigger:  "first-keepalive",
		ZeroAOrder:    "after-next-keepalive",
	}

	srv.handleEncryptedFrame(conn, "test", encryptedClientBodyForTest(t, &clientCrypto, 0x0a, 3, []byte{0x01, 0xf7}), state)
	if len(conn.writes) != 0 {
		t.Fatalf("0x0a with after-next-keepalive trigger wrote %d frames, want 0", len(conn.writes))
	}

	srv.handleEncryptedFrame(conn, "test", encryptedClientBodyForTest(t, &clientCrypto, 0xfa, 4, nil), state)
	if len(conn.writes) != 6 {
		t.Fatalf("first keepalive wrote %d frames, want status plus five pushes", len(conn.writes))
	}
	if !state.pendingZeroANext || len(state.pendingZeroAReplies) == 0 || state.pendingZeroAContext != 3 {
		t.Fatalf("pending state after first keepalive = armed %v context %d replies %v, want armed queued context 3",
			state.pendingZeroANext, state.pendingZeroAContext, state.pendingZeroAReplies)
	}

	srv.handleEncryptedFrame(conn, "test", encryptedClientBodyForTest(t, &clientCrypto, 0xfa, 5, nil), state)
	if len(conn.writes) != 8 {
		t.Fatalf("second keepalive wrote total %d frames, want second status plus queued response", len(conn.writes))
	}
	if state.pendingZeroANext || state.pendingZeroAReplies != nil || state.pendingZeroAContext != 0 {
		t.Fatalf("pending response not cleared: armed=%v context=%d replies=%v",
			state.pendingZeroANext, state.pendingZeroAContext, state.pendingZeroAReplies)
	}

	got := decodeServerMessagesForTest(t, serverKey, serverNonce, conn.writes)
	wantIDs := []uint16{0xfb, 0x1b, 0x09, 0x7b, 0x12d, 0x14, 0xfb, 0x0b}
	wantContexts := []uint32{4, 1, 2, 3, 4, 5, 5, 3}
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

func TestBuildBootstrapParent0Class1FlagsProbe(t *testing.T) {
	pushes, err := buildPushes("direct-bootstrap-valid-14bind-7b0c1-flags-7b4-childschema-full-delta", "")
	if err != nil {
		t.Fatalf("direct-bootstrap-valid-14bind-7b0c1-flags-7b4-childschema-full-delta build failed: %v", err)
	}
	if len(pushes) != 7 {
		t.Fatalf("push count = %d, want 7", len(pushes))
	}
	parent0 := pushes[4]
	if parent0.bapID != 0x7b {
		t.Fatalf("parent0 push id = %#x, want 0x7b", parent0.bapID)
	}
	if got := binary.BigEndian.Uint32(parent0.payload[4:8]); got != 0 {
		t.Fatalf("parent0 type = %#x, want 0", got)
	}
	if got := binary.BigEndian.Uint64(parent0.payload[8:16]); got != 0 {
		t.Fatalf("parent0 key = %#x, want 0", got)
	}
	childPayload := parent0.payload[25:]
	if got := binary.BigEndian.Uint32(childPayload[0:4]); got != parent0Class1ChildHeaderToken {
		t.Fatalf("parent0 child type = %#x, want %#x", got, parent0Class1ChildHeaderToken)
	}
	if got := binary.BigEndian.Uint32(childPayload[12:16]); got != uint32(len(parent0Class1FlagsBody())) {
		t.Fatalf("parent0 child body len = %#x, want %#x", got, len(parent0Class1FlagsBody()))
	}
	if got := hex.EncodeToString(childPayload[16:]); got != "8000000000000000f0381c08" {
		t.Fatalf("parent0 flags body = %s, want key plus flag tuple bitstream", got)
	}
	if got := binary.BigEndian.Uint32(pushes[5].payload[4:8]); got != 4 {
		t.Fatalf("type4 snapshot parent type = %#x, want 4", got)
	}
	if got := binary.BigEndian.Uint32(pushes[6].payload[4:8]); got != 4 {
		t.Fatalf("type4 child delta parent type = %#x, want 4", got)
	}
}

func TestBuildBootstrapParent0Class1Field2Probe(t *testing.T) {
	pushes, err := buildPushes("direct-bootstrap-valid-14bind-7b0c1-field2-7b4-childschema-full-delta", "")
	if err != nil {
		t.Fatalf("direct-bootstrap-valid-14bind-7b0c1-field2-7b4-childschema-full-delta build failed: %v", err)
	}
	if len(pushes) != 7 {
		t.Fatalf("push count = %d, want 7", len(pushes))
	}
	parent0 := pushes[4]
	childPayload := parent0.payload[25:]
	if got := binary.BigEndian.Uint32(childPayload[0:4]); got != parent0Class1ChildHeaderToken {
		t.Fatalf("parent0 child type = %#x, want %#x", got, parent0Class1ChildHeaderToken)
	}
	if got := binary.BigEndian.Uint32(childPayload[12:16]); got != uint32(len(parent0Class1Field2Body())) {
		t.Fatalf("parent0 child body len = %#x, want %#x", got, len(parent0Class1Field2Body()))
	}
	if got := hex.EncodeToString(childPayload[16:]); got != "8000000000000000f0381c0e000606060600060006000600060006000600060006000600040000000600" {
		t.Fatalf("parent0 field2 body = %s, want key, flag tuple, and fixed field2 bitstream", got)
	}
}

func TestBuildBootstrapParent0Class1Field2Field4Probe(t *testing.T) {
	pushes, err := buildPushes("direct-bootstrap-valid-14bind-7b0c1-field2-field4-7b4-childschema-full-delta", "")
	if err != nil {
		t.Fatalf("direct-bootstrap-valid-14bind-7b0c1-field2-field4-7b4-childschema-full-delta build failed: %v", err)
	}
	if len(pushes) != 7 {
		t.Fatalf("push count = %d, want 7", len(pushes))
	}
	parent0 := pushes[4]
	childPayload := parent0.payload[25:]
	if got := binary.BigEndian.Uint32(childPayload[0:4]); got != parent0Class1ChildHeaderToken {
		t.Fatalf("parent0 child type = %#x, want %#x", got, parent0Class1ChildHeaderToken)
	}
	if got := binary.BigEndian.Uint32(childPayload[12:16]); got != uint32(len(parent0Class1Field2Field4Body())) {
		t.Fatalf("parent0 child body len = %#x, want %#x", got, len(parent0Class1Field2Field4Body()))
	}
	if got := hex.EncodeToString(childPayload[16:]); got != "8000000000000000f0381c0e0006060606000600060006000600060006000600060006000400000006780000001c0008" {
		t.Fatalf("parent0 field2+field4 body = %s, want field2 plus decoded field4 bitstream", got)
	}
}

func TestBuildBootstrapParent0Class1Field2Field3HeadField4Probe(t *testing.T) {
	pushes, err := buildPushes("direct-bootstrap-valid-14bind-7b0c1-field2-field3head-field4-7b4-childschema-full-delta", "")
	if err != nil {
		t.Fatalf("direct-bootstrap-valid-14bind-7b0c1-field2-field3head-field4-7b4-childschema-full-delta build failed: %v", err)
	}
	if len(pushes) != 7 {
		t.Fatalf("push count = %d, want 7", len(pushes))
	}
	parent0 := pushes[4]
	childPayload := parent0.payload[25:]
	if got := binary.BigEndian.Uint32(childPayload[0:4]); got != parent0Class1ChildHeaderToken {
		t.Fatalf("parent0 child type = %#x, want %#x", got, parent0Class1ChildHeaderToken)
	}
	if got := binary.BigEndian.Uint32(childPayload[12:16]); got != uint32(len(parent0Class1Field2Field3HeadField4Body())) {
		t.Fatalf("parent0 child body len = %#x, want %#x", got, len(parent0Class1Field2Field3HeadField4Body()))
	}
	if got := hex.EncodeToString(childPayload[16:]); got != "8000000000000000f0381c0e0006060606000600060006000600060006000600060006000400000006e00000004003c0000000e00040" {
		t.Fatalf("parent0 field2+field3head+field4 body = %s, want field2 plus bounded field3 head and field4 bitstream", got)
	}
}

func TestBuildBootstrapParent0Class1Field2Field3F5Field4Probe(t *testing.T) {
	pushes, err := buildPushes("direct-bootstrap-valid-14bind-7b0c1-field2-field3f5-field4-7b4-childschema-full-delta", "")
	if err != nil {
		t.Fatalf("direct-bootstrap-valid-14bind-7b0c1-field2-field3f5-field4-7b4-childschema-full-delta build failed: %v", err)
	}
	if len(pushes) != 7 {
		t.Fatalf("push count = %d, want 7", len(pushes))
	}
	parent0 := pushes[4]
	childPayload := parent0.payload[25:]
	if got := binary.BigEndian.Uint32(childPayload[0:4]); got != parent0Class1ChildHeaderToken {
		t.Fatalf("parent0 child type = %#x, want %#x", got, parent0Class1ChildHeaderToken)
	}
	if got := binary.BigEndian.Uint32(childPayload[12:16]); got != uint32(len(parent0Class1Field2Field3F5Field4Body())) {
		t.Fatalf("parent0 child body len = %#x, want %#x", got, len(parent0Class1Field2Field3F5Field4Body()))
	}
	if got := hex.EncodeToString(childPayload[16:]); got != "8000000000000000f0381c0e0006060606000600060006000600060006000600060006000400000006e0000000438001c000e000700038001c000e000700038001c000e000700038001c000e000700038001c000e000700038001c000e000700038001c00080f0000000380010" {
		t.Fatalf("parent0 field2+field3f5+field4 body = %s, want field2 plus field3 numeric block and field4 bitstream", got)
	}
}

func TestBuildBootstrapParent0Class1Field2Field3F5F6Field4Probe(t *testing.T) {
	pushes, err := buildPushes("direct-bootstrap-valid-14bind-7b0c1-field2-field3f5f6-field4-7b4-childschema-full-delta", "")
	if err != nil {
		t.Fatalf("direct-bootstrap-valid-14bind-7b0c1-field2-field3f5f6-field4-7b4-childschema-full-delta build failed: %v", err)
	}
	if len(pushes) != 7 {
		t.Fatalf("push count = %d, want 7", len(pushes))
	}
	parent0 := pushes[4]
	childPayload := parent0.payload[25:]
	if got := binary.BigEndian.Uint32(childPayload[0:4]); got != parent0Class1ChildHeaderToken {
		t.Fatalf("parent0 child type = %#x, want %#x", got, parent0Class1ChildHeaderToken)
	}
	if got := binary.BigEndian.Uint32(childPayload[12:16]); got != uint32(len(parent0Class1Field2Field3F5F6Field4Body())) {
		t.Fatalf("parent0 child body len = %#x, want %#x", got, len(parent0Class1Field2Field3F5F6Field4Body()))
	}
	if got := hex.EncodeToString(childPayload[16:]); got != "8000000000000000f0381c0e0006060606000600060006000600060006000600060006000400000006e0000000438001c000e000700038001c000e000700038001c000e000700038001c000e000700038001c000e000700038001c000e000700038001c000f00038001c000e000700038001c000e000700038001c000e000700038001c000e00040f0000000380010" {
		t.Fatalf("parent0 field2+field3f5f6+field4 body = %s, want field2 plus field3 numeric blocks and field4 bitstream", got)
	}
}

func TestBuildBootstrapParent0Class1Field2Field3F5F6F7F8Field4Probe(t *testing.T) {
	pushes, err := buildPushes("direct-bootstrap-valid-14bind-7b0c1-field2-field3f5f6f7f8-field4-7b4-childschema-full-delta", "")
	if err != nil {
		t.Fatalf("direct-bootstrap-valid-14bind-7b0c1-field2-field3f5f6f7f8-field4-7b4-childschema-full-delta build failed: %v", err)
	}
	if len(pushes) != 7 {
		t.Fatalf("push count = %d, want 7", len(pushes))
	}
	parent0 := pushes[4]
	childPayload := parent0.payload[25:]
	if got := binary.BigEndian.Uint32(childPayload[0:4]); got != parent0Class1ChildHeaderToken {
		t.Fatalf("parent0 child type = %#x, want %#x", got, parent0Class1ChildHeaderToken)
	}
	if got := binary.BigEndian.Uint32(childPayload[12:16]); got != uint32(len(parent0Class1Field2Field3F5F6F7F8Field4Body())) {
		t.Fatalf("parent0 child body len = %#x, want %#x", got, len(parent0Class1Field2Field3F5F6F7F8Field4Body()))
	}
	if got := hex.EncodeToString(childPayload[16:]); got != "8000000000000000f0381c0e0006060606000600060006000600060006000600060006000400000006e0000000438001c000e000700038001c000e000700038001c000e000700038001c000e000700038001c000e000700038001c000e000700038001c000f00038001c000e000700038001c000e000700038001c000e000700038001c000e00078001c000e000700038001c000e000700038001c000e000700038001c000e00070003c000e000700038001c000e000700038001c000e000700038001c000e0007000380010f0000000380010" {
		t.Fatalf("parent0 field2+field3f5f6f7f8+field4 body = %s, want field2 plus field3 numeric blocks and field4 bitstream", got)
	}
}

func TestBuildBootstrapParent0Class1Field2Field3F5F6F7F8F9Field4Probe(t *testing.T) {
	pushes, err := buildPushes("direct-bootstrap-valid-14bind-7b0c1-field2-field3f5f6f7f8f9-field4-7b4-childschema-full-delta", "")
	if err != nil {
		t.Fatalf("direct-bootstrap-valid-14bind-7b0c1-field2-field3f5f6f7f8f9-field4-7b4-childschema-full-delta build failed: %v", err)
	}
	if len(pushes) != 7 {
		t.Fatalf("push count = %d, want 7", len(pushes))
	}
	parent0 := pushes[4]
	childPayload := parent0.payload[25:]
	if got := binary.BigEndian.Uint32(childPayload[0:4]); got != parent0Class1ChildHeaderToken {
		t.Fatalf("parent0 child type = %#x, want %#x", got, parent0Class1ChildHeaderToken)
	}
	if got := binary.BigEndian.Uint32(childPayload[12:16]); got != uint32(len(parent0Class1Field2Field3F5F6F7F8F9Field4Body())) {
		t.Fatalf("parent0 child body len = %#x, want %#x", got, len(parent0Class1Field2Field3F5F6F7F8F9Field4Body()))
	}
	if got := len(childPayload[16:]); got != 295 {
		t.Fatalf("parent0 field2+field3f5f6f7f8f9+field4 body len = %d, want 295", got)
	}
	if got := hex.EncodeToString(childPayload[16:]); got != "8000000000000000f0381c0e0006060606000600060006000600060006000600060006000400000006e0000000438001c000e000700038001c000e000700038001c000e000700038001c000e000700038001c000e000700038001c000e000700038001c000f00038001c000e000700038001c000e000700038001c000e000700038001c000e00078001c000e000700038001c000e000700038001c000e000700038001c000e00070003c000e000700038001c000e000700038001c000e000700038001c000e000700038001e070000000381c0000000e070000000381c0000000e070000000381c0000000e070000000381c0000000e070000000381c0000000e070000000381c0000000e070000000381c0000000e070000000381c00000008f0000000380010" {
		t.Fatalf("parent0 field2+field3f5f6f7f8f9+field4 body = %s, want field2 plus field3 numeric and leaf-vector blocks and field4 bitstream", got)
	}
}

func TestBuildBootstrapParent0Class1Field2Field3F5F6F7F8F9F10Field4Probe(t *testing.T) {
	pushes, err := buildPushes("direct-bootstrap-valid-14bind-7b0c1-field2-field3f5f6f7f8f9f10-field4-7b4-childschema-full-delta", "")
	if err != nil {
		t.Fatalf("direct-bootstrap-valid-14bind-7b0c1-field2-field3f5f6f7f8f9f10-field4-7b4-childschema-full-delta build failed: %v", err)
	}
	if len(pushes) != 7 {
		t.Fatalf("push count = %d, want 7", len(pushes))
	}
	parent0 := pushes[4]
	childPayload := parent0.payload[25:]
	if got := binary.BigEndian.Uint32(childPayload[0:4]); got != parent0Class1ChildHeaderToken {
		t.Fatalf("parent0 child type = %#x, want %#x", got, parent0Class1ChildHeaderToken)
	}
	if got := binary.BigEndian.Uint32(childPayload[12:16]); got != uint32(len(parent0Class1Field2Field3F5F6F7F8F9F10Field4Body())) {
		t.Fatalf("parent0 child body len = %#x, want %#x", got, len(parent0Class1Field2Field3F5F6F7F8F9F10Field4Body()))
	}
	if got := len(childPayload[16:]); got != 379 {
		t.Fatalf("parent0 field2+field3f5f6f7f8f9f10+field4 body len = %d, want 379", got)
	}
	if got := hex.EncodeToString(childPayload[16:]); got != "8000000000000000f0381c0e0006060606000600060006000600060006000600060006000400000006e0000000438001c000e000700038001c000e000700038001c000e000700038001c000e000700038001c000e000700038001c000e000700038001c000f00038001c000e000700038001c000e000700038001c000e000700038001c000e00078001c000e000700038001c000e000700038001c000e000700038001c000e00070003c000e000700038001c000e000700038001c000e000700038001c000e000700038001e070000000381c0000000e070000000381c0000000e070000000381c0000000e070000000381c0000000e070000000381c0000000e070000000381c0000000e070000000381c0000000e070000000381c0000000f0380000001c0e000000070380000001c0e000000070380000001c0e000000070380000001c0e000000070380000001c0e000000070380000001c0e000000070380000001c0e000000070380000001c0e00000004f0000000380010" {
		t.Fatalf("parent0 field2+field3f5f6f7f8f9f10+field4 body = %s, want field2 plus field3 numeric and two leaf-vector blocks and field4 bitstream", got)
	}
}

func TestBuildBootstrapParent0Class1Field2Field3F5F6F7F8F9F10F11Field4Probe(t *testing.T) {
	pushes, err := buildPushes("direct-bootstrap-valid-14bind-7b0c1-field2-field3f5f6f7f8f9f10f11-field4-7b4-childschema-full-delta", "")
	if err != nil {
		t.Fatalf("direct-bootstrap-valid-14bind-7b0c1-field2-field3f5f6f7f8f9f10f11-field4-7b4-childschema-full-delta build failed: %v", err)
	}
	if len(pushes) != 7 {
		t.Fatalf("push count = %d, want 7", len(pushes))
	}
	parent0 := pushes[4]
	childPayload := parent0.payload[25:]
	if got := binary.BigEndian.Uint32(childPayload[0:4]); got != parent0Class1ChildHeaderToken {
		t.Fatalf("parent0 child type = %#x, want %#x", got, parent0Class1ChildHeaderToken)
	}
	if got := binary.BigEndian.Uint32(childPayload[12:16]); got != uint32(len(parent0Class1Field2Field3F5F6F7F8F9F10F11Field4Body())) {
		t.Fatalf("parent0 child body len = %#x, want %#x", got, len(parent0Class1Field2Field3F5F6F7F8F9F10F11Field4Body()))
	}
	if got := len(childPayload[16:]); got != 463 {
		t.Fatalf("parent0 field2+field3f5f6f7f8f9f10f11+field4 body len = %d, want 463", got)
	}
	if got := hex.EncodeToString(childPayload[16:]); got != "8000000000000000f0381c0e0006060606000600060006000600060006000600060006000400000006e0000000438001c000e000700038001c000e000700038001c000e000700038001c000e000700038001c000e000700038001c000e000700038001c000f00038001c000e000700038001c000e000700038001c000e000700038001c000e00078001c000e000700038001c000e000700038001c000e000700038001c000e00070003c000e000700038001c000e000700038001c000e000700038001c000e000700038001e070000000381c0000000e070000000381c0000000e070000000381c0000000e070000000381c0000000e070000000381c0000000e070000000381c0000000e070000000381c0000000e070000000381c0000000f0380000001c0e000000070380000001c0e000000070380000001c0e000000070380000001c0e000000070380000001c0e000000070380000001c0e000000070380000001c0e000000070380000001c0e0000000781c0000000e070000000381c0000000e070000000381c0000000e070000000381c0000000e070000000381c0000000e070000000381c0000000e070000000381c0000000e070000000381c0000000e0700000002f0000000380010" {
		t.Fatalf("parent0 field2+field3f5f6f7f8f9f10f11+field4 body = %s, want field2 plus field3 numeric and three leaf-vector blocks and field4 bitstream", got)
	}
}

func TestBuildBootstrapParent0Class1Field2Field3F5F6F7F8F9F10F11F12Field4Probe(t *testing.T) {
	pushes, err := buildPushes("direct-bootstrap-valid-14bind-7b0c1-field2-field3f5f6f7f8f9f10f11f12-field4-7b4-childschema-full-delta", "")
	if err != nil {
		t.Fatalf("direct-bootstrap-valid-14bind-7b0c1-field2-field3f5f6f7f8f9f10f11f12-field4-7b4-childschema-full-delta build failed: %v", err)
	}
	if len(pushes) != 7 {
		t.Fatalf("push count = %d, want 7", len(pushes))
	}
	parent0 := pushes[4]
	childPayload := parent0.payload[25:]
	if got := binary.BigEndian.Uint32(childPayload[0:4]); got != parent0Class1ChildHeaderToken {
		t.Fatalf("parent0 child type = %#x, want %#x", got, parent0Class1ChildHeaderToken)
	}
	if got := binary.BigEndian.Uint32(childPayload[12:16]); got != uint32(len(parent0Class1Field2Field3F5F6F7F8F9F10F11F12Field4Body())) {
		t.Fatalf("parent0 child body len = %#x, want %#x", got, len(parent0Class1Field2Field3F5F6F7F8F9F10F11F12Field4Body()))
	}
	if got := len(childPayload[16:]); got != 547 {
		t.Fatalf("parent0 field2+field3f5f6f7f8f9f10f11f12+field4 body len = %d, want 547", got)
	}
	if got := hex.EncodeToString(childPayload[16:]); got != "8000000000000000f0381c0e0006060606000600060006000600060006000600060006000400000006e0000000438001c000e000700038001c000e000700038001c000e000700038001c000e000700038001c000e000700038001c000e000700038001c000f00038001c000e000700038001c000e000700038001c000e000700038001c000e00078001c000e000700038001c000e000700038001c000e000700038001c000e00070003c000e000700038001c000e000700038001c000e000700038001c000e000700038001e070000000381c0000000e070000000381c0000000e070000000381c0000000e070000000381c0000000e070000000381c0000000e070000000381c0000000e070000000381c0000000e070000000381c0000000f0380000001c0e000000070380000001c0e000000070380000001c0e000000070380000001c0e000000070380000001c0e000000070380000001c0e000000070380000001c0e000000070380000001c0e0000000781c0000000e070000000381c0000000e070000000381c0000000e070000000381c0000000e070000000381c0000000e070000000381c0000000e070000000381c0000000e070000000381c0000000e0700000003c0e000000070380000001c0e000000070380000001c0e000000070380000001c0e000000070380000001c0e000000070380000001c0e000000070380000001c0e000000070380000001c0e000000070380000001f0000000380010" {
		t.Fatalf("parent0 field2+field3f5f6f7f8f9f10f11f12+field4 body = %s, want field2 plus field3 numeric and four leaf-vector blocks and field4 bitstream", got)
	}
}

func TestBuildBootstrapParent0Class1Field2Field3F4F5F6F7F8F9F10F11F12Field4Probe(t *testing.T) {
	pushes, err := buildPushes("direct-bootstrap-valid-14bind-7b0c1-field2-field3f4f5f6f7f8f9f10f11f12-field4-7b4-childschema-full-delta", "")
	if err != nil {
		t.Fatalf("direct-bootstrap-valid-14bind-7b0c1-field2-field3f4f5f6f7f8f9f10f11f12-field4-7b4-childschema-full-delta build failed: %v", err)
	}
	if len(pushes) != 7 {
		t.Fatalf("push count = %d, want 7", len(pushes))
	}
	parent0 := pushes[4]
	childPayload := parent0.payload[25:]
	if got := binary.BigEndian.Uint32(childPayload[0:4]); got != parent0Class1ChildHeaderToken {
		t.Fatalf("parent0 child type = %#x, want %#x", got, parent0Class1ChildHeaderToken)
	}
	if got := binary.BigEndian.Uint32(childPayload[12:16]); got != uint32(len(parent0Class1Field2Field3F4F5F6F7F8F9F10F11F12Field4Body())) {
		t.Fatalf("parent0 child body len = %#x, want %#x", got, len(parent0Class1Field2Field3F4F5F6F7F8F9F10F11F12Field4Body()))
	}
	body := childPayload[16:]
	if got, want := len(body), len(parent0Class1Field2Field3F5F6F7F8F9F10F11F12Field4Body())+74; got != want {
		t.Fatalf("parent0 field2+field3f4f5f6f7f8f9f10f11f12+field4 body len = %d, want %d", got, want)
	}
	if got := len(body); got != 621 {
		t.Fatalf("parent0 field2+field3f4f5f6f7f8f9f10f11f12+field4 body len = %d, want 621", got)
	}
}

func TestBuildBootstrapParent0Class1Field2Field3F2F5F6F7F8F9F10F11F12Field4Probe(t *testing.T) {
	pushes, err := buildPushes("direct-bootstrap-valid-14bind-7b0c1-field2-field3f2f5f6f7f8f9f10f11f12-field4-7b4-childschema-full-delta", "")
	if err != nil {
		t.Fatalf("direct-bootstrap-valid-14bind-7b0c1-field2-field3f2f5f6f7f8f9f10f11f12-field4-7b4-childschema-full-delta build failed: %v", err)
	}
	if len(pushes) != 7 {
		t.Fatalf("push count = %d, want 7", len(pushes))
	}
	parent0 := pushes[4]
	childPayload := parent0.payload[25:]
	if got := binary.BigEndian.Uint32(childPayload[0:4]); got != parent0Class1ChildHeaderToken {
		t.Fatalf("parent0 child type = %#x, want %#x", got, parent0Class1ChildHeaderToken)
	}
	if got := binary.BigEndian.Uint32(childPayload[12:16]); got != uint32(len(parent0Class1Field2Field3F2F5F6F7F8F9F10F11F12Field4Body())) {
		t.Fatalf("parent0 child body len = %#x, want %#x", got, len(parent0Class1Field2Field3F2F5F6F7F8F9F10F11F12Field4Body()))
	}
	body := childPayload[16:]
	if got, want := len(body), len(parent0Class1Field2Field3F5F6F7F8F9F10F11F12Field4Body())+128; got != want {
		t.Fatalf("parent0 field2+field3f2f5f6f7f8f9f10f11f12+field4 body len = %d, want %d", got, want)
	}
	if got := len(body); got != 675 {
		t.Fatalf("parent0 field2+field3f2f5f6f7f8f9f10f11f12+field4 body len = %d, want 675", got)
	}
}

func TestBuildBootstrapParent0Class1Field2Field3F1F5F6F7F8F9F10F11F12Field4Probe(t *testing.T) {
	pushes, err := buildPushes("direct-bootstrap-valid-14bind-7b0c1-field2-field3f1f5f6f7f8f9f10f11f12-field4-7b4-childschema-full-delta", "")
	if err != nil {
		t.Fatalf("direct-bootstrap-valid-14bind-7b0c1-field2-field3f1f5f6f7f8f9f10f11f12-field4-7b4-childschema-full-delta build failed: %v", err)
	}
	if len(pushes) != 7 {
		t.Fatalf("push count = %d, want 7", len(pushes))
	}
	parent0 := pushes[4]
	childPayload := parent0.payload[25:]
	if got := binary.BigEndian.Uint32(childPayload[0:4]); got != parent0Class1ChildHeaderToken {
		t.Fatalf("parent0 child type = %#x, want %#x", got, parent0Class1ChildHeaderToken)
	}
	if got := binary.BigEndian.Uint32(childPayload[12:16]); got != uint32(len(parent0Class1Field2Field3F1F5F6F7F8F9F10F11F12Field4Body())) {
		t.Fatalf("parent0 child body len = %#x, want %#x", got, len(parent0Class1Field2Field3F1F5F6F7F8F9F10F11F12Field4Body()))
	}
	body := childPayload[16:]
	if got, want := len(body), len(parent0Class1Field2Field3F5F6F7F8F9F10F11F12Field4Body())+166; got != want {
		t.Fatalf("parent0 field2+field3f1f5f6f7f8f9f10f11f12+field4 body len = %d, want %d", got, want)
	}
	if got := len(body); got != 713 {
		t.Fatalf("parent0 field2+field3f1f5f6f7f8f9f10f11f12+field4 body len = %d, want 713", got)
	}
}

func TestWriteParent0Class1Field3Field1Block(t *testing.T) {
	var bits msbBitWriter

	writeParent0Class1Field3Field1Block(&bits, 1)

	if got := hex.EncodeToString(bits.bytes()); got != "c0c00000004000000040000000400000004000000040000000400000004000000040" {
		t.Fatalf("field3 field1 block = %s, want present u8 0x81 plus nested eight flat u32 values", got)
	}
}

func TestBuildBootstrapParent0Class1Field2Field3F3F5F6F7F8F9F10F11F12Field4Probe(t *testing.T) {
	pushes, err := buildPushes("direct-bootstrap-valid-14bind-7b0c1-field2-field3f3f5f6f7f8f9f10f11f12-field4-7b4-childschema-full-delta", "")
	if err != nil {
		t.Fatalf("direct-bootstrap-valid-14bind-7b0c1-field2-field3f3f5f6f7f8f9f10f11f12-field4-7b4-childschema-full-delta build failed: %v", err)
	}
	if len(pushes) != 7 {
		t.Fatalf("push count = %d, want 7", len(pushes))
	}
	parent0 := pushes[4]
	childPayload := parent0.payload[25:]
	if got := binary.BigEndian.Uint32(childPayload[0:4]); got != parent0Class1ChildHeaderToken {
		t.Fatalf("parent0 child type = %#x, want %#x", got, parent0Class1ChildHeaderToken)
	}
	if got := binary.BigEndian.Uint32(childPayload[12:16]); got != uint32(len(parent0Class1Field2Field3F3F5F6F7F8F9F10F11F12Field4Body())) {
		t.Fatalf("parent0 child body len = %#x, want %#x", got, len(parent0Class1Field2Field3F3F5F6F7F8F9F10F11F12Field4Body()))
	}
	body := childPayload[16:]
	if got, want := len(body), len(parent0Class1Field2Field3F5F6F7F8F9F10F11F12Field4Body())+662; got != want {
		t.Fatalf("parent0 field2+field3f3f5f6f7f8f9f10f11f12+field4 body len = %d, want %d", got, want)
	}
	if got := len(body); got != 1209 {
		t.Fatalf("parent0 field2+field3f3f5f6f7f8f9f10f11f12+field4 body len = %d, want 1209", got)
	}
}

func TestBuildBootstrapParent0Class1Field2Field3F3FullWithMode16Activity(t *testing.T) {
	pushes, err := buildPushes("direct-bootstrap-valid-14bind-7b0c1-field2-field3f3f5f6f7f8f9f10f11f12-field4-7b4-childschema-full-delta-12d16", "")
	if err != nil {
		t.Fatalf("direct-bootstrap-valid-14bind-7b0c1-field2-field3f3f5f6f7f8f9f10f11f12-field4-7b4-childschema-full-delta-12d16 build failed: %v", err)
	}
	if len(pushes) != 8 {
		t.Fatalf("push count = %d, want 8", len(pushes))
	}
	if got := pushes[4].bapID; got != 0x7b {
		t.Fatalf("full parent0 push id = %#x, want 0x7b", got)
	}
	if got := pushes[7].bapID; got != 0x12d {
		t.Fatalf("final activity-state push id = %#x, want 0x12d", got)
	}
	if got := len(pushes[7].payload); got != 0x80 {
		t.Fatalf("final mode-16 activity payload len = %#x, want 0x80", got)
	}
	if got := binary.BigEndian.Uint16(pushes[7].payload[0x6a:0x6c]); got != 0x10 {
		t.Fatalf("final activity mode = %#x, want 0x10", got)
	}
}

func TestWriteParent0Class1Field3Field3Block(t *testing.T) {
	var bits msbBitWriter

	writeParent0Class1Field3Field3Block(&bits, 1)

	if got := bits.nbit; got != 265 {
		t.Fatalf("field3 field3 record bits = %d, want 265", got)
	}
	if got := len(bits.bytes()); got != 34 {
		t.Fatalf("field3 field3 record len = %d, want 34", got)
	}
}

func TestWriteParent0Class1LeafU8S16Block(t *testing.T) {
	var bits msbBitWriter

	writeParent0Class1LeafU8S16Block(&bits, 1)

	if got := hex.EncodeToString(bits.bytes()); got != "c0e00040" {
		t.Fatalf("leaf u8/s16 block = %s, want present u8 0x81 plus present s16 0x8001", got)
	}
}

func TestWriteParent0Class1LeafU8U64Block(t *testing.T) {
	var bits msbBitWriter

	writeParent0Class1LeafU8U64Block(&bits, 1)

	if got := hex.EncodeToString(bits.bytes()); got != "c0c00000000000000040" {
		t.Fatalf("leaf u8/u64 block = %s, want present u8 0x81 plus present u64 1", got)
	}
}

func TestWriteParent0Class1FlatU32Block(t *testing.T) {
	var bits msbBitWriter

	writeParent0Class1FlatU32Block(&bits, 3)

	if got := hex.EncodeToString(bits.bytes()); got != "000000010000000100000001" {
		t.Fatalf("flat u32 block = %s, want three un-biased 32-bit one values", got)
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

	countedFullMode := "direct-bootstrap-valid-14bind-7b0c1-field2-field3f3f5f6f7f8f9f10f11f12-field4-7b4-childschema-full-delta-12d16-counted1b"
	pushes, err = buildPushes(countedFullMode, "")
	if err != nil {
		t.Fatalf("%s build failed: %v", countedFullMode, err)
	}
	if len(pushes) != 8 {
		t.Fatalf("%s push count = %d, want 8", countedFullMode, len(pushes))
	}
	if got := pushes[0].bapID; got != 0x1b {
		t.Fatalf("%s first push id = %#x, want 0x1b", countedFullMode, got)
	}
	if got := int(pushes[0].payload[0]); got != len("d1-local-profile") {
		t.Fatalf("%s counted profile length = %d, want %d", countedFullMode, got, len("d1-local-profile"))
	}
	if got := string(pushes[0].payload[1 : 1+len("d1-local-profile")]); got != "d1-local-profile" {
		t.Fatalf("%s counted profile name = %q, want d1-local-profile", countedFullMode, got)
	}
	if got := pushes[7].bapID; got != 0x12d {
		t.Fatalf("%s final push id = %#x, want 0x12d", countedFullMode, got)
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

	pushes, err = buildPushes("direct-1c-type5", "")
	if err != nil {
		t.Fatalf("direct-1c-type5 build failed: %v", err)
	}
	if len(pushes) != 1 {
		t.Fatalf("direct-1c-type5 push count = %d, want 1", len(pushes))
	}
	if got := pushes[0].bapID; got != 0x1c {
		t.Fatalf("direct-1c-type5 push id = %#x, want 0x1c", got)
	}
	if got := len(pushes[0].payload); got != 0x114 {
		t.Fatalf("direct-1c-type5 payload len = %#x, want 0x114", got)
	}
	if got := binary.BigEndian.Uint32(pushes[0].payload[0:4]); got != 5 {
		t.Fatalf("direct-1c-type5 type = %#x, want 5", got)
	}
	if got := binary.BigEndian.Uint32(pushes[0].payload[4:8]); got != 1 {
		t.Fatalf("direct-1c-type5 sequence = %#x, want 1", got)
	}

	pushes, err = buildPushes("direct-bootstrap-valid-14bind-7b0c1-field2-field3f3f5f6f7f8f9f10f11f12-field4-7b4-childschema-full-delta-12d16-1c5", "")
	if err != nil {
		t.Fatalf("direct-bootstrap...-1c5 build failed: %v", err)
	}
	if len(pushes) != 9 {
		t.Fatalf("direct-bootstrap...-1c5 push count = %d, want 9", len(pushes))
	}
	last := pushes[len(pushes)-1]
	if got := last.bapID; got != 0x1c {
		t.Fatalf("direct-bootstrap...-1c5 final push id = %#x, want 0x1c", got)
	}
	if got := len(last.payload); got != 0x114 {
		t.Fatalf("direct-bootstrap...-1c5 0x1c payload len = %#x, want 0x114", got)
	}

	counted1CMode := "direct-bootstrap-valid-14bind-7b0c1-field2-field3f3f5f6f7f8f9f10f11f12-field4-7b4-childschema-full-delta-12d16-counted1b-1c5"
	pushes, err = buildPushes(counted1CMode, "")
	if err != nil {
		t.Fatalf("%s build failed: %v", counted1CMode, err)
	}
	if len(pushes) != 9 {
		t.Fatalf("%s push count = %d, want 9", counted1CMode, len(pushes))
	}
	if got := pushes[0].bapID; got != 0x1b {
		t.Fatalf("%s first push id = %#x, want 0x1b", counted1CMode, got)
	}
	if got := int(pushes[0].payload[0]); got != len("d1-local-profile") {
		t.Fatalf("%s counted profile length = %d, want %d", counted1CMode, got, len("d1-local-profile"))
	}
	last = pushes[len(pushes)-1]
	if got := last.bapID; got != 0x1c {
		t.Fatalf("%s final push id = %#x, want 0x1c", counted1CMode, got)
	}
	if got := len(last.payload); got != 0x114 {
		t.Fatalf("%s 0x1c payload len = %#x, want 0x114", counted1CMode, got)
	}

	pushes, err = buildPushes("direct-bootstrap-valid-1b-09-7b", "")
	if err != nil {
		t.Fatalf("direct-bootstrap-valid-1b-09-7b build failed: %v", err)
	}
	if len(pushes) != 3 {
		t.Fatalf("direct-bootstrap-valid-1b-09-7b push count = %d, want 3", len(pushes))
	}
	if got := pushes[0].bapID; got != 0x1b {
		t.Fatalf("direct-bootstrap-valid-1b-09-7b first push id = %#x, want 0x1b", got)
	}
	if got := pushes[1].bapID; got != 0x09 {
		t.Fatalf("direct-bootstrap-valid-1b-09-7b second push id = %#x, want 0x09", got)
	}
	if got := pushes[2].bapID; got != 0x7b {
		t.Fatalf("direct-bootstrap-valid-1b-09-7b third push id = %#x, want 0x7b", got)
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

	pushes, err = buildPushes("direct-bootstrap-valid-14bind-7b4-childschema-full-apply", "")
	if err != nil {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4-childschema-full-apply build failed: %v", err)
	}
	if len(pushes) != 6 {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4-childschema-full-apply push count = %d, want 6", len(pushes))
	}
	childPayload = pushes[5].payload
	if got := childPayload[20]; got != 1 {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4-childschema-full-apply flags = %#x, want 1", got)
	}
	if got := binary.BigEndian.Uint32(childPayload[25:29]); got != type4Class2ChildHeaderToken {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4-childschema-full-apply child type = %#x, want %#x", got, type4Class2ChildHeaderToken)
	}

	pushes, err = buildPushes("direct-bootstrap-valid-14bind-7b4-keyhi-childschema-full-apply", "")
	if err != nil {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4-keyhi-childschema-full-apply build failed: %v", err)
	}
	if len(pushes) != 6 {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4-keyhi-childschema-full-apply push count = %d, want 6", len(pushes))
	}
	if got := pushes[4].bapID; got != 0x7b {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4-keyhi-childschema-full-apply promotion push id = %#x, want 0x7b", got)
	}
	if got := pushes[5].bapID; got != 0x7b {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4-keyhi-childschema-full-apply child push id = %#x, want 0x7b", got)
	}
	if got := binary.BigEndian.Uint64(pushes[4].payload[8:16]); got != type4ParentDescriptorKey {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4-keyhi-childschema-full-apply promotion key = %#x, want %#x", got, uint64(type4ParentDescriptorKey))
	}
	childPayload = pushes[5].payload
	if got := binary.BigEndian.Uint64(childPayload[8:16]); got != type4ParentDescriptorKey {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4-keyhi-childschema-full-apply child key = %#x, want %#x", got, uint64(type4ParentDescriptorKey))
	}
	if got := pushes[4].payload[20]; got != 1 {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4-keyhi-childschema-full-apply promotion flags = %#x, want 1", got)
	}
	if got := childPayload[20]; got != 1 {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4-keyhi-childschema-full-apply child flags = %#x, want 1", got)
	}
	if got := binary.BigEndian.Uint32(childPayload[21:25]); got != 1 {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4-keyhi-childschema-full-apply child count = %#x, want 1", got)
	}
	if got := binary.BigEndian.Uint32(childPayload[25:29]); got != type4Class2ChildHeaderToken {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4-keyhi-childschema-full-apply child type = %#x, want %#x", got, type4Class2ChildHeaderToken)
	}

	pushes, err = buildPushes("direct-bootstrap-valid-14bind-7b4-keyhi-childclass0-min-apply", "")
	if err != nil {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4-keyhi-childclass0-min-apply build failed: %v", err)
	}
	if len(pushes) != 6 {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4-keyhi-childclass0-min-apply push count = %d, want 6", len(pushes))
	}
	if got := pushes[4].bapID; got != 0x7b {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4-keyhi-childclass0-min-apply promotion push id = %#x, want 0x7b", got)
	}
	if got := pushes[5].bapID; got != 0x7b {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4-keyhi-childclass0-min-apply child push id = %#x, want 0x7b", got)
	}
	if got := binary.BigEndian.Uint64(pushes[4].payload[8:16]); got != type4ParentDescriptorKey {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4-keyhi-childclass0-min-apply promotion key = %#x, want %#x", got, uint64(type4ParentDescriptorKey))
	}
	childPayload = pushes[5].payload
	if got := binary.BigEndian.Uint64(childPayload[8:16]); got != type4ParentDescriptorKey {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4-keyhi-childclass0-min-apply child parent key = %#x, want %#x", got, uint64(type4ParentDescriptorKey))
	}
	if got := childPayload[20]; got != 1 {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4-keyhi-childclass0-min-apply child flags = %#x, want 1", got)
	}
	if got := binary.BigEndian.Uint32(childPayload[21:25]); got != 1 {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4-keyhi-childclass0-min-apply child count = %#x, want 1", got)
	}
	if got := binary.BigEndian.Uint32(childPayload[25:29]); got != type4Class0ChildHeaderToken {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4-keyhi-childclass0-min-apply child type = %#x, want %#x", got, type4Class0ChildHeaderToken)
	}
	if got := binary.BigEndian.Uint64(childPayload[29:37]); got != type4ParentDescriptorKey {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4-keyhi-childclass0-min-apply child key = %#x, want %#x", got, uint64(type4ParentDescriptorKey))
	}
	if got := binary.BigEndian.Uint32(childPayload[37:41]); got != uint32(len(type4Class0MinimalBody())) {
		t.Fatalf("direct-bootstrap-valid-14bind-7b4-keyhi-childclass0-min-apply child body len = %#x, want class0 minimal body len", got)
	}

	pushes, err = buildPushes("direct-bootstrap-valid-14clear-7b4-key9-childclass0-min-apply", "")
	if err != nil {
		t.Fatalf("direct-bootstrap-valid-14clear-7b4-key9-childclass0-min-apply build failed: %v", err)
	}
	if len(pushes) != 6 {
		t.Fatalf("direct-bootstrap-valid-14clear-7b4-key9-childclass0-min-apply push count = %d, want 6", len(pushes))
	}
	if got := binary.BigEndian.Uint64(pushes[4].payload[8:16]); got != type4Row34DescriptorKey {
		t.Fatalf("direct-bootstrap-valid-14clear-7b4-key9-childclass0-min-apply promotion key = %#x, want %#x", got, uint64(type4Row34DescriptorKey))
	}
	childPayload = pushes[5].payload
	if got := binary.BigEndian.Uint64(childPayload[8:16]); got != type4Row34DescriptorKey {
		t.Fatalf("direct-bootstrap-valid-14clear-7b4-key9-childclass0-min-apply child parent key = %#x, want %#x", got, uint64(type4Row34DescriptorKey))
	}
	if got := binary.BigEndian.Uint32(childPayload[25:29]); got != type4Class0ChildHeaderToken {
		t.Fatalf("direct-bootstrap-valid-14clear-7b4-key9-childclass0-min-apply child type = %#x, want %#x", got, type4Class0ChildHeaderToken)
	}
	if got := binary.BigEndian.Uint64(childPayload[29:37]); got != type4Row34DescriptorKey {
		t.Fatalf("direct-bootstrap-valid-14clear-7b4-key9-childclass0-min-apply child key = %#x, want %#x", got, uint64(type4Row34DescriptorKey))
	}
	if got := testMSBUint(childPayload[41:], 1, 64); got != type4Row34DescriptorKey {
		t.Fatalf("direct-bootstrap-valid-14clear-7b4-key9-childclass0-min-apply body key = %#x, want %#x", got, uint64(type4Row34DescriptorKey))
	}

	pushes, err = buildPushes("direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-bodykey9-min-apply", "")
	if err != nil {
		t.Fatalf("direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-bodykey9-min-apply build failed: %v", err)
	}
	if len(pushes) != 6 {
		t.Fatalf("direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-bodykey9-min-apply push count = %d, want 6", len(pushes))
	}
	if got := binary.BigEndian.Uint64(pushes[4].payload[8:16]); got != type4ParentDescriptorKey {
		t.Fatalf("direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-bodykey9-min-apply promotion key = %#x, want %#x", got, uint64(type4ParentDescriptorKey))
	}
	childPayload = pushes[5].payload
	if got := binary.BigEndian.Uint64(childPayload[8:16]); got != type4ParentDescriptorKey {
		t.Fatalf("direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-bodykey9-min-apply child parent key = %#x, want %#x", got, uint64(type4ParentDescriptorKey))
	}
	if got := binary.BigEndian.Uint64(childPayload[29:37]); got != type4ParentDescriptorKey {
		t.Fatalf("direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-bodykey9-min-apply child key = %#x, want %#x", got, uint64(type4ParentDescriptorKey))
	}
	if got := testMSBUint(childPayload[41:], 1, 64); got != type4Row34DescriptorKey {
		t.Fatalf("direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-bodykey9-min-apply body key = %#x, want %#x", got, uint64(type4Row34DescriptorKey))
	}

	pushes, err = buildPushes("direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-apply-12d16", "")
	if err != nil {
		t.Fatalf("direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-apply-12d16 build failed: %v", err)
	}
	if len(pushes) != 7 {
		t.Fatalf("direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-apply-12d16 push count = %d, want 7", len(pushes))
	}
	if got := pushes[3].bapID; got != 0x14 {
		t.Fatalf("direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-apply-12d16 gate push id = %#x, want 0x14", got)
	}
	if got := pushes[6].bapID; got != 0x12d {
		t.Fatalf("direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-apply-12d16 final push id = %#x, want 0x12d", got)
	}
	if got := pushes[6].payload[0x6b]; got != 0x10 {
		t.Fatalf("direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-apply-12d16 final 0x12d mode byte = %#x, want 0x10", got)
	}

	pushes, err = buildPushes("direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-counted1b-apply", "")
	if err != nil {
		t.Fatalf("direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-counted1b-apply build failed: %v", err)
	}
	wantMinPushes := type4Class0MinBootstrapPushes(compactNinePayload(1, 0))
	if len(pushes) != len(wantMinPushes) {
		t.Fatalf("direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-counted1b-apply push count = %d, want %d", len(pushes), len(wantMinPushes))
	}
	if !bytes.Equal(pushes[0].payload, countedProfileBufferPayload()) {
		t.Fatalf("direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-counted1b-apply first profile payload is not counted")
	}
	for i := 1; i < len(pushes); i++ {
		if pushes[i].bapID != wantMinPushes[i].bapID || !bytes.Equal(pushes[i].payload, wantMinPushes[i].payload) {
			t.Fatalf("direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-counted1b-apply push %d differs from minimal baseline", i)
		}
	}

	pushes, err = buildPushes("direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-profilecomplete-apply", "")
	if err != nil {
		t.Fatalf("direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-profilecomplete-apply build failed: %v", err)
	}
	if len(pushes) != len(wantMinPushes) {
		t.Fatalf("direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-profilecomplete-apply push count = %d, want %d", len(pushes), len(wantMinPushes))
	}
	if !bytes.Equal(pushes[0].payload, profileSetupCompletePayload()) {
		t.Fatalf("direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-profilecomplete-apply first profile payload is not setup-complete")
	}
	for i := 1; i < len(pushes); i++ {
		if pushes[i].bapID != wantMinPushes[i].bapID || !bytes.Equal(pushes[i].payload, wantMinPushes[i].payload) {
			t.Fatalf("direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-profilecomplete-apply push %d differs from minimal baseline", i)
		}
	}

	for _, tc := range []struct {
		mode    string
		field8  type4Class0Field8Mode
		wantLen int
	}{
		{"direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-field8-24-apply", type4Class0Field8Index24Value1, len(type4Class0Body(type4Class0BodyOptions{field8: type4Class0Field8Index24Value1}))},
		{"direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-field8-all1-apply", type4Class0Field8AllValue1, len(type4Class0Body(type4Class0BodyOptions{field8: type4Class0Field8AllValue1}))},
	} {
		pushes, err = buildPushes(tc.mode, "")
		if err != nil {
			t.Fatalf("%s build failed: %v", tc.mode, err)
		}
		if len(pushes) != 6 {
			t.Fatalf("%s push count = %d, want 6", tc.mode, len(pushes))
		}
		childPayload = pushes[5].payload
		if got := binary.BigEndian.Uint32(childPayload[25:29]); got != type4Class0ChildHeaderToken {
			t.Fatalf("%s child type = %#x, want %#x", tc.mode, got, type4Class0ChildHeaderToken)
		}
		if got := binary.BigEndian.Uint32(childPayload[37:41]); got != uint32(tc.wantLen) {
			t.Fatalf("%s child body len = %#x, want %#x", tc.mode, got, tc.wantLen)
		}

		body := childPayload[41:]
		if len(body) != tc.wantLen {
			t.Fatalf("%s body slice len = %d, want %d", tc.mode, len(body), tc.wantLen)
		}
		assertType4Class0Field8Mode(t, tc.mode, body, tc.field8)
	}

	pushes, err = buildPushes("direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-scalars-apply", "")
	if err != nil {
		t.Fatalf("direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-scalars-apply build failed: %v", err)
	}
	if len(pushes) != 6 {
		t.Fatalf("direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-scalars-apply push count = %d, want 6", len(pushes))
	}
	childPayload = pushes[5].payload
	wantScalarsLen := len(type4Class0Body(type4Class0BodyOptions{scalarOnes: true}))
	if got := binary.BigEndian.Uint32(childPayload[25:29]); got != type4Class0ChildHeaderToken {
		t.Fatalf("direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-scalars-apply child type = %#x, want %#x", got, type4Class0ChildHeaderToken)
	}
	if got := binary.BigEndian.Uint32(childPayload[37:41]); got != uint32(wantScalarsLen) {
		t.Fatalf("direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-scalars-apply child body len = %#x, want %#x", got, wantScalarsLen)
	}
	assertType4Class0ScalarOnes(t, childPayload[41:])

	pushes, err = buildPushes("direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-numeric-nested-apply", "")
	if err != nil {
		t.Fatalf("direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-numeric-nested-apply build failed: %v", err)
	}
	if len(pushes) != 6 {
		t.Fatalf("direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-numeric-nested-apply push count = %d, want 6", len(pushes))
	}
	childPayload = pushes[5].payload
	wantNumericNestedLen := len(type4Class0Body(type4Class0BodyOptions{numericNestedOnes: true}))
	if got := binary.BigEndian.Uint32(childPayload[25:29]); got != type4Class0ChildHeaderToken {
		t.Fatalf("direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-numeric-nested-apply child type = %#x, want %#x", got, type4Class0ChildHeaderToken)
	}
	if got := binary.BigEndian.Uint32(childPayload[37:41]); got != uint32(wantNumericNestedLen) {
		t.Fatalf("direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-numeric-nested-apply child body len = %#x, want %#x", got, wantNumericNestedLen)
	}
	assertType4Class0NumericNestedOnes(t, childPayload[41:])

	pushes, err = buildPushes("direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-numeric-nested-field7-apply", "")
	if err != nil {
		t.Fatalf("direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-numeric-nested-field7-apply build failed: %v", err)
	}
	if len(pushes) != 6 {
		t.Fatalf("direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-numeric-nested-field7-apply push count = %d, want 6", len(pushes))
	}
	childPayload = pushes[5].payload
	wantNumericNestedField7Len := len(type4Class0Body(type4Class0BodyOptions{numericNestedOnes: true, field7Ones: true}))
	if got := binary.BigEndian.Uint32(childPayload[25:29]); got != type4Class0ChildHeaderToken {
		t.Fatalf("direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-numeric-nested-field7-apply child type = %#x, want %#x", got, type4Class0ChildHeaderToken)
	}
	if got := binary.BigEndian.Uint32(childPayload[37:41]); got != uint32(wantNumericNestedField7Len) {
		t.Fatalf("direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-numeric-nested-field7-apply child body len = %#x, want %#x", got, wantNumericNestedField7Len)
	}
	assertType4Class0NumericNestedField7Ones(t, childPayload[41:])

	pushes, err = buildPushes("direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-field1-apply", "")
	if err != nil {
		t.Fatalf("direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-field1-apply build failed: %v", err)
	}
	if len(pushes) != 6 {
		t.Fatalf("direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-field1-apply push count = %d, want 6", len(pushes))
	}
	childPayload = pushes[5].payload
	wantField1Len := len(type4Class0Body(type4Class0BodyOptions{field1Ones: true}))
	if got := binary.BigEndian.Uint32(childPayload[25:29]); got != type4Class0ChildHeaderToken {
		t.Fatalf("direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-field1-apply child type = %#x, want %#x", got, type4Class0ChildHeaderToken)
	}
	if got := binary.BigEndian.Uint32(childPayload[37:41]); got != uint32(wantField1Len) {
		t.Fatalf("direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-field1-apply child body len = %#x, want %#x", got, wantField1Len)
	}
	assertType4Class0Field1Ones(t, childPayload[41:])

	pushes, err = buildPushes("direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-field3-apply", "")
	if err != nil {
		t.Fatalf("direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-field3-apply build failed: %v", err)
	}
	if len(pushes) != 6 {
		t.Fatalf("direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-field3-apply push count = %d, want 6", len(pushes))
	}
	childPayload = pushes[5].payload
	wantField3Len := len(type4Class0Body(type4Class0BodyOptions{field3Ones: true}))
	if got := binary.BigEndian.Uint32(childPayload[25:29]); got != type4Class0ChildHeaderToken {
		t.Fatalf("direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-field3-apply child type = %#x, want %#x", got, type4Class0ChildHeaderToken)
	}
	if got := binary.BigEndian.Uint32(childPayload[37:41]); got != uint32(wantField3Len) {
		t.Fatalf("direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-field3-apply child body len = %#x, want %#x", got, wantField3Len)
	}
	assertType4Class0Field3Ones(t, childPayload[41:])

	pushes, err = buildPushes("direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-field3-stage20-request-apply", "")
	if err != nil {
		t.Fatalf("direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-field3-stage20-request-apply build failed: %v", err)
	}
	if len(pushes) != 6 {
		t.Fatalf("direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-field3-stage20-request-apply push count = %d, want 6", len(pushes))
	}
	childPayload = pushes[5].payload
	wantField3Stage20Len := len(type4Class0Body(type4Class0BodyOptions{field3Stage20Req: true}))
	if got := binary.BigEndian.Uint32(childPayload[25:29]); got != type4Class0ChildHeaderToken {
		t.Fatalf("direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-field3-stage20-request-apply child type = %#x, want %#x", got, type4Class0ChildHeaderToken)
	}
	if got := binary.BigEndian.Uint32(childPayload[37:41]); got != uint32(wantField3Stage20Len) {
		t.Fatalf("direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-field3-stage20-request-apply child body len = %#x, want %#x", got, wantField3Stage20Len)
	}
	assertType4Class0Field3Stage20Request(t, childPayload[41:])

	pushes, err = buildPushes("direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-field3-stage20-request-sibling-apply", "")
	if err != nil {
		t.Fatalf("direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-field3-stage20-request-sibling-apply build failed: %v", err)
	}
	if len(pushes) != 6 {
		t.Fatalf("direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-field3-stage20-request-sibling-apply push count = %d, want 6", len(pushes))
	}
	childPayload = pushes[5].payload
	wantField3Stage20SiblingLen := len(type4Class0Body(type4Class0BodyOptions{field3Stage20ReqSibling: true}))
	if got := binary.BigEndian.Uint32(childPayload[25:29]); got != type4Class0ChildHeaderToken {
		t.Fatalf("direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-field3-stage20-request-sibling-apply child type = %#x, want %#x", got, type4Class0ChildHeaderToken)
	}
	if got := binary.BigEndian.Uint32(childPayload[37:41]); got != uint32(wantField3Stage20SiblingLen) {
		t.Fatalf("direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-field3-stage20-request-sibling-apply child body len = %#x, want %#x", got, wantField3Stage20SiblingLen)
	}
	assertType4Class0Field3Stage20RequestSibling(t, childPayload[41:])

	pushes, err = buildPushes("direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-field3-stage20-request-sibling-values-apply", "")
	if err != nil {
		t.Fatalf("direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-field3-stage20-request-sibling-values-apply build failed: %v", err)
	}
	if len(pushes) != 6 {
		t.Fatalf("direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-field3-stage20-request-sibling-values-apply push count = %d, want 6", len(pushes))
	}
	childPayload = pushes[5].payload
	wantField3Stage20SiblingValuesLen := len(type4Class0Body(type4Class0BodyOptions{field3Stage20ReqSiblingValues: true}))
	if got := binary.BigEndian.Uint32(childPayload[25:29]); got != type4Class0ChildHeaderToken {
		t.Fatalf("direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-field3-stage20-request-sibling-values-apply child type = %#x, want %#x", got, type4Class0ChildHeaderToken)
	}
	if got := binary.BigEndian.Uint32(childPayload[37:41]); got != uint32(wantField3Stage20SiblingValuesLen) {
		t.Fatalf("direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-field3-stage20-request-sibling-values-apply child body len = %#x, want %#x", got, wantField3Stage20SiblingValuesLen)
	}
	assertType4Class0Field3Stage20RequestSiblingValues(t, childPayload[41:])

	pushes, err = buildPushes(field3Stage20RequestSiblingValues01705BothPushMode, "")
	if err != nil {
		t.Fatalf("%s build failed: %v", field3Stage20RequestSiblingValues01705BothPushMode, err)
	}
	if len(pushes) != 6 {
		t.Fatalf("%s push count = %d, want 6", field3Stage20RequestSiblingValues01705BothPushMode, len(pushes))
	}
	childPayload = pushes[5].payload
	wantField3Stage20SiblingValues01705BothLen := len(type4Class0Body(type4Class0BodyOptions{field3Stage20ReqSiblingValues01705Both: true}))
	if got := binary.BigEndian.Uint32(childPayload[25:29]); got != type4Class0ChildHeaderToken {
		t.Fatalf("%s child type = %#x, want %#x", field3Stage20RequestSiblingValues01705BothPushMode, got, type4Class0ChildHeaderToken)
	}
	if got := binary.BigEndian.Uint32(childPayload[37:41]); got != uint32(wantField3Stage20SiblingValues01705BothLen) {
		t.Fatalf("%s child body len = %#x, want %#x", field3Stage20RequestSiblingValues01705BothPushMode, got, wantField3Stage20SiblingValues01705BothLen)
	}
	assertType4Class0Field3Stage20RequestSiblingValues01705Both(t, childPayload[41:])

	pushes, err = buildPushes("direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-field3-sibling-apply", "")
	if err != nil {
		t.Fatalf("direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-field3-sibling-apply build failed: %v", err)
	}
	if len(pushes) != 6 {
		t.Fatalf("direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-field3-sibling-apply push count = %d, want 6", len(pushes))
	}
	childPayload = pushes[5].payload
	wantField3SiblingLen := len(type4Class0Body(type4Class0BodyOptions{field3SiblingOnes: true}))
	if got := binary.BigEndian.Uint32(childPayload[25:29]); got != type4Class0ChildHeaderToken {
		t.Fatalf("direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-field3-sibling-apply child type = %#x, want %#x", got, type4Class0ChildHeaderToken)
	}
	if got := binary.BigEndian.Uint32(childPayload[37:41]); got != uint32(wantField3SiblingLen) {
		t.Fatalf("direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-field3-sibling-apply child body len = %#x, want %#x", got, wantField3SiblingLen)
	}
	assertType4Class0Field3SiblingOnes(t, childPayload[41:])

	pushes, err = buildPushes("direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-field5-apply", "")
	if err != nil {
		t.Fatalf("direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-field5-apply build failed: %v", err)
	}
	if len(pushes) != 6 {
		t.Fatalf("direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-field5-apply push count = %d, want 6", len(pushes))
	}
	childPayload = pushes[5].payload
	wantField5Len := len(type4Class0Body(type4Class0BodyOptions{field5Ones: true}))
	if got := binary.BigEndian.Uint32(childPayload[25:29]); got != type4Class0ChildHeaderToken {
		t.Fatalf("direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-field5-apply child type = %#x, want %#x", got, type4Class0ChildHeaderToken)
	}
	if got := binary.BigEndian.Uint32(childPayload[37:41]); got != uint32(wantField5Len) {
		t.Fatalf("direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-field5-apply child body len = %#x, want %#x", got, wantField5Len)
	}
	assertType4Class0Field5Ones(t, childPayload[41:])

	pushes, err = buildPushes("direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-field11-apply", "")
	if err != nil {
		t.Fatalf("direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-field11-apply build failed: %v", err)
	}
	if len(pushes) != 6 {
		t.Fatalf("direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-field11-apply push count = %d, want 6", len(pushes))
	}
	childPayload = pushes[5].payload
	wantField11Len := len(type4Class0Body(type4Class0BodyOptions{field11Ones: true}))
	if got := binary.BigEndian.Uint32(childPayload[25:29]); got != type4Class0ChildHeaderToken {
		t.Fatalf("direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-field11-apply child type = %#x, want %#x", got, type4Class0ChildHeaderToken)
	}
	if got := binary.BigEndian.Uint32(childPayload[37:41]); got != uint32(wantField11Len) {
		t.Fatalf("direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-field11-apply child body len = %#x, want %#x", got, wantField11Len)
	}
	assertType4Class0Field11Ones(t, childPayload[41:])

	for _, tc := range []struct {
		mode  string
		kind  byte
		value uint32
	}{
		{"direct-bootstrap-valid-14bind-7b4-keyhi-childclass0-min-apply", 0, 0},
		{"direct-bootstrap-valid-14clear-7b4-keyhi-childclass0-min-apply", 1, 0},
		{"direct-bootstrap-valid-14inf-7b4-keyhi-childclass0-min-apply", 0, 0xffffffff},
	} {
		pushes, err = buildPushes(tc.mode, "")
		if err != nil {
			t.Fatalf("%s build failed: %v", tc.mode, err)
		}
		if len(pushes) != 6 {
			t.Fatalf("%s push count = %d, want 6", tc.mode, len(pushes))
		}
		if got := pushes[3].bapID; got != 0x14 {
			t.Fatalf("%s gate push id = %#x, want 0x14", tc.mode, got)
		}
		gatePayload := pushes[3].payload
		if len(gatePayload) != 9 {
			t.Fatalf("%s gate payload len = %d, want 9", tc.mode, len(gatePayload))
		}
		if got := gatePayload[0]; got != tc.kind {
			t.Fatalf("%s gate payload kind = %#x, want %#x", tc.mode, got, tc.kind)
		}
		if got := binary.BigEndian.Uint32(gatePayload[1:5]); got != tc.value {
			t.Fatalf("%s gate payload value = %#x, want %#x", tc.mode, got, tc.value)
		}
		if got := binary.BigEndian.Uint32(gatePayload[5:9]); got != 0 {
			t.Fatalf("%s gate payload tail = %#x, want 0", tc.mode, got)
		}
	}
}

func assertType4Class0Field3Ones(t *testing.T, body []byte) {
	t.Helper()

	const (
		field1Bit       = 65
		field3Bit       = field1Bit + 2
		field3Start     = field3Bit + 1
		nested0Bit      = field3Start
		nested0Field0   = nested0Bit + 1
		field047c9Start = nested0Field0 + 1
		nested0Field1   = field047c9Start + 128*65
		field041c3Start = nested0Field1 + 1
		nested1Bit      = field041c3Start + 4*32
		field4Bit       = nested1Bit + 1
		field8Start     = field4Bit + 4
		field9Bit       = field8Start + 256
		field10Bit      = field9Bit + 1
		field11Bit      = field10Bit + 1
		field12Bit      = field11Bit + 1
		field13Bit      = field12Bit + 1
		totalBits       = field13Bit + 1
	)

	if wantLen := (totalBits + 7) / 8; len(body) != wantLen {
		t.Fatalf("class0 field3 body len = %d, want %d", len(body), wantLen)
	}
	if testMSBBit(body, field1Bit) || testMSBBit(body, field1Bit+1) {
		t.Fatalf("class0 field3 field1/field2 presence is true, want false")
	}
	if !testMSBBit(body, field3Bit) || !testMSBBit(body, nested0Bit) || !testMSBBit(body, nested0Field0) {
		t.Fatalf("class0 field3 resolved branch presence bits are not all true")
	}
	for _, index := range []int{0, 0x24, 127} {
		start := field047c9Start + index*65
		if !testMSBBit(body, start) {
			t.Fatalf("class0 field3 0x808047c9[%d] presence is false, want true", index)
		}
		if got := testMSBUint(body, start+1, 64); got != 1 {
			t.Fatalf("class0 field3 0x808047c9[%d] value = %#x, want 1", index, got)
		}
	}
	if !testMSBBit(body, nested0Field1) {
		t.Fatalf("class0 field3 0x8080172c field1 presence is false, want true")
	}
	for _, index := range []int{0, 3} {
		if got := testMSBUint(body, field041c3Start+index*32, 32); got != 1 {
			t.Fatalf("class0 field3 0x808041c3[%d] value = %#x, want 1", index, got)
		}
	}
	if testMSBBit(body, nested1Bit) {
		t.Fatalf("class0 field3 unresolved sibling presence is true, want false")
	}
	for _, bit := range []int{field4Bit, field4Bit + 1, field4Bit + 2, field4Bit + 3} {
		if testMSBBit(body, bit) {
			t.Fatalf("class0 field3 sibling presence bit %d is true, want false", bit)
		}
	}
	for _, bit := range []int{field8Start, field8Start + 0x24, field8Start + 255} {
		if testMSBBit(body, bit) {
			t.Fatalf("class0 field3 field8 bit %d is true, want false", bit-field8Start)
		}
	}
	for _, bit := range []int{field9Bit, field10Bit, field11Bit, field12Bit, field13Bit} {
		if testMSBBit(body, bit) {
			t.Fatalf("class0 field3 trailing presence bit %d is true, want false", bit)
		}
	}
}

func assertType4Class0Field3Stage20Request(t *testing.T, body []byte) {
	t.Helper()

	const (
		field1Bit        = 65
		field3Bit        = field1Bit + 2
		field3Start      = field3Bit + 1
		field3Field0Bit  = field3Start
		field0172cField0 = field3Field0Bit + 1
		field047c9Start  = field0172cField0 + 1
		field0172cField1 = field047c9Start + 128*65
		field041c3Start  = field0172cField1 + 1
		field3Field1Bit  = field041c3Start + 4*32
		field017d6Field0 = field3Field1Bit + 1
		field01705Field0 = field017d6Field0 + 1
		field01705Field1 = field01705Field0 + 1
		field017d6Field1 = field01705Field1 + 1
		field4Bit        = field017d6Field1 + 1
		field8Start      = field4Bit + 4
		field9Bit        = field8Start + 256
		field10Bit       = field9Bit + 1
		field11Bit       = field10Bit + 1
		field12Bit       = field11Bit + 1
		field13Bit       = field12Bit + 1
		totalBits        = field13Bit + 1
	)

	if wantLen := (totalBits + 7) / 8; len(body) != wantLen {
		t.Fatalf("class0 field3 stage20 body len = %d, want %d", len(body), wantLen)
	}
	if testMSBBit(body, field1Bit) || testMSBBit(body, field1Bit+1) {
		t.Fatalf("class0 field3 stage20 field1/field2 presence is true, want false")
	}
	for _, bit := range []int{field3Bit, field3Field0Bit, field0172cField0, field0172cField1, field3Field1Bit, field017d6Field0, field01705Field0} {
		if !testMSBBit(body, bit) {
			t.Fatalf("class0 field3 stage20 expected presence bit %d is false", bit)
		}
	}
	for _, index := range []int{0, 0x24, 127} {
		start := field047c9Start + index*65
		if !testMSBBit(body, start) {
			t.Fatalf("class0 field3 stage20 0x808047c9[%d] presence is false, want true", index)
		}
		if got := testMSBUint(body, start+1, 64); got != 0 {
			t.Fatalf("class0 field3 stage20 0x808047c9[%d] value = %#x, want 0", index, got)
		}
	}
	for _, index := range []int{0, 3} {
		if got := testMSBUint(body, field041c3Start+index*32, 32); got != 0 {
			t.Fatalf("class0 field3 stage20 0x808041c3[%d] value = %#x, want 0", index, got)
		}
	}
	if testMSBBit(body, field01705Field1) {
		t.Fatalf("class0 field3 stage20 0x80801705 field1 presence is true, want false")
	}
	if testMSBBit(body, field017d6Field1) {
		t.Fatalf("class0 field3 stage20 0x808017d6 field1 presence is true, want false")
	}
	for _, bit := range []int{field4Bit, field4Bit + 1, field4Bit + 2, field4Bit + 3} {
		if testMSBBit(body, bit) {
			t.Fatalf("class0 field3 stage20 field4/5/6/7 bit %d is true, want false", bit)
		}
	}
	for _, bit := range []int{field8Start, field8Start + 0x24, field8Start + 255} {
		if testMSBBit(body, bit) {
			t.Fatalf("class0 field3 stage20 field8 bit %d is true, want false", bit-field8Start)
		}
	}
	for _, bit := range []int{field9Bit, field10Bit, field11Bit, field12Bit, field13Bit} {
		if testMSBBit(body, bit) {
			t.Fatalf("class0 field3 stage20 trailing presence bit %d is true, want false", bit)
		}
	}
}

func assertType4Class0Field3Stage20RequestSibling(t *testing.T, body []byte) {
	t.Helper()

	const (
		field1Bit        = 65
		field3Bit        = field1Bit + 2
		field3Start      = field3Bit + 1
		field3Field0Bit  = field3Start
		field0172cField0 = field3Field0Bit + 1
		field047c9Start  = field0172cField0 + 1
		field0172cField1 = field047c9Start + 128*65
		field041c3Start  = field0172cField1 + 1
		field3Field1Bit  = field041c3Start + 4*32
		field017d6Field0 = field3Field1Bit + 1
		field01705Field0 = field017d6Field0 + 1
		field01705Field1 = field01705Field0 + 1
		field017d6Field1 = field01705Field1 + 1
		field017f0Start  = field017d6Field1 + 1
	)

	bit := field017f0Start
	bit++ // 0x808017f0 field0: absent zero-width type 2.
	for _, width := range []int{4, 3, 4, 2, 2, 3} {
		bit++ // presence bit.
		bit += width
	}
	bit += 5 // fields 7-11: absent zero-width type 2.

	field4Bit := bit
	field8Start := field4Bit + 4
	field9Bit := field8Start + 256
	field10Bit := field9Bit + 1
	field11Bit := field10Bit + 1
	field12Bit := field11Bit + 1
	field13Bit := field12Bit + 1
	totalBits := field13Bit + 1

	if wantLen := (totalBits + 7) / 8; len(body) != wantLen {
		t.Fatalf("class0 field3 stage20+sibling body len = %d, want %d", len(body), wantLen)
	}
	if testMSBBit(body, field1Bit) || testMSBBit(body, field1Bit+1) {
		t.Fatalf("class0 field3 stage20+sibling field1/field2 presence is true, want false")
	}
	for _, bit := range []int{field3Bit, field3Field0Bit, field0172cField0, field0172cField1, field3Field1Bit, field017d6Field0, field01705Field0, field017d6Field1} {
		if !testMSBBit(body, bit) {
			t.Fatalf("class0 field3 stage20+sibling expected presence bit %d is false", bit)
		}
	}
	for _, index := range []int{0, 0x24, 127} {
		start := field047c9Start + index*65
		if !testMSBBit(body, start) {
			t.Fatalf("class0 field3 stage20+sibling 0x808047c9[%d] presence is false, want true", index)
		}
		if got := testMSBUint(body, start+1, 64); got != 0 {
			t.Fatalf("class0 field3 stage20+sibling 0x808047c9[%d] value = %#x, want 0", index, got)
		}
	}
	for _, index := range []int{0, 3} {
		if got := testMSBUint(body, field041c3Start+index*32, 32); got != 0 {
			t.Fatalf("class0 field3 stage20+sibling 0x808041c3[%d] value = %#x, want 0", index, got)
		}
	}
	if testMSBBit(body, field01705Field1) {
		t.Fatalf("class0 field3 stage20+sibling 0x80801705 field1 presence is true, want false")
	}

	bit = field017f0Start
	if testMSBBit(body, bit) {
		t.Fatalf("class0 field3 stage20+sibling 0x808017f0 field0 presence is true, want false")
	}
	bit++
	for index, width := range []int{4, 3, 4, 2, 2, 3} {
		if !testMSBBit(body, bit) {
			t.Fatalf("class0 field3 stage20+sibling 0x808017f0 field%d presence is false, want true", index+1)
		}
		bit++
		if got := testMSBUint(body, bit, width); got != 2 {
			t.Fatalf("class0 field3 stage20+sibling 0x808017f0 field%d encoded value = %#x, want 2", index+1, got)
		}
		bit += width
	}
	for index := 7; index <= 11; index++ {
		if testMSBBit(body, bit) {
			t.Fatalf("class0 field3 stage20+sibling 0x808017f0 field%d presence is true, want false", index)
		}
		bit++
	}
	if bit != field4Bit {
		t.Fatalf("class0 field3 stage20+sibling parser ended at bit %d, want field4 bit %d", bit, field4Bit)
	}

	for _, bit := range []int{field4Bit, field4Bit + 1, field4Bit + 2, field4Bit + 3} {
		if testMSBBit(body, bit) {
			t.Fatalf("class0 field3 stage20+sibling field4/5/6/7 bit %d is true, want false", bit)
		}
	}
	for _, bit := range []int{field8Start, field8Start + 0x24, field8Start + 255} {
		if testMSBBit(body, bit) {
			t.Fatalf("class0 field3 stage20+sibling field8 bit %d is true, want false", bit-field8Start)
		}
	}
	for _, bit := range []int{field9Bit, field10Bit, field11Bit, field12Bit, field13Bit} {
		if testMSBBit(body, bit) {
			t.Fatalf("class0 field3 stage20+sibling trailing presence bit %d is true, want false", bit)
		}
	}
}

func assertType4Class0Field3Stage20RequestSiblingValues(t *testing.T, body []byte) {
	t.Helper()

	assertType4Class0Field3Stage20RequestSiblingValuesShape(t, body, false)
}

func assertType4Class0Field3Stage20RequestSiblingValues01705Both(t *testing.T, body []byte) {
	t.Helper()

	assertType4Class0Field3Stage20RequestSiblingValuesShape(t, body, true)
}

func assertType4Class0Field3Stage20RequestSiblingValuesShape(t *testing.T, body []byte, field01705Field1Present bool) {
	t.Helper()

	const (
		field1Bit        = 65
		field3Bit        = field1Bit + 2
		field3Start      = field3Bit + 1
		field3Field0Bit  = field3Start
		field0172cField0 = field3Field0Bit + 1
		field047c9Start  = field0172cField0 + 1
		field0172cField1 = field047c9Start + 128*65
		field041c3Start  = field0172cField1 + 1
		field3Field1Bit  = field041c3Start + 4*32
		field017d6Field0 = field3Field1Bit + 1
		field01705Field0 = field017d6Field0 + 1
		field01705Field1 = field01705Field0 + 1
		field017d6Field1 = field01705Field1 + 1
		field017f0Start  = field017d6Field1 + 1
	)

	bit := field017f0Start
	bit++ // 0x808017f0 field0: absent zero-width type 2.
	for _, width := range []int{4, 3, 4, 2, 2, 3} {
		bit++ // presence bit.
		bit += width
	}
	bit += 5 // fields 7-11: absent zero-width type 2.

	field4Bit := bit
	field8Start := field4Bit + 4
	field9Bit := field8Start + 256
	field10Bit := field9Bit + 1
	field11Bit := field10Bit + 1
	field12Bit := field11Bit + 1
	field13Bit := field12Bit + 1
	totalBits := field13Bit + 1

	if wantLen := (totalBits + 7) / 8; len(body) != wantLen {
		t.Fatalf("class0 field3 stage20+sibling values body len = %d, want %d", len(body), wantLen)
	}
	if testMSBBit(body, field1Bit) || testMSBBit(body, field1Bit+1) {
		t.Fatalf("class0 field3 stage20+sibling values field1/field2 presence is true, want false")
	}
	for _, bit := range []int{field3Bit, field3Field0Bit, field0172cField0, field0172cField1, field3Field1Bit, field017d6Field0, field01705Field0, field017d6Field1} {
		if !testMSBBit(body, bit) {
			t.Fatalf("class0 field3 stage20+sibling values expected presence bit %d is false", bit)
		}
	}
	for _, index := range []int{0, 0x24, 127} {
		start := field047c9Start + index*65
		if !testMSBBit(body, start) {
			t.Fatalf("class0 field3 stage20+sibling values 0x808047c9[%d] presence is false, want true", index)
		}
		if got := testMSBUint(body, start+1, 64); got != 1 {
			t.Fatalf("class0 field3 stage20+sibling values 0x808047c9[%d] value = %#x, want 1", index, got)
		}
	}
	for _, index := range []int{0, 3} {
		if got := testMSBUint(body, field041c3Start+index*32, 32); got != 1 {
			t.Fatalf("class0 field3 stage20+sibling values 0x808041c3[%d] value = %#x, want 1", index, got)
		}
	}
	if got := testMSBBit(body, field01705Field1); got != field01705Field1Present {
		t.Fatalf("class0 field3 stage20+sibling values 0x80801705 field1 presence = %v, want %v", got, field01705Field1Present)
	}

	bit = field017f0Start
	if testMSBBit(body, bit) {
		t.Fatalf("class0 field3 stage20+sibling values 0x808017f0 field0 presence is true, want false")
	}
	bit++
	for index, width := range []int{4, 3, 4, 2, 2, 3} {
		if !testMSBBit(body, bit) {
			t.Fatalf("class0 field3 stage20+sibling values 0x808017f0 field%d presence is false, want true", index+1)
		}
		bit++
		if got := testMSBUint(body, bit, width); got != 2 {
			t.Fatalf("class0 field3 stage20+sibling values 0x808017f0 field%d encoded value = %#x, want 2", index+1, got)
		}
		bit += width
	}
	for index := 7; index <= 11; index++ {
		if testMSBBit(body, bit) {
			t.Fatalf("class0 field3 stage20+sibling values 0x808017f0 field%d presence is true, want false", index)
		}
		bit++
	}
	if bit != field4Bit {
		t.Fatalf("class0 field3 stage20+sibling values parser ended at bit %d, want field4 bit %d", bit, field4Bit)
	}
	for _, bit := range []int{field4Bit, field4Bit + 1, field4Bit + 2, field4Bit + 3} {
		if testMSBBit(body, bit) {
			t.Fatalf("class0 field3 stage20+sibling values field4/5/6/7 bit %d is true, want false", bit)
		}
	}
	for _, bit := range []int{field8Start, field8Start + 0x24, field8Start + 255} {
		if testMSBBit(body, bit) {
			t.Fatalf("class0 field3 stage20+sibling values field8 bit %d is true, want false", bit-field8Start)
		}
	}
	for _, bit := range []int{field9Bit, field10Bit, field11Bit, field12Bit, field13Bit} {
		if testMSBBit(body, bit) {
			t.Fatalf("class0 field3 stage20+sibling values trailing presence bit %d is true, want false", bit)
		}
	}
}

func assertType4Class0Field3SiblingOnes(t *testing.T, body []byte) {
	t.Helper()

	const (
		field1Bit           = 65
		field3Bit           = field1Bit + 2
		field3Start         = field3Bit + 1
		field3Field0Bit     = field3Start
		field3Field1Bit     = field3Field0Bit + 1
		field017d6Field0Bit = field3Field1Bit + 1
		field017d6Field1Bit = field017d6Field0Bit + 1
		field017f0Start     = field017d6Field1Bit + 1
	)

	bit := field017f0Start
	bit++ // 0x808017f0 field0: absent zero-width type 2.
	for _, width := range []int{4, 3, 4, 2, 2, 3} {
		bit++ // presence bit.
		bit += width
	}
	bit += 5 // fields 7-11: absent zero-width type 2.

	field4Bit := bit
	field8Start := field4Bit + 4
	field9Bit := field8Start + 256
	field10Bit := field9Bit + 1
	field11Bit := field10Bit + 1
	field12Bit := field11Bit + 1
	field13Bit := field12Bit + 1
	totalBits := field13Bit + 1

	if wantLen := (totalBits + 7) / 8; len(body) != wantLen {
		t.Fatalf("class0 field3 sibling body len = %d, want %d", len(body), wantLen)
	}
	if testMSBBit(body, field1Bit) || testMSBBit(body, field1Bit+1) {
		t.Fatalf("class0 field3 sibling field1/field2 presence is true, want false")
	}
	if !testMSBBit(body, field3Bit) {
		t.Fatalf("class0 field3 sibling field3 presence is false, want true")
	}
	if testMSBBit(body, field3Field0Bit) {
		t.Fatalf("class0 field3 sibling resolved branch presence is true, want false")
	}
	if !testMSBBit(body, field3Field1Bit) {
		t.Fatalf("class0 field3 sibling unresolved sibling presence is false, want true")
	}
	if testMSBBit(body, field017d6Field0Bit) {
		t.Fatalf("class0 field3 sibling 0x808017d6 field0 presence is true, want false")
	}
	if !testMSBBit(body, field017d6Field1Bit) {
		t.Fatalf("class0 field3 sibling 0x808017d6 field1 presence is false, want true")
	}

	bit = field017f0Start
	if testMSBBit(body, bit) {
		t.Fatalf("class0 field3 sibling 0x808017f0 field0 presence is true, want false")
	}
	bit++
	for index, width := range []int{4, 3, 4, 2, 2, 3} {
		if !testMSBBit(body, bit) {
			t.Fatalf("class0 field3 sibling 0x808017f0 field%d presence is false, want true", index+1)
		}
		bit++
		if got := testMSBUint(body, bit, width); got != 2 {
			t.Fatalf("class0 field3 sibling 0x808017f0 field%d encoded value = %#x, want 2", index+1, got)
		}
		bit += width
	}
	for index := 7; index <= 11; index++ {
		if testMSBBit(body, bit) {
			t.Fatalf("class0 field3 sibling 0x808017f0 field%d presence is true, want false", index)
		}
		bit++
	}
	if bit != field4Bit {
		t.Fatalf("class0 field3 sibling parser ended at bit %d, want field4 bit %d", bit, field4Bit)
	}

	for _, bit := range []int{field4Bit, field4Bit + 1, field4Bit + 2, field4Bit + 3} {
		if testMSBBit(body, bit) {
			t.Fatalf("class0 field3 sibling field4/5/6/7 bit %d is true, want false", bit)
		}
	}
	for _, bit := range []int{field8Start, field8Start + 0x24, field8Start + 255} {
		if testMSBBit(body, bit) {
			t.Fatalf("class0 field3 sibling field8 bit %d is true, want false", bit-field8Start)
		}
	}
	for _, bit := range []int{field9Bit, field10Bit, field11Bit, field12Bit, field13Bit} {
		if testMSBBit(body, bit) {
			t.Fatalf("class0 field3 sibling trailing presence bit %d is true, want false", bit)
		}
	}
}

func assertType4Class0Field5Ones(t *testing.T, body []byte) {
	t.Helper()

	const (
		field1Bit   = 65
		field5Bit   = field1Bit + 4
		field5Start = field5Bit + 1
		field5F0Bit = field5Start
		field5F1Bit = field5F0Bit + 1 + 32
		arrayStart  = field5F1Bit + 1
		field6Bit   = arrayStart + 128*148
		field8Start = field6Bit + 2
		field9Bit   = field8Start + 256
		field10Bit  = field9Bit + 1
		field11Bit  = field10Bit + 1
		field12Bit  = field11Bit + 1
		field13Bit  = field12Bit + 1
		totalBits   = field13Bit + 1
	)

	if wantLen := (totalBits + 7) / 8; len(body) != wantLen {
		t.Fatalf("class0 field5 body len = %d, want %d", len(body), wantLen)
	}
	for _, bit := range []int{field1Bit, field1Bit + 1, field1Bit + 2, field1Bit + 3} {
		if testMSBBit(body, bit) {
			t.Fatalf("class0 field5 leading sibling presence bit %d is true, want false", bit)
		}
	}
	if !testMSBBit(body, field5Bit) || !testMSBBit(body, field5F0Bit) || !testMSBBit(body, field5F1Bit) {
		t.Fatalf("class0 field5 branch presence bits are not all true")
	}
	if got := testMSBUint(body, field5F0Bit+1, 32); got != 0x80000001 {
		t.Fatalf("class0 field5 field0 encoded value = %#x, want 0x80000001", got)
	}
	for _, index := range []int{0, 0x24, 127} {
		start := arrayStart + index*148
		if !testMSBBit(body, start) {
			t.Fatalf("class0 field5 nested[%d] field0 presence is false, want true", index)
		}
		if got := testMSBUint(body, start+1, 16); got != 0x8001 {
			t.Fatalf("class0 field5 nested[%d] field0 value = %#x, want 0x8001", index, got)
		}
		if !testMSBBit(body, start+17) {
			t.Fatalf("class0 field5 nested[%d] field1 presence is false, want true", index)
		}
		if got := testMSBUint(body, start+18, 64); got != 1 {
			t.Fatalf("class0 field5 nested[%d] field1 value = %#x, want 1", index, got)
		}
		if !testMSBBit(body, start+82) {
			t.Fatalf("class0 field5 nested[%d] field2 presence is false, want true", index)
		}
		if got := testMSBUint(body, start+83, 32); got != 0x80000001 {
			t.Fatalf("class0 field5 nested[%d] field2 value = %#x, want 0x80000001", index, got)
		}
		if !testMSBBit(body, start+115) {
			t.Fatalf("class0 field5 nested[%d] field3 presence is false, want true", index)
		}
		if got := testMSBUint(body, start+116, 32); got != 0x80000001 {
			t.Fatalf("class0 field5 nested[%d] field3 value = %#x, want 0x80000001", index, got)
		}
	}
	if testMSBBit(body, field6Bit) || testMSBBit(body, field6Bit+1) {
		t.Fatalf("class0 field5 field6/field7 presence is true, want false")
	}
	for _, bit := range []int{field8Start, field8Start + 0x24, field8Start + 255} {
		if testMSBBit(body, bit) {
			t.Fatalf("class0 field5 field8 bit %d is true, want false", bit-field8Start)
		}
	}
	for _, bit := range []int{field9Bit, field10Bit, field11Bit, field12Bit, field13Bit} {
		if testMSBBit(body, bit) {
			t.Fatalf("class0 field5 trailing presence bit %d is true, want false", bit)
		}
	}
}

func assertType4Class0Field1Ones(t *testing.T, body []byte) {
	t.Helper()

	const (
		field1Bit   = 65
		field1Start = field1Bit + 1
		field2Bit   = field1Start + 4 + 10*64
		field8Start = field2Bit + 6
		field9Bit   = field8Start + 256
		field10Bit  = field9Bit + 1
		field11Bit  = field10Bit + 1
		field12Bit  = field11Bit + 1
		field13Bit  = field12Bit + 1
		totalBits   = field13Bit + 1
	)

	if wantLen := (totalBits + 7) / 8; len(body) != wantLen {
		t.Fatalf("class0 field1 body len = %d, want %d", len(body), wantLen)
	}
	if !testMSBBit(body, field1Bit) {
		t.Fatalf("class0 field1 presence is false, want true")
	}
	if got := testMSBUint(body, field1Start, 4); got != 1 {
		t.Fatalf("class0 field1 scalar encoded value = %#x, want 1", got)
	}
	nestedStart := field1Start + 4
	for _, index := range []int{0, 4, 9} {
		if got := testMSBUint(body, nestedStart+index*64, 64); got != 1 {
			t.Fatalf("class0 field1 u64 slot %d = %#x, want 1", index, got)
		}
	}
	for _, bit := range []int{field2Bit, field2Bit + 1, field2Bit + 2, field2Bit + 3, field2Bit + 4, field2Bit + 5} {
		if testMSBBit(body, bit) {
			t.Fatalf("class0 field1 sibling presence bit %d is true, want false", bit)
		}
	}
	for _, bit := range []int{field8Start, field8Start + 0x24, field8Start + 255} {
		if testMSBBit(body, bit) {
			t.Fatalf("class0 field1 field8 bit %d is true, want false", bit-field8Start)
		}
	}
	for _, bit := range []int{field9Bit, field10Bit, field11Bit, field12Bit, field13Bit} {
		if testMSBBit(body, bit) {
			t.Fatalf("class0 field1 trailing presence bit %d is true, want false", bit)
		}
	}
}

func assertType4Class0Field11Ones(t *testing.T, body []byte) {
	t.Helper()

	const (
		field1Bit    = 65
		field8Start  = field1Bit + 7
		field9Bit    = field8Start + 256
		field10Bit   = field9Bit + 1
		field11Bit   = field10Bit + 1
		field11Start = field11Bit + 1
		field12Bit   = field11Start + 256*66
		field13Bit   = field12Bit + 1
		totalBits    = field13Bit + 1
	)

	if wantLen := (totalBits + 7) / 8; len(body) != wantLen {
		t.Fatalf("class0 field11 body len = %d, want %d", len(body), wantLen)
	}
	for _, bit := range []int{field1Bit, field1Bit + 1, field1Bit + 2, field1Bit + 3, field1Bit + 4, field1Bit + 5, field1Bit + 6} {
		if testMSBBit(body, bit) {
			t.Fatalf("class0 field11 sibling presence bit %d is true, want false", bit)
		}
	}
	for _, bit := range []int{field8Start, field8Start + 0x24, field8Start + 255} {
		if testMSBBit(body, bit) {
			t.Fatalf("class0 field11 field8 bit %d is true, want false", bit-field8Start)
		}
	}
	if testMSBBit(body, field9Bit) || testMSBBit(body, field10Bit) {
		t.Fatalf("class0 field11 field9/field10 presence is true, want false")
	}
	if !testMSBBit(body, field11Bit) {
		t.Fatalf("class0 field11 presence is false, want true")
	}
	for _, index := range []int{0, 0x24, 255} {
		start := field11Start + index*66
		if !testMSBBit(body, start) {
			t.Fatalf("class0 field11[%d] field0 presence is false, want true", index)
		}
		if got := testMSBUint(body, start+1, 32); got != 1 {
			t.Fatalf("class0 field11[%d] field0 value = %#x, want 1", index, got)
		}
		if !testMSBBit(body, start+33) {
			t.Fatalf("class0 field11[%d] field1 presence is false, want true", index)
		}
		if got := testMSBUint(body, start+34, 32); got != 1 {
			t.Fatalf("class0 field11[%d] field1 value = %#x, want 1", index, got)
		}
	}
	if testMSBBit(body, field12Bit) || testMSBBit(body, field13Bit) {
		t.Fatalf("class0 field11 scalar tail presence is true, want false")
	}
}

func assertType4Class0NumericNestedField7Ones(t *testing.T, body []byte) {
	t.Helper()

	const (
		field6Start  = 71
		field7Bit    = field6Start + 128*33
		field7Start  = field7Bit + 1
		field8Start  = field7Start + 1024*3
		field9Bit    = field8Start + 256
		field9Start  = field9Bit + 1
		field10Bit   = field9Start + 27*16
		field10Start = field10Bit + 1
		field11Bit   = field10Start + 5*16
		field12Bit   = field11Bit + 1
		field13Bit   = field12Bit + 1
		totalBits    = field13Bit + 1
	)

	if wantLen := (totalBits + 7) / 8; len(body) != wantLen {
		t.Fatalf("class0 numeric nested field7 body len = %d, want %d", len(body), wantLen)
	}
	for _, bit := range []int{65, 66, 67, 68, 69} {
		if testMSBBit(body, bit) {
			t.Fatalf("class0 numeric nested field7 field presence bit %d is true, want false", bit)
		}
	}
	if !testMSBBit(body, 70) {
		t.Fatalf("class0 numeric nested field7 field6 presence is false, want true")
	}
	for _, index := range []int{0, 0x24, 127} {
		start := field6Start + index*33
		if !testMSBBit(body, start) {
			t.Fatalf("class0 numeric nested field7 field6[%d] presence is false, want true", index)
		}
		if got := testMSBUint(body, start+1, 32); got != 0x80000001 {
			t.Fatalf("class0 numeric nested field7 field6[%d] encoded value = %#x, want 0x80000001", index, got)
		}
	}
	if !testMSBBit(body, field7Bit) {
		t.Fatalf("class0 numeric nested field7 presence is false, want true")
	}
	for _, index := range []int{0, 0x24, 1023} {
		start := field7Start + index*3
		if !testMSBBit(body, start) {
			t.Fatalf("class0 numeric nested field7[%d] presence is false, want true", index)
		}
		if got := testMSBUint(body, start+1, 2); got != 2 {
			t.Fatalf("class0 numeric nested field7[%d] encoded value = %#x, want 2", index, got)
		}
	}
	for _, bit := range []int{field8Start, field8Start + 0x24, field8Start + 255} {
		if testMSBBit(body, bit) {
			t.Fatalf("class0 numeric nested field7 field8 bit %d is true, want false", bit-field8Start)
		}
	}
	if !testMSBBit(body, field9Bit) {
		t.Fatalf("class0 numeric nested field7 field9 presence is false, want true")
	}
	for _, index := range []int{0, 26} {
		start := field9Start + index*16
		if got := testMSBUint(body, start, 16); got != 0x8001 {
			t.Fatalf("class0 numeric nested field7 field9[%d] encoded value = %#x, want 0x8001", index, got)
		}
	}
	if !testMSBBit(body, field10Bit) {
		t.Fatalf("class0 numeric nested field7 field10 presence is false, want true")
	}
	for _, index := range []int{0, 4} {
		start := field10Start + index*16
		if got := testMSBUint(body, start, 16); got != 0x8001 {
			t.Fatalf("class0 numeric nested field7 field10[%d] encoded value = %#x, want 0x8001", index, got)
		}
	}
	if testMSBBit(body, field11Bit) || testMSBBit(body, field12Bit) || testMSBBit(body, field13Bit) {
		t.Fatalf("class0 numeric nested field7 field11/12/13 presence is true, want all false")
	}
}

func assertType4Class0NumericNestedOnes(t *testing.T, body []byte) {
	t.Helper()

	const (
		field6Start  = 71
		field7Bit    = field6Start + 128*33
		field8Start  = field7Bit + 1
		field9Bit    = field8Start + 256
		field9Start  = field9Bit + 1
		field10Bit   = field9Start + 27*16
		field10Start = field10Bit + 1
		field11Bit   = field10Start + 5*16
		field12Bit   = field11Bit + 1
		field13Bit   = field12Bit + 1
		totalBits    = field13Bit + 1
	)

	if wantLen := (totalBits + 7) / 8; len(body) != wantLen {
		t.Fatalf("class0 numeric nested body len = %d, want %d", len(body), wantLen)
	}
	if !testMSBBit(body, 0) {
		t.Fatalf("class0 numeric nested field0 presence is false, want true")
	}
	if got := testMSBUint(body, 1, 64); got != type4ParentDescriptorKey {
		t.Fatalf("class0 numeric nested key = %#x, want %#x", got, uint64(type4ParentDescriptorKey))
	}
	for _, bit := range []int{65, 66, 67, 68, 69} {
		if testMSBBit(body, bit) {
			t.Fatalf("class0 numeric nested field presence bit %d is true, want false", bit)
		}
	}
	if !testMSBBit(body, 70) {
		t.Fatalf("class0 numeric nested field6 presence is false, want true")
	}
	for _, index := range []int{0, 0x24, 127} {
		start := field6Start + index*33
		if !testMSBBit(body, start) {
			t.Fatalf("class0 numeric nested field6[%d] presence is false, want true", index)
		}
		if got := testMSBUint(body, start+1, 32); got != 0x80000001 {
			t.Fatalf("class0 numeric nested field6[%d] encoded value = %#x, want 0x80000001", index, got)
		}
	}
	if testMSBBit(body, field7Bit) {
		t.Fatalf("class0 numeric nested field7 presence is true, want false")
	}
	for _, bit := range []int{field8Start, field8Start + 0x24, field8Start + 255} {
		if testMSBBit(body, bit) {
			t.Fatalf("class0 numeric nested field8 bit %d is true, want false", bit-field8Start)
		}
	}
	if !testMSBBit(body, field9Bit) {
		t.Fatalf("class0 numeric nested field9 presence is false, want true")
	}
	for _, index := range []int{0, 26} {
		start := field9Start + index*16
		if got := testMSBUint(body, start, 16); got != 0x8001 {
			t.Fatalf("class0 numeric nested field9[%d] encoded value = %#x, want 0x8001", index, got)
		}
	}
	if !testMSBBit(body, field10Bit) {
		t.Fatalf("class0 numeric nested field10 presence is false, want true")
	}
	for _, index := range []int{0, 4} {
		start := field10Start + index*16
		if got := testMSBUint(body, start, 16); got != 0x8001 {
			t.Fatalf("class0 numeric nested field10[%d] encoded value = %#x, want 0x8001", index, got)
		}
	}
	if testMSBBit(body, field11Bit) || testMSBBit(body, field12Bit) || testMSBBit(body, field13Bit) {
		t.Fatalf("class0 numeric nested field11/12/13 presence is true, want all false")
	}
}

func assertType4Class0ScalarOnes(t *testing.T, body []byte) {
	t.Helper()

	if !testMSBBit(body, 0) {
		t.Fatalf("class0 scalar mode field0 presence is false, want true")
	}
	if got := testMSBUint(body, 1, 64); got != type4ParentDescriptorKey {
		t.Fatalf("class0 scalar mode key = %#x, want %#x", got, uint64(type4ParentDescriptorKey))
	}
	if testMSBBit(body, 65) {
		t.Fatalf("class0 scalar mode field1 presence is true, want false")
	}
	if !testMSBBit(body, 66) {
		t.Fatalf("class0 scalar mode field2 presence is false, want true")
	}
	if got := testMSBUint(body, 67, 64); got != 1 {
		t.Fatalf("class0 scalar mode field2 value = %#x, want 1", got)
	}
	if testMSBBit(body, 131) {
		t.Fatalf("class0 scalar mode field3 presence is true, want false")
	}
	if !testMSBBit(body, 132) {
		t.Fatalf("class0 scalar mode field4 presence is false, want true")
	}
	if got := testMSBUint(body, 133, 2); got != 2 {
		t.Fatalf("class0 scalar mode field4 encoded value = %#x, want 2", got)
	}
	if testMSBBit(body, 135) || testMSBBit(body, 136) || testMSBBit(body, 137) {
		t.Fatalf("class0 scalar mode field5/6/7 nested presence is true, want all false")
	}
	for bit := 138; bit < 138+256; bit++ {
		if testMSBBit(body, bit) {
			t.Fatalf("class0 scalar mode field8 bit %d is true, want false", bit-138)
		}
	}
	if testMSBBit(body, 394) || testMSBBit(body, 395) || testMSBBit(body, 396) {
		t.Fatalf("class0 scalar mode field9/10/11 nested presence is true, want all false")
	}
	if !testMSBBit(body, 397) {
		t.Fatalf("class0 scalar mode field12 presence is false, want true")
	}
	if got := testMSBUint(body, 398, 32); got != 0x80000001 {
		t.Fatalf("class0 scalar mode field12 encoded value = %#x, want 0x80000001", got)
	}
	if !testMSBBit(body, 430) {
		t.Fatalf("class0 scalar mode field13 presence is false, want true")
	}
	if got := testMSBUint(body, 431, 32); got != 1 {
		t.Fatalf("class0 scalar mode field13 encoded value = %#x, want 1", got)
	}
}

func assertType4Class0Field8Mode(t *testing.T, mode string, body []byte, field8 type4Class0Field8Mode) {
	t.Helper()

	const field8Start = 1 + 64 + 7
	switch field8 {
	case type4Class0Field8Index24Value1:
		bit := field8Start + 0x24
		if !testMSBBit(body, bit) {
			t.Fatalf("%s field8[0x24] present bit is false, want true", mode)
		}
		if got := testMSBUint(body, bit+1, 2); got != 2 {
			t.Fatalf("%s field8[0x24] encoded value = %#x, want 2", mode, got)
		}
		if testMSBBit(body, bit+3) {
			t.Fatalf("%s field8[0x25] present bit is true, want false", mode)
		}
	case type4Class0Field8AllValue1:
		if !testMSBBit(body, field8Start) {
			t.Fatalf("%s field8[0] present bit is false, want true", mode)
		}
		if got := testMSBUint(body, field8Start+1, 2); got != 2 {
			t.Fatalf("%s field8[0] encoded value = %#x, want 2", mode, got)
		}
		if !testMSBBit(body, field8Start+3) {
			t.Fatalf("%s field8[1] present bit is false, want true", mode)
		}
	default:
		t.Fatalf("%s unexpected field8 mode %d", mode, field8)
	}
}

func testMSBBit(data []byte, bit int) bool {
	return data[bit/8]&(1<<uint(7-bit%8)) != 0
}

func testMSBUint(data []byte, startBit int, width int) uint64 {
	var value uint64
	for i := 0; i < width; i++ {
		value <<= 1
		if testMSBBit(data, startBit+i) {
			value |= 1
		}
	}
	return value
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
