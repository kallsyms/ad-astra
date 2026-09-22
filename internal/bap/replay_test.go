package bap

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/internal/wire"
)

func TestCaptureReplaySchedulesStartupFramesInServerStreamOrder(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":2,"id":30,"context":0,"payload_hex":"aa"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":2,"id":25,"context":1,"payload_hex":"bb"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":121,"context":2,"payload_hex":""}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":4,"payload_hex":"02bd"}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":2,"id":31,"context":0,"payload_hex":"00c8aa"}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":2,"id":26,"context":1,"payload_hex":"00c8bb"}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":122,"context":2,"payload_hex":"00c8"}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":1,"payload_hex":"aabb"}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":4,"payload_hex":"00c802bd1800000140"}
`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		PreservePreActivityLaunchCompletionRecords: true,
	})
	clear, ok := session.clearResponse(0x1e)
	if !ok {
		t.Fatal("missing clear 0x1f response")
	}
	if clear.id != 0x1f || clear.context != 0 || hex.EncodeToString(clear.payload) != "00c8aa" {
		t.Fatalf("clear response = id %#x context %d payload %x, want 0x1f/0/00c8aa", clear.id, clear.context, clear.payload)
	}

	frames, ok := session.framesForClient(0x79, 2, nil)
	if !ok {
		t.Fatal("missing 0x79 replay response")
	}
	assertCapturedIDs(t, frames, []uint16{0x7a})

	frames, ok = session.framesForClient(0x0a, 4, []byte{0x02, 0xbd})
	if !ok {
		t.Fatal("missing 0x0a replay response")
	}
	assertCapturedIDs(t, frames, []uint16{0x7b, 0x0b})
	if got := hex.EncodeToString(frames[1].payload); got != "00c802bd1800000140" {
		t.Fatalf("0x0b payload = %s, want captured payload", got)
	}
}

func TestRewriteCaptureReplayPeerUDPEndpointRewritesDemonwarePeerRecord(t *testing.T) {
	payload := mustDecodeHexForTest(t, "00c8080110e5fe9ab1a2da8dfd191a570a520a3e0a3ccb270b4d732282dac0a800f8020c00ff00ff000000ff00ff0000422c1866020cfc0fe6dbe73501000000000041f4a260cc5968903ed83ec371bcc00f120641424d322d351db63e783f2d0000803f109003")
	rewritten, ok := (&Server{ReplayPeerUDPEndpoint: "127.0.0.2:3074"}).rewriteCaptureReplayPeerUDPEndpoint(0x2b, payload)
	if !ok {
		t.Fatal("expected peer UDP endpoint rewrite")
	}
	if bytes.Contains(rewritten, mustDecodeHexForTest(t, "c0a800f8020c")) {
		t.Fatalf("rewritten payload still contains captured private endpoint: %x", rewritten)
	}
	if bytes.Contains(rewritten, mustDecodeHexForTest(t, "422c1866020c")) {
		t.Fatalf("rewritten payload still contains captured public endpoint: %x", rewritten)
	}
	if got := bytes.Count(rewritten, mustDecodeHexForTest(t, "7f000002020c")); got != 2 {
		t.Fatalf("rewritten local endpoint count = %d, want 2 in %x", got, rewritten)
	}
	if bytes.Contains(payload, mustDecodeHexForTest(t, "7f000002020c")) {
		t.Fatal("rewrite mutated original payload")
	}
}

func TestRewriteCaptureReplayPeerUDPEndpointNoneUsesNoPeerResponse(t *testing.T) {
	payload := mustDecodeHexForTest(t, "00c8080110e5fe9ab1a2da8dfd191a570a520a3e0a3ccb270b4d732282dac0a800f8020c00ff00ff000000ff00ff0000422c1866020cfc0fe6dbe73501000000000041f4a260cc5968903ed83ec371bcc00f120641424d322d351db63e783f2d0000803f109003")
	rewritten, ok := (&Server{ReplayPeerUDPEndpoint: "none"}).rewriteCaptureReplayPeerUDPEndpoint(0x2b, payload)
	if !ok {
		t.Fatal("expected peer UDP endpoint no-peer rewrite")
	}
	if got, want := hex.EncodeToString(rewritten), "00c8080110e5fe9ab1a2da8dfd191a03109003"; got != want {
		t.Fatalf("rewritten no-peer payload = %s, want %s", got, want)
	}
	if bytes.Contains(payload, mustDecodeHexForTest(t, "1a03109003")) {
		t.Fatal("rewrite mutated original payload")
	}
}

func TestRewriteCaptureReplayPeerUDPEndpointZeroesDemonwarePeerRecord(t *testing.T) {
	payload := mustDecodeHexForTest(t, "00c8080110e5fe9ab1a2da8dfd191a570a520a3e0a3ccb270b4d732282dac0a800f8020c00ff00ff000000ff00ff0000422c1866020cfc0fe6dbe73501000000000041f4a260cc5968903ed83ec371bcc00f120641424d322d351db63e783f2d0000803f109003")
	rewritten, ok := (&Server{ReplayPeerUDPEndpoint: "zero"}).rewriteCaptureReplayPeerUDPEndpoint(0x2b, payload)
	if !ok {
		t.Fatal("expected peer UDP endpoint zero rewrite")
	}
	if bytes.Contains(rewritten, mustDecodeHexForTest(t, "c0a800f8020c")) {
		t.Fatalf("rewritten payload still contains captured private endpoint: %x", rewritten)
	}
	if bytes.Contains(rewritten, mustDecodeHexForTest(t, "422c1866020c")) {
		t.Fatalf("rewritten payload still contains captured public endpoint: %x", rewritten)
	}
	if got := bytes.Count(rewritten, mustDecodeHexForTest(t, "000000000000")); got != 2 {
		t.Fatalf("rewritten zero endpoint count = %d, want 2 in %x", got, rewritten)
	}
	if bytes.Contains(payload, mustDecodeHexForTest(t, "000000000000")) {
		t.Fatal("rewrite mutated original payload")
	}
}

func TestRewriteCaptureReplayPeerUDPEndpointRewritesActivityStateEndpoints(t *testing.T) {
	payload := mustDecodeHexForTest(t, "71d96ae1e58623cf3809f431fa8374f64b68102c26dd945a0024c0a81208020c00ff00ff000000ff00ff0000b06b1a3e020c00248df694270200000000000002ec7001a5f28000226aa169cc90e67681b702ebd83e7cbc58938f9643c6e2e06302d94e804f45ffd90c02000403edf6cd50caaa8d")
	rewritten, ok := (&Server{ReplayPeerUDPEndpoint: "127.0.0.2:3074"}).rewriteCaptureReplayPeerUDPEndpoint(0x12d, payload)
	if !ok {
		t.Fatal("expected activity-state peer UDP endpoint rewrite")
	}
	if bytes.Contains(rewritten, mustDecodeHexForTest(t, "c0a81208020c")) {
		t.Fatalf("rewritten payload still contains captured private endpoint: %x", rewritten)
	}
	if bytes.Contains(rewritten, mustDecodeHexForTest(t, "b06b1a3e020c")) {
		t.Fatalf("rewritten payload still contains captured public endpoint: %x", rewritten)
	}
	if bytes.Contains(rewritten, mustDecodeHexForTest(t, "03edf6cd")) {
		t.Fatalf("rewritten payload still contains captured activity-state endpoint IP: %x", rewritten)
	}
	if got := bytes.Count(rewritten, mustDecodeHexForTest(t, "7f000002020c")); got != 2 {
		t.Fatalf("rewritten local endpoint count = %d, want 2 in %x", got, rewritten)
	}
	if got := rewritten[0x6c:0x70]; !bytes.Equal(got, mustDecodeHexForTest(t, "7f000002")) {
		t.Fatalf("rewritten activity-state tail IP = %x, want 7f000002", got)
	}
	if bytes.Contains(payload, mustDecodeHexForTest(t, "7f000002020c")) {
		t.Fatal("rewrite mutated original payload")
	}
}

func TestRewriteCaptureReplayPeerUDPEndpointNoneZeroesActivityStateEndpoints(t *testing.T) {
	payload := mustDecodeHexForTest(t, "71d96ae1e58623cf3809f431fa8374f64b68102c26dd945a0024c0a81208020c00ff00ff000000ff00ff0000b06b1a3e020c00248df694270200000000000002ec7001a5f28000226aa169cc90e67681b702ebd83e7cbc58938f9643c6e2e06302d94e804f45ffd90c02000403edf6cd50caaa8d")
	rewritten, ok := (&Server{ReplayPeerUDPEndpoint: "none"}).rewriteCaptureReplayPeerUDPEndpoint(0x12d, payload)
	if !ok {
		t.Fatal("expected activity-state peer UDP endpoint zero rewrite")
	}
	if got := rewritten[0x1a:0x20]; !bytes.Equal(got, make([]byte, 6)) {
		t.Fatalf("rewritten private endpoint = %x, want zero", got)
	}
	if got := rewritten[0x2c:0x32]; !bytes.Equal(got, make([]byte, 6)) {
		t.Fatalf("rewritten public endpoint = %x, want zero", got)
	}
	if got := rewritten[0x6c:0x70]; !bytes.Equal(got, make([]byte, 4)) {
		t.Fatalf("rewritten activity-state tail IP = %x, want zero", got)
	}
	if bytes.Contains(rewritten, mustDecodeHexForTest(t, "03edf6cd")) {
		t.Fatalf("rewritten payload still contains captured activity-state endpoint IP: %x", rewritten)
	}
	if got := hex.EncodeToString(payload[0x1a:0x20]); got != "c0a81208020c" {
		t.Fatalf("rewrite mutated original private endpoint = %s", got)
	}
}

func TestRewriteCaptureReplayPeerUDPEndpointIgnoresSyntheticActivityState(t *testing.T) {
	payload := make([]byte, 0x80)
	rewritten, ok := (&Server{ReplayPeerUDPEndpoint: "127.0.0.2:3074"}).rewriteCaptureReplayPeerUDPEndpoint(0x12d, payload)
	if ok {
		t.Fatal("unexpected activity-state peer UDP endpoint rewrite")
	}
	if !bytes.Equal(rewritten, payload) {
		t.Fatalf("synthetic activity-state payload changed: %x", rewritten)
	}
}

func TestRewriteCaptureReplayPeerUDPEndpointCanNoPeerTwoBAndRewriteActivityState(t *testing.T) {
	twoB := mustDecodeHexForTest(t, "00c8080110e5fe9ab1a2da8dfd191a570a520a3e0a3ccb270b4d732282dac0a800f8020c00ff00ff000000ff00ff0000422c1866020cfc0fe6dbe73501000000000041f4a260cc5968903ed83ec371bcc00f120641424d322d351db63e783f2d0000803f109003")
	activityState := mustDecodeHexForTest(t, "71d96ae1e58623cf3809f431fa8374f64b68102c26dd945a0024c0a81208020c00ff00ff000000ff00ff0000b06b1a3e020c00248df694270200000000000002ec7001a5f28000226aa169cc90e67681b702ebd83e7cbc58938f9643c6e2e06302d94e804f45ffd90c02000403edf6cd50caaa8d")
	server := &Server{
		ReplayPeerUDPEndpoint:          "none",
		ReplayActivityStateUDPEndpoint: "127.0.0.2:3074",
	}

	rewrittenTwoB, ok := server.rewriteCaptureReplayPeerUDPEndpoint(0x2b, twoB)
	if !ok {
		t.Fatal("expected 0x2b no-peer rewrite")
	}
	if got, want := hex.EncodeToString(rewrittenTwoB), "00c8080110e5fe9ab1a2da8dfd191a03109003"; got != want {
		t.Fatalf("0x2b rewrite = %s, want %s", got, want)
	}

	rewrittenActivityState, ok := server.rewriteCaptureReplayPeerUDPEndpoint(0x12d, activityState)
	if !ok {
		t.Fatal("expected 0x12d activity-state endpoint rewrite")
	}
	if bytes.Contains(rewrittenActivityState, mustDecodeHexForTest(t, "03edf6cd")) {
		t.Fatalf("rewritten 0x12d still contains captured AWS IP: %x", rewrittenActivityState)
	}
	if got := rewrittenActivityState[0x6c:0x70]; !bytes.Equal(got, mustDecodeHexForTest(t, "7f000002")) {
		t.Fatalf("rewritten 0x12d tail IP = %x, want 7f000002", got)
	}
	if got := bytes.Count(rewrittenActivityState, mustDecodeHexForTest(t, "7f000002020c")); got != 2 {
		t.Fatalf("rewritten 0x12d socket endpoint count = %d, want 2 in %x", got, rewrittenActivityState)
	}
}

func TestSuppressCaptureReplayPeerUDPFrame(t *testing.T) {
	payload := mustDecodeHexForTest(t, "00c8080110e5fe9ab1a2da8dfd191a570a520a3e0a3ccb270b4d732282dac0a800f8020c00ff00ff000000ff00ff0000422c1866020cfc0fe6dbe73501000000000041f4a260cc5968903ed83ec371bcc00f120641424d322d351db63e783f2d0000803f109003")
	srv := &Server{ReplayPeerUDPEndpoint: "drop"}
	if !srv.suppressCaptureReplayPeerUDPFrame(0x2b, payload) {
		t.Fatal("expected Demonware peer 0x2b frame to be suppressed")
	}
	if srv.suppressCaptureReplayPeerUDPFrame(0x2a, payload) {
		t.Fatal("unexpected suppression for non-0x2b frame")
	}
	if (&Server{}).suppressCaptureReplayPeerUDPFrame(0x2b, payload) {
		t.Fatal("unexpected suppression without drop mode")
	}
	if srv.suppressCaptureReplayPeerUDPFrame(0x2b, mustDecodeHexForTest(t, "00c8080310e3d89180d8fceda1d3012a00")) {
		t.Fatal("unexpected suppression for non-peer 0x2b frame")
	}
}

func TestCaptureReplayRepeatsLastTwoBSubtypeResponseWithLiveContextAndToken(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":42,"context":80,"payload_hex":"0802100118aa01","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":43,"context":80,"payload_hex":"00c8080110aa011a01ff","frame_ts":1.010,"frame_order":11,"frame_offset":10}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0x2a, 80, mustDecodeHexForTest(t, "0802100118aa01"))
	if !ok {
		t.Fatal("missing captured 0x2a subtype-1 response")
	}
	assertCapturedIDs(t, frames, []uint16{0x2b})

	frames, ok = session.framesForClient(0x2a, 81, mustDecodeHexForTest(t, "0802100118bb01"))
	if !ok {
		t.Fatal("missing repeated 0x2a subtype-1 response")
	}
	assertCapturedIDs(t, frames, []uint16{0x2b})
	if frames[0].context != 81 {
		t.Fatalf("repeated 0x2b context = %d, want live context 81", frames[0].context)
	}
	if got := hex.EncodeToString(frames[0].payload); got != "00c8080110bb011a01ff" {
		t.Fatalf("repeated 0x2b payload = %s, want live token rewritten", got)
	}
}

func TestCaptureReplaySynthesizesSubtypeThreeTwoBStatus(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":32,"context":7,"payload_hex":"","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":33,"context":7,"payload_hex":"00c82000","frame_ts":1.010,"frame_order":11,"frame_offset":10}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0x2a, 40, mustDecodeHexForTest(t, "0802100318bb01"))
	if !ok {
		t.Fatal("missing synthetic 0x2a subtype-3 response")
	}
	assertCapturedIDs(t, frames, []uint16{0x2b})
	if frames[0].context != 40 {
		t.Fatalf("synthetic 0x2b context = %d, want live context 40", frames[0].context)
	}
	if got := hex.EncodeToString(frames[0].payload); got != "00c8080310bb012a00" {
		t.Fatalf("synthetic 0x2b payload = %s, want live subtype-3 token", got)
	}
}

func TestCaptureReplaySyntheticSubtypeThreePromotesFutureLaunchTail(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":171,"context":20,"payload_hex":"aa","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":30,"payload_hex":"01","frame_ts":1.010,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":18,"context":21,"payload_hex":"bb","frame_ts":2.000,"frame_order":20,"frame_offset":20}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":19,"context":21,"payload_hex":"00c8","frame_ts":2.010,"frame_order":21,"frame_offset":30}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":31,"payload_hex":"02","frame_ts":2.020,"frame_order":22,"frame_offset":40}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":42,"context":22,"payload_hex":"0802100118aa01","frame_ts":3.000,"frame_order":30,"frame_offset":50}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":43,"context":22,"payload_hex":"00c8080110aa011a01ff","frame_ts":3.010,"frame_order":31,"frame_offset":60}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":32,"payload_hex":"03","frame_ts":3.020,"frame_order":32,"frame_offset":70}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":16,"context":23,"payload_hex":"0000000000000000","frame_ts":4.000,"frame_order":40,"frame_offset":80}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":17,"context":23,"payload_hex":"00c80000000000000000ac61387500007531","frame_ts":4.010,"frame_order":41,"frame_offset":90}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0xab, 20, []byte{0xaa})
	if !ok {
		t.Fatal("missing captured 0xab response")
	}
	assertCapturedIDs(t, frames, []uint16{0x7b})

	frames, ok = session.framesForClient(0x2a, 24, mustDecodeHexForTest(t, "0802100318bb01"))
	if !ok {
		t.Fatal("missing synthetic subtype-3 response")
	}
	assertCapturedIDs(t, frames, []uint16{0x2b, 0x7b, 0x7b})
	if session.eventIndex != 8 {
		t.Fatalf("eventIndex = %d, want next endpoint index 8", session.eventIndex)
	}

	frames, ok = session.framesForClient(0x10, 25, mustDecodeHexForTest(t, "0000000000000000"))
	if !ok {
		t.Fatal("endpoint should remain matchable after synthetic subtype-3 promotion")
	}
	assertCapturedIDs(t, frames, []uint16{0x11})
}

func TestCaptureReplayRepeatedSubtypeThreePromotesFutureLaunchTail(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":171,"context":20,"payload_hex":"bb","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":30,"payload_hex":"01","frame_ts":1.010,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":18,"context":21,"payload_hex":"cc","frame_ts":2.000,"frame_order":20,"frame_offset":20}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":19,"context":21,"payload_hex":"00c8","frame_ts":2.010,"frame_order":21,"frame_offset":30}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":31,"payload_hex":"02","frame_ts":2.020,"frame_order":22,"frame_offset":40}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":42,"context":22,"payload_hex":"0802100118cc01","frame_ts":3.000,"frame_order":30,"frame_offset":50}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":43,"context":22,"payload_hex":"00c8080110cc011a01ff","frame_ts":3.010,"frame_order":31,"frame_offset":60}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":32,"payload_hex":"03","frame_ts":3.020,"frame_order":32,"frame_offset":70}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":16,"context":23,"payload_hex":"0000000000000000","frame_ts":4.000,"frame_order":40,"frame_offset":80}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":17,"context":23,"payload_hex":"00c80000000000000000ac61387500007531","frame_ts":4.010,"frame_order":41,"frame_offset":90}
`)

	session := replay.newSession()
	session.rememberReusableResponsesFromFrames([]capturedBAPFrame{{
		direction: "server_to_client",
		frameKind: 1,
		id:        0x2b,
		context:   10,
		payload:   mustDecodeHexForTest(t, "00c8080310aa012a00"),
	}})

	frames, ok := session.framesForClient(0xab, 20, []byte{0xbb})
	if !ok {
		t.Fatal("missing captured post-activity 0xab response")
	}
	assertCapturedIDs(t, frames, []uint16{0x7b})

	frames, ok = session.framesForClient(0x2a, 24, mustDecodeHexForTest(t, "0802100318dd01"))
	if !ok {
		t.Fatal("missing repeated subtype-3 response")
	}
	assertCapturedIDs(t, frames, []uint16{0x2b, 0x7b, 0x7b})
	if got := hex.EncodeToString(frames[0].payload); got != "00c8080310dd012a00" {
		t.Fatalf("repeated subtype-3 payload = %s, want live token rewritten", got)
	}
	if session.eventIndex != 8 {
		t.Fatalf("eventIndex = %d, want next endpoint index 8", session.eventIndex)
	}

	frames, ok = session.framesForClient(0x10, 25, mustDecodeHexForTest(t, "0000000000000000"))
	if !ok {
		t.Fatal("endpoint should remain matchable after repeated subtype-3 promotion")
	}
	assertCapturedIDs(t, frames, []uint16{0x11})
}

func TestCaptureReplayRepeatedSubtypeThreeReleasesDeferredEndpointTail(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":42,"context":80,"payload_hex":"0802100318aa01","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":43,"context":80,"payload_hex":"00c8080310aa012a00","frame_ts":1.010,"frame_order":11,"frame_offset":10}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0x2a, 80, mustDecodeHexForTest(t, "0802100318aa01"))
	if !ok {
		t.Fatal("missing captured 0x2a subtype-3 response")
	}
	assertCapturedIDs(t, frames, []uint16{0x2b})
	session.pendingEndpointLaunchTail = []capturedBAPFrame{{
		direction: "server_to_client",
		frameKind: 1,
		id:        0x7b,
		context:   81,
		payload:   []byte{0xaa},
	}}

	frames, ok = session.framesForClient(0x2a, 81, mustDecodeHexForTest(t, "0802100318bb01"))
	if !ok {
		t.Fatal("missing repeated 0x2a subtype-3 response")
	}
	assertCapturedIDs(t, frames, []uint16{0x2b, 0x7b})
	if len(session.pendingEndpointLaunchTail) != 0 {
		t.Fatal("deferred endpoint tail was not released")
	}
}

func TestCaptureReplayTimelineSendsFramesBetweenCapturedClientFrames(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":121,"context":2,"payload_hex":"","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":122,"context":2,"payload_hex":"00c8","frame_ts":1.020,"frame_order":11,"frame_offset":0}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":12,"context":6,"payload_hex":"044000000007bad13f","frame_ts":2.000,"frame_order":20,"frame_offset":100}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":13,"context":6,"payload_hex":"00c8","frame_ts":2.020,"frame_order":21,"frame_offset":100}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":1,"payload_hex":"aabb","frame_ts":2.500,"frame_order":22,"frame_offset":130}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":32,"context":7,"payload_hex":"","frame_ts":2.700,"frame_order":23,"frame_offset":120}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":33,"context":7,"payload_hex":"00c82000","frame_ts":2.730,"frame_order":24,"frame_offset":160}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":8,"payload_hex":"02bd","frame_ts":3.000,"frame_order":25,"frame_offset":140}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":2,"payload_hex":"ccdd","frame_ts":3.010,"frame_order":26,"frame_offset":180}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":8,"payload_hex":"00c802bd1800000140","frame_ts":3.020,"frame_order":27,"frame_offset":210}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0x79, 2, nil)
	if !ok {
		t.Fatal("missing 0x79 replay response")
	}
	assertCapturedIDs(t, frames, []uint16{0x7a})

	frames, ok = session.framesForClient(0x0c, 6, mustDecodeHexForTest(t, "044000000007bad13f"))
	if !ok {
		t.Fatal("missing 0x0c timeline replay response")
	}
	assertCapturedIDs(t, frames, []uint16{0x0d, 0x7b})

	frames, ok = session.framesForClient(0x20, 7, nil)
	if !ok {
		t.Fatal("missing 0x20 timeline replay response")
	}
	assertCapturedIDs(t, frames, []uint16{0x21})

	frames, ok = session.framesForClient(0x0a, 8, []byte{0x02, 0xbd})
	if !ok {
		t.Fatal("missing 0x0a timeline replay response")
	}
	assertCapturedIDs(t, frames, []uint16{0x7b, 0x0b})
}

func TestCaptureReplayPreservesUntimedFileOrder(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":250,"context":1,"payload_hex":"","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":251,"context":1,"payload_hex":"00c8","frame_ts":1.010,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":18,"context":77,"payload_hex":"004c5486fb7e3c00"}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":19,"context":77,"payload_hex":"00c80880f8f8dbef9095261000"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":42,"context":78,"payload_hex":"0802100418aaaaaaaa"}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":43,"context":78,"payload_hex":"00c8080410aaaaaaaa"}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0xfa, 1, nil)
	if !ok {
		t.Fatal("missing initial timed keepalive response")
	}
	assertCapturedIDs(t, frames, []uint16{0xfb})

	frames, ok = session.framesForClient(0x12, 150, mustDecodeHexForTest(t, "004c5486fb7e3c00"))
	if !ok {
		t.Fatal("missing untimed 0x12 replay response")
	}
	assertCapturedIDs(t, frames, []uint16{0x13})
	if frames[0].context != 150 {
		t.Fatalf("0x13 context = %d, want live context 150", frames[0].context)
	}

	frames, ok = session.framesForClient(0x2a, 151, mustDecodeHexForTest(t, "0802100418bbbbbbbb"))
	if !ok {
		t.Fatal("missing untimed 0x2a replay response")
	}
	assertCapturedIDs(t, frames, []uint16{0x2b})
	if frames[0].context != 151 {
		t.Fatalf("0x2b context = %d, want live context 151", frames[0].context)
	}
}

func TestCaptureReplayCanForceNextCapturedExchange(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":250,"context":9,"payload_hex":"","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":251,"context":9,"payload_hex":"00c8","frame_ts":1.010,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":12,"payload_hex":"01f8200000000ef35ec800","frame_ts":2.000,"frame_order":12,"frame_offset":20}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":2,"payload_hex":"aabb","frame_ts":2.020,"frame_order":13,"frame_offset":30}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":12,"payload_hex":"00c801f81800000130","frame_ts":2.030,"frame_order":14,"frame_offset":40}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":250,"context":13,"payload_hex":"","frame_ts":3.000,"frame_order":15,"frame_offset":50}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":251,"context":13,"payload_hex":"00c8","frame_ts":3.010,"frame_order":16,"frame_offset":60}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0xfa, 9, nil)
	if !ok {
		t.Fatal("missing first keepalive replay response")
	}
	assertCapturedIDs(t, frames, []uint16{0xfb})

	exchange, ok := session.forceNextEncryptedExchange()
	if !ok {
		t.Fatal("missing forced captured exchange")
	}
	if exchange.clientFrame.id != 0x0a || exchange.clientFrame.context != 12 {
		t.Fatalf("forced client = %#x/%d, want 0x0a/12", exchange.clientFrame.id, exchange.clientFrame.context)
	}
	assertCapturedIDs(t, exchange.serverFrames, []uint16{0x7b, 0x0b})

	frames, ok = session.framesForClient(0xfa, 13, nil)
	if !ok {
		t.Fatal("missing post-force keepalive replay response")
	}
	assertCapturedIDs(t, frames, []uint16{0xfb})
}

func TestCaptureReplayForceBatchesConsecutiveClientFrames(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":250,"context":18,"payload_hex":"","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":251,"context":18,"payload_hex":"00c8","frame_ts":1.010,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":19,"payload_hex":"00cd80","frame_ts":2.000,"frame_order":12,"frame_offset":20}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":171,"context":20,"payload_hex":"aabbcc","frame_ts":2.001,"frame_order":13,"frame_offset":30}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":19,"payload_hex":"00c800cd1bfffffffffffffffc","frame_ts":2.020,"frame_order":14,"frame_offset":40}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":250,"context":21,"payload_hex":"","frame_ts":3.000,"frame_order":15,"frame_offset":50}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":251,"context":21,"payload_hex":"00c8","frame_ts":3.010,"frame_order":16,"frame_offset":60}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0xfa, 18, nil)
	if !ok {
		t.Fatal("missing first keepalive replay response")
	}
	assertCapturedIDs(t, frames, []uint16{0xfb})

	exchange, ok := session.forceNextEncryptedExchange()
	if !ok {
		t.Fatal("missing forced captured exchange")
	}
	if exchange.clientFrame.id != 0x0a || exchange.clientFrame.context != 19 {
		t.Fatalf("forced primary client = %#x/%d, want 0x0a/19", exchange.clientFrame.id, exchange.clientFrame.context)
	}
	if len(exchange.clientFrames) != 2 {
		t.Fatalf("forced client frame count = %d, want 2", len(exchange.clientFrames))
	}
	assertCapturedIDs(t, exchange.clientFrames, []uint16{0x0a, 0xab})
	assertCapturedIDs(t, exchange.serverFrames, []uint16{0x0b})

	frames, ok = session.framesForClient(0xfa, 21, nil)
	if !ok {
		t.Fatal("missing post-force keepalive replay response")
	}
	assertCapturedIDs(t, frames, []uint16{0xfb})
}

func TestCaptureReplayServerOnlySplitUsesBatchedClientResponses(t *testing.T) {
	clientFrames := []capturedBAPFrame{
		{id: 0x12, context: 21, payload: mustDecodeHexForTest(t, "004c5486fb7e3c00")},
		{id: 0x0a, context: 22, payload: mustDecodeHexForTest(t, "006880e600")},
	}
	serverFrames := []capturedBAPFrame{
		{id: 0x13, context: 21, payload: mustDecodeHexForTest(t, "00c8080111888a82d679be7c1000")},
		{id: 0x7b, context: 6, payload: mustDecodeHexForTest(t, "00000000")},
		{id: 0x0b, context: 22, payload: mustDecodeHexForTest(t, "00c800681800000170")},
	}

	forced, responses := splitCapturedForcedFramesForClients(clientFrames, serverFrames)
	assertCapturedIDs(t, forced, nil)
	if len(responses) != 2 {
		t.Fatalf("response exchange count = %d, want 2", len(responses))
	}
	if responses[0].clientFrame.id != 0x12 || responses[0].clientFrame.context != 21 {
		t.Fatalf("response[0] client = %#x/%d, want 0x12/21", responses[0].clientFrame.id, responses[0].clientFrame.context)
	}
	assertCapturedIDs(t, responses[0].serverFrames, []uint16{0x13, 0x7b})
	if responses[1].clientFrame.id != 0x0a || responses[1].clientFrame.context != 22 {
		t.Fatalf("response[1] client = %#x/%d, want 0x0a/22", responses[1].clientFrame.id, responses[1].clientFrame.context)
	}
	assertCapturedIDs(t, responses[1].serverFrames, []uint16{0x0b})
}

func TestCaptureReplayServerOnlySplitQueuesTenElevenResponse(t *testing.T) {
	clientFrames := []capturedBAPFrame{
		{id: 0x10, context: 28, payload: mustDecodeHexForTest(t, "0000000000000000")},
	}
	serverFrames := []capturedBAPFrame{
		{id: 0x11, context: 28, payload: mustDecodeHexForTest(t, "00c80000000000000000ac61387500007531")},
		{id: 0x7b, context: 8, payload: mustDecodeHexForTest(t, "00000000")},
		{id: 0x7b, context: 9, payload: mustDecodeHexForTest(t, "00000000")},
	}

	forced, responses := splitCapturedForcedFramesForClients(clientFrames, serverFrames)
	assertCapturedIDs(t, forced, nil)
	if len(responses) != 1 {
		t.Fatalf("response exchange count = %d, want 1", len(responses))
	}
	assertCapturedIDs(t, responses[0].serverFrames, []uint16{0x11, 0x7b, 0x7b})
}

func TestCaptureReplayServerOnlySplitKeepsPostResponseFramesQueued(t *testing.T) {
	clientFrames := []capturedBAPFrame{
		{id: 0x0a, context: 29, payload: mustDecodeHexForTest(t, "02bee000")},
	}
	serverFrames := []capturedBAPFrame{
		{id: 0x7b, context: 10, payload: mustDecodeHexForTest(t, "00000000")},
		{id: 0x7b, context: 11, payload: mustDecodeHexForTest(t, "00000000")},
		{id: 0x0b, context: 29, payload: mustDecodeHexForTest(t, "00c802be1800000190")},
		{id: 0x7b, context: 12, payload: mustDecodeHexForTest(t, "00000000")},
	}

	forced, responses := splitCapturedForcedFramesForClients(clientFrames, serverFrames)
	assertCapturedIDs(t, forced, []uint16{0x7b, 0x7b})
	if len(responses) != 1 {
		t.Fatalf("response exchange count = %d, want 1", len(responses))
	}
	assertCapturedIDs(t, responses[0].serverFrames, []uint16{0x0b, 0x7b})
}

func TestCaptureReplayQueuesNoResponseForcedClientFrames(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":19,"payload_hex":"00cd00","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":171,"context":20,"payload_hex":"aabbcc","frame_ts":1.001,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":19,"payload_hex":"00c800cd1bfffffffffffffffc","frame_ts":1.020,"frame_order":12,"frame_offset":20}
`)

	session := replay.newSession()
	session.selectConnection(0x0a)
	exchange, ok := session.forceNextEncryptedExchange()
	if !ok {
		t.Fatal("missing forced captured exchange")
	}
	_, responses := splitCapturedForcedFramesForClients(exchange.allClientFrames(), exchange.serverFrames)
	if len(responses) != 2 {
		t.Fatalf("response exchange count = %d, want 2", len(responses))
	}
	assertCapturedIDs(t, responses[0].serverFrames, []uint16{0x0b})
	assertCapturedIDs(t, responses[1].serverFrames, nil)
	session.queueForcedResponseExchanges(responses)

	frames, ok := session.framesForClient(0xab, 25, mustDecodeHexForTest(t, "aabbccddee"))
	if !ok {
		t.Fatal("missing queued no-response 0xab match")
	}
	if len(frames) != 0 {
		t.Fatalf("0xab response frame count = %d, want 0", len(frames))
	}
}

func TestCaptureReplayConsumesSyntheticIdentityLookupWithDynamicPayload(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":23,"context":14,"payload_hex":"000107ff73706f6f6b792d6f63746f70757334300000000062337573707333000100000000000000","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":24,"context":14,"payload_hex":"00c8000107ff73706f6f6b792d6f63746f707573343000000000623375737073330001000000000000004000000007bad13f","frame_ts":1.020,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":12,"context":15,"payload_hex":"004000000007bad13f","frame_ts":2.000,"frame_order":12,"frame_offset":20}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":13,"context":15,"payload_hex":"00c8","frame_ts":2.020,"frame_order":13,"frame_offset":30}
`)

	session := replay.newSession()
	liveIdentityPayload := mustDecodeHexForTest(t, "000107ff52504353335f374b434a3055495563550000000000000000000000000000000000000000")
	if !session.consumeSyntheticResponse(0x17, 55, liveIdentityPayload) {
		t.Fatal("synthetic 0x17 should consume captured dynamic identity lookup")
	}

	frames, ok := session.framesForClient(0x0c, 56, mustDecodeHexForTest(t, "004000000007bad13f"))
	if !ok {
		t.Fatal("missing post-identity 0x0c response")
	}
	assertCapturedIDs(t, frames, []uint16{0x0d})
	if frames[0].context != 56 {
		t.Fatalf("0x0d context = %d, want live context 56", frames[0].context)
	}
}

func TestCaptureReplaySplitsEarly02BEPollAroundSkippedAcks(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":23,"context":14,"payload_hex":"000107ff73706f6f6b792d6f63746f70757334300000000062337573707333000100000000000000","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":24,"context":14,"payload_hex":"00c8000107ff73706f6f6b792d6f63746f707573343000000000623375737073330001000000000000004000000007bad13f","frame_ts":1.020,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":12,"context":15,"payload_hex":"004000000007bad13f","frame_ts":2.000,"frame_order":12,"frame_offset":20}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":12,"context":16,"payload_hex":"024000000007bad13f","frame_ts":2.001,"frame_order":13,"frame_offset":30}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":13,"context":15,"payload_hex":"00c8","frame_ts":2.020,"frame_order":14,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":13,"context":16,"payload_hex":"00c8","frame_ts":2.021,"frame_order":15,"frame_offset":50}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":4,"payload_hex":"aabb","frame_ts":2.500,"frame_order":16,"frame_offset":60}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":5,"payload_hex":"ccdd","frame_ts":2.501,"frame_order":17,"frame_offset":70}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":17,"payload_hex":"02bee000","frame_ts":3.000,"frame_order":18,"frame_offset":80}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":6,"payload_hex":"eeff","frame_ts":3.020,"frame_order":19,"frame_offset":90}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":7,"payload_hex":"1122","frame_ts":3.021,"frame_order":20,"frame_offset":100}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":17,"payload_hex":"00c802be1800000190","frame_ts":3.022,"frame_order":21,"frame_offset":110}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":26,"payload_hex":"02bee000","frame_ts":4.000,"frame_order":22,"frame_offset":120}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":9,"payload_hex":"3344","frame_ts":4.020,"frame_order":23,"frame_offset":130}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":26,"payload_hex":"00c802be18000001a0","frame_ts":4.021,"frame_order":24,"frame_offset":140}
`)

	session := replay.newSession()
	liveIdentityPayload := mustDecodeHexForTest(t, "000107ff52504353335f374b434a3055495563550000000000000000000000000000000000000000")
	if !session.consumeSyntheticResponse(0x17, 55, liveIdentityPayload) {
		t.Fatal("synthetic 0x17 should consume captured identity lookup")
	}

	frames, ok := session.framesForClient(0x0a, 56, mustDecodeHexForTest(t, "02bee000"))
	if !ok {
		t.Fatal("early 0x02be should match across pending 0x0c ACKs")
	}
	assertCapturedIDs(t, frames, []uint16{0x0b})
	if frames[0].context != 56 {
		t.Fatalf("early 0x0b context = %d, want live 0x02be context 56", frames[0].context)
	}
	if got := hex.EncodeToString(frames[0].payload); got != "00c802be1800000190" {
		t.Fatalf("early 0x0b payload = %s, want captured status", got)
	}

	frames, ok = session.framesForClient(0x0c, 57, mustDecodeHexForTest(t, "004000000007bad13f"))
	if !ok {
		t.Fatal("missing queued first 0x0c response")
	}
	assertCapturedIDs(t, frames, []uint16{0x0d})
	if frames[0].context != 57 {
		t.Fatalf("first delayed 0x0d context = %d, want live context 57", frames[0].context)
	}

	frames, ok = session.framesForClient(0x0c, 58, mustDecodeHexForTest(t, "024000000007bad13f"))
	if !ok {
		t.Fatal("missing queued second 0x0c response")
	}
	assertCapturedIDs(t, frames, []uint16{0x0d, 0x7b, 0x7b, 0x7b, 0x7b})
	if frames[0].context != 58 {
		t.Fatalf("second delayed 0x0d context = %d, want live context 58", frames[0].context)
	}

	frames, ok = session.framesForClient(0x0a, 59, mustDecodeHexForTest(t, "02bee000"))
	if !ok {
		t.Fatal("missing next captured 0x02be response after skipped ACKs")
	}
	assertCapturedIDs(t, frames, []uint16{0x7b, 0x0b})
	if frames[1].context != 59 {
		t.Fatalf("next 0x0b context = %d, want live context 59", frames[1].context)
	}
	if got := hex.EncodeToString(frames[1].payload); got != "00c802be18000001a0" {
		t.Fatalf("next 0x0b payload = %s, want next captured status", got)
	}

	frames, ok = session.framesForClient(0x0a, 60, mustDecodeHexForTest(t, "02bee000"))
	if !ok {
		t.Fatal("missing repeated 0x02be response after capture tail")
	}
	assertCapturedIDs(t, frames, []uint16{0x0b})
	if frames[0].context != 60 {
		t.Fatalf("repeated 0x0b context = %d, want live context 60", frames[0].context)
	}
	if got := hex.EncodeToString(frames[0].payload); got != "00c802be18000001a0" {
		t.Fatalf("repeated 0x0b payload = %s, want last captured status", got)
	}
}

func TestCaptureReplayEarly02BECrossesPending00CDStatusReportCluster(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":12,"payload_hex":"00cd00","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":171,"context":13,"payload_hex":"aabbcc","frame_ts":1.001,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":12,"payload_hex":"00c800cd1bfffffffffffffffc","frame_ts":1.020,"frame_order":12,"frame_offset":20}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":23,"context":14,"payload_hex":"000107ff73706f6f6b792d6f63746f70757334300000000062337573707333000100000000000000","frame_ts":1.500,"frame_order":15,"frame_offset":30}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":24,"context":14,"payload_hex":"00c8000107ff73706f6f6b792d6f63746f707573343000000000623375737073330001000000000000004000000007bad13f","frame_ts":1.520,"frame_order":16,"frame_offset":40}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":15,"payload_hex":"02bee000","frame_ts":2.000,"frame_order":20,"frame_offset":50}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":15,"payload_hex":"00c802be1800000190","frame_ts":2.020,"frame_order":21,"frame_offset":60}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0x0a, 30, mustDecodeHexForTest(t, "02bee000"))
	if !ok {
		t.Fatal("early 0x02be should cross pending 0x00cd/status-report cluster")
	}
	assertCapturedIDs(t, frames, []uint16{0x0b})
	if frames[0].context != 30 {
		t.Fatalf("early 0x02be context = %d, want live context 30", frames[0].context)
	}
	if got := hex.EncodeToString(frames[0].payload); got != "00c802be1800000190" {
		t.Fatalf("early 0x02be payload = %s, want captured future status", got)
	}

	frames, ok = session.framesForClient(0x0a, 31, mustDecodeHexForTest(t, "00cd00"))
	if !ok {
		t.Fatal("queued 0x00cd response should still match after early 0x02be")
	}
	assertCapturedIDs(t, frames, []uint16{0x0b})
	if frames[0].context != 31 {
		t.Fatalf("queued 0x00cd context = %d, want live context 31", frames[0].context)
	}
	if got := hex.EncodeToString(frames[0].payload); got != "00c800cd1bfffffffffffffffc" {
		t.Fatalf("queued 0x00cd payload = %s, want captured status", got)
	}

	frames, ok = session.framesForClient(0xab, 32, mustDecodeHexForTest(t, "aabbcc"))
	if !ok {
		t.Fatal("queued 0xab no-response status report should still match")
	}
	if len(frames) != 0 {
		t.Fatalf("queued 0xab returned %d frames, want no response", len(frames))
	}

	identityPayload := mustDecodeHexForTest(t, "000107ff52504353335f374b434a3055495563550000000000000000000000000000000000000000")
	frames, ok = session.framesForClient(0x17, 33, identityPayload)
	if !ok {
		t.Fatal("queued 0x17 response should still match after early 0x02be")
	}
	assertCapturedIDs(t, frames, []uint16{0x18})
	if frames[0].context != 33 {
		t.Fatalf("queued 0x17 context = %d, want live context 33", frames[0].context)
	}
}

func TestCaptureReplaySplitsEarly02BEPollBeforeSkippedAcksWithLastStatus(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":10,"payload_hex":"02bee000","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":10,"payload_hex":"00c802be1800001030","frame_ts":1.010,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":23,"context":14,"payload_hex":"000107ff73706f6f6b792d6f63746f70757334300000000062337573707333000100000000000000","frame_ts":2.000,"frame_order":12,"frame_offset":20}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":24,"context":14,"payload_hex":"00c8000107ff73706f6f6b792d6f63746f707573343000000000623375737073330001000000000000004000000007bad13f","frame_ts":2.020,"frame_order":13,"frame_offset":30}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":12,"context":15,"payload_hex":"004000000007bad13f","frame_ts":3.000,"frame_order":14,"frame_offset":40}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":12,"context":16,"payload_hex":"024000000007bad13f","frame_ts":3.001,"frame_order":15,"frame_offset":50}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":13,"context":15,"payload_hex":"00c8","frame_ts":3.020,"frame_order":16,"frame_offset":60}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":13,"context":16,"payload_hex":"00c8","frame_ts":3.021,"frame_order":17,"frame_offset":70}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":4,"payload_hex":"aabb","frame_ts":3.500,"frame_order":18,"frame_offset":80}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":5,"payload_hex":"ccdd","frame_ts":3.501,"frame_order":19,"frame_offset":90}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":17,"payload_hex":"02bee000","frame_ts":4.000,"frame_order":20,"frame_offset":100}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":6,"payload_hex":"eeff","frame_ts":4.020,"frame_order":21,"frame_offset":110}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":7,"payload_hex":"1122","frame_ts":4.021,"frame_order":22,"frame_offset":120}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":17,"payload_hex":"00c802be1800001040","frame_ts":4.022,"frame_order":23,"frame_offset":130}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0x0a, 40, mustDecodeHexForTest(t, "02bee000"))
	if !ok {
		t.Fatal("missing initial 0x02be response")
	}
	assertCapturedIDs(t, frames, []uint16{0x0b})
	if got := hex.EncodeToString(frames[0].payload); got != "00c802be1800001030" {
		t.Fatalf("initial 0x0b payload = %s, want captured status", got)
	}

	liveIdentityPayload := mustDecodeHexForTest(t, "000107ff52504353335f374b434a3055495563550000000000000000000000000000000000000000")
	if !session.consumeSyntheticResponse(0x17, 55, liveIdentityPayload) {
		t.Fatal("synthetic 0x17 should consume captured identity lookup")
	}

	frames, ok = session.framesForClient(0x0a, 56, mustDecodeHexForTest(t, "02bee000"))
	if !ok {
		t.Fatal("early 0x02be should be accepted before skipped ACKs")
	}
	assertCapturedIDs(t, frames, []uint16{0x0b})
	if frames[0].context != 56 {
		t.Fatalf("early 0x0b context = %d, want live 0x02be context 56", frames[0].context)
	}
	if got := hex.EncodeToString(frames[0].payload); got != "00c802be1800001040" {
		t.Fatalf("early 0x0b payload = %s, want captured future status", got)
	}

	frames, ok = session.framesForClient(0x0c, 57, mustDecodeHexForTest(t, "004000000007bad13f"))
	if !ok {
		t.Fatal("missing first 0x0c response after early poll")
	}
	assertCapturedIDs(t, frames, []uint16{0x0d})
	if frames[0].context != 57 {
		t.Fatalf("first delayed 0x0d context = %d, want live context 57", frames[0].context)
	}

	frames, ok = session.framesForClient(0x0c, 58, mustDecodeHexForTest(t, "024000000007bad13f"))
	if !ok {
		t.Fatal("missing second 0x0c response after early poll")
	}
	assertCapturedIDs(t, frames, []uint16{0x0d, 0x7b, 0x7b, 0x7b, 0x7b})
	if frames[0].context != 58 {
		t.Fatalf("second delayed 0x0d context = %d, want live context 58", frames[0].context)
	}
	frames, ok = session.framesForClient(0x0a, 59, mustDecodeHexForTest(t, "02bee000"))
	if !ok {
		t.Fatal("missing repeated 0x02be response after skipped ACKs")
	}
	assertCapturedIDs(t, frames, []uint16{0x0b})
	if frames[0].context != 59 {
		t.Fatalf("repeated 0x0b context = %d, want live context 59", frames[0].context)
	}
	if got := hex.EncodeToString(frames[0].payload); got != "00c802be1800001040" {
		t.Fatalf("repeated 0x0b payload = %s, want captured future status", got)
	}
}

func TestCaptureReplayRemembers02BEStatusFromStatusReportFlushedBatch(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":13,"payload_hex":"02bee000","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":14,"payload_hex":"00cd00","frame_ts":1.001,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":171,"context":15,"payload_hex":"aabbcc","frame_ts":1.002,"frame_order":12,"frame_offset":20}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":3,"payload_hex":"aabb","frame_ts":1.020,"frame_order":13,"frame_offset":30}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":13,"payload_hex":"00c802be1800001030","frame_ts":1.021,"frame_order":14,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":14,"payload_hex":"00c800cd1bfffffffffffffffc","frame_ts":1.022,"frame_order":15,"frame_offset":50}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":23,"context":16,"payload_hex":"000107ff73706f6f6b792d6f63746f70757334300000000062337573707333000100000000000000","frame_ts":2.000,"frame_order":20,"frame_offset":60}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":24,"context":16,"payload_hex":"00c8000107ff73706f6f6b792d6f63746f707573343000000000623375737073330001000000000000004000000007bad13f","frame_ts":2.020,"frame_order":21,"frame_offset":70}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":12,"context":18,"payload_hex":"004000000007bad13f","frame_ts":3.000,"frame_order":30,"frame_offset":80}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":12,"context":19,"payload_hex":"024000000007bad13f","frame_ts":3.001,"frame_order":31,"frame_offset":90}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":13,"context":18,"payload_hex":"00c8","frame_ts":3.020,"frame_order":32,"frame_offset":100}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":13,"context":19,"payload_hex":"00c8","frame_ts":3.021,"frame_order":33,"frame_offset":110}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":4,"payload_hex":"ccdd","frame_ts":3.500,"frame_order":34,"frame_offset":120}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":5,"payload_hex":"eeff","frame_ts":3.501,"frame_order":35,"frame_offset":130}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":20,"payload_hex":"02bee000","frame_ts":4.000,"frame_order":40,"frame_offset":140}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":6,"payload_hex":"1122","frame_ts":4.020,"frame_order":41,"frame_offset":150}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":7,"payload_hex":"3344","frame_ts":4.021,"frame_order":42,"frame_offset":160}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":20,"payload_hex":"00c802be1800001040","frame_ts":4.022,"frame_order":43,"frame_offset":170}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0x0a, 13, mustDecodeHexForTest(t, "02bee000"))
	if !ok {
		t.Fatal("initial 0x02be should be accepted while waiting for status-report batch")
	}
	if len(frames) != 0 {
		t.Fatalf("initial 0x02be returned %d frames, want deferred", len(frames))
	}

	frames, ok = session.framesForClient(0x0a, 14, mustDecodeHexForTest(t, "00cd00"))
	if !ok {
		t.Fatal("0x00cd should be accepted while waiting for status-report batch")
	}
	if len(frames) != 0 {
		t.Fatalf("0x00cd returned %d frames, want deferred", len(frames))
	}

	frames, ok = session.framesForClient(0xab, 15, mustDecodeHexForTest(t, "aabbcc"))
	if !ok {
		t.Fatal("0xab status report should flush captured batch")
	}
	assertCapturedIDs(t, frames, []uint16{0x7b, 0x0b, 0x0b})

	liveIdentityPayload := mustDecodeHexForTest(t, "000107ff52504353335f374b434a3055495563550000000000000000000000000000000000000000")
	if !session.consumeSyntheticResponse(0x17, 16, liveIdentityPayload) {
		t.Fatal("synthetic 0x17 should consume captured identity lookup")
	}

	frames, ok = session.framesForClient(0x0a, 17, mustDecodeHexForTest(t, "02bee000"))
	if !ok {
		t.Fatal("early 0x02be should be accepted before skipped ACKs")
	}
	assertCapturedIDs(t, frames, []uint16{0x0b})
	if frames[0].context != 17 {
		t.Fatalf("early 0x0b context = %d, want live 0x02be context 17", frames[0].context)
	}
	if got := hex.EncodeToString(frames[0].payload); got != "00c802be1800001040" {
		t.Fatalf("early 0x02be payload = %s, want captured future status", got)
	}

	frames, ok = session.framesForClient(0x0c, 18, mustDecodeHexForTest(t, "004000000007bad13f"))
	if !ok {
		t.Fatal("missing first 0x0c response after early poll")
	}
	assertCapturedIDs(t, frames, []uint16{0x0d})
	if frames[0].context != 18 {
		t.Fatalf("first delayed 0x0d context = %d, want live context 18", frames[0].context)
	}

	frames, ok = session.framesForClient(0x0c, 19, mustDecodeHexForTest(t, "024000000007bad13f"))
	if !ok {
		t.Fatal("missing second 0x0c response after early poll")
	}
	assertCapturedIDs(t, frames, []uint16{0x0d, 0x7b, 0x7b, 0x7b, 0x7b})
	if frames[0].context != 19 {
		t.Fatalf("second delayed 0x0d context = %d, want live context 19", frames[0].context)
	}
	frames, ok = session.framesForClient(0x0a, 20, mustDecodeHexForTest(t, "02bee000"))
	if !ok {
		t.Fatal("missing repeated 0x02be response after skipped ACKs")
	}
	assertCapturedIDs(t, frames, []uint16{0x0b})
	if frames[0].context != 20 {
		t.Fatalf("repeated 0x0b context = %d, want live context 20", frames[0].context)
	}
	if got := hex.EncodeToString(frames[0].payload); got != "00c802be1800001040" {
		t.Fatalf("repeated 0x02be payload = %s, want captured future status", got)
	}
}

func TestCaptureReplayDefersRepeated02BEPollBeforeIdentityLookup(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":10,"payload_hex":"02bee000","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":10,"payload_hex":"00c802be1800001030","frame_ts":1.010,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":23,"context":14,"payload_hex":"000107ff73706f6f6b792d6f63746f70757334300000000062337573707333000100000000000000","frame_ts":2.000,"frame_order":12,"frame_offset":20}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":24,"context":14,"payload_hex":"00c8000107ff73706f6f6b792d6f63746f707573343000000000623375737073330001000000000000004000000007bad13f","frame_ts":2.020,"frame_order":13,"frame_offset":30}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0x0a, 40, mustDecodeHexForTest(t, "02bee000"))
	if !ok {
		t.Fatal("missing initial 0x02be response")
	}
	assertCapturedIDs(t, frames, []uint16{0x0b})
	if got := hex.EncodeToString(frames[0].payload); got != "00c802be1800001030" {
		t.Fatalf("initial 0x0b payload = %s, want captured status", got)
	}

	frames, ok = session.framesForClient(0x0a, 41, mustDecodeHexForTest(t, "02bee000"))
	if !ok {
		t.Fatal("repeated 0x02be before identity lookup should be accepted")
	}
	if len(frames) != 0 {
		t.Fatalf("repeated 0x02be before identity lookup returned %d frames, want deferred", len(frames))
	}

	liveIdentityPayload := mustDecodeHexForTest(t, "000107ff52504353335f374b434a3055495563550000000000000000000000000000000000000000")
	frames, ok = session.framesForClient(0x17, 42, liveIdentityPayload)
	if !ok {
		t.Fatal("identity lookup should still match after deferred repeated 0x02be")
	}
	assertCapturedIDs(t, frames, []uint16{0x18})
	if frames[0].context != 42 {
		t.Fatalf("identity response context = %d, want live context 42", frames[0].context)
	}
}

func TestCaptureReplayRepeats02BEStatusAfterActivityEndpointBeforeSkippedAck(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":251,"context":9,"payload_hex":"00c8","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":12,"context":21,"payload_hex":"004000000007bad13f","frame_ts":2.000,"frame_order":20,"frame_offset":10}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":13,"context":21,"payload_hex":"00c8","frame_ts":2.010,"frame_order":21,"frame_offset":20}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":22,"payload_hex":"02bee000","frame_ts":3.000,"frame_order":30,"frame_offset":30}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":22,"payload_hex":"00c802be1800001040","frame_ts":3.010,"frame_order":31,"frame_offset":40}
`)

	session := replay.newSession()
	session.selectConnection(0x0a)
	session.eventIndex = 1
	payload := mustDecodeHexForTest(t, "02bee000")
	if !session.generated02BEPollShouldDefer(payload) {
		t.Fatal("pre-endpoint 0x02be before skipped ACK should defer")
	}

	session.activityEndpointEnd = 1
	if session.generated02BEPollShouldDefer(payload) {
		t.Fatal("post-endpoint 0x02be before skipped ACK should not defer")
	}
	session.last02BEStatus = &capturedBAPFrame{
		direction: "server_to_client",
		frameKind: 1,
		id:        0x0b,
		context:   10,
		payload:   mustDecodeHexForTest(t, "00c802be1800001030"),
	}
	frames, ok := session.repeatedGenerated02BEStatus(44, payload)
	if !ok {
		t.Fatal("missing repeated post-endpoint 0x02be status")
	}
	assertCapturedIDs(t, frames, []uint16{0x0b})
	if frames[0].context != 44 {
		t.Fatalf("repeated post-endpoint 0x02be context = %d, want live context 44", frames[0].context)
	}
	if got := hex.EncodeToString(frames[0].payload); got != "00c802be1800001030" {
		t.Fatalf("repeated post-endpoint 0x02be payload = %s, want previous status", got)
	}
}

func TestCaptureReplayDefersFiltered02BEStatusBeforeIdentityLookup(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":11,"payload_hex":"02bee000","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":12,"payload_hex":"00cd00","frame_ts":1.001,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":171,"context":13,"payload_hex":"aabbcc","frame_ts":1.002,"frame_order":12,"frame_offset":20}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":3,"payload_hex":"aabb","frame_ts":1.020,"frame_order":13,"frame_offset":30}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":11,"payload_hex":"00c802be1800001030","frame_ts":1.021,"frame_order":14,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":12,"payload_hex":"00c800cd1bfffffffffffffffc","frame_ts":1.022,"frame_order":15,"frame_offset":50}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":23,"context":14,"payload_hex":"000107ff73706f6f6b792d6f63746f70757334300000000062337573707333000100000000000000","frame_ts":2.000,"frame_order":20,"frame_offset":60}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":24,"context":14,"payload_hex":"00c8000107ff73706f6f6b792d6f63746f707573343000000000623375737073330001000000000000004000000007bad13f","frame_ts":2.020,"frame_order":21,"frame_offset":70}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0x0a, 13, mustDecodeHexForTest(t, "00cd00"))
	if !ok {
		t.Fatal("live 0x00cd should match after skipping the captured 0x02be client frame")
	}
	if len(frames) != 0 {
		t.Fatalf("live 0x00cd returned %d frames, want deferred", len(frames))
	}

	frames, ok = session.framesForClient(0xab, 14, mustDecodeHexForTest(t, "aabbcc"))
	if !ok {
		t.Fatal("0xab status report should flush the captured status batch")
	}
	assertCapturedIDs(t, frames, []uint16{0x7b, 0x0b})
	if got := hex.EncodeToString(frames[1].payload); got != "00c800cd1bfffffffffffffffc" {
		t.Fatalf("visible 0xab-flushed status = %s, want 0x00cd response", got)
	}

	frames, ok = session.framesForClient(0x0a, 15, mustDecodeHexForTest(t, "02bee000"))
	if !ok {
		t.Fatal("late live 0x02be before identity lookup should be accepted")
	}
	if len(frames) != 0 {
		t.Fatalf("late live 0x02be returned %d frames, want deferred before identity lookup", len(frames))
	}

	liveIdentityPayload := mustDecodeHexForTest(t, "000107ff52504353335f374b434a3055495563550000000000000000000000000000000000000000")
	frames, ok = session.framesForClient(0x17, 16, liveIdentityPayload)
	if !ok {
		t.Fatal("identity lookup should still match after deferred filtered 0x02be")
	}
	assertCapturedIDs(t, frames, []uint16{0x18})
	if frames[0].context != 16 {
		t.Fatalf("identity response context = %d, want live context 16", frames[0].context)
	}
}

func TestCaptureReplayPreservesSkipped02BERecordListBeforeEarly00CD(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":11,"payload_hex":"02bee000","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":3,"payload_hex":"aabb","frame_ts":1.020,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":11,"payload_hex":"00c802be1800001030","frame_ts":1.021,"frame_order":12,"frame_offset":20}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":12,"payload_hex":"00cd00","frame_ts":2.000,"frame_order":20,"frame_offset":30}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":171,"context":13,"payload_hex":"aabbcc","frame_ts":2.001,"frame_order":21,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":12,"payload_hex":"00c800cd1bfffffffffffffffc","frame_ts":2.020,"frame_order":22,"frame_offset":50}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":23,"context":14,"payload_hex":"000107ff73706f6f6b792d6f63746f70757334300000000062337573707333000100000000000000","frame_ts":3.000,"frame_order":30,"frame_offset":60}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":24,"context":14,"payload_hex":"00c8000107ff73706f6f6b792d6f63746f707573343000000000623375737073330001000000000000004000000007bad13f","frame_ts":3.020,"frame_order":31,"frame_offset":70}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0x0a, 20, mustDecodeHexForTest(t, "00cd00"))
	if !ok {
		t.Fatal("live 0x00cd should match after skipping the captured 0x02be exchange")
	}
	if len(frames) != 0 {
		t.Fatalf("live 0x00cd returned %d frames, want deferred", len(frames))
	}

	frames, ok = session.framesForClient(0xab, 21, mustDecodeHexForTest(t, "ddeeff"))
	if !ok {
		t.Fatal("0xab status report should flush captured 0x00cd status")
	}
	assertCapturedIDs(t, frames, []uint16{0x0b})
	if got := hex.EncodeToString(frames[0].payload); got != "00c800cd1bfffffffffffffffc" {
		t.Fatalf("0xab-flushed status = %s, want 0x00cd response", got)
	}

	frames, ok = session.framesForClient(0x0a, 22, mustDecodeHexForTest(t, "02bee000"))
	if !ok {
		t.Fatal("late live 0x02be should consume the skipped captured 0x02be exchange")
	}
	assertCapturedIDs(t, frames, []uint16{0x7b, 0x0b})
	assertCapturedContexts(t, frames, []uint32{3, 22})

	liveIdentityPayload := mustDecodeHexForTest(t, "000107ff52504353335f374b434a3055495563550000000000000000000000000000000000000000")
	frames, ok = session.framesForClient(0x17, 23, liveIdentityPayload)
	if !ok {
		t.Fatal("identity lookup should still match after late skipped 0x02be")
	}
	assertCapturedIDs(t, frames, []uint16{0x18})
}

func TestCaptureReplayCanQueueSkippedForcedResponses(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":250,"context":9,"payload_hex":"","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":251,"context":9,"payload_hex":"00c8","frame_ts":1.010,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":12,"payload_hex":"01f8200000000ef35ec800","frame_ts":2.000,"frame_order":12,"frame_offset":20}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":2,"payload_hex":"aabb","frame_ts":2.020,"frame_order":13,"frame_offset":30}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":12,"payload_hex":"00c801f81800000130","frame_ts":2.030,"frame_order":14,"frame_offset":40}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":13,"payload_hex":"02bee0","frame_ts":3.000,"frame_order":15,"frame_offset":50}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":13,"payload_hex":"00c801f91800000131","frame_ts":3.010,"frame_order":16,"frame_offset":60}
`)

	session := replay.newSession()
	if _, ok := session.framesForClient(0xfa, 9, nil); !ok {
		t.Fatal("missing first keepalive replay response")
	}
	exchange, ok := session.forceNextEncryptedExchange()
	if !ok {
		t.Fatal("missing forced captured exchange")
	}

	_, responseFrames := splitCapturedForcedFrames(exchange.clientFrame, exchange.serverFrames)
	session.queueForcedResponseFrames(exchange.clientFrame, responseFrames)

	frames, ok := session.framesForClient(0x0a, 12, mustDecodeHexForTest(t, "01f8200000000ef35ec800"))
	if !ok {
		t.Fatal("missing queued forced 0x0a replay response")
	}
	assertCapturedIDs(t, frames, []uint16{0x0b})

	frames, ok = session.framesForClient(0x0a, 13, []byte{0x02, 0xbe, 0xe0})
	if !ok {
		t.Fatal("missing next timeline 0x0a replay response")
	}
	assertCapturedIDs(t, frames, []uint16{0x0b})
}

func TestCaptureReplayZeroATokenMatchAllowsDynamicProfileBody(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":4,"payload_hex":"01f773706f6f6b79","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":4,"payload_hex":"00c801f71800000004","frame_ts":1.010,"frame_order":11,"frame_offset":10}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0x0a, 4, mustDecodeHexForTest(t, "01f75250435333"))
	if !ok {
		t.Fatal("missing token-matched 0x0a replay response")
	}
	assertCapturedIDs(t, frames, []uint16{0x0b})
}

func TestCaptureReplayZeroALargeGeneratedMatchAllowsDynamicBodySameLength(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":25,"payload_hex":"02bee0000102","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":25,"payload_hex":"00c802be1800000180","frame_ts":1.010,"frame_order":11,"frame_offset":10}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0x0a, 31, mustDecodeHexForTest(t, "02bee000ffff"))
	if !ok {
		t.Fatal("missing length-matched dynamic 0x02be replay response")
	}
	assertCapturedIDs(t, frames, []uint16{0x0b})
	if frames[0].context != 31 {
		t.Fatalf("rewritten context = %d, want live context 31", frames[0].context)
	}
}

func TestCaptureReplayDoesNotConsumeForcedResponseForDifferentZeroAPayload(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":250,"context":9,"payload_hex":"","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":251,"context":9,"payload_hex":"00c8","frame_ts":1.010,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":12,"payload_hex":"01f8200000000ef35ec800","frame_ts":2.000,"frame_order":12,"frame_offset":20}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":2,"payload_hex":"aabb","frame_ts":2.020,"frame_order":13,"frame_offset":30}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":12,"payload_hex":"00c801f81800000130","frame_ts":2.030,"frame_order":14,"frame_offset":40}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":13,"payload_hex":"02bd","frame_ts":3.000,"frame_order":15,"frame_offset":50}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":13,"payload_hex":"00c802bd1800000140","frame_ts":3.010,"frame_order":16,"frame_offset":60}
`)

	session := replay.newSession()
	if _, ok := session.framesForClient(0xfa, 9, nil); !ok {
		t.Fatal("missing first keepalive replay response")
	}
	exchange, ok := session.forceNextEncryptedExchange()
	if !ok {
		t.Fatal("missing forced captured exchange")
	}

	_, responseFrames := splitCapturedForcedFrames(exchange.clientFrame, exchange.serverFrames)
	session.queueForcedResponseFrames(exchange.clientFrame, responseFrames)

	frames, ok := session.framesForClient(0x0a, 12, []byte{0x02, 0xbd})
	if !ok {
		t.Fatal("missing payload-matched timeline response")
	}
	assertCapturedIDs(t, frames, []uint16{0x0b})
	if got := hex.EncodeToString(frames[0].payload); got != "00c802bd1800000140" {
		t.Fatalf("0x0b payload = %s, want 02bd response, not skipped 01f8 response", got)
	}
	if frames[0].context != 12 {
		t.Fatalf("rewritten context = %d, want live context 12", frames[0].context)
	}
}

func TestCaptureReplayDefersBatchedClientFramesAndRewritesContexts(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":13,"payload_hex":"02bd","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":14,"payload_hex":"02be","frame_ts":1.001,"frame_order":11,"frame_offset":20}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":3,"payload_hex":"aabb","frame_ts":1.020,"frame_order":12,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":13,"payload_hex":"00c802bd1800000140","frame_ts":1.021,"frame_order":13,"frame_offset":60}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":4,"payload_hex":"ccdd","frame_ts":1.022,"frame_order":14,"frame_offset":80}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":14,"payload_hex":"00c802be1800000150","frame_ts":1.023,"frame_order":15,"frame_offset":100}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0x0a, 12, []byte{0x02, 0xbd})
	if !ok {
		t.Fatal("first batched request should match")
	}
	if len(frames) != 0 {
		t.Fatalf("first batched request returned %d frames, want deferred", len(frames))
	}

	frames, ok = session.framesForClient(0x0a, 13, []byte{0x02, 0xbe})
	if !ok {
		t.Fatal("second batched request should match")
	}
	assertCapturedIDs(t, frames, []uint16{0x7b, 0x0b, 0x7b, 0x0b})
	if frames[1].context != 12 {
		t.Fatalf("first 0x0b context = %d, want rewritten live context 12", frames[1].context)
	}
	if frames[3].context != 13 {
		t.Fatalf("second 0x0b context = %d, want rewritten live context 13", frames[3].context)
	}
}

func TestCaptureReplayKeepaliveDoesNotSkipPendingNonKeepaliveClientFrame(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":18,"payload_hex":"006980e600","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":18,"payload_hex":"00c800691800000160","frame_ts":1.010,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":250,"context":31,"payload_hex":"","frame_ts":2.000,"frame_order":20,"frame_offset":20}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":251,"context":31,"payload_hex":"00c8","frame_ts":2.010,"frame_order":21,"frame_offset":30}
`)

	session := replay.newSession()
	if frames, ok := session.framesForClient(0xfa, 14, nil); ok || len(frames) != 0 {
		t.Fatalf("keepalive matched across pending 0x0a: ok=%v frames=%d, want miss", ok, len(frames))
	}

	frames, ok := session.framesForClient(0x0a, 18, mustDecodeHexForTest(t, "006980e600"))
	if !ok {
		t.Fatal("pending 0x0a should still be matchable")
	}
	assertCapturedIDs(t, frames, []uint16{0x0b})
}

func TestCaptureReplayEmptyTwentyRequestMatchesShiftedContext(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":32,"context":18,"payload_hex":"","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":19,"payload_hex":"006800","frame_ts":1.000,"frame_order":11,"frame_offset":20}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":18,"context":20,"payload_hex":"004c5486fb7e3c00","frame_ts":1.010,"frame_order":12,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":33,"context":18,"payload_hex":"00c82000","frame_ts":1.020,"frame_order":13,"frame_offset":60}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":8,"payload_hex":"00000000","frame_ts":1.021,"frame_order":14,"frame_offset":80}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":19,"payload_hex":"00c800681800001050","frame_ts":1.022,"frame_order":15,"frame_offset":100}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":19,"context":20,"payload_hex":"00c80880f8f8dbef9095261000","frame_ts":1.023,"frame_order":16,"frame_offset":120}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0x20, 22, nil)
	if !ok {
		t.Fatal("empty 0x20 should match with shifted context")
	}
	if len(frames) != 0 {
		t.Fatalf("0x20 returned %d frames, want deferred until batched request cluster completes", len(frames))
	}

	frames, ok = session.framesForClient(0x0a, 23, mustDecodeHexForTest(t, "006800"))
	if !ok {
		t.Fatal("0x0068 generated request should match after deferred 0x20")
	}
	if len(frames) != 0 {
		t.Fatalf("0x0068 returned %d frames, want deferred until following 0x12", len(frames))
	}

	frames, ok = session.framesForClient(0x12, 24, mustDecodeHexForTest(t, "004c5486fb7e3c00"))
	if !ok {
		t.Fatal("0x12 should complete captured 0x20/0x0068/0x12 cluster")
	}
	assertCapturedIDs(t, frames, []uint16{0x21, 0x7b, 0x0b, 0x13})
	if frames[0].context != 22 {
		t.Fatalf("0x21 context = %d, want live 0x20 context 22", frames[0].context)
	}
	if frames[2].context != 23 {
		t.Fatalf("0x0b context = %d, want live 0x0068 context 23", frames[2].context)
	}
	if frames[3].context != 24 {
		t.Fatalf("0x13 context = %d, want live 0x12 context 24", frames[3].context)
	}
}

func TestCaptureReplayQueuesSkippedCompletionWhenLiveBatchOrderDiffers(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":32,"context":18,"payload_hex":"","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":19,"payload_hex":"006800","frame_ts":1.000,"frame_order":11,"frame_offset":20}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":18,"context":20,"payload_hex":"004c5486fb7e3c00","frame_ts":1.010,"frame_order":12,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":33,"context":18,"payload_hex":"00c82000","frame_ts":1.020,"frame_order":13,"frame_offset":60}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":8,"payload_hex":"00000000","frame_ts":1.021,"frame_order":14,"frame_offset":80}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":19,"payload_hex":"00c800681800001050","frame_ts":1.022,"frame_order":15,"frame_offset":100}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":19,"context":20,"payload_hex":"00c80880f8f8dbef9095261000","frame_ts":1.023,"frame_order":16,"frame_offset":120}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0x20, 22, nil)
	if !ok {
		t.Fatal("empty 0x20 should match with shifted context")
	}
	if len(frames) != 0 {
		t.Fatalf("0x20 returned %d frames, want deferred until batched request cluster completes", len(frames))
	}

	frames, ok = session.framesForClient(0x12, 24, mustDecodeHexForTest(t, "004c5486fb7e3c00"))
	if !ok {
		t.Fatal("0x12 should match even when live 0x0068 arrives after it")
	}
	assertCapturedIDs(t, frames, []uint16{0x21, 0x7b, 0x13})
	if frames[0].context != 22 {
		t.Fatalf("0x21 context = %d, want live 0x20 context 22", frames[0].context)
	}
	if frames[2].context != 24 {
		t.Fatalf("0x13 context = %d, want live 0x12 context 24", frames[2].context)
	}

	frames, ok = session.framesForClient(0x0a, 23, mustDecodeHexForTest(t, "006800"))
	if !ok {
		t.Fatal("late live 0x0068 should receive queued captured response")
	}
	assertCapturedIDs(t, frames, []uint16{0x0b})
	if frames[0].context != 23 {
		t.Fatalf("0x0b context = %d, want live 0x0068 context 23", frames[0].context)
	}
}

func TestCaptureReplayIndexedMatchStaysInCurrentPhase(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":11,"payload_hex":"02bee000","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":11,"payload_hex":"00c802be1800000111","frame_ts":1.010,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":32,"context":18,"payload_hex":"","frame_ts":2.000,"frame_order":20,"frame_offset":20}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":19,"payload_hex":"006800","frame_ts":2.001,"frame_order":21,"frame_offset":30}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":18,"context":20,"payload_hex":"004c5486fb7e3c00","frame_ts":2.010,"frame_order":22,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":33,"context":18,"payload_hex":"00c82000","frame_ts":2.020,"frame_order":23,"frame_offset":50}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":19,"payload_hex":"00c800681800001050","frame_ts":2.021,"frame_order":24,"frame_offset":60}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":19,"context":20,"payload_hex":"00c80880f8f8dbef9095261000","frame_ts":2.022,"frame_order":25,"frame_offset":70}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":25,"payload_hex":"02bee000","frame_ts":3.000,"frame_order":30,"frame_offset":80}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":25,"payload_hex":"00c802be1800000222","frame_ts":3.010,"frame_order":31,"frame_offset":90}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0x0a, 29, mustDecodeHexForTest(t, "02bee000"))
	if !ok {
		t.Fatal("missing pre-director 0x02be response")
	}
	assertCapturedIDs(t, frames, []uint16{0x0b})
	if got := hex.EncodeToString(frames[0].payload); got != "00c802be1800000111" {
		t.Fatalf("pre-director 0x02be response payload = %s, want pre-director response", got)
	}

	frames, ok = session.framesForClient(0x20, 30, nil)
	if !ok {
		t.Fatal("missing director 0x20 response")
	}
	if len(frames) != 0 {
		t.Fatalf("0x20 returned %d frames, want deferred", len(frames))
	}
	frames, ok = session.framesForClient(0x0a, 31, mustDecodeHexForTest(t, "006800"))
	if !ok {
		t.Fatal("missing director 0x0068 response")
	}
	if len(frames) != 0 {
		t.Fatalf("0x0068 returned %d frames, want deferred", len(frames))
	}
	frames, ok = session.framesForClient(0x12, 32, mustDecodeHexForTest(t, "004c5486fb7e3c00"))
	if !ok {
		t.Fatal("missing director 0x12 response")
	}
	assertCapturedIDs(t, frames, []uint16{0x21, 0x0b, 0x13})

	frames, ok = session.framesForClient(0x0a, 33, mustDecodeHexForTest(t, "02bee000"))
	if !ok {
		t.Fatal("missing post-director 0x02be response")
	}
	assertCapturedIDs(t, frames, []uint16{0x0b})
	if got := hex.EncodeToString(frames[0].payload); got != "00c802be1800000222" {
		t.Fatalf("0x02be response payload = %s, want post-director response", got)
	}
	if frames[0].context != 33 {
		t.Fatalf("post-director 0x0b context = %d, want live context 33", frames[0].context)
	}
}

func TestCaptureReplayRepeatsLast02BEStatusWhenCaptureTailExhausted(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":26,"payload_hex":"02bee000","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":9,"payload_hex":"aabb","frame_ts":1.010,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":26,"payload_hex":"00c802be1800001060","frame_ts":1.011,"frame_order":12,"frame_offset":20}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0x0a, 29, mustDecodeHexForTest(t, "02bee000"))
	if !ok {
		t.Fatal("missing captured 0x02be response")
	}
	assertCapturedIDs(t, frames, []uint16{0x7b, 0x0b})
	if frames[1].context != 29 {
		t.Fatalf("captured 0x0b context = %d, want live context 29", frames[1].context)
	}

	frames, ok = session.framesForClient(0x0a, 39, mustDecodeHexForTest(t, "02bee000"))
	if !ok {
		t.Fatal("missing repeated 0x02be status")
	}
	assertCapturedIDs(t, frames, []uint16{0x0b})
	if frames[0].context != 39 {
		t.Fatalf("repeated 0x0b context = %d, want live context 39", frames[0].context)
	}
	if got := hex.EncodeToString(frames[0].payload); got != "00c802be1800001060" {
		t.Fatalf("repeated 0x0b payload = %s, want previous status payload", got)
	}
}

func TestCaptureReplayRepeats02BEStatusBeforePendingActionBoundary(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":26,"payload_hex":"02bee000","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":9,"payload_hex":"aabb","frame_ts":1.010,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":26,"payload_hex":"00c802be1800001060","frame_ts":1.011,"frame_order":12,"frame_offset":20}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":18,"context":77,"payload_hex":"004c5486fb7e3c00","frame_ts":2.000,"frame_order":20,"frame_offset":30}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":19,"context":77,"payload_hex":"00c80880f8f8dbef9095261000","frame_ts":2.010,"frame_order":21,"frame_offset":40}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":42,"context":78,"payload_hex":"0802100418aaaaaaaa","frame_ts":2.020,"frame_order":22,"frame_offset":50}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":43,"context":78,"payload_hex":"00c8080410aaaaaaaa","frame_ts":2.030,"frame_order":23,"frame_offset":60}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":81,"payload_hex":"02bee000","frame_ts":2.040,"frame_order":24,"frame_offset":70}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":26,"payload_hex":"ccdd","frame_ts":2.050,"frame_order":25,"frame_offset":80}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":81,"payload_hex":"00c802be1800000c00","frame_ts":2.051,"frame_order":26,"frame_offset":90}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0x0a, 29, mustDecodeHexForTest(t, "02bee000"))
	if !ok {
		t.Fatal("missing initial captured 0x02be response")
	}
	assertCapturedIDs(t, frames, []uint16{0x7b, 0x0b})

	frames, ok = session.framesForClient(0x0a, 40, mustDecodeHexForTest(t, "02bee000"))
	if !ok {
		t.Fatal("missing repeated 0x02be status before action boundary")
	}
	assertCapturedIDs(t, frames, []uint16{0x0b})
	if got := hex.EncodeToString(frames[0].payload); got != "00c802be1800001060" {
		t.Fatalf("pre-boundary repeated payload = %s, want previous status", got)
	}
	if frames[0].context != 40 {
		t.Fatalf("pre-boundary repeated context = %d, want live context 40", frames[0].context)
	}

	frames, ok = session.framesForClient(0x12, 41, mustDecodeHexForTest(t, "004c5486fb7e3c00"))
	if !ok {
		t.Fatal("pending 0x12 should remain matchable")
	}
	assertCapturedIDs(t, frames, []uint16{0x13})

	frames, ok = session.framesForClient(0x2a, 42, mustDecodeHexForTest(t, "0802100418bbbbbbbb"))
	if !ok {
		t.Fatal("0x2a should match by subtype despite dynamic payload")
	}
	assertCapturedIDs(t, frames, []uint16{0x2b})

	frames, ok = session.framesForClient(0x0a, 43, mustDecodeHexForTest(t, "02bee000"))
	if !ok {
		t.Fatal("post-boundary 0x02be should match captured launch status")
	}
	assertCapturedIDs(t, frames, []uint16{0x7b, 0x0b})
	if got := hex.EncodeToString(frames[1].payload); got != "00c802be1800000c00" {
		t.Fatalf("post-boundary payload = %s, want launch status", got)
	}
}

func TestCaptureReplayEarlyLaunchCompletion02BEQueuesSkippedTwoAExchanges(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":42,"context":24,"payload_hex":"0802100418aaaaaaaa","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":43,"context":24,"payload_hex":"00c8080410aaaaaaaa","frame_ts":1.010,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":42,"context":25,"payload_hex":"0802100218bbbbbbbb","frame_ts":2.000,"frame_order":20,"frame_offset":20}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":43,"context":25,"payload_hex":"00c8080210bbbbbbbb","frame_ts":2.010,"frame_order":21,"frame_offset":30}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":42,"context":26,"payload_hex":"0802100118cccccccc","frame_ts":2.020,"frame_order":22,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":43,"context":26,"payload_hex":"00c8080110cccccccc","frame_ts":2.030,"frame_order":23,"frame_offset":50}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":27,"payload_hex":"02bee000","frame_ts":2.040,"frame_order":24,"frame_offset":60}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":10,"payload_hex":"1111","frame_ts":2.050,"frame_order":25,"frame_offset":70}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":11,"payload_hex":"2222","frame_ts":2.051,"frame_order":26,"frame_offset":80}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":27,"payload_hex":"00c802be1800000080","frame_ts":2.052,"frame_order":27,"frame_offset":90}
`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		PreservePreActivityLaunchCompletionRecords: true,
	})
	frames, ok := session.framesForClient(0x2a, 45, mustDecodeHexForTest(t, "0802100418dddddddd"))
	if !ok {
		t.Fatal("initial launch subtype 4 should match")
	}
	assertCapturedIDs(t, frames, []uint16{0x2b})

	frames, ok = session.framesForClient(0x0a, 46, mustDecodeHexForTest(t, "02bee000"))
	if !ok {
		t.Fatal("early launch 0x02be should match future captured launch completion")
	}
	assertCapturedIDs(t, frames, []uint16{0x7b, 0x7b, 0x0b})
	if frames[2].context != 46 {
		t.Fatalf("final 0x0b context = %d, want live 0x02be context 46", frames[2].context)
	}
	if got := hex.EncodeToString(frames[2].payload); got != "00c802be1800000080" {
		t.Fatalf("final 0x02be payload = %s, want captured launch-completion status", got)
	}

	frames, ok = session.framesForClient(0x2a, 47, mustDecodeHexForTest(t, "0802100218eeeeeeee"))
	if !ok {
		t.Fatal("skipped subtype 2 response should remain queued")
	}
	assertCapturedIDs(t, frames, []uint16{0x2b})
	if frames[0].context != 47 {
		t.Fatalf("subtype 2 context = %d, want live context 47", frames[0].context)
	}

	frames, ok = session.framesForClient(0x2a, 48, mustDecodeHexForTest(t, "0802100118ffffffff"))
	if !ok {
		t.Fatal("skipped subtype 1 response should remain queued")
	}
	assertCapturedIDs(t, frames, []uint16{0x2b})
	if frames[0].context != 48 {
		t.Fatalf("subtype 1 context = %d, want live context 48", frames[0].context)
	}
	if len(session.pendingForcedResponses) != 0 {
		t.Fatalf("pending forced exchanges = %d, want drained", len(session.pendingForcedResponses))
	}
}

func TestCaptureReplayEarlyLaunchCompletion02BECanCrossSetupStatusAndSubtype4(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":18,"context":23,"payload_hex":"004c5486fb7e3c00","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":19,"context":23,"payload_hex":"00c8","frame_ts":1.010,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":42,"context":24,"payload_hex":"0802100418aaaaaaaa","frame_ts":1.020,"frame_order":12,"frame_offset":20}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":43,"context":24,"payload_hex":"00c8080410aaaaaaaa","frame_ts":1.030,"frame_order":13,"frame_offset":30}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":42,"context":25,"payload_hex":"0802100218bbbbbbbb","frame_ts":1.040,"frame_order":14,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":43,"context":25,"payload_hex":"00c8080210bbbbbbbb","frame_ts":1.050,"frame_order":15,"frame_offset":50}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":42,"context":26,"payload_hex":"0802100118cccccccc","frame_ts":1.060,"frame_order":16,"frame_offset":60}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":43,"context":26,"payload_hex":"00c8080110cccccccc","frame_ts":1.070,"frame_order":17,"frame_offset":70}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":27,"payload_hex":"02bee000","frame_ts":1.080,"frame_order":18,"frame_offset":80}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":10,"payload_hex":"1111","frame_ts":1.090,"frame_order":19,"frame_offset":90}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":27,"payload_hex":"00c802be1800000080","frame_ts":1.091,"frame_order":20,"frame_offset":100}
`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		PreservePreActivityLaunchCompletionRecords: true,
	})
	session.liveLaunchSubtypeSince02BE = true
	frames, ok := session.framesForClient(0x0a, 33, mustDecodeHexForTest(t, "02bee000"))
	if !ok {
		t.Fatal("early launch 0x02be should cross setup status and subtype-4 setup")
	}
	assertCapturedIDs(t, frames, []uint16{0x7b, 0x0b})
	if got := hex.EncodeToString(frames[1].payload); got != "00c802be1800000080" {
		t.Fatalf("launch payload = %s, want captured launch-completion status", got)
	}

	frames, ok = session.framesForClient(0x12, 34, mustDecodeHexForTest(t, "004c5486fb7e3c00"))
	if !ok {
		t.Fatal("skipped setup status should remain queued")
	}
	assertCapturedIDs(t, frames, []uint16{0x13})

	frames, ok = session.framesForClient(0x2a, 35, mustDecodeHexForTest(t, "0802100418dddddddd"))
	if !ok {
		t.Fatal("skipped subtype-4 setup should remain queued")
	}
	assertCapturedIDs(t, frames, []uint16{0x2b})
}

func TestCaptureReplayStatusReportDoesNotJumpPastLaunchBootstrap(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":81,"payload_hex":"02bee000","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":26,"payload_hex":"aaaa","frame_ts":1.010,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":81,"payload_hex":"00c802be1800000c00","frame_ts":1.011,"frame_order":12,"frame_offset":20}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":23,"context":82,"payload_hex":"000207ff41424d322d35000000000000000000000000000062377573707333000100000000000000","frame_ts":2.000,"frame_order":20,"frame_offset":30}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":24,"context":82,"payload_hex":"00c8000207ff41424d322d350000000000000000000000000000623775737073330001000000000000004000000007b1957b4a","frame_ts":2.010,"frame_order":21,"frame_offset":40}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":42,"context":83,"payload_hex":"0802100318e3d89180d8fceda1d301200028fbf5a0f90d4a0508dbe9d80d","frame_ts":2.020,"frame_order":22,"frame_offset":50}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":43,"context":83,"payload_hex":"00c8080310e3d89180d8fceda1d3012a00","frame_ts":2.030,"frame_order":23,"frame_offset":60}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":12,"context":84,"payload_hex":"0040000000019de606","frame_ts":2.040,"frame_order":24,"frame_offset":70}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":13,"context":84,"payload_hex":"00c8","frame_ts":2.050,"frame_order":25,"frame_offset":80}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":16,"context":88,"payload_hex":"0000f1346a30ca84","frame_ts":2.060,"frame_order":26,"frame_offset":90}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":17,"context":88,"payload_hex":"00c80000f1346a30ca84ac61387500007531","frame_ts":2.070,"frame_order":27,"frame_offset":100}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":171,"context":111,"payload_hex":"aabbcc","frame_ts":3.000,"frame_order":30,"frame_offset":110}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":47,"payload_hex":"bbbb","frame_ts":3.010,"frame_order":31,"frame_offset":120}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0x0a, 91, mustDecodeHexForTest(t, "02bee000"))
	if !ok {
		t.Fatal("missing captured launch 0x02be response")
	}
	assertCapturedIDs(t, frames, []uint16{0x7b, 0x0b})

	if frames, ok := session.framesForClient(0xab, 92, mustDecodeHexForTest(t, "112233")); ok || len(frames) != 0 {
		t.Fatalf("early 0xab matched across launch bootstrap: ok=%v frames=%d, want miss", ok, len(frames))
	}

	frames, ok = session.framesForClient(0x2a, 93, mustDecodeHexForTest(t, "0802100318bbbbbbbbbbbbbbbbbbbb"))
	if !ok {
		t.Fatal("0x2a subtype 3 should remain matchable after ignored 0xab")
	}
	assertCapturedIDs(t, frames, []uint16{0x2b})
	if frames[0].context != 93 {
		t.Fatalf("0x2b context = %d, want live context 93", frames[0].context)
	}

	frames, ok = session.framesForClient(0x0c, 94, mustDecodeHexForTest(t, "0040000000019de606"))
	if !ok {
		t.Fatal("0x0c should remain matchable after ignored 0xab")
	}
	assertCapturedIDs(t, frames, []uint16{0x0d})
	if frames[0].context != 94 {
		t.Fatalf("0x0d context = %d, want live context 94", frames[0].context)
	}

	frames, ok = session.framesForClient(0x10, 95, mustDecodeHexForTest(t, "0000000000000000"))
	if !ok {
		t.Fatal("0x10 activity endpoint request should remain matchable with a live token after ignored 0xab")
	}
	assertCapturedIDs(t, frames, []uint16{0x11})
	if frames[0].context != 95 {
		t.Fatalf("0x11 context = %d, want live context 95", frames[0].context)
	}
	if got := hex.EncodeToString(frames[0].payload); got != "00c80000000000000000ac61387500007531" {
		t.Fatalf("0x11 payload = %s, want zero live endpoint token copied into response", got)
	}

	frames, ok = session.framesForClient(0xab, 96, mustDecodeHexForTest(t, "445566"))
	if !ok {
		t.Fatal("later captured 0xab should still match at its own boundary")
	}
	assertCapturedIDs(t, frames, []uint16{0x7b})
}

func TestCaptureReplayLaunchCompletionSuppressesPreActivityRecordLists(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":18,"context":77,"payload_hex":"004c5486fb7e3c00","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":19,"context":77,"payload_hex":"00c80880f8f8dbef9095261000","frame_ts":1.010,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":42,"context":78,"payload_hex":"0802100418aaaaaaaa","frame_ts":2.000,"frame_order":20,"frame_offset":20}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":43,"context":78,"payload_hex":"00c8080410aaaaaaaa2a00","frame_ts":2.010,"frame_order":21,"frame_offset":30}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":42,"context":79,"payload_hex":"0802100218bbbbbbbb","frame_ts":3.000,"frame_order":30,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":43,"context":79,"payload_hex":"00c8080210bbbbbbbb2a00","frame_ts":3.010,"frame_order":31,"frame_offset":50}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":42,"context":80,"payload_hex":"0802100118cccccccc","frame_ts":4.000,"frame_order":40,"frame_offset":60}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":43,"context":80,"payload_hex":"00c8080110cccccccc2a00","frame_ts":4.010,"frame_order":41,"frame_offset":70}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":81,"payload_hex":"02bee000","frame_ts":5.000,"frame_order":50,"frame_offset":80}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":26,"payload_hex":"aaaa","frame_ts":5.010,"frame_order":51,"frame_offset":90}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":81,"payload_hex":"00c802be1800000c00","frame_ts":5.020,"frame_order":52,"frame_offset":100}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":23,"context":82,"payload_hex":"000207ff41424d322d35000000000000000000000000000062377573707333000100000000000000","frame_ts":6.000,"frame_order":60,"frame_offset":110}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":24,"context":82,"payload_hex":"00c8000207ff41424d322d3500000000000000000000000000006237757370733300010000000000000040000000019de606","frame_ts":6.010,"frame_order":61,"frame_offset":120}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":36,"payload_hex":"bbbb","frame_ts":6.020,"frame_order":62,"frame_offset":130}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":42,"context":83,"payload_hex":"08021003189501","frame_ts":7.000,"frame_order":70,"frame_offset":140}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":43,"context":83,"payload_hex":"00c808031095012a00","frame_ts":7.010,"frame_order":71,"frame_offset":150}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":301,"context":46,"payload_hex":"11223344","frame_ts":7.020,"frame_order":72,"frame_offset":160}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":171,"context":111,"payload_hex":"aabbcc","frame_ts":8.000,"frame_order":80,"frame_offset":170}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":47,"payload_hex":"cccc","frame_ts":8.010,"frame_order":81,"frame_offset":180}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":42,"context":129,"payload_hex":"08021003189501","frame_ts":9.000,"frame_order":90,"frame_offset":190}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":43,"context":129,"payload_hex":"00c808031095012a00","frame_ts":9.010,"frame_order":91,"frame_offset":200}
`)

	session := replay.newSession()
	for _, request := range []struct {
		id      uint16
		context uint32
		payload string
	}{
		{0x12, 32, "004c5486fb7e3c00"},
		{0x2a, 33, "0802100418aaaaaaaa"},
		{0x2a, 34, "0802100218bbbbbbbb"},
		{0x2a, 35, "0802100118cccccccc"},
	} {
		if _, ok := session.framesForClient(request.id, request.context, mustDecodeHexForTest(t, request.payload)); !ok {
			t.Fatalf("missing setup response for 0x%x", request.id)
		}
	}
	frames, ok := session.framesForClient(0x0a, 36, mustDecodeHexForTest(t, "02bee000"))
	if !ok {
		t.Fatal("launch 0x02be should match")
	}
	assertCapturedIDs(t, frames, []uint16{0x0b})

	if frames, ok := session.framesForClient(0xab, 37, mustDecodeHexForTest(t, "112233")); ok || len(frames) != 0 {
		t.Fatalf("pre-activity 0xab crossed the endpoint boundary: ok=%v frames=%d", ok, len(frames))
	}

	frames, ok = session.framesForClient(0x2a, 38, mustDecodeHexForTest(t, "0802100318ac02"))
	if !ok {
		t.Fatal("launch subtype 3 should remain reachable after ignored pre-activity status")
	}
	if !containsCapturedID(frames, 0x2b) {
		t.Fatalf("launch subtype 3 response ids = %v, want a 0x2b response", capturedIDs(frames))
	}
}

func TestCaptureReplayPostActivityStatusReportCanSkipPollNoise(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":16,"context":88,"payload_hex":"0000f1346a30ca84","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":17,"context":88,"payload_hex":"00c80000f1346a30ca84ac61387500007531","frame_ts":1.010,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":28,"payload_hex":"aaaa","frame_ts":1.020,"frame_order":12,"frame_offset":20}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":250,"context":89,"payload_hex":"","frame_ts":2.000,"frame_order":20,"frame_offset":30}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":251,"context":89,"payload_hex":"00c8","frame_ts":2.010,"frame_order":21,"frame_offset":40}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":90,"payload_hex":"02bee000","frame_ts":3.000,"frame_order":30,"frame_offset":50}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":90,"payload_hex":"00c802be1800000c40","frame_ts":3.010,"frame_order":31,"frame_offset":60}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":36,"payload_hex":"cccc","frame_ts":3.020,"frame_order":32,"frame_offset":70}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":171,"context":111,"payload_hex":"aabbcc","frame_ts":4.000,"frame_order":40,"frame_offset":80}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":47,"payload_hex":"bbbb","frame_ts":4.010,"frame_order":41,"frame_offset":90}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0x10, 37, mustDecodeHexForTest(t, "0000000000000000"))
	if !ok {
		t.Fatal("0x10 activity endpoint request should match")
	}
	assertCapturedIDs(t, frames, []uint16{0x11, 0x7b})
	if session.activityEndpointEnd == 0 {
		t.Fatal("activity endpoint boundary was not recorded")
	}

	frames, ok = session.framesForClient(0xab, 38, mustDecodeHexForTest(t, "112233"))
	if !ok {
		t.Fatal("post-activity 0xab status report should skip poll noise to the next captured 0xab")
	}
	assertCapturedIDs(t, frames, []uint16{0x7b, 0x7b})
	assertCapturedContexts(t, frames, []uint32{36, 47})
}

func TestCaptureReplayPostActivityStatusReportCanSuppressSkippedPromotion(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":16,"context":88,"payload_hex":"0000f1346a30ca84","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":17,"context":88,"payload_hex":"00c80000f1346a30ca84ac61387500007531","frame_ts":1.010,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":28,"payload_hex":"aaaa","frame_ts":1.020,"frame_order":12,"frame_offset":20}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":250,"context":89,"payload_hex":"","frame_ts":2.000,"frame_order":20,"frame_offset":30}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":251,"context":89,"payload_hex":"00c8","frame_ts":2.010,"frame_order":21,"frame_offset":40}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":90,"payload_hex":"02bee000","frame_ts":3.000,"frame_order":30,"frame_offset":50}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":90,"payload_hex":"00c802be1800000c40","frame_ts":3.010,"frame_order":31,"frame_offset":60}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":36,"payload_hex":"cccc","frame_ts":3.020,"frame_order":32,"frame_offset":70}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":171,"context":111,"payload_hex":"aabbcc","frame_ts":4.000,"frame_order":40,"frame_offset":80}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":47,"payload_hex":"bbbb","frame_ts":4.010,"frame_order":41,"frame_offset":90}
`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{SuppressStatusReportPromotion: true})
	frames, ok := session.framesForClient(0x10, 37, mustDecodeHexForTest(t, "0000000000000000"))
	if !ok {
		t.Fatal("0x10 activity endpoint request should match")
	}
	assertCapturedIDs(t, frames, []uint16{0x11, 0x7b})

	frames, ok = session.framesForClient(0xab, 38, mustDecodeHexForTest(t, "112233"))
	if !ok {
		t.Fatal("post-activity 0xab status report should skip poll noise to the next captured 0xab")
	}
	assertCapturedIDs(t, frames, []uint16{0x7b})
	assertCapturedContexts(t, frames, []uint32{47})
}

func TestCaptureReplayPostActivityStatusReportDoesNotCrossNextEndpoint(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":16,"context":88,"payload_hex":"0000f1346a30ca84","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":17,"context":88,"payload_hex":"00c80000f1346a30ca84ac61387500007531","frame_ts":1.010,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":250,"context":89,"payload_hex":"","frame_ts":2.000,"frame_order":20,"frame_offset":20}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":251,"context":89,"payload_hex":"00c8","frame_ts":2.010,"frame_order":21,"frame_offset":30}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":16,"context":90,"payload_hex":"0000f1346a30ca84","frame_ts":3.000,"frame_order":30,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":17,"context":90,"payload_hex":"00c80000f1346a30ca84ac61387500007531","frame_ts":3.010,"frame_order":31,"frame_offset":50}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":171,"context":111,"payload_hex":"aabbcc","frame_ts":4.000,"frame_order":40,"frame_offset":60}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":47,"payload_hex":"bbbb","frame_ts":4.010,"frame_order":41,"frame_offset":70}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0x10, 37, mustDecodeHexForTest(t, "0000000000000000"))
	if !ok {
		t.Fatal("0x10 activity endpoint request should match")
	}
	assertCapturedIDs(t, frames, []uint16{0x11})

	if frames, ok := session.framesForClient(0xab, 38, mustDecodeHexForTest(t, "112233")); ok || len(frames) != 0 {
		t.Fatalf("post-activity 0xab crossed another endpoint boundary: ok=%v frames=%d", ok, len(frames))
	}
}

func TestCaptureReplayPostLaunchStatusReportCrossesPromotedEndpointTail(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":16,"context":88,"payload_hex":"0000f1346a30ca84","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":17,"context":88,"payload_hex":"00c80000f1346a30ca84ac61387500007531","frame_ts":1.010,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":42,"context":129,"payload_hex":"0802100318aaaaaaaa","frame_ts":2.000,"frame_order":20,"frame_offset":20}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":43,"context":129,"payload_hex":"00c8080310aaaaaaaa2a00","frame_ts":2.010,"frame_order":21,"frame_offset":30}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":56,"payload_hex":"1111","frame_ts":2.020,"frame_order":22,"frame_offset":40}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":16,"context":137,"payload_hex":"0000f1346a30ca84","frame_ts":3.000,"frame_order":30,"frame_offset":50}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":17,"context":137,"payload_hex":"00c80000f1346a30ca84ac61387500007531","frame_ts":3.010,"frame_order":31,"frame_offset":60}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":28,"context":62,"payload_hex":"2222","frame_ts":3.020,"frame_order":32,"frame_offset":70}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":29,"context":138,"payload_hex":"aa","frame_ts":4.000,"frame_order":40,"frame_offset":80}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":63,"payload_hex":"3333","frame_ts":4.010,"frame_order":41,"frame_offset":90}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":300,"context":139,"payload_hex":"bb","frame_ts":5.000,"frame_order":50,"frame_offset":100}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":301,"context":64,"payload_hex":"4444","frame_ts":5.010,"frame_order":51,"frame_offset":110}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":140,"payload_hex":"02bee000","frame_ts":6.000,"frame_order":60,"frame_offset":120}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":140,"payload_hex":"00c802be1800000c40","frame_ts":6.010,"frame_order":61,"frame_offset":130}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":250,"context":141,"payload_hex":"","frame_ts":7.000,"frame_order":70,"frame_offset":140}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":251,"context":141,"payload_hex":"00c8","frame_ts":7.010,"frame_order":71,"frame_offset":150}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":16,"context":147,"payload_hex":"0000f1346a30ca84","frame_ts":8.000,"frame_order":80,"frame_offset":160}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":17,"context":147,"payload_hex":"00c80000f1346a30ca84ac61387500007531","frame_ts":8.010,"frame_order":81,"frame_offset":170}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":149,"payload_hex":"00cd00","frame_ts":9.000,"frame_order":90,"frame_offset":180}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":149,"payload_hex":"00c800cd1bfffffffffffffffc","frame_ts":9.010,"frame_order":91,"frame_offset":190}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":171,"context":150,"payload_hex":"aabbcc","frame_ts":10.000,"frame_order":100,"frame_offset":200}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":80,"payload_hex":"5555","frame_ts":10.010,"frame_order":101,"frame_offset":210}
`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SuppressStatusReportPromotion: true,
	})
	frames, ok := session.framesForClient(0x10, 36, mustDecodeHexForTest(t, "0000000000000000"))
	if !ok {
		t.Fatal("missing initial endpoint response")
	}
	assertCapturedIDs(t, frames, []uint16{0x11})

	frames, ok = session.framesForClient(0x2a, 37, mustDecodeHexForTest(t, "0802100318bbbbbbbb"))
	if !ok {
		t.Fatal("missing subtype-3 launch response")
	}
	assertCapturedIDs(t, frames, []uint16{0x2b, 0x7b})
	session.eventIndex = findCapturedClientEventForTest(t, session.conn, 0x10, 137)
	session.syncServerIndexToEventIndex(session.eventIndex)
	session.launchPromotionStoppedAtEndpoint = true

	session.pendingForcedResponses = append(session.pendingForcedResponses, forcedCapturedExchange{
		clientFrame: capturedBAPFrame{
			direction: "client_to_server",
			frameKind: 1,
			id:        0xab,
			context:   111,
			payload:   []byte{0xaa},
		},
		endIndex: session.eventIndex,
	})
	frames, ok = session.framesForClient(0xab, 38, mustDecodeHexForTest(t, "ddeeff"))
	if !ok {
		t.Fatal("post-launch 0xab should yield stale empty defer and use the future captured 0xab")
	}
	assertCapturedIDs(t, frames, []uint16{0x7b})
	assertCapturedContexts(t, frames, []uint32{80})
	if session.launchPromotionStoppedAtEndpoint {
		t.Fatal("launch-promotion endpoint bypass flag remained set after 0xab match")
	}
}

func TestCaptureReplayZeroActivityEndpointPrefersApplicationChallenge(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":16,"context":88,"payload_hex":"0000f1346a30ca84","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":17,"context":88,"payload_hex":"00c80000f1346a30ca84ac61387500007531","frame_ts":1.010,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":250,"context":89,"payload_hex":"","frame_ts":2.000,"frame_order":20,"frame_offset":20}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":251,"context":89,"payload_hex":"00c8","frame_ts":2.010,"frame_order":21,"frame_offset":30}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":16,"context":137,"payload_hex":"0000f1346a30ca84","frame_ts":3.000,"frame_order":30,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":17,"context":137,"payload_hex":"00c80000f1346a30ca84ac61387500007531","frame_ts":3.010,"frame_order":31,"frame_offset":50}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":28,"context":62,"payload_hex":"000000502f03f54ea8ce2bb828126799f033e144843a5fdbb19b5675678c6db01c3ac5f35bc6082788ac1d49b92a7c19","frame_ts":3.010,"frame_order":32,"frame_offset":60}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":29,"context":138,"payload_hex":"00000050000000006a193e006e6e6e6e6e6e6e6e9c113b92e057eb1813228c772db5d1ddabeb0d9c89a347b422cf913a","frame_ts":3.080,"frame_order":33,"frame_offset":70}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":63,"payload_hex":"0000000100000000","frame_ts":4.000,"frame_order":40,"frame_offset":80}
`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		PreferNoPeerApplicationChallenge: true,
	})
	frames, ok := session.framesForClient(0x10, 36, mustDecodeHexForTest(t, "0000000000000000"))
	if !ok {
		t.Fatal("0x10 activity endpoint request should match")
	}
	assertCapturedIDs(t, frames, []uint16{0x11, 0x1c})
	if frames[0].context != 36 {
		t.Fatalf("0x11 context = %d, want live endpoint context 36", frames[0].context)
	}
	if got := hex.EncodeToString(frames[0].payload); got != "00c80000000000000000ac61387500007531" {
		t.Fatalf("0x11 payload = %s, want zero live endpoint token copied into response", got)
	}

	frames, ok = session.framesForClient(0x1d, 37, mustDecodeHexForTest(t, "00000050000000006a193e006e6e6e6e6e6e6e6e9c113b92e057eb1813228c772db5d1ddabeb0d9c89a347b422cf913a"))
	if !ok {
		t.Fatal("0x1d application response should match after preferred endpoint challenge")
	}
	assertCapturedIDs(t, frames, []uint16{0x7b})
}

func TestCaptureReplayZeroActivityEndpointDropsApplicationChallengeByDefault(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":16,"context":137,"payload_hex":"0000f1346a30ca84","frame_ts":3.000,"frame_order":30,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":17,"context":137,"payload_hex":"00c80000f1346a30ca84ac61387500007531","frame_ts":3.010,"frame_order":31,"frame_offset":50}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":28,"context":62,"payload_hex":"000000502f03f54ea8ce2bb828126799f033e144843a5fdbb19b5675678c6db01c3ac5f35bc6082788ac1d49b92a7c19","frame_ts":3.010,"frame_order":32,"frame_offset":60}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":29,"context":138,"payload_hex":"00000050000000006a193e006e6e6e6e6e6e6e6e9c113b92e057eb1813228c772db5d1ddabeb0d9c89a347b422cf913a","frame_ts":3.080,"frame_order":33,"frame_offset":70}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":63,"payload_hex":"0000000100000000","frame_ts":4.000,"frame_order":40,"frame_offset":80}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0x10, 36, mustDecodeHexForTest(t, "0000000000000000"))
	if !ok {
		t.Fatal("0x10 activity endpoint request should match")
	}
	assertCapturedIDs(t, frames, []uint16{0x11})
	if frames[0].context != 36 {
		t.Fatalf("0x11 context = %d, want live endpoint context 36", frames[0].context)
	}
	if got := hex.EncodeToString(frames[0].payload); got != "00c80000000000000000ac61387500007531" {
		t.Fatalf("0x11 payload = %s, want zero live endpoint token copied into response", got)
	}
}

func TestCaptureReplayQueuedZeroActivityEndpointYieldsToApplicationChallenge(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":16,"context":88,"payload_hex":"0000f1346a30ca84","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":17,"context":88,"payload_hex":"00c80000f1346a30ca84ac61387500007531","frame_ts":1.010,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":250,"context":89,"payload_hex":"","frame_ts":2.000,"frame_order":20,"frame_offset":20}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":251,"context":89,"payload_hex":"00c8","frame_ts":2.010,"frame_order":21,"frame_offset":30}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":16,"context":137,"payload_hex":"0000f1346a30ca84","frame_ts":3.000,"frame_order":30,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":17,"context":137,"payload_hex":"00c80000f1346a30ca84ac61387500007531","frame_ts":3.010,"frame_order":31,"frame_offset":50}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":28,"context":62,"payload_hex":"000000502f03f54ea8ce2bb828126799f033e144843a5fdbb19b5675678c6db01c3ac5f35bc6082788ac1d49b92a7c19","frame_ts":3.010,"frame_order":32,"frame_offset":60}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":29,"context":138,"payload_hex":"00000050000000006a193e006e6e6e6e6e6e6e6e9c113b92e057eb1813228c772db5d1ddabeb0d9c89a347b422cf913a","frame_ts":3.080,"frame_order":33,"frame_offset":70}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":63,"payload_hex":"0000000100000000","frame_ts":4.000,"frame_order":40,"frame_offset":80}
`)

	conn := &replay.connections[0]
	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		PreferNoPeerApplicationChallenge: true,
	})
	session.conn = conn
	session.pendingForcedResponses = []forcedCapturedExchange{{
		clientFrame:  conn.events[0],
		serverFrames: []capturedBAPFrame{conn.events[1]},
		endIndex:     2,
	}}

	frames, ok := session.framesForClient(0x10, 36, mustDecodeHexForTest(t, "0000000000000000"))
	if !ok {
		t.Fatal("queued 0x10 endpoint should yield to the challenge-bearing timeline exchange")
	}
	assertCapturedIDs(t, frames, []uint16{0x11, 0x1c})
	if frames[0].context != 36 {
		t.Fatalf("0x11 context = %d, want live endpoint context 36", frames[0].context)
	}
	for _, exchange := range session.pendingForcedResponses {
		if exchange.clientFrame.id == 0x10 && !capturedExchangeIncludesServerID(exchange, 0x1c) {
			t.Fatalf("stale endpoint exchange remained queued after challenge selection")
		}
	}

	frames, ok = session.framesForClient(0x1d, 37, mustDecodeHexForTest(t, "00000050000000006a193e006e6e6e6e6e6e6e6e9c113b92e057eb1813228c772db5d1ddabeb0d9c89a347b422cf913a"))
	if !ok {
		t.Fatal("0x1d application response should remain aligned after yielding stale endpoint")
	}
	assertCapturedIDs(t, frames, []uint16{0x7b})
}

func TestCaptureReplayQueuedEndpointCanUsePastApplicationChallenge(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":16,"context":88,"payload_hex":"0000f1346a30ca84","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":17,"context":88,"payload_hex":"00c80000f1346a30ca84ac61387500007531","frame_ts":1.010,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":250,"context":89,"payload_hex":"","frame_ts":2.000,"frame_order":20,"frame_offset":20}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":251,"context":89,"payload_hex":"00c8","frame_ts":2.010,"frame_order":21,"frame_offset":30}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":16,"context":137,"payload_hex":"0000f1346a30ca84","frame_ts":3.000,"frame_order":30,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":17,"context":137,"payload_hex":"00c80000f1346a30ca84ac61387500007531","frame_ts":3.010,"frame_order":31,"frame_offset":50}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":28,"context":62,"payload_hex":"000000502f03f54ea8ce2bb828126799f033e144843a5fdbb19b5675678c6db01c3ac5f35bc6082788ac1d49b92a7c19","frame_ts":3.010,"frame_order":32,"frame_offset":60}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":29,"context":138,"payload_hex":"00000050000000006a193e006e6e6e6e6e6e6e6e9c113b92e057eb1813228c772db5d1ddabeb0d9c89a347b422cf913a","frame_ts":3.080,"frame_order":33,"frame_offset":70}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":63,"payload_hex":"0000000100000000","frame_ts":4.000,"frame_order":40,"frame_offset":80}
`)

	conn := &replay.connections[0]
	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		PreferNoPeerApplicationChallenge: true,
	})
	session.conn = conn
	session.eventIndex = len(conn.events)
	session.pendingForcedResponses = []forcedCapturedExchange{{
		clientFrame:  conn.events[0],
		serverFrames: []capturedBAPFrame{conn.events[1]},
		endIndex:     2,
	}}

	frames, ok := session.framesForClient(0x10, 109, mustDecodeHexForTest(t, "0000000000000000"))
	if !ok {
		t.Fatal("stale queued 0x10 endpoint should use the challenge-bearing exchange")
	}
	assertCapturedIDs(t, frames, []uint16{0x11, 0x1c})
	if frames[0].context != 109 {
		t.Fatalf("0x11 context = %d, want live endpoint context 109", frames[0].context)
	}
	if frames[1].context != 177 {
		t.Fatalf("0x1c context = %d, want captured May 28 no-peer context 177", frames[1].context)
	}
	wantChallenge := "00000050c51ef01c40a62b4e0054ed6d848f07d74eec3d0f5291369c1be7079c87f3d8c8aba7991b5368e40b4fdf36c5222fc8485499d2a142932449b22f5af354d5482681cab7e3c12fa6107372dbb5467dbea7"
	if got := hex.EncodeToString(frames[1].payload); got != wantChallenge {
		t.Fatalf("0x1c challenge payload = %s, want May 28 no-peer challenge", got)
	}
}

func TestCaptureReplayPreservedZeroEndpointTokenKeepsCapturedApplicationChallenge(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":16,"context":88,"payload_hex":"0000f1346a30ca84","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":17,"context":88,"payload_hex":"00c80000f1346a30ca84ac61387500007531","frame_ts":1.010,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":250,"context":89,"payload_hex":"","frame_ts":2.000,"frame_order":20,"frame_offset":20}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":251,"context":89,"payload_hex":"00c8","frame_ts":2.010,"frame_order":21,"frame_offset":30}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":16,"context":137,"payload_hex":"0000f1346a30ca84","frame_ts":3.000,"frame_order":30,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":17,"context":137,"payload_hex":"00c80000f1346a30ca84ac61387500007531","frame_ts":3.010,"frame_order":31,"frame_offset":50}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":28,"context":62,"payload_hex":"000000502f03f54ea8ce2bb828126799f033e144843a5fdbb19b5675678c6db01c3ac5f35bc6082788ac1d49b92a7c19","frame_ts":3.010,"frame_order":32,"frame_offset":60}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":29,"context":138,"payload_hex":"00000050000000006a193e006e6e6e6e6e6e6e6e9c113b92e057eb1813228c772db5d1ddabeb0d9c89a347b422cf913a","frame_ts":3.080,"frame_order":33,"frame_offset":70}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":63,"payload_hex":"0000000100000000","frame_ts":4.000,"frame_order":40,"frame_offset":80}
`)

	conn := &replay.connections[0]
	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		PreferNoPeerApplicationChallenge:  true,
		PreserveZeroActivityEndpointToken: true,
	})
	session.conn = conn
	session.eventIndex = len(conn.events)
	session.pendingForcedResponses = []forcedCapturedExchange{{
		clientFrame:  conn.events[0],
		serverFrames: []capturedBAPFrame{conn.events[1]},
		endIndex:     2,
	}}

	frames, ok := session.framesForClient(0x10, 36, mustDecodeHexForTest(t, "0000000000000000"))
	if !ok {
		t.Fatal("stale queued 0x10 endpoint should use the challenge-bearing exchange")
	}
	assertCapturedIDs(t, frames, []uint16{0x11, 0x1c})
	if got := hex.EncodeToString(frames[0].payload); got != "00c80000f1346a30ca84ac61387500007531" {
		t.Fatalf("0x11 payload = %s, want captured token preserved", got)
	}
	if frames[1].context != 62 {
		t.Fatalf("0x1c context = %d, want captured context 62", frames[1].context)
	}
	wantChallenge := "000000502f03f54ea8ce2bb828126799f033e144843a5fdbb19b5675678c6db01c3ac5f35bc6082788ac1d49b92a7c19"
	if got := hex.EncodeToString(frames[1].payload); got != wantChallenge {
		t.Fatalf("0x1c challenge payload = %s, want captured challenge", got)
	}
}

func TestCaptureReplayNoPeerNonTimelineEndpointPrefersApplicationChallenge(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":16,"context":88,"payload_hex":"0000f1346a30ca84"}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":17,"context":88,"payload_hex":"00c80000f1346a30ca84ac61387500007531"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":250,"context":89,"payload_hex":""}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":251,"context":89,"payload_hex":"00c8"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":16,"context":137,"payload_hex":"0000f1346a30ca84"}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":17,"context":137,"payload_hex":"00c80000f1346a30ca84ac61387500007531"}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":28,"context":62,"payload_hex":"000000502f03f54ea8ce2bb828126799f033e144843a5fdbb19b5675678c6db01c3ac5f35bc6082788ac1d49b92a7c19"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":29,"context":138,"payload_hex":"00000050000000006a193e006e6e6e6e6e6e6e6e9c113b92e057eb1813228c772db5d1ddabeb0d9c89a347b422cf913a"}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":63,"payload_hex":"0000000100000000"}
`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		PreferNoPeerApplicationChallenge: true,
	})
	if session.conn != nil && session.conn.hasTimeline {
		t.Fatal("test capture should exercise the non-timeline path")
	}
	frames, ok := session.framesForClient(0x10, 36, mustDecodeHexForTest(t, "0000000000000000"))
	if !ok {
		t.Fatal("0x10 activity endpoint request should match")
	}
	assertCapturedIDs(t, frames, []uint16{0x11, 0x1c})
	if frames[0].context != 36 {
		t.Fatalf("0x11 context = %d, want live endpoint context 36", frames[0].context)
	}
	if got := hex.EncodeToString(frames[0].payload); got != "00c80000000000000000ac61387500007531" {
		t.Fatalf("0x11 payload = %s, want zero live endpoint token copied into response", got)
	}

	frames, ok = session.framesForClient(0x1d, 37, []byte{0xaa})
	if !ok {
		t.Fatal("0x1d application response should match queued challenge follow-up")
	}
	assertCapturedIDs(t, frames, []uint16{0x7b})
}

func TestStaleQueuedEndpointAnchorsActivityPromotionAtCurrentTimeline(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":16,"context":88,"payload_hex":"0000f1346a30ca84","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":17,"context":88,"payload_hex":"00c80000f1346a30ca84ac61387500007531","frame_ts":1.010,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":250,"context":89,"payload_hex":"","frame_ts":2.000,"frame_order":20,"frame_offset":20}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":251,"context":89,"payload_hex":"00c8","frame_ts":2.010,"frame_order":21,"frame_offset":30}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":90,"payload_hex":"02bee000","frame_ts":3.000,"frame_order":30,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":90,"payload_hex":"00c802be1800000c40","frame_ts":3.010,"frame_order":31,"frame_offset":50}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":301,"context":46,"payload_hex":"11223344","frame_ts":3.020,"frame_order":32,"frame_offset":60}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":171,"context":111,"payload_hex":"aabbcc","frame_ts":4.000,"frame_order":40,"frame_offset":70}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":47,"payload_hex":"bbbb","frame_ts":4.010,"frame_order":41,"frame_offset":80}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":42,"context":129,"payload_hex":"0802100318aaaaaaaa","frame_ts":5.000,"frame_order":50,"frame_offset":90}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":43,"context":129,"payload_hex":"00c8080310aaaaaaaa2a00","frame_ts":5.010,"frame_order":51,"frame_offset":100}
`)

	conn := &replay.connections[0]
	session := replay.newSession()
	session.conn = conn
	session.eventIndex = 4
	session.pendingForcedResponses = []forcedCapturedExchange{{
		clientFrame:  conn.events[0],
		serverFrames: []capturedBAPFrame{conn.events[1]},
		endIndex:     2,
	}}

	frames, ok := session.framesForClient(0x10, 36, mustDecodeHexForTest(t, "0000000000000000"))
	if !ok {
		t.Fatal("stale queued endpoint should still answer live endpoint request")
	}
	assertCapturedIDs(t, frames, []uint16{0x11})
	if session.activityEndpointEnd != 4 {
		t.Fatalf("activityEndpointEnd = %d, want current timeline cursor 4", session.activityEndpointEnd)
	}

	frames, ok = session.framesForClient(0xab, 37, mustDecodeHexForTest(t, "aabbcc"))
	if !ok {
		t.Fatal("post-activity status report should match current timeline")
	}
	assertCapturedIDs(t, frames, []uint16{0x12d, 0x7b})

	frames, ok = session.framesForClient(0x2a, 38, mustDecodeHexForTest(t, "0802100318bbbbbbbb"))
	if !ok {
		t.Fatal("post-status subtype 3 should match current timeline")
	}
	assertCapturedIDs(t, frames, []uint16{0x2b})
}

func TestCaptureReplaySubtypeOneRepeatDoesNotJumpPastLaunchBootstrap(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":42,"context":80,"payload_hex":"0802100118aaaaaaaa","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":43,"context":80,"payload_hex":"00c8080110aaaaaaaa2a00","frame_ts":1.010,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":81,"payload_hex":"02bee000","frame_ts":2.000,"frame_order":20,"frame_offset":20}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":81,"payload_hex":"00c802be1800000c00","frame_ts":2.010,"frame_order":21,"frame_offset":30}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":23,"context":82,"payload_hex":"000207ff41424d322d35000000000000000000000000000062377573707333000100000000000000","frame_ts":3.000,"frame_order":30,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":24,"context":82,"payload_hex":"00c8000207ff41424d322d3500000000000000000000000000006237757370733300010000000000000040000000019de606","frame_ts":3.010,"frame_order":31,"frame_offset":50}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":42,"context":83,"payload_hex":"0802100318e3d89180d8fceda1d301200028fbf5a0f90d4a0508dbe9d80d","frame_ts":3.020,"frame_order":32,"frame_offset":60}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":43,"context":83,"payload_hex":"00c8080310e3d89180d8fceda1d3012a00","frame_ts":3.030,"frame_order":33,"frame_offset":70}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":12,"context":84,"payload_hex":"0040000000019de606","frame_ts":3.040,"frame_order":34,"frame_offset":80}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":13,"context":84,"payload_hex":"00c8","frame_ts":3.050,"frame_order":35,"frame_offset":90}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":16,"context":88,"payload_hex":"0000f1346a30ca84","frame_ts":3.060,"frame_order":36,"frame_offset":100}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":17,"context":88,"payload_hex":"00c80000f1346a30ca84ac61387500007531","frame_ts":3.070,"frame_order":37,"frame_offset":110}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":28,"payload_hex":"01020304","frame_ts":3.080,"frame_order":38,"frame_offset":120}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":42,"context":127,"payload_hex":"0802100118bbbbbbbb","frame_ts":4.000,"frame_order":40,"frame_offset":130}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":43,"context":127,"payload_hex":"00c8080110bbbbbbbb2a00","frame_ts":4.010,"frame_order":41,"frame_offset":140}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0x2a, 31, mustDecodeHexForTest(t, "0802100118aaaaaaaa"))
	if !ok {
		t.Fatal("initial subtype 1 should match captured peer response")
	}
	assertCapturedIDs(t, frames, []uint16{0x2b})

	frames, ok = session.framesForClient(0x0a, 32, mustDecodeHexForTest(t, "02bee000"))
	if !ok {
		t.Fatal("launch status should match captured 0x02be")
	}
	assertCapturedIDs(t, frames, []uint16{0x0b})
	bootstrapIndex := session.eventIndex

	frames, ok = session.framesForClient(0x2a, 34, mustDecodeHexForTest(t, "0802100118cccccccc"))
	if !ok {
		t.Fatal("repeated subtype 1 should be answered from cached 0x2b status")
	}
	assertCapturedIDs(t, frames, []uint16{0x2b})
	if frames[0].context != 34 {
		t.Fatalf("repeated subtype 1 context = %d, want live context 34", frames[0].context)
	}
	if session.eventIndex != bootstrapIndex {
		t.Fatalf("repeated subtype 1 advanced replay index to %d, want %d", session.eventIndex, bootstrapIndex)
	}

	frames, ok = session.framesForClient(0x10, 35, mustDecodeHexForTest(t, "0000000000000000"))
	if !ok {
		t.Fatal("endpoint request should be deferred behind pending subtype 3")
	}
	if len(frames) != 0 {
		t.Fatalf("endpoint response should be delayed behind subtype 3, got ids %v", capturedIDs(frames))
	}

	frames, ok = session.framesForClient(0x2a, 37, mustDecodeHexForTest(t, "0802100318dddddddd"))
	if !ok {
		t.Fatal("subtype 3 should receive delayed activity endpoint batch")
	}
	assertCapturedIDs(t, frames, []uint16{0x2b, 0x11, 0x7b})
	if frames[1].context != 35 {
		t.Fatalf("0x11 context = %d, want deferred endpoint context 35", frames[1].context)
	}
}

func TestCaptureReplayNoPeerEndpointSynthesizesBeforeLaunchSubtypeGate(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":42,"context":80,"payload_hex":"0802100118aaaaaaaa","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":43,"context":80,"payload_hex":"00c8080110aaaaaaaa2a00","frame_ts":1.010,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":81,"payload_hex":"02bee000","frame_ts":2.000,"frame_order":20,"frame_offset":20}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":81,"payload_hex":"00c802be1800000c00","frame_ts":2.010,"frame_order":21,"frame_offset":30}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":23,"context":82,"payload_hex":"000207ff41424d322d35000000000000000000000000000062377573707333000100000000000000","frame_ts":3.000,"frame_order":30,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":24,"context":82,"payload_hex":"00c8000207ff41424d322d3500000000000000000000000000006237757370733300010000000000000040000000019de606","frame_ts":3.010,"frame_order":31,"frame_offset":50}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":42,"context":83,"payload_hex":"0802100318e3d89180d8fceda1d301200028fbf5a0f90d4a0508dbe9d80d","frame_ts":3.020,"frame_order":32,"frame_offset":60}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":43,"context":83,"payload_hex":"00c8080310e3d89180d8fceda1d3012a00","frame_ts":3.030,"frame_order":33,"frame_offset":70}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":12,"context":84,"payload_hex":"0040000000019de606","frame_ts":3.040,"frame_order":34,"frame_offset":80}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":13,"context":84,"payload_hex":"00c8","frame_ts":3.050,"frame_order":35,"frame_offset":90}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":16,"context":88,"payload_hex":"0000f1346a30ca84","frame_ts":3.060,"frame_order":36,"frame_offset":100}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":17,"context":88,"payload_hex":"00c80000f1346a30ca84ac61387500007531","frame_ts":3.070,"frame_order":37,"frame_offset":110}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":28,"payload_hex":"01020304","frame_ts":3.080,"frame_order":38,"frame_offset":120}
`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		BypassLaunchSubtypeForEndpoint: true,
	})
	if _, ok := session.framesForClient(0x2a, 31, mustDecodeHexForTest(t, "0802100118aaaaaaaa")); !ok {
		t.Fatal("initial subtype 1 should match captured peer response")
	}
	if _, ok := session.framesForClient(0x0a, 32, mustDecodeHexForTest(t, "02bee000")); !ok {
		t.Fatal("launch status should match captured 0x02be")
	}
	if _, ok := session.framesForClient(0x2a, 34, mustDecodeHexForTest(t, "0802100118cccccccc")); !ok {
		t.Fatal("repeated subtype 1 should be answered from cached 0x2b status")
	}

	frames, ok := session.framesForClient(0x10, 35, mustDecodeHexForTest(t, "0000000000000000"))
	if !ok {
		t.Fatal("no-peer endpoint request should synthesize an early activity endpoint")
	}
	assertCapturedIDs(t, frames, []uint16{0x11})
	if frames[0].context != 35 {
		t.Fatalf("0x11 context = %d, want live endpoint context 35", frames[0].context)
	}
	if got := hex.EncodeToString(frames[0].payload); got != "00c800000000000000000000000000000000" {
		t.Fatalf("synthetic 0x11 payload = %s, want zero-token endpoint shell", got)
	}

	frames, ok = session.framesForClient(0x2a, 36, mustDecodeHexForTest(t, "0802100318dbe9d80d"))
	if !ok {
		t.Fatal("later live subtype-3 request should still match the captured launch gate")
	}
	assertCapturedIDs(t, frames, []uint16{0x2b})
	if frames[0].context != 36 {
		t.Fatalf("subtype-3 context = %d, want live context 36", frames[0].context)
	}
	if got := hex.EncodeToString(frames[0].payload); got != "00c8080310dbe9d80d2a00" {
		t.Fatalf("subtype-3 payload = %s, want live token rewritten", got)
	}

	frames, ok = session.framesForClient(0x10, 37, mustDecodeHexForTest(t, "0000f1346a30ca84"))
	if !ok {
		t.Fatal("captured token endpoint should remain reachable after subtype-3")
	}
	assertCapturedIDs(t, frames, []uint16{0x11, 0x7b})
	if frames[0].context != 37 {
		t.Fatalf("token 0x11 context = %d, want live endpoint context 37", frames[0].context)
	}
}

func TestCaptureReplayNoPeerEndpointPreserveConsumesCapturedEndpoint(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":42,"context":80,"payload_hex":"0802100118aaaaaaaa","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":43,"context":80,"payload_hex":"00c8080110aaaaaaaa2a00","frame_ts":1.010,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":81,"payload_hex":"02bee000","frame_ts":2.000,"frame_order":20,"frame_offset":20}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":81,"payload_hex":"00c802be1800000c00","frame_ts":2.010,"frame_order":21,"frame_offset":30}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":23,"context":82,"payload_hex":"000207ff41424d322d35000000000000000000000000000062377573707333000100000000000000","frame_ts":3.000,"frame_order":30,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":24,"context":82,"payload_hex":"00c8000207ff41424d322d3500000000000000000000000000006237757370733300010000000000000040000000019de606","frame_ts":3.010,"frame_order":31,"frame_offset":50}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":42,"context":83,"payload_hex":"0802100318e3d89180d8fceda1d301200028fbf5a0f90d4a0508dbe9d80d","frame_ts":3.020,"frame_order":32,"frame_offset":60}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":43,"context":83,"payload_hex":"00c8080310e3d89180d8fceda1d3012a00","frame_ts":3.030,"frame_order":33,"frame_offset":70}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":12,"context":84,"payload_hex":"0040000000019de606","frame_ts":3.040,"frame_order":34,"frame_offset":80}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":13,"context":84,"payload_hex":"00c8","frame_ts":3.050,"frame_order":35,"frame_offset":90}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":16,"context":88,"payload_hex":"0000f1346a30ca84","frame_ts":3.060,"frame_order":36,"frame_offset":100}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":17,"context":88,"payload_hex":"00c80000f1346a30ca84ac61387500007531","frame_ts":3.070,"frame_order":37,"frame_offset":110}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":28,"payload_hex":"01020304","frame_ts":3.080,"frame_order":38,"frame_offset":120}
`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		BypassLaunchSubtypeForEndpoint:             true,
		PreservePreActivityLaunchCompletionRecords: true,
	})
	if _, ok := session.framesForClient(0x2a, 31, mustDecodeHexForTest(t, "0802100118aaaaaaaa")); !ok {
		t.Fatal("initial subtype 1 should match captured peer response")
	}
	if _, ok := session.framesForClient(0x0a, 32, mustDecodeHexForTest(t, "02bee000")); !ok {
		t.Fatal("launch status should match captured 0x02be")
	}
	if _, ok := session.framesForClient(0x2a, 34, mustDecodeHexForTest(t, "0802100118cccccccc")); !ok {
		t.Fatal("repeated subtype 1 should be answered from cached 0x2b status")
	}

	frames, ok := session.framesForClient(0x10, 35, mustDecodeHexForTest(t, "0000000000000000"))
	if !ok {
		t.Fatal("no-peer endpoint request should consume captured endpoint exchange")
	}
	assertCapturedIDs(t, frames, []uint16{0x11, 0x7b})
	if frames[0].context != 35 {
		t.Fatalf("0x11 context = %d, want live endpoint context 35", frames[0].context)
	}
	if session.eventIndex <= 12 {
		t.Fatalf("eventIndex = %d, want cursor advanced past captured endpoint exchange", session.eventIndex)
	}
}

func TestCaptureReplayTowerNoPeerEndpointBypassAfterRepeatedSubtypeOne(t *testing.T) {
	replay, err := loadCaptureReplay("tower-launch-20260529")
	if err != nil {
		t.Fatalf("load tower replay: %v", err)
	}
	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		BypassLaunchSubtypeForEndpoint: true,
		SelectedAccountTerminalMode:    selectedAccountTerminalModeMinimal,
	})
	if !session.selectConnectionByIndex(0) {
		t.Fatal("missing primary tower replay connection")
	}
	session.eventIndex = findCapturedClientEventForTest(t, session.conn, 0x12, 77)
	session.syncServerIndexToEventIndex(session.eventIndex)

	if _, ok := session.framesForClient(0x12, 30, mustDecodeHexForTest(t, "004c5486fb7e3c00")); !ok {
		t.Fatal("director status should match")
	}
	if _, ok := session.framesForClient(0x2a, 31, mustDecodeHexForTest(t, "080210041801")); !ok {
		t.Fatal("subtype 4 should match")
	}
	if _, ok := session.framesForClient(0x2a, 32, mustDecodeHexForTest(t, "080210021801")); !ok {
		t.Fatal("subtype 2 should match")
	}
	if _, ok := session.framesForClient(0x2a, 33, mustDecodeHexForTest(t, "080210011801")); !ok {
		t.Fatal("subtype 1 should match")
	}
	if _, ok := session.framesForClient(0x0a, 34, towerReplayStatusPayloadForTest()); !ok {
		t.Fatal("launch status should match")
	}
	if _, ok := session.framesForClient(0x2a, 35, mustDecodeHexForTest(t, "080210011802")); !ok {
		t.Fatal("repeated subtype 1 should use cached status")
	}
	if _, ok := session.framesForClient(0x2a, 37, mustDecodeHexForTest(t, "080210011803")); !ok {
		t.Fatal("second repeated subtype 1 should use cached status")
	}

	frames, ok := session.framesForClient(0x10, 38, mustDecodeHexForTest(t, "0000000000000000"))
	if !ok {
		t.Fatal("no-peer endpoint request should match")
	}
	assertCapturedIDs(t, frames, []uint16{0x11})
	if frames[0].context != 38 {
		t.Fatalf("0x11 context = %d, want live endpoint context 38", frames[0].context)
	}

	frames, ok = session.framesForClient(0x2a, 39, mustDecodeHexForTest(t, "0802100318dbe9d80d"))
	if !ok {
		t.Fatal("deferred subtype-3 launch gate should still match after synthetic endpoint")
	}
	assertCapturedIDs(t, frames, []uint16{0x2b})

	frames, ok = session.framesForClient(0x10, 40, mustDecodeHexForTest(t, "0000f1346a30ca84"))
	if !ok {
		t.Fatal("captured token endpoint should remain reachable after launch gate")
	}
	assertCapturedIDs(t, frames, []uint16{0x11, 0x7b, 0x7b, 0x7b, 0x7b})
	tail := session.takeDeferredEndpointLaunchTailFramesForTimer()
	assertCapturedIDs(t, tail, []uint16{0x7b, 0x7b, 0x7b, 0x7b})
}

func TestCaptureReplayDoesNotTreat0ABAsRepeatedTwoAStatus(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":42,"context":79,"payload_hex":"0802100218aaaaaaaa2000","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":43,"context":79,"payload_hex":"00c8080210aaaaaaaa2a0508dbe9d80d","frame_ts":1.010,"frame_order":11,"frame_offset":10}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0x2a, 31, mustDecodeHexForTest(t, "0802100218bbbbbbbb2000"))
	if !ok {
		t.Fatal("0x2a subtype 2 should match")
	}
	assertCapturedIDs(t, frames, []uint16{0x2b})

	frames, ok = session.framesForClient(0xab, 37, mustDecodeHexForTest(t, "0802100222100806120a08011001"))
	if ok || len(frames) != 0 {
		t.Fatalf("0xab was answered as repeated 0x2a status: ok=%v ids=%v", ok, capturedIDs(frames))
	}
}

func TestCaptureReplayPromotesSkippedActivityStatePush(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":16,"context":88,"payload_hex":"0000f1346a30ca84","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":17,"context":88,"payload_hex":"00c80000f1346a30ca84ac61387500007531","frame_ts":1.010,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":250,"context":89,"payload_hex":"","frame_ts":2.000,"frame_order":20,"frame_offset":20}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":251,"context":89,"payload_hex":"00c8","frame_ts":2.010,"frame_order":21,"frame_offset":30}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":90,"payload_hex":"02bee000","frame_ts":2.020,"frame_order":22,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":36,"payload_hex":"aabb","frame_ts":2.030,"frame_order":23,"frame_offset":50}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":90,"payload_hex":"00c802be1800000c40","frame_ts":2.031,"frame_order":24,"frame_offset":60}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":301,"context":46,"payload_hex":"11223344","frame_ts":2.032,"frame_order":25,"frame_offset":70}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":42,"context":125,"payload_hex":"0802100318aaaaaaaa","frame_ts":3.000,"frame_order":30,"frame_offset":80}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":43,"context":125,"payload_hex":"00c8080310aaaaaaaa2a00","frame_ts":3.010,"frame_order":31,"frame_offset":90}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0x10, 95, mustDecodeHexForTest(t, "0000000000000000"))
	if !ok {
		t.Fatal("missing 0x10 activity endpoint response")
	}
	assertCapturedIDs(t, frames, []uint16{0x11})

	frames, ok = session.framesForClient(0x2a, 96, mustDecodeHexForTest(t, "0802100318bbbbbbbb"))
	if !ok {
		t.Fatal("0x2a subtype 3 should match after skipped status traffic")
	}
	assertCapturedIDs(t, frames, []uint16{0x7b, 0x12d, 0x2b})
	if frames[2].context != 96 {
		t.Fatalf("0x2b context = %d, want live context 96", frames[2].context)
	}

	frames, ok = session.framesForClient(0x0a, 97, mustDecodeHexForTest(t, "02bee000"))
	if !ok {
		t.Fatal("skipped 0x02be completion should remain queued for a later live request")
	}
	assertCapturedIDs(t, frames, []uint16{0x0b})
	if frames[0].context != 97 {
		t.Fatalf("0x0b context = %d, want live context 97", frames[0].context)
	}
}

func TestCaptureReplayRewritesTwoBTokenFromLiveTwoARequest(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":42,"context":125,"payload_hex":"08021003189501","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":43,"context":125,"payload_hex":"00c808031095012a00","frame_ts":1.010,"frame_order":11,"frame_offset":10}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0x2a, 96, mustDecodeHexForTest(t, "0802100318ac02"))
	if !ok {
		t.Fatal("0x2a subtype 3 should match")
	}
	assertCapturedIDs(t, frames, []uint16{0x2b})
	if got := hex.EncodeToString(frames[0].payload); got != "00c8080310ac022a00" {
		t.Fatalf("0x2b payload = %s, want live request token copied into response", got)
	}
	if frames[0].context != 96 {
		t.Fatalf("0x2b context = %d, want live context 96", frames[0].context)
	}
}

func TestPendingForcedResponseAdvancesReplayCursor(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":42,"context":83,"payload_hex":"0802100318aaaaaaaa","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":43,"context":83,"payload_hex":"00c8080310aaaaaaaa2a00","frame_ts":1.010,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":16,"context":88,"payload_hex":"0000f1346a30ca84","frame_ts":2.000,"frame_order":20,"frame_offset":20}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":17,"context":88,"payload_hex":"00c80000f1346a30ca84ac61387500007531","frame_ts":2.010,"frame_order":21,"frame_offset":30}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":42,"context":129,"payload_hex":"0802100318bbbbbbbb","frame_ts":3.000,"frame_order":30,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":43,"context":129,"payload_hex":"00c8080310bbbbbbbb2a00","frame_ts":3.010,"frame_order":31,"frame_offset":50}
`)

	conn := &replay.connections[0]
	session := replay.newSession()
	session.conn = conn
	session.pendingForcedResponses = []forcedCapturedExchange{{
		clientFrame:  conn.events[2],
		serverFrames: []capturedBAPFrame{conn.events[3]},
		endIndex:     4,
	}}

	frames, ok := session.framesForClient(0x10, 36, mustDecodeHexForTest(t, "0000000000000000"))
	if !ok {
		t.Fatal("missing queued 0x10 activity endpoint response")
	}
	assertCapturedIDs(t, frames, []uint16{0x11})
	if session.eventIndex != 4 {
		t.Fatalf("eventIndex after queued endpoint = %d, want 4", session.eventIndex)
	}

	frames, ok = session.framesForClient(0x2a, 38, mustDecodeHexForTest(t, "0802100318cccccccc"))
	if !ok {
		t.Fatal("missing post-endpoint 0x2a subtype 3 response")
	}
	assertCapturedIDs(t, frames, []uint16{0x2b})
	if got := hex.EncodeToString(frames[0].payload); got != "00c8080310bbbbbbbb2a00" {
		t.Fatalf("0x2b payload = %s, want post-endpoint subtype 3 response", got)
	}
}

func TestStaleQueuedSubtype3YieldsToCurrentTimeline(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":42,"context":83,"payload_hex":"0802100318aaaaaaaa","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":43,"context":83,"payload_hex":"00c8080310aaaaaaaa2a00","frame_ts":1.010,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":16,"context":88,"payload_hex":"0000f1346a30ca84","frame_ts":2.000,"frame_order":20,"frame_offset":20}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":17,"context":88,"payload_hex":"00c80000f1346a30ca84ac61387500007531","frame_ts":2.010,"frame_order":21,"frame_offset":30}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":42,"context":129,"payload_hex":"0802100318bbbbbbbb","frame_ts":3.000,"frame_order":30,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":43,"context":129,"payload_hex":"00c8080310bbbbbbbb2a00","frame_ts":3.010,"frame_order":31,"frame_offset":50}
`)

	conn := &replay.connections[0]
	session := replay.newSession()
	session.conn = conn
	session.eventIndex = 4
	session.pendingForcedResponses = []forcedCapturedExchange{{
		clientFrame:  conn.events[0],
		serverFrames: []capturedBAPFrame{conn.events[1]},
		endIndex:     2,
	}}

	frames, ok := session.framesForClient(0x2a, 38, mustDecodeHexForTest(t, "0802100318cccccccc"))
	if !ok {
		t.Fatal("missing current timeline subtype 3 response")
	}
	assertCapturedIDs(t, frames, []uint16{0x2b})
	if got := hex.EncodeToString(frames[0].payload); got != "00c8080310bbbbbbbb2a00" {
		t.Fatalf("0x2b payload = %s, want current timeline subtype 3 response", got)
	}
	if len(session.pendingForcedResponses) != 0 {
		t.Fatalf("stale pending exchanges remaining = %d, want none", len(session.pendingForcedResponses))
	}
}

func TestSubtype3PromotesPastActivityStatePush(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":16,"context":88,"payload_hex":"0000f1346a30ca84","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":17,"context":88,"payload_hex":"00c80000f1346a30ca84ac61387500007531","frame_ts":1.010,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":90,"payload_hex":"02bee000","frame_ts":2.000,"frame_order":20,"frame_offset":20}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":90,"payload_hex":"00c802be1800000c40","frame_ts":2.010,"frame_order":21,"frame_offset":30}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":301,"context":46,"payload_hex":"11223344","frame_ts":2.020,"frame_order":22,"frame_offset":40}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":42,"context":129,"payload_hex":"0802100318bbbbbbbb","frame_ts":3.000,"frame_order":30,"frame_offset":50}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":43,"context":129,"payload_hex":"00c8080310bbbbbbbb2a00","frame_ts":3.010,"frame_order":31,"frame_offset":60}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0x10, 36, mustDecodeHexForTest(t, "0000000000000000"))
	if !ok {
		t.Fatal("missing endpoint response")
	}
	assertCapturedIDs(t, frames, []uint16{0x11})

	frames, ok = session.framesForClient(0x2a, 38, mustDecodeHexForTest(t, "0802100318cccccccc"))
	if !ok {
		t.Fatal("missing current timeline subtype 3 response")
	}
	assertCapturedIDs(t, frames, []uint16{0x12d, 0x2b})

	frames, ok = session.framesForClient(0x2a, 39, mustDecodeHexForTest(t, "0802100318cccccccc"))
	if ok && containsCapturedID(frames, 0x12d) {
		t.Fatal("past activity state push should be promoted only once")
	}

	session = replay.newSessionWithOptions(captureReplaySessionOptions{SuppressActivityStatePromotion: true})
	frames, ok = session.framesForClient(0x10, 36, mustDecodeHexForTest(t, "0000000000000000"))
	if !ok {
		t.Fatal("missing endpoint response with activity-state promotion suppressed")
	}
	assertCapturedIDs(t, frames, []uint16{0x11})

	frames, ok = session.framesForClient(0x2a, 38, mustDecodeHexForTest(t, "0802100318cccccccc"))
	if !ok {
		t.Fatal("missing current timeline subtype 3 response with activity-state promotion suppressed")
	}
	assertCapturedIDs(t, frames, []uint16{0x2b})

	session = replay.newSessionWithOptions(captureReplaySessionOptions{SuppressLaunchSubtypePromotion: true})
	frames, ok = session.framesForClient(0x10, 36, mustDecodeHexForTest(t, "0000000000000000"))
	if !ok {
		t.Fatal("missing endpoint response with launch promotion suppressed")
	}
	assertCapturedIDs(t, frames, []uint16{0x11})

	frames, ok = session.framesForClient(0x2a, 38, mustDecodeHexForTest(t, "0802100318cccccccc"))
	if !ok {
		t.Fatal("missing current timeline subtype 3 response with launch promotion suppressed")
	}
	assertCapturedIDs(t, frames, []uint16{0x2b})
}

func TestSubtype3DoesNotPromoteStandaloneApplicationChallenge(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":16,"context":88,"payload_hex":"0000f1346a30ca84","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":17,"context":88,"payload_hex":"00c80000f1346a30ca84ac61387500007531","frame_ts":1.010,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":90,"payload_hex":"02bee000","frame_ts":2.000,"frame_order":20,"frame_offset":20}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":90,"payload_hex":"00c802be1800000c40","frame_ts":2.010,"frame_order":21,"frame_offset":30}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":301,"context":46,"payload_hex":"11223344","frame_ts":2.020,"frame_order":22,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":28,"context":62,"payload_hex":"000000502f03f54ea8ce2bb828126799f033e144843a5fdbb19b5675678c6db01c3ac5f35bc6082788ac1d49b92a7c19","frame_ts":2.030,"frame_order":23,"frame_offset":50}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":42,"context":129,"payload_hex":"0802100318bbbbbbbb","frame_ts":3.000,"frame_order":30,"frame_offset":60}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":43,"context":129,"payload_hex":"00c8080310bbbbbbbb2a00","frame_ts":3.010,"frame_order":31,"frame_offset":70}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0x10, 36, mustDecodeHexForTest(t, "0000000000000000"))
	if !ok {
		t.Fatal("missing endpoint response")
	}
	assertCapturedIDs(t, frames, []uint16{0x11})

	frames, ok = session.framesForClient(0x2a, 38, mustDecodeHexForTest(t, "0802100318cccccccc"))
	if !ok {
		t.Fatal("missing current timeline subtype 3 response")
	}
	assertCapturedIDs(t, frames, []uint16{0x12d, 0x2b})
	if containsCapturedID(frames, 0x1c) {
		t.Fatal("standalone application challenge should not be promoted")
	}
}

func TestImmediateNoPeerApplicationChallengePreservesCapturedContext(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":16,"context":41,"payload_hex":"0000000000000000","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":17,"context":41,"payload_hex":"00c800000000000000007f00000100007531","frame_ts":1.010,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":28,"context":12,"payload_hex":"00000040217f83095714fdba9508c51c7e9df58af0a3808e198b0a925ffb670d","frame_ts":1.020,"frame_order":12,"frame_offset":20}
`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		PreferNoPeerApplicationChallenge: true,
	})
	frames, ok := session.framesForClient(0x10, 88, mustDecodeHexForTest(t, "0000000000000000"))
	if !ok {
		t.Fatal("missing endpoint response")
	}
	assertCapturedIDs(t, frames, []uint16{0x11, 0x1c})
	if frames[1].context != 12 {
		t.Fatalf("0x1c context = %d, want captured server-initiated context 12", frames[1].context)
	}
}

func TestCaptureReplayDoesNotPromoteActivityStateBeforeLaunchSubtype(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":16,"context":88,"payload_hex":"0000f1346a30ca84","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":17,"context":88,"payload_hex":"00c80000f1346a30ca84ac61387500007531","frame_ts":1.010,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":90,"payload_hex":"02bee000","frame_ts":2.020,"frame_order":22,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":36,"payload_hex":"aabb","frame_ts":2.030,"frame_order":23,"frame_offset":50}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":90,"payload_hex":"00c802be1800000c40","frame_ts":2.031,"frame_order":24,"frame_offset":60}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":301,"context":46,"payload_hex":"11223344","frame_ts":2.032,"frame_order":25,"frame_offset":70}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":42,"context":125,"payload_hex":"0802100118aaaaaaaa","frame_ts":3.000,"frame_order":30,"frame_offset":80}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":43,"context":125,"payload_hex":"00c8080110aaaaaaaa2a00","frame_ts":3.010,"frame_order":31,"frame_offset":90}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0x10, 95, mustDecodeHexForTest(t, "0000000000000000"))
	if !ok {
		t.Fatal("missing 0x10 activity endpoint response")
	}
	assertCapturedIDs(t, frames, []uint16{0x11})

	frames, ok = session.framesForClient(0x2a, 96, mustDecodeHexForTest(t, "0802100118bbbbbbbb"))
	if !ok {
		t.Fatal("0x2a subtype 1 should match")
	}
	assertCapturedIDs(t, frames, []uint16{0x2b})
}

func TestCaptureReplayDelaysEndpointBehindSkippedLaunchSubtype3(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":42,"context":83,"payload_hex":"0802100318aaaaaaaa","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":43,"context":83,"payload_hex":"00c8080310aaaaaaaa2a00","frame_ts":1.010,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":16,"context":88,"payload_hex":"0000f1346a30ca84","frame_ts":2.000,"frame_order":20,"frame_offset":20}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":17,"context":88,"payload_hex":"00c80000f1346a30ca84ac61387500007531","frame_ts":2.010,"frame_order":21,"frame_offset":30}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":28,"payload_hex":"01020304","frame_ts":2.020,"frame_order":22,"frame_offset":40}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0x10, 35, mustDecodeHexForTest(t, "0000000000000000"))
	if !ok {
		t.Fatal("0x10 endpoint request should match captured endpoint")
	}
	if len(frames) != 0 {
		t.Fatalf("0x10 endpoint response should be delayed, got ids %v", capturedIDs(frames))
	}

	frames, ok = session.framesForClient(0x2a, 37, mustDecodeHexForTest(t, "0802100318bbbbbbbb"))
	if !ok {
		t.Fatal("skipped launch subtype 3 should receive delayed endpoint response")
	}
	assertCapturedIDs(t, frames, []uint16{0x2b, 0x11, 0x7b})
	if frames[0].context != 37 {
		t.Fatalf("0x2b context = %d, want live subtype 3 context 37", frames[0].context)
	}
	if frames[1].context != 35 {
		t.Fatalf("0x11 context = %d, want original live endpoint context 35", frames[1].context)
	}
	if got := hex.EncodeToString(frames[1].payload); got != "00c80000000000000000ac61387500007531" {
		t.Fatalf("0x11 payload = %s, want zero live endpoint token copied into response", got)
	}
	if session.activityEndpointEnd == 0 {
		t.Fatal("delayed endpoint response should mark the activity endpoint boundary")
	}
}

func TestCaptureReplayDelaysEndpointBehindPendingLaunchSubtype3(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":42,"context":83,"payload_hex":"0802100318aaaaaaaa","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":43,"context":83,"payload_hex":"00c8080310aaaaaaaa2a00","frame_ts":1.010,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":16,"context":88,"payload_hex":"0000f1346a30ca84","frame_ts":2.000,"frame_order":20,"frame_offset":20}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":17,"context":88,"payload_hex":"00c80000f1346a30ca84ac61387500007531","frame_ts":2.010,"frame_order":21,"frame_offset":30}
`)

	conn := &replay.connections[0]
	session := replay.newSession()
	session.conn = conn
	session.eventIndex = 2
	session.pendingForcedResponses = []forcedCapturedExchange{{
		clientFrame:  conn.events[0],
		serverFrames: []capturedBAPFrame{conn.events[1]},
		endIndex:     2,
	}}

	frames, ok := session.framesForClient(0x10, 35, mustDecodeHexForTest(t, "0000000000000000"))
	if !ok {
		t.Fatal("0x10 endpoint request should match captured endpoint")
	}
	if len(frames) != 0 {
		t.Fatalf("0x10 endpoint response should be delayed behind pending subtype 3, got ids %v", capturedIDs(frames))
	}

	frames, ok = session.framesForClient(0x2a, 37, mustDecodeHexForTest(t, "0802100318bbbbbbbb"))
	if !ok {
		t.Fatal("pending launch subtype 3 should receive delayed endpoint response")
	}
	assertCapturedIDs(t, frames, []uint16{0x2b, 0x11})
	if frames[1].context != 35 {
		t.Fatalf("0x11 context = %d, want original live endpoint context 35", frames[1].context)
	}
}

func TestSubtype3PromotesFutureLaunchServerPushesBeforeEndpoint(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":42,"context":83,"payload_hex":"0802100318aaaaaaaa","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":43,"context":83,"payload_hex":"00c8080310aaaaaaaa2a00","frame_ts":1.010,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":23,"context":84,"payload_hex":"000207ff41424d322d35000000000000000000000000000062377573707333000100000000000000","frame_ts":1.020,"frame_order":12,"frame_offset":20}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":24,"context":84,"payload_hex":"00c8000207ff41424d322d3500000000000000000000000000006237757370733300010000000000000040000000019de606","frame_ts":1.030,"frame_order":13,"frame_offset":30}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":12,"context":85,"payload_hex":"0040000000019de606","frame_ts":1.040,"frame_order":14,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":13,"context":85,"payload_hex":"00c8","frame_ts":1.050,"frame_order":15,"frame_offset":50}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":56,"payload_hex":"01020304","frame_ts":1.060,"frame_order":16,"frame_offset":60}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":57,"payload_hex":"05060708","frame_ts":1.070,"frame_order":17,"frame_offset":70}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":16,"context":88,"payload_hex":"0000f1346a30ca84","frame_ts":2.000,"frame_order":20,"frame_offset":80}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":17,"context":88,"payload_hex":"00c80000f1346a30ca84ac61387500007531","frame_ts":2.010,"frame_order":21,"frame_offset":90}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0x2a, 37, mustDecodeHexForTest(t, "0802100318bbbbbbbb"))
	if !ok {
		t.Fatal("subtype 3 should match captured launch handoff")
	}
	assertCapturedIDs(t, frames, []uint16{0x2b, 0x7b, 0x7b})
	if frames[0].context != 37 {
		t.Fatalf("0x2b context = %d, want live subtype 3 context 37", frames[0].context)
	}
	if session.eventIndex != 8 {
		t.Fatalf("eventIndex after promoted future pushes = %d, want next 0x10 index 8", session.eventIndex)
	}

	frames, ok = session.framesForClient(0x10, 38, mustDecodeHexForTest(t, "0000000000000000"))
	if !ok {
		t.Fatal("endpoint request should remain reachable after future-push promotion")
	}
	assertCapturedIDs(t, frames, []uint16{0x11})
	if frames[0].context != 38 {
		t.Fatalf("0x11 context = %d, want live endpoint context 38", frames[0].context)
	}
}

func TestSubtype3CanSuppressSkippedPrefixButKeepFutureLaunchTail(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":16,"context":88,"payload_hex":"0000f1346a30ca84","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":17,"context":88,"payload_hex":"00c80000000000000000ac61387500007531","frame_ts":1.010,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":90,"payload_hex":"02bee000","frame_ts":2.000,"frame_order":20,"frame_offset":20}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":48,"payload_hex":"aabb","frame_ts":2.010,"frame_order":21,"frame_offset":30}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":90,"payload_hex":"00c802be1800000c40","frame_ts":2.020,"frame_order":22,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":301,"context":46,"payload_hex":"ccdd","frame_ts":2.030,"frame_order":23,"frame_offset":50}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":42,"context":83,"payload_hex":"0802100318aaaaaaaa","frame_ts":3.000,"frame_order":30,"frame_offset":60}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":43,"context":83,"payload_hex":"00c8080310aaaaaaaa2a00","frame_ts":3.010,"frame_order":31,"frame_offset":70}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":23,"context":84,"payload_hex":"000207ff41424d322d35000000000000000000000000000062377573707333000100000000000000","frame_ts":3.020,"frame_order":32,"frame_offset":80}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":24,"context":84,"payload_hex":"00c8000207ff41424d322d3500000000000000000000000000006237757370733300010000000000000040000000019de606","frame_ts":3.030,"frame_order":33,"frame_offset":90}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":56,"payload_hex":"01020304","frame_ts":3.040,"frame_order":34,"frame_offset":100}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":57,"payload_hex":"05060708","frame_ts":3.050,"frame_order":35,"frame_offset":110}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":16,"context":91,"payload_hex":"0000f1346a30ca84","frame_ts":4.000,"frame_order":40,"frame_offset":120}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":17,"context":91,"payload_hex":"00c80000000000000000ac61387500007531","frame_ts":4.010,"frame_order":41,"frame_offset":130}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0x10, 36, mustDecodeHexForTest(t, "0000000000000000"))
	if !ok {
		t.Fatal("missing initial endpoint response")
	}
	assertCapturedIDs(t, frames, []uint16{0x11})
	frames, ok = session.framesForClient(0x2a, 37, mustDecodeHexForTest(t, "0802100318bbbbbbbb"))
	if !ok {
		t.Fatal("missing subtype 3 response with default promotion")
	}
	assertCapturedIDs(t, frames, []uint16{0x7b, 0x12d, 0x2b, 0x7b, 0x7b})

	session = replay.newSessionWithOptions(captureReplaySessionOptions{
		SuppressLaunchSkippedPromotion: true,
	})
	frames, ok = session.framesForClient(0x10, 36, mustDecodeHexForTest(t, "0000000000000000"))
	if !ok {
		t.Fatal("missing initial endpoint response with skipped-prefix suppression")
	}
	assertCapturedIDs(t, frames, []uint16{0x11})
	frames, ok = session.framesForClient(0x2a, 37, mustDecodeHexForTest(t, "0802100318bbbbbbbb"))
	if !ok {
		t.Fatal("missing subtype 3 response with skipped-prefix suppression")
	}
	assertCapturedIDs(t, frames, []uint16{0x2b, 0x7b, 0x7b})
}

func TestNoPeerEndpointDefersSameExchangeLaunchTail(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":16,"context":88,"payload_hex":"0000000000000000","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":17,"context":88,"payload_hex":"00c80000000000000000ac61387500007531","frame_ts":1.010,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":56,"payload_hex":"01020304","frame_ts":1.020,"frame_order":12,"frame_offset":20}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":301,"context":57,"payload_hex":"05060708","frame_ts":1.030,"frame_order":13,"frame_offset":30}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":42,"context":89,"payload_hex":"0802100318aaaaaaaa","frame_ts":2.000,"frame_order":20,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":43,"context":89,"payload_hex":"00c8080310aaaaaaaa2a00","frame_ts":2.010,"frame_order":21,"frame_offset":50}
`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		BypassLaunchSubtypeForEndpoint: true,
		SuppressLaunchSkippedPromotion: true,
	})
	frames, ok := session.framesForClient(0x10, 36, mustDecodeHexForTest(t, "0000000000000000"))
	if !ok {
		t.Fatal("missing no-peer endpoint response")
	}
	assertCapturedIDs(t, frames, []uint16{0x11})

	frames, ok = session.framesForClient(0x2a, 37, mustDecodeHexForTest(t, "0802100318bbbbbbbb"))
	if !ok {
		t.Fatal("missing subtype 3 response")
	}
	assertCapturedIDs(t, frames, []uint16{0x2b, 0x7b, 0x12d})
	if frames[0].context != 37 {
		t.Fatalf("0x2b context = %d, want live subtype 3 context 37", frames[0].context)
	}
}

func TestNoPeerEndpointReleasesDeferredLaunchTailOnPostEndpointPoll(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":16,"context":88,"payload_hex":"0000000000000000","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":17,"context":88,"payload_hex":"00c80000000000000000ac61387500007531","frame_ts":1.010,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":56,"payload_hex":"01020304","frame_ts":1.020,"frame_order":12,"frame_offset":20}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":301,"context":57,"payload_hex":"05060708","frame_ts":1.030,"frame_order":13,"frame_offset":30}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":90,"payload_hex":"02bee000","frame_ts":2.000,"frame_order":20,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":90,"payload_hex":"00c802be1800000c40","frame_ts":2.010,"frame_order":21,"frame_offset":50}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":42,"context":91,"payload_hex":"0802100318aaaaaaaa","frame_ts":3.000,"frame_order":30,"frame_offset":60}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":43,"context":91,"payload_hex":"00c8080310aaaaaaaa2a00","frame_ts":3.010,"frame_order":31,"frame_offset":70}
`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		BypassLaunchSubtypeForEndpoint: true,
		SuppressLaunchSkippedPromotion: true,
	})
	frames, ok := session.framesForClient(0x10, 36, mustDecodeHexForTest(t, "0000000000000000"))
	if !ok {
		t.Fatal("missing no-peer endpoint response")
	}
	assertCapturedIDs(t, frames, []uint16{0x11})

	frames, ok = session.framesForClient(0x0a, 37, mustDecodeHexForTest(t, "02bee000"))
	if !ok {
		t.Fatal("missing post-endpoint poll response")
	}
	assertCapturedIDs(t, frames, []uint16{0x7b, 0x12d, 0x0b})
	if frames[2].context != 37 {
		t.Fatalf("0x0b context = %d, want live poll context 37", frames[2].context)
	}

	frames, ok = session.framesForClient(0x2a, 38, mustDecodeHexForTest(t, "0802100318bbbbbbbb"))
	if !ok {
		t.Fatal("missing subtype 3 response")
	}
	assertCapturedIDs(t, frames, []uint16{0x2b})
}

func TestNoPeerEndpointTimerCanTakeDeferredLaunchTailBeforePoll(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":16,"context":88,"payload_hex":"0000000000000000","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":17,"context":88,"payload_hex":"00c80000000000000000ac61387500007531","frame_ts":1.010,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":56,"payload_hex":"01020304","frame_ts":1.020,"frame_order":12,"frame_offset":20}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":301,"context":57,"payload_hex":"05060708","frame_ts":1.030,"frame_order":13,"frame_offset":30}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":90,"payload_hex":"02bee000","frame_ts":2.000,"frame_order":20,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":90,"payload_hex":"00c802be1800000c40","frame_ts":2.010,"frame_order":21,"frame_offset":50}
`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		BypassLaunchSubtypeForEndpoint: true,
		SuppressLaunchSkippedPromotion: true,
	})
	frames, ok := session.framesForClient(0x10, 36, mustDecodeHexForTest(t, "0000000000000000"))
	if !ok {
		t.Fatal("missing no-peer endpoint response")
	}
	assertCapturedIDs(t, frames, []uint16{0x11})

	tail := session.takeDeferredEndpointLaunchTailFramesForTimer()
	assertCapturedIDs(t, tail, []uint16{0x7b, 0x12d})

	frames, ok = session.framesForClient(0x0a, 37, mustDecodeHexForTest(t, "02bee000"))
	if !ok {
		t.Fatal("missing post-endpoint poll response")
	}
	assertCapturedIDs(t, frames, []uint16{0x0b})
}

func TestNoPeerEndpointDefersTailAfterCrossConnectionStart(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":16,"context":88,"payload_hex":"0000f1346a3287c2","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":11,"payload_hex":"01020304","frame_ts":1.010,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":17,"context":88,"payload_hex":"00c80000000000000000f1346a3287c27531","frame_ts":1.020,"frame_order":12,"frame_offset":20}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":12,"payload_hex":"05060708","frame_ts":1.030,"frame_order":13,"frame_offset":30}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":13,"payload_hex":"090a0b0c","frame_ts":2.000,"frame_order":30,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":14,"payload_hex":"0d0e0f10","frame_ts":2.010,"frame_order":31,"frame_offset":50}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":250,"context":90,"payload_hex":"","frame_ts":3.000,"frame_order":40,"frame_offset":60}
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.20:30001"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":2,"id":30,"context":0,"payload_hex":"44455354494e59","frame_ts":1.500,"frame_order":20,"frame_offset":0}
`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		BypassLaunchSubtypeForEndpoint: true,
	})
	frames, ok := session.framesForClient(0x10, 36, mustDecodeHexForTest(t, "0000f1346a3287c2"))
	if !ok {
		t.Fatal("missing no-peer endpoint response")
	}
	assertCapturedIDs(t, frames, []uint16{0x7b, 0x11, 0x7b})

	tail := session.takeDeferredEndpointLaunchTailFramesForTimer()
	assertCapturedIDs(t, tail, []uint16{0x7b, 0x7b})
	if tail[0].context != 13 || tail[1].context != 14 {
		t.Fatalf("tail contexts = %d,%d; want 13,14", tail[0].context, tail[1].context)
	}
}

func TestNoPeerEndpointPreservesPreActivityZeroLiveLaunchRecords(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":16,"context":88,"payload_hex":"0000f1346a3287c2","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":11,"payload_hex":"01020304","frame_ts":1.010,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":17,"context":88,"payload_hex":"00c80000f1346a3287c2ac61387500007531","frame_ts":1.020,"frame_order":12,"frame_offset":20}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":12,"payload_hex":"05060708","frame_ts":1.030,"frame_order":13,"frame_offset":30}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":301,"context":13,"payload_hex":"090a0b0c","frame_ts":2.000,"frame_order":30,"frame_offset":40}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":250,"context":90,"payload_hex":"","frame_ts":3.000,"frame_order":40,"frame_offset":50}
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.20:30001"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":2,"id":30,"context":0,"payload_hex":"44455354494e59","frame_ts":1.500,"frame_order":20,"frame_offset":0}
`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		BypassLaunchSubtypeForEndpoint:             true,
		PreservePreActivityLaunchCompletionRecords: true,
		PreserveZeroActivityEndpointToken:          true,
	})
	frames, ok := session.framesForClient(0x10, 36, mustDecodeHexForTest(t, "0000000000000000"))
	if !ok {
		t.Fatal("missing no-peer endpoint response")
	}
	assertCapturedIDs(t, frames, []uint16{0x7b, 0x11, 0x7b})
	assertCapturedContexts(t, frames, []uint32{11, 36, 12})
	if frames[1].context != 36 {
		t.Fatalf("0x11 context = %d, want live context 36", frames[1].context)
	}
	if got := hex.EncodeToString(frames[1].payload); got != "00c80000f1346a3287c2ac61387500007531" {
		t.Fatalf("0x11 payload = %s, want captured endpoint token preserved", got)
	}

	tail := session.takeDeferredEndpointLaunchTailFramesForTimer()
	assertCapturedIDs(t, tail, []uint16{0x12d})
	assertCapturedContexts(t, tail, []uint32{13})
}

func TestEndpointLaunchTailFrameLimit(t *testing.T) {
	frames := []capturedBAPFrame{
		{id: 0x7b, context: 32},
		{id: 0x7b, context: 33},
		{id: 0x12d, context: 34},
	}

	all := (&Server{ReplayEndpointLaunchTailLimit: -1}).limitEndpointLaunchTailFrames("main", frames)
	assertCapturedIDs(t, all, []uint16{0x7b, 0x7b, 0x12d})

	limited := (&Server{ReplayEndpointLaunchTailLimit: 2}).limitEndpointLaunchTailFrames("main", frames)
	assertCapturedIDs(t, limited, []uint16{0x7b, 0x7b})

	dropped := (&Server{ReplayEndpointLaunchTailLimit: 0}).limitEndpointLaunchTailFrames("main", frames)
	if len(dropped) != 0 {
		t.Fatalf("dropped tail frame count = %d, want 0", len(dropped))
	}

	skipped := (&Server{ReplayEndpointLaunchTailSkip: 1, ReplayEndpointLaunchTailLimit: -1}).limitEndpointLaunchTailFrames("main", frames)
	assertCapturedIDs(t, skipped, []uint16{0x7b, 0x12d})
	if skipped[0].context != 33 || skipped[1].context != 34 {
		t.Fatalf("skipped tail contexts = %d,%d; want 33,34", skipped[0].context, skipped[1].context)
	}

	skipThenLimit := (&Server{ReplayEndpointLaunchTailSkip: 1, ReplayEndpointLaunchTailLimit: 1}).limitEndpointLaunchTailFrames("main", frames)
	assertCapturedIDs(t, skipThenLimit, []uint16{0x7b})
	if skipThenLimit[0].context != 33 {
		t.Fatalf("skip-then-limit tail context = %d; want 33", skipThenLimit[0].context)
	}
}

func TestReplayCoordinatorReleasesEndpointTailAfterActivitySelectedAccountMarker(t *testing.T) {
	coord := NewReplayCoordinator()
	mainState := &bapConnState{}
	tail := []capturedBAPFrame{
		{id: 0x7b, context: 32, payload: []byte{0x01}},
		{id: 0x7b, context: 33, payload: []byte{0x02}},
	}
	coord.registerEndpointLaunchTail(&Server{}, nil, "main", mainState, tail)

	if pending := coord.takeEndpointLaunchTailForActivityFrame(capturedBAPFrame{id: 0x09}, selectedAccountResponsePayloadForTest(0x0b, 7297)); pending != nil {
		t.Fatal("large initial selected-account 0x0b should not release the endpoint tail")
	}
	if pending := coord.takeEndpointLaunchTailForActivityFrame(capturedBAPFrame{id: 0x09}, selectedAccountResponsePayloadForTest(0x02, 5)); pending != nil {
		t.Fatal("0x02 before the small 0x0b marker should not release the endpoint tail")
	}
	if pending := coord.takeEndpointLaunchTailForActivityFrame(capturedBAPFrame{id: 0x09}, selectedAccountResponsePayloadForTest(0x0b, 26)); pending != nil {
		t.Fatal("small selected-account 0x0b records the marker but should not release until the following 0x02")
	}
	pending := coord.takeEndpointLaunchTailForActivityFrame(capturedBAPFrame{id: 0x09}, selectedAccountResponsePayloadForTest(0x02, 5))
	if pending == nil {
		t.Fatal("post-marker selected-account 0x02 should release the endpoint tail")
	}
	assertCapturedIDs(t, pending.frames, []uint16{0x7b, 0x7b})
	if pending.frames[0].payload[0] != 0x01 {
		t.Fatalf("pending frame payload = %x, want cloned payload", pending.frames[0].payload)
	}
}

func TestReplayCoordinatorFallsBackToMainPollForEndpointTail(t *testing.T) {
	coord := NewReplayCoordinator()
	mainState := &bapConnState{}
	coord.registerEndpointLaunchTail(&Server{}, nil, "main", mainState, []capturedBAPFrame{{id: 0x7b, context: 32}})

	if pending := coord.takeEndpointLaunchTailForMainPoll(&bapConnState{}, 0x0a, mustDecodeHexForTest(t, "02bee000")); pending != nil {
		t.Fatal("main poll from a different connection should not release the endpoint tail")
	}
	pending := coord.takeEndpointLaunchTailForMainPoll(mainState, 0x0a, mustDecodeHexForTest(t, "02bee000"))
	if pending == nil {
		t.Fatal("matching main 0x02be poll should release the endpoint tail")
	}
	assertCapturedIDs(t, pending.frames, []uint16{0x7b})
	if pending := coord.takeEndpointLaunchTailForMainPoll(mainState, 0x2a, mustDecodeHexForTest(t, "0802100318bbbbbbbb")); pending != nil {
		t.Fatal("endpoint tail should only release once")
	}
}

func TestReplayCoordinatorDoesNotMainPollFallbackAfterActivityObserved(t *testing.T) {
	coord := NewReplayCoordinator()
	mainState := &bapConnState{}
	coord.registerEndpointLaunchTail(&Server{}, nil, "main", mainState, []capturedBAPFrame{{id: 0x7b, context: 32}})

	if pending := coord.takeEndpointLaunchTailForActivityFrame(capturedBAPFrame{id: 0x09}, selectedAccountResponsePayloadForTest(0x0b, 7297)); pending != nil {
		t.Fatal("large activity selected-account row should not release the endpoint tail")
	}
	if pending := coord.takeEndpointLaunchTailForMainPoll(mainState, 0x0a, mustDecodeHexForTest(t, "02bee000")); pending != nil {
		t.Fatal("main poll fallback should not release after activity traffic has started")
	}
	if pending := coord.takeEndpointLaunchTailForActivityFrame(capturedBAPFrame{id: 0x09}, selectedAccountResponsePayloadForTest(0x0b, 26)); pending != nil {
		t.Fatal("small selected-account 0x0b should only arm marker release")
	}
	pending := coord.takeEndpointLaunchTailForActivityFrame(capturedBAPFrame{id: 0x09}, selectedAccountResponsePayloadForTest(0x02, 5))
	if pending == nil {
		t.Fatal("activity marker should release tail after blocked main fallback")
	}
	assertCapturedIDs(t, pending.frames, []uint16{0x7b})
}

func TestReplayCoordinatorTracksActivityStartedForMainRootRewrite(t *testing.T) {
	coord := NewReplayCoordinator()
	mainState := &bapConnState{}
	otherMainState := &bapConnState{}
	coord.registerEndpointLaunchTail(&Server{}, nil, "main", mainState, []capturedBAPFrame{{id: 0x7b, context: 32}})

	if coord.activityReplayStartedForRootRewrite(mainState) {
		t.Fatal("activity root rewrite gate was active before activity replay started")
	}
	if coord.activityReplayStartedForRootRewrite(otherMainState) {
		t.Fatal("activity root rewrite gate unexpectedly matched a different main state")
	}

	coord.markActivityReplayStartedForRootRewrite()
	if !coord.activityReplayStartedForRootRewrite(mainState) {
		t.Fatal("activity root rewrite gate was not active for the launch main state")
	}
	if coord.activityReplayStartedForRootRewrite(otherMainState) {
		t.Fatal("activity root rewrite gate matched a different main state after activity start")
	}

	coord.clearEndpointLaunchTailForState(mainState)
	if coord.activityReplayStartedForRootRewrite(mainState) {
		t.Fatal("activity root rewrite gate stayed active after the launch main state cleared")
	}
}

func TestNoPeerSyntheticEndpointQueuesFutureLaunchTailForRepeatedPoll(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":42,"context":80,"payload_hex":"0802100118aaaaaaaa","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":43,"context":80,"payload_hex":"00c8080110aaaaaaaa2a00","frame_ts":1.010,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":81,"payload_hex":"02bee000","frame_ts":2.000,"frame_order":20,"frame_offset":20}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":81,"payload_hex":"00c802be1800000c40","frame_ts":2.010,"frame_order":21,"frame_offset":30}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":42,"context":82,"payload_hex":"0802100318bbbbbbbb","frame_ts":3.000,"frame_order":30,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":43,"context":82,"payload_hex":"00c8080310bbbbbbbb2a00","frame_ts":3.010,"frame_order":31,"frame_offset":50}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":16,"context":83,"payload_hex":"0000000000000000","frame_ts":4.000,"frame_order":40,"frame_offset":60}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":17,"context":83,"payload_hex":"00c80000000000000000ac61387500007531","frame_ts":4.010,"frame_order":41,"frame_offset":70}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":56,"payload_hex":"01020304","frame_ts":4.020,"frame_order":42,"frame_offset":80}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":301,"context":57,"payload_hex":"05060708","frame_ts":4.030,"frame_order":43,"frame_offset":90}
`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		BypassLaunchSubtypeForEndpoint: true,
		SuppressLaunchSkippedPromotion: true,
	})
	if _, ok := session.framesForClient(0x2a, 34, mustDecodeHexForTest(t, "0802100118aaaaaaaa")); !ok {
		t.Fatal("initial subtype 1 should match")
	}
	if _, ok := session.framesForClient(0x0a, 35, mustDecodeHexForTest(t, "02bee000")); !ok {
		t.Fatal("initial 0x02be should match")
	}

	frames, ok := session.framesForClient(0x10, 36, mustDecodeHexForTest(t, "0000000000000000"))
	if !ok {
		t.Fatal("no-peer endpoint request should synthesize")
	}
	assertCapturedIDs(t, frames, []uint16{0x11})

	frames, ok = session.framesForClient(0x0a, 37, mustDecodeHexForTest(t, "02bee000"))
	if !ok {
		t.Fatal("repeated post-endpoint 0x02be should receive queued launch tail")
	}
	assertCapturedIDs(t, frames, []uint16{0x7b, 0x12d, 0x0b})
	if frames[2].context != 37 {
		t.Fatalf("0x0b context = %d, want live poll context 37", frames[2].context)
	}

	frames, ok = session.framesForClient(0x2a, 38, mustDecodeHexForTest(t, "0802100318bbbbbbbb"))
	if !ok {
		t.Fatal("captured subtype 3 should remain reachable")
	}
	assertCapturedIDs(t, frames, []uint16{0x2b})
}

func TestNoPeerSyntheticEndpointStatusReportCrossesSkippedLaunchBootstrap(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":42,"context":80,"payload_hex":"0802100118aaaaaaaa","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":43,"context":80,"payload_hex":"00c8080110aaaaaaaa2a00","frame_ts":1.010,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":81,"payload_hex":"02bee000","frame_ts":2.000,"frame_order":20,"frame_offset":20}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":81,"payload_hex":"00c802be1800000c40","frame_ts":2.010,"frame_order":21,"frame_offset":30}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":42,"context":82,"payload_hex":"0802100318bbbbbbbb","frame_ts":3.000,"frame_order":30,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":43,"context":82,"payload_hex":"00c8080310bbbbbbbb2a00","frame_ts":3.010,"frame_order":31,"frame_offset":50}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":12,"context":83,"payload_hex":"0040000000019de606","frame_ts":3.020,"frame_order":32,"frame_offset":60}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":13,"context":83,"payload_hex":"00c8","frame_ts":3.030,"frame_order":33,"frame_offset":70}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":16,"context":84,"payload_hex":"0000000000000000","frame_ts":4.000,"frame_order":40,"frame_offset":80}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":17,"context":84,"payload_hex":"00c80000000000000000ac61387500007531","frame_ts":4.010,"frame_order":41,"frame_offset":90}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":56,"payload_hex":"01020304","frame_ts":4.020,"frame_order":42,"frame_offset":100}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":250,"context":85,"payload_hex":"","frame_ts":5.000,"frame_order":50,"frame_offset":110}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":251,"context":85,"payload_hex":"00c8","frame_ts":5.010,"frame_order":51,"frame_offset":120}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":86,"payload_hex":"02bee000","frame_ts":6.000,"frame_order":60,"frame_offset":130}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":86,"payload_hex":"00c802be1800000c41","frame_ts":6.010,"frame_order":61,"frame_offset":140}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":23,"context":87,"payload_hex":"000107ff73706f6f6b792d6f63746f70757334300000000062337573707333000100000000000000","frame_ts":7.000,"frame_order":70,"frame_offset":150}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":24,"context":87,"payload_hex":"00c8000107ff73706f6f6b792d6f63746f707573343000000000623375737073330001000000000000004000000007bad13f","frame_ts":7.010,"frame_order":71,"frame_offset":160}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":88,"payload_hex":"00cd00","frame_ts":8.000,"frame_order":80,"frame_offset":170}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":88,"payload_hex":"00c800cd1bfffffffffffffffc","frame_ts":8.010,"frame_order":81,"frame_offset":180}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":171,"context":89,"payload_hex":"aabbcc","frame_ts":9.000,"frame_order":90,"frame_offset":190}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":80,"payload_hex":"05060708","frame_ts":9.010,"frame_order":91,"frame_offset":200}
`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		BypassLaunchSubtypeForEndpoint: true,
		SuppressLaunchSkippedPromotion: true,
		SuppressStatusReportPromotion:  true,
	})
	if _, ok := session.framesForClient(0x2a, 34, mustDecodeHexForTest(t, "0802100118aaaaaaaa")); !ok {
		t.Fatal("initial subtype 1 should match")
	}
	if _, ok := session.framesForClient(0x0a, 35, mustDecodeHexForTest(t, "02bee000")); !ok {
		t.Fatal("initial 0x02be should match")
	}
	if _, ok := session.framesForClient(0x10, 36, mustDecodeHexForTest(t, "0000000000000000")); !ok {
		t.Fatal("no-peer endpoint request should synthesize")
	}
	if _, ok := session.framesForClient(0x0a, 37, mustDecodeHexForTest(t, "02bee000")); !ok {
		t.Fatal("repeated post-endpoint 0x02be should receive queued launch tail")
	}

	frames, ok := session.framesForClient(0xab, 38, mustDecodeHexForTest(t, "112233"))
	if !ok {
		t.Fatal("synthetic no-peer post-endpoint status report should cross skipped launch bootstrap")
	}
	assertCapturedIDs(t, frames, []uint16{0x7b})
	assertCapturedContexts(t, frames, []uint32{80})
}

func TestNoPeerStatusReportDropsSkippedLaunchSubtypeForFutureTail(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":42,"context":80,"payload_hex":"0802100118aa01","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":43,"context":80,"payload_hex":"00c8080110aa012a00","frame_ts":1.010,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":81,"payload_hex":"02bee000","frame_ts":2.000,"frame_order":20,"frame_offset":20}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":81,"payload_hex":"00c802be1800000c40","frame_ts":2.010,"frame_order":21,"frame_offset":30}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":42,"context":82,"payload_hex":"0802100318bb01","frame_ts":3.000,"frame_order":30,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":43,"context":82,"payload_hex":"00c8080310bb012a00","frame_ts":3.010,"frame_order":31,"frame_offset":50}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":16,"context":83,"payload_hex":"0000000000000000","frame_ts":4.000,"frame_order":40,"frame_offset":60}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":17,"context":83,"payload_hex":"00c80000000000000000ac61387500007531","frame_ts":4.010,"frame_order":41,"frame_offset":70}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":56,"payload_hex":"01","frame_ts":4.020,"frame_order":42,"frame_offset":80}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":171,"context":84,"payload_hex":"aabb","frame_ts":5.000,"frame_order":50,"frame_offset":90}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":80,"payload_hex":"02","frame_ts":5.010,"frame_order":51,"frame_offset":100}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":18,"context":85,"payload_hex":"cc","frame_ts":6.000,"frame_order":60,"frame_offset":110}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":19,"context":85,"payload_hex":"00c8","frame_ts":6.010,"frame_order":61,"frame_offset":120}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":81,"payload_hex":"03","frame_ts":6.020,"frame_order":62,"frame_offset":130}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":16,"context":86,"payload_hex":"0000000000000000","frame_ts":7.000,"frame_order":70,"frame_offset":140}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":17,"context":86,"payload_hex":"00c80000000000000000ac61387500007531","frame_ts":7.010,"frame_order":71,"frame_offset":150}
`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		BypassLaunchSubtypeForEndpoint: true,
		SuppressLaunchSkippedPromotion: true,
		SuppressStatusReportPromotion:  true,
	})
	if _, ok := session.framesForClient(0x2a, 34, mustDecodeHexForTest(t, "0802100118aa01")); !ok {
		t.Fatal("initial subtype 1 should match")
	}
	if _, ok := session.framesForClient(0x0a, 35, mustDecodeHexForTest(t, "02bee000")); !ok {
		t.Fatal("initial 0x02be should match")
	}
	if _, ok := session.framesForClient(0x10, 36, mustDecodeHexForTest(t, "0000000000000000")); !ok {
		t.Fatal("no-peer endpoint request should synthesize")
	}
	if _, ok := session.framesForClient(0x0a, 37, mustDecodeHexForTest(t, "02bee000")); !ok {
		t.Fatal("post-endpoint 0x02be should release queued launch tail")
	}
	if _, ok := session.framesForClient(0xab, 38, mustDecodeHexForTest(t, "aabb")); !ok {
		t.Fatal("post-endpoint status report should match")
	}

	frames, ok := session.framesForClient(0x2a, 39, mustDecodeHexForTest(t, "0802100318dd01"))
	if !ok {
		t.Fatal("post-status subtype 3 should use cached status and future tail")
	}
	assertCapturedIDs(t, frames, []uint16{0x2b, 0x7b})
	if got := hex.EncodeToString(frames[0].payload); got != "00c8080310dd012a00" {
		t.Fatalf("subtype-3 payload = %s, want live token rewritten", got)
	}
	assertCapturedContexts(t, frames[1:], []uint32{81})
}

func TestNoPeerDeferredLaunchTailDoesNotPromoteTwiceForStatusReport(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":42,"context":80,"payload_hex":"0802100118aaaaaaaa","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":43,"context":80,"payload_hex":"00c8080110aaaaaaaa2a00","frame_ts":1.010,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":81,"payload_hex":"02bee000","frame_ts":2.000,"frame_order":20,"frame_offset":20}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":81,"payload_hex":"00c802be1800000c40","frame_ts":2.010,"frame_order":21,"frame_offset":30}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":42,"context":82,"payload_hex":"0802100318bbbbbbbb","frame_ts":3.000,"frame_order":30,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":43,"context":82,"payload_hex":"00c8080310bbbbbbbb2a00","frame_ts":3.010,"frame_order":31,"frame_offset":50}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":16,"context":83,"payload_hex":"0000000000000000","frame_ts":4.000,"frame_order":40,"frame_offset":60}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":17,"context":83,"payload_hex":"00c80000000000000000ac61387500007531","frame_ts":4.010,"frame_order":41,"frame_offset":70}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":56,"payload_hex":"01020304","frame_ts":4.020,"frame_order":42,"frame_offset":80}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":301,"context":57,"payload_hex":"05060708","frame_ts":4.030,"frame_order":43,"frame_offset":90}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":84,"payload_hex":"02bee000","frame_ts":5.000,"frame_order":50,"frame_offset":100}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":84,"payload_hex":"00c802be1800000c41","frame_ts":5.010,"frame_order":51,"frame_offset":110}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":171,"context":85,"payload_hex":"aabbcc","frame_ts":6.000,"frame_order":60,"frame_offset":120}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":80,"payload_hex":"09090909","frame_ts":6.010,"frame_order":61,"frame_offset":130}
`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		BypassLaunchSubtypeForEndpoint: true,
		SuppressLaunchSkippedPromotion: true,
	})
	if _, ok := session.framesForClient(0x2a, 34, mustDecodeHexForTest(t, "0802100118aaaaaaaa")); !ok {
		t.Fatal("initial subtype 1 should match")
	}
	if _, ok := session.framesForClient(0x0a, 35, mustDecodeHexForTest(t, "02bee000")); !ok {
		t.Fatal("initial 0x02be should match")
	}
	frames, ok := session.framesForClient(0x10, 36, mustDecodeHexForTest(t, "0000000000000000"))
	if !ok {
		t.Fatal("no-peer endpoint request should synthesize")
	}
	assertCapturedIDs(t, frames, []uint16{0x11})

	frames, ok = session.framesForClient(0x0a, 37, mustDecodeHexForTest(t, "02bee000"))
	if !ok {
		t.Fatal("repeated post-endpoint 0x02be should receive queued launch tail")
	}
	assertCapturedIDs(t, frames, []uint16{0x7b, 0x12d, 0x0b})

	frames, ok = session.framesForClient(0xab, 38, mustDecodeHexForTest(t, "aabbcc"))
	if !ok {
		t.Fatal("post-endpoint status report should cross skipped launch bootstrap")
	}
	assertCapturedIDs(t, frames, []uint16{0x7b})
	assertCapturedContexts(t, frames, []uint32{80})
}

func TestCaptureReplayCanPreserveCapturedActivityEndpointTokenOnZero(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":16,"context":88,"payload_hex":"0000f1346a30ca84","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":17,"context":88,"payload_hex":"00c80000f1346a30ca84ac61387500007531","frame_ts":1.010,"frame_order":11,"frame_offset":10}
`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{PreserveZeroActivityEndpointToken: true})
	frames, ok := session.framesForClient(0x10, 95, mustDecodeHexForTest(t, "0000000000000000"))
	if !ok {
		t.Fatal("0x10 activity endpoint request should match")
	}
	assertCapturedIDs(t, frames, []uint16{0x11})
	if got := hex.EncodeToString(frames[0].payload); got != "00c80000f1346a30ca84ac61387500007531" {
		t.Fatalf("0x11 payload = %s, want captured endpoint token preserved", got)
	}
}

func TestCaptureReplayCopiesNonzeroLiveActivityEndpointToken(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":16,"context":88,"payload_hex":"0000f1346a30ca84","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":17,"context":88,"payload_hex":"00c80000f1346a30ca84ac61387500007531","frame_ts":1.010,"frame_order":11,"frame_offset":10}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0x10, 95, mustDecodeHexForTest(t, "0000112233445566"))
	if !ok {
		t.Fatal("0x10 activity endpoint request should match")
	}
	assertCapturedIDs(t, frames, []uint16{0x11})
	if frames[0].context != 95 {
		t.Fatalf("0x11 context = %d, want live context 95", frames[0].context)
	}
	if got := hex.EncodeToString(frames[0].payload); got != "00c80000112233445566ac61387500007531" {
		t.Fatalf("0x11 payload = %s, want nonzero live token copied into endpoint response", got)
	}
}

func TestCaptureReplaySynthesizesRepeatedActivityEndpointWithoutAdvancingTimeline(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":16,"context":88,"payload_hex":"0000000000000000","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":17,"context":88,"payload_hex":"00c80000000000000000ac61387500007531","frame_ts":1.010,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":42,"context":89,"payload_hex":"08021003189501","frame_ts":2.000,"frame_order":20,"frame_offset":20}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":43,"context":89,"payload_hex":"00c808031095012a00","frame_ts":2.010,"frame_order":21,"frame_offset":30}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0x10, 35, mustDecodeHexForTest(t, "0000000000000000"))
	if !ok {
		t.Fatal("initial 0x10 endpoint request should match")
	}
	assertCapturedIDs(t, frames, []uint16{0x11})

	eventIndexBefore := session.eventIndex
	frames, ok = session.framesForClient(0x10, 64, mustDecodeHexForTest(t, "0000f1376a2dc728"))
	if !ok {
		t.Fatal("repeated nonzero 0x10 endpoint request should synthesize")
	}
	assertCapturedIDs(t, frames, []uint16{0x11})
	if frames[0].context != 64 {
		t.Fatalf("synthetic repeated 0x11 context = %d, want live context 64", frames[0].context)
	}
	if got := hex.EncodeToString(frames[0].payload); got != "00c80000f1376a2dc7280000000000000000" {
		t.Fatalf("synthetic repeated 0x11 payload = %s, want live token endpoint shell", got)
	}
	if session.eventIndex != eventIndexBefore {
		t.Fatalf("eventIndex after synthetic repeated 0x10 = %d, want unchanged %d", session.eventIndex, eventIndexBefore)
	}

	frames, ok = session.framesForClient(0x2a, 65, mustDecodeHexForTest(t, "0802100318ac02"))
	if !ok {
		t.Fatal("post-endpoint 0x2a should still match next captured timeline request")
	}
	assertCapturedIDs(t, frames, []uint16{0x2b})
	if frames[0].context != 65 {
		t.Fatalf("0x2b context = %d, want live context 65", frames[0].context)
	}
	if got := hex.EncodeToString(frames[0].payload); got != "00c8080310ac022a00" {
		t.Fatalf("0x2b payload = %s, want live subtype token", got)
	}
}

func TestCaptureReplayDoesNotSynthesizeActivityEndpointBeforeCapturedEndpoint(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":42,"context":88,"payload_hex":"0802100318aaaaaaaa","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":43,"context":88,"payload_hex":"00c8080310aaaaaaaa2a00","frame_ts":1.010,"frame_order":11,"frame_offset":10}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0x10, 64, mustDecodeHexForTest(t, "0000f1376a2dc728"))
	if ok || len(frames) != 0 {
		t.Fatalf("pre-endpoint nonzero 0x10 synthesized unexpectedly: ok=%v ids=%v", ok, capturedIDs(frames))
	}
}

func TestCaptureReplayActivityPacing(t *testing.T) {
	server := &Server{
		ReplayActivityPacing:    true,
		ReplayActivityPacingMax: 500 * time.Millisecond,
	}
	frames := []capturedBAPFrame{
		{id: 0x11, hasTiming: true, frameTS: 1.0},
		{id: 0x7b, hasTiming: true, frameTS: 2.0},
	}
	if !server.shouldPaceCaptureReplayActivityEndpoint(frames) {
		t.Fatal("activity endpoint batch should be paced")
	}
	if got := server.captureReplayPacingDelay(frames[0], frames[1]); got != 500*time.Millisecond {
		t.Fatalf("pacing delay = %s, want capped 500ms", got)
	}

	server.ReplayActivityPacingMax = 0
	if got := server.captureReplayPacingDelay(frames[0], frames[1]); got != time.Second {
		t.Fatalf("uncapped pacing delay = %s, want 1s", got)
	}

	server.ReplayActivityPacing = false
	if server.shouldPaceCaptureReplayActivityEndpoint(frames) {
		t.Fatal("activity endpoint pacing should require the explicit flag")
	}
	if got := server.captureReplayPacingDelay(capturedBAPFrame{id: 0x11}, frames[1]); got != 0 {
		t.Fatalf("untimed pacing delay = %s, want zero", got)
	}
}

func TestCaptureReplayActivityPacingIncludesSelectedAccount12Batch(t *testing.T) {
	server := &Server{ReplayActivityPacing: true}
	frames := []capturedBAPFrame{
		{id: 0x09, payload: selectedAccountResponsePayloadForTest(0x02, 5)},
		{id: 0x09, payload: selectedAccountResponsePayloadForTest(0x12, 62)},
	}
	if !server.shouldPaceCaptureReplayActivityEndpoint(frames) {
		t.Fatal("selected-account 0x12 response batch should be paced")
	}

	frames[1].payload = selectedAccountResponsePayloadForTest(0x05, 62)
	if server.shouldPaceCaptureReplayActivityEndpoint(frames) {
		t.Fatal("ordinary selected-account response batch should not be paced")
	}
}

func TestCaptureReplaySelectedAccountJoinResponseDelay(t *testing.T) {
	server := &Server{ReplaySelectedAccountJoinResponseDelay: 135 * time.Millisecond}
	joinResult := selectedAccountResponsePayloadForTest(0x04, 398)
	if got := server.captureReplaySelectedAccountJoinResponseDelay(0x09, joinResult); got != 135*time.Millisecond {
		t.Fatalf("join response delay = %s, want 135ms", got)
	}
	if got := server.captureReplaySelectedAccountJoinResponseDelay(0x09, selectedAccountResponsePayloadForTest(0x05, 261)); got != 0 {
		t.Fatalf("non-join selected-account delay = %s, want zero", got)
	}
	if got := server.captureReplaySelectedAccountJoinResponseDelay(0x07, joinResult); got != 0 {
		t.Fatalf("non-selected-account delay = %s, want zero", got)
	}
}

func TestCaptureReplaySelectedAccountFinalStatusDelay(t *testing.T) {
	server := &Server{ReplaySelectedAccountFinalStatusDelay: 8 * time.Second}
	finalStatus := selectedAccountResponsePayloadForTest(0x05, 6)
	copy(finalStatus[17:], []byte{0x00, 0x00, 0x00, 0x00, 0x15, 0x80})
	if got := server.captureReplaySelectedAccountFinalStatusDelay(0x09, finalStatus); got != 8*time.Second {
		t.Fatalf("final status delay = %s, want 8s", got)
	}
	copy(finalStatus[17:], []byte{0x00, 0x00, 0x00, 0x00, 0x15, 0x00})
	if got := server.captureReplaySelectedAccountFinalStatusDelay(0x09, finalStatus); got != 0 {
		t.Fatalf("non-final status delay = %s, want zero", got)
	}
	if got := server.captureReplaySelectedAccountFinalStatusDelay(0x07, finalStatus); got != 0 {
		t.Fatalf("non-selected-account delay = %s, want zero", got)
	}
}

func TestCaptureReplaySelectedAccountJoinResponseGate(t *testing.T) {
	gateFile := filepath.Join(t.TempDir(), "main-pair.published")
	server := &Server{ReplaySelectedAccountJoinResponseGateFile: gateFile}
	joinResult := selectedAccountResponsePayloadForTest(0x04, 398)
	if got := server.captureReplaySelectedAccountJoinResponseGateFile(0x09, joinResult); got != gateFile {
		t.Fatalf("join response gate = %q, want %q", got, gateFile)
	}
	if got := server.captureReplaySelectedAccountJoinResponseGateFile(0x09, selectedAccountResponsePayloadForTest(0x05, 261)); got != "" {
		t.Fatalf("non-join selected-account gate = %q, want empty", got)
	}
	if err := os.WriteFile(gateFile, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := waitForReplayFile(gateFile, time.Second); err != nil {
		t.Fatal(err)
	}
}

func TestCaptureReplaySelectedAccountActivityPrepReadySignal(t *testing.T) {
	marker := filepath.Join(t.TempDir(), "activity-prep.ready")
	server := &Server{ReplaySelectedAccountActivityPrepReadyFile: marker}
	replay := &captureReplaySession{}
	state := &bapConnState{replay: replay}
	poll := selectedAccountRequestPayloadForTest(0x0f, []byte{0x00}, nil)
	setup := selectedAccountRequestPayloadForTest(0x03, bytes.Repeat([]byte{0x5a}, 238), []byte{1, 2, 3, 4})

	server.maybeSignalCaptureReplayActivityPrepReady("test", state, 0x08, 0, setup)
	gotSetup, err := os.ReadFile(marker + ".setup")
	if err != nil {
		t.Fatalf("read activity setup sidecar: %v", err)
	}
	if !bytes.Equal(gotSetup, setup) {
		t.Fatalf("activity setup sidecar mismatch:\n got %x\nwant %x", gotSetup, setup)
	}
	if !replay.selectedAccountActivitySetupPublished {
		t.Fatal("activity setup publication was not latched")
	}
	if _, err := os.Stat(marker); !os.IsNotExist(err) {
		t.Fatalf("ready marker after setup: err = %v, want not-exist", err)
	}

	// A repeated setup cannot replace the identity selected for this replay
	// session.
	replacement := selectedAccountRequestPayloadForTest(0x03, bytes.Repeat([]byte{0xa5}, 238), []byte{4, 3, 2, 1})
	server.maybeSignalCaptureReplayActivityPrepReady("test", state, 0x08, 1, replacement)
	gotSetup, err = os.ReadFile(marker + ".setup")
	if err != nil || !bytes.Equal(gotSetup, setup) {
		t.Fatalf("latched activity setup sidecar changed: err=%v got=%x", err, gotSetup)
	}

	replay.noteSelectedAccount15Seen(0x08, selectedAccountRequestPayloadForTest(0x15, bytes.Repeat([]byte{0x15}, 32), nil))
	server.maybeSignalCaptureReplayActivityPrepReady("test", state, 0x08, 2, poll)
	if _, err := os.Stat(marker); !os.IsNotExist(err) {
		t.Fatalf("marker after large 0x15: err = %v, want not-exist", err)
	}

	compact15 := selectedAccountRequestPayloadForTest(0x15, []byte{0x15}, nil)
	server.maybeSignalCaptureReplayActivityPrepReady("test", state, 0x08, 3, compact15)
	if _, err := os.Stat(marker); err != nil {
		t.Fatalf("marker after compact 0x15: %v", err)
	}
	if !replay.selectedAccountActivityPrepReadySignaled {
		t.Fatal("activity-prep ready signal was not latched")
	}
}

func TestCaptureReplaySelectedAccountActivityPrepReadySignalsNativeMarsBoundary(t *testing.T) {
	marker := filepath.Join(t.TempDir(), "activity-prep.ready")
	server := &Server{ReplaySelectedAccountActivityPrepReadyFile: marker}
	replay := &captureReplaySession{}
	state := &bapConnState{replay: replay}

	first25 := selectedAccountRequestPayloadForTest(0x25, bytes.Repeat([]byte{0x25}, 32), nil)
	server.maybeSignalCaptureReplayActivityPrepReady("test", state, 0x08, 0, first25)
	if _, err := os.Stat(marker); !os.IsNotExist(err) {
		t.Fatalf("marker before large 0x15: err = %v, want not-exist", err)
	}

	large15 := selectedAccountRequestPayloadForTest(0x15, bytes.Repeat([]byte{0x15}, 32), nil)
	replay.noteSelectedAccount15Seen(0x08, large15)
	server.maybeSignalCaptureReplayActivityPrepReady("test", state, 0x08, 1, first25)
	if _, err := os.Stat(marker); err != nil {
		t.Fatalf("marker at native Mars post-0x15 0x25 boundary: %v", err)
	}
	if !replay.selectedAccountActivityPrepReadySignaled {
		t.Fatal("native Mars activity-prep ready signal was not latched")
	}
}

func TestCaptureReplayLaunchSubtypeDelay(t *testing.T) {
	server := &Server{ReplayLaunchSubtypeDelay: 250 * time.Millisecond}
	if got := server.captureReplayLaunchSubtypeDelay(0x2a, mustDecodeHexForTest(t, "0802100318bbbbbbbb")); got != 250*time.Millisecond {
		t.Fatalf("launch subtype delay = %s, want 250ms", got)
	}
	if got := server.captureReplayLaunchSubtypeDelay(0x2a, mustDecodeHexForTest(t, "0802100218bbbbbbbb")); got != 0 {
		t.Fatalf("subtype-2 delay = %s, want zero", got)
	}
	if got := server.captureReplayLaunchSubtypeDelay(0xab, mustDecodeHexForTest(t, "0802100318bbbbbbbb")); got != 0 {
		t.Fatalf("non-0x2a delay = %s, want zero", got)
	}
}

func TestCaptureReplayMergeLoadsTimingSidecarWithoutTimelineSort(t *testing.T) {
	dir := t.TempDir()
	sidecarPath := dir + "/decrypted_bap.jsonl"
	mergePath := dir + "/decrypted_bap_titan_light8_tower_merge.jsonl"

	sidecar := `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":16,"context":88,"payload_hex":"0000f1346a30ca84","frame_ts":2.000,"frame_order":20,"frame_offset":200}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":17,"context":88,"payload_hex":"00c80000f1346a30ca84ac61387500007531","frame_ts":2.010,"frame_order":21,"frame_offset":210}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":28,"payload_hex":"aabb","frame_ts":2.125,"frame_order":22,"frame_offset":220}
`
	merge := `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":10,"context":1,"payload_hex":"02bd"}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":1,"payload_hex":"00c802bd1800000140"}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":99,"payload_hex":"aabb"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":16,"context":2,"payload_hex":"0000f1346a30ca84"}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":17,"context":2,"payload_hex":"00c80000f1346a30ca84ac61387500007531"}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":3,"payload_hex":"aabb"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":16,"context":4,"payload_hex":"0000f1346a30ca84"}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":17,"context":4,"payload_hex":"00c80000f1346a30ca84ac61387500007531"}
`
	if err := os.WriteFile(sidecarPath, []byte(sidecar), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(mergePath, []byte(merge), 0o600); err != nil {
		t.Fatal(err)
	}

	replay, err := loadCaptureReplay(mergePath)
	if err != nil {
		t.Fatal(err)
	}
	conn := &replay.connections[0]
	if conn.hasTimeline {
		t.Fatal("merged replay should not become timeline-matched from a sparse activity sidecar")
	}
	if conn.events[0].id != 0x0a {
		t.Fatalf("first event id = %#x, want original file-order 0x0a", conn.events[0].id)
	}
	if conn.events[2].hasTiming {
		t.Fatalf("pre-activity merged 0x7b unexpectedly inherited sidecar timing")
	}
	if !conn.events[4].hasTiming || conn.events[4].frameTS != 2.010 {
		t.Fatalf("first merged 0x11 timing = has=%v ts=%v, want sidecar timing", conn.events[4].hasTiming, conn.events[4].frameTS)
	}
	if !conn.events[5].hasTiming || conn.events[5].frameOrder != 22 {
		t.Fatalf("merged 0x7b timing = has=%v order=%d, want sidecar timing", conn.events[5].hasTiming, conn.events[5].frameOrder)
	}
	if !conn.events[7].hasTiming || conn.events[7].frameTS != 2.010 {
		t.Fatalf("duplicate merged 0x11 timing = has=%v ts=%v, want reused sidecar timing", conn.events[7].hasTiming, conn.events[7].frameTS)
	}
	if !conn.serverFrames[2].hasTiming || conn.serverFrames[2].frameOffset != 210 {
		t.Fatalf("server frame timing mirror = has=%v offset=%d, want sidecar timing", conn.serverFrames[2].hasTiming, conn.serverFrames[2].frameOffset)
	}
}

func TestCaptureReplaySidecarTimingDoesNotReorderMixedTimelineMerge(t *testing.T) {
	dir := t.TempDir()
	sidecarPath := dir + "/decrypted_bap.jsonl"
	mergePath := dir + "/decrypted_bap_tower_merge.jsonl"

	sidecar := `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":16,"context":88,"payload_hex":"0000f1346a30ca84","frame_ts":2.000,"frame_order":20,"frame_offset":200}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":17,"context":88,"payload_hex":"00c80000f1346a30ca84ac61387500007531","frame_ts":2.010,"frame_order":21,"frame_offset":210}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":28,"payload_hex":"aabb","frame_ts":2.125,"frame_order":22,"frame_offset":220}
`
	merge := `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":250,"context":1,"payload_hex":"","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":251,"context":1,"payload_hex":"00c8","frame_ts":1.010,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":42,"context":2,"payload_hex":"0802100318bbbbbbbb"}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":43,"context":2,"payload_hex":"00c8080310bbbbbbbb2a00"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":16,"context":3,"payload_hex":"0000f1346a30ca84"}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":17,"context":3,"payload_hex":"00c80000f1346a30ca84ac61387500007531"}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":4,"payload_hex":"aabb"}
`
	if err := os.WriteFile(sidecarPath, []byte(sidecar), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(mergePath, []byte(merge), 0o600); err != nil {
		t.Fatal(err)
	}

	replay, err := loadCaptureReplay(mergePath)
	if err != nil {
		t.Fatal(err)
	}
	conn := &replay.connections[0]
	if !conn.hasTimeline {
		t.Fatal("directly timestamped merge prefix should keep timeline matching enabled")
	}
	assertCapturedIDs(t, conn.events, []uint16{0xfa, 0xfb, 0x2a, 0x2b, 0x10, 0x11, 0x7b})
	if !conn.events[4].hasTiming || !conn.events[4].timingFromSidecar {
		t.Fatalf("sidecar 0x10 timing = has %v fromSidecar %v, want sidecar pacing metadata", conn.events[4].hasTiming, conn.events[4].timingFromSidecar)
	}

	session := replay.newSession()
	frames, ok := session.framesForClient(0xfa, 1, nil)
	if !ok {
		t.Fatal("missing timed prefix keepalive")
	}
	assertCapturedIDs(t, frames, []uint16{0xfb})
	frames, ok = session.framesForClient(0x2a, 2, mustDecodeHexForTest(t, "0802100318cccccccc"))
	if !ok {
		t.Fatal("sidecar timing reordered the untimed subtype-3 request before matching")
	}
	assertCapturedIDs(t, frames, []uint16{0x2b})
	frames, ok = session.framesForClient(0x10, 3, mustDecodeHexForTest(t, "0000000000000000"))
	if !ok {
		t.Fatal("missing sidecar-timed endpoint after subtype-3 request")
	}
	assertCapturedIDs(t, frames, []uint16{0x11, 0x7b})
}

func TestCaptureReplaySelectsConnectionByCapturedServerPort(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":2,"id":31,"context":0,"payload_hex":"00c87501"}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":2,"id":26,"context":1,"payload_hex":"00c87501"}
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":2,"id":31,"context":0,"payload_hex":"00c83001"}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":2,"id":26,"context":1,"payload_hex":"00c83001"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":2,"payload_hex":"aabb","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":0,"payload_hex":"ccdd","frame_ts":1.010,"frame_order":11,"frame_offset":10}
{"kind":"bap_connection","client":"192.0.2.10:3333","server":"198.51.100.22:30001"}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":2,"id":31,"context":0,"payload_hex":"00c83002"}
`)

	session := replay.newSession()
	if !session.selectConnectionForServerPort("30001") {
		t.Fatal("failed to select captured activity connection")
	}
	clear, ok := session.clearResponse(0x1e)
	if !ok {
		t.Fatal("missing selected clear response")
	}
	if got := hex.EncodeToString(clear.payload); got != "00c83001" {
		t.Fatalf("selected clear payload = %s, want activity connection response", got)
	}
	frames, ok := session.framesForClient(0x08, 44, mustDecodeHexForTest(t, "aabb"))
	if !ok {
		t.Fatal("missing activity 0x08 response")
	}
	assertCapturedIDs(t, frames, []uint16{0x09})

	lastSession := replay.newSession()
	if !lastSession.selectConnectionForServerPortOccurrence("30001", -1) {
		t.Fatal("failed to select last captured activity connection")
	}
	if got := lastSession.selectedConnectionIndex(); got != 2 {
		t.Fatalf("last selected connection index = %d, want 2", got)
	}
	lastClear, ok := lastSession.clearResponse(0x1e)
	if !ok {
		t.Fatal("missing last selected clear response")
	}
	if got := hex.EncodeToString(lastClear.payload); got != "00c83002" {
		t.Fatalf("last selected clear payload = %s, want activity connection response", got)
	}
}

func TestCaptureReplayActivityConnectionSelectionUsesSingleTraceCapturedPort(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":2,"id":31,"context":0,"payload_hex":"00c87501"}
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":2,"id":31,"context":0,"payload_hex":"00c83001"}
{"kind":"bap_connection","client":"192.0.2.10:3333","server":"198.51.100.22:30001"}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":2,"id":31,"context":0,"payload_hex":"00c83002"}
`)

	server := &Server{
		ReplayActivityEndpoint: "127.0.0.1:30001",
		ReplayCoordinator:      NewReplayCoordinator(),
	}
	for i := 0; i < 3; i++ {
		session := replay.newSession()
		port, policy := server.selectCaptureReplayConnectionForLocalPort(session, "127.0.0.1:30001")
		if port != "30001" || policy != "captured-server-port" {
			t.Fatalf("selection %d returned port=%q policy=%q, want 30001/captured-server-port", i, port, policy)
		}
		if got := session.selectedConnectionIndex(); got != 1 {
			t.Fatalf("selection %d connection index = %d, want first matching activity connection 1", i, got)
		}
	}
}

func TestCaptureReplayActivitySelectionFallsBackToFirstActivityConnection(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":2,"id":31,"context":0,"payload_hex":"00c87501"}
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":6,"context":1,"payload_hex":"010203"}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":7,"context":1,"payload_hex":"00c8"}
`)

	server := &Server{ReplayActivityEndpoint: "127.0.0.1:31001"}
	session := replay.newSession()
	port, policy := server.selectCaptureReplayConnectionForLocalPort(session, "127.0.0.1:31001")
	if port != "31001" || policy != "first-activity-connection" {
		t.Fatalf("activity fallback returned port=%q policy=%q, want 31001/first-activity-connection", port, policy)
	}
	if got := session.selectedConnectionIndex(); got != 1 {
		t.Fatalf("activity fallback connection index = %d, want 1", got)
	}
}

func TestRewriteCaptureReplaySelectedAccountTokenPayloadRewritesEnvelopeBodyAndTrailer(t *testing.T) {
	capturedToken := mustDecodeHexForTest(t, "0000f1346a3287c2")
	liveToken := mustDecodeHexForTest(t, "0000f1346a3287ff")
	payload := mustDecodeHexForTest(t, "010000f1346a3287c20000000b00000011aa0000f1346a3287c2bbf1346a3287c2ccf1346a3287c2")

	got, rewritten := rewriteCaptureReplaySelectedAccountTokenPayload(0x09, payload, capturedToken, liveToken)
	if !rewritten {
		t.Fatal("selected-account token payload was not rewritten")
	}
	if !bytes.Equal(got[1:9], liveToken) {
		t.Fatalf("envelope token = %x, want %x", got[1:9], liveToken)
	}
	if bytes.Contains(got, capturedToken) || bytes.Contains(got, capturedToken[2:]) {
		t.Fatalf("rewritten payload still contains captured token material: %s", hex.EncodeToString(got))
	}
	if !bytes.Contains(got, liveToken) || !bytes.Contains(got, liveToken[2:]) {
		t.Fatalf("rewritten payload missing live token material: %s", hex.EncodeToString(got))
	}
	if bytes.Contains(payload, liveToken) {
		t.Fatal("rewrite mutated original payload")
	}
}

func TestRewriteCaptureReplaySelectedAccountTokenPayloadPreservesBranchSelectors(t *testing.T) {
	capturedToken := mustDecodeHexForTest(t, "0000f1346a3287c2")
	liveToken := mustDecodeHexForTest(t, "0000f1346a3287ff")
	payload := mustDecodeHexForTest(t, "010000f1346a3287c2000000050000000a00000002f1346a3287c2")

	got, rewritten := rewriteCaptureReplaySelectedAccountTokenPayload(0x09, payload, capturedToken, liveToken)
	if !rewritten {
		t.Fatal("selected-account token payload was not rewritten")
	}
	if gotSelector := got[17:21]; !bytes.Equal(gotSelector, mustDecodeHexForTest(t, "00000002")) {
		t.Fatalf("body selector = %x, want captured branch selector 00000002", gotSelector)
	}
	if !bytes.Equal(got[21:27], liveToken[2:]) {
		t.Fatalf("body token suffix = %x, want %x", got[21:27], liveToken[2:])
	}
}

func TestCaptureReplaySessionSelectedAccountTokenRewriteUsesSessionFallback(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":1,"payload_hex":"0000f1346a3287c2010000000300000000"}
`)
	session := replay.newSession()
	if !session.selectConnectionByIndex(0) {
		t.Fatal("missing selected-account capture connection")
	}
	session.noteLiveSelectedAccountServiceToken(0x08, mustDecodeHexForTest(t, "0000f1346a3287ff010000000300000000"))

	frame := capturedBAPFrame{id: 0x09}
	payload := mustDecodeHexForTest(t, "010000f1346a3287c200000005000000080000f1346a3287c2")
	got, rewritten := session.rewriteCaptureReplaySelectedAccountTokens(frame, payload)
	if !rewritten {
		t.Fatal("session fallback did not rewrite selected-account token")
	}
	if !bytes.Equal(got[1:9], mustDecodeHexForTest(t, "0000f1346a3287ff")) {
		t.Fatalf("session fallback envelope token = %x", got[1:9])
	}
}

func TestRewriteCaptureReplaySelectedAccountPayloadEchoesLiveRequest(t *testing.T) {
	capturedRequest := mustDecodeHexForTest(t, "0000f1346a30ca840100000003000000ee00000000d6f490e20000f1346a30ca8400248d7586d40000bd01d5920b741760")
	liveRequest := append([]byte(nil), capturedRequest...)
	copy(liveRequest[0x15:0x19], mustDecodeHexForTest(t, "7b5a5f08"))
	copy(liveRequest[0x22:0x27], mustDecodeHexForTest(t, "0000000000"))
	copy(liveRequest[0x29:0x31], mustDecodeHexForTest(t, "22c66d3b4b9c8d06"))

	payload := mustDecodeHexForTest(t, "010000f1346a30ca8400000004000001d6f490e20000000000248d7586d40000bd01d5920b741760d6f490e2")
	got, rewritten := rewriteCaptureReplaySelectedAccountPayload(0x09, payload, capturedRequest, liveRequest, selectedAccountRewriteModeRequestSpans)
	if !rewritten {
		t.Fatal("selected-account payload was not rewritten")
	}
	if bytes.Contains(got, mustDecodeHexForTest(t, "d6f490e2")) {
		t.Fatalf("selected-account payload still contains captured run field: %s", hex.EncodeToString(got))
	}
	if count := bytes.Count(got, mustDecodeHexForTest(t, "7b5a5f08")); count != 2 {
		t.Fatalf("live short field count = %d, want 2 in %s", count, hex.EncodeToString(got))
	}
	if !bytes.Contains(got, mustDecodeHexForTest(t, "22c66d3b4b9c8d06")) {
		t.Fatalf("selected-account payload missing live long field: %s", hex.EncodeToString(got))
	}
}

func TestRewriteCaptureReplaySelectedAccountPayloadRewritesServiceToken(t *testing.T) {
	capturedRequest := mustDecodeHexForTest(t, "0000f1346a30ca11010000000e000000140000000000000000000000190000000000000000ca9e9751")
	liveRequest := mustDecodeHexForTest(t, "0000f1346a30ca84010000000e0000001400000000000000000000004f0000000000000000ca9e9751")
	payload := mustDecodeHexForTest(t, "010000f1346a30ca11000000050000003000000000")

	got, rewritten := rewriteCaptureReplaySelectedAccountPayload(0x09, payload, capturedRequest, liveRequest, selectedAccountRewriteModeRequestSpans)
	if !rewritten {
		t.Fatal("selected-account payload token was not rewritten")
	}
	if bytes.Contains(got, mustDecodeHexForTest(t, "0000f1346a30ca11")) {
		t.Fatalf("selected-account payload still contains captured service token: %s", hex.EncodeToString(got))
	}
	if !bytes.Contains(got, mustDecodeHexForTest(t, "0000f1346a30ca84")) {
		t.Fatalf("selected-account payload missing live service token: %s", hex.EncodeToString(got))
	}
}

func TestRewriteCaptureReplaySelectedAccountPayloadTokenOnlyPreservesBodySelectors(t *testing.T) {
	capturedRequest := mustDecodeHexForTest(t, "0000f1346a30ca11010000000300000010000000001234567800000000aabbccdd")
	liveRequest := mustDecodeHexForTest(t, "0000f1346a30ca8401000000030000001000000000876543210000000000000000")
	payload := mustDecodeHexForTest(t, "010000f1346a30ca1100000004000000181234567800000000aabbccdd0000f1346a30ca11")

	got, rewritten := rewriteCaptureReplaySelectedAccountPayload(0x09, payload, capturedRequest, liveRequest, selectedAccountRewriteModeTokenOnly)
	if !rewritten {
		t.Fatal("selected-account token-only payload was not rewritten")
	}
	if bytes.Contains(got, mustDecodeHexForTest(t, "0000f1346a30ca11")) {
		t.Fatalf("selected-account payload still contains captured service token: %s", hex.EncodeToString(got))
	}
	if bytes.Contains(got, mustDecodeHexForTest(t, "87654321")) {
		t.Fatalf("selected-account token-only rewrite replaced request body selector: %s", hex.EncodeToString(got))
	}
	if !bytes.Contains(got, mustDecodeHexForTest(t, "12345678")) || !bytes.Contains(got, mustDecodeHexForTest(t, "aabbccdd")) {
		t.Fatalf("selected-account token-only rewrite did not preserve captured body selectors: %s", hex.EncodeToString(got))
	}
}

func TestRewriteCaptureReplaySelectedAccountPayloadSessionIDPreservesLaterState(t *testing.T) {
	capturedRequest := mustDecodeHexForTest(t, "0000f1346a30ca84010000000300000010000000001234567800000000aabbccdd")
	liveRequest := mustDecodeHexForTest(t, "0000f1346a30ca8401000000030000001000000000876543210000000000000000")
	payload := mustDecodeHexForTest(t, "010000f1346a30ca8400000004000000181234567800000000aabbccdd0000f1346a30ca84")

	got, rewritten := rewriteCaptureReplaySelectedAccountPayload(0x09, payload, capturedRequest, liveRequest, selectedAccountRewriteModeSessionID)
	if !rewritten {
		t.Fatal("selected-account session-id payload was not rewritten")
	}
	if bytes.Contains(got, mustDecodeHexForTest(t, "12345678")) {
		t.Fatalf("selected-account session-id rewrite left captured session id: %s", hex.EncodeToString(got))
	}
	if !bytes.Contains(got, mustDecodeHexForTest(t, "87654321")) {
		t.Fatalf("selected-account session-id rewrite did not apply live session id: %s", hex.EncodeToString(got))
	}
	if !bytes.Contains(got, mustDecodeHexForTest(t, "aabbccdd")) {
		t.Fatalf("selected-account session-id rewrite did not preserve later captured state selector: %s", hex.EncodeToString(got))
	}
}

func TestRewriteCaptureReplaySelectedAccountPayloadJoinResultSessionIDOnly(t *testing.T) {
	capturedRequest := mustDecodeHexForTest(t, "0000f1346a3287c20100000003000000100000000038a19af00000000000248d75")
	liveRequest := mustDecodeHexForTest(t, "0000f1346a3287c2010000000300000010000000000ee70e480000000000000000")
	joinResult := mustDecodeHexForTest(t, "010000f1346a3287c2000000040000001038a19af00000000000248d7500000000")
	stateBlob := mustDecodeHexForTest(t, "010000f1346a3287c20000000b0000001038a19af00000000000248d7500000000")

	gotJoin, rewrittenJoin := rewriteCaptureReplaySelectedAccountPayload(0x09, joinResult, capturedRequest, liveRequest, selectedAccountRewriteModeJoinResult)
	if !rewrittenJoin {
		t.Fatal("join-result-session-id did not rewrite kind 0x04")
	}
	if bytes.Contains(gotJoin, mustDecodeHexForTest(t, "38a19af0")) {
		t.Fatalf("join-result-session-id left captured session id in kind 0x04: %s", hex.EncodeToString(gotJoin))
	}
	if !bytes.Contains(gotJoin, mustDecodeHexForTest(t, "0ee70e48")) {
		t.Fatalf("join-result-session-id did not apply live session id in kind 0x04: %s", hex.EncodeToString(gotJoin))
	}

	gotBlob, rewrittenBlob := rewriteCaptureReplaySelectedAccountPayload(0x09, stateBlob, capturedRequest, liveRequest, selectedAccountRewriteModeJoinResult)
	if rewrittenBlob {
		t.Fatalf("join-result-session-id unexpectedly rewrote kind 0x0b: %s", hex.EncodeToString(gotBlob))
	}
	if !bytes.Equal(gotBlob, stateBlob) {
		t.Fatalf("join-result-session-id changed kind 0x0b without reporting rewrite: %s", hex.EncodeToString(gotBlob))
	}
}

func TestRewriteCaptureReplaySelectedAccountPayloadJoinResultLiveRequestEcho(t *testing.T) {
	capturedRequest := make([]byte, 259)
	liveRequest := make([]byte, 259)
	copy(capturedRequest[:8], mustDecodeHexForTest(t, "0000f1370709c418"))
	copy(liveRequest[:8], capturedRequest[:8])
	capturedRequest[8] = 1
	liveRequest[8] = 1
	binary.BigEndian.PutUint32(capturedRequest[9:13], 0x03)
	binary.BigEndian.PutUint32(liveRequest[9:13], 0x03)
	binary.BigEndian.PutUint32(capturedRequest[13:17], 238)
	binary.BigEndian.PutUint32(liveRequest[13:17], 238)
	for i := 21; i < 255; i++ {
		capturedRequest[i] = byte(i)
		liveRequest[i] = byte(i ^ 0x5a)
	}

	joinResult := make([]byte, 17+398)
	joinResult[0] = 1
	copy(joinResult[1:9], capturedRequest[:8])
	binary.BigEndian.PutUint32(joinResult[9:13], 0x04)
	binary.BigEndian.PutUint32(joinResult[13:17], 398)
	copy(joinResult[17:251], capturedRequest[21:255])
	for i := 251; i < len(joinResult); i++ {
		joinResult[i] = 0xa5
	}

	got, rewritten := rewriteCaptureReplaySelectedAccountPayload(0x09, joinResult, capturedRequest, liveRequest, selectedAccountRewriteModeJoinResultLiveEcho)
	if !rewritten {
		t.Fatal("join-result-live-request-echo did not rewrite kind 0x04")
	}
	if !bytes.Equal(got[17:251], liveRequest[21:255]) {
		t.Fatalf("join-result-live-request-echo prefix = %s, want complete live request echo", hex.EncodeToString(got[17:251]))
	}
	if !bytes.Equal(got[251:], bytes.Repeat([]byte{0xa5}, len(got)-251)) {
		t.Fatal("join-result-live-request-echo changed the result/tail suffix")
	}
}

func TestRewriteCaptureReplaySelectedAccountPayloadRequestSpansRewritesSplitSessionID(t *testing.T) {
	capturedRequest := mustDecodeHexForTest(t, "0000f1346a31cbca0100000003000000100000000076bb1c670000000000000000")
	liveRequest := mustDecodeHexForTest(t, "0000f1346a31cbca01000000030000001000000000f661fb670000000000000000")
	payload := mustDecodeHexForTest(t, "010000f1346a31cbca000000040000001076bb1c670000f1346a31cbca00000000")

	got, rewritten := rewriteCaptureReplaySelectedAccountPayload(0x09, payload, capturedRequest, liveRequest, selectedAccountRewriteModeRequestSpans)
	if !rewritten {
		t.Fatal("selected-account request-spans payload was not rewritten")
	}
	if bytes.Contains(got, mustDecodeHexForTest(t, "76bb1c67")) {
		t.Fatalf("selected-account request-spans rewrite left captured session id: %s", hex.EncodeToString(got))
	}
	if !bytes.Contains(got, mustDecodeHexForTest(t, "f661fb67")) {
		t.Fatalf("selected-account request-spans rewrite did not apply live session id: %s", hex.EncodeToString(got))
	}
}

func TestRewriteCaptureReplaySelectedAccountPayloadRequestSpansDoesNotRewriteZeroRunSuffix(t *testing.T) {
	capturedRequest := mustDecodeHexForTest(t, "0000f1346a3287c201000000030000000e0000000029406fe0276ed8")
	liveRequest := mustDecodeHexForTest(t, "0000f1346a3287c201000000030000000e0000000018000000000000")
	payload := mustDecodeHexForTest(t, "010000f1346a3287c20000000500000012008000000000000059406fe0276ed80004")

	got, rewritten := rewriteCaptureReplaySelectedAccountPayload(0x09, payload, capturedRequest, liveRequest, selectedAccountRewriteModeRequestSpans)
	if rewritten {
		t.Fatalf("selected-account request-spans unexpectedly rewrote zero-run suffix: %s", hex.EncodeToString(got))
	}
	if !bytes.Equal(got, payload) {
		t.Fatalf("selected-account request-spans changed payload without reporting rewrite: %s", hex.EncodeToString(got))
	}
}

func TestRewriteCaptureReplaySelectedAccountPayloadDoesNotBroadlyRewriteStateBodySelector(t *testing.T) {
	capturedRequest := mustDecodeHexForTest(t, "0000f1346a30ca8401000000300000000400000003")
	liveRequest := mustDecodeHexForTest(t, "0000f1346a30ca8501000000300000000400000000")
	payload := mustDecodeHexForTest(t, "010000f1346a30ca8400000005000000080000000300000003")

	got, rewritten := rewriteCaptureReplaySelectedAccountPayload(0x09, payload, capturedRequest, liveRequest, selectedAccountRewriteModeRequestSpans)
	if !rewritten {
		t.Fatal("selected-account payload token was not rewritten")
	}
	if bytes.Contains(got, mustDecodeHexForTest(t, "0000f1346a30ca84")) {
		t.Fatalf("selected-account payload still contains captured service token: %s", hex.EncodeToString(got))
	}
	if gotCount := bytes.Count(got, mustDecodeHexForTest(t, "00000003")); gotCount != 2 {
		t.Fatalf("selected-account kind 0x05 body selector count = %d, want preserved 2 in %s", gotCount, hex.EncodeToString(got))
	}
}

func TestRewriteCaptureReplaySelectedAccount30StatusPayloadModes(t *testing.T) {
	capturedRequest := mustDecodeHexForTest(t, "0000f1346a30ca840100000030000000040000000280000000")
	liveRequest := mustDecodeHexForTest(t, "0000f1346a30ca840100000030000000040000000080000000")
	payload := mustDecodeHexForTest(t, "010000f1346a30ca84000000050000000800000003aaaaaaaa")

	tests := []struct {
		name      string
		mode      string
		wantWord  string
		rewritten bool
	}{
		{name: "off", mode: selectedAccount30StatusRewriteModeOff, wantWord: "00000003", rewritten: false},
		{name: "captured", mode: selectedAccount30StatusRewriteModeCaptured, wantWord: "00000002", rewritten: true},
		{name: "live", mode: selectedAccount30StatusRewriteModeLive, wantWord: "00000000", rewritten: true},
		{name: "live plus captured delta", mode: selectedAccount30StatusRewriteModeLivePlusCapturedDelta, wantWord: "00000001", rewritten: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, rewritten := rewriteCaptureReplaySelectedAccount30StatusPayload(0x09, payload, capturedRequest, liveRequest, tt.mode)
			if rewritten != tt.rewritten {
				t.Fatalf("rewritten = %t, want %t", rewritten, tt.rewritten)
			}
			if gotWord := hex.EncodeToString(got[17:21]); gotWord != tt.wantWord {
				t.Fatalf("status first word = %s, want %s in %s", gotWord, tt.wantWord, hex.EncodeToString(got))
			}
			if !bytes.Equal(got[21:], payload[21:]) {
				t.Fatalf("rewrite changed payload tail: got %s want %s", hex.EncodeToString(got[21:]), hex.EncodeToString(payload[21:]))
			}
		})
	}
}

func TestRewriteCaptureReplaySelectedAccountPayloadPreservesShort15SelectorInStateBurst(t *testing.T) {
	capturedRequest := mustDecodeHexForTest(t, "0000f1346a3287c201000000150000000d00000002a83302393b8b00000030c40560")
	liveRequest := mustDecodeHexForTest(t, "0000f1346a3287c201000000150000000d00000000a83302393b8b00000030c40560")
	payload := mustDecodeHexForTest(t, "010000f1346a3287c20000000b0000001000000002a83302390000000230c40560")

	got, rewritten := rewriteCaptureReplaySelectedAccountPayload(0x09, payload, capturedRequest, liveRequest, selectedAccountRewriteModeRequestSpans)
	if rewritten {
		t.Fatalf("selected-account 0x15 response burst unexpectedly rewritten: %s", hex.EncodeToString(got))
	}
	if !bytes.Equal(got, payload) {
		t.Fatalf("selected-account 0x15 response burst changed: got %s want %s", hex.EncodeToString(got), hex.EncodeToString(payload))
	}
	if !bytes.Contains(got, mustDecodeHexForTest(t, "00000002a8330239")) {
		t.Fatalf("selected-account 0x15 burst lost captured selector: %s", hex.EncodeToString(got))
	}
	if bytes.Contains(got, mustDecodeHexForTest(t, "00000000a8330239")) {
		t.Fatalf("selected-account 0x15 burst rewrote to live selector: %s", hex.EncodeToString(got))
	}
}

func TestCaptureReplayProjectsMerged171RequestMirrorsIntoLaterHostRows(t *testing.T) {
	request := func(body []byte) []byte {
		payload := make([]byte, 17+len(body)+4)
		copy(payload[:8], mustDecodeHexForTest(t, "0000f13407074131"))
		payload[8] = 0x01
		binary.BigEndian.PutUint32(payload[9:13], 0x15)
		binary.BigEndian.PutUint32(payload[13:17], uint32(len(body)))
		copy(payload[17:], body)
		return payload
	}
	response := func(kind uint32, body []byte) []byte {
		payload := make([]byte, 17+len(body))
		payload[0] = 0x01
		copy(payload[1:9], mustDecodeHexForTest(t, "0000f13407074131"))
		binary.BigEndian.PutUint32(payload[9:13], kind)
		binary.BigEndian.PutUint32(payload[13:17], uint32(len(body)))
		copy(payload[17:], body)
		return payload
	}

	capturedBody := make([]byte, 171)
	writeBits(capturedBody, 1129, mustDecodeHexForTest(t, "40003c4d01c1d04c40"), 66)
	writeBits(capturedBody, 1196, mustDecodeHexForTest(t, "5f6a60db2cb260fe"), 64)
	liveBody := append([]byte(nil), capturedBody...)
	writeBits(liveBody, 1129, mustDecodeHexForTest(t, "7c003c4d01c1d04c40"), 66)
	writeBits(liveBody, 1196, mustDecodeHexForTest(t, "bc8df9dd0533291c"), 64)
	capturedRequest := request(capturedBody)
	liveRequest := request(liveBody)

	session := &captureReplaySession{}
	state := &bapConnState{replay: session}
	server := &Server{ReplaySelectedAccountRewriteMode: selectedAccountRewriteModeRequestSpans}
	provenanceFrame := capturedBAPFrame{
		id:                             0x09,
		selectedAccountCapturedRequest: capturedRequest,
		selectedAccountLiveRequest:     liveRequest,
	}
	server.rewriteCaptureReplaySelectedAccountPayloads(state, provenanceFrame, response(0x05, []byte{0x80}))

	membershipBody := make([]byte, 26)
	copyBitRange(membershipBody, 71, capturedBody, 1129, 66)
	membershipPayload, rewritten := server.rewriteCaptureReplaySelectedAccountPayloads(
		state,
		capturedBAPFrame{id: 0x09},
		response(0x0b, membershipBody),
	)
	if !rewritten {
		t.Fatal("26-byte membership mirror was not rewritten")
	}
	membership, ok := capturedSelectedAccountResponseBody(membershipPayload, 0x0b)
	if !ok || !bitRangesEqualAt(membership, 71, liveBody, 1129, 66) {
		t.Fatal("26-byte membership row did not receive the live merged-request mirror")
	}

	completionBody := make([]byte, 62)
	copyBitRange(completionBody, 61, capturedBody, 1129, 66)
	copyBitRange(completionBody, 195, capturedBody, 1129, 65)
	copyBitRange(completionBody, 260, capturedBody, 1196, 64)
	completionBody[61] ^= 0x01 // An unrelated bit outside every mirror range.
	wantUnrelated := completionBody[61]
	completionPayload, rewritten := server.rewriteCaptureReplaySelectedAccountPayloads(
		state,
		capturedBAPFrame{id: 0x09},
		response(0x12, completionBody),
	)
	if !rewritten {
		t.Fatal("62-byte completion mirrors were not rewritten")
	}
	completion, ok := capturedSelectedAccountResponseBody(completionPayload, 0x12)
	if !ok ||
		!bitRangesEqualAt(completion, 61, liveBody, 1129, 66) ||
		!bitRangesEqualAt(completion, 195, liveBody, 1129, 65) ||
		!bitRangesEqualAt(completion, 260, liveBody, 1196, 64) {
		t.Fatal("62-byte completion row did not receive all live merged-request mirrors")
	}
	if completion[61] != wantUnrelated {
		t.Fatalf("completion unrelated byte = %#x, want %#x", completion[61], wantUnrelated)
	}
}

func TestCaptureReplayReplaysLateMerged171HostStateBurstAfterTimelinePromotion(t *testing.T) {
	request := func(kind uint32, body []byte) []byte {
		payload := make([]byte, 17+len(body)+4)
		copy(payload[:8], mustDecodeHexForTest(t, "0000f13407074131"))
		payload[8] = 0x01
		binary.BigEndian.PutUint32(payload[9:13], kind)
		binary.BigEndian.PutUint32(payload[13:17], uint32(len(body)))
		copy(payload[17:], body)
		return payload
	}
	response := func(kind uint32, body []byte) []byte {
		payload := make([]byte, 17+len(body))
		payload[0] = 0x01
		copy(payload[1:9], mustDecodeHexForTest(t, "0000f13407074131"))
		binary.BigEndian.PutUint32(payload[9:13], kind)
		binary.BigEndian.PutUint32(payload[13:17], uint32(len(body)))
		copy(payload[17:], body)
		return payload
	}

	captured171 := request(0x15, make([]byte, 171))
	live171Body := make([]byte, 171)
	live171Body[150] = 0x7c
	live171 := request(0x15, live171Body)
	largeBody := make([]byte, 300)
	largeBody[0] = 0x80
	conn := &capturedBAPConnection{events: []capturedBAPFrame{
		{direction: "client_to_server", frameKind: 1, id: 0x08, context: 6, payload: captured171},
		{direction: "server_to_client", frameKind: 1, id: 0x09, context: 7, payload: response(0x05, largeBody)},
		{direction: "server_to_client", frameKind: 1, id: 0x09, context: 8, payload: response(0x01, make([]byte, 5))},
		{direction: "client_to_server", frameKind: 1, id: 0x08, context: 7, payload: request(0x30, make([]byte, 4))},
	}}
	for _, tc := range []struct {
		name       string
		promoted30 bool
		promoted25 bool
	}{
		{name: "after-30", promoted30: true},
		{name: "after-repeated-25", promoted25: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			session := &captureReplaySession{
				conn:                      conn,
				eventIndex:                len(conn.events),
				selectedAccountPromoted30: tc.promoted30,
				selectedAccountPromoted25: tc.promoted25,
			}

			frames, ok := session.replayLateSelectedAccountMerged171Frames(live171)
			if !ok {
				t.Fatal("late 171-byte authoritative update was not replayed")
			}
			if got, want := len(frames), 2; got != want {
				t.Fatalf("frame count = %d, want %d", got, want)
			}
			if !selectedAccountLarge05ResponseFrames(frames) || !session.selectedAccountRespondedLarge15 {
				t.Fatal("late authoritative update did not recover the large host-state response")
			}
			if session.eventIndex != len(conn.events) {
				t.Fatalf("event index moved backwards to %d", session.eventIndex)
			}
			if !bytes.Equal(frames[0].selectedAccountCapturedRequest, captured171) ||
				!bytes.Equal(frames[0].selectedAccountLiveRequest, live171) {
				t.Fatal("late host-state response lost captured/live request provenance")
			}
		})
	}
}

func TestCaptureReplayMapsCompact163AuthorityToNextMerged171HostStateBurst(t *testing.T) {
	request := func(kind uint32, body []byte) []byte {
		payload := make([]byte, 17+len(body)+4)
		copy(payload[:8], mustDecodeHexForTest(t, "0000f13407074131"))
		payload[8] = 0x01
		binary.BigEndian.PutUint32(payload[9:13], kind)
		binary.BigEndian.PutUint32(payload[13:17], uint32(len(body)))
		copy(payload[17:], body)
		return payload
	}
	response := func(kind uint32, body []byte) []byte {
		payload := make([]byte, 17+len(body))
		payload[0] = 0x01
		copy(payload[1:9], mustDecodeHexForTest(t, "0000f13407074131"))
		binary.BigEndian.PutUint32(payload[9:13], kind)
		binary.BigEndian.PutUint32(payload[13:17], uint32(len(body)))
		copy(payload[17:], body)
		return payload
	}

	captured171 := request(0x15, make([]byte, 171))
	live163 := request(0x15, make([]byte, 163))
	largeBody := make([]byte, 300)
	largeBody[0] = 0x80
	next25 := request(0x25, make([]byte, 8))
	conn := &capturedBAPConnection{events: []capturedBAPFrame{
		{direction: "server_to_client", frameKind: 1, id: 0x09, context: 5, payload: response(0x05, make([]byte, 4))},
		{direction: "client_to_server", frameKind: 1, id: 0x08, context: 6, payload: captured171},
		{direction: "server_to_client", frameKind: 1, id: 0x09, context: 7, payload: response(0x05, largeBody)},
		{direction: "server_to_client", frameKind: 1, id: 0x09, context: 8, payload: response(0x01, make([]byte, 5))},
		{direction: "client_to_server", frameKind: 1, id: 0x08, context: 7, payload: next25},
	}}
	session := &captureReplaySession{conn: conn, eventIndex: 1}

	frames, ok := session.replayCompactSelectedAccountHostStateFrames(live163)
	if !ok {
		t.Fatal("compact 163-byte authority was not mapped to the host-state burst")
	}
	if got, want := len(frames), 2; got != want {
		t.Fatalf("frame count = %d, want %d", got, want)
	}
	if !selectedAccountLarge05ResponseFrames(frames) || !session.selectedAccountRespondedLarge15 {
		t.Fatal("compact authority did not recover the large host-state response")
	}
	if got, want := session.eventIndex, 4; got != want {
		t.Fatalf("event index = %d, want %d", got, want)
	}
	if !bytes.Equal(frames[0].selectedAccountCapturedRequest, captured171) ||
		!bytes.Equal(frames[0].selectedAccountLiveRequest, live163) {
		t.Fatal("compact host-state response lost captured/live request provenance")
	}
}

func TestRewriteCaptureReplaySelectedAccountPayloadPreservesShort15SelectorInStateResponse(t *testing.T) {
	capturedRequest := mustDecodeHexForTest(t, "0000f1346a3287c201000000150000000a00000002c40003c4d1a8000e6730")
	liveRequest := mustDecodeHexForTest(t, "0000f1346a3287c201000000150000000a00000000c40003c4d1a8000e6730")
	payload := mustDecodeHexForTest(t, "010000f1346a3287c2000000120000000c00000002c40003c4d1a80000")

	got, rewritten := rewriteCaptureReplaySelectedAccountPayload(0x09, payload, capturedRequest, liveRequest, selectedAccountRewriteModeRequestSpans)
	if rewritten {
		t.Fatalf("selected-account 0x15 state response unexpectedly rewritten: %s", hex.EncodeToString(got))
	}
	if !bytes.Equal(got, payload) {
		t.Fatalf("selected-account 0x15 state response changed: got %s want %s", hex.EncodeToString(got), hex.EncodeToString(payload))
	}
	if !bytes.Contains(got, mustDecodeHexForTest(t, "00000002c40003c4")) {
		t.Fatalf("selected-account 0x15 state response lost captured selector: %s", hex.EncodeToString(got))
	}
	if bytes.Contains(got, mustDecodeHexForTest(t, "00000000c40003c4")) {
		t.Fatalf("selected-account 0x15 state response rewrote to live selector: %s", hex.EncodeToString(got))
	}
}

func TestRewriteCaptureReplaySelectedAccountPayloadPreservesResponseKindAndBodyHandle(t *testing.T) {
	capturedRequest := mustDecodeHexForTest(t, "0000f1346a3287c101000000250000000500000002a16400")
	liveRequest := mustDecodeHexForTest(t, "0000f1346a3287c201000000250000000500000000a16400")
	payload := mustDecodeHexForTest(t, "010000f1346a3287c1000000020000000500000002a16400")

	got, rewritten := rewriteCaptureReplaySelectedAccountPayload(0x09, payload, capturedRequest, liveRequest, selectedAccountRewriteModeRequestSpans)
	if !rewritten {
		t.Fatal("selected-account 0x25 response token was not rewritten")
	}
	if kind, ok := capturedSelectedAccountResponseKind(got); !ok || kind != 0x02 {
		t.Fatalf("selected-account response kind = %#x ok=%v in %s, want 0x02", kind, ok, hex.EncodeToString(got))
	}
	if !bytes.Contains(got, mustDecodeHexForTest(t, "0000000200000005")) {
		t.Fatalf("selected-account response envelope was not preserved: %s", hex.EncodeToString(got))
	}
	if bytes.Contains(got, mustDecodeHexForTest(t, "0000f1346a3287c1")) {
		t.Fatalf("selected-account response still contains captured service token: %s", hex.EncodeToString(got))
	}
	if !bytes.Contains(got, mustDecodeHexForTest(t, "0000f1346a3287c2")) {
		t.Fatalf("selected-account response missing live service token: %s", hex.EncodeToString(got))
	}
	if !bytes.Contains(got, mustDecodeHexForTest(t, "00000002a16400")) {
		t.Fatalf("selected-account response body handle was not preserved: %s", hex.EncodeToString(got))
	}
	if bytes.Contains(got, mustDecodeHexForTest(t, "00000000a16400")) {
		t.Fatalf("selected-account response body handle was rewritten to live request selector: %s", hex.EncodeToString(got))
	}
}

func TestAnnotateSelectedAccountReplayFrameKeepsMismatchedRequestProvenance(t *testing.T) {
	frame := capturedBAPFrame{
		direction: "server_to_client",
		frameKind: 1,
		id:        0x09,
		payload:   mustDecodeHexForTest(t, "010000f1346a30ca840000000500000006000000001580"),
	}
	capturedRequest := mustDecodeHexForTest(t, "0000f1346a30ca840100000023000000080000000300248df694270000")
	liveRequest := mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000051f00000000000000")

	got := annotateSelectedAccountReplayFrame(frame, 0x08, capturedRequest, liveRequest)
	if !bytes.Equal(got.selectedAccountCapturedRequest, capturedRequest) {
		t.Fatalf("captured request provenance = %s, want %s", hex.EncodeToString(got.selectedAccountCapturedRequest), hex.EncodeToString(capturedRequest))
	}
	if !bytes.Equal(got.selectedAccountLiveRequest, liveRequest) {
		t.Fatalf("live request provenance = %s, want %s", hex.EncodeToString(got.selectedAccountLiveRequest), hex.EncodeToString(liveRequest))
	}
	if _, rewritten := rewriteCaptureReplaySelectedAccountPayload(got.id, got.payload, got.selectedAccountCapturedRequest, got.selectedAccountLiveRequest, selectedAccountRewriteModeRequestSpans); rewritten {
		t.Fatal("mismatched selected-account request lengths should not trigger payload rewriting")
	}
}

func TestAnnotateSelectedAccountReplayFramePreservesExistingProvenance(t *testing.T) {
	frame := capturedBAPFrame{
		direction: "server_to_client",
		frameKind: 1,
		id:        0x09,
		payload:   mustDecodeHexForTest(t, "010000f1346a30ca840000000500000006000000001580"),
		selectedAccountCapturedRequest: mustDecodeHexForTest(t,
			"0000f1346a30ca8401000000060000000401020304",
		),
		selectedAccountLiveRequest: mustDecodeHexForTest(t,
			"0000f1346a30ca84010000000f000000010000000000",
		),
	}
	nextCapturedRequest := mustDecodeHexForTest(t, "0000f1346a30ca84010000002f00000004090a0b0c")
	nextLiveRequest := mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000000400000003")

	got := annotateSelectedAccountReplayFrame(frame, 0x08, nextCapturedRequest, nextLiveRequest)
	if gotKind := capturedSelectedAccountRequestKind(got.selectedAccountCapturedRequest); gotKind != 0x06 {
		t.Fatalf("captured request provenance kind = 0x%02x, want 0x06", gotKind)
	}
	if gotKind := capturedSelectedAccountRequestKind(got.selectedAccountLiveRequest); gotKind != 0x0f {
		t.Fatalf("live request provenance kind = 0x%02x, want 0x0f", gotKind)
	}
}

func TestCaptureReplaySelectedAccountBatchRepliesAfterLastRequest(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":3,"payload_hex":"0000f1346a30ca84010000001100000008000000000000000080000003","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":4,"payload_hex":"0000f1346a30ca8401000000250000051f00000000000000","frame_ts":1.001,"frame_order":11,"frame_offset":20}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":4,"payload_hex":"010000f1346a30ca84000000010000012ec00000","frame_ts":1.020,"frame_order":12,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":5,"payload_hex":"010000f1346a30ca840000000200000005a16400","frame_ts":1.021,"frame_order":13,"frame_offset":60}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":5,"payload_hex":"0000f1346a30ca84010000002300000008000000000000000080000003","frame_ts":2.000,"frame_order":20,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":201,"payload_hex":"010000f1346a30ca8400000005000000","frame_ts":2.020,"frame_order":21,"frame_offset":20}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0x08, 40, mustDecodeHexForTest(t, "0000f1346a30ca84010000001100000008000000000000000080000003"))
	if !ok {
		t.Fatal("first selected-account request should match")
	}
	if len(frames) != 0 {
		t.Fatalf("first selected-account request returned %d frames, want deferred", len(frames))
	}

	frames, ok = session.framesForClient(0x08, 41, mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000051f00000000000000"))
	if !ok {
		t.Fatal("last selected-account request should release the response burst")
	}
	assertCapturedIDs(t, frames, []uint16{0x09, 0x09})

	frames, ok = session.framesForClient(0x08, 42, mustDecodeHexForTest(t, "0000f1346a30ca84010000002300000008000000000000000080000003"))
	if !ok {
		t.Fatal("later selected-account request should remain reachable after the batch")
	}
	assertCapturedIDs(t, frames, []uint16{0x09})
}

func TestCaptureReplaySelectedAccountDropFirst25Status(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":4,"payload_hex":"0000f1346a30ca8401000000250000000100","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":4,"payload_hex":"010000f1346a30ca84000000010000000100","frame_ts":1.020,"frame_order":11,"frame_offset":20}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":5,"payload_hex":"010000f1346a30ca840000000500000003000000","frame_ts":1.021,"frame_order":12,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":6,"payload_hex":"010000f1346a30ca84000000020000000100","frame_ts":1.022,"frame_order":13,"frame_offset":60}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":5,"payload_hex":"0000f1346a30ca8401000000250000000100","frame_ts":2.000,"frame_order":20,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":7,"payload_hex":"010000f1346a30ca840000000500000003000000","frame_ts":2.020,"frame_order":21,"frame_offset":20}
`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{SelectedAccountDropFirst25Status: true})
	request := mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000000100")
	frames, ok := session.framesForClient(0x08, 40, request)
	if !ok {
		t.Fatal("first selected-account 0x25 should match")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x01, 0x02})

	frames, ok = session.framesForClient(0x08, 41, request)
	if !ok {
		t.Fatal("second selected-account 0x25 should match")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
}

func TestCaptureReplaySelectedAccountRequiresShapeMatch(t *testing.T) {
	if capturedSelectedAccountPayloadsMatch(
		mustDecodeHexForTest(t, "0000f1346a30ca84010000001100000008000000000000000080000003"),
		mustDecodeHexForTest(t, "0000f1346a30ca84010000001100000008000000000000000080000003"),
	) != true {
		t.Fatal("same selected-account shape should match")
	}
	if capturedSelectedAccountPayloadsMatch(
		mustDecodeHexForTest(t, "0000f1346a30ca840100000015000000ab00000000e7d4e8f5dfb0b5b2b8b2b0000000"),
		mustDecodeHexForTest(t, "0000f1346a30ca840100000015000000a300000000e7d3f5eedfb0b5b3b1b2b0"),
	) != true {
		t.Fatal("non-terminal selected-account shape should match across payload length changes")
	}
	if capturedSelectedAccountPayloadsMatch(
		mustDecodeHexForTest(t, "0000f1346a30ca11010000001100000008000000000000000080000003"),
		mustDecodeHexForTest(t, "0000f1346a30ca84010000001100000008000000000000000080000003"),
	) != true {
		t.Fatal("selected-account shape should match across service-token captures")
	}
	if capturedSelectedAccountPayloadsMatch(
		mustDecodeHexForTest(t, "0000f1346a30ca84010000001100000008000000000000000080000003"),
		mustDecodeHexForTest(t, "0000f1346a30ca84010000000e000000140000000000000000000000190000000000000000ca9e9751"),
	) != false {
		t.Fatal("different selected-account shape should not match")
	}
	if capturedSelectedAccountPayloadsMatch(
		mustDecodeHexForTest(t, "0000f1346a30ca84010000001100000008000000000000000080000003"),
		mustDecodeHexForTest(t, "0000f1346a30ca84010000002300000008000000000000000080000003"),
	) != false {
		t.Fatal("same-length selected-account requests with different selectors should not match")
	}
	if capturedSelectedAccountPayloadsMatch(
		mustDecodeHexForTest(t, "0000f1346a30ca11010000000e0000001400000000000000000000001400248d7586d4000003cfbb27"),
		mustDecodeHexForTest(t, "0000f1346a30ca11010000000e000000140000000000000000000000060000000000000000ca9e9751"),
	) != false {
		t.Fatal("same 0x0e selected-account selector with different tail fields should not match")
	}
	if capturedSelectedAccountPayloadsMatch(
		mustDecodeHexForTest(t, "0000f1346a30ca11010000000e0000001400000000000000000000001400248d7586d4000003cfbb27"),
		mustDecodeHexForTest(t, "0000f1346a30ca84010000000e0000001400000000000000000000001400248d7586d4000003cfbb27"),
	) != true {
		t.Fatal("0x0e selected-account requests should match across service-token changes")
	}
	if capturedSelectedAccountPayloadsMatch(
		mustDecodeHexForTest(t, "0000f1346a30ca110100000025000000100000000000000003111111112222222289abcdef"),
		mustDecodeHexForTest(t, "0000f1346a30ca840100000025000000100000000000000003111111112222222289abcdef"),
	) != true {
		t.Fatal("0x25 selected-account requests should match across service-token changes")
	}
	if capturedSelectedAccountPayloadsMatch(
		mustDecodeHexForTest(t, "0000f1346a30ca110100000025000000100000000000000003111111112222222289abcdef"),
		mustDecodeHexForTest(t, "0000f1346a30ca840100000025000000100000000100000003111111112222222289abcdef"),
	) != false {
		t.Fatal("0x25 selected-account requests with different body word0 should not match")
	}
	if capturedSelectedAccountPayloadsMatch(
		mustDecodeHexForTest(t, "0000f1346a30ca110100000025000000100000000000000003111111112222222289abcdef"),
		mustDecodeHexForTest(t, "0000f1346a30ca840100000025000000100000000000000004111111112222222289abcdef"),
	) != false {
		t.Fatal("0x25 selected-account requests with different body word1 should not match")
	}
	if capturedSelectedAccountPayloadsMatch(
		mustDecodeHexForTest(t, "0000f1346a30ca110100000025000000100000000000000003111111112222222289abcdef"),
		mustDecodeHexForTest(t, "0000f1346a30ca840100000025000000100000000000000003333333334444444489abcdef"),
	) != true {
		t.Fatal("0x25 selected-account requests should match across counter-like body word2/word3 drift")
	}
	if capturedSelectedAccountPayloadsMatch(
		mustDecodeHexForTest(t, "0000f1346a30ca11010000002500000014000000000000000311111111222222225555555589abcdef"),
		mustDecodeHexForTest(t, "0000f1346a30ca84010000002500000014000000000000000333333333444444446666666689abcdef"),
	) != false {
		t.Fatal("0x25 selected-account requests with different post-counter body bytes should not match")
	}
	if selectedAccountFallbackBurstPayloadsMatch(
		0x25,
		mustDecodeHexForTest(t, "0000f1346a30ca110100000025000000100000000000000003111111112222222289abcdef"),
		mustDecodeHexForTest(t, "0000f1346a30ca840100000025000000100000000100000003111111112222222289abcdef"),
		true,
		false,
	) != false {
		t.Fatal("0x25 selected-account fallback should not consume a response burst from another branch")
	}
	if selectedAccountFallbackBurstPayloadsMatch(
		0x06,
		mustDecodeHexForTest(t, "0000f1346a30ca11010000000600000010000000000031986286c0a00861024a0000000200"),
		mustDecodeHexForTest(t, "0000f1346a30ca84010000000600000010000000000031986286c0a00660257f0000000200"),
		true,
		false,
	) != true {
		t.Fatal("0x06 selected-account fallback should remain permissive unless strict burst matching is enabled")
	}
	if selectedAccountFallbackBurstPayloadsMatch(
		0x06,
		mustDecodeHexForTest(t, "0000f1346a30ca11010000000600000010000000000031986286c0a00861024a0000000200"),
		mustDecodeHexForTest(t, "0000f1346a30ca84010000000600000010000000000031986286c0a00660257f0000000200"),
		true,
		true,
	) != false {
		t.Fatal("strict 0x06 selected-account fallback should not consume a response burst from another branch")
	}
	if selectedAccountFallbackBurstPayloadsMatch(
		0x06,
		mustDecodeHexForTest(t, "0000f1346a30ca11010000000600000010000000000031986286c0a00861024a0000000200"),
		mustDecodeHexForTest(t, "0000f1346a30ca84010000000600000010000000000031986286c0a00861024a0000000200"),
		true,
		true,
	) != true {
		t.Fatal("strict 0x06 selected-account fallback should allow service-token-only drift")
	}
	if selectedAccountFallbackBurstPayloadsMatch(
		0x06,
		mustDecodeHexForTest(t, "0000f1346a30ca11010000000600000010000000000031986286c0a00861024a0000000200"),
		mustDecodeHexForTest(t, "0000f1346a30ca84010000000600000010000000000031986286c0a00861024a0000000380"),
		true,
		true,
	) != true {
		t.Fatal("strict 0x06 selected-account fallback should allow trailer-only drift")
	}
}

func TestCaptureReplayStrict06FallbackSkipsMismatchedNoResponseBranches(t *testing.T) {
	mismatchedResponding := selectedAccountRequestPayloadForTest(0x06, []byte("responding-mismatch"), []byte{0x00, 0x00, 0x00, 0x10})
	mismatchedNoResponse := selectedAccountRequestPayloadForTest(0x06, []byte("no-response-mismatch"), []byte{0x00, 0x00, 0x00, 0x20})
	liveNoResponse := selectedAccountRequestPayloadForTest(0x06, []byte("matching-no-response"), []byte{0x00, 0x00, 0x00, 0x30})
	liveResponding := selectedAccountRequestPayloadForTest(0x06, []byte("matching-response"), []byte{0x00, 0x00, 0x00, 0x40})
	response := selectedAccountResponsePayloadForTest(0x05, 45)

	replay := loadCaptureReplayForTest(t, strings.Join([]string{
		`{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}`,
		`{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":1,"payload_hex":"` + hex.EncodeToString(mismatchedResponding) + `","frame_ts":1.000,"frame_order":10,"frame_offset":0}`,
		`{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":10,"payload_hex":"` + hex.EncodeToString(response) + `","frame_ts":1.010,"frame_order":11,"frame_offset":20}`,
		`{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":2,"payload_hex":"` + hex.EncodeToString(mismatchedNoResponse) + `","frame_ts":2.000,"frame_order":20,"frame_offset":40}`,
		`{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":3,"payload_hex":"` + hex.EncodeToString(liveNoResponse) + `","frame_ts":3.000,"frame_order":30,"frame_offset":60}`,
		`{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":4,"payload_hex":"` + hex.EncodeToString(liveResponding) + `","frame_ts":4.000,"frame_order":40,"frame_offset":80}`,
		`{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":11,"payload_hex":"` + hex.EncodeToString(response) + `","frame_ts":4.010,"frame_order":41,"frame_offset":100}`,
	}, "\n")+"\n")

	session := replay.newSessionWithOptions(captureReplaySessionOptions{SelectedAccountStrict06ResponseBurstMatch: true})
	frames, ok := session.framesForClient(0x08, 30, liveNoResponse)
	if !ok {
		t.Fatal("matching no-response 0x06 should be consumed")
	}
	if len(frames) != 0 {
		t.Fatalf("matching no-response 0x06 returned %d frames, want none", len(frames))
	}

	frames, ok = session.framesForClient(0x08, 31, liveResponding)
	if !ok {
		t.Fatal("following matching response 0x06 should release captured response")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
}

func TestCaptureReplayStrict06FallbackConsumesCompatibleShortNoResponseBranch(t *testing.T) {
	capturedNoResponse := selectedAccountRequestPayloadForTest(
		0x06,
		mustDecodeHexForTest(t, "000000000031986286c0a00be1084a00"),
		[]byte{0x00, 0x00, 0x02, 0x00},
	)
	liveNoResponse := selectedAccountRequestPayloadForTest(
		0x06,
		mustDecodeHexForTest(t, "000000000031986286c0e009a2400000028420"),
		[]byte{0x00, 0x00, 0x00, 0xe0},
	)

	replay := loadCaptureReplayForTest(t, strings.Join([]string{
		`{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}`,
		`{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":1,"payload_hex":"` + hex.EncodeToString(capturedNoResponse) + `","frame_ts":1.000,"frame_order":10,"frame_offset":0}`,
	}, "\n")+"\n")

	session := replay.newSessionWithOptions(captureReplaySessionOptions{SelectedAccountStrict06ResponseBurstMatch: true})
	frames, ok := session.framesForClient(0x08, 30, liveNoResponse)
	if !ok {
		t.Fatal("compatible no-response 0x06 should be consumed")
	}
	if len(frames) != 0 {
		t.Fatalf("compatible no-response 0x06 returned %d frames, want none", len(frames))
	}
	if session.eventIndex != 1 {
		t.Fatalf("eventIndex=%d, want compatible no-response branch consumed", session.eventIndex)
	}
}

func TestSelectedAccount25PayloadsMatchLateDynamicSpans(t *testing.T) {
	body := make([]byte, 1311)
	for i := range body {
		body[i] = byte((i * 37) & 0xff)
	}
	liveBody := append([]byte(nil), body...)
	for _, span := range [][2]int{
		{8, 16},
		{526, 535},
		{562, 576},
		{981, 990},
		{1279, 1292},
		{1303, 1307},
		{1307, 1311},
	} {
		for i := span[0]; i < span[1]; i++ {
			liveBody[i] ^= 0xa5
		}
	}
	if !capturedSelectedAccountPayloadsMatch(
		selectedAccount25PayloadForTest(body),
		selectedAccount25PayloadForTest(liveBody),
	) {
		t.Fatal("0x25 selected-account requests should match across observed late dynamic spans")
	}

	stableBody := append([]byte(nil), liveBody...)
	stableBody[525] ^= 0x01
	if capturedSelectedAccountPayloadsMatch(
		selectedAccount25PayloadForTest(body),
		selectedAccount25PayloadForTest(stableBody),
	) {
		t.Fatal("0x25 selected-account requests should not match when adjacent stable bytes differ")
	}
}

func selectedAccount25PayloadForTest(body []byte) []byte {
	payload := make([]byte, 17+len(body)+4)
	copy(payload[:8], []byte{0x00, 0x00, 0xf1, 0x34, 0x6a, 0x30, 0xca, 0x84})
	payload[8] = 1
	binary.BigEndian.PutUint32(payload[9:13], 0x25)
	binary.BigEndian.PutUint32(payload[13:17], uint32(len(body)))
	copy(payload[17:], body)
	copy(payload[17+len(body):], []byte{0x89, 0xab, 0xcd, 0xef})
	return payload
}

func TestCaptureReplaySelectedAccountMissPromotesNextServerBurst(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":3,"payload_hex":"0000f1346a30ca84010000001100000008000000000000000080000003","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":4,"payload_hex":"010000f1346a30ca84000000010000012ec00000","frame_ts":1.020,"frame_order":11,"frame_offset":20}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":4,"payload_hex":"0000f1346a30ca84010000002300000008000000000000000080000003","frame_ts":2.000,"frame_order":20,"frame_offset":0}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":5,"payload_hex":"0000f1346a30ca8401000000240000000400000003800000fb","frame_ts":2.001,"frame_order":21,"frame_offset":20}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":201,"payload_hex":"010000f1346a30ca8400000005000000","frame_ts":2.020,"frame_order":22,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":202,"payload_hex":"010000f1346a30ca840000000b000000","frame_ts":2.021,"frame_order":23,"frame_offset":60}
`)

	session := replay.newSession()
	if frames, ok := session.framesForClient(0x08, 40, mustDecodeHexForTest(t, "0000f1346a30ca84010000001100000008000000000000000080000003")); !ok || len(frames) != 1 {
		t.Fatalf("initial selected-account match ok=%v frames=%d, want one response", ok, len(frames))
	}
	frames, ok := session.framesForClient(0x08, 41, mustDecodeHexForTest(t, "0000f1346a30ca84010000000c000000280000000000000003000000000000000000000000000000779af642cf3fe02f553ee680"))
	if !ok {
		t.Fatal("selected-account 0x0c miss should receive a synthetic status")
	}
	assertCapturedIDs(t, frames, []uint16{0x09})
	if kind, ok := capturedSelectedAccountResponseKind(frames[0].payload); !ok || kind != 0x05 {
		t.Fatalf("selected-account 0x0c synthetic response kind = %#x ok=%v, want 0x05", kind, ok)
	}

	frames, ok = session.framesForClient(0x08, 42, mustDecodeHexForTest(t, "0000f1346a30ca84010000000f000000010000000000"))
	if !ok {
		t.Fatal("selected-account 0x0f poll miss should be accepted")
	}
	if len(frames) != 0 {
		t.Fatalf("selected-account 0x0f poll miss produced %d frames, want deferred", len(frames))
	}
}

func TestCaptureReplaySelectedAccountProbeDeferMode(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":3,"payload_hex":"0000f1346a30ca84010000001100000008000000000000000080000003","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":4,"payload_hex":"010000f1346a30ca84000000010000012ec00000","frame_ts":1.020,"frame_order":11,"frame_offset":20}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":4,"payload_hex":"0000f1346a30ca8401000000250000051f00000000000000","frame_ts":2.000,"frame_order":20,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":5,"payload_hex":"010000f1346a30ca840000000500000006000000001580","frame_ts":2.010,"frame_order":21,"frame_offset":60}
`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountProbeMode: selectedAccountProbeModeDefer,
	})
	if frames, ok := session.framesForClient(0x08, 40, mustDecodeHexForTest(t, "0000f1346a30ca84010000001100000008000000000000000080000003")); !ok || len(frames) != 1 {
		t.Fatalf("initial selected-account match ok=%v frames=%d, want one response", ok, len(frames))
	}

	frames, ok := session.framesForClient(0x08, 41, mustDecodeHexForTest(t, "0000f1346a30ca84010000000c000000280000000000000003000000000000000000000000000000779af642cf3fe02f553ee680"))
	if !ok {
		t.Fatal("selected-account 0x0c probe should be accepted in defer mode")
	}
	if len(frames) != 0 {
		t.Fatalf("selected-account 0x0c defer produced %d frames, want none", len(frames))
	}

	frames, ok = session.framesForClient(0x08, 42, mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000051f00000000000000"))
	if !ok {
		t.Fatal("deferred 0x0c probe should not consume the future 0x25 exchange")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
}

func TestCaptureReplaySelectedAccountPostProbe25PromotionDisabledByDefault(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":3,"payload_hex":"0000f1346a30ca8401000000250000001000000000c04017a8000000001ffffdac","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":4,"payload_hex":"010000f1346a30ca84000000010000000100","frame_ts":1.010,"frame_order":11,"frame_offset":20}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":5,"payload_hex":"010000f1346a30ca84000000020000000100","frame_ts":1.011,"frame_order":12,"frame_offset":40}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":4,"payload_hex":"0000f1346a30ca8401000000160000000400000001","frame_ts":2.000,"frame_order":20,"frame_offset":60}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":5,"payload_hex":"0000f1346a30ca8401000000150000000400000001","frame_ts":2.001,"frame_order":21,"frame_offset":80}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":6,"payload_hex":"0000f1346a30ca84010000000f0000000400000001","frame_ts":2.002,"frame_order":22,"frame_offset":100}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":7,"payload_hex":"0000f1346a30ca8401000000250000001000000002c04017a81111111122222222","frame_ts":2.003,"frame_order":23,"frame_offset":120}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":10,"payload_hex":"010000f1346a30ca84000000050000000400000002","frame_ts":2.010,"frame_order":24,"frame_offset":140}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":11,"payload_hex":"010000f1346a30ca84000000010000000100","frame_ts":2.011,"frame_order":25,"frame_offset":160}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":12,"payload_hex":"010000f1346a30ca84000000020000000100","frame_ts":2.012,"frame_order":26,"frame_offset":180}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0x08, 40, mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000001000000000c04017a8000000001ffffdac"))
	if !ok {
		t.Fatal("first selected-account 0x25 should match")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x01, 0x02})

	frames, ok = session.framesForClient(0x08, 41, mustDecodeHexForTest(t, "0000f1346a30ca84010000000c000000280000000000000003000000000000000000000000000000779af642cf3fe02f553ee680"))
	if !ok {
		t.Fatal("selected-account 0x0c probe should be accepted")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	frames, ok = session.framesForClient(0x08, 42, mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000001000000000c04017a81111111122222222"))
	if !ok {
		t.Fatal("post-probe selected-account 0x25 miss should be deferred")
	}
	if len(frames) != 0 {
		t.Fatalf("post-probe selected-account 0x25 miss returned %d frames without diagnostic flag, want none", len(frames))
	}
	if session.eventIndex != 3 {
		t.Fatalf("post-probe selected-account 0x25 miss advanced eventIndex=%d, want 3", session.eventIndex)
	}
}

func TestCaptureReplaySelectedAccountPostProbe25Promotion(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":3,"payload_hex":"0000f1346a30ca8401000000250000001000000000c04017a8000000001ffffdac","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":4,"payload_hex":"010000f1346a30ca84000000010000000100","frame_ts":1.010,"frame_order":11,"frame_offset":20}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":5,"payload_hex":"010000f1346a30ca84000000020000000100","frame_ts":1.011,"frame_order":12,"frame_offset":40}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":4,"payload_hex":"0000f1346a30ca8401000000160000000400000001","frame_ts":2.000,"frame_order":20,"frame_offset":60}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":5,"payload_hex":"0000f1346a30ca8401000000150000000400000001","frame_ts":2.001,"frame_order":21,"frame_offset":80}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":6,"payload_hex":"0000f1346a30ca84010000000f0000000400000001","frame_ts":2.002,"frame_order":22,"frame_offset":100}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":7,"payload_hex":"0000f1346a30ca8401000000250000001000000002c04017a81111111122222222","frame_ts":2.003,"frame_order":23,"frame_offset":120}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":10,"payload_hex":"010000f1346a30ca84000000050000000400000002","frame_ts":2.010,"frame_order":24,"frame_offset":140}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":11,"payload_hex":"010000f1346a30ca84000000010000000100","frame_ts":2.011,"frame_order":25,"frame_offset":160}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":12,"payload_hex":"010000f1346a30ca84000000020000000100","frame_ts":2.012,"frame_order":26,"frame_offset":180}
`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountPromotePostProbe25: true,
	})
	frames, ok := session.framesForClient(0x08, 40, mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000001000000000c04017a8000000001ffffdac"))
	if !ok {
		t.Fatal("first selected-account 0x25 should match")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x01, 0x02})

	frames, ok = session.framesForClient(0x08, 41, mustDecodeHexForTest(t, "0000f1346a30ca84010000000c000000280000000000000003000000000000000000000000000000779af642cf3fe02f553ee680"))
	if !ok {
		t.Fatal("selected-account 0x0c probe should be accepted")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	frames, ok = session.framesForClient(0x08, 42, mustDecodeHexForTest(t, "0000f1346a30ca84010000000d00000001000000010000000300248d7586d40000"))
	if !ok {
		t.Fatal("selected-account 0x0d probe should be accepted")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	frames, ok = session.framesForClient(0x08, 43, mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000001000000000c04017a81111111122222222"))
	if !ok {
		t.Fatal("post-probe selected-account 0x25 should promote captured phase-2 burst")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05, 0x01, 0x02})
	if session.eventIndex != 10 {
		t.Fatalf("post-probe selected-account 0x25 eventIndex=%d, want 10", session.eventIndex)
	}
}

func TestCaptureReplaySelectedAccountPostProbe25PromotionAppendsContinuation(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":3,"payload_hex":"0000f1346a30ca8401000000250000001000000000c04017a8000000001ffffdac","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":4,"payload_hex":"010000f1346a30ca84000000010000000100","frame_ts":1.010,"frame_order":11,"frame_offset":20}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":5,"payload_hex":"010000f1346a30ca84000000020000000100","frame_ts":1.011,"frame_order":12,"frame_offset":40}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":4,"payload_hex":"0000f1346a30ca8401000000160000000400000001","frame_ts":2.000,"frame_order":20,"frame_offset":60}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":5,"payload_hex":"0000f1346a30ca8401000000150000000400000001","frame_ts":2.001,"frame_order":21,"frame_offset":80}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":6,"payload_hex":"0000f1346a30ca84010000000f0000000400000001","frame_ts":2.002,"frame_order":22,"frame_offset":100}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":7,"payload_hex":"0000f1346a30ca8401000000250000001000000002c04017a81111111122222222","frame_ts":2.003,"frame_order":23,"frame_offset":120}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":10,"payload_hex":"010000f1346a30ca84000000050000000400000002","frame_ts":2.010,"frame_order":24,"frame_offset":140}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":11,"payload_hex":"010000f1346a30ca84000000010000000100","frame_ts":2.011,"frame_order":25,"frame_offset":160}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":12,"payload_hex":"010000f1346a30ca84000000020000000100","frame_ts":2.012,"frame_order":26,"frame_offset":180}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":8,"payload_hex":"0000f1346a30ca8401000000150000000a00000002c40003c4d1a8ca1f0800","frame_ts":3.000,"frame_order":30,"frame_offset":200}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":13,"payload_hex":"010000f1346a30ca840000000b0000000180","frame_ts":3.010,"frame_order":31,"frame_offset":220}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":14,"payload_hex":"010000f1346a30ca84000000010000000100","frame_ts":3.011,"frame_order":32,"frame_offset":240}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":15,"payload_hex":"010000f1346a30ca84000000020000000100","frame_ts":3.012,"frame_order":33,"frame_offset":260}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":16,"payload_hex":"010000f1346a30ca840000001200000001ff","frame_ts":3.013,"frame_order":34,"frame_offset":280}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":9,"payload_hex":"0000f1346a30ca840100000030000000040000000280000000","frame_ts":4.000,"frame_order":40,"frame_offset":300}
`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountPromotePostProbe25:               true,
		SelectedAccount25CrossContinuationExchangeLimit: 1,
	})
	frames, ok := session.framesForClient(0x08, 40, mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000001000000000c04017a8000000001ffffdac"))
	if !ok {
		t.Fatal("first selected-account 0x25 should match")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x01, 0x02})

	frames, ok = session.framesForClient(0x08, 41, mustDecodeHexForTest(t, "0000f1346a30ca84010000000c000000280000000000000003000000000000000000000000000000779af642cf3fe02f553ee680"))
	if !ok {
		t.Fatal("selected-account 0x0c probe should be accepted")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	frames, ok = session.framesForClient(0x08, 42, mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000001000000000c04017a81111111122222222"))
	if !ok {
		t.Fatal("post-probe selected-account 0x25 should promote captured phase-2 burst")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05, 0x01, 0x02, 0x0b, 0x01, 0x02, 0x12})
	if session.eventIndex != 15 {
		t.Fatalf("post-probe selected-account 0x25 continuation eventIndex=%d, want 15", session.eventIndex)
	}
}

func TestCaptureReplaySelectedAccountPostProbe15Promotion(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":10,"payload_hex":"0000f1346a30ca8401000000240000000400000002","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":11,"payload_hex":"0000f1346a30ca8401000000130000000400000002","frame_ts":1.010,"frame_order":11,"frame_offset":20}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca8401000000150000000d00000002a83302393b8b00000030c40560","frame_ts":1.020,"frame_order":12,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":20,"payload_hex":"010000f1346a30ca840000000000000001aa","frame_ts":1.030,"frame_order":13,"frame_offset":60}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":21,"payload_hex":"010000f1346a30ca840000000b00000001bb","frame_ts":1.031,"frame_order":14,"frame_offset":80}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":22,"payload_hex":"010000f1346a30ca840000000100000001cc","frame_ts":1.032,"frame_order":15,"frame_offset":100}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":23,"payload_hex":"010000f1346a30ca840000000200000001dd","frame_ts":1.033,"frame_order":16,"frame_offset":120}
`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountPromotePostProbe15: true,
	})
	session.selectedAccountPromotedPostProbe25 = true

	frames, ok := session.framesForClient(0x08, 40, mustDecodeHexForTest(t, "0000f1346a30ca8401000000150000000d00000000a83302393b8b00000030c40560"))
	if !ok {
		t.Fatal("post-probe selected-account 0x15 should promote captured branch")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x00, 0x0b, 0x01, 0x02})
	if session.eventIndex != 7 {
		t.Fatalf("post-probe selected-account 0x15 eventIndex=%d, want 7", session.eventIndex)
	}
}

func TestCaptureReplaySelectedAccountEarlyPollDoesNotSeekToFuturePoll(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":3,"payload_hex":"0000f1346a30ca84010000000300000008000000000000000080000003","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":0,"payload_hex":"010000f1346a30ca84000000040000000400000000","frame_ts":1.010,"frame_order":11,"frame_offset":20}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":4,"payload_hex":"0000f1346a30ca84010000001500000008000000000000000080000003","frame_ts":2.000,"frame_order":20,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":10,"payload_hex":"010000f1346a30ca840000000b0000069380000003000000","frame_ts":2.010,"frame_order":21,"frame_offset":60}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":5,"payload_hex":"0000f1346a30ca8401000000240000000400000003800000fb","frame_ts":3.000,"frame_order":30,"frame_offset":80}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":11,"payload_hex":"010000f1346a30ca840000000500000006000000001580","frame_ts":3.010,"frame_order":31,"frame_offset":100}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":6,"payload_hex":"0000f1346a30ca84010000000f000000010000000300","frame_ts":4.000,"frame_order":40,"frame_offset":120}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":12,"payload_hex":"010000f1346a30ca840000000500000006000000005980","frame_ts":4.010,"frame_order":41,"frame_offset":140}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0x08, 40, mustDecodeHexForTest(t, "0000f1346a30ca84010000000300000008000000000000000080000003"))
	if !ok {
		t.Fatal("initial selected-account request should match")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x04})
	if session.eventIndex != 2 {
		t.Fatalf("initial selected-account eventIndex=%d, want 2", session.eventIndex)
	}

	frames, ok = session.framesForClient(0x08, 41, mustDecodeHexForTest(t, "0000f1346a30ca84010000000f000000010000000300"))
	if !ok {
		t.Fatal("early selected-account 0x0f poll should be accepted")
	}
	if len(frames) != 0 {
		t.Fatalf("early selected-account 0x0f returned %d frames, want deferred", len(frames))
	}
	if session.eventIndex != 2 {
		t.Fatalf("early selected-account 0x0f advanced eventIndex=%d, want 2", session.eventIndex)
	}

	frames, ok = session.framesForClient(0x08, 42, mustDecodeHexForTest(t, "0000f1346a30ca84010000001500000008000000000000000080000003"))
	if !ok {
		t.Fatal("post-poll selected-account 0x15 should still match the pending captured request")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x0b})
}

func TestCaptureReplaySelectedAccountCurrentPollUsesCapturedResponse(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":3,"payload_hex":"0000f1346a30ca84010000000300000008000000000000000080000003","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":0,"payload_hex":"010000f1346a30ca84000000040000000400000000","frame_ts":1.010,"frame_order":11,"frame_offset":20}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":4,"payload_hex":"0000f1346a30ca84010000000f000000010000000000","frame_ts":2.000,"frame_order":20,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":10,"payload_hex":"010000f1346a30ca84000000050000000411223344","frame_ts":2.010,"frame_order":21,"frame_offset":60}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0x08, 40, mustDecodeHexForTest(t, "0000f1346a30ca84010000000300000008000000000000000080000003"))
	if !ok {
		t.Fatal("initial selected-account request should match")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x04})
	if session.eventIndex != 2 {
		t.Fatalf("initial selected-account eventIndex=%d, want 2", session.eventIndex)
	}

	frames, ok = session.framesForClient(0x08, 41, mustDecodeHexForTest(t, "0000f1346a30ca84010000000f000000010000000000"))
	if !ok {
		t.Fatal("current selected-account 0x0f poll should use captured response")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	if got := hex.EncodeToString(frames[0].payload); got != "010000f1346a30ca84000000050000000411223344" {
		t.Fatalf("current selected-account 0x0f response = %s, want captured response", got)
	}
}

func TestCaptureReplaySelectedAccountContinuityPollPost15SynthesizesEarlyPollStatus(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":3,"payload_hex":"0000f1346a30ca84010000000300000008000000000000000080000003","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":0,"payload_hex":"010000f1346a30ca84000000040000000400000000","frame_ts":1.010,"frame_order":11,"frame_offset":20}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":4,"payload_hex":"0000f1346a30ca84010000001500000008000000000000000080000003","frame_ts":2.000,"frame_order":20,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":10,"payload_hex":"010000f1346a30ca840000000b0000069380000003000000","frame_ts":2.010,"frame_order":21,"frame_offset":60}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":5,"payload_hex":"0000f1346a30ca8401000000240000000400000003800000fb","frame_ts":3.000,"frame_order":30,"frame_offset":80}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":11,"payload_hex":"010000f1346a30ca840000000500000006000000001580","frame_ts":3.010,"frame_order":31,"frame_offset":100}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":6,"payload_hex":"0000f1346a30ca84010000000f000000010000000300","frame_ts":4.000,"frame_order":40,"frame_offset":120}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":12,"payload_hex":"010000f1346a30ca840000000500000006000000005980","frame_ts":4.010,"frame_order":41,"frame_offset":140}
`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountTerminalMode: selectedAccountTerminalModeContinuityPollPost15,
	})
	frames, ok := session.framesForClient(0x08, 40, mustDecodeHexForTest(t, "0000f1346a30ca84010000000300000008000000000000000080000003"))
	if !ok {
		t.Fatal("initial selected-account request should match")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x04})
	if session.eventIndex != 2 {
		t.Fatalf("initial selected-account eventIndex=%d, want 2", session.eventIndex)
	}

	frames, ok = session.framesForClient(0x08, 41, mustDecodeHexForTest(t, "0000f1346a30ca84010000000f000000010000000300"))
	if !ok {
		t.Fatal("early selected-account 0x0f poll should receive a synthetic status")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	if len(frames[0].payload) != 23 {
		t.Fatalf("early selected-account 0x0f response len=%d, want minimal status", len(frames[0].payload))
	}
	if session.eventIndex != 2 {
		t.Fatalf("early selected-account 0x0f advanced eventIndex=%d, want 2", session.eventIndex)
	}

	frames, ok = session.framesForClient(0x08, 42, mustDecodeHexForTest(t, "0000f1346a30ca84010000001500000008000000000000000080000003"))
	if !ok {
		t.Fatal("post-poll selected-account 0x15 should still match the pending captured request")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x0b})
}

func TestCaptureReplaySelectedAccountPollReleasesCompactShort15State(t *testing.T) {
	first25 := selectedAccountRequestPayloadForTest(0x25, bytes.Repeat([]byte{0xa5}, 16), []byte{0x01, 0x1c, 0x9d, 0xc5})
	large15 := selectedAccountRequestPayloadForTest(0x15, bytes.Repeat([]byte{0xb6}, 13), []byte{0x30, 0xc4, 0x05, 0x60})
	noResponse12 := selectedAccountRequestPayloadForTest(0x12, bytes.Repeat([]byte{0xc7}, 57), []byte{0xd6, 0xcc, 0xcd, 0x00})
	noResponse06 := selectedAccountRequestPayloadForTest(0x06, bytes.Repeat([]byte{0xd8}, 19), []byte{0x00, 0x00, 0x00, 0xe0})
	compact15 := selectedAccountRequestPayloadForTest(0x15, []byte{0x00, 0x00}, []byte{0x00, 0x00, 0xa1, 0x60})
	livePoll := selectedAccountRequestPayloadForTest(0x0f, []byte{0x00}, []byte{0x00, 0x00, 0x00, 0x00})

	replay := loadCaptureReplayForTest(t, strings.Join([]string{
		`{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}`,
		`{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":3,"payload_hex":"` + hex.EncodeToString(first25) + `","frame_ts":1.000,"frame_order":10,"frame_offset":0}`,
		`{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":4,"payload_hex":"` + hex.EncodeToString(selectedAccountResponsePayloadForTest(0x01, 1)) + `","frame_ts":1.010,"frame_order":11,"frame_offset":20}`,
		`{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":5,"payload_hex":"` + hex.EncodeToString(selectedAccountResponsePayloadForTest(0x02, 1)) + `","frame_ts":1.011,"frame_order":12,"frame_offset":40}`,
		`{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":4,"payload_hex":"` + hex.EncodeToString(large15) + `","frame_ts":2.000,"frame_order":20,"frame_offset":60}`,
		`{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":6,"payload_hex":"` + hex.EncodeToString(selectedAccountResponsePayloadForTest(0x05, 300)) + `","frame_ts":2.010,"frame_order":21,"frame_offset":80}`,
		`{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":5,"payload_hex":"` + hex.EncodeToString(noResponse12) + `","frame_ts":3.000,"frame_order":30,"frame_offset":100}`,
		`{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":6,"payload_hex":"` + hex.EncodeToString(noResponse06) + `","frame_ts":3.100,"frame_order":31,"frame_offset":120}`,
		`{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":7,"payload_hex":"` + hex.EncodeToString(compact15) + `","frame_ts":3.200,"frame_order":32,"frame_offset":140}`,
		`{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":7,"payload_hex":"010000f1346a30ca840000000500000006000000001580","frame_ts":3.210,"frame_order":33,"frame_offset":160}`,
	}, "\n"))

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountAllowPost25Poll:      true,
		SelectedAccountPost25PollStatusOnly: true,
		SelectedAccountTerminalMode:         selectedAccountTerminalModeMinimalPollPost15State,
	})

	frames, ok := session.framesForClient(0x08, 40, first25)
	if !ok {
		t.Fatal("initial selected-account 0x25 should match")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x01, 0x02})

	frames, ok = session.framesForClient(0x08, 41, large15)
	if !ok {
		t.Fatal("large selected-account 0x15 should match")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	if frames, ok = session.framesForClient(0x08, 42, noResponse12); !ok || len(frames) != 0 {
		t.Fatalf("no-response 0x12 ok=%v frames=%d, want accepted without response", ok, len(frames))
	}
	if frames, ok = session.framesForClient(0x08, 43, noResponse06); !ok || len(frames) != 0 {
		t.Fatalf("no-response 0x06 ok=%v frames=%d, want accepted without response", ok, len(frames))
	}

	frames, ok = session.framesForClient(0x08, 44, livePoll)
	if !ok {
		t.Fatal("live poll should release captured compact 0x15 state")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	if got := hex.EncodeToString(frames[0].payload); got != "010000f1346a30ca840000000500000006000000001580" {
		t.Fatalf("compact poll response = %s, want compact state", got)
	}
	if session.eventIndex != len(session.conn.events) {
		t.Fatalf("eventIndex=%d, want compact branch consumed through %d", session.eventIndex, len(session.conn.events))
	}
}

func TestCaptureReplaySelectedAccountLatePost25Small06UsesMinimalStatus(t *testing.T) {
	first25 := selectedAccountRequestPayloadForTest(0x25, bytes.Repeat([]byte{0xa5}, 16), []byte{0x01, 0x1c, 0x9d, 0xc5})
	large15 := selectedAccountRequestPayloadForTest(0x15, bytes.Repeat([]byte{0xb6}, 13), []byte{0x30, 0xc4, 0x05, 0x60})
	liveLate06 := selectedAccountRequestPayloadForTest(0x06, bytes.Repeat([]byte{0xc7}, 43), []byte{0x00, 0x00, 0x00, 0x20})

	replay := loadCaptureReplayForTest(t, strings.Join([]string{
		`{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}`,
		`{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":3,"payload_hex":"` + hex.EncodeToString(first25) + `","frame_ts":1.000,"frame_order":10,"frame_offset":0}`,
		`{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":4,"payload_hex":"` + hex.EncodeToString(selectedAccountResponsePayloadForTest(0x05, 6)) + `","frame_ts":1.010,"frame_order":11,"frame_offset":20}`,
		`{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":4,"payload_hex":"` + hex.EncodeToString(large15) + `","frame_ts":2.000,"frame_order":20,"frame_offset":60}`,
		`{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":6,"payload_hex":"` + hex.EncodeToString(selectedAccountResponsePayloadForTest(0x05, 300)) + `","frame_ts":2.010,"frame_order":21,"frame_offset":80}`,
	}, "\n"))

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountAllowPost25Poll:      true,
		SelectedAccountPost25PollStatusOnly: true,
		SelectedAccountTerminalMode:         selectedAccountTerminalModeMinimalPollPost15State,
	})

	frames, ok := session.framesForClient(0x08, 40, first25)
	if !ok {
		t.Fatal("initial selected-account 0x25 should match")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	frames, ok = session.framesForClient(0x08, 41, large15)
	if !ok {
		t.Fatal("large selected-account 0x15 should match")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	frames, ok = session.framesForClient(0x08, 42, liveLate06)
	if !ok {
		t.Fatal("late selected-account 0x06 should receive a synthetic status")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	if len(frames[0].payload) != 23 {
		t.Fatalf("late selected-account 0x06 response len=%d, want minimal status", len(frames[0].payload))
	}
}

func TestCaptureReplaySelectedAccountLatePost25Small06DefersToCompatibleFutureCapture(t *testing.T) {
	first25 := selectedAccountRequestPayloadForTest(0x25, bytes.Repeat([]byte{0xa5}, 16), []byte{0x01, 0x1c, 0x9d, 0xc5})
	large15 := selectedAccountRequestPayloadForTest(0x15, bytes.Repeat([]byte{0xb6}, 13), []byte{0x30, 0xc4, 0x05, 0x60})
	captured06 := selectedAccountRequestPayloadForTest(0x06, bytes.Repeat([]byte{0xc7}, 43), []byte{0x00, 0x00, 0x00, 0x20})

	replay := loadCaptureReplayForTest(t, strings.Join([]string{
		`{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}`,
		`{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":3,"payload_hex":"` + hex.EncodeToString(first25) + `","frame_ts":1.000,"frame_order":10,"frame_offset":0}`,
		`{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":4,"payload_hex":"` + hex.EncodeToString(selectedAccountResponsePayloadForTest(0x05, 6)) + `","frame_ts":1.010,"frame_order":11,"frame_offset":20}`,
		`{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":4,"payload_hex":"` + hex.EncodeToString(large15) + `","frame_ts":2.000,"frame_order":20,"frame_offset":60}`,
		`{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":6,"payload_hex":"` + hex.EncodeToString(selectedAccountResponsePayloadForTest(0x05, 300)) + `","frame_ts":2.010,"frame_order":21,"frame_offset":80}`,
		`{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":5,"payload_hex":"` + hex.EncodeToString(captured06) + `","frame_ts":3.000,"frame_order":30,"frame_offset":100}`,
		`{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":7,"payload_hex":"` + hex.EncodeToString(selectedAccountResponsePayloadForTest(0x0b, 32)) + `","frame_ts":3.010,"frame_order":31,"frame_offset":120}`,
	}, "\n"))

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountAllowPost25Poll:      true,
		SelectedAccountPost25PollStatusOnly: true,
		SelectedAccountTerminalMode:         selectedAccountTerminalModeMinimalPollPost15State,
	})

	if _, ok := session.framesForClient(0x08, 40, first25); !ok {
		t.Fatal("initial selected-account 0x25 should match")
	}
	if _, ok := session.framesForClient(0x08, 41, large15); !ok {
		t.Fatal("large selected-account 0x15 should match")
	}

	frames, ok := session.framesForClient(0x08, 42, captured06)
	if !ok {
		t.Fatal("compatible selected-account 0x06 should use captured response")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x0b})
}

func TestCaptureReplaySelectedAccountLatePost25Small06WaitsForLarge15Response(t *testing.T) {
	first25 := selectedAccountRequestPayloadForTest(0x25, bytes.Repeat([]byte{0xa5}, 16), []byte{0x01, 0x1c, 0x9d, 0xc5})
	liveLate06 := selectedAccountRequestPayloadForTest(0x06, bytes.Repeat([]byte{0xc7}, 43), []byte{0x00, 0x00, 0x00, 0x20})

	replay := loadCaptureReplayForTest(t, strings.Join([]string{
		`{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}`,
		`{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":3,"payload_hex":"` + hex.EncodeToString(first25) + `","frame_ts":1.000,"frame_order":10,"frame_offset":0}`,
		`{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":4,"payload_hex":"` + hex.EncodeToString(selectedAccountResponsePayloadForTest(0x05, 6)) + `","frame_ts":1.010,"frame_order":11,"frame_offset":20}`,
	}, "\n"))

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountAllowPost25Poll:      true,
		SelectedAccountPost25PollStatusOnly: true,
		SelectedAccountTerminalMode:         selectedAccountTerminalModeMinimalPollPost15State,
	})

	if _, ok := session.framesForClient(0x08, 40, first25); !ok {
		t.Fatal("initial selected-account 0x25 should match")
	}
	frames, ok := session.framesForClient(0x08, 41, liveLate06)
	if !ok {
		t.Fatal("pre-large-0x15 selected-account 0x06 should be accepted by the replay path")
	}
	if len(frames) != 0 {
		t.Fatalf("late selected-account 0x06 should not synthesize before large 0x15 response: kinds=%v", capturedSelectedAccountKinds(frames))
	}
}

func TestCaptureReplaySelectedAccountShort15MismatchUsesMinimalStatus(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":14,"payload_hex":"0000f1346a30ca1101000000150000000200000000a1a0","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":17,"payload_hex":"010000f1346a30ca110000000b0000069380000003000000","frame_ts":1.010,"frame_order":11,"frame_offset":20}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0x08, 40, mustDecodeHexForTest(t, "0000f1346a30ca1101000000150000000300000000ee0000"))
	if !ok {
		t.Fatal("unmatched short selected-account 0x15 should receive a synthetic status")
	}
	assertCapturedIDs(t, frames, []uint16{0x09})
	if kind, ok := capturedSelectedAccountResponseKind(frames[0].payload); !ok || kind != 0x05 {
		t.Fatalf("unmatched short 0x15 response kind = %#x ok=%v, want 0x05", kind, ok)
	}
	if len(frames[0].payload) != 23 {
		t.Fatalf("unmatched short 0x15 response len = %d, want minimal status", len(frames[0].payload))
	}

	frames, ok = session.framesForClient(0x08, 41, mustDecodeHexForTest(t, "0000f1346a30ca1101000000150000000200000000a1a0"))
	if !ok {
		t.Fatal("exact short selected-account 0x15 should still match capture")
	}
	assertCapturedIDs(t, frames, []uint16{0x09})
	if kind, ok := capturedSelectedAccountResponseKind(frames[0].payload); !ok || kind != 0x0b {
		t.Fatalf("exact short 0x15 response kind = %#x ok=%v, want captured 0x0b", kind, ok)
	}
}

func TestCaptureReplaySelectedAccountShort15PromotesPost25LargeContinuation(t *testing.T) {
	large15Response := hex.EncodeToString(selectedAccountResponsePayloadForTest(0x05, 257))
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca8401000000250000000400000003","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":13,"payload_hex":"010000f1346a30ca84000000050000000411223344","frame_ts":1.010,"frame_order":11,"frame_offset":20}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":14,"payload_hex":"0000f1346a30ca84010000000f000000010000000000","frame_ts":1.020,"frame_order":12,"frame_offset":40}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":15,"payload_hex":"0000f1346a30ca84010000001100000008000000000000000580000003","frame_ts":1.030,"frame_order":13,"frame_offset":60}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":16,"payload_hex":"0000f1346a30ca8401000000150000001600000000b0660472771600000061880102393b8afffffffea120","frame_ts":1.040,"frame_order":14,"frame_offset":80}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":17,"payload_hex":"`+large15Response+`","frame_ts":1.050,"frame_order":15,"frame_offset":100}
`)
	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountAllowPost25Poll:      true,
		SelectedAccountPost25PollStatusOnly: true,
		SelectedAccountTerminalMode:         selectedAccountTerminalModeMinimalPollPost15State,
	})
	branch25Payload := mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000000400000003")
	pollPayload := mustDecodeHexForTest(t, "0000f1346a30ca84010000000f000000010000000000")
	short15Payload := mustDecodeHexForTest(t, "0000f1346a30ca8401000000150000000300000000ee0000")

	frames, ok := session.framesForClient(0x08, 99, branch25Payload)
	if !ok {
		t.Fatal("initial selected-account 0x25 should be handled")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	frames, ok = session.framesForClient(0x08, 100, pollPayload)
	if !ok {
		t.Fatal("post-0x25 poll should consume captured no-response poll")
	}
	if len(frames) != 0 {
		t.Fatalf("post-0x25 poll returned %d frames, want no response", len(frames))
	}

	frames, ok = session.framesForClient(0x08, 101, pollPayload)
	if !ok {
		t.Fatal("extra poll should preserve the pending large 0x15 branch")
	}
	if len(frames) != 0 {
		t.Fatalf("extra poll stole %d frames from pending large 0x15 branch", len(frames))
	}

	frames, ok = session.framesForClient(0x08, 102, short15Payload)
	if !ok {
		t.Fatal("short 0x15 should promote pending large continuation")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	if len(frames[0].payload) != len(mustDecodeHexForTest(t, large15Response)) {
		t.Fatalf("promoted response len = %d, want captured large len %d", len(frames[0].payload), len(mustDecodeHexForTest(t, large15Response)))
	}
}

func TestCaptureReplaySelectedAccountShort15CanConsumeNoResponse11(t *testing.T) {
	large15Response := hex.EncodeToString(selectedAccountResponsePayloadForTest(0x05, 257))
	large15Payload := "0000f1346a30ca8401000000150000001600000000b0660472771600000061880102393b8afffffffea120"
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca8401000000250000000400000003","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":13,"payload_hex":"010000f1346a30ca84000000050000000411223344","frame_ts":1.010,"frame_order":11,"frame_offset":20}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":14,"payload_hex":"0000f1346a30ca84010000001100000008000000000000000580000003","frame_ts":1.020,"frame_order":12,"frame_offset":40}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":15,"payload_hex":"`+large15Payload+`","frame_ts":1.030,"frame_order":13,"frame_offset":60}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":16,"payload_hex":"`+large15Response+`","frame_ts":1.040,"frame_order":14,"frame_offset":80}
`)
	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountAllowPost25Poll: true,
		SelectedAccountAllow15As11:     true,
		SelectedAccountTerminalMode:    selectedAccountTerminalModeMinimalPollPost15State,
	})
	branch25Payload := mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000000400000003")
	short15Payload := mustDecodeHexForTest(t, "0000f1346a30ca8401000000150000000200000000a1a0")

	frames, ok := session.framesForClient(0x08, 99, branch25Payload)
	if !ok {
		t.Fatal("initial selected-account 0x25 should be handled")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	frames, ok = session.framesForClient(0x08, 100, short15Payload)
	if !ok {
		t.Fatal("short 0x15 should consume captured no-response 0x11")
	}
	if len(frames) != 0 {
		t.Fatalf("short 0x15 consumed no-response 0x11 but returned %d frames, want none", len(frames))
	}

	frames, ok = session.framesForClient(0x08, 101, mustDecodeHexForTest(t, large15Payload))
	if !ok {
		t.Fatal("captured large 0x15 should remain available after 0x11 promotion")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	if len(frames[0].payload) != len(mustDecodeHexForTest(t, large15Response)) {
		t.Fatalf("large 0x15 response len = %d, want %d", len(frames[0].payload), len(mustDecodeHexForTest(t, large15Response)))
	}
}

func TestCaptureReplaySelectedAccount15ResponseBurstRequiresExactPayload(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":14,"payload_hex":"0000f1346a30ca8401000000150000000d00000000a83302393b8b00000030c40560","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":17,"payload_hex":"010000f1346a30ca840000000b0000069e00000003000000","frame_ts":1.010,"frame_order":11,"frame_offset":20}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0x08, 40, mustDecodeHexForTest(t, "0000f1346a30ca8401000000150000000a00000000c40003c4d1a8c72f2800"))
	if !ok {
		t.Fatal("mismatched selected-account 0x15 should be handled as deferred")
	}
	if len(frames) != 0 {
		t.Fatalf("mismatched selected-account 0x15 returned %d frames, want no captured response", len(frames))
	}
	if session.eventIndex != 0 {
		t.Fatalf("mismatched selected-account 0x15 advanced eventIndex=%d, want 0", session.eventIndex)
	}

	frames, ok = session.framesForClient(0x08, 41, mustDecodeHexForTest(t, "0000f1346a30ca8401000000150000000d00000000a83302393b8b00000030c40560"))
	if !ok {
		t.Fatal("exact selected-account 0x15 should still match capture")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x0b})
}

func TestCaptureReplaySelectedAccount15ResponseBurstAllowsBranchSelectorDifference(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":14,"payload_hex":"0000f1346a30ca8401000000150000000a00000001c40003c4d1a8c7277800","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":17,"payload_hex":"010000f1346a30ca840000000b0000000400000003","frame_ts":1.010,"frame_order":11,"frame_offset":20}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0x08, 40, mustDecodeHexForTest(t, "0000f1346a30ca8401000000150000000a00000000c40003c4d1a8c7277800"))
	if !ok {
		t.Fatal("selector-only selected-account 0x15 mismatch should match capture")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x0b})
}

func TestSelectedAccount15ResponseBurstAllowsActivityHostRuntimeSpans(t *testing.T) {
	capturedBody := make([]byte, 171)
	for i := range capturedBody {
		capturedBody[i] = byte(i)
	}
	clear(capturedBody[:4])
	liveBody := append([]byte(nil), capturedBody...)
	for _, span := range [][2]int{
		{5, 8},
		{10, 13},
		{18, 24},
		{40, 55},
		{133, 142},
		{149, 158},
		{165, 171},
	} {
		for i := span[0]; i < span[1]; i++ {
			liveBody[i] ^= 0xff
		}
	}
	captured := selectedAccountRequestPayloadForTest(0x15, capturedBody, []byte{0xa8, 0x00, 0x00, 0x00})
	live := selectedAccountRequestPayloadForTest(0x15, liveBody, []byte{0xca, 0x00, 0x00, 0x00})
	if !capturedSelectedAccount15ResponseBurstPayloadsMatch(captured, live) {
		t.Fatal("activity-host runtime spans should not block the captured kind-0x15 response burst")
	}

	live[17+100] ^= 0xff
	if capturedSelectedAccount15ResponseBurstPayloadsMatch(captured, live) {
		t.Fatal("an invariant activity-host byte mismatch should reject the captured kind-0x15 response burst")
	}
}

func TestCaptureReplaySelectedAccountTailMismatchDefersInsteadOfPromotingCapturedTail(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":3,"payload_hex":"0000f1346a30ca84010000001100000008000000000000000080000003","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":4,"payload_hex":"010000f1346a30ca84000000010000012ec00000","frame_ts":1.020,"frame_order":11,"frame_offset":20}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":4,"payload_hex":"0000f1346a30ca84010000002300000008000000000000000080000003","frame_ts":2.000,"frame_order":20,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":201,"payload_hex":"010000f1346a30ca8400000005000000","frame_ts":2.020,"frame_order":21,"frame_offset":20}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":5,"payload_hex":"0000f1346a30ca8401000000240000000400000003800000fb","frame_ts":2.030,"frame_order":22,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":202,"payload_hex":"010000f1346a30ca840000000b000000","frame_ts":2.040,"frame_order":23,"frame_offset":60}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":6,"payload_hex":"0000f1346a30ca8401000000250000051f00000000000000","frame_ts":2.050,"frame_order":24,"frame_offset":80}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":203,"payload_hex":"010000f1346a30ca8400000002000000","frame_ts":2.060,"frame_order":25,"frame_offset":100}
`)

	session := replay.newSession()
	if frames, ok := session.framesForClient(0x08, 40, mustDecodeHexForTest(t, "0000f1346a30ca84010000001100000008000000000000000080000003")); !ok || len(frames) != 1 {
		t.Fatalf("initial selected-account match ok=%v frames=%d, want one response", ok, len(frames))
	}
	frames, ok := session.framesForClient(0x08, 41, mustDecodeHexForTest(t, "0000f1346a30ca84010000000e0000001400000000000000000000001a0000000000000000ca9e9751"))
	if !ok {
		t.Fatal("terminal selected-account mismatch should be handled as deferred")
	}
	if len(frames) != 0 {
		t.Fatalf("terminal selected-account mismatch returned %d frames, want deferred", len(frames))
	}

	frames, ok = session.framesForClient(0x08, 42, mustDecodeHexForTest(t, "0000f1346a30ca8401000000150000000f00000000ee01400811c9dc57fffffff5200900"))
	if !ok {
		t.Fatal("post-deferred-terminal selected-account 0x15 should be handled")
	}
	if len(frames) != 0 {
		t.Fatalf("post-deferred-terminal 0x15 returned %d frames, want deferred/no response", len(frames))
	}
}

func TestCaptureReplaySelectedAccountDrainContinuationBeforeTerminal(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":70,"payload_hex":"0000f1346a30ca8401000000060000000400000000","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":90,"payload_hex":"010000f1346a30ca840000000500000006000000001580","frame_ts":1.010,"frame_order":11,"frame_offset":20}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":71,"payload_hex":"0000f1346a30ca8401000000060000000400000001","frame_ts":1.020,"frame_order":12,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":91,"payload_hex":"010000f1346a30ca840000000b0000000400000003","frame_ts":1.030,"frame_order":13,"frame_offset":60}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":72,"payload_hex":"0000f1346a30ca84010000000e00000014000000000000000000000800248d7586d40000141c102a","frame_ts":1.040,"frame_order":14,"frame_offset":80}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":92,"payload_hex":"010000f1346a30ca840000001700000005a164000000","frame_ts":1.050,"frame_order":15,"frame_offset":100}
`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountTerminalMode: selectedAccountTerminalModeMinimalPollPost15StateDrain,
	})
	frames, ok := session.framesForClient(0x08, 40, mustDecodeHexForTest(t, "0000f1346a30ca84010000000e0000001400000000000000000000030000000000000000ca9e9751"))
	if !ok {
		t.Fatal("early selected-account terminal should drain skipped continuation")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05, 0x0b, 0x05})
	assertCapturedContexts(t, frames, []uint32{90, 91, 92})
	if session.eventIndex != len(session.conn.events) {
		t.Fatalf("eventIndex after terminal drain = %d, want %d", session.eventIndex, len(session.conn.events))
	}
}

func TestCaptureReplaySelectedAccountMinimalTerminalFallbackWithoutCapturedBurst(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":3,"payload_hex":"0000f1346a30ca84010000001100000008000000000000000080000003","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":4,"payload_hex":"010000f1346a30ca84000000010000012ec00000","frame_ts":1.020,"frame_order":11,"frame_offset":20}
`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountTerminalMode: selectedAccountTerminalModeMinimal,
	})
	if frames, ok := session.framesForClient(0x08, 40, mustDecodeHexForTest(t, "0000f1346a30ca84010000001100000008000000000000000080000003")); !ok || len(frames) != 1 {
		t.Fatalf("initial selected-account match ok=%v frames=%d, want one response", ok, len(frames))
	}

	frames, ok := session.framesForClient(0x08, 41, mustDecodeHexForTest(t, "0000f1346a30ca84010000000e00000014000000000000000000004f0000000000000000ca9e9751"))
	if !ok {
		t.Fatal("minimal terminal mode should handle terminal requests even when the selected capture has no terminal burst")
	}
	assertCapturedIDs(t, frames, []uint16{0x09})
	if frames[0].context != 5 {
		t.Fatalf("minimal terminal context = %d, want next selected-account context 5", frames[0].context)
	}
	if kind, ok := capturedSelectedAccountResponseKind(frames[0].payload); !ok || kind != 0x05 {
		t.Fatalf("minimal terminal response kind = %#x ok=%v, want 0x05", kind, ok)
	}
	if got := hex.EncodeToString(frames[0].payload); got != "010000f1346a30ca840000000500000006000000001580" {
		t.Fatalf("minimal terminal payload = %s", got)
	}
}

func TestCaptureReplaySelectedAccountFallbackDoesNotConsumeDifferentKindBurst(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":10,"payload_hex":"0000f1346a30ca8401000000150000000a00000000c40003c4d1a8c32a1000","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":11,"payload_hex":"0000f1346a30ca8401000000250000000400000000","frame_ts":1.010,"frame_order":11,"frame_offset":20}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":12,"payload_hex":"010000f1346a30ca840000000500000006000000001580","frame_ts":1.020,"frame_order":12,"frame_offset":40}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":13,"payload_hex":"0000f1346a30ca8401000000300000000400000003","frame_ts":2.000,"frame_order":13,"frame_offset":60}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":14,"payload_hex":"010000f1346a30ca84000000120000000800000003abcd1234","frame_ts":2.020,"frame_order":14,"frame_offset":80}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0x08, 40, mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000000400000000"))
	if !ok {
		t.Fatal("selected-account 0x25 should match while skipping earlier client-only 0x15")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	frames, ok = session.framesForClient(0x08, 41, mustDecodeHexForTest(t, "0000f1346a30ca8401000000150000000a00000000c40003c4d1a8c32a1000"))
	if !ok {
		t.Fatal("late client-only selected-account 0x15 should be handled")
	}
	if len(frames) != 0 {
		t.Fatalf("late client-only selected-account 0x15 returned %d frames, want no response", len(frames))
	}

	frames, ok = session.framesForClient(0x08, 42, mustDecodeHexForTest(t, "0000f1346a30ca8401000000300000000400000000"))
	if !ok {
		t.Fatal("selected-account 0x30 should still receive its captured burst")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x12})
	if got := hex.EncodeToString(frames[0].payload); got != "010000f1346a30ca84000000120000000800000003abcd1234" {
		t.Fatalf("selected-account 0x30 response = %s", got)
	}
	rewritten, ok := rewriteCaptureReplaySelectedAccountPayload(frames[0].id, frames[0].payload, frames[0].selectedAccountCapturedRequest, frames[0].selectedAccountLiveRequest, selectedAccountRewriteModeRequestSpans)
	if ok {
		t.Fatalf("selected-account fallback response unexpectedly rewrote captured state handle: %s", hex.EncodeToString(rewritten))
	}
	if got := hex.EncodeToString(rewritten); got != "010000f1346a30ca84000000120000000800000003abcd1234" {
		t.Fatalf("selected-account 0x30 response after rewrite policy = %s", got)
	}
}

func TestCaptureReplaySelectedAccount15CanConsumeCapturedNoResponse30WhenEnabled(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":10,"payload_hex":"0000f1346a30ca8401000000250000000400000003","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":11,"payload_hex":"010000f1346a30ca84000000050000000411223344","frame_ts":1.010,"frame_order":11,"frame_offset":20}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca8401000000300000000400000003","frame_ts":2.000,"frame_order":12,"frame_offset":40}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":13,"payload_hex":"0000f1346a30ca84010000000f000000010000000000","frame_ts":3.000,"frame_order":13,"frame_offset":60}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":14,"payload_hex":"010000f1346a30ca840000000500000004aabbccdd","frame_ts":3.010,"frame_order":14,"frame_offset":80}
`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountAllow15As30: true,
	})
	frames, ok := session.framesForClient(0x08, 40, mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000000400000000"))
	if !ok {
		t.Fatal("selected-account 0x25 should match the captured response burst")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	frames, ok = session.framesForClient(0x08, 41, mustDecodeHexForTest(t, "0000f1346a30ca8401000000150000000f00000000ee01400811c9dc57fffffff5200900"))
	if !ok {
		t.Fatal("live 0x15 should consume the captured no-response 0x30")
	}
	if len(frames) != 0 {
		t.Fatalf("live 0x15 returned %d frames, want no-response captured 0x30", len(frames))
	}
	if !session.selectedAccountPromoted30 {
		t.Fatal("live 0x15 did not mark the selected-account branch as post-0x30")
	}

	frames, ok = session.framesForClient(0x08, 42, mustDecodeHexForTest(t, "0000f1346a30ca84010000000f000000010000000000"))
	if !ok {
		t.Fatal("post-0x30 selected-account poll should remain aligned")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	if got := hex.EncodeToString(frames[0].payload); got != "010000f1346a30ca840000000500000004aabbccdd" {
		t.Fatalf("post-0x30 poll response = %s", got)
	}
}

func TestCaptureReplaySelectedAccount0FCanConsumeCapturedNoResponse30WhenEnabled(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":10,"payload_hex":"0000f1346a30ca8401000000250000000400000003","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":11,"payload_hex":"010000f1346a30ca84000000050000000411223344","frame_ts":1.010,"frame_order":11,"frame_offset":20}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca8401000000300000000400000003","frame_ts":2.000,"frame_order":12,"frame_offset":40}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":13,"payload_hex":"0000f1346a30ca84010000000f000000010000000000","frame_ts":3.000,"frame_order":13,"frame_offset":60}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":14,"payload_hex":"010000f1346a30ca840000000500000004aabbccdd","frame_ts":3.010,"frame_order":14,"frame_offset":80}
`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountAllow0FAs30: true,
	})
	frames, ok := session.framesForClient(0x08, 40, mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000000400000000"))
	if !ok {
		t.Fatal("selected-account 0x25 should match the captured response burst")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	pollPayload := mustDecodeHexForTest(t, "0000f1346a30ca84010000000f000000010000000000")
	frames, ok = session.framesForClient(0x08, 41, pollPayload)
	if !ok {
		t.Fatal("live 0x0f should consume the captured no-response 0x30")
	}
	if len(frames) != 0 {
		t.Fatalf("live 0x0f returned %d frames, want no-response captured 0x30", len(frames))
	}
	if !session.selectedAccountPromoted30 {
		t.Fatal("live 0x0f did not mark the selected-account branch as post-0x30")
	}

	frames, ok = session.framesForClient(0x08, 42, pollPayload)
	if !ok {
		t.Fatal("post-0x30 selected-account poll should remain aligned")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	if got := hex.EncodeToString(frames[0].payload); got != "010000f1346a30ca840000000500000004aabbccdd" {
		t.Fatalf("post-0x30 poll response = %s", got)
	}
}

func TestCaptureReplaySelectedAccount25DoesNotConsumeCaptured15Burst(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":10,"payload_hex":"0000f1346a30ca8401000000150000000a00000000c40003c4d1a8c32a1000","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":11,"payload_hex":"010000f1346a30ca840000000500000006000000001580","frame_ts":1.020,"frame_order":11,"frame_offset":20}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0x08, 40, mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000000400000000"))
	if !ok {
		t.Fatal("selected-account 0x25 should be accepted without consuming captured 0x15")
	}
	if len(frames) != 0 {
		t.Fatalf("selected-account 0x25 consumed %d captured 0x15 frames", len(frames))
	}

	frames, ok = session.framesForClient(0x08, 41, mustDecodeHexForTest(t, "0000f1346a30ca8401000000150000000a00000000c40003c4d1a8c32a1000"))
	if !ok {
		t.Fatal("captured 0x15 burst should remain available for live 0x15")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
}

func TestCaptureReplaySelectedAccount25DoesNotConsumeCaptured15BurstWithoutPending24(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":10,"payload_hex":"0000f1346a30ca8401000000250000000400000003","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":11,"payload_hex":"010000f1346a30ca84000000050000000411223344","frame_ts":1.010,"frame_order":11,"frame_offset":20}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca840100000015000000020000","frame_ts":1.020,"frame_order":12,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":13,"payload_hex":"010000f1346a30ca840000000500000004aabbccdd","frame_ts":1.030,"frame_order":13,"frame_offset":60}
`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountAllow25Across24To15: true,
		SelectedAccountTerminalMode:        selectedAccountTerminalModeMinimalPollPost15State,
	})
	branch25Payload := mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000000400000000")
	branch15Payload := mustDecodeHexForTest(t, "0000f1346a30ca840100000015000000020000")

	frames, ok := session.framesForClient(0x08, 99, branch25Payload)
	if !ok {
		t.Fatal("initial selected-account 0x25 should be handled by captured fallback")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	frames, ok = session.framesForClient(0x08, 100, branch25Payload)
	if !ok {
		t.Fatal("promoted selected-account 0x25 should be accepted without consuming captured 0x15")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	if got := hex.EncodeToString(frames[0].payload); got == "010000f1346a30ca840000000500000004aabbccdd" {
		t.Fatal("promoted selected-account 0x25 consumed captured 0x15 response without pending 0x24")
	}

	frames, ok = session.framesForClient(0x08, 101, branch15Payload)
	if !ok {
		t.Fatal("captured selected-account 0x15 should remain available")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	if got := hex.EncodeToString(frames[0].payload); got != "010000f1346a30ca840000000500000004aabbccdd" {
		t.Fatalf("selected-account 0x15 response = %s, want captured 0x15 response", got)
	}
}

func TestCaptureReplaySelectedAccountFallbackScansPastNonmatchingBurst(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":10,"payload_hex":"0000f1346a30ca84010000000f000000010000000000","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":11,"payload_hex":"010000f1346a30ca840000000b0000000400000000","frame_ts":1.010,"frame_order":11,"frame_offset":20}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":12,"payload_hex":"010000f1346a30ca840000000100000004c0000000","frame_ts":1.020,"frame_order":12,"frame_offset":40}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":13,"payload_hex":"0000f1346a30ca8401000000250000000400000000","frame_ts":2.000,"frame_order":13,"frame_offset":60}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":14,"payload_hex":"010000f1346a30ca840000000500000006000000001580","frame_ts":2.010,"frame_order":14,"frame_offset":80}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0x08, 40, mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000000400000000"))
	if !ok {
		t.Fatal("selected-account 0x25 should scan past the nonmatching 0x0f burst")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
}

func TestCaptureReplaySelectedAccount25After30DoesNotConsumeCaptured23BurstByDefault(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":10,"payload_hex":"0000f1346a30ca8401000000300000000400000003","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":11,"payload_hex":"010000f1346a30ca84000000120000000800000003abcd1234","frame_ts":1.020,"frame_order":11,"frame_offset":20}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca840100000023000000080000000300248df694270000","frame_ts":2.020,"frame_order":12,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":13,"payload_hex":"010000f1346a30ca840000000500000006000000001580","frame_ts":2.030,"frame_order":13,"frame_offset":60}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0x08, 40, mustDecodeHexForTest(t, "0000f1346a30ca8401000000300000000400000000"))
	if !ok {
		t.Fatal("live 0x30 should promote captured 0x30 burst")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x12})

	frames, ok = session.framesForClient(0x08, 41, mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000051f00000000000000"))
	if !ok {
		t.Fatal("live 0x25 should be accepted without consuming captured 0x23 by default")
	}
	if len(frames) != 0 {
		t.Fatalf("live 0x25 consumed %d captured 0x23 frames by default", len(frames))
	}

	frames, ok = session.framesForClient(0x08, 42, mustDecodeHexForTest(t, "0000f1346a30ca840100000023000000080000000300248df694270000"))
	if !ok {
		t.Fatal("captured 0x23 burst should remain available for live 0x23")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
}

func TestCaptureReplaySelectedAccount25After30CanConsumeCaptured23BurstWhenEnabled(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":10,"payload_hex":"0000f1346a30ca8401000000300000000400000003","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":11,"payload_hex":"010000f1346a30ca84000000120000000800000003abcd1234","frame_ts":1.020,"frame_order":11,"frame_offset":20}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca84010000001200000008000000030000000080000000","frame_ts":2.000,"frame_order":12,"frame_offset":40}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":13,"payload_hex":"0000f1346a30ca84010000000600000008000000030000000080000000","frame_ts":2.010,"frame_order":13,"frame_offset":60}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":14,"payload_hex":"0000f1346a30ca840100000023000000080000000300248df694270000","frame_ts":2.020,"frame_order":14,"frame_offset":80}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":15,"payload_hex":"010000f1346a30ca840000000500000006000000001580","frame_ts":2.030,"frame_order":15,"frame_offset":100}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":16,"payload_hex":"010000f1346a30ca840000000500000006000000002580","frame_ts":2.040,"frame_order":16,"frame_offset":120}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":17,"payload_hex":"0000f1346a30ca84010000000f000000010000000000","frame_ts":3.000,"frame_order":17,"frame_offset":140}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":18,"payload_hex":"010000f1346a30ca840000000500000006000000003580","frame_ts":3.020,"frame_order":18,"frame_offset":160}
`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{SelectedAccountAllow25To23: true})
	frames, ok := session.framesForClient(0x08, 40, mustDecodeHexForTest(t, "0000f1346a30ca8401000000300000000400000000"))
	if !ok {
		t.Fatal("live 0x30 should promote captured 0x30 burst")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x12})

	frames, ok = session.framesForClient(0x08, 41, mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000051f00000000000000"))
	if !ok {
		t.Fatal("live 0x25 after promoted 0x30 should consume captured 0x23 burst")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05, 0x05})

	frames, ok = session.framesForClient(0x08, 42, mustDecodeHexForTest(t, "0000f1346a30ca84010000000f000000010000000000"))
	if !ok {
		t.Fatal("captured 0x0f should remain reachable after the 0x23 burst")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
}

func TestCaptureReplaySelectedAccountTerminalAfterPromoted23PrependsMissedState(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":10,"payload_hex":"0000f1346a30ca8401000000300000000400000003","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":11,"payload_hex":"010000f1346a30ca84000000120000000800000003abcd1234","frame_ts":1.020,"frame_order":11,"frame_offset":20}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca840100000023000000080000000300248df694270000","frame_ts":2.000,"frame_order":12,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":13,"payload_hex":"010000f1346a30ca840000000500000006000000001580","frame_ts":2.010,"frame_order":13,"frame_offset":60}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":14,"payload_hex":"0000f1346a30ca84010000000f000000010000000000","frame_ts":3.000,"frame_order":14,"frame_offset":80}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":15,"payload_hex":"010000f1346a30ca840000000500000006000000002580","frame_ts":3.020,"frame_order":15,"frame_offset":100}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":16,"payload_hex":"0000f1346a30ca84010000002c0000000400000003","frame_ts":4.000,"frame_order":16,"frame_offset":120}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":17,"payload_hex":"010000f1346a30ca840000002a000000020b80","frame_ts":4.020,"frame_order":17,"frame_offset":140}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":18,"payload_hex":"010000f1346a30ca840000000100000004c0000000","frame_ts":4.030,"frame_order":18,"frame_offset":160}
`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountAllow25To23:  true,
		SelectedAccountTerminalMode: selectedAccountTerminalModeMinimal,
	})
	frames, ok := session.framesForClient(0x08, 40, mustDecodeHexForTest(t, "0000f1346a30ca8401000000300000000400000000"))
	if !ok {
		t.Fatal("live 0x30 should promote captured 0x30 burst")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x12})

	frames, ok = session.framesForClient(0x08, 41, mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000051f00000000000000"))
	if !ok {
		t.Fatal("live 0x25 after promoted 0x30 should consume captured 0x23 burst")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	frames, ok = session.framesForClient(0x08, 42, mustDecodeHexForTest(t, "0000f1346a30ca84010000000e0000001400000000000000000000004b0000000000000000ca9e9751"))
	if !ok {
		t.Fatal("live terminal should receive missed preterminal state plus minimal terminal status")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05, 0x2a, 0x01, 0x05})

	frames, ok = session.framesForClient(0x08, 43, mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000051f00000000000000"))
	if !ok {
		t.Fatal("post-terminal 0x25 should be handled as deferred")
	}
	if len(frames) != 0 {
		t.Fatalf("post-terminal 0x25 returned %d frames, want deferred/no response", len(frames))
	}
}

func TestCaptureReplaySelectedAccountNoPeerKeepsTerminalTailBurst(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":60,"payload_hex":"0000f1346a30ca8401000000250000051f00000000000000","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":61,"payload_hex":"0000f1346a30ca84010000000e0000001400000000000000000000001400248d7586d4000003cfbb27","frame_ts":1.010,"frame_order":11,"frame_offset":20}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":81,"payload_hex":"010000f1346a30ca84000000050000002f00f000","frame_ts":1.020,"frame_order":12,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":82,"payload_hex":"010000f1346a30ca840000000b0000069c800000","frame_ts":1.021,"frame_order":13,"frame_offset":60}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0x08, 40, mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000051f00000000000000"))
	if !ok {
		t.Fatal("account data request should match")
	}
	if len(frames) != 0 {
		t.Fatalf("account data request returned %d frames, want deferred", len(frames))
	}

	frames, ok = session.framesForClient(0x08, 41, mustDecodeHexForTest(t, "0000f1346a30ca84010000001500000008000000000000000080000004"))
	if !ok {
		t.Fatal("intervening no-peer selected-account request should be handled as deferred")
	}
	if len(frames) != 0 {
		t.Fatalf("intervening no-peer request returned %d frames, want deferred", len(frames))
	}
	if session.eventIndex != 1 {
		t.Fatalf("intervening no-peer request consumed terminal burst: eventIndex=%d, want 1", session.eventIndex)
	}

	frames, ok = session.framesForClient(0x08, 42, mustDecodeHexForTest(t, "0000f1346a30ca84010000000e0000001400000000000000000000000e0000000000000000ca9e9751"))
	if !ok {
		t.Fatal("terminal selected-account request should match dynamic-tail capture")
	}
	assertCapturedContexts(t, frames, []uint32{81, 82})
}

func TestCaptureReplaySelectedAccountTerminalDropsSkippedSelectedAccountBursts(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":3,"payload_hex":"0000f1346a30ca84010000000300000008000000000000000080000003","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":0,"payload_hex":"010000f1346a30ca84000000040000000400000000","frame_ts":1.010,"frame_order":11,"frame_offset":20}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":4,"payload_hex":"0000f1346a30ca8401000000150000000f00000000ee01400811c9dc57fffffff5200900","frame_ts":2.000,"frame_order":20,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":5,"payload_hex":"010000f1346a30ca840000000b0000000400000000","frame_ts":2.010,"frame_order":21,"frame_offset":60}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":6,"payload_hex":"0000f1346a30ca84010000000e0000001400000000000000000000001400248d7586d4000003cfbb27","frame_ts":3.000,"frame_order":30,"frame_offset":80}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":81,"payload_hex":"010000f1346a30ca84000000050000002f00f000","frame_ts":3.010,"frame_order":31,"frame_offset":100}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":82,"payload_hex":"010000f1346a30ca84000000170000000400000000","frame_ts":3.011,"frame_order":32,"frame_offset":120}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0x08, 40, mustDecodeHexForTest(t, "0000f1346a30ca84010000000300000008000000000000000080000003"))
	if !ok {
		t.Fatal("initial selected-account request should match")
	}
	assertCapturedContexts(t, frames, []uint32{0})

	frames, ok = session.framesForClient(0x08, 41, mustDecodeHexForTest(t, "0000f1346a30ca84010000000e0000001400000000000000000000000e0000000000000000ca9e9751"))
	if !ok {
		t.Fatal("terminal selected-account request should match dynamic-tail capture")
	}
	assertCapturedContexts(t, frames, []uint32{1, 2})
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05, 0x17})

	frames, ok = session.framesForClient(0x08, 42, mustDecodeHexForTest(t, "0000f1346a30ca84010000000f000000010000000000"))
	if !ok {
		t.Fatal("post-terminal selected-account 0x0f request should receive a synthetic status")
	}
	assertCapturedContexts(t, frames, []uint32{3})
	if kind, ok := capturedSelectedAccountResponseKind(frames[0].payload); !ok || kind != 0x05 {
		t.Fatalf("post-terminal response kind = %#x ok=%v, want synthetic 0x05", kind, ok)
	}
	if len(frames[0].payload) != 23 {
		t.Fatalf("post-terminal response len = %d, want minimal status", len(frames[0].payload))
	}

	frames, ok = session.framesForClient(0x08, 43, mustDecodeHexForTest(t, "0000f1346a30ca8401000000150000000f00000000ee01400811c9dc57fffffff5200900"))
	if !ok {
		t.Fatal("post-terminal selected-account 0x15 request should be handled")
	}
	if len(frames) != 0 {
		t.Fatalf("post-terminal 0x15 returned %d frames, want deferred/no response", len(frames))
	}
}

func TestCaptureReplaySelectedAccountContinuityPost15Status(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":3,"payload_hex":"0000f1346a30ca84010000000300000008000000000000000080000003","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":0,"payload_hex":"010000f1346a30ca84000000040000000400000000","frame_ts":1.010,"frame_order":11,"frame_offset":20}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":61,"payload_hex":"0000f1346a30ca84010000000e0000001400000000000000000000001400248d7586d4000003cfbb27","frame_ts":2.000,"frame_order":20,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":81,"payload_hex":"010000f1346a30ca84000000050000002f00f000000000000000600400000000000000000000000000000000000000000000000000000000000000000001f600","frame_ts":2.010,"frame_order":21,"frame_offset":60}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":82,"payload_hex":"010000f1346a30ca840000000b0000069c800000","frame_ts":2.011,"frame_order":22,"frame_offset":80}
`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountTerminalMode: selectedAccountTerminalModeContinuityPost15Status,
	})
	frames, ok := session.framesForClient(0x08, 40, mustDecodeHexForTest(t, "0000f1346a30ca84010000000300000008000000000000000080000003"))
	if !ok {
		t.Fatal("initial selected-account request should match")
	}
	assertCapturedContexts(t, frames, []uint32{0})

	frames, ok = session.framesForClient(0x08, 41, mustDecodeHexForTest(t, "0000f1346a30ca84010000000e000000140000000000000000000000060000000000000000ca9e9751"))
	if !ok {
		t.Fatal("terminal selected-account request should match dynamic-tail capture")
	}
	assertCapturedContexts(t, frames, []uint32{1, 2})
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05, 0x0b})

	frames, ok = session.framesForClient(0x08, 42, mustDecodeHexForTest(t, "0000f1346a30ca8401000000150000000f00000000ee01400811c9dc57fffffff5200900"))
	if !ok {
		t.Fatal("post-terminal selected-account 0x15 request should receive a synthetic status")
	}
	assertCapturedContexts(t, frames, []uint32{3})
	if kind, ok := capturedSelectedAccountResponseKind(frames[0].payload); !ok || kind != 0x05 {
		t.Fatalf("post-terminal 0x15 response kind = %#x ok=%v, want 0x05", kind, ok)
	}
	if len(frames[0].payload) != 23 {
		t.Fatalf("post-terminal 0x15 response len = %d, want minimal status", len(frames[0].payload))
	}

	session.selectedAccountPromoted23After30 = true
	frames, ok = session.framesForClient(0x08, 43, mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000000400000000"))
	if !ok {
		t.Fatal("post-terminal selected-account 0x25 request should be accepted")
	}
	if len(frames) != 0 {
		t.Fatalf("continuity-post15 0x25 returned %d frames, want deferred/no response", len(frames))
	}
}

func TestCaptureReplaySelectedAccountContinuityPost1525Status(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":3,"payload_hex":"0000f1346a30ca84010000000300000008000000000000000080000003","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":0,"payload_hex":"010000f1346a30ca84000000040000000400000000","frame_ts":1.010,"frame_order":11,"frame_offset":20}
`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountTerminalMode: selectedAccountTerminalModeContinuityPost1525Status,
	})
	frames, ok := session.framesForClient(0x08, 40, mustDecodeHexForTest(t, "0000f1346a30ca84010000000300000008000000000000000080000003"))
	if !ok {
		t.Fatal("initial selected-account request should match")
	}
	assertCapturedContexts(t, frames, []uint32{0})

	frames, ok = session.framesForClient(0x08, 41, mustDecodeHexForTest(t, "0000f1346a30ca84010000000e000000140000000000000000000000060000000000000000ca9e9751"))
	if !ok {
		t.Fatal("continuity-post15-25 terminal mismatch should use the terminal fallback")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	frames, ok = session.framesForClient(0x08, 42, mustDecodeHexForTest(t, "0000f1346a30ca8401000000150000000f00000000ee01400811c9dc57fffffff5200900"))
	if !ok {
		t.Fatal("post-terminal selected-account 0x15 request should receive a synthetic status")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	session.selectedAccountPromoted23After30 = true
	frames, ok = session.framesForClient(0x08, 43, mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000000400000000"))
	if !ok {
		t.Fatal("post-terminal selected-account 0x25 request should receive a synthetic status")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	if len(frames[0].payload) != 23 {
		t.Fatalf("post-terminal 0x25 response len = %d, want minimal status", len(frames[0].payload))
	}
}

func TestCaptureReplaySelectedAccountContinuityPost15StatusUsesTerminalFallback(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":3,"payload_hex":"0000f1346a30ca84010000000300000008000000000000000080000003","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":0,"payload_hex":"010000f1346a30ca84000000040000000400000000","frame_ts":1.010,"frame_order":11,"frame_offset":20}
`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountTerminalMode: selectedAccountTerminalModeContinuityPost15Status,
	})
	if frames, ok := session.framesForClient(0x08, 40, mustDecodeHexForTest(t, "0000f1346a30ca84010000000300000008000000000000000080000003")); !ok || len(frames) != 1 {
		t.Fatalf("initial selected-account match ok=%v frames=%d, want one response", ok, len(frames))
	}

	frames, ok := session.framesForClient(0x08, 41, mustDecodeHexForTest(t, "0000f1346a30ca84010000000e000000140000000000000000000000060000000000000000ca9e9751"))
	if !ok {
		t.Fatal("continuity-post15 terminal mismatch should use the terminal fallback")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	if len(frames[0].payload) != 23 {
		t.Fatalf("terminal fallback response len = %d, want minimal status", len(frames[0].payload))
	}

	frames, ok = session.framesForClient(0x08, 42, mustDecodeHexForTest(t, "0000f1346a30ca8401000000150000000f00000000ee01400811c9dc57fffffff5200900"))
	if !ok {
		t.Fatal("post-terminal 0x15 should receive a synthetic status")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
}

func TestCaptureReplaySelectedAccountContinuityPost15State(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountTerminalMode: selectedAccountTerminalModeContinuityPost15State,
	})
	session.selectedAccountTerminalSeen = true
	session.selectedAccountPromoted23After30 = true

	frames, ok := session.framesForClient(0x08, 42, mustDecodeHexForTest(t, "0000f1346a30ca8401000000150000000f00000000ee01400811c9dc57fffffff5200900"))
	if !ok {
		t.Fatal("post-terminal selected-account 0x15 should receive a generated state row")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x0b})
	if frames[0].context != 0 {
		t.Fatalf("generated state context = %d, want first selected-account context 0", frames[0].context)
	}
	if got, want := hex.EncodeToString(frames[0].payload), "010000f1346a30ca840000000b0000001f800000270000000080ee01400811c9dc57fffffff520090000000000000000"; got != want {
		t.Fatalf("generated post-terminal state row = %s, want %s", got, want)
	}
}

func TestCaptureReplaySelectedAccountMinimalPost15State(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
`)

	if selectedAccountTerminalModeUsesContinuity(selectedAccountTerminalModeMinimalPost15State) {
		t.Fatal("minimal-post15-state should preserve the non-continuity pre-terminal path")
	}
	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountTerminalMode: selectedAccountTerminalModeMinimalPost15State,
	})
	session.selectedAccountTerminalSeen = true
	session.selectedAccountPromoted23After30 = true

	frames, ok := session.framesForClient(0x08, 42, mustDecodeHexForTest(t, "0000f1346a30ca8401000000150000000f00000000ee01400811c9dc57fffffff5200900"))
	if !ok {
		t.Fatal("minimal post-terminal selected-account 0x15 should receive a generated state row")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x0b})
	if frames[0].context != 0 {
		t.Fatalf("generated state context = %d, want first selected-account context 0", frames[0].context)
	}
	if got, want := hex.EncodeToString(frames[0].payload), "010000f1346a30ca840000000b0000001f800000270000000080ee01400811c9dc57fffffff520090000000000000000"; got != want {
		t.Fatalf("generated minimal post-terminal state row = %s, want %s", got, want)
	}
}

func TestCaptureReplaySelectedAccountMinimalPollPost15State(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
`)

	if selectedAccountTerminalModeUsesContinuity(selectedAccountTerminalModeMinimalPollPost15State) {
		t.Fatal("minimal-poll-post15-state should preserve the non-continuity path")
	}
	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountAllowPost2FPoll: true,
		SelectedAccountTerminalMode:    selectedAccountTerminalModeMinimalPollPost15State,
	})
	frames, ok := session.framesForClient(0x08, 40, mustDecodeHexForTest(t, "0000f1346a30ca84010000000f000000010000000000"))
	if !ok {
		t.Fatal("pre-terminal selected-account 0x0f should receive a synthetic status")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	if len(frames[0].payload) != 23 {
		t.Fatalf("pre-terminal 0x0f response len = %d, want minimal status", len(frames[0].payload))
	}

	session.selectedAccountTerminalSeen = true
	session.selectedAccountPromoted23After30 = true
	frames, ok = session.framesForClient(0x08, 41, mustDecodeHexForTest(t, "0000f1346a30ca8401000000150000000f00000000ee01400811c9dc57fffffff5200900"))
	if !ok {
		t.Fatal("post-terminal selected-account 0x15 should receive a generated state row")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x0b})
}

func TestCaptureReplaySelectedAccountMinimalPollPost15StateAfter25(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountAllowPost2FPoll: true,
		SelectedAccountTerminalMode:    selectedAccountTerminalModeMinimalPollPost15State,
	})
	session.selectedAccountTerminalSeen = true
	session.selectedAccountPromoted25 = true

	frames, ok := session.framesForClient(0x08, 41, mustDecodeHexForTest(t, "0000f1346a30ca8401000000150000000f00000000ee01400811c9dc57fffffff5200900"))
	if !ok {
		t.Fatal("post-terminal selected-account 0x15 should receive a generated state row after a 0x25 promotion")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x0b})

	frames, ok = session.framesForClient(0x08, 42, mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000000400000000"))
	if !ok {
		t.Fatal("post-terminal selected-account 0x25 should be accepted after a 0x25 promotion")
	}
	if len(frames) != 0 {
		t.Fatalf("post-terminal 0x25 returned %d frames, want deferred/no response", len(frames))
	}
}

func TestCaptureReplaySelectedAccountPre30Short15DefersAtCaptured30Boundary(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":10,"payload_hex":"0000f1346a30ca8401000000300000000400000003","frame_ts":1.000,"frame_order":10,"frame_offset":0}
`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountTerminalMode: selectedAccountTerminalModeMinimalPollPost15State,
	})
	session.selectedAccountPromoted25 = true

	frames, ok := session.framesForClient(0x08, 42, mustDecodeHexForTest(t, "0000f1346a30ca8401000000150000000a00000000c40003c4d1a8c72f2800"))
	if !ok {
		t.Fatal("pre-0x30 short selected-account 0x15 should be accepted at the captured 0x30 boundary")
	}
	if len(frames) != 0 {
		t.Fatalf("pre-0x30 short 0x15 returned %d frames, want deferred/no response", len(frames))
	}
}

func TestCaptureReplaySelectedAccountPre30Short15BorrowsSiblingBranchBurst(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":14,"payload_hex":"0000f1346a30ca8401000000150000000a00000001c40003c4d1a8c7277800","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":17,"payload_hex":"010000f1346a30ca840000000b0000000411111111","frame_ts":1.010,"frame_order":11,"frame_offset":20}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":18,"payload_hex":"010000f1346a30ca84000000010000000422222222","frame_ts":1.011,"frame_order":12,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":19,"payload_hex":"010000f1346a30ca84000000020000000433333333","frame_ts":1.012,"frame_order":13,"frame_offset":60}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":20,"payload_hex":"010000f1346a30ca84000000120000000444444444","frame_ts":1.013,"frame_order":14,"frame_offset":80}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":21,"payload_hex":"010000f1346a30ca84000000050000000455555555","frame_ts":1.014,"frame_order":15,"frame_offset":100}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":15,"payload_hex":"0000f1346a30ca8401000000300000000400000003","frame_ts":1.020,"frame_order":16,"frame_offset":120}
{"kind":"bap_connection","client":"192.0.2.10:3333","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":20,"payload_hex":"0000f1346a30ca8401000000250000000400000003","frame_ts":2.000,"frame_order":20,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":30,"payload_hex":"010000f1346a30ca840000000500000004aaaaaaaa","frame_ts":2.010,"frame_order":21,"frame_offset":20}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":21,"payload_hex":"0000f1346a30ca8401000000300000000400000003","frame_ts":2.020,"frame_order":22,"frame_offset":40}
`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountAllow15As30: true,
	})
	if !session.selectConnectionByIndex(1) {
		t.Fatal("select test current branch")
	}
	frames, ok := session.framesForClient(0x08, 40, mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000000400000000"))
	if !ok {
		t.Fatal("initial selected-account 0x25 should match current branch")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	if session.eventIndex != 2 {
		t.Fatalf("initial selected-account eventIndex=%d, want 2", session.eventIndex)
	}

	frames, ok = session.framesForClient(0x08, 41, mustDecodeHexForTest(t, "0000f1346a30ca8401000000150000000a00000000c40003c4d0a8c72f2800"))
	if !ok {
		t.Fatal("pre-0x30 short selected-account 0x15 should borrow sibling branch response burst")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x0b, 0x01, 0x02, 0x12, 0x05})
	if session.eventIndex != 2 {
		t.Fatalf("borrowed short 0x15 advanced current eventIndex=%d, want 2", session.eventIndex)
	}

	frames, ok = session.framesForClient(0x08, 42, mustDecodeHexForTest(t, "0000f1346a30ca8401000000300000000400000003"))
	if !ok {
		t.Fatal("captured 0x30 no-response row should remain available after sibling borrow")
	}
	if len(frames) != 0 {
		t.Fatalf("selected-account 0x30 returned %d frames, want captured no-response row", len(frames))
	}
}

func TestCaptureReplaySelectedAccountPre30Short15BorrowCanBeDisabled(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":14,"payload_hex":"0000f1346a30ca8401000000150000000a00000001c40003c4d1a8c7277800","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":17,"payload_hex":"010000f1346a30ca84000000120000000444444444","frame_ts":1.010,"frame_order":11,"frame_offset":20}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":15,"payload_hex":"0000f1346a30ca8401000000300000000400000003","frame_ts":1.020,"frame_order":12,"frame_offset":40}
{"kind":"bap_connection","client":"192.0.2.10:3333","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":20,"payload_hex":"0000f1346a30ca8401000000250000000400000003","frame_ts":2.000,"frame_order":20,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":30,"payload_hex":"010000f1346a30ca840000000500000004aaaaaaaa","frame_ts":2.010,"frame_order":21,"frame_offset":20}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":21,"payload_hex":"0000f1346a30ca8401000000300000000400000003","frame_ts":2.020,"frame_order":22,"frame_offset":40}
`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountDisablePre30Short15Borrow: true,
	})
	if !session.selectConnectionByIndex(1) {
		t.Fatal("select test current branch")
	}
	frames, ok := session.framesForClient(0x08, 40, mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000000400000000"))
	if !ok {
		t.Fatal("initial selected-account 0x25 should match current branch")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	frames, ok = session.framesForClient(0x08, 41, mustDecodeHexForTest(t, "0000f1346a30ca8401000000150000000a00000000c40003c4d0a8c72f2800"))
	if !ok {
		t.Fatal("disabled sibling borrow should defer the pre-0x30 short selected-account 0x15")
	}
	if len(frames) != 0 {
		t.Fatalf("disabled sibling borrow returned %d frames, want deferred/no response", len(frames))
	}
	if session.eventIndex != 2 {
		t.Fatalf("disabled sibling borrow advanced current eventIndex=%d, want 2", session.eventIndex)
	}
}

func TestCaptureReplaySelectedAccountPre30PollDefersOnceForNative30(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:3333","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":20,"payload_hex":"0000f1346a30ca8401000000250000000400000003","frame_ts":2.000,"frame_order":20,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":30,"payload_hex":"010000f1346a30ca840000000500000004aaaaaaaa","frame_ts":2.010,"frame_order":21,"frame_offset":20}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":21,"payload_hex":"0000f1346a30ca8401000000300000000400000003","frame_ts":2.020,"frame_order":22,"frame_offset":40}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":22,"payload_hex":"0000f1346a30ca84010000000f0000000100","frame_ts":2.030,"frame_order":23,"frame_offset":60}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":31,"payload_hex":"010000f1346a30ca840000000500000004bbbbbbbb","frame_ts":2.040,"frame_order":24,"frame_offset":80}
`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountDeferFirstPre30PollForNative30: true,
	})
	if !session.selectConnectionByIndex(0) {
		t.Fatal("select test branch")
	}
	frames, ok := session.framesForClient(0x08, 40, mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000000400000000"))
	if !ok {
		t.Fatal("initial selected-account 0x25 should match current branch")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	frames, ok = session.framesForClient(0x08, 41, mustDecodeHexForTest(t, "0000f1346a30ca84010000000f0000000100"))
	if !ok || len(frames) != 0 {
		t.Fatalf("pre-0x30 poll matched=%v frames=%d, want accepted/deferred with no response", ok, len(frames))
	}
	if session.eventIndex != 2 {
		t.Fatalf("pre-0x30 poll advanced eventIndex=%d, want 2", session.eventIndex)
	}

	frames, ok = session.framesForClient(0x08, 42, mustDecodeHexForTest(t, "0000f1346a30ca8401000000300000000400000003"))
	if !ok || len(frames) != 0 {
		t.Fatalf("native selected-account 0x30 matched=%v frames=%d, want captured no-response row", ok, len(frames))
	}
	if !session.selectedAccountPromoted30 {
		t.Fatal("native selected-account 0x30 did not promote the post-0x30 boundary")
	}

	frames, ok = session.framesForClient(0x08, 43, mustDecodeHexForTest(t, "0000f1346a30ca84010000000f0000000100"))
	if !ok {
		t.Fatal("post-0x30 selected-account poll should consume captured status")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
}

func TestCaptureReplaySelectedAccountNormalizesLateMarsHeartbeatSentinel(t *testing.T) {
	body := make([]byte, 1311)
	binary.BigEndian.PutUint32(body[len(body)-8:len(body)-4], 0x80000000)
	binary.BigEndian.PutUint32(body[len(body)-4:], patrolReplayMarsPublicActivityHash)
	payload := selectedAccountRequestPayloadForTest(0x25, body, []byte{0x01, 0x1c, 0x9d, 0xc5})
	session := &captureReplaySession{selectedAccountNormalizeLate25MarsHeartbeat: true}

	normalized := session.normalizeSelectedAccountLate25MarsHeartbeat(payload)
	stateOffset := 17 + len(body) - 8
	if got := binary.BigEndian.Uint32(normalized[stateOffset : stateOffset+4]); got != patrolReplayMarsReadyHeartbeatStateWord {
		t.Fatalf("normalized Mars heartbeat state = 0x%08x, want 0x%08x", got, patrolReplayMarsReadyHeartbeatStateWord)
	}
	if got := binary.BigEndian.Uint32(normalized[stateOffset+4 : stateOffset+8]); got != patrolReplayMarsPublicActivityHash {
		t.Fatalf("normalized Mars heartbeat hash = 0x%08x, want 0x%08x", got, patrolReplayMarsPublicActivityHash)
	}
	if got := binary.BigEndian.Uint32(payload[stateOffset : stateOffset+4]); got != 0x80000000 {
		t.Fatalf("input Mars heartbeat was mutated to 0x%08x", got)
	}
}

func TestCaptureReplaySelectedAccountPre30Short15IgnoresLarger15(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":10,"payload_hex":"0000f1346a30ca8401000000300000000400000003","frame_ts":1.000,"frame_order":10,"frame_offset":0}
`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountTerminalMode: selectedAccountTerminalModeMinimalPollPost15State,
	})
	session.selectedAccountPromoted25 = true

	frames, _ := session.framesForClient(0x08, 42, mustDecodeHexForTest(t, "0000f1346a30ca8401000000150000001100000000c40003c4d1a8000000000000000000"))
	if len(frames) != 0 {
		t.Fatalf("larger selected-account 0x15 returned %d frames, want no synthetic response", len(frames))
	}
}

func TestCaptureReplaySelectedAccountUnmatchedTerminalDoesNotCrossActivityContinuation(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":10,"payload_hex":"0000f1346a30ca84010000000600000010000000000031986286c0a0062200940000000500","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":11,"payload_hex":"0000f1346a30ca84010000000e0000001400000000000000000000000800248d7586d40000141c102a","frame_ts":2.000,"frame_order":11,"frame_offset":20}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":12,"payload_hex":"010000f1346a30ca840000000500000006000000001580","frame_ts":2.010,"frame_order":12,"frame_offset":40}
`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountTerminalMode: selectedAccountTerminalModeMinimalPollPost15State,
	})
	frames, ok := session.framesForClient(0x08, 42, mustDecodeHexForTest(t, "0000f1346a30ca84010000000e000000140000000000000000000000030000000000000000ca9e9751"))
	if !ok {
		t.Fatal("unmatched terminal should be accepted while captured activity continuation remains")
	}
	if len(frames) != 0 {
		t.Fatalf("unmatched terminal returned %d frames, want deferred/no response", len(frames))
	}
	if session.selectedAccountTerminalSeen {
		t.Fatal("unmatched terminal crossed activity continuation and marked terminal seen")
	}
}

func TestCaptureReplaySelectedAccountMinimalPost15StateMarksDeferredUnmatchedTerminal(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":10,"payload_hex":"0000f1346a30ca84010000000600000010000000000031986286c0a0062200940000000500","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":11,"payload_hex":"0000f1346a30ca84010000000e0000001400000000000000000000000800248d7586d40000141c102a","frame_ts":2.000,"frame_order":11,"frame_offset":20}
`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountTerminalMode: selectedAccountTerminalModeMinimalPost15State,
	})
	frames, ok := session.framesForClient(0x08, 42, mustDecodeHexForTest(t, "0000f1346a30ca84010000000e000000140000000000000000000000030000000000000000ca9e9751"))
	if !ok {
		t.Fatal("unmatched terminal should be accepted while captured activity continuation remains")
	}
	if len(frames) != 0 {
		t.Fatalf("unmatched terminal returned %d frames, want deferred/no response", len(frames))
	}
	if !session.selectedAccountTerminalSeen {
		t.Fatal("minimal-post15-state terminal did not mark terminal seen")
	}
	if !session.selectedAccountDeferredUnmatchedTerminal {
		t.Fatal("minimal-post15-state terminal did not record deferred unmatched terminal")
	}

	frames, ok = session.framesForClient(0x08, 43, mustDecodeHexForTest(t, "0000f1346a30ca8401000000150000000f00000000ee01400811c9dc57fffffff5200900"))
	if !ok {
		t.Fatal("post-terminal selected-account 0x15 should receive generated state after deferred terminal")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x0b})
}

func TestCaptureReplaySelectedAccountMinimalPost15StateUsesCapturedPostTerminalBurst(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":10,"payload_hex":"0000f1346a30ca84010000000600000010000000000031986286c0a0062200940000000500","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":11,"payload_hex":"0000f1346a30ca84010000000e0000001400000000000000000000000800248d7586d40000141c102a","frame_ts":2.000,"frame_order":11,"frame_offset":20}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca840100000015000000030000000006ec0000","frame_ts":3.000,"frame_order":12,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":13,"payload_hex":"010000f1346a30ca840000000b0000000401020304","frame_ts":3.010,"frame_order":13,"frame_offset":60}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":14,"payload_hex":"010000f1346a30ca84000000010000000405060708","frame_ts":3.011,"frame_order":14,"frame_offset":80}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":15,"payload_hex":"010000f1346a30ca840000000200000005a164000000","frame_ts":3.012,"frame_order":15,"frame_offset":100}
`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountTerminalMode: selectedAccountTerminalModeMinimalPost15State,
	})
	frames, ok := session.framesForClient(0x08, 42, mustDecodeHexForTest(t, "0000f1346a30ca84010000000e000000140000000000000000000000030000000000000000ca9e9751"))
	if !ok {
		t.Fatal("unmatched terminal should be accepted while captured activity continuation remains")
	}
	if len(frames) != 0 {
		t.Fatalf("unmatched terminal returned %d frames, want deferred/no response", len(frames))
	}

	frames, ok = session.framesForClient(0x08, 43, mustDecodeHexForTest(t, "0000f1346a30ca8401000000150000000f00000000ee01400811c9dc57fffffff5200900"))
	if !ok {
		t.Fatal("post-terminal selected-account 0x15 should use the captured terminal burst")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x0b, 0x01, 0x02})
	if session.selectedAccountDeferredUnmatchedTerminal {
		t.Fatal("captured terminal burst did not clear deferred terminal marker")
	}
}

func TestCaptureReplaySelectedAccountPostTerminalPollIsDeferred(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountTerminalMode: selectedAccountTerminalModeMinimalPollPost15State,
	})
	session.selectedAccountTerminalSeen = true

	frames, ok := session.framesForClient(0x08, 42, mustDecodeHexForTest(t, "0000f1346a30ca84010000000f000000010000000000"))
	if !ok {
		t.Fatal("post-terminal selected-account 0x0f poll should be accepted")
	}
	if len(frames) != 0 {
		t.Fatalf("post-terminal selected-account 0x0f returned %d frames, want deferred/no response", len(frames))
	}
}

func TestCaptureReplaySelectedAccountPostTerminal15AfterTerminalResponseIsDeferred(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountTerminalMode: selectedAccountTerminalModeMinimalPollPost15State,
	})
	session.selectedAccountTerminalSeen = true
	session.selectedAccountTerminalResponse = true
	session.selectedAccountPromoted25 = true

	frames, ok := session.framesForClient(0x08, 42, mustDecodeHexForTest(t, "0000f1346a30ca8401000000150000000f00000000ee01400811c9dc57fffffff5200900"))
	if !ok {
		t.Fatal("post-terminal selected-account 0x15 should be accepted")
	}
	if len(frames) != 0 {
		t.Fatalf("post-terminal selected-account 0x15 returned %d frames, want deferred/no response", len(frames))
	}
}

func TestCaptureReplaySelectedAccountPostTerminalShort15AfterTerminalResponseIsDeferredWithoutPromotion(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountTerminalMode: selectedAccountTerminalModeMinimalPollPost15State,
	})
	session.selectedAccountTerminalSeen = true
	session.selectedAccountTerminalResponse = true

	frames, ok := session.framesForClient(0x08, 42, mustDecodeHexForTest(t, "0000f1346a3287c301000000150000000300000000ee0000"))
	if !ok {
		t.Fatal("post-terminal selected-account short 0x15 should be accepted")
	}
	if len(frames) != 0 {
		t.Fatalf("post-terminal selected-account short 0x15 returned %d frames, want deferred/no response", len(frames))
	}
}

func TestCaptureReplaySelectedAccountTerminalPrototypeCrossesActivityContinuation(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":10,"payload_hex":"0000f1346a30ca84010000000600000010000000000031986286c0a0062200940000000500","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":11,"payload_hex":"0000f1346a30ca84010000000e0000001400000000000000000000000800248d7586d40000141c102a","frame_ts":2.000,"frame_order":11,"frame_offset":20}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":12,"payload_hex":"010000f1346a30ca84000000010000000600000000c000","frame_ts":2.010,"frame_order":12,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":13,"payload_hex":"010000f1346a30ca840000000200000005a164000000","frame_ts":2.011,"frame_order":13,"frame_offset":60}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":14,"payload_hex":"010000f1346a30ca840000000500000006000000001580","frame_ts":2.012,"frame_order":14,"frame_offset":80}
`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountTerminalMode: selectedAccountTerminalModeMinimalPollPost15StatePrototype,
	})
	frames, ok := session.framesForClient(0x08, 42, mustDecodeHexForTest(t, "0000f1346a30ca84010000000e000000140000000000000000000000030000000000000000ca9e9751"))
	if !ok {
		t.Fatal("prototype terminal should be handled")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x01, 0x02, 0x05})
	if !session.selectedAccountTerminalSeen {
		t.Fatal("prototype terminal did not mark terminal state")
	}
}

func TestCaptureReplaySelectedAccountMinimalPollPost15StatePost25Status(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountTerminalMode: selectedAccountTerminalModeMinimalPollPost15StatePost25Status,
	})
	if selectedAccountTerminalModeUsesContinuity(session.selectedAccountTerminalMode) {
		t.Fatal("diagnostic post25 status mode should preserve the non-continuity path")
	}

	frames, ok := session.framesForClient(0x08, 40, mustDecodeHexForTest(t, "0000f1346a30ca84010000000f000000010000000000"))
	if !ok {
		t.Fatal("pre-terminal selected-account 0x0f should receive a synthetic status")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	session.selectedAccountTerminalSeen = true
	session.selectedAccountPromoted25 = true
	frames, ok = session.framesForClient(0x08, 41, mustDecodeHexForTest(t, "0000f1346a30ca8401000000150000000f00000000ee01400811c9dc57fffffff5200900"))
	if !ok {
		t.Fatal("post-terminal selected-account 0x15 should receive a generated state row")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x0b})

	frames, ok = session.framesForClient(0x08, 42, mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000000400000000"))
	if !ok {
		t.Fatal("post-terminal selected-account 0x25 should receive a synthetic status")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	if len(frames[0].payload) != 23 {
		t.Fatalf("post-terminal 0x25 response len = %d, want minimal status", len(frames[0].payload))
	}
}

func TestCaptureReplaySelectedAccountPostTerminal1ACapture(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":10,"payload_hex":"0000f1346a30ca84010000001a000000040000000100000000","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":11,"payload_hex":"0000f1346a30ca84010000001a000000040000000200000000","frame_ts":1.010,"frame_order":11,"frame_offset":20}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":12,"payload_hex":"010000f1346a30ca840000000500000006000000001580","frame_ts":1.020,"frame_order":12,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":13,"payload_hex":"010000f1346a30ca840000000b0000000401020304","frame_ts":1.021,"frame_order":13,"frame_offset":60}
`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountTerminalMode: selectedAccountTerminalModeMinimalPollPost15StatePost25Status1A,
	})
	session.selectedAccountTerminalSeen = true

	frames, ok := session.framesForClient(0x08, 42, mustDecodeHexForTest(t, "0000f1346a30ca84010000001a000000040000000300000000"))
	if !ok {
		t.Fatal("post-terminal selected-account 0x1a should use captured future 0x1a burst")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05, 0x0b})
}

func TestCaptureReplaySelectedAccountFallbackAllows2F(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":10,"payload_hex":"0000f1346a30ca840100000015000000020000","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":11,"payload_hex":"010000f1346a30ca840000000500000006000000001580","frame_ts":1.010,"frame_order":11,"frame_offset":20}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca84010000002f000000240000000000024fe00000055000001210000001f00001d9f0000e933008092180003bef0000454780","frame_ts":1.020,"frame_order":12,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":13,"payload_hex":"010000f1346a30ca840000000500000006000000001580","frame_ts":1.030,"frame_order":13,"frame_offset":60}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":14,"payload_hex":"010000f1346a30ca840000000b0000000401020304","frame_ts":1.031,"frame_order":14,"frame_offset":80}
`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountAllowPost2FPoll: true,
		SelectedAccountTerminalMode:    selectedAccountTerminalModeMinimalPollPost15State,
	})
	frames, ok := session.framesForClient(0x08, 99, mustDecodeHexForTest(t, "0000f1346a30ca84010000002f000001240000000000024fe00000055000001210000001f00001d9f0000e933008092180003bef0000454780"))
	if !ok {
		t.Fatal("selected-account 0x2f request should be handled by captured fallback")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05, 0x0b})
}

func TestCaptureReplaySelectedAccountPollUsesCaptureAfter2F(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
	{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca84010000002f000000240000000000024fe00000055000001210000001f00001d9f0000e933008092180003bef0000454780","frame_ts":1.020,"frame_order":12,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":13,"payload_hex":"010000f1346a30ca840000000500000006000000001580","frame_ts":1.030,"frame_order":13,"frame_offset":60}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":14,"payload_hex":"0000f1346a30ca84010000000f000000010000000000","frame_ts":1.040,"frame_order":14,"frame_offset":80}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":15,"payload_hex":"010000f1346a30ca8400000005000000080000000011223344","frame_ts":1.050,"frame_order":15,"frame_offset":100}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":16,"payload_hex":"010000f1346a30ca840000000b0000000401020304","frame_ts":1.051,"frame_order":16,"frame_offset":120}
`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountAllowPost2FPoll: true,
		SelectedAccountTerminalMode:    selectedAccountTerminalModeMinimalPollPost15State,
	})
	frames, ok := session.framesForClient(0x08, 98, mustDecodeHexForTest(t, "0000f1346a30ca84010000000f000000010000000000"))
	if !ok {
		t.Fatal("pre-0x2f selected-account 0x0f should receive a synthetic status")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	if len(frames[0].payload) != 23 {
		t.Fatalf("pre-0x2f 0x0f response len = %d, want minimal status", len(frames[0].payload))
	}

	frames, ok = session.framesForClient(0x08, 99, mustDecodeHexForTest(t, "0000f1346a30ca84010000002f000001240000000000024fe00000055000001210000001f00001d9f0000e933008092180003bef0000454780"))
	if !ok {
		t.Fatal("selected-account 0x2f request should be handled by captured fallback")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	frames, ok = session.framesForClient(0x08, 100, mustDecodeHexForTest(t, "0000f1346a30ca84010000000f000000010000000000"))
	if !ok {
		t.Fatal("post-0x2f selected-account 0x0f should receive captured frames")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05, 0x0b})
	if len(frames[0].payload) == 23 {
		t.Fatal("post-0x2f 0x0f response used the minimal status instead of captured frames")
	}
}

func TestCaptureReplaySelectedAccountSynthetic2FStatus(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
	{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca84010000002f000000240000000000024fe00000055000001210000001f00001d9f0000e933008092180003bef0000454780","frame_ts":1.020,"frame_order":12,"frame_offset":40}
	`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountSynthetic2FStatus: true,
		SelectedAccountTerminalMode:      selectedAccountTerminalModeMinimalPollPost15State,
	})
	twoFPayload := mustDecodeHexForTest(t, "0000f1346a30ca84010000002f000001240000000000024fe00000055000001210000001f00001d9f0000e933008092180003bef0000454780")

	frames, ok := session.framesForClient(0x08, 99, twoFPayload)
	if !ok {
		t.Fatal("selected-account 0x2f request should be accepted")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	if !session.selectedAccountPromoted2F {
		t.Fatal("synthetic selected-account 0x2f status did not promote post-0x2f mode")
	}
}

func TestCaptureReplaySelectedAccountPost2FPollsDrainGoldTail(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
	{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca84010000002f000000240000000000024fe00000055000001210000001f00001d9f0000e933008092180003bef0000454780","frame_ts":1.020,"frame_order":12,"frame_offset":40}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":13,"payload_hex":"0000f1346a30ca840100000006000000040000000100000000","frame_ts":1.030,"frame_order":13,"frame_offset":60}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":14,"payload_hex":"0000f1346a30ca840100000015000000040000000200000000","frame_ts":1.040,"frame_order":14,"frame_offset":80}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":15,"payload_hex":"0000f1346a30ca840100000020000000040000000300000000","frame_ts":1.050,"frame_order":15,"frame_offset":100}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":16,"payload_hex":"0000f1346a30ca840100000019000000040000000400000000","frame_ts":1.060,"frame_order":16,"frame_offset":120}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":17,"payload_hex":"0000f1346a30ca840100000025000000040000000500000000","frame_ts":1.070,"frame_order":17,"frame_offset":140}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":18,"payload_hex":"010000f1346a30ca840000000500000006000000001580","frame_ts":1.080,"frame_order":18,"frame_offset":160}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":19,"payload_hex":"0000f1346a30ca84010000000e000000040000000600000000","frame_ts":1.090,"frame_order":19,"frame_offset":180}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":20,"payload_hex":"010000f1346a30ca840000000500000006000000001580","frame_ts":1.100,"frame_order":20,"frame_offset":200}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":21,"payload_hex":"010000f1346a30ca840000000b0000000401020304","frame_ts":1.110,"frame_order":21,"frame_offset":220}
	`)
	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountAllowPost2FPoll: true,
		SelectedAccountTerminalMode:    selectedAccountTerminalModeMinimalPollPost15State,
	})
	twoFPayload := mustDecodeHexForTest(t, "0000f1346a30ca84010000002f000001240000000000024fe00000055000001210000001f00001d9f0000e933008092180003bef0000454780")
	pollPayload := mustDecodeHexForTest(t, "0000f1346a30ca84010000000f000000010000000000")
	live25Payload := mustDecodeHexForTest(t, "0000f1346a30ca840100000025000000040000000500000000")

	frames, ok := session.framesForClient(0x08, 99, twoFPayload)
	if !ok {
		t.Fatal("selected-account 0x2f request should be accepted")
	}
	if len(frames) != 0 {
		t.Fatalf("no-response 0x2f returned %d frames", len(frames))
	}
	if !session.selectedAccountPromoted2F {
		t.Fatal("no-response 0x2f did not promote post-0x2f continuation mode")
	}

	frames, ok = session.framesForClient(0x08, 100, pollPayload)
	if !ok {
		t.Fatal("post-0x2f poll should consume captured no-response 0x06")
	}
	if len(frames) != 0 {
		t.Fatalf("post-0x2f no-response 0x06 returned %d frames", len(frames))
	}

	frames, ok = session.framesForClient(0x08, 101, live25Payload)
	if !ok {
		t.Fatal("post-0x2f live 0x25 should consume captured no-response 0x15")
	}
	if len(frames) != 0 {
		t.Fatalf("post-0x2f no-response 0x15 returned %d frames", len(frames))
	}

	for context := uint32(102); context < 104; context++ {
		frames, ok = session.framesForClient(0x08, context, pollPayload)
		if !ok {
			t.Fatalf("post-0x2f poll context %d should consume captured no-response tail", context)
		}
		if len(frames) != 0 {
			t.Fatalf("post-0x2f no-response tail context %d returned %d frames", context, len(frames))
		}
	}

	frames, ok = session.framesForClient(0x08, 104, pollPayload)
	if !ok {
		t.Fatal("post-0x2f poll should consume captured 0x25 response")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	frames, ok = session.framesForClient(0x08, 105, pollPayload)
	if !ok {
		t.Fatal("post-0x2f poll should consume captured terminal response")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05, 0x0b})
}

func TestCaptureReplaySelectedAccountPollUsesCaptureAfter25Promotion(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
	{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca8401000000250000000400000003","frame_ts":1.020,"frame_order":12,"frame_offset":40}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":13,"payload_hex":"010000f1346a30ca84000000050000000411223344","frame_ts":1.030,"frame_order":13,"frame_offset":60}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":14,"payload_hex":"0000f1346a30ca84010000000f000000010000000000","frame_ts":1.040,"frame_order":14,"frame_offset":80}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":15,"payload_hex":"010000f1346a30ca84000000050000000455667788","frame_ts":1.050,"frame_order":15,"frame_offset":100}
	`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountTerminalMode: selectedAccountTerminalModeMinimalPollPost15State,
	})
	frames, ok := session.framesForClient(0x08, 98, mustDecodeHexForTest(t, "0000f1346a30ca84010000000f000000010000000000"))
	if !ok {
		t.Fatal("pre-0x25 selected-account 0x0f should receive a synthetic status")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	if len(frames[0].payload) != 23 {
		t.Fatalf("pre-0x25 0x0f response len = %d, want minimal status", len(frames[0].payload))
	}

	frames, ok = session.framesForClient(0x08, 99, mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000000400000000"))
	if !ok {
		t.Fatal("selected-account 0x25 request should be handled by captured fallback")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	frames, ok = session.framesForClient(0x08, 100, mustDecodeHexForTest(t, "0000f1346a30ca84010000000f000000010000000000"))
	if !ok {
		t.Fatal("post-0x25 selected-account 0x0f should receive captured frames")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	if got := hex.EncodeToString(frames[0].payload); got != "010000f1346a30ca84000000050000000455667788" {
		t.Fatalf("post-0x25 0x0f response = %s, want captured continuation", got)
	}
}

func TestCaptureReplaySelectedAccountPollPreservesEmptyCaptureRowsAfter25Promotion(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
	{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca8401000000250000000400000003","frame_ts":1.020,"frame_order":12,"frame_offset":40}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":13,"payload_hex":"010000f1346a30ca84000000050000000411223344","frame_ts":1.030,"frame_order":13,"frame_offset":60}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":14,"payload_hex":"0000f1346a30ca8401000000300000000400000003","frame_ts":1.035,"frame_order":14,"frame_offset":80}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":15,"payload_hex":"0000f1346a30ca84010000000f000000010000000000","frame_ts":1.040,"frame_order":15,"frame_offset":100}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":16,"payload_hex":"010000f1346a30ca84000000050000000455667788","frame_ts":1.050,"frame_order":16,"frame_offset":120}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":17,"payload_hex":"0000f1346a30ca84010000000f000000010000000000","frame_ts":1.060,"frame_order":17,"frame_offset":140}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":18,"payload_hex":"0000f1346a30ca84010000000f000000010000000000","frame_ts":1.070,"frame_order":18,"frame_offset":160}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":19,"payload_hex":"010000f1346a30ca84000000050000000499aabbcc","frame_ts":1.080,"frame_order":19,"frame_offset":180}
	`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountTerminalMode: selectedAccountTerminalModeMinimalPollPost15State,
	})
	frames, ok := session.framesForClient(0x08, 99, mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000000400000000"))
	if !ok {
		t.Fatal("selected-account 0x25 request should be handled by captured fallback")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	frames, ok = session.framesForClient(0x08, 100, mustDecodeHexForTest(t, "0000f1346a30ca84010000000f000000010000000000"))
	if !ok {
		t.Fatal("first post-0x25 selected-account 0x0f should receive captured frames")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	if got := hex.EncodeToString(frames[0].payload); got != "010000f1346a30ca84000000050000000455667788" {
		t.Fatalf("first post-0x25 0x0f response = %s, want first captured poll burst", got)
	}
	if !session.selectedAccountPromoted30 {
		t.Fatal("skipped no-response selected-account 0x30 did not mark the 0x30 branch")
	}

	frames, ok = session.framesForClient(0x08, 101, mustDecodeHexForTest(t, "0000f1346a30ca84010000000f000000010000000000"))
	if !ok {
		t.Fatal("second post-0x25 selected-account 0x0f should preserve the captured no-response row")
	}
	if len(frames) != 0 {
		t.Fatalf("second post-0x25 selected-account 0x0f returned %d frames, want captured no-response row", len(frames))
	}

	frames, ok = session.framesForClient(0x08, 102, mustDecodeHexForTest(t, "0000f1346a30ca84010000000f000000010000000000"))
	if !ok {
		t.Fatal("third post-0x25 selected-account 0x0f should receive the next captured poll burst")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	if got := hex.EncodeToString(frames[0].payload); got != "010000f1346a30ca84000000050000000499aabbcc" {
		t.Fatalf("third post-0x25 0x0f response = %s, want next captured poll burst", got)
	}
}

func TestCaptureReplaySelectedAccountExactNoResponse30DefersPremature25AndPreservesPolls(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
	{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca8401000000250000000400000003","frame_ts":1.020,"frame_order":12,"frame_offset":40}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":13,"payload_hex":"010000f1346a30ca84000000050000000411223344","frame_ts":1.030,"frame_order":13,"frame_offset":60}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":14,"payload_hex":"0000f1346a30ca8401000000300000000400000003","frame_ts":1.035,"frame_order":14,"frame_offset":80}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":15,"payload_hex":"0000f1346a30ca84010000000f000000010000000000","frame_ts":1.040,"frame_order":15,"frame_offset":100}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":16,"payload_hex":"010000f1346a30ca84000000050000000455667788","frame_ts":1.050,"frame_order":16,"frame_offset":120}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":17,"payload_hex":"0000f1346a30ca84010000000f000000010000000000","frame_ts":1.060,"frame_order":17,"frame_offset":140}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":18,"payload_hex":"0000f1346a30ca84010000000f000000010000000000","frame_ts":1.070,"frame_order":18,"frame_offset":160}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":19,"payload_hex":"010000f1346a30ca84000000050000000499aabbcc","frame_ts":1.080,"frame_order":19,"frame_offset":180}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":20,"payload_hex":"0000f1346a30ca8401000000250000000400000003","frame_ts":1.090,"frame_order":20,"frame_offset":200}
	`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountTerminalMode: selectedAccountTerminalModeMinimalPollPost15State,
	})
	frames, ok := session.framesForClient(0x08, 99, mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000000400000000"))
	if !ok {
		t.Fatal("selected-account 0x25 request should be handled by captured fallback")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	frames, ok = session.framesForClient(0x08, 100, mustDecodeHexForTest(t, "0000f1346a30ca8401000000300000000400000000"))
	if !ok {
		t.Fatal("exact selected-account 0x30 no-response row should be handled")
	}
	if len(frames) != 0 {
		t.Fatalf("selected-account 0x30 returned %d frames, want captured no-response row", len(frames))
	}
	if !session.selectedAccountPromoted30 {
		t.Fatal("exact no-response selected-account 0x30 did not mark the 0x30 branch")
	}

	frames, ok = session.framesForClient(0x08, 101, mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000000400000000"))
	if !ok {
		t.Fatal("premature post-0x30 selected-account 0x25 should be accepted as a deferred heartbeat")
	}
	if len(frames) != 0 {
		t.Fatalf("premature post-0x30 selected-account 0x25 returned %d frames, want deferred/no response", len(frames))
	}

	frames, ok = session.framesForClient(0x08, 102, mustDecodeHexForTest(t, "0000f1346a30ca84010000000f000000010000000000"))
	if !ok {
		t.Fatal("first real post-0x30 selected-account 0x0f should still receive captured poll frames")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	if got := hex.EncodeToString(frames[0].payload); got != "010000f1346a30ca84000000050000000455667788" {
		t.Fatalf("first preserved poll response = %s, want first captured poll response", got)
	}

	frames, ok = session.framesForClient(0x08, 103, mustDecodeHexForTest(t, "0000f1346a30ca84010000000f000000010000000000"))
	if !ok {
		t.Fatal("second real post-0x30 selected-account 0x0f should preserve captured no-response row")
	}
	if len(frames) != 0 {
		t.Fatalf("second preserved poll returned %d frames, want captured no-response row", len(frames))
	}

	frames, ok = session.framesForClient(0x08, 104, mustDecodeHexForTest(t, "0000f1346a30ca84010000000f000000010000000000"))
	if !ok {
		t.Fatal("third real post-0x30 selected-account 0x0f should still receive captured poll frames")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	if got := hex.EncodeToString(frames[0].payload); got != "010000f1346a30ca84000000050000000499aabbcc" {
		t.Fatalf("third preserved poll response = %s, want third captured poll response", got)
	}
}

func TestCaptureReplaySelectedAccountShort15ThenPost30HeartbeatPreservesPolls(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
	{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca8401000000250000000400000003","frame_ts":1.020,"frame_order":12,"frame_offset":40}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":13,"payload_hex":"010000f1346a30ca84000000050000000411223344","frame_ts":1.030,"frame_order":13,"frame_offset":60}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":14,"payload_hex":"0000f1346a30ca8401000000300000000400000003","frame_ts":1.035,"frame_order":14,"frame_offset":80}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":15,"payload_hex":"010000f1346a30ca840000001200000004aabbccdd","frame_ts":1.036,"frame_order":15,"frame_offset":100}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":16,"payload_hex":"0000f1346a30ca84010000000f000000010000000000","frame_ts":1.040,"frame_order":16,"frame_offset":120}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":17,"payload_hex":"010000f1346a30ca84000000050000000455667788","frame_ts":1.050,"frame_order":17,"frame_offset":140}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":18,"payload_hex":"0000f1346a30ca8401000000250000000400000003","frame_ts":1.060,"frame_order":18,"frame_offset":160}
	`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountTerminalMode: selectedAccountTerminalModeMinimalPollPost15State,
	})
	initial25 := mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000000400000003")
	frames, ok := session.framesForClient(0x08, 99, initial25)
	if !ok {
		t.Fatal("selected-account 0x25 request should be handled by captured fallback")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	frames, ok = session.framesForClient(0x08, 100, mustDecodeHexForTest(t, "0000f1346a30ca8401000000150000000a00000000c40003c4dda8b71ca000"))
	if !ok {
		t.Fatal("extra pre-0x30 short selected-account 0x15 should be accepted without consuming 0x30")
	}
	if len(frames) != 0 {
		t.Fatalf("extra pre-0x30 short 0x15 returned %d frames, want deferred/no response", len(frames))
	}

	frames, ok = session.framesForClient(0x08, 101, mustDecodeHexForTest(t, "0000f1346a30ca8401000000300000000400000003"))
	if !ok {
		t.Fatal("captured selected-account 0x30 should remain available after short 0x15")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x12})
	if !session.selectedAccountPromoted30 {
		t.Fatal("responding selected-account 0x30 did not mark the post-0x30 branch")
	}

	frames, ok = session.framesForClient(0x08, 102, initial25)
	if !ok {
		t.Fatal("post-0x30 selected-account 0x25 heartbeat should be accepted without consuming polls")
	}
	if len(frames) != 0 {
		t.Fatalf("post-0x30 selected-account 0x25 returned %d frames, want deferred/no response", len(frames))
	}

	frames, ok = session.framesForClient(0x08, 103, mustDecodeHexForTest(t, "0000f1346a30ca84010000000f000000010000000000"))
	if !ok {
		t.Fatal("real post-0x30 selected-account 0x0f should still receive captured poll response")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	if got := hex.EncodeToString(frames[0].payload); got != "010000f1346a30ca84000000050000000455667788" {
		t.Fatalf("preserved poll response = %s, want captured poll response", got)
	}
}

func TestCaptureReplaySelectedAccountPost30NoResponse25ConsumesShapeCompatibleHeartbeat(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
	{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca8401000000250000000400000003","frame_ts":1.020,"frame_order":12,"frame_offset":40}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":13,"payload_hex":"010000f1346a30ca84000000050000000411223344","frame_ts":1.030,"frame_order":13,"frame_offset":60}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":14,"payload_hex":"0000f1346a30ca8401000000300000000400000003","frame_ts":1.035,"frame_order":14,"frame_offset":80}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":15,"payload_hex":"0000f1346a30ca8401000000250000001011111111222222223333333344444444","frame_ts":1.040,"frame_order":15,"frame_offset":100}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":16,"payload_hex":"0000f1346a30ca84010000000f000000010000000000","frame_ts":1.050,"frame_order":16,"frame_offset":120}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":17,"payload_hex":"010000f1346a30ca84000000050000000455667788","frame_ts":1.060,"frame_order":17,"frame_offset":140}
	`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountPost30NoResponse25: true,
		SelectedAccountTerminalMode:       selectedAccountTerminalModeMinimalPollPost15State,
	})
	frames, ok := session.framesForClient(0x08, 99, mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000000400000000"))
	if !ok {
		t.Fatal("selected-account 0x25 request should be handled by captured fallback")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	frames, ok = session.framesForClient(0x08, 100, mustDecodeHexForTest(t, "0000f1346a30ca8401000000300000000400000000"))
	if !ok {
		t.Fatal("selected-account 0x30 no-response row should be handled")
	}
	if len(frames) != 0 {
		t.Fatalf("selected-account 0x30 returned %d frames, want captured no-response row", len(frames))
	}
	if !session.selectedAccountPromoted30 {
		t.Fatal("selected-account 0x30 did not mark the post-0x30 branch")
	}

	frames, ok = session.framesForClient(0x08, 101, mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000001000000000222222223333333344444444"))
	if !ok {
		t.Fatal("shape-compatible post-0x30 selected-account 0x25 should consume captured no-response row")
	}
	if len(frames) != 0 {
		t.Fatalf("shape-compatible post-0x30 selected-account 0x25 returned %d frames, want captured no-response row", len(frames))
	}

	frames, ok = session.framesForClient(0x08, 102, mustDecodeHexForTest(t, "0000f1346a30ca84010000000f000000010000000000"))
	if !ok {
		t.Fatal("post-consume selected-account 0x0f should remain aligned")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	if got := hex.EncodeToString(frames[0].payload); got != "010000f1346a30ca84000000050000000455667788" {
		t.Fatalf("post-consume poll response = %s, want captured poll response", got)
	}
}

func TestCaptureReplaySelectedAccountReady25PromotesCapturedMembershipContinuation(t *testing.T) {
	trailer := []byte{0x01, 0x1c, 0x9d, 0xc5}
	captured25 := selectedAccountRequestPayloadForTest(0x25, bytes.Repeat([]byte{0xa5}, 1311), trailer)
	live25 := selectedAccountRequestPayloadForTest(0x25, bytes.Repeat([]byte{0xb6}, 1311), trailer)
	conn := &capturedBAPConnection{events: []capturedBAPFrame{
		{direction: "client_to_server", frameKind: 1, id: 0x08, context: 20, payload: captured25},
		{direction: "client_to_server", frameKind: 1, id: 0x08, context: 21, payload: selectedAccountRequestPayloadForTest(0x24, []byte{0x00, 0x00, 0x00, 0x03}, nil)},
		{direction: "client_to_server", frameKind: 1, id: 0x08, context: 22, payload: selectedAccountRequestPayloadForTest(0x13, []byte{0x00, 0x00, 0x00, 0x03}, nil)},
		{direction: "client_to_server", frameKind: 1, id: 0x08, context: 23, payload: selectedAccountRequestPayloadForTest(0x15, bytes.Repeat([]byte{0xc7}, 13), nil)},
		{direction: "server_to_client", frameKind: 1, id: 0x09, context: 30, payload: selectedAccountResponsePayloadForTest(0x0b, 1694)},
		{direction: "server_to_client", frameKind: 1, id: 0x09, context: 31, payload: selectedAccountResponsePayloadForTest(0x01, 351)},
		{direction: "server_to_client", frameKind: 1, id: 0x09, context: 32, payload: selectedAccountResponsePayloadForTest(0x02, 5)},
	}}
	session := &captureReplaySession{
		capture:                                  &captureReplay{},
		conn:                                     conn,
		selectedAccountPromoted25:                true,
		selectedAccountPromoted30:                true,
		selectedAccountAllow25Across24To15:       true,
		selectedAccountTerminalMode:              selectedAccountTerminalModeMinimalPollPost15State,
		selectedAccountDeferredShort15EventIndex: -1,
		selectedAccountDeferred24EventIndex:      -1,
	}

	frames, ok := session.framesForClient(0x08, 50, live25)
	if !ok {
		t.Fatal("ready selected-account 0x25 should promote the captured membership continuation")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x0b, 0x01, 0x02})
	if session.eventIndex != len(conn.events) {
		t.Fatalf("promoted membership eventIndex=%d, want %d", session.eventIndex, len(conn.events))
	}
}

func TestCaptureReplaySelectedAccountExactNoResponse30PromotesPremature25ToContinuation15(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
	{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca8401000000250000000400000003","frame_ts":1.020,"frame_order":12,"frame_offset":40}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":13,"payload_hex":"010000f1346a30ca84000000050000000411223344","frame_ts":1.030,"frame_order":13,"frame_offset":60}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":14,"payload_hex":"0000f1346a30ca8401000000300000000400000003","frame_ts":1.035,"frame_order":14,"frame_offset":80}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":15,"payload_hex":"0000f1346a30ca84010000000f000000010000000000","frame_ts":1.040,"frame_order":15,"frame_offset":100}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":16,"payload_hex":"010000f1346a30ca84000000050000000455667788","frame_ts":1.050,"frame_order":16,"frame_offset":120}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":17,"payload_hex":"0000f1346a30ca84010000000f000000010000000000","frame_ts":1.060,"frame_order":17,"frame_offset":140}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":18,"payload_hex":"0000f1346a30ca84010000000f000000010000000000","frame_ts":1.070,"frame_order":18,"frame_offset":160}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":19,"payload_hex":"010000f1346a30ca84000000050000000499aabbcc","frame_ts":1.080,"frame_order":19,"frame_offset":180}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":20,"payload_hex":"0000f1346a30ca8401000000250000000400000003","frame_ts":1.090,"frame_order":20,"frame_offset":200}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":21,"payload_hex":"0000f1346a30ca8401000000240000000400000000","frame_ts":1.100,"frame_order":21,"frame_offset":220}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":23,"payload_hex":"0000f1346a30ca840100000015000000020000","frame_ts":1.120,"frame_order":23,"frame_offset":260}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":24,"payload_hex":"010000f1346a30ca840000000000000004aaaabbbb","frame_ts":1.130,"frame_order":24,"frame_offset":280}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":25,"payload_hex":"010000f1346a30ca840000000b00000004ccccdddd","frame_ts":1.131,"frame_order":25,"frame_offset":300}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":26,"payload_hex":"010000f1346a30ca840000000100000004eeeeffff","frame_ts":1.132,"frame_order":26,"frame_offset":320}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":27,"payload_hex":"010000f1346a30ca84000000020000000401020304","frame_ts":1.133,"frame_order":27,"frame_offset":340}
	`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountAllow25Across24To15: true,
		SelectedAccountTerminalMode:        selectedAccountTerminalModeMinimalPollPost15State,
	})
	initial25 := mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000000400000000")
	frames, ok := session.framesForClient(0x08, 99, initial25)
	if !ok {
		t.Fatal("selected-account 0x25 request should be handled by captured fallback")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	frames, ok = session.framesForClient(0x08, 100, mustDecodeHexForTest(t, "0000f1346a30ca8401000000300000000400000000"))
	if !ok {
		t.Fatal("exact selected-account 0x30 no-response row should be handled")
	}
	if len(frames) != 0 {
		t.Fatalf("selected-account 0x30 returned %d frames, want captured no-response row", len(frames))
	}

	frames, ok = session.framesForClient(0x08, 101, initial25)
	if !ok {
		t.Fatal("premature post-0x30 selected-account 0x25 should be promoted to captured 0x15 continuation")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x00, 0x0b, 0x01, 0x02})
	if got := hex.EncodeToString(frames[0].payload); got == "010000f1346a30ca84000000050000000455667788" {
		t.Fatal("post-0x30 0x25 returned the earlier poll status instead of the 0x15 continuation burst")
	}
}

func TestCaptureReplaySelectedAccountExactNoResponse30DefersPremature25AndPreservesContinuation15(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
	{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca8401000000250000000400000003","frame_ts":1.020,"frame_order":12,"frame_offset":40}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":13,"payload_hex":"010000f1346a30ca84000000050000000411223344","frame_ts":1.030,"frame_order":13,"frame_offset":60}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":14,"payload_hex":"0000f1346a30ca8401000000300000000400000003","frame_ts":1.035,"frame_order":14,"frame_offset":80}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":15,"payload_hex":"0000f1346a30ca84010000000f000000010000000000","frame_ts":1.040,"frame_order":15,"frame_offset":100}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":16,"payload_hex":"010000f1346a30ca84000000050000000455667788","frame_ts":1.050,"frame_order":16,"frame_offset":120}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":17,"payload_hex":"0000f1346a30ca84010000000f000000010000000000","frame_ts":1.060,"frame_order":17,"frame_offset":140}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":18,"payload_hex":"0000f1346a30ca84010000000f000000010000000000","frame_ts":1.070,"frame_order":18,"frame_offset":160}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":19,"payload_hex":"010000f1346a30ca84000000050000000499aabbcc","frame_ts":1.080,"frame_order":19,"frame_offset":180}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":20,"payload_hex":"0000f1346a30ca8401000000250000000400000003","frame_ts":1.090,"frame_order":20,"frame_offset":200}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":21,"payload_hex":"0000f1346a30ca8401000000240000000400000000","frame_ts":1.100,"frame_order":21,"frame_offset":220}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":22,"payload_hex":"0000f1346a30ca8401000000130000000400000000","frame_ts":1.110,"frame_order":22,"frame_offset":240}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":23,"payload_hex":"0000f1346a30ca840100000015000000020000","frame_ts":1.120,"frame_order":23,"frame_offset":260}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":24,"payload_hex":"010000f1346a30ca840000000000000004aaaabbbb","frame_ts":1.130,"frame_order":24,"frame_offset":280}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":25,"payload_hex":"010000f1346a30ca840000000b00000004ccccdddd","frame_ts":1.131,"frame_order":25,"frame_offset":300}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":26,"payload_hex":"010000f1346a30ca840000000100000004eeeeffff","frame_ts":1.132,"frame_order":26,"frame_offset":320}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":27,"payload_hex":"010000f1346a30ca84000000020000000401020304","frame_ts":1.133,"frame_order":27,"frame_offset":340}
	`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountTerminalMode: selectedAccountTerminalModeMinimalPollPost15State,
	})
	initial25 := mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000000400000000")
	frames, ok := session.framesForClient(0x08, 99, initial25)
	if !ok {
		t.Fatal("selected-account 0x25 request should be handled by captured fallback")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	frames, ok = session.framesForClient(0x08, 100, mustDecodeHexForTest(t, "0000f1346a30ca8401000000300000000400000000"))
	if !ok {
		t.Fatal("exact selected-account 0x30 no-response row should be handled")
	}
	if len(frames) != 0 {
		t.Fatalf("selected-account 0x30 returned %d frames, want captured no-response row", len(frames))
	}

	frames, ok = session.framesForClient(0x08, 101, initial25)
	if !ok {
		t.Fatal("premature post-0x30 selected-account 0x25 should be accepted as a deferred heartbeat")
	}
	if len(frames) != 0 {
		t.Fatalf("premature post-0x30 selected-account 0x25 returned %d frames, want deferred/no response", len(frames))
	}

	pollPayload := mustDecodeHexForTest(t, "0000f1346a30ca84010000000f000000010000000000")
	frames, ok = session.framesForClient(0x08, 102, pollPayload)
	if !ok {
		t.Fatal("first preserved selected-account 0x0f poll should be handled")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	if got := hex.EncodeToString(frames[0].payload); got != "010000f1346a30ca84000000050000000455667788" {
		t.Fatalf("first preserved poll response = %s, want first captured poll response", got)
	}

	frames, ok = session.framesForClient(0x08, 103, pollPayload)
	if !ok {
		t.Fatal("second preserved selected-account 0x0f poll should preserve captured no-response row")
	}
	if len(frames) != 0 {
		t.Fatalf("second preserved poll returned %d frames, want captured no-response row", len(frames))
	}

	frames, ok = session.framesForClient(0x08, 104, pollPayload)
	if !ok {
		t.Fatal("third preserved selected-account 0x0f poll should be handled")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	if got := hex.EncodeToString(frames[0].payload); got != "010000f1346a30ca84000000050000000499aabbcc" {
		t.Fatalf("third preserved poll response = %s, want third captured poll response", got)
	}

	branchRows := []struct {
		context uint32
		payload string
	}{
		{context: 105, payload: "0000f1346a30ca8401000000250000000400000000"},
		{context: 106, payload: "0000f1346a30ca8401000000240000000400000000"},
		{context: 107, payload: "0000f1346a30ca8401000000130000000400000000"},
	}
	for _, branchRow := range branchRows {
		frames, ok = session.framesForClient(0x08, branchRow.context, mustDecodeHexForTest(t, branchRow.payload))
		if !ok {
			t.Fatalf("captured branch row context %d should be handled", branchRow.context)
		}
		if len(frames) != 0 {
			t.Fatalf("captured branch row context %d returned %d frames, want no-response row", branchRow.context, len(frames))
		}
	}

	frames, ok = session.framesForClient(0x08, 108, mustDecodeHexForTest(t, "0000f1346a30ca840100000015000000020000"))
	if !ok {
		t.Fatal("captured 0x15 continuation should remain available for matching live 0x15")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x00, 0x0b, 0x01, 0x02})
	if got := hex.EncodeToString(frames[0].payload); got != "010000f1346a30ca840000000000000004aaaabbbb" {
		t.Fatalf("preserved 0x15 continuation response = %s, want captured 0x15 response", got)
	}
}

func TestCaptureReplaySelectedAccountPollDoesNotScanAcrossBranchRowsAfter25Promotion(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
	{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca8401000000250000000400000003","frame_ts":1.020,"frame_order":12,"frame_offset":40}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":13,"payload_hex":"010000f1346a30ca84000000050000000411223344","frame_ts":1.030,"frame_order":13,"frame_offset":60}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":14,"payload_hex":"0000f1346a30ca8401000000300000000400000003","frame_ts":1.035,"frame_order":14,"frame_offset":80}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":15,"payload_hex":"0000f1346a30ca84010000000f000000010000000000","frame_ts":1.040,"frame_order":15,"frame_offset":100}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":16,"payload_hex":"010000f1346a30ca84000000050000000455667788","frame_ts":1.050,"frame_order":16,"frame_offset":120}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":17,"payload_hex":"0000f1346a30ca84010000000f000000010000000000","frame_ts":1.060,"frame_order":17,"frame_offset":140}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":18,"payload_hex":"0000f1346a30ca84010000000f000000010000000000","frame_ts":1.070,"frame_order":18,"frame_offset":160}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":19,"payload_hex":"010000f1346a30ca84000000050000000499aabbcc","frame_ts":1.080,"frame_order":19,"frame_offset":180}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":20,"payload_hex":"0000f1346a30ca8401000000250000000400000000","frame_ts":1.090,"frame_order":20,"frame_offset":200}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":21,"payload_hex":"0000f1346a30ca8401000000240000000400000000","frame_ts":1.100,"frame_order":21,"frame_offset":220}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":22,"payload_hex":"0000f1346a30ca84010000000f000000010000000000","frame_ts":1.110,"frame_order":22,"frame_offset":240}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":23,"payload_hex":"010000f1346a30ca840000000500000004ddeeff00","frame_ts":1.120,"frame_order":23,"frame_offset":260}
	`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountTerminalMode: selectedAccountTerminalModeMinimalPollPost15State,
	})
	pollPayload := mustDecodeHexForTest(t, "0000f1346a30ca84010000000f000000010000000000")
	branch25Payload := mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000000400000000")

	frames, ok := session.framesForClient(0x08, 99, branch25Payload)
	if !ok {
		t.Fatal("selected-account 0x25 request should be handled by captured fallback")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	pollCases := []struct {
		context uint32
		wantHex string
	}{
		{context: 100, wantHex: "010000f1346a30ca84000000050000000455667788"},
		{context: 102, wantHex: "010000f1346a30ca84000000050000000499aabbcc"},
	}
	for _, pollCase := range pollCases {
		frames, ok = session.framesForClient(0x08, pollCase.context, pollPayload)
		if !ok {
			t.Fatalf("selected-account 0x0f context %d should be handled", pollCase.context)
		}
		assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
		if got := hex.EncodeToString(frames[0].payload); got != pollCase.wantHex {
			t.Fatalf("selected-account 0x0f context %d response = %s, want %s", pollCase.context, got, pollCase.wantHex)
		}
		if pollCase.context == 100 {
			frames, ok = session.framesForClient(0x08, 101, pollPayload)
			if !ok {
				t.Fatal("second selected-account 0x0f should preserve captured no-response row")
			}
			if len(frames) != 0 {
				t.Fatalf("second selected-account 0x0f returned %d frames, want no-response row", len(frames))
			}
		}
	}

	frames, ok = session.framesForClient(0x08, 103, pollPayload)
	if !ok {
		t.Fatal("extra selected-account 0x0f at branch boundary should be handled as no-response")
	}
	if len(frames) != 0 {
		t.Fatalf("extra selected-account 0x0f returned %d frames, want no-response at branch boundary", len(frames))
	}

	frames, ok = session.framesForClient(0x08, 104, branch25Payload)
	if !ok {
		t.Fatal("branch selected-account 0x25 should remain available after extra poll")
	}
	if len(frames) != 0 {
		t.Fatalf("branch selected-account 0x25 returned %d frames, want captured no-response row", len(frames))
	}
}

func TestCaptureReplaySelectedAccount25ConsumesPendingNoResponse24(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
	{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca8401000000250000000400000003","frame_ts":1.020,"frame_order":12,"frame_offset":40}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":13,"payload_hex":"010000f1346a30ca84000000050000000411223344","frame_ts":1.030,"frame_order":13,"frame_offset":60}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":14,"payload_hex":"0000f1346a30ca8401000000240000000400000000","frame_ts":1.040,"frame_order":14,"frame_offset":80}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":15,"payload_hex":"0000f1346a30ca8401000000250000000400000000","frame_ts":1.050,"frame_order":15,"frame_offset":100}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":16,"payload_hex":"010000f1346a30ca840000000b0000000455667788","frame_ts":1.060,"frame_order":16,"frame_offset":120}
	`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountTerminalMode: selectedAccountTerminalModeMinimalPollPost15State,
	})
	branch25Payload := mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000000400000000")

	frames, ok := session.framesForClient(0x08, 99, branch25Payload)
	if !ok {
		t.Fatal("initial selected-account 0x25 should be handled by captured fallback")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	if got := hex.EncodeToString(frames[0].payload); got != "010000f1346a30ca84000000050000000411223344" {
		t.Fatalf("initial selected-account 0x25 response = %s, want first captured response", got)
	}

	frames, ok = session.framesForClient(0x08, 100, branch25Payload)
	if !ok {
		t.Fatal("extra selected-account 0x25 at captured 0x24 boundary should be handled")
	}
	if len(frames) != 0 {
		t.Fatalf("extra selected-account 0x25 returned %d frames, want captured no-response 0x24 boundary", len(frames))
	}

}

func TestCaptureReplaySelectedAccount25CanConsumeResponding24AfterPromotion(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
	{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca8401000000250000000400000003","frame_ts":1.020,"frame_order":12,"frame_offset":40}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":13,"payload_hex":"010000f1346a30ca84000000050000000411223344","frame_ts":1.030,"frame_order":13,"frame_offset":60}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":14,"payload_hex":"0000f1346a30ca8401000000240000000400000000","frame_ts":1.040,"frame_order":14,"frame_offset":80}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":15,"payload_hex":"010000f1346a30ca840000000500000004aabbccdd","frame_ts":1.050,"frame_order":15,"frame_offset":100}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":16,"payload_hex":"0000f1346a30ca8401000000240000000400000000","frame_ts":1.060,"frame_order":16,"frame_offset":120}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":17,"payload_hex":"0000f1346a30ca8401000000250000000400000000","frame_ts":1.070,"frame_order":17,"frame_offset":140}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":18,"payload_hex":"010000f1346a30ca84000000050000000455667788","frame_ts":1.080,"frame_order":18,"frame_offset":160}
	`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountTerminalMode: selectedAccountTerminalModeMinimalPollPost15State,
	})
	branch25Payload := mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000000400000000")

	frames, ok := session.framesForClient(0x08, 99, branch25Payload)
	if !ok {
		t.Fatal("initial selected-account 0x25 should be handled by captured fallback")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	frames, ok = session.framesForClient(0x08, 100, branch25Payload)
	if !ok {
		t.Fatal("promoted selected-account 0x25 should consume responding captured 0x24")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	if got := hex.EncodeToString(frames[0].payload); got != "010000f1346a30ca840000000500000004aabbccdd" {
		t.Fatalf("promoted selected-account 0x25 response = %s, want captured 0x24 response", got)
	}

	frames, ok = session.framesForClient(0x08, 101, branch25Payload)
	if !ok {
		t.Fatal("extra selected-account 0x25 at no-response 0x24 boundary should be handled")
	}
	if len(frames) != 0 {
		t.Fatalf("extra selected-account 0x25 returned %d frames, want captured no-response 0x24 boundary", len(frames))
	}

}

func TestCaptureReplaySelectedAccount25DoesNotStepAcrossPending24ToResponding15(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
	{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca8401000000250000000400000003","frame_ts":1.020,"frame_order":12,"frame_offset":40}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":13,"payload_hex":"010000f1346a30ca84000000050000000411223344","frame_ts":1.030,"frame_order":13,"frame_offset":60}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":14,"payload_hex":"0000f1346a30ca8401000000240000000400000000","frame_ts":1.040,"frame_order":14,"frame_offset":80}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":15,"payload_hex":"0000f1346a30ca840100000015000000020000","frame_ts":1.050,"frame_order":15,"frame_offset":100}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":16,"payload_hex":"010000f1346a30ca840000000500000004aabbccdd","frame_ts":1.060,"frame_order":16,"frame_offset":120}
	`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountTerminalMode: selectedAccountTerminalModeMinimalPollPost15State,
	})
	branch25Payload := mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000000400000000")
	branch15Payload := mustDecodeHexForTest(t, "0000f1346a30ca840100000015000000020000")

	frames, ok := session.framesForClient(0x08, 99, branch25Payload)
	if !ok {
		t.Fatal("initial selected-account 0x25 should be handled by captured fallback")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	frames, ok = session.framesForClient(0x08, 100, branch25Payload)
	if !ok {
		t.Fatal("promoted selected-account 0x25 should consume pending captured no-response 0x24")
	}
	if len(frames) != 0 {
		t.Fatalf("promoted selected-account 0x25 returned %d frames, want captured no-response 0x24 boundary", len(frames))
	}

	frames, ok = session.framesForClient(0x08, 101, branch15Payload)
	if !ok {
		t.Fatal("following selected-account 0x15 should receive the captured 0x15 response")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	if got := hex.EncodeToString(frames[0].payload); got != "010000f1346a30ca840000000500000004aabbccdd" {
		t.Fatalf("following selected-account 0x15 response = %s, want captured 0x15 response", got)
	}
}

func TestCaptureReplaySelectedAccount25CanStepAcrossPending24ToResponding15WhenEnabled(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
	{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca8401000000250000000400000003","frame_ts":1.020,"frame_order":12,"frame_offset":40}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":13,"payload_hex":"010000f1346a30ca84000000050000000411223344","frame_ts":1.030,"frame_order":13,"frame_offset":60}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":14,"payload_hex":"0000f1346a30ca8401000000240000000400000000","frame_ts":1.040,"frame_order":14,"frame_offset":80}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":15,"payload_hex":"0000f1346a30ca840100000015000000020000","frame_ts":1.050,"frame_order":15,"frame_offset":100}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":16,"payload_hex":"010000f1346a30ca840000000500000004aabbccdd","frame_ts":1.060,"frame_order":16,"frame_offset":120}
	`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountAllow25Across24To15: true,
		SelectedAccountTerminalMode:        selectedAccountTerminalModeMinimalPollPost15State,
	})
	branch25Payload := mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000000400000000")

	frames, ok := session.framesForClient(0x08, 99, branch25Payload)
	if !ok {
		t.Fatal("initial selected-account 0x25 should be handled by captured fallback")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	frames, ok = session.framesForClient(0x08, 100, branch25Payload)
	if !ok {
		t.Fatal("promoted selected-account 0x25 should consume the following captured 0x15 response when enabled")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	if got := hex.EncodeToString(frames[0].payload); got != "010000f1346a30ca840000000500000004aabbccdd" {
		t.Fatalf("promoted selected-account 0x25 response = %s, want captured 0x15 response", got)
	}
}

func TestCaptureReplaySelectedAccount25CrossCanAppendNextContinuationExchange(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
	{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca8401000000250000000400000003","frame_ts":1.020,"frame_order":12,"frame_offset":40}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":13,"payload_hex":"010000f1346a30ca84000000050000000411223344","frame_ts":1.030,"frame_order":13,"frame_offset":60}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":14,"payload_hex":"0000f1346a30ca8401000000240000000400000000","frame_ts":1.040,"frame_order":14,"frame_offset":80}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":15,"payload_hex":"0000f1346a30ca840100000015000000020000","frame_ts":1.050,"frame_order":15,"frame_offset":100}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":16,"payload_hex":"010000f1346a30ca840000000500000004aabbccdd","frame_ts":1.060,"frame_order":16,"frame_offset":120}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":17,"payload_hex":"0000f1346a30ca8401000000240000000400000000","frame_ts":1.070,"frame_order":17,"frame_offset":140}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":18,"payload_hex":"010000f1346a30ca84000000050000000455667788","frame_ts":1.080,"frame_order":18,"frame_offset":160}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":19,"payload_hex":"0000f1346a30ca84010000000f000000010000000000","frame_ts":1.090,"frame_order":19,"frame_offset":180}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":20,"payload_hex":"010000f1346a30ca84000000050000000499aabbcc","frame_ts":1.100,"frame_order":20,"frame_offset":200}
	`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountAllow25Across24To15:              true,
		SelectedAccount25CrossContinuationExchangeLimit: 1,
		SelectedAccountTerminalMode:                     selectedAccountTerminalModeMinimalPollPost15State,
	})
	branch25Payload := mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000000400000000")

	frames, ok := session.framesForClient(0x08, 99, branch25Payload)
	if !ok {
		t.Fatal("initial selected-account 0x25 should be handled by captured fallback")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	frames, ok = session.framesForClient(0x08, 100, branch25Payload)
	if !ok {
		t.Fatal("promoted selected-account 0x25 should consume the captured 0x15 and append one continuation exchange")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05, 0x05})
	if got := hex.EncodeToString(frames[0].payload); got != "010000f1346a30ca840000000500000004aabbccdd" {
		t.Fatalf("bridged selected-account 0x15 response = %s, want captured 0x15 branch", got)
	}
	if got := hex.EncodeToString(frames[1].payload); got != "010000f1346a30ca84000000050000000455667788" {
		t.Fatalf("appended selected-account continuation = %s, want captured 0x24 response", got)
	}

	frames, ok = session.framesForClient(0x08, 101, mustDecodeHexForTest(t, "0000f1346a30ca84010000000f000000010000000000"))
	if !ok {
		t.Fatal("following selected-account 0x0f should remain reachable")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	if got := hex.EncodeToString(frames[0].payload); got != "010000f1346a30ca84000000050000000499aabbcc" {
		t.Fatalf("following selected-account 0x0f response = %s, want captured poll response", got)
	}
}

func TestCaptureReplaySelectedAccount25CrossDrainModeAppendsContinuationBeforeTerminal(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
	{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca8401000000250000000400000003","frame_ts":1.020,"frame_order":12,"frame_offset":40}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":13,"payload_hex":"010000f1346a30ca84000000050000000411223344","frame_ts":1.030,"frame_order":13,"frame_offset":60}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":14,"payload_hex":"0000f1346a30ca8401000000240000000400000000","frame_ts":1.040,"frame_order":14,"frame_offset":80}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":15,"payload_hex":"0000f1346a30ca840100000015000000020000","frame_ts":1.050,"frame_order":15,"frame_offset":100}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":16,"payload_hex":"010000f1346a30ca840000000500000004aabbccdd","frame_ts":1.060,"frame_order":16,"frame_offset":120}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":17,"payload_hex":"0000f1346a30ca8401000000060000000401020304","frame_ts":1.070,"frame_order":17,"frame_offset":140}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":18,"payload_hex":"010000f1346a30ca840000000b0000000455667788","frame_ts":1.080,"frame_order":18,"frame_offset":160}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":19,"payload_hex":"0000f1346a30ca8401000000060000000405060708","frame_ts":1.090,"frame_order":19,"frame_offset":180}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":20,"payload_hex":"0000f1346a30ca84010000001200000004090a0b0c","frame_ts":1.100,"frame_order":20,"frame_offset":200}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":21,"payload_hex":"010000f1346a30ca84000000050000000499aabbcc","frame_ts":1.110,"frame_order":21,"frame_offset":220}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":22,"payload_hex":"0000f1346a30ca84010000000e000000140000000000000000000000030000000000000000","frame_ts":1.120,"frame_order":22,"frame_offset":240}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":23,"payload_hex":"010000f1346a30ca840000000500000004deadbeef","frame_ts":1.130,"frame_order":23,"frame_offset":260}
	`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountAllow25Across24To15:              true,
		SelectedAccount25CrossContinuationExchangeLimit: 1,
		SelectedAccountTerminalMode:                     selectedAccountTerminalModeMinimalPollPost15StateDrain,
	})
	branch25Payload := mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000000400000000")

	frames, ok := session.framesForClient(0x08, 99, branch25Payload)
	if !ok {
		t.Fatal("initial selected-account 0x25 should be handled by captured fallback")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	frames, ok = session.framesForClient(0x08, 100, branch25Payload)
	if !ok {
		t.Fatal("promoted selected-account 0x25 should consume branch and append continuation")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05, 0x0b, 0x05})
	if got := hex.EncodeToString(frames[0].payload); got != "010000f1346a30ca840000000500000004aabbccdd" {
		t.Fatalf("bridged selected-account 0x15 response = %s, want captured 0x15 branch", got)
	}
	if got := hex.EncodeToString(frames[1].payload); got != "010000f1346a30ca840000000b0000000455667788" {
		t.Fatalf("drained selected-account continuation response = %s, want captured 0x06 response", got)
	}
	if got := hex.EncodeToString(frames[2].payload); got != "010000f1346a30ca84000000050000000499aabbcc" {
		t.Fatalf("drained selected-account setup response = %s, want captured 0x12 response", got)
	}
	if session.eventIndex < 0 || session.eventIndex >= len(session.conn.events) {
		t.Fatalf("eventIndex = %d, want captured terminal boundary", session.eventIndex)
	}
	if got := capturedSelectedAccountRequestKind(session.conn.events[session.eventIndex].payload); got != 0x0e {
		t.Fatalf("eventIndex kind = 0x%02x, want captured terminal 0x0e", got)
	}
}

func TestCaptureReplaySelectedAccount25DoesNotCrossPending24To15AfterLive15Seen(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
	{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca8401000000250000000400000003","frame_ts":1.020,"frame_order":12,"frame_offset":40}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":13,"payload_hex":"010000f1346a30ca84000000050000000411223344","frame_ts":1.030,"frame_order":13,"frame_offset":60}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":14,"payload_hex":"0000f1346a30ca8401000000150000000d00000000a83302393b8b00000030c40560","frame_ts":1.040,"frame_order":14,"frame_offset":80}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":15,"payload_hex":"0000f1346a30ca8401000000240000000400000000","frame_ts":1.050,"frame_order":15,"frame_offset":100}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":16,"payload_hex":"0000f1346a30ca840100000015000000020000","frame_ts":1.060,"frame_order":16,"frame_offset":120}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":17,"payload_hex":"010000f1346a30ca840000000500000004aabbccdd","frame_ts":1.070,"frame_order":17,"frame_offset":140}
	`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountAllow25Across24To15: true,
		SelectedAccountTerminalMode:        selectedAccountTerminalModeMinimalPollPost15State,
	})
	branch25Payload := mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000000400000000")
	seen15Payload := mustDecodeHexForTest(t, "0000f1346a30ca8401000000150000000d00000000a83302393b8b00000030c40560")
	responding15Payload := mustDecodeHexForTest(t, "0000f1346a30ca840100000015000000020000")

	frames, ok := session.framesForClient(0x08, 99, branch25Payload)
	if !ok {
		t.Fatal("initial selected-account 0x25 should be handled")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	frames, ok = session.framesForClient(0x08, 100, seen15Payload)
	if !ok {
		t.Fatal("live selected-account 0x15 should consume the captured no-response row")
	}
	if len(frames) != 0 {
		t.Fatalf("live selected-account 0x15 returned %d frames, want no response", len(frames))
	}

	frames, ok = session.framesForClient(0x08, 101, branch25Payload)
	if !ok {
		t.Fatal("post-0x15 selected-account 0x25 should be handled")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	if got := hex.EncodeToString(frames[0].payload); got == "010000f1346a30ca840000000500000004aabbccdd" {
		t.Fatal("post-0x15 selected-account 0x25 consumed captured 0x15 branch")
	}

	frames, ok = session.framesForClient(0x08, 102, responding15Payload)
	if !ok {
		t.Fatal("captured selected-account 0x15 response should remain available")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	if got := hex.EncodeToString(frames[0].payload); got != "010000f1346a30ca840000000500000004aabbccdd" {
		t.Fatalf("selected-account 0x15 response = %s, want captured branch", got)
	}
}

func TestCaptureReplaySelectedAccount25CanCrossPending24To15AfterLive15SeenWhenEnabled(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
	{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca8401000000250000000400000003","frame_ts":1.020,"frame_order":12,"frame_offset":40}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":13,"payload_hex":"010000f1346a30ca84000000050000000411223344","frame_ts":1.030,"frame_order":13,"frame_offset":60}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":14,"payload_hex":"0000f1346a30ca8401000000150000000d00000000a83302393b8b00000030c40560","frame_ts":1.040,"frame_order":14,"frame_offset":80}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":15,"payload_hex":"0000f1346a30ca8401000000240000000400000000","frame_ts":1.050,"frame_order":15,"frame_offset":100}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":16,"payload_hex":"0000f1346a30ca840100000015000000020000","frame_ts":1.060,"frame_order":16,"frame_offset":120}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":17,"payload_hex":"010000f1346a30ca840000000500000004aabbccdd","frame_ts":1.070,"frame_order":17,"frame_offset":140}
	`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountAllow25Across24To15:            true,
		SelectedAccountAllow25Across24To15AfterSeen15: true,
		SelectedAccountTerminalMode:                   selectedAccountTerminalModeMinimalPollPost15State,
	})
	branch25Payload := mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000000400000000")
	seen15Payload := mustDecodeHexForTest(t, "0000f1346a30ca8401000000150000000d00000000a83302393b8b00000030c40560")

	frames, ok := session.framesForClient(0x08, 99, branch25Payload)
	if !ok {
		t.Fatal("initial selected-account 0x25 should be handled")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	frames, ok = session.framesForClient(0x08, 100, seen15Payload)
	if !ok {
		t.Fatal("live selected-account 0x15 should consume the captured no-response row")
	}
	if len(frames) != 0 {
		t.Fatalf("live selected-account 0x15 returned %d frames, want no response", len(frames))
	}

	frames, ok = session.framesForClient(0x08, 101, branch25Payload)
	if !ok {
		t.Fatal("post-0x15 selected-account 0x25 should cross pending 0x24 to captured 0x15 when enabled")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	if got := hex.EncodeToString(frames[0].payload); got != "010000f1346a30ca840000000500000004aabbccdd" {
		t.Fatalf("post-0x15 selected-account 0x25 response = %s, want captured 0x15 branch", got)
	}
}

func TestCaptureReplaySelectedAccount25DoesNotStepTo15AfterLive15Response(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
	{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca8401000000250000000400000003","frame_ts":1.020,"frame_order":12,"frame_offset":40}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":13,"payload_hex":"010000f1346a30ca84000000050000000411223344","frame_ts":1.030,"frame_order":13,"frame_offset":60}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":14,"payload_hex":"0000f1346a30ca840100000015000000020000","frame_ts":1.040,"frame_order":14,"frame_offset":80}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":15,"payload_hex":"010000f1346a30ca840000000500000004aabbccdd","frame_ts":1.050,"frame_order":15,"frame_offset":100}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":16,"payload_hex":"0000f1346a30ca8401000000240000000400000000","frame_ts":1.060,"frame_order":16,"frame_offset":120}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":17,"payload_hex":"0000f1346a30ca840100000015000000020000","frame_ts":1.070,"frame_order":17,"frame_offset":140}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":18,"payload_hex":"010000f1346a30ca840000000b00000004ddeeff00","frame_ts":1.080,"frame_order":18,"frame_offset":160}
	`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountAllow25Across24To15: true,
		SelectedAccountTerminalMode:        selectedAccountTerminalModeMinimalPollPost15State,
	})
	branch25Payload := mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000000400000000")
	branch15Payload := mustDecodeHexForTest(t, "0000f1346a30ca840100000015000000020000")

	frames, ok := session.framesForClient(0x08, 99, branch25Payload)
	if !ok {
		t.Fatal("initial selected-account 0x25 should be handled")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	frames, ok = session.framesForClient(0x08, 100, branch15Payload)
	if !ok {
		t.Fatal("live selected-account 0x15 should receive captured response")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	frames, ok = session.framesForClient(0x08, 101, branch25Payload)
	if !ok {
		t.Fatal("post-0x15 selected-account 0x25 should be accepted")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	if got := hex.EncodeToString(frames[0].payload); got == "010000f1346a30ca840000000b00000004ddeeff00" {
		t.Fatal("post-0x15 selected-account 0x25 consumed captured 0x15 branch")
	}

	frames, ok = session.framesForClient(0x08, 102, branch15Payload)
	if !ok {
		t.Fatal("second captured 0x15 branch should remain available")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x0b})
}

func TestCaptureReplaySelectedAccount25CanStepTo15AfterLive15ResponseWhenEnabled(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
	{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca8401000000250000000400000003","frame_ts":1.020,"frame_order":12,"frame_offset":40}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":13,"payload_hex":"010000f1346a30ca84000000050000000411223344","frame_ts":1.030,"frame_order":13,"frame_offset":60}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":14,"payload_hex":"0000f1346a30ca840100000015000000020000","frame_ts":1.040,"frame_order":14,"frame_offset":80}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":15,"payload_hex":"010000f1346a30ca840000000500000004aabbccdd","frame_ts":1.050,"frame_order":15,"frame_offset":100}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":16,"payload_hex":"0000f1346a30ca8401000000240000000400000000","frame_ts":1.060,"frame_order":16,"frame_offset":120}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":17,"payload_hex":"0000f1346a30ca840100000015000000020000","frame_ts":1.070,"frame_order":17,"frame_offset":140}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":18,"payload_hex":"010000f1346a30ca840000000b00000004ddeeff00","frame_ts":1.080,"frame_order":18,"frame_offset":160}
	`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountAllow25Across24To15:            true,
		SelectedAccountAllow25Across24To15AfterSeen15: true,
		SelectedAccountTerminalMode:                   selectedAccountTerminalModeMinimalPollPost15State,
	})
	branch25Payload := mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000000400000000")
	branch15Payload := mustDecodeHexForTest(t, "0000f1346a30ca840100000015000000020000")

	frames, ok := session.framesForClient(0x08, 99, branch25Payload)
	if !ok {
		t.Fatal("initial selected-account 0x25 should be handled")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	frames, ok = session.framesForClient(0x08, 100, branch15Payload)
	if !ok {
		t.Fatal("live selected-account 0x15 should receive captured response")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	frames, ok = session.framesForClient(0x08, 101, branch25Payload)
	if !ok {
		t.Fatal("post-response selected-account 0x25 should cross pending 0x24 to captured 0x15 when enabled")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x0b})
	if got := hex.EncodeToString(frames[0].payload); got != "010000f1346a30ca840000000b00000004ddeeff00" {
		t.Fatalf("post-response selected-account 0x25 response = %s, want captured 0x15 branch", got)
	}
}

func TestCaptureReplaySelectedAccount25DoesNotStepTo24AfterLive15Response(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
	{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca8401000000250000000400000003","frame_ts":1.020,"frame_order":12,"frame_offset":40}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":13,"payload_hex":"010000f1346a30ca84000000050000000411223344","frame_ts":1.030,"frame_order":13,"frame_offset":60}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":14,"payload_hex":"0000f1346a30ca840100000015000000020000","frame_ts":1.040,"frame_order":14,"frame_offset":80}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":15,"payload_hex":"010000f1346a30ca840000000500000004aabbccdd","frame_ts":1.050,"frame_order":15,"frame_offset":100}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":16,"payload_hex":"0000f1346a30ca8401000000240000000400000000","frame_ts":1.060,"frame_order":16,"frame_offset":120}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":17,"payload_hex":"010000f1346a30ca84000000050000000455667788","frame_ts":1.070,"frame_order":17,"frame_offset":140}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":18,"payload_hex":"0000f1346a30ca840100000015000000020000","frame_ts":1.080,"frame_order":18,"frame_offset":160}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":19,"payload_hex":"010000f1346a30ca840000000b00000004ddeeff00","frame_ts":1.090,"frame_order":19,"frame_offset":180}
	`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountAllow25Across24To15: true,
		SelectedAccountTerminalMode:        selectedAccountTerminalModeMinimalPollPost15State,
	})
	branch25Payload := mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000000400000000")
	branch15Payload := mustDecodeHexForTest(t, "0000f1346a30ca840100000015000000020000")

	frames, ok := session.framesForClient(0x08, 99, branch25Payload)
	if !ok {
		t.Fatal("initial selected-account 0x25 should be handled")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	frames, ok = session.framesForClient(0x08, 100, branch15Payload)
	if !ok {
		t.Fatal("live selected-account 0x15 should receive captured response")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	frames, ok = session.framesForClient(0x08, 101, branch25Payload)
	if !ok {
		t.Fatal("post-0x15 selected-account 0x25 should be accepted")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	if got := hex.EncodeToString(frames[0].payload); got == "010000f1346a30ca84000000050000000455667788" {
		t.Fatal("post-0x15 selected-account 0x25 consumed captured 0x24 branch")
	}

	frames, ok = session.framesForClient(0x08, 102, branch15Payload)
	if !ok {
		t.Fatal("second captured 0x15 branch should remain available")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x0b})
}

func TestCaptureReplaySelectedAccountShort15DefersAtResponding24WhenEnabled(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
	{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca8401000000250000000400000003","frame_ts":1.020,"frame_order":12,"frame_offset":40}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":13,"payload_hex":"010000f1346a30ca84000000050000000411223344","frame_ts":1.030,"frame_order":13,"frame_offset":60}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":14,"payload_hex":"0000f1346a30ca840100000015000000020000","frame_ts":1.040,"frame_order":14,"frame_offset":80}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":15,"payload_hex":"010000f1346a30ca840000000b00000004ddeeff00","frame_ts":1.050,"frame_order":15,"frame_offset":100}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":16,"payload_hex":"0000f1346a30ca8401000000240000000400000000","frame_ts":1.060,"frame_order":16,"frame_offset":120}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":17,"payload_hex":"010000f1346a30ca84000000050000000455667788","frame_ts":1.070,"frame_order":17,"frame_offset":140}
	`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountAllowPost25Poll:  true,
		SelectedAccountDeferShort15At24: true,
		SelectedAccountTerminalMode:     selectedAccountTerminalModeMinimalPollPost15State,
	})
	branch25Payload := mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000000400000000")
	branch15Payload := mustDecodeHexForTest(t, "0000f1346a30ca840100000015000000020000")

	frames, ok := session.framesForClient(0x08, 99, branch25Payload)
	if !ok {
		t.Fatal("initial selected-account 0x25 should be handled")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	frames, ok = session.framesForClient(0x08, 100, branch15Payload)
	if !ok {
		t.Fatal("first selected-account 0x15 should consume captured 0x15 branch")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x0b})
	eventIndex := session.eventIndex

	frames, ok = session.framesForClient(0x08, 101, branch15Payload)
	if !ok {
		t.Fatal("second short selected-account 0x15 should be accepted as deferred")
	}
	if len(frames) != 0 {
		t.Fatalf("second short selected-account 0x15 returned %d frames, want deferred/no response", len(frames))
	}
	if session.eventIndex != eventIndex {
		t.Fatalf("deferred short selected-account 0x15 advanced eventIndex to %d, want %d", session.eventIndex, eventIndex)
	}
}

func TestCaptureReplaySelectedAccountShort15ReleasesDeferredNonStatus15AfterPolls(t *testing.T) {
	large15Response := hex.EncodeToString(selectedAccountResponsePayloadForTest(0x05, 257))
	replay := loadCaptureReplayForTest(t, `
	{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca8401000000250000000400000003","frame_ts":1.020,"frame_order":12,"frame_offset":40}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":13,"payload_hex":"010000f1346a30ca84000000050000000411223344","frame_ts":1.030,"frame_order":13,"frame_offset":60}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":14,"payload_hex":"0000f1346a30ca84010000001100000008000000000000000580000003","frame_ts":1.040,"frame_order":14,"frame_offset":80}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":15,"payload_hex":"0000f1346a30ca8401000000150000000300000000ee0000","frame_ts":1.050,"frame_order":15,"frame_offset":100}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":16,"payload_hex":"`+large15Response+`","frame_ts":1.060,"frame_order":16,"frame_offset":120}
	`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountAllowPost25Poll:                    true,
		SelectedAccountPost25PollStatusOnly:               true,
		SelectedAccountAllow15As11:                        true,
		SelectedAccountReleaseNonStatus15ToLiveAfterPolls: 3,
		SelectedAccountTerminalMode:                       selectedAccountTerminalModeMinimalPollPost15State,
	})
	branch25Payload := mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000000400000003")
	pollPayload := mustDecodeHexForTest(t, "0000f1346a30ca84010000000f000000010000000000")
	short15Payload := mustDecodeHexForTest(t, "0000f1346a30ca8401000000150000000300000000ee0000")

	frames, ok := session.framesForClient(0x08, 99, branch25Payload)
	if !ok {
		t.Fatal("initial selected-account 0x25 should be handled")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	eventIndex := session.eventIndex

	for context := uint32(100); context < 103; context++ {
		frames, ok = session.framesForClient(0x08, context, pollPayload)
		if !ok {
			t.Fatalf("poll context %d should defer at non-status 0x15 branch", context)
		}
		if len(frames) != 0 {
			t.Fatalf("poll context %d returned %d frames, want deferred/no response", context, len(frames))
		}
		if session.eventIndex != eventIndex {
			t.Fatalf("poll context %d advanced eventIndex to %d, want %d", context, session.eventIndex, eventIndex)
		}
	}

	frames, ok = session.framesForClient(0x08, 103, short15Payload)
	if !ok {
		t.Fatal("short 0x15 should release deferred non-status 0x15 branch")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	if len(frames[0].payload) != len(mustDecodeHexForTest(t, large15Response)) {
		t.Fatalf("released response len = %d, want captured large len %d", len(frames[0].payload), len(mustDecodeHexForTest(t, large15Response)))
	}
	if session.eventIndex <= eventIndex {
		t.Fatalf("short 0x15 release did not advance eventIndex: got %d want > %d", session.eventIndex, eventIndex)
	}
}

func TestCaptureReplaySelectedAccountFullContinuationReleasesDeferredNonStatus15ToLive15(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
	{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca8401000000250000000400000003","frame_ts":1.020,"frame_order":12,"frame_offset":40}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":13,"payload_hex":"010000f1346a30ca84000000050000000411223344","frame_ts":1.030,"frame_order":13,"frame_offset":60}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":14,"payload_hex":"0000f1346a30ca8401000000150000000300000000ee0000","frame_ts":1.040,"frame_order":14,"frame_offset":80}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":15,"payload_hex":"010000f1346a30ca840000000b00000004aabbccdd","frame_ts":1.050,"frame_order":15,"frame_offset":100}
	`)
	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountAllowPost25Poll:                    true,
		SelectedAccountPost25PollStatusOnly:               true,
		SelectedAccountPost25PollFullContinuation:         true,
		SelectedAccountPromotePost15Skipped24Response:     true,
		SelectedAccountReleaseNonStatus15ToLiveAfterPolls: 2,
		SelectedAccountTerminalMode:                       selectedAccountTerminalModeMinimalPollPost15State,
	})
	branch25Payload := mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000000400000003")
	pollPayload := mustDecodeHexForTest(t, "0000f1346a30ca84010000000f000000010000000000")
	short15Payload := mustDecodeHexForTest(t, "0000f1346a30ca8401000000150000000300000000ee0000")

	frames, ok := session.framesForClient(0x08, 99, branch25Payload)
	if !ok {
		t.Fatal("initial selected-account 0x25 should be handled")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	pendingIndex := session.eventIndex

	for context := uint32(100); context < 102; context++ {
		frames, ok = session.framesForClient(0x08, context, pollPayload)
		if !ok {
			t.Fatalf("poll context %d should defer at preserved non-status 0x15 branch", context)
		}
		if len(frames) != 0 {
			t.Fatalf("poll context %d returned %d frames, want deferred/no response", context, len(frames))
		}
		if session.eventIndex != pendingIndex {
			t.Fatalf("poll context %d advanced eventIndex to %d, want %d", context, session.eventIndex, pendingIndex)
		}
	}

	frames, ok = session.framesForClient(0x08, 102, short15Payload)
	if !ok {
		t.Fatal("live short selected-account 0x15 should release deferred non-status 0x15 branch")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x0b})
	if gotKind := capturedSelectedAccountRequestKind(frames[0].selectedAccountCapturedRequest); gotKind != 0x15 {
		t.Fatalf("captured request kind = 0x%02x, want 0x15", gotKind)
	}
	if gotKind := capturedSelectedAccountRequestKind(frames[0].selectedAccountLiveRequest); gotKind != 0x15 {
		t.Fatalf("live request kind = 0x%02x, want 0x15", gotKind)
	}
	if session.eventIndex == pendingIndex {
		t.Fatal("released non-status 0x15 branch did not advance eventIndex")
	}
}

func TestCaptureReplaySelectedAccountStatusOnlyPollsDrainActivityRowsAfterLarge15(t *testing.T) {
	large15Response := hex.EncodeToString(selectedAccountResponsePayloadForTest(0x05, 257))
	replay := loadCaptureReplayForTest(t, `
	{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca8401000000250000000400000003","frame_ts":1.020,"frame_order":12,"frame_offset":40}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":13,"payload_hex":"010000f1346a30ca84000000050000000411223344","frame_ts":1.030,"frame_order":13,"frame_offset":60}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":14,"payload_hex":"0000f1346a30ca84010000001100000008000000000000000580000003","frame_ts":1.040,"frame_order":14,"frame_offset":80}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":15,"payload_hex":"0000f1346a30ca8401000000150000000300000000ee0000","frame_ts":1.050,"frame_order":15,"frame_offset":100}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":16,"payload_hex":"`+large15Response+`","frame_ts":1.060,"frame_order":16,"frame_offset":120}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":17,"payload_hex":"0000f1346a30ca8401000000060000000400000004","frame_ts":1.070,"frame_order":17,"frame_offset":140}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":18,"payload_hex":"0000f1346a30ca8401000000060000000400000005","frame_ts":1.080,"frame_order":18,"frame_offset":160}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":19,"payload_hex":"010000f1346a30ca840000000b0000000499aabbcc","frame_ts":1.090,"frame_order":19,"frame_offset":180}
	`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountAllowPost25Poll:                    true,
		SelectedAccountPost25PollStatusOnly:               true,
		SelectedAccountAllow15As11:                        true,
		SelectedAccountReleaseNonStatus15ToLiveAfterPolls: 1,
		SelectedAccountTerminalMode:                       selectedAccountTerminalModeMinimalPollPost15State,
	})
	branch25Payload := mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000000400000003")
	pollPayload := mustDecodeHexForTest(t, "0000f1346a30ca84010000000f000000010000000000")
	short15Payload := mustDecodeHexForTest(t, "0000f1346a30ca8401000000150000000300000000ee0000")

	frames, ok := session.framesForClient(0x08, 99, branch25Payload)
	if !ok {
		t.Fatal("initial selected-account 0x25 should be handled")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	frames, ok = session.framesForClient(0x08, 100, pollPayload)
	if !ok {
		t.Fatal("poll should defer at preserved large 0x15 branch")
	}
	if len(frames) != 0 {
		t.Fatalf("poll before large 0x15 release returned %d frames, want deferred/no response", len(frames))
	}

	frames, ok = session.framesForClient(0x08, 101, short15Payload)
	if !ok {
		t.Fatal("short 0x15 should release large 0x15 branch")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	frames, ok = session.framesForClient(0x08, 102, pollPayload)
	if !ok {
		t.Fatal("first post-large-state poll should consume captured no-response 0x06")
	}
	if len(frames) != 0 {
		t.Fatalf("first post-large-state poll returned %d frames, want no response", len(frames))
	}

	frames, ok = session.framesForClient(0x08, 103, pollPayload)
	if !ok {
		t.Fatal("second post-large-state poll should drain captured 0x06 status branch")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
}

func TestCaptureReplaySelectedAccountStatusOnlyPollSkipsNonStatus06BranchWithoutBurst(t *testing.T) {
	large15Response := hex.EncodeToString(selectedAccountResponsePayloadForTest(0x05, 257))
	small05Response := hex.EncodeToString(selectedAccountResponsePayloadForTest(0x05, 32))
	nonStatus0BResponse := hex.EncodeToString(selectedAccountResponsePayloadForTest(0x0b, 32))
	replay := loadCaptureReplayForTest(t, `
	{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca8401000000250000000400000003","frame_ts":1.020,"frame_order":12,"frame_offset":40}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":13,"payload_hex":"`+small05Response+`","frame_ts":1.030,"frame_order":13,"frame_offset":60}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":14,"payload_hex":"0000f1346a30ca8401000000150000000300000000ee0000","frame_ts":1.040,"frame_order":14,"frame_offset":80}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":15,"payload_hex":"`+large15Response+`","frame_ts":1.050,"frame_order":15,"frame_offset":100}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":16,"payload_hex":"0000f1346a30ca8401000000060000000400000004","frame_ts":1.060,"frame_order":16,"frame_offset":120}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":17,"payload_hex":"`+small05Response+`","frame_ts":1.070,"frame_order":17,"frame_offset":140}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":18,"payload_hex":"`+nonStatus0BResponse+`","frame_ts":1.080,"frame_order":18,"frame_offset":160}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":19,"payload_hex":"0000f1346a30ca8401000000060000000400000005","frame_ts":1.090,"frame_order":19,"frame_offset":180}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":20,"payload_hex":"`+small05Response+`","frame_ts":1.100,"frame_order":20,"frame_offset":200}
	`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountAllowPost25Poll:      true,
		SelectedAccountPost25PollStatusOnly: true,
		SelectedAccountTerminalMode:         selectedAccountTerminalModeMinimalPollPost15State,
	})
	branch25Payload := mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000000400000003")
	short15Payload := mustDecodeHexForTest(t, "0000f1346a30ca8401000000150000000300000000ee0000")
	pollPayload := mustDecodeHexForTest(t, "0000f1346a30ca84010000000f000000010000000000")

	frames, ok := session.framesForClient(0x08, 99, branch25Payload)
	if !ok {
		t.Fatal("initial selected-account 0x25 should be handled")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	frames, ok = session.framesForClient(0x08, 100, short15Payload)
	if !ok {
		t.Fatal("short 0x15 should release large 0x15 branch")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	frames, ok = session.framesForClient(0x08, 101, pollPayload)
	if !ok {
		t.Fatal("poll should skip non-status 0x06 branch and use following status branch")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
}

func TestCaptureReplaySelectedAccountStatusOnlyPostLargeBurstCrossesGoldTail(t *testing.T) {
	large15Response := hex.EncodeToString(selectedAccountResponsePayloadForTest(0x05, 257))
	replay := loadCaptureReplayForTest(t, `
	{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca8401000000250000000400000003","frame_ts":1.020,"frame_order":12,"frame_offset":40}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":13,"payload_hex":"010000f1346a30ca84000000050000000411223344","frame_ts":1.030,"frame_order":13,"frame_offset":60}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":14,"payload_hex":"0000f1346a30ca84010000001100000008000000000000000580000003","frame_ts":1.040,"frame_order":14,"frame_offset":80}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":15,"payload_hex":"0000f1346a30ca8401000000150000000300000000ee0000","frame_ts":1.050,"frame_order":15,"frame_offset":100}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":16,"payload_hex":"`+large15Response+`","frame_ts":1.060,"frame_order":16,"frame_offset":120}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":17,"payload_hex":"0000f1346a30ca8401000000060000000400000004","frame_ts":1.070,"frame_order":17,"frame_offset":140}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":18,"payload_hex":"0000f1346a30ca8401000000060000000400000005","frame_ts":1.080,"frame_order":18,"frame_offset":160}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":19,"payload_hex":"010000f1346a30ca840000000b0000000499aabbcc","frame_ts":1.090,"frame_order":19,"frame_offset":180}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":20,"payload_hex":"0000f1346a30ca84010000002f0000000400000006","frame_ts":1.100,"frame_order":20,"frame_offset":200}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":21,"payload_hex":"0000f1346a30ca8401000000060000000400000007","frame_ts":1.110,"frame_order":21,"frame_offset":220}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":22,"payload_hex":"0000f1346a30ca8401000000150000000400000008","frame_ts":1.120,"frame_order":22,"frame_offset":240}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":23,"payload_hex":"0000f1346a30ca8401000000200000000400000009","frame_ts":1.130,"frame_order":23,"frame_offset":260}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":24,"payload_hex":"0000f1346a30ca840100000019000000040000000a","frame_ts":1.140,"frame_order":24,"frame_offset":280}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":25,"payload_hex":"0000f1346a30ca840100000025000000040000000b","frame_ts":1.150,"frame_order":25,"frame_offset":300}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":26,"payload_hex":"010000f1346a30ca840000000500000004ddeeff00","frame_ts":1.160,"frame_order":26,"frame_offset":320}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":27,"payload_hex":"0000f1346a30ca84010000000e000000040000000c","frame_ts":1.170,"frame_order":27,"frame_offset":340}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":28,"payload_hex":"010000f1346a30ca840000000b0000000401020304","frame_ts":1.180,"frame_order":28,"frame_offset":360}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":29,"payload_hex":"010000f1346a30ca84000000170000000455667788","frame_ts":1.190,"frame_order":29,"frame_offset":380}
	`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountAllowPost25Poll:                    true,
		SelectedAccountPost25PollStatusOnly:               true,
		SelectedAccountPost25PollBurstContinuation:        true,
		SelectedAccountAllow15As11:                        true,
		SelectedAccountReleaseNonStatus15ToLiveAfterPolls: 1,
		SelectedAccountTerminalMode:                       selectedAccountTerminalModeMinimalPollPost15State,
	})
	branch25Payload := mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000000400000003")
	pollPayload := mustDecodeHexForTest(t, "0000f1346a30ca84010000000f000000010000000000")
	short15Payload := mustDecodeHexForTest(t, "0000f1346a30ca8401000000150000000300000000ee0000")

	frames, ok := session.framesForClient(0x08, 99, branch25Payload)
	if !ok {
		t.Fatal("initial selected-account 0x25 should be handled")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	frames, ok = session.framesForClient(0x08, 100, pollPayload)
	if !ok {
		t.Fatal("poll should defer at preserved large 0x15 branch")
	}
	if len(frames) != 0 {
		t.Fatalf("poll before large 0x15 release returned %d frames, want deferred/no response", len(frames))
	}

	frames, ok = session.framesForClient(0x08, 101, short15Payload)
	if !ok {
		t.Fatal("short 0x15 should release large 0x15 branch")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	frames, ok = session.framesForClient(0x08, 102, pollPayload)
	if !ok {
		t.Fatal("post-large status-only poll should burst-drain through terminal tail")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x0b, 0x05, 0x0b, 0x17})
	if !session.selectedAccountPromoted2F {
		t.Fatal("post-large burst did not promote captured 0x2f")
	}
	if !session.selectedAccountTerminalResponse {
		t.Fatal("post-large burst did not mark terminal response")
	}
}

func TestCaptureReplaySelectedAccountShort15ReleaseSkipsIncompatibleTerminalBranches(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
	{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca8401000000250000000400000003","frame_ts":1.020,"frame_order":12,"frame_offset":40}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":13,"payload_hex":"010000f1346a30ca84000000050000000411223344","frame_ts":1.030,"frame_order":13,"frame_offset":60}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":14,"payload_hex":"0000f1346a30ca84010000001100000008000000000000000580000003","frame_ts":1.040,"frame_order":14,"frame_offset":80}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":15,"payload_hex":"0000f1346a30ca8401000000150000001600000000b0660472771600000061880102393b8afffffffea120","frame_ts":1.050,"frame_order":15,"frame_offset":100}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":16,"payload_hex":"010000f1346a30ca840000000b0000000455667788","frame_ts":1.060,"frame_order":16,"frame_offset":120}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":17,"payload_hex":"0000f1346a30ca8401000000060000000400000004","frame_ts":1.070,"frame_order":17,"frame_offset":140}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":18,"payload_hex":"010000f1346a30ca84000000050000000499aabbcc","frame_ts":1.080,"frame_order":18,"frame_offset":160}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":19,"payload_hex":"0000f1346a30ca840100000012000000010000000000","frame_ts":1.090,"frame_order":19,"frame_offset":180}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":20,"payload_hex":"0000f1346a30ca8401000000250000000400000007","frame_ts":1.100,"frame_order":20,"frame_offset":200}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":21,"payload_hex":"0000f1346a30ca8401000000150000000300000006ec0000","frame_ts":1.110,"frame_order":21,"frame_offset":220}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":22,"payload_hex":"010000f1346a30ca840000000b00000004aabbccdd","frame_ts":1.120,"frame_order":22,"frame_offset":240}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":23,"payload_hex":"010000f1346a30ca84000000010000000411223344","frame_ts":1.130,"frame_order":23,"frame_offset":260}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":24,"payload_hex":"010000f1346a30ca84000000020000000455667788","frame_ts":1.140,"frame_order":24,"frame_offset":280}
	`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountAllowPost25Poll:                    true,
		SelectedAccountPost25PollStatusOnly:               true,
		SelectedAccountAllow15As11:                        true,
		SelectedAccountReleaseNonStatus15ToLiveAfterPolls: 3,
		SelectedAccountTerminalMode:                       selectedAccountTerminalModeMinimalPollPost15State,
	})
	branch25Payload := mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000000400000003")
	pollPayload := mustDecodeHexForTest(t, "0000f1346a30ca84010000000f000000010000000000")
	liveFinal15Payload := mustDecodeHexForTest(t, "0000f1346a30ca8401000000150000000300000000ee0000")

	frames, ok := session.framesForClient(0x08, 99, branch25Payload)
	if !ok {
		t.Fatal("initial selected-account 0x25 should be handled")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	eventIndex := session.eventIndex

	for context := uint32(100); context < 103; context++ {
		frames, ok = session.framesForClient(0x08, context, pollPayload)
		if !ok {
			t.Fatalf("poll context %d should defer at incompatible non-status 0x15 branch", context)
		}
		if len(frames) != 0 {
			t.Fatalf("poll context %d returned %d frames, want deferred/no response", context, len(frames))
		}
		if session.eventIndex != eventIndex {
			t.Fatalf("poll context %d advanced eventIndex to %d, want %d", context, session.eventIndex, eventIndex)
		}
	}

	frames, ok = session.framesForClient(0x08, 103, liveFinal15Payload)
	if !ok {
		t.Fatal("terminal short 0x15 should skip incompatible branches and release the terminal captured branch")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x0b, 0x01, 0x02})
	if got := hex.EncodeToString(frames[0].payload); got != "010000f1346a30ca840000000b00000004aabbccdd" {
		t.Fatalf("terminal 0x15 response = %s", got)
	}
}

func TestCaptureReplaySelectedAccountShort15ReleaseSkipsNoResponse2FBeforeTerminalBranch(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
	{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca8401000000250000000400000003","frame_ts":1.020,"frame_order":12,"frame_offset":40}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":13,"payload_hex":"010000f1346a30ca84000000050000000411223344","frame_ts":1.030,"frame_order":13,"frame_offset":60}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":14,"payload_hex":"0000f1346a30ca84010000001100000008000000000000000580000003","frame_ts":1.040,"frame_order":14,"frame_offset":80}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":15,"payload_hex":"0000f1346a30ca8401000000150000001600000000b0660472771600000061880102393b8afffffffea120","frame_ts":1.050,"frame_order":15,"frame_offset":100}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":16,"payload_hex":"010000f1346a30ca840000000b0000000455667788","frame_ts":1.060,"frame_order":16,"frame_offset":120}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":17,"payload_hex":"0000f1346a30ca8401000000060000000400000004","frame_ts":1.070,"frame_order":17,"frame_offset":140}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":18,"payload_hex":"010000f1346a30ca84000000050000000499aabbcc","frame_ts":1.080,"frame_order":18,"frame_offset":160}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":19,"payload_hex":"0000f1346a30ca84010000002f000000240000000000024e900000043000001210000001f00001d9f0000e933007b7ef00003bef0000454780","frame_ts":1.090,"frame_order":19,"frame_offset":180}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":20,"payload_hex":"0000f1346a30ca840100000015000000020000000000a140","frame_ts":1.100,"frame_order":20,"frame_offset":200}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":21,"payload_hex":"010000f1346a30ca840000000b00000004aabbccdd","frame_ts":1.110,"frame_order":21,"frame_offset":220}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":22,"payload_hex":"010000f1346a30ca84000000010000000411223344","frame_ts":1.120,"frame_order":22,"frame_offset":240}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":23,"payload_hex":"010000f1346a30ca84000000020000000455667788","frame_ts":1.130,"frame_order":23,"frame_offset":260}
	`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountAllowPost25Poll:                    true,
		SelectedAccountPost25PollStatusOnly:               true,
		SelectedAccountAllow15As11:                        true,
		SelectedAccountReleaseNonStatus15ToLiveAfterPolls: 3,
		SelectedAccountTerminalMode:                       selectedAccountTerminalModeMinimalPollPost15State,
	})
	branch25Payload := mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000000400000003")
	pollPayload := mustDecodeHexForTest(t, "0000f1346a30ca84010000000f000000010000000000")
	liveFinal15Payload := mustDecodeHexForTest(t, "0000f1346a30ca8401000000150000000300000000ee0000")

	frames, ok := session.framesForClient(0x08, 99, branch25Payload)
	if !ok {
		t.Fatal("initial selected-account 0x25 should be handled")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	eventIndex := session.eventIndex

	for context := uint32(100); context < 103; context++ {
		frames, ok = session.framesForClient(0x08, context, pollPayload)
		if !ok {
			t.Fatalf("poll context %d should defer at incompatible non-status 0x15 branch", context)
		}
		if len(frames) != 0 {
			t.Fatalf("poll context %d returned %d frames, want deferred/no response", context, len(frames))
		}
		if session.eventIndex != eventIndex {
			t.Fatalf("poll context %d advanced eventIndex to %d, want %d", context, session.eventIndex, eventIndex)
		}
	}

	frames, ok = session.framesForClient(0x08, 103, liveFinal15Payload)
	if !ok {
		t.Fatal("terminal short 0x15 should skip no-response 0x2f and release the terminal captured branch")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x0b, 0x01, 0x02})
	if got := hex.EncodeToString(frames[0].payload); got != "010000f1346a30ca840000000b00000004aabbccdd" {
		t.Fatalf("terminal 0x15 response = %s", got)
	}
}

func TestCaptureReplaySelectedAccount25DoesNotSkipPromotedNoResponse15(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
	{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca8401000000250000000400000003","frame_ts":1.020,"frame_order":12,"frame_offset":40}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":13,"payload_hex":"010000f1346a30ca84000000050000000411223344","frame_ts":1.030,"frame_order":13,"frame_offset":60}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":14,"payload_hex":"0000f1346a30ca8401000000130000000400000000","frame_ts":1.040,"frame_order":14,"frame_offset":80}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":15,"payload_hex":"0000f1346a30ca8401000000150000000d00000000a83302393b8b00000030c40560","frame_ts":1.050,"frame_order":15,"frame_offset":100}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":16,"payload_hex":"0000f1346a30ca8401000000250000000400000000","frame_ts":1.060,"frame_order":16,"frame_offset":120}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":17,"payload_hex":"010000f1346a30ca840000000000000004aabbccdd","frame_ts":1.070,"frame_order":17,"frame_offset":140}
	`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountTerminalMode: selectedAccountTerminalModeMinimalPollPost15State,
	})
	branch25Payload := mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000000400000000")
	branch13Payload := mustDecodeHexForTest(t, "0000f1346a30ca8401000000130000000400000000")
	branch15Payload := mustDecodeHexForTest(t, "0000f1346a30ca8401000000150000000d00000000a83302393b8b00000030c40560")

	frames, ok := session.framesForClient(0x08, 99, branch25Payload)
	if !ok {
		t.Fatal("initial selected-account 0x25 should be handled")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	frames, ok = session.framesForClient(0x08, 100, branch13Payload)
	if !ok {
		t.Fatal("selected-account 0x13 should consume the captured no-response row")
	}
	if len(frames) != 0 {
		t.Fatalf("selected-account 0x13 returned %d frames, want no response", len(frames))
	}

	frames, ok = session.framesForClient(0x08, 101, branch25Payload)
	if !ok {
		t.Fatal("premature selected-account 0x25 should be handled")
	}
	if len(frames) != 0 {
		t.Fatalf("premature selected-account 0x25 returned %d frames, want deferred/no response", len(frames))
	}

	frames, ok = session.framesForClient(0x08, 102, branch15Payload)
	if !ok {
		t.Fatal("pending selected-account 0x15 should remain available")
	}
	if len(frames) != 0 {
		t.Fatalf("pending selected-account 0x15 returned %d frames, want captured no-response row", len(frames))
	}

	frames, ok = session.framesForClient(0x08, 103, branch25Payload)
	if !ok {
		t.Fatal("following selected-account 0x25 should receive the captured branch")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x00})
	if got := hex.EncodeToString(frames[0].payload); got != "010000f1346a30ca840000000000000004aabbccdd" {
		t.Fatalf("following selected-account 0x25 response = %s, want captured branch", got)
	}
}

func TestCaptureReplaySelectedAccount25SkipsPromotedNoResponse15AfterLive15(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
	{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca8401000000250000000400000003","frame_ts":1.020,"frame_order":12,"frame_offset":40}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":13,"payload_hex":"010000f1346a30ca84000000050000000411223344","frame_ts":1.030,"frame_order":13,"frame_offset":60}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":14,"payload_hex":"0000f1346a30ca8401000000150000000d00000000a83302393b8b00000030c40560","frame_ts":1.040,"frame_order":14,"frame_offset":80}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":15,"payload_hex":"0000f1346a30ca8401000000150000000a00000000c40003c4d1a8ce467c00","frame_ts":1.050,"frame_order":15,"frame_offset":100}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":16,"payload_hex":"0000f1346a30ca840100000025000000101111111122222222333333334444444489abcdef","frame_ts":1.060,"frame_order":16,"frame_offset":120}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":17,"payload_hex":"010000f1346a30ca840000000500000004aabbccdd","frame_ts":1.070,"frame_order":17,"frame_offset":140}
	`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountTerminalMode: selectedAccountTerminalModeMinimalPollPost15State,
	})
	initial25Payload := mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000000400000000")
	large15Payload := mustDecodeHexForTest(t, "0000f1346a30ca8401000000150000000d00000000a83302393b8b00000030c40560")
	live25Payload := mustDecodeHexForTest(t, "0000f1346a30ca840100000025000000101111111122222222aaaaaaaa5555555589abcdef")

	frames, ok := session.framesForClient(0x08, 99, initial25Payload)
	if !ok {
		t.Fatal("initial selected-account 0x25 should be handled")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	frames, ok = session.framesForClient(0x08, 100, large15Payload)
	if !ok {
		t.Fatal("live selected-account 0x15 should consume captured no-response 0x15")
	}
	if len(frames) != 0 {
		t.Fatalf("live selected-account 0x15 returned %d frames, want no response", len(frames))
	}

	frames, ok = session.framesForClient(0x08, 101, live25Payload)
	if !ok {
		t.Fatal("post-0x15 selected-account 0x25 should skip pending no-response 0x15")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	if got := hex.EncodeToString(frames[0].payload); got != "010000f1346a30ca840000000500000004aabbccdd" {
		t.Fatalf("post-0x15 selected-account 0x25 response = %s, want future captured branch", got)
	}
}

func TestCaptureReplaySelectedAccountPollUsesMinimalStatusAfter25CaptureExhausted(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
	{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca8401000000250000000400000003","frame_ts":1.020,"frame_order":12,"frame_offset":40}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":13,"payload_hex":"010000f1346a30ca84000000050000000411223344","frame_ts":1.030,"frame_order":13,"frame_offset":60}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":14,"payload_hex":"0000f1346a30ca84010000000f000000010000000000","frame_ts":1.040,"frame_order":14,"frame_offset":80}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":15,"payload_hex":"010000f1346a30ca84000000050000000455667788","frame_ts":1.050,"frame_order":15,"frame_offset":100}
	`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountTerminalMode: selectedAccountTerminalModeMinimalPollPost15State,
	})
	frames, ok := session.framesForClient(0x08, 99, mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000000400000000"))
	if !ok {
		t.Fatal("selected-account 0x25 request should be handled by captured fallback")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	frames, ok = session.framesForClient(0x08, 100, mustDecodeHexForTest(t, "0000f1346a30ca84010000000f000000010000000000"))
	if !ok {
		t.Fatal("first post-0x25 selected-account 0x0f should receive captured frames")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	if len(frames[0].payload) == 23 {
		t.Fatal("first post-0x25 0x0f response used minimal status instead of captured frames")
	}

	frames, ok = session.framesForClient(0x08, 101, mustDecodeHexForTest(t, "0000f1346a30ca84010000000f000000010000000000"))
	if !ok {
		t.Fatal("exhausted post-0x25 selected-account 0x0f should still be handled")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	if len(frames[0].payload) != 23 {
		t.Fatalf("exhausted post-0x25 0x0f response len = %d, want minimal status", len(frames[0].payload))
	}
}

func TestCaptureReplaySelectedAccountUnmatched25UsesMinimalStatusAfterPromotion(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
	{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca8401000000250000000400000003","frame_ts":1.020,"frame_order":12,"frame_offset":40}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":13,"payload_hex":"010000f1346a30ca84000000050000000411223344","frame_ts":1.030,"frame_order":13,"frame_offset":60}
	`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountTerminalMode: selectedAccountTerminalModeMinimalPollPost15State,
	})
	frames, ok := session.framesForClient(0x08, 99, mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000000400000000"))
	if !ok {
		t.Fatal("first selected-account 0x25 request should be handled by captured fallback")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	if len(frames[0].payload) == 23 {
		t.Fatal("first 0x25 response used minimal status instead of captured frames")
	}

	frames, ok = session.framesForClient(0x08, 100, mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000000400000004"))
	if !ok {
		t.Fatal("unmatched post-promotion selected-account 0x25 should receive a synthetic status")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	if len(frames[0].payload) != 23 {
		t.Fatalf("unmatched post-promotion 0x25 response len = %d, want minimal status", len(frames[0].payload))
	}
}

func TestCaptureReplaySelectedAccount25SkipsMismatchedBranchBurst(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
	{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca840100000025000000100000000100000003111111112222222289abcdef","frame_ts":1.020,"frame_order":12,"frame_offset":40}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":13,"payload_hex":"010000f1346a30ca84000000050000000411223344","frame_ts":1.030,"frame_order":13,"frame_offset":60}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":14,"payload_hex":"0000f1346a30ca840100000025000000100000000000000003111111112222222289abcdef","frame_ts":1.040,"frame_order":14,"frame_offset":80}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":15,"payload_hex":"010000f1346a30ca84000000050000000455667788","frame_ts":1.050,"frame_order":15,"frame_offset":100}
	`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0x08, 99, mustDecodeHexForTest(t, "0000f1346a30ca110100000025000000100000000000000003111111112222222289abcdef"))
	if !ok {
		t.Fatal("selected-account 0x25 request should find the matching future branch")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	if got := hex.EncodeToString(frames[0].payload); got != "010000f1346a30ca84000000050000000455667788" {
		t.Fatalf("selected-account 0x25 response = %s, want the later matching branch", got)
	}
}

func TestCaptureReplaySelectedAccountRepeated25DefersAtCaptured15Boundary(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
	{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca8401000000250000000400000003","frame_ts":1.020,"frame_order":12,"frame_offset":40}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":13,"payload_hex":"010000f1346a30ca84000000050000000411223344","frame_ts":1.030,"frame_order":13,"frame_offset":60}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":14,"payload_hex":"0000f1346a30ca840100000015000000020000","frame_ts":1.040,"frame_order":14,"frame_offset":80}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":15,"payload_hex":"010000f1346a30ca840000000b000000048899aabb","frame_ts":1.050,"frame_order":15,"frame_offset":100}
	`)
	branch25Payload := mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000000400000003")
	branch15Payload := mustDecodeHexForTest(t, "0000f1346a30ca840100000015000000020000")
	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountAllowPost25Poll: true,
		SelectedAccountTerminalMode:    selectedAccountTerminalModeMinimalPollPost15State,
	})

	frames, ok := session.framesForClient(0x08, 99, branch25Payload)
	if !ok {
		t.Fatal("initial selected-account 0x25 should be handled by captured fallback")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	frames, ok = session.framesForClient(0x08, 100, branch25Payload)
	if !ok {
		t.Fatal("duplicate selected-account 0x25 at captured 0x15 boundary should be handled")
	}
	if len(frames) != 0 {
		t.Fatalf("duplicate selected-account 0x25 returned %d frames, want deferred/no response", len(frames))
	}

	frames, ok = session.framesForClient(0x08, 101, branch15Payload)
	if !ok {
		t.Fatal("captured selected-account 0x15 should remain available after duplicate 0x25")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x0b})
	if got := hex.EncodeToString(frames[0].payload); got != "010000f1346a30ca840000000b000000048899aabb" {
		t.Fatalf("selected-account 0x15 response = %s, want captured continuation", got)
	}
}

func TestCaptureReplaySelectedAccountTerminalDefersAtCaptured15ResponseBoundary(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
	{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca8401000000250000000400000003","frame_ts":1.020,"frame_order":12,"frame_offset":40}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":13,"payload_hex":"010000f1346a30ca84000000050000000411223344","frame_ts":1.030,"frame_order":13,"frame_offset":60}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":14,"payload_hex":"0000f1346a30ca840100000015000000020000","frame_ts":1.040,"frame_order":14,"frame_offset":80}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":15,"payload_hex":"010000f1346a30ca840000000b000000048899aabb","frame_ts":1.050,"frame_order":15,"frame_offset":100}
	`)
	branch25Payload := mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000000400000003")
	terminal0ePayload := mustDecodeHexForTest(t, "0000f1346a30ca84010000000e000000140000000000000000000018600000000000000000ca9e9751")
	branch15Payload := mustDecodeHexForTest(t, "0000f1346a30ca840100000015000000020000")
	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountTerminalMode: selectedAccountTerminalModeMinimalPollPost15State,
	})

	frames, ok := session.framesForClient(0x08, 99, branch25Payload)
	if !ok {
		t.Fatal("initial selected-account 0x25 should be handled by captured fallback")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	frames, ok = session.framesForClient(0x08, 100, terminal0ePayload)
	if !ok {
		t.Fatal("selected-account terminal 0x0e at captured 0x15 boundary should be handled")
	}
	if len(frames) != 0 {
		t.Fatalf("selected-account terminal 0x0e returned %d frames, want deferred/no response", len(frames))
	}
	if session.selectedAccountTerminalSeen {
		t.Fatal("deferred selected-account terminal marked terminal state")
	}

	frames, ok = session.framesForClient(0x08, 101, branch15Payload)
	if !ok {
		t.Fatal("captured selected-account 0x15 should remain available after deferred terminal")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x0b})
	if got := hex.EncodeToString(frames[0].payload); got != "010000f1346a30ca840000000b000000048899aabb" {
		t.Fatalf("selected-account 0x15 response = %s, want captured continuation", got)
	}
}

func TestCaptureReplaySelectedAccountTerminalDeferralLetsNext15ConsumeCapturedBurst(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
	{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca8401000000250000000400000003","frame_ts":1.020,"frame_order":12,"frame_offset":40}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":13,"payload_hex":"010000f1346a30ca84000000050000000411223344","frame_ts":1.030,"frame_order":13,"frame_offset":60}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":14,"payload_hex":"0000f1346a30ca8401000000150000000200000199a1a0","frame_ts":1.040,"frame_order":14,"frame_offset":80}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":15,"payload_hex":"010000f1346a30ca840000000b000000048899aabb","frame_ts":1.050,"frame_order":15,"frame_offset":100}
	`)
	branch25Payload := mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000000400000003")
	terminal0ePayload := mustDecodeHexForTest(t, "0000f1346a30ca84010000000e000000140000000000000000000018600000000000000000ca9e9751")
	live15Payload := mustDecodeHexForTest(t, "0000f1346a30ca8401000000150000000f00000000ee01400811c9dc57fffffff5200900")
	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountTerminalMode: selectedAccountTerminalModeMinimalPollPost15State,
	})

	frames, ok := session.framesForClient(0x08, 99, branch25Payload)
	if !ok {
		t.Fatal("initial selected-account 0x25 should be handled by captured fallback")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	frames, ok = session.framesForClient(0x08, 100, terminal0ePayload)
	if !ok {
		t.Fatal("selected-account terminal 0x0e at captured 0x15 boundary should be handled")
	}
	if len(frames) != 0 {
		t.Fatalf("selected-account terminal 0x0e returned %d frames, want deferred/no response", len(frames))
	}

	frames, ok = session.framesForClient(0x08, 101, live15Payload)
	if !ok {
		t.Fatal("live selected-account 0x15 after deferred terminal should consume captured continuation")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x0b})
	if got := hex.EncodeToString(frames[0].payload); got != "010000f1346a30ca840000000b000000048899aabb" {
		t.Fatalf("selected-account 0x15 response = %s, want captured continuation", got)
	}
}

func TestCaptureReplaySelectedAccountTerminalDeferralCanPromoteFollowing24Response(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
	{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca8401000000250000000400000003","frame_ts":1.020,"frame_order":12,"frame_offset":40}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":13,"payload_hex":"010000f1346a30ca84000000050000000411223344","frame_ts":1.030,"frame_order":13,"frame_offset":60}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":14,"payload_hex":"0000f1346a30ca8401000000150000000200000199a1a0","frame_ts":1.040,"frame_order":14,"frame_offset":80}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":15,"payload_hex":"010000f1346a30ca840000000b000000048899aabb","frame_ts":1.050,"frame_order":15,"frame_offset":100}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":16,"payload_hex":"0000f1346a30ca8401000000240000000400000000","frame_ts":1.060,"frame_order":16,"frame_offset":120}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":17,"payload_hex":"010000f1346a30ca84000000050000000455667788","frame_ts":1.070,"frame_order":17,"frame_offset":140}
	`)
	branch25Payload := mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000000400000003")
	terminal0ePayload := mustDecodeHexForTest(t, "0000f1346a30ca84010000000e000000140000000000000000000018600000000000000000ca9e9751")
	live15Payload := mustDecodeHexForTest(t, "0000f1346a30ca8401000000150000000f00000000ee01400811c9dc57fffffff5200900")
	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountTerminalMode:                   selectedAccountTerminalModeMinimalPollPost15State,
		SelectedAccountPromotePost15Skipped24Response: true,
	})

	frames, ok := session.framesForClient(0x08, 99, branch25Payload)
	if !ok {
		t.Fatal("initial selected-account 0x25 should be handled by captured fallback")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	frames, ok = session.framesForClient(0x08, 100, terminal0ePayload)
	if !ok {
		t.Fatal("selected-account terminal 0x0e at captured 0x15 boundary should be handled")
	}
	if len(frames) != 0 {
		t.Fatalf("selected-account terminal 0x0e returned %d frames, want deferred/no response", len(frames))
	}

	frames, ok = session.framesForClient(0x08, 101, live15Payload)
	if !ok {
		t.Fatal("live selected-account 0x15 after deferred terminal should consume captured continuation")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x0b, 0x05})
	if session.eventIndex != 6 {
		t.Fatalf("eventIndex = %d, want promoted past captured 0x24 response", session.eventIndex)
	}
}

func TestCaptureReplaySelectedAccountTimelineCanPromoteFollowing24Response(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
	{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca8401000000250000000400000003","frame_ts":1.020,"frame_order":12,"frame_offset":40}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":13,"payload_hex":"010000f1346a30ca84000000050000000411223344","frame_ts":1.030,"frame_order":13,"frame_offset":60}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":14,"payload_hex":"0000f1346a30ca8401000000150000000200000199a1a0","frame_ts":1.040,"frame_order":14,"frame_offset":80}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":15,"payload_hex":"010000f1346a30ca840000000b000000048899aabb","frame_ts":1.050,"frame_order":15,"frame_offset":100}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":16,"payload_hex":"0000f1346a30ca8401000000240000000400000000","frame_ts":1.060,"frame_order":16,"frame_offset":120}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":17,"payload_hex":"010000f1346a30ca84000000050000000455667788","frame_ts":1.070,"frame_order":17,"frame_offset":140}
	`)
	branch25Payload := mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000000400000003")
	branch15Payload := mustDecodeHexForTest(t, "0000f1346a30ca8401000000150000000200000199a1a0")
	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountPromotePost15Skipped24Response: true,
	})

	frames, ok := session.framesForClient(0x08, 99, branch25Payload)
	if !ok {
		t.Fatal("initial selected-account 0x25 should be handled")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	frames, ok = session.framesForClient(0x08, 100, branch15Payload)
	if !ok {
		t.Fatal("selected-account 0x15 should be handled")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x0b, 0x05})
	if got := hex.EncodeToString(frames[1].payload); got != "010000f1346a30ca84000000050000000455667788" {
		t.Fatalf("promoted selected-account 0x24 response = %s, want captured 0x24 response", got)
	}
	if session.eventIndex != 6 {
		t.Fatalf("eventIndex = %d, want promoted past captured 0x24 response", session.eventIndex)
	}
}

func TestCaptureReplaySelectedAccountPost25PollCanDrainCaptured15BurstWhenEnabled(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
	{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca8401000000250000000400000003","frame_ts":1.020,"frame_order":12,"frame_offset":40}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":13,"payload_hex":"010000f1346a30ca84000000050000000411223344","frame_ts":1.030,"frame_order":13,"frame_offset":60}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":14,"payload_hex":"0000f1346a30ca8401000000150000000a00000199c40003c4d1a8c703d400","frame_ts":1.040,"frame_order":14,"frame_offset":80}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":15,"payload_hex":"010000f1346a30ca84000000050000000455667788","frame_ts":1.050,"frame_order":15,"frame_offset":100}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":16,"payload_hex":"010000f1346a30ca840000000b000000048899aabb","frame_ts":1.055,"frame_order":16,"frame_offset":120}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":17,"payload_hex":"0000f1346a30ca8401000000300000000400000003","frame_ts":1.060,"frame_order":17,"frame_offset":140}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":18,"payload_hex":"010000f1346a30ca840000000b00000004ccddee99","frame_ts":1.070,"frame_order":18,"frame_offset":160}
	`)
	branch25Payload := mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000000400000003")
	pollPayload := mustDecodeHexForTest(t, "0000f1346a30ca84010000000f000000010000000000")

	strictSession := replay.newSession()
	if frames, ok := strictSession.framesForClient(0x08, 99, branch25Payload); !ok || len(frames) != 1 {
		t.Fatalf("selected-account 0x25 strict setup ok=%v frames=%d, want one captured response", ok, len(frames))
	}
	frames, ok := strictSession.framesForClient(0x08, 100, pollPayload)
	if !ok {
		t.Fatal("strict post-0x25 poll at captured 0x15 boundary should be accepted")
	}
	if len(frames) != 0 {
		t.Fatalf("strict post-0x25 poll consumed %d frames, want deferred", len(frames))
	}

	enabledSession := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountAllowPost25Poll: true,
	})
	if frames, ok := enabledSession.framesForClient(0x08, 99, branch25Payload); !ok || len(frames) != 1 {
		t.Fatalf("selected-account 0x25 enabled setup ok=%v frames=%d, want one captured response", ok, len(frames))
	}
	frames, ok = enabledSession.framesForClient(0x08, 100, pollPayload)
	if !ok {
		t.Fatal("enabled post-0x25 poll should consume captured 0x15 continuation burst")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05, 0x0b})
	if got := hex.EncodeToString(frames[0].payload); got != "010000f1346a30ca84000000050000000455667788" {
		t.Fatalf("enabled post-0x25 poll first response = %s", got)
	}
	frames, ok = enabledSession.framesForClient(0x08, 101, pollPayload)
	if !ok {
		t.Fatal("enabled post-0x25 poll at captured 0x30 boundary should be accepted")
	}
	if len(frames) != 0 {
		t.Fatalf("enabled post-0x25 poll consumed %d captured 0x30 frames, want deferred", len(frames))
	}

	compatSession := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountAllowPost25Poll: true,
		SelectedAccountAllow0FAs30:     true,
	})
	if frames, ok := compatSession.framesForClient(0x08, 99, branch25Payload); !ok || len(frames) != 1 {
		t.Fatalf("selected-account 0x25 compat setup ok=%v frames=%d, want one captured response", ok, len(frames))
	}
	if frames, ok := compatSession.framesForClient(0x08, 100, pollPayload); !ok || len(frames) != 2 {
		t.Fatalf("compat post-0x25 first poll ok=%v frames=%d, want captured 0x15 burst", ok, len(frames))
	}
	frames, ok = compatSession.framesForClient(0x08, 101, pollPayload)
	if !ok {
		t.Fatal("compat post-0x25 poll should consume captured 0x30 continuation burst")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x0b})
	if got := hex.EncodeToString(frames[0].payload); got != "010000f1346a30ca840000000b00000004ccddee99" {
		t.Fatalf("compat post-0x25 poll promoted 0x30 response = %s", got)
	}
}

func TestCaptureReplaySelectedAccountPost25PollCanCrossNoResponse11(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
	{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca8401000000250000000400000003","frame_ts":1.020,"frame_order":12,"frame_offset":40}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":13,"payload_hex":"010000f1346a30ca84000000050000000411223344","frame_ts":1.030,"frame_order":13,"frame_offset":60}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":14,"payload_hex":"0000f1346a30ca84010000000f000000010000000000","frame_ts":1.040,"frame_order":14,"frame_offset":80}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":15,"payload_hex":"010000f1346a30ca84000000050000000455667788","frame_ts":1.050,"frame_order":15,"frame_offset":100}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":16,"payload_hex":"0000f1346a30ca84010000000f000000010000000000","frame_ts":1.060,"frame_order":16,"frame_offset":120}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":17,"payload_hex":"0000f1346a30ca84010000001100000008000000000000000580000003","frame_ts":1.070,"frame_order":17,"frame_offset":140}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":18,"payload_hex":"0000f1346a30ca8401000000150000001600000000b0660472771600000061880102393b8afffffffea120","frame_ts":1.080,"frame_order":18,"frame_offset":160}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":19,"payload_hex":"010000f1346a30ca84000000050000000499aabbcc","frame_ts":1.090,"frame_order":19,"frame_offset":180}
	`)
	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountAllowPost25Poll: true,
	})
	branch25Payload := mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000000400000003")
	pollPayload := mustDecodeHexForTest(t, "0000f1346a30ca84010000000f000000010000000000")

	frames, ok := session.framesForClient(0x08, 99, branch25Payload)
	if !ok {
		t.Fatal("initial selected-account 0x25 should be handled")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	frames, ok = session.framesForClient(0x08, 100, pollPayload)
	if !ok {
		t.Fatal("first selected-account poll should be handled")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	frames, ok = session.framesForClient(0x08, 101, pollPayload)
	if !ok {
		t.Fatal("second selected-account poll should consume captured no-response poll")
	}
	if len(frames) != 0 {
		t.Fatalf("second selected-account poll returned %d frames, want no response", len(frames))
	}

	frames, ok = session.framesForClient(0x08, 102, pollPayload)
	if !ok {
		t.Fatal("post-0x25 selected-account poll should cross captured 0x11 to 0x15 response")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	if got := hex.EncodeToString(frames[0].payload); got != "010000f1346a30ca84000000050000000499aabbcc" {
		t.Fatalf("crossed selected-account 0x11 response = %s, want captured 0x15 response", got)
	}
}

func TestCaptureReplaySelectedAccountPost25PollCanConsumeWorldContinuationRows(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
	{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca8401000000250000000400000003","frame_ts":1.020,"frame_order":12,"frame_offset":40}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":13,"payload_hex":"010000f1346a30ca84000000050000000411223344","frame_ts":1.030,"frame_order":13,"frame_offset":60}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":14,"payload_hex":"0000f1346a30ca8401000000060000000401020304","frame_ts":1.040,"frame_order":14,"frame_offset":80}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":15,"payload_hex":"0000f1346a30ca8401000000060000000405060708","frame_ts":1.050,"frame_order":15,"frame_offset":100}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":16,"payload_hex":"010000f1346a30ca840000000b000000048899aabb","frame_ts":1.060,"frame_order":16,"frame_offset":120}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":17,"payload_hex":"0000f1346a30ca8401000000240000000400000000","frame_ts":1.070,"frame_order":17,"frame_offset":140}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":18,"payload_hex":"0000f1346a30ca84010000001200000004090a0b0c","frame_ts":1.080,"frame_order":18,"frame_offset":160}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":19,"payload_hex":"010000f1346a30ca840000000500000004ccddee99","frame_ts":1.090,"frame_order":19,"frame_offset":180}
	`)
	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountAllowPost25Poll: true,
	})
	branch25Payload := mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000000400000003")
	pollPayload := mustDecodeHexForTest(t, "0000f1346a30ca84010000000f000000010000000000")

	frames, ok := session.framesForClient(0x08, 99, branch25Payload)
	if !ok {
		t.Fatal("initial selected-account 0x25 should be handled")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	frames, ok = session.framesForClient(0x08, 100, pollPayload)
	if !ok {
		t.Fatal("first selected-account poll should consume captured no-response 0x06")
	}
	if len(frames) != 0 {
		t.Fatalf("first selected-account poll returned %d frames, want no response", len(frames))
	}

	frames, ok = session.framesForClient(0x08, 101, pollPayload)
	if !ok {
		t.Fatal("second selected-account poll should consume captured responding 0x06")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x0b})
	if got := hex.EncodeToString(frames[0].payload); got != "010000f1346a30ca840000000b000000048899aabb" {
		t.Fatalf("world-continuation 0x06 response = %s", got)
	}

	frames, ok = session.framesForClient(0x08, 102, pollPayload)
	if !ok {
		t.Fatal("third selected-account poll should consume captured no-response 0x24")
	}
	if len(frames) != 0 {
		t.Fatalf("third selected-account poll returned %d frames, want no response", len(frames))
	}

	frames, ok = session.framesForClient(0x08, 103, pollPayload)
	if !ok {
		t.Fatal("fourth selected-account poll should consume captured responding 0x12")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	if got := hex.EncodeToString(frames[0].payload); got != "010000f1346a30ca840000000500000004ccddee99" {
		t.Fatalf("world-continuation 0x12 response = %s", got)
	}
}

func TestCaptureReplaySelectedAccountPost25StatusOnlyPreservesWorldRowsForLiveContinuation(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
	{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca8401000000250000000400000003","frame_ts":1.020,"frame_order":12,"frame_offset":40}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":13,"payload_hex":"010000f1346a30ca84000000050000000411223344","frame_ts":1.030,"frame_order":13,"frame_offset":60}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":14,"payload_hex":"0000f1346a30ca84010000000f000000010000000000","frame_ts":1.040,"frame_order":14,"frame_offset":80}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":15,"payload_hex":"010000f1346a30ca84000000050000000455667788","frame_ts":1.050,"frame_order":15,"frame_offset":100}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":16,"payload_hex":"0000f1346a30ca8401000000110000000401020304","frame_ts":1.060,"frame_order":16,"frame_offset":120}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":17,"payload_hex":"0000f1346a30ca8401000000150000000d00000003a803a2c815ff00000000d01000","frame_ts":1.070,"frame_order":17,"frame_offset":140}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":18,"payload_hex":"010000f1346a30ca84000000050000000499aabbcc","frame_ts":1.080,"frame_order":18,"frame_offset":160}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":19,"payload_hex":"0000f1346a30ca8401000000060000000405060708","frame_ts":1.090,"frame_order":19,"frame_offset":180}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":20,"payload_hex":"010000f1346a30ca840000000b000000048899aabb","frame_ts":1.100,"frame_order":20,"frame_offset":200}
	`)
	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountAllowPost25Poll:      true,
		SelectedAccountPost25PollStatusOnly: true,
	})
	branch25Payload := mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000000400000003")
	pollPayload := mustDecodeHexForTest(t, "0000f1346a30ca84010000000f000000010000000000")
	world06Payload := mustDecodeHexForTest(t, "0000f1346a30ca8401000000060000000405060708")

	frames, ok := session.framesForClient(0x08, 99, branch25Payload)
	if !ok {
		t.Fatal("initial selected-account 0x25 should be handled")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	frames, ok = session.framesForClient(0x08, 100, pollPayload)
	if !ok {
		t.Fatal("first selected-account poll should consume captured poll status")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	frames, ok = session.framesForClient(0x08, 101, pollPayload)
	if !ok {
		t.Fatal("second selected-account poll should cross 0x11 and consume captured 0x15 status")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	pendingWorldIndex := session.eventIndex

	frames, ok = session.framesForClient(0x08, 102, pollPayload)
	if !ok {
		t.Fatal("post-status poll should be accepted without consuming captured 0x06")
	}
	if len(frames) != 0 {
		t.Fatalf("post-status poll returned %d frames, want no response before live 0x06", len(frames))
	}
	if session.eventIndex != pendingWorldIndex {
		t.Fatalf("post-status poll advanced eventIndex to %d, want %d", session.eventIndex, pendingWorldIndex)
	}

	frames, ok = session.framesForClient(0x08, 103, world06Payload)
	if !ok {
		t.Fatal("live selected-account 0x06 should consume preserved captured 0x06 response")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x0b})
	if got := hex.EncodeToString(frames[0].payload); got != "010000f1346a30ca840000000b000000048899aabb" {
		t.Fatalf("preserved world-continuation 0x06 response = %s", got)
	}
}

func TestCaptureReplaySelectedAccountPost25StatusOnlyPollPreservesLarge15Branch(t *testing.T) {
	large15Response := hex.EncodeToString(selectedAccountResponsePayloadForTest(0x05, 257))
	replay := loadCaptureReplayForTest(t, `
	{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca8401000000250000000400000003","frame_ts":1.020,"frame_order":12,"frame_offset":40}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":13,"payload_hex":"010000f1346a30ca84000000050000000411223344","frame_ts":1.030,"frame_order":13,"frame_offset":60}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":14,"payload_hex":"0000f1346a30ca8401000000150000001600000000b0660472771600000061880102393b8afffffffea120","frame_ts":1.040,"frame_order":14,"frame_offset":80}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":15,"payload_hex":"`+large15Response+`","frame_ts":1.050,"frame_order":15,"frame_offset":100}
	`)
	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountAllowPost25Poll:      true,
		SelectedAccountPost25PollStatusOnly: true,
	})
	branch25Payload := mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000000400000003")
	branch15Payload := mustDecodeHexForTest(t, "0000f1346a30ca8401000000150000001600000000b0660472771600000061880102393b8afffffffea120")
	pollPayload := mustDecodeHexForTest(t, "0000f1346a30ca84010000000f000000010000000000")

	frames, ok := session.framesForClient(0x08, 99, branch25Payload)
	if !ok {
		t.Fatal("initial selected-account 0x25 should be handled")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	pending15Index := session.eventIndex

	frames, ok = session.framesForClient(0x08, 100, pollPayload)
	if !ok {
		t.Fatal("post-0x25 poll at captured large 0x15 branch should be accepted")
	}
	if len(frames) != 0 {
		t.Fatalf("post-0x25 poll stole %d frames from captured large 0x15 branch", len(frames))
	}
	if session.eventIndex != pending15Index {
		t.Fatalf("post-0x25 poll advanced eventIndex to %d, want %d", session.eventIndex, pending15Index)
	}

	frames, ok = session.framesForClient(0x08, 101, branch15Payload)
	if !ok {
		t.Fatal("following selected-account 0x15 should consume preserved large branch")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	if len(frames[0].payload) != len(mustDecodeHexForTest(t, large15Response)) {
		t.Fatalf("large 0x15 response len = %d, want captured len %d", len(frames[0].payload), len(mustDecodeHexForTest(t, large15Response)))
	}
}

func TestCaptureReplaySelectedAccountPost25StatusOnlyPollPrimesPending24ForLive25(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
	{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca8401000000250000000400000003","frame_ts":1.020,"frame_order":12,"frame_offset":40}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":13,"payload_hex":"010000f1346a30ca84000000050000000411223344","frame_ts":1.030,"frame_order":13,"frame_offset":60}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":14,"payload_hex":"0000f1346a30ca8401000000250000000400000004","frame_ts":1.040,"frame_order":14,"frame_offset":80}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":15,"payload_hex":"0000f1346a30ca8401000000240000000400000000","frame_ts":1.050,"frame_order":15,"frame_offset":100}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":16,"payload_hex":"0000f1346a30ca8401000000130000000400000000","frame_ts":1.060,"frame_order":16,"frame_offset":120}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":17,"payload_hex":"0000f1346a30ca8401000000150000000200000199a1a0","frame_ts":1.070,"frame_order":17,"frame_offset":140}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":18,"payload_hex":"010000f1346a30ca840000000b000000048899aabb","frame_ts":1.080,"frame_order":18,"frame_offset":160}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":19,"payload_hex":"0000f1346a30ca8401000000060000000405060708","frame_ts":1.090,"frame_order":19,"frame_offset":180}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":20,"payload_hex":"010000f1346a30ca840000000500000004ccddee99","frame_ts":1.100,"frame_order":20,"frame_offset":200}
	`)
	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountAllow25Across24To15:  true,
		SelectedAccountAllowPost25Poll:      true,
		SelectedAccountPost25PollStatusOnly: true,
		SelectedAccountTerminalMode:         selectedAccountTerminalModeMinimalPollPost15State,
	})
	branch25Payload := mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000000400000003")
	live25Payload := mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000000400000005")
	pollPayload := mustDecodeHexForTest(t, "0000f1346a30ca84010000000f000000010000000000")
	world06Payload := mustDecodeHexForTest(t, "0000f1346a30ca8401000000060000000405060708")

	frames, ok := session.framesForClient(0x08, 99, branch25Payload)
	if !ok {
		t.Fatal("initial selected-account 0x25 should be handled")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	frames, ok = session.framesForClient(0x08, 100, pollPayload)
	if !ok {
		t.Fatal("post-0x25 poll should consume captured no-response 0x25")
	}
	if len(frames) != 0 {
		t.Fatalf("post-0x25 poll returned %d frames, want no response at captured 0x25", len(frames))
	}
	pending24Index := session.eventIndex

	frames, ok = session.framesForClient(0x08, 101, pollPayload)
	if !ok {
		t.Fatal("extra post-0x25 poll should preserve captured no-response 0x24")
	}
	if len(frames) != 0 {
		t.Fatalf("extra post-0x25 poll returned %d frames, want no response before live 0x25", len(frames))
	}
	if session.eventIndex != pending24Index {
		t.Fatalf("extra post-0x25 poll advanced eventIndex to %d, want %d", session.eventIndex, pending24Index)
	}

	frames, ok = session.framesForClient(0x08, 102, live25Payload)
	if !ok {
		t.Fatal("live selected-account 0x25 should step across captured 0x24/0x13 to 0x15 response")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x0b})
	if got := hex.EncodeToString(frames[0].payload); got != "010000f1346a30ca840000000b000000048899aabb" {
		t.Fatalf("crossed selected-account 0x15 response = %s", got)
	}

	frames, ok = session.framesForClient(0x08, 103, world06Payload)
	if !ok {
		t.Fatal("live selected-account 0x06 should consume preserved captured 0x06 response")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
}

func TestCaptureReplaySelectedAccountPost25ExactOnlyPreservesControlRowsForLiveContinuation(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
	{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca8401000000250000000400000003","frame_ts":1.020,"frame_order":12,"frame_offset":40}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":13,"payload_hex":"010000f1346a30ca84000000050000000411223344","frame_ts":1.030,"frame_order":13,"frame_offset":60}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":14,"payload_hex":"0000f1346a30ca84010000000f000000010000000000","frame_ts":1.040,"frame_order":14,"frame_offset":80}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":15,"payload_hex":"010000f1346a30ca84000000050000000455667788","frame_ts":1.050,"frame_order":15,"frame_offset":100}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":16,"payload_hex":"0000f1346a30ca84010000000f000000010000000000","frame_ts":1.055,"frame_order":16,"frame_offset":110}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":17,"payload_hex":"0000f1346a30ca84010000001100000008000000000000000580000003","frame_ts":1.060,"frame_order":17,"frame_offset":120}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":18,"payload_hex":"0000f1346a30ca8401000000150000000d00000003a803a2c815ff00000000d01000","frame_ts":1.070,"frame_order":18,"frame_offset":140}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":19,"payload_hex":"010000f1346a30ca84000000050000000499aabbcc","frame_ts":1.080,"frame_order":19,"frame_offset":160}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":20,"payload_hex":"0000f1346a30ca8401000000060000000405060708","frame_ts":1.090,"frame_order":20,"frame_offset":180}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":21,"payload_hex":"010000f1346a30ca840000000b000000048899aabb","frame_ts":1.100,"frame_order":21,"frame_offset":200}
	`)
	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountAllowPost25Poll:     true,
		SelectedAccountPost25PollExactOnly: true,
	})
	branch25Payload := mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000000400000003")
	pollPayload := mustDecodeHexForTest(t, "0000f1346a30ca84010000000f000000010000000000")
	control11Payload := mustDecodeHexForTest(t, "0000f1346a30ca84010000001100000008000000000000000580000003")
	status15Payload := mustDecodeHexForTest(t, "0000f1346a30ca8401000000150000000d00000003a803a2c815ff00000000d01000")
	world06Payload := mustDecodeHexForTest(t, "0000f1346a30ca8401000000060000000405060708")

	frames, ok := session.framesForClient(0x08, 99, branch25Payload)
	if !ok {
		t.Fatal("initial selected-account 0x25 should be handled")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	frames, ok = session.framesForClient(0x08, 100, pollPayload)
	if !ok {
		t.Fatal("first selected-account poll should consume captured poll status")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	frames, ok = session.framesForClient(0x08, 101, pollPayload)
	if !ok {
		t.Fatal("second selected-account poll should consume captured no-response poll")
	}
	if len(frames) != 0 {
		t.Fatalf("second selected-account poll returned %d frames, want no response", len(frames))
	}
	pendingControlIndex := session.eventIndex

	frames, ok = session.framesForClient(0x08, 102, pollPayload)
	if !ok {
		t.Fatal("third selected-account poll should be accepted without crossing captured 0x11")
	}
	if len(frames) != 0 {
		t.Fatalf("third selected-account poll returned %d frames, want no response before live 0x11", len(frames))
	}
	if session.eventIndex != pendingControlIndex {
		t.Fatalf("third selected-account poll advanced eventIndex to %d, want %d", session.eventIndex, pendingControlIndex)
	}

	frames, ok = session.framesForClient(0x08, 103, control11Payload)
	if !ok {
		t.Fatal("live selected-account 0x11 should consume preserved captured 0x11")
	}
	if len(frames) != 0 {
		t.Fatalf("live selected-account 0x11 returned %d frames, want no response", len(frames))
	}

	frames, ok = session.framesForClient(0x08, 104, status15Payload)
	if !ok {
		t.Fatal("live selected-account 0x15 should consume preserved captured 0x15 response")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	frames, ok = session.framesForClient(0x08, 105, world06Payload)
	if !ok {
		t.Fatal("live selected-account 0x06 should consume preserved captured 0x06 response")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x0b})
	if got := hex.EncodeToString(frames[0].payload); got != "010000f1346a30ca840000000b000000048899aabb" {
		t.Fatalf("preserved world-continuation 0x06 response = %s", got)
	}
}

func TestCaptureReplaySelectedAccountPost25PollDoesNotStealShort15ResponseBranch(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
	{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca8401000000250000000400000003","frame_ts":1.020,"frame_order":12,"frame_offset":40}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":13,"payload_hex":"010000f1346a30ca84000000050000000411223344","frame_ts":1.030,"frame_order":13,"frame_offset":60}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":14,"payload_hex":"0000f1346a30ca8401000000240000000400000000","frame_ts":1.040,"frame_order":14,"frame_offset":80}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":15,"payload_hex":"0000f1346a30ca8401000000150000000200000199a1a0","frame_ts":1.050,"frame_order":15,"frame_offset":100}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":16,"payload_hex":"010000f1346a30ca840000000b000000048899aabb","frame_ts":1.060,"frame_order":16,"frame_offset":120}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":17,"payload_hex":"0000f1346a30ca8401000000240000000400000000","frame_ts":1.070,"frame_order":17,"frame_offset":140}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":18,"payload_hex":"010000f1346a30ca84000000050000000455667788","frame_ts":1.080,"frame_order":18,"frame_offset":160}
	`)
	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountAllowPost25Poll:                true,
		SelectedAccountPost25PollStatusOnly:           true,
		SelectedAccountTerminalMode:                   selectedAccountTerminalModeMinimalPollPost15State,
		SelectedAccountPromotePost15Skipped24Response: true,
	})
	branch25Payload := mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000000400000003")
	short15Payload := mustDecodeHexForTest(t, "0000f1346a30ca8401000000150000000200000199a1a0")
	pollPayload := mustDecodeHexForTest(t, "0000f1346a30ca84010000000f000000010000000000")

	frames, ok := session.framesForClient(0x08, 99, branch25Payload)
	if !ok {
		t.Fatal("initial selected-account 0x25 should be handled")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	frames, ok = session.framesForClient(0x08, 100, pollPayload)
	if !ok {
		t.Fatal("post-0x25 poll should cross captured no-response 0x24")
	}
	if len(frames) != 0 {
		t.Fatalf("post-0x25 poll returned %d frames, want no response at captured 0x24", len(frames))
	}

	frames, ok = session.framesForClient(0x08, 101, pollPayload)
	if !ok {
		t.Fatal("post-0x25 poll at captured short 0x15 branch should be deferred")
	}
	if len(frames) != 0 {
		t.Fatalf("post-0x25 poll stole %d frames from captured short 0x15 branch", len(frames))
	}

	frames, ok = session.framesForClient(0x08, 102, short15Payload)
	if !ok {
		t.Fatal("exact short 0x15 should consume captured response branch")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x0b, 0x05})
	if got := hex.EncodeToString(frames[1].payload); got != "010000f1346a30ca84000000050000000455667788" {
		t.Fatalf("promoted selected-account 0x24 response = %s", got)
	}
}

func TestCaptureReplaySelectedAccountPost25Short15PromotesTrailerDriftBranch(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
	{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca8401000000250000000400000003","frame_ts":1.020,"frame_order":12,"frame_offset":40}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":13,"payload_hex":"010000f1346a30ca84000000050000000411223344","frame_ts":1.030,"frame_order":13,"frame_offset":60}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":14,"payload_hex":"0000f1346a30ca8401000000240000000400000000","frame_ts":1.040,"frame_order":14,"frame_offset":80}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":15,"payload_hex":"0000f1346a30ca8401000000150000000200000002a1a0","frame_ts":1.050,"frame_order":15,"frame_offset":100}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":16,"payload_hex":"010000f1346a30ca840000000b000000048899aabb","frame_ts":1.060,"frame_order":16,"frame_offset":120}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":17,"payload_hex":"010000f1346a30ca84000000010000000410203040","frame_ts":1.061,"frame_order":17,"frame_offset":140}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":18,"payload_hex":"010000f1346a30ca84000000020000000450607080","frame_ts":1.062,"frame_order":18,"frame_offset":160}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":19,"payload_hex":"0000f1346a30ca8401000000240000000400000000","frame_ts":1.070,"frame_order":19,"frame_offset":180}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":20,"payload_hex":"010000f1346a30ca84000000050000000455667788","frame_ts":1.080,"frame_order":20,"frame_offset":200}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":21,"payload_hex":"0000f1346a30ca8401000000250000000400000004","frame_ts":1.090,"frame_order":21,"frame_offset":220}
	`)
	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountAllowPost25Poll:                true,
		SelectedAccountPost25PollStatusOnly:           true,
		SelectedAccountTerminalMode:                   selectedAccountTerminalModeMinimalPollPost15State,
		SelectedAccountPromotePost15Skipped24Response: true,
	})
	branch25Payload := mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000000400000003")
	driftedShort15Payload := mustDecodeHexForTest(t, "0000f1346a30ca8401000000150000000200000000a180")

	frames, ok := session.framesForClient(0x08, 99, branch25Payload)
	if !ok {
		t.Fatal("initial selected-account 0x25 should be handled")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	frames, ok = session.framesForClient(0x08, 100, driftedShort15Payload)
	if !ok {
		t.Fatal("drifted short 0x15 should consume captured short branch")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x0b, 0x01, 0x02, 0x05})
	if kind, ok := session.nextCapturedSelectedAccountRequestKind(); !ok || kind != 0x25 {
		t.Fatalf("next captured selected-account kind = 0x%02x ok=%v, want 0x25", kind, ok)
	}
}

func TestCaptureReplaySelectedAccountPost25FullContinuationDoesNotStealShort15ResponseBranch(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
	{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca8401000000250000000400000003","frame_ts":1.020,"frame_order":12,"frame_offset":40}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":13,"payload_hex":"010000f1346a30ca84000000050000000411223344","frame_ts":1.030,"frame_order":13,"frame_offset":60}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":14,"payload_hex":"0000f1346a30ca8401000000240000000400000000","frame_ts":1.040,"frame_order":14,"frame_offset":80}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":15,"payload_hex":"0000f1346a30ca8401000000150000000200000199a1a0","frame_ts":1.050,"frame_order":15,"frame_offset":100}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":16,"payload_hex":"010000f1346a30ca840000000b000000048899aabb","frame_ts":1.060,"frame_order":16,"frame_offset":120}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":17,"payload_hex":"0000f1346a30ca8401000000240000000400000000","frame_ts":1.070,"frame_order":17,"frame_offset":140}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":18,"payload_hex":"010000f1346a30ca84000000050000000455667788","frame_ts":1.080,"frame_order":18,"frame_offset":160}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":19,"payload_hex":"0000f1346a30ca8401000000060000000400000004","frame_ts":1.090,"frame_order":19,"frame_offset":180}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":20,"payload_hex":"010000f1346a30ca84000000050000000499aabbcc","frame_ts":1.100,"frame_order":20,"frame_offset":200}
	`)
	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountAllowPost25Poll:            true,
		SelectedAccountPost25PollFullContinuation: true,
		SelectedAccountTerminalMode:               selectedAccountTerminalModeMinimalPollPost15State,
	})
	branch25Payload := mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000000400000003")
	short15Payload := mustDecodeHexForTest(t, "0000f1346a30ca8401000000150000000200000199a1a0")
	pollPayload := mustDecodeHexForTest(t, "0000f1346a30ca84010000000f000000010000000000")

	frames, ok := session.framesForClient(0x08, 99, branch25Payload)
	if !ok {
		t.Fatal("initial selected-account 0x25 should be handled")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	frames, ok = session.framesForClient(0x08, 100, pollPayload)
	if !ok {
		t.Fatal("post-0x25 poll should cross captured no-response 0x24")
	}
	if len(frames) != 0 {
		t.Fatalf("post-0x25 poll returned %d frames, want no response at captured 0x24", len(frames))
	}

	frames, ok = session.framesForClient(0x08, 101, pollPayload)
	if !ok {
		t.Fatal("full-continuation poll at captured short 0x15 branch should be deferred")
	}
	if len(frames) != 0 {
		t.Fatalf("full-continuation poll stole %d frames from captured short 0x15 branch", len(frames))
	}

	frames, ok = session.framesForClient(0x08, 102, short15Payload)
	if !ok {
		t.Fatal("exact short 0x15 should consume captured response branch")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x0b, 0x05})

	frames, ok = session.framesForClient(0x08, 103, pollPayload)
	if !ok {
		t.Fatal("full-continuation poll should defer at later 0x06 response branch")
	}
	if len(frames) != 0 {
		t.Fatalf("full-continuation poll stole %d frames from later 0x06 branch", len(frames))
	}
	if kind, ok := session.nextCapturedSelectedAccountRequestKind(); !ok || kind != 0x06 {
		t.Fatalf("next captured selected-account kind = 0x%02x ok=%v, want pending 0x06", kind, ok)
	}
}

func TestCaptureReplaySelectedAccountPost25FullContinuationPreservesNonStatus15Branch(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
	{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca8401000000250000000400000003","frame_ts":1.020,"frame_order":12,"frame_offset":40}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":13,"payload_hex":"010000f1346a30ca84000000050000000411223344","frame_ts":1.030,"frame_order":13,"frame_offset":60}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":14,"payload_hex":"0000f1346a30ca8401000000240000000400000000","frame_ts":1.040,"frame_order":14,"frame_offset":80}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":15,"payload_hex":"0000f1346a30ca8401000000150000000d00000002a803a2c815ff00000000c40940","frame_ts":1.050,"frame_order":15,"frame_offset":100}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":16,"payload_hex":"010000f1346a30ca84000000050000000455667788","frame_ts":1.060,"frame_order":120,"frame_offset":120}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":17,"payload_hex":"010000f1346a30ca840000000b000000048899aabb","frame_ts":1.061,"frame_order":121,"frame_offset":140}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":18,"payload_hex":"0000f1346a30ca8401000000060000000400000004","frame_ts":1.070,"frame_order":122,"frame_offset":160}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":19,"payload_hex":"010000f1346a30ca84000000050000000499aabbcc","frame_ts":1.080,"frame_order":123,"frame_offset":180}
	`)
	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountAllowPost25Poll:            true,
		SelectedAccountPost25PollFullContinuation: true,
		SelectedAccountTerminalMode:               selectedAccountTerminalModeMinimalPollPost15State,
	})
	branch25Payload := mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000000400000003")
	long15Payload := mustDecodeHexForTest(t, "0000f1346a30ca8401000000150000000d00000002a803a2c815ff00000000c40940")
	pollPayload := mustDecodeHexForTest(t, "0000f1346a30ca84010000000f000000010000000000")

	frames, ok := session.framesForClient(0x08, 99, branch25Payload)
	if !ok {
		t.Fatal("initial selected-account 0x25 should be handled")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	frames, ok = session.framesForClient(0x08, 100, pollPayload)
	if !ok {
		t.Fatal("post-0x25 poll should cross captured no-response 0x24")
	}
	if len(frames) != 0 {
		t.Fatalf("post-0x25 poll returned %d frames, want no response at captured 0x24", len(frames))
	}

	frames, ok = session.framesForClient(0x08, 101, pollPayload)
	if !ok {
		t.Fatal("full-continuation poll at captured non-status 0x15 branch should be deferred")
	}
	if len(frames) != 0 {
		t.Fatalf("full-continuation poll stole %d frames from captured non-status 0x15 branch", len(frames))
	}

	frames, ok = session.framesForClient(0x08, 102, long15Payload)
	if !ok {
		t.Fatal("live selected-account 0x15 should consume preserved non-status branch")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05, 0x0b})
}

func TestCaptureReplaySelectedAccountPost25FullContinuationAnswersPreservedNonStatus15PollWithMinimalStatus(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
	{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca8401000000250000000400000003","frame_ts":1.020,"frame_order":12,"frame_offset":40}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":13,"payload_hex":"010000f1346a30ca84000000050000000411223344","frame_ts":1.030,"frame_order":13,"frame_offset":60}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":14,"payload_hex":"0000f1346a30ca8401000000240000000400000000","frame_ts":1.040,"frame_order":14,"frame_offset":80}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":15,"payload_hex":"0000f1346a30ca8401000000150000000d00000002a803a2c815ff00000000c40940","frame_ts":1.050,"frame_order":15,"frame_offset":100}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":16,"payload_hex":"010000f1346a30ca84000000050000000455667788","frame_ts":1.060,"frame_order":120,"frame_offset":120}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":17,"payload_hex":"010000f1346a30ca840000000b000000048899aabb","frame_ts":1.061,"frame_order":121,"frame_offset":140}
	`)
	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountAllowPost25Poll:                   true,
		SelectedAccountPost25PollFullContinuation:        true,
		SelectedAccountStatusOnPreservedNonStatus15Polls: true,
		SelectedAccountTerminalMode:                      selectedAccountTerminalModeMinimalPollPost15State,
	})
	branch25Payload := mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000000400000003")
	long15Payload := mustDecodeHexForTest(t, "0000f1346a30ca8401000000150000000d00000002a803a2c815ff00000000c40940")
	pollPayload := mustDecodeHexForTest(t, "0000f1346a30ca84010000000f000000010000000000")

	frames, ok := session.framesForClient(0x08, 99, branch25Payload)
	if !ok {
		t.Fatal("initial selected-account 0x25 should be handled")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	frames, ok = session.framesForClient(0x08, 100, pollPayload)
	if !ok {
		t.Fatal("post-0x25 poll should cross captured no-response 0x24")
	}
	if len(frames) != 0 {
		t.Fatalf("post-0x25 poll returned %d frames, want no response at captured 0x24", len(frames))
	}

	preservedIndex := session.eventIndex
	frames, ok = session.framesForClient(0x08, 101, pollPayload)
	if !ok {
		t.Fatal("poll at preserved non-status 0x15 should be answered")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	if len(frames[0].payload) != 23 {
		t.Fatalf("minimal status payload length = %d, want 23", len(frames[0].payload))
	}
	if session.eventIndex != preservedIndex {
		t.Fatalf("minimal status advanced eventIndex to %d, want %d", session.eventIndex, preservedIndex)
	}

	frames, ok = session.framesForClient(0x08, 102, long15Payload)
	if !ok {
		t.Fatal("live selected-account 0x15 should still consume preserved branch")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05, 0x0b})
}

func TestCaptureReplaySelectedAccountPost25FullContinuationReleasesNonStatus15BranchAfterPolls(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
	{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca8401000000250000000400000003","frame_ts":1.020,"frame_order":12,"frame_offset":40}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":13,"payload_hex":"010000f1346a30ca84000000050000000411223344","frame_ts":1.030,"frame_order":13,"frame_offset":60}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":14,"payload_hex":"0000f1346a30ca8401000000240000000400000000","frame_ts":1.040,"frame_order":14,"frame_offset":80}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":15,"payload_hex":"0000f1346a30ca8401000000150000000d00000002a803a2c815ff00000000c40940","frame_ts":1.050,"frame_order":15,"frame_offset":100}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":16,"payload_hex":"010000f1346a30ca84000000050000000455667788","frame_ts":1.060,"frame_order":120,"frame_offset":120}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":17,"payload_hex":"010000f1346a30ca840000000b000000048899aabb","frame_ts":1.061,"frame_order":121,"frame_offset":140}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":18,"payload_hex":"0000f1346a30ca8401000000060000000400000004","frame_ts":1.070,"frame_order":122,"frame_offset":160}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":19,"payload_hex":"010000f1346a30ca84000000050000000499aabbcc","frame_ts":1.080,"frame_order":123,"frame_offset":180}
	`)
	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountAllowPost25Poll:                true,
		SelectedAccountPost25PollFullContinuation:     true,
		SelectedAccountReleaseNonStatus15AfterPolls:   3,
		SelectedAccountTerminalMode:                   selectedAccountTerminalModeMinimalPollPost15State,
		SelectedAccountPromotePost15Skipped24Response: true,
	})
	branch25Payload := mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000000400000003")
	pollPayload := mustDecodeHexForTest(t, "0000f1346a30ca84010000000f000000010000000000")

	frames, ok := session.framesForClient(0x08, 99, branch25Payload)
	if !ok {
		t.Fatal("initial selected-account 0x25 should be handled")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	frames, ok = session.framesForClient(0x08, 100, pollPayload)
	if !ok {
		t.Fatal("post-0x25 poll should cross captured no-response 0x24")
	}
	if len(frames) != 0 {
		t.Fatalf("post-0x25 poll returned %d frames, want no response at captured 0x24", len(frames))
	}

	for i := 0; i < 2; i++ {
		frames, ok = session.framesForClient(0x08, uint32(101+i), pollPayload)
		if !ok {
			t.Fatalf("full-continuation poll %d at captured non-status 0x15 branch should defer", i+1)
		}
		if len(frames) != 0 {
			t.Fatalf("full-continuation poll %d stole %d frames from captured non-status 0x15 branch", i+1, len(frames))
		}
	}

	frames, ok = session.framesForClient(0x08, 103, pollPayload)
	if !ok {
		t.Fatal("third full-continuation poll should release captured non-status 0x15 branch")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05, 0x0b})
}

func TestCaptureReplaySelectedAccountPost25Short15FindsTerminalBranch(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
	{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":15,"payload_hex":"0000f1346a30ca84010000001500000005000000020100000000","frame_ts":1.050,"frame_order":100,"frame_offset":100}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":16,"payload_hex":"010000f1346a30ca840000000b000000048899aabb","frame_ts":1.060,"frame_order":101,"frame_offset":120}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":17,"payload_hex":"0000f1346a30ca840100000015000000040000000600000000","frame_ts":1.070,"frame_order":102,"frame_offset":140}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":18,"payload_hex":"0000f1346a30ca840100000012000000010000000000","frame_ts":1.080,"frame_order":103,"frame_offset":160}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":19,"payload_hex":"0000f1346a30ca840100000025000000040000000700000000","frame_ts":1.090,"frame_order":104,"frame_offset":180}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":20,"payload_hex":"0000f1346a30ca84010000000e0000000400000008141c102a","frame_ts":1.100,"frame_order":105,"frame_offset":200}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":21,"payload_hex":"0000f1346a30ca8401000000150000000300000006ec0000","frame_ts":1.110,"frame_order":106,"frame_offset":220}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":22,"payload_hex":"010000f1346a30ca840000000b00000004aabbccdd","frame_ts":1.120,"frame_order":107,"frame_offset":240}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":23,"payload_hex":"010000f1346a30ca84000000010000000411223344","frame_ts":1.130,"frame_order":108,"frame_offset":260}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":24,"payload_hex":"010000f1346a30ca84000000020000000455667788","frame_ts":1.140,"frame_order":109,"frame_offset":280}
	`)
	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountAllowPost25Poll:            true,
		SelectedAccountPost25PollFullContinuation: true,
		SelectedAccountTerminalMode:               selectedAccountTerminalModeMinimalPollPost15State,
	})
	session.selectedAccountPromoted25 = true
	liveFinal15Payload := mustDecodeHexForTest(t, "0000f1346a30ca8401000000150000000300000000ee0000")

	frames, ok := session.framesForClient(0x08, 99, liveFinal15Payload)
	if !ok {
		t.Fatal("live terminal short 0x15 should find compatible captured terminal branch")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x0b, 0x01, 0x02})
	if got := hex.EncodeToString(frames[0].payload); got != "010000f1346a30ca840000000b00000004aabbccdd" {
		t.Fatalf("terminal 0x15 response = %s", got)
	}
}

func TestCaptureReplaySelectedAccountPost25Short15SkipsRespondingStatusToTerminalBranch(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
	{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":15,"payload_hex":"0000f1346a30ca8401000000240000000400000006","frame_ts":1.050,"frame_order":100,"frame_offset":100}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":16,"payload_hex":"010000f1346a30ca84000000050000000455667788","frame_ts":1.060,"frame_order":101,"frame_offset":120}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":17,"payload_hex":"0000f1346a30ca84010000000f000000010000000000","frame_ts":1.070,"frame_order":102,"frame_offset":140}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":18,"payload_hex":"010000f1346a30ca84000000050000000499aabbcc","frame_ts":1.080,"frame_order":103,"frame_offset":160}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":19,"payload_hex":"0000f1346a30ca8401000000150000000200000199a1a0","frame_ts":1.090,"frame_order":104,"frame_offset":180}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":20,"payload_hex":"010000f1346a30ca84000000050000000422334455","frame_ts":1.100,"frame_order":105,"frame_offset":200}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":21,"payload_hex":"0000f1346a30ca84010000000e0000000400000008141c102a","frame_ts":1.110,"frame_order":106,"frame_offset":220}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":22,"payload_hex":"0000f1346a30ca8401000000150000000300000006ec0000","frame_ts":1.120,"frame_order":107,"frame_offset":240}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":23,"payload_hex":"010000f1346a30ca840000000b00000004aabbccdd","frame_ts":1.130,"frame_order":108,"frame_offset":260}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":24,"payload_hex":"010000f1346a30ca84000000010000000411223344","frame_ts":1.140,"frame_order":109,"frame_offset":280}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":25,"payload_hex":"010000f1346a30ca84000000020000000455667788","frame_ts":1.150,"frame_order":110,"frame_offset":300}
	`)
	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountAllowPost25Poll:                true,
		SelectedAccountPost25PollFullContinuation:     true,
		SelectedAccountTerminalMode:                   selectedAccountTerminalModeMinimalPollPost15State,
		SelectedAccountPromotePost15Skipped24Response: true,
	})
	session.selectedAccountPromoted25 = true
	liveFinal15Payload := mustDecodeHexForTest(t, "0000f1346a30ca8401000000150000000300000000ee0000")

	frames, ok := session.framesForClient(0x08, 99, liveFinal15Payload)
	if !ok {
		t.Fatal("live terminal short 0x15 should skip responding status branches and find terminal branch")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x0b, 0x01, 0x02})
	if got := hex.EncodeToString(frames[0].payload); got != "010000f1346a30ca840000000b00000004aabbccdd" {
		t.Fatalf("terminal 0x15 response = %s", got)
	}
}

func TestCaptureReplaySelectedAccountPost25Short15SkipsNoResponseContinuationToTerminalBranch(t *testing.T) {
	terminal0B := hex.EncodeToString(selectedAccountResponsePayloadForTest(0x0b, 4))
	terminal01 := hex.EncodeToString(selectedAccountResponsePayloadForTest(0x01, 4))
	terminal02 := hex.EncodeToString(selectedAccountResponsePayloadForTest(0x02, 4))
	replay := loadCaptureReplayForTest(t, `
	{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":10,"payload_hex":"0000f1346a30ca84010000000600000000","frame_ts":1.000,"frame_order":10,"frame_offset":0}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":11,"payload_hex":"0000f1346a30ca84010000001500000003000000","frame_ts":1.010,"frame_order":11,"frame_offset":20}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":20,"payload_hex":"`+terminal0B+`","frame_ts":1.020,"frame_order":12,"frame_offset":40}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":21,"payload_hex":"`+terminal01+`","frame_ts":1.030,"frame_order":13,"frame_offset":60}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":22,"payload_hex":"`+terminal02+`","frame_ts":1.040,"frame_order":14,"frame_offset":80}
	`)
	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountAllowPost25Poll:            true,
		SelectedAccountPost25PollFullContinuation: true,
		SelectedAccountTerminalMode:               selectedAccountTerminalModeMinimalPollPost15State,
	})
	if !session.selectConnectionByIndex(0) {
		t.Fatal("missing synthetic activity connection")
	}
	session.selectedAccountPromoted25 = true
	liveFinal15Payload := mustDecodeHexForTest(t, "0000f1346a30ca84010000001500000003000000")

	frames, ok := session.futureSelectedAccountPost25Short15ContinuationFrames(liveFinal15Payload)
	if !ok {
		t.Fatal("live terminal short 0x15 should skip no-response continuation rows and find terminal branch")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x0b, 0x01, 0x02})
}

func TestCaptureReplaySelectedAccountPost25LivePollDoesNotStealSensorUpdate(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
	{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":15,"payload_hex":"0000f1346a30ca8401000000060000000400000000","frame_ts":1.050,"frame_order":100,"frame_offset":100}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":16,"payload_hex":"010000f1346a30ca8400000005000000048899aabb","frame_ts":1.060,"frame_order":101,"frame_offset":120}
	`)
	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountAllowPost25Poll:            true,
		SelectedAccountPost25PollFullContinuation: true,
		SelectedAccountTerminalMode:               selectedAccountTerminalModeMinimalPollPost15State,
	})
	session.selectedAccountPromoted25 = true
	pollPayload := mustDecodeHexForTest(t, "0000f1346a30ca84010000000f000000010000000000")

	frames, ok := session.framesForClient(0x08, 99, pollPayload)
	if !ok {
		t.Fatal("live 0x0f should be handled as a deferred poll")
	}
	if len(frames) != 0 {
		t.Fatalf("live 0x0f stole %d captured 0x06 response frames", len(frames))
	}
	if session.eventIndex != 0 {
		t.Fatalf("event index = %d, want preserved captured 0x06 branch at 0", session.eventIndex)
	}
}

func TestCaptureReplaySelectedAccountPost25StatusOnlyPollDoesNotStealSmall06Status(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
	{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":15,"payload_hex":"0000f1346a30ca8401000000060000000405060708","frame_ts":1.050,"frame_order":100,"frame_offset":100}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":16,"payload_hex":"010000f1346a30ca8400000005000000048899aabb","frame_ts":1.060,"frame_order":101,"frame_offset":120}
	`)
	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountAllowPost25Poll:              true,
		SelectedAccountPost25PollStatusOnly:         true,
		SelectedAccountStrict06ResponseBurstMatch:   true,
		SelectedAccountReleaseNonStatus06AfterPolls: 1,
		SelectedAccountTerminalMode:                 selectedAccountTerminalModeMinimalPollPost15State,
	})
	session.selectedAccountPromoted25 = true
	session.selectedAccountRespondedLarge15 = true
	pollPayload := mustDecodeHexForTest(t, "0000f1346a30ca84010000000f000000010000000000")
	live06Payload := mustDecodeHexForTest(t, "0000f1346a30ca8401000000060000000405060708")

	frames, ok := session.framesForClient(0x08, 99, pollPayload)
	if !ok {
		t.Fatal("post-0x25 poll should be accepted at captured 0x06 branch")
	}
	if len(frames) != 0 {
		t.Fatalf("post-0x25 poll stole %d captured 0x06 response frames", len(frames))
	}
	if session.eventIndex != 0 {
		t.Fatalf("post-0x25 poll advanced eventIndex to %d, want preserved captured 0x06 branch at 0", session.eventIndex)
	}

	frames, ok = session.framesForClient(0x08, 100, live06Payload)
	if !ok {
		t.Fatal("compatible live selected-account 0x06 should consume preserved small 0x05 branch")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	if session.eventIndex != 2 {
		t.Fatalf("live 0x06 advanced eventIndex to %d, want 2", session.eventIndex)
	}
}

func TestCaptureReplaySelectedAccountPost25StatusOnlyPollReleasesDeferredSmall06BeforeTimelineNoResponse(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
	{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":15,"payload_hex":"0000f1346a30ca8401000000060000000c0000000000319862aaaa000000000080","frame_ts":1.050,"frame_order":100,"frame_offset":100}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":16,"payload_hex":"010000f1346a30ca8400000005000000048899aabb","frame_ts":1.060,"frame_order":101,"frame_offset":120}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":17,"payload_hex":"0000f1346a30ca8401000000060000000c0000000000319862bbbb000000000020","frame_ts":1.070,"frame_order":102,"frame_offset":140}
	`)
	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountAllowPost25Poll:              true,
		SelectedAccountPost25PollStatusOnly:         true,
		SelectedAccountStrict06ResponseBurstMatch:   true,
		SelectedAccountReleaseNonStatus06AfterPolls: 1,
		SelectedAccountTerminalMode:                 selectedAccountTerminalModeMinimalPollPost15State,
	})
	session.selectedAccountPromoted25 = true
	session.selectedAccountRespondedLarge15 = true
	pollPayload := mustDecodeHexForTest(t, "0000f1346a30ca84010000000f000000010000000000")
	live06Payload := mustDecodeHexForTest(t, "0000f1346a30ca8401000000060000000c0000000000319862bbbb000000000020")

	frames, ok := session.framesForClient(0x08, 99, pollPayload)
	if !ok {
		t.Fatal("post-0x25 poll should be accepted at captured 0x06 branch")
	}
	if len(frames) != 0 {
		t.Fatalf("post-0x25 poll stole %d captured 0x06 response frames", len(frames))
	}
	if session.eventIndex != 0 {
		t.Fatalf("post-0x25 poll advanced eventIndex to %d, want preserved captured 0x06 branch at 0", session.eventIndex)
	}

	frames, ok = session.framesForClient(0x08, 100, live06Payload)
	if !ok {
		t.Fatal("compatible live selected-account 0x06 should release deferred small 0x05 branch")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	if got := hex.EncodeToString(frames[0].payload); got != "010000f1346a30ca8400000005000000048899aabb" {
		t.Fatalf("live 0x06 payload = %s, want deferred small 0x05 response", got)
	}
	if session.eventIndex != 2 {
		t.Fatalf("live 0x06 advanced eventIndex to %d, want 2", session.eventIndex)
	}
}

func TestCaptureReplaySelectedAccountPost25PollDoesNotStealResponding24Branch(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
	{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca8401000000250000000400000003","frame_ts":1.020,"frame_order":12,"frame_offset":40}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":13,"payload_hex":"010000f1346a30ca84000000050000000411223344","frame_ts":1.030,"frame_order":13,"frame_offset":60}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":14,"payload_hex":"0000f1346a30ca8401000000240000000400000000","frame_ts":1.040,"frame_order":14,"frame_offset":80}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":15,"payload_hex":"0000f1346a30ca8401000000150000000200000199a1a0","frame_ts":1.050,"frame_order":15,"frame_offset":100}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":16,"payload_hex":"010000f1346a30ca840000000b000000048899aabb","frame_ts":1.060,"frame_order":16,"frame_offset":120}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":17,"payload_hex":"0000f1346a30ca8401000000240000000400000000","frame_ts":1.070,"frame_order":17,"frame_offset":140}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":18,"payload_hex":"010000f1346a30ca84000000050000000455667788","frame_ts":1.080,"frame_order":18,"frame_offset":160}
	`)
	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountAllowPost25Poll:      true,
		SelectedAccountPost25PollStatusOnly: true,
		SelectedAccountTerminalMode:         selectedAccountTerminalModeMinimalPollPost15State,
	})
	branch25Payload := mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000000400000003")
	short15Payload := mustDecodeHexForTest(t, "0000f1346a30ca8401000000150000000200000199a1a0")
	pollPayload := mustDecodeHexForTest(t, "0000f1346a30ca84010000000f000000010000000000")

	frames, ok := session.framesForClient(0x08, 99, branch25Payload)
	if !ok {
		t.Fatal("initial selected-account 0x25 should be handled")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	frames, ok = session.framesForClient(0x08, 100, pollPayload)
	if !ok {
		t.Fatal("post-0x25 poll should cross captured no-response 0x24")
	}
	if len(frames) != 0 {
		t.Fatalf("post-0x25 poll returned %d frames, want no response at captured 0x24", len(frames))
	}

	frames, ok = session.framesForClient(0x08, 101, short15Payload)
	if !ok {
		t.Fatal("exact short 0x15 should consume captured response branch")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x0b})
	pending24Index := session.eventIndex

	frames, ok = session.framesForClient(0x08, 102, pollPayload)
	if !ok {
		t.Fatal("post-short-0x15 poll should preserve captured responding 0x24")
	}
	if len(frames) != 0 {
		t.Fatalf("post-short-0x15 poll stole %d frames from captured responding 0x24", len(frames))
	}
	if session.eventIndex != pending24Index {
		t.Fatalf("post-short-0x15 poll advanced eventIndex to %d, want %d", session.eventIndex, pending24Index)
	}
}

func TestCaptureReplaySelectedAccountPost25PollCanReleaseResponding24AfterRepeatedPolls(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
	{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca8401000000250000000400000003","frame_ts":1.020,"frame_order":12,"frame_offset":40}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":13,"payload_hex":"010000f1346a30ca84000000050000000411223344","frame_ts":1.030,"frame_order":13,"frame_offset":60}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":14,"payload_hex":"0000f1346a30ca8401000000240000000400000000","frame_ts":1.040,"frame_order":14,"frame_offset":80}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":15,"payload_hex":"0000f1346a30ca8401000000150000000200000199a1a0","frame_ts":1.050,"frame_order":15,"frame_offset":100}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":16,"payload_hex":"010000f1346a30ca840000000b000000048899aabb","frame_ts":1.060,"frame_order":16,"frame_offset":120}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":17,"payload_hex":"0000f1346a30ca8401000000240000000400000000","frame_ts":1.070,"frame_order":17,"frame_offset":140}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":18,"payload_hex":"010000f1346a30ca84000000050000000455667788","frame_ts":1.080,"frame_order":18,"frame_offset":160}
	`)
	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountAllowPost25Poll:               true,
		SelectedAccountPost25PollStatusOnly:          true,
		SelectedAccountTerminalMode:                  selectedAccountTerminalModeMinimalPollPost15State,
		SelectedAccountReleaseResponding24AfterPolls: 3,
	})
	branch25Payload := mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000000400000003")
	short15Payload := mustDecodeHexForTest(t, "0000f1346a30ca8401000000150000000200000199a1a0")
	pollPayload := mustDecodeHexForTest(t, "0000f1346a30ca84010000000f000000010000000000")

	frames, ok := session.framesForClient(0x08, 99, branch25Payload)
	if !ok {
		t.Fatal("initial selected-account 0x25 should be handled")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	frames, ok = session.framesForClient(0x08, 100, pollPayload)
	if !ok {
		t.Fatal("post-0x25 poll should handle captured no-response 0x24")
	}
	if len(frames) != 0 {
		t.Fatalf("post-0x25 poll returned %d frames, want no response at captured no-response 0x24", len(frames))
	}

	frames, ok = session.framesForClient(0x08, 101, short15Payload)
	if !ok {
		t.Fatal("exact short 0x15 should consume captured response branch")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x0b})
	pending24Index := session.eventIndex

	for i := 0; i < 2; i++ {
		frames, ok = session.framesForClient(0x08, uint32(102+i), pollPayload)
		if !ok {
			t.Fatalf("deferred poll %d should be handled", i+1)
		}
		if len(frames) != 0 {
			t.Fatalf("deferred poll %d returned %d frames, want none", i+1, len(frames))
		}
		if session.eventIndex != pending24Index {
			t.Fatalf("deferred poll %d advanced eventIndex to %d, want %d", i+1, session.eventIndex, pending24Index)
		}
	}

	frames, ok = session.framesForClient(0x08, 104, pollPayload)
	if !ok {
		t.Fatal("third repeated poll should release captured responding 0x24 branch")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	if gotKind := capturedSelectedAccountRequestKind(frames[0].selectedAccountCapturedRequest); gotKind != 0x24 {
		t.Fatalf("captured request kind = 0x%02x, want 0x24", gotKind)
	}
	if gotKind := capturedSelectedAccountRequestKind(frames[0].selectedAccountLiveRequest); gotKind != 0x0f {
		t.Fatalf("live request kind = 0x%02x, want 0x0f", gotKind)
	}
	if session.eventIndex == pending24Index {
		t.Fatal("released responding 0x24 branch did not advance eventIndex")
	}
}

func TestCaptureReplaySelectedAccountPost24ReleaseShort15UsesCapturedContinuation(t *testing.T) {
	large15Response := hex.EncodeToString(selectedAccountResponsePayloadForTest(0x05, 257))
	replay := loadCaptureReplayForTest(t, `
	{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca8401000000250000000400000003","frame_ts":1.020,"frame_order":12,"frame_offset":40}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":13,"payload_hex":"010000f1346a30ca84000000050000000411223344","frame_ts":1.030,"frame_order":13,"frame_offset":60}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":14,"payload_hex":"0000f1346a30ca8401000000240000000400000000","frame_ts":1.040,"frame_order":14,"frame_offset":80}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":15,"payload_hex":"010000f1346a30ca84000000050000002d000000003231986286c1600000000017780000003408e4ee2807fff140aebf902100000000005283","frame_ts":1.050,"frame_order":15,"frame_offset":100}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":16,"payload_hex":"0000f1346a30ca84010000000f000000010000000000","frame_ts":1.060,"frame_order":16,"frame_offset":120}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":17,"payload_hex":"010000f1346a30ca84000000050000001600000000412815d7f20420000000000a5060000020c0","frame_ts":1.070,"frame_order":17,"frame_offset":140}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":18,"payload_hex":"0000f1346a30ca84010000000f000000010000000000","frame_ts":1.080,"frame_order":18,"frame_offset":160}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":19,"payload_hex":"0000f1346a30ca84010000001100000008000000000000000580000003","frame_ts":1.090,"frame_order":19,"frame_offset":180}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":20,"payload_hex":"0000f1346a30ca8401000000150000001600000000b0660472771600000061880102393b8afffffffea120","frame_ts":1.100,"frame_order":20,"frame_offset":200}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":21,"payload_hex":"`+large15Response+`","frame_ts":1.110,"frame_order":21,"frame_offset":220}
	`)
	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountAllowPost25Poll:               true,
		SelectedAccountPost25PollStatusOnly:          true,
		SelectedAccountTerminalMode:                  selectedAccountTerminalModeMinimalPollPost15State,
		SelectedAccountReleaseResponding24AfterPolls: 3,
	})
	branch25Payload := mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000000400000003")
	pollPayload := mustDecodeHexForTest(t, "0000f1346a30ca84010000000f000000010000000000")
	short15Payload := mustDecodeHexForTest(t, "0000f1346a30ca8401000000150000000300000000ee0000")

	frames, ok := session.framesForClient(0x08, 99, branch25Payload)
	if !ok {
		t.Fatal("initial selected-account 0x25 should be handled")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	pending24Index := session.eventIndex

	for i := 0; i < 2; i++ {
		frames, ok = session.framesForClient(0x08, uint32(100+i), pollPayload)
		if !ok {
			t.Fatalf("deferred poll %d should preserve captured responding 0x24", i+1)
		}
		if len(frames) != 0 {
			t.Fatalf("deferred poll %d returned %d frames, want none", i+1, len(frames))
		}
		if session.eventIndex != pending24Index {
			t.Fatalf("deferred poll %d advanced eventIndex to %d, want %d", i+1, session.eventIndex, pending24Index)
		}
	}

	frames, ok = session.framesForClient(0x08, 102, pollPayload)
	if !ok {
		t.Fatal("third repeated poll should release captured responding 0x24 branch")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	after24ReleaseIndex := session.eventIndex
	if after24ReleaseIndex == pending24Index {
		t.Fatal("released responding 0x24 branch did not advance eventIndex")
	}

	frames, ok = session.framesForClient(0x08, 103, short15Payload)
	if !ok {
		t.Fatal("short 0x15 after responding 0x24 release should consume captured continuation 0x15")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	body, ok := capturedSelectedAccountResponseBody(frames[0].payload, 0x05)
	if !ok {
		t.Fatal("continuation response is not selected-account kind 0x05")
	}
	if len(body) <= 256 {
		t.Fatalf("continuation response body len = %d, want large captured 0x15 response", len(body))
	}
	if gotKind := capturedSelectedAccountRequestKind(frames[0].selectedAccountCapturedRequest); gotKind != 0x15 {
		t.Fatalf("captured request kind = 0x%02x, want 0x15", gotKind)
	}
	if gotKind := capturedSelectedAccountRequestKind(frames[0].selectedAccountLiveRequest); gotKind != 0x15 {
		t.Fatalf("live request kind = 0x%02x, want 0x15", gotKind)
	}
	if session.eventIndex == after24ReleaseIndex {
		t.Fatal("post-0x24 short 0x15 did not advance eventIndex")
	}
}

func TestCaptureReplaySelectedAccountPost25PollCanReleaseResponding25AfterRepeatedPolls(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
	{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca8401000000250000000400000003","frame_ts":1.020,"frame_order":12,"frame_offset":40}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":13,"payload_hex":"010000f1346a30ca84000000050000000411223344","frame_ts":1.030,"frame_order":13,"frame_offset":60}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":14,"payload_hex":"0000f1346a30ca8401000000250000000400000004","frame_ts":1.040,"frame_order":14,"frame_offset":80}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":15,"payload_hex":"010000f1346a30ca84000000050000000455667788","frame_ts":1.050,"frame_order":15,"frame_offset":100}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":16,"payload_hex":"0000f1346a30ca84010000000f000000010000000000","frame_ts":1.060,"frame_order":16,"frame_offset":120}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":17,"payload_hex":"010000f1346a30ca840000000b000000048899aabb","frame_ts":1.070,"frame_order":17,"frame_offset":140}
	`)
	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountAllowPost25Poll:               true,
		SelectedAccountPost25PollFullContinuation:    true,
		SelectedAccountPost25PollBurstContinuation:   true,
		SelectedAccountTerminalMode:                  selectedAccountTerminalModeMinimalPollPost15State,
		SelectedAccountReleaseResponding25AfterPolls: 3,
	})
	initial25Payload := mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000000400000003")
	pollPayload := mustDecodeHexForTest(t, "0000f1346a30ca84010000000f000000010000000000")

	frames, ok := session.framesForClient(0x08, 99, initial25Payload)
	if !ok {
		t.Fatal("initial selected-account 0x25 should be handled")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	pending25Index := session.eventIndex

	for i := 0; i < 2; i++ {
		frames, ok = session.framesForClient(0x08, uint32(100+i), pollPayload)
		if !ok {
			t.Fatalf("deferred poll %d should preserve captured responding 0x25", i+1)
		}
		if len(frames) != 0 {
			t.Fatalf("deferred poll %d returned %d frames, want none", i+1, len(frames))
		}
		if session.eventIndex != pending25Index {
			t.Fatalf("deferred poll %d advanced eventIndex to %d, want %d", i+1, session.eventIndex, pending25Index)
		}
	}

	frames, ok = session.framesForClient(0x08, 102, pollPayload)
	if !ok {
		t.Fatal("third repeated poll should release captured responding 0x25 branch")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	if gotKind := capturedSelectedAccountRequestKind(frames[0].selectedAccountCapturedRequest); gotKind != 0x25 {
		t.Fatalf("captured request kind = 0x%02x, want 0x25", gotKind)
	}
	if gotKind := capturedSelectedAccountRequestKind(frames[0].selectedAccountLiveRequest); gotKind != 0x0f {
		t.Fatalf("live request kind = 0x%02x, want 0x0f", gotKind)
	}
	if session.eventIndex == pending25Index {
		t.Fatal("released responding 0x25 branch did not advance eventIndex")
	}
}

func TestCaptureReplaySelectedAccountPost25StatusOnlyPollDoesNotStealResponding25AfterLarge15(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
	{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca8401000000250000000400000003","frame_ts":1.020,"frame_order":12,"frame_offset":40}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":13,"payload_hex":"010000f1346a30ca84000000050000000411223344","frame_ts":1.030,"frame_order":13,"frame_offset":60}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":14,"payload_hex":"0000f1346a30ca8401000000250000000400000004","frame_ts":1.040,"frame_order":14,"frame_offset":80}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":15,"payload_hex":"010000f1346a30ca84000000050000000455667788","frame_ts":1.050,"frame_order":15,"frame_offset":100}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":16,"payload_hex":"0000f1346a30ca8401000000060000000400000001","frame_ts":1.060,"frame_order":16,"frame_offset":120}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":17,"payload_hex":"010000f1346a30ca840000000b000000048899aabb","frame_ts":1.070,"frame_order":17,"frame_offset":140}
	`)
	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountAllowPost25Poll:      true,
		SelectedAccountPost25PollStatusOnly: true,
		SelectedAccountTerminalMode:         selectedAccountTerminalModeMinimalPollPost15State,
	})
	initial25Payload := mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000000400000003")
	pollPayload := mustDecodeHexForTest(t, "0000f1346a30ca84010000000f000000010000000000")

	frames, ok := session.framesForClient(0x08, 99, initial25Payload)
	if !ok {
		t.Fatal("initial selected-account 0x25 should be handled")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	session.selectedAccountRespondedLarge15 = true
	pending25Index := session.eventIndex

	frames, ok = session.framesForClient(0x08, 100, pollPayload)
	if !ok {
		t.Fatal("status-only post-large poll should defer at captured responding 0x25")
	}
	if len(frames) != 0 {
		t.Fatalf("status-only poll stole %d frames from captured responding 0x25", len(frames))
	}
	if session.eventIndex != pending25Index {
		t.Fatalf("status-only poll advanced eventIndex to %d, want %d", session.eventIndex, pending25Index)
	}
}

func TestCaptureReplaySelectedAccountPost25PollCanReleaseNoResponse24AfterRepeatedPolls(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
	{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca8401000000250000000400000003","frame_ts":1.020,"frame_order":12,"frame_offset":40}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":13,"payload_hex":"010000f1346a30ca84000000050000000411223344","frame_ts":1.030,"frame_order":13,"frame_offset":60}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":14,"payload_hex":"0000f1346a30ca8401000000240000000400000000","frame_ts":1.040,"frame_order":14,"frame_offset":80}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":15,"payload_hex":"0000f1346a30ca8401000000150000000200000199a1a0","frame_ts":1.050,"frame_order":15,"frame_offset":100}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":16,"payload_hex":"010000f1346a30ca840000000b000000048899aabb","frame_ts":1.060,"frame_order":16,"frame_offset":120}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":17,"payload_hex":"0000f1346a30ca8401000000240000000400000000","frame_ts":1.070,"frame_order":17,"frame_offset":140}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":18,"payload_hex":"0000f1346a30ca8401000000150000000200000199a1a0","frame_ts":1.080,"frame_order":18,"frame_offset":160}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":19,"payload_hex":"010000f1346a30ca840000000b00000004aabbccdd","frame_ts":1.090,"frame_order":19,"frame_offset":180}
	`)
	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountAllowPost25Poll:                    true,
		SelectedAccountPost25PollStatusOnly:               true,
		SelectedAccountTerminalMode:                       selectedAccountTerminalModeMinimalPollPost15State,
		SelectedAccountReleaseNoResponse24AfterPolls:      2,
		SelectedAccountReleaseResponding24AfterPolls:      0,
		SelectedAccountReleaseNonStatus15AfterPolls:       0,
		SelectedAccountPromotePost15Skipped24Response:     false,
		SelectedAccountReleaseNonStatus15ToLiveAfterPolls: 0,
	})
	branch25Payload := mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000000400000003")
	short15Payload := mustDecodeHexForTest(t, "0000f1346a30ca8401000000150000000200000199a1a0")
	pollPayload := mustDecodeHexForTest(t, "0000f1346a30ca84010000000f000000010000000000")

	frames, ok := session.framesForClient(0x08, 99, branch25Payload)
	if !ok {
		t.Fatal("initial selected-account 0x25 should be handled")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	frames, ok = session.framesForClient(0x08, 100, pollPayload)
	if !ok {
		t.Fatal("post-0x25 poll should handle first captured no-response 0x24")
	}
	if len(frames) != 0 {
		t.Fatalf("first no-response 0x24 poll returned %d frames, want none", len(frames))
	}

	frames, ok = session.framesForClient(0x08, 101, short15Payload)
	if !ok {
		t.Fatal("exact short 0x15 should consume captured response branch")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x0b})
	pending24Index := session.eventIndex

	frames, ok = session.framesForClient(0x08, 102, pollPayload)
	if !ok {
		t.Fatal("first repeated poll at no-response 0x24 should be handled")
	}
	if len(frames) != 0 {
		t.Fatalf("first repeated no-response 0x24 poll returned %d frames, want none", len(frames))
	}
	if session.eventIndex != pending24Index {
		t.Fatalf("first repeated no-response 0x24 poll advanced eventIndex to %d, want %d", session.eventIndex, pending24Index)
	}

	frames, ok = session.framesForClient(0x08, 103, pollPayload)
	if !ok {
		t.Fatal("second repeated poll should release captured no-response 0x24")
	}
	if len(frames) != 0 {
		t.Fatalf("released no-response 0x24 returned %d frames, want none", len(frames))
	}
	if session.eventIndex == pending24Index {
		t.Fatal("released no-response 0x24 branch did not advance eventIndex")
	}

	frames, ok = session.framesForClient(0x08, 104, short15Payload)
	if !ok {
		t.Fatal("short 0x15 after released no-response 0x24 should consume next response branch")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x0b})
	if got := hex.EncodeToString(frames[0].payload); got != "010000f1346a30ca840000000b00000004aabbccdd" {
		t.Fatalf("second short 0x15 response = %s", got)
	}
}

func TestCaptureReplaySelectedAccountPost25PollArmsResponding06ForLive06(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
	{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca8401000000060000001000112233445566778899aabbccddeeff","frame_ts":1.020,"frame_order":12,"frame_offset":40}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":13,"payload_hex":"010000f1346a30ca840000000b000000048899aabb","frame_ts":1.030,"frame_order":13,"frame_offset":60}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":14,"payload_hex":"010000f1346a30ca8400000001000000020102","frame_ts":1.040,"frame_order":14,"frame_offset":80}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":15,"payload_hex":"010000f1346a30ca84000000020000000103","frame_ts":1.050,"frame_order":15,"frame_offset":100}
	`)
	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountAllowPost25Poll:              true,
		SelectedAccountPost25PollStatusOnly:         true,
		SelectedAccountReleaseNonStatus06AfterPolls: 1,
		SelectedAccountTerminalMode:                 selectedAccountTerminalModeMinimalPollPost15State,
	})
	session.selectedAccountPromoted25 = true
	session.selectedAccountRespondedLarge15 = true
	pollPayload := mustDecodeHexForTest(t, "0000f1346a30ca84010000000f000000010000000000")
	live06Payload := mustDecodeHexForTest(t, "0000f1346a30ca840100000006000000140011223344556677c0e009a2400000038420000000000100")

	frames, ok := session.framesForClient(0x08, 99, pollPayload)
	if !ok {
		t.Fatal("post-0x25 poll should arm captured responding 0x06 branch")
	}
	if len(frames) != 0 {
		t.Fatalf("armed 0x06 branch returned %d frames to poll, want none", len(frames))
	}
	if session.eventIndex != 0 {
		t.Fatalf("armed 0x06 branch advanced eventIndex to %d, want 0", session.eventIndex)
	}

	frames, ok = session.framesForClient(0x08, 100, live06Payload)
	if !ok {
		t.Fatal("compatible live 0x06 should release captured responding 0x06 branch")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x0b, 0x01, 0x02})
	if session.eventIndex != 4 {
		t.Fatalf("released 0x06 branch advanced eventIndex to %d, want 4", session.eventIndex)
	}
}

func TestCaptureReplaySelectedAccountPost25PollPromotesDeferredShort15AfterRepeatedPolls(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
	{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca8401000000250000000400000003","frame_ts":1.020,"frame_order":12,"frame_offset":40}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":13,"payload_hex":"010000f1346a30ca84000000050000000411223344","frame_ts":1.030,"frame_order":13,"frame_offset":60}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":14,"payload_hex":"0000f1346a30ca8401000000240000000400000000","frame_ts":1.040,"frame_order":14,"frame_offset":80}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":15,"payload_hex":"0000f1346a30ca8401000000150000000200000199a1a0","frame_ts":1.050,"frame_order":15,"frame_offset":100}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":16,"payload_hex":"010000f1346a30ca840000000b000000048899aabb","frame_ts":1.060,"frame_order":16,"frame_offset":120}
	`)
	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountAllowPost25Poll:              true,
		SelectedAccountPost25PollStatusOnly:         true,
		SelectedAccountReleaseNonStatus15AfterPolls: 3,
		SelectedAccountTerminalMode:                 selectedAccountTerminalModeMinimalPollPost15State,
	})
	branch25Payload := mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000000400000003")
	pollPayload := mustDecodeHexForTest(t, "0000f1346a30ca84010000000f000000010000000000")

	frames, ok := session.framesForClient(0x08, 99, branch25Payload)
	if !ok {
		t.Fatal("initial selected-account 0x25 should be handled")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	session.eventIndex = 3
	session.syncServerIndexToEventIndex(session.eventIndex)

	for i := 0; i < 2; i++ {
		frames, ok = session.framesForClient(0x08, uint32(101+i), pollPayload)
		if !ok {
			t.Fatalf("deferred poll %d should be handled", i+1)
		}
		if len(frames) != 0 {
			t.Fatalf("deferred poll %d returned %d frames, want none", i+1, len(frames))
		}
	}

	frames, ok = session.framesForClient(0x08, 103, pollPayload)
	if !ok {
		t.Fatal("third repeated poll should promote deferred short 0x15 branch")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x0b})
}

func TestCaptureReplaySelectedAccountPost25PollStatusOnlyAnswersPreservedNonStatus15PollWithMinimalStatus(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
	{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca8401000000250000000400000003","frame_ts":1.020,"frame_order":12,"frame_offset":40}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":13,"payload_hex":"010000f1346a30ca84000000050000000411223344","frame_ts":1.030,"frame_order":13,"frame_offset":60}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":14,"payload_hex":"0000f1346a30ca8401000000240000000400000000","frame_ts":1.040,"frame_order":14,"frame_offset":80}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":15,"payload_hex":"0000f1346a30ca8401000000150000000200000199a1a0","frame_ts":1.050,"frame_order":15,"frame_offset":100}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":16,"payload_hex":"010000f1346a30ca840000000b000000048899aabb","frame_ts":1.060,"frame_order":16,"frame_offset":120}
	`)
	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountAllowPost25Poll:                   true,
		SelectedAccountPost25PollStatusOnly:              true,
		SelectedAccountStatusOnPreservedNonStatus15Polls: true,
		SelectedAccountTerminalMode:                      selectedAccountTerminalModeMinimalPollPost15State,
	})
	branch25Payload := mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000000400000003")
	short15Payload := mustDecodeHexForTest(t, "0000f1346a30ca8401000000150000000200000199a1a0")
	pollPayload := mustDecodeHexForTest(t, "0000f1346a30ca84010000000f000000010000000000")

	frames, ok := session.framesForClient(0x08, 99, branch25Payload)
	if !ok {
		t.Fatal("initial selected-account 0x25 should be handled")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	session.eventIndex = 3
	session.syncServerIndexToEventIndex(session.eventIndex)
	preservedIndex := session.eventIndex

	frames, ok = session.framesForClient(0x08, 101, pollPayload)
	if !ok {
		t.Fatal("poll at preserved non-status 0x15 should be answered")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	if len(frames[0].payload) != 23 {
		t.Fatalf("minimal status payload length = %d, want 23", len(frames[0].payload))
	}
	if session.eventIndex != preservedIndex {
		t.Fatalf("minimal status advanced eventIndex to %d, want %d", session.eventIndex, preservedIndex)
	}

	frames, ok = session.framesForClient(0x08, 102, short15Payload)
	if !ok {
		t.Fatal("live selected-account 0x15 should still consume preserved branch")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x0b})
}

func TestCaptureReplaySelectedAccountPost25PollFullContinuationConsumesActivityRows(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
	{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca8401000000250000000400000003","frame_ts":1.020,"frame_order":12,"frame_offset":40}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":13,"payload_hex":"010000f1346a30ca84000000050000000411223344","frame_ts":1.030,"frame_order":13,"frame_offset":60}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":14,"payload_hex":"0000f1346a30ca8401000000240000000400000000","frame_ts":1.040,"frame_order":14,"frame_offset":80}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":15,"payload_hex":"0000f1346a30ca8401000000150000000200000199a1a0","frame_ts":1.050,"frame_order":15,"frame_offset":100}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":16,"payload_hex":"010000f1346a30ca840000000b000000048899aabb","frame_ts":1.060,"frame_order":16,"frame_offset":120}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":17,"payload_hex":"0000f1346a30ca8401000000250000000400000004","frame_ts":1.070,"frame_order":17,"frame_offset":140}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":18,"payload_hex":"0000f1346a30ca84010000001a0000000401020304","frame_ts":1.080,"frame_order":18,"frame_offset":160}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":19,"payload_hex":"010000f1346a30ca840000001800000004ccddee99","frame_ts":1.090,"frame_order":19,"frame_offset":180}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":20,"payload_hex":"0000f1346a30ca8401000000200000000405060708","frame_ts":1.100,"frame_order":20,"frame_offset":200}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":21,"payload_hex":"010000f1346a30ca840000000500000004ddeeff00","frame_ts":1.110,"frame_order":21,"frame_offset":220}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":22,"payload_hex":"0000f1346a30ca84010000002c00000004090a0b0c","frame_ts":1.120,"frame_order":22,"frame_offset":240}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":23,"payload_hex":"010000f1346a30ca84000000050000000401020304","frame_ts":1.130,"frame_order":23,"frame_offset":260}
	`)
	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountAllowPost25Poll:            true,
		SelectedAccountPost25PollFullContinuation: true,
		SelectedAccountTerminalMode:               selectedAccountTerminalModeMinimalPollPost15State,
	})
	branch25Payload := mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000000400000003")
	branch1APayload := mustDecodeHexForTest(t, "0000f1346a30ca84010000001a0000000401020304")
	branch20Payload := mustDecodeHexForTest(t, "0000f1346a30ca8401000000200000000405060708")
	pollPayload := mustDecodeHexForTest(t, "0000f1346a30ca84010000000f000000010000000000")

	frames, ok := session.framesForClient(0x08, 99, branch25Payload)
	if !ok {
		t.Fatal("initial selected-account 0x25 should be handled")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	frames, ok = session.framesForClient(0x08, 100, pollPayload)
	if !ok {
		t.Fatal("full post-0x25 poll should consume captured no-response 0x24")
	}
	if len(frames) != 0 {
		t.Fatalf("full post-0x25 poll returned %d frames, want no response at captured 0x24", len(frames))
	}

	frames, ok = session.framesForClient(0x08, 101, pollPayload)
	if !ok {
		t.Fatal("full post-0x25 poll should consume captured short 0x15 response branch")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x0b})
	if got := hex.EncodeToString(frames[0].payload); got != "010000f1346a30ca840000000b000000048899aabb" {
		t.Fatalf("full continuation short 0x15 response = %s", got)
	}

	frames, ok = session.framesForClient(0x08, 102, pollPayload)
	if !ok {
		t.Fatal("full post-0x25 poll should consume captured no-response 0x25")
	}
	if len(frames) != 0 {
		t.Fatalf("full post-0x25 poll returned %d frames, want no response at captured 0x25", len(frames))
	}

	pending1AIndex := session.eventIndex
	frames, ok = session.framesForClient(0x08, 103, pollPayload)
	if !ok {
		t.Fatal("full post-0x25 poll should preserve captured 0x1a response")
	}
	if len(frames) != 0 {
		t.Fatalf("full post-0x25 poll stole %d frames from captured 0x1a branch", len(frames))
	}
	if session.eventIndex != pending1AIndex {
		t.Fatalf("eventIndex after preserved 0x1a poll = %d, want %d", session.eventIndex, pending1AIndex)
	}

	frames, ok = session.framesForClient(0x08, 104, branch1APayload)
	if !ok {
		t.Fatal("live selected-account 0x1a should consume captured response")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x18})
	if got := hex.EncodeToString(frames[0].payload); got != "010000f1346a30ca840000001800000004ccddee99" {
		t.Fatalf("full continuation 0x1a response = %s", got)
	}

	frames, ok = session.framesForClient(0x08, 105, branch20Payload)
	if !ok {
		t.Fatal("live selected-account 0x20 should consume captured response")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	if got := hex.EncodeToString(frames[0].payload); got != "010000f1346a30ca840000000500000004ddeeff00" {
		t.Fatalf("full continuation 0x20 response = %s", got)
	}

	frames, ok = session.framesForClient(0x08, 106, pollPayload)
	if !ok {
		t.Fatal("full post-0x25 poll should preserve captured 0x2c response")
	}
	if len(frames) != 0 {
		t.Fatalf("full post-0x25 poll stole %d frames from captured 0x2c branch", len(frames))
	}

	branch2CPayload := mustDecodeHexForTest(t, "0000f1346a30ca84010000002c00000004090a0b0c")
	frames, ok = session.framesForClient(0x08, 107, branch2CPayload)
	if !ok {
		t.Fatal("live selected-account 0x2c should consume captured response")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	if got := hex.EncodeToString(frames[0].payload); got != "010000f1346a30ca84000000050000000401020304" {
		t.Fatalf("full continuation 0x2c response = %s", got)
	}
}

func TestCaptureReplaySelectedAccountPost25PollBurstContinuationDrainsActivityRows(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
	{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca8401000000250000000400000003","frame_ts":1.020,"frame_order":12,"frame_offset":40}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":13,"payload_hex":"010000f1346a30ca84000000050000000411223344","frame_ts":1.030,"frame_order":13,"frame_offset":60}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":14,"payload_hex":"0000f1346a30ca8401000000240000000400000000","frame_ts":1.040,"frame_order":14,"frame_offset":80}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":15,"payload_hex":"0000f1346a30ca8401000000060000000401020304","frame_ts":1.050,"frame_order":15,"frame_offset":100}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":16,"payload_hex":"010000f1346a30ca84000000050000000455667788","frame_ts":1.060,"frame_order":16,"frame_offset":120}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":17,"payload_hex":"0000f1346a30ca8401000000060000000405060708","frame_ts":1.070,"frame_order":17,"frame_offset":140}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":18,"payload_hex":"010000f1346a30ca840000000b0000000499aabbcc","frame_ts":1.080,"frame_order":18,"frame_offset":160}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":19,"payload_hex":"0000f1346a30ca84010000002f00000004090a0b0c","frame_ts":1.090,"frame_order":19,"frame_offset":180}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":20,"payload_hex":"010000f1346a30ca840000000500000004ddeeff00","frame_ts":1.100,"frame_order":20,"frame_offset":200}
	`)
	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountAllowPost25Poll:             true,
		SelectedAccountPost25PollFullContinuation:  true,
		SelectedAccountPost25PollBurstContinuation: true,
	})
	branch25Payload := mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000000400000003")
	pollPayload := mustDecodeHexForTest(t, "0000f1346a30ca84010000000f000000010000000000")

	frames, ok := session.framesForClient(0x08, 99, branch25Payload)
	if !ok {
		t.Fatal("initial selected-account 0x25 should be handled")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	frames, ok = session.framesForClient(0x08, 100, pollPayload)
	if !ok {
		t.Fatal("post-0x25 burst poll should cross no-response activity rows")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	if session.eventIndex != 5 {
		t.Fatalf("eventIndex after first burst poll = %d, want 5", session.eventIndex)
	}
	if gotKind := capturedSelectedAccountRequestKind(session.conn.events[session.eventIndex].payload); gotKind != 0x06 {
		t.Fatalf("eventIndex stopped at kind 0x%02x, want second pending 0x06", gotKind)
	}
	if !session.selectedAccountPost25PollBurstActive(0x0f) {
		t.Fatal("post-0x25 burst mode is not active before second burst poll")
	}

	frames, ok = session.framesForClient(0x08, 101, pollPayload)
	if !ok {
		t.Fatal("post-0x25 burst poll should consume next captured activity row")
	}
	if len(frames) == 0 {
		t.Fatalf("second burst poll returned no frames at eventIndex=%d", session.eventIndex)
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x0b})
	if session.eventIndex != 7 {
		t.Fatalf("eventIndex after second burst poll = %d, want 7", session.eventIndex)
	}
	if gotKind := capturedSelectedAccountRequestKind(session.conn.events[session.eventIndex].payload); gotKind != 0x2f {
		t.Fatalf("eventIndex stopped at kind 0x%02x, want pending 0x2f", gotKind)
	}
}

func TestCaptureReplaySelectedAccountPostLargeBurstKeepsTerminalExchangeAtomic(t *testing.T) {
	var capture strings.Builder
	capture.WriteString(`
	{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
	`)
	for i := 0; i < selectedAccountPostLargeStatusPollBurstMaxFrames-1; i++ {
		capture.WriteString(`
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":10,"payload_hex":"0000f1346a30ca8401000000060000000400000001","frame_ts":1.000,"frame_order":10,"frame_offset":0}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":11,"payload_hex":"010000f1346a30ca84000000050000000411223344","frame_ts":1.010,"frame_order":11,"frame_offset":20}
	`)
	}
	capture.WriteString(`
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca84010000000e0000001400000000000000000000000a00248d7586d40000141c102a","frame_ts":2.000,"frame_order":12,"frame_offset":40}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":13,"payload_hex":"010000f1346a30ca84000000050000000455667788","frame_ts":2.010,"frame_order":13,"frame_offset":60}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":14,"payload_hex":"010000f1346a30ca840000000b000000048899aabb","frame_ts":2.011,"frame_order":14,"frame_offset":80}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":15,"payload_hex":"010000f1346a30ca840000001700000004ccddee99","frame_ts":2.012,"frame_order":15,"frame_offset":100}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":16,"payload_hex":"010000f1346a30ca84000000010000000401020304","frame_ts":2.013,"frame_order":16,"frame_offset":120}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":17,"payload_hex":"010000f1346a30ca840000000200000005a164000000","frame_ts":2.014,"frame_order":17,"frame_offset":140}
	`)

	replay := loadCaptureReplayForTest(t, capture.String())
	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountAllowPost25Poll:             true,
		SelectedAccountPost25PollStatusOnly:        true,
		SelectedAccountPost25PollBurstContinuation: true,
		SelectedAccountTerminalMode:                selectedAccountTerminalModeMinimalPollPost15State,
	})
	session.selectedAccountPromoted25 = true
	session.selectedAccountResponded15 = true
	session.selectedAccountRespondedLarge15 = true

	pollPayload := mustDecodeHexForTest(t, "0000f1346a30ca84010000000f000000010000000000")
	frames, ok := session.framesForClient(0x08, 99, pollPayload)
	if !ok {
		t.Fatal("post-large selected-account poll should drain through terminal exchange")
	}
	want := []uint32{0x05, 0x05, 0x05, 0x05, 0x05, 0x05, 0x05, 0x05, 0x0b, 0x17, 0x01, 0x02}
	assertCapturedSelectedAccountKinds(t, frames, want)
	if !session.selectedAccountTerminalSeen {
		t.Fatal("terminal exchange did not mark selected-account terminal seen")
	}
}

func TestCaptureReplaySelectedAccountPost25PollFullContinuationCrossesNoResponseTerminalTail(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
	{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca8401000000250000000400000003","frame_ts":1.020,"frame_order":12,"frame_offset":40}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":13,"payload_hex":"010000f1346a30ca84000000050000000411223344","frame_ts":1.030,"frame_order":13,"frame_offset":60}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":14,"payload_hex":"0000f1346a30ca8401000000240000000400000006","frame_ts":1.040,"frame_order":14,"frame_offset":80}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":15,"payload_hex":"0000f1346a30ca840100000015000000010000000000","frame_ts":1.050,"frame_order":15,"frame_offset":100}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":16,"payload_hex":"0000f1346a30ca840100000012000000010000000000","frame_ts":1.060,"frame_order":16,"frame_offset":120}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":17,"payload_hex":"0000f1346a30ca8401000000250000000400000007","frame_ts":1.070,"frame_order":17,"frame_offset":140}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":18,"payload_hex":"0000f1346a30ca84010000000e0000000400000008","frame_ts":1.080,"frame_order":18,"frame_offset":160}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":19,"payload_hex":"0000f1346a30ca84010000001500000003000000000000","frame_ts":1.090,"frame_order":19,"frame_offset":180}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":20,"payload_hex":"010000f1346a30ca840000000b00000004aabbccdd","frame_ts":1.100,"frame_order":20,"frame_offset":200}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":21,"payload_hex":"010000f1346a30ca84000000010000000411223344","frame_ts":1.110,"frame_order":21,"frame_offset":220}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":22,"payload_hex":"010000f1346a30ca84000000020000000455667788","frame_ts":1.120,"frame_order":22,"frame_offset":240}
	`)
	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountAllowPost25Poll:            true,
		SelectedAccountPost25PollFullContinuation: true,
	})
	branch25Payload := mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000000400000003")
	pollPayload := mustDecodeHexForTest(t, "0000f1346a30ca84010000000f000000010000000000")

	frames, ok := session.framesForClient(0x08, 99, branch25Payload)
	if !ok {
		t.Fatal("initial selected-account 0x25 should be handled")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	for context := uint32(100); context < 104; context++ {
		frames, ok = session.framesForClient(0x08, context, pollPayload)
		if !ok {
			t.Fatalf("full post-0x25 poll context %d should consume one no-response tail row", context)
		}
		if len(frames) != 0 {
			t.Fatalf("full post-0x25 poll context %d returned %d frames, want no response", context, len(frames))
		}
	}

	frames, ok = session.framesForClient(0x08, 104, pollPayload)
	if !ok {
		t.Fatal("full post-0x25 poll should preserve final captured terminal burst")
	}
	if len(frames) != 0 {
		t.Fatalf("full post-0x25 poll stole %d frames from final captured terminal burst", len(frames))
	}
	if kind, ok := session.nextCapturedSelectedAccountRequestKind(); !ok || kind != 0x12 {
		t.Fatalf("next captured selected-account kind = 0x%02x ok=%v, want pending 0x12", kind, ok)
	}
}

func TestCaptureReplaySelectedAccountPost25PollFullContinuationUsesMinimalStatusAfterDrained(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
	{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca8401000000250000000400000003","frame_ts":1.020,"frame_order":12,"frame_offset":40}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":13,"payload_hex":"010000f1346a30ca84000000050000000411223344","frame_ts":1.030,"frame_order":13,"frame_offset":60}
	`)
	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountAllowPost25Poll:            true,
		SelectedAccountPost25PollFullContinuation: true,
		SelectedAccountTerminalMode:               selectedAccountTerminalModeMinimalPollPost15State,
	})
	branch25Payload := mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000000400000003")
	pollPayload := mustDecodeHexForTest(t, "0000f1346a30ca84010000000f000000010000000000")

	frames, ok := session.framesForClient(0x08, 99, branch25Payload)
	if !ok {
		t.Fatal("initial selected-account 0x25 should be handled")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	if !session.selectedAccountPost25FullContinuationDrained() {
		t.Fatal("test setup did not exhaust the post-0x25 continuation")
	}

	frames, ok = session.framesForClient(0x08, 100, pollPayload)
	if !ok {
		t.Fatal("drained post-0x25 selected-account poll should receive minimal status")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	if len(frames[0].payload) != 23 {
		t.Fatalf("drained post-0x25 poll response len = %d, want minimal status len 23", len(frames[0].payload))
	}
}

func TestCaptureReplaySelectedAccountPost25PollFullContinuationPreservesTerminal15ForLive15(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
	{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca8401000000250000000400000003","frame_ts":1.020,"frame_order":12,"frame_offset":40}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":13,"payload_hex":"010000f1346a30ca84000000050000000411223344","frame_ts":1.030,"frame_order":13,"frame_offset":60}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":14,"payload_hex":"0000f1346a30ca8401000000240000000400000006","frame_ts":1.040,"frame_order":14,"frame_offset":80}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":15,"payload_hex":"0000f1346a30ca840100000015000000010000000000","frame_ts":1.050,"frame_order":15,"frame_offset":100}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":16,"payload_hex":"0000f1346a30ca840100000012000000010000000000","frame_ts":1.060,"frame_order":16,"frame_offset":120}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":17,"payload_hex":"0000f1346a30ca8401000000250000000400000007","frame_ts":1.070,"frame_order":17,"frame_offset":140}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":18,"payload_hex":"0000f1346a30ca84010000000e0000000400000008141c102a","frame_ts":1.080,"frame_order":18,"frame_offset":160}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":19,"payload_hex":"0000f1346a30ca84010000001500000003000000141c102a","frame_ts":1.090,"frame_order":19,"frame_offset":180}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":20,"payload_hex":"010000f1346a30ca840000000b00000004aabbccdd","frame_ts":1.100,"frame_order":20,"frame_offset":200}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":21,"payload_hex":"010000f1346a30ca84000000010000000411223344","frame_ts":1.110,"frame_order":21,"frame_offset":220}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":22,"payload_hex":"010000f1346a30ca84000000020000000455667788","frame_ts":1.120,"frame_order":22,"frame_offset":240}
	`)
	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountAllowPost25Poll:                true,
		SelectedAccountPost25PollFullContinuation:     true,
		SelectedAccountTerminalMode:                   selectedAccountTerminalModeMinimalPollPost15State,
		SelectedAccountPromotePost15Skipped24Response: true,
	})
	branch25Payload := mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000000400000003")
	pollPayload := mustDecodeHexForTest(t, "0000f1346a30ca84010000000f000000010000000000")
	liveFinal15Payload := mustDecodeHexForTest(t, "0000f1346a30ca8401000000150000000300000000ee0000")

	frames, ok := session.framesForClient(0x08, 99, branch25Payload)
	if !ok {
		t.Fatal("initial selected-account 0x25 should be handled")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	for context := uint32(100); context < 104; context++ {
		frames, ok = session.framesForClient(0x08, context, pollPayload)
		if !ok {
			t.Fatalf("full post-0x25 poll context %d should consume one no-response tail row", context)
		}
		if len(frames) != 0 {
			t.Fatalf("full post-0x25 poll context %d returned %d frames, want no response", context, len(frames))
		}
	}

	pendingIndex := session.eventIndex
	for context := uint32(104); context < 107; context++ {
		frames, ok = session.framesForClient(0x08, context, pollPayload)
		if !ok {
			t.Fatalf("terminal selected-account poll context %d should be held", context)
		}
		if len(frames) != 0 {
			t.Fatalf("terminal selected-account poll context %d returned %d frames, want deferred/no response", context, len(frames))
		}
		if session.eventIndex != pendingIndex {
			t.Fatalf("terminal selected-account poll context %d advanced eventIndex to %d, want %d", context, session.eventIndex, pendingIndex)
		}
	}

	frames, ok = session.framesForClient(0x08, 107, liveFinal15Payload)
	if !ok {
		t.Fatal("live terminal short 0x15 should consume preserved captured terminal burst")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x0b, 0x01, 0x02})
	if got := hex.EncodeToString(frames[0].payload); got != "010000f1346a30ca840000000b00000004aabbccdd" {
		t.Fatalf("terminal 0x15 response = %s", got)
	}
}

func TestCaptureReplaySelectedAccountPost25PollFullContinuationReleasesTerminal15AfterPolls(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
	{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca8401000000250000000400000003","frame_ts":1.020,"frame_order":12,"frame_offset":40}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":13,"payload_hex":"010000f1346a30ca84000000050000000411223344","frame_ts":1.030,"frame_order":13,"frame_offset":60}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":14,"payload_hex":"0000f1346a30ca8401000000240000000400000006","frame_ts":1.040,"frame_order":14,"frame_offset":80}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":15,"payload_hex":"0000f1346a30ca840100000015000000010000000000","frame_ts":1.050,"frame_order":15,"frame_offset":100}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":16,"payload_hex":"0000f1346a30ca840100000012000000010000000000","frame_ts":1.060,"frame_order":16,"frame_offset":120}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":17,"payload_hex":"0000f1346a30ca8401000000250000000400000007","frame_ts":1.070,"frame_order":17,"frame_offset":140}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":18,"payload_hex":"0000f1346a30ca84010000000e0000000400000008141c102a","frame_ts":1.080,"frame_order":18,"frame_offset":160}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":19,"payload_hex":"0000f1346a30ca84010000001500000003000000141c102a","frame_ts":1.090,"frame_order":19,"frame_offset":180}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":20,"payload_hex":"010000f1346a30ca840000000b00000004aabbccdd","frame_ts":1.100,"frame_order":20,"frame_offset":200}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":21,"payload_hex":"010000f1346a30ca84000000010000000411223344","frame_ts":1.110,"frame_order":21,"frame_offset":220}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":22,"payload_hex":"010000f1346a30ca84000000020000000455667788","frame_ts":1.120,"frame_order":22,"frame_offset":240}
	`)
	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountAllowPost25Poll:             true,
		SelectedAccountPost25PollFullContinuation:  true,
		SelectedAccountPost25PollBurstContinuation: true,
		SelectedAccountTerminalMode:                selectedAccountTerminalModeMinimalPollPost15State,
		SelectedAccountReleaseTerminal15AfterPolls: 3,
	})
	branch25Payload := mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000000400000003")
	pollPayload := mustDecodeHexForTest(t, "0000f1346a30ca84010000000f000000010000000000")

	frames, ok := session.framesForClient(0x08, 99, branch25Payload)
	if !ok {
		t.Fatal("initial selected-account 0x25 should be handled")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	for context := uint32(100); context < 102; context++ {
		frames, ok = session.framesForClient(0x08, context, pollPayload)
		if !ok {
			t.Fatalf("terminal selected-account poll context %d should be held", context)
		}
		if len(frames) != 0 {
			t.Fatalf("terminal selected-account poll context %d returned %d frames, want deferred/no response", context, len(frames))
		}
	}

	pendingIndex := session.eventIndex
	frames, ok = session.framesForClient(0x08, 102, pollPayload)
	if !ok {
		t.Fatal("third terminal poll should release preserved captured terminal burst")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x0b, 0x01, 0x02})
	if session.eventIndex == pendingIndex {
		t.Fatal("released terminal branch did not advance eventIndex")
	}
}

func TestCaptureReplaySelectedAccountPost25FullContinuationReleasesLarge15BeforeTerminal(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
	{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca8401000000250000000400000003","frame_ts":1.020,"frame_order":12,"frame_offset":40}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":13,"payload_hex":"010000f1346a30ca84000000050000000411223344","frame_ts":1.030,"frame_order":13,"frame_offset":60}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":14,"payload_hex":"0000f1346a30ca84010000001100000008000000000000000580000003","frame_ts":1.040,"frame_order":14,"frame_offset":80}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":15,"payload_hex":"0000f1346a30ca8401000000150000001600000000b0660472771600000061880102393b8afffffffea120","frame_ts":1.050,"frame_order":15,"frame_offset":100}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":16,"payload_hex":"010000f1346a30ca840000000500000006aabbccddeeff","frame_ts":1.060,"frame_order":16,"frame_offset":120}
	`)
	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountAllowPost25Poll:            true,
		SelectedAccountPost25PollFullContinuation: true,
		SelectedAccountTerminalMode:               selectedAccountTerminalModeMinimalPollPost15State,
	})
	branch25Payload := mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000000400000003")
	liveShort15Payload := mustDecodeHexForTest(t, "0000f1346a30ca8401000000150000000300000000ee0000")

	frames, ok := session.framesForClient(0x08, 99, branch25Payload)
	if !ok {
		t.Fatal("initial selected-account 0x25 should be handled")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	frames, ok = session.framesForClient(0x08, 100, liveShort15Payload)
	if !ok {
		t.Fatal("live short selected-account 0x15 should release captured large 0x15 before terminal")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	if got := hex.EncodeToString(frames[0].payload); got != "010000f1346a30ca840000000500000006aabbccddeeff" {
		t.Fatalf("released selected-account 0x15 response = %s, want captured large branch", got)
	}
}

func TestCaptureReplaySelectedAccountPost25Short15DoesNotReleaseLarge05WorldState(t *testing.T) {
	large05Body := strings.Repeat("aa", 257)
	large05Payload := "010000f1346a30ca840000000500000101" + large05Body
	replay := loadCaptureReplayForTest(t, `
	{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca8401000000250000000400000003","frame_ts":1.020,"frame_order":12,"frame_offset":40}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":13,"payload_hex":"010000f1346a30ca84000000050000000411223344","frame_ts":1.030,"frame_order":13,"frame_offset":60}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":14,"payload_hex":"0000f1346a30ca84010000001100000008000000000000000580000003","frame_ts":1.040,"frame_order":14,"frame_offset":80}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":15,"payload_hex":"0000f1346a30ca8401000000150000001600000000b0660472771600000061880102393b8afffffffea120","frame_ts":1.050,"frame_order":15,"frame_offset":100}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":16,"payload_hex":"`+large05Payload+`","frame_ts":1.060,"frame_order":16,"frame_offset":120}
	`)
	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountAllowPost25Poll:            true,
		SelectedAccountPost25PollFullContinuation: true,
		SelectedAccountTerminalMode:               selectedAccountTerminalModeMinimalPollPost15State,
	})
	branch25Payload := mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000000400000003")
	liveShort15Payload := mustDecodeHexForTest(t, "0000f1346a30ca8401000000150000000300000000ee0000")

	frames, ok := session.framesForClient(0x08, 99, branch25Payload)
	if !ok {
		t.Fatal("initial selected-account 0x25 should be handled")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	serverFrames, _ := capturedImmediateServerFrames(session.conn, 4)
	if selectedAccountSmall05ResponseFrames(serverFrames) {
		t.Fatal("large 0x05 world-state response was classified as small")
	}

	pendingIndex := session.eventIndex
	frames, ok = session.framesForClient(0x08, 100, liveShort15Payload)
	if ok {
		for _, frame := range frames {
			if bytes.Equal(frame.payload, mustDecodeHexForTest(t, large05Payload)) {
				t.Fatal("live short selected-account 0x15 stole large 0x05 world-state branch")
			}
		}
	}
	if session.eventIndex != pendingIndex {
		t.Fatalf("eventIndex after deferred short 0x15 = %d, want %d", session.eventIndex, pendingIndex)
	}
}

func TestCaptureReplaySelectedAccountEarly2FIsConsumedAfterContinuationRows(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
	{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca8401000000250000000400000003","frame_ts":1.020,"frame_order":12,"frame_offset":40}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":13,"payload_hex":"010000f1346a30ca84000000050000000411223344","frame_ts":1.030,"frame_order":13,"frame_offset":60}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":14,"payload_hex":"0000f1346a30ca8401000000060000000401020304","frame_ts":1.040,"frame_order":14,"frame_offset":80}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":15,"payload_hex":"010000f1346a30ca840000000b000000048899aabb","frame_ts":1.050,"frame_order":15,"frame_offset":100}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":16,"payload_hex":"0000f1346a30ca84010000002f000000240000000000024fe00000055000001210000001f00001d9f0000e933008092180003bef0000454780","frame_ts":1.060,"frame_order":16,"frame_offset":120}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":17,"payload_hex":"0000f1346a30ca8401000000060000000405060708","frame_ts":1.070,"frame_order":17,"frame_offset":140}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":18,"payload_hex":"010000f1346a30ca840000000500000004ccddee99","frame_ts":1.080,"frame_order":18,"frame_offset":160}
	`)
	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountAllowPost25Poll: true,
	})
	branch25Payload := mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000000400000003")
	early2FPayload := mustDecodeHexForTest(t, "0000f1346a30ca84010000002f000000240000000000024fe00000055000001210000001f00001d9f0000e933008092180003bef0000454780")
	pollPayload := mustDecodeHexForTest(t, "0000f1346a30ca84010000000f000000010000000000")

	frames, ok := session.framesForClient(0x08, 99, branch25Payload)
	if !ok {
		t.Fatal("initial selected-account 0x25 should be handled")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	frames, ok = session.framesForClient(0x08, 100, early2FPayload)
	if !ok {
		t.Fatal("early selected-account 0x2f should be remembered as pending")
	}
	if len(frames) != 0 {
		t.Fatalf("early selected-account 0x2f returned %d frames, want no response", len(frames))
	}
	if session.eventIndex != 2 {
		t.Fatalf("eventIndex after early 0x2f = %d, want preserved before continuation rows", session.eventIndex)
	}
	if len(session.pendingSelectedAccount2F) == 0 {
		t.Fatal("early selected-account 0x2f did not set pending marker")
	}

	frames, ok = session.framesForClient(0x08, 101, pollPayload)
	if !ok {
		t.Fatal("post-0x25 poll should drain captured 0x06 before pending 0x2f")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x0b})
	if session.eventIndex != 4 {
		t.Fatalf("eventIndex after first continuation poll = %d, want captured 0x2f boundary", session.eventIndex)
	}

	frames, ok = session.framesForClient(0x08, 102, pollPayload)
	if !ok {
		t.Fatal("poll at captured 0x2f should consume pending no-response 0x2f")
	}
	if len(frames) != 0 {
		t.Fatalf("poll at pending 0x2f returned %d frames, want no response", len(frames))
	}
	if session.eventIndex != 5 {
		t.Fatalf("eventIndex after consuming pending 0x2f = %d, want following continuation row", session.eventIndex)
	}

	frames, ok = session.framesForClient(0x08, 103, pollPayload)
	if !ok {
		t.Fatal("poll after pending 0x2f should continue with captured 0x06 rows")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	if got := hex.EncodeToString(frames[0].payload); got != "010000f1346a30ca840000000500000004ccddee99" {
		t.Fatalf("post-pending-0x2f 0x06 response = %s", got)
	}
}

func TestCaptureReplaySelectedAccountPollDrainsContinuationBurstsAfter2F(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
	{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca84010000002f000000240000000000024fe00000055000001210000001f00001d9f0000e933008092180003bef0000454780","frame_ts":1.020,"frame_order":12,"frame_offset":40}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":13,"payload_hex":"010000f1346a30ca840000000500000006000000001580","frame_ts":1.030,"frame_order":13,"frame_offset":60}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":14,"payload_hex":"0000f1346a30ca8401000000150000000d00000003a803a2c815ff00000000d01000","frame_ts":1.040,"frame_order":14,"frame_offset":80}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":15,"payload_hex":"010000f1346a30ca840000000b0000000480000015","frame_ts":1.050,"frame_order":15,"frame_offset":100}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":16,"payload_hex":"0000f1346a30ca84010000002d00000005000000038000000080","frame_ts":1.060,"frame_order":16,"frame_offset":120}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":17,"payload_hex":"010000f1346a30ca8400000005000000040000002d","frame_ts":1.070,"frame_order":17,"frame_offset":140}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":18,"payload_hex":"0000f1346a30ca840100000023000000080000000300248df694270000","frame_ts":1.080,"frame_order":18,"frame_offset":160}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":19,"payload_hex":"010000f1346a30ca84000000050000000400000023","frame_ts":1.090,"frame_order":19,"frame_offset":180}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":20,"payload_hex":"0000f1346a30ca84010000000f000000010000000000","frame_ts":1.100,"frame_order":20,"frame_offset":200}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":21,"payload_hex":"010000f1346a30ca8400000005000000040000000f","frame_ts":1.110,"frame_order":21,"frame_offset":220}
	`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountAllowPost2FPoll: true,
		SelectedAccountTerminalMode:    selectedAccountTerminalModeMinimalPollPost15State,
	})
	frames, ok := session.framesForClient(0x08, 99, mustDecodeHexForTest(t, "0000f1346a30ca84010000002f000001240000000000024fe00000055000001210000001f00001d9f0000e933008092180003bef0000454780"))
	if !ok {
		t.Fatal("selected-account 0x2f request should be handled by captured fallback")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	for _, want := range [][]uint32{{0x0b}, {0x05}, {0x05}, {0x05}} {
		frames, ok = session.framesForClient(0x08, 100, mustDecodeHexForTest(t, "0000f1346a30ca84010000000f000000010000000000"))
		if !ok {
			t.Fatalf("post-0x2f selected-account 0x0f should drain captured continuation burst %v", want)
		}
		assertCapturedSelectedAccountKinds(t, frames, want)
	}
}

func TestCaptureReplaySelectedAccountPost2FPollDoesNotConsumeCaptured15Or2DByDefault(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
	{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca84010000002f000000240000000000024fe00000055000001210000001f00001d9f0000e933008092180003bef0000454780","frame_ts":1.020,"frame_order":12,"frame_offset":40}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":13,"payload_hex":"010000f1346a30ca840000000500000006000000001580","frame_ts":1.030,"frame_order":13,"frame_offset":60}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":14,"payload_hex":"0000f1346a30ca8401000000150000000d00000003a803a2c815ff00000000d01000","frame_ts":1.040,"frame_order":14,"frame_offset":80}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":15,"payload_hex":"010000f1346a30ca840000000b0000000480000015","frame_ts":1.050,"frame_order":15,"frame_offset":100}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":16,"payload_hex":"0000f1346a30ca84010000002d00000005000000038000000080","frame_ts":1.060,"frame_order":120,"frame_offset":120}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":17,"payload_hex":"010000f1346a30ca8400000005000000040000002d","frame_ts":1.070,"frame_order":140,"frame_offset":140}
	`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountTerminalMode: selectedAccountTerminalModeMinimalPollPost15State,
	})
	frames, ok := session.framesForClient(0x08, 99, mustDecodeHexForTest(t, "0000f1346a30ca84010000002f000001240000000000024fe00000055000001210000001f00001d9f0000e933008092180003bef0000454780"))
	if !ok {
		t.Fatal("selected-account 0x2f request should be handled by captured fallback")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	frames, ok = session.framesForClient(0x08, 100, mustDecodeHexForTest(t, "0000f1346a30ca84010000000f000000010000000000"))
	if !ok {
		t.Fatal("post-0x2f poll at captured 0x15 boundary should receive a synthetic status")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	if len(frames[0].payload) != 23 {
		t.Fatalf("post-0x2f poll consumed captured 0x15 response len %d, want minimal status", len(frames[0].payload))
	}

	frames, ok = session.framesForClient(0x08, 101, mustDecodeHexForTest(t, "0000f1346a30ca8401000000150000000d00000003a803a2c815ff00000000d01000"))
	if !ok {
		t.Fatal("captured 0x15 burst should remain available for a live 0x15 request")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x0b})
	if got := hex.EncodeToString(frames[0].payload); got != "010000f1346a30ca840000000b0000000480000015" {
		t.Fatalf("live 0x15 response = %s, want captured 0x15 burst", got)
	}

	frames, ok = session.framesForClient(0x08, 102, mustDecodeHexForTest(t, "0000f1346a30ca84010000000f000000010000000000"))
	if !ok {
		t.Fatal("post-0x2f poll at captured 0x2d boundary should receive a synthetic status")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	if len(frames[0].payload) != 23 {
		t.Fatalf("post-0x2f poll consumed captured 0x2d response len %d, want minimal status", len(frames[0].payload))
	}
}

func TestCaptureReplaySelectedAccountPost2FPollDoesNotConsumeCaptured23(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
	{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca84010000002f000000240000000000024fe00000055000001210000001f00001d9f0000e933008092180003bef0000454780","frame_ts":1.020,"frame_order":12,"frame_offset":40}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":13,"payload_hex":"010000f1346a30ca840000000500000006000000001580","frame_ts":1.030,"frame_order":13,"frame_offset":60}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":14,"payload_hex":"0000f1346a30ca840100000023000000080000000300248df694270000","frame_ts":1.040,"frame_order":80,"frame_offset":80}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":15,"payload_hex":"010000f1346a30ca84000000050000000400000023","frame_ts":1.050,"frame_order":100,"frame_offset":100}
	`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountTerminalMode: selectedAccountTerminalModeMinimalPollPost15State,
	})
	frames, ok := session.framesForClient(0x08, 99, mustDecodeHexForTest(t, "0000f1346a30ca84010000002f000001240000000000024fe00000055000001210000001f00001d9f0000e933008092180003bef0000454780"))
	if !ok {
		t.Fatal("selected-account 0x2f request should be handled by captured fallback")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	frames, ok = session.framesForClient(0x08, 100, mustDecodeHexForTest(t, "0000f1346a30ca84010000000f000000010000000000"))
	if !ok {
		t.Fatal("live 0x0f poll at captured 0x23 boundary should still receive a synthetic status")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	if len(frames[0].payload) != 23 {
		t.Fatalf("live 0x0f consumed captured 0x23 response payload len %d, want minimal status", len(frames[0].payload))
	}

	frames, ok = session.framesForClient(0x08, 101, mustDecodeHexForTest(t, "0000f1346a30ca840100000023000000080000000300248df694270000"))
	if !ok {
		t.Fatal("captured 0x23 burst should remain available for a live 0x23 request")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	if got := hex.EncodeToString(frames[0].payload); got != "010000f1346a30ca84000000050000000400000023" {
		t.Fatalf("live 0x23 response = %s, want captured 0x23 burst", got)
	}
}

func TestCaptureReplaySelectedAccount25CanConsumeCaptured23After2F(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
	{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca84010000002f000000240000000000024fe00000055000001210000001f00001d9f0000e933008092180003bef0000454780","frame_ts":1.020,"frame_order":12,"frame_offset":40}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":13,"payload_hex":"010000f1346a30ca840000000500000006000000001580","frame_ts":1.030,"frame_order":13,"frame_offset":60}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":14,"payload_hex":"0000f1346a30ca840100000023000000080000000300248df694270000","frame_ts":1.040,"frame_order":80,"frame_offset":80}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":15,"payload_hex":"010000f1346a30ca84000000050000000400000023","frame_ts":1.050,"frame_order":100,"frame_offset":100}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":16,"payload_hex":"0000f1346a30ca84010000000f000000010000000000","frame_ts":1.060,"frame_order":120,"frame_offset":120}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":17,"payload_hex":"010000f1346a30ca8400000005000000040000000f","frame_ts":1.070,"frame_order":140,"frame_offset":140}
	`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountAllow25To23:  true,
		SelectedAccountTerminalMode: selectedAccountTerminalModeMinimalPollPost15State,
	})
	frames, ok := session.framesForClient(0x08, 99, mustDecodeHexForTest(t, "0000f1346a30ca84010000002f000001240000000000024fe00000055000001210000001f00001d9f0000e933008092180003bef0000454780"))
	if !ok {
		t.Fatal("selected-account 0x2f request should be handled by captured fallback")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	frames, ok = session.framesForClient(0x08, 100, mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000051f00000003c04017a8200001fce0007dac"))
	if !ok {
		t.Fatal("live 0x25 after promoted 0x2f should consume captured 0x23 burst")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	if got := hex.EncodeToString(frames[0].payload); got != "010000f1346a30ca84000000050000000400000023" {
		t.Fatalf("live 0x25 response = %s, want captured 0x23 burst", got)
	}

	frames, ok = session.framesForClient(0x08, 101, mustDecodeHexForTest(t, "0000f1346a30ca84010000000f000000010000000000"))
	if !ok {
		t.Fatal("poll after captured 0x23 should drain following captured 0x0f")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	if got := hex.EncodeToString(frames[0].payload); got != "010000f1346a30ca8400000005000000040000000f" {
		t.Fatalf("post-0x23 poll payload = %s, want captured 0x0f response", got)
	}
}

func TestCaptureReplaySelectedAccountPost2FPollDoesNotConsumeCaptured25(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
	{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca84010000002f000000240000000000024fe00000055000001210000001f00001d9f0000e933008092180003bef0000454780","frame_ts":1.020,"frame_order":12,"frame_offset":40}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":13,"payload_hex":"010000f1346a30ca840000000500000006000000001580","frame_ts":1.030,"frame_order":13,"frame_offset":60}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":14,"payload_hex":"0000f1346a30ca84010000000f000000010000000000","frame_ts":1.040,"frame_order":14,"frame_offset":80}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":15,"payload_hex":"010000f1346a30ca840000000b00000004aabbccdd","frame_ts":1.050,"frame_order":15,"frame_offset":100}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":16,"payload_hex":"0000f1346a30ca8401000000250000051f00000003c04017a8200001fce0007dac","frame_ts":1.060,"frame_order":16,"frame_offset":120}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":17,"payload_hex":"010000f1346a30ca84000000050000000411223344","frame_ts":1.070,"frame_order":17,"frame_offset":140}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":18,"payload_hex":"0000f1346a30ca84010000002d00000005000000038000000080","frame_ts":1.080,"frame_order":18,"frame_offset":160}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":19,"payload_hex":"010000f1346a30ca8400000005000000040000002d","frame_ts":1.090,"frame_order":19,"frame_offset":180}
	`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountTerminalMode: selectedAccountTerminalModeMinimalPollPost15State,
	})
	frames, ok := session.framesForClient(0x08, 99, mustDecodeHexForTest(t, "0000f1346a30ca84010000002f000001240000000000024fe00000055000001210000001f00001d9f0000e933008092180003bef0000454780"))
	if !ok {
		t.Fatal("selected-account 0x2f request should be handled by captured fallback")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	frames, ok = session.framesForClient(0x08, 100, mustDecodeHexForTest(t, "0000f1346a30ca84010000000f000000010000000000"))
	if !ok {
		t.Fatal("first post-0x2f selected-account poll should consume captured poll")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x0b})

	frames, ok = session.framesForClient(0x08, 101, mustDecodeHexForTest(t, "0000f1346a30ca84010000000f000000010000000000"))
	if !ok {
		t.Fatal("poll at captured 0x25 boundary should receive a synthetic status")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	if len(frames[0].payload) != 23 {
		t.Fatalf("poll at captured 0x25 boundary consumed captured 0x25 response len %d, want minimal status", len(frames[0].payload))
	}

	frames, ok = session.framesForClient(0x08, 102, mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000051f00000003c04017a8200001fce0007dac"))
	if !ok {
		t.Fatal("captured 0x25 burst should remain available for a live 0x25 request")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	if got := hex.EncodeToString(frames[0].payload); got != "010000f1346a30ca84000000050000000411223344" {
		t.Fatalf("live 0x25 response = %s, want captured 0x25 response", got)
	}

	frames, ok = session.framesForClient(0x08, 103, mustDecodeHexForTest(t, "0000f1346a30ca84010000000f000000010000000000"))
	if !ok {
		t.Fatal("poll after captured 0x25 at captured 0x2d boundary should receive a synthetic status")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	if len(frames[0].payload) != 23 {
		t.Fatalf("poll after captured 0x25 consumed captured 0x2d response len %d, want minimal status", len(frames[0].payload))
	}
}

func TestCaptureReplaySelectedAccountPollUsesMinimalStatusAfter2FCaptureExhausted(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
	{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca84010000002f000000240000000000024fe00000055000001210000001f00001d9f0000e933008092180003bef0000454780","frame_ts":1.020,"frame_order":12,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":13,"payload_hex":"010000f1346a30ca840000000500000006000000001580","frame_ts":1.030,"frame_order":13,"frame_offset":60}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":14,"payload_hex":"0000f1346a30ca84010000000f000000010000000000","frame_ts":1.040,"frame_order":14,"frame_offset":80}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":15,"payload_hex":"010000f1346a30ca8400000005000000080000000011223344","frame_ts":1.050,"frame_order":15,"frame_offset":100}
`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountTerminalMode: selectedAccountTerminalModeMinimalPollPost15State,
	})
	frames, ok := session.framesForClient(0x08, 99, mustDecodeHexForTest(t, "0000f1346a30ca84010000002f000001240000000000024fe00000055000001210000001f00001d9f0000e933008092180003bef0000454780"))
	if !ok {
		t.Fatal("selected-account 0x2f request should be handled by captured fallback")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	frames, ok = session.framesForClient(0x08, 100, mustDecodeHexForTest(t, "0000f1346a30ca84010000000f000000010000000000"))
	if !ok {
		t.Fatal("first post-0x2f selected-account 0x0f should receive captured frames")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	if len(frames[0].payload) == 23 {
		t.Fatal("first post-0x2f 0x0f response used minimal status instead of captured frames")
	}

	frames, ok = session.framesForClient(0x08, 101, mustDecodeHexForTest(t, "0000f1346a30ca84010000000f000000010000000000"))
	if !ok {
		t.Fatal("exhausted post-0x2f selected-account 0x0f should still be handled")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	if len(frames[0].payload) != 23 {
		t.Fatalf("exhausted post-0x2f 0x0f response len = %d, want minimal status", len(frames[0].payload))
	}
}

func TestCaptureReplaySelectedAccountSecond2FUsesMinimalStatusAfterCaptureExhausted(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
	{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca84010000002f000000240000000000024fe00000055000001210000001f00001d9f0000e933008092180003bef0000454780","frame_ts":1.020,"frame_order":12,"frame_offset":40}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":13,"payload_hex":"010000f1346a30ca840000000500000006000000001580","frame_ts":1.030,"frame_order":13,"frame_offset":60}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":14,"payload_hex":"0000f1346a30ca84010000000f000000010000000000","frame_ts":1.040,"frame_order":14,"frame_offset":80}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":15,"payload_hex":"010000f1346a30ca8400000005000000080000000011223344","frame_ts":1.050,"frame_order":15,"frame_offset":100}
	`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountTerminalMode: selectedAccountTerminalModeMinimalPollPost15State,
	})
	frames, ok := session.framesForClient(0x08, 99, mustDecodeHexForTest(t, "0000f1346a30ca84010000002f000001240000000000024fe00000055000001210000001f00001d9f0000e933008092180003bef0000454780"))
	if !ok {
		t.Fatal("initial selected-account 0x2f request should be handled by captured fallback")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	frames, ok = session.framesForClient(0x08, 100, mustDecodeHexForTest(t, "0000f1346a30ca84010000000f000000010000000000"))
	if !ok {
		t.Fatal("post-0x2f selected-account 0x0f should receive captured frames")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	frames, ok = session.framesForClient(0x08, 101, mustDecodeHexForTest(t, "0000f1346a30ca84010000002f000001240000000000024fe00000055000001210000001f00001d9f0000e933008092180003bef0000454780"))
	if !ok {
		t.Fatal("second selected-account 0x2f should receive a synthetic status")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})
	if len(frames[0].payload) != 23 {
		t.Fatalf("second selected-account 0x2f response len = %d, want minimal status", len(frames[0].payload))
	}
}

func TestCaptureReplaySelectedAccountPollDefersAfter2FCaptureExhaustedInCaptureMode(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca84010000002f000000240000000000024fe00000055000001210000001f00001d9f0000e933008092180003bef0000454780","frame_ts":1.020,"frame_order":12,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":13,"payload_hex":"010000f1346a30ca840000000500000006000000001580","frame_ts":1.030,"frame_order":13,"frame_offset":60}
`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountTerminalMode: selectedAccountTerminalModeCapture,
	})
	frames, ok := session.framesForClient(0x08, 99, mustDecodeHexForTest(t, "0000f1346a30ca84010000002f000001240000000000024fe00000055000001210000001f00001d9f0000e933008092180003bef0000454780"))
	if !ok {
		t.Fatal("selected-account 0x2f request should be handled by captured fallback")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05})

	frames, ok = session.framesForClient(0x08, 100, mustDecodeHexForTest(t, "0000f1346a30ca84010000000f000000010000000000"))
	if !ok {
		t.Fatal("exhausted post-0x2f selected-account 0x0f should be accepted as deferred")
	}
	if len(frames) != 0 {
		t.Fatalf("capture-mode exhausted post-0x2f poll returned %d frames, want deferred/no response", len(frames))
	}
}

func TestCaptureReplaySelectedAccount2FSkipsEmptyCapturedMatch(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":12,"payload_hex":"0000f1346a30ca84010000002f000000240000000000024fe00000055000001210000001f00001d9f0000e933008092180003bef0000454780","frame_ts":1.020,"frame_order":12,"frame_offset":40}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":13,"payload_hex":"0000f1346a30ca84010000000f000000010000000000","frame_ts":1.030,"frame_order":13,"frame_offset":60}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":14,"payload_hex":"010000f1346a30ca840000000500000006000000001580","frame_ts":1.040,"frame_order":14,"frame_offset":80}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":15,"payload_hex":"0000f1346a30ca84010000002f000000240000000000024fe00000055000001210000001f00001d9f0000e933008092180003bef0000454780","frame_ts":1.050,"frame_order":15,"frame_offset":100}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":16,"payload_hex":"010000f1346a30ca8400000005000000080000000011223344","frame_ts":1.060,"frame_order":16,"frame_offset":120}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":17,"payload_hex":"010000f1346a30ca840000000b0000000401020304","frame_ts":1.061,"frame_order":17,"frame_offset":140}
`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountTerminalMode: selectedAccountTerminalModeMinimalPollPost15State,
	})
	frames, ok := session.framesForClient(0x08, 99, mustDecodeHexForTest(t, "0000f1346a30ca84010000002f000001240000000000024fe00000055000001210000001f00001d9f0000e933008092180003bef0000454780"))
	if !ok {
		t.Fatal("selected-account 0x2f request should be handled")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05, 0x0b})
	if len(frames[0].payload) == 23 {
		t.Fatal("selected-account 0x2f used stale minimal status instead of the later captured burst")
	}
}

func TestCaptureReplaySelectedAccountTerminalMismatchCanDrop0BFrames(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":60,"payload_hex":"0000f1346a30ca8401000000250000051f00000000000000","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":61,"payload_hex":"0000f1346a30ca84010000000e0000001400000000000000000000001400248d7586d4000003cfbb27","frame_ts":1.010,"frame_order":11,"frame_offset":20}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":81,"payload_hex":"010000f1346a30ca84000000050000002f00f000","frame_ts":1.020,"frame_order":12,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":82,"payload_hex":"010000f1346a30ca840000000b0000069c800000","frame_ts":1.021,"frame_order":13,"frame_offset":60}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":83,"payload_hex":"010000f1346a30ca840000001700000602030000","frame_ts":1.022,"frame_order":14,"frame_offset":80}
`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountTerminalMode: selectedAccountTerminalModeDrop0B,
	})
	frames, ok := session.framesForClient(0x08, 40, mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000051f00000000000000"))
	if !ok {
		t.Fatal("account data request should match")
	}
	if len(frames) != 0 {
		t.Fatalf("account data request returned %d frames, want deferred", len(frames))
	}

	frames, ok = session.framesForClient(0x08, 41, mustDecodeHexForTest(t, "0000f1346a30ca84010000000e0000001400000000000000000000000e0000000000000000ca9e9751"))
	if !ok {
		t.Fatal("terminal selected-account request should match dynamic-tail capture")
	}
	assertCapturedContexts(t, frames, []uint32{81, 82})
	if len(frames) != 2 {
		t.Fatalf("filtered terminal frames = %d, want 2", len(frames))
	}
	if kind, ok := capturedSelectedAccountResponseKind(frames[1].payload); !ok || kind != 0x17 {
		t.Fatalf("second filtered frame kind = %#x ok=%v, want 0x17", kind, ok)
	}
}

func TestCaptureReplaySelectedAccountTerminalMismatchCanUseMinimal05Frame(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":58,"payload_hex":"0000f1346a30ca8401000000240000000400000006000000","frame_ts":0.900,"frame_order":8,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":80,"payload_hex":"010000f1346a30ca840000000500000006000000001580","frame_ts":0.910,"frame_order":9,"frame_offset":20}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":60,"payload_hex":"0000f1346a30ca8401000000250000051f00000000000000","frame_ts":1.000,"frame_order":10,"frame_offset":40}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":61,"payload_hex":"0000f1346a30ca84010000000e0000001400000000000000000000001400248d7586d4000003cfbb27","frame_ts":1.010,"frame_order":11,"frame_offset":60}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":81,"payload_hex":"010000f1346a30ca84000000050000002f00f000000000000000600400000000000000000000000000000000000000000000000000000000000000000001f600","frame_ts":1.020,"frame_order":12,"frame_offset":80}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":82,"payload_hex":"010000f1346a30ca840000000b0000069c800000","frame_ts":1.021,"frame_order":13,"frame_offset":100}
`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountTerminalMode: selectedAccountTerminalModeMinimal,
	})
	frames, ok := session.framesForClient(0x08, 40, mustDecodeHexForTest(t, "0000f1346a30ca8401000000240000000400000006000000"))
	if !ok {
		t.Fatal("initial selected-account request should match")
	}
	assertCapturedIDs(t, frames, []uint16{0x09})

	frames, ok = session.framesForClient(0x08, 41, mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000051f00000000000000"))
	if !ok {
		t.Fatal("account data request should match")
	}
	if len(frames) != 0 {
		t.Fatalf("account data request returned %d frames, want deferred", len(frames))
	}

	frames, ok = session.framesForClient(0x08, 42, mustDecodeHexForTest(t, "0000f1346a30ca84010000000e000000140000000000000000000000060000000000000000ca9e9751"))
	if !ok {
		t.Fatal("terminal selected-account mismatch should be handled by minimal mode")
	}
	if len(frames) != 1 {
		t.Fatalf("minimal terminal response returned %d frames, want 1", len(frames))
	}
	if kind, ok := capturedSelectedAccountResponseKind(frames[0].payload); !ok || kind != 0x05 {
		t.Fatalf("minimal terminal response kind = %#x ok=%v, want 0x05", kind, ok)
	}
	if len(frames[0].payload) != 23 {
		t.Fatalf("minimal terminal response len = %d, want 23", len(frames[0].payload))
	}
}

func TestCaptureReplaySelectedAccountTerminalMismatchCanUseTerminalStatusTail(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":60,"payload_hex":"0000f1346a30ca8401000000250000051f00000000000000","frame_ts":1.000,"frame_order":10,"frame_offset":40}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":61,"payload_hex":"0000f1346a30ca84010000000e0000001400000000000000000000001400248d7586d4000003cfbb27","frame_ts":1.010,"frame_order":11,"frame_offset":60}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":81,"payload_hex":"010000f1346a30ca84000000050000002f00f000000000000000600400000000000000000000000000000000000000000000000000000000000000000001f600","frame_ts":1.020,"frame_order":12,"frame_offset":80}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":82,"payload_hex":"010000f1346a30ca840000000b0000069c800000","frame_ts":1.021,"frame_order":13,"frame_offset":100}
`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountTerminalMode: selectedAccountTerminalModeStatus,
	})
	frames, ok := session.framesForClient(0x08, 40, mustDecodeHexForTest(t, "0000f1346a30ca11010000000e000000140000000000000000000000060000000000000000ca9e9751"))
	if !ok {
		t.Fatal("terminal selected-account mismatch should be handled by terminal-status mode")
	}
	if len(frames) != 1 {
		t.Fatalf("terminal-status response returned %d frames, want 1", len(frames))
	}
	if kind, ok := capturedSelectedAccountResponseKind(frames[0].payload); !ok || kind != 0x05 {
		t.Fatalf("terminal-status response kind = %#x ok=%v, want 0x05", kind, ok)
	}
	if len(frames[0].payload) != 23 {
		t.Fatalf("terminal-status response len = %d, want 23", len(frames[0].payload))
	}
	if got := hex.EncodeToString(frames[0].payload[1:9]); got != "0000f1346a30ca11" {
		t.Fatalf("terminal-status token = %s, want live token", got)
	}
	if got := hex.EncodeToString(frames[0].payload[17:]); got != "00000001f600" {
		t.Fatalf("terminal-status body = %s, want captured terminal status tail", got)
	}
}

func TestCaptureReplaySelectedAccountTerminalMismatchFindsLaterTerminal(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":3,"payload_hex":"0000f1346a30ca84010000000300000008000000000000000080000003","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":0,"payload_hex":"010000f1346a30ca84000000040000018ed6f490","frame_ts":1.010,"frame_order":11,"frame_offset":20}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":21,"payload_hex":"0000f1346a30ca84010000002400000004000000030000001a","frame_ts":2.000,"frame_order":20,"frame_offset":40}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":22,"payload_hex":"0000f1346a30ca84010000001100000008000000000000000080000003","frame_ts":2.001,"frame_order":21,"frame_offset":60}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":30,"payload_hex":"010000f1346a30ca8400000005000005d200f000","frame_ts":2.010,"frame_order":22,"frame_offset":80}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":60,"payload_hex":"0000f1346a30ca8401000000250000051f00000000000000","frame_ts":3.000,"frame_order":30,"frame_offset":100}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":61,"payload_hex":"0000f1346a30ca84010000000e0000001400000000000000000000001400248d7586d4000003cfbb27","frame_ts":3.010,"frame_order":31,"frame_offset":120}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":81,"payload_hex":"010000f1346a30ca84000000050000002f00f000000000000000600400000000000000000000000000000000000000000000000000000000000000000001f600","frame_ts":3.020,"frame_order":32,"frame_offset":140}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":82,"payload_hex":"010000f1346a30ca840000000b0000069c800000","frame_ts":3.021,"frame_order":33,"frame_offset":160}
`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountTerminalMode: selectedAccountTerminalModeMinimal,
	})
	frames, ok := session.framesForClient(0x08, 40, mustDecodeHexForTest(t, "0000f1346a30ca84010000000300000008000000000000000080000003"))
	if !ok {
		t.Fatal("initial selected-account request should match")
	}
	assertCapturedContexts(t, frames, []uint32{0})

	frames, ok = session.framesForClient(0x08, 41, mustDecodeHexForTest(t, "0000f1346a30ca84010000000e000000140000000000000000000000060000000000000000ca9e9751"))
	if !ok {
		t.Fatal("terminal selected-account mismatch should find later captured terminal")
	}
	if len(frames) != 1 {
		t.Fatalf("minimal terminal fallback returned %d frames, want 1", len(frames))
	}
	if kind, ok := capturedSelectedAccountResponseKind(frames[0].payload); !ok || kind != 0x05 {
		t.Fatalf("minimal terminal fallback kind = %#x ok=%v, want 0x05", kind, ok)
	}
	if frames[0].context != 1 {
		t.Fatalf("minimal terminal fallback context = %d, want 1", frames[0].context)
	}
}

func TestCaptureReplaySelectedAccount25DefersSkippedPreTerminalBurst(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":3,"payload_hex":"0000f1346a30ca84010000000300000008000000000000000080000003","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":0,"payload_hex":"010000f1346a30ca84000000040000018ed6f490","frame_ts":1.010,"frame_order":11,"frame_offset":20}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":57,"payload_hex":"0000f1346a30ca84010000001200000008000000000000000080000004","frame_ts":2.000,"frame_order":20,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":78,"payload_hex":"010000f1346a30ca840000000500000026000000","frame_ts":2.010,"frame_order":21,"frame_offset":60}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":79,"payload_hex":"010000f1346a30ca840000000500000063000000","frame_ts":2.011,"frame_order":22,"frame_offset":80}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":80,"payload_hex":"010000f1346a30ca84000000050000003b000000","frame_ts":2.012,"frame_order":23,"frame_offset":100}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":58,"payload_hex":"0000f1346a30ca8401000000150000000d00000003a83302393b8b00000030c4","frame_ts":2.020,"frame_order":24,"frame_offset":120}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":59,"payload_hex":"0000f1346a30ca8401000000200000060100000000","frame_ts":2.021,"frame_order":25,"frame_offset":140}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":60,"payload_hex":"0000f1346a30ca8401000000250000051f00000000000000","frame_ts":2.022,"frame_order":26,"frame_offset":160}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":61,"payload_hex":"0000f1346a30ca84010000000e0000001400000000000000000000001400248d7586d4000003cfbb27","frame_ts":2.030,"frame_order":27,"frame_offset":180}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":81,"payload_hex":"010000f1346a30ca84000000050000002f00f000","frame_ts":2.040,"frame_order":28,"frame_offset":200}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":82,"payload_hex":"010000f1346a30ca840000000b0000069c800000","frame_ts":2.041,"frame_order":29,"frame_offset":220}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0x08, 40, mustDecodeHexForTest(t, "0000f1346a30ca84010000000300000008000000000000000080000003"))
	if !ok {
		t.Fatal("initial selected-account request should match")
	}
	assertCapturedContexts(t, frames, []uint32{0})

	frames, ok = session.framesForClient(0x08, 41, mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000051f00000000000000"))
	if !ok {
		t.Fatal("early selected-account 0x25 request should align to the future captured 0x25")
	}
	if len(frames) != 0 {
		t.Fatalf("early selected-account 0x25 returned %d frames, want deferred", len(frames))
	}

	frames, ok = session.framesForClient(0x08, 42, mustDecodeHexForTest(t, "0000f1346a30ca84010000000e000000140000000000000000000000080000000000000000ca9e9751"))
	if !ok {
		t.Fatal("terminal selected-account request should still match captured terminal")
	}
	assertCapturedContexts(t, frames, []uint32{1, 2, 3, 4, 5})
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05, 0x05, 0x05, 0x05, 0x0b})
}

func TestCaptureReplaySelectedAccount25ContinuityReturnsSkippedBurstImmediately(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":3,"payload_hex":"0000f1346a30ca84010000000300000008000000000000000080000003","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":0,"payload_hex":"010000f1346a30ca84000000040000018ed6f490","frame_ts":1.010,"frame_order":11,"frame_offset":20}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":57,"payload_hex":"0000f1346a30ca84010000001200000008000000000000000080000004","frame_ts":2.000,"frame_order":20,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":78,"payload_hex":"010000f1346a30ca840000000500000026000000","frame_ts":2.010,"frame_order":21,"frame_offset":60}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":79,"payload_hex":"010000f1346a30ca840000000500000063000000","frame_ts":2.011,"frame_order":22,"frame_offset":80}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":80,"payload_hex":"010000f1346a30ca84000000050000003b000000","frame_ts":2.012,"frame_order":23,"frame_offset":100}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":58,"payload_hex":"0000f1346a30ca8401000000150000000d00000003a83302393b8b00000030c4","frame_ts":2.020,"frame_order":24,"frame_offset":120}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":59,"payload_hex":"0000f1346a30ca8401000000200000060100000000","frame_ts":2.021,"frame_order":25,"frame_offset":140}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":60,"payload_hex":"0000f1346a30ca8401000000250000051f00000000000000","frame_ts":2.022,"frame_order":26,"frame_offset":160}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":61,"payload_hex":"0000f1346a30ca84010000000e0000001400000000000000000000001400248d7586d4000003cfbb27","frame_ts":2.030,"frame_order":27,"frame_offset":180}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":81,"payload_hex":"010000f1346a30ca84000000050000002f00f000","frame_ts":2.040,"frame_order":28,"frame_offset":200}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":82,"payload_hex":"010000f1346a30ca840000000b0000069c800000","frame_ts":2.041,"frame_order":29,"frame_offset":220}
`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountTerminalMode: selectedAccountTerminalModeContinuity,
	})
	frames, ok := session.framesForClient(0x08, 40, mustDecodeHexForTest(t, "0000f1346a30ca84010000000300000008000000000000000080000003"))
	if !ok {
		t.Fatal("initial selected-account request should match")
	}
	assertCapturedContexts(t, frames, []uint32{0})

	frames, ok = session.framesForClient(0x08, 41, mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000051f00000000000000"))
	if !ok {
		t.Fatal("early selected-account 0x25 request should align to the future captured 0x25")
	}
	assertCapturedContexts(t, frames, []uint32{1, 2, 3})
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05, 0x05, 0x05})

	frames, ok = session.framesForClient(0x08, 42, mustDecodeHexForTest(t, "0000f1346a30ca84010000000e000000140000000000000000000000080000000000000000ca9e9751"))
	if !ok {
		t.Fatal("terminal selected-account request should still match captured terminal")
	}
	assertCapturedContexts(t, frames, []uint32{4, 5})
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05, 0x0b})
}

func TestCaptureReplaySelectedAccountTerminalFirstUsesTerminalPrototypeAfterDrift(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":3,"payload_hex":"0000f1346a30ca84010000000300000008000000000000000080000003","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":0,"payload_hex":"010000f1346a30ca84000000040000018ed6f490","frame_ts":1.010,"frame_order":11,"frame_offset":20}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":60,"payload_hex":"0000f1346a30ca8401000000250000051f00000000000000","frame_ts":2.000,"frame_order":20,"frame_offset":40}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":61,"payload_hex":"0000f1346a30ca84010000000e0000001400000000000000000000001400248d7586d4000003cfbb27","frame_ts":2.010,"frame_order":21,"frame_offset":60}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":81,"payload_hex":"010000f1346a30ca84000000050000002f00f000000000000000600400000000000000000000000000000000000000000000000000000000000000000001f600","frame_ts":2.020,"frame_order":22,"frame_offset":80}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":82,"payload_hex":"010000f1346a30ca840000000b0000069c800000","frame_ts":2.021,"frame_order":23,"frame_offset":100}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":90,"payload_hex":"0000f1346a30ca8401000000250000051f00000000000001","frame_ts":3.000,"frame_order":30,"frame_offset":120}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":91,"payload_hex":"010000f1346a30ca840000000b000006aa800000","frame_ts":3.010,"frame_order":31,"frame_offset":140}
`)

	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountTerminalMode: selectedAccountTerminalModeFirst,
	})
	frames, ok := session.framesForClient(0x08, 40, mustDecodeHexForTest(t, "0000f1346a30ca84010000000300000008000000000000000080000003"))
	if !ok {
		t.Fatal("initial selected-account request should match")
	}
	assertCapturedContexts(t, frames, []uint32{0})
	session.eventIndex = len(session.conn.events)
	session.syncServerIndexToEventIndex(session.eventIndex)

	frames, ok = session.framesForClient(0x08, 41, mustDecodeHexForTest(t, "0000f1346a30ca84010000000e000000140000000000000000000000040000000000000000ca9e9751"))
	if !ok {
		t.Fatal("terminal selected-account should use the captured terminal prototype after drift")
	}
	if len(frames) != 1 {
		t.Fatalf("terminal first-mode response returned %d frames, want 1", len(frames))
	}
	if kind, ok := capturedSelectedAccountResponseKind(frames[0].payload); !ok || kind != 0x05 {
		t.Fatalf("terminal first-mode response kind = %#x ok=%v, want 0x05", kind, ok)
	}
	if len(frames[0].payload) == 23 {
		t.Fatal("terminal first-mode response used minimal synthetic frame, want captured terminal prototype")
	}
	if frames[0].context != 1 {
		t.Fatalf("terminal first-mode context = %d, want 1", frames[0].context)
	}
}

func TestCaptureReplaySelectedAccountNoPeerTerminalPromotesCollapsedCapturedBurst(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":3,"payload_hex":"0000f1346a30ca84010000000300000008000000000000000080000003","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":0,"payload_hex":"010000f1346a30ca84000000040000018ed6f490","frame_ts":1.010,"frame_order":11,"frame_offset":20}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":15,"payload_hex":"0000f1346a30ca84010000002400000004000000030000001a","frame_ts":2.000,"frame_order":20,"frame_offset":40}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":16,"payload_hex":"0000f1346a30ca8401000000130000000400000003800000fb","frame_ts":2.001,"frame_order":21,"frame_offset":60}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":17,"payload_hex":"0000f1346a30ca8401000000150000000d00000003a83302393b8b00000030c4","frame_ts":2.002,"frame_order":22,"frame_offset":80}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":18,"payload_hex":"0000f1346a30ca8401000000250000051f00000000000000","frame_ts":2.003,"frame_order":23,"frame_offset":100}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":24,"payload_hex":"010000f1346a30ca840000000500000036000000","frame_ts":2.010,"frame_order":24,"frame_offset":120}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":25,"payload_hex":"010000f1346a30ca840000000000000600000000","frame_ts":2.011,"frame_order":25,"frame_offset":140}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":26,"payload_hex":"010000f1346a30ca840000000b00000013800000","frame_ts":2.012,"frame_order":26,"frame_offset":160}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":27,"payload_hex":"010000f1346a30ca84000000050000002f000000","frame_ts":2.013,"frame_order":27,"frame_offset":180}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":28,"payload_hex":"010000f1346a30ca840000000b0000069b800000","frame_ts":2.014,"frame_order":28,"frame_offset":200}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0x08, 40, mustDecodeHexForTest(t, "0000f1346a30ca84010000000300000008000000000000000080000003"))
	if !ok {
		t.Fatal("initial selected-account request should match")
	}
	assertCapturedContexts(t, frames, []uint32{0})

	frames, ok = session.framesForClient(0x08, 41, mustDecodeHexForTest(t, "0000f1346a30ca84010000000e0000001400000000000000000000001a0000000000000000ca9e9751"))
	if !ok {
		t.Fatal("terminal selected-account request should promote collapsed no-peer capture burst")
	}
	assertCapturedContexts(t, frames, []uint32{1, 2, 3, 4, 5})
}

func TestCaptureReplaySelectedAccountTerminalSkipsAccountInfoCollapsedBurst(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":3,"payload_hex":"0000f1346a30ca84010000000300000008000000000000000080000003","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":0,"payload_hex":"010000f1346a30ca84000000040000018ed6f490","frame_ts":1.010,"frame_order":11,"frame_offset":20}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":24,"payload_hex":"0000f1346a30ca84010000002400000004000000030000001a","frame_ts":2.000,"frame_order":20,"frame_offset":40}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":25,"payload_hex":"0000f1346a30ca8401000000150000000d00000003a83302393b8b00000030c4","frame_ts":2.001,"frame_order":21,"frame_offset":60}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":31,"payload_hex":"010000f1346a30ca84000000010000016fc00000","frame_ts":2.010,"frame_order":22,"frame_offset":80}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":32,"payload_hex":"010000f1346a30ca840000000200000005a16400","frame_ts":2.011,"frame_order":23,"frame_offset":100}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":60,"payload_hex":"0000f1346a30ca8401000000250000051f00000000000000","frame_ts":3.000,"frame_order":30,"frame_offset":120}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":61,"payload_hex":"0000f1346a30ca84010000000e0000001400000000000000000000001400248d7586d4000003cfbb27","frame_ts":3.010,"frame_order":31,"frame_offset":140}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":81,"payload_hex":"010000f1346a30ca84000000050000002f00f000","frame_ts":3.020,"frame_order":32,"frame_offset":160}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":82,"payload_hex":"010000f1346a30ca840000000b0000069c800000","frame_ts":3.021,"frame_order":33,"frame_offset":180}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":83,"payload_hex":"010000f1346a30ca840000001700000602030000","frame_ts":3.022,"frame_order":34,"frame_offset":200}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0x08, 40, mustDecodeHexForTest(t, "0000f1346a30ca84010000000300000008000000000000000080000003"))
	if !ok {
		t.Fatal("initial selected-account request should match")
	}
	assertCapturedContexts(t, frames, []uint32{0})

	frames, ok = session.framesForClient(0x08, 41, mustDecodeHexForTest(t, "0000f1346a30ca84010000000e000000140000000000000000000000060000000000000000ca9e9751"))
	if !ok {
		t.Fatal("terminal selected-account request should skip non-terminal collapsed burst")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05, 0x0b, 0x17})
}

func TestCaptureReplaySelectedAccountTimelineMatchRenumbersSkippedTail(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
	{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":3,"payload_hex":"0000f1346a30ca84010000000300000008000000000000000080000003","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":0,"payload_hex":"010000f1346a30ca84000000010000012ec00000","frame_ts":1.010,"frame_order":11,"frame_offset":20}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":1,"payload_hex":"010000f1346a30ca840000000200000005a16400","frame_ts":1.011,"frame_order":12,"frame_offset":40}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":2,"payload_hex":"010000f1346a30ca840000000500000054008000","frame_ts":1.012,"frame_order":13,"frame_offset":60}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":3,"payload_hex":"010000f1346a30ca840000000b0000001c800000","frame_ts":1.013,"frame_order":14,"frame_offset":80}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":4,"payload_hex":"0000f1346a30ca8401000000250000051f00000000000000","frame_ts":2.000,"frame_order":20,"frame_offset":100}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":4,"payload_hex":"010000f1346a30ca84000000050000005900f800","frame_ts":2.010,"frame_order":21,"frame_offset":120}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":5,"payload_hex":"0000f1346a30ca84010000001500000008000000000000000080000003","frame_ts":3.000,"frame_order":30,"frame_offset":140}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":50,"payload_hex":"010000f1346a30ca84000000050000002f000000","frame_ts":3.010,"frame_order":31,"frame_offset":160}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":6,"payload_hex":"0000f1346a30ca8401000000250000051f00000000000000","frame_ts":4.000,"frame_order":40,"frame_offset":180}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":7,"payload_hex":"0000f1346a30ca84010000000e0000001400000000000000000000001a0000000000000000ca9e9751","frame_ts":5.000,"frame_order":50,"frame_offset":200}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":81,"payload_hex":"010000f1346a30ca84000000050000002f00f000","frame_ts":5.010,"frame_order":51,"frame_offset":220}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":82,"payload_hex":"010000f1346a30ca840000000b0000069c800000","frame_ts":5.011,"frame_order":52,"frame_offset":240}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0x08, 40, mustDecodeHexForTest(t, "0000f1346a30ca84010000000300000008000000000000000080000003"))
	if !ok {
		t.Fatal("initial selected-account request should match")
	}
	assertCapturedContexts(t, frames, []uint32{0, 1, 2, 3})

	frames, ok = session.framesForClient(0x08, 41, mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000051f00000000000000"))
	if !ok {
		t.Fatal("first account data request should match")
	}
	assertCapturedContexts(t, frames, []uint32{4})

	frames, ok = session.framesForClient(0x08, 42, mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000051f00000000000000"))
	if !ok {
		t.Fatal("second account data request should be accepted without consuming the skipped 0x15 burst")
	}
	if len(frames) != 0 {
		t.Fatalf("second account data request consumed %d frames, want deferred", len(frames))
	}

	frames, ok = session.framesForClient(0x08, 43, mustDecodeHexForTest(t, "0000f1346a30ca84010000001500000008000000000000000080000003"))
	if !ok {
		t.Fatal("matching 0x15 request should promote the skipped selected-account burst")
	}
	assertCapturedContexts(t, frames, []uint32{5})

	frames, ok = session.framesForClient(0x08, 44, mustDecodeHexForTest(t, "0000f1346a30ca84010000000e0000001400000000000000000000001a0000000000000000ca9e9751"))
	if !ok {
		t.Fatal("terminal selected-account request should match captured tail")
	}
	assertCapturedContexts(t, frames, []uint32{6, 7})
}

func TestCaptureReplaySelectedAccountNoPeerMissPromotesNonterminalBursts(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
	{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":3,"payload_hex":"0000f1346a30ca84010000000300000008000000000000000080000003","frame_ts":1.000,"frame_order":10,"frame_offset":0}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":0,"payload_hex":"010000f1346a30ca84000000010000012ec00000","frame_ts":1.010,"frame_order":11,"frame_offset":20}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":4,"payload_hex":"0000f1346a30ca840100000016000000240000000008000000200000000ef35ec8000000000000000000000000","frame_ts":2.000,"frame_order":20,"frame_offset":40}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":5,"payload_hex":"0000f1346a30ca84010000001500000008000000000000000080000003","frame_ts":2.001,"frame_order":21,"frame_offset":60}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":6,"payload_hex":"0000f1346a30ca8401000000250000051f00000000000000","frame_ts":2.002,"frame_order":22,"frame_offset":80}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":10,"payload_hex":"010000f1346a30ca8400000005000000aa000000","frame_ts":2.020,"frame_order":23,"frame_offset":100}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":11,"payload_hex":"010000f1346a30ca840000000b000000bb000000","frame_ts":2.021,"frame_order":24,"frame_offset":120}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":7,"payload_hex":"0000f1346a30ca840100000030000000040000000380000000","frame_ts":3.000,"frame_order":30,"frame_offset":140}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":12,"payload_hex":"010000f1346a30ca8400000005000000cc000000","frame_ts":3.020,"frame_order":31,"frame_offset":160}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":8,"payload_hex":"0000f1346a30ca84010000000f000000010000000300","frame_ts":4.000,"frame_order":40,"frame_offset":180}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":13,"payload_hex":"010000f1346a30ca8400000005000000dd000000","frame_ts":4.020,"frame_order":41,"frame_offset":200}
	{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":9,"payload_hex":"0000f1346a30ca84010000002400000004000000030000001a","frame_ts":5.000,"frame_order":50,"frame_offset":220}
	{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":14,"payload_hex":"010000f1346a30ca8400000005000000ee000000","frame_ts":5.020,"frame_order":51,"frame_offset":240}
	`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0x08, 40, mustDecodeHexForTest(t, "0000f1346a30ca84010000000300000008000000000000000080000003"))
	if !ok {
		t.Fatal("initial selected-account request should match")
	}
	assertCapturedContexts(t, frames, []uint32{0})

	frames, ok = session.framesForClient(0x08, 41, mustDecodeHexForTest(t, "0000f1346a30ca84010000000c000000280000000000000003000000000000000000000000000000779af642cf3fe02f553ee680"))
	if !ok {
		t.Fatal("unmatched no-peer 0x0c request should receive a synthetic status")
	}
	assertCapturedContexts(t, frames, []uint32{1})
	if kind, ok := capturedSelectedAccountResponseKind(frames[0].payload); !ok || kind != 0x05 {
		t.Fatalf("unmatched no-peer 0x0c response kind = %#x ok=%v, want 0x05", kind, ok)
	}
	if session.eventIndex != 2 {
		t.Fatalf("unmatched no-peer 0x0c advanced eventIndex=%d, want 2", session.eventIndex)
	}

	frames, ok = session.framesForClient(0x08, 42, mustDecodeHexForTest(t, "0000f1346a30ca84010000000d00000001000000010000000300248d7586d40000"))
	if !ok {
		t.Fatal("unmatched no-peer 0x0d request should receive a synthetic status")
	}
	assertCapturedContexts(t, frames, []uint32{2})
	if kind, ok := capturedSelectedAccountResponseKind(frames[0].payload); !ok || kind != 0x05 {
		t.Fatalf("unmatched no-peer 0x0d response kind = %#x ok=%v, want 0x05", kind, ok)
	}
	if session.eventIndex != 2 {
		t.Fatalf("unmatched no-peer 0x0d advanced eventIndex=%d, want 2", session.eventIndex)
	}

	frames, ok = session.framesForClient(0x08, 43, mustDecodeHexForTest(t, "0000f1346a30ca84010000001500000008000000000000000080000004"))
	if !ok {
		t.Fatal("unmatched no-peer 0x15 request should be handled as deferred")
	}
	if len(frames) != 0 {
		t.Fatalf("unmatched no-peer 0x15 returned %d frames, want deferred", len(frames))
	}

	frames, ok = session.framesForClient(0x08, 44, mustDecodeHexForTest(t, "0000f1346a30ca8401000000250000051f00000000000000"))
	if !ok {
		t.Fatal("unmatched no-peer 0x25 request should promote the matching selected-account burst")
	}
	assertCapturedContexts(t, frames, []uint32{3, 4})

	frames, ok = session.framesForClient(0x08, 45, mustDecodeHexForTest(t, "0000f1346a30ca840100000030000000040000000380000000"))
	if !ok {
		t.Fatal("unmatched no-peer 0x30 request should promote the matching selected-account burst")
	}
	assertCapturedContexts(t, frames, []uint32{5})

	frames, ok = session.framesForClient(0x08, 46, mustDecodeHexForTest(t, "0000f1346a30ca84010000001200000008000000000000000080000004"))
	if !ok {
		t.Fatal("unhandled selected-account miss should still be treated as deferred")
	}
	if len(frames) != 0 {
		t.Fatalf("unhandled selected-account miss returned %d frames, want deferred", len(frames))
	}
}

func TestCaptureReplaySelectedAccountTailMissDefersWhenNoCapturedBurst(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
	{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":3,"payload_hex":"0000f1346a30ca84010000001100000008000000000000000080000003","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":4,"payload_hex":"010000f1346a30ca84000000010000012ec00000","frame_ts":1.020,"frame_order":11,"frame_offset":20}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0x08, 40, mustDecodeHexForTest(t, "0000f1346a30ca84010000001100000008000000000000000080000003"))
	if !ok {
		t.Fatal("initial selected-account request should match")
	}
	assertCapturedIDs(t, frames, []uint16{0x09})
	if frames[0].context != 4 {
		t.Fatalf("initial selected-account context = %d, want captured context 4", frames[0].context)
	}

	frames, ok = session.framesForClient(0x08, 41, mustDecodeHexForTest(t, "0000f1346a30ca84010000000e0000001400000000000000000000001a0000000000000000ca9e9751"))
	if !ok {
		t.Fatal("tail selected-account request should be handled as deferred")
	}
	if len(frames) != 0 {
		t.Fatalf("tail selected-account request returned %d frames, want deferred", len(frames))
	}
}

func TestRewriteCaptureReplayActivityEndpoint(t *testing.T) {
	server := &Server{ReplayActivityEndpoint: "127.0.0.1:30001"}
	payload := mustDecodeHexForTest(t, "00c80000f1346a30ca84ac61387500007531")

	got, rewritten := server.rewriteCaptureReplayActivityEndpoint(0x11, payload)
	if !rewritten {
		t.Fatal("activity endpoint was not rewritten")
	}
	if got := hex.EncodeToString(got); got != "00c80000f1346a30ca847f00000100007531" {
		t.Fatalf("rewritten activity endpoint = %s", got)
	}
	if got := hex.EncodeToString(payload); got != "00c80000f1346a30ca84ac61387500007531" {
		t.Fatalf("rewrite mutated original payload = %s", got)
	}
}

func TestCaptureReplaySkipsResponsesForUnobservedClientRequests(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":171,"context":20,"payload_hex":"aabb","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":11,"context":19,"payload_hex":"00c800cd1bfffffffffffffffc","frame_ts":1.010,"frame_order":11,"frame_offset":10}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":123,"context":7,"payload_hex":"ccdd","frame_ts":1.020,"frame_order":12,"frame_offset":20}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0xab, 21, []byte{0xaa, 0xbb})
	if !ok {
		t.Fatal("0xab should match by payload despite shifted context")
	}
	assertCapturedIDs(t, frames, []uint16{0x7b})
}

func TestCaptureReplaySelectsConnectionByFirstEncryptedClientMessage(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":121,"context":2,"payload_hex":""}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":122,"context":2,"payload_hex":"00c8"}
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":2,"id":30,"context":0,"payload_hex":"cc"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":2,"id":25,"context":1,"payload_hex":"dd"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":6,"context":2,"payload_hex":""}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":3,"payload_hex":"01"}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":2,"id":31,"context":0,"payload_hex":"00c8cc"}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":2,"id":26,"context":1,"payload_hex":"00c8dd"}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":7,"context":2,"payload_hex":"00c8"}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":0,"payload_hex":"b001"}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0x06, 2, nil)
	if !ok {
		t.Fatal("missing 0x06 replay response")
	}
	assertCapturedIDs(t, frames, []uint16{0x07})

	frames, ok = session.framesForClient(0x08, 3, []byte{0x01})
	if !ok {
		t.Fatal("missing 0x08 replay response with retail server-local context")
	}
	assertCapturedIDs(t, frames, []uint16{0x09})
	if frames[0].context != 0 {
		t.Fatalf("0x09 context = %d, want captured server-local context 0", frames[0].context)
	}
}

func TestCaptureReplayHandlesUnknown0EAckPair(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":14,"context":112,"payload_hex":"024000000007b1957b","frame_ts":1.000,"frame_order":10,"frame_offset":0}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":15,"context":112,"payload_hex":"00c8","frame_ts":1.010,"frame_order":11,"frame_offset":10}
`)

	session := replay.newSession()
	frames, ok := session.framesForClient(0x0e, 7, mustDecodeHexForTest(t, "024000000007b1957b"))
	if !ok {
		t.Fatal("missing 0x0e replay response")
	}
	assertCapturedIDs(t, frames, []uint16{0x0f})
	if frames[0].context != 7 {
		t.Fatalf("0x0f context = %d, want live context 7", frames[0].context)
	}
}

func TestCaptureReplayFindsDecryptableLoginResponseAcrossConnections(t *testing.T) {
	const goodLoginPayload = "00c800000050b804eda63c35fdf14698e095be2bf3a925f84fb035a9ff03cbebd656ebc0aaf18cf91194bc07b02699a7726d2c40eb07446531cdb0314e13cbaddc43ce1bd24691b218596760081e2f22404234c7272d"
	badLoginPayload := "00c800000050" + strings.Repeat("00", 80)
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":2,"id":26,"context":1,"payload_hex":"`+goodLoginPayload+`"}
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":2,"id":26,"context":1,"payload_hex":"`+badLoginPayload+`"}
`)

	session := replay.newSession()
	if !session.selectConnectionForServerPort("30001") {
		t.Fatal("failed to select activity connection")
	}
	selected, ok := session.clearResponse(0x19)
	if !ok {
		t.Fatal("missing selected login response")
	}
	if got := hex.EncodeToString(selected.payload); got != badLoginPayload {
		t.Fatalf("selected login payload = %s, want activity-local bad payload", got)
	}

	frame, payload, crypto, ok, err := session.decryptableLoginResponse(retailBAPTokenKey, retailBAPTokenMACKey)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("missing decryptable fallback login response")
	}
	if frame.context != 1 {
		t.Fatalf("fallback frame context = %d, want 1", frame.context)
	}
	if got := hex.EncodeToString(payload); got != goodLoginPayload {
		t.Fatalf("fallback login payload = %s, want decryptable baseline", got)
	}
	if got := hex.EncodeToString(crypto.txNonce); got != "19811b1f2cae96736a3e82e0" {
		t.Fatalf("fallback tx nonce = %s, want captured baseline", got)
	}
}

func TestCaptureReplayRewrapsSelectedLoginResponseWithCaptureSignOnKeys(t *testing.T) {
	captureKey := mustDecodeHexForTest(t, "98e6eebad3f0a9af381851330b05bc32")
	captureMACKey := mustDecodeHexForTest(t, "5ade717ff872e80d76cefba0b713ce1e")
	activityPlaintext := mustDecodeHexForTest(t, "b27d5280c444e00fc69ac203f852038b2d3f25138cccaa72b560886004040404")
	capturedPayload := make([]byte, 2, 2+4+0x50)
	capturedPayload[0] = 0
	capturedPayload[1] = 200
	capturedPayload = append(capturedPayload, bapwire.MustSealLocalSessionRecord(activityPlaintext, captureKey, captureMACKey)...)

	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:2222","server":"198.51.100.21:30001"}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":2,"id":26,"context":1,"payload_hex":"`+hex.EncodeToString(capturedPayload)+`"}
`)
	replay.tokenPairs = []captureReplayTokenPair{{
		source: "capture-signon",
		key:    captureKey,
		macKey: captureMACKey,
	}}
	session := replay.newSession()
	if !session.selectConnectionForServerPort("30001") {
		t.Fatal("failed to select activity connection")
	}
	selected, ok := session.clearResponse(0x19)
	if !ok {
		t.Fatal("missing selected login response")
	}

	payload, crypto, source, ok, err := session.rewrappedLoginResponse(selected, retailBAPTokenKey, retailBAPTokenMACKey)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("selected login response was not rewrapped")
	}
	if source != "capture-signon" {
		t.Fatalf("source = %q, want capture-signon", source)
	}
	plaintext, ok, err := sessionPlaintextFromLoginPayload(payload, retailBAPTokenKey, retailBAPTokenMACKey)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("rewrapped login is not decryptable with local retail keys")
	}
	if !bytes.Equal(plaintext, activityPlaintext) {
		t.Fatalf("rewrapped plaintext = %x, want %x", plaintext, activityPlaintext)
	}
	if got := hex.EncodeToString(crypto.txNonce); got != "b27d5280c444e00fc69ac203" {
		t.Fatalf("activity tx nonce = %s, want captured activity nonce", got)
	}
}

func TestCaptureReplayLoadsSignOnTokenPairsFromHTTPSFlows(t *testing.T) {
	dir := t.TempDir()
	decryptedDir := dir + "/decrypted"
	if err := os.Mkdir(decryptedDir, 0o700); err != nil {
		t.Fatal(err)
	}
	key := mustDecodeHexForTest(t, "98e6eebad3f0a9af381851330b05bc32")
	macKey := mustDecodeHexForTest(t, "5ade717ff872e80d76cefba0b713ce1e")
	success := wire.NewEncoder()
	success.Bytes(2, key)
	success.Bytes(3, macKey)
	root := wire.NewEncoder()
	root.Varint(1, 0)
	root.Bytes(2, success.BytesValue())
	flow := `{"host":"www3.signon.gravityshavings.net","request":{"path":"/SignOn"},"response":{"body_b64":"` + base64.StdEncoding.EncodeToString(root.BytesValue()) + `"}}` + "\n"
	if err := os.WriteFile(dir+"/https_flows.jsonl", []byte(flow), 0o600); err != nil {
		t.Fatal(err)
	}
	capture := `{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:7501"}` + "\n"
	capturePath := decryptedDir + "/capture.jsonl"
	if err := os.WriteFile(capturePath, []byte(capture), 0o600); err != nil {
		t.Fatal(err)
	}

	replay, err := loadCaptureReplay(capturePath)
	if err != nil {
		t.Fatal(err)
	}
	if len(replay.tokenPairs) != 1 {
		t.Fatalf("loaded token pairs = %d, want 1", len(replay.tokenPairs))
	}
	if !bytes.Equal(replay.tokenPairs[0].key, key) || !bytes.Equal(replay.tokenPairs[0].macKey, macKey) {
		t.Fatalf("loaded token pair = %x/%x", replay.tokenPairs[0].key, replay.tokenPairs[0].macKey)
	}
}

func TestTowerSoloReplayAliasUsesZeroTokenNoPeerTowerBranch(t *testing.T) {
	replay, err := loadCaptureReplay("tower-solo-20260601")
	if err != nil {
		t.Fatalf("load tower-solo replay: %v", err)
	}
	if len(replay.connections) != 2 {
		t.Fatalf("tower-solo connection count = %d, want 2", len(replay.connections))
	}

	main := &replay.connections[0]
	prefixDirectorIndex := findCapturedClientEventForTest(t, main, 0x12, 21)
	nextClient := -1
	for i := prefixDirectorIndex + 1; i < len(main.events); i++ {
		if main.events[i].direction == "client_to_server" {
			nextClient = i
			break
		}
	}
	if nextClient < 0 {
		t.Fatal("missing post-prefix client event")
	}
	if got := main.events[nextClient]; got.id != 0x20 || got.context != 58 {
		t.Fatalf("post-prefix client event = id %#x context %d, want 0x20 context 58 solo branch", got.id, got.context)
	}

	var zeroEndpointCount int
	for _, frame := range main.clientFrames {
		if frame.id != 0x10 {
			continue
		}
		zeroEndpointCount++
		if !capturedAllZeroBytes(frame.payload) {
			t.Fatalf("tower-solo 0x10 payload = %x, want all zeroes", frame.payload)
		}
	}
	if zeroEndpointCount != 1 {
		t.Fatalf("tower-solo 0x10 count = %d, want exactly one zero-token activity handoff", zeroEndpointCount)
	}

	var subtypeOneStatusCount int
	for _, frame := range main.serverFrames {
		if frame.id != 0x2b || capturedTwoBStatusSubtype(frame.payload) != 0x01 {
			continue
		}
		subtypeOneStatusCount++
		if len(frame.payload) > 32 {
			t.Fatalf("tower-solo subtype-1 0x2b len = %d, want endpoint-free status", len(frame.payload))
		}
		if !bytes.HasSuffix(frame.payload, []byte{0x1a, 0x03, 0x10, 0x90, 0x03}) {
			t.Fatalf("tower-solo subtype-1 0x2b tail = %x, want endpoint-free status tail", frame.payload)
		}
	}
	if subtypeOneStatusCount == 0 {
		t.Fatal("tower-solo replay has no subtype-1 0x2b no-peer statuses")
	}

	activity := &replay.connections[1]
	if activity.firstEncryptedClientID != 0x06 {
		t.Fatalf("tower-solo activity first encrypted client id = %#x, want 0x06", activity.firstEncryptedClientID)
	}
}

func TestTowerSoloReplayActivityConnectionStartsWithCapturedSixSevenHandshake(t *testing.T) {
	replay, err := loadCaptureReplay("tower-solo-20260601")
	if err != nil {
		t.Fatalf("load tower-solo replay: %v", err)
	}
	session := replay.newSession()
	if !session.selectConnectionByIndex(1) {
		t.Fatal("missing tower-solo activity connection")
	}

	var request capturedBAPFrame
	for _, frame := range session.conn.clientFrames {
		if frame.id == 0x06 {
			request = frame
			break
		}
	}
	if request.id != 0x06 {
		t.Fatal("missing captured activity 0x06 request")
	}
	frames, ok := session.framesForClient(0x06, request.context, request.payload)
	if !ok {
		t.Fatal("missing captured activity 0x07 response")
	}
	assertCapturedIDs(t, frames, []uint16{0x07})
	if got := hex.EncodeToString(frames[0].payload[:min(len(frames[0].payload), 6)]); got != "00c8020000f1" {
		t.Fatalf("activity 0x07 payload head = %s, want captured status/token prefix", got)
	}
}

func TestTowerSoloGoldAliasesUseConfirmedJune8NoPeerCaptures(t *testing.T) {
	aliases := []string{
		"tower-solo-gold",
		"tower-solo-gold-20260604",
		"tower-solo-20260608-231100",
		"tower-solo-20260608-231354",
		"tower-solo-20260608-231701",
	}
	for _, alias := range aliases {
		t.Run(alias, func(t *testing.T) {
			replay, err := loadCaptureReplay(alias)
			if err != nil {
				t.Fatalf("load replay: %v", err)
			}
			if len(replay.connections) != 2 {
				t.Fatalf("connection count = %d, want 2", len(replay.connections))
			}
			var noPeerTwoB int
			for _, conn := range replay.connections {
				for _, frame := range conn.serverFrames {
					if frame.id == 0x12d {
						t.Fatalf("found activity-state endpoint push in no-peer alias: context %d", frame.context)
					}
					if frame.id != 0x2b {
						continue
					}
					if len(capturedDemonwarePeerRecordSpans(frame.payload)) != 0 {
						t.Fatalf("found peer endpoint records in no-peer alias: context %d", frame.context)
					}
					if capturedTwoBStatusSubtype(frame.payload) == 0x01 {
						noPeerTwoB++
					}
				}
			}
			if noPeerTwoB == 0 {
				t.Fatal("missing endpoint-free subtype-1 0x2b status")
			}
		})
	}
}

func TestTowerSoloGoldPartitionsPost25And30ResponsesForCurrentHardwareBranch(t *testing.T) {
	replay, err := loadCaptureReplay("tower-solo-gold")
	if err != nil {
		t.Fatalf("load tower-solo-gold replay: %v", err)
	}
	if len(replay.connections) != 2 {
		t.Fatalf("tower-solo-gold connection count = %d, want 2", len(replay.connections))
	}
	activity := &replay.connections[1]

	post15Large25Event := -1
	large25Count := 0
	first30Event := -1
	for i, frame := range activity.events {
		if frame.direction != "client_to_server" || frame.id != 0x08 {
			continue
		}
		switch capturedSelectedAccountRequestKind(frame.payload) {
		case 0x25:
			bodyLen, ok := capturedSelectedAccountRequestDeclaredBodyLen(frame.payload)
			if ok && bodyLen == 1311 {
				large25Count++
				if large25Count == 2 {
					post15Large25Event = i
				}
			}
		case 0x30:
			if first30Event < 0 {
				first30Event = i
			}
		}
	}
	if post15Large25Event < 0 {
		t.Fatal("missing post-0x15 large selected-account 0x25 event")
	}
	if first30Event < 0 {
		t.Fatal("missing selected-account 0x30 event")
	}

	post25Frames, _ := capturedImmediateServerFrames(activity, post15Large25Event+1)
	assertCapturedSelectedAccountKinds(t, post25Frames, []uint32{0x05, 0x01, 0x02, 0x0b, 0x01, 0x02})

	thirtyFrames, _ := capturedImmediateServerFrames(activity, first30Event+1)
	assertCapturedSelectedAccountKinds(t, thirtyFrames, []uint32{0x12})
	if got := len(thirtyFrames[0].payload); got != 79 {
		t.Fatalf("selected-account 0x30 response payload len = %d, want 79", got)
	}
}

func TestSelectedAccountSetupRequestsMatchAcrossJune8SoloCaptures(t *testing.T) {
	requests := selectedAccountSetupRequestsForAliases(t, []string{
		"tower-solo-20260608-231100",
		"tower-solo-20260608-231354",
		"tower-solo-20260608-231701",
	})
	for i := range requests {
		for j := range requests {
			if i == j {
				continue
			}
			if !capturedSelectedAccountPayloadsMatch(requests[i].payload, requests[j].payload) {
				t.Fatalf("setup request %d did not match setup request %d", i, j)
			}
			if got, want := capturedReplayRequestKeyForFrame(requests[i]), capturedReplayRequestKeyForFrame(requests[j]); got != want {
				t.Fatalf("setup request key %d = %v, want key %d = %v", i, got, j, want)
			}
		}
	}
}

func TestSelectedAccountKind06MatchingIsContentBasedAndTokenInsensitive(t *testing.T) {
	replay, err := loadCaptureReplay("tower-solo-20260608-231100")
	if err != nil {
		t.Fatalf("load replay: %v", err)
	}
	var first, second capturedBAPFrame
	for _, conn := range replay.connections {
		byLen := map[int]capturedBAPFrame{}
		for _, frame := range conn.clientFrames {
			if frame.id != 0x08 || capturedSelectedAccountRequestKind(frame.payload) != 0x06 {
				continue
			}
			prior, ok := byLen[len(frame.payload)]
			if !ok {
				byLen[len(frame.payload)] = frame
				continue
			}
			if !bytes.Equal(prior.payload, frame.payload) {
				first, second = prior, frame
				break
			}
		}
		if first.id != 0 {
			break
		}
	}
	if first.id == 0 || second.id == 0 {
		t.Fatal("missing same-length differing 0x06 requests")
	}
	if capturedSelectedAccountPayloadsMatch(first.payload, second.payload) {
		t.Fatal("same-shape 0x06 requests with different body/trailer matched")
	}
	if got, want := capturedReplayRequestKeyForFrame(first), capturedReplayRequestKeyForFrame(second); got == want {
		t.Fatalf("different 0x06 requests produced same replay key: %v", got)
	}

	liveTokenVariant := append([]byte(nil), first.payload...)
	copy(liveTokenVariant[:8], second.payload[:8])
	if !capturedSelectedAccountPayloadsMatch(first.payload, liveTokenVariant) {
		t.Fatal("0x06 request did not match after service-token-only rewrite")
	}
	if got, want := capturedReplayRequestKeyFor(0x08, liveTokenVariant), capturedReplayRequestKeyForFrame(first); got != want {
		t.Fatalf("token-only 0x06 key = %v, want %v", got, want)
	}
}

func TestSelectedAccountLarge06BurstRequestsMatchAcrossNoPeerCaptures(t *testing.T) {
	sourceRequest, _, _, _ := selectedAccountLarge06BurstForAlias(t, "tower-solo-20260608-231701")
	targetRequest, _, _, _ := selectedAccountLarge06BurstForAlias(t, "tower-solo-20260608-231100")

	if !capturedSelectedAccountPayloadsMatch(sourceRequest.payload, targetRequest.payload) {
		t.Fatal("large no-peer 0x06 burst request variants did not match")
	}
	if !capturedSelectedAccount06ResponseBurstPayloadsMatch(sourceRequest.payload, targetRequest.payload) {
		t.Fatal("strict 0x06 response-burst match rejected no-peer 950/951 variant")
	}

	mutated := append([]byte(nil), targetRequest.payload...)
	bodyLen, ok := capturedSelectedAccountRequestDeclaredBodyLen(mutated)
	if !ok {
		t.Fatal("target large 0x06 request missing body length")
	}
	body := mutated[17 : 17+bodyLen]
	if len(body) < 0xb0 {
		t.Fatalf("target large 0x06 body len = %d, want at least 0xb0", len(body))
	}
	copy(body[0x90:0xa0], bytes.Repeat([]byte{0xa5}, 0x10))
	if !capturedSelectedAccountPayloadsMatch(sourceRequest.payload, mutated) {
		t.Fatal("large no-peer 0x06 match rejected body variant after stable prefix")
	}
}

func TestCaptureReplayLarge06BurstCanUseAlternateNoPeerRequestVariant(t *testing.T) {
	sourceRequest, sourceResponses, sourceConn, sourceEvent := selectedAccountLarge06BurstForAlias(t, "tower-solo-20260608-231701")
	targetRequest, _, _, _ := selectedAccountLarge06BurstForAlias(t, "tower-solo-20260608-231100")
	assertCapturedSelectedAccountKinds(t, sourceResponses, []uint32{0x0b, 0x01, 0x02})

	replay, err := loadCaptureReplay("tower-solo-20260608-231701")
	if err != nil {
		t.Fatalf("load replay: %v", err)
	}
	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountStrict06ResponseBurstMatch: true,
	})
	if !session.selectConnectionByIndex(sourceConn) {
		t.Fatalf("missing source connection %d", sourceConn)
	}
	session.eventIndex = sourceEvent
	session.syncServerIndexToEventIndex(session.eventIndex)

	frames, ok := session.framesForClient(0x08, targetRequest.context, targetRequest.payload)
	if !ok {
		t.Fatal("alternate no-peer large 0x06 request did not replay captured burst")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x0b, 0x01, 0x02})
	if got := capturedSelectedAccountRequestKind(frames[0].selectedAccountCapturedRequest); got != 0x06 {
		t.Fatalf("captured request kind = 0x%02x, want 0x06", got)
	}
	if got := hex.EncodeToString(frames[0].selectedAccountCapturedRequest[:8]); got != hex.EncodeToString(sourceRequest.payload[:8]) {
		t.Fatalf("captured request token = %s, want source token %x", got, sourceRequest.payload[:8])
	}
	if got := hex.EncodeToString(frames[0].selectedAccountLiveRequest[:8]); got != hex.EncodeToString(targetRequest.payload[:8]) {
		t.Fatalf("live request token = %s, want target token %x", got, targetRequest.payload[:8])
	}
}

func TestCaptureReplayLarge06BurstAllowsRPCS3Trailer20Variant(t *testing.T) {
	sourceRequest, sourceResponses, sourceConn, sourceEvent := selectedAccountLarge06BurstForAlias(t, "tower-solo-20260608-231701")
	targetRequest, _, _, _ := selectedAccountLarge06BurstForAlias(t, "tower-solo-20260608-231100")
	assertCapturedSelectedAccountKinds(t, sourceResponses, []uint32{0x0b, 0x01, 0x02})

	bodyLen, ok := capturedSelectedAccountRequestDeclaredBodyLen(targetRequest.payload)
	if !ok {
		t.Fatal("target large 0x06 request missing body length")
	}
	bodyEnd := 17 + bodyLen
	if bodyEnd+4 != len(targetRequest.payload) {
		t.Fatalf("target large 0x06 request total len = %d bodyEnd=%d, want 4-byte trailer", len(targetRequest.payload), bodyEnd)
	}
	rpcs3Variant := append([]byte(nil), targetRequest.payload[:bodyEnd]...)
	rpcs3Variant = append(rpcs3Variant, 0, 0, 0, 0, 0)
	rpcs3Variant = append(rpcs3Variant, targetRequest.payload[bodyEnd:]...)
	binary.BigEndian.PutUint32(rpcs3Variant[13:17], uint32(bodyLen+5))
	binary.BigEndian.PutUint32(rpcs3Variant[len(rpcs3Variant)-4:], 0x20)

	if !capturedSelectedAccount06ResponseBurstPayloadsMatch(sourceRequest.payload, rpcs3Variant) {
		t.Fatal("strict large 0x06 match rejected RPCS3 0x20-trailer variant")
	}

	replay, err := loadCaptureReplay("tower-solo-20260608-231701")
	if err != nil {
		t.Fatalf("load replay: %v", err)
	}
	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountStrict06ResponseBurstMatch: true,
	})
	if !session.selectConnectionByIndex(sourceConn) {
		t.Fatalf("missing source connection %d", sourceConn)
	}
	session.eventIndex = sourceEvent
	session.syncServerIndexToEventIndex(session.eventIndex)

	frames, ok := session.framesForClient(0x08, targetRequest.context, rpcs3Variant)
	if !ok {
		t.Fatal("RPCS3 0x20-trailer large 0x06 request did not replay captured burst")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x0b, 0x01, 0x02})
}

func TestCaptureReplayMid06NoPeerBranchUsesAlternateDirectRequest(t *testing.T) {
	sourceRequest, sourceResponseRequest, sourceResponses, sourceConn, sourceEvent := selectedAccountMid06SiblingBranchForAlias(t, "tower-solo-20260608-231701")
	targetRequest, targetResponses := selectedAccountMid06DirectBurstForAlias(t, "tower-solo-20260608-231100")
	assertCapturedSelectedAccountKinds(t, sourceResponses, []uint32{0x05, 0x0b})
	assertCapturedSelectedAccountKinds(t, targetResponses, []uint32{0x05, 0x0b})

	if !selectedAccountMid06NoPeerPayloadsCompatible(sourceRequest.payload, targetRequest.payload) {
		t.Fatal("mid 0x06 no-peer sibling branch rejected compatible direct request")
	}

	mutated := append([]byte(nil), targetRequest.payload...)
	bodyLen, ok := capturedSelectedAccountRequestDeclaredBodyLen(mutated)
	if !ok {
		t.Fatal("target request missing body length")
	}
	body := mutated[17 : 17+bodyLen]
	body[12] ^= 0xff
	if selectedAccountMid06NoPeerPayloadsCompatible(sourceRequest.payload, mutated) {
		t.Fatal("mid 0x06 no-peer branch matched after branch selector mutation")
	}

	replay, err := loadCaptureReplay("tower-solo-20260608-231701")
	if err != nil {
		t.Fatalf("load replay: %v", err)
	}
	session := replay.newSessionWithOptions(captureReplaySessionOptions{
		SelectedAccountStrict06ResponseBurstMatch: true,
	})
	if !session.selectConnectionByIndex(sourceConn) {
		t.Fatalf("missing source connection %d", sourceConn)
	}
	session.eventIndex = sourceEvent
	session.syncServerIndexToEventIndex(session.eventIndex)

	frames, ok := session.framesForClient(0x08, targetRequest.context, targetRequest.payload)
	if !ok {
		t.Fatal("alternate mid 0x06 direct request did not replay sibling response burst")
	}
	assertCapturedSelectedAccountKinds(t, frames, []uint32{0x05, 0x0b})
	if got, want := capturedSelectedAccountRequestKind(frames[0].selectedAccountCapturedRequest), capturedSelectedAccountRequestKind(sourceResponseRequest.payload); got != want {
		t.Fatalf("captured response request kind = 0x%02x, want 0x%02x", got, want)
	}
	bodyLen, ok = capturedSelectedAccountRequestDeclaredBodyLen(frames[0].selectedAccountCapturedRequest)
	if !ok || bodyLen != 57 {
		t.Fatalf("captured response request body len = %d, ok=%v, want 57", bodyLen, ok)
	}
	if got := hex.EncodeToString(frames[0].selectedAccountLiveRequest[:8]); got != hex.EncodeToString(targetRequest.payload[:8]) {
		t.Fatalf("live request token = %s, want target token %x", got, targetRequest.payload[:8])
	}
}

func TestServerSelectedAccountRewriteAppliesJune8SetupSpans(t *testing.T) {
	sourceRequest, sourceResponse := selectedAccountSetupExchangeForAlias(t, "tower-solo-20260608-231100")
	liveRequests := selectedAccountSetupRequestsForAliases(t, []string{
		"tower-solo-20260608-231354",
		"tower-solo-20260608-231701",
	})
	server := &Server{ReplaySelectedAccountRewriteMode: selectedAccountRewriteModeRequestSpans}
	state := &bapConnState{replay: &captureReplaySession{}}
	for _, liveRequest := range liveRequests {
		t.Run(hex.EncodeToString(liveRequest.payload[:8]), func(t *testing.T) {
			frame := sourceResponse
			frame.selectedAccountCapturedRequest = append([]byte(nil), sourceRequest.payload...)
			frame.selectedAccountLiveRequest = append([]byte(nil), liveRequest.payload...)
			got, rewritten := server.rewriteCaptureReplaySelectedAccountPayloads(state, frame, frame.payload)
			if !rewritten {
				t.Fatal("selected-account response was not rewritten")
			}
			if !bytes.Equal(got[1:9], liveRequest.payload[:8]) {
				t.Fatalf("response token = %x, want live token %x", got[1:9], liveRequest.payload[:8])
			}
			assertSelectedAccountSetupMirrorSpansRewritten(t, got, sourceRequest.payload, liveRequest.payload)
		})
	}
}

func TestServerSelectedAccountRewritePreservesCapturedStableIdentityWhenLiveZero(t *testing.T) {
	sourceRequest, sourceResponse := selectedAccountSetupExchangeForAlias(t, "tower-solo-20260608-231701")
	liveRequest, _ := selectedAccountSetupExchangeForAlias(t, "tower-solo-20260608-231354")
	liveRequest.payload = append([]byte(nil), liveRequest.payload...)

	liveBodyLen, ok := capturedSelectedAccountRequestDeclaredBodyLen(liveRequest.payload)
	if !ok {
		t.Fatal("live setup request has no declared body")
	}
	liveBody := liveRequest.payload[17 : 17+liveBodyLen]
	if len(liveBody) < 0xe8 {
		t.Fatalf("live setup request body len = %d, want at least 0xe8", len(liveBody))
	}
	// RPCS3's current join request has these stable hardware identity spans
	// zeroed even though the confirmed solo hardware captures keep them
	// nonzero. Do not mirror those zeros into the setup response.
	clear(liveBody[0x10:0x18])
	clear(liveBody[0xe2:0xe8])

	server := &Server{ReplaySelectedAccountRewriteMode: selectedAccountRewriteModeRequestSpans}
	state := &bapConnState{replay: &captureReplaySession{}}
	frame := sourceResponse
	frame.selectedAccountCapturedRequest = append([]byte(nil), sourceRequest.payload...)
	frame.selectedAccountLiveRequest = append([]byte(nil), liveRequest.payload...)
	got, rewritten := server.rewriteCaptureReplaySelectedAccountPayloads(state, frame, frame.payload)
	if !rewritten {
		t.Fatal("selected-account response was not rewritten")
	}

	sourceBodyLen, ok := capturedSelectedAccountRequestDeclaredBodyLen(sourceRequest.payload)
	if !ok {
		t.Fatal("source setup request has no declared body")
	}
	sourceBody := sourceRequest.payload[17 : 17+sourceBodyLen]
	gotBody, ok := capturedSelectedAccountResponseBody(got, 0x04)
	if !ok {
		t.Fatal("rewritten setup response has no join_result body")
	}
	if !bytes.Equal(gotBody[0x0c:0x14], sourceBody[0x10:0x18]) {
		t.Fatalf("join_result stable identity span = %x, want captured %x", gotBody[0x0c:0x14], sourceBody[0x10:0x18])
	}
	if !bytes.Equal(gotBody[0xdc:0xe4], sourceBody[0xe0:0xe8]) {
		t.Fatalf("join_result stable tail identity span = %x, want captured %x", gotBody[0xdc:0xe4], sourceBody[0xe0:0xe8])
	}
	if !bytes.Equal(gotBody[0x14:0x1c], liveBody[0x18:0x20]) {
		t.Fatalf("join_result dynamic setup span = %x, want live %x", gotBody[0x14:0x1c], liveBody[0x18:0x20])
	}
}

func TestServerSelectedAccountRewriteCanMirrorRPCS3ZeroIdentity(t *testing.T) {
	sourceRequest, sourceResponse := selectedAccountSetupExchangeForAlias(t, "tower-solo-20260608-231701")
	liveRequest, _ := selectedAccountSetupExchangeForAlias(t, "tower-solo-20260608-231354")
	liveRequest.payload = append([]byte(nil), liveRequest.payload...)

	liveBodyLen, ok := capturedSelectedAccountRequestDeclaredBodyLen(liveRequest.payload)
	if !ok {
		t.Fatal("live setup request has no declared body")
	}
	liveBody := liveRequest.payload[17 : 17+liveBodyLen]
	if len(liveBody) < 0xe8 {
		t.Fatalf("live setup request body len = %d, want at least 0xe8", len(liveBody))
	}
	clear(liveBody[0x10:0x18])
	clear(liveBody[0xe2:0xe8])

	server := &Server{ReplaySelectedAccountRewriteMode: selectedAccountRewriteModeRequestSpansZeroIdentity}
	state := &bapConnState{replay: &captureReplaySession{}}
	frame := sourceResponse
	frame.selectedAccountCapturedRequest = append([]byte(nil), sourceRequest.payload...)
	frame.selectedAccountLiveRequest = append([]byte(nil), liveRequest.payload...)
	got, rewritten := server.rewriteCaptureReplaySelectedAccountPayloads(state, frame, frame.payload)
	if !rewritten {
		t.Fatal("selected-account response was not rewritten")
	}

	gotBody, ok := capturedSelectedAccountResponseBody(got, 0x04)
	if !ok {
		t.Fatal("rewritten setup response has no join_result body")
	}
	if !bytes.Equal(gotBody[0x0c:0x14], liveBody[0x10:0x18]) {
		t.Fatalf("join_result stable identity span = %x, want live zero span %x", gotBody[0x0c:0x14], liveBody[0x10:0x18])
	}
	if !bytes.Equal(gotBody[0xdc:0xe4], liveBody[0xe0:0xe8]) {
		t.Fatalf("join_result stable tail identity span = %x, want live zero tail %x", gotBody[0xdc:0xe4], liveBody[0xe0:0xe8])
	}
	if !bytes.Equal(gotBody[0x14:0x1c], liveBody[0x18:0x20]) {
		t.Fatalf("join_result dynamic setup span = %x, want live %x", gotBody[0x14:0x1c], liveBody[0x18:0x20])
	}
}

func TestServerSelectedAccountPreserveSetupIdentityModeKeepsSetupIdentityWhenLiveZero(t *testing.T) {
	sourceRequest, sourceResponse := selectedAccountSetupExchangeForAlias(t, "tower-solo-20260608-231701")
	liveRequest, _ := selectedAccountSetupExchangeForAlias(t, "tower-solo-20260608-231354")
	liveRequest.payload = append([]byte(nil), liveRequest.payload...)

	sourceBodyLen, ok := capturedSelectedAccountRequestDeclaredBodyLen(sourceRequest.payload)
	if !ok {
		t.Fatal("source setup request has no declared body")
	}
	sourceBody := sourceRequest.payload[17 : 17+sourceBodyLen]
	liveBodyLen, ok := capturedSelectedAccountRequestDeclaredBodyLen(liveRequest.payload)
	if !ok {
		t.Fatal("live setup request has no declared body")
	}
	liveBody := liveRequest.payload[17 : 17+liveBodyLen]
	if len(sourceBody) < 0xe8 || len(liveBody) < 0xe8 {
		t.Fatalf("setup body len source=%d live=%d, want at least 0xe8", len(sourceBody), len(liveBody))
	}
	clear(liveBody[0x10:0x18])
	clear(liveBody[0xe2:0xe8])

	server := &Server{ReplaySelectedAccountRewriteMode: selectedAccountRewriteModeRequestSpansPreserveSetupIdentity}
	state := &bapConnState{replay: &captureReplaySession{
		selectedAccountCapturedSetupRequest: append([]byte(nil), sourceRequest.payload...),
		selectedAccountLiveSetupRequest:     append([]byte(nil), liveRequest.payload...),
	}}
	frame := sourceResponse
	frame.selectedAccountCapturedRequest = append([]byte(nil), sourceRequest.payload...)
	frame.selectedAccountLiveRequest = append([]byte(nil), liveRequest.payload...)
	got, rewritten := server.rewriteCaptureReplaySelectedAccountPayloads(state, frame, frame.payload)
	if !rewritten {
		t.Fatal("selected-account response was not rewritten")
	}

	gotBody, ok := capturedSelectedAccountResponseBody(got, 0x04)
	if !ok {
		t.Fatal("rewritten setup response has no join_result body")
	}
	if !bytes.Equal(gotBody[0x0c:0x14], sourceBody[0x10:0x18]) {
		t.Fatalf("join_result setup identity span = %x, want captured %x", gotBody[0x0c:0x14], sourceBody[0x10:0x18])
	}
	if !bytes.Equal(gotBody[0xdc:0xe4], liveBody[0xe0:0xe8]) {
		t.Fatalf("join_result tail identity span = %x, want live zero tail %x", gotBody[0xdc:0xe4], liveBody[0xe0:0xe8])
	}
	if !bytes.Equal(gotBody[0x14:0x1c], liveBody[0x18:0x20]) {
		t.Fatalf("join_result dynamic setup span = %x, want live %x", gotBody[0x14:0x1c], liveBody[0x18:0x20])
	}
}

func TestServerSelectedAccountZeroSetupIdentityModeOnlyZerosSetupIdentityWhenLiveZero(t *testing.T) {
	sourceRequest, sourceResponse := selectedAccountSetupExchangeForAlias(t, "tower-solo-20260608-231701")
	liveRequest, _ := selectedAccountSetupExchangeForAlias(t, "tower-solo-20260608-231354")
	liveRequest.payload = append([]byte(nil), liveRequest.payload...)

	sourceBodyLen, ok := capturedSelectedAccountRequestDeclaredBodyLen(sourceRequest.payload)
	if !ok {
		t.Fatal("source setup request has no declared body")
	}
	sourceBody := sourceRequest.payload[17 : 17+sourceBodyLen]
	liveBodyLen, ok := capturedSelectedAccountRequestDeclaredBodyLen(liveRequest.payload)
	if !ok {
		t.Fatal("live setup request has no declared body")
	}
	liveBody := liveRequest.payload[17 : 17+liveBodyLen]
	if len(sourceBody) < 0xe8 || len(liveBody) < 0xe8 {
		t.Fatalf("setup body len source=%d live=%d, want at least 0xe8", len(sourceBody), len(liveBody))
	}
	clear(liveBody[0x10:0x18])
	clear(liveBody[0xe2:0xe8])

	server := &Server{ReplaySelectedAccountRewriteMode: selectedAccountRewriteModeRequestSpansZeroSetupIdentity}
	state := &bapConnState{replay: &captureReplaySession{
		selectedAccountCapturedSetupRequest: append([]byte(nil), sourceRequest.payload...),
		selectedAccountLiveSetupRequest:     append([]byte(nil), liveRequest.payload...),
	}}
	frame := sourceResponse
	frame.selectedAccountCapturedRequest = append([]byte(nil), sourceRequest.payload...)
	frame.selectedAccountLiveRequest = append([]byte(nil), liveRequest.payload...)
	got, rewritten := server.rewriteCaptureReplaySelectedAccountPayloads(state, frame, frame.payload)
	if !rewritten {
		t.Fatal("selected-account response was not rewritten")
	}

	gotBody, ok := capturedSelectedAccountResponseBody(got, 0x04)
	if !ok {
		t.Fatal("rewritten setup response has no join_result body")
	}
	if !bytes.Equal(gotBody[0x0c:0x14], liveBody[0x10:0x18]) {
		t.Fatalf("join_result setup identity span = %x, want live zero span %x", gotBody[0x0c:0x14], liveBody[0x10:0x18])
	}
	if !bytes.Equal(gotBody[0xdc:0xe4], sourceBody[0xe0:0xe8]) {
		t.Fatalf("join_result tail identity span = %x, want captured %x", gotBody[0xdc:0xe4], sourceBody[0xe0:0xe8])
	}
	if !bytes.Equal(gotBody[0x14:0x1c], liveBody[0x18:0x20]) {
		t.Fatalf("join_result dynamic setup span = %x, want live %x", gotBody[0x14:0x1c], liveBody[0x18:0x20])
	}
}

func TestServerSelectedAccountZeroIdentityRewritesUnannotatedStatus(t *testing.T) {
	sourceRequest, _ := selectedAccountSetupExchangeForAlias(t, "tower-solo-20260608-231701")
	liveRequest, _ := selectedAccountSetupExchangeForAlias(t, "tower-solo-20260608-231354")
	liveRequest.payload = append([]byte(nil), liveRequest.payload...)

	sourceBodyLen, ok := capturedSelectedAccountRequestDeclaredBodyLen(sourceRequest.payload)
	if !ok {
		t.Fatal("source setup request has no declared body")
	}
	sourceBody := sourceRequest.payload[17 : 17+sourceBodyLen]
	liveBodyLen, ok := capturedSelectedAccountRequestDeclaredBodyLen(liveRequest.payload)
	if !ok {
		t.Fatal("live setup request has no declared body")
	}
	liveBody := liveRequest.payload[17 : 17+liveBodyLen]
	if len(sourceBody) < 0xe8 || len(liveBody) < 0xe8 {
		t.Fatalf("setup body len source=%d live=%d, want at least 0xe8", len(sourceBody), len(liveBody))
	}
	clear(liveBody[0x10:0x18])
	clear(liveBody[0xe2:0xe8])

	payload := selectedAccountResponsePayloadForTest(0x05, 80)
	body := payload[17:]
	copy(body[20:28], sourceBody[0x10:0x18])
	copy(body[44:52], sourceBody[0xe0:0xe8])
	copy(body[60:66], sourceBody[0xe2:0xe8])
	frame := capturedBAPFrame{id: 0x09, payload: payload}

	defaultServer := &Server{ReplaySelectedAccountRewriteMode: selectedAccountRewriteModeRequestSpans}
	defaultState := &bapConnState{replay: &captureReplaySession{
		selectedAccountCapturedSetupRequest: append([]byte(nil), sourceRequest.payload...),
		selectedAccountLiveSetupRequest:     append([]byte(nil), liveRequest.payload...),
	}}
	if _, rewritten := defaultServer.rewriteCaptureReplaySelectedAccountPayloads(defaultState, frame, frame.payload); rewritten {
		t.Fatal("default selected-account rewrite unexpectedly changed unannotated status")
	}

	server := &Server{ReplaySelectedAccountRewriteMode: selectedAccountRewriteModeRequestSpansZeroIdentity}
	state := &bapConnState{replay: &captureReplaySession{
		selectedAccountCapturedSetupRequest: append([]byte(nil), sourceRequest.payload...),
		selectedAccountLiveSetupRequest:     append([]byte(nil), liveRequest.payload...),
	}}
	got, rewritten := server.rewriteCaptureReplaySelectedAccountPayloads(state, frame, frame.payload)
	if !rewritten {
		t.Fatal("zero-identity selected-account response was not rewritten")
	}
	gotBody, ok := capturedSelectedAccountResponseBody(got, 0x05)
	if !ok {
		t.Fatal("rewritten status has no selected-account body")
	}
	if !bytes.Equal(gotBody[20:28], liveBody[0x10:0x18]) {
		t.Fatalf("status identity span = %x, want live %x", gotBody[20:28], liveBody[0x10:0x18])
	}
	if !bytes.Equal(gotBody[44:52], liveBody[0xe0:0xe8]) {
		t.Fatalf("status identity tail span = %x, want live %x", gotBody[44:52], liveBody[0xe0:0xe8])
	}
	if !bytes.Equal(gotBody[60:66], liveBody[0xe2:0xe8]) {
		t.Fatalf("status packed identity tail span = %x, want live %x", gotBody[60:66], liveBody[0xe2:0xe8])
	}
	if bytes.Contains(got, sourceBody[0x10:0x18]) {
		t.Fatalf("rewritten status still contains captured setup identity %x", sourceBody[0x10:0x18])
	}
	if bytes.Contains(got, sourceBody[0xe2:0xe8]) {
		t.Fatalf("rewritten status still contains captured setup identity tail %x", sourceBody[0xe2:0xe8])
	}
}

func TestServerSelectedAccountZeroSetupIdentityModePreservesUnannotatedTailIdentity(t *testing.T) {
	sourceRequest, _ := selectedAccountSetupExchangeForAlias(t, "tower-solo-20260608-231701")
	liveRequest, _ := selectedAccountSetupExchangeForAlias(t, "tower-solo-20260608-231354")
	liveRequest.payload = append([]byte(nil), liveRequest.payload...)

	sourceBodyLen, ok := capturedSelectedAccountRequestDeclaredBodyLen(sourceRequest.payload)
	if !ok {
		t.Fatal("source setup request has no declared body")
	}
	sourceBody := sourceRequest.payload[17 : 17+sourceBodyLen]
	liveBodyLen, ok := capturedSelectedAccountRequestDeclaredBodyLen(liveRequest.payload)
	if !ok {
		t.Fatal("live setup request has no declared body")
	}
	liveBody := liveRequest.payload[17 : 17+liveBodyLen]
	if len(sourceBody) < 0xe8 || len(liveBody) < 0xe8 {
		t.Fatalf("setup body len source=%d live=%d, want at least 0xe8", len(sourceBody), len(liveBody))
	}
	clear(liveBody[0x10:0x18])
	clear(liveBody[0xe2:0xe8])

	payload := selectedAccountResponsePayloadForTest(0x05, 80)
	body := payload[17:]
	copy(body[20:28], sourceBody[0x10:0x18])
	copy(body[44:52], sourceBody[0xe0:0xe8])
	copy(body[60:66], sourceBody[0xe2:0xe8])
	frame := capturedBAPFrame{id: 0x09, payload: payload}

	server := &Server{ReplaySelectedAccountRewriteMode: selectedAccountRewriteModeRequestSpansZeroSetupIdentity}
	state := &bapConnState{replay: &captureReplaySession{
		selectedAccountCapturedSetupRequest: append([]byte(nil), sourceRequest.payload...),
		selectedAccountLiveSetupRequest:     append([]byte(nil), liveRequest.payload...),
	}}
	got, rewritten := server.rewriteCaptureReplaySelectedAccountPayloads(state, frame, frame.payload)
	if !rewritten {
		t.Fatal("zero-setup-identity selected-account response was not rewritten")
	}
	gotBody, ok := capturedSelectedAccountResponseBody(got, 0x05)
	if !ok {
		t.Fatal("rewritten status has no selected-account body")
	}
	if !bytes.Equal(gotBody[20:28], liveBody[0x10:0x18]) {
		t.Fatalf("status setup identity span = %x, want live zero span %x", gotBody[20:28], liveBody[0x10:0x18])
	}
	if !bytes.Equal(gotBody[44:52], sourceBody[0xe0:0xe8]) {
		t.Fatalf("status tail identity span = %x, want captured %x", gotBody[44:52], sourceBody[0xe0:0xe8])
	}
	if !bytes.Equal(gotBody[60:66], sourceBody[0xe2:0xe8]) {
		t.Fatalf("status packed identity tail span = %x, want captured %x", gotBody[60:66], sourceBody[0xe2:0xe8])
	}
}

func TestServerSelectedAccountPreserveSetupIdentityModeKeepsUnannotatedSetupIdentity(t *testing.T) {
	sourceRequest, _ := selectedAccountSetupExchangeForAlias(t, "tower-solo-20260608-231701")
	liveRequest, _ := selectedAccountSetupExchangeForAlias(t, "tower-solo-20260608-231354")
	liveRequest.payload = append([]byte(nil), liveRequest.payload...)

	sourceBodyLen, ok := capturedSelectedAccountRequestDeclaredBodyLen(sourceRequest.payload)
	if !ok {
		t.Fatal("source setup request has no declared body")
	}
	sourceBody := sourceRequest.payload[17 : 17+sourceBodyLen]
	liveBodyLen, ok := capturedSelectedAccountRequestDeclaredBodyLen(liveRequest.payload)
	if !ok {
		t.Fatal("live setup request has no declared body")
	}
	liveBody := liveRequest.payload[17 : 17+liveBodyLen]
	if len(sourceBody) < 0xe8 || len(liveBody) < 0xe8 {
		t.Fatalf("setup body len source=%d live=%d, want at least 0xe8", len(sourceBody), len(liveBody))
	}
	clear(liveBody[0x10:0x18])
	clear(liveBody[0xe2:0xe8])

	payload := selectedAccountResponsePayloadForTest(0x05, 80)
	body := payload[17:]
	copy(body[20:28], sourceBody[0x10:0x18])
	copy(body[44:52], sourceBody[0xe0:0xe8])
	copy(body[60:66], sourceBody[0xe2:0xe8])
	frame := capturedBAPFrame{id: 0x09, payload: payload}

	server := &Server{ReplaySelectedAccountRewriteMode: selectedAccountRewriteModeRequestSpansPreserveSetupIdentity}
	state := &bapConnState{replay: &captureReplaySession{
		selectedAccountCapturedSetupRequest: append([]byte(nil), sourceRequest.payload...),
		selectedAccountLiveSetupRequest:     append([]byte(nil), liveRequest.payload...),
	}}
	got, rewritten := server.rewriteCaptureReplaySelectedAccountPayloads(state, frame, frame.payload)
	if !rewritten {
		t.Fatal("preserve-setup-identity response was not rewritten")
	}
	gotBody, ok := capturedSelectedAccountResponseBody(got, 0x05)
	if !ok {
		t.Fatal("rewritten status has no selected-account body")
	}
	if !bytes.Equal(gotBody[20:28], sourceBody[0x10:0x18]) {
		t.Fatalf("status setup identity span = %x, want captured %x", gotBody[20:28], sourceBody[0x10:0x18])
	}
	if !bytes.Equal(gotBody[44:52], liveBody[0xe0:0xe8]) {
		t.Fatalf("status identity tail span = %x, want live %x", gotBody[44:52], liveBody[0xe0:0xe8])
	}
	if !bytes.Equal(gotBody[60:66], liveBody[0xe2:0xe8]) {
		t.Fatalf("status packed identity tail span = %x, want live %x", gotBody[60:66], liveBody[0xe2:0xe8])
	}
}

func TestServerSelectedAccountZeroIdentityRewritesBitPackedStatus(t *testing.T) {
	sourceRequest, sourceResponses := selectedAccountSetupBurstForAlias(t, "tower-solo-20260608-231701")
	sourceByKind := selectedAccountResponsesByKind(t, sourceResponses)
	sourceResponse, ok := sourceByKind[0x0b]
	if !ok {
		t.Fatal("source setup burst missing kind 0x0b response")
	}
	liveRequest, _ := selectedAccountSetupExchangeForAlias(t, "tower-solo-20260608-231354")
	liveRequest.payload = append([]byte(nil), liveRequest.payload...)
	clearSelectedAccountSetupIdentityForTest(t, liveRequest.payload)

	capturedIdentity := selectedAccountSetupIdentityForTest(t, sourceRequest.payload)
	if !containsBitPattern(sourceResponse.payload, capturedIdentity) {
		t.Fatal("source kind 0x0b response did not contain captured identity as a bit pattern")
	}

	frame := sourceResponse
	frame.selectedAccountCapturedRequest = append([]byte(nil), sourceRequest.payload...)
	frame.selectedAccountLiveRequest = append([]byte(nil), liveRequest.payload...)
	defaultServer := &Server{ReplaySelectedAccountRewriteMode: selectedAccountRewriteModeRequestSpans}
	defaultState := &bapConnState{replay: &captureReplaySession{
		selectedAccountCapturedSetupRequest: append([]byte(nil), sourceRequest.payload...),
		selectedAccountLiveSetupRequest:     append([]byte(nil), liveRequest.payload...),
	}}
	defaultPayload, defaultRewritten := defaultServer.rewriteCaptureReplaySelectedAccountPayloads(defaultState, frame, frame.payload)
	if !defaultRewritten {
		t.Fatal("default selected-account response was not rewritten")
	}
	if !containsBitPattern(defaultPayload, capturedIdentity) {
		t.Fatal("default rewrite unexpectedly removed captured bit-packed identity")
	}

	server := &Server{ReplaySelectedAccountRewriteMode: selectedAccountRewriteModeRequestSpansZeroIdentity}
	state := &bapConnState{replay: &captureReplaySession{
		selectedAccountCapturedSetupRequest: append([]byte(nil), sourceRequest.payload...),
		selectedAccountLiveSetupRequest:     append([]byte(nil), liveRequest.payload...),
	}}
	got, rewritten := server.rewriteCaptureReplaySelectedAccountPayloads(state, frame, frame.payload)
	if !rewritten {
		t.Fatal("zero-identity selected-account response was not rewritten")
	}
	if containsBitPattern(got, capturedIdentity) {
		t.Fatalf("rewritten kind 0x0b response still contains captured identity bit pattern %x", capturedIdentity)
	}
}

func TestServerSelectedAccountZeroSetupIdentityModePreservesBitPackedStatus(t *testing.T) {
	sourceRequest, sourceResponses := selectedAccountSetupBurstForAlias(t, "tower-solo-20260608-231701")
	sourceByKind := selectedAccountResponsesByKind(t, sourceResponses)
	sourceResponse, ok := sourceByKind[0x0b]
	if !ok {
		t.Fatal("source setup burst missing kind 0x0b response")
	}
	liveRequest, _ := selectedAccountSetupExchangeForAlias(t, "tower-solo-20260608-231354")
	liveRequest.payload = append([]byte(nil), liveRequest.payload...)
	clearSelectedAccountSetupIdentityForTest(t, liveRequest.payload)

	capturedIdentity := selectedAccountSetupIdentityForTest(t, sourceRequest.payload)
	if !containsBitPattern(sourceResponse.payload, capturedIdentity) {
		t.Fatal("source kind 0x0b response did not contain captured identity as a bit pattern")
	}

	frame := sourceResponse
	frame.selectedAccountCapturedRequest = append([]byte(nil), sourceRequest.payload...)
	frame.selectedAccountLiveRequest = append([]byte(nil), liveRequest.payload...)
	server := &Server{ReplaySelectedAccountRewriteMode: selectedAccountRewriteModeRequestSpansZeroSetupIdentity}
	state := &bapConnState{replay: &captureReplaySession{
		selectedAccountCapturedSetupRequest: append([]byte(nil), sourceRequest.payload...),
		selectedAccountLiveSetupRequest:     append([]byte(nil), liveRequest.payload...),
	}}
	got, rewritten := server.rewriteCaptureReplaySelectedAccountPayloads(state, frame, frame.payload)
	if !rewritten {
		t.Fatal("zero-setup-identity selected-account response was not rewritten")
	}
	if !containsBitPattern(got, capturedIdentity) {
		t.Fatalf("zero-setup-identity rewrite removed captured bit-packed identity %x", capturedIdentity)
	}
}

func TestServerResourceZeroIdentityRewritesBitPackedRows(t *testing.T) {
	replay, err := loadCaptureReplay("tower-solo-20260608-231701")
	if err != nil {
		t.Fatalf("load replay: %v", err)
	}
	sourceRequest, _ := selectedAccountSetupExchangeForAlias(t, "tower-solo-20260608-231701")
	capturedIdentity := selectedAccountSetupIdentityForTest(t, sourceRequest.payload)
	var sourceFrame capturedBAPFrame
	for _, conn := range replay.connections {
		for _, frame := range conn.serverFrames {
			if frame.id != 0x7b || !containsBitPattern(frame.payload, capturedIdentity) {
				continue
			}
			sourceFrame = frame
			break
		}
		if sourceFrame.id != 0 {
			break
		}
	}
	if sourceFrame.id == 0 {
		t.Fatal("missing resource frame with captured identity bit pattern")
	}

	state := &bapConnState{replay: &captureReplaySession{
		capturedAccountIdentity: append([]byte(nil), capturedIdentity...),
		liveAccountIdentity:     make([]byte, len(capturedIdentity)),
	}}
	defaultServer := &Server{ReplaySelectedAccountRewriteMode: selectedAccountRewriteModeRequestSpans}
	if _, rewritten := defaultServer.rewriteCaptureReplayResourcePayloads(state, sourceFrame, sourceFrame.payload); rewritten {
		t.Fatal("default resource rewrite unexpectedly changed bit-packed identity")
	}

	server := &Server{ReplaySelectedAccountRewriteMode: selectedAccountRewriteModeRequestSpansZeroIdentity}
	got, rewritten := server.rewriteCaptureReplayResourcePayloads(state, sourceFrame, sourceFrame.payload)
	if !rewritten {
		t.Fatal("zero-identity resource frame was not rewritten")
	}
	if containsBitPattern(got, capturedIdentity) {
		t.Fatalf("rewritten resource frame still contains captured identity bit pattern %x", capturedIdentity)
	}
	if _, err := ParseResourceListPayload(got); err != nil {
		t.Fatalf("rewritten resource frame no longer parses: %v", err)
	}
}

func TestServerResourceZeroIdentityRewritesStructuredKeys(t *testing.T) {
	capturedIdentity := []byte{0x00, 0x00, 0x07, 0xba, 0xd1, 0x3f}
	modes := []string{
		selectedAccountRewriteModeRequestSpansZeroIdentity,
		selectedAccountRewriteModeRequestSpansZeroSetupIdentity,
		selectedAccountRewriteModeRequestSpansPreserveSetupIdentity,
	}
	for _, tc := range []struct {
		name        string
		live        []byte
		wantRewrite bool
		wantKey     uint64
		wantChild   uint64
		otherChild  uint64
	}{
		{
			name:        "zero-live",
			live:        []byte{0x00, 0x00, 0x00, 0x00, 0x00, 0x00},
			wantRewrite: true,
			wantKey:     0x4000000000000000,
			wantChild:   0x4000000000000000,
			otherChild:  0x200000000ef35ec8,
		},
		{
			name:        "hardware-live",
			live:        []byte{0x00, 0x24, 0x8d, 0x75, 0x86, 0xd4},
			wantRewrite: true,
			wantKey:     0x400000248d7586d4,
			wantChild:   0x400000248d7586d4,
			otherChild:  0x200000000ef35ec8,
		},
	} {
		tc := tc
		for _, mode := range modes {
			mode := mode
			t.Run(tc.name+"/"+mode, func(t *testing.T) {
				list := ResourceList{Parents: []ResourceParent{{
					Type:     4,
					Key:      0x4000000007bad13f,
					Sequence: 0x12,
					Flags:    1,
					Children: []ResourceChild{{
						Token: 0xb5df2907,
						Key:   0x4000000007bad13f,
						Body:  []byte{0xaa, 0xbb},
					}, {
						Token: 0xeb4b8439,
						Key:   0x200000000ef35ec8,
						Body:  []byte{0xcc, 0xdd},
					}},
				}}}
				payload := resourceListPayload(list)
				frame := capturedBAPFrame{id: 0x7b, payload: payload}
				state := &bapConnState{replay: &captureReplaySession{
					capturedAccountIdentity: append([]byte(nil), capturedIdentity...),
					liveAccountIdentity:     append([]byte(nil), tc.live...),
				}}

				defaultServer := &Server{ReplaySelectedAccountRewriteMode: selectedAccountRewriteModeRequestSpans}
				if _, rewritten := defaultServer.rewriteCaptureReplayResourcePayloads(state, frame, payload); rewritten {
					t.Fatal("default resource rewrite unexpectedly changed structured key")
				}

				server := &Server{ReplaySelectedAccountRewriteMode: mode}
				got, rewritten := server.rewriteCaptureReplayResourcePayloads(state, frame, payload)
				if rewritten != tc.wantRewrite {
					t.Fatalf("resource structured-key rewrite = %v, want %v", rewritten, tc.wantRewrite)
				}
				if !rewritten {
					got = payload
				}
				parsed, err := ParseResourceListPayload(got)
				if err != nil {
					t.Fatalf("rewritten resource frame no longer parses: %v", err)
				}
				parent := parsed.Parents[0]
				if parent.Key != tc.wantKey {
					t.Fatalf("parent key = %#x, want %#x", parent.Key, tc.wantKey)
				}
				if parent.Children[0].Key != tc.wantChild {
					t.Fatalf("account child key = %#x, want %#x", parent.Children[0].Key, tc.wantChild)
				}
				if parent.Children[1].Key != tc.otherChild {
					t.Fatalf("unrelated selected child key = %#x, want %#x", parent.Children[1].Key, tc.otherChild)
				}
			})
		}
	}
}

func TestServerResourceZeroIdentityRewritesCapturedResourceRows(t *testing.T) {
	replay, err := loadCaptureReplay("tower-solo-20260608-231701")
	if err != nil {
		t.Fatalf("load replay: %v", err)
	}
	capturedIdentity := []byte{0x00, 0x00, 0x07, 0xba, 0xd1, 0x3f}
	capturedKey := []byte{0x40, 0x00, 0x00, 0x00, 0x07, 0xba, 0xd1, 0x3f}
	zeroKey := []byte{0x40, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00}
	var sourceFrame capturedBAPFrame
	for _, conn := range replay.connections {
		for _, frame := range conn.serverFrames {
			if frame.id == 0x7b && bytes.Contains(frame.payload, capturedKey) {
				sourceFrame = frame
				break
			}
		}
		if sourceFrame.id != 0 {
			break
		}
	}
	if sourceFrame.id == 0 {
		t.Fatal("missing captured resource row with account key")
	}

	state := &bapConnState{replay: &captureReplaySession{
		capturedAccountIdentity: append([]byte(nil), capturedIdentity...),
		liveAccountIdentity:     make([]byte, len(capturedIdentity)),
	}}
	for _, mode := range []string{
		selectedAccountRewriteModeRequestSpansZeroIdentity,
		selectedAccountRewriteModeRequestSpansPreserveSetupIdentity,
	} {
		t.Run(mode, func(t *testing.T) {
			server := &Server{ReplaySelectedAccountRewriteMode: mode}
			got, rewritten := server.rewriteCaptureReplayResourcePayloads(state, sourceFrame, sourceFrame.payload)
			if !rewritten {
				t.Fatal("captured resource row was not rewritten")
			}
			if bytes.Contains(got, capturedKey) {
				t.Fatalf("rewritten resource row still contains captured account key %x", capturedKey)
			}
			if !bytes.Contains(got, zeroKey) {
				t.Fatalf("rewritten resource row does not contain zero account key %x", zeroKey)
			}
			if _, err := ParseResourceListPayload(got); err != nil {
				t.Fatalf("rewritten captured resource row no longer parses: %v", err)
			}
		})
	}
}

func TestServerResourceZeroIdentityRewritesDistinctCapturedRootKey(t *testing.T) {
	replay, err := loadCaptureReplay("tower-solo-20260608-231701")
	if err != nil {
		t.Fatalf("load replay: %v", err)
	}
	setupIdentity := []byte{0x00, 0x24, 0x8d, 0x75, 0x86, 0xd4}
	capturedRootKey := []byte{0x40, 0x00, 0x00, 0x00, 0x07, 0xba, 0xd1, 0x3f}
	zeroRootKey := []byte{0x40, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00}
	var sourceFrame capturedBAPFrame
	for _, conn := range replay.connections {
		for _, frame := range conn.serverFrames {
			if frame.id == 0x7b && bytes.Contains(frame.payload, capturedRootKey) {
				sourceFrame = frame
				break
			}
		}
		if sourceFrame.id != 0 {
			break
		}
	}
	if sourceFrame.id == 0 {
		t.Fatal("missing captured resource row with root key")
	}

	state := &bapConnState{replay: &captureReplaySession{
		capturedAccountIdentity: append([]byte(nil), setupIdentity...),
		liveAccountIdentity:     make([]byte, len(setupIdentity)),
	}}
	defaultServer := &Server{ReplaySelectedAccountRewriteMode: selectedAccountRewriteModeRequestSpans}
	if _, rewritten := defaultServer.rewriteCaptureReplayResourcePayloads(state, sourceFrame, sourceFrame.payload); rewritten {
		t.Fatal("default resource rewrite unexpectedly changed captured root key")
	}

	for _, mode := range []string{
		selectedAccountRewriteModeRequestSpansZeroIdentity,
		selectedAccountRewriteModeRequestSpansPreserveSetupIdentity,
	} {
		t.Run(mode, func(t *testing.T) {
			server := &Server{ReplaySelectedAccountRewriteMode: mode}
			if _, rewritten := server.rewriteCaptureReplayResourcePayloads(state, sourceFrame, sourceFrame.payload); rewritten {
				t.Fatal("non-activity resource rewrite unexpectedly changed distinct captured root key")
			}

			activityState := &bapConnState{activityReplay: true, replay: state.replay}
			got, rewritten := server.rewriteCaptureReplayResourcePayloads(activityState, sourceFrame, sourceFrame.payload)
			if !rewritten {
				t.Fatal("captured root key was not rewritten")
			}
			if bytes.Contains(got, capturedRootKey) {
				t.Fatalf("rewritten resource row still contains captured root key %x", capturedRootKey)
			}
			if !bytes.Contains(got, zeroRootKey) {
				t.Fatalf("rewritten resource row does not contain zero root key %x", zeroRootKey)
			}
			if _, err := ParseResourceListPayload(got); err != nil {
				t.Fatalf("rewritten captured resource row no longer parses: %v", err)
			}

			coord := NewReplayCoordinator()
			coordinatedMainState := &bapConnState{replay: state.replay}
			coord.registerEndpointLaunchTail(server, nil, "main", coordinatedMainState, []capturedBAPFrame{{id: 0x7b, payload: []byte{0x01}}})
			coordinatedServer := &Server{
				ReplaySelectedAccountRewriteMode: mode,
				ReplayCoordinator:                coord,
			}
			if _, rewritten := coordinatedServer.rewriteCaptureReplayResourcePayloads(coordinatedMainState, sourceFrame, sourceFrame.payload); rewritten {
				t.Fatal("coordinated main resource rewrite unexpectedly changed distinct captured root key before activity start")
			}
			coord.markActivityReplayStartedForRootRewrite()
			got, rewritten = coordinatedServer.rewriteCaptureReplayResourcePayloads(coordinatedMainState, sourceFrame, sourceFrame.payload)
			if !rewritten {
				t.Fatal("coordinated post-activity main resource row did not rewrite captured root key")
			}
			if bytes.Contains(got, capturedRootKey) {
				t.Fatalf("coordinated rewritten resource row still contains captured root key %x", capturedRootKey)
			}
			if !bytes.Contains(got, zeroRootKey) {
				t.Fatalf("coordinated rewritten resource row does not contain zero root key %x", zeroRootKey)
			}
			if _, err := ParseResourceListPayload(got); err != nil {
				t.Fatalf("coordinated rewritten resource row no longer parses: %v", err)
			}
			coord.clearEndpointLaunchTailForState(coordinatedMainState)
			if _, rewritten := coordinatedServer.rewriteCaptureReplayResourcePayloads(coordinatedMainState, sourceFrame, sourceFrame.payload); rewritten {
				t.Fatal("coordinated main resource rewrite stayed active after launch state cleared")
			}
		})
	}
}

func TestServerResourceRootKeyRewriteSkipsGeneratedCompletionRows(t *testing.T) {
	setupIdentity := []byte{0x00, 0x24, 0x8d, 0x75, 0x86, 0xd4}
	capturedRootKey := []byte{0x40, 0x00, 0x00, 0x00, 0x07, 0xba, 0xd1, 0x3f}
	payload := append([]byte{0x00, 0xc8, 0x00, 0xce, 0x18, 0x82, 0x50, 0x00}, capturedRootKey...)
	frame := capturedBAPFrame{id: 0x0b, payload: payload}
	state := &bapConnState{replay: &captureReplaySession{
		capturedAccountIdentity: append([]byte(nil), setupIdentity...),
		liveAccountIdentity:     make([]byte, len(setupIdentity)),
	}}

	for _, mode := range []string{
		selectedAccountRewriteModeRequestSpansZeroIdentity,
		selectedAccountRewriteModeRequestSpansPreserveSetupIdentity,
	} {
		t.Run(mode, func(t *testing.T) {
			server := &Server{ReplaySelectedAccountRewriteMode: mode}
			got, rewritten := server.rewriteCaptureReplayResourcePayloads(state, frame, frame.payload)
			if rewritten {
				t.Fatalf("generated-completion root key was rewritten in %s: %x", mode, got)
			}
			if !bytes.Equal(got, payload) {
				t.Fatalf("generated-completion payload changed in %s: got %x want %x", mode, got, payload)
			}
		})
	}
}

func TestServerResourceZeroIdentityRewritesIdentityLookupResponse(t *testing.T) {
	replay, err := loadCaptureReplay("tower-solo-20260608-231701")
	if err != nil {
		t.Fatalf("load replay: %v", err)
	}
	capturedIdentity := []byte{0x00, 0x00, 0x07, 0xba, 0xd1, 0x3f}
	capturedKey := []byte{0x40, 0x00, 0x00, 0x00, 0x07, 0xba, 0xd1, 0x3f}
	zeroKey := []byte{0x40, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00}
	var sourceFrame capturedBAPFrame
	for _, conn := range replay.connections {
		for _, frame := range conn.serverFrames {
			if frame.id == 0x18 && bytes.Contains(frame.payload, capturedKey) {
				sourceFrame = frame
				break
			}
		}
		if sourceFrame.id != 0 {
			break
		}
	}
	if sourceFrame.id == 0 {
		t.Fatal("missing captured identity lookup response with account key")
	}

	state := &bapConnState{replay: &captureReplaySession{
		capturedAccountIdentity: append([]byte(nil), capturedIdentity...),
		liveAccountIdentity:     make([]byte, len(capturedIdentity)),
	}}
	server := &Server{ReplaySelectedAccountRewriteMode: selectedAccountRewriteModeRequestSpansZeroIdentity}
	got, rewritten := server.rewriteCaptureReplayResourcePayloads(state, sourceFrame, sourceFrame.payload)
	if !rewritten {
		t.Fatal("captured identity lookup response was not rewritten")
	}
	if bytes.Contains(got, capturedKey) {
		t.Fatalf("rewritten identity lookup response still contains captured account key %x", capturedKey)
	}
	if !bytes.Contains(got, zeroKey) {
		t.Fatalf("rewritten identity lookup response does not contain zero account key %x", zeroKey)
	}
}

func TestCapturedClientFrameMatchesZeroIdentityAccountRootAckContextShift(t *testing.T) {
	captured := capturedBAPFrame{
		id:      0x0c,
		context: 6,
		payload: []byte{0x04, 0x40, 0x00, 0x00, 0x00, 0x07, 0xba, 0xd1, 0x3f},
	}
	livePayload := []byte{0x04, 0x40, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00}
	if !capturedClientFrameMatches(captured, 0x0c, 7, livePayload) {
		t.Fatal("captured account-root ack did not match zero-identity live ack across context shift")
	}
}

func TestServerSelectedAccountRewritePreservesCapturedStableIdentityWhenLiveNonHardware(t *testing.T) {
	sourceRequest, sourceResponse := selectedAccountSetupExchangeForAlias(t, "tower-solo-20260608-231701")
	liveRequest, _ := selectedAccountSetupExchangeForAlias(t, "tower-solo-20260608-231354")
	liveRequest.payload = append([]byte(nil), liveRequest.payload...)

	liveBodyLen, ok := capturedSelectedAccountRequestDeclaredBodyLen(liveRequest.payload)
	if !ok {
		t.Fatal("live setup request has no declared body")
	}
	liveBody := liveRequest.payload[17 : 17+liveBodyLen]
	if len(liveBody) < 0xc1 {
		t.Fatalf("live setup request body len = %d, want at least 0xc1", len(liveBody))
	}

	// These spans differ in RPCS3 setup requests, but not across confirmed
	// solo hardware captures. Mirroring them into join_result makes the client
	// enter the peer reservation path.
	mutatedProfileA := bytes.Repeat([]byte{0xa5}, 0x6b-0x61)
	mutatedProfileB := bytes.Repeat([]byte{0x5a}, 0xc1-0xb8)
	copy(liveBody[0x61:0x6b], mutatedProfileA)
	copy(liveBody[0xb8:0xc1], mutatedProfileB)

	server := &Server{ReplaySelectedAccountRewriteMode: selectedAccountRewriteModeRequestSpans}
	state := &bapConnState{replay: &captureReplaySession{}}
	frame := sourceResponse
	frame.selectedAccountCapturedRequest = append([]byte(nil), sourceRequest.payload...)
	frame.selectedAccountLiveRequest = append([]byte(nil), liveRequest.payload...)
	got, rewritten := server.rewriteCaptureReplaySelectedAccountPayloads(state, frame, frame.payload)
	if !rewritten {
		t.Fatal("selected-account response was not rewritten")
	}

	gotBody, ok := capturedSelectedAccountResponseBody(got, 0x04)
	if !ok {
		t.Fatal("rewritten setup response has no join_result body")
	}
	if bytes.Contains(gotBody, mutatedProfileA) {
		t.Fatalf("join_result mirrored non-hardware profile span A: %x", gotBody)
	}
	if bytes.Contains(gotBody, mutatedProfileB) {
		t.Fatalf("join_result mirrored non-hardware profile span B: %x", gotBody)
	}
	if !bytes.Equal(gotBody[0x14:0x1c], liveBody[0x18:0x20]) {
		t.Fatalf("join_result dynamic setup span = %x, want live %x", gotBody[0x14:0x1c], liveBody[0x18:0x20])
	}
}

func TestServerSelectedAccountRewriteAppliesJune8SetupDerivedResponses(t *testing.T) {
	aliases := []string{
		"tower-solo-20260608-231100",
		"tower-solo-20260608-231354",
		"tower-solo-20260608-231701",
	}
	server := &Server{ReplaySelectedAccountRewriteMode: selectedAccountRewriteModeRequestSpans}
	state := &bapConnState{replay: &captureReplaySession{}}

	for _, sourceAlias := range aliases {
		sourceRequest, sourceResponses := selectedAccountSetupBurstForAlias(t, sourceAlias)
		for _, targetAlias := range aliases {
			if sourceAlias == targetAlias {
				continue
			}
			targetRequest, targetResponses := selectedAccountSetupBurstForAlias(t, targetAlias)
			targetByKind := selectedAccountResponsesByKind(t, targetResponses)
			t.Run(sourceAlias+"_to_"+targetAlias, func(t *testing.T) {
				for _, sourceResponse := range sourceResponses {
					kind, ok := capturedSelectedAccountResponseKind(sourceResponse.payload)
					if !ok {
						t.Fatalf("source setup response id %#x is not selected-account", sourceResponse.id)
					}
					if kind != 0x05 && kind != 0x0b {
						continue
					}
					targetResponse, ok := targetByKind[kind]
					if !ok {
						t.Fatalf("target %s missing setup response kind %#x", targetAlias, kind)
					}
					frame := sourceResponse
					frame.selectedAccountCapturedRequest = append([]byte(nil), sourceRequest.payload...)
					frame.selectedAccountLiveRequest = append([]byte(nil), targetRequest.payload...)
					got, rewritten := server.rewriteCaptureReplaySelectedAccountPayloads(state, frame, frame.payload)
					if !rewritten {
						t.Fatalf("setup response kind %#x was not rewritten", kind)
					}
					if !bytes.Equal(got, targetResponse.payload) {
						t.Fatalf("setup response kind %#x rewrite mismatch\n got %x\nwant %x", kind, got, targetResponse.payload)
					}
				}
			})
		}
	}
}

func TestServerSelectedAccountTokenOnlyPreservesSetupIdentitySpans(t *testing.T) {
	sourceRequest, sourceResponse := selectedAccountSetupExchangeForAlias(t, "tower-solo-20260608-231100")
	targetRequest, targetResponse := selectedAccountSetupExchangeForAlias(t, "tower-solo-20260608-231701")
	server := &Server{ReplaySelectedAccountRewriteMode: selectedAccountRewriteModeTokenOnly}
	state := &bapConnState{replay: &captureReplaySession{}}
	frame := sourceResponse
	frame.selectedAccountCapturedRequest = append([]byte(nil), sourceRequest.payload...)
	frame.selectedAccountLiveRequest = append([]byte(nil), targetRequest.payload...)

	got, rewritten := server.rewriteCaptureReplaySelectedAccountPayloads(state, frame, frame.payload)
	if !rewritten {
		t.Fatal("selected-account token was not rewritten")
	}
	if !bytes.Equal(got[1:9], targetRequest.payload[:8]) {
		t.Fatalf("response token = %x, want live token %x", got[1:9], targetRequest.payload[:8])
	}
	if !bytes.Equal(got[17:21], sourceResponse.payload[17:21]) {
		t.Fatalf("join_result identity word = %x, want captured %x", got[17:21], sourceResponse.payload[17:21])
	}
	if bytes.Equal(got[17:21], targetResponse.payload[17:21]) {
		t.Fatalf("join_result identity word was rewritten to live target %x", targetResponse.payload[17:21])
	}
}

func TestServerSelectedAccountTokenOnlyPreservesSetupDerivedRows(t *testing.T) {
	sourceRequest, sourceResponses := selectedAccountSetupBurstForAlias(t, "tower-solo-20260608-231100")
	targetRequest, targetResponses := selectedAccountSetupBurstForAlias(t, "tower-solo-20260608-231701")
	sourceByKind := selectedAccountResponsesByKind(t, sourceResponses)
	targetByKind := selectedAccountResponsesByKind(t, targetResponses)
	sourceResponse := sourceByKind[0x0b]
	targetResponse := targetByKind[0x0b]
	server := &Server{ReplaySelectedAccountRewriteMode: selectedAccountRewriteModeTokenOnly}
	state := &bapConnState{replay: &captureReplaySession{}}
	frame := sourceResponse
	frame.selectedAccountCapturedRequest = append([]byte(nil), sourceRequest.payload...)
	frame.selectedAccountLiveRequest = append([]byte(nil), targetRequest.payload...)

	got, rewritten := server.rewriteCaptureReplaySelectedAccountPayloads(state, frame, frame.payload)
	if !rewritten {
		t.Fatal("selected-account token was not rewritten")
	}
	if !bytes.Equal(got[1:9], targetRequest.payload[:8]) {
		t.Fatalf("response token = %x, want live token %x", got[1:9], targetRequest.payload[:8])
	}
	const bodyOffset = 17 + 0x10
	if !bytes.Equal(got[bodyOffset:bodyOffset+8], sourceResponse.payload[bodyOffset:bodyOffset+8]) {
		t.Fatalf("setup-derived row field = %x, want captured %x", got[bodyOffset:bodyOffset+8], sourceResponse.payload[bodyOffset:bodyOffset+8])
	}
	if bytes.Equal(got[bodyOffset:bodyOffset+8], targetResponse.payload[bodyOffset:bodyOffset+8]) {
		t.Fatalf("setup-derived row field was rewritten to live target %x", targetResponse.payload[bodyOffset:bodyOffset+8])
	}
}

func TestSyntheticSelectedAccountShort15StatusDefersToCompatibleFutureCapture(t *testing.T) {
	replay := loadCaptureReplayForTest(t, `
{"kind":"bap_connection","client":"192.0.2.10:1111","server":"198.51.100.20:30001"}
{"kind":"bap_frame","direction":"client_to_server","frame_kind":1,"id":8,"context":10,"payload_hex":"0000f1346a3287c201000000150000000200000002a1a0"}
{"kind":"bap_frame","direction":"server_to_client","frame_kind":1,"id":9,"context":10,"payload_hex":"010000f1346a3287c20000000b000000120000000200000002a1a0"}
`)
	session := replay.newSession()
	if !session.selectConnectionByIndex(0) {
		t.Fatal("missing synthetic selected-account capture connection")
	}

	livePayload := mustDecodeHexForTest(t, "0000f1346a3287c201000000150000000200000000a1a0")
	if frames, ok := session.syntheticSelectedAccountShort15StatusFrames(livePayload); ok {
		t.Fatalf("synthetic short 0x15 status fired despite compatible future capture: ids=%v", capturedIDs(frames))
	}
}

func TestTowerSoloGoldReplayActivityConnectionSelectedByCapturedPort(t *testing.T) {
	replay, err := loadCaptureReplay("tower-solo-gold-20260604")
	if err != nil {
		t.Fatalf("load tower-solo-gold replay: %v", err)
	}
	server := &Server{
		ReplayActivityEndpoint: "127.0.0.1:30001",
		ReplayCoordinator:      NewReplayCoordinator(),
	}

	session := replay.newSession()
	if _, policy := server.selectCaptureReplayConnectionForLocalPort(session, "127.0.0.1:30001"); policy != "captured-server-port" {
		t.Fatalf("activity selected policy %q, want captured-server-port", policy)
	}
	if got := session.selectedConnectionIndex(); got != 1 {
		t.Fatalf("activity selected connection index = %d, want gold activity connection 1", got)
	}
}

func TestSessionCryptoFromCapturedLoginResponse(t *testing.T) {
	payload, err := hex.DecodeString("00c800000050b804eda63c35fdf14698e095be2bf3a925f84fb035a9ff03cbebd656ebc0aaf18cf91194bc07b02699a7726d2c40eb07446531cdb0314e13cbaddc43ce1bd24691b218596760081e2f22404234c7272d")
	if err != nil {
		t.Fatal(err)
	}
	crypto, ok, err := sessionCryptoFromLoginPayload(payload, retailBAPTokenKey, retailBAPTokenMACKey)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("captured login response did not produce session crypto")
	}
	if got := hex.EncodeToString(crypto.txNonce); got != "19811b1f2cae96736a3e82e0" {
		t.Fatalf("tx nonce = %s, want captured server nonce", got)
	}
	if got := hex.EncodeToString(crypto.rxNonce); got != "19811b1f2cae96736a3e82e1" {
		t.Fatalf("rx nonce = %s, want captured client nonce", got)
	}
	sum := sha256.Sum256(crypto.key)
	if got := hex.EncodeToString(sum[:8]); got != "f53973378f71197a" {
		t.Fatalf("session key sha256 prefix = %s, want captured key prefix", got)
	}
}

func selectedAccountSetupRequestsForAliases(t *testing.T, aliases []string) []capturedBAPFrame {
	t.Helper()
	out := make([]capturedBAPFrame, 0, len(aliases))
	for _, alias := range aliases {
		request, _ := selectedAccountSetupExchangeForAlias(t, alias)
		out = append(out, request)
	}
	return out
}

func selectedAccountSetupExchangeForAlias(t *testing.T, alias string) (capturedBAPFrame, capturedBAPFrame) {
	t.Helper()
	request, responses := selectedAccountSetupBurstForAlias(t, alias)
	for _, response := range responses {
		if kind, ok := capturedSelectedAccountResponseKind(response.payload); ok && kind == 0x04 {
			return request, response
		}
	}
	t.Fatalf("missing selected-account setup 0x04 response in %s", alias)
	return capturedBAPFrame{}, capturedBAPFrame{}
}

func selectedAccountSetupBurstForAlias(t *testing.T, alias string) (capturedBAPFrame, []capturedBAPFrame) {
	t.Helper()
	replay, err := loadCaptureReplay(alias)
	if err != nil {
		t.Fatalf("load %s: %v", alias, err)
	}
	for connIndex := range replay.connections {
		conn := &replay.connections[connIndex]
		for i, frame := range conn.events {
			if frame.direction != "client_to_server" || frame.id != 0x08 || capturedSelectedAccountRequestKind(frame.payload) != 0x03 {
				continue
			}
			var responses []capturedBAPFrame
			for j := i + 1; j < len(conn.events); j++ {
				response := conn.events[j]
				if response.direction == "client_to_server" {
					break
				}
				if response.id != 0x09 {
					continue
				}
				if _, ok := capturedSelectedAccountResponseKind(response.payload); ok {
					responses = append(responses, response)
				}
			}
			if len(responses) > 0 {
				return frame, responses
			}
		}
	}
	t.Fatalf("missing selected-account setup burst in %s", alias)
	return capturedBAPFrame{}, nil
}

func selectedAccountLarge06BurstForAlias(t *testing.T, alias string) (capturedBAPFrame, []capturedBAPFrame, int, int) {
	t.Helper()
	replay, err := loadCaptureReplay(alias)
	if err != nil {
		t.Fatalf("load %s: %v", alias, err)
	}
	for connIndex := range replay.connections {
		conn := &replay.connections[connIndex]
		for i, frame := range conn.events {
			if frame.direction != "client_to_server" || frame.id != 0x08 || capturedSelectedAccountRequestKind(frame.payload) != 0x06 {
				continue
			}
			bodyLen, ok := capturedSelectedAccountRequestDeclaredBodyLen(frame.payload)
			if !ok || bodyLen < 900 || bodyLen > 960 {
				continue
			}
			responses, _ := capturedImmediateServerFrames(conn, i+1)
			if len(responses) == 0 {
				continue
			}
			return frame, responses, connIndex, i
		}
	}
	t.Fatalf("missing large selected-account 0x06 response burst in %s", alias)
	return capturedBAPFrame{}, nil, -1, -1
}

func selectedAccountMid06SiblingBranchForAlias(t *testing.T, alias string) (capturedBAPFrame, capturedBAPFrame, []capturedBAPFrame, int, int) {
	t.Helper()
	replay, err := loadCaptureReplay(alias)
	if err != nil {
		t.Fatalf("load %s: %v", alias, err)
	}
	for connIndex := range replay.connections {
		conn := &replay.connections[connIndex]
		for i, frame := range conn.events {
			if frame.direction != "client_to_server" || frame.id != 0x08 || capturedSelectedAccountRequestKind(frame.payload) != 0x06 {
				continue
			}
			if !selectedAccountMid06NoPeerPayload(frame.payload) {
				continue
			}
			responses, nextIndex := capturedImmediateServerFrames(conn, i+1)
			if len(responses) != 0 || nextIndex >= len(conn.events) {
				continue
			}
			next := conn.events[nextIndex]
			if next.direction != "client_to_server" ||
				next.id != 0x08 ||
				capturedSelectedAccountRequestKind(next.payload) != 0x06 ||
				!selectedAccountMid06NoPeerFollowupPayload(next.payload) {
				continue
			}
			responses, _ = capturedImmediateServerFrames(conn, nextIndex+1)
			if selectedAccountMid06NoPeerResponseBurst(responses) {
				return frame, next, responses, connIndex, i
			}
		}
	}
	t.Fatalf("missing mid selected-account 0x06 sibling branch in %s", alias)
	return capturedBAPFrame{}, capturedBAPFrame{}, nil, -1, -1
}

func selectedAccountMid06DirectBurstForAlias(t *testing.T, alias string) (capturedBAPFrame, []capturedBAPFrame) {
	t.Helper()
	replay, err := loadCaptureReplay(alias)
	if err != nil {
		t.Fatalf("load %s: %v", alias, err)
	}
	for connIndex := range replay.connections {
		conn := &replay.connections[connIndex]
		for i, frame := range conn.events {
			if frame.direction != "client_to_server" || frame.id != 0x08 || capturedSelectedAccountRequestKind(frame.payload) != 0x06 {
				continue
			}
			if !selectedAccountMid06NoPeerPayload(frame.payload) {
				continue
			}
			responses, _ := capturedImmediateServerFrames(conn, i+1)
			if selectedAccountMid06NoPeerResponseBurst(responses) {
				return frame, responses
			}
		}
	}
	t.Fatalf("missing mid selected-account 0x06 direct response burst in %s", alias)
	return capturedBAPFrame{}, nil
}

func selectedAccountResponsesByKind(t *testing.T, frames []capturedBAPFrame) map[uint32]capturedBAPFrame {
	t.Helper()
	out := make(map[uint32]capturedBAPFrame, len(frames))
	for _, frame := range frames {
		kind, ok := capturedSelectedAccountResponseKind(frame.payload)
		if !ok {
			continue
		}
		if _, exists := out[kind]; !exists {
			out[kind] = frame
		}
	}
	return out
}

func selectedAccountSetupIdentityForTest(t *testing.T, payload []byte) []byte {
	t.Helper()
	identity, ok := liveAccountIdentityFromSetupRequest(payload)
	if !ok {
		t.Fatal("setup request missing account identity")
	}
	return identity
}

func clearSelectedAccountSetupIdentityForTest(t *testing.T, payload []byte) {
	t.Helper()
	bodyLen, ok := capturedSelectedAccountRequestDeclaredBodyLen(payload)
	if !ok {
		t.Fatal("setup request has no declared body")
	}
	body := payload[17 : 17+bodyLen]
	if len(body) < 0xe8 {
		t.Fatalf("setup request body len = %d, want at least 0xe8", len(body))
	}
	clear(body[0x10:0x18])
	clear(body[0xe2:0xe8])
}

func containsBitPattern(payload, pattern []byte) bool {
	if len(pattern) == 0 || len(pattern) > len(payload) {
		return false
	}
	patternBits := len(pattern) * 8
	for bitOffset := 0; bitOffset+patternBits <= len(payload)*8; bitOffset++ {
		if bitRangeEqual(payload, bitOffset, pattern, patternBits) {
			return true
		}
	}
	return false
}

func assertSelectedAccountSetupMirrorSpansRewritten(t *testing.T, payload, capturedRequest, liveRequest []byte) {
	t.Helper()
	spans := []selectedAccountDiffSpan{
		{start: 21, end: 25},
		{start: 28, end: 33},
		{start: 41, end: 49},
		{start: 65, end: 73},
		{start: 226, end: 235},
	}
	for _, span := range spans {
		if span.end > len(capturedRequest) || span.end > len(liveRequest) {
			t.Fatalf("setup mirror span %d:%d outside request len captured=%d live=%d", span.start, span.end, len(capturedRequest), len(liveRequest))
		}
		oldValue := capturedRequest[span.start:span.end]
		newValue := liveRequest[span.start:span.end]
		if bytes.Equal(oldValue, newValue) || capturedAllZeroBytes(oldValue) {
			continue
		}
		if !bytes.Contains(payload, newValue) {
			t.Fatalf("rewritten response missing live setup span %d:%d value %x", span.start, span.end, newValue)
		}
	}
}

func loadCaptureReplayForTest(t *testing.T, body string) *captureReplay {
	t.Helper()

	path := t.TempDir() + "/capture.jsonl"
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	replay, err := loadCaptureReplay(path)
	if err != nil {
		t.Fatal(err)
	}
	return replay
}

func assertCapturedIDs(t *testing.T, frames []capturedBAPFrame, want []uint16) {
	t.Helper()

	if len(frames) != len(want) {
		t.Fatalf("frame count = %d, want %d: got ids %v", len(frames), len(want), capturedIDs(frames))
	}
	for i, frame := range frames {
		if frame.id != want[i] {
			t.Fatalf("frame[%d] id = %#x, want %#x: got ids %v", i, frame.id, want[i], capturedIDs(frames))
		}
	}
}

func capturedIDs(frames []capturedBAPFrame) []uint16 {
	out := make([]uint16, 0, len(frames))
	for _, frame := range frames {
		out = append(out, frame.id)
	}
	return out
}

func selectedAccountResponsePayloadForTest(kind uint32, bodyLen int) []byte {
	payload := make([]byte, 17+bodyLen)
	payload[0] = 0x01
	copy(payload[1:9], []byte{0x00, 0x00, 0xf1, 0x34, 0x6a, 0x30, 0xca, 0x84})
	binary.BigEndian.PutUint32(payload[9:13], kind)
	binary.BigEndian.PutUint32(payload[13:17], uint32(bodyLen))
	return payload
}

func selectedAccountRequestPayloadForTest(kind uint32, body, trailer []byte) []byte {
	payload := make([]byte, 17+len(body)+len(trailer))
	copy(payload[:8], []byte{0x00, 0x00, 0xf1, 0x34, 0x6a, 0x30, 0xca, 0x84})
	payload[8] = 0x01
	binary.BigEndian.PutUint32(payload[9:13], kind)
	binary.BigEndian.PutUint32(payload[13:17], uint32(len(body)))
	copy(payload[17:], body)
	copy(payload[17+len(body):], trailer)
	return payload
}

func assertCapturedContexts(t *testing.T, frames []capturedBAPFrame, want []uint32) {
	t.Helper()

	if len(frames) != len(want) {
		t.Fatalf("frame count = %d, want %d: got contexts %v", len(frames), len(want), capturedContexts(frames))
	}
	for i, frame := range frames {
		if frame.context != want[i] {
			t.Fatalf("frame[%d] context = %d, want %d: got contexts %v", i, frame.context, want[i], capturedContexts(frames))
		}
	}
}

func capturedContexts(frames []capturedBAPFrame) []uint32 {
	out := make([]uint32, 0, len(frames))
	for _, frame := range frames {
		out = append(out, frame.context)
	}
	return out
}

func assertCapturedSelectedAccountKinds(t *testing.T, frames []capturedBAPFrame, want []uint32) {
	t.Helper()

	got := capturedSelectedAccountKinds(frames)
	if len(got) != len(want) {
		t.Fatalf("selected-account kind count = %d, want %d: got kinds %v", len(got), len(want), got)
	}
	for i := range got {
		if got[i] != want[i] {
			t.Fatalf("selected-account kind[%d] = %#x, want %#x: got kinds %v", i, got[i], want[i], got)
		}
	}
}

func capturedSelectedAccountKinds(frames []capturedBAPFrame) []uint32 {
	out := make([]uint32, 0, len(frames))
	for _, frame := range frames {
		kind, ok := capturedSelectedAccountResponseKind(frame.payload)
		if !ok {
			continue
		}
		out = append(out, kind)
	}
	return out
}

func findCapturedClientEventForTest(t *testing.T, conn *capturedBAPConnection, id uint16, context uint32) int {
	t.Helper()

	for i, frame := range conn.events {
		if frame.direction == "client_to_server" && frame.id == id && frame.context == context {
			return i
		}
	}
	t.Fatalf("missing captured client event id %#x context %d", id, context)
	return -1
}

func towerReplayStatusPayloadForTest() []byte {
	payload := make([]byte, 2403)
	binary.BigEndian.PutUint16(payload[:2], 0x02be)
	return payload
}

func containsCapturedID(frames []capturedBAPFrame, id uint16) bool {
	for _, frame := range frames {
		if frame.id == id {
			return true
		}
	}
	return false
}

func mustDecodeHexForTest(t *testing.T, text string) []byte {
	t.Helper()

	out, err := hex.DecodeString(text)
	if err != nil {
		t.Fatal(err)
	}
	return out
}
